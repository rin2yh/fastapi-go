//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p50"
	"unsafe"
)

func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, gO, b, cy, bQ, bR, cz, bS, cA, bT, cB, bU, gP, gQ, cC, gR int32
	var cD, gS, cE, bq, gT, bV, gU, br, cF, bW, bX, cG, bY, cH, gV, cI int32
	var gW, cJ, aX, gX, cK, cL, gY, gZ, g0, A, B, cM, h, cN, g1, cO int32
	var g2, bZ, g3, aY, cP, cQ, g4, g5, g6, g7, g8, cR, x, g9, ha, b0 int32
	var b1, cS, cT, cU, cV, cW, aZ, cX, as, cY, cZ, c0, c1, c2, c3, hb int32
	var hc, c4, hd, c5, he, c, c6, hf, b2, hg, a0, c7, c8, hh, hi, hj int32
	var c9, y, hk, hl, b3, b4, da, db, dc, dd, at, J, de, df, hm, hn int32
	var K, dg, d, dh, di, dj, dk, dl, dm, dn, do, dp, b5, dq, dr, ds int32
	var ho, hp, b6, e, dt, du, hq, hr, hs, ht, dv, dw, dx, dy, dz, dA int32
	var b7, hu, dB, hv, dC, hw, hx, l, hy, dD, dE, hz, hA, hB, dF, hC int32
	var dG, bs, dH, dI, dJ, dK, hD, b8, hE, a1, dL, dM, hF, hG, hH, dN int32
	var au, hI, hJ, dO, dP, dQ, dR, dS, b9, dT, hK, dU, hL, dV, hM, hN int32
	var C, hO, dW, hP, dX, hQ, hR, L, dY, dZ, i, d0, d1, d2, d3, d4 int32
	var hS, hT, d5, ca, d6, d7, d8, d9, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var a2, ea, h2, cb, bt, eb, f, h3, ec, h4, ed, h5, h6, D, h7, ee int32
	var h8, ef, h9, ia, N, bu, eg, j, eh, ei, ej, ek, el, ib, ic, em int32
	var cc, en, eo, ep, eq, id, ie, ig, ih, ii, ij, ik, il, a3, er, im int32
	var cd, bv, es, g, in, io, et, eu, E, ev, ew, ex, ey, ez, eA, eB int32
	var eC, ip, iq, a4, ir, is, eD, eE, eF, eG, eH, eI, eJ, a5, it, iu int32
	var v, eK, eL, iv, iw, ix, iy, eM, eN, eO, eP, eQ, eR, iz, iA, F int32
	var iB, iC, ce, cf, eS, eT, eU, eV, eW, a6, cg, eX, eY, eZ, e0, ch int32
	var iD, iE, k, iF, e1, iG, e2, iH, iI, w, ci, iJ, e3, iK, e4, iL int32
	var iM, z, bw, cj, e5, iN, e6, iO, e7, iP, iQ, G, iR, iS, e8, e9 int32
	var O, a7, fa, fb, fc, fd, iT, iU, ck, cl, fe, ff, fg, fh, cm, fi int32
	var fj, a8, n, fk, fl, fm, fn, fo, fp, fq, fr, fs, iV, iW, P, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, av int32
	var aw, ax, ay, az, fJ, fK, fL, aA, cn, co, cp, cq, cr, cs, ct, cu int32
	var aB, aC, aD, aE, aF, aG, aH, aI, fM, fN, a9, ba, bb, bc, bd, be int32
	var bf, Q, R, S, T, U, V, W, X, Y, Z, aa, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, f9, ga, bx, ab, by, bz, bA, bB, ac, ad, gb, gc, gd int32
	var ge, gf, gg, gh, cv, gi, gj, gk, aS, aT, aU, aV, aW, gl, o, p int32
	var q, r, s, t, u, gm, H, ae, af, ag, ah, ai, aj, iX, cw, bC int32
	var cx, bD, bE, bF, bG, bH, gn, ak, al, am, an, ao, ap, gp, gq, gr int32
	var gs, gt, gu, I, aq, ar, gv, gw, gx, gy, bI, gz, gA, bJ, gB, gC int32
	var bK, gD, gE, gF, bL, iY, iZ, i0, bM, gG, gH, bN, gI, gJ, bO, gK int32
	var gL, gM, bp int32
	var i1, i2 int64
	var i3, i4, gN float64
	_, _, _ = gX, g0, i0
	bP = 0
	gO = m.G0
	b = gO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cy = m.G1
	i1 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i2
	if l3 == bP {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ < 0 {
		goto m
	}
	if bQ == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 92882
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 30434
	gX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aL
	}
	cK = aX + 6331
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	if l2 < 2 {
		goto aN
	}
	cL = 3
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	gY = m.G10
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, aX+123345, b)
	a = m.M
e:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bN == 0 {
		goto n
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gI {
		goto n
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gJ
	if gJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
n:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bO == 0 {
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gK {
		goto o
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gL
	if gL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
o:
	gM = m.G1
	Fn388(m, gM+92863, 3746, gM+2422)
	a = m.M
	bp = 0
f:
	m.G0 = b + 96
	return bp
m:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == 0 {
		goto e
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gG {
		goto e
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gH
	if gH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bL + 92882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL + 30434
	iY = m.G10
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, bL+123345, b+32)
	a = m.M
	goto m
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cM + 1
aP:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cN + 1
aQ:
	g1 = m.G5
	if A != g1 {
		c = A
		goto aR
	}
	cO = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[2])))
	bZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[5])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bZ, g3)
	a = m.M
	if aY == 0 {
		goto aS
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cP {
		x = aY
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cP + 1
	x = aY
L:
	g9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ha = m.G43
	if g9 == ha {
		goto aT
	}
	cW = b + 84
	aZ = x
	cX = -2147483648
	as = 0
aU:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	cZ = Fn399(m, aZ, cW, cX)
	a = m.M
	if as == cY {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c0 {
		goto p
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c1
	if c1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c2 {
		goto M
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c3
	if c3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
M:
	hb = m.G5
	if cZ == 0 {
		cv = hb
		goto q
	}
	hc = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < c4 {
		goto N
	}
	hd = m.G5
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = c5
	if c5 != 0 {
		goto N
	}
	he = m.G5
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
N:
	c = cZ
aR:
	c6 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[2])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[3])))
	hg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, hf, b2, hg)
	a = m.M
	if a0 == 0 {
		goto aV
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c7 {
		y = a0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c7 + 1
	y = a0
O:
	hk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hl = m.G43
	if hk == hl {
		goto aW
	}
	at = y
	J = 0
	de = b + 84
	df = -2147483647
aX:
	hm = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	hn = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[4])))
	if K == 0 {
		do = at
		dp = J
		goto aY
	}
	dg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dg + 1
