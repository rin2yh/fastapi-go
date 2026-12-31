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
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 106951
	ig = m.G16
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, a2+106331, b+112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ + 106951
	ia = m.G16
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, aZ+106331, b+144)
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
	iM = m.Env.PyErr_Format(m, iL, dR+55460, b+96)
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
	iE = m.Env.PyErr_Format(m, iD, iB+106415, b+64)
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
	iH = m.Env.PyErr_Format(m, iG, dH+55460, b+80)
	a = m.M
	l = b2
	goto a
cc:
	dI = 106951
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
	dS = 106951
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
	jB = m.Env.PyErr_Format(m, jA, fu+55460, b+48)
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
	jt = m.Env.PyErr_Format(m, js, jq+106415, b+16)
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
	jw = m.Env.PyErr_Format(m, jv, fh+55460, b+32)
	a = m.M
	cr = cq
	goto W
cX:
	fi = 106951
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
	fv = 106951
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
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gK, b, gL, bw, bx, ck, by, gM, gN, R, a4, gO, gP, gQ, a5 int32
	var cl, e, cm, cn, gR, bz, gS, aA, co, a6, gT, gU, gV, cp, cq, cr int32
	var gW, gX, gY, cs, F, gZ, g0, bA, bB, ct, cu, cv, cw, ac, aB, cx int32
	var cy, cz, p, cA, cB, cC, cD, g1, g2, g3, g4, cE, cF, cG, cH, g5 int32
	var g6, K, cI, g7, cJ, g8, cK, g9, ha, G, bC, cL, cM, hb, hc, bD int32
	var bE, cN, cO, cP, cQ, bF, aC, cR, cS, hd, he, aD, cT, cU, cV, cW int32
	var bG, cX, cY, cZ, a7, hf, c0, hg, bH, hh, S, c1, hi, bI, hj, aE int32
	var c2, c3, hk, hl, hm, hn, ho, c4, T, c5, c6, hp, c7, c8, c9, da int32
	var hq, db, hr, bJ, hs, aF, dc, dd, ht, hu, hv, hw, hx, de, H, hy int32
	var hz, bK, bL, df, dg, dh, di, ad, dj, aG, dk, j, dl, dm, dn, do int32
	var hA, dp, hB, hC, dq, dr, a8, ds, hD, dt, bM, du, dv, aH, hE, hF int32
	var hG, hH, hI, bN, hJ, dw, dx, dy, hK, hL, hM, hN, a9, dz, bO, dA int32
	var dB, dC, bP, aI, aJ, dD, dE, hO, v, dF, dG, dH, hP, bQ, L, aK int32
	var dI, hQ, hR, hS, dJ, dK, dL, dM, dN, aL, aM, hT, dO, hU, dP, hV int32
	var dQ, dR, d, c, hW, hX, hY, hZ, dS, dT, dU, h0, h1, N, h2, dV int32
	var h3, dW, h4, h5, z, dX, dY, h6, ae, dZ, h7, h8, bR, O, d0, d1 int32
	var d2, d3, h9, ia, d4, ib, ic, id, ie, ig, ih, bS, bT, d5, d6, d7 int32
	var d8, bU, d9, aN, ea, aO, eb, ec, ed, ee, ef, ba, eg, eh, ei, ej int32
	var ek, el, em, bV, bW, bX, U, n, ii, en, bY, ij, ik, il, im, aP int32
	var bZ, eo, ep, in, eq, io, ip, iq, ir, is, er, it, es, iu, aQ, iv int32
	var et, af, eu, ev, iw, ew, ix, b0, iy, aR, ex, ey, iz, iA, iB, ez int32
	var iC, b1, iD, aS, eA, eB, iE, iF, iG, eC, I, iH, iI, b2, b3, eD int32
	var eE, eF, eG, eH, ag, aT, eI, k, eJ, eK, eL, eM, eN, iJ, iK, eO int32
	var eP, bb, eQ, iL, eR, b4, eS, eT, aU, iM, iN, iO, iP, b5, eU, eV int32
	var eW, iQ, iR, iS, bc, eX, b6, eY, eZ, e0, b7, aV, aW, e1, e2, w int32
	var e3, e4, iT, b8, P, aX, e5, iU, iV, e6, e7, e8, e9, fa, V, W int32
	var fb, fc, fd, fe, ff, fg, fh, iW, fi, fj, iX, iY, iZ, J, i0, i1 int32
	var b9, ca, fk, fl, fm, fn, fo, ah, aY, fp, l, fq, fr, fs, ft, fu int32
	var i2, i3, fv, fw, bd, fx, i4, fy, cb, fz, fA, aZ, i5, i6, i7, i8 int32
	var cc, fB, fC, fD, i9, ja, jb, be, fE, cd, fF, fG, fH, ce, a0, a1 int32
	var fI, fJ, x, fK, fL, jc, cf, Q, a2, fM, jd, je, fN, fO, fP, fQ int32
	var fR, X, Y, fS, fT, fU, fV, o, y, jf, Z, fW, jg, fX, fY, fZ int32
	var jh, ji, jj, jk, jl, jm, jn, jo, f0, f1, jp, jq, f2, bf, f3, jr int32
	var js, jt, ju, f4, bg, f5, f6, bh, f7, f8, f9, ga, gb, gc, gd, jv int32
	var ge, gf, jw, jx, jy, gg, gh, gi, jz, gj, gk, jA, gl, gm, jB, jC int32
	var jD, jE, cg, gn, ch, ai, aj, ak, al, aa, am, an, gp, gq, ao, ap int32
	var aq, ar, as, at, gr, gs, A, B, C, D, E, bi, bj, bk, bl, bm int32
	var gt, gu, au, av, aw, ax, ci, q, r, s, t, u, gv, gw, bn, bo int32
	var bp, bq, gx, f, g, h, i, gy, ay, br, bs, az, gz, gA, gB, gC int32
	var gD, gE, bt, bu, gF, gG, ab, bv, gH, gI, gJ, a3 int32
	var jF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gQ, gV, hH, hM, ie, iP, iS, iZ, i8, jb, jl, jy, jD
	cj = 0
	gK = m.G0
	b = gK - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	gL = m.G1
	jF = *(*int64)(unsafe.Add(a, uint32(gL)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jF
	if l3 == cj {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto d
	}
	if bw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6 + 60285
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6 + 106951
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, a6+106331, b+176)
	a = m.M
d:
	gJ = m.G1
	Fn780(m, gJ+60258, 2472, gJ+2244)
	a = m.M
	a3 = 0
i:
	m.G0 = b + 240
	return a3
j:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bv == 0 {
		a3 = ab
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gH {
		a3 = ab
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gI
	if gI != 0 {
		a3 = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	a3 = ab
	goto i
G:
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		ab = bt
		goto j
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		ab = bt
		goto j
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ab = bt
	goto j
s:
	gz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gz {
		goto H
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gA
	if gA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if ay == 0 {
		goto t
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gB {
		goto t
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC
	if gC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gD {
		goto u
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gE
	if gE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if bs == 0 {
		ab = br
		goto j
	}
	bt = br
	bu = bs
	goto G
a:
	gy = m.G1
	Fn780(m, gy+60258, g, gy+2244)
	a = m.M
	ay = f
	br = 0
	bs = h
	az = i
	goto s
I:
	if cH != 0 {
		goto aT
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[4])))
	K = Fn769(m, g6)
	a = m.M
	if K != 0 {
		goto aU
	}
	cI = 0
	f = cI
	g = 2478
	h = e
	i = cI
	goto a
v:
	cG = m.G1
	Fn780(m, cG+60258, 2476, cG+2244)
	a = m.M
	bt = 0
	bu = e
	goto G
w:
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g0 = m.G32
	if gZ == g0 {
		goto aV
	}
	ac = 0
	aB = F
	cx = b + 236
	cy = -2147483648
aW:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac
	p = Fn772(m, aB, cx, cy)
	a = m.M
	if ac == cz {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cC {
		goto J
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD
	if cD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if p == 0 {
		goto v
	}
	g1 = m.G26
	if e == g1 {
		goto K
	}
	g2 = m.G14
	if e == g2 {
		goto K
	}
	g3 = m.G5
	if e != g3 {
		goto aX
	}
K:
	g4 = m.G26
	cH = base.B2i32(e == g4)
	goto I
aY:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aZ
	}
	gW = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cr, gX)
	a = m.M
	if gY == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cs = Fn783(m, bz)
	a = m.M
	if cs == 0 {
		goto v
	}
	F = cs
	goto w
a0:
	if R == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
y:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
a1:
	cn = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	bz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[10])))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bz, gS)
	a = m.M
	if aA == 0 {
		goto aY
	}
	co = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < co {
		F = aA
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = co + 1
	F = aA
	goto w
E:
	if l2 != 1 {
		goto aS
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cl + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a5
	e = a5
	goto y
F:
	by = 0
	gM = m.G1
	gN = Fn927(m, l3, l1+l2<<2, b+232, by, b+228, l2, bw, gM+60285, by)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gN < by {
		goto a0
	}
	if l2 != 0 {
		e = R
		goto y
	}
	if R != 0 {
		e = R
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a4 + 60285
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4 + 106951
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+106331, b+208)
	a = m.M
	goto d
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ck {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ck + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	goto F
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ct {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ct + 1
a4:
	cu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cu + 1
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	ac = bB
	aB = bA
	cx = b + 232
	cy = 1
	goto aW
aX:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto I
	}
	f = cE
	g = 2477
	h = e
	i = 0
	goto a
k:
	gx = m.G1
	Fn780(m, gx+60258, bq, gx+2244)
	a = m.M
	ay = bn
	br = 0
	bs = bo
	az = bp
	goto s
b:
	gv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gv {
		bn = q
		bo = s
		bp = t
		bq = u
		goto k
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gw
	if gw != 0 {
		bn = q
		bo = s
		bp = t
		bq = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bn = q
	bo = s
	bp = t
	bq = u
	goto k
e:
	ci = 0
	if av == ci {
		bn = au
		bo = aw
		bp = ci
		bq = ax
		goto k
	}
	q = au
	r = av
	s = aw
	t = ci
	u = ax
	goto b
M:
	gt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gt {
		au = bi
		av = bj
		aw = bk
		ax = bm
		goto e
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gu
	if gu != 0 {
		au = bi
		av = bj
		aw = bk
		ax = bm
		goto e
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	au = bi
	av = bj
	aw = bk
	ax = bm
	goto e
c:
	if D == 0 {
		au = A
		av = B
		aw = C
		ax = E
		goto e
	}
	bi = A
	bj = B
	bk = C
	bl = D
	bm = E
	goto M
l:
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		A = ao
		B = ap
		C = aq
		D = ar
		E = at
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		A = ao
		B = ap
		C = aq
		D = ar
		E = at
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	A = ao
	B = ap
	C = aq
	D = ar
	E = at
	goto c
f:
	gp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gp {
		goto N
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gq
	if gq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	if am == 0 {
		A = ai
		B = aj
		C = ak
		D = al
		E = an
		goto c
	}
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	at = an
	goto l
O:
	ch = 0
	ai = gn
	aj = ch
	ak = e
	al = ch
	aa = S
	am = ch
	an = 2480
	goto f
z:
	f = cg
	g = 2481
	h = e
	i = 0
	goto a
P:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		goto Q
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	if gi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	jz = m.G5
	gj = 0
	gk = 2481
	jA = Fn1035(m)
	a = m.M
	if jA != 0 {
		A = jz
		B = gj
		C = e
		D = L
		E = gk
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gg
	gl = m.G1
	if L != 0 {
		goto a6
	}
	gm = 29040
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl + gm
	jB = m.G34
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, gl+55460, b+160)
	a = m.M
	jE = m.G5
	A = jE
	B = gj
	C = e
	D = L
	E = gk
	goto c
a8:
	U = 0
	n = Fn948(m, c, U, U)
	a = m.M
	if n != 0 {
		goto a9
	}
	f = d
	g = 2485
	h = c
	i = U
	goto a
A:
	f = bV
	g = bW
	h = bX
	i = 0
	goto a
R:
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	bV = ej
	bW = ek
	bX = el
	goto A
aT:
	hf = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < c0 {
		goto ba
	}
	hg = m.G5
	*(*int32)(unsafe.Add(a, uint32(hg))) = c0 + 1
ba:
	bH = 0
	hh = m.G5
	S = Fn948(m, e, bH, bH)
	a = m.M
	if S != 0 {
		goto bb
	}
	f = hh
	g = 2480
	h = e
	i = bH
	goto a
aU:
	g7 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[5])))
	g8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cK == 0 {
		goto bc
	}
	g9 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, K, cJ)
	a = m.M
	G = g9
bd:
	if G != 0 {
		goto be
	}
	bC = 0
	ao = bC
	ap = bC
	aq = e
	ar = bC
	as = K
	at = 2478
	goto l
bc:
	ha = m.Env.PyObject_GetAttr(m, K, cJ)
	a = m.M
	G = ha
	goto bd
be:
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cL {
		goto S
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cM
	if cM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	hb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hc = m.G32
	if hb == hc {
		goto bf
	}
	bF = 0
	aC = G
	cR = b + 236
	cS = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bF
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = he
	aD = Fn772(m, aC, cR, cS)
	a = m.M
	Fn746(m, bF)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cT {
		goto T
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cU
	if cU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	cV = 2478
	if aD != 0 {
		goto bh
	}
	cW = 0
	f = cW
	g = cV
	h = e
	i = cW
	goto a
bf:
	bD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cN + 1
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cO + 1
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto U
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	bF = bE
	aC = bD
	cR = b + 232
	cS = 2
	goto bg
bh:
	bG = 0
	Fn815(m, aD, bG, bG)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cX {
		bV = bG
		bW = cV
		bX = e
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cY
	cZ = 2478
	a7 = 0
	if cY == a7 {
		ej = a7
		ek = cZ
		el = e
		em = aD
		goto R
	}
	f = a7
	g = cZ
	h = e
	i = a7
	goto a
bb:
	c1 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[12])))
	hj = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bI, hj)
	a = m.M
	if aE == 0 {
		goto bk
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c2 {
		T = aE
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2 + 1
	T = aE
V:
	c5 = 0
	c6 = m.Env.PySequence_Contains(m, T, S)
	a = m.M
	hp = m.G5
	if c5 <= c6 {
		goto bl
	}
	ai = hp
	aj = T
	ak = e
	al = 0
	aa = S
	am = c5
	an = 2480
	goto f
bk:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bm
	}
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.G5
	hn = m.Env.PyErr_GivenExceptionMatches(m, c3, hl)
	a = m.M
	if hn == 0 {
		gn = hm
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	ho = m.G5
	c4 = Fn783(m, bI)
	a = m.M
	if c4 == 0 {
		gn = ho
		goto O
	}
	T = c4
	goto V
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto X
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	hq = m.G5
	if c6 != 1 {
		d = hq
		c = e
		goto bn
	}
	db = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[13])))
	hs = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bJ, hs)
	a = m.M
	if aF == 0 {
		goto bo
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		H = aF
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc + 1
	H = aF
Y:
	hy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hz = m.G32
	if hy == hz {
		goto bp
	}
	ad = 0
	dj = b + 236
	aG = H
	dk = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
	j = Fn772(m, aG, dj, dk)
	a = m.M
	if ad == 0 {
		goto B
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dn {
		goto Z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = do
	if do != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Z:
	hA = m.G5
	if j == 0 {
		cg = hA
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hB = m.G13
	if dp == hB {
		goto br
	}
	hC = m.G11
	if dp != hC {
		goto bs
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dq != 2 {
		aH = dq
		goto aa
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ds {
		dt = dr
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ds + 1
	hD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = hD
bt:
	bM = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bM)))
	if du <= 1073741823 {
		dB = du
		dC = a8
		bP = bM
		goto ab
	}
	aI = a8
	aJ = bM
ac:
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dD {
		aL = aI
		aM = aJ
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE == 0 {
		dL = j
		dM = aI
		dN = aJ
		goto ad
	}
	aL = aI
	aM = aJ
m:
	hT = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < dO {
		goto ae
	}
	hU = m.G5
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = dP
	if dP != 0 {
		goto ae
	}
	hV = m.G5
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto af
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	d = aL
	c = aM
bn:
	hW = m.G26
	if c == hW {
		goto ag
	}
	hX = m.G14
	if c == hX {
		goto ag
	}
	hY = m.G5
	if c != hY {
		goto bu
	}
ag:
	hZ = m.G26
	dU = base.B2i32(c == hZ)
bv:
	if dU != 0 {
		goto a8
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[4])))
	N = Fn769(m, h1)
	a = m.M
	if N != 0 {
		goto bw
	}
	f = d
	g = 2483
	h = c
	i = 0
	goto a
bo:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bx
	}
	ht = m.G20
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.G5
	hw = m.Env.PyErr_GivenExceptionMatches(m, dd, hu)
	a = m.M
	if hw == 0 {
		cg = hv
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	hx = m.G5
	de = Fn783(m, bJ)
	a = m.M
	if de == 0 {
		cg = hx
		goto z
	}
	H = de
	goto Y
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < df {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = df + 1
by:
	dg = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dg {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dg + 1
bz:
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	ad = bL
	dj = b + 232
	aG = bK
	dk = 2
	goto bq
ad:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	aL = dM
	aM = dN
	goto m
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	hP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hP)+112))
	L = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if L != 0 {
		goto bB
	}
	gg = 0
	goto P
aj:
	q = dF
	r = j
	s = e
	t = 0
	u = 2481
	goto b
bs:
	hO = m.G5
	v = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if v != 0 {
		goto bA
	}
	dF = hO
	goto aj
ab:
	*(*int32)(unsafe.Add(a, uint32(bP))) = dB + 1
	aI = dC
	aJ = bP
	goto ac
bC:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dz + 1
bD:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dA {
		aI = a9
		aJ = bO
		goto ac
	}
	dB = dA
	dC = a9
	bP = bO
	goto ab
aa:
	if aH < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	hE = m.G1
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, hE+106415, b+128)
	a = m.M
	hI = m.G5
	dF = hI
	goto aj
br:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv == 2 {
		goto bC
	}
	aH = dv
	goto aa
bE:
	bN = 0
	hJ = m.G5
	dw = 2481
	if aH < bN {
		q = hJ
		r = j
		s = e
		t = bN
		u = dw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	dx = m.G1
	if aH == 1 {
		goto bF
	}
	dy = 29040
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx + dy
	hK = m.G34
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dx+55460, b+144)
	a = m.M
	hN = m.G5
	q = hN
	r = j
	s = e
	t = bN
	u = dw
	goto b
bF:
	dy = 106951
	goto bG
bB:
	aK = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aK == 0 {
		gg = 1
		goto P
	}
	dI = 0
	hQ = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	hR = Fn1038(m, hQ, 2)
	a = m.M
	hS = m.G5
	if !(dI <= hR) {
		ai = hS
		aj = dI
		ak = e
		al = L
		aa = aK
		am = v
		an = 2481
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		aL = L
		aM = aK
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		aL = L
		aM = aK
		goto m
	}
	dL = v
	dM = L
	dN = aK
	goto ad
bu:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dS <= dT {
		dU = dT
		goto bv
	}
	f = d
	g = 2482
	h = c
	i = dS
	goto a
bw:
	h2 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[5])))
	h3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dW == 0 {
		goto bH
	}
	h4 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, N, dV)
	a = m.M
	z = h4
