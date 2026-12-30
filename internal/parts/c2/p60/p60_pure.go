//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p59"
	"unsafe"
)

func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, iM, b, iN, cH, cI, dV, iO, iP, aL, cJ, dW, cK, dX, aM, iQ int32
	var dY, dZ, iR, iS, iT, d0, d1, cL, d2, cM, bA, bc, z, d3, d4, iU int32
	var cN, iV, bd, d5, d6, iW, iX, iY, d7, W, iZ, i0, cO, cP, d8, d9 int32
	var ea, eb, aN, be, ec, ed, l, ee, ef, eg, eh, ei, i1, i2, ej, ek int32
	var bB, el, i3, em, cQ, en, eo, bf, i4, i5, i6, i7, cR, ep, eq, er int32
	var i8, i9, ja, bC, es, cS, et, eu, ev, cT, bg, bh, ew, ex, u, ey int32
	var ez, jb, cU, ak, bi, eA, jc, jd, bj, eB, eC, eD, eE, eF, d, e int32
	var eG, eH, cV, c, je, eI, jf, eJ, jg, jh, A, ji, jj, jk, jl, eK int32
	var eL, eM, eN, eO, jm, bD, jn, bE, jo, jp, s, eP, jq, jr, eQ, eR int32
	var eS, eT, cW, bF, js, eU, eV, jt, cX, bG, bH, bI, eW, bJ, n, bk int32
	var eX, B, v, C, ju, jv, eY, jw, cY, eZ, cZ, e0, c0, e1, c1, e2 int32
	var e3, jx, jy, jz, bK, e4, e5, e6, k, aO, e7, e8, e9, jA, c2, jB int32
	var bl, fa, fb, jC, jD, jE, fc, D, jF, fd, jG, fe, jH, jI, E, ff int32
	var jJ, jK, jL, jM, fg, fh, fi, fj, fk, jN, jO, al, fl, jP, jQ, c3 int32
	var c4, fm, fn, fo, fp, fq, aP, fr, bm, j, fs, ft, fu, fv, fw, fx int32
	var c5, fy, fz, jR, jS, jT, jU, fA, fB, fC, jV, jW, fD, fE, c6, jX int32
	var fF, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, bL, am, j9, ka int32
	var X, fG, fH, fI, bM, fJ, kb, kc, fK, fL, fM, c7, c8, c9, fN, V int32
	var fO, bN, fP, kd, ke, fQ, fR, fS, kf, kg, w, fT, kh, ki, fU, fV int32
	var fW, bO, kj, fX, fY, bP, kk, da, bQ, bR, bS, fZ, i, bT, bn, db int32
	var F, q, r, G, kl, km, f0, kn, dc, f1, dd, f2, f3, de, df, f4 int32
	var f5, ko, kp, kq, f6, f7, f8, g, aQ, f9, ga, gb, kr, dg, ks, bo int32
	var gc, gd, kt, ku, kv, ge, H, kw, gf, kx, gg, ky, kz, I, gh, kA int32
	var kB, kC, kD, gi, gj, gk, gl, kE, kF, an, gm, kG, kH, dh, di, gn int32
	var gp, gq, gr, bp, aR, gs, gt, o, gu, gv, gw, gx, gy, gz, gA, gB int32
	var kI, kJ, gC, gD, bU, gE, kK, gF, dj, gG, gH, bq, kL, kM, kN, kO int32
	var dk, gI, gJ, gK, kP, kQ, kR, bV, gL, dl, gM, gN, dm, gO, br, bs int32
	var gP, gQ, x, gR, gS, kS, dn, Z, bt, gT, kT, kU, gU, gV, gW, gX int32
	var gY, h, f, gZ, g0, g1, g2, kV, kW, kX, kY, g3, g4, g5, do, kZ int32
	var g6, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, bW, dp, lb, g7 int32
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, bX, ao, ln, lo, Y int32
	var g8, g9, ha, bY, hb, lp, lq, hc, hd, t, dq, lr, he, ls, lt, lu int32
	var lv, lw, lx, ly, lz, lA, lB, lC, bZ, hf, y, dr, lD, lE, hg, lF int32
	var lG, hh, hi, hj, hk, hl, hm, hn, ho, ds, lH, p, b0, hp, hq, lI int32
	var hr, hs, ht, aS, dt, bu, bv, du, hu, lJ, hv, hw, hx, lK, hy, hz int32
	var hA, hB, hC, hD, hE, b1, hF, lL, lM, lN, lO, hG, hH, hI, dv, lP int32
	var hJ, hK, hL, hM, hN, hO, hP, lQ, hQ, hR, lR, lS, lT, dw, dx, bw int32
	var bx, hS, hT, dy, dz, dA, dB, dC, dD, hU, hV, hW, lU, hX, hY, lV int32
	var lW, lX, aT, dE, dF, hZ, dG, dH, dI, dJ, dK, dL, dM, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, dN, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, J, K, L, N int32
	var O, P, Q, R, S, T, U, ie, ig, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, ih, ii int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, ij, ik, aJ, cy, cz, cA, cB, cC, cD, cE, cF, il int32
	var im, dO, dP, dQ, dR, dS, dT, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, a5, a6, a7, aK, a8, a9, ba, bb, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, cG, iJ, iK, iL, by, bz int32
	var lY int64
	_, _, _, _, _, _, _ = iT, i7, ja, kO, kR, lT, lX
	dU = 0
	iM = m.G0
	b = iM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dU
	iN = m.G1
	lY = *(*int64)(unsafe.Add(a, uint32(iN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lY
	if l3 == dU {
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cH <= -1 {
		goto d
	}
	if cH == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 49397
	iQ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iQ
	if -1 < l2 {
		goto bh
	}
	dY = aM + 7219
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	if -1 < l2 {
		goto bj
	}
	dZ = aM + 27635
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dZ
	iR = m.G15
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, aM+124861, b)
	a = m.M
d:
	iL = m.G1
	Fn435(m, iL+49374, 740, iL+2336)
	a = m.M
	by = 0
	bz = b
j:
	m.G0 = bz + 160
	return by
R:
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
bl:
	d4 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	cN = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[2])))
	iV = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, iU, cN, iV)
	a = m.M
	if bd == 0 {
		goto bm
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < d5 {
		W = bd
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = d5 + 1
	W = bd
S:
	iZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	i0 = m.G12
	if iZ == i0 {
		goto bn
	}
	aN = 0
	be = W
	ec = b + 148
	ed = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	l = Fn445(m, be, ec, ed)
	a = m.M
	if aN == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
r:
	eg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
T:
	if l == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i1 = m.G13
	if ei == i1 {
		goto bp
	}
	i2 = m.G14
	if ei != i2 {
		goto bq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ej != 2 {
		bf = ej
		goto U
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < el {
		em = ek
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = el + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	em = i3
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if en <= 1073741823 {
		eu = en
		ev = bB
		cT = cQ
		goto V
	}
	bg = bB
	bh = cQ
W:
	ew = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ew {
		d = bg
		e = bh
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ex
	if ex == 0 {
		eD = l
		eE = bg
		eF = bh
		goto X
	}
	d = bg
	e = bh
k:
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	cV = 0
	c = m.Env.PyList_New(m, cV)
	a = m.M
	if c != 0 {
		goto bs
	}
	dP = cV
	dQ = d
	dR = e
	dS = 744
	dT = 0
Z:
	in = 0
	io = dP
	ip = dQ
	iq = b
	ir = in
	is = dR
	it = dS
	iu = in
	iv = dT
bt:
	iw = m.G1
	Fn435(m, iw+49374, it, iw+2336)
	a = m.M
	a5 = io
	a6 = 0
	a7 = ip
	aK = iq
	a8 = ir
	a9 = is
	ba = iu
	bb = iv
aa:
	if a9 == 0 {
		goto t
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ix {
		goto t
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iy
	if iy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	if bb == 0 {
		goto u
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iz {
		goto u
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iA
	if iA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	if a5 == 0 {
		goto v
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iB {
		goto v
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iC
	if iC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	if ba == 0 {
		goto w
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iD {
		goto w
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iE
	if iE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if a8 == 0 {
		goto x
	}
	iF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iF {
		goto x
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iG
	if iG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	iH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iH {
		goto y
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iI
	if iI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	cG = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if cG == 0 {
		by = a6
		bz = aK
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iJ {
		by = a6
		bz = aK
		goto j
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iK
	if iK != 0 {
		by = a6
		bz = aK
		goto j
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	by = a6
	bz = aK
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	z = bc
	goto R
z:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM + 1
	bc = bA
	goto l
bu:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741824 <= d2 {
		bc = cL
		goto l
	}
	cM = d2
	bA = cL
	goto z
bv:
	if aL == 0 {
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d0 {
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d1
	if d1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
P:
	switch l2 {
	case 0:
		goto bw
	case 1:
		goto bu
	default:
		goto bg
	}
Q:
	iO = m.G1
	iP = Fn540(m, l3, l1+l2<<2, b+144, b+128, l2, cH, iO+49397)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if iP < 0 {
		goto bv
	}
	if aL != 0 {
		z = aL
		goto R
	}
	cJ = m.G5
	dW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if dW < 1073741824 {
		cM = dW
		bA = cJ
		goto z
	}
	bc = cJ
	goto l
bf:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dV = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dV + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	goto Q
bw:
	cK = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if dX < 1073741824 {
		cM = dX
		bA = cK
		goto z
	}
	bc = cK
	goto l
bh:
	dY = aM + 6745
	goto bi
bj:
	dZ = aM + 125320
	goto bk
s:
	dO = 0
	dP = dO
	dQ = z
	dR = dO
	dS = 742
	dT = dO
	goto Z
bm:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto by
	}
	iW = m.G22
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, d6, iX)
	a = m.M
	if iY == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	d7 = Fn452(m, cN)
	a = m.M
	if d7 == 0 {
		goto s
	}
	W = d7
	goto S
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d8 + 1
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d9 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d9 + 1
bA:
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto ab
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	aN = cP
	be = cO
	ec = b + 144
	ed = 2
	goto bo
m:
	if aJ == 0 {
		goto A
	}
	il = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < il {
		goto A
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = im
	if im != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
A:
	io = cE
	ip = cz
	iq = cy
	ir = cC
	is = cA
	it = cB
	iu = cD
	iv = cF
	goto bt
e:
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ij {
		aJ = az
		cy = aA
		cz = aB
		cA = aC
		cB = aD
		cC = aF
		cD = aG
		cE = aH
		cF = aI
		goto m
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ik
	if ik != 0 {
		aJ = az
		cy = aA
		cz = aB
		cA = aC
		cB = aD
		cC = aF
		cD = aG
		cE = aH
		cF = aI
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aJ = az
	cy = aA
	cz = aB
	cA = aC
	cB = aD
	cC = aF
	cD = aG
	cE = aH
	cF = aI
	goto m
b:
	if af == 0 {
		aJ = aa
		cy = ab
		cz = ac
		cA = ad
		cB = ae
		cC = ag
		cD = ah
		cE = ai
		cF = aj
		goto m
	}
	az = aa
	aA = ab
	aB = ac
	aC = ad
	aD = ae
	aE = af
	aF = ag
	aG = ah
	aH = ai
	aI = aj
	goto e
ac:
	ih = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ih {
		aa = cn
		ab = co
		ac = cp
		ad = cq
		ae = cr
		af = cs
		ag = cu
		ah = cv
		ai = cw
		aj = cx
		goto b
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ii
	if ii != 0 {
		aa = cn
		ab = co
		ac = cp
		ad = cq
		ae = cr
		af = cs
		ag = cu
		ah = cv
		ai = cw
		aj = cx
		goto b
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	aa = cn
	ab = co
	ac = cp
	ad = cq
	ae = cr
	af = cs
	ag = cu
	ah = cv
	ai = cw
	aj = cx
	goto b
c:
	if au == 0 {
		aa = ap
		ab = b
		ac = aq
		ad = ar
		ae = as
		af = at
		ag = av
		ah = aw
		ai = ax
		aj = ay
		goto b
	}
	cn = ap
	co = b
	cp = aq
	cq = ar
	cr = as
	cs = at
	ct = au
	cu = av
	cv = aw
	cw = ax
	cx = ay
	goto ac
a:
	ie = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ie {
		ap = J
		aq = K
		ar = L
		as = N
		at = O
		au = P
		av = R
		aw = S
		ax = T
		ay = U
		goto c
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ig
	if ig != 0 {
		ap = J
		aq = K
		ar = L
		as = N
		at = O
		au = P
		av = R
		aw = S
		ax = T
		ay = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ap = J
	aq = K
	ar = L
	as = N
	at = O
	au = P
	av = R
	aw = S
	ax = T
	ay = U
	goto c
f:
	if a0 == 0 {
		ap = aU
		aq = aV
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = a1
		aw = a2
		ax = a3
		ay = a4
		goto c
	}
	J = aU
	K = aV
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	S = a2
	T = a3
	U = a4
	goto a
ad:
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
	aU = h2
	aV = h4
	aW = h5
	aX = h6
	aY = h7
	aZ = h8
	a0 = h9
	a1 = ia
	a2 = ib
	a3 = ic
	a4 = id
	goto f
ae:
	h0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if h0 <= 1073741823 {
		goto bB
	}
	aU = cb
	aV = cf
	aW = cg
	aX = ch
	aY = ci
	aZ = cj
	a0 = ck
	a1 = cd
	a2 = cc
	a3 = cl
	a4 = cm
	goto f
n:
	dN = 0
	cb = dN
	cc = b2
	cd = b3
	ce = b4
	cf = b5
	cg = b6
	ch = b7
	ci = dN
	cj = dN
	ck = b8
	cl = b9
	cm = ca
	goto ae
B:
	dM = 0
	b2 = dM
	b3 = dM
	b4 = dG
	b5 = dH
	b6 = dI
	b7 = dJ
	b8 = dM
	b9 = dK
	ca = dL
	goto n
C:
	hZ = 0
	dG = l
	dH = z
	dI = dE
	dJ = dF
	dK = hZ
	dL = hZ
	goto B
af:
	hV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hV {
		goto ag
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hW
	if hW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	lU = Fn547(m)
	a = m.M
	if lU != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hU
	hX = m.G1
	if ak != 0 {
		goto bD
	}
	hY = 27635
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX + hY
	lV = m.G9
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, hX+53039, b+112)
	a = m.M
bC:
	aT = 0
	ap = 0
	aq = z
	ar = aT
	as = 742
	at = aT
	au = ak
	av = aT
	aw = aT
	ax = aT
	ay = aT
	goto c
X:
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	d = eE
	e = eF
	goto k
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ey {
		goto ah
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
	if ez != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	jb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(jb)+112))
	ak = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ak != 0 {
		goto bG
	}
	hU = 0
	goto af
ai:
	dE = 0
	dF = 742
	goto C
bq:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto bF
	}
	goto ai
V:
	*(*int32)(unsafe.Add(a, uint32(cT))) = eu + 1
	bg = ev
	bh = cT
	goto W
bH:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	es = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < es {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = es + 1
bI:
	cS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	et = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741824 <= et {
		bg = bC
		bh = cS
		goto W
	}
	eu = et
	ev = bC
	cT = cS
	goto V
U:
	if bf < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	i4 = m.G1
	i5 = m.G9
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, i4+124945, b+80)
	a = m.M
	goto ai
bp:
	eo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eo == 2 {
		goto bH
	}
	bf = eo
	goto U
bJ:
	cR = 0
	ep = 742
	if bf < cR {
		dE = cR
		dF = ep
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	eq = m.G1
	if bf == 1 {
		goto bK
	}
	er = 27635
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eq + er
	i8 = m.G9
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, eq+53039, b+96)
	a = m.M
	dE = cR
	dF = ep
	goto C
bK:
	er = 125320
	goto bL
bG:
	bi = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bi == 0 {
		hU = 1
		goto af
	}
	eA = 0
	jc = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	jd = Fn550(m, jc)
	a = m.M
	if !(eA <= jd) {
		bj = 0
		J = eA
		K = z
		L = bj
		N = 742
		O = u
		P = ak
		Q = bi
		R = bj
		S = bj
		T = bj
		U = bj
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eB {
		d = ak
		e = bi
		goto k
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eC
	if eC != 0 {
		d = ak
		e = bi
		goto k
	}
	eD = u
	eE = ak
	eF = bi
	goto X
bs:
	je = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[3])))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eJ == 0 {
		goto bM
	}
	jg = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, d, eI)
	a = m.M
	A = jg
bN:
	if A != 0 {
		goto bO
	}
	dD = 745
aj:
	dP = cV
	dQ = d
	dR = e
	dS = dD
	dT = c
	goto Z
bM:
	jh = m.Env.PyObject_GetAttr(m, d, eI)
	a = m.M
	A = jh
	goto bN
bO:
	ji = m.G18
	if A == ji {
		goto ak
	}
	jj = m.G17
	if A == jj {
		goto ak
	}
	jk = m.G5
	if A != jk {
		goto bP
	}
ak:
	jl = m.G18
	eM = base.B2i32(A == jl)
bQ:
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eN {
		goto al
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	if eO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	jm = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[4])))
	jn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eM == 0 {
		goto bR
	}
	if bE == 0 {
		goto bS
	}
	jo = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	s = jo
bT:
	if s != 0 {
		goto bU
	}
	dD = 746
	goto aj
bP:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eK <= eL {
		eM = eL
		goto bQ
	}
	dG = A
	dH = d
	dI = e
	dJ = 745
	dK = eK
	dL = c
	goto B
D:
	J = dz
	K = d
	L = e
	N = dA
	O = dB
	P = dC
	Q = n
	R = 0
	S = v
	T = k
	U = c
	goto a
am:
	dy = 0
	dz = dy
	dA = 747
	dB = dy
	dC = dy
	goto D
an:
	hT = 0
	dz = hT
	dA = ff
	dB = hS
	dC = hT
	goto D
bR:
	if bE == 0 {
		goto bV
	}
	kf = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	w = kf
bW:
	if w != 0 {
		goto bX
	}
	dD = 754
	goto aj
bS:
	jp = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	s = jp
	goto bT
bU:
	eP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jq = m.G14
	if eP == jq {
		goto bY
	}
	jr = m.G13
	if eP != jr {
		goto bZ
	}
bY:
	eQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if eQ <= 1073741823 {
		goto b0
	}
	bJ = 0
	n = s
	bk = 0
E:
	eX = 0
	B = bJ
	v = eX
	C = eX
g:
	if bk != 0 {
		goto b1
	}
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jv = m.G14
	eY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ju != jv {
		goto b2
	}
	if eY <= B {
		goto o
	}
	jw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(jw+B<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if eZ < 1073741824 {
		c0 = cY
		e1 = eZ
		goto ao
	}
	c1 = cY
ap:
	k = c1
	aO = B + 1
b3:
	if C == 0 {
		goto F
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	e9 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[5])))
	jB = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, jA, c2, jB)
	a = m.M
	if bl == 0 {
		goto b4
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fa {
		D = bl
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fa + 1
	D = bl
aq:
	jF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[6])))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fe == 0 {
		goto b5
	}
	jH = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, d, fd)
	a = m.M
	E = jH
b6:
	ff = 747
	if E == 0 {
		hS = D
		goto an
	}
	jJ = m.G18
	if E == jJ {
		goto ar
	}
	jK = m.G17
	if E == jK {
		goto ar
	}
	jL = m.G5
	if E != jL {
		goto b7
	}
ar:
	jM = m.G18
	fi = base.B2i32(E == jM)
b8:
	fj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fj {
		goto as
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	jN = m.G18
	jO = m.G17
	if fi != 0 {
		goto b9
	}
	al = jN
ca:
	fl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fl {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fl + 1
cb:
	jP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jQ = m.G12
	if jP == jQ {
		goto cc
	}
	fq = -2147483646
	aP = 0
	fr = b + 148
	bm = D
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	j = Fn445(m, bm, fr, fq)
	a = m.M
	if aP == 0 {
		goto G
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fs {
		goto G
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ft
	if ft != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	fu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fu {
		goto at
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fv
	if fv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	fw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fw {
		goto au
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fx
	if fx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
au:
	c5 = 0
	if j == c5 {
		hS = c5
		goto an
	}
	if v == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	jR = m.G18
	if j == jR {
		goto av
	}
	jS = m.G17
	if j == jS {
		goto av
	}
	jT = m.G5
	if j != jT {
		goto ce
	}
av:
	jU = m.G18
	fC = base.B2i32(j == jU)
cf:
	if fC == 0 {
		goto cg
	}
	jV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jW = m.G27
	if jV != jW {
		goto ch
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fD {
		V = j
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fD + 1
	V = j
aw:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fO <= bN {
		goto ax
	}
	if bN <= fO>>1 {
		goto ax
	}
	fP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fP {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fP + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	kd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kd+bN<<2))) = V
cj:
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		B = aO
		v = j
		C = k
		goto g
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		B = aO
		v = j
		C = k
		goto g
	}
	fS = V
ck:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	B = aO
	v = j
	C = k
	goto g
ay:
	if 1073741823 < cX {
		bJ = bG
		n = bH
		bk = bI
		goto E
	}
	eW = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eW
	if eW != 0 {
		bJ = bG
		n = bH
		bk = bI
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bJ = bG
	n = bH
	bk = bI
	goto E
bZ:
	eT = 746
	cW = 0
	bF = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bF == cW {
		dG = s
		dH = d
		dI = e
		dJ = eT
		dK = cW
		dL = c
		goto B
	}
	js = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(js)+112))
	if eU != 0 {
		goto cl
	}
	eV = 0
	b2 = eV
	b3 = eV
	b4 = s
	b5 = d
	b6 = e
	b7 = eT
	b8 = bF
	b9 = cW
	ca = c
	goto n
b0:
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eR
	eS = 0
	cX = eR
	bG = eS
	bH = s
	bI = eS
	goto ay
cl:
	jt = *(*int32)(unsafe.Add(a, uint32(s)))
	cX = jt
	bG = -1
	bH = bF
	bI = eU
	goto ay
o:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e4 {
		goto az
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e5
	if e5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e6 + 1
cm:
	a5 = C
	a6 = c
	a7 = d
	aK = b
	a8 = 0
	a9 = e
	ba = v
	bb = c
	goto aa
b1:
	e2 = m.T0[bk].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if e2 != 0 {
		k = e2
		aO = B
		goto b3
	}
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto o
	}
	jx = m.G25
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = Fn473(m, e3, jy)
	a = m.M
	if jz != 0 {
		goto cn
	}
	bK = 0
	J = bK
	K = d
	L = e
	N = 746
	O = bK
	P = bK
	Q = n
	R = bK
	S = v
	T = C
	U = c
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(c0))) = e1 + 1
	c1 = c0
	goto ap
b2:
	if eY <= B {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n+16+B<<2)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e0 {
		c1 = cZ
		goto ap
	}
	c0 = cZ
	e1 = e0
	goto ao
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
b4:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto co
	}
	jC = m.G22
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, fb, jD)
	a = m.M
	if jE == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fc = Fn452(m, c2)
	a = m.M
	if fc == 0 {
		goto am
	}
	D = fc
	goto aq
b5:
	jI = m.Env.PyObject_GetAttr(m, d, fd)
	a = m.M
	E = jI
	goto b6
b7:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fh < fg {
		dz = E
		dA = ff
		dB = D
		dC = fg
		goto D
	}
	fi = fh
	goto b8
b9:
	al = jO
	goto ca
cc:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fm + 1
cp:
	fn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fn {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fn + 1
cq:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	fq = 3
	aP = c4
	fr = b + 144
	bm = c3
	goto cd
I:
	fN = 0
	J = c7
	K = d
	L = e
	N = c8
	O = c9
	P = fN
	Q = n
	R = fN
	S = j
	T = k
	U = c
	goto a
ce:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fA <= fB {
		fC = fB
		goto cf
	}
	c7 = fA
	c8 = 748
	c9 = 0
	goto I
aB:
	c7 = 0
	c8 = fM
	c9 = c5
	goto I
cg:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jX = m.G27
	if c6 != jX {
		goto cr
	}
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fF {
		am = k
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fF + 1
	am = k
aC:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[7])))
	X = m.Env.PyUnicode_Concat(m, ka, am)
	a = m.M
	if X != 0 {
		goto cs
	}
	b2 = j
	b3 = 0
	b4 = am
	b5 = d
	b6 = e
	b7 = 751
	b8 = n
	b9 = k
	ca = c
	goto n
ch:
	fE = m.Env.PyObject_Str(m, j)
	a = m.M
	if fE != 0 {
		V = fE
		goto aw
	}
	fM = 749
	goto aB
cr:
	jY = m.G26
	if c6 != jY {
		goto ct
	}
	jZ = m.G26
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+44))
	j1 = m.T0[j0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bL = j1
aD:
	if bL != 0 {
		am = bL
		goto aC
	}
	fM = 751
	goto aB
ct:
	j2 = m.G10
	if c6 == j2 {
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)+44))
		j5 = m.T0[j4].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bL = j5
		goto aD
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[8])))
	j8 = m.Env.PyObject_Format(m, k, j7)
	a = m.M
	bL = j8
	goto aD
cs:
	fG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fG {
		goto aE
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fH
	if fH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fI <= bM {
		goto aF
	}
	if bM <= fI>>1 {
		goto aF
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fJ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = fJ + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM + 1
	kb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+bM<<2))) = X
cv:
	fK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fK {
		B = aO
		v = j
		C = k
		goto g
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fL
	if fL != 0 {
		B = aO
		v = j
		C = k
		goto g
	}
	fS = X
	goto ck
aF:
	kc = m.Env.PyList_Append(m, c, X)
	a = m.M
	if kc != -1 {
		goto cv
	}
	c7 = 0
	c8 = 751
	c9 = X
	goto I
ax:
	ke = m.Env.PyList_Append(m, c, V)
	a = m.M
	if ke != -1 {
		goto cj
	}
	b2 = j
	b3 = 0
	b4 = V
	b5 = d
	b6 = e
	b7 = 749
	b8 = n
	b9 = k
	ca = c
	goto n
bV:
	kg = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	w = kg
	goto bW
bX:
	fT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kh = m.G14
	if fT == kh {
		goto cw
	}
	ki = m.G13
	if fT != ki {
		goto cx
	}
cw:
	fU = *(*int32)(unsafe.Add(a, uint32(w)))
	if fU <= 1073741823 {
		goto cy
	}
	i = w
	bT = 0
	bn = 0
J:
	db = 0
	F = db
	q = db
	r = db
	G = bT
h:
	if bn != 0 {
		goto cz
	}
	kl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	km = m.G14
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kl != km {
		goto cA
	}
	if f0 <= G {
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(kn+G<<2)))
	f1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if f1 < 1073741824 {
		f3 = f1
		de = dc
		goto aG
	}
	df = dc
aH:
	g = df
	aQ = G + 1
cB:
	if F == 0 {
		goto K
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f9 {
		goto K
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ga
	if ga != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	gb = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[1])))
	dg = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[9])))
	ks = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, kr, dg, ks)
	a = m.M
	if bo == 0 {
		goto cC
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gc {
		H = bo
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gc + 1
	H = bo
aI:
	kw = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[6])))
	kx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if gg == 0 {
		goto cD
	}
	ky = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, d, gf)
	a = m.M
	I = ky
cE:
	gh = 755
	if I == 0 {
		bw = H
		bx = gh
		goto i
	}
	kA = m.G18
	if I == kA {
		goto aJ
	}
	kB = m.G17
	if I == kB {
		goto aJ
	}
	kC = m.G5
	if I != kC {
		goto cF
	}
aJ:
	kD = m.G18
	gj = base.B2i32(I == kD)
cG:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto aK
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aK:
	kE = m.G18
	kF = m.G17
	if gj != 0 {
		goto cH
	}
	an = kE
cI:
	gm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gm {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gm + 1
cJ:
	kG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kH = m.G12
	if kG == kH {
		goto cK
	}
	bp = H
	aR = 0
	gs = -2147483646
	gt = b + 136
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	o = Fn445(m, bp, gt, gs)
	a = m.M
	if aR == 0 {
		goto L
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gu {
		goto L
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gv
	if gv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gw {
		goto aL
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gx
	if gx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto aM
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aM:
	gA = 0
	if o == gA {
		bw = gA
		bx = gh
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kI = m.G13
	if gB == kI {
		goto cM
	}
	kJ = m.G14
	if gB != kJ {
		goto cN
	}
	gC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gC != 2 {
		bq = gC
		goto aN
	}
	gD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gE {
		gF = gD
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gE + 1
	kK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gF = kK
cO:
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if gG <= 1073741823 {
		gN = gG
		dm = dj
		gO = bU
		goto aO
	}
	br = dj
	bs = bU
aP:
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		h = br
		f = bs
		goto q
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gQ
	if gQ == 0 {
		gW = o
		gX = br
		gY = bs
		goto aQ
	}
	h = br
	f = bs
q:
	if q == 0 {
		goto M
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gZ {
		goto M
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g0
	if g0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g1 {
		goto N
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g2
	if g2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	kV = m.G18
	if f == kV {
		goto aR
	}
	kW = m.G17
	if f == kW {
		goto aR
	}
	kX = m.G5
	if f != kX {
		goto cP
	}
aR:
	kY = m.G18
	g5 = base.B2i32(f == kY)
cQ:
	if g5 == 0 {
		goto cR
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kZ = m.G27
	if do != kZ {
		goto cS
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g6 {
		t = f
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g6 + 1
	t = f
aS:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lr = m.G27
	if dq != lr {
		goto cT
	}
	he = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < he {
		y = h
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = he + 1
	y = h
aT:
	dr = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	hg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	lF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hh = lF + lG + 17
	hi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hj = 25
	hk = 31
	hl = 2
	hm = 7
	hn = hi<<(uint(hj)%32)>>(uint(hk)%32) + int32(uint32(hi)>>(uint(hl)%32))&hm | (hg<<(uint(hj)%32)>>(uint(hk)%32) + int32(uint32(hg)>>(uint(hl)%32))&hm)
	ho = 4
	if hn < ho {
		goto cU
	}
	ds = ho
cV:
	lH = *(*int32)(unsafe.Add(a, uint32(dr+162672+ds<<2)))
	p = m.Env.PyUnicode_New(m, hh, lH)
	a = m.M
	if p != 0 {
		goto cW
	}
	J = 0
	K = d
	L = e
	N = 757
	O = i
	P = y
	Q = t
	R = h
	S = f
	T = g
	U = c
	goto a
aU:
	if 1073741823 < da {
		i = bQ
		bT = bR
		bn = bS
		goto J
	}
	fZ = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fZ
	if fZ != 0 {
		i = bQ
		bT = bR
		bn = bS
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = bQ
	bT = bR
	bn = bS
	goto J
cx:
	bO = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bO != 0 {
		goto cX
	}
	fY = 0
cY:
	bP = 0
	J = 0
	K = d
	L = e
	N = 754
	O = fY
	P = bP
	Q = w
	R = bP
	S = bP
	T = bP
	U = c
	goto a
cy:
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fV
	fW = 0
	da = fV
	bQ = w
	bR = fW
	bS = fW
	goto aU
cZ:
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	da = kk
	bQ = bO
	bR = -1
	bS = fX
	goto aU
cX:
	kj = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kj)+112))
	if fX != 0 {
		goto cZ
	}
	fY = bO
	goto cY
i:
	az = bw
	aA = b
	aB = d
	aC = e
	aD = bx
	aE = i
	aF = r
	aG = q
	aH = g
	aI = c
	goto e
aV:
	bw = 0
	bx = 755
	goto i
O:
	J = dw
	K = d
	L = e
	N = dx
	O = i
	P = 0
	Q = o
	R = r
	S = q
	T = g
	U = c
	goto a
c0:
	hN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hN {
		goto aW
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hO
	if hO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	hP = 755
	lQ = Fn547(m)
	a = m.M
	if lQ == 0 {
		goto c1
	}
	bw = Z
	bx = hP
	goto i
p:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f6 {
		goto aX
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aX:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f8 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f8 + 1
c2:
	a5 = F
	a6 = c
	a7 = d
	aK = b
	a8 = r
	a9 = e
	ba = q
	bb = c
	goto aa
cz:
	f4 = m.T0[bn].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if f4 != 0 {
		g = f4
		aQ = G
		goto cB
	}
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto p
	}
	ko = m.G25
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = Fn473(m, f5, kp)
	a = m.M
	if kq != 0 {
		goto c3
	}
	az = 0
	aA = b
	aB = d
	aC = e
	aD = 754
	aE = i
	aF = r
	aG = q
	aH = F
	aI = c
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(de))) = f3 + 1
	df = de
	goto aH
cA:
	if f0 <= G {
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i+16+G<<2)))
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < f2 {
		df = dd
		goto aH
	}
	f3 = f2
	de = dd
	goto aG
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cC:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto c4
	}
	kt = m.G22
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, gd, ku)
	a = m.M
	if kv == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	ge = Fn452(m, dg)
	a = m.M
	if ge == 0 {
		goto aV
	}
	H = ge
	goto aI
cD:
	kz = m.Env.PyObject_GetAttr(m, d, gf)
	a = m.M
	I = kz
	goto cE
cF:
	gi = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= gi {
		gj = gi
		goto cG
	}
	ap = H
	aq = d
	ar = e
	as = 755
	at = i
	au = I
	av = r
	aw = q
	ax = g
	ay = c
	goto c
cH:
	an = kF
	goto cI
cK:
	dh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	di = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gn {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gn + 1
c5:
	gp = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gp + 1
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gq {
		goto aY
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	bp = dh
	aR = di
	gs = 3
	gt = b + 132
	goto cL
aZ:
	goto c0
aQ:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	h = gX
	f = gY
	goto q
c7:
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		goto a0
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a0:
	kS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(kS)+112))
	Z = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Z != 0 {
		goto c8
	}
	hM = 0
	goto aZ
a1:
	dw = 0
	dx = 755
	goto O
cN:
	x = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if x != 0 {
		goto c7
	}
	goto a1
aO:
	*(*int32)(unsafe.Add(a, uint32(dm))) = gN + 1
	br = dm
	bs = gO
	goto aP
c9:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gL {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL + 1
da:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= gM {
		br = dl
		bs = bV
		goto aP
	}
	gN = gM
	dm = dl
	gO = bV
	goto aO
aN:
	if bq < 3 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	kL = m.G1
	kM = m.G9
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, kL+124945, b+32)
	a = m.M
	goto a1
cM:
	gH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gH == 2 {
		goto c9
	}
	bq = gH
	goto aN
db:
	dk = 0
	gI = 755
	if bq < dk {
		dw = dk
		dx = gI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	gJ = m.G1
	if bq == 1 {
		goto dc
	}
	gK = 27635
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gJ + gK
	kP = m.G9
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, gJ+53039, b+48)
	a = m.M
	dw = dk
	dx = gI
	goto O
dc:
	gK = 125320
	goto dd
c8:
	bt = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bt == 0 {
		hM = 1
		goto aZ
	}
	gT = 0
	kT = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	kU = Fn550(m, kT)
	a = m.M
	if !(gT <= kU) {
		cb = Z
		cc = q
		cd = r
		ce = x
		cf = d
		cg = e
		ch = 755
		ci = i
		cj = bt
		ck = gT
		cl = g
		cm = c
		goto ae
	}
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gU {
		h = bt
		f = Z
		goto q
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gV
	if gV != 0 {
		h = bt
		f = Z
		goto q
	}
	gW = x
	gX = bt
	gY = Z
	goto aQ
cP:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto cQ
	}
	az = g3
	aA = b
	aB = d
	aC = e
	aD = 756
	aE = i
	aF = h
	aG = f
	aH = g
	aI = c
	goto e
a2:
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
	F = g
	q = f
	r = h
	G = aQ
	goto h
cR:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lb = m.G27
	if dp != lb {
		goto de
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g7 {
		ao = g
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = g7 + 1
	ao = g
a3:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[12])))
	Y = m.Env.PyUnicode_Concat(m, lo, ao)
	a = m.M
	if Y != 0 {
		goto df
	}
	aa = ao
	ab = b
	ac = d
	ad = e
	ae = 759
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
cS:
	k0 = m.G26
	if do != k0 {
		goto dg
	}
	k1 = m.G26
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+44))
	k3 = m.T0[k2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bW = k3
a4:
	if bW != 0 {
		t = bW
		goto aS
	}
	az = 0
	aA = b
	aB = d
	aC = e
	aD = 757
	aE = i
	aF = h
	aG = f
	aH = g
	aI = c
	goto e
dg:
	k4 = m.G10
	if do == k4 {
		k5 = m.G10
		k6 = *(*int32)(unsafe.Add(a, uint32(k5)+44))
		k7 = m.T0[k6].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bW = k7
		goto a4
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[8])))
	la = m.Env.PyObject_Format(m, f, k9)
	a = m.M
	bW = la
	goto a4
de:
	lc = m.G26
	if dp != lc {
		goto dh
	}
	ld = m.G26
	le = *(*int32)(unsafe.Add(a, uint32(ld)+44))
	lf = m.T0[le].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	bX = lf
a5:
	if bX != 0 {
		ao = bX
		goto a3
	}
	aa = 0
	ab = b
	ac = d
	ad = e
	ae = 759
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
dh:
	lg = m.G10
	if dp == lg {
		lh = m.G10
		li = *(*int32)(unsafe.Add(a, uint32(lh)+44))
		lj = m.T0[li].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		bX = lj
		goto a5
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[8])))
	lm = m.Env.PyObject_Format(m, g, ll)
	a = m.M
	bX = lm
	goto a5
df:
	g8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g8 {
		goto a6
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g9
	if g9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a6:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ha <= bY {
		goto a7
	}
	if bY <= ha>>1 {
		goto a7
	}
	hb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hb {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hb + 1
di:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bY + 1
	lp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lp+bY<<2))) = Y
