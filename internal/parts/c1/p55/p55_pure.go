//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p54"
	"unsafe"
)

func Fn750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2 + 16373
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 99017
	ig = m.G26
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, a2+98397, b+112)
	a = m.M
c:
	c4 = m.G1
	Fn1009(m, c4+16346, 2005, c4+2354)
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
	Fn1009(m, hX+16346, cR, hX+2354)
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
	g = Fn1001(m, aw, du, dv)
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
	iy = m.G16
	if dA == iy {
		goto bu
	}
	iz = m.G22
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
	kn = m.G22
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
	j = Fn1001(m, au, c9, da)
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
	ij = m.G8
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
	h9 = Fn1155(m, l3, l1+l2<<2, b+200, bS, b+172, l2, bQ, h8+16373, bS)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ + 16373
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ + 99017
	ia = m.G26
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, aZ+98397, b+144)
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
	bU = Fn1012(m, bT)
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
	it = m.G8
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
	b1 = Fn1012(m, b0)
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
	iJ = Fn1263(m)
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
	dS = 26280
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR + dS
	iK = m.G39
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_Format(m, iL, dR+49410, b+96)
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
	iC = m.G39
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+98481, b+64)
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
	dI = 26280
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH + dI
	iF = m.G39
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dH+49410, b+80)
	a = m.M
	l = b2
	goto a
cc:
	dI = 99017
	goto cd
b6:
	iN = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iO = Fn1266(m, iN, 2)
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
	dS = 99017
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
	iR = m.G8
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
	b7 = Fn1012(m, b6)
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
	i3 = m.G30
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
	i9 = m.G30
	if ah == i9 {
		aG = be
		goto h
	}
	goto g
b0:
	eS = m.G1
	Fn1009(m, eS+16346, 2024, eS+2354)
	a = m.M
	Fn1169(m, C, b+192, b+188, b+196)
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
	h = Fn1001(m, aI, e5, e4)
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
	jn = m.G16
	if fa == jn {
		goto cC
	}
	jo = m.G22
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
	ji = m.G8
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
	co = Fn1012(m, cm)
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
	jy = Fn1263(m)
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
	fv = 26280
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu + fv
	jz = m.G39
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_Format(m, jA, fu+49410, b+48)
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
	jr = m.G39
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+98481, b+16)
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
	fi = 26280
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fh + fi
	ju = m.G39
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fh+49410, b+32)
	a = m.M
	cr = cq
	goto W
cX:
	fi = 99017
	goto cY
cR:
	jC = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jD = Fn1266(m, jC, 2)
	a = m.M
	if 0 <= jD {
		goto cZ
	}
	r = J
	s = q
	goto b
cS:
	fv = 99017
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
	jG = m.G8
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, ga, jH)
	a = m.M
	if jI == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	gb = Fn1012(m, cx)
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
	jS = m.G30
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
	jY = m.G30
	if am == jY {
		aP = bt
		goto k
	}
	goto j
c5:
	bw = m.G1
	Fn1009(m, bw+16346, 2027, bw+2354)
	a = m.M
	Fn1169(m, R, b+176, b+184, b+180)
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
	j4 = m.G8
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
	gG = Fn1012(m, cJ)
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
	ke = m.G15
	if gP == ke {
		goto do
	}
	kf = m.G5
	if L != kf {
		gQ = m.G1
		kg = *(*int32)(unsafe.Add(a, uint32(gP)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gQ + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kg
		kh = m.G26
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, gQ+26051, b)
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
	aS = Fn1001(m, aR, gW, gV)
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
	Fn1044(m, aS, g3, g3)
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
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 68168
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 26280
	gR = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aZ
	}
	cm = av + 7019
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	if l2 < 3 {
		goto a1
	}
	cn = 4
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	gS = m.G26
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, av+98397, b)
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
	Fn1421(m, gx+68137, 426, gx+2539)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 68168
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg + 26280
	kL = m.G26
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, bg+98397, b+32)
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
	Fn1421(m, gd+68137, n, gd+2539)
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
	gJ = Fn1462(m, l3, l1+l2<<2, b+64, b+96, l2, bm, gI+68168)
	a = m.M
	if gJ < 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd != 0 {
		au = cd
		goto a8
	}
	gK = m.G33
	ce = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ce {
		goto a9
	}
	gL = m.G33
	*(*int32)(unsafe.Add(a, uint32(gL))) = ce + 1
a9:
	cf = m.G33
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
	gP = m.G33
	ck = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < ck {
		goto bi
	}
	gQ = m.G33
	*(*int32)(unsafe.Add(a, uint32(gQ))) = ck + 1
bi:
	cl = m.G33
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
	cm = av + 7679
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
	g8 = m.G12
	if aw != g8 {
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g9 = m.G12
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
		g6 = Fn1503(m, x, N)
		a = m.M
		e = g6
		goto U
	}
bp:
	g7 = Fn1504(m, x, N)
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
	hJ = m.G33
	if Q == hJ {
		goto Z
	}
	hK = m.G34
	if Q == hK {
		goto Z
	}
	hL = m.G5
	if Q != hL {
		goto br
	}
Z:
	hM = m.G33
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
	hh = m.G11
	if aw != hh {
		goto bt
	}
	if e == f {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hi = m.G11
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
	ha = m.G11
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
	hc = m.G33
	if O == hc {
		goto aa
	}
	hd = m.G34
	if O == hd {
		goto aa
	}
	he = m.G5
	if O != he {
		goto bB
	}
aa:
	hf = m.G33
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
	hs = m.G15
	if aw != hs {
		goto bD
	}
	if e == f {
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = m.G15
	if ht != hu {
		goto i
	}
	hv = m.Env.PyUnicode_Equal(m, e, f)
	a = m.M
	g = base.B2i32(hv == 0)
	goto a
bu:
	hl = m.G12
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
	hn = m.G33
	if P == hn {
		goto ab
	}
	ho = m.G34
	if P == ho {
		goto ab
	}
	hp = m.G5
	if P != hp {
		goto bI
	}
ab:
	hq = m.G33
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
	hw = m.G17
	if aw != hw {
		goto bK
	}
	if e == f {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hx = m.G17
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
	hE = m.G25
	if aw != hE {
		goto i
	}
	if e == f {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G25
	if cW != hF {
		goto bM
	}
	hG = Fn1526(m, e, f)
	a = m.M
	g = hG
	goto a
bL:
	hC = m.G25
	if cS != hC {
		goto i
	}
	hD = Fn1525(m, e, f)
	a = m.M
	g = hD
	goto a
bM:
	hH = m.G17
	if cW != hH {
		goto i
	}
	hI = Fn1527(m, e, f)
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
	h1 = m.G11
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
	h8 = m.G12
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
	h4 = m.G11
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
	ii = m.G34
	ij = m.G33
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
	dt = Fn1491(m, F, ao)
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
		iC = Fn1503(m, y, R)
		a = m.M
		z = iC
		goto an
	}
cr:
	iD = Fn1504(m, y, R)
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
		iO = Fn1503(m, A, S)
		a = m.M
		ac = iO
		goto as
	}
cw:
	iP = Fn1504(m, A, S)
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
	iU = m.G11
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
	i1 = m.G12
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
	iX = m.G11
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
	jj = m.G15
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
		je = Fn1503(m, B, T)
		a = m.M
		i = je
		goto aD
	}
c4:
	jf = Fn1504(m, B, T)
	a = m.M
	i = jf
	goto aD
cY:
	eq = 0
	jt = m.Env.PyObject_RichCompare(m, i, ek, int32(2))
	a = m.M
	er = Fn1480(m, jt)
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
		jJ = Fn1503(m, C, V)
		a = m.M
		j = jJ
		goto aJ
	}
dg:
	jK = Fn1504(m, C, V)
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
	jO = m.G15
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
	eX = Fn1480(m, jY)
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
		j9 = Fn1503(m, D, W)
		a = m.M
		E = j9
		goto aO
	}
dE:
	ka = Fn1504(m, D, W)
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
	kj = m.G8
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, fv, kk)
	a = m.M
	if kl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	fw = Fn1427(m, bU)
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
	fH = Fn1428(m, aE, fG, fF)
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
	kw = m.G11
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
	kD = m.G12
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
	kz = m.G11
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
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, fn, b, G, aR, aS, bK, aT, bL, aU, bM, aV, bN, aW, bO, aX int32
	var bP, aY, bQ, aZ, bR, a0, bS, a1, fo, fp, bT, fq, af, bU, ag, bV int32
	var fr, bW, fs, bX, ah, bY, ft, bZ, fu, b0, ai, b1, fv, b2, fw, b3 int32
	var aj, b4, fx, b5, fy, b6, ak, b7, fz, b8, fA, b9, al, ca, fB, cb int32
	var fC, cc, am, fD, a2, fE, a3, cd, a4, ce, a5, cf, a6, cg, a7, ch int32
	var a8, ci, a9, cj, ba, ck, bb, cl, cm, fF, an, cn, bc, co, fG, cp int32
	var fH, cq, bd, cr, fI, cs, fJ, ct, be, cu, fK, cv, fL, cw, bf, cx int32
	var fM, cy, fN, cz, bg, cA, fO, cB, fP, cC, bh, cD, fQ, cE, fR, cF int32
	var H, fS, cG, cH, fT, fU, fV, c, f, I, J, K, L, N, bi, i int32
	var cI, fW, O, fX, fY, bj, fZ, f0, f1, f2, cJ, k, f3, f4, f5, f6 int32
	var f7, bk, cK, cL, cM, cN, f8, f9, cO, ga, gb, P, cP, cQ, cR, gc int32
	var Q, gd, ge, bl, gf, gg, gh, gi, cS, l, gj, gk, gl, gm, gn, bm int32
	var cT, cU, cV, cW, v, cX, gp, R, gq, gr, bn, gs, gt, gu, gv, gw int32
	var S, gx, gy, bo, gz, gA, gB, gC, cY, n, gD, gE, gF, gG, gH, bp int32
	var cZ, c0, c1, c2, bq, c3, gI, T, gJ, gK, br, gL, gM, gN, gO, o int32
	var gP, gQ, gR, gS, gT, bs, c4, c5, U, c6, c7, gU, w, c8, gV, gW int32
	var j, c9, da, db, dc, gX, gY, gZ, g0, V, dd, de, df, dg, dh, di int32
	var dj, dk, g1, bt, dl, g2, g3, ao, dm, dn, g4, g5, bu, do, g6, g7 int32
	var ap, g8, dp, g9, dq, dr, ha, hb, hc, hd, ds, dt, du, p, he, hf int32
	var hg, hh, hi, bv, dv, dw, dx, hj, W, hk, hl, bw, hm, hn, ho, hp int32
	var q, hq, hr, hs, ht, hu, bx, dy, dz, dA, hv, X, hw, hx, by, hy int32
	var hz, hA, hB, r, hC, hD, hE, hF, hG, bz, dB, dC, Y, dD, dE, hH int32
	var x, dF, hI, hJ, u, dG, dH, dI, hK, hL, hM, hN, Z, dJ, dK, dL int32
	var dM, dN, dO, h, dP, dQ, dR, hO, hP, hQ, hR, dS, dT, hS, hT, bA int32
	var dU, hU, hV, dV, hW, hX, dW, dX, bB, aq, dY, bC, g, dZ, hY, bD int32
	var hZ, aa, d0, d1, h0, h1, h2, d2, s, h3, h4, bE, bF, d3, d4, d5 int32
	var d6, ab, y, d7, d8, h5, h6, ar, d9, ea, eb, ec, ed, ee, ef, z int32
	var eg, h7, h8, h9, as, eh, ei, ej, ek, el, em, ia, ib, ic, en, id int32
	var bG, ie, ac, eo, ep, ig, ih, ii, eq, t, ij, ik, bH, bI, er, es int32
	var et, eu, ad, ev, A, ew, at, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var au, av, aw, eG, eH, B, C, D, d, e, eI, E, F, eJ, eK, ax int32
	var eL, eM, ay, eN, eO, az, eP, eQ, aA, eR, eS, aB, eT, eU, aC, eV int32
	var eW, aD, eX, eY, aE, eZ, e0, aF, e1, e2, e3, aG, il, im, in, aH int32
	var e4, e5, aI, e6, e7, aJ, e8, e9, aK, fa, fb, aL, fc, fd, aM, fe int32
	var ff, aN, fg, fh, aO, fi, fj, aP, fk, fl, fm, ae int32
	var aQ, io, ip, iq, ir, is int64
	_, _, _, _, _ = fS, fV, hd, hR, in
	bJ = 0
	fn = m.G0
	b = fn - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bJ
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	G = m.G1
	io = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	if l3 == bJ {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto r
	}
	if aR == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	case 9:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 9174
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 26280
	fS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aX
	}
	cG = H + 7019
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	if l2 < 2 {
		goto aZ
	}
	cH = 9
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	fT = m.G26
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, H+98397, b)
	a = m.M
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aK == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fc {
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fd
	if fd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aM == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fe {
		goto w
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ff
	if ff != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aN == 0 {
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aO == 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fi {
		goto y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fj
	if fj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aP == 0 {
		goto z
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		goto z
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	fm = m.G1
	Fn1886(m, fm+9153, 187, fm+2462)
	a = m.M
	ae = 0
h:
	m.G0 = b + 192
	return ae
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aH == 0 {
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG + 9174
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG + 26280
	il = m.G26
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, aG+98397, b+64)
	a = m.M
	goto r
f:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	i = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a1:
	fW = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[29])))
	fX = m.G5
	if O != fX {
		goto a2
	}
	fY = m.G5
	if f != fY {
		goto i
	}
A:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f9
	cO = 191
	ga = m.G39
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	P = Fn1885(m, gb, b+100, -2147483647)
	a = m.M
	if P == cN {
		d = c
		e = cO
		goto a
	}
	Fn1942(m, P, 0)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cP {
		d = c
		e = cO
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	cR = 191
	if cQ == 0 {
		B = c
		C = P
		D = cR
		goto e
	}
	d = c
	e = cR
a:
	eI = m.G1
	Fn1886(m, eI+9153, e, eI+2462)
	a = m.M
	E = d
	F = 0
ad:
	if E == 0 {
		goto B
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		goto B
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto D
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto D
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB == 0 {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto H
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eV {
		goto H
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eW
	if eW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aD == 0 {
		goto I
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eX {
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eY
	if eY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aE == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aF == 0 {
		ae = F
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e1 {
		ae = F
		goto h
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e2
	if e2 != 0 {
		ae = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ae = F
	goto h
S:
	switch l2 + -2 {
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
	case 5:
		goto aj
	case 6:
		goto ak
	case 7:
		goto a3
	default:
		goto aW
	}
T:
	a1 = 0
	fo = m.G1
	fp = Fn1932(m, l3, l1+l2<<2, b+96, a1, b+144, l2, aR, fo+9174, a1)
	a = m.M
	if fp < a1 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bT != 0 {
		ag = bT
		goto a4
	}
	fq = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[28])))
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	ag = af
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bV != 0 {
		ah = bV
		goto a6
	}
	fr = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < bW {
		goto a7
	}
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(fs))) = bW + 1
a7:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	ah = bX
a6:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bY != 0 {
		ai = bY
		goto a8
	}
	ft = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < bZ {
		goto a9
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = bZ + 1
a9:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	ai = b0
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b1 != 0 {
		aj = b1
		goto ba
	}
	fv = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < b2 {
		goto bb
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = b2 + 1
bb:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	aj = b3
ba:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 != 0 {
		ak = b4
		goto bc
	}
	fx = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < b5 {
		goto bd
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = b5 + 1
bd:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	ak = b6
bc:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b7 != 0 {
		al = b7
		goto be
	}
	fz = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b8 {
		goto bf
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b8 + 1
bf:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	al = b9
be:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ca != 0 {
		am = ca
		goto bg
	}
	fB = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cb {
		goto bh
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cb + 1
bh:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cc
	am = cc
bg:
	if 1 < uint32(l2) {
		c = ah
		f = ag
		I = ai
		J = aj
		K = ak
		L = al
		N = am
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if fD == 0 {
		e3 = l2
		goto ac
	}
	a2 = l2 + 1
	if a2 == 2 {
		c = ah
		f = ag
		I = ai
		J = aj
		K = ak
		L = al
		N = am
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b+144+a2<<2)))
	if fE == 0 {
		e3 = a2
		goto ac
	}
	c = ah
	f = ag
	I = ai
	J = aj
	K = ak
	L = al
	N = am
	goto f
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bS + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	goto T
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bR + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	goto U
W:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	goto V
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	goto W
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	goto X
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	goto Y
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	goto Z
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	goto aa
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bK + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS
	goto ab
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ck + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm != 0 {
		bc = cm
		goto bt
	}
	fF = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[28])))
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cn + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	bc = an
bt:
	co = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if co != 0 {
		bd = co
		goto bv
	}
	fG = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cp {
		goto bw
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cp + 1
bw:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	bd = cq
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cr != 0 {
		be = cr
		goto bx
	}
	fI = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < cs {
		goto by
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cs + 1
by:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	be = ct
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cu != 0 {
		bf = cu
		goto bz
	}
	fK = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cv {
		goto bA
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cv + 1
bA:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	bf = cw
bz:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cx != 0 {
		bg = cx
		goto bB
	}
	fM = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cy {
		goto bC
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = cy + 1
bC:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cz
	bg = cz
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cA != 0 {
		bh = cA
		goto bD
	}
	fO = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cB {
		goto bE
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = cB + 1
bE:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	bh = cC
bD:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cD != 0 {
		c = bd
		f = bc
		I = be
		J = bf
		K = bg
		L = bh
		N = cD
		goto f
	}
	fQ = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cE {
		goto bF
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cE + 1
bF:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	c = bd
	f = bc
	I = be
	J = bf
	K = bg
	L = bh
	N = cF
	goto f
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cj {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	goto ae
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ci {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ci + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	goto af
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto ag
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cg + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto ah
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cf {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto ai
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ce {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ce + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto aj
a3:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto ak
aX:
	cG = H + 7679
	goto aY
aZ:
	cH = 2
	goto a0
K:
	d = g
	e = 213
	goto a
L:
	d = g
	e = 216
	goto a
e:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = B
	e = D
	goto a
bN:
	gc = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[28])))
	gd = m.G5
	if Q != gd {
		goto bO
	}
	ge = m.G5
	if f != ge {
		goto j
	}
M:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bP:
	v = 193
	cX = Fn1982(m, c)
	a = m.M
	if cX < 0 {
		h = v
		goto b
	}
	if cX == 0 {
		goto c
	}
	gp = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[31])))
	gq = m.G5
	if R != gq {
		goto bQ
	}
	gr = m.G5
	if c != gr {
		goto k
	}
c:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto N
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	hS = m.G5
	if c != hS {
		goto bR
	}
	hT = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[32])))
	dU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dU {
		dV = bA
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dU + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[32])))
	dV = hV
bS:
	hW = m.G5
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bB = hX
	aq = dV
bT:
	if 1073741823 < bB {
		g = aq
		goto d
	}
	dY = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		g = aq
		goto d
	}
	bC = aq
al:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = bC
d:
	dZ = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[33])))
	bD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[34])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bD, hZ)
	a = m.M
	if aa == 0 {
		goto bU
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		s = aa
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d0 + 1
	s = aa
am:
	h3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bV
	}
	ab = s
	y = 0
	d7 = b + 96 | 4
	d8 = -2147483644
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	ar = Fn1885(m, ab, d7, d8)
	a = m.M
	if y == 0 {
		goto O
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		goto an
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if ar == 0 {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ef + 1
bX:
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z != 0 {
		goto bY
	}
	au = g
	av = i
	aw = 214
bZ:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		d = au
		e = aw
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		d = au
		e = aw
		goto a
	}
	B = au
	C = av
	D = aw
	goto e
ap:
	if cM == 0 {
		goto bN
	}
	goto A
i:
	cJ = 190
	k = m.Env.PyObject_RichCompare(m, f, O, int32(2))
	a = m.M
	if k == 0 {
		d = c
		e = cJ
		goto a
	}
	f3 = m.G33
	if k == f3 {
		goto aq
	}
	f4 = m.G34
	if k == f4 {
		goto aq
	}
	f5 = m.G5
	if k != f5 {
		goto b0
	}
aq:
	f6 = m.G33
	bk = base.B2i32(k == f6)
b1:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if bk < 0 {
		d = c
		e = cJ
		goto a
	}
	cM = bk
	goto ap
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fZ = m.G12
	if bj == fZ {
		goto i
	}
	f0 = m.G11
	if bj != f0 {
		goto b2
	}
	if f == O {
		goto A
	}
	goto i
b2:
	f1 = m.G15
	if bj != f1 {
		goto i
	}
	if f == O {
		goto A
	}
	f2 = m.Env.PyUnicode_Equal(m, f, O)
	a = m.M
	cM = base.B2i32(f2 != 0)
	goto ap
b0:
	f7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	bk = f7
	goto b1
b3:
	dR = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = m.G26
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, dR+26051, b+32)
	a = m.M
	au = c
	av = u
	aw = 196
	goto bZ
b:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		d = c
		e = h
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ == 0 {
		B = c
		C = c
		D = h
		goto e
	}
	d = c
	e = h
	goto a
as:
	if dx == 0 {
		goto c
	}
	hj = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[32])))
	hk = m.G5
	if W != hk {
		goto b4
	}
	hl = m.G5
	if c == hl {
		goto c
	}
P:
	q = m.Env.PyObject_RichCompare(m, c, W, int32(3))
	a = m.M
	if q == 0 {
		h = v
		goto b
	}
	hq = m.G33
	if q == hq {
		goto at
	}
	hr = m.G34
	if q == hr {
		goto at
	}
	hs = m.G5
	if q != hs {
		goto b5
	}
at:
	ht = m.G33
	bx = base.B2i32(q == ht)
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto au
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	if bx < 0 {
		h = v
		goto b
	}
	dA = bx
b7:
	if dA == 0 {
		goto c
	}
	hv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[36])))
	hw = m.G5
	if X != hw {
		goto b8
	}
	hx = m.G5
	if c != hx {
		goto l
	}
	Y = 0
m:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if Y == 0 {
		goto N
	}
	hH = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[37])))
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dF + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	u = m.Env.PyObject_VectorcallMethod(m, hJ, b+96, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto aw
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	if u != 0 {
		goto ca
	}
	d = c
	e = 196
	goto a
k:
	p = m.Env.PyObject_RichCompare(m, c, R, int32(3))
	a = m.M
	if p == 0 {
		h = v
		goto b
	}
	he = m.G33
	if p == he {
		goto ax
	}
	hf = m.G34
	if p == hf {
		goto ax
	}
	hg = m.G5
	if p != hg {
		goto cb
	}
ax:
	hh = m.G33
	bv = base.B2i32(p == hh)
cc:
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		goto ay
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	if bv < 0 {
		h = v
		goto b
	}
	dx = bv
	goto as
cd:
	gw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[39])))
	gx = m.G5
	if S != gx {
		goto ce
	}
	gy = m.G5
	if f != gy {
		goto n
	}
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
cf:
	bq = 204
	c3 = Fn1982(m, c)
	a = m.M
	if c3 < 0 {
		h = bq
		goto b
	}
	if c3 == 0 {
		goto cg
	}
	gI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[31])))
	gJ = m.G5
	if T != gJ {
		goto ch
	}
	gK = m.G5
	if c != gK {
		goto o
	}
	U = 0
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto az
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if U == 0 {
		goto q
	}
	gU = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[40])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c8 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c8 + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	j = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483646), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c9 {
		goto aA
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	db = 207
	if j == 0 {
		d = c
		e = db
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gX = m.G15
	if dc == gX {
		goto cj
	}
	gY = m.G5
	if j != gY {
		goto ck
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	gZ = m.G39
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	V = Fn1885(m, g0, b+100, -2147483647)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	df = 206
	if V == 0 {
		d = c
		e = df
		goto a
	}
	Fn1942(m, V, 0)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		d = c
		e = df
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	di = 206
	if dh == 0 {
		B = c
		C = V
		D = di
		goto e
	}
	d = c
	e = di
	goto a
aC:
	if cV == 0 {
		goto cd
	}
	goto M
j:
	cS = 192
	l = m.Env.PyObject_RichCompare(m, f, Q, int32(2))
	a = m.M
	if l == 0 {
		d = c
		e = cS
		goto a
	}
	gj = m.G33
	if l == gj {
		goto aD
	}
	gk = m.G34
	if l == gk {
		goto aD
	}
	gl = m.G5
	if l != gl {
		goto cl
	}
aD:
	gm = m.G33
	bm = base.B2i32(l == gm)
cm:
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto aE
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	if bm < 0 {
		d = c
		e = cS
		goto a
	}
	cV = bm
	goto aC
bO:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G12
	if bl == gf {
		goto j
	}
	gg = m.G11
	if bl != gg {
		goto cn
	}
	if f == Q {
		goto M
	}
	goto j
cn:
	gh = m.G15
	if bl != gh {
		goto j
	}
	if f == Q {
		goto M
	}
	gi = m.Env.PyUnicode_Equal(m, f, Q)
	a = m.M
	cV = base.B2i32(gi != 0)
	goto aC
cl:
	gn = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bm = gn
	goto cm
bQ:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G12
	if bn == gs {
		goto k
	}
	gt = m.G11
	if bn != gt {
		goto co
	}
	if c == R {
		goto c
	}
	goto k
co:
	gu = m.G15
	if bn != gu {
		goto k
	}
	if c == R {
		goto c
	}
	gv = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	dx = base.B2i32(gv == 0)
	goto as
ck:
	dr = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ha
	hb = m.G26
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dr+26051, b+48)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ds {
		d = c
		e = db
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dt
	du = 207
	if dt == 0 {
		B = c
		C = j
		D = du
		goto e
	}
	d = c
	e = du
	goto a
cp:
	g4 = m.G5
	if c == g4 {
		goto cq
	}
	g = c
	goto d
aF:
	if c1 == 0 {
		goto cp
	}
	goto Q
n:
	cY = 203
	n = m.Env.PyObject_RichCompare(m, f, S, int32(2))
	a = m.M
	if n == 0 {
		d = c
		e = cY
		goto a
	}
	gD = m.G33
	if n == gD {
		goto aG
	}
	gE = m.G34
	if n == gE {
		goto aG
	}
	gF = m.G5
	if n != gF {
		goto cr
	}
aG:
	gG = m.G33
	bp = base.B2i32(n == gG)
cs:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto aH
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	if bp < 0 {
		d = c
		e = cY
		goto a
	}
	c1 = bp
	goto aF
ce:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gz = m.G12
	if bo == gz {
		goto n
	}
	gA = m.G11
	if bo != gA {
		goto ct
	}
	if f == S {
		goto Q
	}
	goto n
ct:
	gB = m.G15
	if bo != gB {
		goto n
	}
	if f == S {
		goto Q
	}
	gC = m.Env.PyUnicode_Equal(m, f, S)
	a = m.M
	c1 = base.B2i32(gC != 0)
	goto aF
cr:
	gH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bp = gH
	goto cs
q:
	g1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[31])))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		ao = bt
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dl + 1
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[31])))
	ao = g3
cu:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		g = ao
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn == 0 {
		bC = ao
		goto al
	}
	g = ao
	goto d
cg:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto q
o:
	o = m.Env.PyObject_RichCompare(m, c, T, int32(3))
	a = m.M
	if o == 0 {
		h = bq
		goto b
	}
	gP = m.G33
	if o == gP {
		goto aI
	}
	gQ = m.G34
	if o == gQ {
		goto aI
	}
	gR = m.G5
	if o != gR {
		goto cv
	}
aI:
	gS = m.G33
	bs = base.B2i32(o == gS)
cw:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto aJ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	if bs < 0 {
		h = bq
		goto b
	}
	U = bs
	goto p
ch:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = m.G12
	if br == gL {
		goto o
	}
	gM = m.G11
	if br != gM {
		goto cx
	}
	if c != T {
		goto o
	}
	U = 0
	goto p
cx:
	gN = m.G15
	if br != gN {
		goto o
	}
	if c == T {
		U = 0
		goto p
	}
	gO = m.Env.PyUnicode_Equal(m, c, T)
	a = m.M
	U = base.B2i32(gO == 0)
	goto p
cv:
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bs = gT
	goto cw
cq:
	g5 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[31])))
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < do {
		ap = bu
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = do + 1
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[31])))
	ap = g7
cy:
	g8 = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < dp {
		g = ap
		goto d
	}
	g9 = m.G5
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = dq
	if dq != 0 {
		g = ap
		goto d
	}
	bC = ap
	goto al
cb:
	hi = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bv = hi
	goto cc
b4:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = m.G12
	if bw == hm {
		goto P
	}
	hn = m.G11
	if bw != hn {
		goto cz
	}
	if c == W {
		goto c
	}
	goto P
cz:
	ho = m.G15
	if bw != ho {
		goto P
	}
	if c == W {
		goto c
	}
	hp = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	dA = base.B2i32(hp == 0)
	goto b7
b5:
	hu = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bx = hu
	goto b6
l:
	r = m.Env.PyObject_RichCompare(m, c, X, int32(3))
	a = m.M
	if r == 0 {
		h = v
		goto b
	}
	hC = m.G33
	if r == hC {
		goto aK
	}
	hD = m.G34
	if r == hD {
		goto aK
	}
	hE = m.G5
	if r != hE {
		goto cA
	}
aK:
	hF = m.G33
	bz = base.B2i32(r == hF)
cB:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	if bz < 0 {
		h = v
		goto b
	}
	Y = bz
	goto m
b8:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = m.G12
	if by == hy {
		goto l
	}
	hz = m.G11
	if by != hz {
		goto cC
	}
	if c != X {
		goto l
	}
	Y = 0
	goto m
cC:
	hA = m.G15
	if by != hA {
		goto l
	}
	if c == X {
		Y = 0
		goto m
	}
	hB = m.Env.PyUnicode_Equal(m, c, X)
	a = m.M
	Y = base.B2i32(hB == 0)
	goto m
cA:
	hG = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bz = hG
	goto cB
ca:
	dI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hK = m.G15
	if dI == hK {
		goto cD
	}
	hL = m.G5
	if u != hL {
		goto b3
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	hM = m.G39
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	Z = Fn1885(m, hN, b+100, -2147483647)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto aM
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	dL = 195
	if Z == 0 {
		d = c
		e = dL
		goto a
	}
	Fn1942(m, Z, 0)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dM {
		d = c
		e = dL
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dN
	dO = 195
	if dN == 0 {
		B = c
		C = Z
		D = dO
		goto e
	}
	d = c
	e = dO
	goto a
bR:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(dW <= 1073741823) {
		g = c
		goto d
	}
	dX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	bB = dX
	aq = c
	goto bT
bU:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto cE
	}
	h0 = m.G8
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, d1, h1)
	a = m.M
	if h2 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	d2 = Fn1892(m, bD)
	a = m.M
	if d2 == 0 {
		goto K
	}
	s = d2
	goto am
bV:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d3 + 1
cF:
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
cG:
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto aN
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	ab = bE
	y = bF
	d7 = b + 96
	d8 = 5
	goto bW
bY:
	eg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eg {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eg + 1
cH:
	h7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	as = m.Env.PyObject_VectorcallMethod(m, h9, b+96, int32(-2147483646), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto aO
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aO:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aP:
	if as == 0 {
		d = g
		e = 214
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		goto aQ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = em
	if em != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[42])))
	ic = m.Env.PyObject_SetItem(m, i, ib, g)
	a = m.M
	if !(0 <= ic) {
		d = g
		e = 215
		goto a
	}
	en = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[33])))
	bG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[43])))
	ie = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, id, bG, ie)
	a = m.M
	if ac == 0 {
		goto cI
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		t = ac
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eo + 1
	t = ac
aR:
	ij = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ik = m.G32
	if ij == ik {
		goto cJ
	}
	ad = t
	ev = b + 96 | 4
	A = 0
	ew = -2147483643
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	at = Fn1885(m, ad, ev, ew)
	a = m.M
	if A == 0 {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ex {
		goto R
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ey
	if ey != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ez {
		goto aS
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eA
	if eA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aS:
	if at == 0 {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aT:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eE <= 1073741823 {
		goto cL
	}
	E = g
	F = eD
	goto ad
cI:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto cM
	}
	ig = m.G8
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, ep, ih)
	a = m.M
	if ii == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	eq = Fn1892(m, bG)
	a = m.M
	if eq == 0 {
		goto L
	}
	t = eq
	goto aR
cJ:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < er {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = er + 1
cN:
	es = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < es {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = es + 1
cO:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	ad = bH
	ev = b + 96
	A = bI
	ew = 6
	goto cK
cL:
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	E = g
	F = eF
	goto ad
}
func Fn7492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kT = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 20211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 99017
	hQ = m.G26
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, bk+98397, b+32)
	a = m.M
d:
	hF = m.G1
	Fn7271(m, hF+20186, 298, hF+1091)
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
	hU = m.G23
	hV = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[45])))
	if c0 == hU {
		goto bc
	}
	hW = m.G18
	if c0 != hW {
		goto bd
	}
bc:
	hX = Fn7456(m, O, c1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c5 + 19215
	h0 = m.G4
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, c5+98657, b)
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
	Fn7271(m, ho+20186, b6, ho+1091)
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
	cW = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[46])))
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
	hJ = Fn7424(m, l3, l1+l2<<2, b+112, b+84, l2, cd, hI+20211)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 20211
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 99017
	hK = m.G26
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bh+98397, b+64)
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
	h3 = m.G23
	h4 = m.G1
	if cg == h3 {
		goto bk
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[47])))
	c7 = m.G18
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
	ib = Fn7493(m, ad, ia, b+108, b+96, b+92, dh)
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
	h7 = m.G16
	if db == h7 {
		goto af
	}
	h8 = m.G22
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
	gn = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq + 22052
	kD = m.G4
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, gq+98657, b+16)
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
	ic = m.G23
	id = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[48])))
	if dq == ic {
		goto bu
	}
	ie = m.G18
	if dq != ie {
		goto bv
	}
bu:
	ig = Fn7456(m, x, dr)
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
	ii = m.G22
	if ds == ii {
		goto bx
	}
	ij = m.G16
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
	in = m.G22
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
	iU = m.G23
	iV = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[49])))
	if el == iU {
		goto bE
	}
	iW = m.G18
	if el != iW {
		goto bF
	}
bE:
	iX = Fn7456(m, q, em)
	a = m.M
	e = iX
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e == 0 {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iZ = m.G23
	i0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[50])))
	if en == iZ {
		goto bH
	}
	i1 = m.G18
	if en != i1 {
		goto bI
	}