bI:
	if z != 0 {
		goto bJ
	}
	bi = d
	bj = 0
	bk = c
	bl = N
	bm = 2483
	goto M
bH:
	h5 = m.Env.PyObject_GetAttr(m, N, dV)
	a = m.M
	z = h5
	goto bI
bJ:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto ak
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	h6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[14])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dZ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dZ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	bR = 0
	O = m.Env.PyObject_VectorcallMethod(m, h8, b+232, int32(-2147483646), bR)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto al
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	d2 = 2484
	if O == 0 {
		ao = d
		ap = bR
		aq = c
		ar = 0
		as = z
		at = d2
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h9 = m.G33
	if d3 == h9 {
		goto bL
	}
	ia = m.G5
	if O != ia {
		d4 = m.G1
		ib = *(*int32)(unsafe.Add(a, uint32(d3)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = d4 + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ib
		ic = m.G16
		id = *(*int32)(unsafe.Add(a, uint32(ic)))
		ie = m.Env.PyErr_Format(m, id, d4+28805, b)
		a = m.M
		ao = d
		ap = bR
		aq = c
		ar = O
		as = z
		at = d2
		goto l
	}
bL:
	ig = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ih = m.G32
	if ig == ih {
		goto bM
	}
	bU = 0
	d9 = b + 236
	aN = z
	ea = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = O
	aO = Fn772(m, aN, d9, ea)
	a = m.M
	Fn746(m, bU)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
an:
	ef = 2483
	if aO == 0 {
		bV = d
		bW = ef
		bX = c
		goto A
	}
	ba = 0
	Fn815(m, aO, ba, ba)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eg {
		f = d
		g = ef
		h = c
		i = ba
		goto a
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eh
	ei = 2483
	if eh != 0 {
		f = d
		g = ei
		h = c
		i = ba
		goto a
	}
	ej = d
	ek = ei
	el = c
	em = aO
	goto R
bM:
	bS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d5 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d5 + 1
bO:
	d6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d6 + 1
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	bU = bT
	d9 = b + 232
	aN = bS
	ea = 2
	goto bN
a9:
	ii = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[15])))
	if n != en {
		goto bQ
	}
	af = 1
g:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto ap
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	iw = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1])))
	if af == 0 {
		goto bR
	}
	ix = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[16])))
	iy = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ew, b0, iy)
	a = m.M
	if aR == 0 {
		goto bS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ex {
		J = aR
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ex + 1
	J = aR
aq:
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i1 = m.G32
	if i0 == i1 {
		goto bT
	}
	fo = b + 236
	ah = 0
	aY = J
	fp = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	l = Fn772(m, aY, fo, fp)
	a = m.M
	if ah == 0 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fq {
		goto C
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fr
	if fr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	fs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fs {
		goto ar
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ft
	if ft != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ar:
	if l != 0 {
		goto bV
	}
	f = d
	g = 2486
	h = c
	i = 0
	goto a
bQ:
	bY = 0
	ij = m.G5
	if n == ij {
		af = bY
		goto g
	}
	ik = *(*int32)(unsafe.Add(a, uint32(n)+4))
	il = m.G33
	if ik != il {
		goto bW
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if im != 1 {
		af = bY
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bZ = aP & 32
	eo = int32(uint32(aP)>>2) & 7
	if eo == 1 {
		goto bX
	}
	if eo != 2 {
		goto bY
	}
	if bZ == 0 {
		goto bZ
	}
	if aP&64 != 0 {
		goto b0
	}
	ep = 28
b1:
	in = int32(*(*uint16)(unsafe.Add(a, uint32(n+ep))))
	aQ = in
n:
	if aQ != 34 {
		af = bY
		goto g
	}
	af = 1
	goto g
bW:
	iv = m.Env.PyObject_RichCompare(m, n, en, int32(2))
	a = m.M
	et = Fn963(m, iv)
	a = m.M
	if et < 0 {
		au = d
		av = n
		aw = c
		ax = 2485
		goto e
	}
	af = et
	goto g
bY:
	if bZ == 0 {
		goto b2
	}
	if aP&64 != 0 {
		goto b3
	}
	er = 28
b4:
	es = n + er
b5:
	iu = *(*int32)(unsafe.Add(a, uint32(es)))
	aQ = iu
	goto n
bZ:
	ir = *(*int32)(unsafe.Add(a, uint32(n)+28))
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir))))
	aQ = is
	goto n
bX:
	if bZ == 0 {
		goto b6
	}
	if aP&64 != 0 {
		goto b7
	}
	eq = 28
b8:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(n+eq))))
	aQ = io
	goto n