dj:
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hc {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hd
	if hd != 0 {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hL = Y
	goto a2
a7:
	lq = m.Env.PyList_Append(m, c, Y)
	a = m.M
	if lq != -1 {
		goto dj
	}
	cn = 0
	co = b
	cp = d
	cq = e
	cr = 759
	cs = i
	ct = Y
	cu = h
	cv = f
	cw = g
	cx = c
	goto ac
cT:
	ls = m.G26
	if dq != ls {
		goto dk
	}
	lt = m.G26
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+44))
	lv = m.T0[lu].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bZ = lv
a8:
	if bZ != 0 {
		y = bZ
		goto aT
	}
	hf = 0
	J = hf
	K = d
	L = e
	N = 757
	O = i
	P = hf
	Q = t
	R = h
	S = f
	T = g
	U = c
	goto a
dk:
	lw = m.G10
	if dq == lw {
		lx = m.G10
		ly = *(*int32)(unsafe.Add(a, uint32(lx)+44))
		lz = m.T0[ly].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bZ = lz
		goto a8
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[8])))
	lC = m.Env.PyObject_Format(m, h, lB)
	a = m.M
	bZ = lC
	goto a8
cW:
	b0 = ds >> 1
	hp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if hp&32 == 0 {
		goto dl
	}
	if hp&64 != 0 {
		goto dm
	}
	hq = 28
dn:
	hr = p + hq
do:
	hs = int32(base.Ui32(int32(2147483647)) >> (uint(b0) % 32))
	if hs < hh {
		goto a9
	}
	ht = 0
	aS = ht
	dt = ht
dp:
	bu = *(*int32)(unsafe.Add(a, uint32(b+144+dt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if bv == 0 {
		hy = aS
		goto dq
	}
	if hs-bv < aS {
		goto a9
	}
	du = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if du&32 == 0 {
		goto dr
	}
	if du&64 != 0 {
		goto ds
	}
	hu = 28
dt:
	hv = bu + hu
du:
	if int32(uint32(du)>>2)&7 != int32(1)<<(uint(b0)%32) {
		goto dv
	}
	hw = bv << (uint(b0) % 32)
	if hw == 0 {
		goto ba
	}
	base.MemoryCopy(m, int32(int64(hr)+int64(aS<<(uint(b0)%32))), hv, hw)
ba:
	hy = bv + aS
dq:
	hz = dt + 4
	if hz != 16 {
		aS = hy
		dt = hz
		goto dp
	}
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hA {
		goto bb
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hB
	if hB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	hC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hE <= b1 {
		goto bd
	}
	if b1 <= hE>>1 {
		goto bd
	}
	hF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hF {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hF + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1 + 1
	lL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lL+b1<<2))) = p
dx:
	hJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hJ {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hK
	if hK != 0 {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hL = p
	goto a2
cU:
	ds = hn
	goto cV
dl:
	lI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hr = lI
	goto do
dm:
	hq = 20
	goto dn
bd:
	lP = m.Env.PyList_Append(m, c, p)
	a = m.M
	if lP != -1 {
		goto dx
	}
	aa = p
	ab = b
	ac = d
	ad = e
	ae = 757
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
be:
	hG = *(*int32)(unsafe.Add(a, uint32(p)))
	if hG <= 1073741823 {
		goto dy
	}
	aU = 0
	aV = d
	aW = e
	aX = 757
	aY = i
	aZ = y
	a0 = t
	a1 = h
	a2 = f
	a3 = g
	a4 = c
	goto f
a9:
	lM = m.G1
	lN = m.G34
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+55380)
	a = m.M
	goto be
dr:
	lJ = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	hv = lJ
	goto du
ds:
	hu = 20
	goto dt
dv:
	hx = 0
	lK = m.Env.PyUnicode_CopyCharacters(m, p, aS, bu, hx, bv)
	a = m.M
	if lK < hx {
		goto be
	}
	goto ba
dy:
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hH
	hI = 757
	dv = 0
	if hH == dv {
		h2 = dv
		h3 = p
		h4 = d
		h5 = e
		h6 = hI
		h7 = i
		h8 = y
		h9 = t
		ia = h
		ib = f
		ic = g
		id = c
		goto ad
	}
	aU = dv
	aV = d
	aW = e
	aX = hI
	aY = i
	aZ = y
	a0 = t
	a1 = h
	a2 = f
	a3 = g
	a4 = c
	goto f
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hM
	hQ = m.G1
	if Z != 0 {
		goto dz
	}
	hR = 27635
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hQ + hR
	lR = m.G9
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_Format(m, lS, hQ+53039, b+64)
	a = m.M
	bw = Z
	bx = hP
	goto i
dz:
	hR = 125320
	goto dA
bD:
	hY = 125320
	goto bE
bB:
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h1
	if h1 != 0 {
		aU = cb
		aV = cf
		aW = cg
		aX = ch
		aY = ci
		aZ = cj
		a0 = ck
		a1 = cd
		a2 = cc
		a3 = cl
		a4 = cm
		goto f
	}
	h2 = cb
	h3 = ce
	h4 = cf
	h5 = cg
	h6 = ch
	h7 = ci
	h8 = cj
	h9 = ck
	ia = cd
	ib = cc
	ic = cl
	id = cm
	goto ad
}
func Fn1825(m *base.Module, l0 int32) int32 {
	a := m.M
	var fQ, b, fR, bT, fS, fT, fU, bU, bV, aQ, bc, bW, bX, bY, bZ, b0 int32
	var b1, bd, fV, fW, fX, fY, be, b2, bf, b3, fZ, b4, bg, f0, b5, f1 int32
	var b6, b7, b8, b9, ca, cb, cc, bh, s, cd, as, ce, cf, bi, f2, f3 int32
	var Z, aR, R, f4, f5, cg, ch, f6, ci, cj, bj, at, f7, f8, bk, aS int32
	var bl, bm, aT, aU, bn, aV, bo, bp, f9, ga, ck, cl, aW, gb, aX, cm int32
	var cn, gc, co, cp, gd, au, cq, ge, cr, gf, cs, gg, ct, gh, cu, cv int32
	var cw, bq, gi, gj, gk, cx, gl, cy, av, cz, cA, cB, cC, gm, gn, cD int32
	var gp, gq, gr, gs, br, gt, gu, gv, gw, bs, gx, gy, cE, gz, gA, z int32
	var bt, gB, gC, gD, gE, cF, gF, aa, gG, S, cG, gH, cH, ab, cI, gI int32
	var gJ, gK, cJ, cK, cL, cM, cN, gL, gM, T, cO, gN, cP, ac, cQ, gO int32
	var gP, gQ, cR, cS, cT, cU, cV, gR, gS, U, cW, gT, cX, ad, cY, gU int32
	var gV, gW, cZ, c0, c1, c2, c3, gX, gY, V, c4, gZ, c5, ae, c6, g0 int32
	var g1, g2, c7, c8, c9, da, bu, g3, g4, g5, y, db, dc, aY, dd, af int32
	var de, g6, g7, g8, df, dg, ag, dh, g9, ha, hb, di, dj, dk, dl, hc int32
	var hd, ah, he, hf, aw, ai, dm, dn, do, dp, dq, dr, hg, hh, hi, ds int32
	var dt, h, du, aj, dv, hj, hk, hl, dw, dx, hm, hn, ho, dy, dz, hp int32
	var hq, hr, bv, dA, hs, ht, hu, ax, hv, hw, hx, hy, q, hz, aZ, hA int32
	var hB, dB, dC, hC, hD, G, hE, dD, hF, dE, hG, hH, bw, dF, dG, hI int32
	var hJ, ay, dH, dI, hK, hL, hM, dJ, dK, i, dL, az, dM, hN, hO, hP int32
	var dN, dO, hQ, hR, hS, dP, dQ, hT, hU, hV, bx, dR, hW, hX, hY, aA int32
	var hZ, h0, h1, h2, r, h3, a0, h4, h5, dS, dT, h6, h7, H, h8, dU int32
	var h9, dV, ia, ib, by, dW, dX, ic, id, aB, dY, dZ, ie, ig, ih, d0 int32
	var d1, A, bz, d2, d3, ii, ij, ik, aC, il, im, in, io, I, ip, aD int32
	var d4, d5, iq, ir, is, d6, d7, d8, it, iu, aE, ak, d9, ea, eb, ec int32
	var iv, iw, ix, ed, ee, ef, al, eg, iy, iz, iA, eh, ei, iB, iC, J int32
	var iD, ej, iE, ek, iF, iG, W, el, em, iH, iI, aF, en, iJ, iK, am int32
	var eo, ep, eq, er, es, et, iL, iM, iN, eu, ev, iO, iP, K, iQ, ew int32
	var iR, ex, iS, iT, B, ey, ez, iU, iV, bA, bB, eA, eB, eC, eD, aG int32
	var bC, eE, eF, iW, iX, t, eG, eH, eI, iY, iZ, eJ, eK, eL, eM, a1 int32
	var i0, eN, i1, bD, a2, a3, a4, eO, aH, a5, j, C, i2, i3, eP, i4 int32
	var bE, eQ, bF, eR, eS, bG, bH, eT, eU, i5, i6, i7, eV, eW, D, eX int32
	var eY, i8, i9, ja, aI, jb, jc, jd, je, L, jf, aJ, eZ, e0, jg, jh int32
	var ji, e1, e2, x, e3, bI, e4, jj, jk, jl, e5, jm, jn, jo, aK, jp int32
	var jq, jr, js, N, jt, aL, e6, ju, jv, jw, e7, e8, an, e9, jx, jy int32
	var jz, fa, fb, ao, a6, fc, jA, jB, jC, fd, fe, jD, jE, O, jF, ff int32
	var jG, fg, jH, jI, E, fh, fi, fj, jJ, jK, bJ, bK, fk, fl, fm, fn int32
	var aM, bL, fo, fp, ap, fq, fr, fs, jL, jM, jN, ft, fu, aq, ar, u int32
	var v, w, fv, l, k, n, o, p, fw, fx, a7, a8, a9, ba, fy, fz int32
	var aN, aO, aP, e, f, g, fA, fB, X, Y, P, Q, fC, fD, fE, bM int32
	var bN, fF, fG, jO, jP, jQ, bO, bP, fH, fI, fJ, fK, c, d, jR, fL int32
	var jS, jT, bQ, fM, bb, jU, fN, fO, jV, jW, jX, jY, F, jZ, j0, fP int32
	var bR, bS int32
	_, _, _, _, _, _ = fZ, hz, h3, ip, jf, jt
	fQ = m.G0
	b = fQ - 256
	m.G0 = b
	fR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[13])))
	if bT == 0 {
		goto ar
	}
	if bT != l0 {
		goto as
	}
	bR = 0
	bS = b
u:
	m.G0 = bS + 256
	return bR
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU + 1
at:
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13]))) = l0
	aQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[14]))) = aQ
	bc = 0
	if aQ != 0 {
		goto au
	}
	c = bc
	d = 1
a:
	jR = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[13])))
	if fL == 0 {
		goto av
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[14])))
	if c^1|base.B2i32(jT == 0) != 0 {
		bb = fL
		goto aw
	}
	bQ = m.G1
	Fn1839(m, bQ+60226, d, bQ+4321)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[13])))
	if fM == 0 {
		F = b
		goto f
	}
	bb = fM
aw:
	jU = m.G1
	*(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[13]))) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fN {
		F = b
		goto f
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fO
	if fO != 0 {
		F = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	F = b
f:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[13])))
	if j0 != 0 {
		goto ax
	}
	fP = -1
ay:
	bR = fP
	bS = F
	goto u
as:
	fS = m.G1
	fT = m.G6
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m.Env.PyErr_SetString(m, fU, fS+123311)
	a = m.M
	bR = -1
	bS = b
	goto u
au:
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bW {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW + 1
az:
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[15]))) = bY
	if bY == 0 {
		c = bc
		d = 1
		goto a
	}
	bZ = m.G1
	b0 = m.Env.PyImport_AddModuleRef(m, bZ+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[16]))) = b0
	if b0 == 0 {
		c = bc
		d = 1
		goto a
	}
	b1 = 0
	bd = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[13])))
	fW = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15])))
	fX = m.Env.PyObject_SetAttrString(m, fV, bd+95811, fW)
	a = m.M
	if !(b1 <= fX) {
		c = b1
		d = 1
		goto a
	}
	fY = m.G7
	be = *(*int32)(unsafe.Add(a, uint32(fY)))
	if be&-65536 == 51314688 {
		goto aA
	}
	b2 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(be) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(be)>>(uint(b2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf + 60231
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf + 54375
	b3 = b + 48
	fZ = m.Env.PyOS_snprintf(m, b3, int32(200), bf+72655, b+b2)
	a = m.M
	b4 = 1
	bg = 0
	f0 = m.Env.PyErr_WarnEx(m, bg, b3, b4)
	a = m.M
	if f0 < bg {
		c = bg
		d = b4
		goto a
	}
aA:
	b5 = 0
	f1 = m.G1
	b6 = m.Env.PyTuple_New(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[17]))) = b6
	if b6 == 0 {
		c = b5
		d = 1
		goto a
	}
	b7 = 0
	b8 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, b8+125320, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[18]))) = b9
	if b9 == 0 {
		c = b7
		d = 1
		goto a
	}
	ca = 0
	cb = m.G1
	cc = m.Env.PyUnicode_FromStringAndSize(m, cb+125320, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[19]))) = cc
	if cc == 0 {
		c = ca
		d = 1
		goto a
	}
	bh = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bh, int32(1565))
	a = m.M
	if s == bh {
		c = bh
		d = 1
		goto a
	}
	cd = b + 52
	as = s + 16
	ce = 0
	cf = ce
	bi = ce
aB:
	f2 = m.G1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2+223056+bi))))
	Z = cf
	aR = f3 | 65280
	R = bi + 1
aC:
	if aR&1 == 0 {
		goto aD
	}
	f4 = m.G1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4+223056+R))))
	*(*uint8)(unsafe.Add(a, uint32(as+Z))) = uint8(f5)
	cg = 1
	aT = Z + cg
	aU = R + cg
aE:
	if 1565 <= uint32(aT) {
		goto aF
	}
	if aR&512 == 0 {
		cf = aT
		bi = aU
		goto aB
	}
	Z = aT
	aR = int32(uint32(aR) >> 1)
	R = aU
	goto aC
aF:
	if aU != 1078 {
		goto aG
	}
	bn = 0
	aV = bn
	bo = bn
	bp = bn
aH:
	f9 = m.G1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9+222704+aV))))
	ck = ga & 127
	cl = 0
	aW = m.Env.PyUnicode_DecodeUTF8(m, as+bo, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	if aW == cl {
		aX = aW
		goto v
	}
	if uint32(bp) < 18 {
		aX = aW
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = gb
v:
	if aX != 0 {
		goto aI
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	c = 0
	d = 1
	goto a
aD:
	ch = R + 2
	f6 = m.G1
	ci = f6 + 223056 + R
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bj = cj & 255
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aJ
	}
	bk = ch
	aS = at
	bl = bj
w:
	bm = aS + 3
	if bm == 0 {
		goto aK
	}
	base.MemoryCopy(m, as+Z, as+(Z-(bl+aS))+-3, bm)
aK:
	aT = bm + Z
	aU = bk
	goto aE
aJ:
	if !(base.I32_extend8_s(at) < 0) {
		bk = ch
		aS = at & 31
		bl = at<<2&384 + bj
		goto w
	}
	f7 = m.G1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+223056+R+2))))
	bk = R + 3
	aS = f8
	bl = at<<7&16256 + bj
	goto w
x:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = fJ
	d = fK
	goto a
aG:
	jO = m.G1
	jP = m.G6
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	m.Env.PyErr_SetString(m, jQ, jO+71636)
	a = m.M
	bO = 0
	bP = 1
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		c = bO
		d = bP
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		c = bO
		d = bP
		goto a
	}
	fJ = bO
	fK = bP
	goto x
aL:
	gd = m.G1
	au = as + co
	cq = m.Env.PyBytes_FromStringAndSize(m, au, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[20]))) = cq
	if cq == 0 {
		goto h
	}
	ge = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, au+41, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[21]))) = cr
	if cr == 0 {
		goto h
	}
	gf = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, au+83, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[22]))) = cs
	if cs == 0 {
		goto h
	}
	gg = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, au+99, int32(229))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[23]))) = ct
	if ct == 0 {
		goto h
	}
	gh = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, au+328, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[24]))) = cu
	if cu == 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bq = 124
aM:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi+966756+bq)))
	gk = m.Env.PyObject_Hash(m, gj)
	a = m.M
	if gk == -1 {
		goto l
	}
	cx = bq + 4
	if cx != 488 {
		bq = cx
		goto aM
	}
	gl = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gl
	cy = 1
	av = m.Env.PyTuple_Pack(m, cy, b)
	a = m.M
	if av == 0 {
		goto aN
	}
	cz = m.G1
	cA = Fn1826(m, 0, cz+794864, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[25]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cB {
		cD = cA
		goto aO
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cC
	if cC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aP:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[25])))
	cD = gn
aO:
	if cD != 0 {
		goto z
	}
aN:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto z
	}
	c = 1
	d = cy
	goto a
aI:
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(gc+966756+aV+124))) = aX
	co = bo + ck
	cp = bp + 1
	if cp != 86 {
		aV = aV + 4
		bo = co
		bp = cp
		goto aH
	}
	goto aL
h:
	bM = 0
	bN = 1
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fF {
		c = bM
		d = bN
		goto a
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fG
	if fG == 0 {
		fJ = bM
		fK = bN
		goto x
	}
	c = bM
	d = bN
	goto a
z:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto e
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[26])))
	if gs == 0 {
		goto aQ
	}
	br = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[13])))
	gu = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[27])))
	gv = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[28])))
	gw = m.Env.PyObject_SetAttr(m, gt, gu, gv)
	a = m.M
	if gw < 0 {
		goto e
	}
aQ:
	bs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bs == 0 {
		goto e
	}
	gx = m.G1
	gy = m.Env.PyDict_GetItemString(m, bs, gx+60231)
	a = m.M
	if gy != 0 {
		goto aR
	}
	cE = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[13])))
	gA = m.Env.PyDict_SetItemString(m, bs, cE+60231, gz)
	a = m.M
	if gA < 0 {
		goto e
	}
aR:
	z = m.G1
	bt = m.G16
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32]))) = z + 967220
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33]))) = z + 967180
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = z + 967112
	gB = Fn1827(m)
	a = m.M
	if gB < 0 {
		goto e
	}
	gC = Fn1828(m)
	a = m.M
	if gC < 0 {
		goto e
	}
	gD = Fn1829(m)
	a = m.M
	if gD < 0 {
		goto e
	}
	gE = Fn1830(m)
	a = m.M
	if gE < 0 {
		goto e
	}
	cF = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	aa = 1
	gG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[36])))
	S = Fn1831(m, gG, b+48, aa)
	a = m.M
	if S != 0 {
		goto aS
	}
	c = aa
	d = 56
	goto a
e:
	fE = 1
	c = fE
	d = fE
	goto a
aS:
	cG = 56
	gH = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[35])))
	ab = Fn1832(m, S, cH)
	a = m.M
	if ab == 0 {
		aq = cG
		ar = S
		goto g
	}
	cI = 0
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[14])))
	gK = m.Env.PyDict_SetItem(m, gJ, cH, ab)
	a = m.M
	if cI <= gK {
		goto aT
	}
	l = cG
	k = S
	n = cI
	o = ab
	p = 0
c:
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if o == 0 {
		aN = l
		aO = n
		aP = p
		goto m
	}
	a7 = l
	a8 = n
	a9 = o
	ba = p
aU:
	fy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fy {
		aN = a7
		aO = a8
		aP = ba
		goto m
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fz
	if fz != 0 {
		aN = a7
		aO = a8
		aP = ba
		goto m
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aN = a7
	aO = a8
	aP = ba
m:
	if aO == 0 {
		X = aN
		Y = aP
		goto i
	}
	e = aN
	f = aO
	g = aP
b:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fA {
		X = e
		Y = g
		goto i
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fB
	if fB != 0 {
		X = e
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = e
	Y = g
i:
	if Y == 0 {
		c = aa
		d = X
		goto a
	}
	P = X
	Q = Y
j:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		c = aa
		d = P
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		c = aa
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = aa
	d = P
	goto a
d:
	fv = 0
	l = u
	k = v
	n = fv
	o = w
	p = fv
	goto c
g:
	u = aq
	v = ar
	w = 0
	goto d
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	cN = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[38])))
	T = Fn1831(m, gM, b+48, 1)
	a = m.M
	if T == 0 {
		c = 1
		d = 57
		goto a
	}
	cO = 57
	gN = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[37])))
	ac = Fn1832(m, T, cP)
	a = m.M
	if ac == 0 {
		aq = cO
		ar = T
		goto g
	}
	cQ = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[14])))
	gQ = m.Env.PyDict_SetItem(m, gP, cP, ac)
	a = m.M
	if !(cQ <= gQ) {
		l = cO
		k = T
		n = cQ
		o = ac
		p = 0
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	cV = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[40])))
	U = Fn1831(m, gS, b+48, 1)
	a = m.M
	if U == 0 {
		c = 1
		d = 59
		goto a
	}
	cW = 59
	gT = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[39])))
	ad = Fn1832(m, U, cX)
	a = m.M
	if ad == 0 {
		aq = cW
		ar = U
		goto g
	}
	cY = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[14])))
	gW = m.Env.PyDict_SetItem(m, gV, cX, ad)
	a = m.M
	if !(cY <= gW) {
		l = cW
		k = U
		n = cY
		o = ad
		p = 0
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto F
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	c3 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[42])))
	V = Fn1831(m, gY, b+48, 1)
	a = m.M
	if V == 0 {
		c = 1
		d = 60
		goto a
	}
	c4 = 60
	gZ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[41])))
	ae = Fn1832(m, V, c5)
	a = m.M
	if ae == 0 {
		aq = c4
		ar = V
		goto g
	}
	c6 = 0
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[14])))
	g2 = m.Env.PyDict_SetItem(m, g1, c5, ae)
	a = m.M
	if !(c6 <= g2) {
		l = c4
		k = V
		n = c6
		o = ae
		p = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto I
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	bu = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[45])))
	y = Fn1831(m, g5, b+48, 2)
	a = m.M
	if y == 0 {
		c = 1
		d = 61
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[44])))
	aY = 61
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[43])))
	af = Fn1832(m, y, dd)
	a = m.M
	if af == 0 {
		aq = aY
		ar = y
		goto g
	}
	de = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[14])))
	g8 = m.Env.PyDict_SetItem(m, g7, dd, af)
	a = m.M
	if !(de <= g8) {
		l = aY
		k = y
		n = de
		o = af
		p = 0
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dg
	if dg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	ag = Fn1832(m, y, dc)
	a = m.M
	if ag == 0 {
		aq = aY
		ar = y
		goto g
	}
	dh = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[14])))
	hb = m.Env.PyDict_SetItem(m, ha, dc, ag)
	a = m.M
	if !(dh <= hb) {
		l = aY
		k = y
		n = dh
		o = ag
		p = 0
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < di {
		goto K
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj
	if dj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[35])))
	ah = Fn1833(m, hd)
	a = m.M
	if ah == 0 {
		goto M
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[27])))
	aw = Fn1833(m, hf)
	a = m.M
	if aw != 0 {
		goto aV
	}
	e = 63
	f = ah
	g = 0
	goto b
M:
	c = 1
	d = 63
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ai = Fn1834(m, ah, b+52, -2147483647)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	if ai == 0 {
		goto M
	}
	dq = 0
	dr = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[14])))
	hh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[46])))
	hi = m.Env.PyDict_SetItem(m, hg, hh, ai)
	a = m.M
	if !(dq <= hi) {
		u = 63
		v = ai
		w = dq
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ds {
		goto P
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dt
	if dt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		c = 1
		d = 66
		goto a
	}
	du = 0
	aj = 66
	dv = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[47])))
	hk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[48])))
	hl = m.Env.PyDict_SetItem(m, h, hj, hk)
	a = m.M
	if hl < du {
		u = aj
		v = h
		w = du
		goto d
	}
	dw = 0
	dx = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[49])))
	hn = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[50])))
	ho = m.Env.PyDict_SetItem(m, h, hm, hn)
	a = m.M
	if ho < dw {
		u = aj
		v = h
		w = dw
		goto d
	}
	dy = 0
	dz = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[51])))
	hq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[52])))
	hr = m.Env.PyDict_SetItem(m, h, hp, hq)
	a = m.M
	if hr < dy {
		u = aj
		v = h
		w = dy
		goto d
	}
	bv = 0
	dA = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[53])))
	ht = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[39])))
	hu = m.Env.PyDict_SetItem(m, h, hs, ht)
	a = m.M
	if hu < bv {
		u = aj
		v = h
		w = bv
		goto d
	}
	ax = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[54])))
	hw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	hx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[14])))
	hy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[56])))
	q = Fn1835(m, ax+794784, hv, hw, hx, hy)
	a = m.M
	if q == 0 {
		u = aj
		v = h
		w = bv
		goto d
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	aZ = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[57])))
	dB = m.Env.PyObject_CallObject(m, hB, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dB
	if dB == 0 {
		l = aj
		k = h
		n = q
		o = aZ
		p = 0
		goto c
	}
	dC = 69
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[44])))
	G = Fn1833(m, hD)
	a = m.M
	if G == 0 {
		l = dC
		k = h
		n = q
		o = aZ
		p = 0
		goto c
	}
	hE = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[58])))
	hF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dE == 0 {
		goto aW
	}
	hG = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, G, dD)
	a = m.M
	bw = hG
aX:
	if bw == 0 {
		l = dC
		k = h
		n = q
		o = aZ
		p = G
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = h
	hI = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(hI)+8)) = bw
	hJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = hJ + 884
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
	if ay == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	dH = 0
	dI = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[14])))
	hL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[54])))
	hM = m.Env.PyDict_SetItem(m, hK, hL, q)
	a = m.M
	if dH <= hM {
		goto aY
	}
	e = 66
	f = q
	g = dH
	goto b