bH:
	i2 = Fn7456(m, q, eo)
	a = m.M
	az = i2
bJ:
	if az == 0 {
		goto H
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	i4 = m.G23
	eq = Fn7264(m, i4, ck, -2147483647, ep)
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
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[51])))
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
	i7 = m.G33
	if g == i7 {
		goto ao
	}
	i8 = m.G34
	if g == i8 {
		goto ao
	}
	i9 = m.G5
	if g != i9 {
		goto bL
	}
ao:
	ja = m.G33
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
	jb = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[52])))
	cw = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[53])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[54])))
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
	is = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[52])))
	cs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[55])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[56])))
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
	ip = m.G37
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = Fn7305(m, dC, iq)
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
	iu = m.G8
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, dH, iv)
	a = m.M
	if iw == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dI = Fn7274(m, cs)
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
	iB = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[58])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[59])))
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
	iH = m.G18
	if ct == iH {
		goto az
	}
	if iG&536870912 != 0 {
		goto az
	}
	iI = m.G18
	iJ = m.Env.PyType_IsSubtype(m, ct, iI)
	a = m.M
	if iJ == 0 {
		goto bY
	}
az:
	iK = Fn7494(m, y, P)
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
	iL = Fn7495(m, y, P)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[45])))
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
	jF = m.G33
	if s == jF {
		goto aF
	}
	jG = m.G34
	if s == jG {
		goto aF
	}
	jH = m.G5
	if s != jH {
		goto b7
	}
aF:
	jI = m.G33
	fg = base.B2i32(s == jI)
b8:
	if fg == 0 {
		goto aG
	}
	fh = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[52])))
	cA = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[55])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[60])))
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
	jd = m.G8
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, eJ, je)
	a = m.M
	if jf == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	eK = Fn7274(m, cw)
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
	jm = Fn7264(m, a1, eV, eU, eW)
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
	jn = m.G33
	if U == jn {
		goto aL
	}
	jo = m.G34
	if U == jo {
		goto aL
	}
	jp = m.G5
	if U != jp {
		goto cn
	}
aL:
	jq = m.G33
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
	jr = m.G34
	e6 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < e6 {
		goto cq
	}
	js = m.G34
	*(*int32)(unsafe.Add(a, uint32(js))) = e6 + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e7 = m.G34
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
	z = Fn7488(m, e, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z == a2 {
		bd = a2
		goto f
	}
	jt = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[61])))
	ju = m.G5
	if a3 != ju {
		goto cr
	}
	jv = m.G5
	jw = m.G34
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
	jx = m.G12
	if cz == jx {
		goto m
	}
	jy = m.G11
	if cz != jy {
		goto ct
	}
	jz = m.G34
	if z == a3 {
		r = jz
		goto n
	}
	goto m
ct:
	jA = m.G15
	if cz != jA {
		goto m
	}
	jB = m.G34
	if z == a3 {
		r = jB
		goto n
	}
	jC = m.G33
	jD = m.G34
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
	j8 = m.G23
	j9 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[62])))
	if fV == j8 {
		goto cx
	}
	ka = m.G18
	if fV != ka {
		goto cy
	}
cx:
	kb = Fn7456(m, q, fW)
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[63])))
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
	jL = m.G8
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
	cB = Fn7274(m, cA)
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
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(jV+391584+by<<1))))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[64])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[62])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[52])))
	cL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[55])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[65])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[66])))
	kp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kp)+64))
	if gb == 0 {
		goto cY
	}
	kq = m.G1
	kr = m.Env.Py_EnterRecursiveCall(m, kq+12836)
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
	ku = m.G28
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetString(m, kv, kt+47128)
	a = m.M
	aa = w
	goto b
cT:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto a0
	}
	kh = m.G8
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
	cM = Fn7274(m, cL)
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
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[67])))
	Y = Fn7496(m, X, kH, b+108, b+100)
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
	kK = Fn7493(m, Y, kI, b+104, bI, b+88, kJ)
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
	gw = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[45])))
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
	kP = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	kQ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[68])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[69])))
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
func Fn8904(m *base.Module, l0 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[70]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[71]))) = H
	Q = 0
	if H != 0 {
		goto A
	}
	j = Q
	k = 1
b:
	oA = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[70])))
	if eY == 0 {
		goto B
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[71])))
	if j^1|base.B2i32(oC == 0) != 0 {
		P = eY
		goto C
	}
	ai = m.G1
	Fn8915(m, ai+46914, k, ai+3477)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	if eZ == 0 {
		goto e
	}
	P = eZ
C:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[70]))) = 0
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
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[70])))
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
	m.Env.PyErr_SetString(m, e7, e5+95766)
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
	ap = m.Env.PyImport_AddModuleRef(m, ao+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[72]))) = ap
	if ap == 0 {
		j = Q
		k = 1
		goto b
	}
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73]))) = ar
	if ar == 0 {
		j = Q
		k = 1
		goto b
	}
	as = 0
	R = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[70])))
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[72])))
	fa = m.Env.PyObject_SetAttrString(m, e8, R+79331, e9)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = T + 46919
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = T + 50919
	au = i + 48
	fc = m.Env.PyOS_snprintf(m, au, int32(200), T+70480, i+at)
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
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[74]))) = ax
	if ax == 0 {
		j = aw
		k = 1
		goto b
	}
	ay = 0
	az = m.G1
	aA = m.Env.PyBytes_FromStringAndSize(m, az+99017, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75]))) = aA
	if aA == 0 {
		j = ay
		k = 1
		goto b
	}
	V = 0
	aB = m.G1
	aC = m.Env.PyUnicode_FromStringAndSize(m, aB+99017, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[76]))) = aC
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
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aD+456448+I))))
	aE = ff & 63
	aF = 0
	J = m.Env.PyUnicode_DecodeUTF8(m, aD+456816+X, aE, aF)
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
	*(*int32)(unsafe.Add(a, uint32(fh+951764+I+128))) = K
	aG = X + aE
	aH = Y + 1
	if aH != 90 {
		I = I + 4
		X = aG
		Y = aH
		goto H
	}
	aI = m.G1
	Z = aI + 456816 + aG
	aJ = m.Env.PyBytes_FromStringAndSize(m, Z, int32(231))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[77]))) = aJ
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
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[78]))) = aK
	if aK == 0 {
		j = z
		k = L
		goto b
	}
	fj = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, Z+263, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[79]))) = aL
	if aL == 0 {
		j = z
		k = L
		goto b
	}
	aa = 128
I:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+951764+aa)))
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
	ab = fn + 457668
J:
	if 29 < uint32(A) {
		goto K
	}
	fo = m.G1
	fp = int32(*(*int8)(unsafe.Add(a, uint32(fo+457696+A))))
	ac = fp
i:
	ft = m.G1
	aN = m.Env.PyLong_FromLong(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft+951764+N+1020))) = aN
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
	fv = m.G10
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	aP = 1
	B = m.Env.PyTuple_Pack(m, aP, i)
	a = m.M
	if B == 0 {
		goto L
	}
	aQ = m.G1
	aR = Fn8905(m, 0, aQ+826304, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[80]))) = aR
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
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[80])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr+457792+N+272)))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[81])))
	if fB == 0 {
		goto O
	}
	ad = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[70])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[82])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[83])))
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
	fH = m.Env.PyDict_GetItemString(m, ae, fG+46919)
	a = m.M
	if fH != 0 {
		goto P
	}
	aV = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[70])))
	fJ = m.Env.PyDict_SetItemString(m, ae, aV+46919, fI)
	a = m.M
	if fJ < 0 {
		goto d
	}
P:
	n = m.G1
	af = m.G23
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87]))) = n + 952204
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88]))) = n + 952168
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89]))) = n + 952160
	fK = Fn8906(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	fL = Fn8907(m)
	a = m.M
	if fL < 0 {
		goto d
	}
	fM = Fn8908(m)
	a = m.M
	if fM < 0 {
		goto d
	}
	C = 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[90])))
	aW = 0
	t = Fn8909(m, fO, aW, aW)
	a = m.M
	if t == 0 {
		j = C
		k = 5
		goto b
	}
	ag = 0
	aX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[71])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[91])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[93])))
	q = Fn8909(m, fT, i+48, 1)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[92])))
	u = Fn8910(m, q, fV)
	a = m.M
	if u == 0 {
		e = q
		c = a1
		d = ag
		goto a
	}
	a2 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[71])))
	fX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[94])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = f0
	v = Fn8911(m, i+48, 2)
	a = m.M
	if v == 0 {
		l = 9
		goto c
	}
	a8 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[71])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[97])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	p = Fn8912(m, D+826256, f4, f5, f6, f7)
	a = m.M
	if p == 0 {
		l = 12
		goto c
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	f9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = ah
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
S:
	bd = 0
	be = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[71])))
	gb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[95])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[101])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[102])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[103])))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[104])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[105])))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[106])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[107])))
	gn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[108])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[109])))
	gr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[110])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[111])))
	gu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[112])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[113])))
	gx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[114])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[115])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[116])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[117])))
	gD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[118])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[119])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[120])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[121])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[122])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[123])))
	gM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[124])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[125])))
	gP = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[126])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[127])))
	gS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[128])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[129])))
	gV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[130])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[131])))
	gY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[132])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[133])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[134])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[135])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[136])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[137])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[138])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[139])))
	ha = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[140])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[141])))
	hd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[142])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[143])))
	hg = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[144])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[145])))
	hj = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[146])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[147])))
	hm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[148])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[149])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[150])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[151])))
	hs = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[152])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[153])))
	hv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[154])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[155])))
	hy = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[156])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[157])))
	hB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[158])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[159])))
	hE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[160])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[161])))
	hH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[162])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[163])))
	hK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[164])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[165])))
	hN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[166])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[167])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[168])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[71])))
	hT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[169])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[170])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[171])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[172])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[173])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[174])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[175])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[176])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[177])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[178])))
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[179])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[180])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[181])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[182])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[183])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[184])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[185])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[186])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[187])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[188])))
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[189])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[190])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[191])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[192])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[193])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[194])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[195])))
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[196])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[105])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[107])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[109])))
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
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[111])))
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[113])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[115])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[117])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[119])))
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[121])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[123])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[125])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[127])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[129])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[131])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[133])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[135])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[137])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[139])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[141])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[143])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[145])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[147])))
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
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[149])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[151])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[153])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[155])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[157])))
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
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[159])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[161])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[163])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[165])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[167])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[197])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[198])))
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[199])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[200])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[201])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[202])))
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[203])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[204])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[205])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[206])))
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
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[207])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[208])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[209])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[210])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[211])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[212])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[213])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[214])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[215])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[216])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[217])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[218])))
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
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[219])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[220])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[221])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[222])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[223])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[224])))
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[225])))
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[226])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[227])))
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[228])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[229])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[230])))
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
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[231])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[232])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[233])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[234])))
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
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[235])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[236])))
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[237])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[238])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[239])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[240])))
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
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[241])))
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
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[242])))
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
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[243])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[244])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[245])))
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
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[246])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[247])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[248])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[249])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[250])))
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
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[251])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[252])))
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[253])))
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
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[254])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[255])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[256])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[257])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[258])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[259])))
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
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[260])))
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
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[261])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[262])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[263])))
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
	n3 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[71])))
	n4 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[264])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265])))
	n7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	n8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	n9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[266])))
	r = Fn8912(m, E+826272, n6, n7, n8, n9)
	a = m.M
	if r == 0 {
		l = 91
		goto c
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ex = 0
	ey = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[71])))
	oc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[265])))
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
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[91])))
	o = Fn8913(m, of)
	a = m.M
	if o == 0 {
		l = F
		goto c
	}
	og = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[267])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ol
	x = Fn8914(m, w, i+52, -2147483647)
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
	om = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[71])))
	on = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[269])))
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
	op = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[96])))
	oq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	or = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71])))
	os = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[270])))
	s = Fn8912(m, G+826288, op, oq, or, os)
	a = m.M
	if s == 0 {
		l = 122
		goto c
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	eK = 0
	eL = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[71])))
	ov = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[96])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[71])))
	oy = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[271])))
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
	m.Env.PyErr_SetString(m, oH, oF+46914)
	a = m.M
	goto e
D:
	e2 = 0
	goto E
}
func Fn11977(m *base.Module) int32 {
	a := m.M
	var g, k, n, dI, dJ, dK, o, dL, dM, dN, p, dO, dP, dQ, q, dR int32
	var dS, dT, r, dU, dV, dW, s, dX, dY, dZ, t, u, d0, d1, d2, v int32
	var d3, d4, d5, w, x, h, l, y, d6, d7, d8, z, d9, ea, eb, A int32
	var ec, ed, ee, B, ef, eg, eh, C, ei, ej, ek, D, E, el, em, en int32
	var F, eo, ep, eq, G, H, b, e, I, er, es, et, J, eu, ev, ew int32
	var K, ex, ey, ez, L, eA, eB, eC, N, eD, eE, eF, O, eG, eH, eI int32
	var P, eJ, eK, eL, Q, eM, eN, eO, R, eP, eQ, eR, S, eS, eT, eU int32
	var T, eV, eW, eX, U, eY, eZ, e0, V, e1, e2, e3, W, e4, e5, e6 int32
	var X, e7, e8, e9, Y, fa, fb, fc, Z, fd, fe, ff, aa, fg, fh, fi int32
	var ab, fj, fk, fl, ac, fm, fn, fo, ad, fp, fq, fr, ae, fs, ft, fu int32
	var af, fv, fw, fx, ag, fy, fz, fA, ah, fB, fC, fD, ai, fE, fF, fG int32
	var aj, fH, fI, fJ, ak, fK, fL, fM, al, fN, fO, fP, am, fQ, fR, fS int32
	var an, fT, fU, fV, ao, fW, fX, fY, ap, fZ, f0, f1, aq, f2, f3, f4 int32
	var ar, f5, f6, f7, as, f8, f9, ga, at, gb, gc, gd, au, ge, gf, gg int32
	var av, gh, gi, gj, aw, gk, gl, gm, ax, gn, gp, gq, ay, gr, gs, gt int32
	var az, gu, gv, gw, aA, gx, gy, gz, aB, gA, gB, gC, aC, gD, gE, gF int32
	var aD, gG, gH, gI, aE, gJ, gK, gL, aF, gM, gN, gO, aG, gP, gQ, gR int32
	var aH, gS, gT, gU, aI, gV, gW, gX, aJ, gY, gZ, g0, aK, g1, g2, g3 int32
	var aL, g4, g5, g6, aM, g7, g8, g9, aN, ha, hb, hc, aO, hd, he, hf int32
	var aP, hg, hh, hi, aQ, hj, hk, hl, aR, hm, hn, ho, aS, hp, hq, hr int32
	var aT, hs, ht, hu, aU, hv, hw, hx, aV, hy, hz, hA, aW, hB, hC, hD int32
	var aX, hE, hF, hG, aY, hH, hI, hJ, aZ, hK, hL, hM, a0, hN, hO, hP int32
	var a1, hQ, hR, hS, a2, hT, hU, hV, a3, hW, hX, hY, a4, hZ, h0, h1 int32
	var a5, h2, h3, h4, a6, h5, h6, h7, a7, h8, h9, ia, a8, ib, ic, id int32
	var a9, ie, ig, ih, ba, ii, ij, ik, bb, il, im, in, bc, io, ip, iq int32
	var bd, ir, is, it, be, iu, iv, iw, bf, ix, iy, iz, bg, iA, iB, iC int32
	var bh, iD, iE, iF, bi, iG, iH, iI, bj, iJ, iK, iL, bk, iM, iN, iO int32
	var bl, iP, iQ, iR, bm, iS, iT, iU, bn, iV, iW, iX, bo, iY, iZ, i0 int32
	var bp, i1, i2, i3, bq, i4, i5, i6, br, i7, i8, i9, bs, ja, jb, jc int32
	var bt, jd, je, jf, bu, jg, jh, ji, bv, jj, jk, jl, bw, jm, jn, jo int32
	var bx, jp, jq, jr, by, js, jt, ju, bz, jv, jw, jx, bA, jy, jz, jA int32
	var bB, jB, jC, jD, bC, jE, jF, jG, bD, jH, jI, jJ, bE, jK, jL, jM int32
	var bF, jN, jO, jP, bG, jQ, jR, jS, bH, jT, jU, jV, bI, jW, jX, jY int32
	var bJ, jZ, j0, j1, bK, j2, j3, j4, bL, j5, j6, j7, bM, j8, j9, ka int32
	var bN, kb, kc, kd, bO, ke, kf, kg, bP, kh, ki, kj, bQ, kk, kl, km int32
	var bR, kn, ko, kp, bS, kq, kr, ks, bT, kt, ku, kv, bU, kw, kx, ky int32
	var bV, kz, kA, kB, bW, kC, kD, kE, bX, kF, kG, kH, bY, kI, kJ, kK int32
	var bZ, kL, kM, kN, b0, kO, kP, kQ, b1, kR, kS, kT, b2, kU, kV, kW int32
	var b3, kX, kY, kZ, b4, k0, k1, k2, b5, k3, k4, k5, b6, k6, k7, k8 int32
	var b7, k9, la, lb, b8, lc, ld, le, b9, lf, lg, lh, ca, li, lj, lk int32
	var cb, ll, lm, ln, cc, lo, lp, lq, cd, lr, ls, lt, ce, lu, lv, lw int32
	var cf, lx, ly, lz, cg, lA, lB, lC, ch, lD, lE, lF, ci, lG, lH, lI int32
	var cj, lJ, lK, lL, ck, lM, lN, lO, cl, lP, lQ, lR, cm, lS, lT, lU int32
	var cn, lV, lW, lX, co, lY, lZ, l0, cp, l1, l2, l3, cq, l4, l5, l6 int32
	var cr, l7, l8, l9, cs, ma, mb, mc, ct, md, me, mf, cu, mg, mh, mi int32
	var cv, mj, mk, ml, cw, mm, mn, mo, cx, mp, mq, mr, cy, ms, mt, mu int32
	var cz, mv, mw, mx, cA, my, mz, mA, cB, mB, mC, mD, cC, mE, mF, mG int32
	var cD, mH, mI, mJ, cE, mK, mL, mM, cF, mN, mO, mP, cG, mQ, mR, mS int32
	var cH, mT, mU, mV, cI, mW, mX, mY, cJ, mZ, m0, m1, cK, m2, m3, m4 int32
	var cL, m5, m6, m7, cM, m8, m9, na, cN, nb, nc, nd, cO, ne, nf, ng int32
	var cP, nh, ni, nj, cQ, nk, nl, nm, cR, nn, no, np, cS, nq, nr, ns int32
	var cT, nt, nu, nv, cU, nw, nx, ny, cV, nz, nA, nB, cW, nC, nD, nE int32
	var cX, nF, nG, nH, cY, nI, nJ, nK, cZ, nL, nM, nN, c0, nO, nP, nQ int32
	var c1, nR, nS, nT, c2, nU, nV, nW, c3, nX, nY, nZ, c4, n0, n1, n2 int32
	var c5, n3, n4, n5, c6, n6, n7, n8, c7, n9, oa, ob, c8, oc, od, oe int32
	var c9, of, og, oh, da, oi, oj, ok, db, ol, om, on, dc, oo, op, oq int32
	var dd, or, os, ot, de, ou, ov, ow, df, ox, oy, oz, dg, oA, oB, oC int32
	var dh, oD, oE, oF, di, oG, oH, oI, dj, oJ, oK, oL, dk, dl, oM, oN int32
	var oO, dm, oP, oQ, oR, dn, do, f, i, dp, oS, oT, oU, dq, oV, oW int32
	var oX, dr, oY, oZ, o0, ds, o1, o2, o3, dt, o4, o5, o6, du, o7, o8 int32
	var o9, dv, pa, pb, pc, dw, dx, pd, pe, pf, dy, pg, ph, pi, dz, dA int32
	var dB, dC, dD, c, d, dE, dF, j, dG, dH int32
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto g
	}
	j = 462