aZ:
	d = m.Env.PyObject_Vectorcall(m, at, de, df, K)
	a = m.M
	if J == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	dj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dj {
		goto P
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dk
	if dk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		goto Q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	if dm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Q:
	if d != 0 {
		goto a0
	}
	dn = 0
	do = dn
	dp = dn
aY:
	b5 = 0
	cn = b5
	co = do
	cp = dp
	cq = B
	cr = b5
	cs = b5
	ct = 3751
a1:
	cu = 0
	if co == cu {
		a9 = cn
		ba = cp
		bb = cq
		bc = cr
		bd = cs
		be = ct
		bf = cu
		goto s
	}
	aB = cn
	aC = co
	aD = cp
	aE = cq
	aF = cr
	aG = cs
	aH = ct
	aI = cu
t:
	fM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fM {
		a9 = aB
		ba = aD
		bb = aE
		bc = aF
		bd = aG
		be = aH
		bf = aI
		goto s
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fN
	if fN != 0 {
		a9 = aB
		ba = aD
		bb = aE
		bc = aF
		bd = aG
		be = aH
		bf = aI
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	a9 = aB
	ba = aD
	bb = aE
	bc = aF
	bd = aG
	be = aH
	bf = aI
s:
	Q = 0
	if ba == Q {
		aJ = a9
		aK = Q
		aL = bb
		aM = bc
		aN = bd
		aO = be
		aP = Q
		aQ = bf
		aR = Q
		goto g
	}
	R = a9
	S = Q
	T = ba
	U = Q
	V = bb
	W = bc
	X = bd
	Y = be
	Z = bf
	aa = Q
h:
	fO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fO {
		f0 = R
		f1 = S
		f2 = U
		f3 = V
		f4 = W
		f5 = X
		f6 = Y
		f7 = Z
		f8 = aa
		goto a2
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fP
	if fP != 0 {
		aJ = R
		aK = S
		aL = V
		aM = W
		aN = X
		aO = Y
		aP = U
		aQ = Z
		aR = aa
		goto g
	}
	fQ = R
	fR = S
	fS = T
	fT = V
	fU = U
	fV = W
	fW = X
	fX = Y
	fY = Z
	fZ = aa
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	f0 = fQ
	f1 = fR
	f2 = fU
	f3 = fT
	f4 = fV
	f5 = fW
	f6 = fX
	f7 = fY
	f8 = fZ
a2:
	aJ = f0
	aK = f1
	aL = f3
	aM = f4
	aN = f5
	aO = f6
	aP = f2
	aQ = f7
	aR = f8
g:
	if aQ == 0 {
		bx = aJ
		ab = aK
		by = aL
		bz = aM
		bA = aN
		bB = aO
		ac = aP
		ad = aR
		goto u
	}
	bg = aJ
	bh = aK
	bi = aL
	bj = aM
	bk = aN
	bl = aO
	bm = aP
	bn = aQ
	bo = aR
R:
	f9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f9 {
		bx = bg
		ab = bh
		by = bi
		bz = bj
		bA = bk
		bB = bl
		ac = bm
		ad = bo
		goto u
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ga
	if ga != 0 {
		bx = bg
		ab = bh
		by = bi
		bz = bj
		bA = bk
		bB = bl
		ac = bm
		ad = bo
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	bx = bg
	ab = bh
	by = bi
	bz = bj
	bA = bk
	bB = bl
	ac = bm
	ad = bo
u:
	if ab == 0 {
		goto v
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gb {
		goto v
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc
	if gc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gd {
		goto w
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ge
	if ge != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	gf = 0
	if ad == gf {
		goto x
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gg {
		goto x
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gh
	if gh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	o = bx
	p = c
	q = by
	r = bz
	s = bA
	t = bB
	u = gf
a:
	gm = m.G1
	Fn388(m, gm+92863, t, gm+2422)
	a = m.M
	H = o
	ae = 0
	af = p
	ag = q
	ah = r
	ai = s
	aj = u
d:
	if H == 0 {
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto y
	}
	iX = *(*int32)(unsafe.Add(a, uint32(H)))
	cw = H
	bC = ae
	cx = iX
	bD = af
	bE = ag
	bF = ah
	bG = ai
	bH = aj
a4:
	if 1073741823 < cx {
		ak = bC
		al = bD
		am = bE
		an = bF
		ao = bG
		ap = bH
		goto y
	}
	gn = cx + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = gn
	if gn != 0 {
		ak = bC
		al = bD
		am = bE
		an = bF
		ao = bG
		ap = bH
		goto y
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	ak = bC
	al = bD
	am = bE
	an = bF
	ao = bG
	ap = bH
y:
	if an == 0 {
		goto z
	}
	gp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gp {
		goto z
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gq
	if gq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if ao == 0 {
		goto A
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gr {
		goto A
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gs
	if gs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	if ap == 0 {
		I = ak
		aq = al
		ar = am
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gt {
		I = ak
		aq = al
		ar = am
		goto i
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gu
	if gu != 0 {
		I = ak
		aq = al
		ar = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	I = ak
	aq = al
	ar = am
i:
	gv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gv {
		goto S
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gw
	if gw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	gx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gx {
		goto T
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gy
	if gy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bI == 0 {
		goto B
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gz {
		goto B
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gA
	if gA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bJ == 0 {
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gB {
		goto C
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gC
	if gC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bK == 0 {
		bp = I
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gD {
		bp = I
		goto f
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gE
	if gE != 0 {
		bp = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	bp = I
	goto f
G:
	switch l2 + -2 {
	case 0:
		bW = bP
		goto U
	case 1:
		goto a5
	default:
		goto aK
	}
H:
	bU = 0
	gP = m.G1
	gQ = Fn524(m, l3, l1+l2<<2, b+80, bU, b+64, l2, bQ, gP+92882, bU)
	a = m.M
	if gQ < bU {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cC != 0 {
		bq = cC
		goto a6
	}
	gR = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < cD {
		goto a7
	}
	gS = m.G5
	*(*int32)(unsafe.Add(a, uint32(gS))) = cD + 1
a7:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	bq = cE
a6:
	if 1 < uint32(l2) {
		A = bq
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if gT == 0 {
		gF = l2
		goto K
	}
	bV = l2 + 1
	if bV == 2 {
		A = bq
		goto c
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b+64+bV<<2)))
	if gU == 0 {
		gF = bV
		goto K
	}
	A = bq
	goto c
I:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cB {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cB + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	goto H
J:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cA {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cA + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	goto I
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cz {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cz + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	goto J
U:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cG + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cH {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cH + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	if bW != 0 {
		A = bW
		goto c
	}
	gV = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < cI {
		goto bd
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = cI + 1
bd:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	A = cJ
	goto c
a5:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cF {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cF + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bW = br
	goto U
aL:
	cK = aX + 7301
	goto aM
aN:
	cL = 2
	goto aO
b:
	gl = 0
	o = aS
	p = aT
	q = aU
	r = aV
	s = gl
	t = aW
	u = gl
	goto a
V:
	gk = 0
	aS = gk
	aT = gi
	aU = B
	aV = gk
	aW = gj
	goto b
q:
	gi = cv
	gj = 3749
	goto V
aS:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bf
	}
	g4 = m.G11
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.G5
	g7 = m.Env.PyErr_GivenExceptionMatches(m, cQ, g5)
	a = m.M
	if g7 == 0 {
		cv = g6
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	g8 = m.G5
	cR = Fn410(m, bZ)
	a = m.M
	if cR == 0 {
		cv = g8
		goto q
	}
	x = cR
	goto L
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cS {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cS + 1
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cT + 1
bh:
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		goto W
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cV
	if cV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	cW = b + 80
	aZ = b0
	cX = 1
	as = b1
	goto aU
X:
	gi = c
	gj = 3751
	goto V
aV:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bi
	}
	hh = m.G11
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, c8, hi)
	a = m.M
	if hj == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	c9 = Fn410(m, b2)
	a = m.M
	if c9 == 0 {
		goto X
	}
	y = c9
	goto O
aW:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	da = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < da {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = da + 1
bj:
	db = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < db {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = db + 1
bk:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto Y
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	at = b3
	J = b4
	de = b + 80
	df = 2
	goto aX
a0:
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto Z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ds + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	b6 = 0
	e = m.Env.PyObject_VectorcallMethod(m, hp, b+80, int32(-2147483645), b6)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto aa
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if e == 0 {
		aS = 0
		aT = c
		aU = d
		aV = b6
		aW = 3753
		goto b
	}
	hq = m.G31
	if e == hq {
		goto ab
	}
	hr = m.G30
	if e == hr {
		goto ab
	}
	hs = m.G5
	if e != hs {
		goto bm
	}
ab:
	ht = m.G31
	dy = base.B2i32(e == ht)
bn:
	if dy == 0 {
		goto bo
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if dz <= 1073741823 {
		goto bp
	}
	I = e
	aq = c
	ar = d
	goto i
bm:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dv <= dw {
		dy = dw
		goto bn
	}
	dx = 0
	o = e
	p = c
	q = d
	r = dx
	s = dv
	t = 3754
	u = dx
	goto a
bo:
	hu = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[7])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dC == 0 {
		goto bq
	}
	hw = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, d, dB)
	a = m.M
	l = hw
br:
	if l != 0 {
		goto bs
	}
	aS = e
	aT = c
	aU = d
	aV = b6
	aW = 3757
	goto b
bp:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	b7 = 0
	cw = e
	bC = e
	cx = dA
	bD = c
	bE = d
	bF = b7
	bG = b7
	bH = b7
	goto a4
bq:
	hx = m.Env.PyObject_GetAttr(m, d, dB)
	a = m.M
	l = hx
	goto br
bs:
	hy = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[8])))
	if l != dD {
		goto bt
	}
	bs = 0
D:
	dH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dH {
		goto ac
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dI
	if dI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	if bs == 0 {
		goto bu
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ + 1
bv:
	dK = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[2])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[9])))
	hE = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, hD, b8, hE)
	a = m.M
	if a1 == 0 {
		goto bw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dL {
		au = a1
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dL + 1
	au = a1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	dO = m.Env.PyObject_VectorcallMethod(m, hJ, b+80, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto ae
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		goto af
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	if dS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	b9 = 0
	if dO == b9 {
		goto bx
	}
	dT = 0
	H = e
	ae = dO
	af = c
	ag = d
	ah = b9
	ai = dT
	aj = dT
	goto d
j:
	fJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if fJ <= 1073741823 {
		goto by
	}
	fK = 0
	aJ = e
	aK = fK
	aL = d
	aM = aw
	aN = ax
	aO = ay
	aP = 0
	aQ = az
	aR = fK
	goto g
ag:
	fI = 0
	av = fF
	aw = fI
	ax = fI
	ay = fG
	az = fH
	goto j
bt:
	dE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hz = m.G36
	if dE == hz {
		hA = *(*int32)(unsafe.Add(a, uint32(l)+8))
		bs = (hA ^ -1) & 1
		goto D
	}
	hB = m.G35
	if dE == hB {
		i3 = *(*float64)(unsafe.Add(a, uint32(l)+8))
		bs = base.F64_ne(i3, float64(0))
		goto D
	}
	dF = 0
	hC = m.Env.PyObject_RichCompare(m, l, dD, int32(3))
	a = m.M
	dG = Fn423(m, hC)
	a = m.M
	if dF <= dG {
		bs = dG
		goto D
	}
	fF = l
	fG = 3757
	fH = dF
	goto ag
ah:
	fE = 0
	aB = e
	aC = fA
	aD = fE
	aE = d
	aF = fB
	aG = fC
	aH = fD
	aI = fE
	goto t
ai:
	fz = 0
	fA = c
	fB = fz
	fC = fz
	fD = 3758
	goto ah
bu:
	hK = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[11])))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dV == 0 {
		goto bz
	}
	hM = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	C = hM
bA:
	if C != 0 {
		goto bB
	}
	aS = e
	aT = c
	aU = d
	aV = 0
	aW = 3759
	goto b
bw:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bC
	}
	hF = m.G11
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, dM, hG)
	a = m.M
	if hH == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dN = Fn410(m, b8)
	a = m.M
	if dN == 0 {
		goto ai
	}
	au = dN
	goto ad
bx:
	aS = e
	aT = c
	aU = d
	aV = b9
	aW = 3758
	goto b
bz:
	hN = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	C = hN
	goto bA
bB:
	hO = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[12])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dX == 0 {
		goto bD
	}
	hQ = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	L = hQ
bE:
	dY = 3759
	if L != 0 {
		goto bF
	}
	fF = C
	fG = dY
	fH = 0
	goto ag
bD:
	hR = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	L = hR
	goto bE
bF:
	dZ = 0
	i = Fn590(m, C, L, dZ)
	a = m.M
	if i == 0 {
		av = C
		aw = 0
		ax = dZ
		ay = dY
		az = L
		goto j
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto aj
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	d2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d2 {
		goto ak
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d3
	if d3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hS = m.G36
	hT = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[13])))
	if d4 != hS {
		goto bG
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ca&1 == 0 {
		goto bH
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d6 <= 1073741823 {
		goto bI
	}
	f = i
E:
	h3 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[11])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if ed == 0 {
		goto bJ
	}
	h5 = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, c, ec)
	a = m.M
	D = h5
bK:
	if D != 0 {
		goto bL
	}
	aS = e
	aT = c
	aU = d
	aV = f
	aW = 3760
	goto b
al:
	if 1073741823 < cb {
		f = bt
		goto E
	}
	eb = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eb
	if eb != 0 {
		f = bt
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = bt
	goto E
k:
	if a2 != 0 {
		goto bM
	}
	ea = 0
	fA = i
	fB = ea
	fC = ea
	fD = 3759
	goto ah
bG:
	hZ = m.G35
	if d4 != hZ {
		goto bN
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	h0 = m.Env.PyFloat_FromDouble(m, base.F64_mul(i4, float64(-2)))
	a = m.M
	a2 = h0
	goto k
bH:
	if ca&-8 != 8 {
		goto bO
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ca&2 != 0 {
		goto bP
	}
	d9 = d8
bQ:
	hU = m.Env.PyLong_FromLongLong(m, 0-base.I64_extend_i32_s(d9)<<1)
	a = m.M
	a2 = hU
	goto k
bI:
	d7 = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	cb = d7
	bt = i
	goto al
bO:
	hV = m.G36
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+48))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	hY = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, d5, i)
	a = m.M
	a2 = hY
	goto k
bP:
	d9 = 0 - d8
	goto bQ
bN:
	h1 = m.Env.PyNumber_Multiply(m, d5, i)
	a = m.M
	a2 = h1
	goto k
bM:
	h2 = *(*int32)(unsafe.Add(a, uint32(i)))
	cb = h2
	bt = a2
	goto al
bJ:
	h6 = m.Env.PyObject_GetAttr(m, c, ec)
	a = m.M
	D = h6
	goto bK
bL:
	h7 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[12])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if ef == 0 {
		goto bR
	}
	h9 = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	N = h9
bS:
	if N != 0 {
		goto bT
	}
	bu = 0
	bg = e
	bh = bu
	bi = d
	bj = f
	bk = bu
	bl = 3760
	bm = bu
	bn = D
	bo = bu
	goto R
bR:
	ia = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	N = ia
	goto bS
bT:
	eg = 0
	j = Fn590(m, D, N, eg)
	a = m.M
	if j == 0 {
		aB = e
		aC = N
		aD = 0
		aE = d
		aF = f
		aG = eg
		aH = 3760
		aI = D
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eh {
		goto am
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ei
	if ei != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	el = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ib = m.G36
	ic = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[14])))
	if el != ib {
		goto bU
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cc&1 == 0 {
		goto bV
	}
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	if en <= 1073741823 {
		goto bW
	}
	g = j
F:
	in = *(*int32)(unsafe.Add(a, uint32(d)+4))
	io = m.G36
	if in != io {
		goto bX
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		E = d
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = et + 1
	E = d
ao:
	ev = 0
	ew = Fn558(m, f, E)
	a = m.M
	if ew < ev {
		fy = ev
		goto ap
	}
	if ew != 0 {
		goto bY
	}
	ez = 0
bZ:
	eA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	if ez != 0 {
		goto b0
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
b1:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[9])))
	a4 = Fn382(m, iq)
	a = m.M
	if a4 != 0 {
		goto b2
	}
	av = c
	aw = f
	ax = g
	ay = 3762
	az = 0
	goto j
ar:
	if 1073741823 < cd {
		g = bv
		goto F
	}
	es = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = es
	if es != 0 {
		g = bv
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = bv
	goto F
l:
	if a3 != 0 {
		goto b3
	}
	er = 0
	av = j
	aw = f
	ax = er
	ay = 3760
	az = er
	goto j
bU:
	ij = m.G35
	if el != ij {
		goto b4
	}
	gN = *(*float64)(unsafe.Add(a, uint32(j)+8))
	ik = m.Env.PyFloat_FromDouble(m, base.F64_add(gN, gN))
	a = m.M
	a3 = ik
	goto l
bV:
	if cc&-8 != 8 {
		goto b5
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cc&2 != 0 {
		goto b6
	}
	eq = ep
b7:
	id = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(eq)<<1)
	a = m.M
	a3 = id
	goto l
bW:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = eo
	cd = eo
	bv = j
	goto ar
b5:
	ie = m.G36
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+48))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	ii = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, em, j)
	a = m.M
	a3 = ii
	goto l
b6:
	eq = 0 - ep
	goto b7
b4:
	il = m.Env.PyNumber_Multiply(m, em, j)
	a = m.M
	a3 = il
	goto l
b3:
	im = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = im
	bv = a3
	goto ar
bX:
	eu = m.Env.PyNumber_Long(m, d)
	a = m.M
	if eu != 0 {
		E = eu
		goto ao
	}
	o = e
	p = c
	q = d
	r = f
	s = g
	t = 3761
	u = 0
	goto a
ap:
	aB = e
	aC = E
	aD = fy
	aE = d
	aF = f
	aG = g
	aH = 3761
	aI = 0
	goto t
bY:
	ex = 0
	ey = Fn598(m, E, g)
	a = m.M
	if ey < ex {
		fy = ex
		goto ap
	}
	ez = ey
	goto bZ
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eJ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eJ + 1
b8:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	v = m.Env.PyObject_VectorcallMethod(m, iu, b+80, int32(-2147483647), a5)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eK {
		goto as
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eL
	if eL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	if v != 0 {
		goto b9
	}
	o = e
	p = c
	q = d
	r = f
	s = g
	t = 3764
	u = a5
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	eD = m.Env.PyObject_VectorcallMethod(m, is, b+80, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto at
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	eG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
au:
	eI = 0
	if eD != 0 {
		H = e
		ae = eD
		af = c
		ag = d
		ah = f
		ai = g
		aj = eI
		goto d
	}
	o = e
	p = c
	q = d
	r = f
	s = g
	t = 3762
	u = eI
	goto a
b9:
	iv = m.G31
	if v == iv {
		goto av
	}
	iw = m.G30
	if v == iw {
		goto av
	}
	ix = m.G5
	if v != ix {
		goto ca
	}
av:
	iy = m.G31
	eO = base.B2i32(v == iy)
cb:
	eP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eP {
		goto aw
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ
	if eQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	if eO == 0 {
		goto cc
	}
	eR = 3765
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[16])))
	F = Fn382(m, iA)
	a = m.M
	if F == 0 {
		o = e
		p = c
		q = d
		r = f
		s = g
		t = eR
		u = a5
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iC = m.G43
	if iB == iC {
		goto cd
	}
	eW = b + 84
	a6 = F
	cg = 0
	eX = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	eY = Fn399(m, a6, eW, eX)
	a = m.M
	Fn368(m, cg)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eZ {
		goto ax
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e0
	if e0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ax:
	ch = 0
	if eY == ch {
		o = e
		p = c
		q = d
		r = f
		s = g
		t = eR
		u = ch
		goto a
	}
	H = e
	ae = eY
	af = c
	ag = d
	ah = f
	ai = g
	aj = ch
	goto d
ca:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if eM <= eN {
		eO = eN
		goto cb
	}
	cn = e
	co = v
	cp = eM
	cq = d
	cr = f
	cs = g
	ct = 3764
	goto a1
cc:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[17])))
	k = Fn382(m, iE)
	a = m.M
	if k != 0 {
		goto cf
	}
	o = e
	p = c
	q = d
	r = f
	s = g
	t = 3767
	u = a5
	goto a
cd:
	ce = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eS {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eS + 1
cg:
	eT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eT {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eT + 1
ch:
	eU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ay:
	eW = b + 80
	a6 = ce
	cg = cf
	eX = 2
	goto ce
cf:
	iF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[18])))
	iG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if e2 == 0 {
		goto ci
	}
	iH = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, h, e1)
	a = m.M
	w = iH
cj:
	if w != 0 {
		goto ck
	}
	ci = 0
	bg = e
	bh = ci
	bi = d
	bj = f
	bk = g
	bl = 3767
	bm = ci
	bn = k
	bo = ci
	goto R
ci:
	iI = m.Env.PyObject_GetAttr(m, h, e1)
	a = m.M
	w = iI
	goto cj
ck:
	iJ = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[19])))
	iK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if e4 == 0 {
		goto cl
	}
	iL = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, h, e3)
	a = m.M
	z = iL
cm:
	bw = 3767
	cj = 0
	if z != 0 {
		goto cn
	}
	e5 = 0
	R = e
	S = e5
	T = w
	U = e5
	V = d
	W = f
	X = g
	Y = bw
	Z = k
	aa = cj
	goto h
cl:
	iM = m.Env.PyObject_GetAttr(m, h, e3)
	a = m.M
	z = iM
	goto cm
cn:
	iN = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[7])))
	iO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if e7 == 0 {
		goto co
	}
	iP = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, h, e6)
	a = m.M
	G = iP
cp:
	if G != 0 {
		goto cq
	}
	R = e
	S = z
	T = w
	U = 0
	V = d
	W = f
	X = g
	Y = bw
	Z = k
	aa = cj
	goto h
co:
	iQ = m.Env.PyObject_GetAttr(m, h, e6)
	a = m.M
	G = iQ
	goto cp
cq:
	iR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iS = m.G36
	if iR != iS {
		goto cr
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e8 {
		O = d
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e8 + 1
	O = d
az:
	a7 = Fn625(m, G, O)
	a = m.M
	if a7 != 0 {
		goto cs
	}
	R = e
	S = z
	T = w
	U = G
	V = d
	W = f
	X = g
	Y = bw
	Z = k
	aa = O
	goto h
cr:
	e9 = m.Env.PyNumber_Long(m, d)
	a = m.M
	if e9 != 0 {
		O = e9
		goto az
	}
	R = e
	S = z
	T = w
	U = G
	V = d
	W = f
	X = g
	Y = bw
	Z = k
	aa = cj
	goto h
cs:
	fa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fa {
		goto aA
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fb
	if fb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	fc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fc {
		goto aB
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fd
	if fd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	iT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iU = m.G43
	if iT == iU {
		goto ct
	}
	cm = 0
	fi = -2147483645
	fj = b + 80 | 4
	a8 = k
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	n = Fn399(m, a8, fj, fi)
	a = m.M
	Fn368(m, cm)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fk {
		goto aC
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fl
	if fl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	fm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fm {
		goto aD
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fn
	if fn != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	fo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fo {
		goto aE
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fp
	if fp != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	fq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fq {
		goto aF
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fr
	if fr != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aF:
	if n != 0 {
		goto cv
	}
	o = e
	p = c
	q = d
	r = f
	s = g
	t = 3767
	u = 0
	goto a
ct:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fe {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fe + 1
cw:
	ff = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ff {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ff + 1
cx:
	fg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fg {
		goto aG
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fh
	if fh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	cm = cl
	fi = 4
	fj = b + 80
	a8 = ck
	goto cu
cv:
	fs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fs {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fs + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	P = m.Env.PyObject_VectorcallMethod(m, iW, b+80, int32(-2147483646), int32(0))
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ft {
		goto aH
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fu
	if fu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	if P == 0 {
		o = e
		p = c
		q = d
		r = f
		s = g
		t = 3768
		u = n
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto aI
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	fx = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(fx <= 1073741823) {
		H = e
		ae = P
		af = c
		ag = d
		ah = f
		ai = g
		aj = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fx + 1
	H = e
	ae = P
	af = c
	ag = d
	ah = f
	ai = g
	aj = P
	goto d
by:
	fL = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fL
	aA = 0
	if fL != 0 {
		aJ = e
		aK = aA
		aL = d
		aM = aw
		aN = ax
		aO = ay
		aP = aA
		aQ = az
		aR = aA
		goto g
	}
	fQ = e
	fR = aA
	fS = av
	fT = d
	fU = aA
	fV = aw
	fW = ax
	fX = ay
	fY = az
	fZ = aA
	goto a3
}
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, gw, b, ct, aP, cu, bd, cv, be, cw, bf, cx, bg, gx, gy, bh int32
	var cy, bi, cz, bj, cA, aQ, gz, gA, gB, bk, gC, gD, cB, cC, bl, bm int32
	var gE, bn, bo, N, O, gF, gG, gH, gI, cD, f, bp, d, cE, cF, cG int32
	var gJ, gK, P, bq, cH, cI, cJ, gL, gM, gN, gO, gP, gQ, gR, gS, cK int32
	var cL, gT, G, n, e, cM, cN, gU, gV, cO, br, am, bs, aR, cP, cQ int32
	var cR, aS, gW, gX, cS, gY, cT, bt, bu, cU, cV, cW, cX, cY, H, gZ int32
	var l, Q, R, g0, g1, S, cZ, c0, c1, c2, c, c3, c4, an, c5, c6 int32
	var g2, g3, c7, c8, c9, T, da, db, dc, dd, de, y, df, dg, dh, bv int32
	var g4, g5, di, dj, g6, g7, g8, U, aT, dk, dl, dm, dn, do, dp, g9 int32
	var bw, ha, ao, dq, dr, hb, hc, hd, bx, by, he, bz, ds, hf, hg, dt int32
	var A, bA, V, hh, hi, hj, W, du, dv, hk, hl, aU, bB, dw, dx, dy int32
	var dz, X, ap, dA, dB, aV, dC, dD, dE, dF, dG, dH, dI, bC, dJ, dK int32
	var dL, B, dM, dN, hm, bD, hn, aq, dO, dP, ho, hp, hq, bE, bF, I int32
	var dQ, hr, hs, ht, ar, hu, hv, hw, hx, dR, dS, Y, Z, dT, dU, bG int32
	var bH, dV, dW, C, J, aW, aX, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, as, aa, K, ab, hy, hz, hA, hB, d8, d9, ea, hC, hD, hE int32
	var eb, hF, hG, z, hH, hI, bI, ec, ed, ee, hJ, bJ, ef, hK, hL, ac int32
	var bK, eg, hM, at, bL, bM, eh, bN, ei, ej, ek, aY, hN, hO, el, hP int32
	var hQ, D, bO, ad, em, en, hR, hS, eo, ep, eq, er, es, hT, bP, hU int32
	var au, et, eu, hV, hW, hX, ev, g, ew, hY, bQ, hZ, av, ex, ey, h0 int32
	var h1, h2, ez, o, aw, ax, h3, h4, bR, bS, eA, eB, eC, eD, ay, ae int32
	var eE, eF, h5, eG, eH, eI, eJ, eK, eL, az, bT, af, eM, eN, h6, h7 int32
	var h8, bU, h9, ia, bV, bW, eO, eP, eQ, eR, ag, aA, eS, eT, ib, eU int32
	var eV, eW, eX, bX, eY, eZ, e0, e1, e2, e3, ic, bY, e4, id, ie, E int32
	var L, e5, ig, bZ, ih, aB, e6, e7, ii, ij, ik, b0, F, e8, b1, aC int32
	var il, im, aZ, b2, e9, fa, fb, fc, aD, fd, ah, fe, in, io, b3, ff int32
	var fg, fh, fi, fj, fk, b4, b5, b6, b7, fl, fm, b8, b9, ca, fn, ai int32
	var aj, ak, al, fo, cb, cc, cd, ce, fp, fq, fr, fs, ft, fu, fv, cf int32
	var cg, ch, ci, cj, ck, cl, aE, a0, fw, fx, fy, fz, cm, cn, co, cp int32
	var cq, cr, fA, fB, fC, fD, fE, a1, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var aF, p, q, h, r, i, s, t, u, j, k, v, w, x, a2, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, a3, fV, fW, fX, fY, fZ, a4, aG, aH int32
	var a5, aI, aJ, aK, aL, aM, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, a6, gg, gh, a7, gi, gj, a8, gk, gl, aN int32
	var a9, ip, iq, ir, ba, gm, gn, bb, gp, gq, bc, gr, gs, gt, aO int32
	var is, it, iu, iv, gu, gv int64
	var iw float64
	_, _ = gB, ir
	cs = 0
	gw = m.G0
	b = gw - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ct = m.G1
	is = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = is
	it = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = it
	if l3 == cs {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto g
	}
	if aP == 0 {
		goto O
	}
	cu = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 61449
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ + 30434
	gz = m.G10
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aQ+123345, b)
	a = m.M
h:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bb == 0 {
		goto l
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gp {
		goto l
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gq
	if gq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc == 0 {
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gr {
		goto m
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gs
	if gs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
m:
	gt = m.G1
	Fn388(m, gt+61438, 5889, gt+2422)
	a = m.M
	aO = 0
i:
	m.G0 = b + 112
	return aO
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ba == 0 {
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto h
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 61449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 30434
	ip = m.G10
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, a9+123345, b+32)
	a = m.M
	goto g
aU:
	aN = O + 2
	goto c
aV:
	aN = O + 3
	goto c
aW:
	aN = l2 + bm
	goto c
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
aX:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cF + 1
aY:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gJ = m.G36
	gK = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[14])))
	if cG != gJ {
		goto aZ
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bq&1 == 0 {
		goto a0
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		e = P
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cH + 1
	e = P
R:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto S
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gV = m.G17
	if gU != gV {
		goto a1
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	am = d
a3:
	bs = 5901
	aR = 0
	cP = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if cP == -1 {
		bt = bs
		bu = aR
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto T
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	aS = m.Env.PyLong_FromSsize_t(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	if aS == 0 {
		bt = bs
		bu = aR
		goto n
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gX = m.G36
	if gW == gX {
		l = aS
		goto U
	}
	cS = 0
	gY = Fn707(m, b+108)
	a = m.M
	if cS <= gY {
		goto a4
	}
	cT = 0
	cV = cS
	cW = bs
	cX = cT
	cY = cT
a5:
	H = 0
	p = d
	q = H
	h = H
	r = e
	i = cV
	s = H
	t = H
	u = cW
	j = cX
	k = cY
	v = H
	w = H
	x = H
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 == 0 {
		goto o
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fN {
		goto o
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fO
	if fO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fP {
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fQ
	if fQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fR {
		goto q
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fS
	if fS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto r
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto s
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fV {
		goto s
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fW
	if fW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	fX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fX {
		goto t
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fY
	if fY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	fZ = m.G1
	Fn388(m, fZ+61438, u, fZ+2422)
	a = m.M
	a4 = p
	aG = q
	aH = 0
	a5 = r
	aI = s
	aJ = t
	aK = v
	aL = w
	aM = x
a6:
	if aI == 0 {
		goto u
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f0 {
		goto u
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f1
	if f1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f4 {
		goto w
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f6 {
		goto x
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7
	if f7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aL == 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto y
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	gc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gc {
		goto V
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gd
	if gd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	ge = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ge {
		goto W
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gf
	if gf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a6 == 0 {
		goto A
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gg {
		goto A
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gh
	if gh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 == 0 {
		goto B
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gi {
		goto B
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gj
	if gj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		aO = aH
		goto i
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gk {
		aO = aH
		goto i
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gl
	if gl != 0 {
		aO = aH
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aO = aH
	goto i
X:
	cB = 3
	cC = l2 & cB
	if cC == cB {
		bo = l2
		goto a7
	}
	bl = b + 88 + l2<<2
	bm = 0
a8:
	gE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gE == 0 {
		goto aW
	}
	bn = bm + 1
	if cC^bn != 3 {
		bl = bl + 4
		bm = bn
		goto a8
	}
	bo = l2 + bn
a7:
	if uint32(l2) < 3 {
		goto j
	}
	N = b + 88 + bo<<2
	O = bo
a9:
	gF = *(*int32)(unsafe.Add(a, uint32(N)))
	if gF == 0 {
		aN = O
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if gG != 0 {
		goto ba
	}
	aN = O + 1
	goto c
aR:
	bk = 0
	gC = m.G1
	gD = Fn524(m, l3, cu, b+64, bk, b+88, l2, aP, gC+61449, bk)
	a = m.M
	if gD < bk {
		goto g
	}
	goto X
O:
	if l2 != 3 {
		goto aT
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cy {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cy + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cz {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cz + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cA + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	goto j
P:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cx + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = 0
	gx = m.G1
	gy = Fn524(m, l3, cu, b+64, bg, b+88, l2, aP, gx+61449, bg)
	a = m.M
	if gy < bg {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto X
Q:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	goto P
aS:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cv {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cv + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	goto Q
ba:
	gH = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if gH == 0 {
		goto aU
	}
	gI = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if gI == 0 {
		goto aV
	}
	cD = O + 4
	if cD != 3 {
		N = N + 16
		O = cD
		goto a9
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if G != 0 {
		e = G
		goto R
	}
	n = 0
	p = d
	q = n
	h = n
	r = f
	i = n
	s = n
	t = n
	u = 5896
	j = n
	k = n
	v = n
	w = n
	x = n
	goto a
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cI != 0 {
		goto bi
	}
	cL = cK
bj:
	gT = m.Env.PyLong_FromLong(m, cL+2)
	a = m.M
	G = gT
	goto d
aZ:
	gQ = m.G35
	if cG != gQ {
		goto bk
	}
	iw = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gR = m.Env.PyFloat_FromDouble(m, base.F64_add(iw, float64(2)))
	a = m.M
	G = gR
	goto d
a0:
	cI = bq & 2
	cJ = int32(uint32(bq) >> 3)
	if cJ == 1 {
		goto bh
	}
	if cJ != 2 {
		goto bl
	}
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	gu = iu<<30 | iv
	if cI != 0 {
		goto bm
	}
	gv = gu
bn:
	gL = m.Env.PyLong_FromLongLong(m, gv+2)
	a = m.M
	G = gL
	goto d
bl:
	gM = m.G36
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+48))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	G = gP
	goto d
bm:
	gv = 0 - gu
	goto bn
bk:
	gS = m.Env.PyNumber_InPlaceAdd(m, f, P)
	a = m.M
	G = gS
	goto d
bi:
	cL = 0 - cK
	goto bj
U:
	Q = Fn625(m, bp, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if Q == 0 {
		goto Y
	}
	R = Fn625(m, bp, l)
	a = m.M
	if R == 0 {
		goto Y
	}
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[23])))
	S = Fn589(m, R, g1)
	a = m.M
	if S != 0 {
		goto bo
	}
	cZ = 0
	fJ = R
	fK = cZ
	fL = aR
	fM = cZ
bp:
	aF = 0
	p = d
	q = aF
	h = fJ
	r = e
	i = fK
	s = l
	t = aF
	u = 5902
	j = fL
	k = fM
	v = aF
	w = aF
	x = aF
	goto a
a4:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = gZ
	goto U
n:
	cU = 0
	cV = cU
	cW = bt
	cX = bu
	cY = cU
	goto a5
a1:
	br = m.Env.PyObject_Str(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	if br != 0 {
		am = br
		goto a3
	}
	bt = 5901
	bu = 0
	goto n
Z:
	fJ = 0
	fK = fG
	fL = fH
	fM = fI
	goto bp
Y:
	fF = 0
	fG = fF
	fH = aR
	fI = fF
	goto Z
bo:
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	c2 = 0
	c = Fn394(m, Q, S, c2)
	a = m.M
	if c == 0 {
		fG = S
		fH = c2
		fI = 0
		goto Z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[8])))
	c7 = Fn402(m, e, g3)
	a = m.M
	if 0 <= c7 {
		goto bq
	}
	da = 5905
	db = an
	dc = 0
br:
	dd = 0
	fA = dd
	fB = dd
	fC = da
	fD = db
	fE = dc
bs:
	a1 = 0
	p = d
	q = c
	h = fA
	r = e
	i = fB
	s = l
	t = a1
	u = fC
	j = fD
	k = fE
	v = a1
	w = a1
	x = a1
	goto a
C:
	cr = 0
	p = d
	q = c
	h = cm
	r = e
	i = cn
	s = l
	t = cr
	u = co
	j = cp
	k = cq
	v = cr
	w = cr
	x = y
	goto a
ad:
	cm = bv
	cn = 0
	co = fx
	cp = fy
	cq = fz
	goto C
k:
	fw = 0
	fx = a0
	fy = fw
	fz = fw
	goto ad
D:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(cg))) = aE
	p = cf
	q = c
	h = aE
	r = e
	i = aE
	s = l
	t = ch
	u = ci
	j = aE
	k = aE
	v = cj
	w = ck
	x = cl
	goto a
ae:
	hy = m.G31
	if c == hy {
		goto af
	}
	hz = m.G30
	if c == hz {
		goto af
	}
	hA = m.G5
	if c != hA {
		goto bt
	}
af:
	hB = m.G31
	ea = base.B2i32(c == hB)
bu:
	if ea == 0 {
		goto bv
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = m.G36
	if hC != hD {
		goto bw
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hE&2 != 0 {
		goto bx
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		ac = c
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eb + 1
	ac = c
ag:
	bK = m.Env.PyObject_Str(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	if bK != 0 {
		goto by
	}
	eg = 0
	fq = ac
	fr = eg
	fs = 5920
	ft = an
	fu = eg
bz:
	fv = 0
	p = aa
	q = c
	h = fq
	r = e
	i = fr
	s = l
	t = K
	u = fs
	j = ft
	k = fu
	v = fv
	w = fv
	x = ab
	goto a
e:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	dN = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[2])))
	bD = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[24])))
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bD, hn)
	a = m.M
	if aq == dM {
		goto bA
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dO {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	I = aq
bC:
	dQ = 5913
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[25])))
	ht = m.G5
	ar = m.Env.PyNumber_Power(m, hs, e, ht)
	a = m.M
	if ar == 0 {
		dR = dQ
		goto ah
	}
	hu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hv = m.G43
	if hu == hv {
		goto bD
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	C = hx
	J = hw
	aW = b + 68
	aX = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	dX = Fn399(m, J, aW, aX)
	a = m.M
	if C == 0 {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dZ
	if dZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	d2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d2 {
		goto aj
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d3
	if d3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d4
	if dX != 0 {
		aa = B
		K = dX
		ab = y
		goto ae
	}
	d5 = dQ
	d6 = 0
	d7 = d4
bE:
	as = 0
	p = B
	q = c
	h = as
	r = e
	i = as
	s = l
	t = as
	u = d5
	j = d6
	k = d7
	v = as
	w = as
	x = y
	goto a
ak:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = dL
	goto e
al:
	bA = 5910
	V = m.Env.PyNumber_Negative(m, y)
	a = m.M
	if V == 0 {
		a0 = bA
		goto k
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[25])))
	hj = m.G5
	W = m.Env.PyNumber_Power(m, hi, V, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	if W != 0 {
		goto bF
	}
	fx = bA
	fy = 0
	fz = V
	goto ad
bG:
	he = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[8])))
	ds = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ds {
		dt = bz
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ds + 1
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[8])))
	dt = hg
bH:
	aa = d
	K = dt
	ab = 0
	goto ae
bI:
	de = 0
	y = Fn394(m, T, c, de)
	a = m.M
	if y != 0 {
		goto bJ
	}
	df = 0
	fA = T
	fB = df
	fC = c8
	fD = df
	fE = de
	goto bs
bq:
	if c7 == 0 {
		goto bG
	}
	c8 = 5906
	c9 = 0
	T = Fn590(m, bp, e, c9)
	a = m.M
	if T != 0 {
		goto bI
	}
	da = c8
	db = 0
	dc = c9
	goto br
bJ:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto am
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	bv = 0
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[8])))
	di = Fn595(m, y, g5)
	a = m.M
	if !(bv <= di) {
		a0 = 5907
		goto k
	}
	if di == 0 {
		goto bK
	}
	dj = 5908
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[25])))
	g8 = m.G5
	U = m.Env.PyNumber_Power(m, g7, y, g8)
	a = m.M
	if U == 0 {
		a0 = dj
		goto k
	}
	aT = Fn572(m, d, U, 1)
	a = m.M
	if aT != 0 {
		goto bL
	}
	dk = 0
	cm = bv
	cn = U
	co = dj
	cp = dk
	cq = dk
	goto C
bK:
	dp = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[2])))
	bw = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[26])))
	ha = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bw, ha)
	a = m.M
	if ao == 0 {
		goto bM
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	A = ao
	goto al
bL:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		B = aT
		goto e
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do == 0 {
		dL = aT
		goto ak
	}
	B = aT
	goto e
bM:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto ao
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, dr, hc)
	a = m.M
	if hd != 0 {
		goto bO
	}
	bx = 0
	cf = d
	cg = b + 108
	ch = bx
	ci = 5910
	cj = bx
	ck = bx
	cl = y
	goto D
ao:
	by = Fn410(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	if by != 0 {
		A = by
		goto al
	}
	a0 = 5910
	goto k
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bF:
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto ap
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hl = m.G43
	if hk == hl {
		goto bP
	}
	X = 0
	ap = A
	dA = b + 68
	dB = -2147483646
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	aV = Fn399(m, ap, dA, dB)
	a = m.M
	if X == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aV != 0 {
		goto bR
	}
	bC = 0
	cm = bC
	cn = bC
	co = bA
	cp = bC
	cq = dG
	goto C
bP:
	aU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dw {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dw + 1
bS:
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dx {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	X = bB
	ap = aU
	dA = b + 64
	dB = 3
	goto bQ
bR:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		B = aV
		goto e
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		B = aV
		goto e
	}
	dL = aV
	goto ak
bD:
	Y = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dT + 1
bU:
	dU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dU + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	bG = 3
	bH = b + 64
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dV {
		C = Y
		J = Z
		aW = bH
		aX = bG
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dW
	if dW != 0 {
		C = Y
		J = Z
		aW = bH
		aX = bG
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = Y
	J = Z
	aW = bH
	aX = bG
	goto E
ah:
	dS = 0
	d5 = dR
	d6 = dS
	d7 = dS
	goto bE
bA:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto at
	}
	ho = m.G11
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dP, hp)
	a = m.M
	if hq != 0 {
		goto bW
	}
	bE = 0
	cf = B
	cg = b + 104
	ch = bE
	ci = 5913
	cj = bE
	ck = bE
	cl = y
	goto D
at:
	bF = Fn410(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	if bF != 0 {
		I = bF
		goto bC
	}
	dR = 5913
	goto ah
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
H:
	fp = 0
	fq = fp
	fr = fp
	fs = cc
	ft = cd
	fu = ce
	goto bz
bt:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bu
	}
	cc = 5919
	cd = 0
	ce = d8
	goto H
I:
	cc = cb
	cd = an
	ce = 0
	goto H
b:
	fo = 0
	p = aa
	q = c
	h = fo
	r = e
	i = ai
	s = l
	t = K
	u = aj
	j = ak
	k = al
	v = fo
	w = D
	x = ab
	goto a
J:
	fn = 0
	ai = fn
	aj = b9
	ak = fn
	al = ca
	goto b
au:
	b8 = 0
	ai = b8
	aj = 5924
	ak = b8
	al = b8
	goto b
av:
	fm = 0
	ai = g
	aj = fl
	ak = fm
	al = fm
	goto b
aw:
	fl = 5924
	goto av
f:
	e5 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[2])))
	bZ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[26])))
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bZ, ih)
	a = m.M
	if aB == 0 {
		goto bX
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = e6 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	F = aB
bZ:
	e8 = 5931
	b1 = 0
	aC = Fn590(m, E, K, b1)
	a = m.M
	if aC == b1 {
		b5 = e8
		b6 = b1
		goto K
	}
	il = *(*int32)(unsafe.Add(a, uint32(F)+4))
	im = m.G43
	if il == im {
		goto b0
	}
	aD = F
	fd = b + 68
	ah = 0
	fe = -2147483646
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = io
	b3 = Fn399(m, aD, fd, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	if ah == 0 {
		goto L
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ff {
		goto L
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fg
	if fg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	fh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	fj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	if b3 == b4 {
		b5 = e8
		b6 = b4
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a4 = aa
	aG = c
	aH = b3
	a5 = e
	aI = l
	aJ = K
	aK = E
	aL = L
	aM = ab
	goto a6
az:
	if 1073741823 < bM {
		goto aA
	}
	eh = bM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aA:
	bN = 5920
	ei = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if ei == -1 {
		cb = bN
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ej {
		goto aB
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ek
	if ek != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aB:
	aY = m.Env.PyLong_FromSsize_t(m, ei+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	if aY == 0 {
		cb = bN
		goto I
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hO = m.G36
	if hN == hO {
		D = aY
		goto aC
	}
	el = 0
	hP = Fn707(m, b+104)
	a = m.M
	if el <= hP {
		goto b2
	}
	cc = bN
	cd = 0
	ce = el
	goto H
bv:
	ee = 0
	hJ = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[8])))
	ef = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ef {
		E = bJ
		L = ee
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ef + 1
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[8])))
	E = hL
	L = ee
	goto f
aD:
	if z != 0 {
		goto b3
	}
	cb = 5920
	goto I
bw:
	hG = m.Env.PyNumber_Absolute(m, c)
	a = m.M
	z = hG
	goto aD
bx:
	hF = Fn596(m, c)
	a = m.M
	z = hF
	goto aD
b3:
	hH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hI = m.G17
	if hH != hI {
		ac = z
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		ed = bI
		goto b4
	}
	ec = bI + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	ed = ec
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	at = z
	bL = z
	bM = ed
	goto az
by:
	hM = *(*int32)(unsafe.Add(a, uint32(ac)))
	at = bK
	bL = ac
	bM = hM
	goto az
aC:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	ad = Fn625(m, e, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	em = 5921
	if ad == bO {
		b9 = em
		ca = bO
		goto J
	}
	en = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[8])))
	eo = Fn595(m, ad, hS)
	a = m.M
	if eo < en {
		b9 = em
		ca = en
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aE:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = er
	if eo == er {
		goto b5
	}
	es = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[2])))
	bP = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[26])))
	hU = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bP, hU)
	a = m.M
	if au == 0 {
		goto b6
	}
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		g = au
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = et + 1
	g = au
aF:
	ew = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[2])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[28])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bQ, hZ)
	a = m.M
	if av == 0 {
		goto b7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ex {
		o = av
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ex + 1
	o = av
aG:
	aw = 5924
	ax = Fn625(m, e, D)
	a = m.M
	if ax != 0 {
		goto b8
	}
	ai = g
	aj = aw
	ak = o
	al = 0
	goto b
b2:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = hQ
	goto aC
b5:
	ic = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[8])))
	e4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e4 {
		E = bY
		L = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e4 + 1
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[8])))
	E = ie
	L = D
	goto f
b6:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu == 0 {
		goto b9
	}
	hV = m.G11
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, eu, hW)
	a = m.M
	if hX == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	ev = Fn410(m, bP)
	a = m.M
	if ev == 0 {
		goto au
	}
	g = ev
	goto aF
b7:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto ca
	}
	h0 = m.G11
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, ey, h1)
	a = m.M
	if h2 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	ez = Fn410(m, bQ)
	a = m.M
	if ez == 0 {
		goto aw
	}
	o = ez
	goto aG
b8:
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h4 = m.G43
	if h3 == h4 {
		goto cb
	}
	ay = o
	ae = 0
	eE = b + 68
	eF = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	h5 = Fn399(m, ay, eE, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h5
	if ae == 0 {
		goto M
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eG {
		goto M
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eH
	if eH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	eI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		fl = aw
		goto av
	}
	bT = 0
	af = Fn572(m, c, az, bT)
	a = m.M
	if af != 0 {
		goto cd
	}
	ai = g
	aj = aw
	ak = 0
	al = bT
	goto b
cb:
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eA {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eA + 1
ce:
	eB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eB + 1
cf:
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eC {
		goto aJ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	if eD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	ay = bR
	ae = bS
	eE = b + 64
	eF = 2
	goto cc
cd:
	eM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eM {
		goto aK
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eN
	if eN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[25])))
	h8 = m.G5
	bU = m.Env.PyNumber_Power(m, h7, D, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	if bU == 0 {
		ai = g
		aj = aw
		ak = af
		al = bT
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ia = m.G43
	if h9 == ia {
		goto cg
	}
	ag = 0
	aA = g
	eS = b + 68
	eT = -2147483646
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ib = Fn399(m, aA, eS, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ib
	if ag == 0 {
		goto N
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eU {
		goto N
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eV
	if eV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	eW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eW {
		goto aL
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eX
	if eX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aM:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e1 {
		goto aN
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e2
	if e2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e3 == 0 {
		b9 = aw
		ca = e0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	E = e3
	L = D
	goto f
cg:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eO {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eO + 1
ci:
	eP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eP {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eP + 1
cj:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto aO
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	ag = bW
	aA = bV
	eS = b + 64
	eT = 3
	goto ch
K:
	b7 = 0
	p = aa
	q = c
	h = b7
	r = e
	i = b7
	s = l
	t = K
	u = b5
	j = b6
	k = b7
	v = E
	w = L
	x = ab
	goto a
bX:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aP
	}
	ii = m.G11
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, e7, ij)
	a = m.M
	if ik != 0 {
		goto ck
	}
	cf = aa
	cg = b + 108
	ch = K
	ci = 5931
	cj = E
	ck = L
	cl = ab
	goto D
aP:
	b0 = Fn410(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	if b0 != 0 {
		F = b0
		goto bZ
	}
	b5 = 5931
	b6 = an
	goto K
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
b0:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < e9 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = e9 + 1
cl:
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	aD = aZ
	fd = b + 64
	ah = b2
	fe = 3
	goto b1
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, g3, b, cV, ck, cl, cW, cm, cX, cn, cY, co, g4, g5, cZ, g6 int32
	var bL, c0, bM, g7, cp, g8, bN, c1, cq, cr, c2, cs, c3, g9, bO, c4 int32
	var a7, ha, c5, c6, hb, hc, hd, r, F, c7, az, c8, c9, he, hf, da int32
	var hg, hh, hi, g, db, dc, hj, hk, dd, hl, hm, hn, k, s, de, bP int32
	var h, df, ho, ct, hp, a8, dg, dh, hq, hr, hs, di, L, ht, hu, cu int32
	var cv, dj, dk, dl, dm, a9, dn, aA, do, C, dp, dq, dr, ds, dt, hv int32
	var hw, du, dv, dw, bQ, cw, hx, dx, dy, dz, dA, dB, dC, hy, cx, bR int32
	var bS, bT, dD, bU, e, ba, c, d, l, N, hz, hA, dE, hB, cy, dF int32
	var cz, dG, dH, cA, cB, dI, dJ, hC, hD, hE, dK, dL, dM, cC, aB, cD int32
	var dN, dO, dP, dQ, dR, dS, cE, hF, aC, Q, o, aD, dT, dU, dV, dW int32
	var dX, dY, hG, dZ, d0, cF, bV, d1, j, d2, d3, bb, d4, d5, d6, d7 int32
	var aE, d8, aF, d9, ea, hH, hI, R, eb, ec, ed, ee, aG, ef, cG, hJ int32
	var eg, bc, hK, aH, eh, ei, ej, ek, el, O, em, en, eo, ep, eq, er int32
	var bW, es, hL, hM, hN, hO, hP, hQ, hR, et, eu, ev, ew, ex, cH, cI int32
	var cJ, ey, i, bX, ez, eA, eB, hS, hT, eC, cK, hU, hV, eD, hW, hX int32
	var bd, be, eE, eF, eG, eH, eI, cL, aI, eJ, eK, eL, eM, eN, eO, cM int32
	var cN, hY, aJ, S, p, aK, eP, eQ, eR, eS, eT, eU, hZ, eV, eW, cO int32
	var bY, eX, n, eY, eZ, bf, e0, e1, e2, e3, h0, e4, e5, cP, bZ, e6 int32
	var f, e7, e8, bg, e9, fa, fb, fc, fd, aL, fe, aM, ff, fg, h1, h2 int32
	var G, fh, fi, fj, bh, b0, T, fk, cQ, h3, fl, bi, h4, aN, fm, fn int32
	var fo, fp, fq, P, fr, fs, ft, fu, fv, fw, b1, fx, h5, h6, h7, h8 int32
	var h9, ia, ib, fy, fz, b2, aO, U, fA, cR, ic, fB, bj, id, q, fC int32
	var fD, fE, fF, fG, fH, D, fI, fJ, fK, ie, ig, ih, ii, fL, fM, ij int32
	var ik, il, im, in, bk, bl, bm, fN, fO, io, ip, fP, fQ, fR, aP, b3 int32
	var cS, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, af, ag, ah, f2, f3 int32
	var iq, ir, bn, cT, is, it, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, bo, bp, bq, br, gl, gm, gn, bs, bt int32
	var bu, ai, V, aj, ak, al, am, an, ao, ap, aq, gp, gq, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, gr, gs, W, X, Y, Z, aa, ab, ac, ad int32
	var cU, H, I, J, K, gt, aZ, a0, a1, a2, a3, a4, a5, a6, gu, gv int32
	var bv, bw, bx, by, bz, bA, bB, b4, b5, b6, b7, b8, b9, ca, gw, gx int32
	var ar, as, at, au, av, aw, gy, gz, gA, gB, t, u, v, w, x, y int32
	var z, A, B, gC, bC, bD, bE, cb, bF, bG, bH, bI, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, E, ax, ay, ae, gL, gM, gN, gO, cc, gP, gQ, cd int32
	var gR, gS, ce, gT, gU, gV, cf, iu, iv, iw, cg, gW, gX, ch, gY, gZ int32
	var ci, g0, g1, g2, bJ, bK int32
	var ix, iy int64
	_, _, _, _, _, _ = ha, hd, hR, ib, in, iw
	cj = 0
	g3 = m.G0
	b = g3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cV = m.G1
	ix = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iy
	if l3 == cj {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck < 0 {
		goto s
	}
	if ck == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto a2
	default:
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 44164
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 30434
	ha = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a4
	}
	c5 = a7 + 6331
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	if l2 < 2 {
		goto a6
	}
	c6 = 3
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c6
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, a7+123345, b)
	a = m.M
j:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ch == 0 {
		goto t
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gY {
		goto t
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gZ
	if gZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ci == 0 {
		goto u
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g0 {
		goto u
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = g1
	if g1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
u:
	g2 = m.G1
	Fn388(m, g2+44153, 6394, g2+2422)
	a = m.M
	bJ = b
	bK = 0
k:
	m.G0 = bJ + 144
	return bK
s:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cg == 0 {
		goto j
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gW {
		goto j
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gX
	if gX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cf + 44164
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cf + 30434
	iu = m.G10
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, cf+123345, b+80)
	a = m.M
	goto s
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c7 + 1
a8:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c8 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = c8 + 1
a9:
	c9 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	he = m.G9
	hf = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[31])))
	if c9 == he {
		goto ba
	}
	hg = m.G28
	if c9 != hg {
		goto bb
	}
ba:
	hh = Fn782(m, az, da)
	a = m.M
	g = hh
bc:
	if g != 0 {
		goto bd
	}
	db = m.G1
	Fn388(m, db+44153, 6411, db+2422)
	a = m.M
	E = b
	ax = r
	ay = F
	ae = 0
l:
	gL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gL {
		goto U
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gM
	if gM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	gN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gN {
		goto V
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gO
	if gO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(E)+128))
	if cc == 0 {
		goto v
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gP {
		goto v
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gQ
	if gQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
v:
	cd = *(*int32)(unsafe.Add(a, uint32(E)+132))
	if cd == 0 {
		goto w
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gR {
		goto w
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gS
	if gS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
w:
	ce = *(*int32)(unsafe.Add(a, uint32(E)+136))
	if ce == 0 {
		bJ = E
		bK = ae
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gT {
		bJ = E
		bK = ae
		goto k
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = gU
	if gU != 0 {
		bJ = E
		bK = ae
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	bJ = E
	bK = ae
	goto k
P:
	switch l2 + -2 {
	case 0:
		cq = cj
		goto W
	case 1:
		goto be
	default:
		goto a3
	}
Q:
	co = 0
	g4 = m.G1
	g5 = Fn524(m, l3, l1+l2<<2, b+112, co, b+128, l2, ck, g4+44164, co)
	a = m.M
	if g5 < co {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cZ != 0 {
		bM = cZ
		goto bf
	}
	g6 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[23])))
	c0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c0 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = bL
bf:
	if 1 < uint32(l2) {
		r = bM
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if g7 == 0 {
		gV = l2
		goto T
	}
	cp = l2 + 1
	if cp == 2 {
		r = bM
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b+128+cp<<2)))
	if g8 == 0 {
		gV = cp
		goto T
	}
	r = bM
	goto e
R:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < cY {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = cY + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	goto Q
S:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cX {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = cX + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm
	goto R
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cW {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = cW + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	goto S
W:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < c2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = c2 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < c3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = c3 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	if cq != 0 {
		r = cq
		goto e
	}
	g9 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[23])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c4 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	r = bO
	goto e
be:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c1 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	cq = bN
	goto W
a4:
	c5 = a7 + 7301
	goto a5
a6:
	c6 = 2
	goto a7
bb:
	hi = m.Env.PyObject_GetItem(m, az, da)
	a = m.M
	g = hi
	goto bc
bd:
	dc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hj = m.G9
	hk = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[32])))
	if dc == hj {
		goto bo
	}
	hl = m.G28
	if dc != hl {
		goto bp
	}
bo:
	hm = Fn782(m, az, dd)
	a = m.M
	k = hm
bq:
	s = 0
	if k != 0 {
		goto br
	}
	de = 0
	t = b
	u = r
	v = F
	w = g
	x = s
	y = k
	z = 6412
	A = de
	B = de
a:
	gC = m.G1
	Fn388(m, gC+44153, z, gC+2422)
	a = m.M
	bC = t
	bD = u
	bE = v
	cb = w
	bF = x
	bG = y
	bH = A
	bI = B
bs:
	gD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gD {
		goto X
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gE
	if gE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
X:
	if bG == 0 {
		goto x
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gF {
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gG
	if gG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
x:
	if bH == 0 {
		goto y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gH {
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gI
	if gI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
y:
	if bI == 0 {
		E = bC
		ax = bD
		ay = bE
		ae = bF
		goto l
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gJ {
		E = bC
		ax = bD
		ay = bE
		ae = bF
		goto l
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gK
	if gK != 0 {
		E = bC
		ax = bD
		ay = bE
		ae = bF
		goto l
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	E = bC
	ax = bD
	ay = bE
	ae = bF
	goto l
bp:
	hn = m.Env.PyObject_GetItem(m, az, dd)
	a = m.M
	k = hn
	goto bq
br:
	bP = 0
	h = m.Env.PyList_New(m, bP)
	a = m.M
	if h == 0 {
		t = b
		u = r
		v = F
		w = g
		x = s
		y = k
		z = 6414
		A = 0
		B = bP
		goto a
	}
	df = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[2])))
	ct = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[33])))
	hp = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ho, ct, hp)
	a = m.M
	if a8 == 0 {
		goto bt
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dg {
		L = a8
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg + 1
	L = a8
Y:
	ht = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hu = m.G43
	if ht == hu {
		goto bu
	}
	a9 = L
	dn = b + 116
	aA = 0
	do = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	C = Fn399(m, a9, dn, do)
	a = m.M
	if aA == 0 {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dp {
		goto z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dq
	if dq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	dr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dr {
		goto Z
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ds
	if ds != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Z:
	if C != 0 {
		goto bw
	}
	t = b
	u = r
	v = F
	w = g
	x = s
	y = k
	z = 6415
	A = h
	B = 0
	goto a
bt:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aa
	}
	hq = m.G11
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, dh, hr)
	a = m.M
	if hs != 0 {
		goto bx
	}
	t = b
	u = r
	v = F
	w = g
	x = s
	y = k
	z = 6415
	A = h
	B = bP
	goto a
aa:
	di = Fn410(m, ct)
	a = m.M
	if di != 0 {
		L = di
		goto Y
	}
	t = b
	u = r
	v = F
	w = g
	x = s
	y = k
	z = 6415
	A = h
	B = bP
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bu:
	cu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dj {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dj + 1
by:
	dk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dk + 1
bz:
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	a9 = cu
	dn = b + 112
	aA = cv
	do = 2
	goto bv
bw:
	dt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hv = m.G20
	if dt == hv {
		goto bA
	}
	hw = m.G21
	if dt != hw {
		goto bB
	}
bA:
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	if du <= 1073741823 {
		goto bC
	}
	bU = 0
	e = C
	ba = 0
A:
	c = r
	d = F
	l = 0
	N = bU
B:
	if ba != 0 {
		goto bD
	}
	hz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hA = m.G20
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hz != hA {
		goto bE
	}
	if dE <= N {
		goto m
	}
	hB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(hB+N<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if dF < 1073741824 {
		dH = dF
		cA = cy
		goto ac
	}
	cB = cy
ad:
	i = cB
	bX = N + 1
bF:
	if l == 0 {
		goto C
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto C
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eA
	if eA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	eB = 0
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[8])))
	eC = Fn558(m, i, hT)
	a = m.M
	if eB <= eC {
		goto bG
	}
	H = 6416
	I = i
	J = eB
	K = e
b:
	gt = 0
	aZ = gt
	a0 = c
	a1 = gt
	a2 = d
	a3 = H
	a4 = I
	a5 = J
	a6 = K
D:
	gu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gu {
		bv = aZ
		bw = a0
		bx = a1
		by = a2
		bz = a3
		bA = a4
		bB = a5
		goto E
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gv
	if gv != 0 {
		bv = aZ
		bw = a0
		bx = a1
		by = a2
		bz = a3
		bA = a4
		bB = a5
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	bv = aZ
	bw = a0
	bx = a1
	by = a2
	bz = a3
	bA = a4
	bB = a5
E:
	if bv == 0 {
		ar = bw
		as = bx
		at = by
		au = bz
		av = bA
		aw = bB
		goto F
	}
	b4 = bv
	b5 = bw
	b6 = bx
	b7 = by
	b8 = bz
	b9 = bA
	ca = bB
bH:
	gw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gw {
		ar = b5
		as = b6
		at = b7
		au = b8
		av = b9
		aw = ca
		goto F
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gx
	if gx != 0 {
		ar = b5
		as = b6
		at = b7
		au = b8
		av = b9
		aw = ca
		goto F
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	ar = b5
	as = b6
	at = b7
	au = b8
	av = b9
	aw = ca
F:
	if as == 0 {
		goto G
	}
	gy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gy {
		goto G
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gz
	if gz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	if aw == 0 {
		t = b
		u = ar
		v = at
		w = g
		x = s
		y = k
		z = au
		A = h
		B = av
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gA {
		t = b
		u = ar
		v = at
		w = g
		x = s
		y = k
		z = au
		A = h
		B = av
		goto a
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gB
	if gB != 0 {
		t = b
		u = ar
		v = at
		w = g
		x = s
		y = k
		z = au
		A = h
		B = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	t = b
	u = ar
	v = at
	w = g
	x = s
	y = k
	z = au
	A = h
	B = av
	goto a
H:
	H = eD
	I = i
	J = cU
	K = e
	goto b
c:
	if ad == 0 {
		bv = W
		bw = X
		bx = Y
		by = Z
		bz = aa
		bA = ab
		bB = ac
		goto E
	}
	aZ = W
	a0 = X
	a1 = Y
	a2 = Z
	a3 = aa
	a4 = ab
	a5 = ac
	a6 = ad
	goto D
n:
	gr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gr {
		W = aQ
		X = aS
		Y = aT
		Z = aU
		aa = aV
		ab = aW
		ac = aX
		ad = aY
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gs
	if gs != 0 {
		W = aQ
		X = aS
		Y = aT
		Z = aU
		aa = aV
		ab = aW
		ac = aX
		ad = aY
		goto c
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	W = aQ
	X = aS
	Y = aT
	Z = aU
	aa = aV
	ab = aW
	ac = aX
	ad = aY
	goto c
d:
	gp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gp {
		goto ae
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gq
	if gq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	if aj == 0 {
		W = ai
		X = ak
		Y = al
		Z = am
		aa = an
		ab = ao
		ac = ap
		ad = aq
		goto c
	}
	aQ = ai
	aR = aj
	aS = ak
	aT = al
	aU = am
	aV = an
	aW = ao
	aX = ap
	aY = aq
	goto n
af:
	if 1073741823 < cx {
		bU = bR
		e = bS
		ba = bT
		goto A
	}
	dD = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		bU = bR
		e = bS
		ba = bT
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bU = bR
	e = bS
	ba = bT
	goto A
bB:
	bQ = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if bQ != 0 {
		goto bI
	}
	cw = 0
	dz = cw
	dA = cw
	dB = cw
bJ:
	dC = 0
	ai = 0
	V = C
	aj = dC
	ak = r
	al = dz
	am = F
	an = 6415
	ao = dC
	ap = dA
	aq = dB
	goto d
bC:
	dv = du + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = dv
	dw = 0
	cx = dv
	bR = dw
	bS = C
	bT = dw
	goto af
bK:
	hy = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = hy
	bR = -1
	bS = bQ
	bT = dx
	goto af
bI:
	hx = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(hx)+112))
	if dx != 0 {
		goto bK
	}
	dy = 0
	dz = dy
	dA = dy
	dB = bQ
	goto bJ
f:
	ai = bs
	V = i
	aj = c
	ak = c
	al = bt
	am = d
	an = eI
	ao = i
	ap = bu
	aq = e
	goto d
ag:
	gn = 0
	bs = 0
	bt = gn
	bu = gn
	goto f
ah:
	bs = eJ
	bt = gm
	bu = 0
	goto f
g:
	gl = 0
	ai = bo
	V = bp
	aj = gl
	ak = c
	al = bq
	am = d
	an = br
	ao = f
	ap = gl
	aq = e
	goto d
ai:
	W = gi
	X = D
	Y = gj
	Z = q
	aa = gk
	ab = f
	ac = 0
	ad = e
	goto c
aj:
	gi = 0
	gj = aO
	gk = 6425
	goto ai
ak:
	aQ = f9
	aR = gb
	aS = gh
	aT = gc
	aU = ga
	aV = gd
	aW = ge
	aX = gf
	aY = gg
	goto n
h:
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f2 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f3
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[34])))
	bn = Fn399(m, ir, b+116, -2147483647)
	a = m.M
	if bn != 0 {
		goto bM
	}
	cT = 0
	f9 = f3
	ga = af
	gb = g
	gc = cT
	gd = 6429
	ge = ag
	gf = cT
	gg = cT
	gh = ah
	goto ak
al:
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	af = fY
	ag = fZ
	ah = f1
	goto h
bN:
	fW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fW {
		af = q
		ag = f
		ah = D
		goto h
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fX
	if fX != 0 {
		af = q
		ag = f
		ah = D
		goto h
	}
	fY = q
	fZ = f
	f0 = e
	f1 = D
	goto al
m:
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dK {
		goto am
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dL
	if dL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
bO:
	cC = m.Env.PyObject_Size(m, d)
	a = m.M
	if cC == -1 {
		goto an
	}
	aB = m.Env.PyLong_FromSsize_t(m, cC)
	a = m.M
	if aB == 0 {
		goto an
	}
	cD = 0
	dN = 6427
	dO = Fn402(m, c, aB)
	a = m.M
	if dO < cD {
		cH = cD
		cI = aB
		cJ = dN
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	if dO == 0 {
		goto bP
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		o = c
		goto o
	}
	dS = dR + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	aC = dS
	Q = c
bQ:
	if 1073741823 < aC {
		o = Q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
	if aC == 1073741823 {
		o = Q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	if aC != 0 {
		o = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	o = Q
o:
	aD = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if aD == 0 {
		cH = cD
		cI = o
		cJ = dN
		goto I
	}
	dT = 0
	dU = Fn675(m, aD, o)
	a = m.M
	if dT <= dU {
		goto bR
	}
	dV = 0
	ai = dT
	V = aD
	aj = o
	ak = c
	al = dV
	am = d
	an = 6427
	ao = l
	ap = dV
	aq = c
	goto d
bD:
	dI = m.T0[ba].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dI != 0 {
		i = dI
		bX = N
		goto bF
	}
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto m
	}
	hC = m.G22
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = Fn440(m, dJ, hD)
	a = m.M
	if hE != 0 {
		goto bS
	}
	H = 6415
	I = l
	J = 0
	K = e
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(cA))) = dH + 1
	cB = cA
	goto ad
bE:
	if dE <= N {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e+16+N<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dG {
		cB = cz
		goto ad
	}
	dH = dG
	cA = cz
	goto ac
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
an:
	H = 6427
	I = l
	J = 0
	K = c
	goto b
I:
	ey = 0
	aQ = cH
	aR = cI
	aS = c
	aT = ey
	aU = d
	aV = cJ
	aW = l
	aX = ey
	aY = c
	goto n
bP:
	cE = m.Env.PyLong_FromSsize_t(m, cC)
	a = m.M
	if cE == 0 {
		H = 6427
		I = l
		J = 0
		K = c
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aC = hF
	Q = cE
	goto bQ
bR:
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	if dU == 0 {
		goto bT
	}
	dY = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if dY != 0 {
		goto bU
	}
	cH = 0
	cI = o
	cJ = 6427
	goto I
p:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
	if bb == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if l == 0 {
		goto K
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	d6 = 6428
	d7 = m.Env.PyObject_Size(m, d)
	a = m.M
	if d7 != -1 {
		goto bV
	}
	t = b
	u = c
	v = d
	w = g
	x = s
	y = k
	z = d6
	A = h
	B = j
	goto a
ar:
	if 1073741823 < cF {
		j = bV
		goto p
	}
	d1 = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d1
	if d1 != 0 {
		j = bV
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = bV
	goto p
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if dZ <= 1073741823 {
		goto bW
	}
	j = o
	goto p
bU:
	hG = *(*int32)(unsafe.Add(a, uint32(o)))
	cF = hG
	bV = dY
	goto ar
bW:
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	cF = d0
	bV = o
	goto ar
bV:
	aE = m.Env.PyLong_FromSsize_t(m, d7)
	a = m.M
	if aE == 0 {
		t = b
		u = c
		v = d
		w = g
		x = s
		y = k
		z = d6
		A = h
		B = j
		goto a
	}
	d8 = 0
	aF = Fn626(m, j, aE, d8)
	a = m.M
	if aF == 0 {
		H = 6428
		I = j
		J = d8
		K = aE
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
as:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[35])))
	R = m.Env.PyNumber_Multiply(m, hI, aF)
	a = m.M
	if R != 0 {
		goto bX
	}
	ev = aF
	ew = 0
	ex = 6428
bY:
	b4 = ev
	b5 = c
	b6 = ew
	b7 = d
	b8 = ex
	b9 = j
	ca = 0
	goto bH
bX:
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eb {
		goto at
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ec
	if ec != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
at:
	ed = 0
	ee = 6428
	aG = m.Env.PyNumber_Negative(m, j)
	a = m.M
	if aG == 0 {
		H = ee
		I = j
		J = ed
		K = R
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ef)+56))
	if cG == 0 {
		goto au
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if hJ == 0 {
		goto au
	}
	eg = m.G5
	bc = m.Env.PySlice_New(m, aG, eg, eg)
	a = m.M
	if bc == 0 {
		goto L
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aH = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eh {
		goto av
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ei
	if ei != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
av:
	if aH == 0 {
		goto L
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ej {
		goto aw
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ek
	if ek != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	el = 0
	O = Fn590(m, R, aH, el)
	a = m.M
	if O != 0 {
		goto bZ
	}
	em = 0
	aQ = el
	aR = aH
	aS = c
	aT = em
	aU = d
	aV = 6428
	aW = j
	aX = em
	aY = R
	goto n
L:
	aZ = aG
	a0 = c
	a1 = 0
	a2 = d
	a3 = ee
	a4 = j
	a5 = ed
	a6 = R
	goto D
ax:
	et = *(*int32)(unsafe.Add(a, uint32(O)))
	if et <= 1073741823 {
		goto b0
	}
	af = d
	ag = j
	ah = c
	goto h
au:
	hN = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hN
	hO = m.G1
	hP = m.G10
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, hO+81690, b+64)
	a = m.M
	goto L
bZ:
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	ep = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ep {
		goto az
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	er = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if er <= bW {
		goto aA
	}
	if bW <= er>>1 {
		goto aA
	}
	es = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < es {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = es + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bW + 1
	hL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(hL+bW<<2))) = O
	goto ax
aA:
	hM = m.Env.PyList_Append(m, h, O)
	a = m.M
	if hM != -1 {
		goto ax
	}
	ev = O
	ew = 0
	ex = 6428
	goto bY
b0:
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eu
	if eu != 0 {
		af = d
		ag = j
		ah = c
		goto h
	}
	fY = d
	fZ = j
	f0 = O
	f1 = c
	goto al
bG:
	if eC == 0 {
		goto b2
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cK
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hV
	eD = 6417
	hW = m.G25
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bd = Fn399(m, hX, b+116, -2147483647)
	a = m.M
	if bd == cK {
		cU = cK
		goto H
	}
	be = 0
	Fn401(m, bd, be, be)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eE {
		cU = be
		goto H
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eF
	if eF != 0 {
		cU = be
		goto H
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	H = eD
	I = i
	J = be
	K = e
	goto b
b2:
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eG + 1
b3:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
b4:
	eI = 6419
	cL = m.Env.PyObject_Size(m, d)
	a = m.M
	if cL == -1 {
		goto ag
	}
	aI = m.Env.PyLong_FromSsize_t(m, cL)
	a = m.M
	if aI == 0 {
		goto ag
	}
	eJ = 0
	eK = Fn402(m, c, aI)
	a = m.M
	if eK < eJ {
		gm = aI
		goto ah
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aB:
	if eK == 0 {
		goto b5
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		p = c
		goto q
	}
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	aJ = eO
	S = c
b6:
	if 1073741823 < aJ {
		p = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 1
	if aJ == 1073741823 {
		p = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	if aJ != 0 {
		p = S
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = S
q:
	aK = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if aK == 0 {
		gm = p
		goto ah
	}
	eP = 0
	eQ = Fn675(m, aK, p)
	a = m.M
	if eQ < eP {
		bs = eP
		bt = p
		bu = aK
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eR {
		goto aC
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eS
	if eS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aC:
	if eQ == 0 {
		goto b7
	}
	eT = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if eT != 0 {
		goto b8
	}
	eU = 0
	bs = eU
	bt = p
	bu = eU
	goto f
b5:
	cM = m.Env.PyLong_FromSsize_t(m, cL)
	a = m.M
	if cM == 0 {
		cN = 0
		bs = cN
		bt = cN
		bu = cN
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cM)))
	aJ = hY
	S = cM
	goto b6
r:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aD
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bf + 1
	if bf == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	e0 = 0
	e1 = Fn573(m, i, n)
	a = m.M
	if e0 <= e1 {
		goto b9
	}
	e2 = 0
	ai = e0
	V = i
	aj = n
	ak = c
	al = e2
	am = d
	an = eI
	ao = i
	ap = e2
	aq = e
	goto d
aE:
	if 1073741823 < cO {
		n = bY
		goto r
	}
	eX = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eX
	if eX != 0 {
		n = bY
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	n = bY
	goto r
b7:
	eV = *(*int32)(unsafe.Add(a, uint32(p)))
	if eV <= 1073741823 {
		goto ca
	}
	n = p
	goto r
b8:
	hZ = *(*int32)(unsafe.Add(a, uint32(p)))
	cO = hZ
	bY = eT
	goto aE
ca:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eW
	cO = eW
	bY = p
	goto aE
b9:
	if e1 == 0 {
		goto cb
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e3 + 1
cc:
	h0 = *(*int32)(unsafe.Add(a, uint32(n)))
	cP = h0
	bZ = i
cd:
	if 1073741823 < cP {
		f = bZ
		goto N
	}
	e6 = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e6
	if e6 != 0 {
		f = bZ
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = bZ
N:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e7 {
		goto aF
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e8
	if e8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
	if bg == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto aG
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	fb = 0
	fc = 6420
	fd = m.Env.PyObject_Size(m, d)
	a = m.M
	if fd == -1 {
		H = fc
		I = f
		J = fb
		K = e
		goto b
	}
	aL = m.Env.PyLong_FromSsize_t(m, fd)
	a = m.M
	if aL == 0 {
		H = fc
		I = f
		J = fb
		K = e
		goto b
	}
	fe = 0
	aM = Fn626(m, f, aL, fe)
	a = m.M
	if aM != 0 {
		goto ce
	}
	bo = fe
	bp = aL
	bq = 0
	br = 6420
	goto g
cb:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(e4 <= 1073741823) {
		f = n
		goto N
	}
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = e5
	cP = e5
	bZ = n
	goto cd
ce:
	ff = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ff {
		goto aH
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fg
	if fg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aH:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[35])))
	G = m.Env.PyNumber_Multiply(m, h2, aM)
	a = m.M
	if G == 0 {
		fh = 0
		aZ = aM
		a0 = c
		a1 = fh
		a2 = d
		a3 = 6420
		a4 = f
		a5 = fh
		a6 = e
		goto D
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto aI
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	bh = 6420
	b0 = 0
	T = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if T == 0 {
		bo = 0
		bp = G
		bq = b0
		br = bh
		goto g
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fk)+56))
	if cQ == 0 {
		goto aJ
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if h3 == 0 {
		goto aJ
	}
	fl = m.G5
	bi = m.Env.PySlice_New(m, T, fl, fl)
	a = m.M
	if bi == 0 {
		bo = T
		bp = G
		bq = b0
		br = bh
		goto g
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aN = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fm {
		goto aK
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fn
	if fn != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aK:
	if aN == 0 {
		bo = T
		bp = G
		bq = b0
		br = bh
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fo {
		goto aL
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fp
	if fp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	fq = 0
	P = Fn590(m, G, aN, fq)
	a = m.M
	if P != 0 {
		goto cf
	}
	fr = 0
	ai = fr
	V = G
	aj = aN
	ak = c
	al = fq
	am = d
	an = bh
	ao = f
	ap = fr
	aq = e
	goto d
cg:
	aP = m.Env.PyLong_FromSsize_t(m, fQ)
	a = m.M
	if aP == 0 {
		goto aj
	}
	b3 = Fn626(m, D, aP, 1)
	a = m.M
	if b3 != 0 {
		goto ch
	}
	cS = 0
	f9 = cS
	ga = q
	gb = aP
	gc = cS
	gd = 6425
	ge = f
	gf = cS
	gg = e
	gh = D
	goto ak
aM:
	gi = fR
	gj = 0
	gk = 6423
	goto ai
aN:
	if fN != 0 {
		goto ci
	}
	fO = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[8])))
	fP = Fn558(m, D, ip)
	a = m.M
	if fP < fO {
		fR = fO
		goto aM
	}
	if fP != 0 {
		goto bN
	}
ci:
	fQ = m.Env.PyObject_Size(m, g)
	a = m.M
	if fQ != -1 {
		goto cg
	}
	goto aj
i:
	W = bk
	X = c
	Y = bl
	Z = d
	aa = bm
	ab = f
	ac = 0
	ad = e
	goto c
aO:
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto aP
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fz
	if fz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	b2 = 6421
	aO = 0
	U = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if U != 0 {
		goto cj
	}
	bk = 0
	bl = aO
	bm = b2
	goto i
aJ:
	h7 = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h7
	h8 = m.G1
	h9 = m.G10
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, h8+81690, b+32)
	a = m.M
	bo = T
	bp = G
	bq = b0
	br = bh
	goto g
cf:
	fs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fs {
		goto aQ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ft
	if ft != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aQ:
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	fw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fw <= b1 {
		goto aS
	}
	if b1 <= fw>>1 {
		goto aS
	}
	fx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fx {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fx + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b1 + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h5+b1<<2))) = P
	goto aO
aS:
	h6 = m.Env.PyList_Append(m, h, P)
	a = m.M
	if h6 != -1 {
		goto aO
	}
	bk = P
	bl = 0
	bm = 6420
	goto i
cj:
	fA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fA)+56))
	if cR == 0 {
		goto aT
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if ic == 0 {
		goto aT
	}
	fB = m.G5
	bj = m.Env.PySlice_New(m, fB, U, fB)
	a = m.M
	if bj == 0 {
		bk = U
		bl = aO
		bm = b2
		goto i
	}
	id = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	q = m.T0[id].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fC {
		goto aU
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fD
	if fD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aU:
	if q == 0 {
		bk = U
		bl = aO
		bm = b2
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto aV
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aV:
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fG {
		goto aW
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fH
	if fH != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	D = Fn394(m, c, f, 1)
	a = m.M
	if D != 0 {
		goto cl
	}
	fI = 0
	W = fI
	X = c
	Y = aO
	Z = q
	aa = 6422
	ab = f
	ac = fI
	ad = e
	goto c
aT:
	ij = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ij
	ik = m.G1
	il = m.G10
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ik+81690, b+48)
	a = m.M
	bk = U
	bl = aO
	bm = b2
	goto i
cl:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto aX
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fK
	if fK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	ie = m.G31
	if q == ie {
		goto aY
	}
	ig = m.G30
	if q == ig {
		goto aY
	}
	ih = m.G5
	if q != ih {
		goto cm
	}
aY:
	ii = m.G31
	fN = base.B2i32(q == ii)
	goto aN
cm:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fL <= fM {
		fN = fM
		goto aN
	}
	fR = fL
	goto aM
ch:
	fS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fS {
		goto aZ
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fT
	if fT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aZ:
	fU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fU {
		c = b3
		d = q
		l = f
		N = bX
		goto B
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fV
	if fV != 0 {
		c = b3
		d = q
		l = f
		N = bX
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = b3
	d = q
	l = f
	N = bX
	goto B
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	f4 = m.Env.PyObject_VectorcallMethod(m, it, b+112, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f5 {
		goto a0
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f6
	if f6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	f7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f7 {
		goto a1
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f8
	if f8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a1:
	if f4 != 0 {
		bC = b
		bD = ah
		bE = af
		cb = g
		bF = f4
		bG = k
		bH = h
		bI = ag
		goto bs
	}
	t = b
	u = ah
	v = af
	w = g
	x = s
	y = k
	z = 6429
	A = h
	B = ag
	goto a
}
func Fn1850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, fQ, b, c, fR, fS, bZ, fT, fU, fV, fW, b0, b1, b2, O, fX int32
	var b3, b4, b5, B, b6, fY, b7, b8, b9, P, ca, cb, cc, aG, fZ, Q int32
	var cd, f0, aH, aI, ce, cf, cg, ch, ci, an, aa, cj, ck, ab, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, f1, aJ, cu, cv, bi, cw, cx, cy, bj int32
	var bk, aK, cz, ac, f2, bl, R, f3, cA, bm, cB, bn, cC, f4, aL, aM int32
	var aN, f5, cD, f6, aO, cE, cF, bo, bp, bq, br, cG, f7, aP, S, k int32
	var n, o, cH, f8, bs, C, f9, cI, ao, cJ, aQ, cK, ga, T, l, h int32
	var p, cL, gb, ad, cM, gc, gd, ge, gf, gg, gh, gi, bt, cN, cO, cP int32
	var cQ, gj, gk, gl, gm, U, gn, gp, ap, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, gq, gr, gs, bu, bv, bw int32
	var gt, c8, c9, da, db, dc, dd, de, gu, gv, V, bx, df, dg, gw, gx int32
	var dh, di, s, by, dj, ae, dk, af, dl, t, d, dm, gy, bz, gz, aq int32
	var dn, do, gA, gB, gC, dp, e, gD, gE, gF, gG, dq, gH, dr, bA, ds int32
	var bB, bC, dt, du, bD, dv, gI, ar, dw, bE, bF, dx, gJ, dy, bG, ag int32
	var gK, gL, gM, aR, bH, dz, bI, dA, gN, dB, bJ, dC, gO, dD, as, bK int32
	var gP, aS, dE, dF, gQ, gR, aT, dG, dH, dI, dJ, dK, dL, aU, aV, dM int32
	var dN, dO, dP, aW, dQ, dR, dS, dT, dU, dV, dW, aX, dX, dY, dZ, d0 int32
	var d1, d2, d3, bL, d4, gS, d5, gT, d6, gU, gV, gW, d7, gX, gY, gZ int32
	var g0, W, d8, d9, ea, eb, ec, ed, ee, g1, aY, ef, eg, bM, bN, aZ int32
	var eh, at, au, av, ei, a0, ej, ek, el, em, en, eo, ep, bO, bP, bQ int32
	var bR, f, bS, aw, eq, g2, bT, er, g3, g4, g5, g6, g7, g8, g9, ha int32
	var ax, hb, hc, bU, ay, es, et, eu, ev, ew, a1, hd, he, hf, ex, az int32
	var aA, ey, ah, ez, ai, eA, aj, a2, hg, hh, aB, hi, eB, eC, a3, a4 int32
	var eD, eE, eF, hj, hk, hl, hm, hn, ho, hp, hq, hr, ak, eG, eH, hs int32
	var ht, hu, hv, hw, hx, hy, al, hz, hA, D, E, F, G, H, I, J int32
	var eI, eJ, u, v, K, w, x, aC, eK, a5, eL, eM, eN, a6, eO, eP int32
	var eQ, eR, hB, hC, hD, aD, hE, eS, eT, eU, eV, aE, eW, eX, eY, hF int32
	var eZ, e0, hG, hH, hI, X, q, y, aF, L, N, hJ, hK, hL, hM, hN int32
	var bV, e1, e2, e3, hO, hP, hQ, hR, bW, r, am, z, A, e4, a7, e5 int32
	var e6, e7, e8, a8, e9, fa, a9, fb, fc, fd, ba, fe, ff, fg, bb, fh int32
	var fi, fj, bc, fk, fl, fm, fn, fo, fp, fq, hS, fr, hT, fs, hU, hV int32
	var hW, ft, hX, hY, hZ, h0, Y, fu, fv, fw, fx, fy, fz, fA, h1, bd int32
	var fB, fC, bX, bY, fD, fE, fF, h2, i, j, be, fG, fH, bf, fI, fJ int32
	var bg, fK, fL, h3, fM, Z, h4, fN, fO int32
	var fP, bh int64
	_, _, _ = ge, gR, g5
	g = 0
	fQ = m.G0
	b = fQ - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fR {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	default:
		fN = b
		fO = g
	}
aV:
	m.G0 = fN + 96
	return fO
b:
	h4 = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	fN = Z
	fO = h4
	goto aV
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1644(m, l0)
	a = m.M
	Z = b
	goto b
a:
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == 0 {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fG {
		goto q
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fH
	if fH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
q:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bf == 0 {
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fI {
		goto r
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fJ
	if fJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
r:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bg == 0 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fK {
		goto s
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fL
	if fL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if h3 == 0 {
		goto d
	}
	Fn1816(m, 0)
	a = m.M
	fM = m.G1
	Fn1633(m, fM+38593, j, fM+1586)
	a = m.M
	goto d
e:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < fF {
		goto d
	}
	h2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h2))) = fF + 1
	goto d
ae:
	if 1073741823 < bY {
		goto e
	}
	fD = bY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fD
	if fD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto e
aW:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == 0 {
		goto t
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fb {
		goto t
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fc
	if fc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ba == fd {
		goto u
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto u
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bb == fg {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fh {
		goto v
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fi
	if fi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
v:
	fj = *(*int32)(unsafe.Add(a, uint32(X)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aF
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fk
	if bc == fk {
		goto w
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fl {
		goto w
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fm
	if fm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto x
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	fp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fp {
		goto y
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fq
	if fq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if y == 0 {
		goto e
	}
	hS = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[38])))
	hT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(hT)+64))
	if fs != 0 {
		goto aX
	}
	hU = m.Env.PyObject_Call(m, y, fr, int32(0))
	a = m.M
	Y = hU
af:
	fu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fu {
		goto ag
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fv
	if fv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	fw = 119
	if Y == 0 {
		i = X
		j = fw
		goto a
	}
	fx = Fn1830(m, l0, Y, b+92)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fy {
		goto ah
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	if fx == 1 {
		goto aY
	}
	if fx != 0 {
		i = X
		j = fw
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	bX = fA
	bY = h1
	goto ae
c:
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = am
	if a7 == 0 {
		goto z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e5 {
		goto z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e6
	if e6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
z:
	if z == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	a8 = 119
	if A == 0 {
		i = r
		j = a8
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e9 {
		i = r
		j = a8
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fa
	if fa != 0 {
		i = r
		j = a8
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = r
	j = a8
	goto a
B:
	hJ = m.G31
	if q == hJ {
		goto ai
	}
	hK = m.G30
	if q == hK {
		goto ai
	}
	hL = m.G5
	if q != hL {
		goto aZ
	}
ai:
	hM = m.G31
	bV = base.B2i32(q == hM)
a0:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto aj
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	if bV < e3 {
		r = X
		am = aF
		z = L
		A = N
		goto c
	}
	if bV != 0 {
		goto aW
	}
	hO = m.Env.PyThreadState_Get(m)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn1662(m, hO, hP, hQ, hR)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	r = X
	am = aF
	z = L
	A = N
	goto c
f:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eK
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 == eK {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eN
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 == eN {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eO {
		goto D
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eP
	if eP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eQ
	eR = m.G1
	Fn1633(m, eR+38549, aC, eR+1586)
	a = m.M
	Fn1817(m, u, b+84, b+88, b+80)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hD
	aD = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if aD == eQ {
		r = u
		am = v
		z = w
		A = x
		goto c
	}
	hE = Fn1671(m, K, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eS {
		goto ak
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eT
	if eT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	eU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eU {
		goto al
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eV
	if eV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		r = u
		am = v
		z = w
		A = x
		goto c
	}
	eW = Fn1830(m, l0, aE, b+92)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto am
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if eW == 1 {
		goto a1
	}
	if eW != 0 {
		r = u
		am = v
		z = w
		A = x
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eZ
	X = u
	q = hF
	y = eZ
	aF = v
	L = w
	N = x
	goto B
g:
	if E == 0 {
		u = D
		v = F
		K = G
		w = H
		x = I
		aC = J
		goto f
	}
	eI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eI {
		u = D
		v = F
		K = G
		w = H
		x = I
		aC = J
		goto f
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eJ
	if eJ != 0 {
		u = D
		v = F
		K = G
		w = H
		x = I
		aC = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = D
	v = F
	K = G
	w = H
	x = I
	aC = J
	goto f
an:
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	Fn1608(m, bS)
	a = m.M
	Fn1608(m, ep)
	a = m.M
	Fn1608(m, bS)
	a = m.M
	Fn1843(m, f, b+64, b+60, b+56)
	a = m.M
	Fn1817(m, f, b+76, b+72, b+68)
	a = m.M
	Fn1835(m, f, b+52, b+48, b+44)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq + 1
a2:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(g2)+36))
	if bT != 0 {
		goto a3
	}
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = er + 28847
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, er+76954, b)
	a = m.M
ao:
	ex = aw
a4:
	az = 0
	Fn1608(m, az)
	a = m.M
	Fn1608(m, az)
	a = m.M
	Fn1608(m, ex)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	if aA != 0 {
		goto a5
	}
	ey = 0
	aj = ey
	a2 = ey
E:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[39])))
	aB = Fn1630(m, hh)
	a = m.M
	if aB != 0 {
		goto a6
	}
	eG = aj
	eH = 125
a7:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1836(m, f, hs, ht, hu)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1836(m, f, hv, hw, hx)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1608(m, hy)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	hz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1608(m, hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1608(m, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	D = f
	E = eG
	F = bO
	G = bP
	H = bQ
	I = bR
	J = eH
	goto g
ap:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = T
	if a0 == 0 {
		goto F
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ej {
		goto F
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ek
	if ek != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	if l == 0 {
		goto G
	}
	el = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < el {
		goto G
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = em
	if em != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if h == 0 {
		D = l1
		E = au
		F = S
		G = k
		H = n
		I = o
		J = av
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		D = l1
		E = au
		F = S
		G = k
		H = n
		I = o
		J = av
		goto g
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		D = l1
		E = au
		F = S
		G = k
		H = n
		I = o
		J = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = l1
	E = au
	F = S
	G = k
	H = n
	I = o
	J = av
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	goto d
aq:
	if 1073741823 < bN {
		at = aZ
		goto h
	}
	eh = bN + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eh
	if eh != 0 {
		at = aZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	at = aZ
	goto h
i:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = S
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	if aX == dX {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dY {
		goto H
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dZ
	if dZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	if o == 0 {
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto J
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	if k == d4 {
		at = bL
		goto h
	}
	gS = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[38])))
	gT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	if d6 != 0 {
		goto a8
	}
	gU = m.Env.PyObject_Call(m, k, d5, int32(0))
	a = m.M
	W = gU
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	ea = 119
	if W == 0 {
		i = l1
		j = ea
		goto a
	}
	eb = Fn1830(m, l0, W, b+92)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	if eb == 1 {
		goto a9
	}
	if eb != 0 {
		i = l1
		j = ea
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(ee)))
	bM = ee
	bN = g1
	aZ = bL
	goto aq
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	if s != 0 {
		goto ba
	}
	dj = 0
	t = dj
	d = dj
K:
	dm = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[40])))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[39])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bz, gz)
	a = m.M
	if aq == 0 {
		goto bb
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		e = aq
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn + 1
	e = aq
au:
	if d == e {
		aS = 1
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+84))
	if -1 < gE {
		goto M
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if gF&64 == 0 {
		goto M
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gG)+84))
	if -1 < dq {
		goto av
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gH&64 == 0 {
		goto av
	}
	dr = 1
	if d == e {
		ar = dr
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bA == 0 {
		goto bc
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if 1 <= ds {
		goto bd
	}
	dw = 0
be:
	aS = dw
L:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if s == 0 {
		goto ax
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gQ == t {
		goto ax
	}
	gR = m.Env.PyException_SetTraceback(m, s, t)
	a = m.M
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = s
	if aT == 0 {
		goto N
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dG {
		goto N
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dH
	if dH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto O
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if t == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	if aS != 0 {
		goto bf
	}
	au = aU
	av = 124
	goto ap
Q:
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		goto n
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto n
o:
	i = l1
	j = 119
	goto a
bg:
	gw = m.G4
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetObject(m, gx, b2)
	a = m.M
	goto o
k:
	bx = 119
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		i = l1
		j = bx
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		i = l1
		j = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	i = l1
	j = bx
	goto a
bh:
	gu = m.G4
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetObject(m, gv, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	V = B
	goto k
aU:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dc
	if l2 == dc {
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dd {
		at = db
		goto h
	}
	de = dd + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = de
	bM = l2
	bN = de
	aZ = db
	goto aq
aT:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c9 {
		goto e
	}
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = da
	bX = l2
	bY = da
	goto ae
aS:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bh
	gr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bh
	bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bh
	bw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gt
	if l2 == 0 {
		r = l1
		am = bu
		z = bv
		A = bw
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c8 {
		X = l1
		q = l2
		y = c7
		aF = bu
		L = bv
		N = bw
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c8 + 1
	X = l1
	q = l2
	y = c7
	aF = bu
	L = bv
	N = bw
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = f8
bi:
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	if C == 0 {
		goto bj
	}
	f9 = m.G5
	if C != f9 {
		goto bk
	}
bj:
	cI = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cI != 0 {
		bs = cI
		goto bi
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	T = ao
	l = ao
	h = ao
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cL + 1
bm:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(gb)+36))
	if ad != 0 {
		goto bn
	}
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM + 28847
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, cM+76954, b+16)
	a = m.M
	goto Q
bo:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aP = f7
	S = aL
	k = ac
	n = aM
	o = aN
	goto R
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fP
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fP
	if l2 != 0 {
		goto bp
	}
	ep = 0
	bO = br
	bP = bp
	bQ = bo
	bR = bq
	goto an
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bl = f2
bq:
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	if R == 0 {
		goto br
	}
	f3 = m.G5
	if R != f3 {
		goto bs
	}
br:
	cA = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cA != 0 {
		bl = cA
		goto bq
	}
	bm = 0
	aL = bm
	aM = bm
	aN = bm
bt:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = Fn1830(m, l0, f5, b+92)
	a = m.M
	if cD == 1 {
		goto bu
	}
	if cD == 0 {
		goto bo
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ep = f6
	bO = aL
	bP = ac
	bQ = aM
	bR = aN
	goto an
ay:
	if 1073741823 < bk {
		ac = aK
		goto p
	}
	cz = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cz
	if cz != 0 {
		ac = aK
		goto p
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	ac = aK
	goto p
aQ:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	if l2 == cw {
		V = bi
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cx {
		ac = bi
		goto p
	}
	cy = cx + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cy
	bj = l2
	bk = cy
	aK = bi
	goto ay
aP:
	fS = m.G5
	if l2 == fS {
		goto bv
	}
	bZ = 114
	if l2 == 0 {
		i = l1
		j = bZ
		goto a
	}
	fT = m.G1
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetString(m, fV, fT+78268)
	a = m.M
	i = l1
	j = bZ
	goto a
bv:
	fW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[41])))
	O = m.Env.X_PyType_Lookup(m, b1, b2)
	a = m.M
	if O == 0 {
		goto bg
	}
	fX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fX)+136))
	if b3 != 0 {
		goto bw
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		B = O
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b4 + 1
	B = O
az:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	fY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[42])))
	P = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if P == b6 {
		goto bh
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+136))
	if cb != 0 {
		goto bx
	}
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cc + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	Q = P
	cd = ca
bz:
	f0 = m.G43
	if cd == f0 {
		goto bA
	}
	ci = b + 36
	an = Q
	aa = 0
	cj = -2147483648
bB:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = Fn1631(m, an, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if aa == ck {
		goto S
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		goto aA
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = co
	if co != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aA:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	if ab == cp {
		V = B
		goto k
	}
	cq = Fn1830(m, l0, ab, b+92)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto aB
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if cq == 1 {
		goto bC
	}
	if cq != 0 {
		V = B
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(ct)))
	bj = ct
	bk = f1
	aK = B
	goto ay
bw:
	b5 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, O, b0, b1)
	a = m.M
	if b5 == 0 {
		goto o
	}
	B = b5
	goto az
bx:
	aG = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, P, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	if aG == 0 {
		V = B
		goto k
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Q = aG
	cd = fZ
	goto bz
bA:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ce {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ce + 1
bD:
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cf {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cf + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto aC
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aC:
	ci = b + 32
	an = aI
	aa = aH
	cj = 1
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Z = b
	goto b
bs:
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cB + 1
bF:
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
bG:
	f4 = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	aL = R
	aM = bn
	aN = f4
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aO == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cE {
		goto U
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cF
	if cF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Z = b
	goto b
bp:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cG {
		aP = l2
		S = br
		k = bp
		n = bo
		o = bq
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cG + 1
	aP = l2
	S = br
	k = bp
	n = bo
	o = bq
	goto R
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	cJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cJ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ + 1
bH:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
bI:
	ga = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	T = C
	l = aQ
	h = ga
	goto bl
bn:
	gf = m.G5
	if ad == gf {
		gg = m.G1
		gh = m.G10
		gi = *(*int32)(unsafe.Add(a, uint32(gh)))
		m.Env.PyErr_SetString(m, gi, gg+81020)
		a = m.M
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+56))
	if cP == 0 {
		goto aD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if cQ == 0 {
		goto aD
	}
	gj = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, ad, bt)
	a = m.M
	U = gj
aE:
	if U == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	ap = m.Env.PyObject_VectorcallMethod(m, gp, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto aF
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		goto aG
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	if ap == cV {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		goto aH
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	if l == cY {
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	if T == c1 {
		goto W
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto W
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c4
	if h == c4 {
		goto X
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto i
aD:
	if cO == 0 {
		goto bJ
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if gk != 0 {
		gl = Fn1839(m, ad, bt)
		a = m.M
		U = gl
		goto aE
	}
bJ:
	gm = Fn1840(m, ad, bt)
	a = m.M
	U = gm
	goto aE
ba:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dk {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dk + 1
bK:
	af = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	if af == 0 {
		t = 0
		d = ae
		goto K
	}
	dl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dl {
		t = af
		d = ae
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dl + 1
	t = af
	d = ae
	goto K
bb:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bL
	}
	gA = m.G11
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, do, gB)
	a = m.M
	if gC == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dp = Fn1636(m, bz)
	a = m.M
	if dp != 0 {
		e = dp
		goto au
	}
bM:
	au = s
	av = 125
	goto ap
M:
	gP = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aS = gP
	goto L
av:
	if dq&67108864 == 0 {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bE {
		goto bN
	}
	bK = 0
aI:
	aS = bK
	goto L
j:
	dw = ar
	goto be
bc:
	bD = d
bO:
	if bD == 0 {
		goto bP
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if dv != e {
		bD = dv
		goto bO
	}
	ar = dr
	goto j
bd:
	bB = bA + 16
	bC = ds + -1
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(bB)))
	du = base.B2i32(dt == e)
	if dt == e {
		ar = du
		goto j
	}
	if bC != 0 {
		bB = bB + 4
		bC = bC + -1
		goto bQ
	}
	ar = du
	goto j
bP:
	gI = m.G14
	ar = base.B2i32(e == gI)
	goto j
bN:
	bF = e + 16
	dx = bE
bR:
	gJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if d == gJ {
		goto bS
	}
	dy = dx + -1
	if dy != 0 {
		bF = bF + 4
		dx = dy
		goto bR
	}
	bG = 0
bT:
	ag = *(*int32)(unsafe.Add(a, uint32(e+16+bG<<2)))
	gK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if -1 < gL {
		goto l
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if gM&64 == 0 {
		goto l
	}
	aR = 1
	if d == ag {
		as = aR
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bH == 0 {
		goto bU
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if dz < 1 {
		goto l
	}
	bI = bH + 16
	dA = dz
bV:
	gN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if gN == ag {
		as = aR
		goto m
	}
	dB = dA + -1
	if dB == 0 {
		goto l
	}
	bI = bI + 4
	dA = dB
	goto bV
bS:
	bK = 1
	goto aI
m:
	bK = as
	goto aI
bW:
	as = 0
	goto m
l:
	dD = bG + 1
	if dD != bE {
		bG = dD
		goto bT
	}
	goto bW
bU:
	bJ = d
bX:
	if bJ == 0 {
		goto bY
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if dC != ag {
		bJ = dC
		goto bX
	}
	as = aR
	goto m
bY:
	gO = m.G14
	if ag == gO {
		as = aR
		goto m
	}
	goto l
bf:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = dM
	if aV == dM {
		goto Y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = T
	if aW == 0 {
		goto Z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto Z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dR
	if dR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto aa
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if h == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto i
a8:
	gV = m.G1
	gW = m.Env.Py_EnterRecursiveCall(m, gV+19374)
	a = m.M
	if gW != 0 {
		goto aJ
	}
	d7 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, k, d5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d7 != 0 {
		W = d7
		goto ar
	}
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX != 0 {
		goto aJ
	}
	gY = m.G1
	gZ = m.G12
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetString(m, g0, gY+55649)
	a = m.M
aJ:
	W = 0
	goto ar
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bL
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ef {
		goto ab
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eg
	if eg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	Z = b
	goto b
aK:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1836(m, f, hm, hn, ho)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1662(m, f, hp, hq, hr)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	u = f
	v = bO
	K = bP
	w = bQ
	x = bR
	aC = 121
	goto f
a3:
	g6 = m.G5
	if bT == g6 {
		g7 = m.G1
		g8 = m.G10
		g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
		m.Env.PyErr_SetString(m, g9, g7+81020)
		a = m.M
		goto ao
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = Fn1844(m, bT, ha)
	a = m.M
	if ax == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	bU = 0
	ay = m.Env.PyObject_VectorcallMethod(m, hc, b+32, int32(-2147483646), bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn1608(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto aL
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	if ay == eu {
		ex = bU
		goto a4
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ev {
		goto aM
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew
	if ew != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aM:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	hd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1608(m, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	he = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1608(m, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	hf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1608(m, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	goto aK
a5:
	ah = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	ez = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ez {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ez + 1
bZ:
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	if ai == 0 {
		aj = ah
		a2 = 0
		goto E
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eA {
		aj = ah
		a2 = ai
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eA + 1
	aj = ah
	a2 = ai
	goto E
a6:
	hi = Fn1668(m, aj, aB)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eB {
		goto aN
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eC
	if eC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	Fn1662(m, f, aj, aA, a2)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	if hi == 0 {
		eG = a3
		eH = 124
		goto a7
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = eD
	if a4 == eD {
		goto ac
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eE {
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ac:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1836(m, f, hj, hk, hl)
	a = m.M
	goto aK
a1:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hH
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	hI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Z = b
	goto b
aZ:
	hN = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bV = hN
	goto a0
aX:
	hV = m.G1
	hW = m.Env.Py_EnterRecursiveCall(m, hV+19374)
	a = m.M
	if hW != 0 {
		goto aO
	}
	ft = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, y, fr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ft != 0 {
		Y = ft
		goto af
	}
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto aO
	}
	hY = m.G1
	hZ = m.G12
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+55649)
	a = m.M
aO:
	Y = 0
	goto af
aY:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fB {
		goto ad
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fC
	if fC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	Z = b
	goto b
}
func Fn1856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, dq, b, c, dr, ds, aT, dt, du, dv, aU, aV, aW, dw, ar, dx int32
	var L, aX, aY, dy, dz, dA, as, at, au, aZ, dB, dC, a0, dD, av, aw int32
	var ax, a1, a2, a3, o, dE, dF, X, ay, a4, a5, a6, a7, D, N, a8 int32
	var a9, ba, v, bb, bc, bd, be, bf, az, dG, bg, bh, w, dH, bi, bj int32
	var dI, dJ, bk, p, dK, bl, bm, x, bn, bo, bp, Y, dL, bq, y, dM int32
	var Z, aA, br, bs, bt, bu, E, O, bv, bw, bx, F, by, bz, bA, bB int32
	var bC, bD, bE, bF, dN, dO, aa, bG, bH, aB, P, f, bI, bJ, dP, aC int32
	var z, dQ, bK, aD, bL, aE, bM, dR, g, h, i, bN, ab, aF, bO, dS int32
	var bP, bQ, A, dT, dU, bR, bS, bT, bU, dV, dW, B, aG, bV, bW, q int32
	var bX, bY, dX, Q, dY, dZ, d0, d1, d2, G, bZ, b0, d3, d4, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, R, ca, aH, cb, cc, ac, d5, d6, cd int32
	var d7, d8, d9, S, T, ce, cf, cg, ch, ci, cj, ck, ea, cl, eb, cm int32
	var ec, ed, j, U, H, r, s, ee, ef, eg, eh, ei, aI, cn, co, ej int32
	var ek, el, em, aJ, I, k, l, cp, ad, cq, cr, cs, ct, ae, cu, cv int32
	var af, cw, cx, cy, ag, cz, cA, cB, ah, cC, cD, cE, ai, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, e, en, cO, eo, cP, ep, eq, er, cQ, es int32
	var et, eu, ev, C, cR, cS, cT, cU, cV, cW, aK, ew, aj, cX, cY, aL int32
	var aM, cZ, c0, t, c1, n, aN, c2, c3, ex, c4, aO, c5, ey, aP, c6 int32
	var ak, c7, c8, ez, c9, aQ, eA, da, eB, eC, u, eD, aR, eE, eF, db int32
	var dc, dd, eG, eH, aS, de, al, df, dg, d, am, dh, di, V, an, dj int32
	var dk, ao, dl, dm, eI, dn, J, W, eJ, do, dp int32
	var ap, aq int64
	_ = dT
	K = 0
	dq = m.G0
	b = dq - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dr {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	default:
		do = b
		dp = K
	}
ai:
	m.G0 = do + 32
	return dp
h:
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+28))
	do = W
	dp = eJ
	goto ai
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1644(m, l0)
	a = m.M
	W = J
	goto h
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if an == 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dj {
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dk
	if dk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eI == 0 {
		J = b
		goto c
	}
	Fn1816(m, 0)
	a = m.M
	dn = m.G1
	Fn1633(m, dn+45185, V, dn+1586)
	a = m.M
	J = b
	goto c
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if am == 0 {
		V = d
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dh {
		V = d
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = di
	if di != 0 {
		V = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	V = d
	goto e
f:
	c0 = 0
	t = m.Env.PyList_New(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	c1 = 156
	if t == c0 {
		d = c1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		c3 = aN
		goto aj
	}
	c2 = aN + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	c3 = c2
aj:
	ex = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ex < 1 {
		aS = c3
		goto ak
	}
	c4 = 0
	aO = c4
	c5 = c4
al:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ey+aO)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c6 + 1
am:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	if ak == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	ez = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[44])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	da = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if da == 0 {
		goto an
	}
	eB = m.T0[da].(func(*base.Module, int32, int32) int32)(m, aQ, c9)
	a = m.M
	u = eB
ao:
	if u == 0 {
		goto C
	}
	eD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eD <= aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aR + 1
	eE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(eE+aR<<2))) = u
D:
	dd = c5 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dd < eG {
		aO = aO + 4
		c5 = dd
		goto al
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = eH
ak:
	if 1073741823 < aS {
		goto E
	}
	de = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if al == 0 {
		J = b
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		J = b
		goto c
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dg
	if dg != 0 {
		J = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	J = b
	goto c
F:
	if 1073741823 < aM {
		goto f
	}
	cZ = aM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cZ
	if cZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto f
b:
	if e == 0 {
		goto f
	}
	en = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[38])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eo)+64))
	if cP != 0 {
		goto aq
	}
	ep = m.Env.PyObject_Call(m, e, cO, int32(0))
	a = m.M
	C = ep
G:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	cT = 153
	if C == 0 {
		d = cT
		goto a
	}
	cU = Fn1830(m, l0, C, b+28)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		goto I
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if cU == 1 {
		goto ar
	}
	if cU != 0 {
		d = cT
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = aK
	aM = ew
	goto F
J:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	e = cM
	goto b
as:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af == 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag == cy {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah == cB {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = U
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF
	if ai == cF {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto p
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if s == 0 {
		e = H
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		e = H
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		e = H
		goto b
	}
	cM = H
	cN = s
	goto J
d:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = I
	if ad == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ae = 153
	if l == 0 {
		d = ae
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		d = ae
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = ae
	goto a
t:
	ee = m.G31
	if j == ee {
		goto K
	}
	ef = m.G30
	if j == ef {
		goto K
	}
	eg = m.G5
	if j != eg {
		goto at
	}
K:
	eh = m.G31
	aI = base.B2i32(j == eh)
au:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto L
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if aI < 0 {
		I = U
		k = r
		l = s
		goto d
	}
	if aI != 0 {
		goto as
	}
	ej = m.Env.PyThreadState_Get(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)+16))
	el = *(*int32)(unsafe.Add(a, uint32(b)+24))
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1662(m, ej, ek, el, em)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	I = U
	k = r
	l = s
	goto d
i:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1608(m, d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1608(m, d6)
	a = m.M
	Fn1608(m, ac)
	a = m.M
	cd = m.G1
	Fn1633(m, cd+45154, 154, cd+1586)
	a = m.M
	Fn1817(m, l1, b+16, b+24, b+20)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	S = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if S == 0 {
		I = g
		k = h
		l = i
		goto d
	}
	T = Fn1671(m, f, S)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
N:
	if T == 0 {
		I = g
		k = h
		l = i
		goto d
	}
	ci = Fn1830(m, l0, T, b+28)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if ci == 1 {
		goto av
	}
	if ci != 0 {
		I = g
		k = h
		l = i
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cl
	j = ea
	U = g
	H = cl
	r = h
	s = i
	goto t
u:
	ca = m.G1
	Fn1633(m, ca+32863, 154, ca+1586)
	a = m.M
	aH = 0
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		ac = aH
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		ac = aH
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ac = aH
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aF
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bY + 1
ax:
	dX = m.G2
	Q = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[47])))
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	G = Fn1815(m, dY, dX+855, dZ, q, d0, d1, d2)
	a = m.M
	if G == 0 {
		R = q
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d4 = m.Env.PyList_Extend(m, d3, G)
	a = m.M
	if d4 == -1 {
		ac = G
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	if h == b3 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if i == 0 {
		e = f
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		e = f
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 == 0 {
		cM = f
		cN = i
		goto J
	}
	e = f
	goto b
g:
	aG = 153
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		d = aG
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		d = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = aG
	goto a
ay:
	dV = m.G4
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetObject(m, dW, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	B = p
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aC = dP
az:
	z = *(*int32)(unsafe.Add(a, uint32(aC)))
	if z == 0 {
		goto aA
	}
	dQ = m.G5
	if z != dQ {
		goto aB
	}
aA:
	bK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bK != 0 {
		aC = bK
		goto az
	}
	aD = 0
	g = aD
	h = aD
	i = aD
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[50])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[51])))
	if bO < 1 {
		goto T
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dS != 32 {
		goto T
	}
	bP = m.G1
	bQ = bO + -1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[51]))) = bQ
	A = *(*int32)(unsafe.Add(a, uint32(bP+913364+bQ<<2)+1284))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(A))) = aq
	dT = m.Env.PyObject_Init(m, A, ab)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	q = A
	goto P
U:
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dF = m.G43
	if dE == dF {
		goto aD
	}
	D = 0
	N = o
	a8 = b + 8
	a9 = -2147483648
aE:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	v = Fn1631(m, N, a8, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if D == ba {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto V
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf
	az = 153
	if v == bf {
		d = az
		goto a
	}
	dG = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[41])))
	w = m.Env.X_PyType_Lookup(m, bg, bh)
	a = m.M
	if w == 0 {
		goto aF
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+136))
	if bi != 0 {
		goto aG
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		p = w
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
	p = w
W:
	dK = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[42])))
	x = m.Env.X_PyType_Lookup(m, bl, bm)
	a = m.M
	if x == 0 {
		goto ay
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+136))
	if bo != 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bq = bn
	y = x
aJ:
	dM = m.G43
	if bq == dM {
		goto aK
	}
	E = 0
	O = y
	bv = -2147483648
	bw = b + 8
aL:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = Fn1631(m, O, bw, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if E == bx {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto X
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	if F == bC {
		B = p
		goto g
	}
	bD = Fn1830(m, l0, F, b+28)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto Y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bD == 1 {
		goto aM
	}
	if bD != 0 {
		B = p
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aB = dN
	P = dO
	f = p
	goto x
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		goto aN
	}
	d = 153
	goto a
ag:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	av = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ap
	ax = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dD
	if l2 == 0 {
		I = av
		k = aw
		l = ax
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a1 {
		j = l2
		U = av
		H = a0
		r = aw
		s = ax
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1 + 1
	j = l2
	U = av
	H = a0
	r = aw
	s = ax
	goto t
af:
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	if l2 == 0 {
		B = at
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aZ {
		aB = l2
		P = au
		f = at
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aZ + 1
	aB = l2
	P = au
	f = at
	goto x
ae:
	ds = m.G5
	if l2 == ds {
		goto aO
	}
	aT = 141
	if l2 == 0 {
		d = aT
		goto a
	}
	dt = m.G1
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetString(m, dv, dt+78268)
	a = m.M
	d = aT
	goto a
aO:
	aU = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aU == 0 {
		V = 152
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[40])))
	ar = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	dx = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dw, ar, dx)
	a = m.M
	if L == aV {
		goto aP
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	o = L
	goto U
aP:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto Z
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, aY, dz)
	a = m.M
	if dA != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = 153
	goto a
Z:
	as = Fn1636(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	if as != 0 {
		o = as
		goto U
	}
	d = 153
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3
	aL = l2
	aM = a3
	goto F
aD:
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a4 + 1
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a5 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto aa
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	D = ay
	N = X
	a8 = b + 4
	a9 = 1
	goto aE
aG:
	bk = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, w, v, bg)
	a = m.M
	if bk == 0 {
		d = az
		goto a
	}
	p = bk
	goto W
aF:
	dI = m.G4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetObject(m, dJ, bh)
	a = m.M
	d = az
	goto a
aH:
	Y = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, x, v, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if Y == 0 {
		B = p
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bq = dL
	y = Y
	goto aJ
aK:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aU:
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bs + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto ab
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	E = aA
	O = Z
	bv = 1
	bw = b + 4
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = b
	goto h
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bL + 1
aW:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bM {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM + 1
aX:
	dR = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	g = z
	h = aE
	i = dR
	goto aC
T:
	dU = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	bR = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if bR != 0 {
		q = bR
		goto P
	}
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		R = bS
		goto u
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	R = bU
	goto u
av:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eb
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cm
	ec = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	ed = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ed
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	W = b
	goto h
at:
	ei = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aI = ei
	goto au
aq:
	eq = m.G1
	er = m.Env.Py_EnterRecursiveCall(m, eq+19374)
	a = m.M
	if er != 0 {
		goto ac
	}
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, e, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cQ != 0 {
		C = cQ
		goto G
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es != 0 {
		goto ac
	}
	et = m.G1
	eu = m.G12
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	m.Env.PyErr_SetString(m, ev, et+55649)
	a = m.M
ac:
	C = 0
	goto G
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	W = b
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	d = c1
	goto a
an:
	eC = m.Env.PyObject_GetAttr(m, aQ, c9)
	a = m.M
	u = eC
	goto ao
ap:
	eF = m.Env.PyList_Append(m, t, u)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	if eF != 0 {
		goto C
	}
	goto D
	goto D
}
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, fF, b, c, fG, fH, b0, fI, fJ, fK, bi, fL, fM, fN, T, fO int32
	var fP, F, b1, b2, b3, b4, b5, b6, fQ, bj, G, fR, b7, bk, b8, bl int32
	var b9, fS, d, e, f, bm, ca, fT, p, fU, aE, cb, fV, fW, fX, fY int32
	var cc, fZ, cd, f0, f1, H, f2, f3, bn, bo, ce, cf, cg, ch, ad, ci int32
	var U, cj, V, ck, cl, cm, cn, co, cp, f4, cq, cr, I, f5, cs, ct int32
	var bp, bq, br, bs, cu, bt, f6, f7, f8, cv, cw, cx, cy, cz, cA, cB int32
	var cC, f9, ga, gb, gc, bu, cD, gd, cE, cF, J, bv, cG, cH, bw, ge int32
	var w, bx, gf, aF, by, cI, cJ, cK, cL, ae, cM, cN, cO, cP, aG, aH int32
	var cQ, cR, cS, cT, gg, cU, cV, bz, cW, cX, W, af, gh, gi, x, gj int32
	var cY, gk, cZ, gl, gm, q, c0, c1, gn, aI, c2, gp, gq, gr, gs, c3 int32
	var gt, c4, gu, gv, u, gw, aJ, c5, gx, gy, gz, gA, c6, gB, c7, gC int32
	var gD, K, gE, gF, X, ag, c8, c9, bA, bB, da, db, L, aK, Y, aL int32
	var gG, gH, y, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, ah int32
	var do, dp, dq, dr, gI, gJ, gK, gL, gM, gN, bC, ai, aj, ak, Z, ds int32
	var dt, du, dv, aM, dw, dx, dy, aN, dz, dA, dB, N, gO, dC, gP, dD int32
	var gQ, gR, gS, dE, gT, gU, gV, gW, O, dF, dG, bD, dH, dI, gX, gY int32
	var al, dJ, dK, dL, bE, bF, dM, am, an, ao, ap, aq, dN, dO, dP, dQ int32
	var dR, dS, dT, aO, bG, aP, aQ, bH, bI, bJ, bK, aR, gZ, g0, dU, bL int32
	var bM, bN, ar, aS, r, dV, dW, dX, dY, g1, g2, g3, g4, g5, bO, dZ int32
	var d0, d1, g6, bP, g7, g8, g9, s, g, h, i, aT, d2, d3, d4, aU int32
	var d5, d6, d7, d8, d9, aV, ea, eb, ec, ed, ha, aW, P, z, hb, ee int32
	var hc, ef, hd, he, hf, A, B, C, hg, aX, eg, hh, hi, hj, eh, hk int32
	var hl, v, hm, ei, hn, ho, hp, hq, hr, aY, aZ, ej, ek, el, em, as int32
	var en, aa, eo, hs, ab, ep, eq, er, es, et, eu, ev, ew, ex, bQ, ey int32
	var ez, at, au, av, eA, eB, eC, eD, eE, eF, a0, eG, eH, ht, hu, hv int32
	var hw, bR, eI, bS, eJ, hx, eK, bT, eL, hy, hz, bU, eM, ac, eN, hA int32
	var Q, eO, hB, hC, hD, eP, hE, eQ, hF, hG, hH, aw, eR, eS, eT, eU int32
	var eV, bV, eW, eX, ax, eY, ay, az, bW, eZ, e0, e1, a1, e2, e3, e4 int32
	var e5, e6, e7, a2, e8, e9, fa, a3, fb, fc, fd, fe, ff, fg, fh, hI int32
	var hJ, a4, a5, a6, aA, fi, bX, fj, fk, R, hK, hL, hM, hN, hO, hP int32
	var j, k, l, t, n, fl, a7, fm, fn, fo, fp, fq, fr, D, E, fs int32
	var a8, a9, ba, bb, bc, ft, fu, aB, bd, S, be, bf, fv, fw, bg, fx int32
	var fy, hQ, fz, fA, fB, fC, hR, aC, bh, aD, hS, fD, fE int32
	var bY, bZ int64
	_, _, _, _, _, _ = fX, gr, gz, hj, hp, hD
	o = 0
	fF = m.G0
	b = fF - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fG {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	default:
		fD = b
		fE = o
	}
aH:
	m.G0 = fD + 160
	return fE
f:
	hS = *(*int32)(unsafe.Add(a, uint32(aD)+156))
	fD = aD
	fE = hS
	goto aH
g:
	*(*int32)(unsafe.Add(a, uint32(aC)+56)) = -1
	Fn7970(m, aC)
	a = m.M
	aD = bh
	goto f
b:
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		aC = l0
		bh = b
		goto g
	}
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(hR))) = fC + 1
	aC = l0
	bh = b
	goto g
Q:
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	goto b
h:
	bf = *(*int32)(unsafe.Add(a, uint32(S)+148))
	if bf == 0 {
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto m
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if bg == 0 {
		goto n
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto n
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	hQ = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	if hQ == 0 {
		aC = aB
		bh = S
		goto g
	}
	fz = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, fz+37984, be, fz+1478)
	a = m.M
	aC = aB
	bh = S
	goto g
R:
	ft = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ft {
		aB = a8
		bd = a9
		S = ba
		be = bc
		goto h
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fu
	if fu != 0 {
		aB = a8
		bd = a9
		S = ba
		be = bc
		goto h
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aB = a8
	bd = a9
	S = ba
	be = bc
	goto h
c:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fs == 0 {
		aB = l0
		bd = D
		S = b
		be = E
		goto h
	}
	a8 = l0
	a9 = D
	ba = b
	bb = fs
	bc = E
	goto R
a:
	fl = *(*int32)(unsafe.Add(a, uint32(j)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = t
	if a7 == 0 {
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fm {
		goto o
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fn
	if fn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fo {
		goto p
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fp
	if fp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if n == 0 {
		D = j
		E = l
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fq {
		D = j
		E = l
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fr
	if fr != 0 {
		D = j
		E = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = j
	E = l
	goto c
i:
	aA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fi
	Fn7923(m, fi)
	a = m.M
	Fn8145(m, aA, b+140, b+124, b+120)
	a = m.M
	Fn8136(m, aA, b+144, b+132, b+136)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fj {
		goto S
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fk
	if fk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
S:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	hK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8142(m, aA, hK, hL, hM)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn7987(m, aA, hN, hO, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	j = aA
	k = a4
	l = 390
	t = a5
	n = a6
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	hI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hJ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aD = b
	goto f
T:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = e0
	if e0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
U:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == e1 {
		goto q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e2 {
		goto q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e3
	if e3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e4
	if az == e4 {
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e5 {
		goto r
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e6
	if e6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e7
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a2 == e7 {
		goto s
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e8 {
		goto s
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e9
	if e9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = eY
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fb
	if a3 == fb {
		goto t
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fc {
		goto t
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fd
	if fd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if ax == 0 {
		goto u
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fe {
		goto u
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ff
	if ff != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	if ay == 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fg {
		goto b
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fh
	if fh == 0 {
		fA = ay
		goto Q
	}
	goto b
j:
	eM = m.G1
	Fn7957(m, eM+37948, 383, eM+1478)
	a = m.M
	Fn8136(m, l1, b+128, b+152, b+148)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eN {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(hA)+16))
	if Q != 0 {
		goto aK
	}
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eO + 66589
	hB = m.G15
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, eO+76954, b)
	a = m.M
	a4 = g
	a5 = h
	a6 = i
	goto i
v:
	if bU == 0 {
		j = l1
		k = g
		l = aW
		t = h
		n = i
		goto a
	}
	goto j
aL:
	ht = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+84))
	if -1 < hu {
		goto k
	}
	if -1 < ee {
		goto k
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if hv&1073741824 == 0 {
		goto k
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if hw&64 == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if bR == 0 {
		goto aM
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if eI < 1 {
		j = l1
		k = g
		l = aW
		t = h
		n = i
		goto a
	}
	bS = bR + 16
	eJ = eI
aN:
	hx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if hx == z {
		goto j
	}
	eK = eJ + -1
	if eK == 0 {
		j = l1
		k = g
		l = aW
		t = h
		n = i
		goto a
	}
	bS = bS + 4
	eJ = eK
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aD = b
	goto f
V:
	if at == 0 {
		goto x
	}
	eA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eA {
		goto x
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eB
	if eB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if au == 0 {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	if av == 0 {
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eE {
		goto b
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eF
	if eF != 0 {
		goto b
	}
	fA = av
	goto Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	if aX != 0 {
		goto aP
	}
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eg + 40090
	hh = m.G15
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, eg+76954, b+32)
	a = m.M
	j = l1
	k = A
	l = 392
	t = B
	n = C
	goto a
aQ:
	Fn7923(m, bL)
	a = m.M
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ef
	Fn7923(m, bM)
	a = m.M
	Fn7923(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ef
	hd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	he = *(*int32)(unsafe.Add(a, uint32(b)+136))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8142(m, l1, hd, he, hf)
	a = m.M
	A = aO
	B = aP
	C = aQ
	goto z
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aT == 0 {
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d2 {
		goto A
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d3
	if d3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d4
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == d4 {
		goto B
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d5 {
		goto B
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d6
	if d6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d7
	if s == d7 {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d8 {
		goto C
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d9
	if d9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aV == 0 {
		goto D
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ea {
		goto D
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eb
	if eb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
D:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ha = m.G70
	aW = 383
	if ed == ec {
		j = l1
		k = g
		l = aW
		t = h
		n = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ha)))
	if P == z {
		goto j
	}
	hb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hb)+84))
	if ee&67108864 == 0 {
		goto aL
	}
	hc = Fn8139(m, P, z)
	a = m.M
	bU = hc
	goto v
E:
	Fn7923(m, bI)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn7923(m, bG)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn7923(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn7923(m, bH)
	a = m.M
	Fn7923(m, bJ)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn7923(m, g0)
	a = m.M
	dU = m.G1
	Fn7957(m, dU+37948, bK, dU+1478)
	a = m.M
	Fn8136(m, l1, b+152, b+148, b+128)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	ar = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if ar == aR {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	r = Fn7994(m, aS, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dV {
		goto W
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dW
	if dW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dX {
		goto X
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY
	if dY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	if r == 0 {
		goto F
	}
	g1 = m.G31
	if r == g1 {
		goto Y
	}
	g2 = m.G30
	if r == g2 {
		goto Y
	}
	g3 = m.G5
	if r != g3 {
		goto aR
	}
Y:
	g4 = m.G31
	bO = base.B2i32(r == g4)
aS:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		goto Z
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d1
	if bO < d1 {
		goto F
	}
	if bO != 0 {
		goto aQ
	}
	g6 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7987(m, g6, bL, bM, bN)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
F:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8142(m, l1, g7, g8, g9)
	a = m.M
	s = aR
	g = aO
	h = aP
	i = aQ
	goto d
aa:
	dT = 0
	aO = dN
	bG = dO
	aP = dP
	aQ = dQ
	bH = dT
	bI = dR
	bJ = dT
	bK = dS
	goto E
e:
	dN = am
	dO = 0
	dP = an
	dQ = ao
	dR = ap
	dS = aq
	goto aa
G:
	dM = 0
	aO = d
	bG = dM
	aP = e
	aQ = f
	bH = bE
	bI = W
	bJ = dM
	bK = bF
	goto E
l:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dL
	s = dL
	g = d
	h = e
	i = f
	goto d
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto l
aT:
	gX = m.G4
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	m.Env.PyErr_SetObject(m, gY, cF)
	a = m.M
	al = bu
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bC
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	if Z == ds {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	aM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aM == dv {
		goto K
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		goto K
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dx
	if dx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aN == dy {
		goto L
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
L:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if N == dB {
		A = ai
		B = aj
		C = ak
		goto z
	}
	gO = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[53])))
	gP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gP)+64))
	if dD != 0 {
		goto aU
	}
	gQ = m.Env.PyObject_Call(m, N, dC, int32(0))
	a = m.M
	O = gQ
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	dF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dF {
		goto ac
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dG
	if dG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	if O == bD {
		s = bD
		g = ai
		h = aj
		i = ak
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	A = ai
	B = aj
	C = ak
	goto z
ae:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cD
	gd = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[54])))
	J = m.Env.X_PyType_Lookup(m, cE, cF)
	a = m.M
	if J == cD {
		goto aT
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bv)+136))
	if cG != 0 {
		goto aV
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		w = J
		bx = bv
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cH + 1
	w = J
	bx = bv
af:
	gf = m.G43
	if bx == gf {
		goto aW
	}
	ae = w
	cM = -2147483648
	cN = b6
	cO = 0
aX:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	aG = Fn7949(m, ae, cN, cM)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aH == cP {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto ag
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	if aG != 0 {
		goto aY
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	al = gg
	goto H
aZ:
	gb = m.G4
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetObject(m, gc, cr)
	a = m.M
	goto l
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bZ
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bZ
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f9
	if l2 != 0 {
		ax = cz
		eY = cC
		ay = cB
		az = cA
		goto T
	}
	a4 = cz
	a5 = cC
	a6 = cB
	goto i
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	if l2 != 0 {
		at = cx
		au = cw
		av = cy
		goto V
	}
	j = l1
	k = cx
	l = 392
	t = cw
	n = cy
	goto a
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bY
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cu
	bt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bY
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f7
	if l2 != 0 {
		goto a0
	}
	am = br
	an = bq
	ao = bs
	ap = cu
	aq = 384
	goto e
aD:
	fH = m.G5
	if l2 == fH {
		goto a1
	}
	b0 = 378
	if l2 == 0 {
		D = l1
		E = b0
		goto c
	}
	fI = m.G1
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+78268)
	a = m.M
	D = l1
	E = b0
	goto c
a1:
	bi = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56])))
	fN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	T = Fn7945(m, fM, b+96, 1, fN, 2)
	a = m.M
	if T == 0 {
		D = l1
		E = 380
		goto c
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[55])))
	F = Fn7946(m, T, fP)
	a = m.M
	if F == 0 {
		a8 = l0
		a9 = l1
		ba = b
		bb = T
		bc = 380
		goto R
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b1 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto ah
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto ai
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	b6 = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bj = fQ
a3:
	G = *(*int32)(unsafe.Add(a, uint32(bj)))
	if G == 0 {
		goto a4
	}
	fR = m.G5
	if G != fR {
		goto a5
	}
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if b7 != 0 {
		bj = b7
		goto a3
	}
	bk = 0
	d = bk
	e = bk
	f = bk
a6:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ca {
		p = bm
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ca + 1
	fT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = fT
a7:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(fU)+16))
	if aE != 0 {
		goto a8
	}
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb + 66589
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, cb+76954, b+16)
	a = m.M
	s = p
	g = d
	h = e
	i = f
	goto d
a5:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b8 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b8 + 1
a9:
	bl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b9 + 1
ba:
	fS = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	d = bl
	e = G
	f = fS
	goto a6
a8:
	fY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[58])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cd == 0 {
		goto bb
	}
	f0 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, aE, cc)
	a = m.M
	H = f0
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	if H == 0 {
		s = p
		g = d
		h = e
		i = f
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f3 = m.G43
	if f2 == f3 {
		goto bd
	}
	ad = p
	ci = b6
	U = 0
	cj = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	V = Fn7949(m, ad, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	if U == 0 {
		goto N
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto N
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cm {
		goto aj
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	if cn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto ak
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	if V != 0 {
		goto bf
	}
	s = 0
	g = d
	h = e
	i = f
	goto d
bb:
	f1 = m.Env.PyObject_GetAttr(m, aE, cc)
	a = m.M
	H = f1
	goto bc
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ce {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ce + 1
bg:
	cf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cf {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cf + 1
bh:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		goto al
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	ad = bn
	ci = b + 96
	U = bo
	cj = 2
	goto be
bf:
	f4 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[59])))
	I = m.Env.X_PyType_Lookup(m, cq, cr)
	a = m.M
	if I == 0 {
		goto aZ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(f5)+136))
	if cs != 0 {
		goto bi
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ct + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	bu = I
	goto ae
bi:
	bp = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, I, V, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp
	if bp != 0 {
		bu = bp
		goto ae
	}
	s = 0
	g = d
	h = e
	i = f
	goto d
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cv {
		bC = l2
		ai = br
		aj = bq
		ak = bs
		Z = bt
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cv + 1
	bC = l2
	ai = br
	aj = bq
	ak = bs
	Z = bt
	goto I
aV:
	bw = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, J, V, cE)
	a = m.M
	if bw == 0 {
		al = bu
		goto H
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	w = bw
	bx = ge
	goto af
aW:
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cI {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cI + 1
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cJ + 1
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto am
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	ae = by
	cM = 1
	cN = b + 96
	cO = aF
	goto aX
aY:
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		goto an
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cV
	if cV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
an:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ao:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	Fn8140(m, l1, b+140, b+136, b+132)
	a = m.M
	af = 384
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[60])))
	x = Fn7947(m, gi)
	a = m.M
	if x == W {
		am = d
		an = e
		ao = f
		ap = W
		aq = af
		goto e
	}
	gj = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[61])))
	gk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cZ == 0 {
		goto bm
	}
	gl = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, x, cY)
	a = m.M
	q = gl
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	if q == 0 {
		bE = x
		bF = af
		goto G
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		goto ap
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(gn)+16))
	if aI != 0 {
		goto bo
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2 + 66589
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, c2+76954, b+64)
	a = m.M
	am = d
	an = e
	ao = f
	ap = W
	aq = 386
	goto e
bm:
	gm = m.Env.PyObject_GetAttr(m, x, cY)
	a = m.M
	q = gm
	goto bn
bo:
	gs = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[62])))
	gt = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if c4 == 0 {
		goto bp
	}
	gu = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, aI, c3)
	a = m.M
	u = gu
bq:
	if u != 0 {
		goto br
	}
	am = d
	an = e
	ao = f
	ap = W
	aq = 386
	goto e
bp:
	gv = m.Env.PyObject_GetAttr(m, aI, c3)
	a = m.M
	u = gv
	goto bq
br:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(gw)+16))
	if aJ == 0 {
		c5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5 + 66589
		gx = m.G15
		gy = *(*int32)(unsafe.Add(a, uint32(gx)))
		gz = m.Env.PyErr_Format(m, gy, c5+76954, b+80)
		a = m.M
		bE = u
		bF = 387
		goto G
	}
	gA = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[63])))
	gB = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if c7 == 0 {
		goto bs
	}
	gC = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, aJ, c6)
	a = m.M
	K = gC
bt:
	if K != 0 {
		goto bu
	}
	bE = u
	bF = 387
	goto G
bs:
	gD = m.Env.PyObject_GetAttr(m, aJ, c6)
	a = m.M
	K = gD
	goto bt
bu:
	gE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gF = m.G43
	if gE == gF {
		goto bv
	}
	L = q
	aK = b + 96 | 4
	Y = 0
	aL = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	gG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gG
	gH = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	if y == 0 {
		aO = d
		bG = K
		aP = e
		aQ = f
		bH = u
		bI = 0
		bJ = Y
		bK = af
		goto E
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dc + 1
bw:
	dd = m.Env.PyObject_Vectorcall(m, L, aK, aL, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	Fn7923(m, Y)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		goto aq
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = df
	if df != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	dg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dg {
		goto ar
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dh
	if dh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < di {
		goto as
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dj
	if dj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dl {
		goto at
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	if dm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dn
	ah = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dd == dn {
		dN = d
		dO = dk
		dP = e
		dQ = f
		dR = ah
		dS = af
		goto aa
	}
	do = Fn8133(m, l0, ah, b+156)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dp {
		goto au
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dq
	if dq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	if do == 1 {
		goto bx
	}
	if do != 0 {
		am = d
		an = e
		ao = f
		ap = dr
		aq = af
		goto e
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bC = gI
	ai = d
	aj = e
	ak = f
	Z = gJ
	goto I
bv:
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8 + 1
by:
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c9 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	bA = 2
	bB = b + 96
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		L = X
		aK = bB
		Y = ag
		aL = bA
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		L = X
		aK = bB
		Y = ag
		aL = bA
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	L = X
	aK = bB
	Y = ag
	aL = bA
	goto O
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	gK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gN
	Fn7980(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aD = b
	goto f
aU:
	gR = m.G1
	gS = m.Env.Py_EnterRecursiveCall(m, gR+19374)
	a = m.M
	if gS != 0 {
		goto av
	}
	dE = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, N, dC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dE != 0 {
		O = dE
		goto ab
	}
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT != 0 {
		goto av
	}
	gU = m.G1
	gV = m.G12
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	m.Env.PyErr_SetString(m, gW, gU+55649)
	a = m.M
av:
	O = 0
	goto ab
aR:
	g5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bO = g5
	goto aS
aP:
	eh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eh {
		v = aX
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eh + 1
	hk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	v = hl
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	hm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hm == 0 {
		ei = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei + 53034
		hn = m.G27
		ho = *(*int32)(unsafe.Add(a, uint32(hn)))
		hp = m.Env.PyErr_Format(m, ho, ei+11168, b+48)
		a = m.M
		j = l1
		k = A
		l = 392
		t = B
		n = C
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hr = m.G43
	if hq == hr {
		goto bB
	}
	as = v
	en = -2147483647
	aa = 0
	eo = b + 100
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	hs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hs
	ab = Fn7949(m, as, eo, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	if aa == 0 {
		goto P
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ep {
		goto P
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eq
	if eq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = et
	eu = 392
	if ab == et {
		j = l1
		k = A
		l = eu
		t = B
		n = C
		goto a
	}
	ev = Fn8133(m, l0, ab, b+156)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ew {
		goto ax
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ex
	if ex != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if ev == 1 {
		goto aO
	}
	if ev != 0 {
		j = l1
		k = A
		l = eu
		t = B
		n = C
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ey = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ey {
		goto ay
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ez
	if ez != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	at = A
	au = B
	av = C
	goto V
bB:
	aY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ej {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej + 1
bD:
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ek {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ek + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	el = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < el {
		goto az
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = em
	if em != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	as = aZ
	en = 2
	aa = aY
	eo = b + 96
	goto bC
k:
	hz = m.Env.PyErr_GivenExceptionMatches(m, P, z)
	a = m.M
	bU = hz
	goto v
aM:
	bT = P
bF:
	if bT == 0 {
		goto bG
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if eL != z {
		bT = eL
		goto bF
	}
	goto j
bG:
	hy = m.G14
	bU = base.B2i32(z == hy)
	goto v
aK:
	eP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eP {
		eQ = ac
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eP + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eQ = hE
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eQ
	hF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hF
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	aw = m.Env.PyObject_VectorcallMethod(m, hH, b+96, int32(-2147483645), int32(0))
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eR {
		goto aA
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eS
	if eS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if aw == 0 {
		a4 = g
		a5 = h
		a6 = i
		goto i
	}
	eT = Fn8133(m, l0, aw, b+156)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eU {
		goto aB
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eV
	if eV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aB:
	if eT == 1 {
		goto aI
	}
	if eT != 0 {
		a4 = g
		a5 = h
		a6 = i
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eW {
		goto aC
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eX
	if eX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ax = g
	eY = h
	ay = i
	az = ac
	goto T
}
func Fn11227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eO, c, aX, eP, an, aY, aB, aZ, aC, a0, eQ, eR, aD, a1, aE, a2 int32
	var ao, eS, eT, eU, eV, eW, a3, aF, aG, a4, eX, a5, a6, aH, K, L int32
	var eY, eZ, e0, e1, a7, e2, a8, a9, b, e3, ba, e4, e5, g, bb, bc int32
	var bd, e6, e7, ap, be, aI, bf, bg, bh, bi, bj, e8, bk, e9, bl, fa int32
	var fb, h, bm, bn, bo, fc, fd, aq, bp, aJ, bq, br, bs, bt, bu, fe int32
	var bv, ff, bw, fg, fh, f, bx, fi, fj, N, aK, by, bz, bA, fk, fl int32
	var fm, fn, fo, fp, fq, fr, bB, bC, fs, O, B, bD, bE, ft, bF, fu int32
	var bG, fv, fw, bH, aL, bI, bJ, fx, bK, fy, bL, fz, fA, P, bM, bN int32
	var fB, fC, bO, fD, bP, fE, fF, r, fG, bQ, fH, bR, fI, fJ, fK, fL int32
	var bS, bT, bU, bV, fM, bW, fN, bX, fO, fP, s, bY, fQ, aM, fR, aa int32
	var bZ, b0, fS, fT, fU, b1, t, fV, b2, fW, b3, fX, fY, D, b4, b5 int32
	var aN, b6, b7, b8, b9, ca, fZ, cb, f0, cc, f1, f2, u, cd, f3, aO int32
	var f4, ab, ce, cf, f5, f6, f7, cg, v, f8, ch, f9, ci, ga, gb, E int32
	var cj, ck, aP, cl, cm, cn, co, cp, gc, cq, gd, cr, ge, gf, w, cs int32
	var gg, aQ, gh, ac, ct, cu, gi, gj, gk, cv, x, gl, cw, gm, cx, gn int32
	var gp, F, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, gq, aR, gr, ad int32
	var cI, cJ, gs, gt, gu, cK, y, gv, cL, gw, cM, gx, gy, C, cN, cO int32
	var cP, gz, cQ, gA, cR, gB, gC, cS, cT, cU, cV, gD, cW, gE, cX, gF int32
	var gG, e, cY, gH, cZ, gI, c0, gJ, gK, z, c1, gL, c2, gM, c3, gN int32
	var gO, Q, c4, c5, gP, gQ, ar, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, gR, aS, gS, ae, dg, dh, gT, gU, gV, di, A, gW, dj, gX, dk int32
	var gY, gZ, R, dl, dm, g0, g1, as, dn, do, dp, dq, dr, ds, g2, dt int32
	var g3, du, g4, g5, g6, g7, dv, g8, dw, g9, dx, ha, hb, hc, hd, dy int32
	var he, dz, hf, dA, hg, hh, hi, hj, dB, dC, hk, hl, at, dD, dE, dF int32
	var dG, hm, dH, hn, dI, ho, hp, i, hq, hr, hs, ht, dJ, dK, dL, dM int32
	var dN, hu, dO, hv, dP, hw, hx, j, dQ, dR, dS, hy, hz, au, dT, aT int32
	var dU, dV, dW, dX, dY, hA, dZ, hB, d0, hC, hD, hE, hF, d1, hG, d2 int32
	var hH, d3, hI, hJ, k, hK, hL, hM, hN, d4, d5, d6, d7, d8, hO, d9 int32
	var hP, ea, hQ, hR, l, eb, ec, ed, hS, hT, av, ee, aU, ef, eg, eh int32
	var ei, ej, hU, ek, hV, el, hW, hX, hY, hZ, em, en, eo, ep, eq, er int32
	var af, ag, ah, S, T, G, U, es, et, aV, n, o, p, q, eu, ev int32
	var ai, aj, ak, aW, V, W, X, Y, ew, ex, H, I, J, ey, ez, eA int32
	var eB, d, eC, Z, aw, eD, eE, ax, eF, eG, al, ay, h0, h1, h2, az int32
	var eH, eI, aA, eJ, eK, eL, am int32
	var h3, h4, h5, eM, eN int64
	var h6 float64
	_, _ = eU, h2
	eO = m.G0
	c = eO - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aX = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eP
	h3 = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = h3
	if l3 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto h
	}
	if an == 0 {
		goto w
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto x
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 7072
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao + 30434
	eS = m.G10
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, ao+123345, c)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aA == 0 {
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto m
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	eL = m.G1
	Fn11106(m, eL+7043, 393, eL+2272)
	a = m.M
	am = 0
j:
	m.G0 = c + 80
	return am
h:
	az = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if az == 0 {
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eH {
		goto i
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eI
	if eI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay + 7072
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 30434
	h0 = m.G10
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, ay+123345, c+32)
	a = m.M
	goto h
ay:
	al = K + 2
	goto c
az:
	al = K + 3
	goto c
k:
	e2 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[68])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ba == 0 {
		goto aA
	}
	e4 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	g = e4
aB:
	bb = 400
	if g == 0 {
		d = bb
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bc + 1
aC:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bd
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	ap = m.Env.PyObject_VectorcallMethod(m, e7, c+64, int32(-2147483647), bd)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto n
	}
	aI = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		bg = aI
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf
aD:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ap == 0 {
		d = bb
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	e8 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[70])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if bl == 0 {
		goto aE
	}
	fa = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, b, bk)
	a = m.M
	h = fa
aF:
	bm = 401
	if h == 0 {
		d = bm
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bn + 1
aG:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bo
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	aq = m.Env.PyObject_VectorcallMethod(m, fd, c+64, int32(-2147483647), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto o
	}
	aJ = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		br = aJ
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto o
	}
	br = bq
aH:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if aq == 0 {
		d = bm
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	fe = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[72])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if bw == 0 {
		goto aI
	}
	fg = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	f = fg
aJ:
	if f != 0 {
		goto aK
	}
	d = 402
a:
	eC = m.G1
	Fn11106(m, eC+7043, d, eC+2272)
	a = m.M
	Z = 0
A:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aw == 0 {
		goto p
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eD {
		goto p
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eE
	if eE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ax == 0 {
		am = Z
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eF {
		am = Z
		goto j
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eG
	if eG != 0 {
		am = Z
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	am = Z
	goto j
B:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		aH = l2
		goto aL
	}
	aF = l2
	aG = c + 56 + l2<<2
	a4 = a3
aM:
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eX == 0 {
		al = aF
		goto c
	}
	a5 = aF + 1
	a6 = a4 + -1
	if a6 != 0 {
		aF = a5
		aG = aG + 4
		a4 = a6
		goto aM
	}
	aH = a5
aL:
	if uint32(l2+1) < 3 {
		goto k
	}
	K = aH
	L = c + 56 + aH<<2
aN:
	eY = *(*int32)(unsafe.Add(a, uint32(L)))
	if eY == 0 {
		al = K
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if eZ != 0 {
		goto aO
	}
	al = K + 1
	goto c
av:
	eV = m.G1
	eW = Fn11177(m, l3, aY, c+64, c+56, l2, an, eV+7072)
	a = m.M
	if eW < 0 {
		goto h
	}
	goto B
w:
	if l2 != 2 {
		goto ax
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a1 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aE
	goto k
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aC
	eQ = m.G1
	eR = Fn11177(m, l3, aY, c+64, c+56, l2, an, eQ+7072)
	a = m.M
	if eR < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto B
aw:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aB
	goto x
aO:
	e0 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if e0 == 0 {
		goto ay
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if e1 == 0 {
		goto az
	}
	a7 = K + 4
	if a7 != 2 {
		K = a7
		L = L + 16
		goto aN
	}
	goto k
aA:
	e5 = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	g = e5
	goto aB
aE:
	fb = m.Env.PyObject_GetAttr(m, b, bk)
	a = m.M
	h = fb
	goto aF
aI:
	fh = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	f = fh
	goto aJ
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G36
	fj = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[73])))
	if bx != fi {
		goto aT
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aK&1 == 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		B = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = by + 1
	B = N
C:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto D
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	ft = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[72])))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fu)+76))
	if bG == 0 {
		goto aV
	}
	fv = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, b, bF, B)
	a = m.M
	bH = fv
aW:
	aL = 0
	if aL <= bH {
		goto aX
	}
	n = B
	o = 402
	p = aL
	q = 0
b:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		ai = o
		aj = p
		ak = q
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		ai = o
		aj = p
		ak = q
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ai = o
	aj = p
	ak = q
q:
	aW = 0
	if aj == aW {
		H = aW
		I = ai
		J = ak
		goto r
	}
	V = aW
	W = ai
	X = aj
	Y = ak
s:
	ew = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ew {
		H = V
		I = W
		J = Y
		goto r
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ex
	if ex != 0 {
		H = V
		I = W
		J = Y
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	H = V
	I = W
	J = Y
r:
	if J == 0 {
		goto t
	}
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto t
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	if H == 0 {
		d = I
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		d = I
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		d = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = I
	goto a
d:
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < es {
		goto E
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = et
	if et != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	aV = 0
	if S == aV {
		ai = T
		aj = U
		ak = aV
		goto q
	}
	n = S
	o = T
	p = U
	q = aV
	goto b
e:
	S = 0
	T = af
	G = ag
	U = ah
	goto d
f:
	if O != 0 {
		B = O
		goto C
	}
	af = 402
	ag = f
	ah = 0
	goto e
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bz != 0 {
		goto aZ
	}
	bC = bB
a0:
	fs = m.Env.PyLong_FromLong(m, bC+1)
	a = m.M
	O = fs
	goto f
aT:
	fp = m.G35
	if bx != fp {
		goto a1
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fq = m.Env.PyFloat_FromDouble(m, base.F64_add(h6, float64(1)))
	a = m.M
	O = fq
	goto f
aU:
	bz = aK & 2
	bA = int32(uint32(aK) >> 3)
	if bA == 1 {
		goto aY
	}
	if bA != 2 {
		goto a2
	}
	h4 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	h5 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	eM = h4<<30 | h5
	if bz != 0 {
		goto a3
	}
	eN = eM
a4:
	fk = m.Env.PyLong_FromLongLong(m, eN+1)
	a = m.M
	O = fk
	goto f
a2:
	fl = m.G36
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+48))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	O = fo
	goto f
a3:
	eN = 0 - eM
	goto a4
a1:
	fr = m.Env.PyNumber_InPlaceAdd(m, f, N)
	a = m.M
	O = fr
	goto f
aZ:
	bC = 0 - bB
	goto a0
aV:
	fw = m.Env.PyObject_SetAttr(m, b, bF, B)
	a = m.M
	bH = fw
	goto aW
aX:
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	fx = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[74])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bL == 0 {
		goto a5
	}
	fz = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, b, bK)
	a = m.M
	P = fz
a6:
	if P != 0 {
		goto a7
	}
	d = 406
	goto a
a5:
	fA = m.Env.PyObject_GetAttr(m, b, bK)
	a = m.M
	P = fA
	goto a6
a7:
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto G
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	fB = m.G5
	if P == fB {
		goto l
	}
	fC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[74])))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if bP == 0 {
		goto a8
	}
	fE = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, b, bO)
	a = m.M
	r = fE
a9:
	if r != 0 {
		goto ba
	}
	d = 407
	goto a
l:
	fM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[75])))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if bX == 0 {
		goto bb
	}
	fO = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, b, bW)
	a = m.M
	s = fO
bc:
	if s != 0 {
		goto bd
	}
	d = 409
	goto a
a8:
	fF = m.Env.PyObject_GetAttr(m, b, bO)
	a = m.M
	r = fF
	goto a9
ba:
	fG = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[76])))
	fH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if bR == 0 {
		goto be
	}
	fI = m.G31
	fJ = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, r, bQ, fI)
	a = m.M
	bS = fJ
bf:
	bT = 0
	if bT <= bS {
		goto bg
	}
	n = r
	o = 407
	p = 0
	q = bT
	goto b
be:
	fK = m.G31
	fL = m.Env.PyObject_SetAttr(m, r, bQ, fK)
	a = m.M
	bS = fL
	goto bf
bg:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto l
bb:
	fP = m.Env.PyObject_GetAttr(m, b, bW)
	a = m.M
	s = fP
	goto bc
bd:
	bY = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[77])))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[78])))
	fR = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, aM, fR)
	a = m.M
	if aa == 0 {
		goto bh
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bZ {
		t = aa
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bZ + 1
	t = aa
H:
	fV = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[79])))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if b3 == 0 {
		goto bi
	}
	fX = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, t, b2)
	a = m.M
	D = fX
bj:
	if D != 0 {
		goto bk
	}
	S = s
	T = 409
	G = t
	U = 0
	goto d
I:
	n = s
	o = 409
	p = aL
	q = 0
	goto b
bh:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto bl
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, b0, fT)
	a = m.M
	if fU == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	b1 = Fn11122(m, aM)
	a = m.M
	if b1 == 0 {
		goto I
	}
	t = b1
	goto H
bi:
	fY = m.Env.PyObject_GetAttr(m, t, b2)
	a = m.M
	D = fY
	goto bj
bk:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto J
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b5
	if b5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	aN = 0
	b6 = Fn11228(m, s, D)
	a = m.M
	if !(aN <= b6) {
		n = s
		o = 409
		p = D
		q = aN
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto K
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if b6 == 0 {
		goto g
	}
	fZ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[80])))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cc == 0 {
		goto bm
	}
	f1 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, b, cb)
	a = m.M
	u = f1
bn:
	if u != 0 {
		goto bo
	}
	d = 411
	goto a
M:
	er = 0
	V = er
	W = 411
	X = u
	Y = er
	goto s
N:
	af = 412
	ag = w
	ah = 0
	goto e
g:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < de {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = de + 1
bp:
	df = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[77])))
	aS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[78])))
	gS = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gR, aS, gS)
	a = m.M
	if ae == 0 {
		goto bq
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		A = ae
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dg + 1
	A = ae
O:
	gW = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[81])))
	gX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dk == 0 {
		goto br
	}
	gY = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, A, dj)
	a = m.M
	R = gY
bs:
	if R != 0 {
		goto bt
	}
	V = A
	W = 416
	X = b
	Y = 0
	goto s
bm:
	f2 = m.Env.PyObject_GetAttr(m, b, cb)
	a = m.M
	u = f2
	goto bn
bo:
	cd = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[77])))
	aO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[82])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f3, aO, f4)
	a = m.M
	if ab == 0 {
		goto bu
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		v = ab
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce + 1
	v = ab
P:
	f8 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[83])))
	f9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if ci == 0 {
		goto bv
	}
	ga = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, v, ch)
	a = m.M
	E = ga
bw:
	if E != 0 {
		goto bx
	}
	n = v
	o = 411
	p = u
	q = aN
	goto b
bu:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto by
	}
	f5 = m.G11
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cf, f6)
	a = m.M
	if f7 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cg = Fn11122(m, aO)
	a = m.M
	if cg == 0 {
		goto M
	}
	v = cg
	goto P
bv:
	gb = m.Env.PyObject_GetAttr(m, v, ch)
	a = m.M
	E = gb
	goto bw
bx:
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	aP = 0
	cl = Fn11229(m, u, E)
	a = m.M
	if !(aP <= cl) {
		S = aP
		T = 411
		G = E
		U = u
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto S
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if cl != 0 {
		goto T
	}
	gc = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[80])))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cr == 0 {
		goto bz
	}
	ge = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, b, cq)
	a = m.M
	w = ge
bA:
	if w != 0 {
		goto bB
	}
	d = 412
	goto a
T:
	cH = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[77])))
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[82])))
	gr = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gq, aR, gr)
	a = m.M
	if ad == 0 {
		goto bC
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		y = ad
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI + 1
	y = ad
U:
	gv = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[84])))
	gw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cM == 0 {
		goto bD
	}
	gx = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, y, cL)
	a = m.M
	C = gx
bE:
	if C != 0 {
		goto bF
	}
	cN = 0
	n = y
	o = 414
	p = cN
	q = cN
	goto b
bz:
	gf = m.Env.PyObject_GetAttr(m, b, cq)
	a = m.M
	w = gf
	goto bA
bB:
	cs = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[77])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[82])))
	gh = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gg, aQ, gh)
	a = m.M
	if ac == 0 {
		goto bG
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		x = ac
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct + 1
	x = ac
V:
	gl = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[85])))
	gm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cx == 0 {
		goto bH
	}
	gn = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, x, cw)
	a = m.M
	F = gn
bI:
	cy = 412
	if F == 0 {
		S = aP
		T = cy
		G = w
		U = x
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	cB = 0
	cC = Fn11229(m, w, F)
	a = m.M
	if cB <= cC {
		goto bJ
	}
	S = F
	T = cy
	G = w
	U = cB
	goto d
bG:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bK
	}
	gi = m.G11
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cu, gj)
	a = m.M
	if gk == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cv = Fn11122(m, aQ)
	a = m.M
	if cv == 0 {
		goto N
	}
	x = cv
	goto V
bH:
	gp = m.Env.PyObject_GetAttr(m, x, cw)
	a = m.M
	F = gp
	goto bI
bJ:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	if cC == 0 {
		goto g
	}
	goto T
bC:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto Z
	}
	gs = m.G11
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cJ, gt)
	a = m.M
	if gu != 0 {
		goto bL
	}
	d = 414
	goto a
Z:
	cK = Fn11122(m, aR)
	a = m.M
	if cK != 0 {
		y = cK
		goto U
	}
	d = 414
	goto a
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bD:
	gy = m.Env.PyObject_GetAttr(m, y, cL)
	a = m.M
	C = gy
	goto bE
bF:
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	gz = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[80])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	if cR == 0 {
		goto bM
	}
	gB = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, b, cQ, C)
	a = m.M
	cS = gB
bN:
	cT = 0
	if cT <= cS {
		goto bO
	}
	af = 414
	ag = C
	ah = cT
	goto e
bM:
	gC = m.Env.PyObject_SetAttr(m, b, cQ, C)
	a = m.M
	cS = gC
	goto bN
bO:
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	gD = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[86])))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cX == 0 {
		goto bP
	}
	gF = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, b, cW)
	a = m.M
	e = gF
bQ:
	if e != 0 {
		goto bR
	}
	d = 415
	goto a
bP:
	gG = m.Env.PyObject_GetAttr(m, b, cW)
	a = m.M
	e = gG
	goto bQ
bR:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
bS:
	gH = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[87])))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if c0 == 0 {
		goto bT
	}
	gJ = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, b, cZ)
	a = m.M
	z = gJ
bU:
	c1 = 415
	if z != 0 {
		goto bV
	}
	n = e
	o = c1
	p = e
	q = 0
	goto b
bT:
	gK = m.Env.PyObject_GetAttr(m, b, cZ)
	a = m.M
	z = gK
	goto bU
bV:
	gL = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[88])))
	gM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if c3 == 0 {
		goto bW
	}
	gN = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, z, c2)
	a = m.M
	Q = gN
bX:
	if Q != 0 {
		goto bY
	}
	n = e
	o = c1
	p = e
	q = z
	goto b
bW:
	gO = m.Env.PyObject_GetAttr(m, z, c2)
	a = m.M
	Q = gO
	goto bX
bY:
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c4 {
		goto ac
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c5
	if c5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Q
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	ar = m.Env.PyObject_VectorcallMethod(m, gQ, c+64, int32(-2147483645), int32(0))
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto ad
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if ar == 0 {
		d = 415
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dc {
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dd
	if dd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto g
ag:
	eq = 0
	V = eq
	W = 416
	X = b
	Y = eq
	goto s
bq:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto bZ
	}
	gT = m.G11
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dh, gU)
	a = m.M
	if gV == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	di = Fn11122(m, aS)
	a = m.M
	if di == 0 {
		goto ag
	}
	A = di
	goto O
br:
	gZ = m.Env.PyObject_GetAttr(m, A, dj)
	a = m.M
	R = gZ
	goto bs
bt:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = R
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	as = m.Env.PyObject_VectorcallMethod(m, g1, c+64, int32(-2147483646), int32(0))
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	if as == 0 {
		d = 416
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ak:
	g2 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[91])))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	du = *(*int32)(unsafe.Add(a, uint32(g3)+76))
	if du == 0 {
		goto b0
	}
	g4 = m.G5
	g5 = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, b, dt, g4)
	a = m.M
	dv = g5
b1:
	if 0 <= dv {
		goto b2
	}
	d = 417
	goto a
b0:
	g6 = m.G5
	g7 = m.Env.PyObject_SetAttr(m, b, dt, g6)
	a = m.M
	dv = g7
	goto b1
b2:
	g8 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[74])))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if dx == 0 {
		goto b3
	}
	ha = m.G5
	hb = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, b, dw, ha)
	a = m.M
	dy = hb
b4:
	if 0 <= dy {
		goto b5
	}
	d = 418
	goto a
b3:
	hc = m.G5
	hd = m.Env.PyObject_SetAttr(m, b, dw, hc)
	a = m.M
	dy = hd
	goto b4
b5:
	he = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[87])))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hf)+76))
	if dA == 0 {
		goto b6
	}
	hg = m.G5
	hh = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, b, dz, hg)
	a = m.M
	dB = hh
b7:
	if 0 <= dB {
		goto b8
	}
	d = 419
	goto a
b6:
	hi = m.G5
	hj = m.Env.PyObject_SetAttr(m, b, dz, hi)
	a = m.M
	dB = hj
	goto b7
b8:
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dC {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dC + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a9
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	at = m.Env.PyObject_VectorcallMethod(m, hl, c+64, int32(-2147483646), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dD {
		goto al
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dE
	if dE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
al:
	if at == 0 {
		d = 420
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	hm = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[93])))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dI == 0 {
		goto ca
	}
	ho = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, b, dH)
	a = m.M
	i = ho
cb:
	if i != 0 {
		goto cc
	}
	d = 422
	goto a
ca:
	hp = m.Env.PyObject_GetAttr(m, b, dH)
	a = m.M
	i = hp
	goto cb
cc:
	hq = m.G31
	if i == hq {
		goto an
	}
	hr = m.G30
	if i == hr {
		goto an
	}
	hs = m.G5
	if i != hs {
		goto cd
	}
an:
	ht = m.G31
	dL = base.B2i32(i == ht)
ce:
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	if dL == 0 {
		goto ap
	}
	hu = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[93])))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dP == 0 {
		goto cf
	}
	hw = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, b, dO)
	a = m.M
	j = hw
cg:
	dQ = 423
	if j == 0 {
		d = dQ
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dR + 1
ch:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dS
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	au = m.Env.PyObject_VectorcallMethod(m, hz, c+64, int32(-2147483647), dS)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto u
	}
	aT = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		dV = aT
		goto ci
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto u
	}
	dV = dU
ci:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if au == 0 {
		d = dQ
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	hA = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[93])))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hB)+76))
	if d0 == 0 {
		goto cj
	}
	hC = m.G5
	hD = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, b, dZ, hC)
	a = m.M
	d1 = hD
ck:
	if 0 <= d1 {
		goto ap
	}
	d = 424
	goto a
cd:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dJ <= dK {
		dL = dK
		goto ce
	}
	af = 422
	ag = i
	ah = dJ
	goto e
ap:
	hG = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[95])))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if d3 == 0 {
		goto cl
	}
	hI = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, b, d2)
	a = m.M
	k = hI
cm:
	if k != 0 {
		goto cn
	}
	d = 425
	goto a
cf:
	hx = m.Env.PyObject_GetAttr(m, b, dO)
	a = m.M
	j = hx
	goto cg
cj:
	hE = m.G5
	hF = m.Env.PyObject_SetAttr(m, b, dZ, hE)
	a = m.M
	d1 = hF
	goto ck
cl:
	hJ = m.Env.PyObject_GetAttr(m, b, d2)
	a = m.M
	k = hJ
	goto cm
cn:
	hK = m.G31
	if k == hK {
		goto ar
	}
	hL = m.G30
	if k == hL {
		goto ar
	}
	hM = m.G5
	if k != hM {
		goto co
	}
ar:
	hN = m.G31
	d6 = base.B2i32(k == hN)
cp:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	if d6 == 0 {
		goto at
	}
	hO = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[95])))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ea == 0 {
		goto cq
	}
	hQ = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, b, d9)
	a = m.M
	l = hQ
cr:
	eb = 426
	if l == 0 {
		d = eb
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ec + 1
cs:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ed
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	av = m.Env.PyObject_VectorcallMethod(m, hT, c+64, int32(-2147483647), ed)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto v
	}
	aU = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		eg = aU
		goto ct
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto v
	}
	eg = ef
ct:
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eh
	if eh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if av == 0 {
		d = eb
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	hU = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[95])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hV)+76))
	if el == 0 {
		goto cu
	}
	hW = m.G5
	hX = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, b, ek, hW)
	a = m.M
	em = hX
cv:
	if 0 <= em {
		goto at
	}
	d = 427
	goto a
co:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto cp
	}
	af = 425
	ag = k
	ah = d4
	goto e
at:
	en = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < eo {
		Z = en
		goto A
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = eo + 1
	Z = ep
	goto A
cq:
	hR = m.Env.PyObject_GetAttr(m, b, d9)
	a = m.M
	l = hR
	goto cr
cu:
	hY = m.G5
	hZ = m.Env.PyObject_SetAttr(m, b, ek, hY)
	a = m.M
	em = hZ
	goto cv
}
func Fn11945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fk, b, bJ, fl, a6, a7, bK, a8, fm, fn, bL, fo, bM, fp, bN, a9 int32
	var fq, aC, fr, fs, ft, aD, bO, bP, ba, bQ, fu, bR, fv, bS, d, c int32
	var bT, bU, bV, bW, fw, bb, fx, ag, bX, aE, fy, fz, fA, aF, bY, bZ int32
	var b0, b1, fB, fC, fD, b2, fE, bc, fF, b3, b4, E, fG, b5, fH, b6 int32
	var fI, fJ, n, fK, bd, b7, b8, fL, fM, aG, be, b9, ca, cb, cc, ah int32
	var cd, Q, ce, cf, o, cg, ch, ci, cj, ck, fN, fO, fP, fQ, fR, fS int32
	var cl, cm, cn, co, cp, cq, fT, cr, cs, fU, bf, fV, ai, ct, cu, fW int32
	var fX, fY, fZ, f0, cv, cw, cx, f1, bg, f2, aj, cy, cz, f3, f4, f5 int32
	var cA, f6, bh, f7, F, f8, cB, f9, cC, ga, gb, t, gc, cD, cE, gd int32
	var ge, aH, bi, cF, cG, cH, cI, ak, cJ, cK, cL, cM, gf, aI, cN, cO int32
	var cP, cQ, cR, gg, u, gh, gi, gj, gk, gl, cS, cT, bj, cU, cV, bk int32
	var cW, gm, bl, gn, al, cX, cY, gp, gq, gr, cZ, gs, bm, gt, c0, c1 int32
	var G, gu, c2, gv, c3, gw, gx, p, gy, bn, c4, c5, gz, gA, aJ, bo int32
	var c6, c7, c8, c9, am, da, R, db, dc, q, dd, de, df, dg, dh, gB int32
	var gC, gD, gE, gF, gG, di, dj, dk, dl, dm, dn, S, gH, gI, gJ, gK int32
	var aK, bp, gL, do, dp, T, l, gM, dq, dr, gN, bq, gO, an, ds, aL int32
	var dt, gP, gQ, gR, U, du, aM, dv, dw, gS, dx, gT, gU, gV, gW, gX int32
	var gY, gZ, dy, dz, dA, v, g0, dB, g1, dC, g2, g3, r, g4, g5, dD int32
	var dE, dF, g6, g7, aN, aO, dG, dH, dI, dJ, dK, V, ao, dL, br, bs int32
	var dM, dN, dO, dP, dQ, g8, g9, ha, dR, hb, dS, hc, e, ap, hd, bt int32
	var H, he, dT, bu, dU, bv, dV, hf, bw, w, x, dW, hg, hh, I, dX int32
	var dY, bx, hi, dZ, aP, d0, d1, d2, d3, d4, d5, d6, aQ, d7, d8, hj int32
	var d9, hk, ea, aR, aS, J, C, hl, eb, hm, hn, ho, hp, hq, by, hr int32
	var ec, ed, bz, hs, ee, bA, ef, ht, hu, bB, hv, eg, eh, hw, hx, aT int32
	var ei, ej, hy, ek, el, hz, hA, hB, hC, bC, hD, y, z, em, aU, en int32
	var eo, ep, eq, aq, er, es, K, L, N, O, et, bD, bE, eu, ev, A int32
	var hE, ew, hF, ex, hG, hH, s, hI, ey, ez, eA, hJ, hK, aV, aW, eB int32
	var eC, eD, eE, W, ar, eF, eG, eH, X, eI, eJ, eK, eL, eM, hL, eN int32
	var eO, eP, bF, eQ, hM, hN, hO, Y, aX, eR, eS, hP, eT, eU, eV, eW int32
	var eX, f, g, h, i, j, k, aY, eY, eZ, e0, e1, as, at, au, av int32
	var aw, Z, aa, ab, ac, ad, aZ, e2, e3, e4, bG, e5, e6, e7, e8, a0 int32
	var e9, fa, hQ, ae, ax, ay, az, D, fb, fc, hR, bH, bI, a1, a2, a3 int32
	var fd, P, B, af, fe, ff, a4, fg, fh, a5, fi, fj, aA, aB int32
	var hS int64
	_, _ = ft, fA
	fk = m.G0
	b = fk - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bJ = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fl
	hS = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hS
	if l3 == 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto m
	}
	if a6 == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 75132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 123923
	fy = m.G10
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aE+123345, b)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	b0 = m.G1
	Fn11698(m, b0+75118, 730, b0+1714)
	a = m.M
	aA = 0
	aB = b
h:
	m.G0 = aB + 96
	return aA
i:
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fe {
		goto G
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ff
	if ff != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if a4 == 0 {
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fg {
		goto o
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fh
	if fh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+76))
	if a5 == 0 {
		aA = P
		aB = B
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fi {
		aA = P
		aB = B
		goto h
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fj
	if fj != 0 {
		aA = P
		aB = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aA = P
	aB = B
	goto h
H:
	if 1073741823 < bI {
		P = a1
		B = a2
		af = a3
		goto i
	}
	fd = bI + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fd
	if fd != 0 {
		P = a1
		B = a2
		af = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	P = a1
	B = a2
	af = a3
	goto i
d:
	if D == 0 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto p
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	hR = *(*int32)(unsafe.Add(a, uint32(ae)))
	bH = ae
	bI = hR
	a1 = ax
	a2 = ay
	a3 = az
	goto H
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if a0 == 0 {
		goto q
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto q
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	hQ = m.G1
	Fn11698(m, hQ+75118, e7, e8)
	a = m.M
	ae = e4
	ax = 0
	ay = bG
	az = e5
	D = e6
	goto d
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ == 0 {
		goto r
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e2 {
		goto r
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e3
	if e3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	e4 = Z
	bG = b
	e5 = ab
	e6 = aa
	e7 = ac
	e8 = ad
	goto I
e:
	Z = as
	aa = au
	ab = at
	ac = av
	ad = aw
	goto b
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aY == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eY {
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eZ
	if eZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if g == 0 {
		as = f
		at = h
		au = i
		av = j
		aw = k
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e0 {
		as = f
		at = h
		au = i
		av = j
		aw = k
		goto e
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 != 0 {
		as = f
		at = h
		au = i
		av = j
		aw = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	as = f
	at = h
	au = i
	av = j
	aw = k
	goto e
J:
	fG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[98])))
	fH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if b6 == 0 {
		goto aA
	}
	fI = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, E, b5)
	a = m.M
	n = fI
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	fK = m.G1
	bd = 735
	if n != 0 {
		goto aC
	}
	eV = bd
	eW = fK + 1714
aD:
	eX = 0
	f = c
	g = eX
	h = d
	i = eX
	j = eV
	k = eW
	goto a
aE:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto K
	}
	fB = m.G11
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, b1, fC)
	a = m.M
	if fD != 0 {
		goto aF
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	fE = m.G1
	b3 = b2
	b4 = fE + 1714
aG:
	f = c
	g = b3
	h = d
	i = 0
	j = 735
	k = b4
	goto a
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
aI:
	bW = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[99])))
	bb = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[100])))
	fx = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fw, bb, fx)
	a = m.M
	if ag == 0 {
		goto aE
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bX {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bX + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	E = ag
	goto J
E:
	if l2 != 1 {
		goto az
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bQ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	fu = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bR {
		goto aL
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = bR + 1
aL:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	d = bS
	goto t
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto g
F:
	a8 = 0
	fm = m.G1
	fn = Fn11866(m, l3, l1+l2<<2, b+56, a8, b+72, l2, a6, fm+75132, a8)
	a = m.M
	if fn < a8 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL != 0 {
		a9 = bL
		goto aM
	}
	fo = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bM {
		goto aN
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = bM + 1
aN:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	a9 = bN
aM:
	if l2 != 0 {
		d = a9
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fq != 0 {
		d = a9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 75132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 123923
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, aC+123345, b+32)
	a = m.M
	goto m
ay:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bK {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bK + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	goto F
K:
	bc = Fn11701(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	fF = m.G1
	if bc != 0 {
		E = bc
		goto J
	}
	b3 = 0
	b4 = fF + 1714
	goto aG
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aA:
	fJ = m.Env.PyObject_GetAttr(m, E, b5)
	a = m.M
	n = fJ
	goto aB
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fM = m.G43
	if fL == fM {
		goto aP
	}
	ah = n
	cd = b + 60
	Q = 0
	ce = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	cf = 0
	o = Fn11686(m, ah, cd, ce, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if Q == cf {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	fN = m.G1
	if o != 0 {
		goto aR
	}
	f = c
	g = ck
	h = d
	i = 0
	j = bd
	k = fN + 1714
	goto a
aP:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b9 + 1
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ca {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ca + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	ah = aG
	cd = b + 56
	Q = be
	ce = 2
	goto aQ
aR:
	fO = m.G31
	if o == fO {
		goto O
	}
	fP = m.G30
	if o == fP {
		goto O
	}
	fQ = m.G5
	if o != fQ {
		goto aU
	}
O:
	fR = m.G31
	cn = base.B2i32(o == fR)
aV:
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if cn == cq {
		goto aW
	}
	fT = m.G5
	if d == fT {
		goto Q
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	cs = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[99])))
	bf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[100])))
	fV = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bf, fV)
	a = m.M
	if ai == cr {
		goto aX
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		A = ai
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct + 1
	A = ai
R:
	hE = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[101])))
	hF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if ex == 0 {
		goto aY
	}
	hG = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, A, ew)
	a = m.M
	s = hG
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	hI = m.G1
	ey = 736
	if s != 0 {
		goto a0
	}
	f = c
	g = A
	h = d
	i = 0
	j = ey
	k = hI + 1714
	goto a
aU:
	fS = m.G1
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aV
	}
	f = c
	g = cl
	h = d
	i = 0
	j = bd
	k = fS + 1714
	goto a
Q:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if eT <= 1073741823 {
		goto a1
	}
	P = c
	B = b
	af = d
	goto i
S:
	ev = 0
	f = c
	g = ev
	h = d
	i = ev
	j = 736
	k = eu
	goto a
aW:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[99])))
	bg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[102])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bg, f2)
	a = m.M
	if aj == cw {
		goto a2
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	F = aj
a4:
	f8 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[103])))
	f9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cC == 0 {
		goto a5
	}
	ga = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, F, cB)
	a = m.M
	t = ga
