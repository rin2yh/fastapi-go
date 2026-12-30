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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2 + 18343
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 106664
	ig = m.G16
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, a2+106044, b+112)
	a = m.M
c:
	c4 = m.G1
	Fn780(m, c4+18316, 2005, c4+2244)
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
	Fn780(m, hX+18316, cR, hX+2244)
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
	h9 = Fn927(m, l3, l1+l2<<2, b+200, bS, b+172, l2, bQ, h8+18343, bS)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ + 18343
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ + 106664
	ia = m.G16
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, aZ+106044, b+144)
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
	dS = 29040
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR + dS
	iK = m.G34
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_Format(m, iL, dR+55209, b+96)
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
	iE = m.Env.PyErr_Format(m, iD, iB+106128, b+64)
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
	dI = 29040
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH + dI
	iF = m.G34
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dH+55209, b+80)
	a = m.M
	l = b2
	goto a
cc:
	dI = 106664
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
	dS = 106664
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
	Fn780(m, eS+18316, 2024, eS+2244)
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
	fv = 29040
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu + fv
	jz = m.G34
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_Format(m, jA, fu+55209, b+48)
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
	jt = m.Env.PyErr_Format(m, js, jq+106128, b+16)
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
	fi = 29040
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fh + fi
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fh+55209, b+32)
	a = m.M
	cr = cq
	goto W
cX:
	fi = 106664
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
	fv = 106664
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
	Fn780(m, bw+18316, 2027, bw+2244)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = gQ + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kg
		kh = m.G16
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, gQ+28805, b)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 76376
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 29040
	gR = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aZ
	}
	cm = av + 7696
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
	gU = m.Env.PyErr_Format(m, gT, av+106044, b)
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
	Fn1193(m, gx+76345, 426, gx+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 76376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg + 29040
	kL = m.G16
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, bg+106044, b+32)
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
	Fn1193(m, gd+76345, n, gd+2429)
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
	gJ = Fn1234(m, l3, l1+l2<<2, b+64, b+96, l2, bm, gI+76376)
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
	cm = av + 8377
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
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iZ, b, dR, i0, co, cp, dS, i1, i2, dT, i3, dU, i4, dV, cq, i5 int32
	var bs, i6, i7, i8, bt, dW, dX, cr, dY, i9, dZ, ja, d0, ab, j, d1 int32
	var jb, jc, jd, je, bu, jf, jg, jh, bv, d2, d3, d4, d5, d6, d7, d8 int32
	var ji, cs, jj, aE, d9, ea, jk, jl, jm, eb, J, jn, ec, jo, ed, jp int32
	var jq, G, ee, ef, eg, bw, eh, jr, ei, ej, ac, js, jt, ek, el, em int32
	var en, eo, l, ep, ju, jv, eq, er, es, et, eu, bx, by, jw, ev, ct int32
	var r, bz, aF, S, s, jx, jy, ew, jz, cu, ex, cv, ey, cw, ez, cx int32
	var eA, eB, jA, jB, jC, eC, eD, eE, eF, eG, eH, eI, jD, cy, jE, aG int32
	var eJ, eK, jF, jG, jH, eL, eM, K, jI, jJ, cz, cA, eN, eO, eP, eQ int32
	var ah, aH, eR, eS, d, eT, eU, eV, eW, cB, eX, eY, eZ, jK, cC, jL int32
	var aI, e0, e1, jM, jN, jO, e2, L, jP, e3, jQ, e4, jR, jS, N, e5 int32
	var e6, jT, jU, cD, cE, e7, e8, e9, fa, fb, ai, aJ, fc, f, fd, fe int32
	var ff, fg, cF, fh, jV, cG, jW, aK, fi, fj, jX, jY, jZ, fk, O, j0 int32
	var j1, cH, cI, fl, fm, fn, fo, fp, aj, aL, fq, g, fr, fs, ft, fu int32
	var fv, fw, j2, cJ, j3, aM, fx, fy, j4, j5, j6, fz, H, j7, fA, j8 int32
	var fB, j9, ka, ak, aN, kb, kc, cK, cL, fC, fD, fE, fF, fG, al, aO int32
	var fH, h, fI, fJ, fK, fL, fM, fN, fO, fP, kd, cM, fQ, ke, kf, bA int32
	var fR, kg, kh, fS, fT, fU, bB, ki, fV, i, cN, bC, n, c, P, kj int32
	var kk, fW, kl, cO, fX, cP, fY, fZ, cQ, cR, f0, f1, km, kn, ko, f2 int32
	var f3, f4, f5, t, kp, kq, f6, kr, bD, cS, f7, f8, f9, ga, gb, aP int32
	var gc, gd, cT, cU, cV, ks, kt, cW, ge, ku, kv, kw, kx, cX, gf, ky int32
	var kz, cY, ad, gg, gh, cZ, kA, c0, gi, kB, kC, gj, kD, gk, ae, bE int32
	var gl, gm, gn, kE, c1, kF, aQ, gp, gq, kG, kH, kI, gr, Q, kJ, kK int32
	var c2, c3, gs, gt, gu, gv, gw, aR, am, gx, k, gy, gz, gA, gB, o int32
	var gC, gD, gE, gF, kL, kM, p, gG, gH, q, gI, kN, kO, an, c4, gJ int32
	var gK, gL, kP, kQ, kR, kS, kT, kU, kV, kW, gM, gN, kX, ao, e, gO int32
	var gP, gQ, kY, bF, kZ, gR, k0, gS, k1, gT, gU, k2, gV, k3, k4, gW int32
	var gX, gY, gZ, g0, k5, g1, k6, g2, k7, g3, k8, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, c5, li, g4, lj, g5, g6, g7, lk, g8, g9, ha, ll int32
	var hb, lm, hc, hd, he, ln, hf, lo, hg, hh, lp, hi, hj, hk, lq, hl int32
	var lr, hm, ls, hn, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, bG, c6 int32
	var E, lD, c7, c8, bH, ho, af, hp, hq, c9, da, F, hr, hs, lE, lF int32
	var ht, hu, T, lG, db, lH, lI, hv, hw, hx, bI, hy, hz, hA, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, hB int32
	var bJ, u, v, w, x, y, z, A, B, C, D, hC, hD, hE, bK, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, hF, aS, ap, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, hG, hH, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var hI, hJ, a2, a3, a4, a5, a6, a7, a8, a9, ba, ag, hK, lJ, bb, lK int32
	var lL, lM, lN, lO, bc, hL, hM, lP, lQ, bd, hN, hO, hP, hQ, dC, dD int32
	var hR, hS, hT, hU, hV, aq, hW, be, bf, hX, hY, hZ, h0, h1, h2, h3 int32
	var lR, dE, lS, bg, h4, h5, lT, lU, lV, h6, R, lW, lX, dF, dG, h7 int32
	var h8, h9, ia, ib, ar, bh, ic, as, id, ie, ig, ih, lY, ii, lZ, ij int32
	var l4, l5, dH, ik, il, im, in, io, ip, iq, dI, bV, ir, is, it, at int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, iu, iv, bi, bj, bk, bl, bm int32
	var bn, bo, bp, b5, b6, b7, b8, b9, ca, cb, cc, cd, iw, ix, ce, cf int32
	var cg, ch, ci, cj, ck, cl, iy, au, av, aw, iz, iA, iB, iC, dJ, dK int32
	var dL, dM, dN, iD, ax, ay, az, aA, aB, aC, aD, iE, U, V, W, I int32
	var X, Y, Z, aa, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var cm, iR, iS, cn, iT, iU, bq, br int32
	var l6, dO, l7, l8, iV, iW int64
	var l9, ma, mb, iX, dP, mc, iY, dQ, md float64
	_, _, _, _, _ = i8, jh, js, lg, lB
	iZ = m.G0
	b = iZ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dR = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i0
	l6 = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l6
	if l3 == 0 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto q
	}
	if co == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 24878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 106664
	jf = m.G16
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, bu+106044, b+32)
	a = m.M
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bv == 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		goto r
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = d3
	if d3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	d4 = m.G1
	Fn3061(m, d4+24866, 149, d4+1860)
	a = m.M
	bq = 0
	br = b
j:
	m.G0 = br + 112
	return bq
f:
	if Y == 0 {
		goto s
	}
	iF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iF {
		goto s
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iG
	if iG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if Z == 0 {
		goto t
	}
	iH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iH {
		goto t
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iI
	if iI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if aa == 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iJ {
		goto u
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iK
	if iK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iL {
		goto v
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iM
	if iM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if W == 0 {
		goto w
	}
	iN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iN {
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iO
	if iO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if X == 0 {
		goto x
	}
	iP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iP {
		goto x
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iQ
	if iQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	cm = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if cm == 0 {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(I)+108))
	if cn == 0 {
		bq = V
		br = I
		goto j
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iT {
		bq = V
		br = I
		goto j
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iU
	if iU != 0 {
		bq = V
		br = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bq = V
	br = I
	goto j
c:
	iE = m.G1
	Fn3061(m, iE+24866, az, iE+1860)
	a = m.M
	U = ax
	V = 0
	W = ay
	I = b
	X = aA
	Y = aB
	Z = aC
	aa = aD
	goto f
z:
	iD = 0
	ax = iD
	ay = iD
	az = dJ
	aA = dK
	aB = dL
	aC = dM
	aD = dN
	goto c
ah:
	dJ = iz
	dK = iA
	dL = iB
	dM = iC
	dN = 0
	goto z
d:
	iz = au
	iA = av
	iB = aw
	iC = 0
	goto ah
ai:
	if d7 != 0 {
		goto bk
	}
	d8 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[25])))
	cs = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[26])))
	jj = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cs, jj)
	a = m.M
	if aE == 0 {
		goto bl
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		J = aE
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = d9 + 1
	J = aE
aj:
	jn = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[27])))
	jo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if ed == 0 {
		goto bm
	}
	jp = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, J, ec)
	a = m.M
	G = jp
bn:
	if G != 0 {
		goto bo
	}
	ir = J
	is = j
	it = 168
bp:
	at = 0
	bW = at
	bX = at
	bY = ir
	bZ = at
	b0 = is
	b1 = at
	b2 = it
	b3 = at
	b4 = at
bq:
	iu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iu {
		bi = bW
		bj = bX
		bk = bZ
		bl = b0
		bm = b1
		bn = b2
		bo = b3
		bp = b4
		goto A
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iv
	if iv != 0 {
		bi = bW
		bj = bX
		bk = bZ
		bl = b0
		bm = b1
		bn = b2
		bo = b3
		bp = b4
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	bi = bW
	bj = bX
	bk = bZ
	bl = b0
	bm = b1
	bn = b2
	bo = b3
	bp = b4
A:
	if bk == 0 {
		ce = bi
		cf = bj
		cg = b
		ch = bl
		ci = bm
		cj = bn
		ck = bo
		cl = bp
		goto B
	}
	b5 = bi
	b6 = bj
	b7 = b
	b8 = bk
	b9 = bl
	ca = bm
	cb = bn
	cc = bo
	cd = bp
br:
	iw = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iw {
		ce = b5
		cf = b6
		cg = b7
		ch = b9
		ci = ca
		cj = cb
		ck = cc
		cl = cd
		goto B
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ix
	if ix != 0 {
		ce = b5
		cf = b6
		cg = b7
		ch = b9
		ci = ca
		cj = cb
		ck = cc
		cl = cd
		goto B
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	ce = b5
	cf = b6
	cg = b7
	ch = b9
	ci = ca
	cj = cb
	ck = cc
	cl = cd
B:
	iy = m.G1
	Fn3061(m, iy+24866, cj, iy+1860)
	a = m.M
	U = ce
	V = 0
	W = cf
	I = cg
	X = ch
	Y = ci
	Z = ck
	aa = cl
	goto f
bs:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if d5 <= d6 {
		d7 = d6
		goto ai
	}
	au = 167
	av = j
	aw = d5
	goto d
C:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d1 + 1
bt:
	jb = m.G26
	if ab == jb {
		goto ak
	}
	jc = m.G14
	if ab == jc {
		goto ak
	}
	jd = m.G5
	if ab != jd {
		goto bs
	}
ak:
	je = m.G26
	d7 = base.B2i32(ab == je)
	goto ai
af:
	if l2 != 1 {
		goto bj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dY + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	i9 = m.G26
	dZ = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < dZ {
		goto bv
	}
	ja = m.G26
	*(*int32)(unsafe.Add(a, uint32(ja))) = dZ + 1
bv:
	d0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d0
	ab = d0
	goto C
q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bt == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto i
ag:
	i1 = m.G1
	i2 = Fn3150(m, l3, l1+l2<<2, b+88, b+104, l2, co, i1+24878)
	a = m.M
	if i2 < 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dT != 0 {
		cq = dT
		goto bw
	}
	i3 = m.G26
	dU = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < dU {
		goto bx
	}
	i4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(i4))) = dU + 1
bx:
	dV = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dV
	cq = dV
bw:
	if l2 != 0 {
		ab = cq
		goto C
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i5 != 0 {
		ab = cq
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs + 24878
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs + 106664
	i6 = m.G16
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bs+106044, b+64)
	a = m.M
	goto q
bi:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dS + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	goto ag
D:
	au = 168
	av = j
	aw = 0
	goto d
E:
	bV = 0
	b5 = bV
	b6 = 0
	b7 = b
	b8 = G
	b9 = j
	ca = bV
	cb = hN
	cc = bV
	cd = bV
	goto br
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bf = Fn3059(m, be, hV, hW)
	a = m.M
	if aq == 0 {
		goto F
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hX {
		goto F
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hY
	if hY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	hZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hZ {
		goto am
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h0
	if h0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
am:
	h1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h1 {
		goto an
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = h2
	if h2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
an:
	if bf == 0 {
		goto D
	}
	h3 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[25])))
	dE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[28])))
	lS = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lR, dE, lS)
	a = m.M
	if bg == 0 {
		goto bz
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h4 {
		R = bg
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = h4 + 1
	R = bg
ao:
	lW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lX = m.G32
	if lW == lX {
		goto bA
	}
	ib = b + 92
	ar = 0
	bh = R
	ic = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = Fn3059(m, bh, ib, ic)
	a = m.M
	if ar == 0 {
		goto G
	}
	id = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < id {
		goto G
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ie
	if ie != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	ig = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ig {
		goto ap
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ih
	if ih != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ap:
	if as == 0 {
		goto H
	}
	lY = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[29])))
	lZ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if ij == 0 {
		goto bC
	}
	l4 = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, as, ii)
	a = m.M
	dH = l4
bD:
	if dH != 0 {
		in = dH
		io = as
		goto bE
	}
	ik = 170
	il = as
bF:
	im = m.G1
	Fn3061(m, im+24866, ik, im+1860)
	a = m.M
	in = 0
	io = il
bE:
	ip = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ip {
		goto aq
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iq
	if iq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aq:
	dI = 0
	U = dI
	V = in
	W = dI
	I = b
	X = j
	Y = io
	Z = 0
	aa = dI
	goto f
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hR + 1
bH:
	hS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hS + 1
bI:
	hT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hT {
		goto ar
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	hV = b + 88
	aq = dD
	hW = 2
	be = dC
	goto al
I:
	hN = 168
	hO = m.G1
	Fn3061(m, hO+34613, hN, hO+1860)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hP {
		goto E
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hQ
	if hQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto E
as:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = j
	hK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hK + 1
bJ:
	lJ = m.G2
	bb = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30])))
	lL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[31])))
	lM = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[32])))
	lN = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[33])))
	lO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[34])))
	bc = Fn3166(m, lK, lJ+1567, lL, ag, lM, lN, lO)
	a = m.M
	if bc == 0 {
		bd = ag
		goto I
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hL {
		goto at
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hM
	if hM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	lP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lQ = m.G32
	if lP == lQ {
		goto bG
	}
	hV = b + 92
	aq = 0
	hW = -2147483647
	be = G
	goto al
bk:
	eo = 0
	l = m.Env.PyList_New(m, eo)
	a = m.M
	if l != 0 {
		goto bK
	}
	au = 172
	av = j
	aw = eo
	goto d
bl:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto bL
	}
	jk = m.G20
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, ea, jl)
	a = m.M
	if jm == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	eb = Fn3064(m, cs)
	a = m.M
	if eb == 0 {
		goto D
	}
	J = eb
	goto aj
