//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p49"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 92315
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 30144
	gX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aL
	}
	cK = aX + 6181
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
	g0 = m.Env.PyErr_Format(m, gZ, aX+122397, b)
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
	Fn388(m, gM+92296, 3746, gM+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bL + 92315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL + 30144
	iY = m.G10
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, bL+122397, b+32)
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
	Fn388(m, gm+92296, t, gm+2351)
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
	gQ = Fn524(m, l3, l1+l2<<2, b+80, bU, b+64, l2, bQ, gP+92315, bU)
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
	cK = aX + 7131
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 61027
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ + 30144
	gz = m.G10
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aQ+122397, b)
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
	Fn388(m, gt+61016, 5889, gt+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 61027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 30144
	ip = m.G10
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, a9+122397, b+32)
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
	Fn388(m, fZ+61016, u, fZ+2351)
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
	gD = Fn524(m, l3, cu, b+64, bk, b+88, l2, aP, gC+61027, bk)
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
	gy = Fn524(m, l3, cu, b+64, bg, b+88, l2, aP, gx+61027, bg)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 43810
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 30144
	ha = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a4
	}
	c5 = a7 + 6181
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
	hd = m.Env.PyErr_Format(m, hc, a7+122397, b)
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
	Fn388(m, g2+43799, 6394, g2+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cf + 43810
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cf + 30144
	iu = m.G10
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, cf+122397, b+80)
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
	Fn388(m, db+43799, 6411, db+2351)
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
	g5 = Fn524(m, l3, l1+l2<<2, b+112, co, b+128, l2, ck, g4+43810, co)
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
	c5 = a7 + 7131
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
	Fn388(m, gC+43799, z, gC+2351)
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
	hR = m.Env.PyErr_Format(m, hQ, hO+81188, b+64)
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
	ib = m.Env.PyErr_Format(m, ia, h8+81188, b+32)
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
	in = m.Env.PyErr_Format(m, im, ik+81188, b+48)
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
	eP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eP
	h3 = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 6922
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao + 30144
	eS = m.G10
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, ao+122397, c)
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
	Fn11106(m, eL+6893, 393, eL+2201)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay + 6922
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 30144
	h0 = m.G10
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, ay+122397, c+32)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[40])))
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[41])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[42])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[43])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[44])))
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
	Fn11106(m, eC+6893, d, eC+2201)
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
	eW = Fn11177(m, l3, aY, c+64, c+56, l2, an, eV+6922)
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
	eR = Fn11177(m, l3, aY, c+64, c+56, l2, an, eQ+6922)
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
	N = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[45])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[44])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[46])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[46])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[47])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[48])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[49])))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[50])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[51])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[52])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[49])))
	aS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[50])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[53])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[49])))
	aO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[54])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[55])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[52])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[49])))
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[54])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[56])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[49])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[54])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[57])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[52])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[58])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[59])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[60])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[61])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[62])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[63])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[46])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[59])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[64])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[65])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[65])))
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[66])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[65])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[67])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[67])))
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
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[66])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[67])))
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
func Fn11473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, cK, b, aF, z, aG, ag, aH, ah, aI, ai, aJ, aj, cL, cM, ak int32
	var aK, al, aL, am, aM, A, cN, cO, cP, an, cQ, cR, aN, aO, ao, ap int32
	var cS, aq, ar, r, s, cT, cU, cV, cW, aP, cX, w, c, d, aQ, aR int32
	var cY, cZ, c0, aS, c1, aT, as, c2, aU, aV, c3, c4, c5, c6, aW, c7 int32
	var aX, c8, c9, e, da, aY, at, db, dc, B, aZ, a0, a1, a2, a3, dd int32
	var de, C, D, a4, a5, a6, a7, df, dg, E, dh, F, di, dj, j, a8 int32
	var a9, dk, dl, dm, ba, G, bb, au, bc, bd, be, bf, bg, dn, do, k int32
	var bh, bi, dp, dq, av, H, bj, aw, bk, bl, bm, bn, bo, dr, bp, ds int32
	var bq, dt, du, n, dv, br, dw, bs, dx, dy, dz, dA, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, dB, bC, dC, bD, ax, dD, bE, bF, dE, dF, dG int32
	var dH, bG, dI, bH, dJ, dK, ay, dL, bI, dM, bJ, az, bK, bL, bM, dN int32
	var bN, dO, bO, dP, dQ, aA, f, bP, dR, I, aB, dS, dT, J, bQ, bR int32
	var bS, bT, dU, dV, bU, K, bV, bW, bX, bY, o, dW, bZ, dX, b0, dY int32
	var dZ, p, b1, b2, b3, b4, d0, b5, d1, b6, d2, d3, l, b7, b8, b9 int32
	var d4, d5, ca, L, cb, aC, cc, cd, ce, cf, cg, ch, aD, d6, d7, N int32
	var ci, cj, ck, cl, cm, cn, co, cp, O, P, Q, R, cq, cr, S, T int32
	var U, t, u, g, h, i, cs, V, W, v, ct, cu, X, Y, cv, cw int32
	var q, Z, cx, cy, aa, cz, cA, ab, cB, cC, x, ac, d8, d9, ea, ad int32
	var cD, cE, ae, cF, cG, af, cH, cI, cJ, y int32
	var eb, ec int64
	var ed, ee, ef float64
	_, _ = cP, ea
	aE = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aF = m.G1
	eb = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ec
	if l3 == aE {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto w
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 6698
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30144
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, A+122397, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	cJ = m.G1
	Fn11333(m, cJ+6654, 74, cJ+1070)
	a = m.M
	y = 0
g:
	m.G0 = b + 96
	return y
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 6698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 30144
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ac+122397, b+32)
	a = m.M
	goto e
W:
	x = s + 2
	goto d
X:
	x = s + 3
	goto d
Y:
	x = l2 + ap
	goto d
h:
	cX = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[70])))
	if d == aQ {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G36
	if aR != cY {
		goto Z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = cZ & 1
A:
	if as != 0 {
		goto z
	}
	c2 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[71])))
	if d == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = m.G36
	if aV != c3 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4&-6 != 8 {
		goto ab
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = base.B2i32(c5 == 1)
C:
	if ax != 0 {
		goto B
	}
ab:
	dD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[72])))
	if d == bE {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = m.G36
	if bF != dE {
		goto ac
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dF&-6 != 8 {
		goto ad
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = base.B2i32(dG == 2)
E:
	if az != 0 {
		goto D
	}
ad:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		o = bK
		goto o
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	o = bM
o:
	dW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[73])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b0 == 0 {
		goto ae
	}
	dY = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	p = dY
af:
	if p != 0 {
		goto ag
	}
	b8 = 100
ah:
	g = o
	h = 0
	i = b8
a:
	cs = m.G1
	Fn11333(m, cs+6654, i, cs+1070)
	a = m.M
	V = 0
	W = g
	v = h
F:
	if v == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if W == 0 {
		q = V
		goto q
	}
	X = V
	Y = W
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		q = X
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		q = X
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	q = X
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		y = q
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		y = q
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		y = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	y = q
	goto g
G:
	aN = 3
	aO = l2 & aN
	if aO == aN {
		ar = l2
		goto aj
	}
	ao = b + 80 + l2<<2
	ap = 0
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cS == 0 {
		goto Y
	}
	aq = ap + 1
	if aO^aq != 3 {
		ao = ao + 4
		ap = aq
		goto ak
	}
	ar = l2 + aq
aj:
	if uint32(l2) < 3 {
		goto h
	}
	r = b + 80 + ar<<2
	s = ar
al:
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if cT == 0 {
		x = s
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cU != 0 {
		goto am
	}
	x = s + 1
	goto d
T:
	an = 0
	cQ = m.G1
	cR = Fn11460(m, l3, aG, b+64, an, b+80, l2, z, cQ+6698, an)
	a = m.M
	if cR < an {
		goto e
	}
	goto G
w:
	if l2 != 3 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto h
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = 0
	cL = m.G1
	cM = Fn11460(m, l3, aG, b+64, aj, b+80, l2, z, cL+6698, aj)
	a = m.M
	if cM < aj {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto G
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto x
U:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	goto y
am:
	cV = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cV == 0 {
		goto W
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cW == 0 {
		goto X
	}
	aP = s + 4
	if aP != 3 {
		r = r + 16
		s = aP
		goto al
	}
	goto h
b:
	g = 0
	h = t
	i = u
	goto a
i:
	g = U
	h = S
	i = T
	goto a
H:
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		S = O
		T = Q
		U = R
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		S = O
		T = Q
		U = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	S = O
	T = Q
	U = R
	goto i
I:
	bP = m.G5
	if f == bP {
		o = bP
		goto o
	}
	dR = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != dR {
		goto at
	}
	if 1073741823 < I {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
au:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	J = m.Env.PyObject_VectorcallMethod(m, dT, b+64, int32(-2147483647), aB)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if J != 0 {
		goto av
	}
	g = f
	h = aB
	i = 96
	goto a
D:
	dN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[75])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bO == 0 {
		goto aw
	}
	dP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	aA = dP
ax:
	if aA != 0 {
		f = aA
		goto I
	}
	t = 0
	u = 91
	goto b
ac:
	dL = m.G35
	if bF != dL {
		goto ay
	}
	ef = *(*float64)(unsafe.Add(a, uint32(d)+8))
	az = base.F64_eq(ef, float64(2))
	goto E
B:
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[76])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bH == 0 {
		goto az
	}
	dJ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	ay = dJ
aA:
	if ay != 0 {
		f = ay
		goto I
	}
	t = 0
	u = 89
	goto b
aa:
	dB = m.G35
	if aV != dB {
		goto aB
	}
	ee = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ax = base.F64_eq(ee, float64(1))
	goto C
z:
	c6 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[77])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aX == 0 {
		goto aC
	}
	c8 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	e = c8
aD:
	if e != 0 {
		goto aE
	}
	t = 0
	u = 76
	goto b
Z:
	c0 = m.G35
	if aR == c0 {
		ed = *(*float64)(unsafe.Add(a, uint32(d)+8))
		as = base.F64_eq(ed, float64(0))
		goto A
	}
	aS = 0
	c1 = m.Env.PyObject_RichCompare(m, d, aQ, int32(2))
	a = m.M
	aT = Fn11471(m, c1)
	a = m.M
	if aS <= aT {
		as = aT
		goto A
	}
	t = aS
	u = 75
	goto b
aC:
	c9 = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	e = c9
	goto aD
aE:
	da = m.G5
	if e == da {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
aF:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, dc, b+64, int32(-2147483647), at)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if B != 0 {
		goto aG
	}
	g = at
	h = e
	i = 78
	goto a
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = 0
	D = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), C)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if D != 0 {
		goto aI
	}
	g = C
	h = e
	i = 79
	goto a
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto j
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	df = m.G5
	dg = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[80])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if w != df {
		goto aJ
	}
	if F == 0 {
		goto aK
	}
	di = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	j = di