b:
	dG = m.G1
	Fn11824(m, dG+23422, j, dG+2174)
	a = m.M
	dH = 0
h:
	return dH
g:
	k = 462
	n = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[272])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	dK = m.Env.PyDict_SetItem(m, g, dI, dJ)
	a = m.M
	if dK < 0 {
		c = g
		d = k
		goto a
	}
	o = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[274])))
	dM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275])))
	dN = m.Env.PyDict_SetItem(m, g, dL, dM)
	a = m.M
	if dN < 0 {
		c = g
		d = k
		goto a
	}
	p = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[276])))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[275])))
	dQ = m.Env.PyDict_SetItem(m, g, dO, dP)
	a = m.M
	if dQ < 0 {
		c = g
		d = k
		goto a
	}
	q = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[277])))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[275])))
	dT = m.Env.PyDict_SetItem(m, g, dR, dS)
	a = m.M
	if dT < 0 {
		c = g
		d = k
		goto a
	}
	r = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278])))
	dV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[279])))
	dW = m.Env.PyDict_SetItem(m, g, dU, dV)
	a = m.M
	if dW < 0 {
		c = g
		d = k
		goto a
	}
	s = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	dY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	dZ = m.Env.PyDict_SetItem(m, g, dX, dY)
	a = m.M
	if dZ < 0 {
		c = g
		d = k
		goto a
	}
	t = 461
	u = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[282])))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[283])))
	d2 = m.Env.PyDict_SetItem(m, d0, d1, g)
	a = m.M
	if d2 < 0 {
		c = g
		d = t
		goto a
	}
	v = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[282])))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	d5 = m.Env.PyDict_SetItem(m, d3, d4, g)
	a = m.M
	if d5 < 0 {
		c = g
		d = t
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto i
	}
	j = 471
	goto b
a:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		j = d
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = d
	goto b