bm:
	jq = m.Env.PyObject_GetAttr(m, J, ec)
	a = m.M
	G = jq
	goto bn
bo:
	ee = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	eg = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[35])))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[36])))
	if eh < 1 {
		goto bM
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if jr == 28 {
		ei = m.G1
		ej = eh + -1
		*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[36]))) = ej
		ac = *(*int32)(unsafe.Add(a, uint32(ei+929076+ej<<2)+1392))
		*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 0
		dO = 0
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = dO
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dO
		*(*int64)(unsafe.Add(a, uint32(ac))) = dO
		js = m.Env.PyObject_Init(m, ac, bw)
		a = m.M
		m.Env.PyObject_GC_Track(m, ac)
		a = m.M
		ag = ac
		goto as
	}
bM:
	jt = *(*int32)(unsafe.Add(a, uint32(bw)+152))
	ek = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, bw, 0)
	a = m.M
	if ek != 0 {
		ag = ek
		goto as
	}
	el = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < em {
		bd = el
		goto I
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = em + 1
	bd = en
	goto I
bK:
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ju = m.G11
	if ep == ju {
		goto bN
	}
	jv = m.G13
	if ep != jv {
		goto bO
	}
bN:
	eq = 0
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		ct = eq
		r = j
		bz = eq
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
	es = 0
	ct = es
	r = j
	bz = es
av:
	aF = b + 92
	S = ct
	s = 0
aw:
	if bz != 0 {
		goto bP
	}
	jx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jy = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jx != jy {
		goto bQ
	}
	if ew <= S {
		goto k
	}
	jz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(jz+S<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ex < 1073741824 {
		cw = cu
		ez = ex
		goto ax
	}
	cx = cu
ay:
	da = S + 1
	F = cx
bR:
	if s == 0 {
		goto J
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hr {
		goto J
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hs
	if hs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	lE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lF = m.G33
	if lE != lF {
		goto bS
	}
	ht = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ht {
		T = F
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ht + 1
	T = F
az:
	lG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lG <= db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = db + 1
	lH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(lH+db<<2))) = T
	S = da
	s = F
	goto aw
l:
	if a4 == 0 {
		bi = a2
		bj = a3
		bk = a5
		bl = a6
		bm = a7
		bn = a8
		bo = a9
		bp = ba
		goto A
	}
	bW = a2
	bX = a3
	bY = a4
	bZ = a5
	b0 = a6
	b1 = a7
	b2 = a8
	b3 = a9
	b4 = ba
	goto bq
aA:
	hI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hI {
		a2 = bL
		a3 = bM
		a4 = bN
		a5 = bP
		a6 = bQ
		a7 = bR
		a8 = bS
		a9 = bT
		ba = bU
		goto l
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hJ
	if hJ != 0 {
		a2 = bL
		a3 = bM
		a4 = bN
		a5 = bP
		a6 = bQ
		a7 = bR
		a8 = bS
		a9 = bT
		ba = bU
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	a2 = bL
	a3 = bM
	a4 = bN
	a5 = bP
	a6 = bQ
	a7 = bR
	a8 = bS
	a9 = bT
	ba = bU
	goto l
m:
	hG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hG {
		goto aB
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hH
	if hH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	if aV == 0 {
		a2 = aS
		a3 = aT
		a4 = aU
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		goto l
	}
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
	bU = a1
	goto aA
K:
	hF = 0
	aS = dt
	ap = du
	aT = dv
	aU = dw
	aV = hF
	aW = hF
	aX = dx
	aY = dy
	aZ = dz
	a0 = dA
	a1 = dB
	goto m
aC:
	bK = 0
	dt = bK
	du = l
	dv = bK
	dw = hC
	dx = j
	dy = hD
	dz = hE
	dA = bK
	dB = bK
	goto K
a:
	aS = u
	ap = v
	aT = w
	aU = x
	aV = 0
	aW = y
	aX = z
	aY = A
	aZ = B
	a0 = C
	a1 = D
	goto m
L:
	bJ = 0
	u = bJ
	v = l
	w = bJ
	x = r
	y = hy
	z = j
	A = 0
	B = 172
	C = bJ
	D = bJ
	goto a
M:
	hB = 0
	aS = dk
	ap = dl
	aT = dm
	aU = hB
	aV = dn
	aW = hB
	aX = do
	aY = dp
	aZ = dq
	a0 = dr
	a1 = ds
	goto m
N:
	dk = dc
	dl = dd
	dm = de
	dn = 0
	do = df
	dp = dg
	dq = dh
	dr = di
	ds = dj
	goto M
bO:
	et = 172
	eu = 0
	bx = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bx == 0 {
		by = 0
		dc = by
		dd = l
		de = by
		df = j
		dg = eu
		dh = et
		di = by
		dj = by
		goto N
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jw)+112))
	if ev == 0 {
		hC = bx
		hD = eu
		hE = et
		goto aC
	}
	ct = -1
	r = bx
	bz = ev
	goto av
aD:
	hz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hz {
		goto L
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hA
	if hA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto L
aE:
	bI = hx
	hy = 0
	goto aD
O:
	jI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jJ = m.G32
	if jI == jJ {
		goto bU
	}
	ah = 0
	aH = K
	eR = -2147483647
	eS = aF
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	d = Fn3059(m, aH, eS, eR)
	a = m.M
	if ah == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	cB = 0
	if d != 0 {
		goto bW
	}
	au = 173
	av = l
	aw = cB
	goto d
aG:
	au = 173
	av = l
	aw = 0
	goto d
bX:
	eM = 0
	if s == eM {
		goto bY
	}
	hx = s
	goto aE
k:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto aH
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	if s == 0 {
		goto Q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto aI
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	eI = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[25])))
	cy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[37])))
	jE = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jD, cy, jE)
	a = m.M
	if aG == 0 {
		goto bZ
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eJ {
		K = aG
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eJ + 1
	K = aG
	goto O
bP:
	eA = m.T0[bz].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if eA != 0 {
		da = S
		F = eA
		goto bR
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto k
	}
	jA = m.G15
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = Fn3083(m, eB, jB)
	a = m.M
	if jC == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(cw))) = ez + 1
	cx = cw
	goto ay
bQ:
	if ew <= S {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r+16+S<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ey {
		cx = cv
		goto ay
	}
	cw = cv
	ez = ey
	goto ax
bZ:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto b0
	}
	jF = m.G20
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, eK, jG)
	a = m.M
	if jH == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eL = Fn3064(m, cy)
	a = m.M
	if eL != 0 {
		K = eL
		goto O
	}
	goto aG
bY:
	hC = r
	hD = eM
	hE = 172
	goto aC
bU:
	cz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eN + 1
b1:
	eO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eO {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eO + 1
b2:
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto aJ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	ah = cA
	aH = cz
	eR = 2
	eS = b + 88
	goto bV
bW:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	eZ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[25])))
	cC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[26])))
	jL = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jK, cC, jL)
	a = m.M
	if aI == 0 {
		goto b3
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		L = aI
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e0 + 1
	L = aI
aL:
	jP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[27])))
	jQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if e4 == 0 {
		goto b4
	}
	jR = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, L, e3)
	a = m.M
	N = jR
b5:
	if N != 0 {
		goto b6
	}
	ir = L
	is = d
	it = 174
	goto bp
R:
	au = 174
	av = d
	aw = c9
	goto d
b3:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto b7
	}
	jM = m.G20
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_GivenExceptionMatches(m, e1, jN)
	a = m.M
	if jO == 0 {
		c9 = cB
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	e2 = Fn3064(m, cC)
	a = m.M
	if e2 == 0 {
		c9 = cB
		goto R
	}
	L = e2
	goto aL
b4:
	jS = m.Env.PyObject_GetAttr(m, L, e3)
	a = m.M
	N = jS
	goto b5
b6:
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e5 {
		goto aM
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e6
	if e6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aM:
	jT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jU = m.G32
	if jT == jU {
		goto b8
	}
	fb = -2147483647
	ai = 0
	aJ = N
	fc = aF
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	f = Fn3059(m, aJ, fc, fb)
	a = m.M
	if ai == 0 {
		goto S
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fd {
		goto S
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fe
	if fe != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
S:
	ff = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	cF = 0
	if f == cF {
		c9 = cF
		goto R
	}
	fh = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[25])))
	cG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[28])))
	jW = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jV, cG, jW)
	a = m.M
	if aK == 0 {
		goto ca
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		O = aK
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi + 1
	O = aK
aO:
	j0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j1 = m.G32
	if j0 == j1 {
		goto cb
	}
	fp = -2147483647
	aj = 0
	aL = O
	fq = aF
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	g = Fn3059(m, aL, fq, fp)
	a = m.M
	if aj == 0 {
		goto T
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		goto T
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto aP
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aP:
	fv = 0
	if g != 0 {
		goto cd
	}
	dJ = 175
	dK = d
	dL = 0
	dM = f
	dN = fv
	goto z
b8:
	cD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < e7 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = e7 + 1
ce:
	e8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e8 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e8 + 1
cf:
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		goto aQ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	fb = 2
	ai = cE
	aJ = cD
	fc = b + 88
	goto b9
aR:
	iz = 175
	iA = d
	iB = cF
	iC = f
	goto ah
ca:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cg
	}
	jX = m.G20
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, fj, jY)
	a = m.M
	if jZ == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fk = Fn3064(m, cG)
	a = m.M
	if fk == 0 {
		goto aR
	}
	O = fk
	goto aO
cb:
	cH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fl {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fl + 1
ch:
	fm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fm {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fm + 1
ci:
	fn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fn {
		goto aS
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fo
	if fo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	fp = 2
	aj = cI
	aL = cH
	fq = b + 88
	goto cc
cd:
	fw = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[25])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[38])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cJ, j3)
	a = m.M
	if aM == 0 {
		goto cj
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		H = aM
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fx + 1
	H = aM
aT:
	j7 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[29])))
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if fB == 0 {
		goto ck
	}
	j9 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, g, fA)
	a = m.M
	ak = j9
cl:
	if ak != 0 {
		goto cm
	}
	aN = 0
	bL = aN
	bM = aN
	bN = aN
	bO = H
	bP = aN
	bQ = d
	bR = g
	bS = 176
	bT = f
	bU = aN
	goto aA
aU:
	dJ = 176
	dK = d
	dL = g
	dM = f
	dN = fv
	goto z
cj:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto cn
	}
	j4 = m.G20
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, fy, j5)
	a = m.M
	if j6 == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fz = Fn3064(m, cJ)
	a = m.M
	if fz == 0 {
		goto aU
	}
	H = fz
	goto aT
ck:
	ka = m.Env.PyObject_GetAttr(m, g, fA)
	a = m.M
	ak = ka
	goto cl