aL:
	a8 = 81
	if j == 0 {
		g = C
		h = e
		i = a8
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a9 + 1
aM:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ba = 0
	G = m.Env.PyObject_VectorcallMethod(m, dm, b+64, int32(-2147483646), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto t
	}
	au = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		bd = au
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc
aN:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if G == 0 {
		g = ba
		h = e
		i = a8
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg == 0 {
		bx = G
		goto N
	}
k:
	by = 0
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		V = bz
		W = by
		v = e
		goto F
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	V = bB
	W = by
	v = e
	goto F
N:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto k
aJ:
	if F == 0 {
		goto aO
	}
	dn = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	k = dn
aP:
	bh = 83
	if k == 0 {
		g = C
		h = e
		i = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bi + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	av = 0
	H = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483646), av)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto u
	}
	aw = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		bl = aw
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk
aR:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if H == 0 {
		g = av
		h = e
		i = bh
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	dr = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[80])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bq == 0 {
		goto aS
	}
	dt = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	n = dt
aT:
	if n != 0 {
		goto aU
	}
	g = av
	h = e
	i = 86
	goto a
aK:
	dj = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	j = dj
	goto aL
aO:
	do = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	k = do
	goto aP
aS:
	du = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	n = du
	goto aT
aU:
	dv = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[83])))
	dw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bs == 0 {
		goto aV
	}
	dx = m.G30
	dy = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, n, br, dx)
	a = m.M
	bt = dy
aW:
	bu = 0
	if bu <= bt {
		goto aX
	}
	O = e
	P = n
	Q = 86
	R = bu
	goto H
aV:
	dz = m.G30
	dA = m.Env.PyObject_SetAttr(m, n, br, dz)
	a = m.M
	bt = dA
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	bx = n
	goto N
aB:
	bC = 0
	dC = m.Env.PyObject_RichCompare(m, d, aU, int32(2))
	a = m.M
	bD = Fn11471(m, dC)
	a = m.M
	if bC <= bD {
		ax = bD
		goto C
	}
	t = bC
	u = 88
	goto b
az:
	dK = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	ay = dK
	goto aA
ay:
	bI = 0
	dM = m.Env.PyObject_RichCompare(m, d, bE, int32(2))
	a = m.M
	bJ = Fn11471(m, dM)
	a = m.M
	if bI <= bJ {
		az = bJ
		goto E
	}
	t = bI
	u = 90
	goto b
aw:
	dQ = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	aA = dQ
	goto ax
c:
	o = f
	goto o
at:
	if 1073741823 < I {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bU = 0
	K = m.Env.PyObject_VectorcallMethod(m, dV, b+64, int32(-2147483646), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	if K != 0 {
		goto aZ
	}
	g = f
	h = bU
	i = 98
	goto a
av:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
aZ:
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
ae:
	dZ = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	p = dZ
	goto af
l:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
a0:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483647), aD)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if N != 0 {
		goto a1
	}
	g = o
	h = aD
	i = 102
	goto a
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b9 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ca = 0
	L = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483646), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto v
	}
	aC = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		cd = aC
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto v
	}
	cd = cc
a4:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if L == 0 {
		S = ca
		T = b7
		U = o
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto l
ag:
	b1 = 0
	b2 = m.Env.PySequence_Contains(m, p, d)
	a = m.M
	if !(b1 <= b2) {
		O = b1
		P = p
		Q = 100
		R = o
		goto H
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	if b2 != 1 {
		goto l
	}
	d0 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[73])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b6 == 0 {
		goto a5
	}
	d2 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	l = d2
a6:
	b7 = 101
	if l != 0 {
		goto a2
	}
	b8 = b7
	goto ah
a5:
	d3 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	l = d3
	goto a6
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		cp = cm
		goto a7
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	cp = co
a7:
	X = cp
	Y = o
	goto ai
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
	fl = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fl
	hS = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[87])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 74680
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 122975
	fy = m.G10
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aE+122397, b)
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
	Fn11698(m, b0+74666, 730, b0+1643)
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
	Fn11698(m, hQ+74666, e7, e8)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[88])))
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
	eW = fK + 1643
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
	b4 = fE + 1643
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
	fw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[89])))
	bb = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[90])))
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
	fn = Fn11866(m, l3, l1+l2<<2, b+56, a8, b+72, l2, a6, fm+74680, a8)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 74680
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 122975
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, aC+122397, b+32)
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
	b4 = fF + 1643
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
	k = fN + 1643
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
	fU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[89])))
	bf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[90])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[91])))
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
	k = hI + 1643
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
	k = fS + 1643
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
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[89])))
	bg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[92])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[93])))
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
	et = gc + 1643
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
	eu = fW + 1643
	goto S
U:
	f0 = m.G1
	cv = Fn11701(m, bf)
	a = m.M
	if cv != 0 {
		A = cv
		goto R
	}
	eu = f0 + 1643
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
	bE = f6 + 1643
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
	et = f7 + 1643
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
	ad = gg + 1643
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
	gN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[89])))
	bq = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[94])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[95])))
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
	O = g4 + 1643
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
	bE = gl + 1643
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
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[96])))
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
	dA = gT + 1643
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
	gP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[97])))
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
	ad = dt + 1643
	goto b
bi:
	cW = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[89])))
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[98])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[99])))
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
	eW = gy + 1643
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
	c1 = gs + 1643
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
	c1 = gt + 1643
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
	k = gB + 1643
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
	gH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[100])))
	gI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[101])))
	gJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89])))
	gK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102])))
	aK = Fn11687(m, S+849428, 8, gH, dn, gI, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	if aK != 0 {
		goto bO
	}
	Z = c
	aa = dn
	ab = d
	ac = 743
	ad = S + 1643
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
	k = gG + 1643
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
		aw = gL + 1643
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
	ad = gS + 1643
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
	dA = gY + 1643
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
	O = g8 + 1643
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
	z = hj + 1643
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
	aS = hi + 1643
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
	Fn11698(m, hv+74666, aR, aS)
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
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[103])))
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
	z = hy + 1643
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
	z = hr + 1643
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
	z = hD + 1643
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
	k = hL + 1643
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
	hM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[104])))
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
		e8 = eQ + 1643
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
	ad = hP + 1643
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
func Fn12646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, fC, b, fD, a0, a1, bF, a2, fE, fF, G, ar, fG, fH, fI, as int32
	var bG, c, ab, bH, C, fJ, a3, H, fK, bI, a4, at, fL, fM, fN, bJ int32
	var bK, bL, a5, bM, fO, I, k, o, bN, bO, fP, a6, fQ, ac, bP, bQ int32
	var fR, fS, fT, bR, x, fU, bS, fV, bT, fW, fX, v, bU, bV, fY, bW int32
	var fZ, bX, f0, f1, J, f2, bY, f3, bZ, f4, f5, S, f6, f7, T, U int32
	var b0, b1, a7, a8, b2, b3, D, au, av, K, b4, d, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, V, f8, f9, ga, gb, cd, ce, aw, cf, cg, p, ch int32
	var ax, ci, cj, ck, cl, cm, ay, cn, co, a9, ad, gc, i, gd, L, ge int32
	var t, gf, gg, gh, ae, ba, bb, cp, cq, bc, bd, cr, be, gi, bf, cs int32
	var gj, ct, bg, cu, bh, bi, cv, cw, bj, cx, gk, q, az, gl, gm, gn int32
	var gp, cy, aA, N, cz, cA, cB, gq, af, aB, O, E, gr, cC, gs, gt int32
	var gu, gv, gw, bk, cD, bl, cE, gx, cF, bm, cG, gy, gz, bn, bo, cH int32
	var r, cI, cJ, cK, gA, gB, aC, cL, cM, cN, cO, cP, cQ, aD, cR, cS int32
	var cT, cU, cV, aE, cW, cX, cY, aF, cZ, c0, c1, c2, bp, c3, c4, bq int32
	var ag, c5, y, br, gC, c6, c7, bs, c8, ah, c9, bt, da, ai, aj, db int32
	var dc, dd, de, aG, df, dg, dh, di, dj, dk, W, aH, aI, gD, gE, aJ int32
	var dl, dm, dn, do, dp, dq, aK, aL, aM, dr, ds, gF, aN, gG, dt, gH int32
	var gI, u, du, dv, gJ, gK, ak, dw, bu, dx, dy, dz, dA, dB, gL, dC int32
	var gM, gN, s, bv, dD, bw, gO, gP, w, dE, bx, dF, dG, dH, gQ, gR int32
	var gS, gT, dI, dJ, dK, dL, dM, dN, dO, dP, gU, by, gV, al, dQ, dR int32
	var gW, gX, gY, dS, z, gZ, dT, g0, dU, g1, g2, A, dV, dW, dX, g3 int32
	var g4, X, am, dY, dZ, bz, bA, d0, d1, aO, aP, aQ, P, g5, g6, d2 int32
	var g7, aR, d3, d4, d5, d6, d7, aS, d8, d9, g8, ea, g9, eb, ha, hb int32
	var hc, hd, ec, aT, he, ed, hf, ee, hg, hh, l, bB, ef, hi, eg, hj int32
	var eh, hk, hl, Y, hm, hn, an, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, ho, es, hp, et, hq, hr, j, eu, aU, ev, hs, ew, ht, ex, hu int32
	var hv, B, hw, ey, hx, ez, hy, hz, Q, eA, eB, hA, hB, ao, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, hC, eM, hD, eN, hE, hF, n, eO int32
	var bC, eP, hG, eQ, hH, eR, hI, hJ, R, hK, hL, hM, ap, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, F int32
	var fa, fb, fc, fd, bD, fe, e, g, f, h, ff, aV, fg, fh, fi, fj int32
	var fk, fl, aW, fm, fn, aX, fo, fp, fq, fr, aY, fs, ft, fu, fv, fw int32
	var Z, aa, fx, fy, aZ, fz, fA, fB, aq int32
	var hN int64
	_, _, _ = fI, fN, gE
	bE = 0
	fC = m.G0
	b = fC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	fD = m.G1
	hN = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hN
	if l3 == bE {
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto d
	}
	if a0 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 3911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 122975
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, at+122397, b)
	a = m.M