aW:
	hH = m.Env.PyObject_GetAttr(m, G, dD)
	a = m.M
	bw = hH
	goto aX
aY:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = 1
		d = 87
		goto a
	}
	dL = 0
	az = 87
	dM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[47])))
	hO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[48])))
	hP = m.Env.PyDict_SetItem(m, i, hN, hO)
	a = m.M
	if hP < dL {
		e = az
		f = i
		g = dL
		goto b
	}
	dN = 0
	dO = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[49])))
	hR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[50])))
	hS = m.Env.PyDict_SetItem(m, i, hQ, hR)
	a = m.M
	if hS < dN {
		e = az
		f = i
		g = dN
		goto b
	}
	dP = 0
	dQ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[59])))
	hU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[60])))
	hV = m.Env.PyDict_SetItem(m, i, hT, hU)
	a = m.M
	if hV < dP {
		e = az
		f = i
		g = dP
		goto b
	}
	bx = 0
	dR = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[53])))
	hX = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[61])))
	hY = m.Env.PyDict_SetItem(m, i, hW, hX)
	a = m.M
	if hY < bx {
		e = az
		f = i
		g = bx
		goto b
	}
	aA = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[62])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[14])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[63])))
	r = Fn1835(m, aA+794800, hZ, h0, h1, h2)
	a = m.M
	if r == 0 {
		e = az
		f = i
		g = bx
		goto b
	}
	h3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	a0 = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[57])))
	dS = m.Env.PyObject_CallObject(m, h5, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = dS
	dT = 87
	if dS == 0 {
		l = dT
		k = r
		n = i
		o = 0
		p = a0
		goto c
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[44])))
	H = Fn1833(m, h7)
	a = m.M
	if H == 0 {
		l = 90
		k = r
		n = i
		o = 0
		p = a0
		goto c
	}
	h8 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[64])))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if dV == 0 {
		goto aZ
	}
	ia = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, H, dU)
	a = m.M
	by = ia
a0:
	if by != 0 {
		goto a1
	}
	l = 90
	k = r
	n = i
	o = H
	p = a0
	goto c
aZ:
	ib = m.Env.PyObject_GetAttr(m, H, dU)
	a = m.M
	by = ib
	goto a0
a1:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = i
	ic = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(ic)+8)) = by
	id = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = id + 885
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
	if aB == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	dY = 0
	dZ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[14])))
	ig = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[62])))
	ih = m.Env.PyDict_SetItem(m, ie, ig, r)
	a = m.M
	if ih < dY {
		u = dT
		v = r
		w = dY
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = 1
		d = 107
		goto a
	}
	bz = 0
	d2 = 107
	d3 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[53])))
	ij = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[65])))
	ik = m.Env.PyDict_SetItem(m, A, ii, ij)
	a = m.M
	if ik < bz {
		u = d2
		v = A
		w = bz
		goto d
	}
	aC = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[66])))
	im = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[55])))
	in = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[14])))
	io = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[67])))
	I = Fn1835(m, aC+794816, il, im, in, io)
	a = m.M
	if I == 0 {
		u = d2
		v = A
		w = bz
		goto d
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = A
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
	if aD == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	d4 = 0
	d5 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[14])))
	ir = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[66])))
	is = m.Env.PyDict_SetItem(m, iq, ir, I)
	a = m.M
	if !(d4 <= is) {
		e = 107
		f = I
		g = d4
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	d8 = 152
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[66])))
	aE = Fn1833(m, iu)
	a = m.M
	if aE == 0 {
		c = 1
		d = d8
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ak = Fn1834(m, aE, b+52, -2147483648)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	if ak == 0 {
		c = 1
		d = d8
		goto a
	}
	eb = 0
	ec = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[14])))
	iw = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[68])))
	ix = m.Env.PyDict_SetItem(m, iv, iw, ak)
	a = m.M
	if !(eb <= ix) {
		e = 152
		f = ak
		g = eb
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ed {
		goto W
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee
	if ee != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	ef = 0
	al = m.Env.PyList_New(m, ef)
	a = m.M
	if al == 0 {
		c = 1
		d = 155
		goto a
	}
	eg = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[14])))
	iz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[69])))
	iA = m.Env.PyDict_SetItem(m, iy, iz, al)
	a = m.M
	if !(0 <= iA) {
		e = 155
		f = al
		g = ef
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[37])))
	J = Fn1833(m, iC)
	a = m.M
	if J == 0 {
		goto Y
	}
	iD = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[70])))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if ek == 0 {
		goto a2
	}
	iF = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, J, ej)
	a = m.M
	W = iF
a3:
	if W != 0 {
		goto a4
	}
	u = 157
	v = J
	w = 0
	goto d
Y:
	c = 1
	d = 157
	goto a
a2:
	iG = m.Env.PyObject_GetAttr(m, J, ej)
	a = m.M
	W = iG
	goto a3
a4:
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		goto Z
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[41])))
	aF = Fn1833(m, iI)
	a = m.M
	if aF == 0 {
		en = 0
		a7 = 157
		a8 = en
		a9 = W
		ba = en
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	am = Fn1834(m, W, b+52, -2147483646)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto aa
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	eq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eq {
		goto ab
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = er
	if er != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	if am == 0 {
		goto Y
	}
	es = 0
	et = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[14])))
	iM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[72])))
	iN = m.Env.PyDict_SetItem(m, iL, iM, am)
	a = m.M
	if !(es <= iN) {
		e = 157
		f = am
		g = es
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[72])))
	K = Fn1833(m, iP)
	a = m.M
	if K == 0 {
		goto ad
	}
	iQ = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[73])))
	iR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ex == 0 {
		goto a5
	}
	iS = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, K, ew)
	a = m.M
	B = iS
a6:
	if B != 0 {
		goto a7
	}
	u = 159
	v = K
	w = 0
	goto d
ad:
	c = 1
	d = 159
	goto a
a5:
	iT = m.Env.PyObject_GetAttr(m, K, ew)
	a = m.M
	B = iT
	goto a6
a7:
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	iU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iV = m.G12
	if iU == iV {
		goto a8
	}
	aG = B
	bC = 0
	eE = cd
	eF = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iX
	t = Fn1834(m, aG, eE, eF)
	a = m.M
	Fn1824(m, bC)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto af
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
af:
	if t == 0 {
		goto ad
	}
	eI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iY = m.G14
	if eI == iY {
		goto ba
	}
	iZ = m.G13
	if eI != iZ {
		goto bb
	}
ba:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if eJ <= 1073741823 {
		goto bc
	}
	aH = 0
	a5 = 0
	j = t
q:
	C = a5
r:
	if aH != 0 {
		goto bd
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i3 = m.G14
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i2 != i3 {
		goto be
	}
	if eP <= C {
		goto k
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(i4+C<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if eQ < 1073741824 {
		eS = eQ
		bG = bE
		goto ag
	}
	bH = bE
ah:
	ao = bH
	a6 = C + 1
bf:
	fc = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[14])))
	jB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[75])))
	jC = m.Env.PyDict_SetItem(m, jA, jB, ao)
	a = m.M
	if 0 <= jC {
		goto bg
	}
	e = 159
	f = ao
	g = j
	goto b
a8:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eA + 1
bh:
	eB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eB {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eB + 1
bi:
	eC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	aG = bA
	bC = bB
	eE = b + 48
	eF = 2
	goto a9
aj:
	if 1073741823 < bD {
		aH = a2
		a5 = a3
		j = a4
		goto q
	}
	eO = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eO
	if eO != 0 {
		aH = a2
		a5 = a3
		j = a4
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aH = a2
	a5 = a3
	j = a4
	goto q
bb:
	eM = 159
	a1 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if a1 != 0 {
		goto bj
	}
	e = eM
	f = t
	g = 0
	goto b
bc:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	eL = 0
	bD = eK
	a2 = eL
	a3 = eL
	a4 = t
	goto aj
bj:
	i0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	if eN == 0 {
		e = eM
		f = t
		g = a1
		goto b
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(t)))
	bD = i1
	a2 = eN
	a3 = -1
	a4 = a1
	goto aj
k:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto ak
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto bk
	}
	c = 1
	d = 163
	goto a
bd:
	eT = m.T0[aH].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eT != 0 {
		ao = eT
		a6 = C
		goto bf
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto k
	}
	i5 = m.G25
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = Fn1838(m, eU, i6)
	a = m.M
	if i7 != 0 {
		goto bl
	}
	P = 159
	Q = j
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bG))) = eS + 1
	bH = bG
	goto ah
be:
	if eP <= C {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+16+C<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eR {
		bH = bF
		goto ah
	}
	eS = eR
	bG = bF
	goto ag
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bk:
	eX = 163
	eY = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[53])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[65])))
	ja = m.Env.PyDict_SetItem(m, D, i8, i9)
	a = m.M
	if ja < 0 {
		P = eX
		Q = D
		goto j
	}
	aI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[76])))
	jc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[55])))
	jd = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[14])))
	je = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[77])))
	L = Fn1835(m, aI+794832, jb, jc, jd, je)
	a = m.M
	if L == 0 {
		P = eX
		Q = D
		goto j
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = D
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
	if aJ == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	eZ = 0
	e0 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[14])))
	jh = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[76])))
	ji = m.Env.PyDict_SetItem(m, jg, jh, L)
	a = m.M
	if !(eZ <= ji) {
		e = 163
		f = L
		g = eZ
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e1 {
		goto al
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e2
	if e2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = 1
		d = 167
		goto a
	}
	e3 = 0
	bI = 167
	e4 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[78])))
	jk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[65])))
	jl = m.Env.PyDict_SetItem(m, x, jj, jk)
	a = m.M
	if jl < e3 {
		e = bI
		f = x
		g = e3
		goto b
	}
	e5 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[53])))
	jn = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[61])))
	jo = m.Env.PyDict_SetItem(m, x, jm, jn)
	a = m.M
	if !(0 <= jo) {
		e = bI
		f = x
		g = 0
		goto b
	}
	aK = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[79])))
	jq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[55])))
	jr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	js = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[80])))
	N = Fn1835(m, aK+794848, jp, jq, jr, js)
	a = m.M
	if N == 0 {
		e = bI
		f = x
		g = 0
		goto b
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = x
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	if aL == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	e6 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[14])))
	jv = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[79])))
	jw = m.Env.PyDict_SetItem(m, ju, jv, N)
	a = m.M
	if !(0 <= jw) {
		P = 167
		Q = N
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto e
	}
	e9 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[14])))
	jy = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[81])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, an)
	a = m.M
	if !(0 <= jz) {
		P = 1
		Q = an
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fa {
		F = b
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fb
	if fb != 0 {
		F = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	F = b
	goto f
bg:
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[75])))
	O = Fn1833(m, jE)
	a = m.M
	if O == 0 {
		X = 160
		Y = j
		goto i
	}
	jF = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[82])))
	jG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fg == 0 {
		goto bm
	}
	jH = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, O, ff)
	a = m.M
	E = jH
bn:
	if E != 0 {
		goto bo
	}
	fh = 0
	l = 160
	k = O
	n = fh
	o = fh
	p = j
	goto c
bm:
	jI = m.Env.PyObject_GetAttr(m, O, ff)
	a = m.M
	E = jI
	goto bn
bo:
	fi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fi {
		goto ao
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fj
	if fj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	jJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jK = m.G12
	if jJ == jK {
		goto bp
	}
	aM = E
	bL = 0
	fo = -2147483648
	fp = cd
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	ap = Fn1834(m, aM, fp, fo)
	a = m.M
	Fn1824(m, bL)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fq {
		goto ap
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	if ap != 0 {
		goto br
	}
	X = 160
	Y = j
	goto i
bp:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fk {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fk + 1
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fl + 1
bt:
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	aM = bJ
	bL = bK
	fo = 1
	fp = b + 48
	goto bq
br:
	fs = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[14])))
	jM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[75])))
	jN = m.Env.PyDict_SetItem(m, jL, jM, ap)
	a = m.M
	if !(0 <= jN) {
		e = 160
		f = ap
		g = j
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ft {
		C = a6
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fu
	if fu != 0 {
		C = a6
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	C = a6
	goto r
av:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		F = b
		goto f
	}
	jW = m.G1
	jX = m.G3
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+60226)
	a = m.M
	F = b
	goto f
ax:
	fP = 0
	goto ay
}
func Fn2298(m *base.Module, l0 int32) int32 {
	a := m.M
	var gt, e, gu, ca, gv, gw, gx, cb, cc, a3, by, cd, ce, cf, cg, ch int32
	var ci, bz, gy, gz, gA, gB, bA, cj, bB, ck, gC, cl, bC, gD, cm, gE int32
	var cn, co, cp, cq, cr, cs, ct, bD, n, aF, cu, cv, bE, gF, gG, am int32
	var a4, T, gH, gI, cw, cx, gJ, cy, cz, bF, aG, gK, gL, bG, a5, bH int32
	var bI, a6, a7, bJ, a8, bK, bL, gM, gN, cA, cB, a9, gO, ba, cC, cD int32
	var gP, cE, cF, cG, gQ, bb, cH, gR, cI, gS, cJ, gT, cK, cL, cM, bM int32
	var I, gU, gV, gW, cN, J, gX, cO, gY, cP, gZ, cQ, g0, cR, g1, cS int32
	var g2, cT, g3, cU, g4, g5, cV, aH, cW, cX, cY, cZ, g6, g7, c0, g8 int32
	var g9, bN, ha, c1, hb, hc, hd, bO, he, hf, hg, hh, bP, hi, hj, c2 int32
	var hk, hl, hm, hn, ho, hp, hq, hr, an, bQ, hs, ht, ao, c3, hu, hv int32
	var hw, c4, c5, bc, hx, hy, ap, c6, hz, hA, hB, c7, c8, c9, hC, hD int32
	var U, da, hE, db, aq, dc, hF, hG, hH, dd, de, df, dg, dh, hI, hJ int32
	var V, di, hK, dj, ar, dk, hL, hM, hN, dl, dm, dn, do, dp, hO, hP int32
	var W, dq, hQ, dr, as, ds, hR, hS, hT, dt, du, dv, dw, dx, hU, D int32
	var dy, dz, bd, dA, at, dB, hV, hW, hX, dC, dD, au, dE, hY, hZ, h0 int32
	var dF, dG, dH, dI, dJ, h1, E, dK, dL, be, dM, av, dN, h2, h3, h4 int32
	var dO, dP, aw, dQ, h5, h6, h7, dR, dS, dT, dU, h8, h9, K, ia, dV int32
	var ib, dW, ic, id, X, dX, dY, ie, ig, aI, ax, dZ, d0, d1, d2, bR int32
	var d3, ih, ii, ij, d4, d5, ik, il, L, im, d6, in, d7, io, ip, Y int32
	var d8, d9, i, ea, eb, ec, bf, f, bS, ed, ee, ef, g, bg, bT, eg int32
	var iq, ir, b, bU, eh, is, it, ei, ej, iu, iv, ek, el, em, iw, ix int32
	var en, eo, iy, iz, ep, eq, er, iA, iB, es, et, iC, iD, eu, ev, ew int32
	var iE, iF, ex, aJ, bh, iG, iH, N, iI, ey, iJ, ez, iK, iL, Z, eA int32
	var eB, iM, iN, eC, iO, iP, eD, aK, aa, eE, eF, eG, eH, iQ, iR, iS int32
	var eI, iT, iU, eJ, eK, eL, eM, iV, iW, eN, eO, eP, iX, iY, eQ, bV int32
	var j, eR, aL, eS, iZ, i0, i1, eT, eU, i2, i3, i4, eV, eW, i5, i6 int32
	var i7, eX, eY, i8, i9, ja, aM, jb, jc, jd, je, k, jf, bi, jg, jh int32
	var eZ, e0, ji, jj, O, jk, e1, jl, e2, jm, jn, bW, e3, e4, jo, jp int32
	var aN, jq, jr, js, e5, jt, ju, e6, e7, e8, e9, ay, h, fa, fb, jv int32
	var jw, jx, fc, fd, jy, jz, jA, fe, ff, jB, jC, jD, bX, fg, jE, jF int32
	var jG, aO, jH, jI, jJ, jK, l, jL, bj, jM, jN, fh, fi, jO, jP, P int32
	var jQ, fj, jR, fk, jS, jT, bY, fl, fm, jU, jV, aP, jW, jX, jY, fn int32
	var jZ, j0, fo, fp, fq, fr, bk, F, bZ, fs, j1, j2, j3, aQ, j4, j5 int32
	var j6, j7, ab, j8, aR, ft, j9, ka, ac, fu, fv, kb, kc, kd, fw, ke int32
	var kf, fx, fy, fz, fA, kg, kh, ad, ki, fB, fC, kj, kk, kl, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, az, fL, fM, km, kn, ko, fN, fO, fP, b0 int32
	var fQ, fR, fS, Q, R, S, fT, b1, G, H, fU, fV, fW, b2, ae, af int32
	var ag, ah, bl, aA, aB, aC, aD, aE, b3, fX, fY, fZ, f0, f1, f2, f3 int32
	var w, o, x, y, z, A, B, C, f4, f5, p, q, r, s, t, u int32
	var v, f6, f7, aS, aT, aU, aV, aW, aX, bm, bn, bo, bp, bq, br, f8 int32
	var f9, aY, aZ, a0, a1, a2, bs, bt, bu, bv, bw, ga, gb, ai, aj, ak int32
	var al, gc, gd, ge, gf, gg, gh, gi, b4, b5, gj, gk, kp, kq, kr, b6 int32
	var b7, gl, gm, c, d, ks, gn, kt, ku, b8, gp, bx, kv, gq, gr, kw int32
	var kx, ky, kz, kA, kB, gs, b9 int32
	var kC, kD int64
	_, _, _, _, _ = gC, jf, jL, j8, ki
	gt = m.G0
	e = gt - 256
	m.G0 = e
	gu = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[83])))
	if ca == 0 {
		goto ap
	}
	if ca != l0 {
		goto aq
	}
	b9 = 0
u:
	m.G0 = e + 256
	return b9
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb + 1
ar:
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[83]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[84]))) = a3
	by = 0
	if a3 != 0 {
		goto as
	}
	c = 1
	d = by
a:
	ks = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[83])))
	if gn == 0 {
		goto at
	}
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[84])))
	if d^1|base.B2i32(ku == 0) != 0 {
		bx = gn
		goto au
	}
	b8 = m.G1
	Fn2317(m, b8+6011, c, b8+1281)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[83])))
	if gp == 0 {
		goto f
	}
	bx = gp
au:
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[83]))) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gq {
		goto f
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gr
	if gr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
f:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[83])))
	if kB != 0 {
		goto av
	}
	gs = -1
aw:
	b9 = gs
	goto u
aq:
	gv = m.G1
	gw = m.G6
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+118317)
	a = m.M
	b9 = -1
	goto u
as:
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
ax:
	ce = m.G1
	cf = m.Env.PyImport_AddModuleRef(m, ce+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[85]))) = cf
	if cf == 0 {
		c = 1
		d = by
		goto a
	}
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[86]))) = ch
	if ch == 0 {
		c = 1
		d = by
		goto a
	}
	ci = 0
	bz = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[83])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[85])))
	gA = m.Env.PyObject_SetAttrString(m, gy, bz+95811, gz)
	a = m.M
	if !(ci <= gA) {
		c = 1
		d = ci
		goto a
	}
	gB = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if bA&-65536 == 51314688 {
		goto ay
	}
	cj = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bA)>>(uint(cj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bB + 6016
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bB + 54375
	ck = e + 48
	gC = m.Env.PyOS_snprintf(m, ck, int32(200), bB+72655, e+cj)
	a = m.M
	cl = 1
	bC = 0
	gD = m.Env.PyErr_WarnEx(m, bC, ck, cl)
	a = m.M
	if gD < bC {
		c = cl
		d = bC
		goto a
	}
ay:
	cm = 0
	gE = m.G1
	cn = m.Env.PyTuple_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[87]))) = cn
	if cn == 0 {
		c = 1
		d = cm
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+125320, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[88]))) = cq
	if cq == 0 {
		c = 1
		d = co
		goto a
	}
	cr = 0
	cs = m.G1
	ct = m.Env.PyUnicode_FromStringAndSize(m, cs+125320, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[89]))) = ct
	if ct == 0 {
		c = 1
		d = cr
		goto a
	}
	bD = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bD, int32(2331))
	a = m.M
	if n == bD {
		c = 1
		d = bD
		goto a
	}
	aF = n + 16
	cu = 0
	cv = cu
	bE = cu
az:
	gF = m.G1
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF+248240+bE))))
	am = cv
	a4 = gG | 65280
	T = bE + 1
aA:
	if a4&1 == 0 {
		goto aB
	}
	gH = m.G1
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH+248240+T))))
	*(*uint8)(unsafe.Add(a, uint32(aF+am))) = uint8(gI)
	cw = 1
	a6 = am + cw
	a7 = T + cw
aC:
	if 2331 <= uint32(a6) {
		goto aD
	}
	if a4&512 == 0 {
		cv = a6
		bE = a7
		goto az
	}
	am = a6
	a4 = int32(uint32(a4) >> 1)
	T = a7
	goto aA
aD:
	if a7 != 1520 {
		goto aE
	}
	bJ = 0
	a8 = bJ
	bK = bJ
	bL = bJ
aF:
	gM = m.G1
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM+247760+a8))))
	cA = gN & 127
	cB = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aF+bK, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a9
	if a9 == cB {
		ba = a9
		goto v
	}
	if uint32(bL) < 22 {
		ba = a9
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ba = gO
v:
	if ba != 0 {
		goto aG
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	c = 1
	d = 0
	goto a
aB:
	cx = T + 2
	gJ = m.G1
	cy = gJ + 248240 + T
	cz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	bF = cz & 255
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cy+1))))
	if cz <= -1 {
		goto aH
	}
	bG = cx
	a5 = aG
	bH = bF
x:
	bI = a5 + 3
	if bI == 0 {
		goto aI
	}
	base.MemoryCopy(m, aF+am, aF+(am-(bH+a5))+-3, bI)
aI:
	a6 = bI + am
	a7 = bG
	goto aC
aH:
	if !(base.I32_extend8_s(aG) < 0) {
		bG = cx
		a5 = aG & 31
		bH = aG<<2&384 + bF
		goto x
	}
	gK = m.G1
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+248240+T+2))))
	bG = T + 3
	a5 = gL
	bH = aG<<7&16256 + bF
	goto x
aE:
	kp = m.G1
	kq = m.G6
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	m.Env.PyErr_SetString(m, kr, kp+71636)
	a = m.M
	b6 = 1
	b7 = 0
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		c = b6
		d = b7
		goto a
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm != 0 {
		c = b6
		d = b7
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = b6
	d = b7
	goto a
aJ:
	gQ = m.G1
	bb = aF + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, bb, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[90]))) = cH
	if cH == 0 {
		goto k
	}
	gR = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, bb+19, int32(409))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[91]))) = cI
	if cI == 0 {
		goto k
	}
	gS = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, bb+428, int32(154))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[92]))) = cJ
	if cJ == 0 {
		goto k
	}
	gT = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, bb+582, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[93]))) = cK
	if cK == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bM = 120
aK:
	I = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU+970068+bM)))
	gW = m.Env.PyObject_Hash(m, gV)
	a = m.M
	if gW == -1 {
		goto aL
	}
	cN = bM + 4
	if cN == 616 {
		goto aM
	}
	bM = cN
	goto aK
aG:
	gP = m.G1
	cE = 120
	*(*int32)(unsafe.Add(a, uint32(gP+970068+a8+cE))) = ba
	cF = bK + cA
	cG = bL + 1
	if cG != cE {
		a8 = a8 + 4
		bK = cF
		bL = cG
		goto aF
	}
	goto aJ
k:
	b4 = 1
	b5 = 0
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gj {
		c = b4
		d = b5
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gk
	if gk != 0 {
		c = b4
		d = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = b4
	d = b5
	goto a
aM:
	J = 1
	gX = m.G1
	cO = m.Env.PyLong_FromLong(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[94]))) = cO
	if cO == 0 {
		c = J
		d = I
		goto a
	}
	gY = m.G1
	cP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[95]))) = cP
	if cP == 0 {
		c = J
		d = I
		goto a
	}
	gZ = m.G1
	cQ = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[96]))) = cQ
	if cQ == 0 {
		c = J
		d = I
		goto a
	}
	g0 = m.G1
	cR = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[97]))) = cR
	if cR == 0 {
		c = J
		d = I
		goto a
	}
	g1 = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[98]))) = cS
	if cS == 0 {
		c = J
		d = I
		goto a
	}
	g2 = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[99]))) = cT
	if cT == 0 {
		c = J
		d = I
		goto a
	}
	g3 = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[100]))) = cU
	if cU == 0 {
		c = J
		d = I
		goto a
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		goto b
	}
	g5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = g5
	cV = 1
	aH = m.Env.PyTuple_Pack(m, cV, e)
	a = m.M
	if aH == 0 {
		goto aN
	}
	cW = m.G1
	cX = Fn2299(m, 0, cW+802160, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[101]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cY {
		c0 = cX
		goto aO
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cZ
	if cZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[101])))
	c0 = g7
aO:
	if c0 != 0 {
		goto z
	}
aN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto z
	}
	c = 1
	d = cV
	goto a
aL:
	c = 1
	d = I
	goto a
b:
	gi = 1
	c = gi
	d = gi
	goto a
z:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto b
	}
	bN = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[101])))
	c1 = Fn2299(m, ha, bN+802248, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[102]))) = c1
	if c1 != 0 {
		goto aQ
	}
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb != 0 {
		goto b
	}
aQ:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[103])))
	if hd == 0 {
		goto aR
	}
	bO = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[83])))
	hf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[104])))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[105])))
	hh = m.Env.PyObject_SetAttr(m, he, hf, hg)
	a = m.M
	if hh < 0 {
		goto b
	}
aR:
	bP = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bP == 0 {
		goto b
	}
	hi = m.G1
	hj = m.Env.PyDict_GetItemString(m, bP, hi+6016)
	a = m.M
	if hj != 0 {
		goto aS
	}
	c2 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[83])))
	hl = m.Env.PyDict_SetItemString(m, bP, c2+6016, hk)
	a = m.M
	if hl < 0 {
		goto b
	}
aS:
	hm = Fn2300(m)
	a = m.M
	if hm < 0 {
		goto b
	}
	hn = Fn2301(m)
	a = m.M
	if hn < 0 {
		goto b
	}
	ho = Fn2302(m)
	a = m.M
	if ho < 0 {
		goto b
	}
	hp = Fn2303(m)
	a = m.M
	if hp < 0 {
		goto b
	}
	hq = Fn2304(m)
	a = m.M
	if hq < 0 {
		goto b
	}
	hr = Fn2305(m)
	a = m.M
	if hr < 0 {
		goto b
	}
	an = 1
	bQ = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[106])))
	ao = Fn2306(m, ht, bQ, bQ)
	a = m.M
	if ao == 0 {
		c = 4
		d = an
		goto a
	}
	c3 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[84])))
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[106])))
	hw = m.Env.PyDict_SetItem(m, hu, hv, ao)
	a = m.M
	if 0 <= hw {
		goto aT
	}
	aC = 4
	aD = ao
	aE = bQ
j:
	b3 = 0
	fX = aC
	fY = aD
	fZ = b3
	f0 = b3
	f1 = aE
	f2 = b3
aU:
	f3 = 0
	w = fX
	o = fY
	x = fZ
	y = f3
	z = f0
	A = f1
	B = f2
	C = f3
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto A
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if y == 0 {
		aS = w
		aT = x
		aU = z
		aV = A
		aW = B
		aX = C
		goto l
	}
	p = w
	q = x
	r = y
	s = z
	t = A
	u = B
	v = C
d:
	f6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f6 {
		aS = p
		aT = q
		aU = s
		aV = t
		aW = u
		aX = v
		goto l
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f7
	if f7 != 0 {
		aS = p
		aT = q
		aU = s
		aV = t
		aW = u
		aX = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aS = p
	aT = q
	aU = s
	aV = t
	aW = u
	aX = v
l:
	if aX == 0 {
		aY = aS
		aZ = aT
		a0 = aU
		a1 = aV
		a2 = aW
		goto m
	}
	bm = aS
	bn = aT
	bo = aU
	bp = aV
	bq = aW
	br = aX
aV:
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		aY = bm
		aZ = bn
		a0 = bo
		a1 = bp
		a2 = bq
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f9
	if f9 != 0 {
		aY = bm
		aZ = bn
		a0 = bo
		a1 = bp
		a2 = bq
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aY = bm
	aZ = bn
	a0 = bo
	a1 = bp
	a2 = bq
m:
	if a2 == 0 {
		ai = aY
		aj = aZ
		ak = a0
		al = a1
		goto n
	}
	bs = aY
	bt = aZ
	bu = a0
	bv = a1
	bw = a2
aW:
	ga = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ga {
		ai = bs
		aj = bt
		ak = bu
		al = bv
		goto n
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gb
	if gb != 0 {
		ai = bs
		aj = bt
		ak = bu
		al = bv
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ai = bs
	aj = bt
	ak = bu
	al = bv
n:
	if ak == 0 {
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto o
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ge {
		goto p
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gf
	if gf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if al == 0 {
		c = ai
		d = an
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		c = ai
		d = an
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		c = ai
		d = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c = ai
	d = an
	goto a
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	bc = 0
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[107])))
	ap = Fn2306(m, hy, bc, bc)
	a = m.M
	if ap == 0 {
		c = 5
		d = an
		goto a
	}
	c6 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[84])))
	hA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[107])))
	hB = m.Env.PyDict_SetItem(m, hz, hA, ap)
	a = m.M
	if !(0 <= hB) {
		aC = 5
		aD = ap
		aE = bc
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
C:
	c9 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[109])))
	U = Fn2306(m, hD, e+48, 1)
	a = m.M
	if U == 0 {
		c = 7
		d = 1
		goto a
	}
	da = 7
	hE = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[108])))
	aq = Fn2307(m, U, db)
	a = m.M
	if aq == 0 {
		aC = da
		aD = U
		aE = bc
		goto j
	}
	dc = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[84])))
	hH = m.Env.PyDict_SetItem(m, hG, db, aq)
	a = m.M
	if hH < dc {
		ae = da
		af = U
		ag = aq
		ah = dc
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dd {
		goto D
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = de
	if de != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto E
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dg
	if dg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	dh = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[111])))
	V = Fn2306(m, hJ, e+48, 1)
	a = m.M
	if V != 0 {
		goto aX
	}
	c = 8
	d = 1
	goto a
i:
	aC = aA
	aD = aB
	aE = 0
	goto j
h:
	bl = 0
	w = ae
	o = af
	x = bl
	y = ag
	z = bl
	A = ah
	B = bl
	C = bl
	goto c