b0:
	ep = 20
	goto b1
b6:
	ip = *(*int32)(unsafe.Add(a, uint32(n)+28))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	aQ = iq
	goto n
b7:
	eq = 20
	goto b8
b2:
	it = *(*int32)(unsafe.Add(a, uint32(n)+28))
	es = it
	goto b5
b3:
	er = 20
	goto b4
as:
	ga = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	gc = 0
	gd = 2486
	jv = Fn1035(m)
	a = m.M
	if jv != 0 {
		A = d
		B = gc
		C = c
		D = Q
		E = gd
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f9
	ge = m.G1
	if Q != 0 {
		goto b9
	}
	gf = 29040
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge + gf
	jw = m.G34
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_Format(m, jx, ge+55460, b+112)
	a = m.M
	A = d
	B = gc
	C = c
	D = Q
	E = gd
	goto c
h:
	jf = m.G5
	if d == jf {
		goto o
	}
	Z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if Z != 0 {
		goto cb
	}
	f = d
	g = 2490
	h = y
	i = o
	goto a
au:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = fU
	y = fV
	goto h
bR:
	iC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[17])))
	iD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ew, b1, iD)
	a = m.M
	if aS == 0 {
		goto cc
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		I = aS
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
	I = aS
av:
	iH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iI = m.G32
	if iH == iI {
		goto cd
	}
	eH = b + 236
	ag = 0
	aT = I
	eI = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
	k = Fn772(m, aT, eH, eI)
	a = m.M
	if ag == 0 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		goto aw
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM
	if eM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aw:
	if k != 0 {
		goto cf
	}
	f = d
	g = 2488
	h = c
	i = 0
	goto a
bS:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto ax
	}
	iz = m.G20
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, ey, iA)
	a = m.M
	if iB != 0 {
		goto cg
	}
	f = d
	g = 2486
	h = c
	i = U
	goto a
ax:
	ez = Fn783(m, b0)
	a = m.M
	if ez != 0 {
		J = ez
		goto aq
	}
	f = d
	g = 2486
	h = c
	i = U
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
cc:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto ay
	}
	iE = m.G20
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eB, iF)
	a = m.M
	if iG != 0 {
		goto ch
	}
	f = d
	g = 2488
	h = c
	i = U
	goto a