d:
	fB = m.G1
	Fn12445(m, fB+3868, 548, fB+854)
	a = m.M
	aq = 0
f:
	m.G0 = b + 96
	return aq
W:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[106])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[107])))
	fQ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fP, a6, fQ)
	a = m.M
	if ac == bN {
		goto aN
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bP {
		x = ac
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bP + 1
	x = ac
X:
	fU = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[108])))
	fV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if bT == 0 {
		goto aO
	}
	fW = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, x, bS)
	a = m.M
	v = fW
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	if v == 0 {
		p = x
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	fY = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[109])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if bX == 0 {
		goto aQ
	}
	f0 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	J = f0
aR:
	if J != 0 {
		goto aS
	}
	p = 0
c:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == ch {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ck
	if p == ck {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto l
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	ad = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if ad == a9 {
		i = a9
		goto aT
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	i = gc
aT:
	gd = m.G80
	L = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = m.G79
	if i == L {
		N = ad
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(ge)))
	if i == t {
		N = ad
		goto n
	}
	gf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if -1 < gg {
		goto Z
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if gh&64 == 0 {
		goto Z
	}
	if L == 0 {
		goto aU
	}
	ae = 1
	if i == L {
		q = ae
		goto b
	}
	if i == t {
		q = ae
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ba != 0 {
		goto aV
	}
	bb = i
aW:
	if bb == 0 {
		goto aX
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cp != L {
		bb = cp
		goto aW
	}
	q = ae
b:
	az = q
o:
	cy = az
	aA = ad
aY:
	if cy == 0 {
		goto aZ
	}
	N = aA
n:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = cz
	if N == cz {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cA {
		goto g
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cB
	if cB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	cY = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = I
	if aF == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bp = 0
	if o == bp {
		F = bp
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		F = bp
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	bq = 0
	if c4 == bq {
		e9 = bq
		goto aa
	}
	F = bq
e:
	fa = m.G5
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		Z = fa
		aa = F
		goto ab
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	Z = fc
	aa = F
ab:
	if aa == 0 {
		goto r
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fx {
		goto r
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fy
	if fy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ == 0 {
		aq = Z
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		aq = Z
		goto f
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fA
	if fA != 0 {
		aq = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aq = Z
	goto f
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bL + 1
a1:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bM + 1
a2:
	fO = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	I = H
	k = a5
	o = fO
	goto W
a3:
	if G == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
s:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	bH = b + 60
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(C)+92))
	a3 = fJ
a4:
	H = *(*int32)(unsafe.Add(a, uint32(a3)))
	if H == 0 {
		goto a5
	}
	fK = m.G5
	if H != fK {
		goto a0
	}
a5:
	bI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bI != 0 {
		a3 = bI
		goto a4
	}
	a4 = 0
	I = a4
	k = a4
	o = a4
	goto W
U:
	if l2 != 1 {
		goto aM
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	c = as
	goto s
V:
	a2 = 0
	fE = m.G1
	fF = Fn12564(m, l3, l1+l2<<2, b+56, a2, b+52, l2, a0, fE+3911, a2)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fF < a2 {
		goto a3
	}
	if l2 != 0 {
		c = G
		goto s
	}
	if G != 0 {
		c = G
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 3911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 122975
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, ar+122397, b+32)
	a = m.M
	goto d
aL:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	goto V
a:
	ff = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = I
	if aV == 0 {
		goto t
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fg {
		goto t
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fh
	if fh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	fk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fk {
		goto v
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fl
	if fl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aW == 0 {
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		goto w
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aX == 0 {
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fo {
		goto x
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fp
	if fp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fq {
		goto y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fr
	if fr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aY == 0 {
		goto z
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fs {
		goto z
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ft
	if ft != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto A
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	fw = m.G1
	Fn12445(m, fw+3868, h, fw+854)
	a = m.M
	Z = 0
	aa = g
	goto ab
B:
	fe = 0
	e = fe
	g = d
	f = fe
	h = bD
	goto a
ac:
	fd = 0
	e = fd
	g = d
	f = fd
	h = 560
	goto a
aa:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	F = e9
	goto e
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if ds == 0 {
		goto a8
	}
	gG = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[110])))
	if aN == 0 {
		goto a9
	}
	gH = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	u = gH
ba:
	du = 557
	if u == 0 {
		bD = du
		goto B
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dv + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	ak = m.Env.PyObject_VectorcallMethod(m, gK, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if dw < 1073741824 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
C:
	if ak == 0 {
		bD = du
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dA {
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dB
	if dB == 0 {
		e1 = ak
		goto ae
	}
h:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	if k == e2 {
		goto D
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto D
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e4
	if e4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if I == 0 {
		goto E
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e5 {
		goto E
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e6
	if e6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if o == 0 {
		F = d
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		F = d
		goto e
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		F = d
		goto e
	}
	e9 = d
	goto aa
aN:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto af
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, bQ, fS)
	a = m.M
	if fT != 0 {
		goto bd
	}
	p = 0
	goto c
af:
	bR = Fn12448(m, a6)
	a = m.M
	if bR != 0 {
		x = bR
		goto X
	}
	p = 0
	goto c
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aO:
	fX = m.Env.PyObject_GetAttr(m, x, bS)
	a = m.M
	v = fX
	goto aP
aQ:
	f1 = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	J = f1
	goto aR
aS:
	f2 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[112])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if bZ == 0 {
		goto be
	}
	f4 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	S = f4
bf:
	if S == 0 {
		p = J
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f7 = m.G43
	if f6 == f7 {
		goto bg
	}
	D = 0
	au = bH
	av = -2147483646
	K = v
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	b4 = 0
	d = Fn12434(m, K, au, av, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if D == b4 {
		goto G
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto ag
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b9 {
		goto ah
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ca
	if ca != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cb {
		goto ai
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cc
	if cc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	if d == V {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f8 = m.G31
	if d == f8 {
		goto aj
	}
	f9 = m.G30
	if d == f9 {
		goto aj
	}
	ga = m.G5
	if d != ga {
		goto bi
	}
aj:
	gb = m.G31
	ds = base.B2i32(d == gb)
	goto ad
be:
	f5 = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	S = f5
	goto bf
bg:
	T = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b0 + 1
bj:
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	a7 = 3
	a8 = b + 56
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		D = T
		au = a8
		av = a7
		K = U
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		D = T
		au = a8
		av = a7
		K = U
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	D = T
	au = a8
	av = a7
	K = U
	goto F
bh:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aw == 0 {
		p = V
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cf {
		p = V
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cg
	if cg != 0 {
		p = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	p = V
	goto c
bi:
	cd = 0
	ce = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cd <= ce {
		ds = ce
		goto ad
	}
	e = cd
	g = d
	f = 0
	h = 556
	goto a
i:
	dr = 0
	e = aL
	g = dr
	f = dr
	h = aM
	goto a
bl:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	y = *(*int32)(unsafe.Add(a, uint32(c5)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c5))) = br
	if y == br {
		goto bm
	}
	gC = m.G5
	if y != gC {
		goto bn
	}
bm:
	if y == 0 {
		goto H
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c6 {
		goto H
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c7
	if c7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	da = 0
	ai = da
	aj = da
	db = br
bo:
	Fn12582(m, ag, b+80, b+76, b+72)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	de = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = db
	if aG == 0 {
		goto I
	}
	df = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	if aj == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	if ai == 0 {
		goto K
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dj {
		goto K
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dk
	if dk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		goto al
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if gD == W {
		goto al
	}
	gE = m.Env.PyException_SetTraceback(m, aI, W)
	a = m.M
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = aI
	if aJ == 0 {
		goto L
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dl {
		goto L
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dm
	if dm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aH == 0 {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto M
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = do
	if do != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	if W == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = aK
	aM = 554
	goto i
aZ:
	gq = m.G67
	af = 0
	aB = 550
	if aA == af {
		aL = af
		aM = aB
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	E = *(*int32)(unsafe.Add(a, uint32(gq)))
	if O == E {
		goto O
	}
	gr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gr)+84))
	if cC&67108864 == 0 {
		goto bp
	}
	gs = Fn12571(m, O, E)
	a = m.M
	bn = gs
am:
	bo = 0
	if bn == bo {
		e = af
		g = bo
		f = bo
		h = aB
		goto a
	}
O:
	cH = m.G1
	Fn12445(m, cH+3868, 550, cH+854)
	a = m.M
	Fn12582(m, C, b+92, b+88, b+84)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cI + 1
bq:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cK = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, gB, b+56, int32(-2147483645), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto an
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aC == 0 {
		goto bl
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cN {
		goto ao
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cO
	if cO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto ap
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cT {
		goto aq
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == cV {
		goto Q
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cW {
		goto Q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cX
	if cX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto g
Z:
	gl = m.Env.PyErr_GivenExceptionMatches(m, i, L)
	a = m.M
	if gl == 0 {
		goto bs
	}
	gm = *(*int32)(unsafe.Add(a, uint32(C)+88))
	N = gm
	goto n
aU:
	ct = 1
	if i == t {
		q = ct
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bg == 0 {
		goto bt
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= cu {
		goto bu
	}
	az = 0
	goto o
aX:
	gi = m.G14
	if L == gi {
		q = ae
		goto b
	}
	bf = i
bv:
	if bf == 0 {
		goto bw
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if cs != t {
		bf = cs
		goto bv
	}
	q = ae
	goto b
aV:
	cq = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= cq) {
		az = 0
		goto o
	}
	bc = ba + 16
	bd = cq + -1
bx:
	cr = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(cr == L) | base.B2i32(cr == t)
	if be != 0 {
		q = be
		goto b
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto bx
	}
	q = be
	goto b
bw:
	gj = m.G14
	az = base.B2i32(t == gj)
	goto o
bt:
	bj = i
by:
	if bj == 0 {
		goto bz
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cx != t {
		bj = cx
		goto by
	}
	q = ct
	goto b
bu:
	bh = bg + 16
	bi = cu + -1
bA:
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	cw = base.B2i32(cv == t)
	if cv == t {
		q = cw
		goto b
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bA
	}
	q = cw
	goto b
bz:
	gk = m.G14
	q = base.B2i32(t == gk)
	goto b
bs:
	gn = m.Env.PyErr_GivenExceptionMatches(m, i, t)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(C)+88))
	cy = gn
	aA = gp
	goto aY
bp:
	gt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+84))
	if -1 < gu {
		goto j
	}
	if -1 < cC {
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if gv&1073741824 == 0 {
		goto j
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if gw&64 == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)+172))
	if bk == 0 {
		goto bB
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if cD < 1 {
		aL = af
		aM = aB
		goto i
	}
	bl = bk + 16
	cE = cD
bC:
	gx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gx == E {
		goto O
	}
	cF = cE + -1
	if cF == 0 {
		aL = af
		aM = aB
		goto i
	}
	bl = bl + 4
	cE = cF
	goto bC
j:
	gz = m.Env.PyErr_GivenExceptionMatches(m, O, E)
	a = m.M
	bn = gz
	goto am
bB:
	bm = O
bD:
	if bm == 0 {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if cG != E {
		bm = cG
		goto bD
	}
	goto O
bE:
	gy = m.G14
	bn = base.B2i32(E == gy)
	goto am
bn:
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c8 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c8 + 1
bF:
	ah = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ah != 0 {
		goto bG
	}
	bt = 0
ar:
	ai = bt
	aj = bs
	db = y
	goto bo
bG:
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		bt = ah
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c9 + 1
	bt = ah
	goto ar
ae:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	goto h
a8:
	gL = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[115])))
	if aN == 0 {
		goto bH
	}
	gM = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	s = gM
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	bv = 559
	if s == 0 {
		bD = bv
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dD + 1
bJ:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	w = m.Env.PyObject_VectorcallMethod(m, gP, b+56, int32(-2147483647), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		goto R
	}
	bx = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		dG = bx
		goto bK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		goto R
	}
	dG = dF
bK:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if w != 0 {
		goto bL
	}
	e = bw
	g = d
	f = 0
	h = bv
	goto a
a9:
	gI = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	u = gI
	goto ba
bc:
	bu = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dy = bu
bN:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto C
bM:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto C
	}
	dy = dx
	goto bN
bH:
	gN = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	s = gN
	goto bI
bL:
	gQ = m.G31
	if w == gQ {
		goto as
	}
	gR = m.G30
	if w == gR {
		goto as
	}
	gS = m.G5
	if w != gS {
		goto bO
	}
as:
	gT = m.G31
	dK = base.B2i32(w == gT)
bP:
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto at
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dN
	if dK == dN {
		goto au
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[106])))
	by = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[117])))
	gV = *(*int32)(unsafe.Add(a, uint32(by)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gU, by, gV)
	a = m.M
	if al == dO {
		goto bQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		z = al
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dQ + 1
	z = al
av:
	gZ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[118])))
	g0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dU == 0 {
		goto bR
	}
	g1 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, z, dT)
	a = m.M
	A = g1
bS:
	dV = 560
	if A != 0 {
		goto bT
	}
	e = z
	g = d
	f = 0
	h = dV
	goto a
bO:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bP
	}
	e = dI
	g = d
	f = 0
	h = bv
	goto a
au:
	g8 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[119])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if eb == 0 {
		goto bU
	}
	ha = m.G31
	hb = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, c, ea, ha)
	a = m.M
	ec = hb
bV:
	aT = 0
	if aT <= ec {
		goto bW
	}
	e = aT
	g = d
	f = 0
	h = 561
	goto a
bQ:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto bX
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dR, gX)
	a = m.M
	if gY == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dS = Fn12448(m, by)
	a = m.M
	if dS == 0 {
		goto ac
	}
	z = dS
	goto av
bR:
	g2 = m.Env.PyObject_GetAttr(m, z, dT)
	a = m.M
	A = g2
	goto bS
bT:
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto aw
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	g3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g4 = m.G43
	if g3 == g4 {
		goto bY
	}
	aO = 0
	aP = -2147483646
	aQ = bH
	P = A
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g6
	d2 = 0
	g7 = Fn12434(m, P, aQ, aP, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g7
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR == d2 {
		goto T
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d3 {
		goto T
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d4
	if d4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto ax
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS != 0 {
		goto bZ
	}
	e = d5
	g = d
	f = 0
	h = dV
	goto a
bY:
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	am = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dY + 1
b0:
	dZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dZ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dZ + 1
b1:
	bz = 3
	bA = b + 56
	d0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d0 {
		aO = X
		aP = bz
		aQ = bA
		P = am
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	if d1 != 0 {
		aO = X
		aP = bz
		aQ = bA
		P = am
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aO = X
	aP = bz
	aQ = bA
	P = am
	goto S
bZ:
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		goto ay
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d9
	if d9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto au
bU:
	hc = m.G31
	hd = m.Env.PyObject_SetAttr(m, c, ea, hc)
	a = m.M
	ec = hd
	goto bV
bW:
	he = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[115])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if ee == 0 {
		goto b2
	}
	hg = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, ed)
	a = m.M
	l = hg
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	bB = 562
	if l != 0 {
		goto b4
	}
	e = aT
	g = d
	f = 0
	h = bB
	goto a
b2:
	hh = m.Env.PyObject_GetAttr(m, c, ed)
	a = m.M
	l = hh
	goto b3
b4:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ef + 1
b5:
	hi = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[109])))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if eh == 0 {
		goto b6
	}
	hk = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	Y = hk
b7:
	if Y == 0 {
		e = aT
		g = d
		f = l
		h = bB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	an = m.Env.PyObject_VectorcallMethod(m, hn, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto az
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ek {
		goto aA
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = el
	if el != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	if an != 0 {
		goto b8
	}
	e = eo
	g = d
	f = 0
	h = bB
	goto a
b6:
	hl = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	Y = hl
	goto b7
b8:
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ep {
		goto aC
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eq
	if eq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = er
	ho = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[115])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if et == er {
		goto b9
	}
	hq = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	j = hq
ca:
	eu = 0
	aU = 563
	if j != 0 {
		goto cb
	}
	e = 0
	g = d
	f = eu
	h = aU
	goto a
b9:
	hr = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	j = hr
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ev {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ev + 1
cc:
	hs = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[110])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if ex == 0 {
		goto cd
	}
	hu = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	B = hu
ce:
	if B == 0 {
		e = j
		g = d
		f = eu
		h = aU
		goto a
	}
	hw = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[122])))
	hx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ez == 0 {
		goto cf
	}
	hy = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, B, ey)
	a = m.M
	Q = hy
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	if Q != 0 {
		goto ch
	}
	e = j
	g = d
	f = B
	h = aU
	goto a
cd:
	hv = m.Env.PyObject_GetAttr(m, c, ew)
	a = m.M
	B = hv
	goto ce
cf:
	hz = m.Env.PyObject_GetAttr(m, B, ey)
	a = m.M
	Q = hz
	goto cg
ch:
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto aD
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, hB, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aE
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		goto aG
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aG:
	if ao == 0 {
		e = 0
		g = d
		f = eG
		h = aU
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eJ {
		goto aH
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eK
	if eK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eL
	hC = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[115])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if eN == eL {
		goto ci
	}
	hE = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	n = hE
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	eO = 0
	bC = 564
	if n != 0 {
		goto ck
	}
	e = 0
	g = d
	f = eO
	h = bC
	goto a
ci:
	hF = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	n = hF
	goto cj
ck:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eP + 1
cl:
	hG = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[124])))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if eR == 0 {
		goto cm
	}
	hI = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	R = hI
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R == 0 {
		e = n
		g = d
		f = eO
		h = bC
		goto a
	}
	hK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	ap = m.Env.PyObject_VectorcallMethod(m, hM, b+56, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eS {
		goto aI
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eT
	if eT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	eU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eU {
		goto aJ
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eV
	if eV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aJ:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if ap != 0 {
		goto co
	}
	e = 0
	g = d
	f = eW
	h = bC
	goto a
cm:
	hJ = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	R = hJ
	goto cn
co:
	eZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eZ {
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e0
	if e0 != 0 {
		goto h
	}
	e1 = ap
	goto ae
}
func Fn13410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fn, b, bv, fo, ar, bw, aX, bx, aY, by, fp, bz, fq, aZ, bA, a0 int32
	var bB, as, fr, fs, ft, fu, bC, fv, bD, a1, a2, bE, fw, bF, bG, a3 int32
	var S, T, fx, fy, fz, fA, bH, bI, c, a4, fB, bJ, fC, bK, fD, fE int32
	var s, bL, fF, bM, bN, G, fG, bO, bP, fH, fI, bQ, bR, e, bS, fJ int32
	var bT, bU, H, bV, bW, bX, at, fK, I, bY, fL, au, av, bZ, b0, b1 int32
	var b2, ad, U, b3, b4, b5, aw, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var ax, fM, a5, J, fN, cf, a6, cg, a7, ch, fO, ay, t, u, fP, ci int32
	var fQ, cj, fR, fS, d, ck, fT, a8, fU, ae, cl, cm, fV, fW, fX, cn int32
	var K, L, co, cp, cq, cr, fY, a9, fZ, af, cs, ct, f0, f1, f2, cu int32
	var f3, f4, cv, cw, N, cx, cy, cz, cA, cB, cC, f5, ba, f6, ag, cD int32
	var cE, f7, f8, f9, cF, O, cG, cH, cI, cJ, cK, ga, cL, gb, cM, gc int32
	var gd, cN, cO, cP, ge, bb, gf, ah, cQ, cR, gg, gh, gi, bc, P, gj int32
	var cS, gk, cT, gl, gm, cU, cV, cW, cX, gn, cY, gp, cZ, gq, gr, g int32
	var c0, gs, gt, c1, c2, c3, az, c4, bd, gu, c5, gv, be, aA, aB, aC int32
	var c6, aD, B, ai, gw, i, w, aE, gx, gy, c7, gz, bf, c8, bg, c9 int32
	var bh, da, bi, db, dc, gA, gB, gC, bj, dd, de, df, gD, dg, gE, dh int32
	var gF, gG, k, di, dj, dk, gH, gI, aj, dl, bk, dm, dn, do, dp, dq int32
	var dr, ds, gJ, dt, gK, du, gL, gM, gN, dv, gO, gP, gQ, gR, Q, dw int32
	var dx, dy, dz, n, aF, dA, dB, dC, gS, gT, aG, dD, dE, bl, dF, dG int32
	var dH, gU, bm, gV, ak, dI, dJ, gW, gX, gY, dK, bn, C, gZ, x, dL int32
	var g0, dM, g1, dN, g2, g3, V, g4, g5, D, dO, dP, dQ, dR, bo, dS int32
	var dT, g6, g7, dU, g8, g9, ha, hb, hc, hd, aH, bp, dV, dW, dX, dY int32
	var W, al, dZ, d0, X, d1, d2, d3, d4, d5, d6, d7, d8, bq, d9, ea int32
	var aI, eb, ec, br, ed, y, z, aJ, bs, ee, ef, h, j, l, eg, eh int32
	var ei, ej, ek, f, v, aK, el, em, aL, en, eo, ep, A, Y, Z, aa int32
	var he, eq, hf, hg, hh, er, hi, hj, hk, hl, o, es, et, eu, ev, hm int32
	var hn, ho, hp, hq, bt, ew, ex, hr, aM, R, ey, aN, ez, eA, eB, eC int32
	var aO, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aP, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, E, eX, bu, hs, ht, am, eY, eZ, e0, e1 int32
	var e2, e3, e4, p, q, r, aQ, e5, e6, an, ao, F, aR, e7, e8, e9 int32
	var fa, fb, ab, ac, fc, fd, aS, fe, ff, aT, fg, fh, ap, aU, hu, hv int32
	var hw, aV, fi, fj, aW, fk, fl, fm, aq int32
	var hx int64
	_, _, _ = ft, hb, hw
	fn = m.G0
	b = fn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bv = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fo
	hx = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hx
	if l3 == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto M
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto N
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as + 11302
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + 30144
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, as+122397, b+16)
	a = m.M
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fk {
		goto m
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fl
	if fl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	fm = m.G1
	Fn13203(m, fm+11270, 536, fm+2479)
	a = m.M
	aq = 0
i:
	m.G0 = b + 112
	return aq
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fi {
		goto h
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fj
	if fj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 11302
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU + 30144
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aU+122397, b+48)
	a = m.M
	goto g
aN:
	ap = S + 2
	goto f
aO:
	ap = S + 3
	goto f
j:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	fB = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[127])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if bK == a4 {
		goto aP
	}
	fD = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	s = fD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto aR
	}
	bL = 0
	an = bL
	ao = 541
	F = bL
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e7 {
		goto n
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8
	if e8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	if F == 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	fb = m.G1
	Fn13203(m, fb+11270, ao, fb+2479)
	a = m.M
	ab = 0
	ac = an
O:
	if ac == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		goto q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ff
	if ff != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		aq = ab
		goto i
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		aq = ab
		goto i
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		aq = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aq = ab
	goto i
P:
	bD = (2 - l2) & 3
	if bD == 0 {
		a3 = l2
		goto aS
	}
	a1 = l2
	a2 = b + 80 + l2<<2
	bE = bD
aT:
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fw == 0 {
		ap = a1
		goto f
	}
	bF = a1 + 1
	bG = bE + -1
	if bG != 0 {
		a1 = bF
		a2 = a2 + 4
		bE = bG
		goto aT
	}
	a3 = bF
aS:
	if uint32(l2+1) < 3 {
		goto j
	}
	S = a3
	T = b + 80 + a3<<2
aU:
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if fx == 0 {
		ap = S
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fy != 0 {
		goto aV
	}
	ap = S + 1
	goto f
aK:
	fu = m.G1
	bC = 0
	fv = Fn13324(m, l3, bw, b+88, b+80, l2, ar, fu+11302, bC)
	a = m.M
	if fv < bC {
		goto g
	}
	goto P
M:
	if l2 != 2 {
		goto aM
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	goto j
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	fp = m.G1
	bz = 0
	fq = Fn13324(m, l3, bw, b+88, b+80, l2, ar, fp+11302, bz)
	a = m.M
	if fq < bz {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto P
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bx {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bx + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto N
aV:
	fz = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fz == 0 {
		goto aN
	}
	fA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fA == 0 {
		goto aO
	}
	bH = S + 4
	if bH != 2 {
		S = bH
		T = T + 16
		goto aU
	}
	goto j
aP:
	fE = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	s = fE
	goto aQ
aR:
	fF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[128])))
	G = m.Env.X_PyType_Lookup(m, bM, bN)
	a = m.M
	if G == 0 {
		goto a0
	}
	fG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)+136))
	if bO != 0 {
		goto a1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bP {
		e = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bP + 1
	e = G
Q:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	fJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[129])))
	H = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if H == bS {
		goto a2
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+136))
	if bW != 0 {
		goto a3
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bX + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = H
	bY = bV
a5:
	fL = m.G43
	if bY == fL {
		goto a6
	}
	ad = I
	U = 0
	b3 = b + 92
	b4 = -2147483648
a7:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aw = Fn13193(m, ad, b3, b4)
	a = m.M
	if U == b5 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if aw == ca {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	a5 = fM
a8:
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	if J == 0 {
		goto a9
	}
	fN = m.G5
	if J != fN {
		goto ba
	}
a9:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cf != 0 {
		a5 = cf
		goto a8
	}
	a6 = 0
	ay = a6
	t = a6
	u = a6
bb:
	fP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[130])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cj == 0 {
		goto bc
	}
	fR = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	d = fR
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto be
	}
	f = 0
	v = 542
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	ep = m.G1
	Fn13203(m, ep+11270, v, ep+2479)
	a = m.M
	Fn13334(m, ax, b+100, b+104, b+108)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if aa == 0 {
		R = A
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if eq != 0 {
		goto bf
	}
	hf = m.Env.PyObject_Call(m, e, aa, int32(0))
	a = m.M
	o = hf
U:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	eu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	if o == 0 {
		R = A
		goto v
	}
	hm = m.G31
	if o == hm {
		goto X
	}
	hn = m.G30
	if o == hn {
		goto X
	}
	ho = m.G5
	if o != ho {
		goto bg
	}
X:
	hp = m.G31
	bt = base.B2i32(o == hp)
bh:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if bt < 0 {
		R = A
		goto v
	}
	if bt != 0 {
		goto bi
	}
	hr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, hr, A, Y, Z)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	R = aM
v:
	ey = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ay
	if aN == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto x
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	aO = 541
	if u == 0 {
		p = f
		q = aO
		r = R
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		p = f
		q = aO
		r = R
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		p = f
		q = aO
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = f
	q = aO
	r = R
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		an = p
		ao = q
		F = r
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e5 {
		an = p
		ao = q
		F = r
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e6
	if e6 != 0 {
		an = p
		ao = q
		F = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	an = p
	ao = q
	F = r
	goto k
Z:
	bR = 0
	p = bR
	q = 541
	r = bR
	goto d
a1:
	bQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, G, s, bM)
	a = m.M
	if bQ != 0 {
		e = bQ
		goto Q
	}
	goto Z
a0:
	fH = m.G4
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	m.Env.PyErr_SetObject(m, fI, bN)
	a = m.M
	goto Z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
bj:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	am = m.Env.PyObject_VectorcallMethod(m, ht, b+88, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aa
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if am != 0 {
		goto bk
	}
	p = E
	q = 549
	r = bu
	goto d
ab:
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	E = eV
	goto e
a:
	eg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eg {
		goto ac
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eh
	if eh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ei
	if h == ei {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ej {
		goto y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ek
	if ek != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	f = 0
	v = l
	goto b
ad:
	h = 0
	j = d
	l = 542
	goto a
bl:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	bs = 543
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		f = aJ
		v = bs
		goto b
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		f = aJ
		v = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = aJ
	v = bs
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = y
	v = z
	goto b
bm:
	ec = 543
	br = 0
	ed = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ed == br {
		f = br
		v = ec
		goto b
	}
	h = br
	j = ed
	l = ec
	goto a
l:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	f = eb
	v = aI
	goto b
ae:
	dH = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[132])))
	bm = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[133])))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bm, gV)
	a = m.M
	if ak == 0 {
		goto bn
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dI + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	C = ak
bp:
	gZ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[134])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dL + 1
bq:
	g0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[130])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dN == 0 {
		goto br
	}
	g2 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	V = g2
bs:
	if V == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	D = m.Env.PyObject_VectorcallMethod(m, g5, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	dO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	bo = 0
	dS = 543
	if D == bo {
		y = bo
		z = dS
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g6 = m.G17
	if dT == g6 {
		goto ah
	}
	g7 = m.G5
	if D == g7 {
		goto ah
	}
	dU = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU + 30210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, dU+29915, b)
	a = m.M
	y = bo
	z = dS
	goto c
bt:
	cC = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[132])))
	ba = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[136])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f5, ba, f6)
	a = m.M
	if ag == 0 {
		goto bu
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		O = ag
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD + 1
	O = ag
ai:
	cG = Fn13350(m, d, O)
	a = m.M
	if cG < 0 {
		h = O
		j = d
		l = L
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto ak
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cG != 0 {
		goto ae
	}
	ga = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[137])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gb)+76))
	if cM == 0 {
		goto bv
	}
	gc = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, bI)
	a = m.M
	cN = gc
bw:
	cO = 0
	if cO <= cN {
		goto bx
	}
	y = cO
	z = 544
	goto c
al:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto ae
z:
	cx = Fn13350(m, d, N)
	a = m.M
	if cx < 0 {
		h = N
		j = d
		l = L
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	if cx == 0 {
		goto bt
	}
	goto al
s:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ao
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	p = 0
	q = 541
	r = 0
	goto d
a2:
	f3 = m.G4
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto s
a3:
	at = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, H, s, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if at == 0 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	I = at
	bY = fK
	goto a5
a6:
	au = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ + 1
by:
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto ap
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	ad = av
	U = au
	b3 = b + 88
	b4 = 1
	goto a7
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
bA:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch + 1
bB:
	fO = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ay = J
	t = a7
	u = fO
	goto bb
bc:
	fS = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	d = fS
	goto bd
be:
	ck = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[132])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[138])))
	fU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a8, fU)
	a = m.M
	if ae == 0 {
		goto bC
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		K = ae
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl + 1
	K = ae
aq:
	L = 542
	co = Fn13350(m, d, K)
	a = m.M
	if co < 0 {
		h = K
		j = d
		l = L
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto ar
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if co != 0 {
		goto al
	}
	cr = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[132])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[139])))
	fZ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fY, a9, fZ)
	a = m.M
	if af == 0 {
		goto bD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		N = af
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	N = af
	goto z
bC:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bE
	}
	fV = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cm, fW)
	a = m.M
	if fX == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cn = Fn13206(m, a8)
	a = m.M
	if cn == 0 {
		goto ad
	}
	K = cn
	goto aq
bD:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	f0 = m.G11
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, ct, f1)
	a = m.M
	if f2 != 0 {
		goto bF
	}
	h = 0
	j = d
	l = L
	goto a
as:
	cu = Fn13206(m, a9)
	a = m.M
	if cu != 0 {
		N = cu
		goto z
	}
	h = 0
	j = d
	l = L
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bu:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto at
	}
	f7 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cE, f8)
	a = m.M
	if f9 != 0 {
		goto bG
	}
	h = 0
	j = d
	l = L
	goto a