aX:
	di = 8
	hK = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[110])))
	ar = Fn2307(m, V, dj)
	a = m.M
	if ar == 0 {
		aA = di
		aB = V
		goto i
	}
	dk = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[84])))
	hN = m.Env.PyDict_SetItem(m, hM, dj, ar)
	a = m.M
	if hN < dk {
		ae = di
		af = V
		ag = ar
		ah = dk
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	dp = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[113])))
	W = Fn2306(m, hP, e+48, 1)
	a = m.M
	if W == 0 {
		c = 9
		d = 1
		goto a
	}
	dq = 9
	hQ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[112])))
	as = Fn2307(m, W, dr)
	a = m.M
	if as == 0 {
		aA = dq
		aB = W
		goto i
	}
	ds = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[84])))
	hT = m.Env.PyDict_SetItem(m, hS, dr, as)
	a = m.M
	if hT < ds {
		ae = dq
		af = W
		ag = as
		ah = ds
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto I
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	dx = m.G1
	kC = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kC
	hU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[115])))
	D = Fn2306(m, hU, e+48, 2)
	a = m.M
	if D == 0 {
		c = 10
		d = 1
		goto a
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[116])))
	bd = 10
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[114])))
	at = Fn2307(m, D, dA)
	a = m.M
	if at == 0 {
		aA = bd
		aB = D
		goto i
	}
	dB = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[84])))
	hX = m.Env.PyDict_SetItem(m, hW, dA, at)
	a = m.M
	if hX < dB {
		ae = bd
		af = D
		ag = at
		ah = dB
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		goto J
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	au = Fn2307(m, D, dz)
	a = m.M
	if au == 0 {
		aA = bd
		aB = D
		goto i
	}
	dE = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[84])))
	h0 = m.Env.PyDict_SetItem(m, hZ, dz, au)
	a = m.M
	if h0 < dE {
		ae = bd
		af = D
		ag = au
		ah = dE
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto L
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	dJ = m.G1
	kD = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_rotl(kD, int64(32))
	h1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[118])))
	E = Fn2306(m, h1, e+48, 2)
	a = m.M
	if E == 0 {
		c = 11
		d = 1
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[117])))
	be = 11
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[119])))
	av = Fn2307(m, E, dM)
	a = m.M
	if av == 0 {
		aA = be
		aB = E
		goto i
	}
	dN = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[84])))
	h4 = m.Env.PyDict_SetItem(m, h3, dM, av)
	a = m.M
	if h4 < dN {
		ae = be
		af = E
		ag = av
		ah = dN
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	aw = Fn2307(m, E, dL)
	a = m.M
	if aw == 0 {
		aA = be
		aB = E
		goto i
	}
	dQ = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[84])))
	h7 = m.Env.PyDict_SetItem(m, h6, dL, aw)
	a = m.M
	if h7 < dQ {
		ae = be
		af = E
		ag = aw
		ah = dQ
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		goto N
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto O
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[106])))
	K = Fn2308(m, h9)
	a = m.M
	if K == 0 {
		goto P
	}
	ia = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[120])))
	ib = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dW == 0 {
		goto aY
	}
	ic = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, K, dV)
	a = m.M
	X = ic
aZ:
	if X != 0 {
		goto a0
	}
	fN = 16
	fO = 0
	fP = K
a1:
	b0 = 0
	bm = fN
	bn = b0
	bo = b0
	bp = fO
	bq = b0
	br = fP
	goto aV
P:
	c = 16
	d = 1
	goto a
aY:
	id = m.Env.PyObject_GetAttr(m, K, dV)
	a = m.M
	X = id
	goto aZ
Q:
	b2 = 0
	bs = fV
	bt = b2
	bu = b2
	bv = b2
	bw = fW
	goto aW
e:
	fU = 0
	p = G
	q = fU
	r = b
	s = H
	t = fU
	u = g
	v = f
	goto d
q:
	G = b1
	H = 0
	goto e
g:
	fT = 0
	w = Q
	o = R
	x = fT
	y = b
	z = fT
	A = S
	B = g
	C = f
	goto c
R:
	fS = 0
	w = aL
	o = j
	x = eX
	y = b
	z = fS
	A = fS
	B = g
	C = f
	goto c
a2:
	fQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fQ {
		goto f
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fR
	if fR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
a0:
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto S
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[104])))
	aI = Fn2308(m, ig)
	a = m.M
	if aI == 0 {
		fV = 16
		fW = X
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aI
	ax = Fn2309(m, X, e+52, -2147483647)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto T
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	if d0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if ax == 0 {
		goto P
	}
	bR = 0
	d3 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[84])))
	ii = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[121])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, ax)
	a = m.M
	if !(bR <= ij) {
		aC = 16
		aD = ax
		aE = bR
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d4 {
		goto V
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d5
	if d5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[112])))
	L = Fn2308(m, il)
	a = m.M
	if L == 0 {
		c = 19
		d = 1
		goto a
	}
	im = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[122])))
	in = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if d7 == 0 {
		goto a3
	}
	io = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, d6)
	a = m.M
	Y = io
a4:
	if Y != 0 {
		goto a5
	}
	aC = 19
	aD = L
	aE = bR
	goto j
a3:
	ip = m.Env.PyObject_GetAttr(m, L, d6)
	a = m.M
	Y = ip
	goto a4
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	i = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if i == 0 {
		fV = 19
		fW = Y
		goto Q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		goto X
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	if eb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
a6:
	bf = 19
	f = Fn2310(m, i)
	a = m.M
	if f == 0 {
		bS = 0
		fX = bf
		fY = i
		fZ = bS
		f0 = bS
		f1 = bS
		f2 = i
		goto aU
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto Y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	ef = 0
	g = Fn2311(m, f)
	a = m.M
	if g == 0 {
		bg = 0
		w = bf
		o = i
		x = bg
		y = bg
		z = bg
		A = ef
		B = bg
		C = f
		goto c
	}
	bT = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[123])))
	iq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[124])))
	ir = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[125])))
	b = Fn2312(m, g, f, eg, eg, iq, ir)
	a = m.M
	if b == 0 {
		bU = 0
		w = bf
		o = i
		x = bU
		y = bU
		z = bU
		A = ef
		B = g
		C = f
		goto c
	}
	if f == i {
		goto a7
	}
	eh = 0
	is = m.G1
	it = m.Env.PyDict_SetItemString(m, b, is+96764, i)
	a = m.M
	if it < eh {
		Q = bf
		R = i
		S = eh
		goto g
	}
a7:
	ei = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ei {
		goto Z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ej
	if ej != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iv = m.G16
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[126])))
	em = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[127])))
	if iu != iv {
		goto a8
	}
	iw = m.Env.PyDict_SetItem(m, b, em, el)
	a = m.M
	en = iw
a9:
	eo = 0
	if eo <= en {
		goto ba
	}
	G = 22
	H = eo
	goto e
a8:
	ix = m.Env.PyObject_SetItem(m, b, em, el)
	a = m.M
	en = ix
	goto a9
ba:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iz = m.G16
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[128])))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[129])))
	if iy != iz {
		goto bb
	}
	iA = m.Env.PyDict_SetItem(m, b, er, eq)
	a = m.M
	es = iA
bc:
	et = 0
	if et <= es {
		goto bd
	}
	G = 23
	H = et
	goto e
bb:
	iB = m.Env.PyObject_SetItem(m, b, er, eq)
	a = m.M
	es = iB
	goto bc
bd:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = m.G16
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[130])))
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[131])))
	if iC != iD {
		goto be
	}
	iE = m.Env.PyDict_SetItem(m, b, ew, ev)
	a = m.M
	ex = iE
bf:
	aJ = 0
	if aJ <= ex {
		goto bg
	}
	G = 24
	H = aJ
	goto e
be:
	iF = m.Env.PyObject_SetItem(m, b, ew, ev)
	a = m.M
	ex = iF
	goto bf
bg:
	bh = 27
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[107])))
	N = Fn2308(m, iH)
	a = m.M
	if N == 0 {
		G = bh
		H = aJ
		goto e
	}
	iI = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[132])))
	iJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ez == 0 {
		goto bh
	}
	iK = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, N, ey)
	a = m.M
	Z = iK
bi:
	if Z != 0 {
		goto bj
	}
	p = bh
	q = N
	r = b
	s = aJ
	t = 0
	u = g
	v = f
	goto d
bh:
	iL = m.Env.PyObject_GetAttr(m, N, ey)
	a = m.M
	Z = iL
	goto bi
bj:
	eA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[131])))
	eC = m.Env.PyObject_GetItem(m, b, iN)
	a = m.M
	if eC != 0 {
		aK = eC
		goto ab
	}
	iO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[131])))
	eD = Fn2308(m, iP)
	a = m.M
	if eD != 0 {
		aK = eD
		goto ab
	}
	p = bh
	q = 0
	r = b
	s = aJ
	t = Z
	u = g
	v = f
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aK
	aa = Fn2309(m, Z, e+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto ad
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	if aa == 0 {
		b1 = bh
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G16
	iS = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[133])))
	if iQ != iR {
		goto bk
	}
	iT = m.Env.PyDict_SetItem(m, b, eI, aa)
	a = m.M
	eJ = iT
bl:
	eK = 0
	if eK <= eJ {
		goto bm
	}
	Q = 27
	R = aa
	S = eK
	goto g
bk:
	iU = m.Env.PyObject_SetItem(m, b, eI, aa)
	a = m.M
	eJ = iU
	goto bl
bm:
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto ae
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G16
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[100])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[134])))
	if iV != iW {
		goto bn
	}
	iX = m.Env.PyDict_SetItem(m, b, eP, eO)
	a = m.M
	eQ = iX
bo:
	bV = 0
	if bV <= eQ {
		goto bp
	}
	G = 28
	H = bV
	goto e
bn:
	iY = m.Env.PyObject_SetItem(m, b, eP, eO)
	a = m.M
	eQ = iY
	goto bo
bp:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		G = 31
		H = bV
		goto e
	}
	eR = 0
	aL = 31
	eS = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[135])))
	i0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[136])))
	i1 = m.Env.PyDict_SetItem(m, j, iZ, i0)
	a = m.M
	if i1 < eR {
		Q = aL
		R = j
		S = eR
		goto g
	}
	eT = 0
	eU = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[137])))
	i3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[138])))
	i4 = m.Env.PyDict_SetItem(m, j, i2, i3)
	a = m.M
	if i4 < eT {
		Q = aL
		R = j
		S = eT
		goto g
	}
	eV = 0
	eW = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[139])))
	i6 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[140])))
	i7 = m.Env.PyDict_SetItem(m, j, i5, i6)
	a = m.M
	if i7 < eV {
		Q = aL
		R = j
		S = eV
		goto g
	}
	eX = 0
	eY = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[141])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[110])))
	ja = m.Env.PyDict_SetItem(m, j, i8, i9)
	a = m.M
	if ja < eX {
		goto R
	}
	aM = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[142])))
	jc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[124])))
	jd = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[84])))
	je = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[143])))
	k = Fn2313(m, aM+802112, jb, jc, jd, je)
	a = m.M
	if k == 0 {
		goto R
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	bi = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[144])))
	eZ = m.Env.PyObject_CallObject(m, jh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = eZ
	if eZ == 0 {
		w = aL
		o = j
		x = 0
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	e0 = 35
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[112])))
	O = Fn2308(m, jj)
	a = m.M
	if O == 0 {
		w = e0
		o = j
		x = 0
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	jk = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[145])))
	jl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e2 == 0 {
		goto bq
	}
	jm = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, O, e1)
	a = m.M
	bW = jm
br:
	if bW == 0 {
		w = e0
		o = j
		x = O
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = j
	jo = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(jo)+8)) = bW
	jp = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = jp + 1158
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jr = m.G16
	js = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[146])))
	if jq != jr {
		goto bs
	}
	jt = m.Env.PyDict_SetItem(m, b, e5, k)
	a = m.M
	e6 = jt
bt:
	e7 = 0
	if e7 <= e6 {
		goto bu
	}
	p = 31
	q = 0
	r = b
	s = e7
	t = k
	u = g
	v = f
	goto d
bq:
	jn = m.Env.PyObject_GetAttr(m, O, e1)
	a = m.M
	bW = jn
	goto br
bs:
	ju = m.Env.PyObject_SetItem(m, b, e5, k)
	a = m.M
	e6 = ju
	goto bt
bu:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto ag
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	ay = 99
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b1 = ay
		goto q
	}
	fa = 0
	fb = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[135])))
	jw = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[136])))
	jx = m.Env.PyDict_SetItem(m, h, jv, jw)
	a = m.M
	if !(fa <= jx) {
		p = ay
		q = 0
		r = b
		s = fa
		t = h
		u = g
		v = f
		goto d
	}
	fc = 0
	fd = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[137])))
	jz = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[138])))
	jA = m.Env.PyDict_SetItem(m, h, jy, jz)
	a = m.M
	if !(fc <= jA) {
		p = ay
		q = 0
		r = b
		s = fc
		t = h
		u = g
		v = f
		goto d
	}
	fe = 0
	ff = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[147])))
	jC = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[148])))
	jD = m.Env.PyDict_SetItem(m, h, jB, jC)
	a = m.M
	if !(fe <= jD) {
		p = ay
		q = 0
		r = b
		s = fe
		t = h
		u = g
		v = f
		goto d
	}
	bX = 0
	fg = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[141])))
	jF = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[149])))
	jG = m.Env.PyDict_SetItem(m, h, jE, jF)
	a = m.M
	if !(bX <= jG) {
		p = ay
		q = 0
		r = b
		s = bX
		t = h
		u = g
		v = f
		goto d
	}
	aO = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[150])))
	jI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[124])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[84])))
	jK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[151])))
	l = Fn2313(m, aO+802128, jH, jI, jJ, jK)
	a = m.M
	if l == 0 {
		p = ay
		q = 0
		r = b
		s = bX
		t = h
		u = g
		v = f
		goto d
	}
	jL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	bj = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[144])))
	fh = m.Env.PyObject_CallObject(m, jN, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = fh
	fi = 99
	if fh == 0 {
		w = fi
		o = l
		x = bj
		y = b
		z = 0
		A = h
		B = g
		C = f
		goto c
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[112])))
	P = Fn2308(m, jP)
	a = m.M
	if P == 0 {
		w = 103
		o = l
		x = bj
		y = b
		z = 0
		A = h
		B = g
		C = f
		goto c
	}
	jQ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[152])))
	jR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fk == 0 {
		goto bv
	}
	jS = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, P, fj)
	a = m.M
	bY = jS
bw:
	if bY != 0 {
		goto bx
	}
	w = 103
	o = l
	x = bj
	y = b
	z = P
	A = h
	B = g
	C = f
	goto c
bv:
	jT = m.Env.PyObject_GetAttr(m, P, fj)
	a = m.M
	bY = jT
	goto bw
bx:
	fl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fl {
		goto ah
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fm
	if fm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = h
	jU = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(jU)+8)) = bY
	jV = m.G2
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = jV + 1159
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = m.G16
	jY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[153])))
	if jW != jX {
		goto by
	}
	jZ = m.Env.PyDict_SetItem(m, b, fn, l)
	a = m.M
	fo = jZ
bz:
	fp = 0
	if fo < fp {
		Q = fi
		R = l
		S = fp
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto ai
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fr
	if fr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	bk = 119
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		b1 = bk
		goto q
	}
	bZ = 0
	fs = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[141])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[154])))
	j3 = m.Env.PyDict_SetItem(m, F, j1, j2)
	a = m.M
	if bZ <= j3 {
		goto bA
	}
	p = bk
	q = F
	r = b
	s = bZ
	t = 0
	u = g
	v = f
	goto d
by:
	j0 = m.Env.PyObject_SetItem(m, b, fn, l)
	a = m.M
	fo = j0
	goto bz
bA:
	aQ = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[124])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[84])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[156])))
	ab = Fn2313(m, aQ+802144, j4, j5, j6, j7)
	a = m.M
	if ab == 0 {
		p = bk
		q = F
		r = b
		s = bZ
		t = 0
		u = g
		v = f
		goto d
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = F
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR + 1
	if aR == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ft
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ab
	ac = Fn2309(m, ka, e+52, -2147483647)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fu {
		goto aj
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fv
	if fv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	if ac == 0 {
		G = bk
		H = ft
		goto e
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G16
	kd = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[158])))
	if kb != kc {
		goto bB
	}
	ke = m.Env.PyDict_SetItem(m, b, fw, ac)
	a = m.M
	fx = ke
bC:
	fy = 0
	if fy <= fx {
		goto bD
	}
	Q = 119
	R = ac
	S = fy
	goto g
bB:
	kf = m.Env.PyObject_SetItem(m, b, fw, ac)
	a = m.M
	fx = kf
	goto bC
bD:
	fz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[123])))
	ad = Fn2316(m, g, kh, f, b)
	a = m.M
	if ad == 0 {
		G = 19
		H = 0
		goto e
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	fB = 0
	fC = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[84])))
	kk = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[123])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, ad)
	a = m.M
	if !(fB <= kl) {
		Q = 19
		R = ad
		S = fB
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fD {
		goto al
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fE
	if fE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fF {
		goto am
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	if fG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto an
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fJ {
		goto ao
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fK
	if fK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		goto b
	}
	fL = 0
	fM = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[84])))
	kn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[159])))
	ko = m.Env.PyDict_SetItem(m, km, kn, az)
	a = m.M
	if fL <= ko {
		goto a2
	}
	fN = 1
	fO = fL
	fP = az
	goto a1
at:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw != 0 {
		goto f
	}
	kx = m.G1
	ky = m.G3
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+6011)
	a = m.M
	goto f
av:
	gs = 0
	goto aw
}
func Fn3778(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, fa, b, fb, bK, fc, fd, fe, bL, bM, Y, aw, bN, bO, bP, bQ int32
	var bR, bS, ax, ff, fg, fh, fi, ay, bT, az, bU, fj, bV, aA, fk, bW int32
	var fl, bX, bY, bZ, b0, b1, b2, b3, aB, f, C, b4, b5, aC, fm, fn int32
	var q, Z, k, fo, fp, b6, b7, fq, b8, b9, aD, D, fr, fs, aE, aa int32
	var aF, aG, ab, ac, aH, aI, ad, aJ, ft, fu, ca, cb, ae, fv, af, cc int32
	var cd, fw, ce, cf, aK, ag, cg, fx, ch, ci, aL, aM, cj, ck, cl, cm int32
	var cn, aN, r, s, fy, fz, fA, co, fB, cp, fC, cq, fD, cr, fE, cs int32
	var fF, ct, fG, fH, cu, E, cv, cw, cx, cy, fI, fJ, cz, fK, fL, aO int32
	var fM, cA, fN, fO, fP, aP, fQ, fR, fS, fT, aQ, fU, fV, cB, fW, fX int32
	var fY, fZ, f0, f1, f2, cC, f3, cD, f4, t, f5, cE, cF, cG, aR, f6 int32
	var f7, f8, l, cH, cI, f9, ga, aS, cJ, u, gb, gc, gd, cK, cL, cM int32
	var cN, ge, gf, cO, n, cP, gg, gh, gi, cQ, cR, gj, gk, cS, o, cT int32
	var gl, gm, gn, cU, cV, F, gp, gq, aT, v, cW, gr, gs, gt, cX, cY int32
	var ah, gu, gv, gw, aU, gx, gy, gz, ai, gA, gB, gC, gD, cZ, gE, gF int32
	var gG, gH, gI, c0, gJ, gK, gL, gM, G, gN, gO, aV, aW, c1, gP, gQ int32
	var gR, aX, c2, c3, aj, gS, gT, gU, H, gV, gW, gX, gY, ak, gZ, g0 int32
	var g1, g2, c4, g3, g4, g5, g6, c5, g7, g8, g9, ha, hb, I, hc, hd int32
	var aY, w, c6, he, hf, hg, c7, c8, al, hh, hi, hj, aZ, hk, hl, hm int32
	var hn, ho, am, hp, hq, hr, hs, c9, ht, hu, hv, hw, a0, hx, hy, hz int32
	var hA, hB, J, hC, hD, hE, hF, a1, e, da, hG, db, hH, hI, hJ, hK int32
	var a2, dc, dd, de, hL, hM, g, an, hN, hO, hP, hQ, df, hR, ao, dg int32
	var dh, di, hS, hT, a3, hU, hV, dj, a4, dk, dl, dm, K, hW, hX, hY int32
	var hZ, a5, dn, h0, do, h1, h2, h3, h4, a6, dp, dq, dr, h5, h6, h7 int32
	var h8, h9, ia, h, ap, ib, ic, id, ie, ds, ig, aq, dt, du, dv, ih int32
	var ii, a7, ij, ik, dw, a8, dx, dy, dz, L, il, im, in, io, a9, dA int32
	var ip, dB, iq, ir, is, it, ba, dC, dD, dE, iu, iv, iw, ix, iy, iz int32
	var bb, dF, iA, iB, dG, bc, dH, dI, dJ, N, iC, iD, iE, iF, bd, dK int32
	var iG, dL, iH, iI, iJ, iK, be, dM, dN, dO, iL, iM, iN, iO, iP, iQ int32
	var bf, dP, iR, iS, dQ, bg, dR, dS, dT, O, iT, iU, iV, iW, bh, dU int32
	var iX, dV, iY, iZ, i0, i1, bi, dW, dX, dY, i2, i3, i4, i5, i6, i7 int32
	var i, ar, i8, i9, ja, jb, dZ, jc, as, d0, d1, d2, jd, je, bj, jf int32
	var jg, d3, bk, d4, d5, d6, P, jh, ji, jj, jk, bl, d7, jl, d8, jm int32
	var jn, jo, jp, bm, d9, ea, eb, jq, jr, js, jt, Q, ju, jv, jw, jx int32
	var bn, ec, jy, ed, jz, jA, jB, jC, bo, ee, ef, eg, R, jD, jE, jF int32
	var jG, bp, eh, jH, ei, jI, jJ, jK, jL, bq, ej, ek, el, S, jM, jN int32
	var jO, jP, br, em, jQ, en, jR, jS, jT, jU, bs, eo, ep, eq, T, jV int32
	var jW, jX, jY, bt, er, jZ, es, j0, j1, j2, j3, bu, et, eu, ev, U int32
	var j4, j5, j6, j7, bv, ew, j8, j9, ex, bw, ey, ka, ez, eA, kb, kc int32
	var kd, bx, eB, eC, eD, V, ke, kf, kg, kh, by, eE, ki, eF, kj, kk int32
	var kl, km, bz, eG, eH, eI, W, kn, ko, kp, kq, bA, eJ, kr, eK, ks int32
	var kt, ku, kv, bB, eL, eM, eN, X, kw, kx, ky, kz, bC, eO, kA, eP int32
	var kB, kC, kD, kE, bD, eQ, eR, eS, bE, eT, kF, kG, kH, bF, eU, eV int32
	var p, kI, kJ, kK, bG, bH, eW, eX, c, d, eY, x, y, z, eZ, e0 int32
	var A, B, at, e1, e2, au, e3, e4, kL, e5, kM, kN, bI, e6, av, kO int32
	var e7, e8, kP, kQ, kR, kS, kT, kU, e9, bJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fj, hG, h0, ip, iG, iX, jl, jy, jH, jQ, jZ, j8, ki, kr, kA
	j = 0
	fa = m.G0
	b = fa - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	fb = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[160])))
	if bK == j {
		goto ac
	}
	if bK == l0 {
		bJ = j
		goto i
	}
	fc = m.G1
	fd = m.G6
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetString(m, fe, fc+119587)
	a = m.M
	bJ = -1
i:
	m.G0 = b + 272
	return bJ
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL + 1
ad:
	bM = m.G1
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[160]))) = l0
	Y = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[161]))) = Y
	aw = 0
	if Y != 0 {
		goto ae
	}
	c = aw
	d = 1
a:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eY == 0 {
		A = c
		B = d
		goto e
	}
	x = eY
	y = c
	z = d
f:
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eZ {
		A = y
		B = z
		goto e
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e0
	if e0 != 0 {
		A = y
		B = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	A = y
	B = z
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e1 {
		goto g
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e2
	if e2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 0 {
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e3 {
		goto h
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e4
	if e4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
h:
	kL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[160])))
	if e5 == 0 {
		goto af
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[161])))
	if A^1|base.B2i32(kN == 0) != 0 {
		av = e5
		goto ag
	}
	bI = m.G1
	Fn3790(m, bI+18995, B, bI+1905)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[160])))
	if e6 == 0 {
		goto c
	}
	av = e6
ag:
	kO = m.G1
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[160]))) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e7 {
		goto c
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e8
	if e8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
c:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[160])))
	if kU != 0 {
		goto ah
	}
	e9 = -1
ai:
	bJ = e9
	goto i
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
aj:
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[162]))) = bP
	if bP == 0 {
		c = aw
		d = 1
		goto a
	}
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[163]))) = bR
	if bR == 0 {
		c = aw
		d = 1
		goto a
	}
	bS = 0
	ax = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[160])))
	fg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[162])))
	fh = m.Env.PyObject_SetAttrString(m, ff, ax+95811, fg)
	a = m.M
	if !(bS <= fh) {
		c = bS
		d = 1
		goto a
	}
	fi = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(fi)))
	if ay&-65536 == 51314688 {
		goto ak
	}
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ay)>>(uint(bT)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az + 19000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az + 54375
	bU = b + 64
	fj = m.Env.PyOS_snprintf(m, bU, int32(200), az+72655, b+bT)
	a = m.M
	bV = 1
	aA = 0
	fk = m.Env.PyErr_WarnEx(m, aA, bU, bV)
	a = m.M
	if fk < aA {
		c = aA
		d = bV
		goto a
	}
ak:
	bW = 0
	fl = m.G1
	bX = m.Env.PyTuple_New(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[164]))) = bX
	if bX == 0 {
		c = bW
		d = 1
		goto a
	}
	bY = 0
	bZ = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, bZ+125320, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[165]))) = b0
	if b0 == 0 {
		c = bY
		d = 1
		goto a
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyUnicode_FromStringAndSize(m, b2+125320, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[166]))) = b3
	if b3 == 0 {
		c = b1
		d = 1
		goto a
	}
	aB = 0
	f = m.Env.PyBytes_FromStringAndSize(m, aB, int32(2587))
	a = m.M
	if f == aB {
		c = aB
		d = 1
		goto a
	}
	C = f + 16
	b4 = 0
	b5 = b4
	aC = b4
al:
	fm = m.G1
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm+300048+aC))))
	q = b5
	Z = fn | 65280
	k = aC + 1
am:
	if Z&1 == 0 {
		goto an
	}
	fo = m.G1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo+300048+k))))
	*(*uint8)(unsafe.Add(a, uint32(C+q))) = uint8(fp)
	b6 = 1
	ab = q + b6
	ac = k + b6
ao:
	if 2587 <= uint32(ab) {
		goto ap
	}
	if Z&512 == 0 {
		b5 = ab
		aC = ac
		goto al
	}
	q = ab
	Z = int32(uint32(Z) >> 1)
	k = ac
	goto am
ap:
	if ac != 1779 {
		goto aq
	}
	aH = 0
	aI = aH
	ad = aH
	aJ = aH
ar:
	ft = m.G1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft+299424+ad))))
	ca = fu & 63
	cb = 0
	ae = m.Env.PyUnicode_DecodeUTF8(m, C+aI, ca, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ae == cb {
		af = ae
		goto j
	}
	if uint32(aJ) < 22 {
		af = ae
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = fv
j:
	if af != 0 {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	c = 0
	d = 1
	goto a
an:
	b7 = k + 2
	fq = m.G1
	b8 = fq + 300048 + k
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	aD = b9 & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b8+1))))
	if b9 <= -1 {
		goto at
	}
	aE = b7
	aa = D
	aF = aD
l:
	aG = aa + 3
	if aG == 0 {
		goto au
	}
	base.MemoryCopy(m, C+q, C+(q-(aF+aa))+-3, aG)
au:
	ab = aG + q
	ac = aE
	goto ao
at:
	if !(base.I32_extend8_s(D) < 0) {
		aE = b7
		aa = D & 31
		aF = D<<2&384 + aD
		goto l
	}
	fr = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+300048+k+2))))
	aE = k + 3
	aa = fs
	aF = D<<7&16256 + aD
	goto l
aq:
	kI = m.G1
	kJ = m.G6
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	m.Env.PyErr_SetString(m, kK, kI+71636)
	a = m.M
	bG = 0
	bH = 1
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		c = bG
		d = bH
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		c = bG
		d = bH
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = bG
	d = bH
	goto a
av:
	aK = ce
	ag = -60
aw:
	cg = m.G1
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(cg+299984+ag+60))))
	ch = fx & 511
	ci = m.Env.PyBytes_FromStringAndSize(m, C+aK, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg+981220+ag+768))) = ci
	if ci != 0 {
		goto ax
	}
	aL = 0
	aM = 1
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		c = aL
		d = aM
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		c = aL
		d = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = aL
	d = aM
	goto a
as:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw+981220+ad+160))) = af
	ce = aI + ca
	cf = aJ + 1
	if cf != 137 {
		aI = ce
		ad = ad + 4
		aJ = cf
		goto ar
	}
	goto av
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aN = 160
az:
	r = 0
	s = 1
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy+981220+aN)))
	fA = m.Env.PyObject_Hash(m, fz)
	a = m.M
	if fA == -1 {
		c = r
		d = s
		goto a
	}
	co = aN + 4
	if co != 768 {
		aN = co
		goto az
	}
	fB = m.G1
	cp = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[167]))) = cp
	if cp == 0 {
		c = r
		d = s
		goto a
	}
	fC = m.G1
	cq = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[168]))) = cq
	if cq == 0 {
		c = r
		d = s
		goto a
	}
	fD = m.G1
	cr = m.Env.PyLong_FromLongLong(m, int64(1048576))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[169]))) = cr
	if cr == 0 {
		c = r
		d = s
		goto a
	}
	fE = m.G1
	cs = m.Env.PyLong_FromLongLong(m, int64(134217728))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[170]))) = cs
	if cs == 0 {
		c = r
		d = s
		goto a
	}
	fF = m.G1
	ct = m.Env.PyLong_FromLongLong(m, int64(4294967296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[171]))) = ct
	if ct == 0 {
		c = r
		d = s
		goto a
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto b
	}
	fH = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cu = 1
	E = m.Env.PyTuple_Pack(m, cu, b)
	a = m.M
	if E == 0 {
		goto aA
	}
	cv = m.G1
	cw = Fn3779(m, 0, cv+824096, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[172]))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		cz = cw
		goto aB
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[172])))
	cz = fJ
aB:
	if cz != 0 {
		goto aD
	}
aA:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK != 0 {
		p = cu
		goto d
	}
aD:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL != 0 {
		goto b
	}
	aO = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[172])))
	cA = Fn3779(m, fM, aO+824184, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[173]))) = cA
	if cA != 0 {
		goto aE
	}
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN != 0 {
		goto b
	}
aE:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[174])))
	if fP == 0 {
		goto aF
	}
	aP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[160])))
	fR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[175])))
	fS = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[176])))
	fT = m.Env.PyObject_SetAttr(m, fQ, fR, fS)
	a = m.M
	if fT < 0 {
		goto b
	}
aF:
	aQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aQ == 0 {
		goto b
	}
	fU = m.G1
	fV = m.Env.PyDict_GetItemString(m, aQ, fU+19000)
	a = m.M
	if fV != 0 {
		goto aG
	}
	cB = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[160])))
	fX = m.Env.PyDict_SetItemString(m, aQ, cB+19000, fW)
	a = m.M
	if fX < 0 {
		goto b
	}
aG:
	fY = Fn3780(m)
	a = m.M
	if fY < 0 {
		goto b
	}
	fZ = Fn3781(m)
	a = m.M
	if fZ < 0 {
		goto b
	}
	f0 = Fn3782(m)
	a = m.M
	if f0 < 0 {
		goto b
	}
	f1 = Fn3783(m)
	a = m.M
	if f1 < 0 {
		goto b
	}
	f2 = Fn3784(m)
	a = m.M
	if f2 < 0 {
		goto b
	}
	cC = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	cD = 1
	f4 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[178])))
	t = Fn3785(m, f4, b+64, cD)
	a = m.M
	if t != 0 {
		goto aH
	}
	c = cD
	d = 5
	goto a
ax:
	cl = ag + 4
	if cl != 0 {
		aK = aK + ch
		ag = cl
		goto aw
	}
	goto ay
d:
	c = 1
	d = p
	goto a
b:
	p = 1
	goto d
aH:
	f5 = Fn3786(m, t)
	a = m.M
	if !(0 <= f5) {
		x = t
		y = 1
		z = 5
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cG
	aR = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[181])))
	l = Fn3785(m, f8, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	cH = 6
	if l == cG {
		p = cH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	cI = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[180])))
	ga = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[179])))
	aS = ga
	cJ = 1
aI:
	u = Fn3787(m, l, aS)
	a = m.M
	if u == 0 {
		goto o
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[161])))
	gd = m.Env.PyDict_SetItem(m, gc, aS, u)
	a = m.M
	if gd < 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if cJ&1 != 0 {
		aS = f9
		cJ = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[182])))
	cO = 0
	n = Fn3785(m, gf, cO, cO)
	a = m.M
	if n != 0 {
		goto aJ
	}
	A = 1
	B = 7
	goto e