ay:
	eC = Fn783(m, b1)
	a = m.M
	if eC != 0 {
		I = eC
		goto av
	}
	f = d
	g = 2488
	h = c
	i = U
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cd:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eD {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eD + 1
ci:
	eE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eE {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eE + 1
cj:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eF {
		goto az
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	eH = b + 232
	ag = b3
	aT = b2
	eI = 2
	goto ce
cf:
	eN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iJ = m.G13
	if eN == iJ {
		goto ck
	}
	iK = m.G11
	if eN != iK {
		goto cl
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eO != 2 {
		aU = eO
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eQ {
		eR = eP
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eQ + 1
	iL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eR = iL
cm:
	b4 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eS <= 1073741823 {
		eZ = bb
		e0 = eS
		b7 = b4
		goto aB
	}
	aV = bb
	aW = b4
aC:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e1 {
		V = aV
		W = aW
		goto p
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e2
	if e2 == 0 {
		e8 = k
		e9 = aV
		fa = aW
		goto aD
	}
	V = aV
	W = aW
p:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		o = V
		y = W
		goto h
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		o = V
		y = W
		goto h
	}
	fU = V
	fV = W
	goto au
aE:
	fe = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fe {
		goto aF
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ff
	if ff != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	fg = 0
	fh = 2488
	iW = Fn1035(m)
	a = m.M
	if iW != 0 {
		A = d
		B = fg
		C = c
		D = P
		E = fh
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fd
	fi = m.G1
	if P != 0 {
		goto cn
	}
	fj = 29040
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi + fj
	iX = m.G34
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, fi+55460, b+64)
	a = m.M
	A = d
	B = fg
	C = c
	D = P
	E = fh
	goto c
aD:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	V = e9
	W = fa
	goto p
cp:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	iT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	P = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if P != 0 {
		goto cq
	}
	fd = 0
	goto aE
aH:
	q = d
	r = k
	s = c
	t = 0
	u = 2488
	goto b
cl:
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w != 0 {
		goto cp
	}
	goto aH
aB:
	*(*int32)(unsafe.Add(a, uint32(b7))) = e0 + 1
	aV = eZ
	aW = b7
	goto aC
cr:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eX {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eX + 1
cs:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= eY {
		aV = bc
		aW = b6
		goto aC
	}
	eZ = bc
	e0 = eY
	b7 = b6
	goto aB
aA:
	if aU < 3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iM = m.G1
	iN = m.G34
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_Format(m, iO, iM+106415, b+32)
	a = m.M
	goto aH
ck:
	eT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eT == 2 {
		goto cr
	}
	aU = eT
	goto aA
ct:
	b5 = 0
	eU = 2488
	if aU < b5 {
		q = d
		r = k
		s = c
		t = b5
		u = eU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	eV = m.G1
	if aU == 1 {
		goto cu
	}
	eW = 29040
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	iQ = m.G34
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, eV+55460, b+48)
	a = m.M
	q = d
	r = k
	s = c
	t = b5
	u = eU
	goto b
cu:
	eW = 106951
	goto cv
cq:
	aX = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aX == 0 {
		fd = 1
		goto aE
	}
	e5 = 0
	iU = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	iV = Fn1038(m, iU, 2)
	a = m.M
	if !(e5 <= iV) {
		ai = d
		aj = e5
		ak = c
		al = P
		aa = w
		am = aX
		an = 2488
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e6 {
		V = P
		W = aX
		goto p
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e7
	if e7 != 0 {
		V = P
		W = aX
		goto p
	}
	e8 = w
	e9 = P
	fa = aX
	goto aD
cn:
	fj = 106951
	goto co
bT:
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fk + 1
cw:
	fl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fl {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fl + 1
cx:
	fm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fm {
		goto aI
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fn
	if fn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	fo = b + 232
	ah = ca
	aY = b9
	fp = 2
	goto bU
bV:
	fu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i2 = m.G13
	if fu == i2 {
		goto cy
	}
	i3 = m.G11
	if fu != i3 {
		goto cz
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fv != 2 {
		aZ = fv
		goto aJ
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		fy = fw
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fx + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fy = i4
cA:
	cb = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fz <= 1073741823 {
		fG = bd
		fH = fz
		ce = cb
		goto aK
	}
	a0 = bd
	a1 = cb
aL:
	fI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fI {
		X = a0
		Y = a1
		goto q
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fJ
	if fJ == 0 {
		fP = l
		fQ = a0
		fR = a1
		goto aM
	}
	X = a0
	Y = a1
q:
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		o = X
		y = Y
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	if fT != 0 {
		o = X
		y = Y
		goto h
	}
	fU = X
	fV = Y
	goto au
aM:
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	X = fQ
	Y = fR
	goto q
cB:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	jc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(jc)+112))
	Q = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Q != 0 {
		goto cC
	}
	f9 = 0
	goto as
aO:
	q = d
	r = l
	s = c
	t = 0
	u = 2486
	goto b
cz:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto cB
	}
	goto aO
aK:
	*(*int32)(unsafe.Add(a, uint32(ce))) = fH + 1
	a0 = fG
	a1 = ce
	goto aL
cD:
	be = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fE {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fE + 1
cE:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= fF {
		a0 = be
		a1 = cd
		goto aL
	}
	fG = be
	fH = fF
	ce = cd
	goto aK
aJ:
	if aZ < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	i5 = m.G1
	i6 = m.G34
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, i5+106415, b+80)
	a = m.M
	goto aO
cy:
	fA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fA == 2 {
		goto cD
	}
	aZ = fA
	goto aJ
cF:
	cc = 0
	fB = 2486
	if aZ < cc {
		q = d
		r = l
		s = c
		t = cc
		u = fB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	fC = m.G1
	if aZ == 1 {
		goto cG
	}
	fD = 29040
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fC + fD
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, fC+55460, b+96)
	a = m.M
	q = d
	r = l
	s = c
	t = cc
	u = fB
	goto b
cG:
	fD = 106951
	goto cH
cC:
	a2 = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if a2 == 0 {
		f9 = 1
		goto as
	}
	fM = 0
	jd = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	je = Fn1038(m, jd, 2)
	a = m.M
	if !(fM <= je) {
		ai = d
		aj = fM
		ak = c
		al = Q
		aa = x
		am = a2
		an = 2486
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		X = Q
		Y = a2
		goto q
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		X = Q
		Y = a2
		goto q
	}
	fP = x
	fQ = Q
	fR = a2
	goto aM
o:
	jp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jq = m.G11
	if jp != jq {
		goto cI
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if f2 <= bf {
		goto aP
	}
	if bf <= f2>>1 {
		goto aP
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f3 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bf + 1
	jr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(jr+bf<<2))) = o
r:
	bh = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bh != 0 {
		goto cK
	}
	f = d
	g = 2492
	h = y
	i = o
	goto a
cb:
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW + 1
cL:
	jg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(jg))) = d
	fX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+56))
	if fY == 0 {
		goto cM
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	if fZ != 0 {
		goto cN
	}
cM:
	jh = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jh
	ji = m.G1
	jj = m.G16
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+10588, b+16)
	a = m.M
cO:
	q = d
	r = Z
	s = y
	t = o
	u = 2490
	goto b
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto o
cN:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[18])))
	jo = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, o, jn, Z)
	a = m.M
	if 0 <= jo {
		goto cP
	}
	goto cO
aQ:
	f = d
	g = 2491
	h = y
	i = o
	goto a
cI:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	f4 = 0
	bg = m.Env.PyObject_VectorcallMethod(m, ju, b+232, int32(-2147483646), f4)
	a = m.M
	if bg == f4 {
		goto aQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto r
aP:
	js = m.Env.PyList_Append(m, p, o)
	a = m.M
	if 0 <= js {
		goto r
	}
	goto aQ
cK:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = p
	f8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f8 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f8 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = y
	ay = d
	br = bh
	bs = y
	az = o
	goto s
b9:
	gf = 106951
	goto ca
a6:
	gm = 106951
	goto a7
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
	gH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	gy = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 76663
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
	gU = m.Env.PyErr_Format(m, gT, av+106331, b)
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
	Fn1193(m, gx+76632, 426, gx+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 76663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg + 29040
	kL = m.G16
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, bg+106331, b+32)
	a = m.M
	goto y
h:
	gV = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[22])))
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
	Fn1193(m, gd+76632, n, gd+2429)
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
	gJ = Fn1234(m, l3, l1+l2<<2, b+64, b+96, l2, bm, gI+76663)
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
	cq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[23])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[24])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c2 {
		w = b
		Z = bN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c2 + 1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[24])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[24])))
	c3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c3 {
		c4 = bO
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c3 + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[24])))
	c4 = hV
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c4
	hX = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[23])))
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
	al = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[25])))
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
	df = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[23])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[23])))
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
	do = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[22])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[22])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[23])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[26])))
	bU = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[27])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[28])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[23])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[23])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[23])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[23])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[22])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[29])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[25])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[22])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[23])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[30])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[23])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[31])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[22])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[23])))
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
	as = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[25])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[23])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i0
	l6 = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 106951
	jf = m.G16
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, bu+106331, b+32)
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
	ji = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[34])))
	cs = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[35])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs + 106951
	i6 = m.G16
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bs+106331, b+64)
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
	lR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[34])))
	dE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[37])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[38])))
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
	lK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[39])))
	lL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[40])))
	lM = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[41])))
	lN = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[42])))
	lO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[43])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[44])))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[45])))
	if eh < 1 {
		goto bM
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if jr == 28 {
		ei = m.G1
		ej = eh + -1
		*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[45]))) = ej
		ac = *(*int32)(unsafe.Add(a, uint32(ei+930612+ej<<2)+1392))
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
	jD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[34])))
	cy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[46])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[34])))
	cC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[35])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[36])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[34])))
	cG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[37])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[34])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[47])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[38])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[48])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fQ {
		bA = cM
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fQ + 1
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[48])))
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
	kE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[34])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[49])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[50])))
	gi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gi {
		gj = c0
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gi + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[50])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[52])))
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
	an = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[53])))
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
	lg = m.Env.PyErr_Format(m, lf, ld+106731, b)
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
	lB = m.Env.PyErr_Format(m, lA, ly+106731, b+16)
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
func Fn4152(m *base.Module, l0 int32) int32 {
	a := m.M
	var gV, b, gW, cc, gX, gY, gZ, cd, ce, a3, bt, cf, cg, ch, ci, cj int32
	var ck, bu, g0, g1, g2, g3, bv, cl, bw, cm, g4, cn, bx, g5, co, g6 int32
	var cp, cq, cr, cs, ct, cu, cv, by, r, aC, cw, cx, bz, g7, g8, af int32
	var a4, L, g9, ha, cy, cz, hb, cA, cB, bA, aD, hc, hd, bB, a5, bC int32
	var bD, a6, a7, bE, a8, bF, bG, he, hf, cC, cD, a9, hg, ba, cE, cF int32
	var hh, cG, cH, hi, aE, cI, hj, cJ, hk, cK, hl, cL, hm, cM, cN, cO int32
	var bH, cP, hn, ho, hp, cQ, cR, hq, cS, hr, cT, aF, cU, cV, cW, cX int32
	var hs, ht, bI, hu, hv, hw, cY, cZ, c0, c1, c2, c3, c4, hx, hy, hz int32
	var bJ, hA, c5, c6, c7, bK, c8, c9, bL, da, db, dc, dd, hB, hC, hD int32
	var bM, hE, hF, hG, hH, bN, hI, hJ, de, hK, hL, E, bO, hM, hN, hO int32
	var hP, hQ, hR, df, hS, dg, hT, N, dh, hU, di, ag, dj, hV, hW, hX int32
	var dk, dl, dm, dn, do, dp, hY, A, dq, dr, bb, ds, ah, dt, hZ, h0 int32
	var h1, du, dv, ai, dw, h2, h3, h4, dx, dy, dz, dA, dB, h5, dC, h6 int32
	var O, dD, h7, dE, aj, dF, h8, h9, ia, dG, dH, dI, dJ, dK, ib, dL int32
	var ic, P, dM, id, dN, ak, dO, ie, ig, ih, dP, dQ, dR, dS, dT, ii int32
	var aG, ij, Q, dU, ik, dV, al, dW, il, im, in, dX, dY, dZ, d0, bc int32
	var io, ip, am, d1, iq, ir, is, d2, d3, bP, it, iu, s, bQ, d4, d5 int32
	var an, d6, ao, d7, iv, iw, ix, d8, d9, ap, ea, iy, iz, iA, eb, ec int32
	var aq, ed, iB, iC, iD, ee, ef, eg, eh, bR, iE, iF, iG, B, ei, ej int32
	var bd, ek, ar, el, iH, iI, iJ, em, en, as, eo, iK, iL, iM, ep, eq int32
	var er, es, et, iN, eu, iO, R, ev, iP, ew, at, ex, iQ, iR, iS, ey int32
	var ez, eA, eB, eC, iT, eD, iU, S, eE, iV, eF, au, eG, iW, iX, iY int32
	var eH, eI, eJ, eK, eL, iZ, j, i0, T, eM, i1, eN, av, eO, i2, i3 int32
	var i4, eP, eQ, eR, eS, eT, i5, i6, aH, i7, i8, aw, eU, eV, bS, eW int32
	var i9, ja, jb, eX, eY, bT, jc, jd, je, U, eZ, e0, jf, jg, V, jh int32
	var e1, e2, ji, jj, jk, e3, e4, e5, e6, e7, e8, jl, jm, aI, jn, jo int32
	var ax, e9, fa, fb, fc, jp, jq, jr, fd, fe, js, jt, F, be, v, ff int32
	var fg, fh, ju, jv, jw, bU, fi, jx, jy, jz, aJ, jA, jB, jC, jD, W int32
	var jE, aK, ay, fj, fk, fl, fm, fn, fo, jF, jG, jH, fp, fq, jI, jJ int32
	var C, t, fr, bf, fs, jK, jL, jM, ft, fu, jN, jO, jP, bV, fv, jQ int32
	var jR, jS, aL, jT, jU, jV, jW, X, jX, aM, az, fw, fx, fy, fz, fA int32
	var fB, jY, jZ, j0, fC, fD, fE, fF, j1, j2, e, K, fG, fH, j3, j4 int32
	var j5, j6, j7, j8, fI, j9, ka, fJ, fK, fL, fM, kb, kc, kd, fN, ke int32
	var kf, kg, kh, fO, bW, bX, G, fP, fQ, ki, kj, kk, fR, fS, kl, km int32
	var kn, bY, aN, ko, kp, kq, kr, H, ks, aO, kt, ku, kv, fT, kw, kx int32
	var fU, fV, fW, fX, bg, I, fY, fZ, ky, kz, kA, bZ, aP, kB, kC, kD int32
	var kE, J, kF, aQ, kG, kH, kI, f0, kJ, kK, f1, f2, f3, f4, f5, kL int32
	var kM, Y, kN, f6, f7, kO, kP, kQ, f8, f9, ga, gb, kR, kS, D, u int32
	var gc, bh, gd, kT, kU, kV, ge, gf, kW, kX, kY, b0, gg, kZ, k0, k1 int32
	var aR, k2, k3, k4, k5, Z, k6, aS, aA, gh, gi, gj, gk, gl, gm, k7 int32
	var k8, k9, gn, gp, aB, gq, gr, la, lb, lc, gs, gt, b1, gu, gv, b2 int32
	var b3, b4, k, l, n, o, gw, p, q, gx, f, g, h, i, gy, bi int32
	var aT, bj, bk, bl, bm, gz, gA, aa, ab, ac, ad, ae, gB, gC, aU, aV int32
	var aW, aX, w, x, y, z, gD, gE, aY, aZ, a0, bn, bo, bp, gF, gG int32
	var a1, a2, bq, br, b5, gH, gI, gJ, b6, b7, gK, gL, ld, le, lf, b8 int32
	var b9, gM, gN, gO, gP, c, d, lg, gQ, lh, li, ca, gR, bs, lj, gS int32
	var gT, lk, ll, lm, ln, lo, lp, gU, cb int32
	var lq, lr int64
	_, _, _, _, _, _, _, _ = g4, jh, jE, jX, ks, kF, kN, k6
	gV = m.G0
	b = gV - 256
	m.G0 = b
	gW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[54])))
	if cc == 0 {
		goto aA
	}
	if cc != l0 {
		goto aB
	}
	cb = 0
v:
	m.G0 = b + 256
	return cb