a6:
	gc = m.G1
	if t != 0 {
		goto a7
	}
	et = gc + 1714
a8:
	bD = 0
	bE = et
T:
	f = c
	g = bD
	h = d
	i = 0
	j = 741
	k = bE
	goto a
aX:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto U
	}
	fW = m.G1
	fX = m.G11
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cu, fY)
	a = m.M
	if fZ != 0 {
		goto a9
	}
	eu = fW + 1714
	goto S
U:
	f0 = m.G1
	cv = Fn11701(m, bf)
	a = m.M
	if cv != 0 {
		A = cv
		goto R
	}
	eu = f0 + 1714
	goto S
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a2:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto V
	}
	f3 = m.G11
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, cz, f4)
	a = m.M
	if f5 != 0 {
		goto ba
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA
	f6 = m.G1
	bD = cA
	bE = f6 + 1714
	goto T
V:
	bh = Fn11701(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	f7 = m.G1
	if bh != 0 {
		F = bh
		goto a4
	}
	et = f7 + 1714
	goto a8
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a5:
	gb = m.Env.PyObject_GetAttr(m, F, cB)
	a = m.M
	t = gb
	goto a6
a7:
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cD {
		goto W
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cE
	if cE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ge = m.G43
	if gd == ge {
		goto bb
	}
	ak = t
	cJ = 0
	cK = b + 60
	cL = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	cM = 0
	gf = Fn11686(m, ak, cK, cL, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gf
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == cM {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
X:
	gg = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u != 0 {
		goto bd
	}
	Z = c
	aa = cP
	ab = d
	ac = 741
	ad = gg + 1714
	goto b
bb:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	bi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cF {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cF + 1
be:
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cG {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cG + 1
bf:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	ak = bi
	cJ = aH
	cK = b + 56
	cL = 2
	goto bc
bd:
	gh = m.G31
	if u == gh {
		goto Z
	}
	gi = m.G30
	if u == gi {
		goto Z
	}
	gj = m.G5
	if u != gj {
		goto bg
	}
Z:
	gk = m.G31
	bj = base.B2i32(u == gk)
bh:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	if bj == bk {
		goto bi
	}
	T = bk
	l = c
bj:
	gM = m.G5
	if d != gM {
		e = d
		goto ab
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dq
	dr = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[99])))
	bq = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[104])))
	gO = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gN, bq, gO)
	a = m.M
	if an == dq {
		goto bk
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		v = an
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ds + 1
	v = an
ac:
	g0 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[105])))
	g1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dC == 0 {
		goto bl
	}
	g2 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, v, dB)
	a = m.M
	r = g2
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	g4 = m.G1
	g5 = m.G5
	dD = 753
	if r != 0 {
		goto bn
	}
	K = v
	L = g5
	N = dD
	O = g4 + 1714