i:
	l = 471
	y = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[285])))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[286])))
	d8 = m.Env.PyDict_SetItem(m, h, d6, d7)
	a = m.M
	if d8 < 0 {
		c = h
		d = l
		goto a
	}
	z = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[287])))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[288])))
	eb = m.Env.PyDict_SetItem(m, h, d9, ea)
	a = m.M
	if eb < 0 {
		c = h
		d = l
		goto a
	}
	A = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[289])))
	ed = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[290])))
	ee = m.Env.PyDict_SetItem(m, h, ec, ed)
	a = m.M
	if ee < 0 {
		c = h
		d = l
		goto a
	}
	B = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[291])))
	eg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[292])))
	eh = m.Env.PyDict_SetItem(m, h, ef, eg)
	a = m.M
	if eh < 0 {
		c = h
		d = l
		goto a
	}
	C = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[293])))
	ej = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[294])))
	ek = m.Env.PyDict_SetItem(m, h, ei, ej)
	a = m.M
	if ek < 0 {
		c = h
		d = l
		goto a
	}
	D = 470
	E = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[282])))
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[295])))
	en = m.Env.PyDict_SetItem(m, el, em, h)
	a = m.M
	if en < 0 {
		c = h
		d = D
		goto a
	}
	F = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[282])))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[296])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, h)
	a = m.M
	if eq < 0 {
		c = h
		d = D
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	b = m.Env.X_PyDict_NewPresized(m, int32(213))
	a = m.M
	if b == 0 {
		j = 486
		goto b
	}
	e = 486
	I = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[297])))
	es = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[298])))
	et = m.Env.PyDict_SetItem(m, b, er, es)
	a = m.M
	if et < 0 {
		c = b
		d = e
		goto a
	}
	J = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[299])))
	ev = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[298])))
	ew = m.Env.PyDict_SetItem(m, b, eu, ev)
	a = m.M
	if ew < 0 {
		c = b
		d = e
		goto a
	}
	K = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[300])))
	ey = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[301])))
	ez = m.Env.PyDict_SetItem(m, b, ex, ey)
	a = m.M
	if ez < 0 {
		c = b
		d = e
		goto a
	}
	L = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[302])))
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[303])))
	eC = m.Env.PyDict_SetItem(m, b, eA, eB)
	a = m.M
	if eC < 0 {
		c = b
		d = e
		goto a
	}
	N = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[304])))
	eE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[305])))
	eF = m.Env.PyDict_SetItem(m, b, eD, eE)
	a = m.M
	if eF < 0 {
		c = b
		d = e
		goto a
	}
	O = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[285])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[306])))
	eI = m.Env.PyDict_SetItem(m, b, eG, eH)
	a = m.M
	if eI < 0 {
		c = b
		d = e
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[307])))
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[308])))
	eL = m.Env.PyDict_SetItem(m, b, eJ, eK)
	a = m.M
	if eL < 0 {
		c = b
		d = e
		goto a
	}
	Q = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[309])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[310])))
	eO = m.Env.PyDict_SetItem(m, b, eM, eN)
	a = m.M
	if eO < 0 {
		c = b
		d = e
		goto a
	}
	R = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[311])))
	eQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[312])))
	eR = m.Env.PyDict_SetItem(m, b, eP, eQ)
	a = m.M
	if eR < 0 {
		c = b
		d = e
		goto a
	}
	S = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[313])))
	eT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[312])))
	eU = m.Env.PyDict_SetItem(m, b, eS, eT)
	a = m.M
	if eU < 0 {
		c = b
		d = e
		goto a
	}
	T = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[314])))
	eW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[312])))
	eX = m.Env.PyDict_SetItem(m, b, eV, eW)
	a = m.M
	if eX < 0 {
		c = b
		d = e
		goto a
	}
	U = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[315])))
	eZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[316])))
	e0 = m.Env.PyDict_SetItem(m, b, eY, eZ)
	a = m.M
	if e0 < 0 {
		c = b
		d = e
		goto a
	}
	V = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[317])))
	e2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[318])))
	e3 = m.Env.PyDict_SetItem(m, b, e1, e2)
	a = m.M
	if e3 < 0 {
		c = b
		d = e
		goto a
	}
	W = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[319])))
	e5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[320])))
	e6 = m.Env.PyDict_SetItem(m, b, e4, e5)
	a = m.M
	if e6 < 0 {
		c = b
		d = e
		goto a
	}
	X = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[321])))
	e8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[322])))
	e9 = m.Env.PyDict_SetItem(m, b, e7, e8)
	a = m.M
	if e9 < 0 {
		c = b
		d = e
		goto a
	}
	Y = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[323])))
	fb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[322])))
	fc = m.Env.PyDict_SetItem(m, b, fa, fb)
	a = m.M
	if fc < 0 {
		c = b
		d = e
		goto a
	}
	Z = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[324])))
	fe = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[322])))
	ff = m.Env.PyDict_SetItem(m, b, fd, fe)
	a = m.M
	if ff < 0 {
		c = b
		d = e
		goto a
	}
	aa = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[325])))
	fh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[322])))
	fi = m.Env.PyDict_SetItem(m, b, fg, fh)
	a = m.M
	if fi < 0 {
		c = b
		d = e
		goto a
	}
	ab = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[326])))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[322])))
	fl = m.Env.PyDict_SetItem(m, b, fj, fk)
	a = m.M
	if fl < 0 {
		c = b
		d = e
		goto a
	}
	ac = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[327])))
	fn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[328])))
	fo = m.Env.PyDict_SetItem(m, b, fm, fn)
	a = m.M
	if fo < 0 {
		c = b
		d = e
		goto a
	}
	ad = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[329])))
	fq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[330])))
	fr = m.Env.PyDict_SetItem(m, b, fp, fq)
	a = m.M
	if fr < 0 {
		c = b
		d = e
		goto a
	}
	ae = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[331])))
	ft = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[332])))
	fu = m.Env.PyDict_SetItem(m, b, fs, ft)
	a = m.M
	if fu < 0 {
		c = b
		d = e
		goto a
	}
	af = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[333])))
	fw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[332])))
	fx = m.Env.PyDict_SetItem(m, b, fv, fw)
	a = m.M
	if fx < 0 {
		c = b
		d = e
		goto a
	}
	ag = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[334])))
	fz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[335])))
	fA = m.Env.PyDict_SetItem(m, b, fy, fz)
	a = m.M
	if fA < 0 {
		c = b
		d = e
		goto a
	}
	ah = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[336])))
	fC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[337])))
	fD = m.Env.PyDict_SetItem(m, b, fB, fC)
	a = m.M
	if fD < 0 {
		c = b
		d = e
		goto a
	}
	ai = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[338])))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[337])))
	fG = m.Env.PyDict_SetItem(m, b, fE, fF)
	a = m.M
	if fG < 0 {
		c = b
		d = e
		goto a
	}
	aj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[339])))
	fI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[340])))
	fJ = m.Env.PyDict_SetItem(m, b, fH, fI)
	a = m.M
	if fJ < 0 {
		c = b
		d = e
		goto a
	}
	ak = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[341])))
	fL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[342])))
	fM = m.Env.PyDict_SetItem(m, b, fK, fL)
	a = m.M
	if fM < 0 {
		c = b
		d = e
		goto a
	}
	al = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[343])))
	fO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[344])))
	fP = m.Env.PyDict_SetItem(m, b, fN, fO)
	a = m.M
	if fP < 0 {
		c = b
		d = e
		goto a
	}
	am = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[345])))
	fR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[344])))
	fS = m.Env.PyDict_SetItem(m, b, fQ, fR)
	a = m.M
	if fS < 0 {
		c = b
		d = e
		goto a
	}
	an = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[346])))
	fU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[347])))
	fV = m.Env.PyDict_SetItem(m, b, fT, fU)
	a = m.M
	if fV < 0 {
		c = b
		d = e
		goto a
	}
	ao = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[348])))
	fX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[349])))
	fY = m.Env.PyDict_SetItem(m, b, fW, fX)
	a = m.M
	if fY < 0 {
		c = b
		d = e
		goto a
	}
	ap = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[350])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[351])))
	f1 = m.Env.PyDict_SetItem(m, b, fZ, f0)
	a = m.M
	if f1 < 0 {
		c = b
		d = e
		goto a
	}
	aq = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[352])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[351])))
	f4 = m.Env.PyDict_SetItem(m, b, f2, f3)
	a = m.M
	if f4 < 0 {
		c = b
		d = e
		goto a
	}
	ar = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[353])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[354])))
	f7 = m.Env.PyDict_SetItem(m, b, f5, f6)
	a = m.M
	if f7 < 0 {
		c = b
		d = e
		goto a
	}
	as = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[355])))
	f9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[354])))
	ga = m.Env.PyDict_SetItem(m, b, f8, f9)
	a = m.M
	if ga < 0 {
		c = b
		d = e
		goto a
	}
	at = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[356])))
	gc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[357])))
	gd = m.Env.PyDict_SetItem(m, b, gb, gc)
	a = m.M
	if gd < 0 {
		c = b
		d = e
		goto a
	}
	au = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[358])))
	gf = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[359])))
	gg = m.Env.PyDict_SetItem(m, b, ge, gf)
	a = m.M
	if gg < 0 {
		c = b
		d = e
		goto a
	}
	av = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[360])))
	gi = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[359])))
	gj = m.Env.PyDict_SetItem(m, b, gh, gi)
	a = m.M
	if gj < 0 {
		c = b
		d = e
		goto a
	}
	aw = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[361])))
	gl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[362])))
	gm = m.Env.PyDict_SetItem(m, b, gk, gl)
	a = m.M
	if gm < 0 {
		c = b
		d = e
		goto a
	}
	ax = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[363])))
	gp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[364])))
	gq = m.Env.PyDict_SetItem(m, b, gn, gp)
	a = m.M
	if gq < 0 {
		c = b
		d = e
		goto a
	}
	ay = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[365])))
	gs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[366])))
	gt = m.Env.PyDict_SetItem(m, b, gr, gs)
	a = m.M
	if gt < 0 {
		c = b
		d = e
		goto a
	}
	az = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[367])))
	gv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[368])))
	gw = m.Env.PyDict_SetItem(m, b, gu, gv)
	a = m.M
	if gw < 0 {
		c = b
		d = e
		goto a
	}
	aA = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[369])))
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[368])))
	gz = m.Env.PyDict_SetItem(m, b, gx, gy)
	a = m.M
	if gz < 0 {
		c = b
		d = e
		goto a
	}
	aB = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[370])))
	gB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[368])))
	gC = m.Env.PyDict_SetItem(m, b, gA, gB)
	a = m.M
	if gC < 0 {
		c = b
		d = e
		goto a
	}
	aC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[371])))
	gE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[368])))
	gF = m.Env.PyDict_SetItem(m, b, gD, gE)
	a = m.M
	if gF < 0 {
		c = b
		d = e
		goto a
	}
	aD = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[372])))
	gH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[368])))
	gI = m.Env.PyDict_SetItem(m, b, gG, gH)
	a = m.M
	if gI < 0 {
		c = b
		d = e
		goto a
	}
	aE = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[373])))
	gK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[374])))
	gL = m.Env.PyDict_SetItem(m, b, gJ, gK)
	a = m.M
	if gL < 0 {
		c = b
		d = e
		goto a
	}
	aF = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[375])))
	gN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[376])))
	gO = m.Env.PyDict_SetItem(m, b, gM, gN)
	a = m.M
	if gO < 0 {
		c = b
		d = e
		goto a
	}
	aG = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[377])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[378])))
	gR = m.Env.PyDict_SetItem(m, b, gP, gQ)
	a = m.M
	if gR < 0 {
		c = b
		d = e
		goto a
	}
	aH = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[379])))
	gT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[380])))
	gU = m.Env.PyDict_SetItem(m, b, gS, gT)
	a = m.M
	if gU < 0 {
		c = b
		d = e
		goto a
	}
	aI = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[381])))
	gW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[382])))
	gX = m.Env.PyDict_SetItem(m, b, gV, gW)
	a = m.M
	if gX < 0 {
		c = b
		d = e
		goto a
	}
	aJ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[383])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[384])))
	g0 = m.Env.PyDict_SetItem(m, b, gY, gZ)
	a = m.M
	if g0 < 0 {
		c = b
		d = e
		goto a
	}
	aK = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[385])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[386])))
	g3 = m.Env.PyDict_SetItem(m, b, g1, g2)
	a = m.M
	if g3 < 0 {
		c = b
		d = e
		goto a
	}
	aL = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[387])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[388])))
	g6 = m.Env.PyDict_SetItem(m, b, g4, g5)
	a = m.M
	if g6 < 0 {
		c = b
		d = e
		goto a
	}
	aM = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[389])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[390])))
	g9 = m.Env.PyDict_SetItem(m, b, g7, g8)
	a = m.M
	if g9 < 0 {
		c = b
		d = e
		goto a
	}
	aN = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[391])))
	hb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[390])))
	hc = m.Env.PyDict_SetItem(m, b, ha, hb)
	a = m.M
	if hc < 0 {
		c = b
		d = e
		goto a
	}
	aO = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[392])))
	he = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[393])))
	hf = m.Env.PyDict_SetItem(m, b, hd, he)
	a = m.M
	if hf < 0 {
		c = b
		d = e
		goto a
	}
	aP = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[394])))
	hh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[395])))
	hi = m.Env.PyDict_SetItem(m, b, hg, hh)
	a = m.M
	if hi < 0 {
		c = b
		d = e
		goto a
	}
	aQ = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[396])))
	hk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[397])))
	hl = m.Env.PyDict_SetItem(m, b, hj, hk)
	a = m.M
	if hl < 0 {
		c = b
		d = e
		goto a
	}
	aR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[398])))
	hn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[399])))
	ho = m.Env.PyDict_SetItem(m, b, hm, hn)
	a = m.M
	if ho < 0 {
		c = b
		d = e
		goto a
	}
	aS = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[400])))
	hq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[401])))
	hr = m.Env.PyDict_SetItem(m, b, hp, hq)
	a = m.M
	if hr < 0 {
		c = b
		d = e
		goto a
	}
	aT = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[402])))
	ht = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[403])))
	hu = m.Env.PyDict_SetItem(m, b, hs, ht)
	a = m.M
	if hu < 0 {
		c = b
		d = e
		goto a
	}
	aU = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[404])))
	hw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[405])))
	hx = m.Env.PyDict_SetItem(m, b, hv, hw)
	a = m.M
	if hx < 0 {
		c = b
		d = e
		goto a
	}
	aV = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[406])))
	hz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[407])))
	hA = m.Env.PyDict_SetItem(m, b, hy, hz)
	a = m.M
	if hA < 0 {
		c = b
		d = e
		goto a
	}
	aW = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[408])))
	hC = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[409])))
	hD = m.Env.PyDict_SetItem(m, b, hB, hC)
	a = m.M
	if hD < 0 {
		c = b
		d = e
		goto a
	}
	aX = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[410])))
	hF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[411])))
	hG = m.Env.PyDict_SetItem(m, b, hE, hF)
	a = m.M
	if hG < 0 {
		c = b
		d = e
		goto a
	}
	aY = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[412])))
	hI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[413])))
	hJ = m.Env.PyDict_SetItem(m, b, hH, hI)
	a = m.M
	if hJ < 0 {
		c = b
		d = e
		goto a
	}
	aZ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[414])))
	hL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[415])))
	hM = m.Env.PyDict_SetItem(m, b, hK, hL)
	a = m.M
	if hM < 0 {
		c = b
		d = e
		goto a
	}
	a0 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[416])))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[417])))
	hP = m.Env.PyDict_SetItem(m, b, hN, hO)
	a = m.M
	if hP < 0 {
		c = b
		d = e
		goto a
	}
	a1 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[418])))
	hR = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[417])))
	hS = m.Env.PyDict_SetItem(m, b, hQ, hR)
	a = m.M
	if hS < 0 {
		c = b
		d = e
		goto a
	}
	a2 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[419])))
	hU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[420])))
	hV = m.Env.PyDict_SetItem(m, b, hT, hU)
	a = m.M
	if hV < 0 {
		c = b
		d = e
		goto a
	}
	a3 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[421])))
	hX = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[422])))
	hY = m.Env.PyDict_SetItem(m, b, hW, hX)
	a = m.M
	if hY < 0 {
		c = b
		d = e
		goto a
	}
	a4 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[423])))
	h0 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[420])))
	h1 = m.Env.PyDict_SetItem(m, b, hZ, h0)
	a = m.M
	if h1 < 0 {
		c = b
		d = e
		goto a
	}
	a5 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[424])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[425])))
	h4 = m.Env.PyDict_SetItem(m, b, h2, h3)
	a = m.M
	if h4 < 0 {
		c = b
		d = e
		goto a
	}
	a6 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[426])))
	h6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[427])))
	h7 = m.Env.PyDict_SetItem(m, b, h5, h6)
	a = m.M
	if h7 < 0 {
		c = b
		d = e
		goto a
	}
	a7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[428])))
	h9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[427])))
	ia = m.Env.PyDict_SetItem(m, b, h8, h9)
	a = m.M
	if ia < 0 {
		c = b
		d = e
		goto a
	}
	a8 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[429])))
	ic = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[430])))
	id = m.Env.PyDict_SetItem(m, b, ib, ic)
	a = m.M
	if id < 0 {
		c = b
		d = e
		goto a
	}
	a9 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[431])))
	ig = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[432])))
	ih = m.Env.PyDict_SetItem(m, b, ie, ig)
	a = m.M
	if ih < 0 {
		c = b
		d = e
		goto a
	}
	ba = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[433])))
	ij = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[434])))
	ik = m.Env.PyDict_SetItem(m, b, ii, ij)
	a = m.M
	if ik < 0 {
		c = b
		d = e
		goto a
	}
	bb = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[435])))
	im = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[436])))
	in = m.Env.PyDict_SetItem(m, b, il, im)
	a = m.M
	if in < 0 {
		c = b
		d = e
		goto a
	}
	bc = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[437])))
	ip = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[438])))
	iq = m.Env.PyDict_SetItem(m, b, io, ip)
	a = m.M
	if iq < 0 {
		c = b
		d = e
		goto a
	}
	bd = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[439])))
	is = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[440])))
	it = m.Env.PyDict_SetItem(m, b, ir, is)
	a = m.M
	if it < 0 {
		c = b
		d = e
		goto a
	}
	be = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[441])))
	iv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[442])))
	iw = m.Env.PyDict_SetItem(m, b, iu, iv)
	a = m.M
	if iw < 0 {
		c = b
		d = e
		goto a
	}
	bf = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[443])))
	iy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[444])))
	iz = m.Env.PyDict_SetItem(m, b, ix, iy)
	a = m.M
	if iz < 0 {
		c = b
		d = e
		goto a
	}
	bg = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[445])))
	iB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[446])))
	iC = m.Env.PyDict_SetItem(m, b, iA, iB)
	a = m.M
	if iC < 0 {
		c = b
		d = e
		goto a
	}
	bh = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[447])))
	iE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[448])))
	iF = m.Env.PyDict_SetItem(m, b, iD, iE)
	a = m.M
	if iF < 0 {
		c = b
		d = e
		goto a
	}
	bi = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[449])))
	iH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[448])))
	iI = m.Env.PyDict_SetItem(m, b, iG, iH)
	a = m.M
	if iI < 0 {
		c = b
		d = e
		goto a
	}
	bj = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[450])))
	iK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[448])))
	iL = m.Env.PyDict_SetItem(m, b, iJ, iK)
	a = m.M
	if iL < 0 {
		c = b
		d = e
		goto a
	}
	bk = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[451])))
	iN = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[452])))
	iO = m.Env.PyDict_SetItem(m, b, iM, iN)
	a = m.M
	if iO < 0 {
		c = b
		d = e
		goto a
	}
	bl = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[453])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[454])))
	iR = m.Env.PyDict_SetItem(m, b, iP, iQ)
	a = m.M
	if iR < 0 {
		c = b
		d = e
		goto a
	}
	bm = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[455])))
	iT = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[456])))
	iU = m.Env.PyDict_SetItem(m, b, iS, iT)
	a = m.M
	if iU < 0 {
		c = b
		d = e
		goto a
	}
	bn = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[457])))
	iW = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[458])))
	iX = m.Env.PyDict_SetItem(m, b, iV, iW)
	a = m.M
	if iX < 0 {
		c = b
		d = e
		goto a
	}
	bo = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[459])))
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[460])))
	i0 = m.Env.PyDict_SetItem(m, b, iY, iZ)
	a = m.M
	if i0 < 0 {
		c = b
		d = e
		goto a
	}
	bp = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[461])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[462])))
	i3 = m.Env.PyDict_SetItem(m, b, i1, i2)
	a = m.M
	if i3 < 0 {
		c = b
		d = e
		goto a
	}
	bq = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[463])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[462])))
	i6 = m.Env.PyDict_SetItem(m, b, i4, i5)
	a = m.M
	if i6 < 0 {
		c = b
		d = e
		goto a
	}
	br = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[464])))
	i8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[462])))
	i9 = m.Env.PyDict_SetItem(m, b, i7, i8)
	a = m.M
	if i9 < 0 {
		c = b
		d = e
		goto a
	}
	bs = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[465])))
	jb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[462])))
	jc = m.Env.PyDict_SetItem(m, b, ja, jb)
	a = m.M
	if jc < 0 {
		c = b
		d = e
		goto a
	}
	bt = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[466])))
	je = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[467])))
	jf = m.Env.PyDict_SetItem(m, b, jd, je)
	a = m.M
	if jf < 0 {
		c = b
		d = e
		goto a
	}
	bu = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[468])))
	jh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[467])))
	ji = m.Env.PyDict_SetItem(m, b, jg, jh)
	a = m.M
	if ji < 0 {
		c = b
		d = e
		goto a
	}
	bv = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[469])))
	jk = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[470])))
	jl = m.Env.PyDict_SetItem(m, b, jj, jk)
	a = m.M
	if jl < 0 {
		c = b
		d = e
		goto a
	}
	bw = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[471])))
	jn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[472])))
	jo = m.Env.PyDict_SetItem(m, b, jm, jn)
	a = m.M
	if jo < 0 {
		c = b
		d = e
		goto a
	}
	bx = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[473])))
	jq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[472])))
	jr = m.Env.PyDict_SetItem(m, b, jp, jq)
	a = m.M
	if jr < 0 {
		c = b
		d = e
		goto a
	}
	by = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[474])))
	jt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[475])))
	ju = m.Env.PyDict_SetItem(m, b, js, jt)
	a = m.M
	if ju < 0 {
		c = b
		d = e
		goto a
	}
	bz = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[476])))
	jw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[475])))
	jx = m.Env.PyDict_SetItem(m, b, jv, jw)
	a = m.M
	if jx < 0 {
		c = b
		d = e
		goto a
	}
	bA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[477])))
	jz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[478])))
	jA = m.Env.PyDict_SetItem(m, b, jy, jz)
	a = m.M
	if jA < 0 {
		c = b
		d = e
		goto a
	}
	bB = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[479])))
	jC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[478])))
	jD = m.Env.PyDict_SetItem(m, b, jB, jC)
	a = m.M
	if jD < 0 {
		c = b
		d = e
		goto a
	}
	bC = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[480])))
	jF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[478])))
	jG = m.Env.PyDict_SetItem(m, b, jE, jF)
	a = m.M
	if jG < 0 {
		c = b
		d = e
		goto a
	}
	bD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[481])))
	jI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[478])))
	jJ = m.Env.PyDict_SetItem(m, b, jH, jI)
	a = m.M
	if jJ < 0 {
		c = b
		d = e
		goto a
	}
	bE = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[482])))
	jL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[483])))
	jM = m.Env.PyDict_SetItem(m, b, jK, jL)
	a = m.M
	if jM < 0 {
		c = b
		d = e
		goto a
	}
	bF = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[484])))
	jO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[483])))
	jP = m.Env.PyDict_SetItem(m, b, jN, jO)
	a = m.M
	if jP < 0 {
		c = b
		d = e
		goto a
	}
	bG = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[485])))
	jR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[486])))
	jS = m.Env.PyDict_SetItem(m, b, jQ, jR)
	a = m.M
	if jS < 0 {
		c = b
		d = e
		goto a
	}
	bH = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[487])))
	jU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[488])))
	jV = m.Env.PyDict_SetItem(m, b, jT, jU)
	a = m.M
	if jV < 0 {
		c = b
		d = e
		goto a
	}
	bI = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[489])))
	jX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[490])))
	jY = m.Env.PyDict_SetItem(m, b, jW, jX)
	a = m.M
	if jY < 0 {
		c = b
		d = e
		goto a
	}
	bJ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[491])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[492])))
	j1 = m.Env.PyDict_SetItem(m, b, jZ, j0)
	a = m.M
	if j1 < 0 {
		c = b
		d = e
		goto a
	}
	bK = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[493])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[492])))
	j4 = m.Env.PyDict_SetItem(m, b, j2, j3)
	a = m.M
	if j4 < 0 {
		c = b
		d = e
		goto a
	}
	bL = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[494])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[495])))
	j7 = m.Env.PyDict_SetItem(m, b, j5, j6)
	a = m.M
	if j7 < 0 {
		c = b
		d = e
		goto a
	}
	bM = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[496])))
	j9 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[497])))
	ka = m.Env.PyDict_SetItem(m, b, j8, j9)
	a = m.M
	if ka < 0 {
		c = b
		d = e
		goto a
	}
	bN = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[498])))
	kc = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[499])))
	kd = m.Env.PyDict_SetItem(m, b, kb, kc)
	a = m.M
	if kd < 0 {
		c = b
		d = e
		goto a
	}
	bO = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[500])))
	kf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[499])))
	kg = m.Env.PyDict_SetItem(m, b, ke, kf)
	a = m.M
	if kg < 0 {
		c = b
		d = e
		goto a
	}
	bP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[501])))
	ki = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[499])))
	kj = m.Env.PyDict_SetItem(m, b, kh, ki)
	a = m.M
	if kj < 0 {
		c = b
		d = e
		goto a
	}
	bQ = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[502])))
	kl = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[503])))
	km = m.Env.PyDict_SetItem(m, b, kk, kl)
	a = m.M
	if km < 0 {
		c = b
		d = e
		goto a
	}
	bR = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[504])))
	ko = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[505])))
	kp = m.Env.PyDict_SetItem(m, b, kn, ko)
	a = m.M
	if kp < 0 {
		c = b
		d = e
		goto a
	}
	bS = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[506])))
	kr = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[507])))
	ks = m.Env.PyDict_SetItem(m, b, kq, kr)
	a = m.M
	if ks < 0 {
		c = b
		d = e
		goto a
	}
	bT = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[508])))
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[509])))
	kv = m.Env.PyDict_SetItem(m, b, kt, ku)
	a = m.M
	if kv < 0 {
		c = b
		d = e
		goto a
	}
	bU = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[510])))
	kx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[511])))
	ky = m.Env.PyDict_SetItem(m, b, kw, kx)
	a = m.M
	if ky < 0 {
		c = b
		d = e
		goto a
	}
	bV = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[512])))
	kA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[513])))
	kB = m.Env.PyDict_SetItem(m, b, kz, kA)
	a = m.M
	if kB < 0 {
		c = b
		d = e
		goto a
	}
	bW = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[514])))
	kD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[515])))
	kE = m.Env.PyDict_SetItem(m, b, kC, kD)
	a = m.M
	if kE < 0 {
		c = b
		d = e
		goto a
	}
	bX = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[516])))
	kG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[517])))
	kH = m.Env.PyDict_SetItem(m, b, kF, kG)
	a = m.M
	if kH < 0 {
		c = b
		d = e
		goto a
	}
	bY = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[518])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[519])))
	kK = m.Env.PyDict_SetItem(m, b, kI, kJ)
	a = m.M
	if kK < 0 {
		c = b
		d = e
		goto a
	}
	bZ = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[520])))
	kM = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[521])))
	kN = m.Env.PyDict_SetItem(m, b, kL, kM)
	a = m.M
	if kN < 0 {
		c = b
		d = e
		goto a
	}
	b0 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[522])))
	kP = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[523])))
	kQ = m.Env.PyDict_SetItem(m, b, kO, kP)
	a = m.M
	if kQ < 0 {
		c = b
		d = e
		goto a
	}
	b1 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[524])))
	kS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[525])))
	kT = m.Env.PyDict_SetItem(m, b, kR, kS)
	a = m.M
	if kT < 0 {
		c = b
		d = e
		goto a
	}
	b2 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[526])))
	kV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[527])))
	kW = m.Env.PyDict_SetItem(m, b, kU, kV)
	a = m.M
	if kW < 0 {
		c = b
		d = e
		goto a
	}
	b3 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[528])))
	kY = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[529])))
	kZ = m.Env.PyDict_SetItem(m, b, kX, kY)
	a = m.M
	if kZ < 0 {
		c = b
		d = e
		goto a
	}
	b4 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[530])))
	k1 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[531])))
	k2 = m.Env.PyDict_SetItem(m, b, k0, k1)
	a = m.M
	if k2 < 0 {
		c = b
		d = e
		goto a
	}
	b5 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[532])))
	k4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[533])))
	k5 = m.Env.PyDict_SetItem(m, b, k3, k4)
	a = m.M
	if k5 < 0 {
		c = b
		d = e
		goto a
	}
	b6 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[534])))
	k7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[535])))
	k8 = m.Env.PyDict_SetItem(m, b, k6, k7)
	a = m.M
	if k8 < 0 {
		c = b
		d = e
		goto a
	}
	b7 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[536])))
	la = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[537])))
	lb = m.Env.PyDict_SetItem(m, b, k9, la)
	a = m.M
	if lb < 0 {
		c = b
		d = e
		goto a
	}
	b8 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[538])))
	ld = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[539])))
	le = m.Env.PyDict_SetItem(m, b, lc, ld)
	a = m.M
	if le < 0 {
		c = b
		d = e
		goto a
	}
	b9 = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[540])))
	lg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[541])))
	lh = m.Env.PyDict_SetItem(m, b, lf, lg)
	a = m.M
	if lh < 0 {
		c = b
		d = e
		goto a
	}
	ca = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[542])))
	lj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[541])))
	lk = m.Env.PyDict_SetItem(m, b, li, lj)
	a = m.M
	if lk < 0 {
		c = b
		d = e
		goto a
	}
	cb = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[543])))
	lm = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[541])))
	ln = m.Env.PyDict_SetItem(m, b, ll, lm)
	a = m.M
	if ln < 0 {
		c = b
		d = e
		goto a
	}
	cc = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[544])))
	lp = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[545])))
	lq = m.Env.PyDict_SetItem(m, b, lo, lp)
	a = m.M
	if lq < 0 {
		c = b
		d = e
		goto a
	}
	cd = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[546])))
	ls = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[547])))
	lt = m.Env.PyDict_SetItem(m, b, lr, ls)
	a = m.M
	if lt < 0 {
		c = b
		d = e
		goto a
	}
	ce = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[548])))
	lv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[549])))
	lw = m.Env.PyDict_SetItem(m, b, lu, lv)
	a = m.M
	if lw < 0 {
		c = b
		d = e
		goto a
	}
	cf = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[550])))
	ly = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[551])))
	lz = m.Env.PyDict_SetItem(m, b, lx, ly)
	a = m.M
	if lz < 0 {
		c = b
		d = e
		goto a
	}
	cg = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[552])))
	lB = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[553])))
	lC = m.Env.PyDict_SetItem(m, b, lA, lB)
	a = m.M
	if lC < 0 {
		c = b
		d = e
		goto a
	}
	ch = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[554])))
	lE = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[555])))
	lF = m.Env.PyDict_SetItem(m, b, lD, lE)
	a = m.M
	if lF < 0 {
		c = b
		d = e
		goto a
	}
	ci = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[556])))
	lH = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[557])))
	lI = m.Env.PyDict_SetItem(m, b, lG, lH)
	a = m.M
	if lI < 0 {
		c = b
		d = e
		goto a
	}
	cj = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[558])))
	lK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[559])))
	lL = m.Env.PyDict_SetItem(m, b, lJ, lK)
	a = m.M
	if lL < 0 {
		c = b
		d = e
		goto a
	}
	ck = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[560])))
	lN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[561])))
	lO = m.Env.PyDict_SetItem(m, b, lM, lN)
	a = m.M
	if lO < 0 {
		c = b
		d = e
		goto a
	}
	cl = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[562])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[561])))
	lR = m.Env.PyDict_SetItem(m, b, lP, lQ)
	a = m.M
	if lR < 0 {
		c = b
		d = e
		goto a
	}
	cm = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[563])))
	lT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[564])))
	lU = m.Env.PyDict_SetItem(m, b, lS, lT)
	a = m.M
	if lU < 0 {
		c = b
		d = e
		goto a
	}
	cn = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[565])))
	lW = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[566])))
	lX = m.Env.PyDict_SetItem(m, b, lV, lW)
	a = m.M
	if lX < 0 {
		c = b
		d = e
		goto a
	}
	co = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[567])))
	lZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[568])))
	l0 = m.Env.PyDict_SetItem(m, b, lY, lZ)
	a = m.M
	if l0 < 0 {
		c = b
		d = e
		goto a
	}
	cp = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[569])))
	l2 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[570])))
	l3 = m.Env.PyDict_SetItem(m, b, l1, l2)
	a = m.M
	if l3 < 0 {
		c = b
		d = e
		goto a
	}
	cq = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[571])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[572])))
	l6 = m.Env.PyDict_SetItem(m, b, l4, l5)
	a = m.M
	if l6 < 0 {
		c = b
		d = e
		goto a
	}
	cr = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[573])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[574])))
	l9 = m.Env.PyDict_SetItem(m, b, l7, l8)
	a = m.M
	if l9 < 0 {
		c = b
		d = e
		goto a
	}
	cs = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[575])))
	mb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[576])))
	mc = m.Env.PyDict_SetItem(m, b, ma, mb)
	a = m.M
	if mc < 0 {
		c = b
		d = e
		goto a
	}
	ct = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[577])))
	me = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[578])))
	mf = m.Env.PyDict_SetItem(m, b, md, me)
	a = m.M
	if mf < 0 {
		c = b
		d = e
		goto a
	}
	cu = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[579])))
	mh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[580])))
	mi = m.Env.PyDict_SetItem(m, b, mg, mh)
	a = m.M
	if mi < 0 {
		c = b
		d = e
		goto a
	}
	cv = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[581])))
	mk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[582])))
	ml = m.Env.PyDict_SetItem(m, b, mj, mk)
	a = m.M
	if ml < 0 {
		c = b
		d = e
		goto a
	}
	cw = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[583])))
	mn = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[584])))
	mo = m.Env.PyDict_SetItem(m, b, mm, mn)
	a = m.M
	if mo < 0 {
		c = b
		d = e
		goto a
	}
	cx = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[585])))
	mq = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[586])))
	mr = m.Env.PyDict_SetItem(m, b, mp, mq)
	a = m.M
	if mr < 0 {
		c = b
		d = e
		goto a
	}
	cy = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[587])))
	mt = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[588])))
	mu = m.Env.PyDict_SetItem(m, b, ms, mt)
	a = m.M
	if mu < 0 {
		c = b
		d = e
		goto a
	}
	cz = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[589])))
	mw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[590])))
	mx = m.Env.PyDict_SetItem(m, b, mv, mw)
	a = m.M
	if mx < 0 {
		c = b
		d = e
		goto a
	}
	cA = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[591])))
	mz = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[590])))
	mA = m.Env.PyDict_SetItem(m, b, my, mz)
	a = m.M
	if mA < 0 {
		c = b
		d = e
		goto a
	}
	cB = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[592])))
	mC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[590])))
	mD = m.Env.PyDict_SetItem(m, b, mB, mC)
	a = m.M
	if mD < 0 {
		c = b
		d = e
		goto a
	}
	cC = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[593])))
	mF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[590])))
	mG = m.Env.PyDict_SetItem(m, b, mE, mF)
	a = m.M
	if mG < 0 {
		c = b
		d = e
		goto a
	}
	cD = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[594])))
	mI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[595])))
	mJ = m.Env.PyDict_SetItem(m, b, mH, mI)
	a = m.M
	if mJ < 0 {
		c = b
		d = e
		goto a
	}
	cE = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[596])))
	mL = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[597])))
	mM = m.Env.PyDict_SetItem(m, b, mK, mL)
	a = m.M
	if mM < 0 {
		c = b
		d = e
		goto a
	}
	cF = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[598])))
	mO = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[599])))
	mP = m.Env.PyDict_SetItem(m, b, mN, mO)
	a = m.M
	if mP < 0 {
		c = b
		d = e
		goto a
	}
	cG = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[600])))
	mR = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[601])))
	mS = m.Env.PyDict_SetItem(m, b, mQ, mR)
	a = m.M
	if mS < 0 {
		c = b
		d = e
		goto a
	}
	cH = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[602])))
	mU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[603])))
	mV = m.Env.PyDict_SetItem(m, b, mT, mU)
	a = m.M
	if mV < 0 {
		c = b
		d = e
		goto a
	}
	cI = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[604])))
	mX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[605])))
	mY = m.Env.PyDict_SetItem(m, b, mW, mX)
	a = m.M
	if mY < 0 {
		c = b
		d = e
		goto a
	}
	cJ = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[606])))
	m0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[605])))
	m1 = m.Env.PyDict_SetItem(m, b, mZ, m0)
	a = m.M
	if m1 < 0 {
		c = b
		d = e
		goto a
	}
	cK = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[607])))
	m3 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[608])))
	m4 = m.Env.PyDict_SetItem(m, b, m2, m3)
	a = m.M
	if m4 < 0 {
		c = b
		d = e
		goto a
	}
	cL = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[609])))
	m6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[608])))
	m7 = m.Env.PyDict_SetItem(m, b, m5, m6)
	a = m.M
	if m7 < 0 {
		c = b
		d = e
		goto a
	}
	cM = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[610])))
	m9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[611])))
	na = m.Env.PyDict_SetItem(m, b, m8, m9)
	a = m.M
	if na < 0 {
		c = b
		d = e
		goto a
	}
	cN = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[612])))
	nc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[613])))
	nd = m.Env.PyDict_SetItem(m, b, nb, nc)
	a = m.M
	if nd < 0 {
		c = b
		d = e
		goto a
	}
	cO = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[614])))
	nf = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[613])))
	ng = m.Env.PyDict_SetItem(m, b, ne, nf)
	a = m.M
	if ng < 0 {
		c = b
		d = e
		goto a
	}
	cP = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[615])))
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[613])))
	nj = m.Env.PyDict_SetItem(m, b, nh, ni)
	a = m.M
	if nj < 0 {
		c = b
		d = e
		goto a
	}
	cQ = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[616])))
	nl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[613])))
	nm = m.Env.PyDict_SetItem(m, b, nk, nl)
	a = m.M
	if nm < 0 {
		c = b
		d = e
		goto a
	}
	cR = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[617])))
	no = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[613])))
	np = m.Env.PyDict_SetItem(m, b, nn, no)
	a = m.M
	if np < 0 {
		c = b
		d = e
		goto a
	}
	cS = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[618])))
	nr = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[613])))
	ns = m.Env.PyDict_SetItem(m, b, nq, nr)
	a = m.M
	if ns < 0 {
		c = b
		d = e
		goto a
	}
	cT = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[619])))
	nu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[613])))
	nv = m.Env.PyDict_SetItem(m, b, nt, nu)
	a = m.M
	if nv < 0 {
		c = b
		d = e
		goto a
	}
	cU = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[620])))
	nx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[621])))
	ny = m.Env.PyDict_SetItem(m, b, nw, nx)
	a = m.M
	if ny < 0 {
		c = b
		d = e
		goto a
	}
	cV = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[622])))
	nA = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[623])))
	nB = m.Env.PyDict_SetItem(m, b, nz, nA)
	a = m.M
	if nB < 0 {
		c = b
		d = e
		goto a
	}
	cW = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[624])))
	nD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[625])))
	nE = m.Env.PyDict_SetItem(m, b, nC, nD)
	a = m.M
	if nE < 0 {
		c = b
		d = e
		goto a
	}
	cX = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[626])))
	nG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[627])))
	nH = m.Env.PyDict_SetItem(m, b, nF, nG)
	a = m.M
	if nH < 0 {
		c = b
		d = e
		goto a
	}
	cY = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[628])))
	nJ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[629])))
	nK = m.Env.PyDict_SetItem(m, b, nI, nJ)
	a = m.M
	if nK < 0 {
		c = b
		d = e
		goto a
	}
	cZ = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[630])))
	nM = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[631])))
	nN = m.Env.PyDict_SetItem(m, b, nL, nM)
	a = m.M
	if nN < 0 {
		c = b
		d = e
		goto a
	}
	c0 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[632])))
	nP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[633])))
	nQ = m.Env.PyDict_SetItem(m, b, nO, nP)
	a = m.M
	if nQ < 0 {
		c = b
		d = e
		goto a
	}
	c1 = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[634])))
	nS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[633])))
	nT = m.Env.PyDict_SetItem(m, b, nR, nS)
	a = m.M
	if nT < 0 {
		c = b
		d = e
		goto a
	}
	c2 = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[635])))
	nV = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[636])))
	nW = m.Env.PyDict_SetItem(m, b, nU, nV)
	a = m.M
	if nW < 0 {
		c = b
		d = e
		goto a
	}
	c3 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[637])))
	nY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[638])))
	nZ = m.Env.PyDict_SetItem(m, b, nX, nY)
	a = m.M
	if nZ < 0 {
		c = b
		d = e
		goto a
	}
	c4 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[639])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[640])))
	n2 = m.Env.PyDict_SetItem(m, b, n0, n1)
	a = m.M
	if n2 < 0 {
		c = b
		d = e
		goto a
	}
	c5 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[641])))
	n4 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[642])))
	n5 = m.Env.PyDict_SetItem(m, b, n3, n4)
	a = m.M
	if n5 < 0 {
		c = b
		d = e
		goto a
	}
	c6 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[643])))
	n7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[644])))
	n8 = m.Env.PyDict_SetItem(m, b, n6, n7)
	a = m.M
	if n8 < 0 {
		c = b
		d = e
		goto a
	}
	c7 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[645])))
	oa = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[646])))
	ob = m.Env.PyDict_SetItem(m, b, n9, oa)
	a = m.M
	if ob < 0 {
		c = b
		d = e
		goto a
	}
	c8 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[647])))
	od = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[646])))
	oe = m.Env.PyDict_SetItem(m, b, oc, od)
	a = m.M
	if oe < 0 {
		c = b
		d = e
		goto a
	}
	c9 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[648])))
	og = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[646])))
	oh = m.Env.PyDict_SetItem(m, b, of, og)
	a = m.M
	if oh < 0 {
		c = b
		d = e
		goto a
	}
	da = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[649])))
	oj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[646])))
	ok = m.Env.PyDict_SetItem(m, b, oi, oj)
	a = m.M
	if ok < 0 {
		c = b
		d = e
		goto a
	}
	db = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[650])))
	om = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[646])))
	on = m.Env.PyDict_SetItem(m, b, ol, om)
	a = m.M
	if on < 0 {
		c = b
		d = e
		goto a
	}
	dc = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[651])))
	op = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[652])))
	oq = m.Env.PyDict_SetItem(m, b, oo, op)
	a = m.M
	if oq < 0 {
		c = b
		d = e
		goto a
	}
	dd = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[653])))
	os = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[654])))
	ot = m.Env.PyDict_SetItem(m, b, or, os)
	a = m.M
	if ot < 0 {
		c = b
		d = e
		goto a
	}
	de = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[655])))
	ov = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[654])))
	ow = m.Env.PyDict_SetItem(m, b, ou, ov)
	a = m.M
	if ow < 0 {
		c = b
		d = e
		goto a
	}
	df = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[656])))
	oy = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[657])))
	oz = m.Env.PyDict_SetItem(m, b, ox, oy)
	a = m.M
	if oz < 0 {
		c = b
		d = e
		goto a
	}
	dg = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[658])))
	oB = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[659])))
	oC = m.Env.PyDict_SetItem(m, b, oA, oB)
	a = m.M
	if oC < 0 {
		c = b
		d = e
		goto a
	}
	dh = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[660])))
	oE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[661])))
	oF = m.Env.PyDict_SetItem(m, b, oD, oE)
	a = m.M
	if oF < 0 {
		c = b
		d = e
		goto a
	}
	di = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[662])))
	oH = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[663])))
	oI = m.Env.PyDict_SetItem(m, b, oG, oH)
	a = m.M
	if oI < 0 {
		c = b
		d = e
		goto a
	}
	dj = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[664])))
	oK = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[665])))
	oL = m.Env.PyDict_SetItem(m, b, oJ, oK)
	a = m.M
	if oL < 0 {
		c = b
		d = e
		goto a
	}
	dk = 485
	dl = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[282])))
	oN = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[666])))
	oO = m.Env.PyDict_SetItem(m, oM, oN, b)
	a = m.M
	if oO < 0 {
		c = b
		d = dk
		goto a
	}
	dm = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[282])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[667])))
	oR = m.Env.PyDict_SetItem(m, oP, oQ, b)
	a = m.M
	if oR < 0 {
		c = b
		d = dk
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dn {
		goto e
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = do
	if do != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		j = 706
		goto b
	}
	i = 706
	dp = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[668])))
	oT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[669])))
	oU = m.Env.PyDict_SetItem(m, f, oS, oT)
	a = m.M
	if oU < 0 {
		c = f
		d = i
		goto a
	}
	dq = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[670])))
	oW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[671])))
	oX = m.Env.PyDict_SetItem(m, f, oV, oW)
	a = m.M
	if oX < 0 {
		c = f
		d = i
		goto a
	}
	dr = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[672])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[671])))
	o0 = m.Env.PyDict_SetItem(m, f, oY, oZ)
	a = m.M
	if o0 < 0 {
		c = f
		d = i
		goto a
	}
	ds = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[673])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[674])))
	o3 = m.Env.PyDict_SetItem(m, f, o1, o2)
	a = m.M
	if o3 < 0 {
		c = f
		d = i
		goto a
	}
	dt = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[675])))
	o5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[674])))
	o6 = m.Env.PyDict_SetItem(m, f, o4, o5)
	a = m.M
	if o6 < 0 {
		c = f
		d = i
		goto a
	}
	du = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[676])))
	o8 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[674])))
	o9 = m.Env.PyDict_SetItem(m, f, o7, o8)
	a = m.M
	if o9 < 0 {
		c = f
		d = i
		goto a
	}
	dv = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[677])))
	pb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[678])))
	pc = m.Env.PyDict_SetItem(m, f, pa, pb)
	a = m.M
	if pc < 0 {
		c = f
		d = i
		goto a
	}
	dw = 705
	dx = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[282])))
	pe = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[679])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, f)
	a = m.M
	if pf < 0 {
		c = f
		d = dw
		goto a
	}
	dy = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[282])))
	ph = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[680])))
	pi = m.Env.PyDict_SetItem(m, pg, ph, f)
	a = m.M
	if pi < 0 {
		c = f
		d = dw
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	dB = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		dH = dB
		goto h
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	return dD
}
func Fn12284(m *base.Module, l0 int32) int32 {
	a := m.M
	var fH, e, fI, bX, fJ, fK, fL, bY, bZ, aS, a9, b0, b1, b2, b3, b4 int32
	var b5, ba, fM, fN, fO, fP, bb, b6, bc, b7, fQ, b8, bd, fR, b9, fS int32
	var ca, cb, cc, cd, ce, cf, cg, be, l, ar, ch, ci, bf, fT, fU, V int32
	var aT, P, fV, fW, cj, ck, fX, cl, cm, bg, as, fY, fZ, bh, aU, bi int32
	var bj, aV, aW, bk, bl, aX, bm, f0, f1, cn, co, aY, f2, aZ, cp, cq int32
	var f3, cr, cs, bn, a0, ct, f4, cu, cv, bo, bp, cw, cx, cy, cz, cA int32
	var bq, br, bs, f5, f6, f7, cB, f8, cC, f9, cD, ga, cE, at, cF, cG int32
	var cH, cI, gb, gc, cJ, gd, ge, gf, gg, bt, gh, gi, gj, gk, bu, gl int32
	var gm, cK, gn, gp, gq, gr, gs, gt, cL, gu, W, gv, Q, cM, gw, cN int32
	var X, gx, gy, gz, cO, cP, cQ, cR, cS, gA, gB, R, cT, gC, cU, Y int32
	var gD, gE, gF, cV, cW, cX, cY, bv, gG, gH, gI, z, cZ, c0, a1, c1 int32
	var Z, gJ, gK, gL, c2, c3, aa, gM, gN, gO, c4, c5, c6, c7, c8, gP int32
	var gQ, S, c9, gR, da, ab, gS, gT, gU, db, dc, dd, de, a2, gV, gW int32
	var gX, gY, n, bw, df, dg, ac, dh, ad, gZ, g0, g1, di, dj, ae, g2 int32
	var g3, g4, dk, dl, af, g5, g6, g7, dm, dn, do, dp, dq, g8, g9, T int32
	var dr, ha, ds, ag, hb, hc, hd, dt, du, dv, dw, dx, he, hf, au, hg int32
	var hh, ah, dy, dz, dA, dB, hi, hj, hk, dC, dD, hl, hm, ai, hn, ho int32
	var av, aj, dE, dF, dG, dH, bx, dI, hp, hq, hr, dJ, dK, hs, ht, ak int32
	var hu, hv, U, dL, dM, hw, hx, al, dN, r, dO, dP, dQ, dR, hy, hz int32
	var dS, dT, dU, by, a3, bz, dV, I, dW, dX, hA, hB, hC, dY, dZ, hD int32
	var hE, am, hF, hG, hH, aw, hI, hJ, s, d0, d1, d2, d3, hK, hL, d4 int32
	var d5, d6, hM, bA, a4, d7, J, hN, hO, an, d8, d9, ea, eb, hP, hQ int32
	var hR, ec, ed, t, ee, bB, ef, hS, hT, hU, bC, eg, hV, hW, hX, ax int32
	var hY, hZ, h0, h1, A, h2, h3, bD, eh, ay, ei, h4, h5, h6, ej, ek int32
	var o, a5, el, h7, h8, h9, em, ia, ib, ic, en, id, ie, ig, az, ih int32
	var ii, ij, ik, B, il, im, bE, eo, aA, ep, eq, in, io, ip, er, es int32
	var k, et, aB, eu, iq, ir, is, ev, ew, it, iu, iv, ex, ey, iw, ix int32
	var iy, bF, ez, iz, iA, iB, aC, iC, iD, iE, iF, C, iG, iH, bG, eA int32
	var aD, eB, iI, iJ, iK, eC, eD, p, a6, eE, iL, iM, iN, eF, iO, iP int32
	var iQ, eG, iR, iS, iT, aE, iU, iV, iW, iX, D, iY, iZ, bH, eH, aF int32
	var eI, eJ, i0, i1, i2, eK, eL, u, eM, bI, eN, i3, i4, i5, bJ, eO int32
	var i6, i7, i8, aG, i9, ja, jb, jc, E, jd, je, bK, eP, aH, eQ, jf int32
	var jg, jh, eR, eS, v, bL, eT, ji, jj, jk, eU, jl, jm, jn, aI, jo int32
	var jp, jq, jr, F, js, jt, bM, eV, aJ, eW, eX, ju, jv, jw, eY, eZ int32
	var w, e0, bN, e1, jx, jy, jz, bO, e2, jA, jB, jC, aK, jD, jE, jF int32
	var jG, K, jH, aL, e3, jI, jJ, jK, e4, e5, x, bP, e6, jL, jM, jN int32
	var e7, jO, jP, jQ, aM, jR, jS, jT, jU, L, jV, aN, e8, e9, jW, jX int32
	var jY, fa, fb, y, fc, bQ, fd, jZ, j0, j1, bR, fe, j2, j3, j4, aO int32
	var j5, j6, j7, j8, N, j9, aP, ff, ka, kb, kc, fg, fh, q, a7, fi int32
	var kd, ke, kf, fj, kg, kh, ki, fk, kj, kk, kl, aQ, km, kn, ko, kp int32
	var O, kq, aR, fl, fm, kr, ks, kt, fn, fo, ao, fp, fq, ku, kv, kw int32
	var fr, fs, bS, ft, g, h, fu, fv, G, H, b, c, d, fw, fx, ap int32
	var aq, fy, fz, f, kx, ky, kz, bT, bU, fA, fB, i, j, kA, fC, kB int32
	var kC, bV, fD, a8, kD, fE, fF, kE, kF, kG, kH, kI, kJ, fG, bW int32
	_, _, _, _, _, _, _, _, _, _, _ = fQ, h2, il, iG, iY, jd, js, jH, jV, j9, kq
	fH = m.G0
	e = fH - 256
	m.G0 = e
	fI = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[681])))
	if bX == 0 {
		goto aq
	}
	if bX != l0 {
		goto ar
	}
	bW = 0