r:
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[183])))
	h = Fn3794(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ap = 54
	if h == 0 {
		c = e
		d = ap
		goto a
	}
	ib = m.G18
	if h == ib {
		goto s
	}
	ic = m.G17
	if h == ic {
		goto s
	}
	id = m.G5
	if h != id {
		goto aK
	}
s:
	ie = m.G18
	aq = h
	dt = base.B2i32(h != ie)
aL:
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if dt != 0 {
		goto u
	}
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[183])))
	a7 = Fn3794(m, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	if a7 == 0 {
		c = e
		d = ap
		goto a
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[184])))
	dw = m.Env.PyObject_HasAttrWithError(m, a7, ik)
	a = m.M
	if dw == -1 {
		c = e
		d = ap
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
v:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dz
	if dw == dz {
		goto u
	}
	L = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[184])))
	im = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[185])))
	in = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[161])))
	io = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[186])))
	a9 = Fn3793(m, L+823904, il, im, in, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	dA = 55
	if a9 == 0 {
		c = e
		d = dA
		goto a
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	dB = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[161])))
	ir = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[184])))
	is = *(*int32)(unsafe.Add(a, uint32(b)+40))
	it = m.Env.PyDict_SetItem(m, iq, ir, is)
	a = m.M
	if it < 0 {
		c = e
		d = dA
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dC {
		goto w
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dD
	if dD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aM:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[182])))
	bb = Fn3794(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	dF = 65
	if bb == 0 {
		c = e
		d = dF
		goto a
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[187])))
	dG = m.Env.PyObject_HasAttrWithError(m, bb, iB)
	a = m.M
	if dG == -1 {
		c = e
		d = dF
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dH {
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dI
	if dI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
x:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if dG == dJ {
		goto aN
	}
	N = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[188])))
	iD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[185])))
	iE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161])))
	iF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[189])))
	bd = Fn3793(m, N+823920, iC, iD, iE, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	dK = 66
	if bd == 0 {
		c = e
		d = dK
		goto a
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	dL = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[161])))
	iI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[188])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iK = m.Env.PyDict_SetItem(m, iH, iI, iJ)
	a = m.M
	if iK < 0 {
		c = e
		d = dK
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dN
	if dN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aO:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[182])))
	bf = Fn3794(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	dP = 86
	if bf == 0 {
		c = e
		d = dP
		goto a
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[190])))
	dQ = m.Env.PyObject_HasAttrWithError(m, bf, iS)
	a = m.M
	if dQ == -1 {
		c = e
		d = dP
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dR {
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dS
	if dS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	if dQ == dT {
		goto aP
	}
	O = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[191])))
	iU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[185])))
	iV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[161])))
	iW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[192])))
	bh = Fn3793(m, O+823936, iT, iU, iV, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	dU = 87
	if bh == 0 {
		c = e
		d = dU
		goto a
	}
	iX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	dV = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[161])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[191])))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i1 = m.Env.PyDict_SetItem(m, iY, iZ, i0)
	a = m.M
	if i1 < 0 {
		c = e
		d = dU
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aQ:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[193])))
	i = Fn3794(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	ar = 103
	if i == 0 {
		c = e
		d = ar
		goto a
	}
	i8 = m.G18
	if i == i8 {
		goto B
	}
	i9 = m.G17
	if i == i9 {
		goto B
	}
	ja = m.G5
	if i != ja {
		goto aR
	}
B:
	jb = m.G18
	as = i
	d0 = base.B2i32(i != jb)
aS:
	d1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if d0 != 0 {
		goto D
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[193])))
	bj = Fn3794(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	if bj == 0 {
		c = e
		d = ar
		goto a
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[194])))
	d3 = m.Env.PyObject_HasAttrWithError(m, bj, jg)
	a = m.M
	if d3 == -1 {
		c = e
		d = ar
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d4 {
		goto E
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d5
	if d5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
E:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6
	if d3 == d6 {
		goto D
	}
	P = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[195])))
	ji = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[185])))
	jj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[161])))
	jk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[196])))
	bl = Fn3793(m, P+823952, jh, ji, jj, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	d7 = 104
	if bl == 0 {
		c = e
		d = d7
		goto a
	}
	jl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	d8 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[161])))
	jn = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[195])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jp = m.Env.PyDict_SetItem(m, jm, jn, jo)
	a = m.M
	if jp < 0 {
		c = e
		d = d7
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d9 {
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ea
	if ea != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aT:
	Q = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[197])))
	jv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185])))
	jw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[198])))
	bn = Fn3793(m, Q+823968, ju, jv, jw, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	ec = 113
	if bn == 0 {
		c = e
		d = ec
		goto a
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	ed = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[161])))
	jA = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[197])))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jC = m.Env.PyDict_SetItem(m, jz, jA, jB)
	a = m.M
	if jC < 0 {
		c = e
		d = ec
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ee = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ee {
		goto G
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ef
	if ef != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
G:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	R = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	jE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	jF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[161])))
	jG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	bp = Fn3793(m, R+823984, jD, jE, jF, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	eh = 168
	if bp == eg {
		c = e
		d = eh
		goto a
	}
	jH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	ei = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[161])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[199])))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jL = m.Env.PyDict_SetItem(m, jI, jJ, jK)
	a = m.M
	if jL < 0 {
		c = e
		d = eh
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ej {
		goto H
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ek
	if ek != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	S = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[201])))
	jN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	jO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[161])))
	jP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[202])))
	br = Fn3793(m, S+824000, jM, jN, jO, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = br
	em = 179
	if br == el {
		c = e
		d = em
		goto a
	}
	jQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	en = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[161])))
	jS = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[201])))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jU = m.Env.PyDict_SetItem(m, jR, jS, jT)
	a = m.M
	if jU < 0 {
		c = e
		d = em
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eq
	T = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[203])))
	jW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[185])))
	jX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[161])))
	jY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[204])))
	bt = Fn3793(m, T+824016, jV, jW, jX, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	er = 190
	if bt == eq {
		c = e
		d = er
		goto a
	}
	jZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	es = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[161])))
	j1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[203])))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j3 = m.Env.PyDict_SetItem(m, j0, j1, j2)
	a = m.M
	if j3 < 0 {
		c = e
		d = er
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
J:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	U = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[205])))
	j5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[185])))
	j6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	j7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[206])))
	bv = Fn3793(m, U+824032, j4, j5, j6, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	ew = 201
	if bv == ev {
		c = e
		d = ew
		goto a
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	j9 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(ex)+64)) = bw
	ey = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ey {
		ez = ex
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ey + 1
	ka = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ez = ka
aU:
	eA = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[161])))
	kc = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[205])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, ez)
	a = m.M
	if kd < 0 {
		c = e
		d = ew
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
K:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eD
	V = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[208])))
	kf = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[185])))
	kg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[161])))
	kh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[209])))
	by = Fn3793(m, V+824048, ke, kf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	eE = 250
	if by == eD {
		c = e
		d = eE
		goto a
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	eF = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[161])))
	kk = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[208])))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	km = m.Env.PyDict_SetItem(m, kj, kk, kl)
	a = m.M
	if km < 0 {
		c = e
		d = eE
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	W = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[210])))
	ko = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[185])))
	kp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161])))
	kq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[211])))
	bA = Fn3793(m, W+824064, kn, ko, kp, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	eJ = 264
	if bA == eI {
		c = e
		d = eJ
		goto a
	}
	kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	eK = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[161])))
	kt = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[210])))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if kv < 0 {
		c = e
		d = eJ
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eL {
		goto M
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eM
	if eM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
M:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	X = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[212])))
	kx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[185])))
	ky = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[161])))
	kz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[213])))
	bC = Fn3793(m, X+824080, kw, kx, ky, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	eO = 284
	if bC == eN {
		c = e
		d = eO
		goto a
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	eP = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[161])))
	kC = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[212])))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kE = m.Env.PyDict_SetItem(m, kB, kC, kD)
	a = m.M
	if kE < 0 {
		c = e
		d = eO
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eQ {
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = eR
	if eR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
N:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	bE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	if bE == eS {
		goto b
	}
	eT = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[161])))
	kG = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[214])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, bE)
	a = m.M
	if kH < 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eU {
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eV
	if eV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	p = cH
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	cP = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[161])))
	gh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[182])))
	gi = m.Env.PyDict_SetItem(m, gg, gh, n)
	a = m.M
	if !(0 <= gi) {
		x = n
		y = 1
		z = 7
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto O
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[215])))
	cS = 0
	o = Fn3785(m, gk, cS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if o == 0 {
		A = 1
		B = 8
		goto e
	}
	cT = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[161])))
	gm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[215])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, o)
	a = m.M
	if !(0 <= gn) {
		x = o
		y = 1
		z = 8
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3788(m, F, b+60, b+48, b+44)
	a = m.M
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[216])))
	aT = 0
	v = Fn3785(m, gq, aT, aT)
	a = m.M
	if v == aT {
		goto Q
	}
	cW = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[161])))
	gs = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[216])))
	gt = m.Env.PyDict_SetItem(m, gr, gs, v)
	a = m.M
	if gt < 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	gu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3777(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	gv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3777(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	gw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3777(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
aV:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3788(m, G, b+44, b+48, b+60)
	a = m.M
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[183])))
	aV = 0
	aW = Fn3785(m, gO, aV, aV)
	a = m.M
	if aW == aV {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	c1 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[161])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[183])))
	gR = m.Env.PyDict_SetItem(m, gP, gQ, aW)
	a = m.M
	if gR < 0 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	gS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3777(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	gT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3777(m, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	gU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3777(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
aW:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3788(m, I, b+60, b+48, b+44)
	a = m.M
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[193])))
	aY = 0
	w = Fn3785(m, hd, aY, aY)
	a = m.M
	if w == aY {
		goto U
	}
	c6 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[161])))
	hf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[193])))
	hg = m.Env.PyDict_SetItem(m, he, hf, w)
	a = m.M
	if hg < 0 {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		goto V
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	hh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3777(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3777(m, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3777(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
aX:
	J = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	hD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[185])))
	hE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[161])))
	hF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[218])))
	a1 = Fn3793(m, J+823872, hC, hD, hE, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	e = 1
	da = 23
	if a1 == 0 {
		c = e
		d = da
		goto a
	}
	hG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	db = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[161])))
	hI = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[217])))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if hK < 0 {
		c = e
		d = da
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[216])))
	g = Fn3794(m, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	an = 42
	if g == de {
		c = e
		d = an
		goto a
	}
	hN = m.G18
	if g == hN {
		goto X
	}
	hO = m.G17
	if g == hO {
		goto X
	}
	hP = m.G5
	if g != hP {
		goto aY
	}
X:
	hQ = m.G18
	ao = g
	dg = base.B2i32(g != hQ)
aZ:
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if dg != 0 {
		goto Z
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[216])))
	a3 = Fn3794(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	if a3 == 0 {
		c = e
		d = an
		goto a
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[219])))
	dj = m.Env.PyObject_HasAttrWithError(m, a3, hV)
	a = m.M
	if dj == -1 {
		c = e
		d = an
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aa:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dm
	if dj == dm {
		goto Z
	}
	K = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[220])))
	hX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[185])))
	hY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161])))
	hZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	a5 = Fn3793(m, K+823888, hW, hX, hY, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	dn = 43
	if a5 == 0 {
		c = e
		d = dn
		goto a
	}
	h0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	do = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[161])))
	h2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[220])))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h4 = m.Env.PyDict_SetItem(m, h1, h2, h3)
	a = m.M
	if h4 < 0 {
		c = e
		d = dn
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto r
Q:
	Fn3777(m, v)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn3777(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	gx = m.G3
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn3789(m, F, gy)
	a = m.M
	if gz != 0 {
		goto a0
	}
	cZ = 10
a1:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3792(m, F, gE, gF, gG)
	a = m.M
	p = cZ
	goto d
a2:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3777(m, gH)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3777(m, gI)
	a = m.M
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3777(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	gK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3792(m, F, gK, gL, gM)
	a = m.M
	goto aV
a0:
	ai = m.G1
	Fn3790(m, ai+19000, 10, ai+1905)
	a = m.M
	Fn3791(m, F, b+56, b+52, b+40)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	gB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[216])))
	gC = m.G5
	gD = m.Env.PyDict_SetItem(m, gA, gB, gC)
	a = m.M
	if 0 <= gD {
		goto a2
	}
	cZ = 12
	goto a1
S:
	H = 0
	Fn3777(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	Fn3777(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	gV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3777(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	gW = m.G3
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = Fn3789(m, G, gX)
	a = m.M
	if gY != 0 {
		goto a3
	}
	c4 = 14
a4:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3792(m, G, g3, g4, g5)
	a = m.M
	p = c4
	goto d
a5:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3777(m, g6)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3777(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3777(m, g8)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3792(m, G, g9, ha, hb)
	a = m.M
	goto aW
a3:
	ak = m.G1
	Fn3790(m, ak+19000, 14, ak+1905)
	a = m.M
	Fn3791(m, G, b+40, b+52, b+56)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[161])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[183])))
	g1 = m.G5
	g2 = m.Env.PyDict_SetItem(m, gZ, g0, g1)
	a = m.M
	if 0 <= g2 {
		goto a5
	}
	c4 = 16
	goto a4
U:
	Fn3777(m, w)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	hk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3777(m, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	hl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3777(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	hm = m.G3
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn3789(m, I, hn)
	a = m.M
	if ho != 0 {
		goto a6
	}
	c9 = 18
a7:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3792(m, I, ht, hu, hv)
	a = m.M
	p = c9
	goto d
a8:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3777(m, hw)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3777(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	hy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3777(m, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	hz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3792(m, I, hz, hA, hB)
	a = m.M
	goto aX
a6:
	am = m.G1
	Fn3790(m, am+19000, 18, am+1905)
	a = m.M
	Fn3791(m, I, b+56, b+52, b+40)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[161])))
	hq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[193])))
	hr = m.G5
	hs = m.Env.PyDict_SetItem(m, hp, hq, hr)
	a = m.M
	if 0 <= hs {
		goto a8
	}
	c9 = 20
	goto a7
aY:
	df = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if df < 0 {
		c = e
		d = an
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = hR
	dg = base.B2i32(df == 0)
	goto aZ
Z:
	dr = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[161])))
	h6 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[220])))
	h7 = m.G5
	h8 = m.Env.PyDict_SetItem(m, h5, h6, h7)
	a = m.M
	if 0 <= h8 {
		goto r
	}
	c = e
	d = 51
	goto a
aK:
	ds = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ds < 0 {
		c = e
		d = ap
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = ig
	dt = base.B2i32(ds == 0)
	goto aL
u:
	dE = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[161])))
	iv = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[184])))
	iw = m.G5
	ix = m.Env.PyDict_SetItem(m, iu, iv, iw)
	a = m.M
	if 0 <= ix {
		goto aM
	}
	c = e
	d = 62
	goto a
aN:
	dO = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[161])))
	iM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[188])))
	iN = m.G5
	iO = m.Env.PyDict_SetItem(m, iL, iM, iN)
	a = m.M
	if 0 <= iO {
		goto aO
	}
	c = e
	d = 83
	goto a
aP:
	dY = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[161])))
	i3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[191])))
	i4 = m.G5
	i5 = m.Env.PyDict_SetItem(m, i2, i3, i4)
	a = m.M
	if 0 <= i5 {
		goto aQ
	}
	c = e
	d = 100
	goto a
aR:
	dZ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dZ < 0 {
		c = e
		d = ar
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	as = jc
	d0 = base.B2i32(dZ == 0)
	goto aS
D:
	eb = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[161])))
	jr = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[195])))
	js = m.G5
	jt = m.Env.PyDict_SetItem(m, jq, jr, js)
	a = m.M
	if 0 <= jt {
		goto aT
	}
	c = e
	d = 110
	goto a
af:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP != 0 {
		goto c
	}
	kQ = m.G1
	kR = m.G3
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	m.Env.PyErr_SetString(m, kS, kQ+18995)
	a = m.M
	goto c
ah:
	e9 = 0
	goto ai
}
func Fn6077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ho, b, cH, hp, bo, cI, bT, cJ, bU, cK, hq, hr, bV, cL, bW, cM int32
	var bp, hs, ht, hu, hv, hw, cN, bX, bY, cO, hx, cP, cQ, bZ, ab, ac int32
	var hy, hz, hA, hB, cR, cS, bq, b0, i, cT, hC, cU, cV, ar, hD, b1 int32
	var hE, cW, cX, cY, cZ, c0, d, c1, hF, b2, hG, as, c2, c3, hH, hI int32
	var hJ, c4, B, hK, hL, b3, b4, c5, c6, c7, c8, at, ad, c9, da, db int32
	var dc, dd, de, df, dg, hM, hN, dh, j, di, dj, au, hO, hP, hQ, hR int32
	var dk, dl, hS, hT, hU, hV, dm, dn, do, br, dp, hW, dq, dr, Q, hX int32
	var hY, ds, dt, du, dv, N, dw, dx, hZ, av, h0, h1, h2, h3, h4, w int32
	var dy, dz, h5, h6, dA, aw, bs, dB, dC, dD, dE, dF, b5, h7, b6, bt int32
	var dG, ae, dH, dI, c, h8, h9, ia, ib, dJ, dK, dL, ic, b7, id, ax int32
	var dM, dN, ie, ig, ih, dO, ay, dP, ii, ij, dQ, b8, dR, ik, b9, il int32
	var az, dS, dT, im, in, io, dU, dV, ip, iq, bu, ir, is, aA, ca, dW int32
	var dX, dY, cb, R, dZ, it, iu, C, iv, iw, ix, iy, iz, cc, d0, d1 int32
	var d2, d3, d4, iA, cd, iB, aB, d5, d6, iC, iD, iE, d7, d8, iF, ce int32
	var iG, aC, d9, ea, iH, iI, iJ, eb, D, iK, ec, iL, ed, iM, iN, k int32
	var ee, ef, eg, eh, l, ei, iO, iP, ej, ek, el, em, bv, iQ, en, n int32
	var cf, bw, O, u, iR, iS, eo, iT, cg, ep, ch, eq, er, ci, cj, es int32
	var et, iU, iV, iW, eu, ev, ew, ex, iX, iY, ck, cl, ey, ez, eA, eB int32
	var eC, af, aD, eD, eE, eF, eG, eH, eI, eJ, eK, cm, ag, eL, eM, eN int32
	var iZ, i0, S, eO, eP, i1, cn, i2, i3, eQ, eR, aE, aF, co, eS, eT int32
	var E, i4, eU, i5, eV, i6, i7, y, eW, eX, eY, eZ, aG, i8, i9, cp int32
	var cq, e0, e1, e2, e3, ah, e4, aH, e5, e6, e7, e8, e9, fa, fb, fc int32
	var F, ja, fd, jb, fe, jc, jd, v, ff, fg, fh, fi, cr, aI, je, jf int32
	var cs, fj, fk, fl, fm, T, jg, jh, ji, ct, cu, fn, fo, fp, fq, U int32
	var fr, fs, ai, ft, jj, V, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var cv, fE, fF, fG, W, fH, aJ, aK, fI, fJ, fK, fL, fM, jk, bx, jl int32
	var z, fN, fO, jm, jn, jo, fP, fQ, fR, jp, jq, jr, fS, G, js, fT int32
	var jt, fU, ju, jv, A, fV, fW, fX, fY, aL, jw, jx, cw, cx, fZ, f0 int32
	var f1, f2, aj, f3, aM, f4, f5, f6, f7, f8, f9, ga, gb, H, jy, gc int32
	var jz, gd, jA, jB, o, ge, gf, gg, gh, jC, cy, jD, aN, gi, gj, jE int32
	var jF, jG, gk, I, jH, gl, jI, gm, jJ, jK, J, gn, gp, gq, gr, jL int32
	var jM, cz, cA, gs, gt, gu, gv, gw, ak, aO, gx, gy, cB, gz, gA, gB int32
	var gC, X, jN, jO, jP, cC, cD, gD, gE, gF, gG, gH, Y, gI, al, gJ int32
	var jQ, Z, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, cE, gU, gV, gW int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, gX, gY, a0, a1, a2 int32
	var a3, a4, p, q, r, s, t, cF, gZ, g0, am, an, ao, ap, aq, cG int32
	var by, bz, bA, g1, a5, a6, a7, a8, a9, ba, g2, g3, bb, bc, bd, be int32
	var bf, bB, bC, bD, bE, bF, bG, bH, g4, g5, bg, aa, bh, bi, bj, bk int32
	var g6, g7, bI, bJ, bK, bL, bM, g8, g9, e, f, g, h, ha, K, L int32
	var x, P, hb, hc, hd, he, bN, hf, hg, bO, hh, hi, bl, bP, jR, jS int32
	var jT, bQ, hj, hk, bR, hl, hm, hn, bm, bn int32
	var jU, bS int64
	_, _, _, _ = hu, hD, hX, jT
	ho = m.G0
	b = ho - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cH = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hp
	jU = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jU
	if l3 == 0 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto f
	}
	if bo == 0 {
		goto K
	}
	cI = l1 + l2<<2
	switch l2 {
	case 0:
		goto a4
	case 1:
		goto L
	case 2:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp + 83677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp + 27635
	hs = m.G15
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, bp+124861, b)
	a = m.M
g:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bR == 0 {
		goto q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hl {
		goto q
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hm
	if hm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	hn = m.G1
	Fn5700(m, hn+83626, 1806, hn+3818)
	a = m.M
	bm = 0
	bn = b
h:
	m.G0 = bn + 80
	return bm
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bQ == 0 {
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hj {
		goto g
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hk
	if hk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP + 83677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP + 27635
	jR = m.G15
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, bP+124861, b+32)
	a = m.M
	goto f
a7:
	bl = ab + 2
	goto c
a8:
	bl = ab + 3
	goto c
i:
	cS = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[224])))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[225])))
	if cT < 1 {
		goto M
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if hC != 12 {
		goto M
	}
	cU = m.G1
	cV = cT + -1
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[225]))) = cV
	ar = *(*int32)(unsafe.Add(a, uint32(cU+1000052+cV<<2)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	hD = m.Env.PyObject_Init(m, ar, bq)
	a = m.M
	m.Env.PyObject_GC_Track(m, ar)
	a = m.M
	d = ar
a9:
	c1 = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[227])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[228])))
	hG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hF, b2, hG)
	a = m.M
	if as == 0 {
		goto ba
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		B = as
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c2 + 1
	B = as
N:
	hK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hL = m.G12
	if hK == hL {
		goto bb
	}
	at = B
	ad = 0
	c9 = b + 68
	da = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	db = Fn5687(m, at, c9, da)
	a = m.M
	if ad == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto O
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	if db == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = db
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dg + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	dh = 0
	j = m.Env.PyObject_VectorcallMethod(m, hN, b+64, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if j != 0 {
		goto be
	}
	e = dh
	f = b
	g = d
	h = 1810
a:
	ha = m.G1
	Fn5700(m, ha+83626, h, ha+3818)
	a = m.M
	K = e
	L = 0
	x = f
	P = g
d:
	if K == 0 {
		goto t
	}
	hb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hb {
		goto t
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hc
	if hc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	hd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hd {
		goto Q
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = he
	if he != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if bN == 0 {
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hf {
		goto u
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hg
	if hg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
u:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if bO == 0 {
		bm = L
		bn = x
		goto h
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hh {
		bm = L
		bn = x
		goto h
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hi
	if hi != 0 {
		bm = L
		bn = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bm = L
	bn = x
	goto h
R:
	cN = (2 - l2) & 3
	if cN == 0 {
		bZ = l2
		goto bf
	}
	bX = l2
	bY = b + 56 + l2<<2
	cO = cN
bg:
	hx = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hx == 0 {
		bl = bX
		goto c
	}
	cP = bX + 1
	cQ = cO + -1
	if cQ != 0 {
		bX = cP
		bY = bY + 4
		cO = cQ
		goto bg
	}
	bZ = cP
bf:
	if uint32(l2+1) < 3 {
		goto i
	}
	ab = bZ
	ac = b + 56 + bZ<<2
bh:
	hy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hy == 0 {
		bl = ab
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hz != 0 {
		goto bi
	}
	bl = ab + 1
	goto c
a4:
	hv = m.G1
	hw = Fn5903(m, l3, cI, b+64, b+56, l2, bo, hv+83677)
	a = m.M
	if hw < 0 {
		goto f
	}
	goto R
K:
	if l2 != 2 {
		goto a6
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cL {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cL + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cM {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cM + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	goto i
L:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	hq = m.G1
	hr = Fn5903(m, l3, cI, b+64, b+56, l2, bo, hq+83677)
	a = m.M
	if hr < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto R
a5:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cJ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cJ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	goto L
bi:
	hA = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if hA == 0 {
		goto a7
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hB == 0 {
		goto a8
	}
	cR = ab + 4
	if cR != 2 {
		ab = cR
		ac = ac + 16
		goto bh
	}
	goto i
M:
	b1 = 0
	hE = *(*int32)(unsafe.Add(a, uint32(bq)+152))
	cW = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, bq, b1)
	a = m.M
	if cW != 0 {
		d = cW
		goto a9
	}
	cX = 1806
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < cZ {
		e = b1
		f = b
		g = cY
		h = cX
		goto a
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ + 1
	e = b1
	f = b
	g = c0
	h = cX
	goto a
s:
	e = 0
	f = b
	g = d
	h = 1809
	goto a
ba:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bn
	}
	hH = m.G22
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, c3, hI)
	a = m.M
	if hJ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c4 = Fn5703(m, b2)
	a = m.M
	if c4 == 0 {
		goto s
	}
	B = c4
	goto N
bb:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c5 + 1
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c6 + 1
bp:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	at = b3
	ad = b4
	c9 = b + 64
	da = 2
	goto bc
be:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hO = m.G18
	if au == hO {
		goto T
	}
	hP = m.G17
	if au == hP {
		goto T
	}
	hQ = m.G5
	if au != hQ {
		goto bq
	}
T:
	hR = m.G18
	dl = base.B2i32(au == hR)
br:
	if dl != 0 {
		goto bs
	}
	c = j
j:
	h8 = m.G18
	if c == h8 {
		goto U
	}
	h9 = m.G17
	if c == h9 {
		goto U
	}
	ia = m.G5
	if c != ia {
		goto bt
	}
U:
	ib = m.G18
	dK = base.B2i32(c == ib)
bu:
	if dK != 0 {
		goto bv
	}
	dL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[227])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[230])))
	id = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b7, id)
	a = m.M
	if ax == 0 {
		goto bw
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		W = ax
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dM + 1
	W = ax
V:
	fH = m.Env.PySequence_Contains(m, W, b0)
	a = m.M
	if 0 <= fH {
		goto bx
	}
	aJ = W
	aK = 1818
W:
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fI {
		e = c
		f = b
		g = d
		h = aK
		goto a
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fJ
	if fJ != 0 {
		e = c
		f = b
		g = d
		h = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	e = c
	f = b
	g = d
	h = aK
	goto a
X:
	e = j
	f = b
	g = d
	h = 1812
	goto a
bq:
	dk = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if dk < 0 {
		goto X
	}
	dl = dk
	goto br
Y:
	g8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g8 {
		e = bI
		f = bJ
		g = bK
		h = bM
		goto a
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g9
	if g9 != 0 {
		e = bI
		f = bJ
		g = bK
		h = bM
		goto a
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	e = bI
	f = bJ
	g = bK
	h = bM
	goto a
k:
	if aa == 0 {
		goto v
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g6 {
		goto v
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g7
	if g7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	if bj == 0 {
		e = bg
		f = bh
		g = bi
		h = bk
		goto a
	}
	bI = bg
	bJ = bh
	bK = bi
	bL = bj
	bM = bk
	goto Y
Z:
	g4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g4 {
		bg = bB
		aa = bC
		bh = bD
		bi = bE
		bj = bF
		bk = bH
		goto k
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g5
	if g5 != 0 {
		bg = bB
		aa = bC
		bh = bD
		bi = bE
		bj = bF
		bk = bH
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	bg = bB
	aa = bC
	bh = bD
	bi = bE
	bj = bF
	bk = bH
	goto k
l:
	if be == 0 {
		bg = bb
		aa = bc
		bh = b
		bi = d
		bj = bd
		bk = bf
		goto k
	}
	bB = bb
	bC = bc
	bD = b
	bE = d
	bF = bd
	bG = be
	bH = bf
	goto Z
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g2 {
		bb = a5
		bc = a6
		bd = a7
		be = a8
		bf = a9
		goto l
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = g3
	if g3 != 0 {
		bb = a5
		bc = a6
		bd = a7
		be = a8
		bf = a9
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bb = a5
	bc = a6
	bd = a7
	be = a8
	bf = a9
	goto l
m:
	g1 = 0
	a5 = c
	a6 = g1
	a7 = by
	a8 = g1
	a9 = bz
	ba = bA
	goto w
aa:
	by = 0
	bz = 1819
	bA = o
	goto m
e:
	cG = 0
	if aq == cG {
		bb = am
		bc = cG
		bd = an
		be = ao
		bf = ap
		goto l
	}
	a5 = am
	a6 = cG
	a7 = an
	a8 = ao
	a9 = ap
	ba = aq
	goto w
b:
	cF = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gZ {
		am = q
		an = r
		ao = cF
		ap = s
		aq = t
		goto e
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g0
	if g0 != 0 {
		am = q
		an = r
		ao = cF
		ap = s
		aq = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	am = q
	an = r
	ao = cF
	ap = s
	aq = t
	goto e
n:
	if a0 != 0 {
		p = a0
		q = a1
		r = a2
		s = a3
		t = a4
		goto b
	}
	am = a1
	an = a2
	ao = 0
	ap = a3
	aq = a4
	goto e
x:
	gX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gX {
		a0 = aU
		a1 = aV
		a2 = aW
		a3 = aY
		a4 = aZ
		goto n
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gY
	if gY != 0 {
		a0 = aU
		a1 = aV
		a2 = aW
		a3 = aY
		a4 = aZ
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	a0 = aU
	a1 = aV
	a2 = aW
	a3 = aY
	a4 = aZ
	goto n
bs:
	hS = m.G18
	if j == hS {
		goto ab
	}
	hT = m.G17
	if j == hT {
		goto ab
	}
	hU = m.G5
	if j != hU {
		goto by
	}
ab:
	hV = m.G18
	dn = base.B2i32(j == hV)
bz:
	if dn != 0 {
		goto bA
	}
	c = j
	goto j
by:
	dm = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dm < 0 {
		goto X
	}
	dn = dm
	goto bz
bA:
	do = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[231])))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[232])))
	if dp < 1 {
		goto ac
	}
	hW = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if hW != 32 {
		goto ac
	}
	dq = m.G1
	dr = dp + -1
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[232]))) = dr
	Q = *(*int32)(unsafe.Add(a, uint32(dq+1000052+dr<<2)+uint32(_consts[233])))
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = bS
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = bS
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(Q))) = bS
	hX = m.Env.PyObject_Init(m, Q, br)
	a = m.M
	m.Env.PyObject_GC_Track(m, Q)
	a = m.M
	N = Q
bB:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = d
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dw + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dx + 1
bD:
	hZ = m.G2
	av = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[234])))
	h1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[235])))
	h2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[236])))
	h3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[237])))
	h4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[238])))
	w = Fn6046(m, h0, hZ+3041, h1, N, h2, h3, h4)
	a = m.M
	if w == 0 {
		aw = N
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h6 = m.G13
	if h5 != h6 {
		goto bE
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if dA <= 1073741823 {
		goto bF
	}
	ae = w
z:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		c = ae
		goto j
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		c = ae
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = ae
	goto j
ae:
	if 1073741823 < b6 {
		ae = bt
		goto z
	}
	dG = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		ae = bt
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ae = bt
	goto z
bE:
	dF = m.Env.PySequence_Tuple(m, w)
	a = m.M
	if dF != 0 {
		goto bG
	}
	b5 = 0
	aU = b5
	aV = j
	aW = b5
	aX = w
	aY = 1813
	aZ = b5
	goto x
bF:
	dE = dA + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = dE
	b6 = dE
	bt = w
	goto ae
y:
	bs = 1813
	dB = m.G1
	Fn5700(m, dB+35165, bs, dB+3818)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dC <= 1073741823 {
		goto bH
	}
	e = j
	f = b
	g = d
	h = bs
	goto a
ac:
	hY = *(*int32)(unsafe.Add(a, uint32(br)+152))
	ds = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, br, 0)
	a = m.M
	if ds != 0 {
		N = ds
		goto bB
	}
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		aw = dt
		goto y
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	aw = dv
	goto y
bH:
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		e = j
		f = b
		g = d
		h = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	e = j
	f = b
	g = d
	h = bs
	goto a
bG:
	h7 = *(*int32)(unsafe.Add(a, uint32(w)))
	b6 = h7
	bt = dF
	goto ae
bt:
	dJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto bu
	}
	e = c
	f = b
	g = d
	h = 1817
	goto a