cm:
	kb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kc = m.G32
	if kb == kc {
		goto co
	}
	fG = -2147483647
	al = 0
	aO = H
	fH = aF
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	h = Fn3059(m, aO, fH, fG)
	a = m.M
	if al == 0 {
		goto U
	}
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fI {
		goto U
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fJ
	if fJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
U:
	fK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fK {
		goto aV
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fL
	if fL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	fM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fM {
		goto aW
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fN
	if fN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aW:
	fO = 0
	if h != 0 {
		goto cq
	}
	fP = 0
	ax = fP
	ay = fO
	az = 176
	aA = d
	aB = g
	aC = f
	aD = fP
	goto c
co:
	cK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fC + 1
cr:
	fD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fD + 1
cs:
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fE {
		goto aX
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fF
	if fF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	fG = 2
	al = cL
	aO = cK
	fH = b + 88
	goto cp
cq:
	kd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[39])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fQ {
		bA = cM
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fQ + 1
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[39])))
	bA = kf
ct:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kg = m.G11
	if fR == kg {
		goto cu
	}
	kh = m.G13
	if fR != kh {
		goto cv
	}
cu:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		i = d
		cN = fS
		bC = fS
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fT + 1
	fU = 0
	i = d
	cN = fU
	bC = fU
aY:
	n = 0
	c = bA
	P = cN
V:
	if bC != 0 {
		goto cw
	}
	kj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kk = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kj != kk {
		goto cx
	}
	if fW <= P {
		goto n
	}
	kl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(kl+P<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fX < 1073741824 {
		fZ = fX
		cQ = cO
		goto aZ
	}
	cR = cO
a0:
	ae = cR
	bE = P + 1
cy:
	if n == 0 {
		goto W
	}
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		goto W
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	gn = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[25])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[40])))
	kF = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kE, c1, kF)
	a = m.M
	if aQ == 0 {
		goto cz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gp {
		Q = aQ
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gp + 1
	Q = aQ
a1:
	kJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kK = m.G32
	if kJ == kK {
		goto cA
	}
	gw = -2147483647
	aR = Q
	am = 0
	gx = aF
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	k = Fn3059(m, aR, gx, gw)
	a = m.M
	if am == 0 {
		goto X
	}
	gy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gy {
		goto X
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	gA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gA {
		goto a2
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gB
	if gB != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	o = 0
	if k != 0 {
		goto cC
	}
	dt = c
	du = i
	dv = ae
	dw = o
	dx = d
	dy = g
	dz = 184
	dA = f
	dB = h
	goto K
cv:
	bB = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if bB == 0 {
		ax = bA
		ay = fO
		az = 181
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(ki)+112))
	if fV != 0 {
		i = bB
		cN = -1
		bC = fV
		goto aY
	}
	dc = bA
	dd = bB
	de = 0
	df = d
	dg = g
	dh = 181
	di = f
	dj = h
	goto N
cD:
	dk = c
	dl = i
	dm = ae
	dn = 0
	do = d
	dp = g
	dq = 184
	dr = f
	ds = h
	goto M
n:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	f4 = 187
	f5 = m.Env.PyObject_Size(m, h)
	a = m.M
	if f5 == -1 {
		ax = c
		ay = n
		az = f4
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	t = m.Env.PyLong_FromSsize_t(m, f5)
	a = m.M
	if t == 0 {
		ax = c
		ay = n
		az = f4
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	kp = m.G5
	if t != kp {
		goto cE
	}
	kq = m.G5
	if c != kq {
		goto a4
	}
	ad = 0
e:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gg {
		goto a5
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gh
	if gh != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a5:
	if ad == 0 {
		goto cF
	}
	cZ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cZ != 0 {
		goto cG
	}
	ax = c
	ay = n
	az = 188
	aA = d
	aB = g
	aC = f
	aD = h
	goto c
cw:
	f0 = m.T0[bC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if f0 != 0 {
		ae = f0
		bE = P
		goto cy
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto n
	}
	km = m.G15
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn3083(m, f1, kn)
	a = m.M
	if ko != 0 {
		goto cH
	}
	dc = c
	dd = i
	de = n
	df = d
	dg = g
	dh = 181
	di = f
	dj = h
	goto N
aZ:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fZ + 1
	cR = cQ
	goto a0
cx:
	if fW <= P {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i+16+P<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fY {
		cR = cP
		goto a0
	}
	fZ = fY
	cQ = cP
	goto aZ
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
Y:
	ad = base.B2i32(cY != 0)
	goto e
cI:
	ky = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = ky - kz
	goto Y
a6:
	gf = 0
	if gf <= cX {
		ad = cX
		goto e
	}
	dk = c
	dl = t
	dm = n
	dn = gf
	do = d
	dp = g
	dq = 187
	dr = f
	ds = h
	goto M
a4:
	kw = m.Env.PyObject_RichCompare(m, t, c, int32(3))
	a = m.M
	kx = Fn3167(m, kw)
	a = m.M
	cX = kx
	goto a6
cE:
	if t == c {
		ad = 0
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = m.G27
	if f6 != kr {
		goto cJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD != cS {
		goto cK
	}
	aP = int32(uint32(bD) >> 3)
cL:
	gc = 0
	if aP == gc {
		ad = gc
		goto e
	}
	if aP == 1 {
		goto cI
	}
	gd = aP<<2 + 8
	cT = aP
	cU = t + gd
	cV = c + gd
cM:
	ks = *(*int32)(unsafe.Add(a, uint32(cU)))
	kt = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = ks - kt
	if uint32(cT) < 2 {
		cY = cW
		goto Y
	}
	ge = -4
	if cW == 0 {
		cT = cT + -1
		cU = cU + ge
		cV = cV + ge
		goto cM
	}
	cY = cW
	goto Y
cJ:
	ku = m.G25
	if f6 != ku {
		goto a4
	}
	kv = Fn3171(m, t, c)
	a = m.M
	cX = kv
	goto a6
cK:
	f7 = 3
	f8 = bD & f7
	if f8 != cS&f7 {
		ad = 1
		goto e
	}
	f9 = 1
	ga = 3
	gb = int32(uint32(bD) >> (uint(ga) % 32))
	if base.B2i32(gb-int32(uint32(cS)>>(uint(ga)%32)) != 0)&base.B2i32(f8 != f9) != 0 {
		ad = f9
		goto e
	}
	aP = gb
	goto cL
cF:
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gk {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gk + 1
cN:
	U = c
	V = h
	W = n
	I = b
	X = d
	Y = g
	Z = f
	aa = h
	goto f
cG:
	kA = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[41])))
	gi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gi {
		gj = c0
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gi + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[41])))
	gj = kC
cO:
	kD = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(kD))) = gj
	U = c
	V = cZ
	W = n
	I = b
	X = d
	Y = g
	Z = f
	aa = h
	goto f
a7:
	goto cD
cz:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cP
	}
	kG = m.G20
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, gq, kH)
	a = m.M
	if kI == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	gr = Fn3064(m, c1)
	a = m.M
	if gr == 0 {
		goto a7
	}
	Q = gr
	goto a1
cA:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gs {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gs + 1
cQ:
	gt = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gt {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gt + 1
cR:
	gu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gu {
		goto a8
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gv
	if gv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a8:
	gw = 2
	aR = c2
	am = c3
	gx = b + 88
	goto cB
cC:
	gC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gC {
		goto a9
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gD
	if gD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	gE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gE {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gE + 1
cS:
	gF = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	p = m.Env.PyObject_VectorcallMethod(m, kM, b+88, int32(-2147483646), int32(0))
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gG {
		goto ba
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gH
	if gH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	q = 186
	if p == 0 {
		dt = c
		du = i
		dv = k
		dw = o
		dx = d
		dy = g
		dz = q
		dA = f
		dB = h
		goto K
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kN = m.G27
	kO = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[44])))
	if gI != kN {
		goto cT
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c4&1 == 0 {
		goto cU
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gJ {
		e = an
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gJ + 1
	e = an
bb:
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gO {
		goto bc
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gP
	if gP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bc:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = m.G25
	if gQ != kY {
		goto cV
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kZ = m.G25
	if bF != kZ {
		goto cW
	}
	ma = *(*float64)(unsafe.Add(a, uint32(e)+8))
	mb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gR = m.Env.PyFloat_FromDouble(m, base.F64_add(ma, mb))
	a = m.M
	if gR != 0 {
		E = gR
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
g:
	if ao != 0 {
		e = ao
		goto bb
	}
	aS = c
	ap = i
	aT = k
	aU = o
	aV = p
	aW = 0
	aX = d
	aY = g
	aZ = q
	a0 = f
	a1 = h
	goto m
cX:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gK != 0 {
		goto cY
	}
	gN = gM
cZ:
	kX = m.Env.PyLong_FromLong(m, gN+1)
	a = m.M
	ao = kX
	goto g
cT:
	kU = m.G25
	if gI != kU {
		goto c0
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kV = m.Env.PyFloat_FromDouble(m, base.F64_add(l9, float64(1)))
	a = m.M
	ao = kV
	goto g
cU:
	gK = c4 & 2
	gL = int32(uint32(c4) >> 3)
	if gL == 1 {
		goto cX
	}
	if gL != 2 {
		goto c1
	}
	l7 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	l8 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	iV = l7<<30 | l8
	if gK != 0 {
		goto c2
	}
	iW = iV
c3:
	kP = m.Env.PyLong_FromLongLong(m, iW+1)
	a = m.M
	ao = kP
	goto g
c1:
	kQ = m.G27
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+48))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, an, p)
	a = m.M
	ao = kT
	goto g
c2:
	iW = 0 - iV
	goto c3
c0:
	kW = m.Env.PyNumber_Add(m, an, p)
	a = m.M
	ao = kW
	goto g
cY:
	gN = 0 - gM
	goto cZ
h:
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hp {
		n = k
		c = af
		P = bE
		goto V
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hq
	if hq != 0 {
		n = k
		c = af
		P = bE
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = k
	c = af
	P = bE
	goto V
bd:
	if 1073741823 < c8 {
		af = bH
		goto h
	}
	ho = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		af = bH
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	af = bH
	goto h
be:
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	c8 = c7
	bH = e
	goto bd
b:
	lD = *(*int32)(unsafe.Add(a, uint32(e)))
	c8 = lD
	bH = E
	goto bd
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
	E = c
	goto b
aa:
	if bG != 0 {
		E = bG
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
cV:
	lh = m.G27
	if gQ != lh {
		goto c4
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	li = m.G27
	if c5 != li {
		goto c5
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(g4) {
		goto c6
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = lj * (1 - g4&3)
	if g5 != 0 {
		goto c7
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g6 <= 1073741823 {
		goto c8
	}
	af = e
	goto h
cW:
	k0 = m.G27
	if bF != k0 {
		goto c9
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(gS) {
		goto da
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gT = k1 * (1 - gS&3)
	if gT != 0 {
		goto db
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if gU < 1073741824 {
		c6 = gU
		goto Z
	}
	E = c
	goto b
c9:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if k3&1 == 0 {
		goto ab
	}
	k4 = m.G25
	gW = *(*int32)(unsafe.Add(a, uint32(k4)+48))
	if gW == 0 {
		goto ab
	}
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if gX == 0 {
		goto ab
	}
	gY = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gY != 0 {
		E = gY
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ac:
	mc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gV = m.Env.PyFloat_FromDouble(m, base.F64_add(dP, mc))
	a = m.M
	if gV != 0 {
		E = gV
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
db:
	dP = base.F64_convert_i32_s(gT)
	goto ac
da:
	iX = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(iX, float64(-1)) != 0 {
		dP = iX
		goto ac
	}
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		dP = float64(-1)
		goto ac
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ab:
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)+48))
	if gZ == 0 {
		goto o
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 == 0 {
		goto o
	}
	k5 = m.G39
	g1 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if k5 != g1 {
		bG = g1
		goto aa
	}
	k6 = m.G39
	g2 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < g2 {
		goto o
	}
	k7 = m.G39
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = g3
	if g3 != 0 {
		goto o
	}
	k8 = m.G39
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	la = *(*int32)(unsafe.Add(a, uint32(k9)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = la
	ld = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	le = m.G16
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, ld+106444, b)
	a = m.M
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c4:
	lC = m.Env.PyNumber_InPlaceAdd(m, c, e)
	a = m.M
	bG = lC
	goto aa
ad:
	hj = *(*int32)(unsafe.Add(a, uint32(c5)+48))
	if hj == 0 {
		goto p
	}
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	if hk == 0 {
		goto p
	}
	lq = m.G39
	hl = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if lq != hl {
		bG = hl
		goto aa
	}
	lr = m.G39
	hm = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < hm {
		goto p
	}
	ls = m.G39
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = hn
	if hn != 0 {
		goto p
	}
	lt = m.G39
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lv
	ly = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	lz = m.G16
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_Format(m, lA, ly+106444, b+16)
	a = m.M
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c5:
	ln = m.G25
	if c5 != ln {
		goto ad
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(hf) {
		goto dc
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hg = lo * (1 - hf&3)
	if hg != 0 {
		goto dd
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if hh <= 1073741823 {
		goto de
	}
	af = e
	goto h
bf:
	lm = m.G27
	hc = *(*int32)(unsafe.Add(a, uint32(lm)+48))
	if hc == 0 {
		goto ad
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if hd == 0 {
		goto ad
	}
	he = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if he != 0 {
		E = he
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c6:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ll&1 == 0 {
		goto bf
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if hb < 1073741824 {
		c6 = hb
		goto Z
	}
	E = c
	goto b
c7:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(g7) {
		goto bf
	}
	lk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g8 = lk * (1 - g7&3)
	if g8 != 0 {
		goto df
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= g9 {
		E = c
		goto b
	}
	c6 = g9
	goto Z
c8:
	c7 = g6 + 1
	goto be
df:
	ha = m.Env.PyLong_FromSsize_t(m, g8+g5)
	a = m.M
	if ha != 0 {
		E = ha
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ae:
	md = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hi = m.Env.PyFloat_FromDouble(m, base.F64_add(dQ, md))
	a = m.M
	if hi != 0 {
		E = hi
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
dd:
	dQ = base.F64_convert_i32_s(hg)
	goto ae
dc:
	iY = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(iY, float64(-1)) != 0 {
		dQ = iY
		goto ae
	}
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp == 0 {
		dQ = float64(-1)
		goto ae
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
de:
	c7 = hh + 1
	goto be
bS:
	hu = m.Env.PyObject_Str(m, F)
	a = m.M
	if hu == 0 {
		hx = F
		goto aE
	}
	T = hu
	goto az
bT:
	lI = m.Env.PyList_Append(m, l, T)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hv {
		goto bg
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hw
	if hw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bg:
	if lI == 0 {
		S = da
		s = F
		goto aw
	}
	bI = F
	hy = T
	goto aD
H:
	ik = 169
	il = 0
	goto bF
bz:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto dg
	}
	lT = m.G20
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, h5, lU)
	a = m.M
	if lV == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	h6 = Fn3064(m, dE)
	a = m.M
	if h6 == 0 {
		goto H
	}
	R = h6
	goto ao
bA:
	dF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < h7 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = h7 + 1
dh:
	h8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < h8 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = h8 + 1
di:
	h9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h9 {
		goto bh
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ia
	if ia != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	ib = b + 88
	ar = dG
	bh = dF
	ic = 2
	goto bB
bC:
	l5 = m.Env.PyObject_GetAttr(m, as, ii)
	a = m.M
	dH = l5
	goto bD
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, gX, b, gY, be, bf, cd, gZ, g0, V, a4, g1, g2, g3, a5, ce int32
	var ar, g4, cf, g5, cg, g6, a6, g7, g8, g9, ch, ci, ha, r, cj, hb int32
	var bg, hc, as, ck, cl, hd, he, hf, cm, C, hg, cn, hh, co, hi, hj int32
	var s, cp, cq, cr, hk, bh, hl, at, cs, ct, hm, hn, ho, cu, D, hp int32
	var hq, bi, bj, cv, cw, cx, cy, au, X, cz, cA, av, cB, cC, cD, cE int32
	var hr, hs, bk, bl, cF, cG, cH, cI, aw, cJ, Y, cK, t, cL, cM, cN int32
	var cO, cP, cQ, a7, bm, ht, hu, hv, hw, cR, cS, cT, cU, cV, cW, cX int32
	var hx, bn, hy, ax, cY, cZ, hz, hA, hB, c0, c1, E, hC, c2, hD, c3 int32
	var hE, hF, u, c4, c5, c6, hG, bo, hH, ay, c7, c8, hI, hJ, hK, c9 int32
	var F, hL, hM, bp, bq, da, db, dc, dd, Z, az, de, df, aA, dg, dh int32
	var di, dj, hN, hO, br, bs, dk, dl, dm, dn, aa, do, aB, dp, v, dq int32
	var dr, ds, dt, du, dv, a8, hP, hQ, hR, hS, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, hT, bt, hU, aC, dG, dH, hV, hW, hX, dI, G, hY int32
	var dJ, hZ, dK, h0, h1, w, dL, dM, dN, h2, bu, h3, aD, dO, dP, h4 int32
	var h5, h6, dQ, H, h7, h8, bv, bw, dR, dS, dT, dU, aE, ab, dV, dW int32
	var aF, dX, dY, dZ, d0, h9, ia, bx, by, d1, d2, d3, d4, aG, d5, bz int32
	var d6, x, d7, d8, d9, ea, bA, ib, ic, id, ie, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, ig, ih, J, ii, ij, bB, bC, el, em, en, eo int32
	var bD, ep, aH, eq, ac, er, es, ik, il, c, et, eu, im, ev, ew, ex int32
	var in, ey, io, ip, iq, K, ir, ez, is, eA, it, iu, y, eB, eC, iv int32
	var iw, L, ix, iy, bE, bF, eD, eE, eF, eG, eH, aI, bG, eI, aJ, eJ int32
	var eK, iz, iA, bH, bI, eL, eM, eN, eO, eP, aK, bJ, eQ, z, eR, eS int32
	var eT, eU, eV, iB, iC, iD, iE, eW, eX, eY, eZ, iF, iG, N, iH, e0 int32
	var iI, e1, iJ, iK, A, e2, e3, iL, iM, O, iN, iO, bK, bL, e4, e5 int32
	var e6, e7, e8, aL, bM, e9, aM, fa, fb, iP, iQ, bN, bO, fc, fd, fe int32
	var ff, fg, aN, bP, fh, B, fi, fj, fk, fl, fm, iR, iS, iT, iU, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, iV, iW, P, iX, iY, bQ, bR, fw int32
	var fx, fy, fz, bS, fA, aO, fB, ad, fC, fD, iZ, i0, d, fE, fF, i1 int32
	var fG, fH, i2, fI, i3, i4, i5, Q, i6, fJ, i7, fK, i8, i9, i, fL int32
	var fM, ja, jb, R, jc, jd, bT, bU, fN, fO, fP, fQ, aP, fR, bV, fS int32
	var aQ, fT, fU, je, jf, bW, bX, fV, fW, fX, fY, aR, fZ, bY, f0, h int32
	var f1, f2, f3, f4, jg, jh, ji, jj, f5, f6, f7, f8, f9, W, ga, jk int32
	var jl, S, jm, gb, jn, gc, jo, jp, n, gd, ge, gf, jq, jr, T, js int32
	var jt, bZ, b0, gg, gh, gi, gj, aS, b1, gk, gl, aT, gm, gn, ju, jv int32
	var b2, b3, gp, gq, gr, gs, b4, gt, gu, aU, I, gv, gw, gx, gy, aV int32
	var b5, b6, b7, gz, ae, af, ag, ah, gA, gB, gC, gD, b8, b9, ca, ai int32
	var aj, ak, al, gE, gF, am, an, ao, gG, gH, cb, gI, aW, aX, aY, a9 int32
	var ba, bb, bc, gJ, gK, aZ, a0, a1, a2, o, p, q, gL, gM, ap, aq int32
	var j, k, l, gN, e, f, g, gO, gP, gQ, gR, gS, gT, U, bd, gU int32
	var gV, gW, a3 int32
	var jw int64
	_, _ = g3, g9
	cc = 0
	gX = m.G0
	b = gX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	gY = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jw
	if l3 == cc {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto d
	}
	if be == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 106664
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a6+106044, b)
	a = m.M
d:
	gW = m.G1
	Fn4497(m, gW+77935, 142, gW+1938)
	a = m.M
	a3 = 0
h:
	m.G0 = b + 64
	return a3
A:
	if r == 0 {
		goto a3
	}
	cj = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[47])))
	bg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[48])))
	hc = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bg, hc)
	a = m.M
	if as == 0 {
		goto a4
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		C = as
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ck + 1
	C = as
B:
	hg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[49])))
	hh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if co == 0 {
		goto a5
	}
	hi = m.T0[co].(func(*base.Module, int32, int32) int32)(m, C, cn)
	a = m.M
	s = hi
a6:
	if s == 0 {
		gI = C
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cr = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[47])))
	bh = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[50])))
	hl = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bh, hl)
	a = m.M
	if at == 0 {
		goto a7
	}
	cs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cs {
		D = at
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cs + 1
	D = at
E:
	hp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hq = m.G32
	if hp == hq {
		goto a8
	}
	au = D
	X = 0
	cz = b + 60
	cA = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	av = Fn4495(m, au, cz, cA)
	a = m.M
	if X == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	if av == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hs = m.G32
	if hr == hs {
		goto ba
	}
	aw = s
	cJ = b + 60
	Y = 0
	cK = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	t = Fn4495(m, aw, cJ, cK)
	a = m.M
	if Y == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	a7 = 0
	bm = 145
	if t == a7 {
		ap = a7
		aq = bm
		goto e
	}
	ht = m.G26
	if t == ht {
		goto I
	}
	hu = m.G14
	if t == hu {
		goto I
	}
	hv = m.G5
	if t != hv {
		goto bc
	}
I:
	hw = m.G26
	cU = base.B2i32(t == hw)
bd:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if cU != 0 {
		goto be
	}
	cX = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[47])))
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[48])))
	hy = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bn, hy)
	a = m.M
	if ax == 0 {
		goto bf
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cY {
		E = ax
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY + 1
	E = ax
K:
	hC = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[49])))
	hD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if c3 == 0 {
		goto bg
	}
	hE = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, E, c2)
	a = m.M
	u = hE
bh:
	if u == 0 {
		gI = E
		goto C
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	c6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[47])))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[51])))
	hH = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hG, bo, hH)
	a = m.M
	if ay == 0 {
		goto bi
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		F = ay
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7 + 1
	F = ay
M:
	hL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hM = m.G32
	if hL == hM {
		goto bj
	}
	Z = 0
	az = F
	de = b + 60
	df = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aA = Fn4495(m, az, de, df)
	a = m.M
	if Z == 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto p
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto N
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	if aA == 0 {
		goto q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hO = m.G32
	if hN == hO {
		goto bl
	}
	aa = 0
	do = b + 60
	aB = u
	dp = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	v = Fn4495(m, aB, do, dp)
	a = m.M
	if aa == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
O:
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto P
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	a8 = 0
	if v == a8 {
		gM = a8
		goto Q
	}
	hP = m.G26
	if v == hP {
		goto R
	}
	hQ = m.G14
	if v == hQ {
		goto R
	}
	hR = m.G5
	if v != hR {
		goto bn
	}
R:
	hS = m.G26
	dy = base.B2i32(v == hS)
bo:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	if dy == 0 {
		goto bp
	}
be:
	dB = 0
	dC = m.G26
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < dD {
		b6 = dB
		b7 = dC
		goto T
	}
	dE = m.G26
	*(*int32)(unsafe.Add(a, uint32(dE))) = dD + 1
	b6 = dB
	b7 = dE
T:
	e = 0
	f = b6
	g = b7
a:
	gO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gO {
		goto U
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gP
	if gP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if f == 0 {
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gQ {
		goto s
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gR
	if gR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if e == 0 {
		U = g
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gS {
		U = g
		goto i
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	if gT != 0 {
		U = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = g
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bd == 0 {
		a3 = U
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gU {
		a3 = U
		goto h
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV
	if gV != 0 {
		a3 = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	a3 = U
	goto h
bq:
	ha = m.Env.PyObject_GetAttr(m, ar, cf)
	a = m.M
	r = ha
	goto A
br:
	if V == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	g4 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[46])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cg == 0 {
		goto bq
	}
	g6 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, ar, cf)
	a = m.M
	r = g6
	goto A
y:
	if l2 != 1 {
		goto a2
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ce {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ce + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	ar = a5
	goto t
z:
	gZ = m.G1
	g0 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, be, gZ+77963)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g0 < 0 {
		goto br
	}
	if l2 != 0 {
		ar = V
		goto t
	}
	if V != 0 {
		ar = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 106664
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a4+106044, b+32)
	a = m.M
	goto d
a1:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cd {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	goto z
b:
	gN = m.G1
	Fn4497(m, gN+77935, l, gN+1938)
	a = m.M
	e = j
	f = k
	g = 0
	goto a
e:
	j = ap
	k = 0
	l = aq
	goto b
Q:
	ap = gM
	aq = 145
	goto e
V:
	gM = 0
	goto Q
c:
	gL = m.G1
	Fn4497(m, gL+77935, q, gL+1938)
	a = m.M
	e = o
	f = p
	g = 0
	goto a
f:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	o = aZ
	p = a1
	q = a2
	goto c
W:
	gJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gJ {
		o = a9
		p = bb
		q = bc
		goto c
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gK
	if gK != 0 {
		o = a9
		p = bb
		q = bc
		goto c
	}
	aZ = a9
	a0 = ba
	a1 = bb
	a2 = bc
	goto f
g:
	a9 = 0
	ba = aW
	bb = aX
	bc = aY
	goto W
C:
	aW = gI
	aX = 0
	aY = 145
	goto g
j:
	gG = *(*int32)(unsafe.Add(a, uint32(am)))
	if gG <= 1073741823 {
		goto bu
	}
	o = 0
	p = an
	q = ao
	goto c
n:
	am = s
	an = 0
	ao = 145
	goto j
k:
	gE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gE {
		o = ai
		p = ak
		q = al
		goto c
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gF
	if gF == 0 {
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = al
		goto f
	}
	o = ai
	p = ak
	q = al
	goto c
u:
	ai = 0
	aj = b8
	ak = b9
	al = ca
	goto k
X:
	b8 = gC
	b9 = gD
	ca = 145
	goto u
a3:
	cT = m.G1
	Fn4497(m, cT+77935, 144, cT+1938)
	a = m.M
	U = 0
	goto i
a4:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bv
	}
	hd = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, cl, he)
	a = m.M
	if hf == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cm = Fn4500(m, bg)
	a = m.M
	if cm == 0 {
		goto V
	}
	C = cm
	goto B
a5:
	hj = m.Env.PyObject_GetAttr(m, C, cn)
	a = m.M
	s = hj
	goto a6
a7:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bw
	}
	hm = m.G20
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, ct, hn)
	a = m.M
	if ho == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn4500(m, bh)
	a = m.M
	if cu == 0 {
		goto n
	}
	D = cu
	goto E
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cv + 1
bx:
	cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cw {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cw + 1
by:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	au = bi
	X = bj
	cz = b + 56
	cA = 2
	goto a9
ba:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cF + 1
bz:
	cG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cG + 1
bA:
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	aw = bk
	cJ = b + 56
	Y = bl
	cK = 2
	goto bb
bc:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cR <= cS {
		cU = cS
		goto bd
	}
	gC = t
	gD = cR
	goto X
l:
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		o = ae
		p = ag
		q = ah
		goto c
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gB
	if gB == 0 {
		aZ = ae
		a0 = af
		a1 = ag
		a2 = ah
		goto f
	}
	o = ae
	p = ag
	q = ah
	goto c
q:
	gz = 0
	ae = gz
	af = u
	ag = gz
	ah = 146
	goto l
bp:
	dF = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[47])))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[48])))
	hU = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bt, hU)
	a = m.M
	if aC == 0 {
		goto bB
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		G = aC
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG + 1
	G = aC
aa:
	hY = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[52])))
	hZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dK == 0 {
		goto bC
	}
	h0 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, G, dJ)
	a = m.M
	w = h0
bD:
	if w != 0 {
		goto bE
	}
	aW = G
	aX = 0
	aY = 149
	goto g
bf:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bF
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cZ, hA)
	a = m.M
	if hB == 0 {
		ap = a7
		aq = bm
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c0 = 0
	c1 = Fn4500(m, bn)
	a = m.M
	if c1 == c0 {
		j = a7
		k = c0
		l = bm
		goto b
	}
	E = c1
	goto K
bg:
	hF = m.Env.PyObject_GetAttr(m, E, c2)
	a = m.M
	u = hF
	goto bh
bi:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bG
	}
	hI = m.G20
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, c8, hJ)
	a = m.M
	if hK == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn4500(m, bo)
	a = m.M
	if c9 == 0 {
		goto q
	}
	F = c9
	goto M