c:
	f = l
	g = K
	h = L
	i = T
	j = N
	k = O
	goto a
bg:
	gl = m.G1
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cS <= cT {
		bj = cT
		goto bh
	}
	bD = cS
	bE = gl + 1714
	goto T
ab:
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bt = hd
bo:
	H = *(*int32)(unsafe.Add(a, uint32(bt)))
	if H == 0 {
		goto bp
	}
	he = m.G5
	if H != he {
		goto bq
	}
bp:
	dT = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if dT != 0 {
		bt = dT
		goto bo
	}
	bu = 0
	bw = bu
	w = bu
	x = bu
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dW + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	I = m.Env.PyObject_VectorcallMethod(m, hh, b+56, int32(-2147483646), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	hi = m.G1
	if I == bx {
		goto bt
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bw
	if aP == 0 {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d2 {
		goto x
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d3
	if d3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x != 0 {
		goto bu
	}
	ae = l
	ax = I
	ay = b
	az = e
	D = T
	goto d
bk:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ae
	}
	gT = m.G1
	gU = m.G11
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.G5
	gX = m.Env.PyErr_GivenExceptionMatches(m, dx, gV)
	a = m.M
	if gX != 0 {
		goto bv
	}
	dz = gW
	dA = gT + 1714
bw:
	K = 0
	L = dz
	N = 753
	O = dA
	goto c
bx:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	dt = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gP
	gQ = m.G10
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	U = Fn11686(m, gR, b+60, -2147483647, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	du = 749
	if U != 0 {
		goto by
	}
	Z = c
	aa = aL
	ab = d
	ac = du
	ad = dt + 1714
	goto b
bi:
	cW = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[99])))
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[108])))
	gn = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bl, gn)
	a = m.M
	if al == 0 {
		goto bz
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	G = al
bB:
	gu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[109])))
	gv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if c3 == 0 {
		goto bC
	}
	gw = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, G, c2)
	a = m.M
	p = gw
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	gy = m.G1
	bn = 742
	if p != 0 {
		goto bE
	}
	eV = bn
	eW = gy + 1714
	goto aD