o:
	if aR == 0 {
		a0 = aP
		a1 = c
		a2 = aQ
		a3 = aS
		a4 = aT
		goto n
	}
	aU = aP
	aV = c
	aW = aQ
	aX = aR
	aY = aS
	aZ = aT
	goto x
bx:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fK {
		goto af
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fL
	if fL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	fM = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[227])))
	bx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[239])))
	jl = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, jk, bx, jl)
	a = m.M
	if fH != 1 {
		goto bI
	}
	if z == 0 {
		goto bJ
	}
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fN {
		H = z
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fN + 1
	H = z
ag:
	jy = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[240])))
	jz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if gd == 0 {
		goto bK
	}
	jA = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, H, gc)
	a = m.M
	o = jA
bL:
	if o != 0 {
		goto bM
	}
	ge = 0
	p = H
	q = c
	r = ge
	s = 1819
	t = ge
	goto b
bv:
	ay = Fn5898(m, c, -1, 1)
	a = m.M
	if ay != 0 {
		goto bN
	}
	e = c
	f = b
	g = d
	h = 1823
	goto a
bw:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto ah
	}
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dN, ig)
	a = m.M
	if ih != 0 {
		goto bO
	}
	e = c
	f = b
	g = d
	h = 1818
	goto a
ah:
	dO = Fn5703(m, b7)
	a = m.M
	if dO != 0 {
		W = dO
		goto V
	}
	e = c
	f = b
	g = d
	h = 1818
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bN:
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[241])))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ai:
	b8 = m.Env.PyObject_Size(m, c)
	a = m.M
	if ay != ij {
		goto bP
	}
	if b8 == 2 {
		goto bQ
	}
	if b8 != -1 {
		goto bR
	}
	e = c
	f = b
	g = d
	h = 1824
	goto a
A:
	ja = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[240])))
	jb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if fe == 0 {
		goto bS
	}
	jc = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, F, fd)
	a = m.M
	v = jc
bT:
	if v != 0 {
		goto bU
	}
	ff = 0
	p = F
	q = c
	r = ff
	s = 1825
	t = ff
	goto b
bP:
	dY = 1829
	switch b8 + 1 {
	case 0:
		e = c
		f = b
		g = d
		h = dY
		goto a
	default:
	case 2:
		goto bV
	}
bW:
	d8 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[227])))
	ce = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[239])))
	iG = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ce, iG)
	a = m.M
	if aC == 0 {
		goto bX
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		D = aC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d9 + 1
	D = aC
aj:
	iK = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[240])))
	iL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if ed == 0 {
		goto bY
	}
	iM = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, D, ec)
	a = m.M
	k = iM
bZ:
	if k != 0 {
		goto b0
	}
	ee = 0
	p = D
	q = c
	r = ee
	s = 1834
	t = ee
	goto b
bR:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dV
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iq
	bu = 1828
	ir = m.G9
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	aA = Fn5687(m, is, b+68, -2147483647)
	a = m.M
	if aA == dV {
		e = c
		f = b
		g = d
		h = bu
		goto a
	}
	ca = 0
	Fn5735(m, aA, ca, ca, ca)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		e = c
		f = b
		g = d
		h = bu
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		e = c
		f = b
		g = d
		h = bu
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = c
	f = b
	g = d
	h = bu
	goto a
bQ:
	dR = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[227])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[239])))
	il = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, b9, il)
	a = m.M
	if az == 0 {
		goto b1
	}
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		F = az
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dS + 1
	F = az
	goto A
b1:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ak
	}
	im = m.G22
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, dT, in)
	a = m.M
	if io != 0 {
		goto b2
	}
	e = c
	f = b
	g = d
	h = 1825
	goto a
ak:
	dU = Fn5703(m, b9)
	a = m.M
	if dU != 0 {
		F = dU
		goto A
	}
	e = c
	f = b
	g = d
	h = 1825
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
B:
	i4 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[240])))
	i5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if eV == 0 {
		goto b3
	}
	i6 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, E, eU)
	a = m.M
	y = i6
b4:
	if y != 0 {
		goto b5
	}
	eW = 0
	p = E
	q = c
	r = eW
	s = 1832
	t = eW
	goto b
bV:
	cb = 0
	R = Fn5898(m, c, cb, cb)
	a = m.M
	if R == cb {
		e = c
		f = b
		g = d
		h = dY
		goto a
	}
	dZ = 1829
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[243])))
	C = m.Env.PyObject_RichCompare(m, R, iu, int32(2))
	a = m.M
	if C == 0 {
		aJ = R
		aK = dZ
		goto W
	}
	iv = m.G18
	if C == iv {
		goto al
	}
	iw = m.G17
	if C == iw {
		goto al
	}
	ix = m.G5
	if C != ix {
		goto b6
	}
al:
	iy = m.G18
	cc = base.B2i32(C == iy)
b7:
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto am
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
am:
	if cc < 0 {
		aJ = R
		aK = dZ
		goto W
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto an
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	if d3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	if cc == 0 {
		goto bW
	}
	d4 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[227])))
	cd = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[239])))
	iB = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cd, iB)
	a = m.M
	if aB == 0 {
		goto b8
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d5 {
		E = aB
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d5 + 1
	E = aB
	goto B
b6:
	iz = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cc = iz
	goto b7
b8:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto ao
	}
	iC = m.G22
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, d6, iD)
	a = m.M
	if iE != 0 {
		goto b9
	}
	e = c
	f = b
	g = d
	h = 1832
	goto a
ao:
	d7 = Fn5703(m, cd)
	a = m.M
	if d7 != 0 {
		E = d7
		goto B
	}
	e = c
	f = b
	g = d
	h = 1832
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bX:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ap
	}
	iH = m.G22
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, ea, iI)
	a = m.M
	if iJ != 0 {
		goto ca
	}
	e = c
	f = b
	g = d
	h = 1834
	goto a
ap:
	eb = Fn5703(m, ce)
	a = m.M
	if eb != 0 {
		D = eb
		goto aj
	}
	e = c
	f = b
	g = d
	h = 1834
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bY:
	iN = m.Env.PyObject_GetAttr(m, D, ec)
	a = m.M
	k = iN
	goto bZ