aA:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
aC:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[54]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[55]))) = a3
	bt = 0
	if a3 != 0 {
		goto aD
	}
	c = 1
	d = bt
a:
	lg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[54])))
	if gQ == 0 {
		goto aE
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[55])))
	if d^1|base.B2i32(li == 0) != 0 {
		bs = gQ
		goto aF
	}
	ca = m.G1
	Fn4167(m, ca+4495, c, ca+843)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[54])))
	if gR == 0 {
		goto g
	}
	bs = gR
aF:
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[54]))) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gS {
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gT
	if gT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
g:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[54])))
	if lp != 0 {
		goto aG
	}
	gU = -1
aH:
	cb = gU
	goto v
aB:
	gX = m.G1
	gY = m.G6
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+99512)
	a = m.M
	cb = -1
	goto v
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cf + 1
aI:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[56]))) = ch
	if ch == 0 {
		c = 1
		d = bt
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[57]))) = cj
	if cj == 0 {
		c = 1
		d = bt
		goto a
	}
	ck = 0
	bu = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[54])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[56])))
	g2 = m.Env.PyObject_SetAttrString(m, g0, bu+88099, g1)
	a = m.M
	if !(ck <= g2) {
		c = 1
		d = ck
		goto a
	}
	g3 = m.G7
	bv = *(*int32)(unsafe.Add(a, uint32(g3)))
	if bv&-65536 == 51314688 {
		goto aJ
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bv) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bv)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw + 4500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bw + 57703
	cm = b + 48
	g4 = m.Env.PyOS_snprintf(m, cm, int32(200), bw+79118, b+cl)
	a = m.M
	cn = 1
	bx = 0
	g5 = m.Env.PyErr_WarnEx(m, bx, cm, cn)
	a = m.M
	if g5 < bx {
		c = cn
		d = bx
		goto a
	}
aJ:
	co = 0
	g6 = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[58]))) = cp
	if cp == 0 {
		c = 1
		d = co
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+106951, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[59]))) = cs
	if cs == 0 {
		c = 1
		d = cq
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+106951, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[60]))) = cv
	if cv == 0 {
		c = 1
		d = ct
		goto a
	}
	by = 0
	r = m.Env.PyBytes_FromStringAndSize(m, by, int32(1389))
	a = m.M
	if r == by {
		c = 1
		d = by
		goto a
	}
	aC = r + 16
	cw = 0
	cx = cw
	bz = cw
aK:
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+313264+bz))))
	af = cx
	a4 = g8 | 65280
	L = bz + 1
aL:
	if a4&1 == 0 {
		goto aM
	}
	g9 = m.G1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9+313264+L))))
	*(*uint8)(unsafe.Add(a, uint32(aC+af))) = uint8(ha)
	cy = 1
	a6 = af + cy
	a7 = L + cy
aN:
	if 1389 <= uint32(a6) {
		goto aO
	}
	if a4&512 == 0 {
		cx = a6
		bz = a7
		goto aK
	}
	af = a6
	a4 = int32(uint32(a4) >> 1)
	L = a7
	goto aL
aO:
	if a7 != 940 {
		goto aP
	}
	bE = 0
	a8 = bE
	bF = bE
	bG = bE
aQ:
	he = m.G1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+312864+a8))))
	cC = hf & 63
	cD = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aC+bF, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	if a9 == cD {
		ba = a9
		goto w
	}
	if uint32(bG) < 11 {
		ba = a9
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = hg
w:
	if ba != 0 {
		goto aR
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	c = 1
	d = 0
	goto a
aM:
	cz = L + 2
	hb = m.G1
	cA = hb + 313264 + L
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bA = cB & 255
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aS
	}
	bB = cz
	a5 = aD
	bC = bA
y:
	bD = a5 + 3
	if bD == 0 {
		goto aT
	}
	base.MemoryCopy(m, aC+af, aC+(af-(bC+a5))+-3, bD)
aT:
	a6 = bD + af
	a7 = bB
	goto aN
aS:
	if !(base.I32_extend8_s(aD) < 0) {
		bB = cz
		a5 = aD & 31
		bC = aD<<2&384 + bA
		goto y
	}
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+313264+L+2))))
	bB = L + 3
	a5 = hd
	bC = aD<<7&16256 + bA
	goto y
z:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = gO
	d = gP
	goto a
aP:
	ld = m.G1
	le = m.G6
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	m.Env.PyErr_SetString(m, lf, ld+77622)
	a = m.M
	b8 = 1
	b9 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gM {
		c = b8
		d = b9
		goto a
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gN
	if gN != 0 {
		c = b8
		d = b9
		goto a
	}
	gO = b8
	gP = b9
	goto z
aU:
	hi = m.G1
	aE = aC + cG
	cI = m.Env.PyBytes_FromStringAndSize(m, aE, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[61]))) = cI
	if cI == 0 {
		goto h
	}
	hj = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, aE+8, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[62]))) = cJ
	if cJ == 0 {
		goto h
	}
	hk = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, aE+18, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[63]))) = cK
	if cK == 0 {
		goto h
	}
	hl = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, aE+28, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[64]))) = cL
	if cL == 0 {
		goto h
	}
	hm = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, aE+117, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[65]))) = cM
	if cM == 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cN {
		goto A
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	if cO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = 140
aV:
	cP = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn+940020+bH)))
	hp = m.Env.PyObject_Hash(m, ho)
	a = m.M
	if hp == -1 {
		goto aW
	}
	cQ = bH + 4
	if cQ == 556 {
		goto aX
	}
	bH = cQ
	goto aV
aR:
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(hh+940020+a8+140))) = ba
	cG = bF + cC
	cH = bG + 1
	if cH != 99 {
		a8 = a8 + 4
		bF = cG
		bG = cH
		goto aQ
	}
	goto aU
h:
	b6 = 1
	b7 = 0
	gK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gK {
		c = b6
		d = b7
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gL
	if gL == 0 {
		gO = b6
		gP = b7
		goto z
	}
	c = b6
	d = b7
	goto a
aX:
	cR = 1
	hq = m.G1
	cS = m.Env.PyLong_FromLong(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[66]))) = cS
	if cS == 0 {
		c = cR
		d = cP
		goto a
	}
	hr = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hr
	cT = 1
	aF = m.Env.PyTuple_Pack(m, cT, b)
	a = m.M
	if aF == 0 {
		goto aY
	}
	cU = m.G1
	cV = Fn4153(m, 0, cU+764928, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[67]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		bI = cV
		goto aZ
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cX
	if cX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a0:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[67])))
	bI = ht
aZ:
	if bI != 0 {
		cY = bI
		goto B
	}
aY:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto a1
	}
	c = 1
	d = cT
	goto a
aW:
	c = 1
	d = cP
	goto a
B:
	cZ = m.G1
	c0 = 0
	c1 = Fn4153(m, cY, cZ+765016, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[68]))) = c1
	if c1 == c0 {
		goto a2
	}
	c2 = m.G1
	c3 = 0
	c4 = Fn4153(m, c3, c2+765036, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[69]))) = c4
	if c4 != 0 {
		goto a3
	}
a2:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx != 0 {
		goto c
	}
a3:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto c
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto c
	}
	bJ = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[67])))
	c5 = 0
	c6 = Fn4153(m, hA, bJ+765616, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[70]))) = c6
	if c6 == c5 {
		goto m
	}
	c7 = m.G1
	bK = 0
	c8 = Fn4153(m, bK, c7+765636, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[71]))) = c8
	if c8 == bK {
		goto m
	}
	c9 = m.G1
	bL = 0
	da = Fn4153(m, bL, c9+765656, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[72]))) = da
	if da == bL {
		goto m
	}
	db = m.G1
	dc = 0
	dd = Fn4153(m, dc, db+765676, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[73]))) = dd
	if dd != 0 {
		goto a4
	}
m:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		goto c
	}
a4:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[74])))
	if hD == 0 {
		goto a5
	}
	bM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[75])))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[76])))
	hH = m.Env.PyObject_SetAttr(m, hE, hF, hG)
	a = m.M
	if hH < 0 {
		goto c
	}
a5:
	bN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bN == 0 {
		goto c
	}
	hI = m.G1
	hJ = m.Env.PyDict_GetItemString(m, bN, hI+4500)
	a = m.M
	if hJ != 0 {
		goto a6
	}
	de = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[54])))
	hL = m.Env.PyDict_SetItemString(m, bN, de+4500, hK)
	a = m.M
	if hL < 0 {
		goto c
	}
a6:
	E = m.G1
	bO = m.G9
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80]))) = E + 940544
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81]))) = E + 940476
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82]))) = E + 940444
	hM = Fn4154(m)
	a = m.M
	if hM < 0 {
		goto c
	}
	hN = Fn4155(m)
	a = m.M
	if hN < 0 {
		goto c
	}
	hO = Fn4156(m)
	a = m.M
	if hO < 0 {
		goto c
	}
	hP = Fn4157(m)
	a = m.M
	if hP < 0 {
		goto c
	}
	hQ = Fn4158(m)
	a = m.M
	if hQ < 0 {
		goto c
	}
	hR = Fn4159(m)
	a = m.M
	if hR < 0 {
		goto c
	}
	df = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	dg = 1
	hT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[84])))
	N = Fn4160(m, hT, b+48, dg)
	a = m.M
	if N != 0 {
		goto a7
	}
	c = 1
	d = dg
	goto a
a1:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[67])))
	cY = hw
	goto B
c:
	gJ = 1
	c = gJ
	d = gJ
	goto a
a7:
	dh = 1
	hU = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[83])))
	ag = Fn4161(m, N, di)
	a = m.M
	if ag == 0 {
		p = dh
		q = N
		goto d
	}
	dj = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[55])))
	hX = m.Env.PyDict_SetItem(m, hW, di, ag)
	a = m.M
	if hX < dj {
		k = dh
		l = N
		n = dj
		o = ag
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	do = m.G1
	lq = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lq
	dp = 2
	hY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[86])))
	A = Fn4160(m, hY, b+48, dp)
	a = m.M
	if A != 0 {
		goto a8
	}
	c = dp
	d = 1
	goto a