bz:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	gp = m.G11
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cY, gq)
	a = m.M
	if gr != 0 {
		goto bF
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cZ
	gs = m.G1
	c0 = cZ
	c1 = gs + 1714
bG:
	f = c
	g = c0
	h = d
	i = 0
	j = 742
	k = c1
	goto a
af:
	bm = Fn11701(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	gt = m.G1
	if bm != 0 {
		G = bm
		goto bB
	}
	c0 = 0
	c1 = gt + 1714
	goto bG
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bC:
	gx = m.Env.PyObject_GetAttr(m, G, c2)
	a = m.M
	p = gx
	goto bD
bE:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gA = m.G43
	if gz == gA {
		goto bH
	}
	am = p
	da = b + 60
	R = 0
	db = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	dc = 0
	q = Fn11686(m, am, da, db, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if R == dc {
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dd {
		goto y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = de
	if de != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	gB = m.G1
	if q != 0 {
		goto bJ
	}
	f = c
	g = dh
	h = d
	i = 0
	j = bn
	k = gB + 1714
	goto a
bH:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c6 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c6 + 1
bK:
	c7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c7 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c7 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	am = aJ
	da = b + 56
	R = bo
	db = 2
	goto bI
bJ:
	gC = m.G31
	if q == gC {
		goto aj
	}
	gD = m.G30
	if q == gD {
		goto aj
	}
	gE = m.G5
	if q != gE {
		goto bM
	}
aj:
	gF = m.G31
	dk = base.B2i32(q == gF)
bN:
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	if dk == 0 {
		goto bx
	}
	dn = 0
	S = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[110])))
	gI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[111])))
	gJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	gK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
	aK = Fn11687(m, S+858756, 8, gH, dn, gI, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	if aK != 0 {
		goto bO
	}
	Z = c
	aa = dn
	ab = d
	ac = 743
	ad = S + 1714
	goto b
bM:
	gG = m.G1
	di = 0
	dj = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if di <= dj {
		dk = dj
		goto bN
	}
	f = c
	g = di
	h = d
	i = 0
	j = bn
	k = gG + 1714
	goto a
bO:
	bp = Fn11946(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	gL = m.G1
	if bp == 0 {
		as = c
		at = d
		au = aK
		av = 746
		aw = gL + 1714
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	T = aK
	l = bp
	goto bj
by:
	aM = 0
	Fn11732(m, U, aM, aM, aM)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gS = m.G1
	Z = c
	aa = aM
	ab = d
	ac = du
	ad = gS + 1714
	goto b
ae:
	gY = m.G1
	gZ = m.G5
	dy = Fn11701(m, bq)
	a = m.M
	if dy != 0 {
		v = dy
		goto ac
	}
	dz = gZ
	dA = gY + 1714
	goto bw
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bl:
	g3 = m.Env.PyObject_GetAttr(m, v, dB)
	a = m.M
	r = g3
	goto bm
bn:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	g6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g7 = m.G43
	if g6 == g7 {
		goto bP
	}
	dK = b + 60
	V = 0
	ao = r
	dL = -2147483648
bQ:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	bs = Fn11686(m, ao, dK, dL, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if V == br {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g8 = m.G1
	g9 = m.G5
	if bs != 0 {
		goto bR
	}
	K = dO
	L = g9
	N = dD
	O = g8 + 1714
	goto c
bP:
	aN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dG {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG + 1
bS:
	dH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dH {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dK = b + 56
	V = aN
	ao = aO
	dL = 1
	goto bQ
bR:
	ha = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < dR {
		goto aq
	}
	hb = m.G5
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = dS
	if dS != 0 {
		goto aq
	}
	hc = m.G5
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = bs
	goto ab
bq:
	dU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dU {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dU + 1
bU:
	bv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dV + 1
bV:
	hf = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	bw = H
	w = bv
	x = hf
	goto br
bt:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d6
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aQ == d6 {
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d7 {
		goto A
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d8
	if d8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hj = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	hk = m.G6
	ea = 755
	if d9 != 0 {
		goto bW
	}
	y = ea
	z = hj + 1714
f:
	em = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bw
	if aU == 0 {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < en {
		goto B
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eo
	if eo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	if w == 0 {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto C
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	aq = 0
	if x == aq {
		K = aq
		L = e
		N = y
		O = z
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < er {
		K = aq
		L = e
		N = y
		O = z
		goto c
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = es
	if es != 0 {
		K = aq
		L = e
		N = y
		O = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	K = aq
	L = e
	N = y
	O = z
	goto c
bu:
	d4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(d4 <= 1073741823) {
		ae = l
		ax = I
		ay = b
		az = e
		D = T
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d5
	if d5 != 0 {
		ae = l
		ax = I
		ay = b
		az = e
		D = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ae = l
	ax = I
	ay = b
	az = e
	D = T
	goto d
bW:
	if I != 0 {
		goto bX
	}
	aR = 755
bY:
	if I != 0 {
		goto bZ
	}
	aS = hi + 1714
b0:
	J = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	C = *(*int32)(unsafe.Add(a, uint32(hk)))
	if J == C {
		goto j
	}
	hl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if eb&67108864 == 0 {
		goto b1
	}
	hm = Fn11706(m, J, C)
	a = m.M
	bB = hm
ar:
	if bB != 0 {
		goto j
	}
	y = aR
	z = aS
	goto f
bX:
	aR = 0
	goto bY
bZ:
	aS = 0
	goto b0
j:
	hv = m.G1
	Fn11698(m, hv+75118, aR, aS)
	a = m.M
	Fn11877(m, ap, b+92, b+88, b+84)
	a = m.M
	if bj == 0 {
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eg {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eg + 1
b2:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aT = m.Env.PyObject_VectorcallMethod(m, hx, b+56, int32(-2147483647), eh)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto as
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	hy = m.G1
	if aT != 0 {
		goto b3
	}
	y = 758
	z = hy + 1714
	goto f
b1:
	hn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+84))
	if -1 < ho {
		goto l
	}
	if -1 < eb {
		goto l
	}
	hp = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if hp&1073741824 == 0 {
		goto l
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if hq&64 == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if by == 0 {
		goto b4
	}
	hr = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if 1 <= ec {
		goto b5
	}
	y = ea
	z = hr + 1714
	goto f
l:
	hu = m.Env.PyErr_GivenExceptionMatches(m, J, C)
	a = m.M
	bB = hu
	goto ar
b4:
	bA = J
b6:
	if bA == 0 {
		goto b7
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if ef == C {
		goto j
	}
	bA = ef
	goto b6
b5:
	ed = ec
	bz = by + 16
b8:
	hs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if hs == C {
		goto j
	}
	ee = ed + -1
	if ee != 0 {
		ed = ee
		bz = bz + 4
		goto b8
	}
	y = aR
	z = aS
	goto f
b7:
	ht = m.G14
	bB = base.B2i32(C == ht)
	goto ar
k:
	hz = m.Env.PyThreadState_Get(m)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11708(m, hz, hA, hB, hC)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	hD = m.G1
	y = 759
	z = hD + 1714
	goto f
b3:
	ek = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ek {
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = el
	if el != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto k
aY:
	hH = m.Env.PyObject_GetAttr(m, A, ew)
	a = m.M
	s = hH
	goto aZ
a0:
	ez = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	hJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hK = m.G43
	if hJ == hK {
		goto b9
	}
	W = 0
	ar = s
	eF = b + 60
	eG = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	eH = 0
	X = Fn11686(m, ar, eF, eG, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	if W == eH {
		goto D
	}
	eI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eI {
		goto D
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eJ
	if eJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hL = m.G1
	if X != 0 {
		goto cb
	}
	f = c
	g = eK
	h = d
	i = 0
	j = ey
	k = hL + 1714
	goto a
b9:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eB + 1
cc:
	eC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eC {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eC + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	eD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eD {
		goto av
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eE
	if eE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	W = aV
	ar = aW
	eF = b + 56
	eG = 2
	goto ca
cb:
	eN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eP
	if d == X {
		goto Q
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	eQ = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hM
	hN = m.G25
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	Y = Fn11686(m, hO, b+60, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	if Y == 0 {
		e4 = c
		bG = b
		e5 = d
		e6 = eP
		e7 = 737
		e8 = eQ + 1714
		goto I
	}
	aX = 0
	Fn11732(m, Y, aX, aX, aX)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hP = m.G1
	Z = c
	aa = aX
	ab = d
	ac = 737
	ad = hP + 1714
	goto b
a1:
	eU = eT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	bH = c
	bI = eU
	a1 = c
	a2 = b
	a3 = d
	goto H
}
func Fn13393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, eH, b, eI, aP, aQ, bb, eJ, bc, eK, Q, aq, eL, eM, eN, ar int32
	var bd, c, as, eO, be, eP, bf, eQ, at, eR, eS, eT, bg, bh, eU, k int32
	var aR, eV, bi, bj, R, eW, bk, bl, bm, g, bn, eX, bo, bp, S, bq int32
	var br, bs, au, eY, bt, T, eZ, av, aw, bu, bv, bw, bx, X, ad, by int32
	var bz, bA, ae, bB, bC, bD, bE, bF, bG, bH, bI, bJ, af, e0, aS, U int32
	var e1, bK, aT, bL, aU, bM, e2, ax, i, j, e3, bN, e4, bO, e5, e6 int32
	var x, bP, e7, aV, e8, ag, bQ, bR, e9, fa, fb, aW, fc, fd, bS, bT int32
	var fe, ff, bU, bV, bW, ah, bX, bY, bZ, b0, b1, b2, fg, ay, fh, b3 int32
	var fi, fj, n, fk, fl, fm, fn, b4, fo, b5, fp, fq, y, fr, b6, fs int32
	var b7, ft, fu, z, b8, b9, fv, fw, aX, ca, fx, aY, fy, ai, cb, cc int32
	var fz, fA, fB, cd, o, fC, ce, fD, cf, fE, fF, A, cg, ch, ci, cj int32
	var ck, fG, fH, fI, fJ, aj, cl, cm, cn, co, B, fK, fL, aZ, cp, cq int32
	var cr, cs, ct, cu, fM, az, fN, aA, fO, fP, C, fQ, cv, fR, cw, fS int32
	var fT, l, cx, cy, Y, fU, fV, a0, cz, fW, a1, fX, ak, cA, cB, fY int32
	var fZ, f0, a2, f1, f2, D, cC, f3, cD, f4, cE, f5, f6, aB, cF, cG int32
	var f7, f8, a3, cH, f9, a4, ga, al, cI, cJ, gb, gc, gd, cK, p, ge int32
	var cL, gf, cM, gg, gh, E, cN, cO, cP, cQ, cR, gi, gj, gk, gl, N int32
	var cS, cT, cU, cV, gm, cW, gn, cX, gp, gq, F, aC, a5, gr, cY, gs int32
	var cZ, gt, gu, G, c0, c1, gv, c2, gw, c3, gx, gy, aD, c4, c5, t int32
	var c6, gz, gA, am, a6, c7, c8, O, gB, c9, gC, da, gD, gE, H, db int32
	var dc, dd, de, df, gF, gG, gH, gI, P, dg, dh, di, dj, gJ, dk, gK int32
	var dl, gL, gM, I, a7, gN, dm, gO, dn, gP, gQ, J, do, dp, gR, dq int32
	var gS, dr, gT, gU, aE, ds, dt, u, gV, gW, a8, du, dv, an, V, dw int32
	var dx, aF, dy, dz, dA, dB, dC, dD, gX, dE, gY, dF, gZ, g0, g1, dG int32
	var g2, g3, g4, g5, Z, dH, dI, dJ, dK, dL, dM, dN, dO, d, e, f int32
	var dP, dQ, v, w, dR, dS, h, aG, dT, dU, q, aH, dV, dW, ao, aI int32
	var dX, dY, dZ, K, aa, ab, ac, g6, d0, g7, g8, g9, d1, ha, hb, hc int32
	var hd, r, d2, d3, d4, d5, he, hf, hg, hh, hi, a9, d6, d7, hj, aJ int32
	var W, d8, aK, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var aL, em, en, eo, ep, eq, er, es, et, eu, ev, ew, s, aM, ex, ey int32
	var aN, ez, eA, eB, eC, eD, L, aO, eE, eF, eG, ap int32
	var hk int64
	_, _ = eN, eT
	ba = 0
	eH = m.G0
	b = eH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	eI = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hk
	if l3 == ba {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto f
	}
	if aP == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 123923
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, at+123345, b)
	a = m.M
f:
	eG = m.G1
	Fn13203(m, eG+106503, 339, eG+2568)
	a = m.M
	ap = 0
j:
	m.G0 = b + 80
	return ap
G:
	aR = 0
	if k == aR {
		s = aR
		goto d
	}
	eV = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[116])))
	R = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if R == 0 {
		goto aI
	}
	eW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(eW)+136))
	if bk != 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		g = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bl + 1
	g = R
H:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	eX = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[117])))
	S = m.Env.X_PyType_Lookup(m, bo, bp)
	a = m.M
	if S == bn {
		goto aK
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+136))
	if br != 0 {
		goto aL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bs + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bt = bq
	T = S
aN:
	eZ = m.G43
	if bt == eZ {
		goto aO
	}
	X = 0
	ad = T
	by = b + 60
	bz = -2147483648
aP:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	ae = Fn13193(m, ad, by, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	if X == bA {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	if ae == bF {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aS = e0
aQ:
	U = *(*int32)(unsafe.Add(a, uint32(aS)))
	if U == 0 {
		goto aR
	}
	e1 = m.G5
	if U != e1 {
		goto aS
	}
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bK != 0 {
		aS = bK
		goto aQ
	}
	aT = 0
	ax = aT
	i = aT
	j = aT
aT:
	e3 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[118])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bO == 0 {
		goto aU
	}
	e5 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	x = e5
aV:
	if x != 0 {
		goto aW
	}
	h = 341
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		q = h
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dT {
		q = h
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dU
	if dU != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	q = h
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		ao = q
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		ao = q
		goto k
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW
	if dW != 0 {
		ao = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ao = q
k:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	dZ = m.G1
	Fn13203(m, dZ+106503, ao, dZ+2568)
	a = m.M
	Fn13334(m, af, b+68, b+72, b+76)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if ac == 0 {
		W = K
		goto o
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if d0 != 0 {
		goto aX
	}
	g7 = m.Env.PyObject_Call(m, g, ac, int32(0))
	a = m.M
	r = g7
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d4 {
		goto N
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d5
	if d5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	if r == 0 {
		W = K
		goto o
	}
	he = m.G31
	if r == he {
		goto O
	}
	hf = m.G30
	if r == hf {
		goto O
	}
	hg = m.G5
	if r != hg {
		goto aY
	}
O:
	hh = m.G31
	a9 = base.B2i32(r == hh)
aZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if a9 < 0 {
		W = K
		goto o
	}
	if a9 != 0 {
		goto a0
	}
	hj = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, hj, K, aa, ab)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	W = aJ
o:
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ax
	if aK == 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ea
	if ea != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if i == 0 {
		s = W
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		s = W
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee == 0 {
		ev = i
		ew = W
		goto Q
	}
	s = W
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ey
	if ey != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if s == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	eD = m.G1
	Fn13203(m, eD+106503, 340, eD+2568)
	a = m.M
	L = 0
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO == 0 {
		ap = L
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eE {
		ap = L
		goto j
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eF
	if eF != 0 {
		ap = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = L
	goto j
a1:
	eU = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	k = eU
	goto G
a2:
	if Q == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto f
u:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	eO = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[119])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bf == as {
		goto a1
	}
	eQ = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	k = eQ
	goto G
E:
	if l2 != 1 {
		goto aH
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bd + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	c = ar
	goto u
F:
	eJ = m.G1
	bc = 0
	eK = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, aP, eJ+106629, bc)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eK < bc {
		goto a2
	}
	if l2 != 0 {
		c = Q
		goto u
	}
	if Q != 0 {
		c = Q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 123923
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aq+123345, b+32)
	a = m.M
	goto f
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	goto F
Q:
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	s = ew
	goto d
c:
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		h = v
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if dS != 0 {
		h = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = v
	goto b
a:
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dP {
		goto R
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ
	if dQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if f == 0 {
		h = e
		goto b
	}
	v = e
	w = f
	goto c
S:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(dL))) = dO
	d = dM
	e = dN
	f = dO
	goto a
T:
	bX = 0
	bY = Fn13350(m, x, ah)
	a = m.M
	if bX <= bY {
		goto a5
	}
	d = x
	e = 341
	f = bX
	goto a
h:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		s = aR
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	bW = 0
	if bV != 0 {
		s = bW
		goto d
	}
	ev = k
	ew = bW
	goto Q
aI:
	fe = m.G4
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetObject(m, ff, bj)
	a = m.M
	goto h
aJ:
	bm = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, R, k, bi)
	a = m.M
	if bm == 0 {
		goto h
	}
	g = bm
	goto H
m:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
aK:
	fc = m.G4
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetObject(m, fd, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
aL:
	au = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, S, k, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	if au == 0 {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bt = eY
	T = au
	goto aN
aO:
	av = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bu {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bu + 1
a6:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	X = av
	ad = aw
	by = b + 56
	bz = 1
	goto aP
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bL + 1
a8:
	aU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
a9:
	e2 = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	ax = U
	i = e2
	j = aU
	goto aT
aU:
	e6 = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	x = e6
	goto aV
aW:
	bP = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[120])))
	aV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[121])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aV, e8)
	a = m.M
	if ag == 0 {
		goto ba
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = ag
	goto T
ba:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto V
	}
	e9 = m.G11
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, bR, fa)
	a = m.M
	if fb != 0 {
		goto bc
	}
	dL = b + 76
	dM = x
	dN = 341
	goto S
V:
	aW = Fn13206(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	if aW != 0 {
		ah = aW
		goto T
	}
	d = x
	e = 341
	f = 0
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if bY == 0 {
		goto bd
	}
	fh = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[122])))
	if ay == 0 {
		goto be
	}
	fi = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	n = fi
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	if n != 0 {
		goto bg
	}
	q = 342
	goto e
i:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = ax
	if aF == dw {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto x
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	gX = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[123])))
	gY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gY)+64))
	if dF != 0 {
		goto bh
	}
	gZ = m.Env.PyObject_Call(m, g, dE, int32(0))
	a = m.M
	Z = gZ
Y:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto Z
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if Z != 0 {
		goto bi
	}
	s = 0
	goto d
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	fM = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[124])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cr == cu {
		goto bj
	}
	if aA == 0 {
		goto bk
	}
	fO = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	C = fO
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	if C != 0 {
		goto bm
	}
	q = 344
	goto e
bd:
	fo = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[124])))
	if ay == 0 {
		goto bn
	}
	fp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	y = fp
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if y != 0 {
		goto bp
	}
	q = 355
	goto e
be:
	fj = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	n = fj
	goto bf
bg:
	fk = m.G31
	if n == fk {
		goto ac
	}
	fl = m.G30
	if n == fl {
		goto ac
	}
	fm = m.G5
	if n != fm {
		goto bq
	}
ac:
	fn = m.G31
	cr = base.B2i32(n == fn)
	goto aa
bq:
	b4 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= b4 {
		cr = b4
		goto aa
	}
	h = 342
	goto b
bn:
	fq = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	y = fq
	goto bo
bp:
	fr = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[125])))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if b7 == 0 {
		goto br
	}
	ft = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, y, b6)
	a = m.M
	z = ft
bs:
	if z != 0 {
		goto bt
	}
	h = 355
	goto b
br:
	fu = m.Env.PyObject_GetAttr(m, y, b6)
	a = m.M
	z = fu
	goto bs
bt:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[126])))
	aX = Fn13193(m, fw, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	if aX == 0 {
		v = 356
		w = z
		goto c
	}
	ca = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[120])))
	aY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[127])))
	fy = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fx, aY, fy)
	a = m.M
	if ai == 0 {
		goto bu
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cb {
		o = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb + 1
	o = ai
ae:
	fC = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[118])))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cf == 0 {
		goto bv
	}
	fE = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	A = fE
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	cg = 357
	if A == 0 {
		d = o
		e = cg
		f = z
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	if cj == 0 {
		goto af
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto af
	}
	fG = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, o, A)
	a = m.M
	aj = fG
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	if aj == 0 {
		d = o
		e = cg
		f = z
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto ah
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cn {
		goto ai
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	if co != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	B = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if B != 0 {
		goto bx
	}
	v = 355
	w = z
	goto c
bu:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aj
	}
	fz = m.G11
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, cc, fA)
	a = m.M
	if fB != 0 {
		goto by
	}
	v = 357
	w = z
	goto c