b0:
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ef {
		goto aq
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	if eg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	eh = 0
	l = m.Env.PyList_New(m, eh)
	a = m.M
	if l == 0 {
		by = eh
		bz = 1834
		bA = k
		goto m
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iO = m.G14
	if ei == iO {
		goto cb
	}
	iP = m.G13
	if ei != iP {
		goto cc
	}
cb:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		n = c
		cf = ej
		bw = ej
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ek + 1
	el = 0
	n = c
	cf = el
	bw = el
ar:
	O = cf
	u = 0
as:
	if bw != 0 {
		goto cd
	}
	iR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iS = m.G14
	eo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iR != iS {
		goto ce
	}
	if eo <= O {
		goto p
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(iT+O<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ep < 1073741824 {
		er = ep
		ci = cg
		goto at
	}
	cj = cg
au:
	cm = O + 1
	ag = cj
cf:
	if u == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eN + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	S = m.Env.PyObject_VectorcallMethod(m, i0, b+64, int32(-2147483646), int32(0))
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eO {
		goto av
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eP
	if eP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	if S != 0 {
		goto ch
	}
	aE = 0
	aF = ag
aw:
	co = 1834
	eS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eS {
		aP = l
		aQ = n
		aR = aE
		aS = co
		aT = k
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eT
	if eT != 0 {
		aP = l
		aQ = n
		aR = aE
		aS = co
		aT = k
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aP = l
	aQ = n
	aR = aE
	aS = co
	aT = k
	goto o
cc:
	em = 1834
	bv = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bv == 0 {
		p = l
		q = c
		r = 0
		s = em
		t = k
		goto b
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iQ)+112))
	if en == 0 {
		p = l
		q = c
		r = bv
		s = em
		t = k
		goto b
	}
	n = bv
	cf = -1
	bw = en
	goto ar
ci:
	aE = S
	aF = ag
	goto aw
cj:
	p = l
	q = c
	r = n
	s = 1834
	t = k
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	eE = Fn5687(m, aD, eD, eC)
	a = m.M
	if af == 0 {
		goto D
	}
	eF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eF {
		goto D
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eG
	if eG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	eH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	eJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
az:
	if eE != 0 {
		K = c
		L = eE
		x = b
		P = d
		goto d
	}
	e = c
	f = b
	g = d
	h = 1834
	goto a
ck:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ey {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ey + 1
cl:
	ez = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ez {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ez + 1
cm:
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		goto aA
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	eC = 2
	af = cl
	aD = ck
	eD = b + 64
	goto ax
cn:
	if u == 0 {
		goto cj
	}
	aE = 0
	aF = u
	goto aw
p:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto aB
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aB:
	if u == 0 {
		goto E
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto E
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	iX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = m.G12
	if iX == iY {
		goto ck
	}
	eC = -2147483647
	af = 0
	aD = k
	eD = b + 68
	goto ax
cd:
	es = m.T0[bw].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if es != 0 {
		cm = O
		ag = es
		goto cf
	}
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto p
	}
	iU = m.G25
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = Fn5724(m, et, iV)
	a = m.M
	if iW == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
at:
	*(*int32)(unsafe.Add(a, uint32(ci))) = er + 1
	cj = ci
	goto au
ce:
	if eo <= O {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n+16+O<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eq {
		cj = ch
		goto au
	}
	er = eq
	ci = ch
	goto at
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if !(i1 <= cn) {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = cn + 1
		i2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
		*(*int32)(unsafe.Add(a, uint32(i2+cn<<2))) = S
		O = cm
		u = ag
		goto as
	}
	i3 = m.Env.PyList_Append(m, l, S)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto aC
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eR
	if eR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	if i3 == 0 {
		O = cm
		u = ag
		goto as
	}
	goto ci
b3:
	i7 = m.Env.PyObject_GetAttr(m, E, eU)
	a = m.M
	y = i7
	goto b4
b5:
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto aD
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	eZ = 0
	aG = m.Env.PyList_New(m, eZ)
	a = m.M
	if aG == 0 {
		bB = c
		bC = eZ
		bD = b
		bE = d
		bF = 0
		bG = y
		bH = 1832
		goto Z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i9 = m.G12
	if i8 == i9 {
		goto co
	}
	ah = 0
	e4 = b + 68
	aH = y
	e5 = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	e6 = Fn5687(m, aH, e4, e5)
	a = m.M
	if ah == 0 {
		goto F
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aE:
	fb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if e6 != 0 {
		K = c
		L = e6
		x = b
		P = d
		goto d
	}
	e = c
	f = b
	g = d
	h = 1832
	goto a
co:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e0 + 1
cq:
	e1 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e1 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e1 + 1
cr:
	e2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	ah = cq
	e4 = b + 64
	aH = cp
	e5 = 2
	goto cp
bS:
	jd = m.Env.PyObject_GetAttr(m, F, fd)
	a = m.M
	v = jd
	goto bT
bU:
	fg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fg {
		goto aH
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fh
	if fh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	fi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fi {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fi + 1
cs:
	cr = 0
	aI = Fn5898(m, c, cr, cr)
	a = m.M
	if aI == 0 {
		aU = cr
		aV = c
		aW = 0
		aX = i
		aY = 1825
		aZ = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cs = m.Env.PyObject_VectorcallMethod(m, jf, b+64, int32(-2147483646), int32(0))
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fj {
		goto aI
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fk
	if fk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fl {
		goto aJ
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fm
	if fm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aJ:
	if cs == 0 {
		by = 0
		bz = 1825
		bA = v
		goto m
	}
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	if T == 0 {
		p = cs
		q = c
		r = 0
		s = 1825
		t = v
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(jg))) = cs
	jh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ji = m.G12
	if jh == ji {
		goto ct
	}
	U = 0
	fr = b + 68
	fs = -2147483647
	ai = v
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ft = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jj
	V = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[246])))
	if V == 0 {
		fE = U
		fF = T
		fG = ai
		goto cv
	}
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fu {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fu + 1
cw:
	fv = m.Env.PyObject_Vectorcall(m, ai, fr, fs, V)
	a = m.M
	if U == 0 {
		goto G
	}
	fw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fw {
		goto G
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fx
	if fx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	fC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fC {
		goto aM
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fD
	if fD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aM:
	if fv != 0 {
		K = c
		L = fv
		x = b
		P = d
		goto d
	}
	cv = 0
	fE = cv
	fF = cv
	fG = cv
cv:
	am = c
	an = fE
	ao = fF
	ap = 1825
	aq = fG
	goto e
ct:
	ct = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fn {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fn + 1
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fo {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fo + 1
cy:
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	U = cu
	fr = b + 64
	fs = 2
	ai = ct
	goto cu
bI:
	if z == 0 {
		goto cz
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fQ {
		G = z
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fQ + 1
	G = z
aO:
	js = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[240])))
	jt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fU == 0 {
		goto cA
	}
	ju = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, G, fT)
	a = m.M
	A = ju
cB:
	if A != 0 {
		goto cC
	}
	fV = 0
	p = G
	q = c
	r = fV
	s = 1822
	t = fV
	goto b
bJ:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto aP
	}
	jm = m.G22
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, fO, jn)
	a = m.M
	if jo != 0 {
		goto cD
	}
	e = c
	f = b
	g = d
	h = 1819
	goto a
aP:
	fP = Fn5703(m, bx)
	a = m.M
	if fP != 0 {
		H = fP
		goto ag
	}
	e = c
	f = b
	g = d
	h = 1819
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cz:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto aQ
	}
	jp = m.G22
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fR, jq)
	a = m.M
	if jr != 0 {
		goto cE
	}
	e = c
	f = b
	g = d
	h = 1822
	goto a
aQ:
	fS = Fn5703(m, bx)
	a = m.M
	if fS != 0 {
		G = fS
		goto aO
	}
	e = c
	f = b
	g = d
	h = 1822
	goto a
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cA:
	jv = m.Env.PyObject_GetAttr(m, G, fT)
	a = m.M
	A = jv
	goto cB
cC:
	fW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fW {
		goto aR
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fX
	if fX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aR:
	fY = 0
	aL = m.Env.PyList_New(m, fY)
	a = m.M
	if aL == 0 {
		bI = c
		bJ = b
		bK = d
		bL = A
		bM = 1822
		goto Y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jx = m.G12
	if jw == jx {
		goto cF
	}
	aj = fY
	f3 = b + 68
	aM = A
	f4 = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	f5 = Fn5687(m, aM, f3, f4)
	a = m.M
	if aj == 0 {
		goto H
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f6 {
		goto H
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f7
	if f7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto aS
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	ga = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ga {
		goto aT
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gb
	if gb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aT:
	if f5 != 0 {
		K = c
		L = f5
		x = b
		P = d
		goto d
	}
	e = c
	f = b
	g = d
	h = 1822
	goto a
cF:
	cw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fZ {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fZ + 1
cH:
	f0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < f0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = f0 + 1
cI:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f1 {
		goto aU
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aU:
	aj = cx
	f3 = b + 64
	aM = cw
	f4 = 2
	goto cG
bK:
	jB = m.Env.PyObject_GetAttr(m, H, gc)
	a = m.M
	o = jB
	goto bL
bM:
	gf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gf {
		goto aV
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gg
	if gg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	gh = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[227])))
	cy = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[239])))
	jD = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jC, cy, jD)
	a = m.M
	if aN == 0 {
		goto cJ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gi {
		I = aN
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gi + 1
	I = aN
aW:
	jH = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[247])))
	jI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if gm == 0 {
		goto cK
	}
	jJ = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, I, gl)
	a = m.M
	J = jJ
cL:
	gn = 1819
	if J != 0 {
		goto cM
	}
	gp = 0
	a5 = c
	a6 = I
	a7 = gp
	a8 = gp
	a9 = gn
	ba = o
	goto w
cJ:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto cN
	}
	jE = m.G22
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, gj, jF)
	a = m.M
	if jG == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	gk = Fn5703(m, cy)
	a = m.M
	if gk == 0 {
		goto aa
	}
	I = gk
	goto aW
cK:
	jK = m.Env.PyObject_GetAttr(m, I, gl)
	a = m.M
	J = jK
	goto cL
cM:
	gq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gq {
		goto aX
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gr
	if gr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	jL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jM = m.G12
	if jL == jM {
		goto cO
	}
	gw = b + 68
	ak = 0
	aO = J
	gx = -2147483648
cP:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	cB = Fn5687(m, aO, gw, gx)
	a = m.M
	if ak == gy {
		goto I
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gz {
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gA
	if gA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gB {
		goto aY
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gC
	if gC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	if cB != 0 {
		goto cQ
	}
	by = 0
	bz = gn
	bA = o
	goto m
cO:
	cz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = gs + 1
cR:
	gt = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gt {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = gt + 1
cS:
	gu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gu {
		goto aZ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gv
	if gv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aZ:
	gw = b + 64
	ak = cA
	aO = cz
	gx = 1
	goto cP
cQ:
	X = m.Env.PyList_New(m, int32(1))
	a = m.M
	if X == 0 {
		p = cB
		q = c
		r = 0
		s = 1819
		t = o
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(jN))) = cB
	jO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jP = m.G12
	if jO == jP {
		goto cT
	}
	gH = b + 68
	Y = 0
	gI = -2147483647
	al = o
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	gJ = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jQ
	Z = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[246])))
	if Z == 0 {
		gU = X
		gV = Y
		gW = al
		goto cV
	}
	gK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gK {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gK + 1
cW:
	gL = m.Env.PyObject_Vectorcall(m, al, gH, gI, Z)
	a = m.M
	if Y == 0 {
		goto J
	}
	gM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gM {
		goto J
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gN
	if gN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto a0
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	gQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a1:
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		goto a2
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gT
	if gT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	if gL != 0 {
		K = c
		L = gL
		x = b
		P = d
		goto d
	}
	cE = 0
	gU = cE
	gV = cE
	gW = cE
cV:
	aP = 0
	aQ = gU
	aR = gV
	aS = 1819
	aT = gW
	goto o
cT:
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gD {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gD + 1
cX:
	gE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gE {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gE + 1
cY:
	gF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gF {
		goto a3
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gG
	if gG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a3:
	gH = b + 64
	Y = cD
	gI = 2
	al = cC
	goto cU
}
func Fn7591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, gZ, b, g0, bR, bS, cV, g1, g2, Q, bi, g3, g4, g5, bj, cW int32
	var q, B, bT, g6, g7, an, bk, g8, g9, ha, cX, cY, cZ, hb, c, aC int32
	var c0, c1, c2, bU, hc, hd, C, c3, c4, he, c5, c6, c7, hf, hg, e int32
	var c8, bV, c9, da, db, hh, bW, aD, hi, dc, hj, aE, dd, hk, hl, hm int32
	var hn, bX, ho, de, df, hp, dg, hq, hr, hs, dh, R, di, bY, ht, hu int32
	var hv, dj, hw, dk, hx, g, bZ, d, hy, hz, hA, hB, hC, hD, dl, dm int32
	var dn, bl, do, aF, bm, hE, hF, hG, hH, dp, ao, dq, hI, ap, dr, ds int32
	var dt, b0, hJ, hK, aq, du, dv, hL, bn, dw, dx, hM, dy, aG, hN, b1 int32
	var S, hO, dz, b2, dA, b3, dB, hP, T, D, E, dC, hQ, hR, ar, as int32
	var dD, dE, b4, b5, dF, dG, J, U, bo, bp, o, dH, dI, dJ, dK, b6 int32
	var hS, dL, dM, dN, dO, dP, dQ, hT, aH, hU, b7, V, hV, dR, b8, bq int32
	var hW, dS, hX, b9, ca, W, K, hY, dT, hZ, h0, h1, h2, h3, cb, h4 int32
	var dU, cc, dV, h5, dW, cd, dX, h6, h7, ce, h8, cf, h9, dY, dZ, ia int32
	var d0, d1, ib, d2, ic, d3, id, ie, X, ig, L, br, d4, ih, f, d5 int32
	var d6, d7, d8, ii, ij, d9, ea, bs, eb, ik, ec, cg, ed, ee, aI, ef int32
	var il, im, in, io, ch, ci, eg, ip, iq, ir, bt, eh, cj, ei, ck, ej int32
	var ek, aJ, aK, el, em, is, p, en, eo, it, cl, Y, aL, iu, iv, iw int32
	var ep, eq, er, es, et, h, i, Z, cm, ix, iy, r, cn, iz, eu, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, bu, ev, co, ew, iL, cp int32
	var at, au, iM, iN, iO, ex, iP, iQ, cq, bv, iR, iS, iT, ey, av, ez int32
	var iU, cr, bw, iV, iW, iX, cs, eA, H, iY, bx, iZ, i0, i1, eB, N int32
	var eC, i2, i3, eD, i4, i5, ct, eE, eF, eG, eH, aM, eI, eJ, eK, eL int32
	var eM, i6, i7, aN, eN, eO, eP, cu, eQ, eR, eS, by, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, i8, i9, e2, aw, ax, bz, ay, e3, e4, ja, jb int32
	var jc, jd, je, jf, az, e5, jg, aO, F, cv, jh, e6, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, bA, I, jt, ju, e7, jv, jw, e8, e9 int32
	var fa, fb, fc, aP, fd, fe, ff, fg, jx, jy, cw, cx, fh, fi, fj, fk int32
	var fl, aQ, cy, fm, fn, fo, fp, fq, fr, fs, ft, fu, bB, bC, bD, jz int32
	var jA, jB, bE, fv, fw, fx, jC, jD, jE, cz, cA, jF, jG, jH, jI, cB int32
	var jJ, cC, fy, fz, cD, fA, fB, cE, fC, fD, fE, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, fF, fG, fH, fI, fJ, cF, fK, fL, fM, jS, fN, jT, cG int32
	var fO, jU, jV, jW, fP, fQ, fR, fS, aa, ab, ac, ad, fT, fU, fV, fW int32
	var fX, bF, bG, bH, bI, bJ, bK, fY, aR, aS, aT, aU, aV, aW, aX, aY int32
	var fZ, bL, f0, f1, f2, f3, aZ, f4, f5, a0, a1, a2, cH, f6, f7, f8 int32
	var f9, ga, gb, cI, gc, gd, ge, gf, ae, a3, gg, jX, aA, cJ, gh, gi int32
	var cK, jY, jZ, aB, gj, gk, j0, bM, gl, gm, j1, a4, a5, a6, O, gn int32
	var gp, gq, gr, gs, af, gt, gu, G, s, t, u, j, v, w, k, l int32
	var x, n, y, z, A, bN, gv, gw, bO, gx, gy, gz, gA, bP, gB, gC int32
	var gD, gE, gF, gG, gH, gI, j2, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, gJ, gK, ag, P, ah, ai, aj int32
	var ak, al, am, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bQ int32
	var gX, gY, bg, bh int32
	var j3 int64
	_, _, _, _, _ = g5, ha, in, ir, jW
	cU = 0
	gZ = m.G0
	b = gZ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	g0 = m.G1
	j3 = *(*int64)(unsafe.Add(a, uint32(g0)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j3
	if l3 == cU {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto c
	}
	if bR == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk + 73764
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk + 125320
	g8 = m.G15
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, bk+124861, b+48)
	a = m.M
c:
	gt = m.G1
	Fn7487(m, gt+73733, 81, gt+1676)
	a = m.M
	bg = 0
	bh = b
e:
	m.G0 = bh + 176
	return bg
f:
	if ah == 0 {
		goto m
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto m
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	if aj == 0 {
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gN {
		goto n
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gO
	if gO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gP {
		goto o
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gQ
	if gQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if am == 0 {
		goto p
	}
	gR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gR {
		goto p
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gS
	if gS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	if al == 0 {
		goto q
	}
	gT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gT {
		goto q
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gU
	if gU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gV {
		goto r
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gW
	if gW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if bQ == 0 {
		bg = ag
		bh = P
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gX {
		bg = ag
		bh = P
		goto e
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gY
	if gY != 0 {
		bg = ag
		bh = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bg = ag
	bh = P
	goto e
s:
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gJ {
		ag = a8
		P = a9
		ah = ba
		ai = bb
		aj = bc
		ak = bd
		al = be
		am = bf
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gK
	if gK != 0 {
		ag = a8
		P = a9
		ah = ba
		ai = bb
		aj = bc
		ak = bd
		al = be
		am = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ag = a8
	P = a9
	ah = ba
	ai = bb
	aj = bc
	ak = bd
	al = be
	am = bf
	goto f
T:
	if cL == 0 {
		ag = cM
		P = cN
		ah = cO
		ai = cP
		aj = cQ
		ak = cR
		al = cS
		am = cT
		goto f
	}
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	bb = cP
	bc = cQ
	bd = cR
	be = cS
	bf = cT
	goto s
a:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bN == 0 {
		goto t
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gv {
		goto t
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gw
	if gw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
t:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bO == 0 {
		goto u
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gx {
		goto u
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gy
	if gy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bP == 0 {
		goto w
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gB {
		goto w
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gC
	if gC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
w:
	if j == 0 {
		goto x
	}
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gD {
		goto x
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gE
	if gE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gF {
		goto y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gG
	if gG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gH {
		goto z
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gI
	if gI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	j2 = m.G1
	Fn7487(m, j2+73733, v, w)
	a = m.M
	cL = s
	cM = 0
	cN = b
	cO = t
	cP = u
	cQ = x
	cR = y
	cS = z
	cT = A
	goto T
U:
	G = 0
	s = G
	t = G
	u = G
	j = B
	v = 99
	w = gu
	k = G
	l = G
	x = G
	n = G
	y = G
	z = G
	A = G
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	cZ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[249])))
	c = Fn7481(m, an, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c != 0 {
		goto aS
	}
	gu = cZ + 1676
	goto U
aT:
	if Q == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto c
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
A:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	bT = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[250])))
	an = Fn7480(m, g7, b+128, 1)
	a = m.M
	if an != 0 {
		goto aR
	}
	gu = bT + 1676
	goto U
R:
	if l2 != 1 {
		goto aQ
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	q = bj
	goto A
S:
	g1 = m.G1
	g2 = Fn7579(m, l3, l1+l2<<2, b+128, b+104, l2, bR, g1+73764)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 < 0 {
		goto aT
	}
	if l2 != 0 {
		q = Q
		goto A
	}
	if Q != 0 {
		q = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 73764
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi + 125320
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bi+124861, b+80)
	a = m.M
	goto c
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	goto S
aS:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	if aC == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c2 + 1
aW:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	C = m.Env.PyObject_VectorcallMethod(m, hd, b+128, int32(-2147483647), bU)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto W
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	he = m.G1
	if C != 0 {
		goto aX
	}
	c5 = 0
	gn = bU
	gp = 101
	gq = he + 1676
	gr = c5
	gs = c5
aY:
	af = 0
	s = c
	t = af
	u = af
	j = gn
	v = gp
	w = gq
	k = gr
	l = gs
	x = af
	n = af
	y = af
	z = af
	A = af
	goto a
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c6 + 1
aZ:
	c7 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	e = m.Env.PyObject_VectorcallMethod(m, hg, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c8 < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
C:
	hh = m.G1
	if e != 0 {
		goto a1
	}
	bW = 0
	gn = bW
	gp = 101
	gq = hh + 1676
	gr = bW
	gs = bW
	goto aY
a0:
	bV = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	da = bV
a3:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto C
a2:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9
	goto a3
a1:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	hi = m.G1
	dc = m.Env.PyObject_Size(m, e)
	a = m.M
	if dc != -1 {
		goto a4
	}
	a4 = aD
	a5 = 102
	a6 = hi + 1676
g:
	O = 0
	s = c
	t = e
	u = O
	j = a4
	v = a5
	w = a6
	k = O
	l = O
	x = O
	n = O
	y = O
	z = O
	A = O
	goto a
a4:
	if dc < 3 {
		goto a5
	}
	hj = m.G1
	aE = m.Env.PyObject_Repr(m, q)
	a = m.M
	if aE != 0 {
		goto a6
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	hk = m.G1
	de = dd
	df = hk + 1676
a7:
	a4 = de
	a5 = 103
	a6 = df
	goto g
X:
	gg = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[254])))
	aA = m.Env.PyUnicode_Concat(m, jX, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	cJ = 103
	if aA != 0 {
		goto a8
	}
	a4 = aD
	a5 = cJ
	a6 = gg + 1676
	goto g
a5:
	hp = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < dg {
		goto a9
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = dg + 1
a9:
	hr = m.Env.PyObject_Size(m, e)
	a = m.M
	hs = m.G1
	dh = m.G5
	R = 0
	switch hr + 1 {
	case 0:
		s = c
		t = e
		u = R
		j = aD
		v = 105
		w = hs + 1676
		k = R
		l = R
		x = dh
		n = R
		y = R
		z = R
		A = R
		goto a
	default:
		g = dh
	case 3:
		goto ba
	}
bb:
	bZ = 0
	d = Fn7593(m, e, bZ, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	hy = m.G1
	if d != 0 {
		goto bc
	}
	gc = bZ
	gd = 107
	ge = hy + 1676
	gf = g
bd:
	ae = 0
	s = c
	t = e
	u = ae
	j = gc
	v = gd
	w = ge
	k = ae
	l = ae
	x = gf
	n = ae
	y = ae
	z = ae
	A = ae
	goto a
a6:
	hl = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[255])))
	hm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hn = m.G27
	if hm == hn {
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
		a3 = aE
		goto X
	}
	bX = Fn7592(m, aE, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	ho = m.G1
	if bX != 0 {
		a3 = bX
		goto X
	}
	de = aD
	df = ho + 1676
	goto a7
ba:
	di = 0
	bY = Fn7593(m, e, 1, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bY
	ht = m.G1
	hu = m.G5
	if bY == 0 {
		gc = di
		gd = 106
		ge = ht + 1676
		gf = hu
		goto bd
	}
	hv = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < dj {
		goto Y
	}
	hw = m.G5
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = dk
	if dk != 0 {
		goto Y
	}
	hx = m.G5
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
Y:
	g = bY
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hz = m.G18
	if d == hz {
		goto Z
	}
	hA = m.G17
	if d == hA {
		goto Z
	}
	hB = m.G5
	if d != hB {
		goto be
	}
Z:
	hC = m.G18
	dn = base.B2i32(d == hC)
bf:
	if dn != 0 {
		goto bg
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	do = m.G1
	aF = 109
	bm = m.Env.PyObject_Repr(m, q)
	a = m.M
	if bm != 0 {
		goto bh
	}
	a0 = bl
	a1 = aF
	a2 = do + 1676
h:
	cH = 0
	f6 = a0
	f7 = a1
	f8 = a2
	f9 = cH
	ga = cH
	gb = cH
bi:
	cI = 0
	s = c
	t = e
	u = d
	j = f6
	v = f7
	w = f8
	k = f9
	l = ga
	x = g
	n = gb
	y = cI
	z = cI
	A = cI
	goto a
be:
	hD = m.G1
	dl = 0
	dm = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dl <= dm {
		dn = dm
		goto bf
	}
	a0 = dl
	a1 = 108
	a2 = hD + 1676
	goto h
bg:
	if e != 0 {
		goto bj
	}
	dy = 101
bk:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	b1 = hN
bl:
	S = *(*int32)(unsafe.Add(a, uint32(b1)))
	if S == 0 {
		goto bm
	}
	hO = m.G5
	if S != hO {
		goto bn
	}
bm:
	dz = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if dz != 0 {
		b1 = dz
		goto bl
	}
	b2 = 0
	T = b2
	D = b2
	E = b2
bo:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
bp:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G12
	if hQ == hR {
		goto bq
	}
	J = 0
	U = c
	bo = -2147483647
	bp = b + 132
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	o = Fn7484(m, U, bp, bo)
	a = m.M
	if J == 0 {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dH {
		goto E
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dI
	if dI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	hS = m.G1
	if o == b6 {
		goto br
	}
	if D == 0 {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if T == 0 {
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto G
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	hT = m.G5
	if g == hT {
		goto bs
	}
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	b7 = hU
bt:
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	if V == 0 {
		goto bu
	}
	hV = m.G5
	if V != hV {
		goto bv
	}
bu:
	dR = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dR != 0 {
		b7 = dR
		goto bt
	}
	b8 = 0
	cp = b8
	at = b8
	au = b8
bw:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+87)))
	if iN&16 == 0 {
		goto ab
	}
	iO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if ex == 0 {
		goto ab
	}
	iP = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, o, g)
	a = m.M
	cq = iP
bx:
	if cq != 0 {
		goto by
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	iR = m.G4
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = Fn7588(m, aH, iS)
	a = m.M
	if iT != 0 {
		goto bz
	}
	e5 = 126
bA:
	Fn7590(m, aH, au, cp, at)
	a = m.M
	jg = m.G1
	aO = 0
	s = c
	t = e
	u = d
	j = bv
	v = e5
	w = jg + 1676
	k = aO
	l = aO
	x = g
	n = aO
	y = aO
	z = aO
	A = o
	goto a
bh:
	hE = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[255])))
	hF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hG = m.G27
	if hF == hG {
		ao = bm
		goto ac
	}
	hH = m.G1
	dp = Fn7592(m, bm, hE)
	a = m.M
	if dp != 0 {
		ao = dp
		goto ac
	}
	a0 = bl
	a1 = aF
	a2 = hH + 1676
	goto h
ac:
	dq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[256])))
	ap = m.Env.PyUnicode_Concat(m, hI, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	if ap == 0 {
		dr = 0
		f6 = bl
		f7 = aF
		f8 = dq + 1676
		f9 = dr
		ga = dr
		gb = ao
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ad:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	hJ = m.G3
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	aq = Fn7484(m, hK, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hL = m.G1
	if aq == 0 {
		a0 = b0
		a1 = aF
		a2 = hL + 1676
		goto h
	}
	bn = 0
	Fn7520(m, aq, bn, bn, bn)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto af
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hM = m.G1
	a0 = bn
	a1 = aF
	a2 = hM + 1676
	goto h
bj:
	dy = 0
	goto bk
bn:
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dA + 1
bB:
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dB {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dB + 1
bC:
	hP = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	D = b3
	E = hP
	goto bo
bq:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD + 1
bD:
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dE + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	b4 = 2
	b5 = b + 128
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		J = ar
		U = as
		bo = b4
		bp = b5
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	if dG != 0 {
		J = ar
		U = as
		bo = b4
		bp = b5
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = ar
	U = as
	bo = b4
	bp = b5
	goto D
ag:
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = T
	if bL == 0 {
		goto I
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f0 {
		goto I
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f1
	if f1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f2 {
		goto J
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f3
	if f3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	aZ = 0
	if E == aZ {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f4 {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f5
	if f5 != 0 {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = c
	t = e
	u = d
	j = aR
	v = aS
	w = aT
	k = aU
	l = aV
	x = g
	n = aW
	y = aX
	z = aY
	A = aZ
	goto a
i:
	fY = 0
	aR = bF
	aS = bG
	aT = bH
	aU = bI
	aV = bJ
	aW = bK
	aX = fY
	aY = fY
	goto ag
ah:
	bF = fT
	bG = fU
	bH = fV
	bI = fW
	bJ = fX
	bK = 0
	goto i
b:
	fT = aa
	fU = ab
	fV = ac
	fW = ad
	fX = 0
	goto ah
ai:
	aa = bq
	ab = 112
	ac = fS
	ad = 0
	goto b
aj:
	fR = 0
	fT = bq
	fU = b9
	fV = ca
	fW = fR
	fX = fR
	goto ah
ak:
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	jS = m.G1
	fN = 0
	jT = Fn7596(m)
	a = m.M
	if jT == fN {
		goto bF
	}
	fP = jS + 1676
bG:
	fQ = 0
	bF = fN
	bG = L
	bH = fP
	bI = fQ
	bJ = fQ
	bK = Y
	goto i
am:
	cF = 0
	aR = fF
	aS = fG
	aT = fH
	aU = cF
	aV = cF
	aW = cF
	aX = fI
	aY = fJ
	goto ag
bH:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn7590(m, Z, jO, jP, jQ)
	a = m.M
	jR = m.G1
	fF = 0
	fG = 119
	fH = jR + 1676
	fI = h
	fJ = i
	goto am
bI:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fy = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fy {
		goto an
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fz
	if fz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fA {
		goto ao
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = fB
	if fB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fC = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ap:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fE
	jK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn7590(m, Z, jK, jL, jM)
	a = m.M
	Fn7590(m, aG, D, T, E)
	a = m.M
	jN = m.G5
	cL = c
	cM = fn
	cN = b
	cO = e
	cP = d
	cQ = jN
	cR = h
	cS = i
	cT = fE
	goto T
K:
	jF = m.Env.PyThreadState_Get(m)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn7510(m, jF, jG, jH, jI)
	a = m.M
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	jJ = m.G1
	fF = cf
	fG = 122
	fH = jJ + 1676
	fI = cz
	fJ = cA
	goto am
j:
	Fn7470(m, bB)
	a = m.M
	Fn7470(m, bC)
	a = m.M
	Fn7470(m, bD)
	a = m.M
	jz = m.G3
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = Fn7588(m, Z, jA)
	a = m.M
	if jB == 0 {
		goto bH
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = fv
	if bE == fv {
		goto L
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fw {
		goto L
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fx
	if fx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
L:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn7590(m, Z, jC, jD, jE)
	a = m.M
	cz = h
	cA = i
	goto K
aq:
	bB = ft
	bC = fu
	bD = 0
	goto j
M:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jh = m.G27
	if cv != jh {
		goto bJ
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		I = h
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 + 1
	I = h
ar:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	jv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	e9 = 25
	fa = 31
	fb = 2
	fc = 7
	aP = Fn7595(m, b+128, 3, jv+jw+1, e8<<(uint(e9)%32)>>(uint(fa)%32)+int32(uint32(e8)>>(uint(fb)%32))&fc|(e7<<(uint(e9)%32)>>(uint(fa)%32)+int32(uint32(e7)>>(uint(fb)%32))&fc))
	a = m.M
	if aP != 0 {
		goto bK
	}
	bB = F
	bC = I
	bD = r
	goto j
d:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	Fn7470(m, aw)
	a = m.M
	Fn7470(m, ax)
	a = m.M
	Fn7589(m, bz, b+124, b+120, b+116)
	a = m.M
	Fn7586(m, bz, b+152, b+156, b+160)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7590(m, bz, ja, jb, jc)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	je = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn7510(m, bz, jd, je, jf)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	e5 = 128
	goto bA
at:
	aw = 0
	ax = H
	goto d
bs:
	e1 = *(*int32)(unsafe.Add(a, uint32(o)))
	i8 = m.G5
	if 1073741823 < e1 {
		e2 = i8
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e1 + 1
	i9 = m.G5
	e2 = i9
bL:
	a7 = c
	a8 = o
	a9 = b
	ba = e
	bb = d
	bc = e2
	bd = 0
	be = 0
	bf = o
	goto s
bv:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ev + 1
bM:
	co = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ew {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ew + 1
bN:
	iL = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	cp = V
	at = iL
	au = co
	goto bw
br:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	hW = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	hX = m.G67
	if dS == 0 {
		fS = hW + 1676
		goto ai
	}
	if o != 0 {
		goto bO
	}
	b9 = 112
bP:
	if o != 0 {
		goto bQ
	}
	ca = hS + 1676
bR:
	W = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	K = *(*int32)(unsafe.Add(a, uint32(hX)))
	if W == K {
		goto N
	}
	hY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hY)+84))
	if dT&67108864 == 0 {
		goto bS
	}
	hZ = Fn7585(m, W, K)
	a = m.M
	ce = hZ
au:
	if ce == 0 {
		goto aj
	}
N:
	h8 = m.G1
	Fn7487(m, h8+73733, b9, ca)
	a = m.M
	Fn7586(m, aG, b+172, b+164, b+168)
	a = m.M
	cf = 0
	h9 = m.G5
	if g != h9 {
		cz = cf
		cA = cf
		goto K
	}
	dY = 0
	dZ = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[257])))
	d0 = m.Env.PySequence_Contains(m, d, ia)
	a = m.M
	if dY <= d0 {
		goto bT
	}
	aa = 0
	ab = 114
	ac = dZ + 1676
	ad = dY
	goto b
bO:
	b9 = dy
	goto bP
bQ:
	ca = 0
	goto bR
bS:
	h0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+84))
	if -1 < h1 {
		goto k
	}
	if -1 < dT {
		goto k
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if h2&1073741824 == 0 {
		goto k
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if h3&64 == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if cb == 0 {
		goto bU
	}
	h4 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if 1 <= dU {
		goto bV
	}
	fS = h4 + 1676
	goto ai
k:
	h7 = m.Env.PyErr_GivenExceptionMatches(m, W, K)
	a = m.M
	ce = h7
	goto au
bU:
	cd = W
bW:
	if cd == 0 {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cd)+128))
	if dX != K {
		cd = dX
		goto bW
	}
	goto N
bV:
	cc = cb + 16
	dV = dU
bY:
	h5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if h5 == K {
		goto N
	}
	dW = dV + -1
	if dW != 0 {
		cc = cc + 4
		dV = dW
		goto bY
	}
	goto aj
bX:
	h6 = m.G24
	ce = base.B2i32(K == h6)
	goto au
bT:
	d1 = 0
	if d0 != 1 {
		cz = d1
		cA = d1
		goto K
	}
	ib = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[258])))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if d3 == 0 {
		goto bZ
	}
	id = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, d2)
	a = m.M
	X = id
b0:
	ig = m.G1
	L = 116
	br = 0
	if X != 0 {
		goto b1
	}
	aa = 0
	ab = L
	ac = ig + 1676
	ad = br
	goto b
bZ:
	ie = m.Env.PyObject_GetAttr(m, d, d2)
	a = m.M
	X = ie
	goto b0
b1:
	d4 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[259])))
	f = Fn7521(m, X, ih)
	a = m.M
	if f == 0 {
		d5 = 0
		bF = d5
		bG = L
		bH = d4 + 1676
		bI = br
		bJ = d5
		bK = X
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ii = m.G13
	if d8 == ii {
		goto b2
	}
	ij = m.G14
	if d8 != ij {
		goto b3
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d9 != 2 {
		aI = d9
		goto aw
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eb {
		ec = ea
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eb + 1
	ik = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ec = ik
b4:
	cg = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ed <= 1073741823 {
		ck = cg
		ej = bs
		ek = ed
		goto ax
	}
	aJ = cg
	aK = bs
ay:
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		h = aJ
		i = aK
		goto l
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	if em == 0 {
		er = f
		es = aJ
		et = aK
		goto az
	}
	h = aJ
	i = aK
l:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7587(m, Z, b+160, b+156, b+152)
	a = m.M
	cm = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[260])))
	r = Fn7483(m, iy)
	a = m.M
	if r != 0 {
		goto b5
	}
	ft = 0
	fu = cm
	goto aq
az:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	h = es
	i = et
	goto l
b3:
	is = m.G1
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p != 0 {
		goto b6
	}
	aa = f
	ab = L
	ac = is + 1676
	ad = br
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(ck))) = ek + 1
	aJ = ck
	aK = ej
	goto ay
b7:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eh {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eh + 1
b8:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= ei {
		aJ = cj
		aK = bt
		goto ay
	}
	ck = cj
	ej = bt
	ek = ei
	goto ax
aw:
	if aI < 3 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ef = m.G1
	il = m.G9
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ef+124945, b)
	a = m.M
	aa = f
	ab = L
	ac = ef + 1676
	ad = br
	goto b
b2:
	ee = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ee == 2 {
		goto b7
	}
	aI = ee
	goto aw
b9:
	io = m.G1
	ch = 0
	if !(ch <= aI) {
		aa = f
		ab = L
		ac = io + 1676
		ad = ch
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	ci = m.G1
	if aI != 0 {
		goto ca
	}
	eg = 27635
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ci + eg
	ip = m.G9
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, ci+53039, b+16)
	a = m.M
	aa = f
	ab = L
	ac = ci + 1676
	ad = ch
	goto b
ca:
	eg = 125320
	goto cb
b6:
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(it)+112))
	Y = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if Y == 0 {
		fK = 0
		goto ak
	}
	aL = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aL == 0 {
		fK = 1
		goto ak
	}
	iu = m.G1
	iv = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iw = Fn7594(m, iv)
	a = m.M
	if !(0 <= iw) {
		bF = 0
		bG = L
		bH = iu + 1676
		bI = aL
		bJ = p
		bK = Y
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		h = aL
		i = Y
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		h = aL
		i = Y
		goto l
	}
	er = p
	es = aL
	et = Y
	goto az
b5:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iz = m.G27
	if cn != iz {
		goto cc
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		F = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eu + 1
	F = i
	goto M
cc:
	iA = m.G26
	if cn != iA {
		goto cd
	}
	iB = m.G26
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
	iD = m.T0[iC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	bu = iD
aB:
	if bu != 0 {
		F = bu
		goto M
	}
	bB = 0
	bC = cm
	bD = r
	goto j
cd:
	iE = m.G10
	if cn == iE {
		iF = m.G10
		iG = *(*int32)(unsafe.Add(a, uint32(iF)+44))
		iH = m.T0[iG].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		bu = iH
		goto aB
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[255])))
	iK = m.Env.PyObject_Format(m, i, iJ)
	a = m.M
	bu = iK
	goto aB
ab:
	iQ = m.Env.PyObject_GetAttr(m, o, g)
	a = m.M
	cq = iQ
	goto bx
by:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	by = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cp
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eT
	if by == eT {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eU {
		goto O
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eV
	if eV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
O:
	if au == 0 {
		goto P
	}
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		goto P
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
P:
	eY = 0
	if at == eY {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Q:
	a7 = c
	a8 = cq
	a9 = b
	ba = e
	bb = d
	bc = g
	bd = 0
	be = eY
	bf = o
	goto s
bz:
	ey = m.G1
	Fn7487(m, ey+73733, 126, ey+1676)
	a = m.M
	Fn7586(m, aH, b+168, b+164, b+172)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ez = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ez {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ez + 1
ce:
	iU = m.G1
	cr = 0
	bw = m.Env.PyObject_Repr(m, g)
	a = m.M
	if bw == cr {
		aw = cr
		ax = cr
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[255])))
	iW = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	iX = m.G27
	if iW == iX {
		H = bw
		goto cf
	}
	cs = 0
	eA = Fn7592(m, bw, iV)
	a = m.M
	if eA == cs {
		aw = cs
		ax = cs
		goto d
	}
	H = eA
cf:
	iY = m.G1
	bx = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bx == 0 {
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[255])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	i1 = m.G27
	if i0 == i1 {
		N = bx
		goto cg
	}
	eB = Fn7592(m, bx, iZ)
	a = m.M
	if eB == 0 {
		goto at
	}
	N = eB
cg:
	eC = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	eD = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	i4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ct = 25
	eE = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eF = 31
	eG = 2
	eH = 7
	aM = Fn7595(m, b+128, 4, i4+i5+ct, eE<<(uint(ct)%32)>>(uint(eF)%32)+int32(uint32(eE)>>(uint(eG)%32))&eH|(eD<<(uint(ct)%32)>>(uint(eF)%32)+int32(uint32(eD)>>(uint(eG)%32))&eH))
	a = m.M
	if aM == 0 {
		aw = N
		ax = H
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eI {
		goto aC
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	i6 = m.G3
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	aN = Fn7484(m, i7, b+112, -2147483647)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eN {
		goto aE
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eO
	if eO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aE:
	eP = 0
	if aN == eP {
		aw = eM
		ax = eP
		goto d
	}
	cu = 0
	Fn7520(m, aN, cu, cu, av)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eQ {
		goto aF
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eR
	if eR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aF:
	aw = cu
	ax = 0
	goto d
bJ:
	ji = m.G26
	if cv != ji {
		goto ch
	}
	jj = m.G26
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+44))
	jl = m.T0[jk].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bA = jl
aG:
	if bA == 0 {
		bB = F
		bC = cm
		bD = r
		goto j
	}
	I = bA
	goto ar
ch:
	jm = m.G10
	if cv == jm {
		jn = m.G10
		jo = *(*int32)(unsafe.Add(a, uint32(jn)+44))
		jp = m.T0[jo].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bA = jp
		goto aG
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[255])))
	js = m.Env.PyObject_Format(m, h, jr)
	a = m.M
	bA = js
	goto aG
bK:
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	jx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jy = m.G12
	if jx == jy {
		goto ci
	}
	fl = -2147483647
	aQ = r
	cy = 0
	fm = b + 112
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	fn = Fn7484(m, aQ, fm, fl)
	a = m.M
	Fn7470(m, cy)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fo {
		goto aJ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fp
	if fp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aJ:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto aK
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aK:
	if fn != 0 {
		goto bI
	}
	fs = 0
	ft = fs
	fu = fs
	goto aq
ci:
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fh {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fh + 1
ck:
	fi = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fi {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fi + 1
cl:
	fj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	fl = 2
	aQ = cw
	cy = cx
	fm = b + 108
	goto cj
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fK
	cG = m.G1
	if Y != 0 {
		goto cm
	}
	fO = 27635
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + fO
	jU = m.G9
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, cG+53039, b+32)
	a = m.M
	fP = cG + 1676
	goto bG
cm:
	fO = 125320
	goto cn
a8:
	gh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gh {
		goto aM
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gi
	if gi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aM:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	jY = m.G3
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	aB = Fn7484(m, jZ, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aB
	gj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gj {
		goto aN
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gk
	if gk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j0 = m.G1
	if aB == 0 {
		a4 = cK
		a5 = cJ
		a6 = j0 + 1676
		goto g
	}
	bM = 0
	Fn7520(m, aB, bM, bM, bM)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gl {
		goto aO
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gm
	if gm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	j1 = m.G1
	a4 = bM
	a5 = cJ
	a6 = j1 + 1676
	goto g
}
func Fn10762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, iH, b, dt, du, b5, b6, dv, b7, dw, b8, dx, b9, iI, iJ, dy int32
	var bx, dz, ca, dA, iK, dB, iL, dC, cb, iM, by, iN, iO, iP, bz, dD int32
	var dE, bA, dF, dG, bB, dH, cc, cd, ce, dI, bC, dJ, cf, iQ, dK, iR int32
	var dL, J, bD, n, v, dM, ah, iS, dN, dO, dP, iT, iU, iV, bE, dQ int32
	var dR, bF, dS, dT, dU, dV, iW, cg, iX, aN, dW, dX, iY, iZ, i0, dY int32
	var A, i1, dZ, i2, d0, i3, i4, B, ai, d1, d2, i5, i6, ch, ci, d3 int32
	var d4, d5, d6, d7, aj, d8, aO, d9, t, ea, eb, ec, ed, ee, i7, i8 int32
	var ef, eg, eh, ei, ej, bG, ak, i9, ek, cj, ja, ck, bH, bI, bJ, el int32
	var e, bK, aP, em, bL, i, g, h, c, C, jb, jc, en, jd, cl, eo int32
	var cm, ep, cn, eq, co, er, es, je, jf, jg, aQ, et, eu, ev, jh, cp int32
	var ji, aR, ew, ex, jj, jk, jl, ey, D, jm, jn, aS, aT, ez, eA, cq int32
	var cr, eB, eC, ab, K, bM, bN, eD, u, eE, eF, eG, eH, cs, eI, jo int32
	var ct, jp, aU, eJ, eK, jq, jr, js, eL, w, jt, eM, ju, eN, jv, jw int32
	var ac, aV, p, eO, cu, jx, jy, jz, jA, eP, jB, eQ, jC, jD, ad, eR int32
	var jE, jF, jG, eS, eT, cv, jH, jI, jJ, L, eU, jK, jL, jM, jN, eV int32
	var jO, jP, jQ, eW, eX, eY, jR, jS, jT, cw, cx, eZ, e0, e1, e2, aW int32
	var cy, e3, e4, q, e5, e6, e7, e8, e9, fa, jU, fb, jV, fc, jW, fd int32
	var jX, jY, j, jZ, j0, j1, j2, fe, ff, fg, ae, fh, j3, cz, fi, j4 int32
	var j5, r, j6, fj, j7, fk, j8, j9, fl, fm, fn, fo, fp, fq, cA, cB int32
	var cC, bO, bP, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, d int32
	var bQ, fD, fE, fF, ka, cD, kb, aX, fG, fH, kc, kd, ke, fI, k, fJ int32
	var fK, kf, fL, kg, fM, fN, kh, fO, ki, fP, kj, kk, N, kl, aY, fQ int32
	var km, cE, kn, aZ, fR, fS, ko, kp, kq, kr, ks, fT, E, kt, fU, ku int32
	var fV, kv, kw, al, kx, fW, fX, fY, fZ, f0, f1, ky, bR, kz, f2, kA int32
	var kB, a0, kC, f3, kD, f4, f5, kE, f6, kF, kG, O, kH, f7, kI, cF int32
	var kJ, a1, f8, f9, kK, kL, kM, kN, kO, ga, F, kP, gb, kQ, gc, kR int32
	var kS, am, kT, gd, ge, gf, gg, gh, gi, kU, gj, kV, gk, kW, kX, a2 int32
	var kY, kZ, gl, gm, gn, gp, k0, cG, k1, a3, gq, gr, k2, k3, k4, k5 int32
	var k6, gs, a4, gt, k7, gu, gv, cH, cI, cJ, l, f, gw, k8, cK, k9 int32
	var a5, gx, gy, la, lb, lc, gz, af, gA, gB, gC, gD, gE, gF, ld, gG int32
	var le, gH, lf, lg, lh, li, gI, gJ, gK, lj, cL, lk, a6, gL, gM, ll int32
	var lm, ln, gN, s, o, lo, lp, lq, lr, ls, lt, lu, gO, lv, gP, lw int32
	var lx, z, gQ, ly, lz, lA, lB, lC, cM, lD, lE, lF, lG, lH, lI, gR int32
	var gS, gT, lJ, gU, lK, gV, cN, lL, lM, gW, lN, lO, lP, lQ, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, x, lR, g5, lS, g6, lT, lU, bS, G, g7 int32
	var g8, lV, g9, lW, ha, lX, lY, ag, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, lZ, hk, hl, hm, hn, cO, cP, cQ, cR, cS, bT, ho, hp, hq, cT int32
	var hr, hs, ht, hu, hv, hw, cU, cV, hx, hy, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, bU, bV, bW, bX, bY, bZ, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, P, Q, H, R, S, T, U, V, W, hI, hJ, I int32
	var c7, c8, a7, c9, da, db, dc, dd, de, df, dg, dh, hK, hL, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, b0, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, an, ao, ap, aq, ar, as, at, au, av, aw, ax, hY, hZ, bk int32
	var bl, X, bm, bn, bo, Y, bp, bq, br, bs, Z, h0, h1, h2, h3, h4 int32
	var h5, h6, b1, h7, h8, h9, ia, ib, ic, ay, az, aA, aB, aC, aD, aE int32
	var id, ie, ig, ih, ii, ij, ik, il, im, aF, aG, aH, aI, aJ, aK, bt int32
	var aL, aM, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var aa, y, b2, iB, iC, b3, iD, iE, b4, iF, iG, bu, bv int32
	var l4, l5 int64
	_, _, _ = iP, iS, iV
	bw = 0
	iH = m.G0
	b = iH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dt = m.G1
	l4 = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l5
	du = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bw {
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b5 < 0 {
		goto m
	}
	if b5 == 0 {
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
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 16351
	iS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bb
	}
	dN = ah + 6745
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	if l2 < 1 {
		goto bd
	}
	dO = 3
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	if l2 < 1 {
		goto bf
	}
	dP = ah + 27635
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dP
	iT = m.G15
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, ah+124861, b)
	a = m.M
f:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bF == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
o:
	dU = m.G1
	Fn10601(m, dU+16327, 383, dU+2275)
	a = m.M
	bu = 0
	bv = b
g:
	m.G0 = bv + 96
	return bu
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if b2 == 0 {
		goto p
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iB {
		goto p
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iC
	if iC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if b3 == 0 {
		goto q
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iD {
		goto q
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iE
	if iE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if b4 == 0 {
		bu = aa
		bv = y
		goto g
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iF {
		bu = aa
		bv = y
		goto g
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iG
	if iG != 0 {
		bu = aa
		bv = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	bu = aa
	bv = y
	goto g
bh:
	dV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[265])))
	cg = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[266])))
	iX = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cg, iX)
	a = m.M
	if aN == 0 {
		goto bi
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dW {
		A = aN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW + 1
	A = aN
W:
	i1 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[267])))
	i2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if d0 == 0 {
		goto bj
	}
	i3 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, A, dZ)
	a = m.M
	B = i3
bk:
	if B != 0 {
		goto bl
	}
	ai = 0
	cW = A
	cX = ai
	cY = ai
	cZ = ai
	c0 = 389
	c1 = ai
	c2 = ai
	c3 = ai
X:
	c4 = 0
	b0 = cW
	hM = cX
	hN = c4
	hO = cY
	hP = cZ
	hQ = c4
	hR = c0
	hS = c1
	hT = c2
	hU = c3
	hV = c4
bm:
	hW = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hW {
		goto Y
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hX
	if hX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
Y:
	a8 = hM
	a9 = hN
	ba = hO
	bb = hS
	bc = hP
	bd = hQ
	be = hR
	bf = hT
	bg = hU
	bh = 0
	bi = hV
r:
	if bg == 0 {
		bk = a8
		bl = b
		X = a9
		bm = ba
		bn = bb
		bo = bc
		Y = bd
		bp = v
		bq = be
		br = bf
		bs = bh
		Z = bi
		goto h
	}
	an = a8
	ao = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
	at = be
	au = bf
	av = bg
	aw = bh
	ax = bi
s:
	hY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hY {
		bk = an
		bl = b
		X = ao
		bm = ap
		bn = aq
		bo = ar
		Y = as
		bp = v
		bq = at
		br = au
		bs = aw
		Z = ax
		goto h
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hZ
	if hZ != 0 {
		bk = an
		bl = b
		X = ao
		bm = ap
		bn = aq
		bo = ar
		Y = as
		bp = v
		bq = at
		br = au
		bs = aw
		Z = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bk = an
	bl = b
	X = ao
	bm = ap
	bn = aq
	bo = ar
	Y = as
	bp = v
	bq = at
	br = au
	bs = aw
	Z = ax
h:
	if X == 0 {
		goto t
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h0 {
		goto t
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h1
	if h1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if Y == 0 {
		goto u
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto u
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h4 {
		goto v
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h5
	if h5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	h6 = m.G1
	Fn10601(m, h6+16327, bq, h6+2275)
	a = m.M
	ie = bk
	ig = bl
	ih = bm
	ii = bn
	ij = bo
	ik = bp
	il = br
	im = bs
bn:
	aF = ie
	aG = 0
	aH = ig
	aI = ih
	aJ = ii
	aK = ij
	bt = ik
	aL = il
	aM = im
Z:
	in = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < in {
		goto aa
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = io
	if io != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aa:
	if aF == 0 {
		goto w
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ip {
		goto w
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iq
	if iq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ir {
		goto x
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = is
	if is != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aI == 0 {
		goto y
	}
	it = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < it {
		goto y
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iu
	if iu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iv {
		goto z
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iw
	if iw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	if aL == 0 {
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ix {
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iy
	if iy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if aM == 0 {
		aa = aG
		y = aH
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iz {
		aa = aG
		y = aH
		goto e
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iA
	if iA != 0 {
		aa = aG
		y = aH
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aa = aG
	y = aH
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bh
	}
	dM = m.G1
	Fn10601(m, dM+16327, 388, dM+2275)
	a = m.M
	aa = 0
	y = b
	goto e
S:
	switch l2 + -1 {
	case 0:
		cc = bw
		cd = 0
		goto ab
	case 1:
		dG = bw
		goto ac
	case 2:
		goto bo
	default:
		goto ba
	}
m:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bz == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dD {
		goto f
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dE
	if dE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
T:
	b9 = 0
	iI = m.G1
	iJ = Fn10720(m, l3, l1+l2<<2, b+64, b9, b+80, l2, b5, iI+16351, b9)
	a = m.M
	if iJ < b9 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dy != 0 {
		ca = dy
		goto bp
	}
	bx = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dz {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dz + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	ca = bx
bp:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dA != 0 {
		cb = dA
		goto br
	}
	iK = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < dB {
		goto bs
	}
	iL = m.G5
	*(*int32)(unsafe.Add(a, uint32(iL))) = dB + 1
bs:
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dC
	cb = dC
br:
	if l2 != 0 {
		J = cb
		bD = ca
		goto i
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if iM != 0 {
		J = cb
		bD = ca
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 16351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 125320
	iN = m.G15
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_Format(m, iO, by+124861, b+32)
	a = m.M
	goto m
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dx + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	goto T
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dw {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dw + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	goto U
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	goto V
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dI {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dI + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce
	if cd != 0 {
		cf = cd
		goto bx
	}
	bC = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dJ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dJ + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	cf = bC
bx:
	if cc != 0 {
		J = cc
		bD = cf
		goto i
	}
	iQ = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < dK {
		goto bz
	}
	iR = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR))) = dK + 1
bz:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	J = dL
	bD = cf
	goto i
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dH + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	cc = dG
	cd = bB
	goto ab
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dF + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	dG = bA
	goto ac
bb:
	dN = ah + 7219
	goto bc
bd:
	dO = 1
	goto be
bf:
	dP = ah + 125320
	goto bg
d:
	id = m.G1
	Fn10601(m, id+16327, az, id+2275)
	a = m.M
	ie = ay
	ig = b
	ih = aA
	ii = aB
	ij = aC
	ik = v
	il = aD
	im = aE
	goto bn
ad:
	ic = 0
	ay = h7
	az = h8
	aA = h9
	aB = ia
	aC = ib
	aD = ic
	aE = ic
	goto d
B:
	b1 = 0
	h7 = b1
	h8 = 389
	h9 = b1
	ia = b1
	ib = b1
	goto ad
bi:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bC
	}
	iY = m.G22
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, dX, iZ)
	a = m.M
	if i0 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dY = Fn10607(m, cg)
	a = m.M
	if dY == 0 {
		goto B
	}
	A = dY
	goto W
bj:
	i4 = m.Env.PyObject_GetAttr(m, A, dZ)
	a = m.M
	B = i4
	goto bk
ae:
	bj = 0
	an = d
	ao = bj
	ap = g
	aq = h
	ar = c
	as = bj
	at = 390
	au = bj
	av = e
	aw = bj
	ax = bj
	goto s
bD:
	a8 = dj
	a9 = dk
	ba = dl
	bb = dq
	bc = dm
	bd = do
	be = dp
	bf = dn
	bg = dr
	bh = 0
	bi = ds
	goto r
af:
	if di == 0 {
		goto bD
	}
	b0 = di
	hM = dj
	hN = dk
	hO = dl
	hP = dm
	hQ = do
	hR = dp
	hS = dq
	hT = dn
	hU = dr
	hV = ds
	goto bm
C:
	hK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hK {
		goto ag
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hL
	if hL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	di = c7
	dj = c8
	dk = dg
	dl = c9
	dm = da
	dn = dd
	do = df
	dp = db
	dq = dc
	dr = de
	ds = dh
	goto af
a:
	hI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hI {
		goto ah
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hJ
	if hJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	I = 0
	if R == I {
		di = P
		dj = Q
		dk = I
		dl = S
		dm = T
		dn = I
		do = I
		dp = U
		dq = V
		dr = W
		ds = I
		goto af
	}
	c7 = P
	c8 = Q
	a7 = R
	c9 = S
	da = T
	db = U
	dc = V
	dd = I
	de = W
	df = I
	dg = I
	dh = I
	goto C
ai:
	hH = 0
	P = hH
	Q = hA
	H = hB
	R = hH
	S = hC
	T = hD
	U = hE
	V = hF
	W = hG
	goto a
aj:
	hA = d
	hB = N
	hC = hz
	hD = c
	hE = 394
	hF = k
	hG = e
	goto ai
j:
	bZ = 0
	a8 = d
	a9 = bZ
	ba = bU
	bb = bV
	bc = bW
	bd = bZ
	be = bX
	bf = bY
	bg = e
	bh = bZ
	bi = bZ
	goto r
D:
	bU = c5
	bV = k
	bW = c
	bX = c6
	bY = 0
	goto j
bl:
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto ak
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	i5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i6 = m.G12
	if i5 == i6 {
		goto bE
	}
	d7 = -2147483647
	aj = 0
	d8 = b + 68
	aO = B
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	d9 = 0
	t = Fn10598(m, aO, d8, d7, d9)
	a = m.M
	if aj == d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ec {
		goto al
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ed
	if ed != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	if t == 0 {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i7 = m.G14
	if ee == i7 {
		goto bG
	}
	i8 = m.G13
	if ee != i8 {
		goto bH
	}
bG:
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if ef <= 1073741823 {
		goto bI
	}
	e = t
	bK = 0
	aP = 0
F:
	em = b + 68
	bL = 0
	i = bL
	g = bL
	h = bL
	c = bL
	C = bK
G:
	if aP != 0 {
		goto bJ
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jc = m.G14
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jb != jc {
		goto bK
	}
	if en <= C {
		goto k
	}
	jd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(jd+C<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eo < 1073741824 {
		cn = cl
		eq = eo
		goto am
	}
	co = cl
an:
	d = co
	bQ = C + 1
bL:
	if i == 0 {
		goto H
	}
	fD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	fF = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[265])))
	cD = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[268])))
	kb = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cD, kb)
	a = m.M
	if aX == 0 {
		goto bM
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fG {
		k = aX
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fG + 1
	k = aX
ao:
	if h == 0 {
		goto I
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fJ {
		goto I
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fK
	if fK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	kf = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < fL {
		goto bN
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = fL + 1
bN:
	if g == 0 {
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto J
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	kh = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[269])))
	ki = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fP == 0 {
		goto bO
	}
	kj = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, d, fO)
	a = m.M
	N = kj
bP:
	kl = m.G5
	if N != 0 {
		goto bQ
	}
	aY = 0
	an = d
	ao = aY
	ap = kl
	aq = k
	ar = c
	as = aY
	at = 394
	au = aY
	av = e
	aw = aY
	ax = aY
	goto s
bE:
	ch = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < d3 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = d3 + 1
bR:
	d4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d4 + 1
bS:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d5 {
		goto ap
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d6
	if d6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	d7 = 2
	aj = ci
	d8 = b + 64
	aO = ch
	goto bF
aq:
	if 1073741823 < ck {
		e = bH
		bK = bI
		aP = bJ
		goto F
	}
	el = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		e = bH
		bK = bI
		aP = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = bH
	bK = bI
	aP = bJ
	goto F
bH:
	ei = 389
	ej = 0
	bG = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if bG != 0 {
		goto bT
	}
	ak = 0
	P = ak
	Q = ej
	H = t
	R = ak
	S = ak
	T = ak
	U = ei
	V = ak
	W = ak
	goto a
bI:
	eg = ef + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	eh = 0
	ck = eg
	bH = t
	bI = eh
	bJ = eh
	goto aq
bT:
	i9 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(i9)+112))
	if ek == 0 {
		cj = 0
		hA = ej
		hB = t
		hC = cj
		hD = cj
		hE = ei
		hF = cj
		hG = bG
		goto ai
	}
	ja = *(*int32)(unsafe.Add(a, uint32(t)))
	ck = ja
	bH = bG
	bI = -1
	bJ = ek
	goto aq
ar:
	cW = O
	cX = d
	cY = hy
	cZ = c
	c0 = 396
	c1 = k
	c2 = 0
	c3 = e
	goto X
as:
	c5 = hx
	c6 = 399
	goto D
K:
	bU = l
	bV = f
	bW = cU
	bX = cV
	bY = 0
	goto j
at:
	cU = c
	cV = 401
	goto K
au:
	c7 = hr
	c8 = d
	a7 = hs
	c9 = l
	da = c
	db = ht
	dc = f
	dd = 0
	de = e
	df = hu
	dg = hv
	dh = hw
	goto C
av:
	cT = 0
	hr = cT
	hs = hp
	ht = hq
	hu = cT
	hv = cT
	hw = 0
	goto au
aw:
	cU = c
	cV = 405
	goto K
ax:
	P = 0
	Q = d
	H = o
	R = s
	S = l
	T = c
	U = 405
	V = f
	W = e
	goto a
l:
	ho = 0
	hr = o
	hs = s
	ht = bT
	hu = ho
	hv = ho
	hw = gQ
	goto au
ay:
	bT = 405
	goto l
L:
	P = cO
	Q = d
	H = cP
	R = cQ
	S = l
	T = cR
	U = cS
	V = f
	W = e
	goto a
bU:
	hj = 0
	lZ = m.Env.PyDict_SetItem(m, v, ag, G)
	a = m.M
	if hj <= lZ {
		goto bV
	}
	cO = G
	cP = ag
	cQ = hj
	cR = x
	cS = 407
	goto L
az:
	cW = hb
	cX = hc
	cY = hd
	cZ = hf
	c0 = hg
	c1 = he
	c2 = hh
	c3 = hi
	goto X
k:
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	ev = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[265])))
	cp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[270])))
	ji = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jh, cp, ji)
	a = m.M
	if aR == 0 {
		goto bW
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ew {
		D = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew + 1
	D = aR
aB:
	jm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jn = m.G12
	if jm == jn {
		goto bX
	}
	ab = D
	K = 0
	bM = -2147483647
	bN = em
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	eD = 0
	u = Fn10598(m, ab, bN, bM, eD)
	a = m.M
	if K == eD {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eF
	if eF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto aC
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eH
	if eH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aC:
	cs = 0
	if u != 0 {
		goto bY
	}
	ay = i
	az = 409
	aA = g
	aB = h
	aC = c
	aD = 0
	aE = cs
	goto d
bJ:
	er = m.T0[aP].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if er != 0 {
		d = er
		bQ = C
		goto bL
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto k
	}
	je = m.G25
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = Fn10629(m, es, jf)
	a = m.M
	if jg != 0 {
		goto bZ
	}
	aQ = 0
	an = i
	ao = aQ
	ap = g
	aq = h
	ar = c
	as = aQ
	at = 389
	au = aQ
	av = e
	aw = aQ
	ax = aQ
	goto s
am:
	*(*int32)(unsafe.Add(a, uint32(cn))) = eq + 1
	co = cn
	goto an
bK:
	if en <= C {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e+16+C<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ep {
		co = cm
		goto an
	}
	cn = cm
	eq = ep
	goto am
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aD:
	h7 = i
	h8 = 409
	h9 = g
	ia = h
	ib = c
	goto ad
bW:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto b0
	}
	jj = m.G22
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, ex, jk)
	a = m.M
	if jl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ey = Fn10607(m, cp)
	a = m.M
	if ey == 0 {
		goto aD
	}
	D = ey
	goto aB
bX:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ez {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez + 1
b1:
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
b2:
	cq = 2
	cr = b + 64
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eB {
		ab = aS
		K = aT
		bM = cq
		bN = cr
		goto M
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eC
	if eC != 0 {
		ab = aS
		K = aT
		bM = cq
		bN = cr
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ab = aS
	K = aT
	bM = cq
	bN = cr
	goto M
bY:
	eI = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[265])))
	ct = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[271])))
	jp = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jo, ct, jp)
	a = m.M
	if aU == 0 {
		goto b3
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eJ {
		w = aU
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eJ + 1
	w = aU
aE:
	jt = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[272])))
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eN == 0 {
		goto b4
	}
	jv = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, n, eM)
	a = m.M
	ac = jv
b5:
	if ac != 0 {
		goto b6
	}
	hb = w
	hc = i
	hd = g
	he = h
	hf = c
	hg = 411
	hh = u
	hi = 0
	goto az
b3:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto aF
	}
	jq = m.G22
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eK, jr)
	a = m.M
	if js != 0 {
		goto b7
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = cs
	goto d
aF:
	eL = Fn10607(m, ct)
	a = m.M
	if eL != 0 {
		w = eL
		goto aE
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = cs
	goto d
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b4:
	jw = m.Env.PyObject_GetAttr(m, n, eM)
	a = m.M
	ac = jw
	goto b5
b6:
	aV = 412
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto b8
	}
	eO = 0
	fr = aV
	fs = eO
	ft = eO
b9:
	fu = fr
	fv = fs
	fw = 0
	fx = ft
ca:
	fy = fu
	fz = 0
	fA = fv
	fB = fw
	fC = fx
cb:
	c7 = w
	c8 = i
	a7 = ac
	c9 = g
	da = c
	db = fy
	dc = h
	dd = u
	de = fz
	df = fA
	dg = fB
	dh = fC
	goto C
b8:
	cu = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[273])))
	jz = m.Env.PyDict_SetItem(m, p, jy, bD)
	a = m.M
	if jz < cu {
		bO = aV
		bP = cu
		goto O
	}
	jA = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[274])))
	jB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eQ == 0 {
		goto cc
	}
	jC = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, n, eP)
	a = m.M
	ad = jC
cd:
	if ad != 0 {
		goto ce
	}
	bO = 413
	bP = cu
O:
	fr = bO
	fs = p
	ft = bP
	goto b9
cc:
	jD = m.Env.PyObject_GetAttr(m, n, eP)
	a = m.M
	ad = jD
	goto cd
ce:
	eR = 0
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[274])))
	jG = m.Env.PyDict_SetItem(m, p, jF, ad)
	a = m.M
	if eR <= jG {
		goto cf
	}
	cA = aV
	cB = eR
	cC = ad
aG:
	fy = cA
	fz = cB
	fA = p
	fB = 0
	fC = cC
	goto cb
cf:
	eS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eS {
		goto aH
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eT
	if eT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	cv = 0
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[275])))
	jJ = m.Env.PyDict_SetItem(m, p, jI, u)
	a = m.M
	if jJ < cv {
		bO = aV
		bP = cv
		goto O
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		bO = 415
		bP = cv
		goto O
	}
	eU = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[276])))
	jM = m.G17
	jN = m.Env.PyDict_SetItem(m, L, jL, jM)
	a = m.M
	if !(eU <= jN) {
		cA = 415
		cB = eU
		cC = L
		goto aG
	}
	eV = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[277])))
	jQ = m.Env.PyDict_SetItem(m, p, jP, L)
	a = m.M
	if !(eV <= jQ) {
		cA = aV
		cB = eV
		cC = L
		goto aG
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto aI
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eX
	if eX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	eY = 0
	jR = Fn10763(m, p, v)
	a = m.M
	if !(eY <= jR) {
		fu = 416
		fv = 0
		fw = p
		fx = eY
		goto ca
	}
	jS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jT = m.G12
	if jS == jT {
		goto cg
	}
	aW = w
	cy = 0
	e3 = -2147483647
	e4 = em
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	q = Fn10598(m, aW, e4, e3, p)
	a = m.M
	Fn10572(m, cy)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e5 {
		goto aJ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e6
	if e6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e7 {
		goto aK
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e8
	if e8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	e9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e9 {
		goto aL
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa
	if fa != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	if q != 0 {
		goto ci
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = 0
	goto d
cg:
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eZ {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eZ + 1
cj:
	e0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e0 + 1
ck:
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto aM
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	aW = cw
	cy = cx
	e3 = 2
	e4 = b + 64
	goto ch
ci:
	jU = m.G5
	if J == jU {
		goto cl
	}
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fb {
		r = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fb + 1
	r = J
b:
	j6 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[278])))
	j7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(j7)+76))
	if fk == 0 {
		goto cm
	}
	j8 = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, q, fj, r)
	a = m.M
	fl = j8
cn:
	fm = 0
	if fm <= fl {
		goto co
	}
	fn = 0
	a8 = i
	a9 = fn
	ba = g
	bb = h
	bc = c
	bd = fm
	be = 418
	bf = u
	bg = r
	bh = q
	bi = fn
	goto r
cl:
	jV = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[278])))
	jW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if fd == 0 {
		goto cp
	}
	jX = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, n, fc)
	a = m.M
	j = jX
cq:
	if j != 0 {
		goto cr
	}
	ay = i
	az = 418
	aA = g
	aB = h
	aC = c
	aD = u
	aE = q
	goto d
cp:
	jY = m.Env.PyObject_GetAttr(m, n, fc)
	a = m.M
	j = jY
	goto cq
cr:
	jZ = m.G18
	if j == jZ {
		goto aN
	}
	j0 = m.G17
	if j == j0 {
		goto aN
	}
	j1 = m.G5
	if j != j1 {
		goto cs
	}
aN:
	j2 = m.G18
	fg = base.B2i32(j == j2)
ct:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if fg != 0 {
		goto cu
	}
	if 1073741823 < ae {
		goto aO
	}
	fh = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	j3 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[279])))
	fi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fi {
		r = cz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fi + 1
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[279])))
	r = j5
	goto b
cs:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fe <= ff {
		fg = ff
		goto ct
	}
	bk = i
	bl = b
	X = j
	bm = g
	bn = h
	bo = c
	Y = 0
	bp = v
	bq = 418
	br = u
	bs = q
	Z = fe
	goto h
cu:
	if 1073741823 < ae {
		r = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	if ae == 1073741823 {
		r = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		r = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = j
	goto b
cm:
	j9 = m.Env.PyObject_SetAttr(m, q, fj, r)
	a = m.M
	fl = j9
	goto cn
co:
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto aP
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(fq <= 1073741823) {
		aF = i
		aG = q
		aH = b
		aI = g
		aJ = h
		aK = c
		bt = v
		aL = u
		aM = q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fq + 1
	aF = i
	aG = q
	aH = b
	aI = g
	aJ = h
	aK = c
	bt = v
	aL = u
	aM = q
	goto Z
bM:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto cv
	}
	kc = m.G22
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, fH, kd)
	a = m.M
	if ke == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fI = Fn10607(m, cD)
	a = m.M
	if fI == 0 {
		goto ae
	}
	k = fI
	goto ao
bO:
	kk = m.Env.PyObject_GetAttr(m, d, fO)
	a = m.M
	N = kk
	goto bP
bQ:
	fQ = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[265])))
	cE = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[266])))
	kn = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, km, cE, kn)
	a = m.M
	if aZ == 0 {
		goto cw
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fR {
		E = aZ
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR + 1
	E = aZ
aQ:
	kt = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[280])))
	ku = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if fV == 0 {
		goto cx
	}
	kv = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, E, fU)
	a = m.M
	al = kv
cy:
	kx = m.G5
	if al != 0 {
		goto cz
	}
	P = 0
	Q = d
	H = N
	R = E
	S = kx
	T = c
	U = 394
	V = k
	W = e
	goto a
cw:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto cA
	}
	ko = m.G22
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.G5
	kr = m.Env.PyErr_GivenExceptionMatches(m, fS, kp)
	a = m.M
	if kr == 0 {
		hz = kq
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	ks = m.G5
	fT = Fn10607(m, cE)
	a = m.M
	if fT == 0 {
		hz = ks
		goto aj
	}
	E = fT
	goto aQ
cx:
	kw = m.Env.PyObject_GetAttr(m, E, fU)
	a = m.M
	al = kw
	goto cy
cz:
	fW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fW {
		goto aR
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fX
	if fX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto aS
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fZ
	if fZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	f0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f0 {
		goto aT
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f1
	if f1 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aT:
	ky = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if N == al {
		goto cB
	}
	kz = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[269])))
	if bR == 0 {
		goto cC
	}
	kA = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, f2)
	a = m.M
	a0 = kA
cD:
	kC = m.G5
	if a0 != 0 {
		goto cE
	}
	c5 = kC
	c6 = 395
	goto D
c:
	gw = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[265])))
	cK = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[281])))
	k9 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, k8, cK, k9)
	a = m.M
	if a5 == 0 {
		goto cF
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gx {
		af = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gx + 1
	af = a5
aU:
	gA = m.Env.PyObject_IsInstance(m, f, af)
	a = m.M
	if gA != -1 {
		goto cG
	}
	hp = af
	hq = 401
	goto av
P:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	l = cI
	f = cJ
	goto c
cB:
	kE = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[282])))
	if bR == 0 {
		goto cH
	}
	kF = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, f6)
	a = m.M
	O = kF