u:
	m.G0 = e + 256
	return bW
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY + 1
as:
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[681]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[682]))) = aS
	a9 = 0
	if aS != 0 {
		goto at
	}
	i = a9
	j = 1
c:
	kA = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[681])))
	if fC == 0 {
		goto au
	}
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[682])))
	if i^1|base.B2i32(kC == 0) != 0 {
		a8 = fC
		goto av
	}
	bV = m.G1
	Fn12298(m, bV+64174, j, bV+3591)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[681])))
	if fD == 0 {
		goto g
	}
	a8 = fD
av:
	kD = m.G1
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[681]))) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto g
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
g:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[681])))
	if kJ != 0 {
		goto aw
	}
	fG = -1
ax:
	bW = fG
	goto u
ar:
	fJ = m.G1
	fK = m.G6
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetString(m, fL, fJ+97126)
	a = m.M
	bW = -1
	goto u
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b0 + 1
ay:
	b1 = m.G1
	b2 = m.Env.PyImport_AddModuleRef(m, b1+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[683]))) = b2
	if b2 == 0 {
		i = a9
		j = 1
		goto c
	}
	b3 = m.G1
	b4 = m.Env.PyImport_AddModuleRef(m, b3+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[684]))) = b4
	if b4 == 0 {
		i = a9
		j = 1
		goto c
	}
	b5 = 0
	ba = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[681])))
	fN = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[683])))
	fO = m.Env.PyObject_SetAttrString(m, fM, ba+79331, fN)
	a = m.M
	if !(b5 <= fO) {
		i = b5
		j = 1
		goto c
	}
	fP = m.G7
	bb = *(*int32)(unsafe.Add(a, uint32(fP)))
	if bb&-65536 == 51314688 {
		goto az
	}
	b6 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bb)>>(uint(b6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bc + 64179
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bc + 50919
	b7 = e + 48
	fQ = m.Env.PyOS_snprintf(m, b7, int32(200), bc+70480, e+b6)
	a = m.M
	b8 = 1
	bd = 0
	fR = m.Env.PyErr_WarnEx(m, bd, b7, b8)
	a = m.M
	if fR < bd {
		i = bd
		j = b8
		goto c
	}
az:
	b9 = 0
	fS = m.G1
	ca = m.Env.PyTuple_New(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[685]))) = ca
	if ca == 0 {
		i = b9
		j = 1
		goto c
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, cc+99017, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[686]))) = cd
	if cd == 0 {
		i = cb
		j = 1
		goto c
	}
	ce = 0
	cf = m.G1
	cg = m.Env.PyUnicode_FromStringAndSize(m, cf+99017, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[687]))) = cg
	if cg == 0 {
		i = ce
		j = 1
		goto c
	}
	be = 0
	l = m.Env.PyBytes_FromStringAndSize(m, be, int32(1179))
	a = m.M
	if l == be {
		i = be
		j = 1
		goto c
	}
	ar = l + 16
	ch = 0
	ci = ch
	bf = ch