bj:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = da + 1
bH:
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < db {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = db + 1
bI:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	Z = bq
	az = bp
	de = b + 56
	df = 2
	goto bk
bl:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk + 1
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dl + 1
bK:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	aa = bs
	do = b + 56
	aB = br
	dp = 2
	goto bm
bn:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dx < dw {
		gC = v
		gD = dw
		goto X
	}
	dy = dx
	goto bo
v:
	ap = b5
	aq = 149
	goto e
bB:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bL
	}
	hV = m.G20
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dH, hW)
	a = m.M
	if hX == 0 {
		b5 = a8
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dI = Fn4500(m, bt)
	a = m.M
	if dI == 0 {
		b5 = a8
		goto v
	}
	G = dI
	goto aa
bC:
	h1 = m.Env.PyObject_GetAttr(m, G, dJ)
	a = m.M
	w = h1
	goto bD
bE:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	dN = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[47])))
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[51])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bu, h3)
	a = m.M
	if aD == 0 {
		goto bM
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dO {
		H = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO + 1
	H = aD
ae:
	h7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h8 = m.G32
	if h7 == h8 {
		goto bN
	}
	aE = H
	ab = 0
	dV = b + 60
	dW = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	aF = Fn4495(m, aE, dV, dW)
	a = m.M
	if ab == 0 {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dX {
		goto w
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dY
	if dY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto af
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	if aF == 0 {
		goto x
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ia = m.G32
	if h9 == ia {
		goto bP
	}
	aG = w
	d5 = b + 60
	bz = 0
	d6 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	x = Fn4495(m, aG, d5, d6)
	a = m.M
	Fn4479(m, bz)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d7 {
		goto ag
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8
	if d8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d9 {
		goto ah
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ea
	if ea != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ah:
	bA = 0
	if x == bA {
		b5 = bA
		goto v
	}
	ib = m.G26
	if x == ib {
		goto ai
	}
	ic = m.G14
	if x == ic {
		goto ai
	}
	id = m.G5
	if x != id {
		goto bR
	}
ai:
	ie = m.G26
	ed = base.B2i32(x == ie)
bS:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if ed == 0 {
		goto bT
	}
	eg = 0
	eh = m.G14
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		b6 = eg
		b7 = eh
		goto T
	}
	ej = m.G14
	*(*int32)(unsafe.Add(a, uint32(ej))) = ei + 1
	e = 0
	f = eg
	g = ej
	goto a
x:
	am = w
	an = 0
	ao = 149
	goto j
bM:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bU
	}
	h4 = m.G20
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dP, h5)
	a = m.M
	if h6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dQ = Fn4500(m, bu)
	a = m.M
	if dQ == 0 {
		goto x
	}
	H = dQ
	goto ae
bN:
	bv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dR {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dR + 1
bV:
	dS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dS + 1
bW:
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	aE = bv
	ab = bw
	dV = b + 56
	dW = 2
	goto bO
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d1 + 1
bX:
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = d2 + 1
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto al
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	aG = bx
	d5 = b + 56
	bz = by
	d6 = 2
	goto bQ
bR:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eb <= ec {
		ed = ec
		goto bS
	}
	b8 = x
	b9 = eb
	ca = 149
	goto u
bT:
	ek = 151
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[50])))
	J = Fn4490(m, ih)
	a = m.M
	if J == 0 {
		ap = bA
		aq = ek
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ij = m.G32
	if ii == ij {
		goto bZ
	}
	bD = 0
	ep = b + 60
	aH = J
	eq = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	ac = Fn4495(m, aH, ep, eq)
	a = m.M
	Fn4479(m, bD)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < er {
		goto am
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = es
	if es != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	if ac != 0 {
		goto b1
	}
	ap = 0
	aq = ek
	goto e
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	el = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < el {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = el + 1
b2:
	em = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = em + 1
b3:
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto an
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	bD = bC
	ep = b + 56
	aH = bB
	eq = 2
	goto b0
b1:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[53])))
	c = Fn4607(m, ac, il)
	a = m.M
	if c == 0 {
		b8 = ac
		b9 = 0
		ca = 151
		goto u
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto ao
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	im = m.G5
	if c != im {
		goto b4
	}
	ev = m.G14
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = 0
	in = m.G5
	if 1073741823 < ew {
		e = ex
		f = in
		g = ev
		goto a
	}
	ey = m.G14
	*(*int32)(unsafe.Add(a, uint32(ey))) = ew + 1
	io = m.G5
	e = ex
	f = io
	g = ey
	goto a
b4:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[48])))
	K = Fn4490(m, iq)
	a = m.M
	if K == 0 {
		j = 0
		k = c
		l = 154
		goto b
	}
	ir = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[49])))
	is = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eA == 0 {
		goto b5
	}
	it = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, K, ez)
	a = m.M
	y = it