cI:
	kH = m.G5
	if O != 0 {
		goto cJ
	}
	c5 = kH
	c6 = 396
	goto D
cC:
	kB = m.Env.PyObject_GetAttr(m, d, f2)
	a = m.M
	a0 = kB
	goto cD
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(k)))
	kD = m.G5
	if 1073741823 < f3 {
		l = kD
		f = a0
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f4
	f5 = m.G5
	if f4 == 0 {
		cH = k
		cI = f5
		cJ = a0
		goto P
	}
	l = f5
	f = a0
	goto c
cH:
	kG = m.Env.PyObject_GetAttr(m, d, f6)
	a = m.M
	O = kG
	goto cI
cJ:
	f7 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[265])))
	cF = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[266])))
	kJ = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kI, cF, kJ)
	a = m.M
	if a1 == 0 {
		goto cK
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		F = a1
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f8 + 1
	F = a1
aV:
	kP = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[280])))
	kQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if gc == 0 {
		goto cL
	}
	kR = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, F, gb)
	a = m.M
	am = kR
cM:
	kT = m.G5
	if am != 0 {
		goto cN
	}
	P = O
	Q = d
	H = F
	R = 0
	S = kT
	T = c
	U = 396
	V = k
	W = e
	goto a
cK:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cO
	}
	kK = m.G22
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.G5
	kN = m.Env.PyErr_GivenExceptionMatches(m, f9, kL)
	a = m.M
	if kN == 0 {
		hy = kM
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	kO = m.G5
	ga = Fn10607(m, cF)
	a = m.M
	if ga == 0 {
		hy = kO
		goto ar
	}
	F = ga
	goto aV
cL:
	kS = m.Env.PyObject_GetAttr(m, F, gb)
	a = m.M
	am = kS
	goto cM
cN:
	gd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gd {
		goto aW
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ge
	if ge != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	gf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gf {
		goto aX
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gg
	if gg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	gh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gh {
		goto aY
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gi
	if gi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aY:
	if O == am {
		goto cP
	}
	kU = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[282])))
	kV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if gk == 0 {
		goto cQ
	}
	kW = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, d, gj)
	a = m.M
	a2 = kW
cR:
	kY = m.G5
	if a2 != 0 {
		goto cS
	}
	bU = kY
	bV = k
	bW = c
	bX = 397
	bY = 0
	goto j
cP:
	gp = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[265])))
	cG = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[283])))
	k1 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k0, cG, k1)
	a = m.M
	if a3 == 0 {
		goto cT
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gq {
		a4 = a3
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gq + 1
	a4 = a3
aZ:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	k7 = m.G5
	if 1073741823 < gt {
		l = k7
		f = a4
		goto c
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	gv = m.G5
	if gu != 0 {
		l = gv
		f = a4
		goto c
	}
	cH = k
	cI = gv
	cJ = a4
	goto P
cQ:
	kX = m.Env.PyObject_GetAttr(m, d, gj)
	a = m.M
	a2 = kX
	goto cR
cS:
	kZ = m.G5
	gl = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if !(gl <= 1073741823) {
		l = a2
		f = k
		goto c
	}
	gm = m.G5
	gn = gl + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	if gn == 0 {
		cH = gm
		cI = a2
		cJ = k
		goto P
	}
	l = a2
	f = k
	goto c
cT:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto cU
	}
	k2 = m.G22
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.G5
	k5 = m.Env.PyErr_GivenExceptionMatches(m, gr, k3)
	a = m.M
	if k5 == 0 {
		hx = k4
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	k6 = m.G5
	gs = Fn10607(m, cG)
	a = m.M
	if gs == 0 {
		hx = k6
		goto as
	}
	a4 = gs
	goto aZ
cF:
	gy = m.Env.PyErr_Occurred(m)
	a = m.M
	if gy == 0 {
		goto cV
	}
	la = m.G22
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_GivenExceptionMatches(m, gy, lb)
	a = m.M
	if lc == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	gz = Fn10607(m, cK)
	a = m.M
	if gz == 0 {
		goto at
	}
	af = gz
	goto aU
cG:
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gB {
		goto a0
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gC
	if gC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a0:
	if gA == 0 {
		goto cW
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gD {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gD + 1
cX:
	if c == 0 {
		goto Q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto Q
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	ld = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[284])))
	le = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(le)+76))
	if gH == 0 {
		goto cY
	}
	lf = m.G18
	lg = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, n, gG, lf)
	a = m.M
	gI = lg
cZ:
	gJ = 0
	if gJ <= gI {
		x = f
		goto a1
	}
	bU = l
	bV = f
	bW = f
	bX = 403
	bY = gJ
	goto j
a1:
	lR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[285])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if g6 == 0 {
		goto c0
	}
	lT = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, d, g5)
	a = m.M
	bS = lT
c1:
	if bS != 0 {
		goto c2
	}
	cU = x
	cV = 407
	goto K
cW:
	gK = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[265])))
	cL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[286])))
	lk = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lj, cL, lk)
	a = m.M
	if a6 == 0 {
		goto c3
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gL {
		s = a6
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gL + 1
	s = a6
a2:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto c4
	}
	hp = s
	hq = 405
	goto av
cY:
	lh = m.G18
	li = m.Env.PyObject_SetAttr(m, n, gG, lh)
	a = m.M
	gI = li
	goto cZ
c3:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto c5
	}
	ll = m.G22
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, gM, lm)
	a = m.M
	if ln == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	gN = Fn10607(m, cL)
	a = m.M
	if gN == 0 {
		goto aw
	}
	s = gN
	goto a2
c4:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[269])))
	lq = m.Env.PyDict_SetItem(m, o, lp, f)
	a = m.M
	if lq < 0 {
		goto ax
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[282])))
	lt = m.Env.PyDict_SetItem(m, o, ls, l)
	a = m.M
	if lt < 0 {
		goto ax
	}
	lu = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[287])))
	lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gP == 0 {
		goto c6
	}
	lw = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, d, gO)
	a = m.M
	z = lw
c7:
	gQ = 0
	if z == gQ {
		goto ay
	}
	ly = m.G5
	if z != ly {
		goto c8
	}
	lz = m.G1
	lA = m.G15
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	m.Env.PyErr_SetString(m, lB, lz+62604)
	a = m.M
	lC = m.G5
	cO = o
	cP = lC
	cQ = s
	cR = c
	cS = 405
	goto L
c6:
	lx = m.Env.PyObject_GetAttr(m, d, gO)
	a = m.M
	z = lx
	goto c7
c8:
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	lE = m.G35
	if cM == lE {
		goto a3
	}
	if lD&536870912 != 0 {
		goto a3
	}
	lF = m.G35
	lG = m.Env.PyType_IsSubtype(m, cM, lF)
	a = m.M
	if lG == 0 {
		goto c9
	}
a3:
	lH = Fn10764(m, o, z)
	a = m.M
	gR = lH
da:
	if 0 <= gR {
		goto db
	}
	cO = o
	cP = z
	cQ = s
	cR = c
	cS = 405
	goto L
c9:
	lI = Fn10765(m, o, z)
	a = m.M
	gR = lI
	goto da
db:
	gS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gS {
		goto a4
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gT
	if gT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a4:
	lJ = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[288])))
	lK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lK)+64))
	if gV == 0 {
		goto dc
	}
	cN = 405
	lL = m.G1
	lM = m.Env.Py_EnterRecursiveCall(m, lL+12782)
	a = m.M
	if lM != 0 {
		bT = cN
		goto l
	}
	gW = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, s, gU, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gW != 0 {
		gY = gW
		goto a5
	}
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN != 0 {
		bT = cN
		goto l
	}
	lO = m.G1
	lP = m.G20
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	m.Env.PyErr_SetString(m, lQ, lO+51519)
	a = m.M
	bT = cN
	goto l
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gZ {
		goto a6
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g0
	if g0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g1 {
		goto a7
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g2
	if g2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a7:
	if c == 0 {
		goto R
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto R
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	if g4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	x = gY
	goto a1
dc:
	gX = m.Env.PyObject_Call(m, s, gU, o)
	a = m.M
	if gX == 0 {
		goto ay
	}
	gY = gX
	goto a5
c0:
	lU = m.Env.PyObject_GetAttr(m, d, g5)
	a = m.M
	bS = lU
	goto c1
c2:
	G = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if G == 0 {
		g7 = 0
		P = g7
		Q = d
		H = bS
		R = g7
		S = l
		T = x
		U = 407
		V = f
		W = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bS
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = g8 + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = x
	lV = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[289])))
	lW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if ha == 0 {
		goto de
	}
	lX = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, d, g9)
	a = m.M
	ag = lX
df:
	if ag != 0 {
		goto bU
	}
	hb = G
	hc = d
	hd = l
	he = f
	hf = x
	hg = 407
	hh = 0
	hi = e
	goto az
de:
	lY = m.Env.PyObject_GetAttr(m, d, g9)
	a = m.M
	ag = lY
	goto df
bV:
	hk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hk {
		goto a8
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hl
	if hl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a8:
	hm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hm {
		i = d
		g = l
		h = f
		c = x
		C = bQ
		goto G
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hn
	if hn != 0 {
		i = d
		g = l
		h = f
		c = x
		C = bQ
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = d
	g = l
	h = f
	c = x
	C = bQ
	goto G
}
func Fn10770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a7, b, a8, H, I, P, J, a9, ba, l, z, bb, bc, bd, A int32
	var Q, j, R, be, K, bf, r, S, B, bg, bh, bi, T, U, V, bj int32
	var bk, bl, W, X, h, bm, Y, bn, Z, bo, bp, i, aa, ab, ac, bq int32
	var br, L, N, ad, ae, af, ag, s, p, ah, ai, aj, c, ak, al, am int32
	var an, bs, bt, bu, bv, ao, ap, n, aq, bw, bx, by, ar, as, at, bz int32
	var au, bA, av, bB, bC, o, e, aw, ax, ay, az, k, bD, bE, bF, aA int32
	var aB, q, aC, aD, t, aE, aF, bG, bH, g, aG, aH, aI, aJ, aK, aL int32
	var aM, bI, bJ, aN, bK, bL, bM, bN, C, D, aO, aP, u, E, aQ, aR int32
	var aS, aT, aU, aV, v, F, w, x, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var f, a4, d, G, a5, a6, y int32
	var bO int64
	_, _, _ = bd, bi, bN
	O = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	a8 = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	if l3 == O {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 16306
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 125320
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, B+124861, b+16)
	a = m.M
c:
	X = m.G1
	Fn10601(m, X+16282, 468, X+2275)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		y = d
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		y = d
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		y = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = d
	goto d
a:
	a4 = m.G1
	Fn10601(m, a4+16282, f, a4+2275)
	a = m.M
	d = 0
	goto b
e:
	bm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[291])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if Z == 0 {
		goto F
	}
	bo = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	i = bo
G:
	if i != 0 {
		goto H
	}
	aa = 0
	v = aa
	F = h
	w = aa
	x = 491
I:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if v == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if w == 0 {
		f = x
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		f = x
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		f = x
		goto a
	}
	a2 = w
	a3 = x
J:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	f = a3
	goto a
K:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto l
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, V, bk)
	a = m.M
	if bl != 0 {
		goto L
	}
	f = 491
	goto a
M:
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
g:
	R = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[265])))
	K = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[266])))
	bf = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, be, K, bf)
	a = m.M
	if r == 0 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		h = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	h = r
	goto e
i:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	j = A
	goto g
j:
	J = 0
	a9 = m.G1
	ba = Fn10720(m, l3, l1+l2<<2, b+72, J, b+68, l2, H, a9+16306, J)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba < J {
		goto M
	}
	if l2 != 0 {
		j = l
		goto g
	}
	if l != 0 {
		j = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 16306
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, z+124861, b+48)
	a = m.M
	goto c
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto j
l:
	W = Fn10607(m, K)
	a = m.M
	if W != 0 {
		h = W
		goto e
	}
	f = 491
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
F:
	bp = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	i = bp
	goto G
H:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G12
	if bq == br {
		goto P
	}
	s = i
	p = 0
	ah = b + 76
	ai = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	aj = 0
	c = Fn10598(m, s, ah, ai, aj)
	a = m.M
	if p == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if c != 0 {
		goto R
	}
	f = 491
	goto a
P:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	s = L
	p = N
	ah = b + 72
	ai = 2
	goto Q
R:
	bs = m.G18
	if c == bs {
		goto p
	}
	bt = m.G17
	if c == bt {
		goto p
	}
	bu = m.G5
	if c != bu {
		goto U
	}
p:
	bv = m.G18
	ap = base.B2i32(c == bv)
V:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 0 {
		goto W
	}
	if 1073741823 < n {
		goto q
	}
	aq = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[292])))
	by = m.Env.PyObject_HasAttrWithError(m, j, bx)
	a = m.M
	switch by + 1 {
	case 0:
		f = 492
		goto a
	case 1:
		goto X
	default:
	}
	ar = m.G17
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		d = ar
		goto b
	}
	at = m.G17
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	d = at
	goto b
r:
	v = e
	F = e
	w = aU
	x = aV
	goto I
s:
	aU = 0
	aV = aT
	goto r
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	aS = 493
	if e == 0 {
		f = aS
		goto a
	}
	aT = aS
	goto s
v:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	if u == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto b
w:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		f = D
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP == 0 {
		a2 = C
		a3 = D
		goto J
	}
	f = D
	goto a
U:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto V
	}
	C = c
	D = 491
	goto w
X:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[293])))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if av == 0 {
		goto Y
	}
	bB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	o = bB
Z:
	if o != 0 {
		goto aa
	}
	f = 493
	goto a
W:
	if 1073741823 < n {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
Y:
	bC = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	o = bC
	goto Z
aa:
	e = m.Env.PySet_New(m, o)
	a = m.M
	if e == 0 {
		E = o
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
ab:
	az = 493
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		aT = az
		goto s
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[294])))
	bF = m.Env.PyObject_GetOptionalAttr(m, j, bE, b+72)
	a = m.M
	if bF != 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ad:
	q = k
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	t = m.Env.PySet_New(m, q)
	a = m.M
	if t == 0 {
		aU = q
		aV = az
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bH, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if g != 0 {
		goto af
	}
	f = 493
	goto a
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		E = k
		goto t
	}
	q = aB
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = m.G47
	if aM == bI {
		goto v
	}
	bJ = m.G5
	if g == bJ {
		goto v
	}
	aN = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 51379
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, aN+27530, b)
	a = m.M
	C = g
	D = 493
	goto w
}