aj:
	cd = Fn13206(m, aY)
	a = m.M
	if cd != 0 {
		o = cd
		goto ae
	}
	v = 357
	w = z
	goto c
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bv:
	fF = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	A = fF
	goto bw
af:
	if ci == 0 {
		goto bz
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if fH != 0 {
		fI = Fn13394(m, o, A)
		a = m.M
		aj = fI
		goto ag
	}
bz:
	fJ = Fn13395(m, o, A)
	a = m.M
	aj = fJ
	goto ag
bx:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[128])))
	aZ = m.Env.PyUnicode_Format(m, fL, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	if aZ == 0 {
		q = 354
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto ak
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	an = b + 68
	V = aZ
	goto i
al:
	gB = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[118])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if da == 0 {
		goto bA
	}
	gD = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	H = gD
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	db = 346
	if H == 0 {
		d = l
		e = db
		f = Y
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+52))
	de = *(*int32)(unsafe.Add(a, uint32(dc)+56))
	if de == 0 {
		goto am
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if df == 0 {
		goto am
	}
	gF = m.T0[df].(func(*base.Module, int32, int32) int32)(m, O, H)
	a = m.M
	P = gF
an:
	if P == 0 {
		d = l
		e = db
		f = Y
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dh
	if dh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ap:
	gJ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[122])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dl == 0 {
		goto bC
	}
	gL = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, c, dk)
	a = m.M
	I = gL
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	a7 = 347
	if I != 0 {
		goto bE
	}
	d = l
	e = a7
	f = P
	goto a
