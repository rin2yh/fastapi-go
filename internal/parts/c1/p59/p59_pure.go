//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p58"
	"unsafe"
)

func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, h6, b, h7, bQ, bR, cU, bS, h8, h9, N, aZ, ia, ib, ic, a0 int32
	var cV, i, a1, cW, cX, cY, id, bT, ie, at, cZ, a2, ig, ih, ii, c0 int32
	var c1, c2, ij, ik, il, c3, bU, c4, B, im, in, a3, a4, c5, c6, c7 int32
	var c8, c9, ad, au, da, db, j, dc, dd, de, df, dg, bV, a5, bW, C int32
	var io, bX, O, ip, dh, bY, di, bZ, dj, iq, P, k, o, dk, dl, ir int32
	var b0, is, av, dm, dn, it, iu, iv, do, b1, dp, D, iw, ix, a6, a7 int32
	var dq, dr, ds, dt, ae, aw, du, dv, g, dw, dx, a8, dy, dz, dA, iy int32
	var iz, dB, dC, a9, dD, iA, dE, ba, dF, dG, ax, iB, iC, iD, iE, b2 int32
	var dH, dI, iF, iG, iH, ay, dJ, az, dK, aA, aB, dL, p, dM, dN, b3 int32
	var iI, b4, E, aC, dO, dP, dQ, iJ, dR, dS, iK, iL, iM, iN, iO, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, F, G, aD, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, l, bb, ec, ed, ee, ef, bc, eg, eh, bd, ei int32
	var ej, H, b5, ek, af, el, ag, em, v, c, en, iP, b6, iQ, aE, eo int32
	var ep, iR, iS, iT, eq, b7, Q, iU, er, iV, es, iW, iX, d, et, eu int32
	var iY, iZ, i0, i1, ev, i2, ew, b8, ex, b9, ca, ey, ez, cb, eA, i3 int32
	var aF, eB, cc, cd, eC, i4, eD, ce, ah, i5, i6, i7, be, cf, eE, cg int32
	var eF, i8, eG, ch, eH, i9, eI, aG, ci, ja, bf, eJ, eK, eL, jb, jc int32
	var bg, eM, eN, eO, eP, eQ, eR, bh, eS, R, jd, cj, S, je, eT, ck int32
	var eU, cl, eV, jf, ai, w, x, eW, eX, jg, cm, jh, aH, eY, eZ, ji int32
	var jj, jk, cn, co, cp, I, jl, jm, bi, bj, e0, e1, e2, e3, aj, aI int32
	var e4, e5, h, e6, e7, bk, e8, e9, fa, jn, jo, fb, fc, bl, fd, jp int32
	var fe, bm, ff, fg, aJ, jq, jr, js, jt, cq, fh, fi, ju, jv, jw, cr int32
	var aK, fj, aL, fk, cs, ct, fl, fm, fn, q, fo, fp, cu, jx, cv, J int32
	var aM, fq, fr, fs, ft, jy, fu, fv, jz, jA, jB, jC, jD, fw, fx, T int32
	var U, fy, fz, fA, fB, fC, fD, fE, fF, fG, bn, fH, fI, fJ, bo, fK int32
	var fL, fM, bp, fN, fO, fP, bq, fQ, fR, fS, fT, fU, fV, fW, r, s int32
	var br, fX, fY, fZ, f0, f1, f2, bs, f3, f4, K, cw, f5, ak, f6, al int32
	var f7, y, e, f8, jE, cx, jF, aN, f9, ga, jG, jH, jI, gb, z, jJ int32
	var gc, jK, gd, jL, jM, f, ge, gf, gg, jN, jO, jP, jQ, gh, jR, gi int32
	var cy, gj, cz, cA, gk, gl, cB, gm, jS, aO, gn, cC, cD, gp, jT, gq int32
	var cE, am, jU, jV, jW, bt, cF, gr, cG, gs, jX, gt, cH, gu, jY, gv int32
	var aP, cI, jZ, bu, gw, gx, j0, j1, bv, gy, gz, gA, gB, gC, gD, V int32
	var bw, j2, cJ, j3, aQ, gE, gF, j4, j5, j6, gG, A, j7, gH, j8, gI int32
	var j9, ka, t, gJ, gK, kb, an, gL, kc, kd, cK, L, gM, gN, gO, gP int32
	var ke, kf, gQ, kg, kh, ki, kj, kk, kl, cL, cM, gR, gS, gT, gU, aR int32
	var ao, gV, gW, aS, gX, gY, gZ, g0, g1, g2, aT, g3, g4, g5, ap, cN int32
	var cO, g6, g7, g8, W, X, Y, Z, g9, bx, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, aU, aV, aW, aX, hk, by, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, n, u, km, kn, hu, bz, hv, ko, hw, kp, kq, kr, cP int32
	var bA, hx, hy, bB, hz, hA, ks, cQ, hB, hC, hD, hE, bC, bD, bE, aq int32
	var cR, ar, as, bF, hF, hG, bG, hH, hI, bH, hJ, hK, bI, hL, hM, bJ int32
	var hN, hO, bK, hP, hQ, hR, hS, hT, hU, hV, hW, hX, cS, bL, bM, bN int32
	var bO, hY, hZ, aa, ab, ac, h0, h1, h2, h3, bP, h4, h5, aY int32
	var kt int64
	_, _, _, _, _, _, _, _, _, _, _ = ic, ii, iE, iH, iM, jc, jt, jw, jB, j1, kj
	cT = 0
	h6 = m.G0
	b = h6 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
	h7 = m.G1
	kt = *(*int64)(unsafe.Add(a, uint32(h7)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kt
	if l3 == cT {
		goto av
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ < 0 {
		goto c
	}
	if bQ == 0 {
		goto av
	}
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2 + 18539
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 107070
	ig = m.G16
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, a2+106450, b+112)
	a = m.M
c:
	c4 = m.G1
	Fn780(m, c4+18512, 2005, c4+2244)
	a = m.M
	aY = 0
l:
	m.G0 = b + 208
	return aY
m:
	if ab == 0 {
		goto q
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h0 {
		goto q
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h1
	if h1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if ac == 0 {
		goto r
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h2 {
		goto r
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h3
	if h3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bP == 0 {
		aY = aa
		goto l
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h4 {
		aY = aa
		goto l
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = h5
	if h5 != 0 {
		aY = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aY = aa
	goto l
ax:
	hY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hY {
		aa = bM
		ab = bN
		ac = bO
		goto m
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hZ
	if hZ != 0 {
		aa = bM
		ab = bN
		ac = bO
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	aa = bM
	ab = bN
	ac = bO
	goto m
s:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bF == 0 {
		goto t
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto t
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bG == 0 {
		goto u
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hH {
		goto u
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hI
	if hI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
u:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bH == 0 {
		goto v
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hJ {
		goto v
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hK
	if hK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
v:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bI == 0 {
		goto w
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hL {
		goto w
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hM
	if hM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ == 0 {
		goto x
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hN {
		goto x
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hO
	if hO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
x:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bK == 0 {
		goto y
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hP {
		goto y
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hQ
	if hQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hR {
		goto z
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hS
	if hS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if ar == 0 {
		goto A
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto A
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	if aq == 0 {
		goto B
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hV {
		goto B
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hW
	if hW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	hX = m.G1
	Fn780(m, hX+18512, cR, hX+2244)
	a = m.M
	cS = 0
	if bC == cS {
		aa = cS
		ab = bD
		ac = bE
		goto m
	}
	bL = bC
	bM = cS
	bN = bD
	bO = bE
	goto ax
bk:
	bW = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bX = io
bl:
	O = *(*int32)(unsafe.Add(a, uint32(bX)))
	if O == 0 {
		goto bm
	}
	ip = m.G5
	if O != ip {
		goto bn
	}
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dh != 0 {
		bX = dh
		goto bl
	}
	bY = 0
	P = bY
	k = bY
	o = bY
bo:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dk
	dl = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[2])))
	is = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, ir, b0, is)
	a = m.M
	if av == dk {
		goto bp
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = av
	D = av
br:
	iw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ix = m.G32
	if iw == ix {
		goto bs
	}
	ae = 0
	aw = D
	du = bW
	dv = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ae
	g = Fn772(m, aw, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	if ae == 0 {
		goto C
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto C
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a8
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto ay
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	if g == 0 {
		l = a8
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iy = m.G13
	if dA == iy {
		goto bu
	}
	iz = m.G11
	if dA != iz {
		goto bv
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dB != 2 {
		ax = dB
		goto az
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dD {
		dE = dC
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dD + 1
	iA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dE = iA
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dF + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	aA = a9
	aB = ba
aA:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if dL <= 1073741823 {
		goto by
	}
	F = aA
	G = aB
	aD = b + 196
n:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d3 {
		goto aB
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d4
	if d4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	if k == d5 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto E
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if o == 0 {
		n = F
		u = G
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		n = F
		u = G
		goto d
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		n = F
		u = G
		goto d
	}
	hs = F
	ht = G
bz:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = hs
	u = ht
d:
	km = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kn = m.G11
	if km != kn {
		goto bA
	}
	hu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hu <= bz {
		goto aC
	}
	if bz <= hu>>1 {
		goto aC
	}
	hv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hv + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bz + 1
	ko = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(ko+bz<<2))) = n
o:
	bB = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	if bB != 0 {
		goto bC
	}
	hC = 0
	hD = 2032
bD:
	hE = 0
	bC = j
	bD = n
	bE = u
	aq = hC
	cR = hD
	ar = hE
	as = hE
	goto s
F:
	a5 = 0
	bC = a5
	bD = a5
	bE = i
	aq = bV
	cR = 2022
	ar = a5
	as = a5
	goto s
aD:
	im = *(*int32)(unsafe.Add(a, uint32(B)+4))
	in = m.G32
	if im == in {
		goto bE
	}
	c9 = b + 204
	ad = 0
	au = B
	da = -2147483648
bF:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
	j = Fn772(m, au, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	if ad == db {
		goto G
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto G
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		goto aE
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if j != 0 {
		goto bk
	}
	bV = de
	goto F
bG:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aF
	}
	ij = m.G20
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, c2, ik)
	a = m.M
	if il != 0 {
		goto bH
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c3
	bV = c3
	goto F
bI:
	if N == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c1
	if c1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
H:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cW + 1
bJ:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	bT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[3])))
	ie = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, id, bT, ie)
	a = m.M
	if at == cX {
		goto bG
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	B = at
	goto aD
av:
	if l2 != 1 {
		goto bj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cV {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cV + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	i = a0
	goto H
aw:
	bS = 0
	h8 = m.G1
	h9 = Fn927(m, l3, l1+l2<<2, b+200, bS, b+172, l2, bQ, h8+18539, bS)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if h9 < bS {
		goto bI
	}
	if l2 != 0 {
		i = N
		goto H
	}
	if N != 0 {
		i = N
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ + 18539
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ + 107070
	ia = m.G16
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, aZ+106450, b+144)
	a = m.M
	goto c
bi:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bR
	goto aw
aF:
	bU = Fn783(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	if bU != 0 {
		B = bU
		goto aD
	}
	bV = 0
	goto F
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bE:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c5 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c5 + 1
bN:
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c6 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c6 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c7 {
		goto aG
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c8
	if c8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	c9 = b + 200
	ad = a3
	au = a4
	da = 1
	goto bF
bn:
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = di + 1
bP:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dj + 1
bQ:
	iq = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	k = bZ
	o = iq
	goto bo
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bb == 0 {
		goto I
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ec {
		goto I
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ed
	if ed != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto J
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bc == 0 {
		goto K
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eg {
		goto K
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eh
	if eh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bd == 0 {
		goto L
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ei {
		goto L
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ej
	if ej != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	H = *(*int32)(unsafe.Add(a, uint32(C)+88))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	if H != 0 {
		goto bR
	}
	ek = 0
	v = ek
	c = ek
M:
	en = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	b6 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[4])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iP, b6, iQ)
	a = m.M
	if aE == 0 {
		goto bS
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	Q = aE
bU:
	iU = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[5])))
	iV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if es == 0 {
		goto bV
	}
	iW = m.T0[es].(func(*base.Module, int32, int32) int32)(m, Q, er)
	a = m.M
	d = iW
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	if d == 0 {
		goto aH
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto aI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if c == d {
		bf = 1
		goto N
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if -1 < iZ {
		goto O
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i0&64 == 0 {
		goto O
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if -1 < ev {
		goto aJ
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if i2&64 == 0 {
		goto aJ
	}
	ew = 1
	if c == d {
		aF = ew
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if b8 == 0 {
		goto bX
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if 1 <= ex {
		goto bY
	}
	eB = 0
bZ:
	bf = eB
N:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto aK
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	if H == eL {
		goto aL
	}
	jb = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if jb == v {
		goto aL
	}
	jc = m.Env.PyException_SetTraceback(m, H, v)
	a = m.M
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = H
	if bg == 0 {
		goto P
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		goto P
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eN
	if eN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
P:
	if c == 0 {
		goto Q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if v == 0 {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	if bf != 0 {
		goto b0
	}
	hh = bh
	hi = 2024
b1:
	hj = 0
	aU = hh
	aV = hi
	aW = hj
	aX = hj
p:
	hk = *(*int32)(unsafe.Add(a, uint32(C)+92))
	by = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = P
	if by == 0 {
		goto S
	}
	hl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hl {
		goto S
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hm
	if hm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	hn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hn {
		goto T
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ho
	if ho != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	hp = 0
	if o == hp {
		goto U
	}
	hq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hq {
		goto U
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hr
	if hr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	bC = j
	bD = hp
	bE = i
	aq = aU
	cR = aV
	ar = aW
	as = aX
	goto s
bp:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto aM
	}
	it = m.G20
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dn, iu)
	a = m.M
	if iv != 0 {
		goto b2
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	l = do
	goto a
aM:
	b1 = Fn783(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	dp = 0
	if b1 == dp {
		l = dp
		goto a
	}
	D = b1
	goto br
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
bs:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dq {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dq + 1
b3:
	dr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dr {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dr + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a7
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ds {
		goto aN
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	ae = a6
	aw = a7
	du = b + 200
	dv = 2
	goto bt
aO:
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	F = dY
	G = dZ
	aD = d1
	goto n
by:
	dW = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	dX = b + 196
	if dW != 0 {
		F = aA
		G = aB
		aD = dX
		goto n
	}
	dY = aA
	dZ = aB
	d0 = g
	d1 = dX
	goto aO
bv:
	p = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		l = a8
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto aP
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	iI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(iI)+112))
	E = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if E == b3 {
		dO = b3
		goto b5
	}
	aC = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aC
	if aC != 0 {
		goto b6
	}
	dO = 1
b5:
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		goto aQ
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	iJ = Fn1035(m)
	a = m.M
	if iJ != 0 {
		l = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dO
	dR = m.G1
	if E != 0 {
		goto b7
	}
	dS = 29262
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR + dS
	iK = m.G34
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_Format(m, iL, dR+55352, b+96)
	a = m.M
	l = E
	goto a
b9:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ay
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ + 1
ca:
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		aA = ay
		aB = az
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dK + 1
	aA = ay
	aB = az
	goto aA
az:
	if ax < 3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	iB = m.G1
	iC = m.G34
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+106534, b+64)
	a = m.M
	l = a8
	goto a
bu:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dG == 2 {
		goto b9
	}
	ax = dG
	goto az
cb:
	b2 = 0
	if ax < b2 {
		l = b2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	dH = m.G1
	if ax == 1 {
		goto cc
	}
	dI = 29262
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH + dI
	iF = m.G34
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dH+55352, b+80)
	a = m.M
	l = b2
	goto a
cc:
	dI = 107070
	goto cd
b6:
	iN = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iO = Fn1038(m, iN, 2)
	a = m.M
	if iO < 0 {
		l = E
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if dT <= 1073741823 {
		goto ce
	}
	F = E
	G = aC
	aD = b + 184
	goto n
b7:
	dS = 107070
	goto b8
ce:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	dV = b + 184
	if dU == 0 {
		dY = E
		dZ = aC
		d0 = p
		d1 = dV
		goto aO
	}
	F = E
	G = aC
	aD = dV
	goto n
bR:
	af = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = af
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = el + 1
cf:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	if ag == 0 {
		v = 0
		c = af
		goto M
	}
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		v = ag
		c = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = em + 1
	v = ag
	c = af
	goto M
aR:
	hh = hg
	hi = 2025
	goto b1
aH:
	hg = 0
	goto aR
bS:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aS
	}
	iR = m.G20
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, ep, iS)
	a = m.M
	if iT != 0 {
		goto cg
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eq
	hg = eq
	goto aR
aS:
	b7 = Fn783(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b7
	if b7 == 0 {
		goto aH
	}
	Q = b7
	goto bU
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
bV:
	iX = m.Env.PyObject_GetAttr(m, Q, er)
	a = m.M
	d = iX
	goto bW
O:
	ja = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	bf = ja
	goto N
aJ:
	if ev&67108864 == 0 {
		goto O
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= cc {
		goto ch
	}
	ci = 0
aT:
	bf = ci
	goto N
f:
	eB = aF
	goto bZ
bX:
	cb = c
ci:
	if cb == 0 {
		goto cj
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if eA != d {
		cb = eA
		goto ci
	}
	aF = ew
	goto f
bY:
	b9 = b8 + 16
	ca = ex + -1
ck:
	ey = *(*int32)(unsafe.Add(a, uint32(b9)))
	ez = base.B2i32(ey == d)
	if ey == d {
		aF = ez
		goto f
	}
	if ca != 0 {
		b9 = b9 + 4
		ca = ca + -1
		goto ck
	}
	aF = ez
	goto f
cj:
	i3 = m.G23
	aF = base.B2i32(d == i3)
	goto f
ch:
	cd = d + 16
	eC = cc
cl:
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if c == i4 {
		goto cm
	}
	eD = eC + -1
	if eD != 0 {
		cd = cd + 4
		eC = eD
		goto cl
	}
	ce = 0
cn:
	ah = *(*int32)(unsafe.Add(a, uint32(d+16+ce<<2)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+84))
	if -1 < i6 {
		goto g
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if i7&64 == 0 {
		goto g
	}
	be = 1
	if c == ah {
		aG = be
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cf == 0 {
		goto co
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if eE < 1 {
		goto g
	}
	cg = cf + 16
	eF = eE
cp:
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if i8 == ah {
		aG = be
		goto h
	}
	eG = eF + -1
	if eG == 0 {
		goto g
	}
	cg = cg + 4
	eF = eG
	goto cp
cm:
	ci = 1
	goto aT
h:
	ci = aG
	goto aT
cq:
	aG = 0
	goto h
g:
	eI = ce + 1
	if eI != cc {
		ce = eI
		goto cn
	}
	goto cq
co:
	ch = c
cr:
	if ch == 0 {
		goto cs
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if eH != ah {
		ch = eH
		goto cr
	}
	aG = be
	goto h
cs:
	i9 = m.G23
	if ah == i9 {
		aG = be
		goto h
	}
	goto g
b0:
	eS = m.G1
	Fn780(m, eS+18512, 2024, eS+2244)
	a = m.M
	Fn941(m, C, b+192, b+188, b+196)
	a = m.M
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(R)+92))
	cj = jd
ct:
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	if S == 0 {
		goto cu
	}
	je = m.G5
	if S != je {
		goto cv
	}
cu:
	eT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if eT != 0 {
		cj = eT
		goto ct
	}
	ck = 0
	ai = ck
	w = ck
	x = ck
cw:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eW
	eX = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	cm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[6])))
	jh = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cm, jh)
	a = m.M
	if aH == eW {
		goto cx
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eY {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eY + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	I = aH
cz:
	jl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jm = m.G32
	if jl == jm {
		goto cA
	}
	aj = 0
	aI = I
	e4 = -2147483647
	e5 = bW
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	h = Fn772(m, aI, e5, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	if aj == 0 {
		goto V
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto aU
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e9
	if e9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	if h == 0 {
		cr = bk
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jn = m.G13
	if fa == jn {
		goto cC
	}
	jo = m.G11
	if fa != jo {
		goto cD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fb != 2 {
		aJ = fb
		goto aV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fd {
		fe = fc
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fd + 1
	jp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fe = jp
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ff {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ff + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	cs = bl
	ct = bm
aW:
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto aX
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	T = cs
	U = ct
X:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fy {
		goto aY
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	if fz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fA
	if w == fA {
		goto Y
	}
	fB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fB {
		goto Y
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fC
	if fC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	if ai == 0 {
		goto Z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fD {
		goto Z
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fE
	if fE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	if x == 0 {
		goto aa
	}
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto aa
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bn == 0 {
		goto ab
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fH {
		goto ab
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fI
	if fI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ab:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fJ
	bo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bo == fJ {
		goto ac
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fK {
		goto ac
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fL
	if fL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ac:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fM
	bp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bp == fM {
		goto ad
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fN {
		goto ad
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fO
	if fO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	fP = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = P
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fQ
	if bq == fQ {
		goto ae
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fR {
		goto ae
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fS
	if fS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ae:
	if k == 0 {
		goto af
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto af
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if o == 0 {
		n = T
		u = U
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fV {
		n = T
		u = U
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	if fW == 0 {
		hs = T
		ht = U
		goto bz
	}
	n = T
	u = U
	goto d
cv:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eU + 1
cG:
	cl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eV {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV + 1
cH:
	jf = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	ai = S
	w = cl
	x = jf
	goto cw
b:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto ag
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto ag
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fY
	if fY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	if r == 0 {
		goto ah
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		goto ah
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	if s == 0 {
		goto ai
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f1 {
		goto ai
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f2
	if f2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs == 0 {
		goto aj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f3 {
		goto aj
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f4
	if f4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	K = *(*int32)(unsafe.Add(a, uint32(R)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = K
	if K != 0 {
		goto cI
	}
	f5 = 0
	y = f5
	e = f5
ak:
	f8 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[1])))
	cx = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[4])))
	jF = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cx, jF)
	a = m.M
	if aN == 0 {
		goto cJ
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f9 {
		z = aN
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = f9 + 1
	z = aN
aZ:
	jJ = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[5])))
	jK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if gd == 0 {
		goto cK
	}
	jL = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, z, gc)
	a = m.M
	f = jL
cL:
	if f != 0 {
		goto cM
	}
	ge = 0
	W = ge
	X = 2028
	Y = ge
	Z = z
al:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ai
	if bx == 0 {
		goto am
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ha {
		goto am
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hb
	if hb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
am:
	if w == 0 {
		goto an
	}
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	if x == 0 {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	he = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < he {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hf
	if hf != 0 {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aU = W
	aV = X
	aW = Y
	aX = Z
	goto p
cx:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto a0
	}
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eZ, jj)
	a = m.M
	if jk != 0 {
		goto cN
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	r = cn
	s = cn
	goto b
a0:
	co = Fn783(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	cp = 0
	if co == cp {
		r = cp
		s = cp
		goto b
	}
	I = co
	goto cz
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cA:
	bi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = e0 + 1
cO:
	e1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e1 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = e1 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bj
	e2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e2 {
		goto a1
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e3
	if e3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a1:
	aj = bi
	aI = bj
	e4 = 2
	e5 = b + 200
	goto cB
cD:
	fn = 0
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q == fn {
		r = bk
		s = fn
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		goto a2
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fp
	if fp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a2:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	jx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(jx)+112))
	J = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if J == cu {
		fq = cu
		goto cQ
	}
	aM = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	if aM != 0 {
		goto cR
	}
	fq = 1
cQ:
	fr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fr {
		goto a3
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fs
	if fs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	ft = 0
	jy = Fn1035(m)
	a = m.M
	if jy != 0 {
		r = J
		s = ft
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fq
	fu = m.G1
	if J != 0 {
		goto cS
	}
	fv = 29262
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu + fv
	jz = m.G34
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_Format(m, jA, fu+55352, b+48)
	a = m.M
	r = J
	s = ft
	goto b
cU:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj + 1
cV:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	fk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fk {
		cs = aK
		ct = aL
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fk + 1
	cs = aK
	ct = aL
	goto aW
W:
	r = cr
	s = 0
	goto b
aV:
	if aJ < 3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	jq = m.G1
	jr = m.G34
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+106534, b+16)
	a = m.M
	r = bk
	s = 0
	goto b
cC:
	fg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg == 2 {
		goto cU
	}
	aJ = fg
	goto aV
cW:
	cq = 0
	if aJ < cq {
		cr = cq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	fh = m.G1
	if aJ == 1 {
		goto cX
	}
	fi = 29262
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fh + fi
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fh+55352, b+32)
	a = m.M
	cr = cq
	goto W
cX:
	fi = 107070
	goto cY
cR:
	jC = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jD = Fn1038(m, jC, 2)
	a = m.M
	if 0 <= jD {
		goto cZ
	}
	r = J
	s = q
	goto b
cS:
	fv = 107070
	goto cT
cZ:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		T = J
		U = aM
		goto X
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		T = J
		U = aM
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = J
	U = aM
	goto X
cI:
	ak = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	f6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f6 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6 + 1
c0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	if al == 0 {
		y = 0
		e = ak
		goto ak
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f7 {
		y = al
		e = ak
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = f7 + 1
	y = al
	e = ak
	goto ak
a4:
	W = g6
	X = g7
	Y = g8
	Z = 0
	goto al
ao:
	g6 = cN
	g7 = cO
	g8 = 0
	goto a4
a5:
	cN = 0
	cO = 2028
	goto ao
cJ:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto c1
	}
	jG = m.G20
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, ga, jH)
	a = m.M
	if jI == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	gb = Fn783(m, cx)
	a = m.M
	if gb == 0 {
		goto a5
	}
	z = gb
	goto aZ
cK:
	jM = m.Env.PyObject_GetAttr(m, z, gc)
	a = m.M
	f = jM
	goto cL
cM:
	gf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	if e == f {
		bu = 1
		goto ap
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+84))
	if -1 < jO {
		goto aq
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jP&64 == 0 {
		goto aq
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(jQ)+84))
	if -1 < gh {
		goto a7
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if jR&64 == 0 {
		goto a7
	}
	gi = 1
	if e == f {
		aO = gi
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if cy == 0 {
		goto c2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= gj {
		goto c3
	}
	gn = 0
c4:
	bu = gn
ap:
	gw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gw {
		goto a8
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gx
	if gx != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	if K == 0 {
		goto a9
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if j0 == y {
		goto a9
	}
	j1 = m.Env.PyException_SetTraceback(m, K, y)
	a = m.M
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(R)+88))
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = K
	if bv == 0 {
		goto ar
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gy {
		goto ar
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gz
	if gz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	if e == 0 {
		goto as
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gA {
		goto as
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gB
	if gB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if y == 0 {
		goto at
	}
	gC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gC {
		goto at
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gD
	if gD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	if bu != 0 {
		goto c5
	}
	cN = V
	cO = 2027
	goto ao
aq:
	jZ = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	bu = jZ
	goto ap
a7:
	if gh&67108864 == 0 {
		goto aq
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= cC {
		goto c6
	}
	cI = 0
ba:
	bu = cI
	goto ap
i:
	gn = aO
	goto c4
c2:
	cB = e
c7:
	if cB == 0 {
		goto c8
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if gm != f {
		cB = gm
		goto c7
	}
	aO = gi
	goto i
c3:
	cz = cy + 16
	cA = gj + -1
c9:
	gk = *(*int32)(unsafe.Add(a, uint32(cz)))
	gl = base.B2i32(gk == f)
	if gk == f {
		aO = gl
		goto i
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto c9
	}
	aO = gl
	goto i
c8:
	jS = m.G23
	aO = base.B2i32(f == jS)
	goto i
c6:
	cD = f + 16
	gp = cC
da:
	jT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if e == jT {
		goto db
	}
	gq = gp + -1
	if gq != 0 {
		cD = cD + 4
		gp = gq
		goto da
	}
	cE = 0
dc:
	am = *(*int32)(unsafe.Add(a, uint32(f+16+cE<<2)))
	jU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+84))
	if -1 < jV {
		goto j
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if jW&64 == 0 {
		goto j
	}
	bt = 1
	if e == am {
		aP = bt
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if cF == 0 {
		goto dd
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if gr < 1 {
		goto j
	}
	cG = cF + 16
	gs = gr
de:
	jX = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jX == am {
		aP = bt
		goto k
	}
	gt = gs + -1
	if gt == 0 {
		goto j
	}
	cG = cG + 4
	gs = gt
	goto de
db:
	cI = 1
	goto ba
k:
	cI = aP
	goto ba
df:
	aP = 0
	goto k
j:
	gv = cE + 1
	if gv != cC {
		cE = gv
		goto dc
	}
	goto df
dd:
	cH = e
dg:
	if cH == 0 {
		goto dh
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if gu != am {
		cH = gu
		goto dg
	}
	aP = bt
	goto k
dh:
	jY = m.G23
	if am == jY {
		aP = bt
		goto k
	}
	goto j
c5:
	bw = m.G1
	Fn780(m, bw+18512, 2027, bw+2244)
	a = m.M
	Fn941(m, R, b+176, b+184, b+180)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cJ, j3)
	a = m.M
	if aQ == 0 {
		goto di
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gE {
		A = aQ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE + 1
	A = aQ
bb:
	j7 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[5])))
	j8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gI == 0 {
		goto dj
	}
	j9 = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, A, gH)
	a = m.M
	t = j9
dk:
	if t != 0 {
		goto dl
	}
	g6 = V
	g7 = 2029
	g8 = A
	goto a4
e:
	cN = ap
	cO = 2029
	goto ao
di:
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == 0 {
		goto dm
	}
	j4 = m.G20
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gF, j5)
	a = m.M
	if j6 == 0 {
		ap = V
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gG = Fn783(m, cJ)
	a = m.M
	if gG == 0 {
		ap = V
		goto e
	}
	A = gG
	goto bb
dj:
	ka = m.Env.PyObject_GetAttr(m, A, gH)
	a = m.M
	t = ka
	goto dk
dl:
	gJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gJ {
		goto bc
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gK
	if gK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bc:
	kb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[7])))
	gL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gL {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gL + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = an
	cK = 0
	L = m.Env.PyObject_VectorcallMethod(m, kd, b+200, int32(-2147483646), cK)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gM {
		goto bd
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gN
	if gN != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bd:
	gO = 2030
	if L == 0 {
		W = t
		X = gO
		Y = 0
		Z = cK
		goto al
	}
	gP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ke = m.G33
	if gP == ke {
		goto do
	}
	kf = m.G5
	if L != kf {
		gQ = m.G1
		kg = *(*int32)(unsafe.Add(a, uint32(gP)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gQ + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kg
		kh = m.G16
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, gQ+29027, b)
		a = m.M
		W = t
		X = gO
		Y = L
		Z = cK
		goto al
	}
do:
	kk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kl = m.G32
	if kk == kl {
		goto dp
	}
	aR = t
	ao = 0
	gV = -2147483647
	gW = bW
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	aS = Fn772(m, aR, gW, gV)
	a = m.M
	if ao == 0 {
		goto au
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gX {
		goto au
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY
	if gY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	gZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gZ {
		goto be
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g0
	if g0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
be:
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto bf
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bf:
	aT = 0
	if aS == aT {
		ap = aT
		goto e
	}
	g3 = 0
	Fn815(m, aS, g3, g3)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		ap = aT
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		ap = aT
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ap = aT
	goto e
dp:
	cL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gR {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gR + 1
dr:
	gS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gS {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gS + 1
ds:
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto bg
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bg:
	aR = cL
	ao = cM
	gV = 2
	gW = b + 200
	goto dq
bh:
	hC = hB
	hD = 2031
	goto bD
bA:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	cP = 0
	bA = m.Env.PyObject_VectorcallMethod(m, kr, b+200, int32(-2147483646), cP)
	a = m.M
	if bA == cP {
		hB = cP
		goto bh
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hx {
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hy
	if hy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto o
aC:
	hw = 0
	kp = m.Env.PyList_Append(m, j, n)
	a = m.M
	if hw <= kp {
		goto o
	}
	hB = hw
	goto bh
bC:
	hz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hz {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hz + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = j
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		cQ = bB
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hA + 1
	ks = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cQ = ks
du:
	*(*int32)(unsafe.Add(a, uint32(cQ)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bL = j
	bM = cQ
	bN = n
	bO = u
	goto ax
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, gy, gz, gA, gB, b3, b4, gC, gD, b5, b6, gE, gF, b7, b8 int64
	var gG, b, bl, gH, bm, bn, b9, bo, ca, bp, cb, bq, cc, gI, gJ, cd int32
	var gK, ce, gL, cf, au, gM, br, gN, bs, gO, aV, cg, bt, bu, ch, bv int32
	var ci, bw, cj, gP, ck, gQ, cl, av, gR, cm, cn, gS, gT, gU, L, gV int32
	var co, gW, f, c, gX, cp, gY, gZ, x, h, g0, cq, g1, cr, g2, g3 int32
	var N, cs, bx, ct, cu, cv, cw, g4, g5, g6, g7, e, cx, cy, cz, cA int32
	var aw, g8, cB, g9, ha, by, cC, hb, bz, cD, bA, O, hc, hd, he, hf int32
	var hg, aW, cE, cF, hh, cG, hi, aX, bB, cH, cI, cJ, cK, cL, ax, cM int32
	var bC, bD, bE, hj, hk, bF, cN, hl, bG, cO, hm, bH, cP, bI, P, hn int32
	var ho, hp, hq, hr, aY, cQ, cR, hs, ht, hu, hv, hw, cS, hx, cT, bJ int32
	var hy, hz, hA, cU, cV, hB, hC, hD, hE, cW, hF, hG, hH, hI, Q, hJ int32
	var hK, hL, hM, hN, aZ, cX, cY, bK, bL, aa, cZ, hO, hP, bM, g, c0 int32
	var c1, hQ, bN, c2, hR, hS, d, hT, bO, c3, hU, hV, c4, hW, hX, c5 int32
	var hY, c6, hZ, h0, t, c7, h1, h2, al, bP, c8, c9, da, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, db, dc, ib, am, ab, dd, de, ic, df, id, dg int32
	var ie, ig, dh, di, dj, dk, ih, ii, ij, dl, an, ik, dm, il, dn, im int32
	var in, F, io, do, ip, dp, iq, ir, ak, a0, bQ, dq, dr, ds, ao, dt int32
	var du, dv, dw, dx, is, a1, it, a2, iu, iv, y, iw, dy, ix, dz, iy int32
	var iz, R, dA, dB, dC, dD, iA, iB, iC, iD, z, dE, dF, dG, dH, dI int32
	var a3, dJ, iE, iF, iG, iH, A, iI, dK, iJ, dL, iK, iL, S, dM, dN int32
	var dO, dP, dQ, iM, iN, iO, iP, ac, dR, dS, dT, dU, dV, dW, dX, iQ int32
	var dY, iR, dZ, iS, iT, u, d0, iU, iV, ap, bR, d1, d2, d3, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, d4, d5, i4, d6, i5, d7, i6, i7, B, i8 int32
	var d8, i9, d9, ja, jb, T, ea, eb, ec, ed, ee, jc, jd, je, jf, i int32
	var ef, eg, eh, ei, ej, jg, ek, jh, ji, jj, jk, ay, bS, el, em, jl int32
	var en, jm, jn, jo, jp, jq, eo, jr, ep, js, az, eq, jt, er, es, et int32
	var ju, a4, eu, ev, ew, ex, jv, jw, U, ey, ez, eA, a5, eB, jx, jy int32
	var jz, eC, jA, eD, jB, jC, C, jD, eE, jE, eF, jF, jG, V, eG, eH int32
	var eI, eJ, eK, jH, jI, jJ, jK, j, eL, eM, eN, eO, eP, jL, eQ, jM int32
	var jN, jO, jP, aA, bT, eR, eS, jQ, eT, jR, jS, jT, jU, jV, eU, jW int32
	var eV, jX, aB, eW, jY, eX, aC, eY, eZ, jZ, e0, j0, e1, j1, j2, D int32
	var j3, e2, j4, e3, j5, j6, W, e4, e5, e6, e7, e8, j7, j8, j9, ka int32
	var E, e9, fa, fb, fc, fd, a6, fe, kb, kc, ff, fg, fh, fi, fj, fk int32
	var aq, ad, fl, fm, kd, fn, ke, fo, kf, kg, fp, fq, fr, fs, ft, kh int32
	var bU, ki, aD, fu, fv, kj, kk, kl, fw, X, km, fx, kn, fy, ko, kp int32
	var Y, fz, fA, kq, kr, bV, bW, fB, fC, fD, fE, aE, ar, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, ae, ks, fQ, kt, fR, ku, kv, v int32
	var fS, kw, kx, as, bX, fT, fU, fV, ky, kz, kA, kB, kC, kD, kE, kF int32
	var fW, fX, kG, at, af, fY, fZ, kH, f0, kI, f1, kJ, kK, f2, f3, f4 int32
	var f5, f6, bY, bZ, b0, ag, ah, ai, aj, a7, a8, a9, ba, bb, f7, f8 int32
	var aF, aG, aH, aI, p, q, r, s, f9, ga, aJ, aK, aL, aM, aN, G int32
	var H, I, J, K, gb, gc, k, l, n, o, gd, aO, aP, aQ, ge, gf int32
	var w, Z, bc, gg, gh, bd, gi, gj, be, gk, gl, bf, gm, gn, b1, bg int32
	var kL, kM, kN, bh, gp, gq, bi, gr, gs, bj, gt, gu, bk, gv, gw, gx int32
	var aR, aS int32
	var kO, kP, aT, aU, kQ, kR, kS float64
	_, _, _ = gR, gU, kN
	b2 = 0
	gG = m.G0
	b = gG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	bl = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	gy = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	if l3 == 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto y
	}
	if bm == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 76749
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 29262
	gR = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aZ
	}
	cm = av + 7868
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	if l2 < 3 {
		goto a1
	}
	cn = 4
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, av+106450, b)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bi == 0 {
		goto z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gr {
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gs
	if gs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj == 0 {
		goto A
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gt {
		goto A
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gu
	if gu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bk == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	gx = m.G1
	Fn1193(m, gx+76718, 426, gx+2429)
	a = m.M
	aR = b
	aS = 0
q:
	m.G0 = aR + 112
	return aS
y:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bh == 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gp {
		goto p
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gq
	if gq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto p
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 76749
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg + 29262
	kL = m.G16
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, bg+106450, b+32)
	a = m.M
	goto y
h:
	gV = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[13])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cp == 0 {
		goto a3
	}
	gY = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	x = gY
a4:
	h = 0
	if x != 0 {
		goto a5
	}
	k = b
	l = 0
	n = 439
	o = h
b:
	gd = m.G1
	Fn1193(m, gd+76718, n, gd+2429)
	a = m.M
	aO = k
	aP = l
	aQ = o
a6:
	if aP == 0 {
		w = aO
		Z = aQ
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ge {
		w = aO
		Z = aQ
		goto k
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gf
	if gf != 0 {
		w = aO
		Z = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	w = aO
	Z = aQ
k:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if bc == 0 {
		goto D
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gg {
		goto D
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gh
	if gh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if bd == 0 {
		goto E
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gi {
		goto E
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gj
	if gj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if be == 0 {
		goto F
	}
	gk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gk {
		goto F
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gl
	if gl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if bf == 0 {
		aR = w
		aS = Z
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gm {
		aR = w
		aS = Z
		goto q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gn
	if gn != 0 {
		aR = w
		aS = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aR = w
	aS = Z
	goto q
N:
	switch l2 + -3 {
	case 0:
		bt = 0
		goto S
	case 1:
		goto a7
	default:
		goto aY
	}
O:
	gI = m.G1
	gJ = Fn1234(m, l3, l1+l2<<2, b+64, b+96, l2, bm, gI+76749)
	a = m.M
	if gJ < 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd != 0 {
		au = cd
		goto a8
	}
	gK = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ce {
		goto a9
	}
	gL = m.G26
	*(*int32)(unsafe.Add(a, uint32(gL))) = ce + 1
a9:
	cf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	au = cf
a8:
	if 2 < uint32(l2) {
		L = au
		goto h
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gM != 0 {
		goto ba
	}
	b1 = l2
	goto C
P:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	goto O
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	goto P
R:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	goto Q
aX:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b9 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b9 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	goto R
ba:
	br = l2 + 1
	if br == 3 {
		L = au
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+96+br<<2)))
	if gN == 0 {
		b1 = br
		goto C
	}
	bs = l2 + 2
	if bs == 3 {
		L = au
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b+96+bs<<2)))
	if gO == 0 {
		b1 = bs
		goto C
	}
	L = au
	goto h
S:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ch {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ch + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ci {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ci + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cj + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bt != 0 {
		L = bt
		goto h
	}
	gP = m.G26
	ck = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < ck {
		goto bi
	}
	gQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(gQ))) = ck + 1
bi:
	cl = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	L = cl
	goto h
a7:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	bt = aV
	goto S
aZ:
	cm = av + 8549
	goto a0
a1:
	cn = 3
	goto a2
a3:
	gZ = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	x = gZ
	goto a4
a5:
	g0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[14])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cr == 0 {
		goto bk
	}
	g2 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	N = g2
bl:
	cs = 439
	bx = 0
	if N == bx {
		bY = x
		bZ = bx
		b0 = cs
		goto G
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if cv == 0 {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto T
	}
	g4 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	e = g4
U:
	if e == 0 {
		ag = x
		ah = N
		ai = bx
		aj = cs
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g8 = m.G25
	if aw != g8 {
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g9 = m.G25
	if cB != g9 {
		goto bn
	}
	kO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_eq(kO, kP) != 0 {
		goto d
	}
	g = 1
a:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if g == 0 {
		goto bo
	}
	hQ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[15])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c2 {
		w = b
		Z = bN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c2 + 1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[15])))
	w = b
	Z = hS
	goto k
bk:
	g3 = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	N = g3
	goto bl
f:
	gb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gb {
		k = H
		l = I
		n = J
		o = K
		goto b
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gc
	if gc != 0 {
		k = H
		l = I
		n = J
		o = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = H
	l = I
	n = J
	o = K
	goto b
r:
	if aJ == 0 {
		k = aK
		l = aL
		n = aM
		o = aN
		goto b
	}
	G = aJ
	H = aK
	I = aL
	J = aM
	K = aN
	goto f
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f9 {
		aJ = p
		aK = b
		aL = r
		aM = s
		aN = h
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ga
	if ga != 0 {
		aJ = p
		aK = b
		aL = r
		aM = s
		aN = h
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aJ = p
	aK = b
	aL = r
	aM = s
	aN = h
	goto r
s:
	if aG == 0 {
		aJ = aF
		aK = b
		aL = aH
		aM = aI
		aN = h
		goto r
	}
	p = aF
	q = aG
	r = aH
	s = aI
	goto c
Y:
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aF = a8
	aG = a9
	aH = ba
	aI = bb
	goto s
e:
	a7 = ag
	a8 = 0
	a9 = ah
	ba = ai
	bb = aj
	goto Y
G:
	ag = bY
	ah = 0
	ai = bZ
	aj = b0
	goto e
T:
	if cu == 0 {
		goto bp
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if g5 != 0 {
		g6 = Fn1275(m, x, N)
		a = m.M
		e = g6
		goto U
	}
bp:
	g7 = Fn1276(m, x, N)
	a = m.M
	e = g7
	goto U
H:
	G = e
	H = b
	I = 0
	J = 439
	K = h
	goto f
I:
	g = base.B2i32(bM != 0)
	goto a
d:
	g = 0
	goto a
bq:
	hO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bM = hO - hP
	goto I
g:
	cZ = 0
	if cZ <= aa {
		g = aa
		goto a
	}
	G = e
	H = b
	I = cZ
	J = 439
	K = h
	goto f
J:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aa = bL
	goto g
i:
	Q = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if Q == 0 {
		goto H
	}
	hJ = m.G26
	if Q == hJ {
		goto Z
	}
	hK = m.G14
	if Q == hK {
		goto Z
	}
	hL = m.G5
	if Q != hL {
		goto br
	}
Z:
	hM = m.G26
	aZ = base.B2i32(Q == hM)
bs:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		aa = aZ
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		aa = aZ
		goto g
	}
	bK = Q
	bL = aZ
	goto J
bm:
	hh = m.G27
	if aw != hh {
		goto bt
	}
	if e == f {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hi = m.G27
	if cG != hi {
		goto bu
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX != bB {
		goto bv
	}
	ax = int32(uint32(aX) >> 3)
bw:
	if ax != 0 {
		goto bx
	}
	g = 0
	goto a
bn:
	ha = m.G27
	if cB != ha {
		goto i
	}
	aT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(by) {
		goto by
	}
	cC = 1
	hb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_eq(aT, base.F64_convert_i32_s(hb*(cC-by&3))) != 0 {
		goto d
	}
	g = cC
	goto a
by:
	bz = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aT)<<1) {
		g = bz
		goto a
	}
	cD = by & 3
	if base.F64_ge(aT, float64(0)) == 0 {
		goto bz
	}
	bA = 1
	if uint32(bA) < uint32(cD) {
		g = bA
		goto a
	}
	if base.F64_lt(aT, float64(1.073741824e+09)) != 0 {
		g = bA
		goto a
	}
bA:
	O = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if O == 0 {
		goto H
	}
	hc = m.G26
	if O == hc {
		goto aa
	}
	hd = m.G14
	if O == hd {
		goto aa
	}
	he = m.G5
	if O != he {
		goto bB
	}
aa:
	hf = m.G26
	aW = base.B2i32(O == hf)
bC:
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		aa = aW
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF == 0 {
		bK = O
		bL = aW
		goto J
	}
	aa = aW
	goto g
bz:
	if cD == 0 {
		g = bz
		goto a
	}
	if base.F64_gt(aT, float64(-1.073741824e+09)) != 0 {
		g = bz
		goto a
	}
	goto bA
bB:
	hg = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	aW = hg
	goto bC
bt:
	hs = m.G33
	if aw != hs {
		goto bD
	}
	if e == f {
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = m.G33
	if ht != hu {
		goto i
	}
	hv = m.Env.PyUnicode_Equal(m, e, f)
	a = m.M
	g = base.B2i32(hv == 0)
	goto a
bu:
	hl = m.G25
	if cG != hl {
		goto i
	}
	aU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bG) {
		goto bE
	}
	cO = 1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_eq(aU, base.F64_convert_i32_s(hm*(cO-bG&3))) != 0 {
		goto d
	}
	g = cO
	goto a
bv:
	cH = 3
	cI = aX & cH
	if cI != bB&cH {
		g = 1
		goto a
	}
	cJ = 1
	cK = 3
	cL = int32(uint32(aX) >> (uint(cK) % 32))
	if base.B2i32(cL-int32(uint32(bB)>>(uint(cK)%32)) != 0)&base.B2i32(cI != cJ) != 0 {
		g = cJ
		goto a
	}
	ax = cL
	goto bw
bx:
	if ax == 1 {
		goto bq
	}
	cM = ax<<2 + 8
	bC = ax
	bD = e + cM
	bE = f + cM
bF:
	hj = *(*int32)(unsafe.Add(a, uint32(bD)))
	hk = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = hj - hk
	if uint32(bC) < 2 {
		bM = bF
		goto I
	}
	cN = -4
	if bF == 0 {
		bC = bC + -1
		bD = bD + cN
		bE = bE + cN
		goto bF
	}
	bM = bF
	goto I
bE:
	bH = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aU)<<1) {
		g = bH
		goto a
	}
	cP = bG & 3
	if base.F64_ge(aU, float64(0)) == 0 {
		goto bG
	}
	bI = 1
	if uint32(bI) < uint32(cP) {
		g = bI
		goto a
	}
	if base.F64_lt(aU, float64(1.073741824e+09)) != 0 {
		g = bI
		goto a
	}
bH:
	P = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if P == 0 {
		goto H
	}
	hn = m.G26
	if P == hn {
		goto ab
	}
	ho = m.G14
	if P == ho {
		goto ab
	}
	hp = m.G5
	if P != hp {
		goto bI
	}
ab:
	hq = m.G26
	aY = base.B2i32(P == hq)
bJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cQ {
		aa = aY
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	if cR == 0 {
		bK = P
		bL = aY
		goto J
	}
	aa = aY
	goto g
bG:
	if cP == 0 {
		g = bH
		goto a
	}
	if base.F64_gt(aU, float64(-1.073741824e+09)) != 0 {
		g = bH
		goto a
	}
	goto bH
bI:
	hr = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	aY = hr
	goto bJ
bD:
	hw = m.G42
	if aw != hw {
		goto bK
	}
	if e == f {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hx = m.G42
	if cS != hx {
		goto bL
	}
	cT = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bJ != hy {
		g = cT
		goto a
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if hz != hA {
		g = cT
		goto a
	}
	cU = 1
	if bJ == cU {
		goto d
	}
	cV = 16
	hB = m.Env.Memcmp(m, e+cV, f+cV, bJ)
	a = m.M
	if hB != 0 {
		g = cU
		goto a
	}
	goto d
bK:
	hE = m.G38
	if aw != hE {
		goto i
	}
	if e == f {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G38
	if cW != hF {
		goto bM
	}
	hG = Fn1298(m, e, f)
	a = m.M
	g = hG
	goto a
bL:
	hC = m.G38
	if cS != hC {
		goto i
	}
	hD = Fn1297(m, e, f)
	a = m.M
	g = hD
	goto a
bM:
	hH = m.G42
	if cW != hH {
		goto i
	}
	hI = Fn1299(m, e, f)
	a = m.M
	g = hI
	goto a
br:
	hN = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	aZ = hN
	goto bs
bo:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		k = b
		l = 0
		n = 442
		o = h
		goto b
	}
	hT = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[15])))
	c3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c3 {
		c4 = bO
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c3 + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[15])))
	c4 = hV
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c4
	hX = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[14])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if c6 == 0 {
		goto bO
	}
	hZ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	t = hZ
bP:
	if t != 0 {
		goto bQ
	}
	k = b
	l = d
	n = 444
	o = h
	goto b
bO:
	h0 = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	t = h0
	goto bP
bQ:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h1 = m.G27
	h2 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[16])))
	if c7 != h1 {
		goto bR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bP&1 == 0 {
		goto bS
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		ab = al
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c8 + 1
	ab = al
ac:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	ic = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[14])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if dg == 0 {
		goto bT
	}
	ie = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, c, df, ab)
	a = m.M
	dh = ie
bU:
	di = 0
	if di <= dh {
		goto bV
	}
	p = di
	q = ab
	r = d
	s = 444
	goto c
l:
	if am != 0 {
		ab = am
		goto ac
	}
	G = t
	H = b
	I = d
	J = 444
	K = h
	goto f
bW:
	db = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c9 != 0 {
		goto bX
	}
	dc = db
bY:
	ib = m.Env.PyLong_FromLong(m, dc+1)
	a = m.M
	am = ib
	goto l
bR:
	h8 = m.G25
	if c7 != h8 {
		goto bZ
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(t)+8))
	h9 = m.Env.PyFloat_FromDouble(m, base.F64_add(kQ, float64(1)))
	a = m.M
	am = h9
	goto l
bS:
	c9 = bP & 2
	da = int32(uint32(bP) >> 3)
	if da == 1 {
		goto bW
	}
	if da != 2 {
		goto b0
	}
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	b3 = gA<<30 | gB
	if c9 != 0 {
		goto b1
	}
	b4 = b3
b2:
	h3 = m.Env.PyLong_FromLongLong(m, b4+1)
	a = m.M
	am = h3
	goto l
b0:
	h4 = m.G27
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, t, al)
	a = m.M
	am = h7
	goto l
b1:
	b4 = 0 - b3
	goto b2
bZ:
	ia = m.Env.PyNumber_InPlaceAdd(m, t, al)
	a = m.M
	am = ia
	goto l
bX:
	dc = 0 - db
	goto bY
bT:
	ig = m.Env.PyObject_SetAttr(m, c, df, ab)
	a = m.M
	dh = ig
	goto bU
bV:
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	ih = m.G5
	ii = m.G14
	ij = m.G26
	dl = base.B2i32(L == ij)
	an = 0
m:
	ik = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[14])))
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dn == 0 {
		goto b3
	}
	im = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	F = im
b4:
	if F != 0 {
		goto b5
	}
	k = b
	l = d
	n = 445
	o = h
	goto b
b3:
	in = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	F = in
	goto b4
b5:
	io = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[13])))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dp == 0 {
		goto b6
	}
	iq = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	ak = iq
b7:
	a0 = 445
	bQ = 0
	if ak == bQ {
		p = bQ
		q = F
		r = d
		s = a0
		goto c
	}
	dq = m.Env.PyObject_Size(m, ak)
	a = m.M
	if dq != -1 {
		goto b8
	}
	p = ak
	q = F
	r = d
	s = a0
	goto c
b6:
	ir = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	ak = ir
	goto b7
b8:
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		goto af
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	ao = m.Env.PyLong_FromSsize_t(m, dq)
	a = m.M
	if ao == 0 {
		p = bQ
		q = F
		r = d
		s = a0
		goto c
	}
	dt = Fn1263(m, F, ao)
	a = m.M
	if !(0 <= dt) {
		p = ao
		q = F
		r = d
		s = a0
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ah:
	if dt == 0 {
		goto t
	}
	is = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[13])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if an == 0 {
		goto b9
	}
	if a2 == 0 {
		goto ca
	}
	iu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	y = iu
cb:
	if y != 0 {
		goto cc
	}
	k = b
	l = d
	n = 447
	o = h
	goto b
ai:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	an = f6
	goto m
j:
	ks = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[14])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fR == 0 {
		goto cd
	}
	ku = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, fQ)
	a = m.M
	v = ku
ce:
	if v != 0 {
		goto cf
	}
	k = b
	l = d
	n = 459
	o = h
	goto b
aj:
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	ae = 0
	goto j
ak:
	fM = 0
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fN {
		ae = fM
		goto j
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fO
	if fO != 0 {
		ae = fM
		goto j
	}
	fP = z
	goto aj
t:
	ft = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[17])))
	bU = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[18])))
	ki = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kh, bU, ki)
	a = m.M
	if aD == 0 {
		goto cg
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fu {
		X = aD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu + 1
	X = aD
al:
	km = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[19])))
	kn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fy == 0 {
		goto ch
	}
	ko = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, X, fx)
	a = m.M
	Y = ko
ci:
	if Y != 0 {
		goto cj
	}
	p = 0
	q = X
	r = d
	s = 461
	goto c
b9:
	if a2 == 0 {
		goto ck
	}
	iG = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	A = iG
cl:
	if A != 0 {
		goto cm
	}
	k = b
	l = d
	n = 449
	o = h
	goto b
ca:
	iv = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	y = iv
	goto cb
cc:
	iw = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[14])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dz == 0 {
		goto cn
	}
	iy = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	R = iy
co:
	if R != 0 {
		goto cp
	}
	G = y
	H = b
	I = d
	J = 447
	K = h
	goto f
cn:
	iz = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	R = iz
	goto co
cp:
	dA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto am
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto am
	}
	iA = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, y, R)
	a = m.M
	z = iA
an:
	if z != 0 {
		goto cq
	}
	p = y
	q = R
	r = d
	s = 447
	goto c
am:
	if dB == 0 {
		goto cr
	}
	iB = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if iB != 0 {
		iC = Fn1275(m, y, R)
		a = m.M
		z = iC
		goto an
	}
cr:
	iD = Fn1276(m, y, R)
	a = m.M
	z = iD
	goto an
cq:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto ap
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI <= a3 {
		goto aq
	}
	if a3 <= dI>>1 {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + 1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iE+a3<<2))) = z
	goto ak
aq:
	iF = m.Env.PyList_Append(m, d, z)
	a = m.M
	if iF != -1 {
		goto ak
	}
	ag = z
	ah = 0
	ai = d
	aj = 447
	goto e
ck:
	iH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	A = iH
	goto cl
cm:
	iI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[14])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dL == 0 {
		goto ct
	}
	iK = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	S = iK
cu:
	dM = 449
	if S == 0 {
		bY = A
		bZ = d
		b0 = dM
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+52))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+56))
	if dP == 0 {
		goto ar
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if dQ == 0 {
		goto ar
	}
	iM = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	ac = iM
as:
	if ac == 0 {
		ag = A
		ah = S
		ai = d
		aj = dM
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	dV = m.Env.PySequence_Contains(m, gW, ac)
	a = m.M
	if 0 <= dV {
		goto cv
	}
	G = ac
	H = b
	I = d
	J = 449
	K = h
	goto f
ct:
	iL = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	S = iL
	goto cu
ar:
	if dO == 0 {
		goto cw
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	if iN != 0 {
		iO = Fn1275(m, A, S)
		a = m.M
		ac = iO
		goto as
	}
cw:
	iP = Fn1276(m, A, S)
	a = m.M
	ac = iP
	goto as
cv:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	if dV != 1 {
		goto cx
	}
	iQ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[14])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dZ == 0 {
		goto cy
	}
	iS = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	u = iS
cz:
	if u != 0 {
		goto cA
	}
	k = b
	l = d
	n = 450
	o = h
	goto b
K:
	fl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fl {
		goto aw
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fm
	if fm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	kd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[14])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ke)+76))
	if fo == 0 {
		goto cB
	}
	kf = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, ad)
	a = m.M
	fp = kf
cC:
	fq = 0
	if fq <= fp {
		goto cD
	}
	p = fq
	q = ad
	r = d
	s = 450
	goto c
n:
	if aq != 0 {
		ad = aq
		goto K
	}
	G = u
	H = b
	I = d
	J = 450
	K = h
	goto f
ax:
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		an = 0
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	fk = 0
	if fj != 0 {
		an = fk
		goto m
	}
	f5 = U
	f6 = fk
	goto ai
ay:
	jz = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[13])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eD == 0 {
		goto cE
	}
	jB = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, eC)
	a = m.M
	C = jB
cF:
	if C != 0 {
		goto cG
	}
	k = b
	l = d
	n = 455
	o = h
	goto b
u:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if a4 == 0 {
		goto ay
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ew + 1
cH:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, jw, b+64, int32(-2147483647), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if U != 0 {
		goto cI
	}
	k = b
	l = d
	n = 453
	o = h
	goto b
cJ:
	es = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d2 != 0 {
		goto cK
	}
	et = es
cL:
	ju = m.Env.PyLong_FromLong(m, et+1)
	a = m.M
	aq = ju
	goto n
cx:
	if dl|(base.B2i32(L == ii)|base.B2i32(L == ih)) != 0 {
		d5 = dl
		goto aB
	}
	d4 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= d4 {
		d5 = d4
		goto aB
	}
	k = b
	l = d
	n = 452
	o = h
	goto b
cy:
	iT = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	u = iT
	goto cz
cA:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iU = m.G27
	iV = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[16])))
	if d0 != iU {
		goto cM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bR&1 == 0 {
		goto cN
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		ad = ap
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d1 + 1
	ad = ap
	goto K
cM:
	i1 = m.G25
	if d0 != i1 {
		goto cO
	}
	kR = *(*float64)(unsafe.Add(a, uint32(u)+8))
	i2 = m.Env.PyFloat_FromDouble(m, base.F64_add(kR, float64(1)))
	a = m.M
	aq = i2
	goto n
cN:
	d2 = bR & 2
	d3 = int32(uint32(bR) >> 3)
	if d3 == 1 {
		goto cJ
	}
	if d3 != 2 {
		goto cP
	}
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	b5 = gC<<30 | gD
	if d2 != 0 {
		goto cQ
	}
	b6 = b5
cR:
	iW = m.Env.PyLong_FromLongLong(m, b6+1)
	a = m.M
	aq = iW
	goto n
cP:
	iX = m.G27
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+48))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, u, ap)
	a = m.M
	aq = i0
	goto n
cQ:
	b6 = 0 - b5
	goto cR
cO:
	i3 = m.Env.PyNumber_InPlaceAdd(m, u, ap)
	a = m.M
	aq = i3
	goto n
aB:
	if d5 == 0 {
		goto ay
	}
	i4 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[13])))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if d7 == 0 {
		goto cS
	}
	i6 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	B = i6
cT:
	if B != 0 {
		goto cU
	}
	k = b
	l = d
	n = 452
	o = h
	goto b
cS:
	i7 = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	B = i7
	goto cT
cU:
	i8 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[14])))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if d9 == 0 {
		goto cV
	}
	ja = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	T = ja
cW:
	ea = 452
	if T != 0 {
		goto cX
	}
	p = 0
	q = B
	r = d
	s = ea
	goto c
cV:
	jb = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	T = jb
	goto cW
cX:
	eb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto aC
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto aC
	}
	jc = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, B, T)
	a = m.M
	i = jc
aD:
	if i == 0 {
		p = T
		q = B
		r = d
		s = ea
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	ej = 1
	jg = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[21])))
	if i == ek {
		a4 = ej
		goto u
	}
	jh = m.G5
	if i == jh {
		goto aG
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jj = m.G33
	if ji != jj {
		goto cY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jk != 1 {
		goto aG
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = ay & 32
	el = int32(uint32(ay)>>2) & 7
	if el == 1 {
		goto cZ
	}
	if el != 2 {
		goto c0
	}
	if bS == 0 {
		goto c1
	}
	if ay&64 != 0 {
		goto c2
	}
	em = 28
c3:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(i+em))))
	az = jl
v:
	if az == 40 {
		a4 = ej
		goto u
	}
aG:
	a4 = 0
	goto u
aC:
	if ec == 0 {
		goto c4
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if jd != 0 {
		je = Fn1275(m, B, T)
		a = m.M
		i = je
		goto aD
	}
c4:
	jf = Fn1276(m, B, T)
	a = m.M
	i = jf
	goto aD
cY:
	eq = 0
	jt = m.Env.PyObject_RichCompare(m, i, ek, int32(2))
	a = m.M
	er = Fn1252(m, jt)
	a = m.M
	if eq <= er {
		a4 = er
		goto u
	}
	ag = i
	ah = eq
	ai = d
	aj = 452
	goto e
c0:
	if bS == 0 {
		goto c5
	}
	if ay&64 != 0 {
		goto c6
	}
	eo = 28
c7:
	ep = i + eo
c8:
	js = *(*int32)(unsafe.Add(a, uint32(ep)))
	az = js
	goto v
c1:
	jp = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	az = jq
	goto v
cZ:
	if bS == 0 {
		goto c9
	}
	if ay&64 != 0 {
		goto da
	}
	en = 28
db:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(i+en))))
	az = jm
	goto v
c2:
	em = 20
	goto c3
c9:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	az = jo
	goto v
da:
	en = 20
	goto db
c5:
	jr = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ep = jr
	goto c8
c6:
	eo = 20
	goto c7
cK:
	et = 0 - es
	goto cL
cI:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eA <= a5 {
		goto aH
	}
	if a5 <= eA>>1 {
		goto aH
	}
	eB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eB {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eB + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	jx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jx+a5<<2))) = U
	goto ax
aH:
	jy = m.Env.PyList_Append(m, d, U)
	a = m.M
	if jy != -1 {
		goto ax
	}
	ag = U
	ah = 0
	ai = d
	aj = 453
	goto e
cE:
	jC = m.Env.PyObject_GetAttr(m, c, eC)
	a = m.M
	C = jC
	goto cF
cG:
	jD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[14])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eF == 0 {
		goto dd
	}
	jF = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	V = jF
de:
	eG = 455
	if V == 0 {
		bY = C
		bZ = d
		b0 = eG
		goto G
	}
	eH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+52))
	eJ = *(*int32)(unsafe.Add(a, uint32(eH)+56))
	if eJ == 0 {
		goto aI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto aI
	}
	jH = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, C, V)
	a = m.M
	j = jH
aJ:
	if j != 0 {
		goto df
	}
	a7 = C
	a8 = V
	a9 = 0
	ba = d
	bb = eG
	goto Y
dd:
	jG = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	V = jG
	goto de
aI:
	if eI == 0 {
		goto dg
	}
	jI = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	if jI != 0 {
		jJ = Fn1275(m, C, V)
		a = m.M
		j = jJ
		goto aJ
	}
dg:
	jK = Fn1276(m, C, V)
	a = m.M
	j = jK
	goto aJ
df:
	eL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	eP = 1
	jL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[22])))
	if j == eQ {
		aC = eP
		goto w
	}
	jM = m.G5
	if j != jM {
		goto dh
	}
	aC = 0
w:
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aM:
	if aC != 0 {
		ae = 1
		goto j
	}
	jZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[13])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if e1 == 0 {
		goto di
	}
	j1 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	D = j1
dj:
	if D != 0 {
		goto dk
	}
	k = b
	l = d
	n = 458
	o = h
	goto b
dh:
	jN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jO = m.G33
	if jN != jO {
		goto dl
	}
	jP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jP != 1 {
		goto dm
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bT = aA & 32
	eR = int32(uint32(aA)>>2) & 7
	if eR == 1 {
		goto dn
	}
	if eR != 2 {
		goto do
	}
	if bT == 0 {
		goto dp
	}
	if aA&64 != 0 {
		goto dq
	}
	eS = 28
dr:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(j+eS))))
	aB = jQ
x:
	if aB == 92 {
		aC = eP
		goto w
	}
dm:
	aC = 0
	goto w
dl:
	eW = 0
	jY = m.Env.PyObject_RichCompare(m, j, eQ, int32(2))
	a = m.M
	eX = Fn1252(m, jY)
	a = m.M
	if eX < eW {
		aF = eW
		aG = j
		aH = d
		aI = 455
		goto s
	}
	aC = eX
	goto w
do:
	if bT == 0 {
		goto ds
	}
	if aA&64 != 0 {
		goto dt
	}
	eU = 28
du:
	eV = j + eU
dv:
	jX = *(*int32)(unsafe.Add(a, uint32(eV)))
	aB = jX
	goto x
dp:
	jU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	aB = jV
	goto x
dn:
	if bT == 0 {
		goto dw
	}
	if aA&64 != 0 {
		goto dx
	}
	eT = 28
dy:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(j+eT))))
	aB = jR
	goto x
dq:
	eS = 20
	goto dr
dw:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	aB = jT
	goto x
dx:
	eT = 20
	goto dy
ds:
	jW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eV = jW
	goto dv
dt:
	eU = 20
	goto du
di:
	j2 = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	D = j2
	goto dj
dk:
	j3 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[14])))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e3 == 0 {
		goto dz
	}
	j5 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	W = j5
dA:
	e4 = 458
	if W != 0 {
		goto dB
	}
	p = 0
	q = D
	r = d
	s = e4
	goto c
dz:
	j6 = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	W = j6
	goto dA
dB:
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+52))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+56))
	if e7 == 0 {
		goto aN
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if e8 == 0 {
		goto aN
	}
	j7 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	E = j7
aO:
	if E == 0 {
		p = W
		q = D
		r = d
		s = e4
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e9 {
		goto aP
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	if fa != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fd <= a6 {
		goto aR
	}
	if a6 <= fd>>1 {
		goto aR
	}
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fe + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6 + 1
	kb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+a6<<2))) = E
dD:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fg {
		ae = ff
		goto j
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fh
	if fh == 0 {
		fP = E
		goto aj
	}
	ae = ff
	goto j
aN:
	if e6 == 0 {
		goto dE
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	if j8 != 0 {
		j9 = Fn1275(m, D, W)
		a = m.M
		E = j9
		goto aO
	}
dE:
	ka = Fn1276(m, D, W)
	a = m.M
	E = ka
	goto aO
aR:
	kc = m.Env.PyList_Append(m, d, E)
	a = m.M
	if kc != -1 {
		goto dD
	}
	ag = E
	ah = 0
	ai = d
	aj = 458
	goto e
cB:
	kg = m.Env.PyObject_SetAttr(m, c, fn, ad)
	a = m.M
	fp = kg
	goto cC
cD:
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fr {
		goto t
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fs
	if fs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto t
L:
	k = b
	l = d
	n = 461
	o = h
	goto b
cg:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto dF
	}
	kj = m.G20
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, fv, kk)
	a = m.M
	if kl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	fw = Fn1199(m, bU)
	a = m.M
	if fw == 0 {
		goto L
	}
	X = fw
	goto al
ch:
	kp = m.Env.PyObject_GetAttr(m, X, fx)
	a = m.M
	Y = kp
	goto ci
cj:
	fz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fz {
		goto aS
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fA
	if fA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	kq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kr = m.G32
	if kq == kr {
		goto dG
	}
	aE = Y
	ar = 0
	fF = -2147483647
	fG = b + 68
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	fH = Fn1200(m, aE, fG, fF)
	a = m.M
	if ar == 0 {
		goto M
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto M
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	if fH == 0 {
		goto L
	}
	aO = b
	aP = d
	aQ = fH
	goto a6
dG:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fB + 1
dI:
	fC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fC {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fC + 1
dJ:
	fD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fD {
		goto aU
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fE
	if fE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aU:
	aE = bV
	ar = bW
	fF = 2
	fG = b + 64
	goto dH
cd:
	kv = m.Env.PyObject_GetAttr(m, c, fQ)
	a = m.M
	v = kv
	goto ce
cf:
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kw = m.G27
	kx = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[16])))
	if fS != kw {
		goto dK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bX&1 == 0 {
		goto dL
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fT {
		af = as
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fT + 1
	af = as
aV:
	fY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fY {
		goto aW
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fZ
	if fZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	kH = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[14])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if f1 == 0 {
		goto dM
	}
	kJ = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, c, f0, af)
	a = m.M
	f2 = kJ
dN:
	if 0 <= f2 {
		goto dO
	}
	G = af
	H = b
	I = d
	J = 459
	K = h
	goto f
o:
	if at != 0 {
		af = at
		goto aV
	}
	ag = v
	ah = 0
	ai = d
	aj = 459
	goto e
dP:
	fW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if fU != 0 {
		goto dQ
	}
	fX = fW
dR:
	kG = m.Env.PyLong_FromLong(m, fX+1)
	a = m.M
	at = kG
	goto o
dK:
	kD = m.G25
	if fS != kD {
		goto dS
	}
	kS = *(*float64)(unsafe.Add(a, uint32(v)+8))
	kE = m.Env.PyFloat_FromDouble(m, base.F64_add(kS, float64(1)))
	a = m.M
	at = kE
	goto o
dL:
	fU = bX & 2
	fV = int32(uint32(bX) >> 3)
	if fV == 1 {
		goto dP
	}
	if fV != 2 {
		goto dT
	}
	gE = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	b7 = gE<<30 | gF
	if fU != 0 {
		goto dU
	}
	b8 = b7
dV:
	ky = m.Env.PyLong_FromLongLong(m, b8+1)
	a = m.M
	at = ky
	goto o
dT:
	kz = m.G27
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, v, as)
	a = m.M
	at = kC
	goto o
dU:
	b8 = 0 - b7
	goto dV
dS:
	kF = m.Env.PyNumber_InPlaceAdd(m, v, as)
	a = m.M
	at = kF
	goto o
dQ:
	fX = 0 - fW
	goto dR
dM:
	kK = m.Env.PyObject_SetAttr(m, c, f0, af)
	a = m.M
	f2 = kK
	goto dN
dO:
	f3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f3 {
		an = ae
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f4
	if f4 != 0 {
		an = ae
		goto m
	}
	f5 = af
	f6 = ae
	goto ai
}
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, hP, b, c, hQ, hR, da, hS, hT, hU, hV, bC, db, hW, hX, hY int32
	var dc, hZ, h0, V, h1, h2, bD, bE, dd, de, df, dg, aZ, bd, dh, di int32
	var h3, dj, B, dk, dl, dm, dn, h4, do, dp, aB, h5, dq, dr, ds, aj int32
	var dt, h6, du, dv, aC, dw, dx, dy, bF, h7, dz, aD, h8, bG, bH, dA int32
	var dB, dC, dD, a0, be, dE, dF, cl, a1, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, h9, bI, dO, dP, cm, cn, dQ, co, bf, H, dR, dS, dT, ia, cp int32
	var aE, ib, dU, cq, dV, cr, dW, ic, K, L, N, id, bJ, dX, ie, ig int32
	var ih, dY, ii, ij, W, ik, il, a2, bg, dZ, d0, cs, ct, d1, d2, bK int32
	var ak, aF, bL, im, d3, aG, d4, d5, d6, d7, d8, in, d9, ea, aH, io int32
	var eb, ec, ed, al, ip, ee, ef, aI, eg, eh, ei, bM, iq, aJ, ej, ir int32
	var bN, cu, ek, el, em, en, bh, a3, eo, ep, cv, a4, eq, er, es, et int32
	var eu, ev, ew, ex, is, it, bO, ey, ez, cw, cx, cy, cz, cA, cB, eA int32
	var am, bi, u, v, w, x, y, eB, eC, iu, cC, aK, iv, eD, cD, eE int32
	var cE, eF, iw, C, D, E, eG, ix, iy, iz, iA, eH, iB, iC, iD, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, iE, eS, bP, cF, eT, iF, cG int32
	var X, bj, I, iG, iH, iI, iJ, iK, iL, iM, eU, eV, eW, eX, iN, eY int32
	var eZ, e0, bk, iO, iP, iQ, iR, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var bl, bm, bn, bo, bp, bq, br, bs, fa, fb, fc, fd, fe, ff, iS, iT int32
	var cH, iU, cI, cJ, fg, cK, cL, cM, cN, cO, fh, cP, cQ, cR, cS, fi int32
	var fj, iV, iW, aL, aM, aN, aO, aP, fk, fl, iX, iY, iZ, i0, fm, i1 int32
	var cT, cU, cV, fn, fo, fp, i2, i3, a5, aQ, fq, fr, i4, i5, bt, cW int32
	var fs, ft, fu, cX, fv, i6, cY, Y, bu, aR, i7, i8, i9, ja, bv, jb int32
	var fw, jc, jd, je, jf, jg, jh, ji, jj, jk, i, j, k, l, n, o int32
	var r, p, J, jl, jm, jn, fx, jo, jp, jq, bw, bx, fy, fz, fA, fB int32
	var fC, fD, fE, jr, fF, fG, fH, bQ, fI, fJ, js, fK, fL, fM, fN, jt int32
	var ju, fO, cZ, fP, fQ, jv, jw, fR, jx, S, an, by, ao, ap, aq, ar int32
	var a6, as, jy, jz, jA, jB, jC, c0, fS, fT, jD, jE, jF, jG, c1, Z int32
	var a7, aa, ab, ac, ad, ae, fU, bR, fV, fW, fX, fY, fZ, f0, bS, f1 int32
	var f2, f3, bT, f4, f5, f6, bU, f7, f8, f9, bV, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, O, P, Q, R, F, jH, gn, jI int32
	var gp, jJ, jK, jL, gq, jM, jN, jO, jP, aS, gr, gs, gt, gu, gv, gw int32
	var jQ, bW, gx, gy, c2, c3, bX, bY, bZ, b0, gz, f, d, g, h, b1 int32
	var gA, gB, b2, gC, gD, b3, gE, gF, gG, jR, jS, jT, a8, jU, gH, jV int32
	var jW, jX, gI, jY, jZ, j0, j1, aT, gJ, gK, gL, gM, gN, gO, gP, j2 int32
	var gQ, j3, gR, j4, j5, T, bz, a9, at, au, j6, j7, j8, j9, ka, c4 int32
	var gS, gT, kb, kc, kd, ke, c5, af, U, ag, ba, ah, ai, gU, b4, gV int32
	var gW, gX, gY, b5, gZ, g0, b6, g1, g2, g3, b7, g4, g5, g6, b8, g7 int32
	var g8, g9, b9, ha, hb, hc, hd, he, hf, hg, av, aw, ax, ay, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, z, az, A, aU, G, kf int32
	var ht, kg, hu, kh, ki, kj, hv, kk, kl, km, kn, aV, hw, hx, hy, hz int32
	var hA, hB, hC, ko, ca, hD, hE, cb, c6, cc, c7, hF, bb, aW, hG, hH int32
	var kp, q, s, e, t, cd, hI, hJ, ce, hK, hL, cf, hM, hN, kq, hO int32
	var bA, cg, aA, kr, ch, aX, aY int32
	var c8, ci, cj, bB, c9, ck int64
	_, _, _ = hY, ih, jk
	bc = 0
	hP = m.G0
	b = hP - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hQ {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	case 8:
		goto a5
	default:
		aX = b
		aY = bc
	}
g:
	m.G0 = aX + 64
	return aY
af:
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = bv
	m.Env.PyObject_GC_Track(m, ch)
	a = m.M
	aX = b
	aY = ch
	goto g
d:
	kr = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	aX = aA
	aY = kr
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(bA)+56)) = -1
	Fn6268(m, bA)
	a = m.M
	aA = cg
	goto d
a:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if cd == 0 {
		goto q
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hI {
		goto q
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hJ
	if hJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if ce == 0 {
		goto r
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hK {
		goto r
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hL
	if hL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
r:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if cf == 0 {
		goto s
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hM {
		goto s
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hN
	if hN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
s:
	kq = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if kq == 0 {
		bA = q
		cg = e
		goto o
	}
	Fn6696(m, 1)
	a = m.M
	hO = m.G1
	Fn6255(m, hO+51003, t, hO+2714)
	a = m.M
	bA = q
	cg = e
	goto o
j:
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW)+60)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < hH {
		bA = bb
		cg = aW
		goto o
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = hH + 1
	bA = bb
	cg = aW
	goto o
ag:
	if 1073741823 < c7 {
		bb = cb
		aW = cc
		goto j
	}
	hF = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hF
	if hF != 0 {
		bb = cb
		aW = cc
		goto j
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bb = cb
	aW = cc
	goto j
e:
	if G == 0 {
		bb = z
		aW = A
		goto j
	}
	kf = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[23])))
	kg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(kg)+64))
	if hu != 0 {
		goto a6
	}
	kh = m.Env.PyObject_Call(m, G, ht, int32(0))
	a = m.M
	aV = kh
ah:
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto ai
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	hy = 286
	if aV == 0 {
		q = z
		s = az
		e = A
		t = hy
		goto a
	}
	hz = Fn6701(m, z, aV, A+60)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hA {
		goto aj
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hB
	if hB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aj:
	if hz == 1 {
		goto a7
	}
	if hz != 0 {
		q = z
		s = az
		e = A
		t = hy
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(A)+60))
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = 0
	ko = *(*int32)(unsafe.Add(a, uint32(hC)))
	cb = z
	c6 = hC
	cc = A
	c7 = ko
	goto ag
ak:
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
	z = hn
	az = ho
	A = hp
	aU = hq
	G = hr
	goto e
k:
	if ax == 0 {
		goto t
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hh {
		goto t
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hi
	if hi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hj {
		goto u
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hk
	if hk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	if ay == 0 {
		z = l0
		az = l1
		A = b
		aU = c
		G = aw
		goto e
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hl {
		z = l0
		az = l1
		A = b
		aU = c
		G = aw
		goto e
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hm
	if hm != 0 {
		z = l0
		az = l1
		A = b
		aU = c
		G = aw
		goto e
	}
	hn = l0
	ho = l1
	hp = b
	hq = c
	hr = aw
	hs = ay
	goto ak
a8:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b6 == 0 {
		goto v
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g1 {
		goto v
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g2
	if g2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
v:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g3
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b7 == g3 {
		goto w
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g4 {
		goto w
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g5
	if g5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
w:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b8 == g6 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
x:
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = bz
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ha
	if b9 == ha {
		goto y
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hb {
		goto y
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hc
	if hc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
y:
	if at == 0 {
		goto z
	}
	hd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hd {
		goto z
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = he
	if he != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	if au == 0 {
		z = l0
		az = l1
		A = b
		aU = c
		G = a9
		goto e
	}
	hf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hf {
		z = l0
		az = l1
		A = b
		aU = c
		G = a9
		goto e
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hg
	if hg != 0 {
		z = l0
		az = l1
		A = b
		aU = c
		G = a9
		goto e
	}
	hn = l0
	ho = l1
	hp = b
	hq = c
	hr = a9
	hs = au
	goto ak
h:
	gU = *(*int32)(unsafe.Add(a, uint32(U)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = ba
	if b4 == 0 {
		goto A
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gV {
		goto A
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gW
	if gW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
A:
	if ah == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	b5 = 286
	if ai == 0 {
		q = af
		s = U
		e = ag
		t = b5
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gZ {
		q = af
		s = U
		e = ag
		t = b5
		goto a
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g0
	if g0 != 0 {
		q = af
		s = U
		e = ag
		t = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	q = af
	s = U
	e = ag
	t = b5
	goto a
C:
	j6 = m.G26
	if T == j6 {
		goto al
	}
	j7 = m.G14
	if T == j7 {
		goto al
	}
	j8 = m.G5
	if T != j8 {
		goto a9
	}
al:
	j9 = m.G26
	c4 = base.B2i32(T == j9)
ba:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto am
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gT
	if gT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	if c4 < 0 {
		af = l0
		U = l1
		ag = b
		ba = bz
		ah = at
		ai = au
		goto h
	}
	if c4 != 0 {
		goto a8
	}
	kb = m.Env.PyThreadState_Get(m)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6286(m, kb, kc, kd, ke)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	af = l0
	U = l1
	ag = b
	ba = bz
	ah = at
	ai = au
	goto h
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b1 == 0 {
		goto D
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gA {
		goto D
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gB
	if gB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b2 == 0 {
		goto E
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gC {
		goto E
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gD
	if gD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b3 == 0 {
		goto F
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gE {
		goto F
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gF
	if gF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
F:
	gG = m.G1
	Fn6255(m, gG+50963, 287, gG+2714)
	a = m.M
	Fn6697(m, l1, b+52, b+48, b+56)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jT
	a8 = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if a8 == 0 {
		af = l0
		U = l1
		ag = b
		ba = f
		ah = g
		ai = h
		goto h
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(jU)+64))
	if gH != 0 {
		goto bb
	}
	jV = m.Env.PyObject_Call(m, d, a8, int32(0))
	a = m.M
	aT = jV
an:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gJ {
		goto ao
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
	if gK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gL {
		goto ap
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gM
	if gM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ap:
	if aT == 0 {
		af = l0
		U = l1
		ag = b
		ba = f
		ah = g
		ai = h
		goto h
	}
	gN = Fn6701(m, l0, aT, b+60)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if gN == 1 {
		goto bc
	}
	if gN != 0 {
		af = l0
		U = l1
		ag = b
		ba = f
		ah = g
		ai = h
		goto h
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gQ
	T = j2
	bz = f
	a9 = gQ
	at = g
	au = h
	goto C
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if 1073741823 < c3 {
		av = bX
		aw = bY
		ax = bZ
		ay = b0
		goto k
	}
	gz = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gz
	if gz != 0 {
		av = bX
		aw = bY
		ax = bZ
		ay = b0
		goto k
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	av = bX
	aw = bY
	ax = bZ
	ay = b0
	goto k
f:
	if F == 0 {
		av = O
		aw = P
		ax = Q
		ay = R
		goto k
	}
	jH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[23])))
	jI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(jI)+64))
	if gp != 0 {
		goto bd
	}
	jJ = m.Env.PyObject_Call(m, F, gn, int32(0))
	a = m.M
	aS = jJ
as:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto at
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gs
	if gs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if aS == 0 {
		f = O
		d = P
		g = Q
		h = R
		goto b
	}
	gt = Fn6701(m, l0, aS, b+60)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gu {
		goto au
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gv
	if gv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
au:
	if gt == 1 {
		goto be
	}
	if gt != 0 {
		f = O
		d = P
		g = Q
		h = R
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(gw)))
	c2 = gw
	c3 = jQ
	bX = O
	bY = P
	bZ = Q
	b0 = R
	goto ar
av:
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
	O = gh
	P = gi
	Q = gj
	R = gk
	F = gl
	goto f
bf:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == 0 {
		goto G
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = f2
	if f2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
G:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f3
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bT == f3 {
		goto H
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f4 {
		goto H
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f5
	if f5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
H:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f6
	bU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bU == f6 {
		goto I
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f7 {
		goto I
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = f8
	if f8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
I:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = by
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	if bV == ga {
		goto J
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gb {
		goto J
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gc
	if gc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
J:
	if an == 0 {
		goto K
	}
	gd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gd {
		goto K
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ge
	if ge != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	if as == 0 {
		O = ao
		P = ap
		Q = aq
		R = ar
		F = a6
		goto f
	}
	gf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gf {
		O = ao
		P = ap
		Q = aq
		R = ar
		F = a6
		goto f
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gg
	if gg != 0 {
		O = ao
		P = ap
		Q = aq
		R = ar
		F = a6
		goto f
	}
	gh = ao
	gi = ap
	gj = aq
	gk = ar
	gl = a6
	gm = as
	goto av
i:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = a7
	if bR == 0 {
		goto L
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fV {
		goto L
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fW
	if fW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
L:
	if Z == 0 {
		goto M
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto M
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	if ae == 0 {
		f = aa
		d = ab
		g = ac
		h = ad
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fZ {
		f = aa
		d = ab
		g = ac
		h = ad
		goto b
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f0
	if f0 != 0 {
		f = aa
		d = ab
		g = ac
		h = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	f = aa
	d = ab
	g = ac
	h = ad
	goto b
N:
	jy = m.G26
	if S == jy {
		goto aw
	}
	jz = m.G14
	if S == jz {
		goto aw
	}
	jA = m.G5
	if S != jA {
		goto bg
	}
aw:
	jB = m.G26
	c0 = base.B2i32(S == jB)
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fS {
		goto ax
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fT
	if fT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ax:
	if c0 < 0 {
		Z = an
		a7 = by
		aa = ao
		ab = ap
		ac = aq
		ad = ar
		ae = as
		goto i
	}
	if c0 != 0 {
		goto bf
	}
	jD = m.Env.PyThreadState_Get(m)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6286(m, jD, jE, jF, jG)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	Z = an
	a7 = by
	aa = ao
	ab = ap
	ac = aq
	ad = ar
	ae = as
	goto i
bi:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jv
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	jw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jw
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fR
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fR
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	jx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jx
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aA = b
	goto d
bj:
	fG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fG {
		goto ay
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fH
	if fH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bQ == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fI {
		goto O
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fJ
	if fJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	js = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[24])))
	if fK == 0 {
		goto bk
	}
	fL = m.G1
	fM = fK + -1
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[24]))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(fL+958836+fM<<2)+uint32(_consts[25])))
	m.Env.X_Py_NewReference(m, fN)
	a = m.M
	ch = fN
	goto af
c:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6160(m, jl)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6160(m, jm)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6160(m, jn)
	a = m.M
	fx = m.G1
	Fn6255(m, fx+50963, J, fx+2714)
	a = m.M
	Fn6697(m, l1, b+56, b+48, b+52)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jq
	bw = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if bw == 0 {
		Z = i
		a7 = j
		aa = k
		ab = l
		ac = n
		ad = o
		ae = p
		goto i
	}
	bx = Fn6295(m, r, bw, 0)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aA:
	if bx == 0 {
		Z = i
		a7 = j
		aa = k
		ab = l
		ac = n
		ad = o
		ae = p
		goto i
	}
	fC = Fn6701(m, l0, bx, b+60)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fD {
		goto aB
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fE
	if fE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aB:
	if fC == 1 {
		goto bi
	}
	if fC != 0 {
		Z = i
		a7 = j
		aa = k
		ab = l
		ac = n
		ad = o
		ae = p
		goto i
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fF
	S = jr
	an = i
	by = j
	ao = k
	ap = l
	aq = n
	ar = o
	a6 = fF
	as = p
	goto N
aC:
	if fu == 0 {
		goto bl
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fv {
		cY = cX
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fv + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cY = i6
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	aR = cY
bn:
	i7 = m.G5
	if aR != i7 {
		goto bo
	}
	i8 = m.G1
	i9 = m.G16
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	m.Env.PyErr_SetString(m, ja, i8+67162)
	a = m.M
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
P:
	cW = 286
	fs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fs {
		q = l0
		s = l1
		e = b
		t = cW
		goto a
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ft
	if ft != 0 {
		q = l0
		s = l1
		e = b
		t = cW
		goto a
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	q = l0
	s = l1
	e = b
	t = cW
	goto a
bp:
	i4 = m.G4
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetObject(m, i5, dp)
	a = m.M
	bt = B
	goto P
l:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto aD
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aD:
	if a5 != 0 {
		bt = a5
		goto P
	}
	q = l0
	s = l1
	e = b
	t = 286
	goto a
bq:
	i2 = m.G4
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	m.Env.PyErr_SetObject(m, i3, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	a5 = B
	aQ = aj
	goto l
a5:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 != 0 {
		goto br
	}
	q = l0
	s = l1
	e = b
	t = 286
	goto a
a4:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ck
	fm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ck
	cT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck
	cV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i1
	if l2 == 0 {
		af = l0
		U = l1
		ag = b
		ba = cT
		ah = cU
		ai = cV
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fn {
		T = l2
		bz = cT
		a9 = fm
		at = cU
		au = cV
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fn + 1
	T = l2
	bz = cT
	a9 = fm
	at = cU
	au = cV
	goto C
bs:
	iX = m.G4
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	m.Env.PyErr_SetObject(m, iY, ea)
	a = m.M
	f = K
	d = H
	g = L
	h = N
	goto b
m:
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		f = aL
		d = aM
		g = aN
		h = aO
		goto b
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		f = aL
		d = aM
		g = aN
		h = aO
		goto b
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	f = aL
	d = aM
	g = aN
	h = aO
	goto b
bt:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aL = K
	aM = H
	aN = L
	aO = N
	aP = al
	goto m
a3:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c9
	cP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c9
	cR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c9
	if l2 == 0 {
		f = cS
		d = cQ
		g = cP
		h = cR
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fi < 1073741824 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	av = cS
	aw = cQ
	ax = cP
	ay = cR
	goto k
a2:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	cH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bB
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bB
	fg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iU
	cL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cM
	cO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bB
	if l2 == cM {
		Z = cL
		a7 = cN
		aa = cI
		ab = cH
		ac = cJ
		ad = cK
		ae = cO
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fh {
		S = l2
		an = cL
		by = cN
		ao = cI
		ap = cH
		aq = cJ
		ar = cK
		a6 = fg
		as = cO
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fh + 1
	S = l2
	an = cL
	by = cN
	ao = cI
	ap = cH
	aq = cJ
	ar = cK
	a6 = fg
	as = cO
	goto N
aE:
	if bl == 0 {
		goto Q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fa {
		goto Q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fb
	if fb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Q:
	if bm == 0 {
		goto R
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fc {
		goto R
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fd
	if fd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
R:
	if bs == 0 {
		O = bn
		P = bo
		Q = bp
		R = bq
		F = br
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fe {
		O = bn
		P = bo
		Q = bp
		R = bq
		F = br
		goto f
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ff
	if ff == 0 {
		gh = bn
		gi = bo
		gj = bp
		gk = bq
		gl = br
		gm = bs
		goto av
	}
	O = bn
	P = bo
	Q = bp
	R = bq
	F = br
	goto f
a1:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cj
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cj
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cj
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cj
	if l2 != 0 {
		bl = e6
		bm = e9
		bn = e5
		bo = e3
		bp = e2
		bq = e4
		br = e7
		bs = e8
		goto aE
	}
	i = e6
	j = e9
	k = e5
	l = e3
	n = e2
	o = e4
	r = e7
	p = e8
	J = 291
	goto c
p:
	if bP == 0 {
		goto bv
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eT {
		cG = cF
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eT + 1
	iF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = iF
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	I = cG
bx:
	iG = m.G5
	if I != iG {
		goto by
	}
	iH = m.G1
	iI = m.G16
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetString(m, iJ, iH+67162)
	a = m.M
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
bz:
	eQ = m.G26
	eR = base.B2i32(am == eQ)
	if am == eQ {
		bP = eR
		goto p
	}
	iE = m.G14
	if am == iE {
		bP = eR
		goto p
	}
	eS = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if 0 <= eS {
		bP = eS
		goto p
	}
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
a0:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ci
	eK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ci
	eM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ci
	eO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ci
	if l2 != 0 {
		bl = eM
		bm = eP
		bn = eL
		bo = eJ
		bp = eI
		bq = eK
		br = eN
		bs = eO
		goto aE
	}
	i = eM
	j = eP
	k = eL
	l = eJ
	n = eI
	o = eK
	r = eN
	p = eO
	J = 289
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eB {
		goto aF
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eC
	if eC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cC = iu
bA:
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if aK == 0 {
		goto bB
	}
	iv = m.G5
	if aK != iv {
		goto bC
	}
bB:
	eD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if eD != 0 {
		cC = eD
		goto bA
	}
	cD = 0
	C = cD
	D = cD
	E = cD
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	ix = m.G5
	if am != ix {
		goto bz
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iz = m.G5
	if iy != iz {
		bP = eG
		goto p
	}
	iA = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < eH {
		goto bE
	}
	iB = m.G5
	*(*int32)(unsafe.Add(a, uint32(iB))) = eH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	iC = m.G5
	iD = Fn6724(m, iC)
	a = m.M
	aX = b
	aY = iD
	goto g
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c8
	cy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c8
	cA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if l2 == 0 {
		aL = cy
		aM = cw
		aN = cz
		aO = cB
		aP = cA
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eA {
		am = l2
		bi = cx
		u = cy
		v = cw
		w = cz
		x = cB
		y = cA
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eA + 1
	am = l2
	bi = cx
	u = cy
	v = cw
	w = cz
	x = cB
	y = cA
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dR {
		goto aG
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dS
	if dS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aG:
	dT = b + 40
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cp = ia
bF:
	aE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if aE == 0 {
		goto bG
	}
	ib = m.G5
	if aE != ib {
		goto bH
	}
bG:
	dU = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if dU != 0 {
		cp = dU
		goto bF
	}
	cq = 0
	K = cq
	L = cq
	N = cq
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(id)+8))
	if bJ != 0 {
		goto bJ
	}
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX + 6577
	ie = m.G17
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, dX+67446, b+16)
	a = m.M
	f = K
	d = H
	g = L
	h = N
	goto b
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 == 0 {
		a5 = cn
		aQ = cm
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dQ {
		co = l2
		bf = cn
		H = cm
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dQ + 1
	co = l2
	bf = cn
	H = cm
	goto T
aX:
	hR = m.G5
	if l2 == hR {
		goto bK
	}
	da = 282
	if l2 == 0 {
		q = l0
		s = l1
		e = b
		t = da
		goto a
	}
	hS = m.G1
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+38932)
	a = m.M
	q = l0
	s = l1
	e = b
	t = da
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	if bC == 0 {
		db = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = db + 6291
		hW = m.G17
		hX = *(*int32)(unsafe.Add(a, uint32(hW)))
		hY = m.Env.PyErr_Format(m, hX, db+67446, b)
		a = m.M
		q = l0
		s = l1
		e = b
		t = 286
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dc {
		V = bC
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dc + 1
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+12))
	V = h0
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	h1 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h2 = m.G32
	if h1 == h2 {
		goto bM
	}
	aZ = 0
	bd = V
	dh = -2147483647
	di = b + 40
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h3
	dj = 0
	B = Fn6235(m, bd, di, dh, dj)
	a = m.M
	if aZ == dj {
		goto U
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dm {
		goto aH
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dn
	if dn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if B != 0 {
		goto bO
	}
	q = l0
	s = l1
	e = b
	t = 286
	goto a
bM:
	bD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dd + 1
bP:
	de = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < de {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = de + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		goto aI
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aI:
	aZ = bD
	bd = bE
	dh = 2
	di = b + 36
	goto bN
bO:
	h4 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[26])))
	aB = m.Env.X_PyType_Lookup(m, do, dp)
	a = m.M
	if aB == 0 {
		goto bp
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(h5)+136))
	if dq != 0 {
		goto bR
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dr {
		aj = aB
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dr + 1
	aj = aB
aJ:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dt
	h6 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[27])))
	aC = m.Env.X_PyType_Lookup(m, du, dv)
	a = m.M
	if aC == dt {
		goto bq
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+136))
	if dx != 0 {
		goto bS
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dy + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dz = dw
	aD = aC
bU:
	h8 = m.G32
	if dz == h8 {
		goto bV
	}
	a0 = 0
	be = aD
	dE = b + 40
	dF = -2147483648
bW:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	a1 = Fn6235(m, be, dE, dF, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	if a0 == cl {
		goto V
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dI {
		goto aK
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dJ
	if dJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	if a1 == dK {
		a5 = B
		aQ = aj
		goto l
	}
	dL = Fn6701(m, l0, a1, b+60)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dM {
		goto aL
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dN
	if dN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if dL == 1 {
		goto bX
	}
	if dL != 0 {
		a5 = B
		aQ = aj
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	co = h9
	bf = B
	H = aj
	goto T
bR:
	ds = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, aB, B, do)
	a = m.M
	if ds == 0 {
		bt = B
		goto P
	}
	aj = ds
	goto aJ
bS:
	bF = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, aC, B, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	if bF == 0 {
		a5 = B
		aQ = aj
		goto l
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dz = h7
	aD = bF
	goto bU
bV:
	bG = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dA {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dA + 1
bY:
	dB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dB {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dB + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dC {
		goto aM
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD
	if dD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	a0 = bG
	be = bH
	dE = b + 36
	dF = 1
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bI == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aA = b
	goto d
bH:
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV + 1
b0:
	cr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dW + 1
b1:
	ic = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	K = aE
	L = cr
	N = ic
	goto bI
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dY {
		W = bJ
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dY + 1
	ii = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	W = ij
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	ik = *(*int32)(unsafe.Add(a, uint32(W)+4))
	il = m.G32
	if ik == il {
		goto b3
	}
	bK = -2147483647
	ak = 0
	aF = W
	bL = dT
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	im = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = im
	d3 = 0
	aG = Fn6235(m, aF, bL, bK, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	if ak == d3 {
		goto Y
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d4 {
		goto Y
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d5
	if d5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	if aG == d8 {
		f = K
		d = H
		g = L
		h = N
		goto b
	}
	in = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[26])))
	aH = m.Env.X_PyType_Lookup(m, d9, ea)
	a = m.M
	if aH == 0 {
		goto bs
	}
	io = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(io)+136))
	if eb != 0 {
		goto b4
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ec {
		al = aH
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec + 1
	al = aH
aO:
	ip = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[27])))
	aI = m.Env.X_PyType_Lookup(m, ee, ef)
	a = m.M
	if aI == 0 {
		goto bt
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+136))
	if eh != 0 {
		goto b5
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ei + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = aI
	ej = eg
b7:
	ir = m.G32
	if ej == ir {
		goto b8
	}
	bh = aJ
	a3 = 0
	eo = dT
	ep = -2147483648
b9:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	a4 = Fn6235(m, bh, eo, ep, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	if a3 == cv {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Z:
	es = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < es {
		goto aP
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = et
	if et != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aP:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eu
	if a4 == eu {
		aL = K
		aM = H
		aN = L
		aO = N
		aP = al
		goto m
	}
	ev = Fn6701(m, l0, a4, b+60)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ew {
		goto aQ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ex
	if ex != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if ev == 1 {
		goto ca
	}
	if ev != 0 {
		aL = K
		aM = H
		aN = L
		aO = N
		aP = al
		goto m
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(b)+48))
	am = is
	bi = it
	u = K
	v = H
	w = L
	x = N
	y = al
	goto S
b3:
	a2 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dZ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dZ + 1
cb:
	d0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = d0 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	cs = 2
	ct = b + 36
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		bK = cs
		ak = bg
		aF = a2
		bL = ct
		goto X
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		bK = cs
		ak = bg
		aF = a2
		bL = ct
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	bK = cs
	ak = bg
	aF = a2
	bL = ct
	goto X
b4:
	ed = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG, d9)
	a = m.M
	if ed == 0 {
		f = K
		d = H
		g = L
		h = N
		goto b
	}
	al = ed
	goto aO
b5:
	bM = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, aI, aG, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	if bM == 0 {
		aL = K
		aM = H
		aN = L
		aO = N
		aP = al
		goto m
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aJ = bM
	ej = iq
	goto b7
b8:
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ek {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ek + 1
cd:
	el = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = el + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	em = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < em {
		goto aR
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = en
	if en != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aR:
	bh = bN
	a3 = cu
	eo = b + 36
	ep = 1
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bO == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ez
	if ez != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aA = b
	goto d
bC:
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eE + 1
cf:
	cE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eF + 1
cg:
	iw = m.Env.PyException_GetTraceback(m, aK)
	a = m.M
	C = cE
	D = aK
	E = iw
	goto bD
bv:
	X = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	if X == 0 {
		i = C
		j = D
		k = u
		l = v
		n = w
		o = x
		r = y
		p = E
		J = 291
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	if bj < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	I = X
	goto bx
ch:
	*(*int32)(unsafe.Add(a, uint32(X))) = bj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	if bj == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	if bj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto ab
by:
	iK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iL = m.G9
	if iK != iL {
		goto ci
	}
	iM = *(*int32)(unsafe.Add(a, uint32(I)))
	if iM != 1 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iO = m.G26
	if bk == iO {
		goto aS
	}
	iP = m.G14
	if bk == iP {
		goto aS
	}
	iQ = m.G5
	if bk != iQ {
		goto ck
	}
aS:
	iR = m.G26
	fu = base.B2i32(bk == iR)
	goto aC
aT:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto n
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eX
	iN = m.G9
	eY = Fn6235(m, iN, b+40, -2147483647, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	if eY != 0 {
		goto cl
	}
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
cj:
	eU = m.Env.PyDict_Copy(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eU
	if eU == 0 {
		i = C
		j = D
		k = u
		l = v
		n = w
		o = x
		r = y
		p = E
		J = 291
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eW
	if eW == 0 {
		goto aT
	}
	goto n
cl:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto n
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto n
	}
	goto aT
ck:
	e1 = m.Env.PyObject_IsTrue(m, bk)
	a = m.M
	if 0 <= e1 {
		fu = e1
		goto aC
	}
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
bu:
	fj = fi + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fj
	c2 = l2
	c3 = fj
	bX = cS
	bY = cQ
	bZ = cP
	b0 = cR
	goto ar
br:
	fo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fo {
		bb = l0
		aW = b
		goto j
	}
	fp = fo + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fp
	cb = l0
	c6 = l2
	cc = b
	c7 = fp
	goto ag
bl:
	Y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	if Y == 0 {
		i = C
		j = D
		k = u
		l = v
		n = w
		o = x
		r = y
		p = E
		J = 291
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bu < 1073741824 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aR = Y
	goto bn
cm:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	if bu == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu
	if bu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto ac
bo:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jb = m.Env.PyDict_Update(m, bv, aR)
	a = m.M
	if -1 < jb {
		goto bj
	}
	fw = 291
	jc = m.G4
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_ExceptionMatches(m, jd)
	a = m.M
	if je == 0 {
		i = C
		j = D
		k = u
		l = v
		n = w
		o = x
		r = y
		p = E
		J = fw
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jg
	jh = m.G1
	ji = m.G16
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_Format(m, jj, jh+58801, b+32)
	a = m.M
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = fw
	goto c
bk:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[28])))
	fO = m.Env.X_PyObject_GC_New(m, ju)
	a = m.M
	if fO != 0 {
		ch = fO
		goto af
	}
	cZ = 0
	fP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fP {
		aX = b
		aY = cZ
		goto g
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fQ
	if fQ != 0 {
		aX = b
		aY = cZ
		goto g
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aX = b
	aY = cZ
	goto g
bg:
	jC = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	c0 = jC
	goto bh
bd:
	jK = m.G1
	jL = m.Env.Py_EnterRecursiveCall(m, jK+14230)
	a = m.M
	if jL != 0 {
		goto aU
	}
	gq = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, F, gn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gq != 0 {
		aS = gq
		goto as
	}
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		goto aU
	}
	jN = m.G1
	jO = m.G24
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	m.Env.PyErr_SetString(m, jP, jN+53042)
	a = m.M
aU:
	aS = 0
	goto as
be:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bW == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gx {
		goto ad
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gy
	if gy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	aA = b
	goto d
bb:
	jW = m.G1
	jX = m.Env.Py_EnterRecursiveCall(m, jW+14230)
	a = m.M
	if jX != 0 {
		goto aV
	}
	gI = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gI != 0 {
		aT = gI
		goto an
	}
	jY = m.Env.PyErr_Occurred(m)
	a = m.M
	if jY != 0 {
		goto aV
	}
	jZ = m.G1
	j0 = m.G24
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	m.Env.PyErr_SetString(m, j1, jZ+53042)
	a = m.M
aV:
	aT = 0
	goto an
bc:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j3
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gR
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gR
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	aA = b
	goto d
a9:
	ka = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	c4 = ka
	goto ba
a6:
	ki = m.G1
	kj = m.Env.Py_EnterRecursiveCall(m, ki+14230)
	a = m.M
	if kj != 0 {
		goto aW
	}
	hv = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, G, ht, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hv != 0 {
		aV = hv
		goto ah
	}
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk != 0 {
		goto aW
	}
	kl = m.G1
	km = m.G24
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	m.Env.PyErr_SetString(m, kn, kl+53042)
	a = m.M
aW:
	aV = 0
	goto ah
a7:
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ca == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hD {
		goto ae
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hE
	if hE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = 8
	aA = A
	goto d
}
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, hY, b, c, hZ, h0, b5, dl, h1, h2, h3, dm, h4, b6, h5, aM int32
	var dn, do, h6, h7, h8, dp, b7, b8, b9, ca, dq, dr, ab, h9, ds, ia int32
	var dt, ib, ic, w, du, dv, dw, dx, id, ie, dy, ig, ih, ii, cb, ij int32
	var ik, cc, cd, dz, dA, dB, dC, dD, aN, dE, av, il, im, dF, in, dG int32
	var dH, dI, dJ, bn, ce, dK, dL, io, cf, ac, ip, dM, cg, dN, ch, dO int32
	var iq, x, y, z, dP, bo, dQ, ir, is, it, dR, dS, dT, dU, dV, iu int32
	var dW, q, iv, iw, ix, aO, aP, dX, dY, ci, cj, dZ, d0, Q, ad, bp int32
	var bq, iy, iz, d1, aw, d2, d3, d4, d5, d6, d7, d8, br, d9, ea, iA int32
	var ck, d, e, f, eb, bs, ec, ed, aQ, cl, ax, iB, ee, iC, cm, iD int32
	var ef, iE, iF, ae, eg, iG, iH, iI, eh, ei, ej, iJ, cn, iK, aR, ek int32
	var el, iL, iM, iN, em, co, bt, en, eo, ep, iO, iP, iQ, eq, er, es int32
	var r, s, t, bu, et, eu, ay, ev, iR, bv, af, R, iS, ew, iT, iU int32
	var iV, iW, iX, cp, ex, ey, cq, iY, ez, cr, eA, iZ, i0, cs, eB, az int32
	var eC, eD, i1, eE, eF, bw, eG, eH, eI, i2, ct, i3, aS, eJ, eK, i4 int32
	var i5, i6, eL, ag, i7, cu, bx, eM, eN, aA, by, i8, eO, eP, i9, eQ int32
	var ja, eR, jb, jc, o, aT, bz, cv, jd, eS, eT, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, bA, jp, cw, bB, eU, v, ah, cx, jq, eV int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, aU, cy, S, jD int32
	var jE, eW, jF, jG, cz, eX, eY, eZ, e0, bC, e1, e2, e3, e4, aB, e5 int32
	var jH, cA, jI, aV, e6, e7, jJ, jK, jL, e8, g, e9, jM, cB, jN, aW int32
	var fa, fb, jO, jP, jQ, fc, D, jR, fd, jS, fe, jT, jU, E, F, ff int32
	var fg, jV, jW, cC, cD, fh, fi, fj, fk, aC, aX, fl, fm, cE, u, fn int32
	var fo, fp, fq, bD, p, jX, fr, fs, jY, jZ, j0, ft, j1, j2, j3, bE int32
	var j4, j5, j6, j7, j8, j9, fu, cF, ka, fv, fw, fx, kb, cG, fy, kc int32
	var kd, T, fz, ke, kf, kg, fA, fB, kh, ki, cH, cI, fC, fD, fE, fF int32
	var aY, fG, cJ, fH, kj, kk, bF, fI, fJ, fK, fL, fM, fN, fO, fP, cK int32
	var fQ, fR, bG, kl, km, kn, ai, aj, ak, al, am, fS, fT, fU, cL, cM int32
	var cN, cO, cP, aZ, a0, bH, cQ, cR, cS, cT, cU, cV, an, ao, ap, bI int32
	var aq, ar, as, aD, bJ, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, G, cW, ko, f8, f9, cX, ga, a1, gb, cY, gc, a2, a3, gd int32
	var cZ, ge, gf, gg, gh, bK, gi, gj, gk, gl, gm, gn, aE, bL, bM, kp int32
	var kq, bN, gp, gq, gr, gs, gt, gu, bO, U, kr, gv, ks, c0, kt, gw int32
	var ku, kv, aF, kw, kx, bP, c1, gx, gy, gz, gA, gB, a4, aG, gC, gD int32
	var aH, gE, gF, gG, gH, gI, gJ, c2, gK, ky, kz, kA, gL, gM, gN, gO int32
	var kB, c3, kC, a5, gP, gQ, kD, kE, kF, gR, c4, at, gS, kG, c5, kH int32
	var a6, gT, gU, kI, kJ, kK, gV, H, kL, gW, kM, gX, kN, kO, A, V int32
	var gY, gZ, kP, kQ, bQ, c6, g0, g1, g2, g3, aI, a7, g4, g5, c7, B int32
	var g6, g7, g8, g9, a8, C, kR, ha, hb, kS, kT, kU, hc, kV, kW, kX int32
	var kY, kZ, c8, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int32
	var aJ, a9, hd, he, c9, da, hf, hg, au, W, bR, bS, ld, le, hh, ba int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, lf, h int32
	var i, j, k, l, n, bT, bU, bV, bW, bX, bY, bZ, db, dc, dd, de int32
	var df, dg, dh, di, hw, hx, hy, aK, bb, bc, bd, be, hz, bf, bg, bh int32
	var hA, b0, hB, hC, hD, hE, hF, hG, bi, bj, dj, I, J, K, L, N int32
	var O, b1, hH, hI, hJ, hK, aL, bk, X, Y, Z, bl, aa, b2, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, b3, hT, hU, lg, hV, bm, b4, dk, lh, hW int32
	var hX int32
	_, _, _, _, _, _, _ = ii, it, iQ, j0, kq, kU, k9
	P = 0
	hY = m.G0
	b = hY - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hZ {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
		hW = b
		hX = P
	}
a9:
	m.G0 = hW + 160
	return hX
ac:
	lh = *(*int32)(unsafe.Add(a, uint32(dk)+156))
	hW = dk
	hX = lh
	goto a9
i:
	*(*int32)(unsafe.Add(a, uint32(bm)+56)) = -1
	Fn8171(m, bm)
	a = m.M
	dk = b4
	goto ac
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+148))
	if b2 == 0 {
		goto l
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hL {
		goto l
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hM
	if hM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
l:
	if Y == 0 {
		goto m
	}
	hN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hN {
		goto m
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hO
	if hO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	if aa == 0 {
		goto n
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hP {
		goto n
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hQ
	if hQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	if Z == 0 {
		goto o
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hR {
		goto o
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hS
	if hS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+144))
	if b3 == 0 {
		goto p
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hT {
		goto p
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hU
	if hU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
p:
	lg = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	if lg == 0 {
		bm = aL
		b4 = X
		goto i
	}
	hV = m.G1
	Fn8354(m)
	a = m.M
	Fn8160(m, hV+7417, bl, hV+1010)
	a = m.M
	bm = aL
	b4 = X
	goto i
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b1 == 0 {
		goto q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hH {
		goto q
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hI
	if hI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
q:
	if J == 0 {
		aL = l0
		bk = I
		X = b
		Y = K
		Z = L
		bl = N
		aa = O
		goto e
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hJ {
		aL = l0
		bk = I
		X = b
		Y = K
		Z = L
		bl = N
		aa = O
		goto e
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hK
	if hK != 0 {
		aL = l0
		bk = I
		X = b
		Y = K
		Z = L
		bl = N
		aa = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aL = l0
	bk = I
	X = b
	Y = K
	Z = L
	bl = N
	aa = O
	goto e
f:
	dj = 0
	I = l1
	J = dj
	K = dj
	L = bi
	N = bj
	O = dj
	goto c
ad:
	hA = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hz
	if b0 == 0 {
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hB {
		goto r
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hC
	if hC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
r:
	if bf == 0 {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hD {
		goto s
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hE
	if hE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	if bg == 0 {
		I = aK
		J = bb
		K = bc
		L = bd
		N = be
		O = bh
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hF {
		I = aK
		J = bb
		K = bc
		L = bd
		N = be
		O = bh
		goto c
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hG
	if hG != 0 {
		I = aK
		J = bb
		K = bc
		L = bd
		N = be
		O = bh
		goto c
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	I = aK
	J = bb
	K = bc
	L = bd
	N = be
	O = bh
	goto c
ae:
	hy = 0
	aK = l1
	bb = hw
	bc = hy
	bd = hx
	be = ax
	hz = d
	bf = e
	bg = f
	bh = hy
	goto ad
t:
	aK = db
	bb = 0
	bc = dc
	bd = dd
	be = de
	hz = df
	bf = dg
	bg = dh
	bh = di
	goto ad
j:
	db = bT
	dc = 0
	dd = bU
	de = bV
	df = bW
	dg = bX
	dh = bY
	di = bZ
	goto t
a:
	bT = h
	bU = i
	bV = j
	bW = k
	bX = l
	bY = n
	bZ = 0
	goto j
af:
	h = l1
	i = 0
	j = ax
	k = d
	l = e
	n = f
	goto a
u:
	h = l1
	i = 0
	j = 317
	k = d
	l = e
	n = f
	goto a
ag:
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < hv {
		bm = l0
		b4 = b
		goto i
	}
	lf = m.G5
	*(*int32)(unsafe.Add(a, uint32(lf))) = hv + 1
	bm = l0
	b4 = b
	goto i
ah:
	kr = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[29])))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ks)+44))
	kt = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if gw == 0 {
		goto ba
	}
	ku = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, c0, gv)
	a = m.M
	aF = ku
bb:
	if aF == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kx = m.G32
	if kw == kx {
		goto bc
	}
	gB = b + 100
	a4 = U
	aG = 0
	gC = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	gD = 0
	aH = Fn8153(m, a4, gB, gC, gD)
	a = m.M
	if aG == gD {
		goto v
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gE {
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gF
	if gF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	gG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gG {
		goto ai
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gH
	if gH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ai:
	gI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gI {
		goto aj
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gJ
	if gJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aj:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	if aH == c2 {
		h = l1
		i = c2
		j = ax
		k = d
		l = e
		n = f
		goto a
	}
	gK = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[30])))
	kA = m.Env.PyDict_SetItem(m, aQ, kz, aH)
	a = m.M
	if kA < gK {
		hw = aH
		hx = gK
		goto ae
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gL {
		goto ak
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gM
	if gM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gN
	gO = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[31])))
	c3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[32])))
	kC = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, kB, c3, kC)
	a = m.M
	if a5 == gN {
		goto be
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gP + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	at = a5
bg:
	gS = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[31])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[33])))
	kH = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kG, c5, kH)
	a = m.M
	if a6 == 0 {
		goto bh
	}
	gT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gT {
		H = a6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gT + 1
	H = a6
al:
	kL = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[34])))
	kM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if gX == 0 {
		goto bi
	}
	kN = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, H, gW)
	a = m.M
	A = kN
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A
	V = 317
	if A == 0 {
		h = l1
		i = H
		j = V
		k = d
		l = e
		n = f
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gY {
		goto am
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gZ
	if gZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	kP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kQ = m.G32
	if kP == kQ {
		goto bk
	}
	aI = 0
	a7 = A
	g4 = b + 100
	g5 = -2147483648
bl:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	B = Fn8153(m, a7, g4, g5, c7)
	a = m.M
	if aI == c7 {
		goto w
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g6 {
		goto w
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g7
	if g7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	g8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g8 {
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g9
	if g9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
an:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	if B == a8 {
		h = l1
		i = a8
		j = V
		k = d
		l = e
		n = f
		goto a
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		bT = l1
		bU = a8
		bV = V
		bW = d
		bX = e
		bY = f
		bZ = B
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(kR)+16))
	if ha != 0 {
		goto bm
	}
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hb + 52958
	kS = m.G17
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, hb+67446, b+64)
	a = m.M
	db = l1
	dc = C
	dd = a8
	de = V
	df = d
	dg = e
	dh = f
	di = B
	goto t
b:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bu == 0 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ay
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iR = m.G20
	bv = 309
	if ev == ay {
		h = l1
		i = ay
		j = bv
		k = r
		l = s
		n = t
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	R = *(*int32)(unsafe.Add(a, uint32(iR)))
	if af == R {
		goto y
	}
	iS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(iS)+84))
	if ew&67108864 == 0 {
		goto bn
	}
	iT = Fn8338(m, af, R)
	a = m.M
	cs = iT
ao:
	if cs == 0 {
		h = l1
		i = ay
		j = bv
		k = r
		l = s
		n = t
		goto a
	}
y:
	eB = m.G1
	Fn8160(m, eB+7382, 309, eB+1010)
	a = m.M
	Fn8339(m, l1, b+152, b+148, b+144)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eC + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	eD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eD {
		eE = az
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eD + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eE = i1
bp:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(eF)+28))
	*(*int32)(unsafe.Add(a, uint32(eF)+28)) = eE
	if bw == 0 {
		goto z
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eG {
		goto z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eH
	if eH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
z:
	eI = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[31])))
	ct = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[35])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, i2, ct, i3)
	a = m.M
	if aS == 0 {
		goto bq
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		ag = aS
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ + 1
	ag = aS
ap:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = m.Env.PyObject_IsInstance(m, i7, ag)
	a = m.M
	if cu != -1 {
		goto br
	}
	bx = 0
	cQ = bx
	cR = ag
	cS = 312
	cT = bx
	cU = bx
	cV = bx
aq:
	an = 0
	ao = cQ
	ap = cR
	bI = cS
	aq = cT
	ar = cU
	as = cV
A:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if ap == bJ {
		goto B
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fV {
		goto B
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fW
	if fW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	if as == 0 {
		goto C
	}
	fX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fX {
		goto C
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fY
	if fY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	if ao == 0 {
		goto D
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fZ {
		goto D
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = f0
	if f0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	if ar == 0 {
		goto E
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f1 {
		goto E
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f2
	if f2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if an == 0 {
		goto F
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f3 {
		goto F
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f4
	if f4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if aq == 0 {
		goto G
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f5 {
		goto G
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f6
	if f6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	f7 = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	G = *(*int32)(unsafe.Add(a, uint32(f7)))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(f7))) = cW
	if G == cW {
		goto bs
	}
	ko = m.G5
	if G != ko {
		goto bt
	}
bs:
	if G == 0 {
		goto H
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f8 {
		goto H
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f9
	if f9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	gc = 0
	a2 = gc
	a3 = gc
	gd = cW
bu:
	Fn8339(m, aD, b+128, b+124, b+120)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ar:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gd
	if bK == gg {
		goto I
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gi {
		goto I
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gj
	if gj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	if a3 == 0 {
		goto J
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gk {
		goto J
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gl
	if gl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	if a2 == 0 {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gm {
		goto K
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gn
	if gn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bM == 0 {
		goto as
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	if kp == aE {
		goto as
	}
	kq = m.Env.PyException_SetTraceback(m, bM, aE)
	a = m.M
as:
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = bM
	if bN == 0 {
		goto L
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gp {
		goto L
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gq
	if gq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
L:
	if bL == 0 {
		goto M
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gr {
		goto M
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gs
	if gs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
M:
	if aE == 0 {
		goto N
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gt {
		goto N
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gu
	if gu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
N:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	h = aD
	i = bO
	j = bI
	k = r
	l = s
	n = t
	goto a
bv:
	ep = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep + 8414
	iO = m.G17
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, ep+67446, b+48)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eq
	if q == eq {
		r = x
		s = y
		t = z
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < er {
		r = x
		s = y
		t = z
		goto b
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = es
	if es != 0 {
		r = x
		s = y
		t = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = x
	s = y
	t = z
	goto b
bw:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bt == 0 {
		goto O
	}
	en = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < en {
		goto O
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eo
	if eo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	r = x
	s = y
	t = z
	goto b
P:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	*(*int32)(unsafe.Add(a, uint32(eb)+44)) = ck
	if bs == 0 {
		goto Q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Q:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	cl = 0
	ax = 316
	if aQ == cl {
		h = l1
		i = cl
		j = ax
		k = d
		l = e
		n = f
		goto a
	}
	iB = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[36])))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(iC)+44))
	iD = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if ef == 0 {
		goto bx
	}
	iE = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, cm, ee)
	a = m.M
	ae = iE
by:
	if ae == 0 {
		h = l1
		i = cl
		j = ax
		k = d
		l = e
		n = f
		goto a
	}
	eg = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[37])))
	iI = m.Env.PyDict_SetItem(m, aQ, iH, ae)
	a = m.M
	if iI < eg {
		hw = ae
		hx = eg
		goto ae
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
at:
	ej = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[31])))
	cn = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[38])))
	iK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cn, iK)
	a = m.M
	if aR == 0 {
		goto bz
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	U = aR
	goto ah
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dU {
		dW = dP
		q = bo
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dU + 1
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	dW = dV
	q = iu
bC:
	iv = *(*int32)(unsafe.Add(a, uint32(dW)+40))
	if iv == 0 {
		goto bv
	}
	iw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ix = m.G32
	if iw == ix {
		goto bD
	}
	Q = 0
	ad = q
	bp = -2147483647
	bq = b + 100
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	iy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iz
	d1 = 0
	aw = Fn8153(m, ad, bq, bp, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	if Q == d1 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d4 {
		goto au
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d5
	if d5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	if aw == 0 {
		goto bw
	}
	d6 = Fn8353(m, l0, aw, b+156)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	if d6 == 1 {
		goto bE
	}
	if d6 == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	r = x
	s = y
	t = z
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	r = dR
	s = dS
	t = dT
	goto b
ax:
	h9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[39])))
	ia = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if dt == 0 {
		goto bG
	}
	ib = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, ab, ds)
	a = m.M
	w = ib
bH:
	du = 307
	if w != 0 {
		goto bI
	}
	bi = 0
	bj = du
	goto f
a8:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dq
	if l2 == dq {
		dR = b8
		dS = b9
		dT = ca
		goto aw
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dr {
		ck = l2
		d = b8
		e = b9
		f = ca
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dr + 1
	ck = l2
	d = b8
	e = b9
	f = ca
	goto P
a7:
	h0 = m.G5
	if l2 == h0 {
		goto bJ
	}
	b5 = 0
	dl = 305
	if l2 == b5 {
		bi = b5
		bj = dl
		goto f
	}
	h1 = m.G1
	h2 = m.G16
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.Env.PyErr_SetString(m, h3, h1+68036)
	a = m.M
	bi = b5
	bj = dl
	goto f
bJ:
	dm = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[31])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[40])))
	h5 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, h4, b6, h5)
	a = m.M
	if aM == 0 {
		goto bK
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dn {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	ab = aM
	goto ax
bK:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto ay
	}
	h6 = m.G20
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_GivenExceptionMatches(m, do, h7)
	a = m.M
	if h8 != 0 {
		goto bM
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dp
	bi = dp
	bj = 307
	goto f
ay:
	b7 = Fn8163(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	if b7 != 0 {
		ab = b7
		goto ax
	}
	bi = 0
	bj = 307
	goto f
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bG:
	ic = m.Env.PyObject_GetAttr(m, ab, ds)
	a = m.M
	w = ic
	goto bH
bI:
	dv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dv {
		goto az
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw
	if dw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	id = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+16))
	if ie == 0 {
		dy = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dy + 52958
		ig = m.G17
		ih = *(*int32)(unsafe.Add(a, uint32(ig)))
		ii = m.Env.PyErr_Format(m, ih, dy+67446, b)
		a = m.M
		cb = 0
		I = l1
		J = cb
		K = w
		L = cb
		N = du
		O = cb
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ik = m.G32
	if ij == ik {
		goto bN
	}
	dD = b + 100
	aN = w
	dE = -2147483647
	av = dx
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	il = *(*int32)(unsafe.Add(a, uint32(c)+8))
	im = *(*int32)(unsafe.Add(a, uint32(il)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = im
	dF = 0
	in = Fn8153(m, aN, dD, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = in
	if av == dF {
		goto T
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dG {
		goto T
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dH
	if dH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
T:
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dI {
		goto aA
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dJ
	if dJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bn != 0 {
		goto bP
	}
	ce = 0
	aL = l0
	bk = l1
	X = b
	Y = ce
	Z = ce
	bl = 307
	aa = ce
	goto e
bN:
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dz {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dz + 1
bQ:
	dA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dA + 1
bR:
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	dD = b + 96
	aN = cc
	dE = 2
	av = cd
	goto bO
bP:
	dK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dK {
		goto aC
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dL
	if dL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cf = io
bS:
	ac = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ac == 0 {
		goto bT
	}
	ip = m.G5
	if ac != ip {
		goto bU
	}
bT:
	dM = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if dM != 0 {
		cf = dM
		goto bS
	}
	cg = 0
	x = cg
	y = cg
	z = cg
bV:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	if bo != 0 {
		goto bB
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ + 7426
	ir = m.G17
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, dQ+67446, b+32)
	a = m.M
	dR = x
	dS = y
	dT = z
	goto aw
bU:
	dN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dN + 1
bW:
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dO {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dO + 1
bX:
	iq = m.Env.PyException_GetTraceback(m, ac)
	a = m.M
	x = ac
	y = ch
	z = iq
	goto bV
bD:
	aO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dX {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dX + 1
bY:
	dY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dY {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dY + 1
bZ:
	ci = 2
	cj = b + 96
	dZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dZ {
		Q = aP
		ad = aO
		bp = ci
		bq = cj
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d0
	if d0 != 0 {
		Q = aP
		ad = aO
		bp = ci
		bq = cj
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Q = aP
	ad = aO
	bp = ci
	bq = cj
	goto R
bF:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ck = iA
	d = x
	e = y
	f = z
	goto P
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if br == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d9 {
		goto U
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ea
	if ea != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dk = b
	goto ac
bx:
	iF = m.Env.PyObject_GetAttr(m, cm, ee)
	a = m.M
	ae = iF
	goto by
bz:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aD
	}
	iL = m.G20
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, el, iM)
	a = m.M
	if iN != 0 {
		goto b0
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	h = l1
	i = em
	j = ax
	k = d
	l = e
	n = f
	goto a
aD:
	co = Fn8163(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = co
	if co != 0 {
		U = co
		goto ah
	}
	goto af
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bn:
	iU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < iV {
		goto k
	}
	if -1 < ew {
		goto k
	}
	iW = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if iW&1073741824 == 0 {
		goto k
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if iX&64 == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if cp == 0 {
		goto b1
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if ex < 1 {
		h = l1
		i = ay
		j = bv
		k = r
		l = s
		n = t
		goto a
	}
	ey = ex
	cq = cp + 16
b2:
	iY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if iY == R {
		goto y
	}
	ez = ey + -1
	if ez == 0 {
		h = l1
		i = ay
		j = bv
		k = r
		l = s
		n = t
		goto a
	}
	ey = ez
	cq = cq + 4
	goto b2
k:
	i0 = m.Env.PyErr_GivenExceptionMatches(m, af, R)
	a = m.M
	cs = i0
	goto ao
b1:
	cr = af
b3:
	if cr == 0 {
		goto b4
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eA != R {
		cr = eA
		goto b3
	}
	goto y
b4:
	iZ = m.G23
	cs = base.B2i32(R == iZ)
	goto ao
g:
	bH = 0
	cQ = bH
	cR = bH
	cS = aZ
	cT = bH
	cU = a0
	cV = bH
	goto aq
aE:
	aZ = 312
	a0 = 0
	goto g
bq:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto b5
	}
	i4 = m.G20
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, eK, i5)
	a = m.M
	if i6 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eL = Fn8163(m, ct)
	a = m.M
	if eL == 0 {
		goto aE
	}
	ag = eL
	goto ap
br:
	eM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eM {
		goto aF
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eN
	if eN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cu
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if cu == 0 {
		goto b6
	}
	i8 = m.G33
	if by != i8 {
		goto b7
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eO {
		aB = aA
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eO + 1
	aB = aA
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aB
	e5 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[31])))
	cA = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[32])))
	jI = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cA, jI)
	a = m.M
	if aV == 0 {
		goto b8
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		g = aV
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e6 + 1
	g = aV
aG:
	e9 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[31])))
	cB = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[33])))
	jN = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cB, jN)
	a = m.M
	if aW == 0 {
		goto b9
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fa {
		D = aW
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa + 1
	D = aW
aH:
	jR = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[34])))
	jS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if fe == 0 {
		goto ca
	}
	jT = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, D, fd)
	a = m.M
	E = jT
cb:
	F = 314
	if E == 0 {
		fT = D
		goto aI
	}
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aJ:
	jV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jW = m.G32
	if jV == jW {
		goto cc
	}
	aC = 0
	aX = E
	fl = b + 100
	fm = -2147483648
cd:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	u = Fn8153(m, aX, fl, fm, cE)
	a = m.M
	if aC == cE {
		goto V
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fn {
		goto V
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fo
	if fo != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	fp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fp {
		goto aK
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq
	if fq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	bD = 0
	if u == bD {
		fT = bD
		goto aI
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto ce
	}
	ai = g
	aj = bD
	ak = F
	al = u
	am = 0
d:
	fS = 0
	an = ai
	ao = aj
	ap = fS
	bI = ak
	aq = al
	ar = am
	as = fS
	goto A
aL:
	aZ = 314
	a0 = 0
	goto g
W:
	cP = 0
	an = cL
	ao = cM
	ap = cP
	bI = cN
	aq = cP
	ar = cO
	as = cP
	goto A
aM:
	fU = 0
	cL = g
	cM = fU
	cN = 314
	cO = fU
	goto W
aI:
	cL = g
	cM = fT
	cN = F
	cO = 0
	goto W
b6:
	i9 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[41])))
	ja = *(*int32)(unsafe.Add(a, uint32(by)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if eR == 0 {
		goto cf
	}
	jb = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, by, eQ)
	a = m.M
	o = jb
cg:
	aT = 0
	bz = 313
	if o == aT {
		aZ = bz
		a0 = aT
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jd = m.G33
	if cv != jd {
		goto ch
	}
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if eS <= 1073741823 {
		goto ci
	}
	v = o
X:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jq = m.G33
	if cx != jq {
		goto cj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eV {
		S = ah
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eV + 1
	jr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = jr
Y:
	if aU != 0 {
		S = aU
		goto aN
	}
	cy = 0
	cQ = cy
	cR = cy
	cS = bz
	cT = v
	cU = aT
	cV = cy
	goto aq
b7:
	eP = m.Env.PyObject_Str(m, aA)
	a = m.M
	if eP != 0 {
		aB = eP
		goto h
	}
	aZ = 313
	a0 = 0
	goto g
cf:
	jc = m.Env.PyObject_GetAttr(m, by, eQ)
	a = m.M
	o = jc
	goto cg
aO:
	if 1073741823 < cw {
		v = bB
		goto X
	}
	eU = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eU
	if eU != 0 {
		v = bB
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	v = bB
	goto X
ch:
	je = m.G27
	if cv != je {
		goto ck
	}
	jf = m.G27
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+44))
	jh = m.T0[jg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bA = jh
aP:
	if bA != 0 {
		goto cl
	}
	cL = o
	cM = 0
	cN = bz
	cO = aT
	goto W
ci:
	eT = eS + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	cw = eT
	bB = o
	goto aO
ck:
	ji = m.G25
	if cv == ji {
		jj = m.G25
		jk = *(*int32)(unsafe.Add(a, uint32(jj)+44))
		jl = m.T0[jk].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bA = jl
		goto aP
	}
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[42])))
	jo = m.Env.PyObject_Format(m, o, jn)
	a = m.M
	bA = jo
	goto aP
cl:
	jp = *(*int32)(unsafe.Add(a, uint32(o)))
	cw = jp
	bB = bA
	goto aO
aN:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	eW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	jF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cz = 2
	eX = *(*int32)(unsafe.Add(a, uint32(S)+16))
	eY = 25
	eZ = 31
	e0 = 7
	bC = Fn8378(m, b+132, jF+jG+cz, eX<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eX)>>(uint(cz)%32))&e0|(eW<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eW)>>(uint(cz)%32))&e0))
	a = m.M
	if bC != 0 {
		goto cm
	}
	ai = S
	aj = 0
	ak = bz
	al = v
	am = aT
	goto d
cj:
	js = m.G27
	if cx == js {
		jt = m.G27
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, ah)
		a = m.M
		aU = jv
		goto Y
	}
	jw = m.G25
	if cx == jw {
		jx = m.G25
		jy = *(*int32)(unsafe.Add(a, uint32(jx)+44))
		jz = m.T0[jy].(func(*base.Module, int32) int32)(m, ah)
		a = m.M
		aU = jz
		goto Y
	}
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[42])))
	jC = m.Env.PyObject_Format(m, ah, jB)
	a = m.M
	aU = jC
	goto Y
cm:
	e1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e1 {
		goto aQ
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e2
	if e2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e3 {
		aB = bC
		goto h
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e4
	if e4 != 0 {
		aB = bC
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aB = bC
	goto h
b8:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cn
	}
	jJ = m.G20
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, e7, jK)
	a = m.M
	if jL == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	e8 = Fn8163(m, cA)
	a = m.M
	if e8 == 0 {
		goto aL
	}
	g = e8
	goto aG
b9:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto co
	}
	jO = m.G20
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, fb, jP)
	a = m.M
	if jQ == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fc = Fn8163(m, cB)
	a = m.M
	if fc == 0 {
		goto aM
	}
	D = fc
	goto aH
ca:
	jU = m.Env.PyObject_GetAttr(m, D, fd)
	a = m.M
	E = jU
	goto cb
cc:
	cC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fh {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fh + 1
cp:
	fi = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fi {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fi + 1
cq:
	fj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fj {
		goto aR
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	aC = cD
	aX = cC
	fl = b + 96
	fm = 1
	goto cd
ce:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(jX)+16))
	if fr == 0 {
		fs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs + 52958
		jY = m.G17
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
		j0 = m.Env.PyErr_Format(m, jZ, fs+67446, b+16)
		a = m.M
		ai = g
		aj = bD
		ak = F
		al = u
		am = p
		goto d
	}
	ft = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[44])))
	j3 = m.Env.PyDict_SetItem(m, p, j2, fr)
	a = m.M
	if j3 < ft {
		ai = g
		aj = ft
		ak = F
		al = u
		am = p
		goto d
	}
	bE = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[45])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j7 = m.Env.PyDict_SetItem(m, p, j5, j6)
	a = m.M
	if j7 < bE {
		ai = g
		aj = bE
		ak = F
		al = u
		am = p
		goto d
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j8 == 0 {
		goto cr
	}
	j9 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[46])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if fv == 0 {
		goto cs
	}
	fw = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, cF, fu)
	a = m.M
	if fw == 0 {
		ai = g
		aj = bE
		ak = F
		al = u
		am = p
		goto d
	}
	T = fw
Z:
	fz = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[46])))
	kg = m.Env.PyDict_SetItem(m, p, kf, T)
	a = m.M
	if fz <= kg {
		goto ct
	}
	an = g
	ao = fz
	ap = 0
	bI = F
	aq = u
	ar = p
	as = T
	goto A
cr:
	kb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[47])))
	fy = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fy {
		T = cG
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fy + 1
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[47])))
	T = kd
	goto Z
cs:
	fx = m.Env.PyObject_GetAttr(m, cF, fu)
	a = m.M
	if fx == 0 {
		ai = g
		aj = bE
		ak = F
		al = u
		am = p
		goto d
	}
	T = fx
	goto Z
ct:
	fA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aS:
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = m.G32
	if kh == ki {
		goto cu
	}
	aY = g
	fG = b + 96 | 4
	cJ = 0
	fH = -2147483645
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	bF = Fn8153(m, aY, fG, fH, 0)
	a = m.M
	Fn8127(m, cJ)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fI {
		goto aT
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fJ
	if fJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		goto aU
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aU:
	fM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fM {
		goto aV
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fN
	if fN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aV:
	if bF != 0 {
		goto cw
	}
	aZ = F
	a0 = 0
	goto g
cu:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fC {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fC + 1
cx:
	fD = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fD {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fD + 1
cy:
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fE {
		goto aW
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fF
	if fF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aW:
	aY = cH
	fG = b + 96
	cJ = cI
	fH = 4
	goto cv
cw:
	fO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fO {
		goto aX
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fP
	if fP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aX:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fQ {
		goto aY
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = fR
	if fR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aY:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	kl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn8127(m, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	km = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn8127(m, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	kn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn8127(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	Fn8342(m, l1, s, r, t)
	a = m.M
	goto ag
bt:
	cX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ga {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ga + 1
cz:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if a1 != 0 {
		goto cA
	}
	cY = 0
aZ:
	a2 = cY
	a3 = cX
	gd = G
	goto bu
cA:
	gb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gb {
		cY = a1
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gb + 1
	cY = a1
	goto aZ
ba:
	kv = m.Env.PyObject_GetAttr(m, c0, gv)
	a = m.M
	aF = kv
	goto bb
bc:
	bP = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gx {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gx + 1
cB:
	gy = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gy {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gy + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bP
	gz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gz {
		goto a0
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gA
	if gA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a0:
	gB = b + 96
	a4 = bP
	aG = c1
	gC = 2
	goto bd
be:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto a1
	}
	kD = m.G20
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_GivenExceptionMatches(m, gQ, kE)
	a = m.M
	if kF != 0 {
		goto cD
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gR
	h = l1
	i = gR
	j = 317
	k = d
	l = e
	n = f
	goto a
a1:
	c4 = Fn8163(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c4
	if c4 == 0 {
		goto u
	}
	at = c4
	goto bg
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
bh:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto cE
	}
	kI = m.G20
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_GivenExceptionMatches(m, gU, kJ)
	a = m.M
	if kK == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	gV = Fn8163(m, c5)
	a = m.M
	if gV == 0 {
		goto u
	}
	H = gV
	goto al
bi:
	kO = m.Env.PyObject_GetAttr(m, H, gW)
	a = m.M
	A = kO
	goto bj
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < g0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = g0 + 1
cF:
	g1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g1 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	g2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g2 {
		goto a2
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g3
	if g3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a2:
	aI = c6
	a7 = bQ
	g4 = b + 96
	g5 = 1
	goto bl
bm:
	hc = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[44])))
	kX = m.Env.PyDict_SetItem(m, C, kW, ha)
	a = m.M
	if kX < hc {
		db = l1
		dc = C
		dd = hc
		de = V
		df = d
		dg = e
		dh = f
		di = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	kY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kZ = m.Env.PyDict_Update(m, C, kY)
	a = m.M
	if -1 < kZ {
		goto cH
	}
	c8 = 0
	k0 = m.G4
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_ExceptionMatches(m, k1)
	a = m.M
	if k2 == c8 {
		bT = l1
		bU = c8
		bV = V
		bW = d
		bX = e
		bY = f
		bZ = B
		goto j
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k5
	k6 = m.G1
	k7 = m.G16
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+58801, b+80)
	a = m.M
	bT = l1
	bU = c8
	bV = V
	bW = d
	bX = e
	bY = f
	bZ = B
	goto j
cH:
	la = *(*int32)(unsafe.Add(a, uint32(at)+4))
	lb = m.G32
	if la == lb {
		goto cI
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	au = lc
	W = 0
	bR = b + 96 | 4
	bS = -2147483645
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = le
	hh = 0
	ba = Fn8153(m, au, bR, bS, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ba
	if W == hh {
		goto ab
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hi {
		goto ab
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hj
	if hj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	hk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hk {
		goto a3
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hl
	if hl != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a3:
	hm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hm {
		goto a4
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hn
	if hn != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hp {
		goto a5
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hq
	if hq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a5:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hr
	if ba == hr {
		h = l1
		i = ho
		j = V
		k = d
		l = e
		n = f
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hs {
		goto a6
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ht
	if ht != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	Fn8127(m, e)
	a = m.M
	Fn8127(m, d)
	a = m.M
	Fn8127(m, f)
	a = m.M
	goto ag
cI:
	aJ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hd {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hd + 1
cJ:
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < he {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = he + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	c9 = 4
	da = b + 96
	hf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hf {
		au = aJ
		W = a9
		bR = da
		bS = c9
		goto aa
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hg
	if hg != 0 {
		au = aJ
		W = a9
		bR = da
		bS = c9
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	au = aJ
	W = a9
	bR = da
	bS = c9
	goto aa
}
func Fn8410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, hG, b, hH, cd, ce, cU, hI, hJ, ab, bh, hK, hL, hM, bi, cV int32
	var c, bj, hN, cW, hO, cX, hP, bk, hQ, hR, hS, cY, cZ, hT, O, cf int32
	var c0, hU, hV, c1, hW, hX, hY, h, c2, c3, c4, hZ, c5, h0, h1, h2 int32
	var cg, h3, h4, c6, c7, h5, ch, ac, c8, h6, c9, da, db, h7, h8, ci int32
	var cj, dc, dd, h9, au, V, de, ad, df, dg, ck, d, i, B, j, k int32
	var l, t, dh, n, cl, ia, ib, bl, di, dj, dk, x, dl, dm, P, dn int32
	var do, dp, dq, ic, id, dr, ie, ig, ih, u, ds, ii, ij, dt, du, dv int32
	var bm, ik, dw, il, bn, cm, bo, bp, dx, bq, br, aW, o, Q, v, p int32
	var f, ae, im, in, dy, io, cn, dz, co, dA, dB, cp, bs, cq, dC, ip int32
	var iq, ir, dD, dE, cr, dF, is, cs, it, aX, dG, dH, iu, iv, iw, dI int32
	var R, ix, dJ, iy, dK, iz, iA, C, av, dL, dM, y, dN, dO, iB, iC int32
	var aw, dP, dQ, dR, iD, iE, iF, dS, dT, ct, iG, iH, iI, iJ, iK, iL int32
	var dU, dV, iM, iN, bt, bu, dW, dX, dY, dZ, ax, aY, d0, d1, ay, d2 int32
	var d3, d4, d5, d6, d7, bv, iO, d8, iP, d9, iQ, iR, af, ea, iS, eb int32
	var ec, ed, ee, iT, cu, ef, eg, eh, q, ei, ej, ek, el, iU, iV, em int32
	var iW, iX, iY, e, en, iZ, i0, eo, i1, i2, i3, az, ep, i4, eq, er int32
	var es, et, eu, ev, aZ, ew, ex, ey, ez, i5, i6, g, eA, eB, cv, i7 int32
	var i8, i9, ja, eC, eD, eE, ag, eF, eG, eH, jb, cw, jc, a0, eI, eJ int32
	var jd, je, jf, eK, S, jg, eL, jh, eM, ji, jj, T, eN, eO, eP, jk int32
	var jl, cx, cy, eQ, eR, eS, eT, eU, a1, aA, eV, eW, jm, eX, eY, eZ int32
	var e0, U, jn, jo, jp, jq, e1, e2, e3, e4, e5, jr, e6, js, e7, a2 int32
	var z, jt, a3, ju, jv, jw, cz, jx, jy, jz, jA, jB, jC, jD, jE, e8 int32
	var e9, r, fa, fb, a4, s, fc, fd, jF, jG, jH, jI, fe, ff, fg, fh int32
	var jJ, cA, jK, a5, fi, fj, jL, jM, jN, fk, cB, ah, jO, fl, jP, fm int32
	var jQ, jR, ai, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, bw, jS, jT int32
	var jU, fx, cC, bx, a6, jV, fy, fz, fA, fB, by, jW, fC, fD, jX, cD int32
	var fE, cE, jY, bz, D, fF, bA, aj, bB, fG, fH, jZ, bC, fI, bD, bE int32
	var bF, j0, fJ, j1, fK, j2, fL, j3, cF, cG, cH, cI, fM, j4, fN, fO int32
	var j5, fP, W, j6, j7, cJ, fQ, fR, fS, fT, bG, fU, fV, j8, j9, fW int32
	var ka, kb, kc, ak, kd, ke, cK, fX, fY, fZ, f0, f1, f2, kf, cL, kg int32
	var a7, f3, f4, kh, ki, kj, f5, cM, al, kk, f6, kl, f7, km, kn, w int32
	var f8, f9, am, ko, ga, kp, gb, kq, kr, gc, ks, kt, ku, kv, gd, cN int32
	var ge, gf, gg, gh, a8, cO, kw, cP, gi, gj, kx, gk, gl, gm, ky, gn int32
	var kz, gp, kA, kB, X, cQ, bH, kC, gq, kD, kE, kF, kG, kH, Y, gr int32
	var gs, cR, E, bI, kI, kJ, kK, A, gt, gu, gv, kL, gw, kM, gx, kN int32
	var kO, an, kP, kQ, Z, gy, kR, kS, a9, gz, gA, gB, gC, gD, gE, gF int32
	var cS, gG, gH, gI, gJ, gK, gL, gM, aa, gN, gO, gP, gQ, gR, ba, bb int32
	var bc, gS, gT, gU, gV, bd, gW, gX, bJ, bK, bL, bM, bN, gY, bO, bP int32
	var bQ, bR, gZ, F, G, H, I, J, K, L, N, g0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, g9, ha, be, ao, bS, bT, bU, bV, bW, bX, bY, bZ, b0, hb, ap int32
	var b1, b2, aq, b3, b4, b5, b6, b7, ar, b8, as, b9, hc, hd, ca, he int32
	var hf, cb, hg, hh, hi, hj, hk, hl, hm, hn, ho, aO, aP, aQ, at, aR int32
	var aS, aT, aU, aV, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int32
	var hB, hC, cc, hD, hE, hF, bf, bg int32
	var kT int64
	_, _, _, _, _ = hM, hS, h2, jX, kF
	cT = 0
	hG = m.G0
	b = hG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	hH = m.G1
	kT = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kT
	if l3 == cT {
		goto X
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto d
	}
	if cd == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 22340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 107070
	hQ = m.G16
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, bk+106450, b+32)
	a = m.M
d:
	hF = m.G1
	Fn8160(m, hF+22315, 371, hF+1010)
	a = m.M
	bf = 0
	bg = b
h:
	m.G0 = bg + 128
	return bf
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	cf = 0
	if O == cf {
		be = cf
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hU = m.G9
	hV = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[50])))
	if c0 == hU {
		goto bc
	}
	hW = m.G10
	if c0 != hW {
		goto bd
	}
bc:
	hX = Fn8361(m, O, c1)
	a = m.M
	h = hX
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		be = cf
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c2 {
		goto aa
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c3
	if c3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	hZ = m.G5
	if h != hZ {
		goto bf
	}
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c5 + 21344
	h0 = m.G4
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, c5+106710, b)
	a = m.M
	be = c4
i:
	ao = 0
	bS = ao
	bT = ao
	bU = ao
	bV = ao
	bW = ao
	bX = 372
	bY = be
	bZ = ao
	b0 = ao
o:
	hb = 0
	ap = hb
	b1 = bS
	b2 = bT
	aq = b
	b3 = bU
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	ar = bZ
	b8 = b0
	as = hb
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)+96))
	if b9 == 0 {
		goto q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hc {
		goto q
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hd
	if hd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
q:
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	if ca == 0 {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < he {
		goto r
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hf
	if hf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if cb == 0 {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hg {
		goto s
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hh
	if hh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
s:
	if ar == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	hk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hk {
		goto u
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hl
	if hl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if ap == 0 {
		goto v
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hm {
		goto v
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hn
	if hn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	ho = m.G1
	Fn8160(m, ho+22315, b6, ho+1010)
	a = m.M
	aO = 0
	aP = b1
	aQ = b2
	at = aq
	aR = b3
	aS = b4
	aT = b5
	aU = b7
	aV = b8
ab:
	if aU == 0 {
		goto w
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hp {
		goto w
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hq
	if hq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if aQ == 0 {
		goto x
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hr {
		goto x
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hs
	if hs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
x:
	if aV == 0 {
		goto y
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ht {
		goto y
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hu
	if hu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
y:
	if aR == 0 {
		goto z
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hv {
		goto z
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hw
	if hw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
z:
	if aP == 0 {
		goto A
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hx {
		goto A
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hy
	if hy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
A:
	if aS == 0 {
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto B
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hA
	if hA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
B:
	if aT == 0 {
		goto C
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hB {
		goto C
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hC
	if hC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	cc = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if cc == 0 {
		bf = aO
		bg = at
		goto h
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hD {
		bf = aO
		bg = at
		goto h
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hE
	if hE != 0 {
		bf = aO
		bg = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bf = aO
	bg = at
	goto h
bg:
	hT = m.Env.PyObject_GetAttr(m, c, cW)
	a = m.M
	O = hT
	goto Z
bh:
	if ab == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ
	if cZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
D:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	hN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[51])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if cX == bj {
		goto bg
	}
	hP = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	O = hP
	goto Z
X:
	if l2 != 1 {
		goto bb
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	c = bi
	goto D
Y:
	hI = m.G1
	hJ = Fn8329(m, l3, l1+l2<<2, b+112, b+84, l2, cd, hI+22340)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if hJ < 0 {
		goto bh
	}
	if l2 != 0 {
		c = ab
		goto D
	}
	if ab != 0 {
		c = ab
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 22340
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 107070
	hK = m.G16
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bh+106450, b+64)
	a = m.M
	goto d
ba:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cU + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	goto Y
bd:
	hY = m.Env.PyObject_GetItem(m, O, c1)
	a = m.M
	h = hY
	goto be
bf:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h3 = m.G9
	h4 = m.G1
	if cg == h3 {
		goto bk
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[52])))
	c7 = m.G10
	h5 = base.B2i32(cg == c7)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h5
	if cg == c7 {
		goto ac
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	if c6 == ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	ac = m.Env.PyObject_VectorcallMethod(m, c6, b+112, int32(-2147483647), int32(0))
	a = m.M
	if ac != 0 {
		goto bm
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c8
	be = c8
	goto i
ad:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	ck = b + 116
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	i = d
	B = d
	j = d
	k = d
	l = d
	t = d
	dh = de
	n = d
bn:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	ia = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ib = Fn8411(m, ad, ia, b+108, b+96, b+92, dh)
	a = m.M
	switch ib + 1 {
	case 0:
		aB = cl
		aC = i
		aD = B
		aE = b
		aF = j
		aG = k
		aH = l
		aI = 372
		aJ = t
		aK = ad
		aL = d
		aM = n
		aN = cl
		goto E
	case 1:
		goto bo
	default:
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto F
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dk
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == dk {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	P = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if P != 0 {
		goto bp
	}
	dn = 0
	g0 = dn
	g1 = i
	g2 = j
	g3 = k
	g4 = l
	g5 = 373
	g6 = d
	g7 = n
	g8 = dn
bq:
	aB = g0
	aC = g1
	aD = x
	aE = b
	aF = g2
	aG = g3
	aH = g4
	aI = g5
	aJ = bl
	aK = ad
	aL = g6
	aM = g7
	aN = g8
E:
	g9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < g9 {
		ap = aB
		b1 = aC
		b2 = aD
		aq = aE
		b3 = aF
		b4 = aG
		b5 = aH
		b6 = aI
		b7 = aJ
		ar = aL
		b8 = aM
		as = aN
		goto p
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ha
	if ha != 0 {
		ap = aB
		b1 = aC
		b2 = aD
		aq = aE
		b3 = aF
		b4 = aG
		b5 = aH
		b6 = aI
		b7 = aJ
		ar = aL
		b8 = aM
		as = aN
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ap = aB
	b1 = aC
	b2 = aD
	aq = aE
	b3 = aF
	b4 = aG
	b5 = aH
	b6 = aI
	b7 = aJ
	ar = aL
	b8 = aM
	as = aN
	goto p
af:
	de = 0
	ad = ac
	goto ad
e:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if V != 0 {
		de = au
		ad = V
		goto ad
	}
	be = 0
	goto i
bl:
	h9 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	au = ch
	V = h9
	goto e
bm:
	db = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h7 = m.G13
	if db == h7 {
		goto af
	}
	h8 = m.G11
	if db == h8 {
		goto af
	}
	ci = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	cj = 0
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dc {
		au = cj
		V = ci
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dd
	if dd != 0 {
		au = cj
		V = ci
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	au = cj
	V = ci
	goto e
ac:
	h6 = m.Env.PyDict_Size(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c9 {
		au = 1
		V = h
		goto e
	}
	da = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9 + da
	au = da
	V = h
	goto e
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1
	goto ac
a:
	g0 = F
	g1 = G
	g2 = H
	g3 = I
	g4 = J
	g5 = K
	g6 = L
	g7 = P
	g8 = N
	goto bq
j:
	gZ = 0
	F = gZ
	G = bO
	H = bP
	I = bQ
	J = bR
	K = 374
	L = d
	N = gZ
	goto a
H:
	gY = 0
	F = gY
	G = o
	H = q
	I = p
	J = f
	K = 375
	L = d
	N = gY
	goto a
k:
	F = bJ
	G = e
	H = q
	I = aZ
	J = bK
	K = bL
	L = bM
	N = bN
	goto a
I:
	gX = 0
	bJ = gX
	bK = f
	bL = cv
	bM = d
	bN = gX
	goto k
f:
	gW = 0
	bJ = bd
	bK = f
	bL = cv
	bM = gW
	bN = gW
	goto k
ag:
	bJ = gS
	bK = s
	bL = gT
	bM = gU
	bN = gV
	goto k
g:
	gS = ba
	gT = bb
	gU = 0
	gV = bc
	goto ag
J:
	ba = 0
	bb = fx
	bc = bw
	goto g
ah:
	F = gP
	G = bG
	H = q
	I = aZ
	J = s
	K = 380
	L = gQ
	N = gR
	goto a
ai:
	gP = gN
	gQ = 0
	gR = gO
	goto ah
b:
	gN = aa
	gO = 0
	goto ai
K:
	aa = 0
	goto b
bo:
	gk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gk {
		goto aj
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gl
	if gl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gm
	ky = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[50])))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if gp == gm {
		goto br
	}
	kA = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	X = kA
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	cQ = 382
	bH = 0
	if X == bH {
		bS = i
		bT = B
		bU = j
		bV = k
		bW = l
		bX = cQ
		bY = t
		bZ = bH
		b0 = n
		goto o
	}
	kC = m.G5
	if X != kC {
		goto bt
	}
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq + 24174
	kD = m.G4
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, gq+106710, b+16)
	a = m.M
	bS = i
	bT = B
	bU = j
	bV = k
	bW = l
	bX = cQ
	bY = t
	bZ = bH
	b0 = n
	goto o
bp:
	if n == 0 {
		goto L
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto L
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	dq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ic = m.G9
	id = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[53])))
	if dq == ic {
		goto bu
	}
	ie = m.G10
	if dq != ie {
		goto bv
	}
bu:
	ig = Fn8361(m, x, dr)
	a = m.M
	u = ig
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u == 0 {
		bO = i
		bP = j
		bQ = k
		bR = l
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ii = m.G11
	if ds == ii {
		goto bx
	}
	ij = m.G13
	if ds != ij {
		goto by
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if dt <= 1073741823 {
		goto bz
	}
	bq = u
	br = 0
	aW = 0
M:
	o = i
	Q = bq
	v = j
	p = k
	f = l
	ae = br
bA:
	if aW != 0 {
		goto bB
	}
	im = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	in = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if im != in {
		goto bC
	}
	if dy <= ae {
		goto l
	}
	io = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(io+ae<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dz < 1073741824 {
		dB = dz
		cp = cn
		goto ak
	}
	bs = cn
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	q = bs
	ei = ae + 1
bD:
	if v == 0 {
		goto N
	}
	ej = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ej {
		goto N
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ek
	if ek != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iU = m.G9
	iV = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[54])))
	if el == iU {
		goto bE
	}
	iW = m.G10
	if el != iW {
		goto bF
	}
bE:
	iX = Fn8361(m, q, em)
	a = m.M
	e = iX
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e == 0 {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iZ = m.G9
	i0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[55])))
	if en == iZ {
		goto bH
	}
	i1 = m.G10
	if en != i1 {
		goto bI
	}
bH:
	i2 = Fn8361(m, q, eo)
	a = m.M
	az = i2
bJ:
	if az == 0 {
		goto H
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	i4 = m.G9
	eq = Fn8153(m, i4, ck, -2147483647, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < er {
		goto am
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = es
	if es != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
am:
	if eq == 0 {
		goto H
	}
	if o == 0 {
		goto O
	}
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < et {
		goto O
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	if eu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == ev {
		goto P
	}
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto P
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ey {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ey + 1
bK:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ez
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	g = m.Env.PyObject_VectorcallMethod(m, i6, b+112, int32(-2147483647), ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	cv = 376
	if g == 0 {
		goto I
	}
	i7 = m.G26
	if g == i7 {
		goto ao
	}
	i8 = m.G14
	if g == i8 {
		goto ao
	}
	i9 = m.G5
	if g != i9 {
		goto bL
	}
ao:
	ja = m.G26
	eE = base.B2i32(g == ja)
bM:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if eE == 0 {
		goto bN
	}
	if 1073741823 < ag {
		goto ap
	}
	eF = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	eH = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[31])))
	cw = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[57])))
	jc = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jb, cw, jc)
	a = m.M
	if a0 == eG {
		goto bO
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		S = a0
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eI + 1
	S = a0
aq:
	jg = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[58])))
	jh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if eM == 0 {
		goto bP
	}
	ji = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, S, eL)
	a = m.M
	T = ji
bQ:
	if T != 0 {
		goto bR
	}
	eN = 0
	bJ = eN
	bK = f
	bL = cv
	bM = S
	bN = eN
	goto k
bv:
	ih = m.Env.PyObject_GetItem(m, x, dr)
	a = m.M
	u = ih
	goto bw
ar:
	if 1073741823 < cm {
		bq = bn
		br = bo
		aW = bp
		goto M
	}
	dx = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		bq = bn
		br = bo
		aW = bp
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bq = bn
	br = bo
	aW = bp
	goto M
by:
	bm = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	if bm == 0 {
		bO = i
		bP = j
		bQ = k
		bR = l
		goto j
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ik)+112))
	if dw == 0 {
		bO = i
		bP = j
		bQ = k
		bR = l
		goto j
	}
	il = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = bm
	cm = il
	bo = -1
	bp = dw
	goto ar
bz:
	du = dt + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	dv = 0
	bn = u
	cm = du
	bo = dv
	bp = dv
	goto ar
l:
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
as:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	dF = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[31])))
	cs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[59])))
	it = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, is, cs, it)
	a = m.M
	if aX == cr {
		goto bS
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dG {
		R = aX
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dG + 1
	R = aX
at:
	ix = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[60])))
	iy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dK == 0 {
		goto bT
	}
	iz = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, R, dJ)
	a = m.M
	C = iz
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	av = 381
	if C != 0 {
		goto bV
	}
	F = 0
	G = o
	H = v
	I = p
	J = f
	K = av
	L = d
	N = R
	goto a
bB:
	cq = m.T0[aW].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if cq != 0 {
		q = cq
		ei = ae
		goto bD
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto l
	}
	ip = m.G15
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = Fn8194(m, dC, iq)
	a = m.M
	if ir == 0 {
		bO = o
		bP = v
		bQ = p
		bR = f
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ak:
	*(*int32)(unsafe.Add(a, uint32(cp))) = dB + 1
	bs = cp
	goto al
bC:
	if dy <= ae {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(Q+ae<<2+16)))
	dA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dA {
		bs = co
		goto al
	}
	dB = dA
	cp = co
	goto ak
au:
	eh = 0
	F = eh
	G = o
	H = v
	I = p
	J = f
	K = eg
	L = d
	N = eh
	goto a
av:
	eg = 381
	goto au
bS:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bW
	}
	iu = m.G20
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, dH, iv)
	a = m.M
	if iw == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dI = Fn8163(m, cs)
	a = m.M
	if dI == 0 {
		goto av
	}
	R = dI
	goto at
bT:
	iA = m.Env.PyObject_GetAttr(m, R, dJ)
	a = m.M
	C = iA
	goto bU
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto aw
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		eg = av
		goto au
	}
	dN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dN + 1
bX:
	dO = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	aw = m.Env.PyObject_VectorcallMethod(m, iC, b+112, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto ax
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	if aw == 0 {
		F = y
		G = o
		H = v
		I = p
		J = f
		K = av
		L = d
		N = 0
		goto a
	}
	dR = 0
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[62])))
	iF = m.Env.PyDict_SetItem(m, y, iE, aw)
	a = m.M
	if !(dR <= iF) {
		F = y
		G = o
		H = v
		I = p
		J = f
		K = av
		L = aw
		N = dR
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dS {
		goto ay
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT
	if dT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	ct = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	iH = m.G10
	if ct == iH {
		goto az
	}
	if iG&536870912 != 0 {
		goto az
	}
	iI = m.G10
	iJ = m.Env.PyType_IsSubtype(m, ct, iI)
	a = m.M
	if iJ == 0 {
		goto bY
	}
az:
	iK = Fn8412(m, y, P)
	a = m.M
	dU = iK
bZ:
	dV = 0
	if dV <= dU {
		goto b0
	}
	F = dV
	G = o
	H = v
	I = p
	J = f
	K = av
	L = 0
	N = y
	goto a
bY:
	iL = Fn8413(m, y, P)
	a = m.M
	dU = iL
	goto bZ
b0:
	iM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iN = m.G32
	if iM == iN {
		goto b1
	}
	ax = 0
	aY = C
	d0 = -2147483647
	d1 = ck
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = m.Env.PyObject_VectorcallDict(m, aY, d1, d0, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	if ax == 0 {
		goto Q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto aA
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aB:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	if ay == bv {
		cu = bv
		goto R
	}
	iO = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[50])))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if d9 == 0 {
		goto b3
	}
	iQ = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	af = iQ
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if af == 0 {
		cu = bv
		goto R
	}
	ea = 0
	iS = m.Env.PyObject_SetItem(m, af, bl, ay)
	a = m.M
	if iS < ea {
		cu = ea
		goto R
	}
	eb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eb {
		goto aC
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ec
	if ec != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto aD
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ee
	if ee != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aD:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = o
	B = x
	j = v
	k = p
	l = f
	t = bl
	dh = iT
	n = P
	goto bn
b1:
	bt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dW {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dW + 1
b5:
	dX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dX {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dX + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto aE
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dZ
	if dZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	ax = bt
	aY = bu
	d0 = 2
	d1 = b + 112
	goto b2
R:
	ef = 0
	F = cu
	G = o
	H = v
	I = p
	J = f
	K = av
	L = ef
	N = ef
	goto a
b3:
	iR = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	af = iR
	goto b4
bF:
	iY = m.Env.PyObject_GetItem(m, q, em)
	a = m.M
	e = iY
	goto bG
bI:
	i3 = m.Env.PyObject_GetItem(m, q, eo)
	a = m.M
	az = i3
	goto bJ
bL:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if eD < eC {
		bd = eC
		goto f
	}
	eE = eD
	goto bM
c:
	if f == 0 {
		goto S
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fc {
		goto S
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fd
	if fd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	jF = m.G26
	if s == jF {
		goto aF
	}
	jG = m.G14
	if s == jG {
		goto aF
	}
	jH = m.G5
	if s != jH {
		goto b7
	}
aF:
	jI = m.G26
	fg = base.B2i32(s == jI)
b8:
	if fg == 0 {
		goto aG
	}
	fh = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[31])))
	cA = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[59])))
	jK = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cA, jK)
	a = m.M
	if a5 == 0 {
		goto b9
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fi {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fi + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	ah = a5
cb:
	jO = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[63])))
	jP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if fm == 0 {
		goto cc
	}
	jQ = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, ah, fl)
	a = m.M
	ai = jQ
cd:
	fn = 377
	if ai != 0 {
		goto ce
	}
	fo = fn
cf:
	fp = 0
	gS = fp
	gT = fo
	gU = d
	gV = fp
	goto ag
bN:
	if ag < 1073741824 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	s = g
	goto c
bO:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto ch
	}
	jd = m.G20
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, eJ, je)
	a = m.M
	if jf == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	eK = Fn8163(m, cw)
	a = m.M
	if eK == 0 {
		goto I
	}
	S = eK
	goto aq
cg:
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if ag == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	s = g
	goto c
bP:
	jj = m.Env.PyObject_GetAttr(m, S, eL)
	a = m.M
	T = jj
	goto bQ
bR:
	eO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eO {
		goto aI
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eP
	if eP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	jk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jl = m.G32
	if jk == jl {
		goto ci
	}
	eU = -2147483647
	a1 = T
	aA = 0
	eV = ck
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	eW = 0
	jm = Fn8153(m, a1, eV, eU, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jm
	if aA == eW {
		goto T
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	eZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eZ {
		goto aJ
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e0
	if e0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aJ:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U != 0 {
		goto ck
	}
	bd = 0
	goto f
ci:
	cx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eQ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eQ + 1
cl:
	eR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eR {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eR + 1
cm:
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto aK
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	eU = 2
	a1 = cx
	aA = cy
	eV = b + 112
	goto cj
ck:
	jn = m.G26
	if U == jn {
		goto aL
	}
	jo = m.G14
	if U == jo {
		goto aL
	}
	jp = m.G5
	if U != jp {
		goto cn
	}
aL:
	jq = m.G26
	e3 = base.B2i32(U == jq)
co:
	e4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	if e3 == 0 {
		goto cp
	}
	jr = m.G14
	e6 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < e6 {
		goto cq
	}
	js = m.G14
	*(*int32)(unsafe.Add(a, uint32(js))) = e6 + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e7
	s = e7
	goto c
cn:
	e1 = 0
	e2 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if e2 < e1 {
		bd = e1
		goto f
	}
	e3 = e2
	goto co
cp:
	a2 = 0
	z = Fn8406(m, e, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z == a2 {
		bd = a2
		goto f
	}
	jt = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[64])))
	ju = m.G5
	if a3 != ju {
		goto cr
	}
	jv = m.G5
	jw = m.G14
	if z != jv {
		goto m
	}
	r = jw
n:
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto aN
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a4 < 1073741824 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = r
	goto c
m:
	e9 = m.Env.PyObject_RichCompare(m, z, a3, int32(3))
	a = m.M
	if e9 == 0 {
		bd = a2
		goto f
	}
	r = e9
	goto n
cr:
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jx = m.G25
	if cz == jx {
		goto m
	}
	jy = m.G27
	if cz != jy {
		goto ct
	}
	jz = m.G14
	if z == a3 {
		r = jz
		goto n
	}
	goto m
ct:
	jA = m.G33
	if cz != jA {
		goto m
	}
	jB = m.G14
	if z == a3 {
		r = jB
		goto n
	}
	jC = m.G26
	jD = m.G14
	jE = m.Env.PyUnicode_Equal(m, z, a3)
	a = m.M
	if jE != 0 {
		goto cu
	}
	e8 = jC
cv:
	r = e8
	goto n
cu:
	e8 = jD
	goto cv
cs:
	*(*int32)(unsafe.Add(a, uint32(r))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	if a4 == 1073741823 {
		s = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = r
	goto c
aO:
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fU + 1
cw:
	fV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j8 = m.G9
	j9 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[65])))
	if fV == j8 {
		goto cx
	}
	ka = m.G10
	if fV != ka {
		goto cy
	}
cx:
	kb = Fn8361(m, q, fW)
	a = m.M
	ak = kb
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if ak != 0 {
		goto cA
	}
	gP = c
	gQ = d
	gR = 0
	goto ah
aG:
	bw = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[66])))
	jU = m.Env.PyDict_SetItem(m, aZ, jT, e)
	a = m.M
	if bw <= jU {
		goto cB
	}
	ba = 0
	bb = 378
	bc = bw
	goto g
aP:
	ba = fw
	bb = 377
	bc = 0
	goto g
b7:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ff < fe {
		fw = fe
		goto aP
	}
	fg = ff
	goto b8
ce:
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fq {
		goto aQ
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fr
	if fr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	ft = m.Env.PyObject_HasAttrWithError(m, ai, e)
	a = m.M
	if ft == -1 {
		ba = ai
		bb = fn
		bc = fs
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	if ft != 0 {
		goto aG
	}
	bG = e
	goto aO
b9:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto aS
	}
	jL = m.G20
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, fj, jM)
	a = m.M
	if jN != 0 {
		goto cC
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fk
	fw = fk
	goto aP
aS:
	cB = Fn8163(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cB != 0 {
		ah = cB
		goto cb
	}
	fo = 377
	goto cf
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cc:
	jR = m.Env.PyObject_GetAttr(m, ah, fl)
	a = m.M
	ai = jR
	goto cd
cB:
	fx = 379
	cC = m.Env.PyDict_Size(m, P)
	a = m.M
	if cC == -1 {
		goto J
	}
	bx = cC
	a6 = b + 127
cD:
	jV = m.G1
	fy = 100
	fz = base.I32_div_s(bx, fy)
	fA = bx - fz*fy
	fB = fA >> 31
	by = fA ^ fB - fB
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(jV+456416+by<<1))))
	*(*uint16)(unsafe.Add(a, uint32(a6+-3))) = uint16(jW)
	fC = a6 + -2
	if 198 < uint32(bx+99) {
		bx = fz
		a6 = fC
		goto cD
	}
	fD = a6 + -3
	jX = base.B2i32(uint32(by) < 10)
	if uint32(by) < 10 {
		goto cE
	}
	cD = fD
cF:
	fE = b + 126 - cD
	if -1 < cC {
		bz = cD
		D = fE
		goto cG
	}
	if uint32(by) < 10 {
		goto cH
	}
	cE = a6 + -4
cI:
	jY = 45
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(jY)
	bz = cE
	D = fE + 1
cG:
	if D == 1 {
		goto cJ
	}
	fF = 0
	if fF < D {
		goto cK
	}
	bA = fF
cL:
	aj = m.Env.PyUnicode_New(m, bA, int32(127))
	a = m.M
	if aj == 0 {
		goto J
	}
	bB = bA - D
	fG = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if fG&32 == 0 {
		goto cM
	}
	if fG&64 != 0 {
		goto cN
	}
	fH = 28
cO:
	bC = aj + fH
cP:
	if bB < 1 {
		goto aT
	}
	if bB == 0 {
		goto aT
	}
	base.MemoryFill(m, bC, int32(32), bB)
aT:
	if D < 1 {
		W = aj
		goto U
	}
	fI = D & 3
	if uint32(D) < 4 {
		cG = 0
		goto cQ
	}
	bD = 0
cR:
	bE = bC + bB + bD
	bF = bz + bD
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(j0)
	fJ = 1
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+fJ))))
	*(*uint8)(unsafe.Add(a, uint32(bE+fJ))) = uint8(j1)
	fK = 2
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+fK))))
	*(*uint8)(unsafe.Add(a, uint32(bE+fK))) = uint8(j2)
	fL = 3
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+fL))))
	*(*uint8)(unsafe.Add(a, uint32(bE+fL))) = uint8(j3)
	cF = bD + 4
	if D&2147483644 != cF {
		bD = cF
		goto cR
	}
	if fI == 0 {
		W = aj
		goto U
	}
	cG = cF
cQ:
	cH = bC + (cG + bA - D)
	cI = bz + cG
	fM = fI
cS:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(j4)
	fN = 1
	fO = fM + -1
	if fO != 0 {
		cH = cH + fN
		cI = cI + fN
		fM = fO
		goto cS
	}
	W = aj
U:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[67])))
	cJ = m.Env.PyUnicode_Concat(m, j7, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	if cJ == 0 {
		ba = W
		bb = fx
		bc = bw
		goto g
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aU:
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fS {
		goto aV
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fT
	if fT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bG = cJ
	goto aO
cE:
	cD = fC
	goto cF
cH:
	cE = fD
	goto cI
cJ:
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	fP = m.Env.PyUnicode_FromOrdinal(m, j5)
	a = m.M
	if fP == 0 {
		goto J
	}
	W = fP
	goto U
cK:
	bA = D
	goto cL
cM:
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	bC = jZ
	goto cP
cN:
	fH = 20
	goto cO
cy:
	kc = m.Env.PyObject_GetItem(m, q, fW)
	a = m.M
	ak = kc
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cK = m.Env.PyObject_VectorcallMethod(m, ke, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		goto aW
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	if fY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aX:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f1
	if cK == f1 {
		goto K
	}
	f2 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[31])))
	cL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[59])))
	kg = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cL, kg)
	a = m.M
	if a7 == 0 {
		goto cT
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f3 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = f3 + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	al = a7
cV:
	kk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[68])))
	kl = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if f7 == 0 {
		goto cW
	}
	km = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, al, f6)
	a = m.M
	w = km
cX:
	if w == 0 {
		goto K
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f8 {
		goto aY
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f9
	if f9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aY:
	am = m.Env.PyDict_Copy(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		aa = w
		goto b
	}
	ko = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[69])))
	kp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kp)+64))
	if gb == 0 {
		goto cY
	}
	kq = m.G1
	kr = m.Env.Py_EnterRecursiveCall(m, kq+14230)
	a = m.M
	if kr != 0 {
		aa = w
		goto b
	}
	gc = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, w, ga, am)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gc != 0 {
		cN = gc
		goto aZ
	}
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks != 0 {
		aa = w
		goto b
	}
	kt = m.G1
	ku = m.G24
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetString(m, kv, kt+53042)
	a = m.M
	aa = w
	goto b
cT:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto a0
	}
	kh = m.G20
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, f4, ki)
	a = m.M
	if kj != 0 {
		goto cZ
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f5
	aa = f5
	goto b
a0:
	cM = Fn8163(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	if cM == 0 {
		goto K
	}
	al = cM
	goto cV
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cW:
	kn = m.Env.PyObject_GetAttr(m, al, f6)
	a = m.M
	w = kn
	goto cX
aZ:
	ge = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ge {
		goto a1
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gf
	if gf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	gg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	if a8 != 0 {
		goto c0
	}
	gN = 0
	gO = cN
	goto ai
cY:
	gd = m.Env.PyObject_Call(m, w, ga, am)
	a = m.M
	if gd == 0 {
		aa = w
		goto b
	}
	cN = gd
	goto aZ
c0:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = cK
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	kw = m.Env.PyDict_SetItem(m, P, bG, a8)
	a = m.M
	if kw < cO {
		aa = cO
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gi = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gi {
		goto a3
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = gj
	if gj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a3:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	o = bG
	Q = kx
	v = q
	p = aZ
	f = s
	ae = ei
	goto bA
br:
	kB = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	X = kB
	goto bs
bt:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[70])))
	Y = Fn8414(m, X, kH, b+108, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	if Y == 0 {
		bS = i
		bT = B
		bU = j
		bV = k
		bW = l
		bX = cQ
		bY = t
		bZ = bH
		b0 = n
		goto o
	}
	gr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gr {
		goto a4
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	if gs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	E = B
V:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	kI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	kK = Fn8411(m, Y, kI, b+104, bI, b+88, kJ)
	a = m.M
	switch kK + 1 {
	case 0:
		aB = cR
		aC = i
		aD = E
		aE = b
		aF = j
		aG = k
		aH = l
		aI = 382
		aJ = t
		aK = Y
		aL = bI
		aM = n
		aN = bI
		goto E
	case 1:
		goto c1
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gu
	if gu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gv + 1
c2:
	kL = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[50])))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if gx == 0 {
		goto c3
	}
	kN = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, c, gw)
	a = m.M
	an = kN
c4:
	if an != 0 {
		goto c5
	}
	cS = 0
a5:
	aB = cR
	aC = i
	aD = A
	aE = b
	aF = j
	aG = k
	aH = l
	aI = 383
	aJ = t
	aK = Y
	aL = 0
	aM = n
	aN = cS
	goto E
c1:
	gI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gI {
		goto a6
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gJ
	if gJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a6:
	gK = m.G5
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < gL {
		aO = gK
		aP = i
		aQ = E
		at = b
		aR = j
		aS = k
		aT = l
		aU = t
		aV = n
		goto ab
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = gL + 1
	aO = gM
	aP = i
	aQ = E
	at = b
	aR = j
	aS = k
	aT = l
	aU = t
	aV = n
	goto ab
c3:
	kO = m.Env.PyObject_GetAttr(m, c, gw)
	a = m.M
	an = kO
	goto c4
c6:
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gG {
		E = A
		goto V
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gH
	if gH != 0 {
		E = A
		goto V
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	E = A
	goto V
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	kP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	kQ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	if Z == 0 {
		cS = an
		goto a5
	}
	gy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gy {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gy + 1
c7:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[72])))
	a9 = m.Env.PyObject_VectorcallMethod(m, kS, b+112, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gz {
		goto a7
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gA
	if gA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gB {
		goto a8
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gC
	if gC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a8:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gD {
		goto a9
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gE
	if gE != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gF
	if a9 != 0 {
		goto c6
	}
	cS = gF
	goto a5
}
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, he, b, cJ, aN, cK, bz, cL, bA, cM, bB, cN, hf, hg, bC, cO int32
	var bD, cP, bE, cQ, aO, hh, hi, hj, hk, hl, cR, cS, bF, bG, hm, bH int32
	var bI, V, W, hn, ho, hp, hq, cT, J, aP, aQ, bJ, cU, hr, bK, hs int32
	var am, cV, cW, ht, hu, hv, bL, u, hw, hx, hy, hz, cX, cY, cZ, c0 int32
	var c1, c2, hA, bM, hB, an, c3, c4, hC, hD, hE, bN, v, hF, hG, hH int32
	var c5, c6, c7, c8, c9, k, hI, bO, K, hJ, da, bP, db, bQ, dc, hK int32
	var ao, f, g, dd, de, hL, bR, hM, ap, df, dg, hN, hO, hP, dh, w int32
	var hQ, di, hR, dj, hS, hT, s, dk, dl, hU, hV, aR, aS, dm, dn, do int32
	var dp, dq, aq, X, dr, Y, ds, dt, du, dv, dw, aT, dx, dy, dz, dA int32
	var dB, dC, Z, aU, dD, dE, dF, D, dG, aV, dH, dI, dJ, dK, dL, ar int32
	var hW, aW, L, E, hX, dM, hY, hZ, h0, h1, h2, bS, dN, bT, dO, h3 int32
	var dP, bU, dQ, h4, h5, bV, h6, aX, aY, dR, dS, aa, ab, dT, ac, bW int32
	var dU, x, e, ad, aZ, dV, h7, bX, h8, as, dW, dX, h9, ia, ib, dY int32
	var y, ic, dZ, id, d0, ie, ig, h, d1, d2, ih, ii, ij, ik, d3, il int32
	var d4, bY, d5, bZ, b0, d6, d7, b1, d8, im, at, d9, b2, b3, ea, in int32
	var eb, b4, ae, io, ip, iq, a0, b5, ec, b6, ed, ir, ee, b7, ef, is int32
	var eg, au, b8, it, a1, eh, ei, iu, iv, a2, ej, ek, el, em, en, eo int32
	var a3, a4, ep, eq, er, es, a5, et, eu, ev, ew, ex, ey, ez, iw, b9 int32
	var ix, av, eA, eB, iy, iz, iA, eC, ca, z, iB, iC, iD, iE, eD, eE int32
	var eF, eG, eH, eI, iF, iG, t, iH, cb, N, iI, eJ, cc, eK, cd, eL int32
	var iJ, a6, l, n, eM, eN, iK, ce, iL, aw, eO, eP, iM, iN, iO, cf int32
	var O, iP, eQ, iQ, eR, iR, iS, A, eS, eT, eU, iT, iU, af, ax, eV int32
	var eW, cg, ch, eX, eY, P, a7, a8, a9, iV, ba, eZ, e0, e1, e2, ay int32
	var e3, bb, e4, e5, e6, e7, e8, e9, bc, fa, fb, bd, fc, fd, F, ci int32
	var fe, ag, ff, ah, fg, B, c, fh, iW, cj, iX, az, fi, fj, iY, iZ int32
	var i0, ck, Q, i1, fk, i2, fl, i3, i4, j, fm, fn, be, i5, R, i6 int32
	var i7, i8, aA, cl, cm, fo, fp, cn, co, fq, cp, i9, cq, fr, ja, fs int32
	var cr, ft, cs, ct, fu, fv, cu, fw, jb, o, bf, jc, jd, aB, fx, fy int32
	var je, jf, bg, fz, fA, fB, fC, fD, fE, bh, bi, fF, fG, fH, fI, bj int32
	var fJ, fK, fL, fM, fN, fO, fP, jg, cv, jh, aC, fQ, fR, ji, jj, jk int32
	var fS, cw, G, jl, jm, bk, cx, fT, fU, fV, fW, fX, aD, ai, fY, cy int32
	var fZ, f0, f1, f2, f3, f4, aE, aF, f5, bl, f6, f7, f8, f9, cz, ga int32
	var gb, cA, bm, jn, cB, jo, aG, gc, gd, jp, jq, jr, ge, C, js, jt int32
	var cC, cD, gf, gg, gh, gi, gj, aH, aj, gk, aI, gl, gm, gn, gp, cE int32
	var gq, gr, cF, gs, gt, cG, gu, gv, gw, bn, gx, gy, gz, gA, gB, gC int32
	var S, T, gD, bo, gE, gF, gG, gH, cH, gI, gJ, gK, gL, gM, gN, gO int32
	var p, q, r, bp, gP, gQ, gR, ak, al, aJ, U, H, I, bq, gS, gT int32
	var gU, gV, br, gW, gX, gY, gZ, g0, i, d, bs, g1, g2, bt, g3, g4 int32
	var bu, g5, g6, aK, bv, ju, jv, jw, bw, g7, g8, bx, g9, ha, by, hb int32
	var hc, hd, aL, aM int32
	var jx, jy int64
	_, _, _, _ = hj, iv, jf, jw
	cI = 0
	he = m.G0
	b = he - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cJ = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jy
	if l3 == cI {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto o
	}
	if aN == 0 {
		goto ao
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ba
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 8542
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 29262
	hh = m.G16
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aO+106450, b)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto w
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g9 {
		goto w
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ha
	if ha != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		goto x
	}
	hb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hb {
		goto x
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hc
	if hc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	hd = m.G1
	Fn9695(m, hd+8520, 240, hd+3039)
	a = m.M
	aL = 0
	aM = b
q:
	m.G0 = aM + 112
	return aL
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto p
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g7 {
		goto p
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g8
	if g8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 8542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 29262
	ju = m.G16
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, bv+106450, b+32)
	a = m.M
	goto o
bd:
	aK = W + 2
	goto g
be:
	aK = W + 3
	goto g
bf:
	aK = l2 + bG
	goto g
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[75])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[76])))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bK, hs)
	a = m.M
	if am == bJ {
		goto bg
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cV + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	u = am
bi:
	hw = m.G26
	if u == hw {
		goto ar
	}
	hx = m.G14
	if u == hx {
		goto ar
	}
	hy = m.G5
	if u != hy {
		goto bj
	}
ar:
	hz = m.G26
	cZ = base.B2i32(u == hz)
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto as
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if cZ == 0 {
		goto h
	}
	c2 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[75])))
	bM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[77])))
	hB = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bM, hB)
	a = m.M
	if an == 0 {
		goto bl
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		v = an
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
	v = an
at:
	hF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bm
	}
	hH = m.Env.PyObject_IsInstance(m, J, v)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto au
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if hH != 0 {
		goto av
	}
h:
	ez = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[75])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[78])))
	ix = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iw, b9, ix)
	a = m.M
	if av == 0 {
		goto bn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eA + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	z = av
bp:
	iB = m.G26
	if z == iB {
		goto aw
	}
	iC = m.G14
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto bq
	}
aw:
	iE = m.G26
	eF = base.B2i32(z == iE)
br:
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eI
	if eF == eI {
		goto d
	}
	iF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+87)))
	if iG&16 == 0 {
		goto d
	}
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cb = iH
bs:
	N = *(*int32)(unsafe.Add(a, uint32(cb)))
	if N == 0 {
		goto bt
	}
	iI = m.G5
	if N != iI {
		goto bu
	}
bt:
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if eJ != 0 {
		cb = eJ
		goto bs
	}
	cc = 0
	a6 = cc
	l = cc
	n = cc
bv:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eM
	eN = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[75])))
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[78])))
	iL = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iK, ce, iL)
	a = m.M
	if aw == eM {
		goto bw
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	O = aw
by:
	iP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[79])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if eR == 0 {
		goto bz
	}
	iR = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	A = iR
bA:
	if A == 0 {
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto ay
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	iT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iU = m.G32
	if iT == iU {
		goto bB
	}
	P = A
	a7 = eU
	a8 = -2147483645
	a9 = b + 80 | 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	iV = Fn9700(m, P, a9, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto bC
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = a6
	if bb == 0 {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if l == 0 {
		i = ay
		d = b
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e8 {
		i = ay
		d = b
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e9
	if e9 != 0 {
		i = ay
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = ay
	d = b
a:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bs == 0 {
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g1 {
		goto C
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g2
	if g2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
C:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bt == 0 {
		goto D
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto D
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bu == 0 {
		aL = i
		aM = d
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g5 {
		aL = i
		aM = d
		goto q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g6
	if g6 != 0 {
		aL = i
		aM = d
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aL = i
	aM = d
	goto q
aA:
	cR = 3
	cS = l2 & cR
	if cS == cR {
		bI = l2
		goto bD
	}
	bF = b + 64 + l2<<2
	bG = 0
bE:
	hm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hm == 0 {
		goto bf
	}
	bH = bG + 1
	if cS^bH != 3 {
		bF = bF + 4
		bG = bH
		goto bE
	}
	bI = l2 + bH
bD:
	if uint32(l2) < 3 {
		goto r
	}
	V = b + 64 + bI<<2
	W = bI
bF:
	hn = *(*int32)(unsafe.Add(a, uint32(V)))
	if hn == 0 {
		aK = W
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ho != 0 {
		goto bG
	}
	aK = W + 1
	goto g
ba:
	hk = m.G1
	hl = Fn9797(m, l3, cK, b+80, b+64, l2, aN, hk+8542)
	a = m.M
	if hl < 0 {
		goto o
	}
	goto aA
ao:
	if l2 != 3 {
		goto bc
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	goto r
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cN {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cN + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	hf = m.G1
	hg = Fn9797(m, l3, cK, b+80, b+64, l2, aN, hf+8542)
	a = m.M
	if hg < 0 {
		goto o
	}
	if 2 < uint32(l2) {
		goto r
	}
	goto aA
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cM {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	goto ap
bb:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cL {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cL + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto aq
bG:
	hp = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if hp == 0 {
		goto bd
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if hq == 0 {
		goto be
	}
	cT = W + 4
	if cT != 3 {
		V = V + 16
		W = cT
		goto bF
	}
	goto r
j:
	bq = *(*int32)(unsafe.Add(a, uint32(U)+104))
	if bq == 0 {
		goto E
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if I == 0 {
		goto F
	}
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto F
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(U)+100))
	if br == 0 {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gY {
		goto H
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gZ
	if gZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	g0 = m.G1
	Fn9695(m, g0+8520, aJ, g0+3039)
	a = m.M
	i = 0
	d = U
	goto a
e:
	aJ = ak
	U = b
	H = 0
	I = al
	goto j
aB:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	ak = 249
	al = gR
	goto e
aC:
	ak = 249
	al = 0
	goto e
bg:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	ht = m.G20
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cW, hu)
	a = m.M
	if hv == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	bL = Fn9707(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if bL == 0 {
		goto aC
	}
	u = bL
	goto bi
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gP {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gQ
	if gQ != 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aJ = p
	U = b
	H = q
	I = r
	goto j
bj:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bk
	}
	p = 249
	q = cX
	r = 0
	goto c
aD:
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	p = gL
	q = gM
	r = gO
	goto c
s:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = ao
	if bo == 0 {
		goto I
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gE {
		goto I
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gF
	if gF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gG {
		goto J
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gH
	if gH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cH = 0
	if f == cH {
		p = S
		q = cH
		r = T
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gI {
		p = S
		q = cH
		r = T
		goto c
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	gK = 0
	if gJ != 0 {
		p = S
		q = gK
		r = T
		goto c
	}
	gL = S
	gM = gK
	gN = f
	gO = T
	goto aD
t:
	bm = m.G1
	Fn9695(m, bm+8520, 251, bm+3039)
	a = m.M
	Fn9696(m, k, b+108, b+100, b+104)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[75])))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	jo = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cB, jo)
	a = m.M
	if aG == 0 {
		goto bO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gc {
		C = aG
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc + 1
	C = aG
aE:
	js = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jt = m.G32
	if js == jt {
		goto bP
	}
	gj = -2147483645
	aH = C
	aj = 0
	gk = c9
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aI = Fn9700(m, aH, gk, gj)
	a = m.M
	if aj == 0 {
		goto K
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto K
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	gn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gn {
		goto aF
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gp
	if gp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if aI == 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gq {
		goto aG
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr
	if gr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aH:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gu {
		goto aI
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gv
	if gv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	gw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = ao
	if bn == 0 {
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gx {
		goto M
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gy
	if gy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	gz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gz {
		goto N
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gA
	if gA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if f == 0 {
		i = aI
		d = b
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		i = aI
		d = b
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		i = aI
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = aI
	d = b
	goto a
aJ:
	S = 260
	T = 0
	goto s
bl:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bR
	}
	hC = m.G20
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, c4, hD)
	a = m.M
	if hE == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	bN = Fn9707(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	if bN == 0 {
		goto aC
	}
	v = bN
	goto at
av:
	c9 = b + 80 | 4
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bO = hI
bS:
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	if K == 0 {
		goto bT
	}
	hJ = m.G5
	if K != hJ {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if da != 0 {
		bO = da
		goto bS
	}
	bP = 0
	ao = bP
	f = bP
	g = bP
bV:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[75])))
	bR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[76])))
	hM = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bR, hM)
	a = m.M
	if ap == dd {
		goto bW
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		w = ap
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = df + 1
	w = ap
aK:
	hQ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[81])))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dj == 0 {
		goto bX
	}
	hS = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, w, di)
	a = m.M
	s = hS
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	if s == 0 {
		dF = w
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hV = m.G32
	if hU == hV {
		goto bZ
	}
	dq = -2147483645
	aq = s
	X = 0
	dr = c9
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = Fn9700(m, aq, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if X == 0 {
		goto O
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto aN
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	if Y == 0 {
		goto b1
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ao
	if aT == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	if g == 0 {
		goto Q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto Q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if f == 0 {
		i = Y
		d = b
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		i = Y
		d = b
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		i = Y
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = Y
	d = b
	goto a
bm:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto aO
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto av
bU:
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = db + 1
b2:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dc + 1
b3:
	hK = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	ao = K
	f = hK
	g = bQ
	goto bV
k:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == dG {
		goto R
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dH {
		goto R
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dI
	if dI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if D == dJ {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+88))
	hW = m.G40
	if ar != 0 {
		goto b4
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	dR = aW
b5:
	dS = 0
	x = dR
	e = dS
	ad = dS
	aZ = 1
T:
	dV = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[75])))
	bX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[76])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bX, h8)
	a = m.M
	if as == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		y = as
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dW + 1
	y = as
aP:
	ic = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[82])))
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d0 == 0 {
		goto b7
	}
	ie = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, y, dZ)
	a = m.M
	h = ie
b8:
	if h != 0 {
		goto b9
	}
	S = 260
	T = y
	goto s
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	D = dF
	goto k
aQ:
	dF = 0
	goto aL
bW:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ca
	}
	hN = m.G20
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dg, hO)
	a = m.M
	if hP == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dh = Fn9707(m, bR)
	a = m.M
	if dh == 0 {
		goto aQ
	}
	w = dh
	goto aK
bX:
	hT = m.Env.PyObject_GetAttr(m, w, di)
	a = m.M
	s = hT
	goto bY
bZ:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm + 1
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto aR
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	dq = 4
	aq = aS
	X = aR
	dr = b + 80
	goto b0
b1:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == Z {
		D = Z
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dD {
		D = Z
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dE
	if dE != 0 {
		D = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	D = Z
	goto k
aS:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dT + 1
cd:
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bW = 0
	if ac != 0 {
		goto ce
	}
	x = 0
	e = ab
	ad = aa
	aZ = bW
	goto T
cf:
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	aa = ar
	goto aS
b4:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	if L == E {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if dM&67108864 == 0 {
		goto cg
	}
	hY = Fn9708(m, L, E)
	a = m.M
	bV = hY
aT:
	if bV != 0 {
		goto t
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	aX = h6
ch:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if aX != 0 {
		aa = aX
		goto aS
	}
	dR = aY
	goto b5
cg:
	hZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+84))
	if -1 < h0 {
		goto u
	}
	if -1 < dM {
		goto u
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if h1&1073741824 == 0 {
		goto u
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if h2&64 == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bS == 0 {
		goto ci
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dN < 1 {
		goto cf
	}
	bT = bS + 16
	dO = dN
cj:
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if h3 == E {
		goto t
	}
	dP = dO + -1
	if dP == 0 {
		aX = ar
		goto ch
	}
	bT = bT + 4
	dO = dP
	goto cj
u:
	h5 = m.Env.PyErr_GivenExceptionMatches(m, L, E)
	a = m.M
	bV = h5
	goto aT
ci:
	bU = L
ck:
	if bU == 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if dQ == E {
		goto t
	}
	bU = dQ
	goto ck
cl:
	h4 = m.G23
	bV = base.B2i32(E == h4)
	goto aT
ce:
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		x = ac
		e = ab
		ad = aa
		aZ = bW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU + 1
	x = ac
	e = ab
	ad = aa
	aZ = bW
	goto T
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto cm
	}
	h9 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dX, ia)
	a = m.M
	if ib == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	dY = Fn9707(m, bX)
	a = m.M
	if dY == 0 {
		goto aJ
	}
	y = dY
	goto aP
b7:
	ig = m.Env.PyObject_GetAttr(m, y, dZ)
	a = m.M
	h = ig
	goto b8
b9:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto aU
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if e == h {
		a1 = 1
		goto U
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto V
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ij&64 == 0 {
		goto V
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if -1 < d3 {
		goto aV
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if il&64 == 0 {
		goto aV
	}
	d4 = 1
	if e == h {
		at = d4
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bY == 0 {
		goto cn
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if 1 <= d5 {
		goto co
	}
	d9 = 0
cp:
	a1 = d9
U:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto aW
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	if aZ != 0 {
		goto aX
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if iu == x {
		goto aX
	}
	iv = m.Env.PyException_SetTraceback(m, ad, x)
	a = m.M
aX:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ad
	if a2 == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if e == 0 {
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto X
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if x == 0 {
		goto Y
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if a1 != 0 {
		goto cq
	}
	S = 251
	T = a3
	goto s
V:
	it = m.Env.PyErr_GivenExceptionMatches(m, e, h)
	a = m.M
	a1 = it
	goto U
aV:
	if d3&67108864 == 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= b2 {
		goto cr
	}
	b8 = 0
aY:
	a1 = b8
	goto U
l:
	d9 = at
	goto cp
cn:
	b1 = e
cs:
	if b1 == 0 {
		goto ct
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if d8 != h {
		b1 = d8
		goto cs
	}
	at = d4
	goto l
co:
	bZ = bY + 16
	b0 = d5 + -1
cu:
	d6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d7 = base.B2i32(d6 == h)
	if d6 == h {
		at = d7
		goto l
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 + -1
		goto cu
	}
	at = d7
	goto l
ct:
	im = m.G23
	at = base.B2i32(h == im)
	goto l
cr:
	b3 = h + 16
	ea = b2
cv:
	in = *(*int32)(unsafe.Add(a, uint32(b3)))
	if e == in {
		goto cw
	}
	eb = ea + -1
	if eb != 0 {
		b3 = b3 + 4
		ea = eb
		goto cv
	}
	b4 = 0
cx:
	ae = *(*int32)(unsafe.Add(a, uint32(h+16+b4<<2)))
	io = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+84))
	if -1 < ip {
		goto m
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if iq&64 == 0 {
		goto m
	}
	a0 = 1
	if e == ae {
		au = a0
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if b5 == 0 {
		goto cy
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if ec < 1 {
		goto m
	}
	b6 = b5 + 16
	ed = ec
cz:
	ir = *(*int32)(unsafe.Add(a, uint32(b6)))
	if ir == ae {
		au = a0
		goto n
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	b6 = b6 + 4
	ed = ee
	goto cz
cw:
	b8 = 1
	goto aY
n:
	b8 = au
	goto aY
cA:
	au = 0
	goto n
m:
	eg = b4 + 1
	if eg != b2 {
		b4 = eg
		goto cx
	}
	goto cA
cy:
	b7 = e
cB:
	if b7 == 0 {
		goto cC
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if ef != ae {
		b7 = ef
		goto cB
	}
	au = a0
	goto n
cC:
	is = m.G23
	if ae == is {
		au = a0
		goto n
	}
	goto m
cq:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ep
	if a4 == ep {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	es = *(*int32)(unsafe.Add(a, uint32(k)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ao
	if a5 == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if g == 0 {
		goto ab
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if f == 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto h
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
bn:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aZ
	}
	iy = m.G20
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eB, iz)
	a = m.M
	if iA != 0 {
		goto cD
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eC
	ak = 263
	al = eC
	goto e
aZ:
	ca = Fn9707(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	if ca != 0 {
		z = ca
		goto bp
	}
	ak = 263
	al = 0
	goto e
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
bq:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eD <= eE {
		eF = eE
		goto br
	}
	p = 263
	q = eD
	r = 0
	goto c
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = a6
	if bl == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cz = 0
	if l == cz {
		p = aE
		q = aF
		r = cz
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ga {
		p = aE
		q = aF
		r = cz
		goto c
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gb
	cA = 0
	if gb == cA {
		gL = aE
		gM = aF
		gN = l
		gO = cA
		goto aD
	}
	p = aE
	q = aF
	r = cA
	goto c
ae:
	aE = 266
	aF = F
	goto a0
d:
	fP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[75])))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[80])))
	jh = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cv, jh)
	a = m.M
	if aC == 0 {
		goto cE
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fQ + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	G = aC
cG:
	jl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jm = m.G32
	if jl == jm {
		goto cH
	}
	fX = b + 80 | 4
	aD = G
	ai = 0
	fY = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	cy = Fn9700(m, aD, fX, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	if ai == 0 {
		goto af
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fZ {
		goto af
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f0
	if f0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	f1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f3
	if cy != 0 {
		i = cy
		d = b
		goto a
	}
	f4 = f3
cJ:
	ak = 273
	al = f4
	goto e
bu:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eK + 1
cK:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eL {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eL + 1
cL:
	iJ = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	a6 = N
	l = iJ
	n = cd
	goto bv
f:
	F = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	if F != 0 {
		goto cM
	}
	fe = 0
	B = fe
	c = fe
ag:
	fh = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[75])))
	cj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[78])))
	iX = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cj, iX)
	a = m.M
	if az == 0 {
		goto cN
	}
	fi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fi {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fi + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Q = az
cP:
	i1 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[83])))
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fl == 0 {
		goto cQ
	}
	i3 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, Q, fk)
	a = m.M
	j = i3
cR:
	if j == 0 {
		goto ae
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fm {
		goto a2
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fn
	if fn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	i5 = m.G40
	if c == j {
		aB = be
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(i5)))
	if c == R {
		aB = be
		goto v
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto a3
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i8&64 == 0 {
		goto a3
	}
	if R == 0 {
		goto cS
	}
	aA = 1
	if c == R {
		o = aA
		goto b
	}
	if c == j {
		o = aA
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cl != 0 {
		goto cT
	}
	cm = c
cU:
	if cm == 0 {
		goto cV
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fo != R {
		cm = fo
		goto cU
	}
	o = aA
b:
	bf = o
ah:
	aB = base.B2i32(bf == 0)
v:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto a4
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	if F == 0 {
		goto a5
	}
	je = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if je == B {
		goto a5
	}
	jf = m.Env.PyException_SetTraceback(m, F, B)
	a = m.M
a5:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = F
	if bg == 0 {
		goto ai
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ai:
	if c == 0 {
		goto aj
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto aj
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fC
	if fC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if B == 0 {
		goto ak
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto ak
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	if aB == bh {
		goto cW
	}
	aE = 265
	aF = bh
	goto a0
bw:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cX
	}
	iM = m.G20
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, eP, iN)
	a = m.M
	if iO == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	cf = Fn9707(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	if cf == 0 {
		goto f
	}
	O = cf
	goto by
bz:
	iS = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	A = iS
	goto bA
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
bB:
	af = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eV + 1
cY:
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eW {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eW + 1
cZ:
	cg = 4
	ch = b + 80
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	P = ax
	a7 = af
	a8 = cg
	a9 = ch
	goto y
bC:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fa {
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fb
	if fb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto i
cM:
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	ff = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ff {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ff + 1
c0:
	ah = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah == 0 {
		B = 0
		c = ag
		goto ag
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fg {
		B = ah
		c = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fg + 1
	B = ah
	c = ag
	goto ag
cN:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto a6
	}
	iY = m.G20
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, fj, iZ)
	a = m.M
	if i0 != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto ae
a6:
	ck = Fn9707(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	if ck == 0 {
		goto ae
	}
	Q = ck
	goto cP
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
cQ:
	i4 = m.Env.PyObject_GetAttr(m, Q, fk)
	a = m.M
	j = i4
	goto cR
a3:
	jc = m.Env.PyErr_GivenExceptionMatches(m, c, R)
	a = m.M
	if jc != 0 {
		aB = be
		goto v
	}
	jd = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	aB = base.B2i32(jd == 0)
	goto v
cS:
	fs = 1
	if c == j {
		o = fs
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cr == 0 {
		goto c2
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if 1 <= ft {
		goto c3
	}
	bf = 0
	goto ah
cV:
	i9 = m.G23
	if R == i9 {
		o = aA
		goto b
	}
	cq = c
c4:
	if cq == 0 {
		goto c5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fr != j {
		cq = fr
		goto c4
	}
	o = aA
	goto b
cT:
	fp = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if !(1 <= fp) {
		bf = 0
		goto ah
	}
	cn = cl + 16
	co = fp + -1
c6:
	fq = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = base.B2i32(fq == R) | base.B2i32(fq == j)
	if cp != 0 {
		o = cp
		goto b
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto c6
	}
	o = cp
	goto b
c5:
	ja = m.G23
	bf = base.B2i32(j == ja)
	goto ah
c2:
	cu = c
c7:
	if cu == 0 {
		goto c8
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if fw != j {
		cu = fw
		goto c7
	}
	o = fs
	goto b
c3:
	cs = cr + 16
	ct = ft + -1
c9:
	fu = *(*int32)(unsafe.Add(a, uint32(cs)))
	fv = base.B2i32(fu == j)
	if fu == j {
		o = fv
		goto b
	}
	if ct != 0 {
		cs = cs + 4
		ct = ct + -1
		goto c9
	}
	o = fv
	goto b
c8:
	jb = m.G23
	o = base.B2i32(j == jb)
	goto b
cW:
	bi = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = fF
	if bi == fF {
		goto al
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fG {
		goto al
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fH
	if fH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
al:
	fI = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = a6
	if bj == 0 {
		goto am
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		goto am
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fK
	if fK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
am:
	if n == 0 {
		goto an
	}
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto an
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if l == 0 {
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
cE:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto a7
	}
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, fR, jj)
	a = m.M
	if jk != 0 {
		goto da
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	f4 = fS
	goto cJ
a7:
	cw = Fn9707(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	if cw != 0 {
		G = cw
		goto cG
	}
	ak = 273
	al = 0
	goto e
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cH:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fT {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fT + 1
db:
	fU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fU {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fU + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto a8
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	fX = b + 80
	aD = bk
	ai = cx
	fY = 4
	goto cI
L:
	S = 259
	T = 0
	goto s
bO:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto dd
	}
	jp = m.G20
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, gd, jq)
	a = m.M
	if jr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	ge = Fn9707(m, cB)
	a = m.M
	if ge == 0 {
		goto L
	}
	C = ge
	goto aE
bP:
	cC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gf {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gf + 1
de:
	gg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gg {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gg + 1
df:
	gh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gh {
		goto a9
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gi
	if gi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	gj = 4
	aH = cC
	aj = cD
	gk = b + 80
	goto bQ
}
func Fn9828(m *base.Module, l0 int32) int32 {
	a := m.M
	var e3, i, e4, ak, e5, e6, e7, al, am, H, Q, an, ao, ap, aq, ar int32
	var as, R, e8, e9, fa, fb, S, at, T, au, fc, av, U, fd, aw, fe int32
	var ax, ay, az, aA, V, aB, aC, W, I, X, Y, aD, ff, aE, aF, J int32
	var fg, K, fh, aG, aH, aI, Z, aJ, L, z, fi, aK, fj, aL, aa, fk int32
	var fl, fm, aM, fn, A, N, ab, fo, fp, fq, fr, fs, ac, ft, aN, aO int32
	var fu, fv, aP, B, aQ, aR, aS, aT, fw, fx, aU, fy, fz, fA, fB, ad int32
	var fC, fD, fE, fF, ae, fG, fH, aV, fI, fJ, n, af, fK, fL, fM, C int32
	var fN, fO, aW, t, ag, aX, fP, fQ, fR, aY, aZ, a0, fS, fT, q, a1 int32
	var fU, fV, u, a2, fW, fX, fY, a3, a4, a5, a6, a7, fZ, f0, v, a8 int32
	var a9, f1, f2, f3, ba, bb, D, f4, f5, f6, f7, p, f8, f9, ah, bc int32
	var bd, be, ga, gb, gc, bf, bg, g, bh, h, bi, gd, ge, gf, bj, bk int32
	var gg, gh, gi, bl, bm, gj, gk, gl, bn, bo, gm, gn, gp, bp, bq, gq int32
	var gr, gs, br, bs, gt, gu, gv, bt, bu, gw, gx, gy, bv, bw, gz, gA int32
	var gB, bx, by, gC, gD, gE, bz, bA, gF, gG, gH, bB, bC, gI, gJ, gK int32
	var bD, bE, gL, gM, gN, bF, bG, gO, gP, gQ, bH, bI, gR, gS, gT, bJ int32
	var bK, gU, gV, gW, bL, bM, gX, gY, gZ, bN, bO, g0, g1, g2, bP, bQ int32
	var g3, g4, g5, bR, bS, g6, g7, g8, bT, bU, g9, ha, hb, bV, bW, hc int32
	var hd, he, bX, bY, hf, hg, hh, bZ, b0, hi, hj, hk, b1, b2, hl, hm int32
	var hn, b3, b4, ho, hp, hq, b5, b6, hr, hs, ht, b7, b8, hu, hv, hw int32
	var b9, ca, hx, hy, hz, cb, cc, hA, hB, hC, cd, ce, hD, hE, hF, cf int32
	var cg, hG, hH, hI, ch, ci, hJ, hK, hL, cj, ck, hM, hN, hO, cl, cm int32
	var hP, hQ, hR, cn, co, hS, hT, hU, cp, cq, cr, b, f, hV, hW, hX int32
	var cs, hY, hZ, h0, ct, h1, h2, h3, cu, h4, h5, h6, cv, h7, h8, h9 int32
	var cw, ia, ib, ic, cx, id, ie, ig, cy, ih, ii, ij, cz, ik, il, im int32
	var cA, in, io, ip, cB, iq, ir, is, cC, it, iu, iv, cD, iw, ix, iy int32
	var cE, iz, iA, iB, cF, iC, iD, iE, cG, iF, iG, iH, cH, iI, iJ, iK int32
	var cI, iL, iM, iN, cJ, iO, iP, iQ, cK, iR, iS, iT, cL, iU, iV, iW int32
	var cM, iX, iY, iZ, cN, i0, i1, i2, cO, i3, i4, i5, cP, i6, i7, i8 int32
	var cQ, i9, ja, jb, cR, jc, jd, je, cS, jf, jg, jh, cT, ji, jj, jk int32
	var cU, jl, jm, jn, cV, jo, jp, jq, cW, jr, js, jt, cX, ju, jv, jw int32
	var cY, jx, jy, jz, cZ, jA, jB, jC, c0, jD, jE, jF, c1, jG, jH, jI int32
	var c2, jJ, jK, jL, c3, jM, jN, jO, c4, jP, jQ, jR, c5, jS, jT, jU int32
	var c6, jV, jW, jX, c7, jY, jZ, j0, c8, j1, j2, j3, c9, j4, j5, j6 int32
	var da, j7, j8, j9, db, ka, kb, kc, dc, kd, ke, kf, dd, kg, kh, ki int32
	var de, kj, kk, kl, df, km, kn, ko, dg, kp, kq, kr, dh, ks, kt, ku int32
	var di, kv, kw, kx, dj, ky, kz, kA, dk, kB, kC, kD, dl, kE, kF, kG int32
	var dm, kH, kI, kJ, dn, kK, kL, kM, do, kN, kO, kP, dp, kQ, kR, kS int32
	var dq, kT, kU, kV, dr, kW, kX, kY, ds, kZ, k0, k1, dt, k2, k3, k4 int32
	var du, k5, k6, k7, dv, k8, k9, la, dw, lb, lc, ld, dx, le, lf, lg int32
	var dy, lh, li, lj, dz, lk, ll, lm, dA, ln, lo, lp, dB, lq, lr, ls int32
	var dC, lt, lu, lv, dD, lw, lx, ly, dE, lz, lA, lB, dF, lC, lD, lE int32
	var dG, lF, lG, lH, dH, lI, lJ, lK, dI, lL, lM, lN, dJ, lO, lP, lQ int32
	var dK, lR, lS, lT, dL, lU, lV, lW, dM, lX, lY, lZ, dN, l1, l2, l3 int32
	var dO, l4, l5, l6, dP, l7, l8, l9, dQ, ma, mb, mc, dR, md, me, mf int32
	var dS, mg, mh, mi, dT, mj, mk, ml, dU, mm, mn, mo, dV, mp, mq, mr int32
	var dW, ms, mt, mu, dX, mv, mw, mx, dY, my, mz, mA, dZ, mB, mC, mD int32
	var d0, mE, mF, mG, d1, mH, mI, mJ, d2, mK, mL, mM, d3, mN, mO, mP int32
	var d4, mQ, mR, mS, d5, mT, mU, mV, d6, mW, mX, mY, d7, mZ, m0, m1 int32
	var d8, m2, m3, m4, d9, m5, m6, m7, ea, m8, m9, na, eb, nb, nc, nd int32
	var ec, ne, nf, ng, ed, nh, ni, nj, ee, nk, nl, nm, ef, nn, no, np int32
	var eg, nq, nr, ns, eh, nt, nu, nv, ei, nw, nx, ny, ej, nz, nA, nB int32
	var ek, nC, nD, nE, el, nF, nG, nH, em, nI, nJ, nK, en, nL, nM, nN int32
	var eo, nO, nP, nQ, ep, nR, nS, nT, eq, nU, nV, nW, er, nX, nY, nZ int32
	var es, n0, n1, n2, et, eu, n3, n4, n5, ev, ew, E, n6, n7, n8, n9 int32
	var r, oa, ex, ey, ob, oc, od, ez, eA, F, oe, of, o, og, eB, oh int32
	var eC, oi, oj, w, O, eD, ok, ol, x, eE, eF, eG, eH, om, on, oo int32
	var eI, eJ, G, op, oq, or, os, s, ot, eK, eL, ou, ov, ow, eM, eN int32
	var y, eO, eP, ox, oy, oz, eQ, eR, eS, l, e, c, d, eT, eU, eV int32
	var eW, eX, j, k, oA, eY, oB, oC, ai, eZ, P, oD, e0, e1, oE, oF int32
	var oG, oH, oI, oJ, e2, aj int32
	_, _, _, _ = fc, f8, oa, ot
	e3 = m.G0
	i = e3 - 256
	m.G0 = i
	e4 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[84])))
	if ak == 0 {
		goto x
	}
	if ak != l0 {
		goto y
	}
	aj = 0
f:
	m.G0 = i + 256
	return aj
x:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < al {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = al + 1
z:
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[84]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[85]))) = H
	Q = 0
	if H != 0 {
		goto A
	}
	j = Q
	k = 1
b:
	oA = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[84])))
	if eY == 0 {
		goto B
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[85])))
	if j^1|base.B2i32(oC == 0) != 0 {
		P = eY
		goto C
	}
	ai = m.G1
	Fn9839(m, ai+52874, k, ai+3278)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[84])))
	if eZ == 0 {
		goto e
	}
	P = eZ
C:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[84]))) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e0 {
		goto e
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e1
	if e1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
e:
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[84])))
	if oJ != 0 {
		goto D
	}
	e2 = -1
E:
	aj = e2
	goto f
y:
	e5 = m.G1
	e6 = m.G6
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.Env.PyErr_SetString(m, e7, e5+104138)
	a = m.M
	aj = -1
	goto f
A:
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
F:
	ao = m.G1
	ap = m.Env.PyImport_AddModuleRef(m, ao+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[86]))) = ap
	if ap == 0 {
		j = Q
		k = 1
		goto b
	}
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[87]))) = ar
	if ar == 0 {
		j = Q
		k = 1
		goto b
	}
	as = 0
	R = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[84])))
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86])))
	fa = m.Env.PyObject_SetAttrString(m, e8, R+88218, e9)
	a = m.M
	if !(as <= fa) {
		j = as
		k = 1
		goto b
	}
	fb = m.G7
	S = *(*int32)(unsafe.Add(a, uint32(fb)))
	if S&-65536 == 51314688 {
		goto G
	}
	at = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(S) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(S)>>(uint(at)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = T + 52879
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = T + 57751
	au = i + 48
	fc = m.Env.PyOS_snprintf(m, au, int32(200), T+79204, i+at)
	a = m.M
	av = 1
	U = 0
	fd = m.Env.PyErr_WarnEx(m, U, au, av)
	a = m.M
	if fd < U {
		j = U
		k = av
		goto b
	}
G:
	aw = 0
	fe = m.G1
	ax = m.Env.PyTuple_New(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[88]))) = ax
	if ax == 0 {
		j = aw
		k = 1
		goto b
	}
	ay = 0
	az = m.G1
	aA = m.Env.PyBytes_FromStringAndSize(m, az+107070, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[89]))) = aA
	if aA == 0 {
		j = ay
		k = 1
		goto b
	}
	V = 0
	aB = m.G1
	aC = m.Env.PyUnicode_FromStringAndSize(m, aB+107070, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[90]))) = aC
	if aC == V {
		j = V
		k = 1
		goto b
	}
	W = 0
	I = W
	X = W
	Y = W
H:
	aD = m.G1
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aD+521280+I))))
	aE = ff & 63
	aF = 0
	J = m.Env.PyUnicode_DecodeUTF8(m, aD+521648+X, aE, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = J
	if J == aF {
		K = J
		goto g
	}
	if uint32(Y) < 42 {
		K = J
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(i)+48))
	K = fg
g:
	if K == 0 {
		goto h
	}
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh+990452+I+128))) = K
	aG = X + aE
	aH = Y + 1
	if aH != 90 {
		I = I + 4
		X = aG
		Y = aH
		goto H
	}
	aI = m.G1
	Z = aI + 521648 + aG
	aJ = m.Env.PyBytes_FromStringAndSize(m, Z, int32(231))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[91]))) = aJ
	L = 1
	z = 0
	if aJ == z {
		j = z
		k = L
		goto b
	}
	fi = m.G1
	aK = m.Env.PyBytes_FromStringAndSize(m, Z+231, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[92]))) = aK
	if aK == 0 {
		j = z
		k = L
		goto b
	}
	fj = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, Z+263, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[93]))) = aL
	if aL == 0 {
		j = z
		k = L
		goto b
	}
	aa = 128
I:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+990452+aa)))
	fm = m.Env.PyObject_Hash(m, fl)
	a = m.M
	if fm == -1 {
		j = z
		k = L
		goto b
	}
	aM = aa + 4
	if aM != 500 {
		aa = aM
		goto I
	}
	fn = m.G1
	A = 0
	N = -520
	ab = fn + 522500
J:
	if 29 < uint32(A) {
		goto K
	}
	fo = m.G1
	fp = int32(*(*int8)(unsafe.Add(a, uint32(fo+522528+A))))
	ac = fp
i:
	ft = m.G1
	aN = m.Env.PyLong_FromLong(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft+990452+N+1020))) = aN
	if aN == 0 {
		goto h
	}
	aO = N + 4
	if aO != 0 {
		A = A + 1
		N = aO
		ab = ab + 2
		goto J
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto d
	}
	fv = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	aP = 1
	B = m.Env.PyTuple_Pack(m, aP, i)
	a = m.M
	if B == 0 {
		goto L
	}
	aQ = m.G1
	aR = Fn9829(m, 0, aQ+864000, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[94]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		aU = aR
		goto M
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[94])))
	aU = fx
M:
	if aU != 0 {
		goto j
	}
L:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto j
	}
	j = aP
	k = 1
	goto b
h:
	j = 0
	k = 1
	goto b
K:
	if !(61 < uint32(A)) {
		fq = int32(*(*int16)(unsafe.Add(a, uint32(ab))))
		ac = fq
		goto i
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr+522624+N+272)))
	ac = fs
	goto i
d:
	eX = 1
	j = eX
	k = eX
	goto b
j:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		goto d
	}
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[95])))
	if fB == 0 {
		goto O
	}
	ad = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[84])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
	fF = m.Env.PyObject_SetAttr(m, fC, fD, fE)
	a = m.M
	if fF < 0 {
		goto d
	}
O:
	ae = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ae == 0 {
		goto d
	}
	fG = m.G1
	fH = m.Env.PyDict_GetItemString(m, ae, fG+52879)
	a = m.M
	if fH != 0 {
		goto P
	}
	aV = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[84])))
	fJ = m.Env.PyDict_SetItemString(m, ae, aV+52879, fI)
	a = m.M
	if fJ < 0 {
		goto d
	}
P:
	n = m.G1
	af = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101]))) = n + 990892
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102]))) = n + 990856
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))) = n + 990848
	fK = Fn9830(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	fL = Fn9831(m)
	a = m.M
	if fL < 0 {
		goto d
	}
	fM = Fn9832(m)
	a = m.M
	if fM < 0 {
		goto d
	}
	C = 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[104])))
	aW = 0
	t = Fn9833(m, fO, aW, aW)
	a = m.M
	if t == 0 {
		j = C
		k = 5
		goto b
	}
	ag = 0
	aX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[85])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[105])))
	fR = m.Env.PyDict_SetItem(m, fP, fQ, t)
	a = m.M
	if ag <= fR {
		goto Q
	}
	e = t
	c = 5
	d = ag
a:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto k
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eU
	if eU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		j = C
		k = c
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eV {
		j = C
		k = c
		goto b
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eW
	if eW != 0 {
		j = C
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = C
	k = c
	goto b
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	a0 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[107])))
	q = Fn9833(m, fT, i+48, 1)
	a = m.M
	if q != 0 {
		goto R
	}
	l = 6
c:
	j = 1
	k = l
	goto b
R:
	a1 = 6
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[106])))
	u = Fn9834(m, q, fV)
	a = m.M
	if u == 0 {
		e = q
		c = a1
		d = ag
		goto a
	}
	a2 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
	fX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[108])))
	fY = m.Env.PyDict_SetItem(m, fW, fX, u)
	a = m.M
	if !(0 <= fY) {
		e = q
		c = a1
		d = u
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	a7 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = f0
	v = Fn9835(m, i+48, 2)
	a = m.M
	if v == 0 {
		l = 9
		goto c
	}
	a8 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[85])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	f3 = m.Env.PyDict_SetItem(m, f1, f2, v)
	a = m.M
	if !(a8 <= f3) {
		e = v
		c = 9
		d = a8
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	D = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	p = Fn9836(m, D+863952, f4, f5, f6, f7)
	a = m.M
	if p == 0 {
		l = 12
		goto c
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	f9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = ah
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
S:
	bd = 0
	be = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[85])))
	gb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[109])))
	gc = m.Env.PyDict_SetItem(m, ga, gb, p)
	a = m.M
	if !(bd <= gc) {
		e = p
		c = 12
		d = bd
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	g = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if g == 0 {
		l = 31
		goto c
	}
	bh = 0
	h = 31
	bi = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[115])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[116])))
	gf = m.Env.PyDict_SetItem(m, g, gd, ge)
	a = m.M
	if gf < bh {
		e = g
		c = h
		d = bh
		goto a
	}
	bj = 0
	bk = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[117])))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[118])))
	gi = m.Env.PyDict_SetItem(m, g, gg, gh)
	a = m.M
	if gi < bj {
		e = g
		c = h
		d = bj
		goto a
	}
	bl = 0
	bm = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[119])))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[120])))
	gl = m.Env.PyDict_SetItem(m, g, gj, gk)
	a = m.M
	if gl < bl {
		e = g
		c = h
		d = bl
		goto a
	}
	bn = 0
	bo = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[121])))
	gn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[122])))
	gp = m.Env.PyDict_SetItem(m, g, gm, gn)
	a = m.M
	if gp < bn {
		e = g
		c = h
		d = bn
		goto a
	}
	bp = 0
	bq = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[123])))
	gr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[124])))
	gs = m.Env.PyDict_SetItem(m, g, gq, gr)
	a = m.M
	if gs < bp {
		e = g
		c = h
		d = bp
		goto a
	}
	br = 0
	bs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[125])))
	gu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[126])))
	gv = m.Env.PyDict_SetItem(m, g, gt, gu)
	a = m.M
	if gv < br {
		e = g
		c = h
		d = br
		goto a
	}
	bt = 0
	bu = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[127])))
	gx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[128])))
	gy = m.Env.PyDict_SetItem(m, g, gw, gx)
	a = m.M
	if gy < bt {
		e = g
		c = h
		d = bt
		goto a
	}
	bv = 0
	bw = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[129])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[130])))
	gB = m.Env.PyDict_SetItem(m, g, gz, gA)
	a = m.M
	if gB < bv {
		e = g
		c = h
		d = bv
		goto a
	}
	bx = 0
	by = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[131])))
	gD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[132])))
	gE = m.Env.PyDict_SetItem(m, g, gC, gD)
	a = m.M
	if gE < bx {
		e = g
		c = h
		d = bx
		goto a
	}
	bz = 0
	bA = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[133])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[134])))
	gH = m.Env.PyDict_SetItem(m, g, gF, gG)
	a = m.M
	if gH < bz {
		e = g
		c = h
		d = bz
		goto a
	}
	bB = 0
	bC = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[135])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[136])))
	gK = m.Env.PyDict_SetItem(m, g, gI, gJ)
	a = m.M
	if gK < bB {
		e = g
		c = h
		d = bB
		goto a
	}
	bD = 0
	bE = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[137])))
	gM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[138])))
	gN = m.Env.PyDict_SetItem(m, g, gL, gM)
	a = m.M
	if gN < bD {
		e = g
		c = h
		d = bD
		goto a
	}
	bF = 0
	bG = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[139])))
	gP = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[140])))
	gQ = m.Env.PyDict_SetItem(m, g, gO, gP)
	a = m.M
	if gQ < bF {
		e = g
		c = h
		d = bF
		goto a
	}
	bH = 0
	bI = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[141])))
	gS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[142])))
	gT = m.Env.PyDict_SetItem(m, g, gR, gS)
	a = m.M
	if gT < bH {
		e = g
		c = h
		d = bH
		goto a
	}
	bJ = 0
	bK = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[143])))
	gV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[144])))
	gW = m.Env.PyDict_SetItem(m, g, gU, gV)
	a = m.M
	if gW < bJ {
		e = g
		c = h
		d = bJ
		goto a
	}
	bL = 0
	bM = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[145])))
	gY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	gZ = m.Env.PyDict_SetItem(m, g, gX, gY)
	a = m.M
	if gZ < bL {
		e = g
		c = h
		d = bL
		goto a
	}
	bN = 0
	bO = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[147])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[148])))
	g2 = m.Env.PyDict_SetItem(m, g, g0, g1)
	a = m.M
	if g2 < bN {
		e = g
		c = h
		d = bN
		goto a
	}
	bP = 0
	bQ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[149])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[150])))
	g5 = m.Env.PyDict_SetItem(m, g, g3, g4)
	a = m.M
	if g5 < bP {
		e = g
		c = h
		d = bP
		goto a
	}
	bR = 0
	bS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[151])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[152])))
	g8 = m.Env.PyDict_SetItem(m, g, g6, g7)
	a = m.M
	if g8 < bR {
		e = g
		c = h
		d = bR
		goto a
	}
	bT = 0
	bU = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[153])))
	ha = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[154])))
	hb = m.Env.PyDict_SetItem(m, g, g9, ha)
	a = m.M
	if hb < bT {
		e = g
		c = h
		d = bT
		goto a
	}
	bV = 0
	bW = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[155])))
	hd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[156])))
	he = m.Env.PyDict_SetItem(m, g, hc, hd)
	a = m.M
	if he < bV {
		e = g
		c = h
		d = bV
		goto a
	}
	bX = 0
	bY = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[157])))
	hg = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[158])))
	hh = m.Env.PyDict_SetItem(m, g, hf, hg)
	a = m.M
	if hh < bX {
		e = g
		c = h
		d = bX
		goto a
	}
	bZ = 0
	b0 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[159])))
	hj = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[160])))
	hk = m.Env.PyDict_SetItem(m, g, hi, hj)
	a = m.M
	if hk < bZ {
		e = g
		c = h
		d = bZ
		goto a
	}
	b1 = 0
	b2 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[161])))
	hm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[162])))
	hn = m.Env.PyDict_SetItem(m, g, hl, hm)
	a = m.M
	if hn < b1 {
		e = g
		c = h
		d = b1
		goto a
	}
	b3 = 0
	b4 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[163])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[164])))
	hq = m.Env.PyDict_SetItem(m, g, ho, hp)
	a = m.M
	if hq < b3 {
		e = g
		c = h
		d = b3
		goto a
	}
	b5 = 0
	b6 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[165])))
	hs = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[166])))
	ht = m.Env.PyDict_SetItem(m, g, hr, hs)
	a = m.M
	if ht < b5 {
		e = g
		c = h
		d = b5
		goto a
	}
	b7 = 0
	b8 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[167])))
	hv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[168])))
	hw = m.Env.PyDict_SetItem(m, g, hu, hv)
	a = m.M
	if hw < b7 {
		e = g
		c = h
		d = b7
		goto a
	}
	b9 = 0
	ca = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[169])))
	hy = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[170])))
	hz = m.Env.PyDict_SetItem(m, g, hx, hy)
	a = m.M
	if hz < b9 {
		e = g
		c = h
		d = b9
		goto a
	}
	cb = 0
	cc = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[171])))
	hB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[172])))
	hC = m.Env.PyDict_SetItem(m, g, hA, hB)
	a = m.M
	if hC < cb {
		e = g
		c = h
		d = cb
		goto a
	}
	cd = 0
	ce = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[173])))
	hE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[174])))
	hF = m.Env.PyDict_SetItem(m, g, hD, hE)
	a = m.M
	if hF < cd {
		e = g
		c = h
		d = cd
		goto a
	}
	cf = 0
	cg = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[175])))
	hH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[176])))
	hI = m.Env.PyDict_SetItem(m, g, hG, hH)
	a = m.M
	if hI < cf {
		e = g
		c = h
		d = cf
		goto a
	}
	ch = 0
	ci = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[177])))
	hK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[178])))
	hL = m.Env.PyDict_SetItem(m, g, hJ, hK)
	a = m.M
	if hL < ch {
		e = g
		c = h
		d = ch
		goto a
	}
	cj = 0
	ck = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[179])))
	hN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[180])))
	hO = m.Env.PyDict_SetItem(m, g, hM, hN)
	a = m.M
	if hO < cj {
		e = g
		c = h
		d = cj
		goto a
	}
	cl = 0
	cm = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[181])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[182])))
	hR = m.Env.PyDict_SetItem(m, g, hP, hQ)
	a = m.M
	if hR < cl {
		e = g
		c = h
		d = cl
		goto a
	}
	cn = 0
	co = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[85])))
	hT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[183])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, g)
	a = m.M
	if !(cn <= hU) {
		e = g
		c = 30
		d = cn
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	cr = 0
	b = m.Env.PySet_New(m, cr)
	a = m.M
	if b == 0 {
		l = 69
		goto c
	}
	f = 69
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[184])))
	hX = m.Env.PySet_Add(m, b, hW)
	a = m.M
	if hX < 0 {
		e = b
		c = f
		d = cr
		goto a
	}
	cs = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[185])))
	h0 = m.Env.PySet_Add(m, b, hZ)
	a = m.M
	if h0 < cs {
		e = b
		c = f
		d = cs
		goto a
	}
	ct = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[186])))
	h3 = m.Env.PySet_Add(m, b, h2)
	a = m.M
	if h3 < ct {
		e = b
		c = f
		d = ct
		goto a
	}
	cu = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[187])))
	h6 = m.Env.PySet_Add(m, b, h5)
	a = m.M
	if h6 < cu {
		e = b
		c = f
		d = cu
		goto a
	}
	cv = 0
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[188])))
	h9 = m.Env.PySet_Add(m, b, h8)
	a = m.M
	if h9 < cv {
		e = b
		c = f
		d = cv
		goto a
	}
	cw = 0
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[189])))
	ic = m.Env.PySet_Add(m, b, ib)
	a = m.M
	if ic < cw {
		e = b
		c = f
		d = cw
		goto a
	}
	cx = 0
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[190])))
	ig = m.Env.PySet_Add(m, b, ie)
	a = m.M
	if ig < cx {
		e = b
		c = f
		d = cx
		goto a
	}
	cy = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[191])))
	ij = m.Env.PySet_Add(m, b, ii)
	a = m.M
	if ij < cy {
		e = b
		c = f
		d = cy
		goto a
	}
	cz = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[192])))
	im = m.Env.PySet_Add(m, b, il)
	a = m.M
	if im < cz {
		e = b
		c = f
		d = cz
		goto a
	}
	cA = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[193])))
	ip = m.Env.PySet_Add(m, b, io)
	a = m.M
	if ip < cA {
		e = b
		c = f
		d = cA
		goto a
	}
	cB = 0
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[194])))
	is = m.Env.PySet_Add(m, b, ir)
	a = m.M
	if is < cB {
		e = b
		c = f
		d = cB
		goto a
	}
	cC = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[195])))
	iv = m.Env.PySet_Add(m, b, iu)
	a = m.M
	if iv < cC {
		e = b
		c = f
		d = cC
		goto a
	}
	cD = 0
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[196])))
	iy = m.Env.PySet_Add(m, b, ix)
	a = m.M
	if iy < cD {
		e = b
		c = f
		d = cD
		goto a
	}
	cE = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[197])))
	iB = m.Env.PySet_Add(m, b, iA)
	a = m.M
	if iB < cE {
		e = b
		c = f
		d = cE
		goto a
	}
	cF = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[198])))
	iE = m.Env.PySet_Add(m, b, iD)
	a = m.M
	if iE < cF {
		e = b
		c = f
		d = cF
		goto a
	}
	cG = 0
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[199])))
	iH = m.Env.PySet_Add(m, b, iG)
	a = m.M
	if iH < cG {
		e = b
		c = f
		d = cG
		goto a
	}
	cH = 0
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[200])))
	iK = m.Env.PySet_Add(m, b, iJ)
	a = m.M
	if iK < cH {
		e = b
		c = f
		d = cH
		goto a
	}
	cI = 0
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[201])))
	iN = m.Env.PySet_Add(m, b, iM)
	a = m.M
	if iN < cI {
		e = b
		c = f
		d = cI
		goto a
	}
	cJ = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[202])))
	iQ = m.Env.PySet_Add(m, b, iP)
	a = m.M
	if iQ < cJ {
		e = b
		c = f
		d = cJ
		goto a
	}
	cK = 0
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[203])))
	iT = m.Env.PySet_Add(m, b, iS)
	a = m.M
	if iT < cK {
		e = b
		c = f
		d = cK
		goto a
	}
	cL = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[204])))
	iW = m.Env.PySet_Add(m, b, iV)
	a = m.M
	if iW < cL {
		e = b
		c = f
		d = cL
		goto a
	}
	cM = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[205])))
	iZ = m.Env.PySet_Add(m, b, iY)
	a = m.M
	if iZ < cM {
		e = b
		c = f
		d = cM
		goto a
	}
	cN = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[206])))
	i2 = m.Env.PySet_Add(m, b, i1)
	a = m.M
	if i2 < cN {
		e = b
		c = f
		d = cN
		goto a
	}
	cO = 0
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[207])))
	i5 = m.Env.PySet_Add(m, b, i4)
	a = m.M
	if i5 < cO {
		e = b
		c = f
		d = cO
		goto a
	}
	cP = 0
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[208])))
	i8 = m.Env.PySet_Add(m, b, i7)
	a = m.M
	if i8 < cP {
		e = b
		c = f
		d = cP
		goto a
	}
	cQ = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[209])))
	jb = m.Env.PySet_Add(m, b, ja)
	a = m.M
	if jb < cQ {
		e = b
		c = f
		d = cQ
		goto a
	}
	cR = 0
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[210])))
	je = m.Env.PySet_Add(m, b, jd)
	a = m.M
	if je < cR {
		e = b
		c = f
		d = cR
		goto a
	}
	cS = 0
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[119])))
	jh = m.Env.PySet_Add(m, b, jg)
	a = m.M
	if jh < cS {
		e = b
		c = f
		d = cS
		goto a
	}
	cT = 0
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[121])))
	jk = m.Env.PySet_Add(m, b, jj)
	a = m.M
	if jk < cT {
		e = b
		c = f
		d = cT
		goto a
	}
	cU = 0
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[123])))
	jn = m.Env.PySet_Add(m, b, jm)
	a = m.M
	if jn < cU {
		e = b
		c = f
		d = cU
		goto a
	}
	cV = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[125])))
	jq = m.Env.PySet_Add(m, b, jp)
	a = m.M
	if jq < cV {
		e = b
		c = f
		d = cV
		goto a
	}
	cW = 0
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[127])))
	jt = m.Env.PySet_Add(m, b, js)
	a = m.M
	if jt < cW {
		e = b
		c = f
		d = cW
		goto a
	}
	cX = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[129])))
	jw = m.Env.PySet_Add(m, b, jv)
	a = m.M
	if jw < cX {
		e = b
		c = f
		d = cX
		goto a
	}
	cY = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[131])))
	jz = m.Env.PySet_Add(m, b, jy)
	a = m.M
	if jz < cY {
		e = b
		c = f
		d = cY
		goto a
	}
	cZ = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[133])))
	jC = m.Env.PySet_Add(m, b, jB)
	a = m.M
	if jC < cZ {
		e = b
		c = f
		d = cZ
		goto a
	}
	c0 = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[135])))
	jF = m.Env.PySet_Add(m, b, jE)
	a = m.M
	if jF < c0 {
		e = b
		c = f
		d = c0
		goto a
	}
	c1 = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[137])))
	jI = m.Env.PySet_Add(m, b, jH)
	a = m.M
	if jI < c1 {
		e = b
		c = f
		d = c1
		goto a
	}
	c2 = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[139])))
	jL = m.Env.PySet_Add(m, b, jK)
	a = m.M
	if jL < c2 {
		e = b
		c = f
		d = c2
		goto a
	}
	c3 = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[141])))
	jO = m.Env.PySet_Add(m, b, jN)
	a = m.M
	if jO < c3 {
		e = b
		c = f
		d = c3
		goto a
	}
	c4 = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[143])))
	jR = m.Env.PySet_Add(m, b, jQ)
	a = m.M
	if jR < c4 {
		e = b
		c = f
		d = c4
		goto a
	}
	c5 = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[145])))
	jU = m.Env.PySet_Add(m, b, jT)
	a = m.M
	if jU < c5 {
		e = b
		c = f
		d = c5
		goto a
	}
	c6 = 0
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[147])))
	jX = m.Env.PySet_Add(m, b, jW)
	a = m.M
	if jX < c6 {
		e = b
		c = f
		d = c6
		goto a
	}
	c7 = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[149])))
	j0 = m.Env.PySet_Add(m, b, jZ)
	a = m.M
	if j0 < c7 {
		e = b
		c = f
		d = c7
		goto a
	}
	c8 = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[151])))
	j3 = m.Env.PySet_Add(m, b, j2)
	a = m.M
	if j3 < c8 {
		e = b
		c = f
		d = c8
		goto a
	}
	c9 = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[153])))
	j6 = m.Env.PySet_Add(m, b, j5)
	a = m.M
	if j6 < c9 {
		e = b
		c = f
		d = c9
		goto a
	}
	da = 0
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[155])))
	j9 = m.Env.PySet_Add(m, b, j8)
	a = m.M
	if j9 < da {
		e = b
		c = f
		d = da
		goto a
	}
	db = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[157])))
	kc = m.Env.PySet_Add(m, b, kb)
	a = m.M
	if kc < db {
		e = b
		c = f
		d = db
		goto a
	}
	dc = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[159])))
	kf = m.Env.PySet_Add(m, b, ke)
	a = m.M
	if kf < dc {
		e = b
		c = f
		d = dc
		goto a
	}
	dd = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[161])))
	ki = m.Env.PySet_Add(m, b, kh)
	a = m.M
	if ki < dd {
		e = b
		c = f
		d = dd
		goto a
	}
	de = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[163])))
	kl = m.Env.PySet_Add(m, b, kk)
	a = m.M
	if kl < de {
		e = b
		c = f
		d = de
		goto a
	}
	df = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[165])))
	ko = m.Env.PySet_Add(m, b, kn)
	a = m.M
	if ko < df {
		e = b
		c = f
		d = df
		goto a
	}
	dg = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[167])))
	kr = m.Env.PySet_Add(m, b, kq)
	a = m.M
	if kr < dg {
		e = b
		c = f
		d = dg
		goto a
	}
	dh = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[169])))
	ku = m.Env.PySet_Add(m, b, kt)
	a = m.M
	if ku < dh {
		e = b
		c = f
		d = dh
		goto a
	}
	di = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[171])))
	kx = m.Env.PySet_Add(m, b, kw)
	a = m.M
	if kx < di {
		e = b
		c = f
		d = di
		goto a
	}
	dj = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[173])))
	kA = m.Env.PySet_Add(m, b, kz)
	a = m.M
	if kA < dj {
		e = b
		c = f
		d = dj
		goto a
	}
	dk = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[175])))
	kD = m.Env.PySet_Add(m, b, kC)
	a = m.M
	if kD < dk {
		e = b
		c = f
		d = dk
		goto a
	}
	dl = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[177])))
	kG = m.Env.PySet_Add(m, b, kF)
	a = m.M
	if kG < dl {
		e = b
		c = f
		d = dl
		goto a
	}
	dm = 0
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[179])))
	kJ = m.Env.PySet_Add(m, b, kI)
	a = m.M
	if kJ < dm {
		e = b
		c = f
		d = dm
		goto a
	}
	dn = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[181])))
	kM = m.Env.PySet_Add(m, b, kL)
	a = m.M
	if kM < dn {
		e = b
		c = f
		d = dn
		goto a
	}
	do = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[211])))
	kP = m.Env.PySet_Add(m, b, kO)
	a = m.M
	if kP < do {
		e = b
		c = f
		d = do
		goto a
	}
	dp = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[212])))
	kS = m.Env.PySet_Add(m, b, kR)
	a = m.M
	if kS < dp {
		e = b
		c = f
		d = dp
		goto a
	}
	dq = 0
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[213])))
	kV = m.Env.PySet_Add(m, b, kU)
	a = m.M
	if kV < dq {
		e = b
		c = f
		d = dq
		goto a
	}
	dr = 0
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[214])))
	kY = m.Env.PySet_Add(m, b, kX)
	a = m.M
	if kY < dr {
		e = b
		c = f
		d = dr
		goto a
	}
	ds = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[215])))
	k1 = m.Env.PySet_Add(m, b, k0)
	a = m.M
	if k1 < ds {
		e = b
		c = f
		d = ds
		goto a
	}
	dt = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[216])))
	k4 = m.Env.PySet_Add(m, b, k3)
	a = m.M
	if k4 < dt {
		e = b
		c = f
		d = dt
		goto a
	}
	du = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[217])))
	k7 = m.Env.PySet_Add(m, b, k6)
	a = m.M
	if k7 < du {
		e = b
		c = f
		d = du
		goto a
	}
	dv = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[218])))
	la = m.Env.PySet_Add(m, b, k9)
	a = m.M
	if la < dv {
		e = b
		c = f
		d = dv
		goto a
	}
	dw = 0
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[219])))
	ld = m.Env.PySet_Add(m, b, lc)
	a = m.M
	if ld < dw {
		e = b
		c = f
		d = dw
		goto a
	}
	dx = 0
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[220])))
	lg = m.Env.PySet_Add(m, b, lf)
	a = m.M
	if lg < dx {
		e = b
		c = f
		d = dx
		goto a
	}
	dy = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[221])))
	lj = m.Env.PySet_Add(m, b, li)
	a = m.M
	if lj < dy {
		e = b
		c = f
		d = dy
		goto a
	}
	dz = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[222])))
	lm = m.Env.PySet_Add(m, b, ll)
	a = m.M
	if lm < dz {
		e = b
		c = f
		d = dz
		goto a
	}
	dA = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[223])))
	lp = m.Env.PySet_Add(m, b, lo)
	a = m.M
	if lp < dA {
		e = b
		c = f
		d = dA
		goto a
	}
	dB = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[224])))
	ls = m.Env.PySet_Add(m, b, lr)
	a = m.M
	if ls < dB {
		e = b
		c = f
		d = dB
		goto a
	}
	dC = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[225])))
	lv = m.Env.PySet_Add(m, b, lu)
	a = m.M
	if lv < dC {
		e = b
		c = f
		d = dC
		goto a
	}
	dD = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[226])))
	ly = m.Env.PySet_Add(m, b, lx)
	a = m.M
	if ly < dD {
		e = b
		c = f
		d = dD
		goto a
	}
	dE = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[227])))
	lB = m.Env.PySet_Add(m, b, lA)
	a = m.M
	if lB < dE {
		e = b
		c = f
		d = dE
		goto a
	}
	dF = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[228])))
	lE = m.Env.PySet_Add(m, b, lD)
	a = m.M
	if lE < dF {
		e = b
		c = f
		d = dF
		goto a
	}
	dG = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[229])))
	lH = m.Env.PySet_Add(m, b, lG)
	a = m.M
	if lH < dG {
		e = b
		c = f
		d = dG
		goto a
	}
	dH = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[230])))
	lK = m.Env.PySet_Add(m, b, lJ)
	a = m.M
	if lK < dH {
		e = b
		c = f
		d = dH
		goto a
	}
	dI = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[231])))
	lN = m.Env.PySet_Add(m, b, lM)
	a = m.M
	if lN < dI {
		e = b
		c = f
		d = dI
		goto a
	}
	dJ = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[232])))
	lQ = m.Env.PySet_Add(m, b, lP)
	a = m.M
	if lQ < dJ {
		e = b
		c = f
		d = dJ
		goto a
	}
	dK = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[233])))
	lT = m.Env.PySet_Add(m, b, lS)
	a = m.M
	if lT < dK {
		e = b
		c = f
		d = dK
		goto a
	}
	dL = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[234])))
	lW = m.Env.PySet_Add(m, b, lV)
	a = m.M
	if lW < dL {
		e = b
		c = f
		d = dL
		goto a
	}
	dM = 0
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[235])))
	lZ = m.Env.PySet_Add(m, b, lY)
	a = m.M
	if lZ < dM {
		e = b
		c = f
		d = dM
		goto a
	}
	dN = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[236])))
	l3 = m.Env.PySet_Add(m, b, l2)
	a = m.M
	if l3 < dN {
		e = b
		c = f
		d = dN
		goto a
	}
	dO = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[237])))
	l6 = m.Env.PySet_Add(m, b, l5)
	a = m.M
	if l6 < dO {
		e = b
		c = f
		d = dO
		goto a
	}
	dP = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[238])))
	l9 = m.Env.PySet_Add(m, b, l8)
	a = m.M
	if l9 < dP {
		e = b
		c = f
		d = dP
		goto a
	}
	dQ = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[239])))
	mc = m.Env.PySet_Add(m, b, mb)
	a = m.M
	if mc < dQ {
		e = b
		c = f
		d = dQ
		goto a
	}
	dR = 0
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[240])))
	mf = m.Env.PySet_Add(m, b, me)
	a = m.M
	if mf < dR {
		e = b
		c = f
		d = dR
		goto a
	}
	dS = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[241])))
	mi = m.Env.PySet_Add(m, b, mh)
	a = m.M
	if mi < dS {
		e = b
		c = f
		d = dS
		goto a
	}
	dT = 0
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[242])))
	ml = m.Env.PySet_Add(m, b, mk)
	a = m.M
	if ml < dT {
		e = b
		c = f
		d = dT
		goto a
	}
	dU = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[243])))
	mo = m.Env.PySet_Add(m, b, mn)
	a = m.M
	if mo < dU {
		e = b
		c = f
		d = dU
		goto a
	}
	dV = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[244])))
	mr = m.Env.PySet_Add(m, b, mq)
	a = m.M
	if mr < dV {
		e = b
		c = f
		d = dV
		goto a
	}
	dW = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[245])))
	mu = m.Env.PySet_Add(m, b, mt)
	a = m.M
	if mu < dW {
		e = b
		c = f
		d = dW
		goto a
	}
	dX = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[246])))
	mx = m.Env.PySet_Add(m, b, mw)
	a = m.M
	if mx < dX {
		e = b
		c = f
		d = dX
		goto a
	}
	dY = 0
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[247])))
	mA = m.Env.PySet_Add(m, b, mz)
	a = m.M
	if mA < dY {
		e = b
		c = f
		d = dY
		goto a
	}
	dZ = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[248])))
	mD = m.Env.PySet_Add(m, b, mC)
	a = m.M
	if mD < dZ {
		e = b
		c = f
		d = dZ
		goto a
	}
	d0 = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[249])))
	mG = m.Env.PySet_Add(m, b, mF)
	a = m.M
	if mG < d0 {
		e = b
		c = f
		d = d0
		goto a
	}
	d1 = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[250])))
	mJ = m.Env.PySet_Add(m, b, mI)
	a = m.M
	if mJ < d1 {
		e = b
		c = f
		d = d1
		goto a
	}
	d2 = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[251])))
	mM = m.Env.PySet_Add(m, b, mL)
	a = m.M
	if mM < d2 {
		e = b
		c = f
		d = d2
		goto a
	}
	d3 = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[252])))
	mP = m.Env.PySet_Add(m, b, mO)
	a = m.M
	if mP < d3 {
		e = b
		c = f
		d = d3
		goto a
	}
	d4 = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[253])))
	mS = m.Env.PySet_Add(m, b, mR)
	a = m.M
	if mS < d4 {
		e = b
		c = f
		d = d4
		goto a
	}
	d5 = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[254])))
	mV = m.Env.PySet_Add(m, b, mU)
	a = m.M
	if mV < d5 {
		e = b
		c = f
		d = d5
		goto a
	}
	d6 = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[255])))
	mY = m.Env.PySet_Add(m, b, mX)
	a = m.M
	if mY < d6 {
		e = b
		c = f
		d = d6
		goto a
	}
	d7 = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[256])))
	m1 = m.Env.PySet_Add(m, b, m0)
	a = m.M
	if m1 < d7 {
		e = b
		c = f
		d = d7
		goto a
	}
	d8 = 0
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[257])))
	m4 = m.Env.PySet_Add(m, b, m3)
	a = m.M
	if m4 < d8 {
		e = b
		c = f
		d = d8
		goto a
	}
	d9 = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[258])))
	m7 = m.Env.PySet_Add(m, b, m6)
	a = m.M
	if m7 < d9 {
		e = b
		c = f
		d = d9
		goto a
	}
	ea = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[259])))
	na = m.Env.PySet_Add(m, b, m9)
	a = m.M
	if na < ea {
		e = b
		c = f
		d = ea
		goto a
	}
	eb = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[260])))
	nd = m.Env.PySet_Add(m, b, nc)
	a = m.M
	if nd < eb {
		e = b
		c = f
		d = eb
		goto a
	}
	ec = 0
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[261])))
	ng = m.Env.PySet_Add(m, b, nf)
	a = m.M
	if ng < ec {
		e = b
		c = f
		d = ec
		goto a
	}
	ed = 0
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[262])))
	nj = m.Env.PySet_Add(m, b, ni)
	a = m.M
	if nj < ed {
		e = b
		c = f
		d = ed
		goto a
	}
	ee = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[263])))
	nm = m.Env.PySet_Add(m, b, nl)
	a = m.M
	if nm < ee {
		e = b
		c = f
		d = ee
		goto a
	}
	ef = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[264])))
	np = m.Env.PySet_Add(m, b, no)
	a = m.M
	if np < ef {
		e = b
		c = f
		d = ef
		goto a
	}
	eg = 0
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[265])))
	ns = m.Env.PySet_Add(m, b, nr)
	a = m.M
	if ns < eg {
		e = b
		c = f
		d = eg
		goto a
	}
	eh = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[266])))
	nv = m.Env.PySet_Add(m, b, nu)
	a = m.M
	if nv < eh {
		e = b
		c = f
		d = eh
		goto a
	}
	ei = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[267])))
	ny = m.Env.PySet_Add(m, b, nx)
	a = m.M
	if ny < ei {
		e = b
		c = f
		d = ei
		goto a
	}
	ej = 0
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[268])))
	nB = m.Env.PySet_Add(m, b, nA)
	a = m.M
	if nB < ej {
		e = b
		c = f
		d = ej
		goto a
	}
	ek = 0
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[269])))
	nE = m.Env.PySet_Add(m, b, nD)
	a = m.M
	if nE < ek {
		e = b
		c = f
		d = ek
		goto a
	}
	el = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[270])))
	nH = m.Env.PySet_Add(m, b, nG)
	a = m.M
	if nH < el {
		e = b
		c = f
		d = el
		goto a
	}
	em = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[271])))
	nK = m.Env.PySet_Add(m, b, nJ)
	a = m.M
	if nK < em {
		e = b
		c = f
		d = em
		goto a
	}
	en = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[272])))
	nN = m.Env.PySet_Add(m, b, nM)
	a = m.M
	if nN < en {
		e = b
		c = f
		d = en
		goto a
	}
	eo = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[273])))
	nQ = m.Env.PySet_Add(m, b, nP)
	a = m.M
	if nQ < eo {
		e = b
		c = f
		d = eo
		goto a
	}
	ep = 0
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[274])))
	nT = m.Env.PySet_Add(m, b, nS)
	a = m.M
	if nT < ep {
		e = b
		c = f
		d = ep
		goto a
	}
	eq = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[275])))
	nW = m.Env.PySet_Add(m, b, nV)
	a = m.M
	if nW < eq {
		e = b
		c = f
		d = eq
		goto a
	}
	er = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[276])))
	nZ = m.Env.PySet_Add(m, b, nY)
	a = m.M
	if nZ < er {
		e = b
		c = f
		d = er
		goto a
	}
	es = 0
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[277])))
	n2 = m.Env.PySet_Add(m, b, n1)
	a = m.M
	if n2 < es {
		e = b
		c = f
		d = es
		goto a
	}
	et = 0
	eu = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[85])))
	n4 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[278])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, b)
	a = m.M
	if !(et <= n5) {
		e = b
		c = 67
		d = et
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	E = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[279])))
	n7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	n8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85])))
	n9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[280])))
	r = Fn9836(m, E+863968, n6, n7, n8, n9)
	a = m.M
	if r == 0 {
		l = 91
		goto c
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ex = 0
	ey = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[85])))
	oc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[279])))
	od = m.Env.PyDict_SetItem(m, ob, oc, r)
	a = m.M
	if !(ex <= od) {
		e = r
		c = 91
		d = ex
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	F = 118
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[105])))
	o = Fn9837(m, of)
	a = m.M
	if o == 0 {
		l = F
		goto c
	}
	og = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[281])))
	oh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if eC == 0 {
		goto T
	}
	oi = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, o, eB)
	a = m.M
	w = oi
U:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		goto V
	}
	if 1073741823 < O {
		goto t
	}
	eD = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	if eD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ol
	x = Fn9838(m, w, i+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eE {
		goto u
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eF
	if eF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if x == 0 {
		l = F
		goto c
	}
	eG = 0
	eH = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[85])))
	on = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[283])))
	oo = m.Env.PyDict_SetItem(m, om, on, x)
	a = m.M
	if eG <= oo {
		goto W
	}
	e = x
	c = 118
	d = eG
	goto a
T:
	oj = m.Env.PyObject_GetAttr(m, o, eB)
	a = m.M
	w = oj
	goto U
V:
	if 1073741823 < O {
		l = F
		goto c
	}
	eS = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		l = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = F
	goto c
W:
	eI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eI {
		goto v
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eJ
	if eJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	G = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	oq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[112])))
	or = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85])))
	os = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[284])))
	s = Fn9836(m, G+863984, op, oq, or, os)
	a = m.M
	if s == 0 {
		l = 122
		goto c
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	eK = 0
	eL = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[85])))
	ov = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[110])))
	ow = m.Env.PyDict_SetItem(m, ou, ov, s)
	a = m.M
	if !(eK <= ow) {
		e = s
		c = 122
		d = eK
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eM {
		goto w
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eN
	if eN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	eO = 0
	eP = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[85])))
	oy = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[285])))
	oz = m.Env.PyDict_SetItem(m, ox, oy, y)
	a = m.M
	if !(eO <= oz) {
		e = y
		c = 1
		d = eO
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eQ {
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eR
	if eR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
B:
	oE = m.Env.PyErr_Occurred(m)
	a = m.M
	if oE != 0 {
		goto e
	}
	oF = m.G1
	oG = m.G3
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	m.Env.PyErr_SetString(m, oH, oF+52874)
	a = m.M
	goto e
D:
	e2 = 0
	goto E
}