aA:
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+689184+bf))))
	V = ci
	aT = fU | 65280
	P = bf + 1
aB:
	if aT&1 == 0 {
		goto aC
	}
	fV = m.G1
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV+689184+P))))
	*(*uint8)(unsafe.Add(a, uint32(ar+V))) = uint8(fW)
	cj = 1
	aV = V + cj
	aW = P + cj
aD:
	if 1179 <= uint32(aV) {
		goto aE
	}
	if aT&512 == 0 {
		ci = aV
		bf = aW
		goto aA
	}
	V = aV
	aT = int32(uint32(aT) >> 1)
	P = aW
	goto aB
aE:
	if aW != 936 {
		goto aF
	}
	bk = 0
	bl = bk
	aX = bk
	bm = bk
aG:
	f0 = m.G1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+688816+aX))))
	cn = f1 & 63
	co = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, ar+bl, cn, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aY
	if aY == co {
		aZ = aY
		goto v
	}
	if uint32(bm) < 12 {
		aZ = aY
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aZ = f2
v:
	if aZ != 0 {
		goto aH
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	i = 0
	j = 1
	goto c
aC:
	ck = P + 2
	fX = m.G1
	cl = fX + 689184 + P
	cm = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	bg = cm & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cl+1))))
	if cm <= -1 {
		goto aI
	}
	bh = ck
	aU = as
	bi = bg
x:
	bj = aU + 3
	if bj == 0 {
		goto aJ
	}
	base.MemoryCopy(m, ar+V, ar+(V-(bi+aU))+-3, bj)
aJ:
	aV = bj + V
	aW = bh
	goto aD
aI:
	if !(base.I32_extend8_s(as) < 0) {
		bh = ck
		aU = as & 31
		bi = as<<2&384 + bg
		goto x
	}
	fY = m.G1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+689184+P+2))))
	bh = P + 3
	aU = fZ
	bi = as<<7&16256 + bg
	goto x
aF:
	kx = m.G1
	ky = m.G6
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+69012)
	a = m.M
	bT = 0
	bU = 1
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		i = bT
		j = bU
		goto c
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		i = bT
		j = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = bT
	j = bU
	goto c
aK:
	bn = cr
	a0 = -40
aL:
	ct = m.G1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ct+689136+a0+40))))
	cu = f4 & 127
	cv = m.Env.PyBytes_FromStringAndSize(m, ar+bn, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct+1006980+a0+492))) = cv
	if cv != 0 {
		goto aM
	}
	bo = 0
	bp = 1
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		i = bo
		j = bp
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		i = bo
		j = bp
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = bo
	j = bp
	goto c
aH:
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f3+1006980+aX+140))) = aZ
	cr = bl + cn
	cs = bm + 1
	if cs != 78 {
		bl = cr
		aX = aX + 4
		bm = cs
		goto aG
	}
	goto aK
aN:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bq = 140
aO:
	br = 0
	bs = 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+1006980+bq)))
	f7 = m.Env.PyObject_Hash(m, f6)
	a = m.M
	if f7 == -1 {
		i = br
		j = bs
		goto c
	}
	cB = bq + 4
	if cB != 492 {
		bq = cB
		goto aO
	}
	f8 = m.G1
	cC = m.Env.PyLong_FromLong(m, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[688]))) = cC
	if cC == 0 {
		i = br
		j = bs
		goto c
	}
	f9 = m.G1
	cD = m.Env.PyLong_FromLong(m, int32(127))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[689]))) = cD
	if cD == 0 {
		i = br
		j = bs
		goto c
	}
	ga = m.G10
	*(*int32)(unsafe.Add(a, uint32(e))) = ga
	cE = 1
	at = m.Env.PyTuple_Pack(m, cE, e)
	a = m.M
	if at == 0 {
		goto aP
	}
	cF = m.G1
	cG = Fn12285(m, 0, cF+876544, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[690]))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		cJ = cG
		goto aQ
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cI
	if cI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[690])))
	cJ = gc
aQ:
	if cJ != 0 {
		goto aS
	}
aP:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		f = cE
		goto b
	}
aS:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge != 0 {
		goto e
	}
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[691])))
	if gg == 0 {
		goto aT
	}
	bt = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[681])))
	gi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[692])))
	gj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[693])))
	gk = m.Env.PyObject_SetAttr(m, gh, gi, gj)
	a = m.M
	if gk < 0 {
		goto e
	}
aT:
	bu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bu == 0 {
		goto e
	}
	gl = m.G1
	gm = m.Env.PyDict_GetItemString(m, bu, gl+64179)
	a = m.M
	if gm != 0 {
		goto aU
	}
	cK = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[681])))
	gp = m.Env.PyDict_SetItemString(m, bu, cK+64179, gn)
	a = m.M
	if gp < 0 {
		goto e
	}
aU:
	gq = Fn12286(m)
	a = m.M
	if gq < 0 {
		goto e
	}
	gr = Fn12287(m)
	a = m.M
	if gr < 0 {
		goto e
	}
	gs = Fn12288(m)
	a = m.M
	if gs < 0 {
		goto e
	}
	gt = Fn12289(m)
	a = m.M
	if gt < 0 {
		goto e
	}
	cL = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[694])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gu
	W = 1
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[695])))
	Q = Fn12290(m, gv, e+48, W)
	a = m.M
	if Q != 0 {
		goto aV
	}
	i = W
	j = 4
	goto c
aM:
	cy = a0 + 4
	if cy != 0 {
		bn = bn + cu
		a0 = cy
		goto aL
	}
	goto aN
b:
	i = 1
	j = f
	goto c
e:
	f = 1
	goto b
aV:
	cM = 4
	gw = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[694])))
	X = Fn12291(m, Q, cN)
	a = m.M
	if X == 0 {
		G = Q
		H = cM
		goto f
	}
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[682])))
	gz = m.Env.PyDict_SetItem(m, gy, cN, X)
	a = m.M
	if gz < 0 {
		b = Q
		c = cM
		d = X
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cS = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[696])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[697])))
	R = Fn12290(m, gB, e+48, 1)
	a = m.M
	if R != 0 {
		goto aW
	}
	f = 5
	goto b
h:
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		i = W
		j = ap
		goto c
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		i = W
		j = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	i = W
	j = ap
	goto c
a:
	fw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if d == 0 {
		i = W
		j = c
		goto c
	}
	ap = c
	aq = d
	goto h
f:
	b = G
	c = H
	d = 0
	goto a
aW:
	cT = 5
	gC = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[696])))
	Y = Fn12291(m, R, cU)
	a = m.M
	if Y == 0 {
		G = R
		H = cT
		goto f
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[682])))
	gF = m.Env.PyDict_SetItem(m, gE, cU, Y)
	a = m.M
	if gF < 0 {
		b = R
		c = cT
		d = Y
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cX {
		goto D
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cY
	if cY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	bv = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[699])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[700])))
	z = Fn12290(m, gI, e+48, 2)
	a = m.M
	if z == 0 {
		f = 6
		goto b
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[699])))
	a1 = 6
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[698])))
	Z = Fn12291(m, z, c1)
	a = m.M
	if Z == 0 {
		G = z
		H = a1
		goto f
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[682])))
	gL = m.Env.PyDict_SetItem(m, gK, c1, Z)
	a = m.M
	if gL < 0 {
		b = z
		c = a1
		d = Z
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	aa = Fn12291(m, z, c0)
	a = m.M
	if aa == 0 {
		G = z
		H = a1
		goto f
	}
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[682])))
	gO = m.Env.PyDict_SetItem(m, gN, c0, aa)
	a = m.M
	if gO < 0 {
		b = z
		c = a1
		d = aa
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	c8 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[701])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[702])))
	S = Fn12290(m, gQ, e+48, 1)
	a = m.M
	if S == 0 {
		f = 7
		goto b
	}
	c9 = 7
	gR = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[701])))
	ab = Fn12291(m, S, da)
	a = m.M
	if ab == 0 {
		G = S
		H = c9
		goto f
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[682])))
	gU = m.Env.PyDict_SetItem(m, gT, da, ab)
	a = m.M
	if gU < 0 {
		b = S
		c = c9
		d = ab
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	a2 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[703])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[706])))
	n = Fn12290(m, gY, e+48, 3)
	a = m.M
	if n == 0 {
		f = 9
		goto b
	}
	bw = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[705])))
	dg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[704])))
	ac = 9
	dh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[703])))
	ad = Fn12291(m, n, dh)
	a = m.M
	if ad == 0 {
		G = n
		H = ac
		goto f
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[682])))
	g1 = m.Env.PyDict_SetItem(m, g0, dh, ad)
	a = m.M
	if g1 < 0 {
		b = n
		c = ac
		d = ad
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < di {
		goto J
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj
	if dj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	ae = Fn12291(m, n, dg)
	a = m.M
	if ae == 0 {
		G = n
		H = ac
		goto f
	}
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[682])))
	g4 = m.Env.PyDict_SetItem(m, g3, dg, ae)
	a = m.M
	if g4 < 0 {
		b = n
		c = ac
		d = ae
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
K:
	af = Fn12291(m, n, df)
	a = m.M
	if af == 0 {
		G = n
		H = ac
		goto f
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[682])))
	g7 = m.Env.PyDict_SetItem(m, g6, df, af)
	a = m.M
	if g7 < 0 {
		b = n
		c = ac
		d = af
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto M
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	dq = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[708])))
	T = Fn12290(m, g9, e+48, 1)
	a = m.M
	if T == 0 {
		f = 10
		goto b
	}
	dr = 10
	ha = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[707])))
	ag = Fn12291(m, T, ds)
	a = m.M
	if ag == 0 {
		G = T
		H = dr
		goto f
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[682])))
	hd = m.Env.PyDict_SetItem(m, hc, ds, ag)
	a = m.M
	if hd < 0 {
		b = T
		c = dr
		d = ag
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	dv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dw
	if dw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	dx = 12
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[703])))
	au = Fn12292(m, hf)
	a = m.M
	if au == 0 {
		f = dx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[709])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hh
	ah = Fn12293(m, au, e+52, -2147483647)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto P
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
P:
	if ah == 0 {
		f = dx
		goto b
	}
	dA = 0
	dB = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[682])))
	hj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[710])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, ah)
	a = m.M
	if !(dA <= hk) {
		b = ah
		c = 12
		d = dA
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dC {
		goto Q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dD
	if dD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[696])))
	ai = Fn12292(m, hm)
	a = m.M
	if ai == 0 {
		goto R
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[692])))
	av = Fn12292(m, ho)
	a = m.M
	if av != 0 {
		goto aX
	}
	ap = 13
	aq = ai
	goto h