at:
	cF = Fn13206(m, ba)
	a = m.M
	if cF != 0 {
		O = cF
		goto ai
	}
	h = 0
	j = d
	l = L
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bv:
	gd = m.Env.PyObject_SetAttr(m, c, cL, bI)
	a = m.M
	cN = gd
	goto bw
bx:
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[132])))
	bb = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[136])))
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bb, gf)
	a = m.M
	if ah == 0 {
		goto bH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	P = ah
bJ:
	gj = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[130])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if cT == 0 {
		goto bK
	}
	gl = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, P)
	a = m.M
	cU = gl
bL:
	cV = 0
	if cV <= cU {
		goto bM
	}
	h = cV
	j = P
	l = 545
	goto a
bH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto au
	}
	gg = m.G11
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cR, gh)
	a = m.M
	if gi != 0 {
		goto bN
	}
	aI = 545
	goto l
au:
	bc = Fn13206(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	if bc != 0 {
		P = bc
		goto bJ
	}
	f = 0
	v = 545
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	gm = m.Env.PyObject_SetAttr(m, c, cS, P)
	a = m.M
	cU = gm
	goto bL
bM:
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cW {
		goto av
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cX
	if cX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	gn = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[140])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cZ == 0 {
		goto bO
	}
	gq = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	g = gq
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto bQ
	}
	f = 0
	v = 546
	goto b