E:
	b5 = 1
	gH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gH {
		c = bq
		d = b5
		goto a
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gI
	if gI != 0 {
		c = bq
		d = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	c = bq
	d = b5
	goto a
j:
	if a2 != 0 {
		bq = a1
		br = a2
		goto E
	}
	c = a1
	d = 1
	goto a
F:
	gF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gF {
		a1 = bn
		a2 = bo
		goto j
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gG
	if gG != 0 {
		a1 = bn
		a2 = bo
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	a1 = bn
	a2 = bo
	goto j
k:
	if a0 == 0 {
		a1 = aY
		a2 = aZ
		goto j
	}
	bn = aY
	bo = aZ
	bp = a0
	goto F
f:
	gD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gD {
		aY = w
		aZ = x
		a0 = z
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gE
	if gE != 0 {
		aY = w
		aZ = x
		a0 = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aY = w
	aZ = x
	a0 = z
	goto k
l:
	if aW == 0 {
		aY = aU
		aZ = aV
		a0 = aX
		goto k
	}
	w = aU
	x = aV
	y = aW
	z = aX
	goto f
i:
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gB {
		aU = aa
		aV = ab
		aW = ad
		aX = ae
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gC
	if gC != 0 {
		aU = aa
		aV = ab
		aW = ad
		aX = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aU = aa
	aV = ab
	aW = ad
	aX = ae
	goto l
n:
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gz {
		goto G
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA
	if gA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	if bk == 0 {
		aU = bi
		aV = bj
		aW = bl
		aX = bm
		goto l
	}
	aa = bi
	ab = bj
	ac = bk
	ad = bl
	ae = bm
	goto i
b:
	gy = 0
	bi = f
	aT = g
	bj = h
	bk = gy
	bl = gy
	bm = i
	goto n
d:
	gx = 0
	f = p
	g = q
	h = gx
	i = gx
	goto b
e:
	gw = 0
	bi = k
	aT = l
	bj = n
	bk = o
	bl = gw
	bm = gw
	goto n
a8:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[87])))
	bb = 2
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[85])))
	ah = Fn4161(m, A, ds)
	a = m.M
	if ah == 0 {
		p = bb
		q = A
		goto d
	}
	dt = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[55])))
	h1 = m.Env.PyDict_SetItem(m, h0, ds, ah)
	a = m.M
	if h1 < dt {
		k = bb
		l = A
		n = dt
		o = ah
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	ai = Fn4161(m, A, dr)
	a = m.M
	if ai == 0 {
		p = bb
		q = A
		goto d
	}
	dw = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[55])))
	h4 = m.Env.PyDict_SetItem(m, h3, dr, ai)
	a = m.M
	if h4 < dw {
		k = bb
		l = A
		n = dw
		o = ai
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dy
	if dy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto J
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	dB = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	dC = 1
	h6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[86])))
	O = Fn4160(m, h6, b+48, dC)
	a = m.M
	if O == 0 {
		c = 3
		d = dC
		goto a
	}
	dD = 3
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[88])))
	aj = Fn4161(m, O, dE)
	a = m.M
	if aj == 0 {
		p = dD
		q = O
		goto d
	}
	dF = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[55])))
	ia = m.Env.PyDict_SetItem(m, h9, dE, aj)
	a = m.M
	if ia < dF {
		k = dD
		l = O
		n = dF
		o = aj
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dG {
		goto K
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dH
	if dH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	dI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	dK = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	dL = 1
	ic = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[90])))
	P = Fn4160(m, ic, b+48, dL)
	a = m.M
	if P == 0 {
		c = 4
		d = dL
		goto a
	}
	dM = 4
	id = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[89])))
	ak = Fn4161(m, P, dN)
	a = m.M
	if ak == 0 {
		p = dM
		q = P
		goto d
	}
	dO = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[55])))
	ih = m.Env.PyDict_SetItem(m, ig, dN, ak)
	a = m.M
	if ih < dO {
		k = dM
		l = P
		n = dO
		o = ak
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto M
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto N
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dS
	if dS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	dT = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ii
	aG = 1
	ij = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[92])))
	Q = Fn4160(m, ij, b+48, aG)
	a = m.M
	if Q == 0 {
		c = 5
		d = aG
		goto a
	}
	dU = 5
	ik = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[91])))
	al = Fn4161(m, Q, dV)
	a = m.M
	if al == 0 {
		p = dU
		q = Q
		goto d
	}
	dW = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[55])))
	in = m.Env.PyDict_SetItem(m, im, dV, al)
	a = m.M
	if in < dW {
		k = dU
		l = Q
		n = dW
		o = al
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	bc = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[93])))
	am = Fn4160(m, ip, bc, bc)
	a = m.M
	if am == 0 {
		c = 7
		d = aG
		goto a
	}
	d1 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[55])))
	ir = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[94])))
	is = m.Env.PyDict_SetItem(m, iq, ir, am)
	a = m.M
	if !(0 <= is) {
		f = 7
		g = am
		h = bc
		i = 0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	bP = m.G1
	lr = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lr
	it = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[94])))
	s = Fn4160(m, iu, b+48, 3)
	a = m.M
	if s == 0 {
		c = 8
		d = aG
		goto a
	}
	bQ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[96])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[97])))
	an = 8
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
	ao = Fn4161(m, s, d6)
	a = m.M
	if ao == 0 {
		b2 = an
		b3 = s
		b4 = bc
		goto o
	}
	d7 = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[55])))
	ix = m.Env.PyDict_SetItem(m, iw, d6, ao)
	a = m.M
	if ix < d7 {
		k = an
		l = s
		n = d7
		o = ao
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d8 {
		goto R
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d9
	if d9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	ap = Fn4161(m, s, d5)
	a = m.M
	if ap == 0 {
		p = an
		q = s
		goto d
	}
	ea = 0
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[55])))
	iA = m.Env.PyDict_SetItem(m, iz, d5, ap)
	a = m.M
	if iA < ea {
		k = an
		l = s
		n = ea
		o = ap
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	aq = Fn4161(m, s, d4)
	a = m.M
	if aq == 0 {
		p = an
		q = s
		goto d
	}
	ed = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[55])))
	iD = m.Env.PyDict_SetItem(m, iC, d4, aq)
	a = m.M
	if iD < ed {
		k = an
		l = s
		n = ed
		o = aq
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	bR = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[100])))
	B = Fn4160(m, iG, b+48, 2)
	a = m.M
	if B != 0 {
		goto a9
	}
	c = 9
	d = aG
	goto a
o:
	f = b2
	g = b3
	h = b4
	i = 0
	goto b
a9:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[99])))
	bd = 9
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[98])))
	ar = Fn4161(m, B, ek)
	a = m.M
	if ar == 0 {
		p = bd
		q = B
		goto d
	}
	el = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[55])))
	iJ = m.Env.PyDict_SetItem(m, iI, ek, ar)
	a = m.M
	if iJ < el {
		k = bd
		l = B
		n = el
		o = ar
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < em {
		goto V
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	if en != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	as = Fn4161(m, B, ej)
	a = m.M
	if as == 0 {
		p = bd
		q = B
		goto d
	}
	eo = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[55])))
	iM = m.Env.PyDict_SetItem(m, iL, ej, as)
	a = m.M
	if iM < eo {
		k = bd
		l = B
		n = eo
		o = as
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ep {
		goto W
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	et = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iN
	eu = 1
	iO = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[102])))
	R = Fn4160(m, iO, b+48, eu)
	a = m.M
	if R == 0 {
		c = 10
		d = eu
		goto a
	}
	ev = 10
	iP = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[101])))
	at = Fn4161(m, R, ew)
	a = m.M
	if at == 0 {
		p = ev
		q = R
		goto d
	}
	ex = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[55])))
	iS = m.Env.PyDict_SetItem(m, iR, ew, at)
	a = m.M
	if iS < ex {
		k = ev
		l = R
		n = ex
		o = at
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	eA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eA {
		goto Z
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eB
	if eB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	eC = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	eD = 1
	iU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[102])))
	S = Fn4160(m, iU, b+48, eD)
	a = m.M
	if S == 0 {
		c = 11
		d = eD
		goto a
	}
	eE = 11
	iV = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[103])))
	au = Fn4161(m, S, eF)
	a = m.M
	if au == 0 {
		p = eE
		q = S
		goto d
	}
	eG = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[55])))
	iY = m.Env.PyDict_SetItem(m, iX, eF, au)
	a = m.M
	if iY < eG {
		k = eE
		l = S
		n = eG
		o = au
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	eL = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	j = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[102])))
	T = Fn4160(m, i0, b+48, j)
	a = m.M
	if T == 0 {
		c = 12
		d = j
		goto a
	}
	eM = 12
	i1 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[104])))
	av = Fn4161(m, T, eN)
	a = m.M
	if av == 0 {
		p = eM
		q = T
		goto d
	}
	eO = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[55])))
	i4 = m.Env.PyDict_SetItem(m, i3, eN, av)
	a = m.M
	if i4 < eO {
		k = eM
		l = T
		n = eO
		o = av
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eP {
		goto ac
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eQ
	if eQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto ad
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	eT = 16
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[89])))
	aH = Fn4162(m, i6)
	a = m.M
	if aH == 0 {
		c = eT
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	aw = Fn4163(m, aH, b+52, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto ae
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	if aw == 0 {
		c = eT
		d = j
		goto a
	}
	bS = 0
	eW = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[55])))
	ja = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[105])))
	jb = m.Env.PyDict_SetItem(m, i9, ja, aw)
	a = m.M
	if !(bS <= jb) {
		f = 16
		g = aw
		h = bS
		i = 0
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		goto af
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eY
	if eY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	bT = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[106])))
	jd = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[107])))
	je = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[108])))
	U = Fn4164(m, jc, jd, je)
	a = m.M
	if U == 0 {
		c = 22
		d = j
		goto a
	}
	eZ = 22
	e0 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[106])))
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[58])))
	V = Fn4165(m, jf, jg, U)
	a = m.M
	if V == 0 {
		b2 = eZ
		b3 = U
		b4 = bS
		goto o
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e1 = 0
	e2 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[55])))
	jj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[106])))
	jk = m.Env.PyDict_SetItem(m, ji, jj, V)
	a = m.M
	if !(e1 <= jk) {
		e3 = 0
		bi = eZ
		aT = U
		bj = e1
		bk = e3
		bl = V
		bm = e3
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	e8 = 27
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[98])))
	aI = Fn4162(m, jm)
	a = m.M
	if aI == 0 {
		c = e8
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jo
	ax = Fn4163(m, aI, b+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e9 {
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fa
	if fa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ai:
	if ax == 0 {
		c = e8
		d = j
		goto a
	}
	fb = 0
	fc = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[55])))
	jq = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[110])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, ax)
	a = m.M
	if !(fb <= jr) {
		f = 27
		g = ax
		h = fb
		i = 0
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[88])))
	F = Fn4162(m, jt)
	a = m.M
	if F == 0 {
		c = 32
		d = j
		goto a
	}
	be = 32
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		ff = 0
		w = be
		x = ff
		y = F
		z = ff
		goto f
	}
	fg = 0
	fh = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[111])))
	jv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[112])))
	jw = m.Env.PyDict_SetItem(m, v, ju, jv)
	a = m.M
	if jw < fg {
		w = be
		x = fg
		y = F
		z = v
		goto f
	}
	bU = 0
	fi = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[113])))
	jy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[114])))
	jz = m.Env.PyDict_SetItem(m, v, jx, jy)
	a = m.M
	if jz < bU {
		w = be
		x = bU
		y = F
		z = v
		goto f
	}
	aJ = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[115])))
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[55])))
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[116])))
	W = Fn4166(m, aJ+764848, 8, jA, jB, jC, jD)
	a = m.M
	if W == 0 {
		w = be
		x = bU
		y = F
		z = v
		goto f
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	if aK == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	ay = Fn4163(m, F, b+52, -2147483647)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fj {
		goto ak
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fk
	if fk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fl {
		goto al
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fm
	if fm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	if ay == 0 {
		c = 32
		d = j
		goto a
	}
	fn = 0
	fo = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[55])))
	jG = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[115])))
	jH = m.Env.PyDict_SetItem(m, jF, jG, ay)
	a = m.M
	if !(fn <= jH) {
		f = 32
		g = ay
		h = fn
		i = 0
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto am
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[88])))
	C = Fn4162(m, jJ)
	a = m.M
	if C == 0 {
		c = 64
		d = j
		goto a
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bq = 64
		br = C
		goto E
	}
	fr = 0
	bf = 64
	fs = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[111])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[117])))
	jM = m.Env.PyDict_SetItem(m, t, jK, jL)
	a = m.M
	if !(fr <= jM) {
		aa = bf
		ab = C
		ac = t
		ad = fr
		ae = 0
		goto i
	}
	ft = 0
	fu = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[118])))
	jO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[95])))
	jP = m.Env.PyDict_SetItem(m, t, jN, jO)
	a = m.M
	if !(ft <= jP) {
		aa = bf
		ab = C
		ac = t
		ad = ft
		ae = 0
		goto i
	}
	bV = 0
	fv = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[113])))
	jR = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[114])))
	jS = m.Env.PyDict_SetItem(m, t, jQ, jR)
	a = m.M
	if !(bV <= jS) {
		aa = bf
		ab = C
		ac = t
		ad = bV
		ae = 0
		goto i
	}
	aL = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[119])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[107])))
	jV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[55])))
	jW = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[120])))
	X = Fn4166(m, aL+764864, 8, jT, jU, jV, jW)
	a = m.M
	if X == 0 {
		aa = bf
		ab = C
		ac = t
		ad = bV
		ae = 0
		goto i
	}
	jX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = t
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM + 1
	if aM == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	az = Fn4163(m, C, b+52, -2147483647)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto an
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if az == 0 {
		c = 64
		d = j
		goto a
	}
	fA = 0
	fB = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[55])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[119])))
	j0 = m.Env.PyDict_SetItem(m, jY, jZ, az)
	a = m.M
	if !(fA <= j0) {
		f = 64
		g = az
		h = fA
		i = 0
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	fE = 0
	fF = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[121])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[107])))
	e = Fn4164(m, j1, j2, fE)
	a = m.M
	if e == 0 {
		c = 83
		d = j
		goto a
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		gv = fE
		goto aq
	}
	fG = 0
	fH = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[122])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[123])))
	j5 = m.Env.PyDict_SetItem(m, K, j3, j4)
	a = m.M
	if j5 < fG {
		gu = fG
		goto ar
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = m.G9
	j8 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[124])))
	if j6 != j7 {
		goto ba
	}
	j9 = m.Env.PyDict_SetItem(m, e, fI, K)
	a = m.M
	fJ = j9