b6:
	if y != 0 {
		goto b7
	}
	am = K
	an = c
	ao = 154
	goto j
b5:
	iu = m.Env.PyObject_GetAttr(m, K, ez)
	a = m.M
	y = iu
	goto b6
b7:
	eB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[50])))
	L = Fn4490(m, iw)
	a = m.M
	if L == 0 {
		goto aq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iy = m.G32
	if ix == iy {
		goto b8
	}
	eH = b + 60
	aI = L
	bG = 0
	eI = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	aJ = Fn4495(m, aI, eH, eI)
	a = m.M
	Fn4479(m, bG)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ar:
	if aJ == 0 {
		goto aq
	}
	iz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iA = m.G32
	if iz == iA {
		goto ca
	}
	eP = b + 60
	aK = y
	bJ = 0
	eQ = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	z = Fn4495(m, aK, eP, eQ)
	a = m.M
	Fn4479(m, bJ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
at:
	eV = 0
	if z != 0 {
		goto cc
	}
	j = eV
	k = c
	l = 154
	goto b
aq:
	ae = 0
	af = y
	ag = c
	ah = 155
	goto l
b8:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eD + 1
cd:
	eE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eE + 1
ce:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	eH = b + 56
	aI = bE
	bG = bF
	eI = 2
	goto b9
ca:
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eL {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eL + 1
cf:
	eM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eM {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eM + 1
cg:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	eP = b + 56
	aK = bH
	bJ = bI
	eQ = 2
	goto cb
cc:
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
		goto ch
	}
aw:
	iE = m.G26
	eX = base.B2i32(z == iE)
ci:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto ax
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	if eX != 0 {
		goto ay
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[48])))
	N = Fn4490(m, iG)
	a = m.M
	if N != 0 {
		goto cj
	}
	j = eV
	k = c
	l = 156
	goto b
ch:
	eW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= eW {
		eX = eW
		goto ci
	}
	aW = z
	aX = c
	aY = 154
	goto g
az:
	ai = 0
	aj = A
	ak = c
	al = 156
	goto k
ck:
	fv = 158
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[51])))
	P = Fn4490(m, iW)
	a = m.M
	if P == 0 {
		j = fm
		k = c
		l = fv
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G32
	if iX == iY {
		goto cl
	}
	bS = 0
	fA = b + 60
	aO = P
	fB = -2147483647
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	ad = Fn4495(m, aO, fA, fB)
	a = m.M
	Fn4479(m, bS)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fC {
		goto aA
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fD
	if fD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	if ad != 0 {
		goto cn
	}
	j = 0
	k = c
	l = fv
	goto b
ay:
	fr = 0
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		e = fr
		f = c
		g = fs
		goto a
	}
	fu = m.G26
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	e = fr
	f = c
	g = fu
	goto a
cj:
	iH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[49])))
	iI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if e1 == 0 {
		goto co
	}
	iJ = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, N, e0)
	a = m.M
	A = iJ
cp:
	if A != 0 {
		goto cq
	}
	am = N
	an = c
	ao = 156
	goto j
co:
	iK = m.Env.PyObject_GetAttr(m, N, e0)
	a = m.M
	A = iK
	goto cp
cq:
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e2 {
		goto aB
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e3
	if e3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[51])))
	O = Fn4490(m, iM)
	a = m.M
	if O == 0 {
		goto az
	}
	iN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iO = m.G32
	if iN == iO {
		goto cr
	}
	e8 = b + 60
	aL = O
	bM = 0
	e9 = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	aM = Fn4495(m, aL, e8, e9)
	a = m.M
	Fn4479(m, bM)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aC:
	if aM == 0 {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iQ = m.G32
	if iP == iQ {
		goto ct
	}
	fg = b + 60
	aN = A
	bP = 0
	fh = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	B = Fn4495(m, aN, fg, fh)
	a = m.M
	Fn4479(m, bP)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto aD
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fk {
		goto aE
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fl
	if fl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	fm = 0
	if B != 0 {
		goto cv
	}
	j = fm
	k = c
	l = 156
	goto b
cr:
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e4 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4 + 1
cw:
	e5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e5 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e5 + 1
cx:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	e8 = b + 56
	aL = bK
	bM = bL
	e9 = 2
	goto cs
ct:
	bN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fc {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fc + 1
cy:
	fd = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fd {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fd + 1
cz:
	fe = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	fg = b + 56
	aN = bN
	bP = bO
	fh = 2
	goto cu
cv:
	iR = m.G26
	if B == iR {
		goto aH
	}
	iS = m.G14
	if B == iS {
		goto aH
	}
	iT = m.G5
	if B != iT {
		goto cA
	}
aH:
	iU = m.G26
	fo = base.B2i32(B == iU)
cB:
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fp {
		goto aI
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fq
	if fq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	if fo == 0 {
		goto ck
	}
	goto ay
cA:
	fn = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto cB
	}
	aW = B
	aX = c
	aY = 156
	goto g
cl:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fw {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fw + 1
cC:
	fx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fx {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fx + 1
cD:
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	bS = bR
	fA = b + 56
	aO = bQ
	fB = 2
	goto cm
cn:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[53])))
	d = Fn4607(m, ad, i0)
	a = m.M
	if d == 0 {
		aW = ad
		aX = c
		aY = 158
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fE {
		goto aK
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fF
	if fF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	i1 = m.G5
	if d != i1 {
		goto cE
	}
	fG = m.G14
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	i2 = m.G5
	if 1073741823 < fH {
		e = i2
		f = c
		g = fG
		goto a
	}
	fI = m.G14
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	i3 = m.G5
	e = i3
	f = c
	g = fI
	goto a
cE:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[48])))
	Q = Fn4490(m, i5)
	a = m.M
	if Q == 0 {
		j = d
		k = c
		l = 161
		goto b
	}
	i6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[49])))
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fK == 0 {
		goto cF
	}
	i8 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, Q, fJ)
	a = m.M
	i = i8
cG:
	if i != 0 {
		goto cH
	}
	ae = d
	af = Q
	ag = c
	ah = 161
	goto l
cF:
	i9 = m.Env.PyObject_GetAttr(m, Q, fJ)
	a = m.M
	i = i9
	goto cG
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[50])))
	R = Fn4490(m, jb)
	a = m.M
	if R == 0 {
		goto aM
	}
	jc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = m.G32
	if jc == jd {
		goto cI
	}
	aP = R
	fR = b + 60
	bV = 0
	fS = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	aQ = Fn4495(m, aP, fR, fS)
	a = m.M
	Fn4479(m, bV)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	if aQ == 0 {
		goto aM
	}
	je = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jf = m.G32
	if je == jf {
		goto cK
	}
	aR = i
	fZ = b + 60
	bY = 0
	f0 = -2147483647
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	h = Fn4495(m, aR, fZ, f0)
	a = m.M
	Fn4479(m, bY)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f1 {
		goto aO
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f2
	if f2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aO:
	f3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f3 {
		goto aP
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f4
	if f4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aP:
	if h != 0 {
		goto cM
	}
	j = d
	k = c
	l = 161
	goto b
aQ:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if f9 != 0 {
		goto cN
	}
	if 1073741823 < W {
		goto aR
	}
	ga = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[48])))
	S = Fn4490(m, jl)
	a = m.M
	if S != 0 {
		goto cO
	}
	j = d
	k = c
	l = 163
	goto b
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if f6 <= 1073741823 {
		goto cP
	}
	o = d
	p = c
	q = 162
	goto c
cI:
	bT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fN {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fN + 1
cQ:
	fO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO + 1
cR:
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto aS
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	aP = bT
	fR = b + 56
	bV = bU
	fS = 2
	goto cJ
cK:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fV + 1
cS:
	fW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fW + 1
cT:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	aR = bW
	fZ = b + 56
	bY = bX
	f0 = 2
	goto cL
cM:
	jg = m.G26
	if h == jg {
		goto aU
	}
	jh = m.G14
	if h == jh {
		goto aU
	}
	ji = m.G5
	if h != ji {
		goto cU
	}
aU:
	jj = m.G26
	f9 = base.B2i32(h == jj)
	goto aQ
cU:
	f5 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= f5 {
		f9 = f5
		goto aQ
	}
	a9 = d
	ba = h
	bb = c
	bc = 161
	goto W
cP:
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	f8 = 162
	if f7 != 0 {
		o = d
		p = c
		q = f8
		goto c
	}
	aZ = d
	a0 = i
	a1 = c
	a2 = f8
	goto f
cO:
	jm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[49])))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if gc == 0 {
		goto cV
	}
	jo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, S, gb)
	a = m.M
	n = jo
cW:
	if n != 0 {
		goto cX
	}
	ae = d
	af = S
	ag = c
	ah = 163
	goto l