bO:
	gr = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	g = gr
	goto bP
bQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gs = m.G20
	if c0 == gs {
		goto bR
	}
	gt = m.G21
	if c0 != gt {
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c1 <= 1073741823 {
		goto bT
	}
	aD = 0
	B = g
	ai = 0
A:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = 0
	w = aD
	aE = gw
B:
	if ai != 0 {
		goto bU
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gy = m.G20
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gx != gy {
		goto bV
	}
	if c7 <= w {
		goto aw
	}
	gz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(gz+w<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if c8 < 1073741824 {
		bh = bf
		da = c8
		goto ax
	}
	bi = bf
ay:
	n = bi
	aF = w + 1
bW:
	if i == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dC + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	aG = m.Env.PyObject_VectorcallMethod(m, gT, b+88, int32(-2147483646), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dD {
		goto az
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	if aG == 0 {
		goto bY
	}
	bl = 0
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		i = n
		w = aF
		aE = bl
		goto B
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		i = n
		w = aF
		aE = bl
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	i = n
	w = aF
	aE = bl
	goto B
aA:
	if 1073741823 < be {
		aD = aA
		B = aB
		ai = aC
		goto A
	}
	c6 = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		aD = aA
		B = aB
		ai = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = aA
	B = aB
	ai = aC
	goto A
bS:
	az = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	c4 = 546
	bd = 0
	if az == bd {
		h = bd
		j = g
		l = c4
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gu)+112))
	if c5 == 0 {
		h = bd
		j = g
		l = c4
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	be = gv
	aA = -1
	aB = az
	aC = c5
	goto aA
bT:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	c3 = 0
	be = c2
	aA = c3
	aB = g
	aC = c3
	goto aA
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	y = n
	z = 547
	goto c
D:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aB:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	gD = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[127])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dh == df {
		goto bZ
	}
	gF = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	k = gF
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	di = 548
	if k == 0 {
		y = i
		z = di
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dj + 1
b1:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aj = m.Env.PyObject_VectorcallMethod(m, gI, b+88, int32(-2147483647), dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if dl < 1073741824 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
E:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dp
	if aj == dp {
		y = i
		z = di
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dq {
		goto aC
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dr
	if dr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	Fn13174(m, t)
	a = m.M
	Fn13174(m, ay)
	a = m.M
	Fn13174(m, u)
	a = m.M
	gJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[143])))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if du != 0 {
		goto b3
	}
	gL = m.Env.PyObject_Call(m, e, dt, int32(0))
	a = m.M
	Q = gL
F:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto aD
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if Q != 0 {
		goto b4
	}
	p = i
	q = 541
	r = 0
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto D
bU:
	db = m.T0[ai].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if db != 0 {
		n = db
		aF = w
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto D
	}
	gA = m.G22
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = Fn13226(m, dc, gB)
	a = m.M
	if gC != 0 {
		goto b5
	}
	y = i
	z = 546
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(bh))) = da + 1
	bi = bh
	goto ay
bV:
	if c7 <= w {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B+16+w<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		bi = bg
		goto ay
	}
	bh = bg
	da = c9
	goto ax
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
bZ:
	gG = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	k = gG
	goto b0
b2:
	bk = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dn = bk
b7:
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto E
b6:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm
	goto b7
b3:
	gM = m.G1
	gN = m.Env.Py_EnterRecursiveCall(m, gM+19140)
	a = m.M
	if gN != 0 {
		Q = ds
		goto F
	}
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, e, dt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		Q = dv
		goto F
	}
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO != 0 {
		goto b8
	}
	gP = m.G1
	gQ = m.G12
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetString(m, gR, gP+55227)
	a = m.M
b8:
	Q = 0
	goto F
b4:
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		E = i
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		E = i
		goto e
	}
	eV = i
	eW = Q
	goto ab