bb:
	fK = 0
	if fJ < fK {
		gu = fK
		goto ar
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto as
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kc = m.G9
	kd = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[122])))
	if kb != kc {
		goto bc
	}
	ke = m.G5
	kf = m.Env.PyDict_SetItem(m, e, fN, ke)
	a = m.M
	fO = kf
bd:
	bW = 0
	if bW <= fO {
		goto be
	}
	f = 84
	g = e
	h = bW
	i = 0
	goto b
aq:
	f = 83
	g = e
	h = gv
	i = 0
	goto b
ar:
	f = 83
	g = e
	h = K
	i = gu
	goto b
ba:
	ka = m.Env.PyObject_SetItem(m, e, fI, K)
	a = m.M
	fJ = ka
	goto bb
bc:
	kg = m.G5
	kh = m.Env.PyObject_SetItem(m, e, fN, kg)
	a = m.M
	fO = kh
	goto bd
be:
	bX = 86
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b2 = bX
		b3 = e
		b4 = bW
		goto o
	}
	fP = 0
	fQ = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[125])))
	kj = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[126])))
	kk = m.Env.PyDict_SetItem(m, G, ki, kj)
	a = m.M
	if kk < fP {
		b1 = fP
		goto r
	}
	fR = 0
	fS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[113])))
	km = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[127])))
	kn = m.Env.PyDict_SetItem(m, G, kl, km)
	a = m.M
	if kn < fR {
		b1 = fR
		goto r
	}
	bY = 0
	aN = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[128])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[107])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[55])))
	kr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[129])))
	H = Fn4166(m, aN+764880, bY, ko, kp, kq, kr)
	a = m.M
	if H == bY {
		b1 = bY
		goto r
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
	if aO == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ku = m.G9
	kv = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[130])))
	if kt != ku {
		goto bf
	}
	kw = m.Env.PyDict_SetItem(m, e, fT, H)
	a = m.M
	fU = kw
bg:
	fV = 0
	if fV <= fU {
		goto bh
	}
	f = bX
	g = e
	h = fV
	i = H
	goto b
r:
	f = bX
	g = e
	h = G
	i = b1
	goto b
bf:
	kx = m.Env.PyObject_SetItem(m, e, fT, H)
	a = m.M
	fU = kx
	goto bg
bh:
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fW {
		goto at
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	bg = 90
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		p = bg
		q = e
		goto d
	}
	fY = 0
	fZ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[113])))
	kz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[96])))
	kA = m.Env.PyDict_SetItem(m, I, ky, kz)
	a = m.M
	if kA < fY {
		f = bg
		g = e
		h = fY
		i = I
		goto b
	}
	bZ = 0
	aP = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[131])))
	kC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
	kD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[55])))
	kE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
	J = Fn4166(m, aP+764896, bZ, kB, kC, kD, kE)
	a = m.M
	if J == bZ {
		f = bg
		g = e
		h = bZ
		i = I
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = I
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
	if aQ == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kH = m.G9
	kI = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[133])))
	if kG != kH {
		goto bi
	}
	kJ = m.Env.PyDict_SetItem(m, e, f0, J)
	a = m.M
	f1 = kJ
bj:
	f2 = 0
	if f2 <= f1 {
		goto bk
	}
	f = bg
	g = e
	h = J
	i = f2
	goto b
bi:
	kK = m.Env.PyObject_SetItem(m, e, f0, J)
	a = m.M
	f1 = kK
	goto bj
bk:
	f3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	f5 = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[121])))
	kM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[58])))
	Y = Fn4165(m, kL, kM, e)
	a = m.M
	if Y == 0 {
		gv = 0
		goto aq
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	f6 = 0
	f7 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[55])))
	kP = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[121])))
	kQ = m.Env.PyDict_SetItem(m, kO, kP, Y)
	a = m.M
	if !(f6 <= kQ) {
		f = 83
		g = e
		h = Y
		i = f6
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[88])))
	D = Fn4162(m, kS)
	a = m.M
	if D == 0 {
		c = 102
		d = j
		goto a
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		bn = 102
		bo = 0
		bp = D
		goto F
	}
	gc = 0
	bh = 102
	gd = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[111])))
	kU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[117])))
	kV = m.Env.PyDict_SetItem(m, u, kT, kU)
	a = m.M
	if kV < gc {
		w = bh
		x = gc
		y = u
		z = D
		goto f
	}
	ge = 0
	gf = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[134])))
	kX = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[121])))
	kY = m.Env.PyDict_SetItem(m, u, kW, kX)
	a = m.M
	if kY < ge {
		w = bh
		x = ge
		y = u
		z = D
		goto f
	}
	b0 = 0
	gg = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[113])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[114])))
	k1 = m.Env.PyDict_SetItem(m, u, kZ, k0)
	a = m.M
	if k1 < b0 {
		w = bh
		x = b0
		y = u
		z = D
		goto f
	}
	aR = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[135])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[107])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[55])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[136])))
	Z = Fn4166(m, aR+764912, 8, k2, k3, k4, k5)
	a = m.M
	if Z == 0 {
		w = bh
		x = b0
		y = u
		z = D
		goto f
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
	if aS == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aA = Fn4163(m, D, b+52, -2147483647)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	gj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gj {
		goto ay
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gk
	if gk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	if aA == 0 {
		c = 102
		d = j
		goto a
	}
	gl = 0
	gm = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[55])))
	k8 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[135])))
	k9 = m.Env.PyDict_SetItem(m, k7, k8, aA)
	a = m.M
	if !(gl <= k9) {
		f = 102
		g = aA
		h = gl
		i = 0
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		goto c
	}
	gq = 0
	gr = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[55])))
	lb = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[137])))
	lc = m.Env.PyDict_SetItem(m, la, lb, aB)
	a = m.M
	if !(gq <= lc) {
		f = 1
		g = aB
		h = gq
		i = 0
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gs {
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gt
	if gt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto g
aE:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk != 0 {
		goto g
	}
	ll = m.G1
	lm = m.G3
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+4495)
	a = m.M
	goto g
aG:
	gU = 0
	goto aH
}
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4740(m, l0, l1, 0)
	return a
}
func Fn8404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kT = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 106951
	hQ = m.G16
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, bk+106331, b+32)
	a = m.M
d:
	hF = m.G1
	Fn8159(m, hF+22119, 350, hF+1010)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[139])))
	if c0 == hU {
		goto bc
	}
	hW = m.G10
	if c0 != hW {
		goto bd
	}
bc:
	hX = Fn8357(m, O, c1)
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
	h2 = m.Env.PyErr_Format(m, h1, c5+106591, b)
	a = m.M
	be = c4
i:
	ao = 0
	bS = ao
	bT = ao
	bU = ao
	bV = ao
	bW = ao
	bX = 351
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
	Fn8159(m, ho+22119, b6, ho+1010)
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
	cW = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[140])))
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
	hJ = Fn8325(m, l3, l1+l2<<2, b+112, b+84, l2, cd, hI+22144)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 106951
	hK = m.G16
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bh+106331, b+64)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[141])))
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
	ib = Fn8385(m, ad, ia, b+108, b+96, b+92, dh)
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
		aI = 351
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
	g5 = 352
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
	K = 353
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
	K = 354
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
	K = 359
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
	gn = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[139])))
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
	cQ = 361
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
	kF = m.Env.PyErr_Format(m, kE, gq+106591, b+16)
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
	dr = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[142])))
	if dq == ic {
		goto bu
	}
	ie = m.G10
	if dq != ie {
		goto bv
	}