bj:
	if aA == 0 {
		goto bF
	}
	f1 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	D = f1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	cC = 350
	if D == 0 {
		h = cC
		goto b
	}
	f3 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[125])))
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cE == 0 {
		goto bH
	}
	f5 = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, D, cD)
	a = m.M
	aB = f5
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	if aB == 0 {
		h = cC
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto aq
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[126])))
	a3 = Fn13193(m, f8, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if a3 != 0 {
		goto bJ
	}
	h = 351
	goto b
bk:
	fP = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	C = fP
	goto bl
bm:
	fQ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[125])))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cw == 0 {
		goto bK
	}
	fS = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, C, cv)
	a = m.M
	l = fS
bL:
	if l != 0 {
		goto bM
	}
	h = 344
	goto b
bK:
	fT = m.Env.PyObject_GetAttr(m, C, cv)
	a = m.M
	l = fT
	goto bL
bM:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto ar
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[126])))
	a0 = Fn13193(m, fV, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	if a0 == 0 {
		d = l
		e = 345
		f = Y
		goto a
	}
	cz = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[120])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[127])))
	fX = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a1, fX)
	a = m.M
	if ak == 0 {
		goto bN
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	O = ak
	goto al
bN:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto as
	}
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cB, fZ)
	a = m.M
	if f0 != 0 {
		goto bP
	}
	dL = b + 68
	dM = l
	dN = 346
	goto S