bn:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto aE
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dJ, gX)
	a = m.M
	if gY != 0 {
		goto b9
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dK
	y = dK
	z = 543
	goto c
aE:
	bn = Fn13206(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	if bn != 0 {
		C = bn
		goto bp
	}
	y = 0
	z = 543
	goto c
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
br:
	g3 = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	V = g3
	goto bs
ah:
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hd = m.G43
	if hc == hd {
		goto ca
	}
	W = 0
	al = C
	dZ = -2147483647
	d0 = b + 92
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	X = Fn13193(m, al, d0, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if W == 0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto aG
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d7
	if X == d7 {
		goto bm
	}
	d8 = 0
	Fn13237(m, X, d8, d8)
	a = m.M
	bq = 543
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		aI = bq
		goto l
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		aI = bq
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aI = bq
	goto l
ca:
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dV {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dV + 1
cc:
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto aH
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	W = bp
	al = aH
	dZ = 2
	d0 = b + 88
	goto cb
bi:
	if A == 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		goto H
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	if eG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	if Y == eH {
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	if Z == eK {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = ay
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	if aP == eO {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if t == 0 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if u == 0 {
		E = f
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		E = f
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eU
	if eU != 0 {
		E = f
		goto e
	}
	eV = f
	eW = u
	goto ab
bf:
	hg = m.G1
	hh = m.Env.Py_EnterRecursiveCall(m, hg+19140)
	a = m.M
	if hh != 0 {
		goto aI
	}
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, e, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er != 0 {
		o = er
		goto U
	}
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi != 0 {
		goto aI
	}
	hj = m.G1
	hk = m.G12
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetString(m, hl, hj+55227)
	a = m.M
aI:
	o = 0
	goto U
bg:
	hq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bt = hq
	goto bh
bk:
	e0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e2 = m.G5
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < e3 {
		ab = e2
		ac = E
		goto O
	}
	e4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e4))) = e3 + 1
	ab = e4
	ac = E
	goto O
}
func Fn13411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fn, b, bv, fo, ar, bw, aX, bx, aY, by, fp, bz, fq, aZ, bA, a0 int32
	var bB, as, fr, fs, ft, fu, bC, fv, bD, a1, a2, bE, fw, bF, bG, a3 int32
	var S, T, fx, fy, fz, fA, bH, bI, c, a4, fB, bJ, fC, bK, fD, fE int32
	var s, bL, fF, bM, bN, G, fG, bO, bP, fH, fI, bQ, bR, e, bS, fJ int32
	var bT, bU, H, bV, bW, bX, at, fK, I, bY, fL, au, av, bZ, b0, b1 int32
	var b2, ad, U, b3, b4, b5, aw, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var ax, fM, a5, J, fN, cf, a6, cg, a7, ch, fO, ay, t, u, fP, ci int32
	var fQ, cj, fR, fS, d, ck, fT, a8, fU, ae, cl, cm, fV, fW, fX, cn int32
	var K, L, co, cp, cq, cr, fY, a9, fZ, af, cs, ct, f0, f1, f2, cu int32
	var f3, f4, cv, cw, N, cx, cy, cz, cA, cB, cC, f5, ba, f6, ag, cD int32
	var cE, f7, f8, f9, cF, O, cG, cH, cI, cJ, cK, ga, cL, gb, cM, gc int32
	var gd, cN, cO, cP, ge, bb, gf, ah, cQ, cR, gg, gh, gi, bc, P, gj int32
	var cS, gk, cT, gl, gm, cU, cV, cW, cX, gn, cY, gp, cZ, gq, gr, g int32
	var c0, gs, gt, c1, c2, c3, az, c4, bd, gu, c5, gv, be, aA, aB, aC int32
	var c6, aD, B, ai, gw, i, w, aE, gx, gy, c7, gz, bf, c8, bg, c9 int32
	var bh, da, bi, db, dc, gA, gB, gC, bj, dd, de, df, gD, dg, gE, dh int32
	var gF, gG, k, di, dj, dk, gH, gI, aj, dl, bk, dm, dn, do, dp, dq int32
	var dr, ds, gJ, dt, gK, du, gL, gM, gN, dv, gO, gP, gQ, gR, Q, dw int32
	var dx, dy, dz, n, aF, dA, dB, dC, gS, gT, aG, dD, dE, bl, dF, dG int32
	var dH, gU, bm, gV, ak, dI, dJ, gW, gX, gY, dK, bn, C, gZ, x, dL int32
	var g0, dM, g1, dN, g2, g3, V, g4, g5, D, dO, dP, dQ, dR, bo, dS int32
	var dT, g6, g7, dU, g8, g9, ha, hb, hc, hd, aH, bp, dV, dW, dX, dY int32
	var W, al, dZ, d0, X, d1, d2, d3, d4, d5, d6, d7, d8, bq, d9, ea int32
	var aI, eb, ec, br, ed, y, z, aJ, bs, ee, ef, h, j, l, eg, eh int32
	var ei, ej, ek, f, v, aK, el, em, aL, en, eo, ep, A, Y, Z, aa int32
	var he, eq, hf, hg, hh, er, hi, hj, hk, hl, o, es, et, eu, ev, hm int32
	var hn, ho, hp, hq, bt, ew, ex, hr, aM, R, ey, aN, ez, eA, eB, eC int32
	var aO, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aP, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, E, eX, bu, hs, ht, am, eY, eZ, e0, e1 int32
	var e2, e3, e4, p, q, r, aQ, e5, e6, an, ao, F, aR, e7, e8, e9 int32
	var fa, fb, ab, ac, fc, fd, aS, fe, ff, aT, fg, fh, ap, aU, hu, hv int32
	var hw, aV, fi, fj, aW, fk, fl, fm, aq int32
	var hx int64
	_, _, _ = ft, hb, hw
	fn = m.G0
	b = fn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bv = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fo
	hx = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hx
	if l3 == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto M
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto N
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as + 49023
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + 30144
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, as+122397, b+16)
	a = m.M
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fk {
		goto m
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fl
	if fl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	fm = m.G1
	Fn13203(m, fm+48991, 551, fm+2479)
	a = m.M
	aq = 0
i:
	m.G0 = b + 112
	return aq
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fi {
		goto h
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fj
	if fj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 49023
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU + 30144
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aU+122397, b+48)
	a = m.M
	goto g
aN:
	ap = S + 2
	goto f
aO:
	ap = S + 3
	goto f
j:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	fB = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[127])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if bK == a4 {
		goto aP
	}
	fD = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	s = fD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto aR
	}
	bL = 0
	an = bL
	ao = 556
	F = bL
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e7 {
		goto n
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8
	if e8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	if F == 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	fb = m.G1
	Fn13203(m, fb+48991, ao, fb+2479)
	a = m.M
	ab = 0
	ac = an
O:
	if ac == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		goto q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ff
	if ff != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		aq = ab
		goto i
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		aq = ab
		goto i
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		aq = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aq = ab
	goto i
P:
	bD = (2 - l2) & 3
	if bD == 0 {
		a3 = l2
		goto aS
	}
	a1 = l2
	a2 = b + 80 + l2<<2
	bE = bD
aT:
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fw == 0 {
		ap = a1
		goto f
	}
	bF = a1 + 1
	bG = bE + -1
	if bG != 0 {
		a1 = bF
		a2 = a2 + 4
		bE = bG
		goto aT
	}
	a3 = bF
aS:
	if uint32(l2+1) < 3 {
		goto j
	}
	S = a3
	T = b + 80 + a3<<2
aU:
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if fx == 0 {
		ap = S
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fy != 0 {
		goto aV
	}
	ap = S + 1
	goto f
aK:
	fu = m.G1
	bC = 0
	fv = Fn13324(m, l3, bw, b+88, b+80, l2, ar, fu+49023, bC)
	a = m.M
	if fv < bC {
		goto g
	}
	goto P
M:
	if l2 != 2 {
		goto aM
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	goto j
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	fp = m.G1
	bz = 0
	fq = Fn13324(m, l3, bw, b+88, b+80, l2, ar, fp+49023, bz)
	a = m.M
	if fq < bz {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto P
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bx {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bx + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto N
aV:
	fz = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fz == 0 {
		goto aN
	}
	fA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fA == 0 {
		goto aO
	}
	bH = S + 4
	if bH != 2 {
		S = bH
		T = T + 16
		goto aU
	}
	goto j
aP:
	fE = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	s = fE
	goto aQ
aR:
	fF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[128])))
	G = m.Env.X_PyType_Lookup(m, bM, bN)
	a = m.M
	if G == 0 {
		goto a0
	}
	fG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)+136))
	if bO != 0 {
		goto a1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bP {
		e = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bP + 1
	e = G
Q:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	fJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[129])))
	H = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if H == bS {
		goto a2
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+136))
	if bW != 0 {
		goto a3
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bX + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = H
	bY = bV
a5:
	fL = m.G43
	if bY == fL {
		goto a6
	}
	ad = I
	U = 0
	b3 = b + 92
	b4 = -2147483648
a7:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aw = Fn13193(m, ad, b3, b4)
	a = m.M
	if U == b5 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if aw == ca {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	a5 = fM
a8:
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	if J == 0 {
		goto a9
	}
	fN = m.G5
	if J != fN {
		goto ba
	}
a9:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cf != 0 {
		a5 = cf
		goto a8
	}
	a6 = 0
	ay = a6
	t = a6
	u = a6
bb:
	fP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[130])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cj == 0 {
		goto bc
	}
	fR = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	d = fR
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto be
	}
	f = 0
	v = 557
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	ep = m.G1
	Fn13203(m, ep+48991, v, ep+2479)
	a = m.M
	Fn13334(m, ax, b+100, b+104, b+108)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if aa == 0 {
		R = A
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if eq != 0 {
		goto bf
	}
	hf = m.Env.PyObject_Call(m, e, aa, int32(0))
	a = m.M
	o = hf
U:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	eu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	if o == 0 {
		R = A
		goto v
	}
	hm = m.G31
	if o == hm {
		goto X
	}
	hn = m.G30
	if o == hn {
		goto X
	}
	ho = m.G5
	if o != ho {
		goto bg
	}
X:
	hp = m.G31
	bt = base.B2i32(o == hp)
bh:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if bt < 0 {
		R = A
		goto v
	}
	if bt != 0 {
		goto bi
	}
	hr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, hr, A, Y, Z)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	R = aM