cN:
	if 1073741823 < W {
		e = d
		f = c
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	if W == 1073741823 {
		e = d
		f = c
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		e = d
		f = c
		g = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = d
	f = c
	g = h
	goto a
cV:
	jp = m.Env.PyObject_GetAttr(m, S, gb)
	a = m.M
	n = jp
	goto cW
cX:
	gd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gd {
		goto aV
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ge
	if ge != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	gf = 163
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[51])))
	T = Fn4490(m, jr)
	a = m.M
	if T == 0 {
		ai = d
		aj = n
		ak = c
		al = gf
		goto k
	}
	js = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jt = m.G32
	if js == jt {
		goto cY
	}
	aS = T
	b1 = 0
	gk = b + 60
	gl = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1
	aT = Fn4495(m, aS, gk, gl)
	a = m.M
	Fn4479(m, b1)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gm {
		goto aW
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gn
	if gn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	if aT != 0 {
		goto c0
	}
	ai = d
	aj = n
	ak = c
	al = gf
	goto k
cY:
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gg + 1
c1:
	gh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gh + 1
c2:
	gi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gi {
		goto aX
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gj
	if gj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	aS = bZ
	b1 = b0
	gk = b + 56
	gl = 2
	goto cZ
c0:
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jv = m.G32
	if ju == jv {
		goto c3
	}
	b4 = 0
	gt = b + 60
	gu = -2147483647
	aU = n
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	I = Fn4495(m, aU, gt, gu)
	a = m.M
	Fn4479(m, b4)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aY:
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		goto aZ
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	if I != 0 {
		goto c5
	}
	j = d
	k = c
	l = 163
	goto b
c3:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gp + 1
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gq + 1
c7:
	gr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gr {
		goto a0
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gs
	if gs != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	b4 = b3
	gt = b + 56
	gu = 2
	aU = b2
	goto c4
c5:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		e = d
		f = c
		g = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + 1
	if aV == 1073741823 {
		e = d
		f = c
		g = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		e = d
		f = c
		g = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = d
	f = c
	g = I
	goto a
bu:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gH
	cb = 0
	if gH == cb {
		aZ = cb
		a0 = am
		a1 = an
		a2 = ao
		goto f
	}
	o = cb
	p = an
	q = ao
	goto c
}
func Fn8099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hR, b, a0, hS, cQ, bL, bM, cR, bN, cS, bO, cT, bP, cU, bQ, cV int32
	var bR, cW, hT, hU, cX, a1, cY, a2, cZ, hV, c0, hW, c1, a3, c2, hX int32
	var c3, hY, c4, a4, c5, hZ, a5, c6, a6, h0, bS, h1, r, a7, c7, c8 int32
	var a8, c9, da, db, a9, dc, dd, de, df, ba, dg, bT, bU, bV, bW, bX int32
	var dh, bY, di, bb, dj, bZ, h2, dk, h3, dl, b0, h4, dm, h5, dn, b1 int32
	var h6, bc, do, aj, h7, dp, dq, h8, h9, ia, ak, c, al, am, bd, ib int32
	var dr, ds, ic, b2, id, an, dt, du, ie, ig, ih, dv, y, ii, ij, b3 int32
	var b4, dw, dx, dy, dz, ac, ao, dA, dB, s, dC, dD, dE, dF, ik, il int32
	var im, in, dG, dH, ad, dI, dJ, dK, io, ip, n, iq, dL, be, ir, is int32
	var it, dM, dN, I, dO, iu, iv, iw, dP, ap, aq, ar, dQ, as, dR, dS int32
	var ix, iy, b5, b6, dT, dU, dV, dW, dX, dY, b7, at, au, dZ, d0, d1 int32
	var d2, d3, d4, d5, iz, iA, iB, iC, d6, d7, j, d8, d9, ea, eb, iD int32
	var b8, iE, av, ec, ed, iF, iG, iH, ee, z, iI, iJ, b9, ca, ef, eg int32
	var eh, ei, ej, L, ek, ae, iK, N, el, af, em, en, eo, ep, eq, er int32
	var es, et, eu, ag, aw, iL, bf, cb, ev, A, o, iM, cc, O, iN, ew int32
	var cd, ex, ce, ey, iO, cf, B, C, ez, iP, cg, iQ, ax, eA, eB, iR int32
	var iS, iT, eC, t, iU, eD, iV, eE, iW, iX, D, bg, eF, iY, iZ, ay int32
	var az, eG, eH, ch, ci, eI, eJ, u, k, bh, bi, i0, P, eK, aA, eL int32
	var eM, eN, eO, eP, eQ, eR, bj, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, J, e4, aB, e5, aC, e6, d, v, e7, i1, cj, i2, aD int32
	var e8, e9, i3, i4, i5, fa, e, i6, i7, i8, i9, fb, ja, fc, ck, fd int32
	var fe, cl, ff, jb, fg, cm, fh, jc, aE, fi, cn, co, fj, jd, fk, cp int32
	var ah, je, jf, jg, bk, cq, fl, cr, fm, jh, fn, cs, fo, ji, fp, aF int32
	var ct, jj, bl, fq, fr, jk, jl, bm, fs, ft, fu, fv, fw, fx, bn, fy int32
	var p, fz, fA, jm, fB, l, fC, q, fD, fE, fF, fG, aG, fH, fI, fJ int32
	var fK, w, E, x, fL, fM, fN, jn, cu, jo, aH, fO, fP, jp, jq, jr int32
	var fQ, F, js, fR, jt, fS, ju, jv, f, bo, fT, fU, fV, fW, jw, cv int32
	var jx, aI, fX, fY, jy, jz, jA, fZ, G, jB, f0, jC, f1, jD, jE, H int32
	var f2, f3, f4, f5, jF, jG, cw, cx, f6, f7, f8, f9, ga, ai, Q, gb int32
	var jH, R, gc, aJ, gd, ge, gf, gg, gh, gi, gj, gk, gl, jI, jJ, aK int32
	var gm, gn, gp, gq, gr, gs, aL, jK, gt, gu, cy, aM, cz, cA, cB, cC int32
	var cD, cE, bp, bq, br, bs, bt, bu, bv, bw, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, bx, gF, gG, gH, gI, gJ, gK, aN, gL, gM, gN, cF int32
	var gO, gP, gQ, gR, gS, gT, gU, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, S, T, U, V, W, X, Y, Z, aa, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var g, h, ho, K, i, ab, hp, hq, by, hr, hs, bz, ht, hu, bA, hv int32
	var hw, bB, hx, hy, bC, hz, hA, bD, hB, hC, hD, bE, jL, jM, jN, bF int32
	var hE, hF, bG, hG, hH, bH, hI, hJ, bI, hK, hL, bJ, hM, hN, bK, hO int32
	var hP, hQ, aY, aZ int32
	var cP, jO, jP, jQ int64
	_, _, _, _ = h7, ia, jl, jN
	hR = m.G0
	b = hR - 128
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	a0 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hS
	jO = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jQ
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto o
	}
	if bL == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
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
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 75755
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 29040
	h7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto be
	}
	dp = aj + 7696
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	if l2 < 2 {
		goto bg
	}
	dq = 6
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, aj+106044, b)
	a = m.M
i:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bG == 0 {
		goto p
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hG {
		goto p
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hH
	if hH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH == 0 {
		goto q
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hI {
		goto q
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hJ
	if hJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bI == 0 {
		goto r
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hK {
		goto r
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hL
	if hL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bJ == 0 {
		goto s
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hM {
		goto s
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hN
	if hN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bK == 0 {
		goto t
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hO {
		goto t
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hP
	if hP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
t:
	hQ = m.G1
	Fn8042(m, hQ+75741, 58, hQ+1882)
	a = m.M
	aY = 0
	aZ = b
j:
	m.G0 = aZ + 128
	return aY
o:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF == 0 {
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hE {
		goto i
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hF
	if hF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE + 75755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE + 29040
	jL = m.G16
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, bE+106044, b+32)
	a = m.M
	goto o
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
bi:
	ds = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[58])))
	b2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[59])))
	id = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b2, id)
	a = m.M
	if an == 0 {
		goto bj
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		y = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
	y = an
aj:
	ii = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ij = m.G32
	if ii == ij {
		goto bk
	}
	ac = 0
	ao = y
	dA = b + 68
	dB = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	s = Fn8069(m, ao, dA, dB)
	a = m.M
	if ac == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	if s != 0 {
		goto bm
	}
	g = 66
	h = c
a:
	ho = m.G1
	Fn8042(m, ho+75741, g, ho+1882)
	a = m.M
	K = 0
	i = b
	ab = h
k:
	hp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hp {
		goto al
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hq
	if hq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	by = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if by == 0 {
		goto v
	}
	hr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hr {
		goto v
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hs
	if hs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if bz == 0 {
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ht {
		goto w
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hu
	if hu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if bA == 0 {
		goto x
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hv {
		goto x
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hw
	if hw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if bB == 0 {
		goto y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hx {
		goto y
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hy
	if hy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bC == 0 {
		goto z
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hz {
		goto z
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hA
	if hA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
z:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if bD == 0 {
		aY = K
		aZ = i
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hB {
		aY = K
		aZ = i
		goto j
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hC
	if hC != 0 {
		aY = K
		aZ = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aY = K
	aZ = i
	goto j
ab:
	r = 0
	switch l2 + -2 {
	case 0:
		bT = r
		bU = r
		bV = r
		bW = r
		goto am
	case 1:
		dd = r
		de = r
		df = r
		goto an
	case 2:
		da = r
		db = r
		goto ao
	case 3:
		c8 = r
		goto ap
	case 4:
		goto bn
	default:
		goto bd
	}
ac:
	hT = m.G1
	hU = Fn8089(m, l3, l1+l2<<2, b+64, b+96, l2, bL, hT+75755)
	a = m.M
	if hU < 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX != 0 {
		a2 = cX
		goto bo
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cY + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = a1
bo:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cZ != 0 {
		a3 = cZ
		goto bq
	}
	hV = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < c0 {
		goto br
	}
	hW = m.G5
	*(*int32)(unsafe.Add(a, uint32(hW))) = c0 + 1
br:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	a3 = c1
bq:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c2 != 0 {
		a4 = c2
		goto bs
	}
	hX = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < c3 {
		goto bt
	}
	hY = m.G5
	*(*int32)(unsafe.Add(a, uint32(hY))) = c3 + 1
bt:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	a4 = c4
bs:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c5 != 0 {
		a6 = c5
		goto bu
	}
	hZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[60])))
	c6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c6 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = c6 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = a5
bu:
	if 1 < uint32(l2) {
		ak = a2
		c = a3
		al = a6
		am = a4
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if h0 == 0 {
		hD = l2
		goto ai
	}
	bS = l2 + 1
	if bS == 2 {
		ak = a2
		c = a3
		al = a6
		am = a4
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b+96+bS<<2)))
	if h1 == 0 {
		hD = bS
		goto ai
	}
	ak = a2
	c = a3
	al = a6
	am = a4
	goto c
ad:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cW {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cW + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	goto ac
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cV + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	goto ad
af:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cU {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	goto ae
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	goto af
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cS {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cS + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	goto ag
bc:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cR + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	goto ah
am:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dh {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dh + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < di {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = di + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	if bT != 0 {
		bZ = bT
		goto bE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dj + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bZ = bb
bE:
	if bU != 0 {
		b0 = bU
		goto bG
	}
	h2 = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < dk {
		goto bH
	}
	h3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h3))) = dk + 1
bH:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	b0 = dl
bG:
	if bW != 0 {
		b1 = bW
		goto bI
	}
	h4 = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < dm {
		goto bJ
	}
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h5))) = dm + 1
bJ:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dn
	b1 = dn
bI:
	if bV != 0 {
		ak = bZ
		c = b0
		al = bV
		am = b1
		goto c
	}
	h6 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[60])))
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < do {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = do + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	ak = bZ
	c = b0
	al = bc
	am = b1
	goto c
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bT = ba
	bU = dd
	bV = de
	bW = df
	goto am
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dc {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dc + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	dd = a9
	de = da
	df = db
	goto an
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c9 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c9 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	da = c8
	db = a8
	goto ao
bn:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c7 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c7 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	c8 = a7
	goto ap
be:
	dp = aj + 8377
	goto bf
bg:
	dq = 2
	goto bh
bj:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aq
	}
	ie = m.G20
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, du, ig)
	a = m.M
	if ih != 0 {
		goto bP
	}
	g = 66
	h = c
	goto a
aq:
	dv = Fn8044(m, b2)
	a = m.M
	if dv != 0 {
		y = dv
		goto aj
	}
	g = 66
	h = c
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bk:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dw + 1
bQ:
	dx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dx {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dx + 1
bR:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	ac = b4
	ao = b3
	dA = b + 64
	dB = 2
	goto bl
bm:
	ik = m.G26
	if s == ik {
		goto as
	}
	il = m.G14
	if s == il {
		goto as
	}
	im = m.G5
	if s != im {
		goto bS
	}
as:
	in = m.G26
	dI = base.B2i32(s == in)
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if dI == 0 {
		goto bU
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[61])))
	n = Fn8039(m, ip)
	a = m.M
	if n != 0 {
		goto bV
	}
	g = 67
	h = c
	goto a
au:
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
	g = hm
	h = hn
	goto a
l:
	if Y == 0 {
		goto A
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto A
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g8
	if g8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if U == 0 {
		goto B
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g9 {
		goto B
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ha
	if ha != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if S == 0 {
		goto C
	}
	hb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hb {
		goto C
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hc
	if hc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	if Z == 0 {
		goto D
	}
	hd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hd {
		goto D
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = he
	if he != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if aa == 0 {
		goto E
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hf {
		goto E
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hg
	if hg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto F
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if T == 0 {
		g = V
		h = W
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hj {
		g = V
		h = W
		goto a
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hk
	if hk != 0 {
		g = V
		h = W
		goto a
	}
	hl = T
	hm = V
	hn = W
	goto au
G:
	S = cL
	T = cM
	U = cG
	V = cH
	W = cI
	X = cN
	Y = cJ
	Z = cK
	aa = cO
	goto l
av:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	cG = gX
	cH = gY
	cI = gZ
	cJ = g0
	cK = g1
	cL = g2
	cM = g4
	cN = g5
	cO = g6
	goto G
aw:
	if aU == 0 {
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aV
		cN = aW
		cO = aX
		goto G
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gV {
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aV
		cN = aW
		cO = aX
		goto G
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gW
	if gW != 0 {
		S = aT
		T = aV
		U = aO
		V = aP
		W = aQ
		X = aW
		Y = aR
		Z = aS
		aa = aX
		goto l
	}
	gX = aO
	gY = aP
	gZ = aQ
	g0 = aR
	g1 = aS
	g2 = aT
	g3 = aU
	g4 = aV
	g5 = aW
	g6 = aX
	goto av
ax:
	if aN == 0 {
		goto H
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gT {
		goto H
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gU
	if gU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	aO = cF
	aP = gL
	aQ = gM
	aR = gN
	aS = cF
	aT = gO
	aU = gP
	aV = gQ
	aW = gR
	aX = gS
	goto aw
bS:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dG <= dH {
		dI = dH
		goto bT
	}
	ad = 0
	aN = s
	gL = 66
	gM = c
	gN = ad
	cF = ad
	gO = ad
	gP = dG
	gQ = ad
	gR = ad
	gS = ad
	goto ax
ay:
	if d8 == 0 {
		goto bW
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d9 <= 1073741823 {
		goto bX
	}
	A = c
I:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(o)+92))
	cc = iM
bY:
	O = *(*int32)(unsafe.Add(a, uint32(cc)))
	if O == 0 {
		goto bZ
	}
	iN = m.G5
	if O != iN {
		goto b0
	}
bZ:
	ew = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if ew != 0 {
		cc = ew
		goto bY
	}
	cd = 0
	cf = cd
	B = cd
	C = cd
b1:
	ez = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[58])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[62])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cg, iQ)
	a = m.M
	if ax == 0 {
		goto b2
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eA {
		t = ax
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eA + 1
	t = ax
az:
	iU = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[63])))
	iV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eE == 0 {
		goto b3
	}
	iW = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, t, eD)
	a = m.M
	D = iW
b4:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if D == 0 {
		goto b5
	}
	if 1073741823 < bg {
		goto aA
	}
	eF = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eF
	if eF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	iY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iZ = m.G32
	if iY == iZ {
		goto b6
	}
	u = D
	k = 0
	bh = b + 64 | 4
	bi = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	i0 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[64])))
	if P == 0 {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eK {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eK + 1
b8:
	aA = m.Env.PyObject_Vectorcall(m, u, bh, bi, P)
	a = m.M
	if k == 0 {
		goto K
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto K
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto aB
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eO
	if eO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	if aA == 0 {
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = cf
	if bj == 0 {
		goto L
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eS {
		goto L
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eT
	if eT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
L:
	if C == 0 {
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eU {
		goto M
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eV
	if eV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if B != 0 {
		goto b9
	}
	K = aA
	i = b
	ab = A
	goto k
ca:
	d7 = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d7
	j = 0
	if d7 == j {
		gX = j
		gY = aq
		gZ = c
		g0 = ar
		g1 = j
		g2 = j
		g3 = n
		g4 = j
		g5 = j
		g6 = j
		goto av
	}
	S = j
	T = j
	U = j
	V = aq
	W = c
	X = j
	Y = ar
	Z = j
	aa = j
	goto l
bU:
	iz = m.G26
	if c == iz {
		goto aD
	}
	iA = m.G14
	if c == iA {
		goto aD
	}
	iB = m.G5
	if c != iB {
		goto cb
	}
aD:
	iC = m.G26
	d8 = base.B2i32(c == iC)
	goto ay
bV:
	iq = m.G1
	dL = 69
	be = m.Env.PyObject_Repr(m, bd)
	a = m.M
	if be != 0 {
		goto cc
	}
	aq = dL
	ar = 0
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if dQ <= 1073741823 {
		goto ca
	}
	as = 0
	S = as
	T = as
	U = 0
	V = aq
	W = c
	X = as
	Y = ar
	Z = as
	aa = as
	goto l
cd:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	ix = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iy = m.G32
	if ix == iy {
		goto ce
	}
	dX = -2147483647
	dY = b + 124
	b7 = 0
	at = n
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	au = Fn8069(m, at, dY, dX)
	a = m.M
	Fn8030(m, b7)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dZ {
		goto aG
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d0
	if d0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d1 {
		goto aH
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d2
	if d2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aH:
	if au != 0 {
		goto cg
	}
	g = 67
	h = c
	goto a
cc:
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[65])))
	is = *(*int32)(unsafe.Add(a, uint32(be)+4))
	it = m.G33
	if is == it {
		I = be
		goto ch
	}
	dM = 0
	dN = Fn8100(m, be, ir)
	a = m.M
	if dN == dM {
		aq = dL
		ar = dM
		goto aE
	}
	I = dN
ch:
	dO = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	iw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ap = Fn8101(m, b+64, iw+89, dP<<25>>31+int32(uint32(dP)>>2)&7)
	a = m.M
	if ap != 0 {
		goto cd
	}
	aq = 68
	ar = I
	goto aE
ce:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dT + 1
ci:
	dU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dU {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dU + 1
cj:
	dV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dV {
		goto aI
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dW
	if dW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	dX = 2
	dY = b + 120
	b7 = b6
	at = b5
	goto cf
cg:
	Fn8102(m, au, 0)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if !(d3 <= 1073741823) {
		g = 67
		h = c
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	d5 = 67
	if d4 == 0 {
		hl = au
		hm = d5
		hn = c
		goto au
	}
	g = d5
	h = c
	goto a
cb:
	d6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= d6 {
		d8 = d6
		goto ay
	}
	g = 71
	h = c
	goto a
aJ:
	if 1073741823 < cb {
		A = bf
		goto I
	}
	ev = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if ev != 0 {
		A = bf
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = bf
	goto I
bW:
	eb = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[58])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[68])))
	iE = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b8, iE)
	a = m.M
	if av == 0 {
		goto ck
	}
	ec = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ec {
		z = av
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ec + 1
	z = av
aK:
	iI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iJ = m.G32
	if iI == iJ {
		goto cl
	}
	ej = b + 64 | 4
	L = 0
	ek = -2147483648
	ae = z
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	iK = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[69])))
	if N == 0 {
		et = L
		eu = ae
		goto cn
	}
	el = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < el {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = el + 1
co:
	af = m.Env.PyObject_Vectorcall(m, ae, ej, ek, N)
	a = m.M
	if L == 0 {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto aL
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ep
	if ep != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	eq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	if af != 0 {
		goto cp
	}
	es = 0
	et = es
	eu = es
cn:
	ag = 0
	aO = et
	aP = 71
	aQ = c
	aR = ag
	aS = ag
	aT = ag
	aU = eu
	aV = ag
	aW = ag
	aX = ag
	goto aw
bX:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	bf = c
	cb = ea
	goto aJ
ck:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto aN
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ed, iG)
	a = m.M
	if iH != 0 {
		goto cq
	}
	g = 71
	h = c
	goto a
aN:
	ee = Fn8044(m, b8)
	a = m.M
	if ee != 0 {
		z = ee
		goto aK
	}
	g = 71
	h = c
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cl:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ef {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ef + 1
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eg {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eg + 1
cs:
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto aO
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	ej = b + 64
	L = ca
	ek = 1
	ae = b9
	goto cm
cp:
	aw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aw + 1
	if aw == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aw
	if aw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = af
	cb = iL
	goto aJ
b0:
	ex = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ex {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ex + 1
ct:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ey {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ey + 1
cu:
	iO = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	cf = O
	B = iO
	C = ce
	goto b1
b:
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	if J != 0 {
		goto cv
	}
	e4 = 0
	d = e4
	v = e4
P:
	e7 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[58])))
	cj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[70])))
	i2 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i1, cj, i2)
	a = m.M
	if aD == 0 {
		goto cw
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e8 {
		e = aD
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8 + 1
	e = aD
aP:
	if d == e {
		bl = 1
		goto m
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto Q
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if i8&64 == 0 {
		goto Q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if -1 < fb {
		goto aQ
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ja&64 == 0 {
		goto aQ
	}
	fc = 1
	if d == e {
		aE = fc
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ck == 0 {
		goto cx
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if fe < 1 {
		aE = fd
		goto d
	}
	cl = ck + 16
	ff = fe
cy:
	jb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if jb == e {
		goto cz
	}
	fg = ff + -1
	if fg == 0 {
		aE = fd
		goto d
	}
	cl = cl + 4
	ff = fg
	goto cy
b2:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto cA
	}
	iR = m.G20
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, eB, iS)
	a = m.M
	if iT == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	eC = Fn8044(m, cg)
	a = m.M
	if eC == 0 {
		goto b
	}
	t = eC
	goto az
b3:
	iX = m.Env.PyObject_GetAttr(m, t, eD)
	a = m.M
	D = iX
	goto b4
aR:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	goto b
b5:
	if 1073741823 < bg {
		goto b
	}
	e2 = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto b
	}
	e3 = t
	goto aR
b6:
	ay = *(*int32)(unsafe.Add(a, uint32(D)+8))
	az = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eG + 1
cB:
	eH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eH {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH + 1
cC:
	ch = 1
	ci = b + 64
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		u = ay
		k = az
		bh = ci
		bi = ch
		goto J
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		u = ay
		k = az
		bh = ci
		bi = ch
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = ay
	k = az
	bh = ci
	bi = ch
	goto J
b7:
	if k == 0 {
		goto R
	}
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		goto R
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		goto b
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 == 0 {
		e3 = u
		goto aR
	}
	goto b
b9:
	eW = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(eW <= 1073741823) {
		K = aA
		i = b
		ab = A
		goto k
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eX
	if eX != 0 {
		K = aA
		i = b
		ab = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	K = aA
	i = b
	ab = A
	goto k
cv:
	aB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = e5 + 1
cD:
	aC = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aC == 0 {
		d = aB
		v = 0
		goto P
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		d = aB
		v = aC
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e6 + 1
	d = aB
	v = aC
	goto P
aS:
	gE = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = cf
	if bx == 0 {
		goto S
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gF {
		goto S
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gG
	if gG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
S:
	if C == 0 {
		goto T
	}
	gH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gH {
		goto T
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gI
	if gI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if B == 0 {
		goto U
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gJ {
		goto U
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gK
	if gK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	aN = gv
	gL = gw
	gM = A
	gN = gx
	cF = gy
	gO = gz
	gP = gA
	gQ = gB
	gR = gC
	gS = gD
	goto ax
n:
	gv = bp
	gw = bq
	gx = br
	gy = bs
	gz = 0
	gA = bt
	gB = bu
	gC = bv
	gD = bw
	goto aS
V:
	cE = 0
	bp = cz
	bq = cA
	br = cB
	bs = cE
	bt = cC
	bu = cD
	bv = cE
	bw = cE
	goto n
aT:
	cz = d
	cA = 74
	cB = J
	cC = v
	cD = 0
	goto V
cw:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cE
	}
	i3 = m.G20
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, e9, i4)
	a = m.M
	if i5 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fa = Fn8044(m, cj)
	a = m.M
	if fa == 0 {
		goto aT
	}
	e = fa
	goto aP
m:
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fq {
		goto aU
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fr
	if fr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	if J == 0 {
		goto aV
	}
	jk = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if jk == v {
		goto aV
	}
	jl = m.Env.PyException_SetTraceback(m, J, v)
	a = m.M
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = J
	if bm == 0 {
		goto W
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fs {
		goto W
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ft
	if ft != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
W:
	if d == 0 {
		goto X
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto X
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	if fv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if v == 0 {
		goto Y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fw {
		goto Y
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fx
	if fx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	if bl != 0 {
		goto cF
	}
	bn = 0
	cz = bn
	cA = 73
	cB = bn
	cC = bn
	cD = bn
	goto V
Q:
	jj = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bl = jj
	goto m
aQ:
	if fb&67108864 == 0 {
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cn {
		goto cG
	}
	ct = 0
aW:
	bl = ct
	goto m
aX:
	bl = fi
	goto m
d:
	fi = aE
	goto aX
cx:
	cm = d
cH:
	if cm == 0 {
		goto cI
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fh != e {
		cm = fh
		goto cH
	}
	aE = fc
	goto d
cz:
	fi = 1
	goto aX
cI:
	jc = m.G23
	aE = base.B2i32(e == jc)
	goto d
cG:
	co = e + 16
	fj = cn
cJ:
	jd = *(*int32)(unsafe.Add(a, uint32(co)))
	if d == jd {
		goto cK
	}
	fk = fj + -1
	if fk != 0 {
		co = co + 4
		fj = fk
		goto cJ
	}
	cp = 0
cL:
	ah = *(*int32)(unsafe.Add(a, uint32(e+16+cp<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+84))
	if -1 < jf {
		goto e
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if jg&64 == 0 {
		goto e
	}
	bk = 1
	if d == ah {
		aF = bk
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cq == 0 {
		goto cM
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if fl < 1 {
		goto e
	}
	cr = cq + 16
	fm = fl
cN:
	jh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if jh == ah {
		aF = bk
		goto f
	}
	fn = fm + -1
	if fn == 0 {
		goto e
	}
	cr = cr + 4
	fm = fn
	goto cN
cK:
	ct = 1
	goto aW
f:
	ct = aF
	goto aW
cO:
	aF = 0
	goto f
e:
	fp = cp + 1
	if fp != cn {
		cp = fp
		goto cL
	}
	goto cO
cM:
	cs = d
cP:
	if cs == 0 {
		goto cQ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	if fo != ah {
		cs = fo
		goto cP
	}
	aF = bk
	goto f
cQ:
	ji = m.G23
	if ah == ji {
		aF = bk
		goto f
	}
	goto e
cF:
	fy = m.G1
	Fn8042(m, fy+75741, 73, fy+1882)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)+88))
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = fz
	if p != 0 {
		goto cR
	}
	fA = *(*int32)(unsafe.Add(a, uint32(o)+92))
	jm = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	w = fz
	E = jm
	x = fB
g:
	if E == 0 {
		goto Z
	}
	fL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fL {
		goto Z
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fM
	if fM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	fN = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[58])))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[71])))
	jo = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cu, jo)
	a = m.M
	if aH == 0 {
		goto cS
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fO {
		F = aH
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fO + 1
	F = aH
aY:
	js = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[72])))
	jt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fS == 0 {
		goto cT
	}
	ju = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, F, fR)
	a = m.M
	f = ju
cU:
	if f != 0 {
		goto cV
	}
	bo = 0
	gv = w
	gw = 75
	gx = p
	gy = bo
	gz = F
	gA = x
	gB = bo
	gC = bo
	gD = bo
	goto aS
cR:
	l = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fC {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fC + 1
cW:
	q = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if q == 0 {
		goto aZ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fD + 1
aZ:
	fE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fE {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fE + 1
cX:
	fF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fF {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fF + 1
cY:
	fG = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = p
	fH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fH {
		goto a0
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fI
	if fI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if q == 0 {
		w = 0
		E = aG
		x = l
		goto g
	}
cZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		w = q
		E = aG
		x = l
		goto g
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		w = q
		E = aG
		x = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = q
	E = aG
	x = l
	goto g
a0:
	if q != 0 {
		goto cZ
	}
	w = 0
	E = aG
	x = l
	goto g
h:
	cz = w
	cA = 75
	cB = p
	cC = x
	cD = aM
	goto V
a1:
	aM = 0
	goto h
cS:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto c0
	}
	jp = m.G20
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fP, jq)
	a = m.M
	if jr == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fQ = Fn8044(m, cu)
	a = m.M
	if fQ == 0 {
		goto a1
	}
	F = fQ
	goto aY
cT:
	jv = m.Env.PyObject_GetAttr(m, F, fR)
	a = m.M
	f = jv
	goto cU
cV:
	fT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fT {
		goto a2
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fU
	if fU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a2:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fV + 1
c1:
	fW = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[58])))
	cv = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[73])))
	jx = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jw, cv, jx)
	a = m.M
	if aI == 0 {
		goto c2
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fX {
		G = aI
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fX + 1
	G = aI
a3:
	jB = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[74])))
	jC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if f1 == 0 {
		goto c3
	}
	jD = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, G, f0)
	a = m.M
	H = jD
c4:
	f2 = 76
	if H != 0 {
		goto c5
	}
	f3 = 0
	bp = w
	bq = f2
	br = p
	bs = f
	bt = x
	bu = f3
	bv = G
	bw = f3
	goto n
a4:
	cy = 0
	bp = w
	bq = 76
	br = p
	bs = f
	bt = x
	bu = cy
	bv = cy
	bw = cy
	goto n
c2:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto c6
	}
	jy = m.G20
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fY, jz)
	a = m.M
	if jA == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	fZ = Fn8044(m, cv)
	a = m.M
	if fZ == 0 {
		goto a4
	}
	G = fZ
	goto a3
c3:
	jE = m.Env.PyObject_GetAttr(m, G, f0)
	a = m.M
	H = jE
	goto c4
c5:
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f4 {
		goto a5
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f5
	if f5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a5:
	jF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jG = m.G32
	if jF == jG {
		goto c7
	}
	ga = -2147483648
	ai = H
	Q = 0
	gb = b + 68
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	jH = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[75])))
	if R == 0 {
		gk = ai
		gl = Q
		goto c9
	}
	gc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gc {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gc + 1
da:
	aJ = m.Env.PyObject_Vectorcall(m, ai, gb, ga, R)
	a = m.M
	if Q == 0 {
		goto aa
	}
	gd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gd {
		goto aa
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ge
	if ge != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	gf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gh {
		goto a7
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gi
	if gi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a7:
	if aJ != 0 {
		goto db
	}
	gj = 0
	gk = gj
	gl = gj
c9:
	bp = w
	bq = f2
	br = p
	bs = f
	bt = x
	bu = gk
	bv = 0
	bw = gl
	goto n
c7:
	cw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f6 + 1
dc:
	f7 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < f7 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = f7 + 1
dd:
	f8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a8:
	ga = 1
	ai = cw
	Q = cx
	gb = b + 64
	goto c8
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = m.Env.PyObject_VectorcallMethod(m, jJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gm {
		goto a9
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gn
	if gn != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a9:
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gp {
		goto ba
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gq
	if gq != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	gr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gr {
		goto bb
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gs
	if gs != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bb:
	aL = 0
	if aK == aL {
		aM = aL
		goto h
	}
	jK = m.G5
	Fn8102(m, aK, jK)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gt {
		aM = aL
		goto h
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gu
	if gu != 0 {
		aM = aL
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aM = aL
	goto h
}
func Fn8379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kT = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[77])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 22144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 106664
	hQ = m.G16
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, bk+106044, b+32)
	a = m.M
d:
	hF = m.G1
	Fn8157(m, hF+22119, 298, hF+1010)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[78])))
	if c0 == hU {
		goto bc
	}
	hW = m.G10
	if c0 != hW {
		goto bd
	}
bc:
	hX = Fn8343(m, O, c1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c5 + 21148
	h0 = m.G4
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, c5+106304, b)
	a = m.M
	be = c4
i:
	ao = 0
	bS = ao
	bT = ao
	bU = ao
	bV = ao
	bW = ao
	bX = 299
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
	Fn8157(m, ho+22119, b6, ho+1010)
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
	cW = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[79])))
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
	hJ = Fn8311(m, l3, l1+l2<<2, b+112, b+84, l2, cd, hI+22144)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 22144
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 106664
	hK = m.G16
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bh+106044, b+64)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[80])))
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
	ib = Fn8380(m, ad, ia, b+108, b+96, b+92, dh)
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
		aI = 299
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
	g5 = 300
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
	K = 301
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
	K = 302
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
	K = 307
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
	gn = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[78])))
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
	cQ = 309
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq + 23978
	kD = m.G4
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, gq+106304, b+16)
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
	dr = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[81])))
	if dq == ic {
		goto bu
	}
	ie = m.G10
	if dq != ie {
		goto bv
	}
bu:
	ig = Fn8343(m, x, dr)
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
	em = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[82])))
	if el == iU {
		goto bE
	}
	iW = m.G10
	if el != iW {
		goto bF
	}
bE:
	iX = Fn8343(m, q, em)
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
	eo = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[83])))
	if en == iZ {
		goto bH
	}
	i1 = m.G10
	if en != i1 {
		goto bI
	}
bH:
	i2 = Fn8343(m, q, eo)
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
	eq = Fn8150(m, i4, ck, -2147483647, ep)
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
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[84])))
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
	cv = 303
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
	jb = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[85])))
	cw = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[86])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[87])))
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
	is = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[85])))
	cs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[88])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[89])))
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
	av = 308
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
	ir = Fn8191(m, dC, iq)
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
	eg = 308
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
	dI = Fn8160(m, cs)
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
	iB = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[91])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[92])))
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
	iK = Fn8381(m, y, P)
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
	iL = Fn8382(m, y, P)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[78])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[85])))
	cA = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[88])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[93])))
	jP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if fm == 0 {
		goto cc
	}
	jQ = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, ah, fl)
	a = m.M
	ai = jQ