bu:
	ig = Fn8357(m, x, dr)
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
	em = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[143])))
	if el == iU {
		goto bE
	}
	iW = m.G10
	if el != iW {
		goto bF
	}
bE:
	iX = Fn8357(m, q, em)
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
	eo = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[144])))
	if en == iZ {
		goto bH
	}
	i1 = m.G10
	if en != i1 {
		goto bI
	}
bH:
	i2 = Fn8357(m, q, eo)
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
	eq = Fn8152(m, i4, ck, -2147483647, ep)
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
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[145])))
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
	cv = 355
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
	jb = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[146])))
	cw = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[147])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[148])))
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
	is = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[146])))
	cs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[149])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[150])))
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
	av = 360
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
	ir = Fn8193(m, dC, iq)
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
	eg = 360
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
	dI = Fn8162(m, cs)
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
	iB = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[152])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[153])))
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
	iK = Fn8405(m, y, P)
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
	iL = Fn8406(m, y, P)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[139])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[146])))
	cA = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[149])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[154])))
	jP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if fm == 0 {
		goto cc
	}
	jQ = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, ah, fl)
	a = m.M
	ai = jQ
cd:
	fn = 356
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
	eK = Fn8162(m, cw)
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
	jm = Fn8152(m, a1, eV, eU, eW)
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
	z = Fn8391(m, e, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z == a2 {
		bd = a2
		goto f
	}
	jt = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[155])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[156])))
	if fV == j8 {
		goto cx
	}
	ka = m.G10
	if fV != ka {
		goto cy
	}
cx:
	kb = Fn8357(m, q, fW)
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[157])))
	jU = m.Env.PyDict_SetItem(m, aZ, jT, e)
	a = m.M
	if bw <= jU {
		goto cB
	}
	ba = 0
	bb = 357
	bc = bw
	goto g
aP:
	ba = fw
	bb = 356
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
	cB = Fn8162(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cB != 0 {
		ah = cB
		goto cb
	}
	fo = 356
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
	fx = 358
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
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(jV+456288+by<<1))))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[158])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[156])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[146])))
	cL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[149])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[159])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[160])))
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
	m.Env.PyErr_SetString(m, kv, kt+53150)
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
	cM = Fn8162(m, cL)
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
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[161])))
	Y = Fn8386(m, X, kH, b+108, b+100)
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
	kK = Fn8385(m, Y, kI, b+104, bI, b+88, kJ)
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
		aI = 361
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
	gw = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[139])))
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
	aI = 362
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
	Z = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[162])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[163])))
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
func Fn9818(m *base.Module, l0 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[165]))) = H
	Q = 0
	if H != 0 {
		goto A
	}
	j = Q
	k = 1
b:
	oA = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[164])))
	if eY == 0 {
		goto B
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[165])))
	if j^1|base.B2i32(oC == 0) != 0 {
		P = eY
		goto C
	}
	ai = m.G1
	Fn9829(m, ai+52982, k, ai+3278)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[164])))
	if eZ == 0 {
		goto e
	}
	P = eZ
C:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[164]))) = 0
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
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[164])))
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
	m.Env.PyErr_SetString(m, e7, e5+104019)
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
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[166]))) = ap
	if ap == 0 {
		j = Q
		k = 1
		goto b
	}
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[167]))) = ar
	if ar == 0 {
		j = Q
		k = 1
		goto b
	}
	as = 0
	R = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	fa = m.Env.PyObject_SetAttrString(m, e8, R+88099, e9)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = T + 52987
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = T + 57703
	au = i + 48
	fc = m.Env.PyOS_snprintf(m, au, int32(200), T+79118, i+at)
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
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[168]))) = ax
	if ax == 0 {
		j = aw
		k = 1
		goto b
	}
	ay = 0
	az = m.G1
	aA = m.Env.PyBytes_FromStringAndSize(m, az+106951, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[169]))) = aA
	if aA == 0 {
		j = ay
		k = 1
		goto b
	}
	V = 0
	aB = m.G1
	aC = m.Env.PyUnicode_FromStringAndSize(m, aB+106951, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[170]))) = aC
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
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aD+521152+I))))
	aE = ff & 63
	aF = 0
	J = m.Env.PyUnicode_DecodeUTF8(m, aD+521520+X, aE, aF)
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
	*(*int32)(unsafe.Add(a, uint32(fh+990372+I+128))) = K
	aG = X + aE
	aH = Y + 1
	if aH != 90 {
		I = I + 4
		X = aG
		Y = aH
		goto H
	}
	aI = m.G1
	Z = aI + 521520 + aG
	aJ = m.Env.PyBytes_FromStringAndSize(m, Z, int32(231))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[171]))) = aJ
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
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[172]))) = aK
	if aK == 0 {
		j = z
		k = L
		goto b
	}
	fj = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, Z+263, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[173]))) = aL
	if aL == 0 {
		j = z
		k = L
		goto b
	}
	aa = 128
I:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+990372+aa)))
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
	ab = fn + 522372
J:
	if 29 < uint32(A) {
		goto K
	}
	fo = m.G1
	fp = int32(*(*int8)(unsafe.Add(a, uint32(fo+522400+A))))
	ac = fp
i:
	ft = m.G1
	aN = m.Env.PyLong_FromLong(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft+990372+N+1020))) = aN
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
	aR = Fn9819(m, 0, aQ+863984, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[174]))) = aR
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
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[174])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr+522496+N+272)))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[175])))
	if fB == 0 {
		goto O
	}
	ad = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[176])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[177])))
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
	fH = m.Env.PyDict_GetItemString(m, ae, fG+52987)
	a = m.M
	if fH != 0 {
		goto P
	}
	aV = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[164])))
	fJ = m.Env.PyDict_SetItemString(m, ae, aV+52987, fI)
	a = m.M
	if fJ < 0 {
		goto d
	}
P:
	n = m.G1
	af = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181]))) = n + 990812
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182]))) = n + 990776
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = n + 990768
	fK = Fn9820(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	fL = Fn9821(m)
	a = m.M
	if fL < 0 {
		goto d
	}
	fM = Fn9822(m)
	a = m.M
	if fM < 0 {
		goto d
	}
	C = 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[184])))
	aW = 0
	t = Fn9823(m, fO, aW, aW)
	a = m.M
	if t == 0 {
		j = C
		k = 5
		goto b
	}
	ag = 0
	aX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[165])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[185])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[187])))
	q = Fn9823(m, fT, i+48, 1)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[186])))
	u = Fn9824(m, q, fV)
	a = m.M
	if u == 0 {
		e = q
		c = a1
		d = ag
		goto a
	}
	a2 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[165])))
	fX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[188])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = f0
	v = Fn9825(m, i+48, 2)
	a = m.M
	if v == 0 {
		l = 9
		goto c
	}
	a8 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[165])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[191])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189])))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[192])))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[165])))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[193])))
	p = Fn9826(m, D+863936, f4, f5, f6, f7)
	a = m.M
	if p == 0 {
		l = 12
		goto c
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	f9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = ah
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
S:
	bd = 0
	be = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[165])))
	gb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[189])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[195])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[196])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[197])))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[198])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[199])))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[200])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[201])))
	gn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[202])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[203])))
	gr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[204])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[205])))
	gu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[206])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[207])))
	gx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[208])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[209])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[210])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[211])))
	gD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[212])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[213])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[214])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[215])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[216])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[217])))
	gM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[218])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[219])))
	gP = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[220])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[221])))
	gS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[222])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[223])))
	gV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[224])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[225])))
	gY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[226])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[227])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[228])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[229])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[230])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[231])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[232])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[233])))
	ha = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[234])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[235])))
	hd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[236])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[237])))
	hg = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[238])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[239])))
	hj = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[240])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[241])))
	hm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[242])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[243])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[244])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[245])))
	hs = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[246])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[247])))
	hv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[248])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[249])))
	hy = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[250])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[251])))
	hB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[252])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[253])))
	hE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[254])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[255])))
	hH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[256])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[257])))
	hK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[258])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[259])))
	hN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[260])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[261])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[262])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[165])))
	hT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[263])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[264])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[265])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[266])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[267])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[268])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[269])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[270])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[271])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[272])))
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[273])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[274])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[275])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[276])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[277])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[278])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[279])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[280])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[281])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[282])))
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[283])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[284])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[285])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[286])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[287])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[288])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[289])))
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[290])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[199])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[201])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[203])))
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
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[205])))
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[207])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[209])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[211])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[213])))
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[215])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[217])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[219])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[221])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[223])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[225])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[227])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[229])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[231])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[233])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[235])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[237])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[239])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[241])))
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
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[243])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[245])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[247])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[249])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[251])))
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
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[253])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[255])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[257])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[259])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[261])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[291])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[292])))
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[293])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[294])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[295])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[296])))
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[297])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[298])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[299])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[300])))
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
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[301])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[302])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[303])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[304])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[305])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[306])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[307])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[308])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[309])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[310])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[311])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[312])))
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
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[313])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[314])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[315])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[316])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[317])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[318])))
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[319])))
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[320])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[321])))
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[322])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[323])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[324])))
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
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[325])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[326])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[327])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[328])))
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
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[329])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[330])))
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[331])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[332])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[333])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[334])))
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
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[335])))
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
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[336])))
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
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[337])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[338])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[339])))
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
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[340])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[341])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[342])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[343])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[344])))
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
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[345])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[346])))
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[347])))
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
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[348])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[349])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[350])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[351])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[352])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[353])))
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
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[354])))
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
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[355])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[356])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[357])))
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
	n3 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[165])))
	n4 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[358])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[359])))
	n7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	n8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	n9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[360])))
	r = Fn9826(m, E+863952, n6, n7, n8, n9)
	a = m.M
	if r == 0 {
		l = 91
		goto c
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ex = 0
	ey = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[165])))
	oc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[359])))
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
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[185])))
	o = Fn9827(m, of)
	a = m.M
	if o == 0 {
		l = F
		goto c
	}
	og = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[361])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ol
	x = Fn9828(m, w, i+52, -2147483647)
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
	om = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[165])))
	on = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[363])))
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
	op = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[190])))
	oq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[192])))
	or = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[165])))
	os = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[364])))
	s = Fn9826(m, G+863968, op, oq, or, os)
	a = m.M
	if s == 0 {
		l = 122
		goto c
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	eK = 0
	eL = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[165])))
	ov = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[190])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[165])))
	oy = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[365])))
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
	m.Env.PyErr_SetString(m, oH, oF+52982)
	a = m.M
	goto e
D:
	e2 = 0
	goto E
}