v:
	ey = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ay
	if aN == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto x
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	aO = 556
	if u == 0 {
		p = f
		q = aO
		r = R
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		p = f
		q = aO
		r = R
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		p = f
		q = aO
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = f
	q = aO
	r = R
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		an = p
		ao = q
		F = r
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e5 {
		an = p
		ao = q
		F = r
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e6
	if e6 != 0 {
		an = p
		ao = q
		F = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	an = p
	ao = q
	F = r
	goto k
Z:
	bR = 0
	p = bR
	q = 556
	r = bR
	goto d
a1:
	bQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, G, s, bM)
	a = m.M
	if bQ != 0 {
		e = bQ
		goto Q
	}
	goto Z
a0:
	fH = m.G4
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	m.Env.PyErr_SetObject(m, fI, bN)
	a = m.M
	goto Z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
bj:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	am = m.Env.PyObject_VectorcallMethod(m, ht, b+88, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aa
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if am != 0 {
		goto bk
	}
	p = E
	q = 564
	r = bu
	goto d
ab:
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	E = eV
	goto e
a:
	eg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eg {
		goto ac
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eh
	if eh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ei
	if h == ei {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ej {
		goto y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ek
	if ek != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	f = 0
	v = l
	goto b
ad:
	h = 0
	j = d
	l = 557
	goto a
bl:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	bs = 558
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		f = aJ
		v = bs
		goto b
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		f = aJ
		v = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = aJ
	v = bs
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = y
	v = z
	goto b
bm:
	ec = 558
	br = 0
	ed = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ed == br {
		f = br
		v = ec
		goto b
	}
	h = br
	j = ed
	l = ec
	goto a
l:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	f = eb
	v = aI
	goto b
ae:
	dH = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[132])))
	bm = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[133])))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bm, gV)
	a = m.M
	if ak == 0 {
		goto bn
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dI + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	C = ak
bp:
	gZ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[134])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dL + 1
bq:
	g0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[130])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dN == 0 {
		goto br
	}
	g2 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	V = g2