cd:
	fn = 304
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
	eK = Fn8160(m, cw)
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
	jm = Fn8150(m, a1, eV, eU, eW)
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
	z = Fn8375(m, e, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z == a2 {
		bd = a2
		goto f
	}
	jt = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[94])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[95])))
	if fV == j8 {
		goto cx
	}
	ka = m.G10
	if fV != ka {
		goto cy
	}
cx:
	kb = Fn8343(m, q, fW)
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[96])))
	jU = m.Env.PyDict_SetItem(m, aZ, jT, e)
	a = m.M
	if bw <= jU {
		goto cB
	}
	ba = 0
	bb = 305
	bc = bw
	goto g
aP:
	ba = fw
	bb = 304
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
	cB = Fn8160(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cB != 0 {
		ah = cB
		goto cb
	}
	fo = 304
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
	fx = 306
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
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(jV+455328+by<<1))))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[97])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[95])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[85])))
	cL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[88])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[98])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[99])))
	kp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kp)+64))
	if gb == 0 {
		goto cY
	}
	kq = m.G1
	kr = m.Env.Py_EnterRecursiveCall(m, kq+14034)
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
	m.Env.PyErr_SetString(m, kv, kt+52899)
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
	cM = Fn8160(m, cL)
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
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[100])))
	Y = Fn8383(m, X, kH, b+108, b+100)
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
	kK = Fn8380(m, Y, kI, b+104, bI, b+88, kJ)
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
		aI = 309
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
	gw = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[78])))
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
	aI = 310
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
	Z = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[101])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[102])))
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
func Fn9797(m *base.Module, l0 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104]))) = H
	Q = 0
	if H != 0 {
		goto A
	}
	j = Q
	k = 1
b:
	oA = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[103])))
	if eY == 0 {
		goto B
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[104])))
	if j^1|base.B2i32(oC == 0) != 0 {
		P = eY
		goto C
	}
	ai = m.G1
	Fn9808(m, ai+52731, k, ai+3278)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[103])))
	if eZ == 0 {
		goto e
	}
	P = eZ
C:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[103]))) = 0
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
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[103])))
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
	m.Env.PyErr_SetString(m, e7, e5+103732)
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
	ap = m.Env.PyImport_AddModuleRef(m, ao+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[105]))) = ap
	if ap == 0 {
		j = Q
		k = 1
		goto b
	}
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[106]))) = ar
	if ar == 0 {
		j = Q
		k = 1
		goto b
	}
	as = 0
	R = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105])))
	fa = m.Env.PyObject_SetAttrString(m, e8, R+87812, e9)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = T + 52736
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = T + 57452
	au = i + 48
	fc = m.Env.PyOS_snprintf(m, au, int32(200), T+78831, i+at)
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
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[107]))) = ax
	if ax == 0 {
		j = aw
		k = 1
		goto b
	}
	ay = 0
	az = m.G1
	aA = m.Env.PyBytes_FromStringAndSize(m, az+106664, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[108]))) = aA
	if aA == 0 {
		j = ay
		k = 1
		goto b
	}
	V = 0
	aB = m.G1
	aC = m.Env.PyUnicode_FromStringAndSize(m, aB+106664, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[109]))) = aC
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
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aD+520192+I))))
	aE = ff & 63
	aF = 0
	J = m.Env.PyUnicode_DecodeUTF8(m, aD+520560+X, aE, aF)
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
	*(*int32)(unsafe.Add(a, uint32(fh+988596+I+128))) = K
	aG = X + aE
	aH = Y + 1
	if aH != 90 {
		I = I + 4
		X = aG
		Y = aH
		goto H
	}
	aI = m.G1
	Z = aI + 520560 + aG
	aJ = m.Env.PyBytes_FromStringAndSize(m, Z, int32(231))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[110]))) = aJ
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
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[111]))) = aK
	if aK == 0 {
		j = z
		k = L
		goto b
	}
	fj = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, Z+263, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[112]))) = aL
	if aL == 0 {
		j = z
		k = L
		goto b
	}
	aa = 128
I:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+988596+aa)))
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
	ab = fn + 521412
J:
	if 29 < uint32(A) {
		goto K
	}
	fo = m.G1
	fp = int32(*(*int8)(unsafe.Add(a, uint32(fo+521440+A))))
	ac = fp
i:
	ft = m.G1
	aN = m.Env.PyLong_FromLong(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft+988596+N+1020))) = aN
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
	aR = Fn9798(m, 0, aQ+862448, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[113]))) = aR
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
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[113])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr+521536+N+272)))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[114])))
	if fB == 0 {
		goto O
	}
	ad = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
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
	fH = m.Env.PyDict_GetItemString(m, ae, fG+52736)
	a = m.M
	if fH != 0 {
		goto P
	}
	aV = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[103])))
	fJ = m.Env.PyDict_SetItemString(m, ae, aV+52736, fI)
	a = m.M
	if fJ < 0 {
		goto d
	}
P:
	n = m.G1
	af = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120]))) = n + 989036
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121]))) = n + 989000
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122]))) = n + 988992
	fK = Fn9799(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	fL = Fn9800(m)
	a = m.M
	if fL < 0 {
		goto d
	}
	fM = Fn9801(m)
	a = m.M
	if fM < 0 {
		goto d
	}
	C = 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[123])))
	aW = 0
	t = Fn9802(m, fO, aW, aW)
	a = m.M
	if t == 0 {
		j = C
		k = 5
		goto b
	}
	ag = 0
	aX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[104])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[124])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[126])))
	q = Fn9802(m, fT, i+48, 1)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[125])))
	u = Fn9803(m, q, fV)
	a = m.M
	if u == 0 {
		e = q
		c = a1
		d = ag
		goto a
	}
	a2 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[104])))
	fX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[127])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = f0
	v = Fn9804(m, i+48, 2)
	a = m.M
	if v == 0 {
		l = 9
		goto c
	}
	a8 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[104])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[130])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[128])))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104])))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[132])))
	p = Fn9805(m, D+862400, f4, f5, f6, f7)
	a = m.M
	if p == 0 {
		l = 12
		goto c
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	f9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = ah
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
S:
	bd = 0
	be = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[104])))
	gb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[134])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[135])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[136])))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[137])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[138])))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[139])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[140])))
	gn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[141])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[142])))
	gr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[143])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[144])))
	gu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[145])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[146])))
	gx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[147])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[148])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[149])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[150])))
	gD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[151])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[152])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[153])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[154])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[155])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[156])))
	gM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[157])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[158])))
	gP = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[159])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[160])))
	gS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[161])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[162])))
	gV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[163])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[164])))
	gY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[165])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[166])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[167])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[168])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[169])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[170])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[171])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[172])))
	ha = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[173])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[174])))
	hd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[175])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[176])))
	hg = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[177])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[178])))
	hj = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[179])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[180])))
	hm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[181])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[182])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[183])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[184])))
	hs = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[185])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[186])))
	hv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[187])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[188])))
	hy = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[189])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[190])))
	hB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[191])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[192])))
	hE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[193])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[194])))
	hH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[195])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[196])))
	hK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[197])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[198])))
	hN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[199])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[200])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[201])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[104])))
	hT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[202])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[203])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[204])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[205])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[206])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[207])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[208])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[209])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[210])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[211])))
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[212])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[213])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[214])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[215])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[216])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[217])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[218])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[219])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[220])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[221])))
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[222])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[223])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[224])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[225])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[226])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[227])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[228])))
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[229])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[138])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[140])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[142])))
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
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[144])))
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[146])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[148])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[150])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[152])))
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[154])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[156])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[158])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[160])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[162])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[164])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[166])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[168])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[170])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[172])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[174])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[176])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[178])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[180])))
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
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[182])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[184])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[186])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[188])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[190])))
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
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[192])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[194])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[196])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[198])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[200])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[230])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[231])))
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[232])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[233])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[234])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[235])))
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[236])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[237])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[238])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[239])))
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
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[240])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[241])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[242])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[243])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[244])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[245])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[246])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[247])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[248])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[249])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[250])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[251])))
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
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[252])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[253])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[254])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[255])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[256])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[257])))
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[258])))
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[259])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[260])))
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[261])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[262])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[263])))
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
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[264])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[265])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[266])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[267])))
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
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[268])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[269])))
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[270])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[271])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[272])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[273])))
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
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[274])))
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
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[275])))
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
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[276])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[277])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[278])))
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
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[279])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[280])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[281])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[282])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[283])))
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
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[284])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[285])))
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[286])))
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
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[287])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[288])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[289])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[290])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[291])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[292])))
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
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[293])))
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
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[294])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[295])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[296])))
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
	n3 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[104])))
	n4 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[297])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[298])))
	n7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[131])))
	n8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	n9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[299])))
	r = Fn9805(m, E+862416, n6, n7, n8, n9)
	a = m.M
	if r == 0 {
		l = 91
		goto c
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ex = 0
	ey = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[104])))
	oc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[298])))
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
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[124])))
	o = Fn9806(m, of)
	a = m.M
	if o == 0 {
		l = F
		goto c
	}
	og = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[300])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ol
	x = Fn9807(m, w, i+52, -2147483647)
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
	om = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[104])))
	on = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[302])))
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
	op = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	oq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[131])))
	or = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	os = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[303])))
	s = Fn9805(m, G+862432, op, oq, or, os)
	a = m.M
	if s == 0 {
		l = 122
		goto c
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	eK = 0
	eL = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[104])))
	ov = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[129])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[104])))
	oy = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[304])))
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
	m.Env.PyErr_SetString(m, oH, oF+52731)
	a = m.M
	goto e
D:
	e2 = 0
	goto E
}