R:
	f = 13
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = av
	aj = Fn12293(m, ai, e+52, -2147483647)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto S
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	dG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dG {
		goto T
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	if dH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
T:
	if aj == 0 {
		goto R
	}
	bx = 0
	dI = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[682])))
	hq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[711])))
	hr = m.Env.PyDict_SetItem(m, hp, hq, aj)
	a = m.M
	if !(bx <= hr) {
		b = aj
		c = 13
		d = bx
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[699])))
	ak = Fn12292(m, ht)
	a = m.M
	if ak == 0 {
		f = 16
		goto b
	}
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[712])))
	U = m.Env.PyNumber_Add(m, hv, ak)
	a = m.M
	if U == 0 {
		b = ak
		c = 16
		d = bx
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[698])))
	al = Fn12292(m, hx)
	a = m.M
	if al == 0 {
		ap = 16
		aq = U
		goto h
	}
	dN = 16
	r = Fn12294(m, U, al)
	a = m.M
	if r == 0 {
		b = al
		c = dN
		d = U
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto X
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	hy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hz = m.G19
	if hy != hz {
		goto aY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	if dS <= 1073741823 {
		goto aZ
	}
	I = r
i:
	dW = 0
	dX = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[682])))
	hB = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[713])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, I)
	a = m.M
	if hC < dW {
		b = I
		c = dN
		d = dW
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dY {
		goto Y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dZ
	if dZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[714])))
	am = Fn12295(m, hE)
	a = m.M
	if am == 0 {
		goto Z
	}
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[715])))
	hH = m.G20
	aw = Fn12296(m, hH, hG)
	a = m.M
	if aw != 0 {
		goto a0
	}
	ap = 18
	aq = am
	goto h
Z:
	f = 18
	goto b
d:
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fu {
		f = g
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fv
	if fv != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = g
	goto b
a1:
	bS = 16
	if 1073741823 < by {
		f = bS
		goto b
	}
	ft = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ft
	if ft != 0 {
		f = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = bS
	goto b
aa:
	if 1073741823 < bz {
		I = a3
		goto i
	}
	dV = bz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dV
	if dV != 0 {
		I = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = a3
	goto i
aY:
	dU = m.Env.PyFrozenSet_New(m, r)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if dU == 0 {
		goto a1
	}
	a3 = dU
	bz = by
	goto aa
aZ:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dT
	a3 = r
	bz = dT
	goto aa
a0:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[716])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = am
	s = Fn12293(m, hJ, e+52, -2147483646)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto ab
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d1
	if d1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	if s == 0 {
		goto Z
	}
	hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hL = m.G19
	if hK != hL {
		goto a2
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if d4 <= 1073741823 {
		goto a3
	}
	J = s
j:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[717])))
	an = m.Env.PyNumber_Subtract(m, J, hO)
	a = m.M
	if an != 0 {
		goto a4
	}
	g = 18
	h = J
	goto d
ad:
	if 1073741823 < bA {
		J = a4
		goto j
	}
	d7 = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		J = a4
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	J = a4
	goto j
a2:
	d6 = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	if d6 != 0 {
		goto a5
	}
	b = s
	c = 18
	d = 0
	goto a
a3:
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	bA = d5
	a4 = s
	goto ad
a5:
	hM = *(*int32)(unsafe.Add(a, uint32(s)))
	bA = hM
	a4 = d6
	goto ad
a4:
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		goto ae
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d9
	if d9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	ea = 0
	eb = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[682])))
	hQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[718])))
	hR = m.Env.PyDict_SetItem(m, hP, hQ, an)
	a = m.M
	if !(ea <= hR) {
		b = an
		c = 18
		d = ea
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ec {
		goto af
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ed
	if ed != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
af:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		f = 21
		goto b
	}
	ee = 0
	bB = 21
	ef = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[719])))
	hT = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[720])))
	hU = m.Env.PyDict_SetItem(m, t, hS, hT)
	a = m.M
	if hU < ee {
		b = t
		c = bB
		d = ee
		goto a
	}
	bC = 0
	eg = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[721])))
	hW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[722])))
	hX = m.Env.PyDict_SetItem(m, t, hV, hW)
	a = m.M
	if hX < bC {
		b = t
		c = bB
		d = bC
		goto a
	}
	ax = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[723])))
	hZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[724])))
	h0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[682])))
	h1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[725])))
	A = Fn12297(m, ax+876384, hY, hZ, h0, h1)
	a = m.M
	if A == 0 {
		b = t
		c = bB
		d = bC
		goto a
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	h3 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[726])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bD
	eh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eh {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eh + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = t
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	if ay == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	ei = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[682])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[723])))
	h6 = m.Env.PyDict_SetItem(m, h4, h5, A)
	a = m.M
	if !(0 <= h6) {
		g = 21
		h = A
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		f = 35
		goto b
	}
	a5 = 35
	el = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[727])))
	h8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[728])))
	h9 = m.Env.PyDict_SetItem(m, o, h7, h8)
	a = m.M
	if h9 < 0 {
		g = a5
		h = o
		goto d
	}
	em = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[719])))
	ib = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[720])))
	ic = m.Env.PyDict_SetItem(m, o, ia, ib)
	a = m.M
	if ic < 0 {
		g = a5
		h = o
		goto d
	}
	en = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[721])))
	ie = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[729])))
	ig = m.Env.PyDict_SetItem(m, o, id, ie)
	a = m.M
	if ig < 0 {
		g = a5
		h = o
		goto d
	}
	az = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[730])))
	ii = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[724])))
	ij = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[682])))
	ik = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[731])))
	B = Fn12297(m, az+876400, ih, ii, ij, ik)
	a = m.M
	if B == 0 {
		g = a5
		h = o
		goto d
	}
	il = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	im = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[726])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bE
	eo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eo + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = o
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
	if aA == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	ep = 0
	eq = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[682])))
	io = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[730])))
	ip = m.Env.PyDict_SetItem(m, in, io, B)
	a = m.M
	if !(ep <= ip) {
		b = B
		c = 35
		d = ep
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		f = 50
		goto b
	}
	et = 0
	aB = 50
	eu = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[727])))
	ir = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[728])))
	is = m.Env.PyDict_SetItem(m, k, iq, ir)
	a = m.M
	if is < et {
		b = k
		c = aB
		d = et
		goto a
	}
	ev = 0
	ew = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[732])))
	iu = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[733])))
	iv = m.Env.PyDict_SetItem(m, k, it, iu)
	a = m.M
	if iv < ev {
		b = k
		c = aB
		d = ev
		goto a
	}
	ex = 0
	ey = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[719])))
	ix = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[720])))
	iy = m.Env.PyDict_SetItem(m, k, iw, ix)
	a = m.M
	if iy < ex {
		b = k
		c = aB
		d = ex
		goto a
	}
	bF = 0
	ez = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[721])))
	iA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[707])))
	iB = m.Env.PyDict_SetItem(m, k, iz, iA)
	a = m.M
	if iB < bF {
		b = k
		c = aB
		d = bF
		goto a
	}
	aC = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[734])))
	iD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[724])))
	iE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[682])))
	iF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[735])))
	C = Fn12297(m, aC+876416, iC, iD, iE, iF)
	a = m.M
	if C == 0 {
		b = k
		c = aB
		d = bF
		goto a
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	iH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[726])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bG
	eA = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eA + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = k
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
	if aD == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	eB = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[682])))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[734])))
	iK = m.Env.PyDict_SetItem(m, iI, iJ, C)
	a = m.M
	if !(0 <= iK) {
		g = 50
		h = C
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		f = 66
		goto b
	}
	a6 = 66
	eE = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[727])))
	iM = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[728])))
	iN = m.Env.PyDict_SetItem(m, p, iL, iM)
	a = m.M
	if iN < 0 {
		g = a6
		h = p
		goto d
	}
	eF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[719])))
	iP = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[720])))
	iQ = m.Env.PyDict_SetItem(m, p, iO, iP)
	a = m.M
	if iQ < 0 {
		g = a6
		h = p
		goto d
	}
	eG = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[721])))
	iS = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[707])))
	iT = m.Env.PyDict_SetItem(m, p, iR, iS)
	a = m.M
	if iT < 0 {
		g = a6
		h = p
		goto d
	}
	aE = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[736])))
	iV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[724])))
	iW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[682])))
	iX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[737])))
	D = Fn12297(m, aE+876432, iU, iV, iW, iX)
	a = m.M
	if D == 0 {
		g = a6
		h = p
		goto d
	}
	iY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	iZ = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[726])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bH
	eH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eH {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eH + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = p
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
	if aF == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	eI = 0
	eJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[682])))
	i1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[736])))
	i2 = m.Env.PyDict_SetItem(m, i0, i1, D)
	a = m.M
	if !(eI <= i2) {
		b = D
		c = 66
		d = eI
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		f = 82
		goto b
	}
	eM = 0
	bI = 82
	eN = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[719])))
	i4 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[720])))
	i5 = m.Env.PyDict_SetItem(m, u, i3, i4)
	a = m.M
	if i5 < eM {
		b = u
		c = bI
		d = eM
		goto a
	}
	bJ = 0
	eO = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[721])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[707])))
	i8 = m.Env.PyDict_SetItem(m, u, i6, i7)
	a = m.M
	if i8 < bJ {
		b = u
		c = bI
		d = bJ
		goto a
	}
	aG = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[738])))
	ja = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[724])))
	jb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[682])))
	jc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[739])))
	E = Fn12297(m, aG+876448, i9, ja, jb, jc)
	a = m.M
	if E == 0 {
		b = u
		c = bI
		d = bJ
		goto a
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	je = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[726])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bK
	eP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eP + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = u
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	if aH == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	eQ = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[682])))
	jg = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[738])))
	jh = m.Env.PyDict_SetItem(m, jf, jg, E)
	a = m.M
	if !(0 <= jh) {
		g = 82
		h = E
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eR {
		goto ak
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eS
	if eS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = 94
		goto b
	}
	bL = 94
	eT = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[719])))
	jj = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[720])))
	jk = m.Env.PyDict_SetItem(m, v, ji, jj)
	a = m.M
	if jk < 0 {
		g = bL
		h = v
		goto d
	}
	eU = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[721])))
	jm = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[740])))
	jn = m.Env.PyDict_SetItem(m, v, jl, jm)
	a = m.M
	if jn < 0 {
		g = bL
		h = v
		goto d
	}
	aI = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[741])))
	jp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[724])))
	jq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[682])))
	jr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[742])))
	F = Fn12297(m, aI+876464, jo, jp, jq, jr)
	a = m.M
	if F == 0 {
		g = bL
		h = v
		goto d
	}
	js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jt = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[726])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bM
	eV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eV {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eV + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = v
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + 1
	if aJ == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	eW = 0
	eX = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[682])))
	jv = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[741])))
	jw = m.Env.PyDict_SetItem(m, ju, jv, F)
	a = m.M
	if !(eW <= jw) {
		b = F
		c = 94
		d = eW
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto al
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		f = 101
		goto b
	}
	e0 = 0
	bN = 101
	e1 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[727])))
	jy = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[728])))
	jz = m.Env.PyDict_SetItem(m, w, jx, jy)
	a = m.M
	if jz < e0 {
		b = w
		c = bN
		d = e0
		goto a
	}
	bO = 0
	e2 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[721])))
	jB = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[743])))
	jC = m.Env.PyDict_SetItem(m, w, jA, jB)
	a = m.M
	if jC < bO {
		b = w
		c = bN
		d = bO
		goto a
	}
	aK = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[744])))
	jE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[724])))
	jF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[682])))
	jG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[745])))
	K = Fn12297(m, aK+876480, jD, jE, jF, jG)
	a = m.M
	if K == 0 {
		b = w
		c = bN
		d = bO
		goto a
	}
	jH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = w
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	if aL == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	e3 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[682])))
	jJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[744])))
	jK = m.Env.PyDict_SetItem(m, jI, jJ, K)
	a = m.M
	if !(0 <= jK) {
		g = 101
		h = K
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		f = 105
		goto b
	}
	bP = 105
	e6 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[746])))
	jM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[728])))
	jN = m.Env.PyDict_SetItem(m, x, jL, jM)
	a = m.M
	if jN < 0 {
		g = bP
		h = x
		goto d
	}
	e7 = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[721])))
	jP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[743])))
	jQ = m.Env.PyDict_SetItem(m, x, jO, jP)
	a = m.M
	if jQ < 0 {
		g = bP
		h = x
		goto d
	}
	aM = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[747])))
	jS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[724])))
	jT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[682])))
	jU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[748])))
	L = Fn12297(m, aM+876496, jR, jS, jT, jU)
	a = m.M
	if L == 0 {
		g = bP
		h = x
		goto d
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = x
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	e8 = 0
	e9 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[682])))
	jX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[747])))
	jY = m.Env.PyDict_SetItem(m, jW, jX, L)
	a = m.M
	if !(e8 <= jY) {
		b = L
		c = 105
		d = e8
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fa {
		goto an
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fb
	if fb != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		f = 110
		goto b
	}
	fc = 0
	bQ = 110
	fd = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[732])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[733])))
	j1 = m.Env.PyDict_SetItem(m, y, jZ, j0)
	a = m.M
	if j1 < fc {
		b = y
		c = bQ
		d = fc
		goto a
	}
	bR = 0
	fe = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[721])))
	j3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[743])))
	j4 = m.Env.PyDict_SetItem(m, y, j2, j3)
	a = m.M
	if j4 < bR {
		b = y
		c = bQ
		d = bR
		goto a
	}
	aO = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[749])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[724])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[682])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[750])))
	N = Fn12297(m, aO+876512, j5, j6, j7, j8)
	a = m.M
	if N == 0 {
		b = y
		c = bQ
		d = bR
		goto a
	}
	j9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = y
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	ff = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[682])))
	kb = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[749])))
	kc = m.Env.PyDict_SetItem(m, ka, kb, N)
	a = m.M
	if !(0 <= kc) {
		g = 110
		h = N
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto ao
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fh
	if fh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		f = 116
		goto b
	}
	a7 = 116
	fi = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[751])))
	ke = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[728])))
	kf = m.Env.PyDict_SetItem(m, q, kd, ke)
	a = m.M
	if kf < 0 {
		g = a7
		h = q
		goto d
	}
	fj = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[732])))
	kh = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[728])))
	ki = m.Env.PyDict_SetItem(m, q, kg, kh)
	a = m.M
	if ki < 0 {
		g = a7
		h = q
		goto d
	}
	fk = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[721])))
	kk = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[743])))
	kl = m.Env.PyDict_SetItem(m, q, kj, kk)
	a = m.M
	if kl < 0 {
		g = a7
		h = q
		goto d
	}
	aQ = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[752])))
	kn = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[724])))
	ko = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[682])))
	kp = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[753])))
	O = Fn12297(m, aQ+876528, km, kn, ko, kp)
	a = m.M
	if O == 0 {
		g = a7
		h = q
		goto d
	}
	kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = q
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
	if aR == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	fl = 0
	fm = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[682])))
	ks = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[752])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, O)
	a = m.M
	if !(fl <= kt) {
		b = O
		c = 116
		d = fl
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fo
	if fo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		goto e
	}
	fp = 0
	fq = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[682])))
	kv = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[754])))
	kw = m.Env.PyDict_SetItem(m, ku, kv, ao)
	a = m.M
	if !(fp <= kw) {
		b = ao
		c = 1
		d = fp
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fr {
		goto g
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fs
	if fs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto g
au:
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE != 0 {
		goto g
	}
	kF = m.G1
	kG = m.G3
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	m.Env.PyErr_SetString(m, kH, kF+64174)
	a = m.M
	goto g
aw:
	fG = 0
	goto ax
}