bs:
	if V == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	D = m.Env.PyObject_VectorcallMethod(m, g5, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	dO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	bo = 0
	dS = 558
	if D == bo {
		y = bo
		z = dS
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g6 = m.G17
	if dT == g6 {
		goto ah
	}
	g7 = m.G5
	if D == g7 {
		goto ah
	}
	dU = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU + 30210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, dU+29915, b)
	a = m.M
	y = bo
	z = dS
	goto c
bt:
	cC = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[132])))
	ba = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[136])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f5, ba, f6)
	a = m.M
	if ag == 0 {
		goto bu
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		O = ag
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD + 1
	O = ag
ai:
	cG = Fn13350(m, d, O)
	a = m.M
	if cG < 0 {
		h = O
		j = d
		l = L
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto ak
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cG != 0 {
		goto ae
	}
	ga = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[146])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gb)+76))
	if cM == 0 {
		goto bv
	}
	gc = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, bI)
	a = m.M
	cN = gc
bw:
	cO = 0
	if cO <= cN {
		goto bx
	}
	y = cO
	z = 559
	goto c
al:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto ae
z:
	cx = Fn13350(m, d, N)
	a = m.M
	if cx < 0 {
		h = N
		j = d
		l = L
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	if cx == 0 {
		goto bt
	}
	goto al
s:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ao
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	p = 0
	q = 556
	r = 0
	goto d
a2:
	f3 = m.G4
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto s
a3:
	at = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, H, s, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if at == 0 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	I = at
	bY = fK
	goto a5
a6:
	au = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ + 1
by:
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto ap
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	ad = av
	U = au
	b3 = b + 88
	b4 = 1
	goto a7
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
bA:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch + 1
bB:
	fO = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ay = J
	t = a7
	u = fO
	goto bb
bc:
	fS = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	d = fS
	goto bd
be:
	ck = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[132])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[138])))
	fU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a8, fU)
	a = m.M
	if ae == 0 {
		goto bC
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		K = ae
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl + 1
	K = ae
aq:
	L = 557
	co = Fn13350(m, d, K)
	a = m.M
	if co < 0 {
		h = K
		j = d
		l = L
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto ar
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if co != 0 {
		goto al
	}
	cr = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[132])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[139])))
	fZ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fY, a9, fZ)
	a = m.M
	if af == 0 {
		goto bD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		N = af
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	N = af
	goto z
bC:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bE
	}
	fV = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cm, fW)
	a = m.M
	if fX == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cn = Fn13206(m, a8)
	a = m.M
	if cn == 0 {
		goto ad
	}
	K = cn
	goto aq
bD:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	f0 = m.G11
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, ct, f1)
	a = m.M
	if f2 != 0 {
		goto bF
	}
	h = 0
	j = d
	l = L
	goto a
as:
	cu = Fn13206(m, a9)
	a = m.M
	if cu != 0 {
		N = cu
		goto z
	}
	h = 0
	j = d
	l = L
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bu:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto at
	}
	f7 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cE, f8)
	a = m.M
	if f9 != 0 {
		goto bG
	}
	h = 0
	j = d
	l = L
	goto a
at:
	cF = Fn13206(m, ba)
	a = m.M
	if cF != 0 {
		O = cF
		goto ai
	}
	h = 0
	j = d
	l = L
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bv:
	gd = m.Env.PyObject_SetAttr(m, c, cL, bI)
	a = m.M
	cN = gd
	goto bw
bx:
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[132])))
	bb = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[136])))
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bb, gf)
	a = m.M
	if ah == 0 {
		goto bH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	P = ah
bJ:
	gj = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[130])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if cT == 0 {
		goto bK
	}
	gl = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, P)
	a = m.M
	cU = gl
bL:
	cV = 0
	if cV <= cU {
		goto bM
	}
	h = cV
	j = P
	l = 560
	goto a
bH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto au
	}
	gg = m.G11
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cR, gh)
	a = m.M
	if gi != 0 {
		goto bN
	}
	aI = 560
	goto l
au:
	bc = Fn13206(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	if bc != 0 {
		P = bc
		goto bJ
	}
	f = 0
	v = 560
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	gm = m.Env.PyObject_SetAttr(m, c, cS, P)
	a = m.M
	cU = gm
	goto bL
bM:
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cW {
		goto av
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cX
	if cX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	gn = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[140])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cZ == 0 {
		goto bO
	}
	gq = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	g = gq
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto bQ
	}
	f = 0
	v = 561
	goto b
bO:
	gr = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	g = gr
	goto bP
bQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gs = m.G20
	if c0 == gs {
		goto bR
	}
	gt = m.G21
	if c0 != gt {
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c1 <= 1073741823 {
		goto bT
	}
	aD = 0
	B = g
	ai = 0
A:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = 0
	w = aD
	aE = gw
B:
	if ai != 0 {
		goto bU
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gy = m.G20
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gx != gy {
		goto bV
	}
	if c7 <= w {
		goto aw
	}
	gz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(gz+w<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if c8 < 1073741824 {
		bh = bf
		da = c8
		goto ax
	}
	bi = bf
ay:
	n = bi
	aF = w + 1
bW:
	if i == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dC + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	aG = m.Env.PyObject_VectorcallMethod(m, gT, b+88, int32(-2147483646), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dD {
		goto az
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	if aG == 0 {
		goto bY
	}
	bl = 0
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		i = n
		w = aF
		aE = bl
		goto B
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		i = n
		w = aF
		aE = bl
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	i = n
	w = aF
	aE = bl
	goto B
aA:
	if 1073741823 < be {
		aD = aA
		B = aB
		ai = aC
		goto A
	}
	c6 = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		aD = aA
		B = aB
		ai = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = aA
	B = aB
	ai = aC
	goto A
bS:
	az = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	c4 = 561
	bd = 0
	if az == bd {
		h = bd
		j = g
		l = c4
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gu)+112))
	if c5 == 0 {
		h = bd
		j = g
		l = c4
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	be = gv
	aA = -1
	aB = az
	aC = c5
	goto aA
bT:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	c3 = 0
	be = c2
	aA = c3
	aB = g
	aC = c3
	goto aA
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	y = n
	z = 562
	goto c
D:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aB:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	gD = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[127])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dh == df {
		goto bZ
	}
	gF = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	k = gF
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	di = 563
	if k == 0 {
		y = i
		z = di
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dj + 1
b1:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aj = m.Env.PyObject_VectorcallMethod(m, gI, b+88, int32(-2147483647), dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if dl < 1073741824 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
E:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dp
	if aj == dp {
		y = i
		z = di
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dq {
		goto aC
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dr
	if dr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	Fn13174(m, t)
	a = m.M
	Fn13174(m, ay)
	a = m.M
	Fn13174(m, u)
	a = m.M
	gJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[143])))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if du != 0 {
		goto b3
	}
	gL = m.Env.PyObject_Call(m, e, dt, int32(0))
	a = m.M
	Q = gL
F:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto aD
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if Q != 0 {
		goto b4
	}
	p = i
	q = 556
	r = 0
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto D
bU:
	db = m.T0[ai].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if db != 0 {
		n = db
		aF = w
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto D
	}
	gA = m.G22
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = Fn13226(m, dc, gB)
	a = m.M
	if gC != 0 {
		goto b5
	}
	y = i
	z = 561
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(bh))) = da + 1
	bi = bh
	goto ay
bV:
	if c7 <= w {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B+16+w<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		bi = bg
		goto ay
	}
	bh = bg
	da = c9
	goto ax
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
bZ:
	gG = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	k = gG
	goto b0
b2:
	bk = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dn = bk
b7:
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto E
b6:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm
	goto b7
b3:
	gM = m.G1
	gN = m.Env.Py_EnterRecursiveCall(m, gM+19140)
	a = m.M
	if gN != 0 {
		Q = ds
		goto F
	}
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, e, dt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		Q = dv
		goto F
	}
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO != 0 {
		goto b8
	}
	gP = m.G1
	gQ = m.G12
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetString(m, gR, gP+55227)
	a = m.M
b8:
	Q = 0
	goto F
b4:
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		E = i
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		E = i
		goto e
	}
	eV = i
	eW = Q
	goto ab
bn:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto aE
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dJ, gX)
	a = m.M
	if gY != 0 {
		goto b9
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dK
	y = dK
	z = 558
	goto c
aE:
	bn = Fn13206(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	if bn != 0 {
		C = bn
		goto bp
	}
	y = 0
	z = 558
	goto c
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
br:
	g3 = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	V = g3
	goto bs
ah:
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hd = m.G43
	if hc == hd {
		goto ca
	}
	W = 0
	al = C
	dZ = -2147483647
	d0 = b + 92
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	X = Fn13193(m, al, d0, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if W == 0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto aG
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d7
	if X == d7 {
		goto bm
	}
	d8 = 0
	Fn13237(m, X, d8, d8)
	a = m.M
	bq = 558
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		aI = bq
		goto l
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		aI = bq
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aI = bq
	goto l
ca:
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dV {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dV + 1
cc:
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto aH
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	W = bp
	al = aH
	dZ = 2
	d0 = b + 88
	goto cb
bi:
	if A == 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		goto H
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	if eG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	if Y == eH {
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	if Z == eK {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = ay
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	if aP == eO {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if t == 0 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if u == 0 {
		E = f
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		E = f
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eU
	if eU != 0 {
		E = f
		goto e
	}
	eV = f
	eW = u
	goto ab
bf:
	hg = m.G1
	hh = m.Env.Py_EnterRecursiveCall(m, hg+19140)
	a = m.M
	if hh != 0 {
		goto aI
	}
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, e, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er != 0 {
		o = er
		goto U
	}
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi != 0 {
		goto aI
	}
	hj = m.G1
	hk = m.G12
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetString(m, hl, hj+55227)
	a = m.M
aI:
	o = 0
	goto U
bg:
	hq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bt = hq
	goto bh
bk:
	e0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e2 = m.G5
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < e3 {
		ab = e2
		ac = E
		goto O
	}
	e4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e4))) = e3 + 1
	ab = e4
	ac = E
	goto O
}