as:
	a2 = Fn13206(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	if a2 != 0 {
		O = a2
		goto al
	}
	d = l
	e = 346
	f = Y
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bF:
	f2 = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	D = f2
	goto bG
bH:
	f6 = m.Env.PyObject_GetAttr(m, D, cD)
	a = m.M
	aB = f6
	goto bI
bJ:
	cH = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[120])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[127])))
	ga = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, f9, a4, ga)
	a = m.M
	if al == 0 {
		goto bQ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		p = al
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cI + 1
	p = al
at:
	ge = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[118])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cM == 0 {
		goto bR
	}
	gg = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	E = gg
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cN = 352
	if E == 0 {
		v = cN
		w = p
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	if cQ == 0 {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if cR == 0 {
		goto au
	}
	gi = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, p, E)
	a = m.M
	N = gi
av:
	if N == 0 {
		v = cN
		w = p
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto aw
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cU {
		goto ax
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cV
	if cV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	gm = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[129])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cX == 0 {
		goto bT
	}
	gp = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	F = gp
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aC = 0
	a5 = 353
	if F == aC {
		d = N
		e = a5
		f = aC
		goto a
	}
	gr = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[124])))
	gs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cZ == 0 {
		goto bV
	}
	gt = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, F, cY)
	a = m.M
	G = gt
bW:
	if G == 0 {
		d = N
		e = a5
		f = aC
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c0 {
		goto ay
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c1
	if c1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ay:
	gv = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[125])))
	gw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if c3 == 0 {
		goto bX
	}
	gx = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, G, c2)
	a = m.M
	aD = gx
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	if aD != 0 {
		goto bZ
	}
	d = N
	e = a5
	f = G
	goto a
bQ:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto az
	}
	gb = m.G11
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, cJ, gc)
	a = m.M
	if gd != 0 {
		goto b0
	}
	h = 352
	goto b
az:
	cK = Fn13206(m, a4)
	a = m.M
	if cK != 0 {
		p = cK
		goto at
	}
	h = 352
	goto b
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bR:
	gh = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	E = gh
	goto bS
au:
	if cP == 0 {
		goto b1
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if gj != 0 {
		gk = Fn13394(m, p, E)
		a = m.M
		N = gk
		goto av
	}
b1:
	gl = Fn13395(m, p, E)
	a = m.M
	N = gl
	goto av
bT:
	gq = m.Env.PyObject_GetAttr(m, c, cW)
	a = m.M
	F = gq
	goto bU
bV:
	gu = m.Env.PyObject_GetAttr(m, F, cY)
	a = m.M
	G = gu
	goto bW
bX:
	gy = m.Env.PyObject_GetAttr(m, G, c2)
	a = m.M
	aD = gy
	goto bY
bZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c4 {
		goto aA
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c5
	if c5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	t = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if t == 0 {
		d = N
		e = 350
		f = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aB
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c6
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[130])))
	am = m.Env.PyUnicode_Format(m, gA, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	if am == 0 {
		v = 349
		w = t
		goto c
	}
	a6 = b + 76
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		an = a6
		V = am
		goto i
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		an = a6
		V = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	an = a6
	V = am
	goto i
bA:
	gE = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	H = gE
	goto bB
am:
	if dd == 0 {
		goto b2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if gG != 0 {
		gH = Fn13394(m, O, H)
		a = m.M
		P = gH
		goto an
	}
b2:
	gI = Fn13395(m, O, H)
	a = m.M
	P = gI
	goto an
bC:
	gM = m.Env.PyObject_GetAttr(m, c, dk)
	a = m.M
	I = gM
	goto bD
bE:
	gN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[124])))
	gO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dn == 0 {
		goto b3
	}
	gP = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, I, dm)
	a = m.M
	J = gP
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J != 0 {
		goto b5
	}
	d = l
	e = a7
	f = P
	goto a
b3:
	gQ = m.Env.PyObject_GetAttr(m, I, dm)
	a = m.M
	J = gQ
	goto b4
b5:
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	gR = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[125])))
	gS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dr == 0 {
		goto b6
	}
	gT = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, J, dq)
	a = m.M
	aE = gT
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE != 0 {
		goto b8
	}
	d = l
	e = a7
	f = P
	goto a
b6:
	gU = m.Env.PyObject_GetAttr(m, J, dq)
	a = m.M
	aE = gU
	goto b7
b8:
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ds {
		goto aC
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dt
	if dt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	u = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	if u == 0 {
		d = l
		e = 344
		f = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[131])))
	a8 = m.Env.PyUnicode_Format(m, gW, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if a8 == 0 {
		ao = 343
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto aD
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	an = b + 72
	V = a8
	goto i
bh:
	g0 = m.G1
	g1 = m.Env.Py_EnterRecursiveCall(m, g0+19374)
	a = m.M
	if g1 != 0 {
		goto aE
	}
	dG = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, g, dE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dG != 0 {
		Z = dG
		goto Y
	}
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 != 0 {
		goto aE
	}
	g3 = m.G1
	g4 = m.G12
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.Env.PyErr_SetString(m, g5, g3+55649)
	a = m.M
aE:
	Z = 0
	goto Y
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dJ {
		L = V
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dK
	if dK != 0 {
		L = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = V
	goto g
a0:
	if K == 0 {
		goto y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ef {
		goto y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eg
	if eg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if aa == 0 {
		goto z
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eh {
		goto z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ei
	if ei != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if ab == 0 {
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ej {
		goto A
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	el = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ax
	if aL == 0 {
		goto B
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto B
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto C
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ep
	if ep != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eq {
		goto D
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = er
	if er != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		L = es
		goto g
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	L = eu
	goto g
aX:
	g8 = m.G1
	g9 = m.Env.Py_EnterRecursiveCall(m, g8+19374)
	a = m.M
	if g9 != 0 {
		goto aF
	}
	d1 = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, g, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d1 != 0 {
		r = d1
		goto L
	}
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha != 0 {
		goto aF
	}
	hb = m.G1
	hc = m.G12
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.PyErr_SetString(m, hd, hb+55649)
	a = m.M
aF:
	r = 0
	goto L
aY:
	hi = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a9 = hi
	goto aZ
}
