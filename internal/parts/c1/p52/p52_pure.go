//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p51"
	"unsafe"
)

func Fn1128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, iN, b, iO, bT, bU, c0, bV, iP, iQ, ae, bf, iR, iS, iT, bg int32
	var c1, an, aF, c2, c3, iU, bW, iV, aG, c4, bh, iW, iX, iY, c5, c6 int32
	var c7, iZ, i0, i1, c8, bX, c9, R, i2, i3, bi, bY, da, db, dc, dd int32
	var ao, aH, de, df, dg, c, dh, di, dj, dk, dl, bZ, b0, aI, dm, d int32
	var e, i4, i5, i6, i7, dn, do, dp, bj, i, dq, i8, dr, i9, ja, jb int32
	var jc, aJ, b1, ds, dt, jd, du, je, jf, jg, jh, ji, dv, jj, dw, jk int32
	var aK, dx, jl, dy, bk, dz, dA, dB, jm, dC, jn, dD, jo, jp, t, dE int32
	var jq, b2, jr, aL, dF, dG, js, jt, ju, dH, G, jv, dI, jw, dJ, jx int32
	var jy, B, dK, dL, dM, jz, jA, bl, b3, dN, dO, dP, dQ, ap, aM, dR int32
	var dS, jB, jC, C, dT, dU, dV, dW, b4, jD, jE, dX, bm, dY, jF, dZ int32
	var jG, jH, jI, b5, bn, d0, d1, d2, d3, d4, d5, d6, jJ, b6, jK, aN int32
	var d7, d8, jL, jM, jN, b7, b8, S, jO, b9, af, jP, d9, ca, ea, cb int32
	var eb, jQ, ag, u, v, ec, ed, jR, cc, jS, aO, ee, ef, jT, jU, jV int32
	var eg, cd, eh, T, jW, jX, bo, bp, ei, ej, ek, el, em, aP, aq, en int32
	var n, eo, ep, eq, er, aQ, U, es, jY, jZ, et, eu, bq, ev, j0, ew int32
	var ce, ex, ey, aR, j1, j2, j3, j4, cf, ez, eA, j5, j6, j7, aS, eB int32
	var cg, eC, ch, eD, eE, y, eF, eG, ci, j8, cj, ar, eH, eI, eJ, eK int32
	var eL, j9, eM, eN, ka, kb, kc, kd, ke, eO, eP, w, eQ, eR, aT, eS int32
	var eT, kf, kg, eU, br, eV, kh, eW, ki, kj, kk, ck, bs, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, f, x, z, j, bt, e6, e7, e8, e9, bu int32
	var fa, fb, bv, fc, fd, V, cl, fe, as, ff, at, fg, H, g, fh, kl int32
	var cm, km, aU, fi, fj, kn, ko, kp, fk, I, kq, fl, kr, fm, ks, kt int32
	var k, fn, fo, ku, kv, kw, kx, fp, ky, fq, cn, fr, co, cp, fs, ft int32
	var cq, fu, kz, aV, fv, cr, cs, fw, kA, fx, ct, au, kB, kC, kD, bw int32
	var cu, fy, cv, fz, kE, fA, cw, fB, kF, fC, aW, cx, kG, bx, fD, fE int32
	var kH, kI, by, fF, fG, fH, fI, fJ, fK, aX, fL, J, fM, fN, kJ, cy int32
	var kK, aY, fO, fP, kL, kM, kN, fQ, K, kO, kP, cz, cA, fR, fS, fT int32
	var fU, aZ, fV, av, fW, ah, fX, fY, fZ, f0, cB, f1, f2, f3, kQ, cC int32
	var kR, a0, f4, f5, kS, kT, kU, f6, L, kV, kW, cD, cE, f7, f8, f9 int32
	var ga, a1, gb, aw, gc, D, gd, ge, gf, gg, a2, gh, kX, kY, gi, bz int32
	var gj, kZ, gk, k0, k1, k2, gl, bA, gm, gn, gp, gq, gr, gs, k3, gt int32
	var k4, gu, k5, k6, h, gv, k7, cF, k8, a3, gw, gx, k9, la, lb, gy int32
	var N, lc, gz, ld, gA, le, lf, A, bB, gB, gC, lg, ax, gD, lh, li int32
	var cG, W, gE, gF, gG, lj, lk, gH, ll, lm, ln, lo, lp, lq, cH, cI int32
	var gI, gJ, gK, gL, gM, a4, ay, gN, E, gO, gP, gQ, gR, gS, gT, cJ int32
	var lr, ls, gU, bC, gV, lt, gW, lu, lv, lw, gX, bD, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, cK, g7, g8, cL, g9, ha, hb, bE, hc, hd, he int32
	var bF, hf, hg, hh, hi, hj, hk, hl, az, aA, hm, hn, ho, cM, cN, cO int32
	var X, Y, Z, aa, ab, hp, cP, a5, a6, a7, hq, hr, a8, a9, bG, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, O, cQ, lx, hB, hC, cR, hD, ba int32
	var hE, cS, hF, bb, bc, hG, hH, hI, hJ, bH, hK, hL, hM, hN, hO, hP int32
	var aB, bI, bJ, ly, lz, bK, hQ, hR, hS, hT, hU, hV, bL, ai, aj, ak int32
	var hW, bM, hX, hY, hZ, h0, bd, h1, h2, al, lA, h3, lB, h4, lC, lD int32
	var h5, cT, lE, lF, lG, lH, h6, h7, cU, P, h8, h9, lI, lJ, ia, bN int32
	var ib, lK, ic, lL, lM, lN, cV, bO, id, ie, ig, ih, ii, ij, ik, il int32
	var lO, lP, lQ, lR, lS, im, lT, lU, cW, in, io, ip, iq, ir, o, p int32
	var q, l, r, s, bP, is, it, iu, iv, ac, Q, F, am, ad, bQ, iw int32
	var ix, iy, iz, bR, iA, iB, iC, lV, cX, iD, iE, cY, iF, iG, aC, aD int32
	var aE, iH, iI, iJ, iK, bS, iL, iM, be int32
	var lW int64
	_, _, _, _, _, _, _, _, _ = iT, iY, j4, j7, kc, kI, lo, lz, lS
	cZ = 0
	iN = m.G0
	b = iN - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	iO = m.G1
	lW = *(*int64)(unsafe.Add(a, uint32(iO)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lW
	if l3 == cZ {
		goto aq
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto e
	}
	if bT == 0 {
		goto aq
	}
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto bD
	default:
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 28205
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 107423
	iW = m.G16
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bh+106803, b+80)
	a = m.M
e:
	c9 = m.G1
	Fn780(m, c9+28178, 2198, c9+2244)
	a = m.M
	be = 0
j:
	m.G0 = b + 176
	return be
s:
	if aE == 0 {
		goto t
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iH {
		goto t
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iI
	if iI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	if aD == 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iJ {
		goto u
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iK
	if iK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bS == 0 {
		be = aC
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iL {
		be = aC
		goto j
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iM
	if iM != 0 {
		be = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	be = aC
	goto j
as:
	if 1073741823 < cX {
		goto at
	}
	iG = cX + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iG
	if iG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
at:
	aC = iD
	aD = iE
	aE = iF
	goto s
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bQ == 0 {
		goto v
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iw {
		goto v
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ix
	if ix != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	if F == 0 {
		goto w
	}
	iy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iy {
		goto w
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iz
	if iz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		goto x
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iA {
		goto x
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iB
	if iB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
x:
	iC = m.G1
	Fn780(m, iC+28178, am, iC+2244)
	a = m.M
	if Q != 0 {
		goto bF
	}
	aC = 0
	aD = ac
	aE = ad
	goto s
a:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bP == 0 {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < is {
		goto y
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = it
	if it != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iu {
		goto z
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iv
	if iv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	ac = p
	Q = q
	F = o
	am = r
	ad = s
	goto d
bG:
	aI = b + 172
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	d = an
	e = dm
f:
	i4 = m.G26
	if d == i4 {
		goto au
	}
	i5 = m.G14
	if d == i5 {
		goto au
	}
	i6 = m.G5
	if d != i6 {
		goto bH
	}
au:
	i7 = m.G26
	dp = base.B2i32(d == i7)
bI:
	if dp != 0 {
		goto bJ
	}
	az = d
	aA = e
k:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if hm <= 1073741823 {
		goto bK
	}
	aC = c
	aD = az
	aE = aA
	goto s
A:
	b0 = 0
	o = bZ
	p = an
	q = b0
	l = b0
	r = 2202
	s = b0
	goto a
av:
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i3 = m.G32
	if i2 == i3 {
		goto bL
	}
	ao = 0
	aH = R
	de = b + 172
	df = -2147483648
bM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	c = Fn772(m, aH, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if ao == dg {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto aw
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	if c != 0 {
		goto bG
	}
	bZ = dl
	goto A
bN:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto ax
	}
	iZ = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, c7, i0)
	a = m.M
	if i1 != 0 {
		goto bO
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c8
	bZ = c8
	goto A
bP:
	if ae == 0 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6
	if c6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
C:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c2 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c2 + 1
bQ:
	c3 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	bW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[2])))
	iV = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bW, iV)
	a = m.M
	if aG == 0 {
		goto bN
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c4 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = c4 + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	R = aG
	goto av
aq:
	if l2 != 1 {
		goto bE
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c1 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	an = bg
	goto C
ar:
	bV = 0
	iP = m.G1
	iQ = Fn927(m, l3, l1+l2<<2, b+168, bV, b+140, l2, bT, iP+28205, bV)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iQ < bV {
		goto bP
	}
	if l2 != 0 {
		an = ae
		goto C
	}
	if ae != 0 {
		an = ae
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf + 28205
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf + 107423
	iR = m.G16
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, bf+106803, b+112)
	a = m.M
	goto e
bD:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c0 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	goto ar
ax:
	bX = Fn783(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	if bX != 0 {
		R = bX
		goto av
	}
	bZ = 0
	goto A
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bL:
	bi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < da {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = da + 1
bU:
	db = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < db {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = db + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dc {
		goto ay
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dd
	if dd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	ao = bY
	aH = bi
	de = b + 168
	df = 1
	goto bM
az:
	ir = 0
	o = ir
	p = d
	q = c
	l = ir
	r = 2208
	s = e
	goto a
aA:
	o = iq
	p = d
	q = c
	l = 0
	r = 2207
	s = e
	goto a
bW:
	o = ip
	p = d
	q = c
	l = 0
	r = 2209
	s = e
	goto a
bH:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dn <= do {
		dp = do
		goto bI
	}
	o = dn
	p = d
	q = c
	l = 0
	r = 2203
	s = e
	goto a
aB:
	lA = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[3])))
	lB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(lB)+64))
	if h4 == 0 {
		goto bX
	}
	lC = m.G1
	lD = m.Env.Py_EnterRecursiveCall(m, lC+14034)
	a = m.M
	if lD != 0 {
		goto D
	}
	h5 = 0
	cT = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, al, h3, h5)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cT == h5 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	P = cT
bZ:
	h8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h8 {
		goto aC
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h9
	if h9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lJ = m.G11
	if lI != lJ {
		goto b0
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ia <= bN {
		goto aD
	}
	if bN <= ia>>1 {
		goto aD
	}
	ib = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ib {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ib + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	lK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lK+bN<<2))) = P
l:
	ig = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ig {
		goto aE
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ih
	if ih != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+56))
	if ik == ii {
		goto b2
	}
	il = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if il != 0 {
		goto b3
	}
b2:
	lO = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lO
	lP = m.G1
	lQ = m.G16
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, lP+71830, b+64)
	a = m.M
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = im
	ac = d
	Q = c
	F = im
	am = 2211
	ad = e
	goto d
m:
	hW = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = ag
	if bM == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hX {
		goto E
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hY
	if hY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hZ {
		goto F
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h0
	if h0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bd = 0
	if v == bd {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h1 {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h2
	if h2 != 0 {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = bd
	p = f
	q = c
	l = ai
	r = aj
	s = ak
	goto a
aF:
	ai = 0
	aj = 2216
	ak = j
	goto m
aG:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	if a5 == bG {
		goto G
	}
	hs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hs {
		goto G
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ht
	if ht != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	if a8 == 0 {
		goto H
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hu {
		goto H
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hv
	if hv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
H:
	if a7 == 0 {
		goto I
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hw {
		goto I
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hx
	if hx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
I:
	if a6 == 0 {
		goto J
	}
	hy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hy {
		goto J
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hz
	if hz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	hA = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	O = *(*int32)(unsafe.Add(a, uint32(hA)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(hA))) = cQ
	if O == cQ {
		goto b4
	}
	lx = m.G5
	if O != lx {
		goto b5
	}
b4:
	if O == 0 {
		goto K
	}
	hB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hB {
		goto K
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hC
	if hC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	hF = 0
	bb = hF
	bc = hF
	hG = cQ
b6:
	Fn941(m, a9, b+152, b+148, b+144)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hH {
		goto aH
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hI
	if hI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hG
	if bH == 0 {
		goto L
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hK {
		goto L
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hL
	if hL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
L:
	if bc == 0 {
		goto M
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hM {
		goto M
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hN
	if hN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if bb == 0 {
		goto N
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hO {
		goto N
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hP
	if hP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
N:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ == 0 {
		goto aI
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if ly == aB {
		goto aI
	}
	lz = m.Env.PyException_SetTraceback(m, bJ, aB)
	a = m.M
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = bJ
	if bK == 0 {
		goto O
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hQ {
		goto O
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hR
	if hR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
O:
	if bI == 0 {
		goto P
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hS {
		goto P
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hT
	if hT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hU {
		goto Q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV
	if hV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	ai = bL
	aj = hq
	ak = hr
	goto m
aJ:
	cP = 0
	a5 = cP
	a6 = cP
	a7 = cP
	hq = 2217
	hr = j
	a8 = hp
	goto aG
aK:
	hp = 0
	goto aJ
c:
	a5 = X
	a6 = Y
	a7 = Z
	hq = aa
	hr = ah
	a8 = ab
	goto aG
R:
	cO = 0
	X = cO
	Y = cO
	Z = cO
	aa = cM
	ab = cN
	goto c
aL:
	cM = 2218
	cN = cB
	goto R
aM:
	ho = 0
	X = ho
	Y = h
	Z = ho
	aa = 2220
	ab = a2
	goto c
bJ:
	bj = 0
	i = Fn948(m, d, bj, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	if i == 0 {
		ac = d
		Q = c
		F = bj
		am = 2204
		ad = e
		goto d
	}
	dq = 1
	i8 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[4])))
	if i == dr {
		bk = dq
		goto S
	}
	i9 = m.G5
	if i == i9 {
		goto aN
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jb = m.G33
	if ja != jb {
		goto b7
	}
	jc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jc != 1 {
		goto aN
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b1 = aJ & 32
	ds = int32(uint32(aJ)>>2) & 7
	if ds == 1 {
		goto b8
	}
	if ds != 2 {
		goto b9
	}
	if b1 == 0 {
		goto ca
	}
	if aJ&64 != 0 {
		goto cb
	}
	dt = 28
cc:
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(i+dt))))
	aK = jd
n:
	if aK == 44 {
		bk = dq
		goto S
	}
aN:
	bk = 0
S:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto aO
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aO:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	if bk == dB {
		goto cd
	}
	jm = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[5])))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if dD == 0 {
		goto ce
	}
	jo = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	t = jo
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	if t != 0 {
		goto cg
	}
	ac = d
	Q = c
	F = bj
	am = 2207
	ad = e
	goto d
b7:
	dx = 0
	jl = m.Env.PyObject_RichCompare(m, i, dr, int32(2))
	a = m.M
	dy = Fn963(m, jl)
	a = m.M
	if dx <= dy {
		bk = dy
		goto S
	}
	o = dx
	p = d
	q = c
	l = 0
	r = 2204
	s = e
	goto a
b9:
	if b1 == 0 {
		goto ch
	}
	if aJ&64 != 0 {
		goto ci
	}
	dv = 28
cj:
	dw = i + dv
ck:
	jk = *(*int32)(unsafe.Add(a, uint32(dw)))
	aK = jk
	goto n
ca:
	jh = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(jh))))
	aK = ji
	goto n
b8:
	if b1 == 0 {
		goto cl
	}
	if aJ&64 != 0 {
		goto cm
	}
	du = 28
cn:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(i+du))))
	aK = je
	goto n
cb:
	dt = 20
	goto cc
cl:
	jf = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	aK = jg
	goto n
cm:
	du = 20
	goto cn
ch:
	jj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dw = jj
	goto ck
ci:
	dv = 20
	goto cj
cd:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(S)+92))
	b9 = jO
co:
	af = *(*int32)(unsafe.Add(a, uint32(b9)))
	if af == 0 {
		goto cp
	}
	jP = m.G5
	if af != jP {
		goto cq
	}
cp:
	d9 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if d9 != 0 {
		b9 = d9
		goto co
	}
	ca = 0
	ag = ca
	u = ca
	v = ca
cr:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ec
	ed = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	cc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[6])))
	jS = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cc, jS)
	a = m.M
	if aO == ec {
		goto cs
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	T = aO
cu:
	jW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jX = m.G32
	if jW == jX {
		goto cv
	}
	em = -2147483647
	aP = T
	aq = 0
	en = aI
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	n = Fn772(m, aP, en, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	if aq == 0 {
		goto T
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eo {
		goto T
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ep
	if ep != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto aP
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	U = 2214
	if n == aQ {
		f = d
		x = aQ
		z = U
		j = e
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jY = m.G13
	if es == jY {
		goto cx
	}
	jZ = m.G11
	if es != jZ {
		goto cy
	}
	et = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if et != 2 {
		aR = et
		goto aQ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ev {
		ew = eu
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ev + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ew = j0
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bq
	ce = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ex {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ex + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	ch = bq
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto aS
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	if eE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w = ch
U:
	if e == 0 {
		goto V
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto aT
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kg = m.G11
	if kf != kg {
		goto cB
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eU <= br {
		goto aU
	}
	if br <= eU>>1 {
		goto aU
	}
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eV + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br + 1
	kh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kh+br<<2))) = w
o:
	if u == 0 {
		goto W
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if ag == 0 {
		goto X
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e1 {
		goto X
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e2
	if e2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if v == 0 {
		d = aT
		e = w
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e3 {
		d = aT
		e = w
		goto f
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e4
	if e4 != 0 {
		d = aT
		e = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = aT
	e = w
	goto f
ce:
	jp = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	t = jp
	goto cf
cg:
	dE = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[7])))
	jr = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jq, b2, jr)
	a = m.M
	if aL == 0 {
		goto cD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		G = aL
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF + 1
	G = aL
aV:
	jv = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[8])))
	jw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if dJ == 0 {
		goto cE
	}
	jx = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, G, dI)
	a = m.M
	B = jx
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	dK = 2208
	if B != 0 {
		goto cG
	}
	o = G
	p = d
	q = c
	l = 0
	r = dK
	s = e
	goto a
cD:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto cH
	}
	js = m.G20
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_GivenExceptionMatches(m, dG, jt)
	a = m.M
	if ju == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	dH = Fn783(m, b2)
	a = m.M
	if dH == 0 {
		goto az
	}
	G = dH
	goto aV
cE:
	jy = m.Env.PyObject_GetAttr(m, G, dI)
	a = m.M
	B = jy
	goto cF
cG:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto aW
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aW:
	jz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jA = m.G32
	if jz == jA {
		goto cI
	}
	ap = 0
	aM = B
	dR = -2147483647
	dS = aI
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jC
	C = Fn772(m, aM, dS, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	if ap == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto Y
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	dV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dV {
		goto aX
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW
	if dW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	if C != 0 {
		goto cK
	}
	o = 0
	p = d
	q = c
	l = b4
	r = dK
	s = e
	goto a
cI:
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dN {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dN + 1
cL:
	dO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dO + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto aY
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aY:
	ap = b3
	aM = bl
	dR = 2
	dS = b + 168
	goto cJ
cK:
	jD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jE = m.G11
	if jD != jE {
		goto cN
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dX <= bm {
		goto aZ
	}
	if bm <= dX>>1 {
		goto aZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dY + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bm + 1
	jF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(jF+bm<<2))) = C
p:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto a0
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d3
	if d3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d4 {
		goto a1
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d5
	if d5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a1:
	d6 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[10])))
	jK = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, b6, jK)
	a = m.M
	if aN == 0 {
		goto cP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	al = aN
	goto aB
cN:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	b5 = 0
	bn = m.Env.PyObject_VectorcallMethod(m, jI, b+168, int32(-2147483646), b5)
	a = m.M
	if bn == b5 {
		iq = b5
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto p
aZ:
	dZ = 0
	jG = m.Env.PyList_Append(m, t, C)
	a = m.M
	if dZ <= jG {
		goto p
	}
	iq = dZ
	goto aA
cP:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto a2
	}
	jL = m.G20
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, d8, jM)
	a = m.M
	if jN != 0 {
		goto cR
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	o = b7
	p = d
	q = c
	l = b7
	r = 2210
	s = e
	goto a
a2:
	b8 = Fn783(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	if b8 != 0 {
		al = b8
		goto aB
	}
	o = 0
	p = d
	q = c
	l = b4
	r = 2210
	s = e
	goto a
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cq:
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ea {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ea + 1
cS:
	cb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eb {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eb + 1
cT:
	jQ = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ag = af
	u = cb
	v = jQ
	goto cr
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto Z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e6 {
		goto Z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Z:
	if x == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto aa
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bu == 0 {
		goto ab
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fa {
		goto ab
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fb
	if fb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv == 0 {
		goto ac
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fc {
		goto ac
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd
	if fd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	V = *(*int32)(unsafe.Add(a, uint32(S)+88))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	if V != 0 {
		goto cU
	}
	fe = 0
	H = fe
	g = fe
ad:
	fh = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	cm = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[7])))
	km = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cm, km)
	a = m.M
	if aU == 0 {
		goto cV
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fi {
		I = aU
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fi + 1
	I = aU
a3:
	kq = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[12])))
	kr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fm == 0 {
		goto cW
	}
	ks = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, I, fl)
	a = m.M
	k = ks
cX:
	if k != 0 {
		goto cY
	}
	ai = I
	aj = 2216
	ak = j
	goto m
cs:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto a4
	}
	jT = m.G20
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, ef, jU)
	a = m.M
	if jV != 0 {
		goto cZ
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eg
	eh = eg
c0:
	f = d
	x = eh
	z = 2214
	j = e
	goto b
a4:
	cd = Fn783(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	if cd != 0 {
		T = cd
		goto cu
	}
	eh = 0
	goto c0
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cv:
	bo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ei {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ei + 1
c1:
	ej = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ej {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	ek = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ek {
		goto a5
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = el
	if el != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a5:
	em = 2
	aP = bp
	aq = bo
	en = b + 168
	goto cw
cy:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y == 0 {
		f = d
		x = aQ
		z = U
		j = e
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eF {
		goto a6
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	if eG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a6:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ci
	j8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	ar = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	if ar == ci {
		eI = ci
		goto c3
	}
	eH = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	if eH != 0 {
		goto c4
	}
	eI = 1
c3:
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto a7
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	eL = 0
	j9 = Fn1035(m)
	a = m.M
	if j9 != 0 {
		f = d
		x = eL
		z = U
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI
	eM = m.G1
	if ar != 0 {
		goto c5
	}
	eN = 29060
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM + eN
	ka = m.G34
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, eM+55889, b+48)
	a = m.M
	f = d
	x = eL
	z = U
	j = e
	goto b
c7:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	eB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eB {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eB + 1
c8:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	eC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eC {
		ch = aS
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eC + 1
	ch = aS
	goto aR
aQ:
	if aR < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j1 = m.G1
	j2 = m.G34
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+106887, b+16)
	a = m.M
	f = d
	x = aQ
	z = U
	j = e
	goto b
cx:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ey == 2 {
		goto c7
	}
	aR = ey
	goto aQ
c9:
	cf = 0
	if aR < cf {
		f = d
		x = cf
		z = U
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	ez = m.G1
	if aR == 1 {
		goto da
	}
	eA = 29060
db:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez + eA
	j5 = m.G34
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, ez+55889, b+32)
	a = m.M
	f = d
	x = cf
	z = U
	j = e
	goto b
da:
	eA = 107423
	goto db
c4:
	kd = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ke = Fn1038(m, kd, 2)
	a = m.M
	if 0 <= ke {
		goto dc
	}
	f = d
	x = y
	z = U
	j = e
	goto b
c5:
	eN = 107423
	goto c6
dc:
	eO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eO {
		w = ar
		goto U
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eP
	if eP != 0 {
		w = ar
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	w = ar
	goto U
a8:
	f = aT
	x = e5
	z = 2215
	j = w
	goto b
cB:
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	ck = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kk, b+168, int32(-2147483646), ck)
	a = m.M
	if bs == ck {
		e5 = ck
		goto a8
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto o
aU:
	eW = 0
	ki = m.Env.PyList_Append(m, c, w)
	a = m.M
	if eW <= ki {
		goto o
	}
	e5 = eW
	goto a8
cU:
	as = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	ff = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ff {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ff + 1
dd:
	at = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	if at == 0 {
		H = 0
		g = as
		goto ad
	}
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fg {
		H = at
		g = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fg + 1
	H = at
	g = as
	goto ad
cV:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto de
	}
	kn = m.G20
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, fj, ko)
	a = m.M
	if kp == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fk = Fn783(m, cm)
	a = m.M
	if fk == 0 {
		goto aF
	}
	I = fk
	goto a3
cW:
	kt = m.Env.PyObject_GetAttr(m, I, fl)
	a = m.M
	k = kt
	goto cX
cY:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto a9
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	if g == k {
		bx = 1
		goto ae
	}
	ku = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+84))
	if -1 < kv {
		goto af
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kw&64 == 0 {
		goto af
	}
	kx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < fp {
		goto ba
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ky&64 == 0 {
		goto ba
	}
	fq = 1
	if g == k {
		aV = fq
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cn == 0 {
		goto df
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if 1 <= fr {
		goto dg
	}
	fv = 0
dh:
	bx = fv
ae:
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fD {
		goto bb
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fE
	if fE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bb:
	if V == 0 {
		goto bc
	}
	kH = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if kH == H {
		goto bc
	}
	kI = m.Env.PyException_SetTraceback(m, V, H)
	a = m.M
bc:
	by = *(*int32)(unsafe.Add(a, uint32(S)+88))
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = V
	if by == 0 {
		goto ag
	}
	fF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fF {
		goto ag
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fG
	if fG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ag:
	if g == 0 {
		goto ah
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto ah
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if H == 0 {
		goto ai
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fJ {
		goto ai
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fK
	if fK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	if bx == aX {
		ai = aX
		aj = z
		ak = j
		goto m
	}
	fL = m.G1
	Fn780(m, fL+28178, z, fL+2244)
	a = m.M
	Fn941(m, S, b+156, b+160, b+164)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fM {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fM + 1
di:
	fN = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[13])))
	kK = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, cy, kK)
	a = m.M
	if aY == 0 {
		goto dj
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		K = aY
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO + 1
	K = aY
bd:
	kO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kP = m.G32
	if kO == kP {
		goto dk
	}
	aZ = K
	fV = -2147483647
	av = 0
	fW = aI
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	ah = Fn772(m, aZ, fW, fV)
	a = m.M
	if av == 0 {
		goto aj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fX {
		goto aj
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fY
	if fY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	fZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fZ {
		goto be
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f0
	if f0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
be:
	cB = 0
	if ah == cB {
		hp = cB
		goto aJ
	}
	if j == 0 {
		goto ak
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f2
	if f2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	f3 = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[1])))
	cC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[14])))
	kR = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cC, kR)
	a = m.M
	if a0 == 0 {
		goto dm
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f4 {
		L = a0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = f4 + 1
	L = a0
bf:
	kV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kW = m.G32
	if kV == kW {
		goto dn
	}
	a1 = L
	gb = -2147483647
	aw = 0
	gc = aI
do:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	D = Fn772(m, a1, gc, gb)
	a = m.M
	if aw == 0 {
		goto al
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gd {
		goto al
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ge
	if ge != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	gf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gf {
		goto bg
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gg
	if gg != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bg:
	a2 = 0
	gh = 2218
	if D == a2 {
		cM = gh
		cN = a2
		goto R
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = m.G11
	if kX != kY {
		goto dp
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gi <= bz {
		goto bh
	}
	if bz <= gi>>1 {
		goto bh
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gj {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gj + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz + 1
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kZ+bz<<2))) = D
q:
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto bi
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	k3 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[5])))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if gu == 0 {
		goto dr
	}
	k5 = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, c, gt)
	a = m.M
	h = k5
ds:
	if h != 0 {
		goto dt
	}
	cM = 2219
	cN = a2
	goto R
af:
	kG = m.Env.PyErr_GivenExceptionMatches(m, g, k)
	a = m.M
	bx = kG
	goto ae
ba:
	if fp&67108864 == 0 {
		goto af
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= cr {
		goto du
	}
	cx = 0
bj:
	bx = cx
	goto ae
g:
	fv = aV
	goto dh
df:
	cq = g
dv:
	if cq == 0 {
		goto dw
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fu != k {
		cq = fu
		goto dv
	}
	aV = fq
	goto g
dg:
	co = cn + 16
	cp = fr + -1
dx:
	fs = *(*int32)(unsafe.Add(a, uint32(co)))
	ft = base.B2i32(fs == k)
	if fs == k {
		aV = ft
		goto g
	}
	if cp != 0 {
		co = co + 4
		cp = cp + -1
		goto dx
	}
	aV = ft
	goto g
dw:
	kz = m.G23
	aV = base.B2i32(k == kz)
	goto g
du:
	cs = k + 16
	fw = cr
dy:
	kA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if g == kA {
		goto dz
	}
	fx = fw + -1
	if fx != 0 {
		cs = cs + 4
		fw = fx
		goto dy
	}
	ct = 0
dA:
	au = *(*int32)(unsafe.Add(a, uint32(k+16+ct<<2)))
	kB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+84))
	if -1 < kC {
		goto h
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if kD&64 == 0 {
		goto h
	}
	bw = 1
	if g == au {
		aW = bw
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cu == 0 {
		goto dB
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if fy < 1 {
		goto h
	}
	cv = cu + 16
	fz = fy
dC:
	kE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if kE == au {
		aW = bw
		goto i
	}
	fA = fz + -1
	if fA == 0 {
		goto h
	}
	cv = cv + 4
	fz = fA
	goto dC
dz:
	cx = 1
	goto bj
i:
	cx = aW
	goto bj
dD:
	aW = 0
	goto i
h:
	fC = ct + 1
	if fC != cr {
		ct = fC
		goto dA
	}
	goto dD
dB:
	cw = g
dE:
	if cw == 0 {
		goto dF
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if fB != au {
		cw = fB
		goto dE
	}
	aW = bw
	goto i
dF:
	kF = m.G23
	if au == kF {
		aW = bw
		goto i
	}
	goto h
dj:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto dG
	}
	kL = m.G20
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, fP, kM)
	a = m.M
	if kN == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	fQ = Fn783(m, cy)
	a = m.M
	if fQ == 0 {
		goto aK
	}
	K = fQ
	goto bd
dk:
	cz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fR {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fR + 1
dH:
	fS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fS {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fS + 1
dI:
	fT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fT {
		goto bk
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fU
	if fU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bk:
	aZ = cz
	fV = 2
	av = cA
	fW = b + 168
	goto dl
dm:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto dJ
	}
	kS = m.G20
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_GivenExceptionMatches(m, f5, kT)
	a = m.M
	if kU == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	f6 = Fn783(m, cC)
	a = m.M
	if f6 == 0 {
		goto aL
	}
	L = f6
	goto bf
dn:
	cD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f7 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f7 + 1
dK:
	f8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < f8 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = f8 + 1
dL:
	f9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f9 {
		goto bl
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ga
	if ga != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bl:
	a1 = cD
	gb = 2
	aw = cE
	gc = b + 168
	goto do
dM:
	gp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gp {
		goto q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gq
	if gq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto q
bm:
	gn = 0
	X = gm
	Y = D
	Z = gn
	aa = gh
	ab = gn
	goto c
dp:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gl = 0
	bA = m.Env.PyObject_VectorcallMethod(m, k2, b+168, int32(-2147483646), gl)
	a = m.M
	if bA != 0 {
		goto dM
	}
	gm = gl
	goto bm
bh:
	gk = 0
	k0 = m.Env.PyList_Append(m, c, D)
	a = m.M
	if k0 < gk {
		gm = gk
		goto bm
	}
	goto q
dr:
	k6 = m.Env.PyObject_GetAttr(m, c, gt)
	a = m.M
	h = k6
	goto ds
dt:
	gv = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[1])))
	cF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[7])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cF, k8)
	a = m.M
	if a3 == 0 {
		goto dN
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gw {
		N = a3
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw + 1
	N = a3
bn:
	lc = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[8])))
	ld = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gA == 0 {
		goto dO
	}
	le = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, N, gz)
	a = m.M
	A = le
dP:
	bB = 2220
	if A != 0 {
		goto dQ
	}
	X = N
	Y = h
	Z = 0
	aa = bB
	ab = a2
	goto c
dN:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto dR
	}
	k9 = m.G20
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gx, la)
	a = m.M
	if lb == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	gy = Fn783(m, cF)
	a = m.M
	if gy == 0 {
		goto aM
	}
	N = gy
	goto bn
dO:
	lf = m.Env.PyObject_GetAttr(m, N, gz)
	a = m.M
	A = lf
	goto dP
dQ:
	gB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gB {
		goto bo
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gC
	if gC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bo:
	lg = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[15])))
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gD {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gD + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	cG = 0
	W = m.Env.PyObject_VectorcallMethod(m, li, b+168, int32(-2147483646), cG)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gE {
		goto bp
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gF
	if gF != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bp:
	if W == 0 {
		X = 0
		Y = h
		Z = cG
		aa = bB
		ab = A
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	lj = m.G33
	if gG == lj {
		goto dT
	}
	lk = m.G5
	if W != lk {
		gH = m.G1
		ll = *(*int32)(unsafe.Add(a, uint32(gG)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gH + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ll
		lm = m.G16
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		lo = m.Env.PyErr_Format(m, ln, gH+28825, b)
		a = m.M
		X = W
		Y = h
		Z = cG
		aa = bB
		ab = A
		goto c
	}
dT:
	lp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lq = m.G32
	if lp == lq {
		goto dU
	}
	gM = -2147483647
	a4 = A
	ay = 0
	gN = aI
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	E = Fn772(m, a4, gN, gM)
	a = m.M
	if ay == 0 {
		goto am
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gO {
		goto am
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP
	if gP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gQ {
		goto bq
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gR
	if gR != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	gS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gS {
		goto br
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gT
	if gT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	if E != 0 {
		goto dW
	}
	cJ = 0
	X = cJ
	Y = h
	Z = cJ
	aa = bB
	ab = cJ
	goto c
dU:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gI + 1
dX:
	gJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gJ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gJ + 1
dY:
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gK {
		goto bs
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gL
	if gL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	gM = 2
	a4 = cH
	ay = cI
	gN = b + 168
	goto dV
dW:
	lr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ls = m.G11
	if lr != ls {
		goto dZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gU <= bC {
		goto bt
	}
	if bC <= gU>>1 {
		goto bt
	}
	gV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gV {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gV + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bC + 1
	lt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lt+bC<<2))) = E
r:
	g1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g1 {
		goto bu
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g2
	if g2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto bv
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g4
	if g4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bv:
	g5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g5 {
		goto bw
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g6
	if g6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < g7 {
		goto bx
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = g8
	if g8 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	g9 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < g9 {
		goto by
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ha
	if ha != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
by:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hb
	bE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bE == hb {
		goto an
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
an:
	he = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = ag
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	if bF == hf {
		goto ao
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hg {
		goto ao
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hh
	if hh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ao:
	if u == 0 {
		goto ap
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto ap
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	if v == 0 {
		az = f
		aA = ah
		goto k
	}
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hk {
		az = f
		aA = ah
		goto k
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hl
	if hl != 0 {
		az = f
		aA = ah
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	az = f
	aA = ah
	goto k
d1:
	gZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gZ {
		goto r
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	if g0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto r
bz:
	X = 0
	Y = h
	Z = E
	aa = 2219
	ab = gY
	goto c
dZ:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	gX = 0
	bD = m.Env.PyObject_VectorcallMethod(m, lw, b+168, int32(-2147483646), gX)
	a = m.M
	if bD != 0 {
		goto d1
	}
	gY = gX
	goto bz
bt:
	gW = 0
	lu = m.Env.PyList_Append(m, h, E)
	a = m.M
	if lu < gW {
		gY = gW
		goto bz
	}
	goto r
bK:
	hn = hm + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	cX = hn
	iD = c
	iE = az
	cY = c
	iF = aA
	goto as
b5:
	cR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hD {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hD + 1
d2:
	ba = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ba != 0 {
		goto d3
	}
	cS = 0
bA:
	bb = cS
	bc = cR
	hG = O
	goto b6
d3:
	hE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hE {
		cS = ba
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hE + 1
	cS = ba
	goto bA
bX:
	h7 = 0
	cU = m.Env.PyObject_Call(m, al, h3, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	if cU != 0 {
		P = cU
		goto bZ
	}
	ac = d
	Q = c
	F = h7
	am = 2210
	ad = e
	goto d
D:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h6
	ac = d
	Q = c
	F = h6
	am = 2210
	ad = e
	goto d
bY:
	lE = m.Env.PyErr_Occurred(m)
	a = m.M
	if lE != 0 {
		goto D
	}
	lF = m.G1
	lG = m.G24
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	m.Env.PyErr_SetString(m, lH, lF+53319)
	a = m.M
	goto D
bB:
	goto bW
b0:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cV = 0
	bO = m.Env.PyObject_VectorcallMethod(m, lN, b+168, int32(-2147483646), cV)
	a = m.M
	if bO == cV {
		ip = cV
		goto bB
	}
	id = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < id {
		goto l
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ie
	if ie != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto l
aD:
	ic = 0
	lL = m.Env.PyList_Append(m, c, P)
	a = m.M
	if ic <= lL {
		goto l
	}
	ip = ic
	goto bB
b3:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[17])))
	cW = m.T0[il].(func(*base.Module, int32, int32) int32)(m, d, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	if cW == 0 {
		ac = d
		Q = c
		F = 0
		am = 2211
		ad = e
		goto d
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < in {
		goto bC
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = io
	if io != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = cW
	goto f
bF:
	lV = *(*int32)(unsafe.Add(a, uint32(Q)))
	cX = lV
	iD = 0
	iE = ac
	cY = Q
	iF = ad
	goto as
}
func Fn2906(m *base.Module, l0 int32) int32 {
	a := m.M
	var hQ, c, hR, cb, hS, hT, hU, cc, cd, bf, bC, ce, cf, cg, ch, ci int32
	var cj, bD, hV, hW, hX, hY, bE, ck, bF, cl, hZ, cm, bG, h0, cn, h1 int32
	var co, cp, cq, cr, cs, ct, cu, bH, s, aZ, cv, cw, bI, h2, h3, aw int32
	var bg, Z, h4, h5, cx, cy, h6, cz, cA, bJ, a0, h7, h8, bK, bh, bL int32
	var bM, bi, bj, bN, bk, bO, bP, h9, ia, cB, cC, bl, ib, bm, cD, cE int32
	var ic, cF, cG, id, y, cH, ie, cI, ig, cJ, ih, cK, ii, cL, ij, cM int32
	var ik, cN, il, cO, im, cP, cQ, cR, bQ, cS, in, io, ip, cT, cU, iq int32
	var cV, ir, is, cW, a1, cX, cY, cZ, c0, it, iu, c1, iv, iw, bR, ix int32
	var c2, iy, iz, iA, bS, iB, iC, iD, iE, bT, iF, iG, c3, iH, iI, iJ int32
	var iK, iL, iM, iN, E, iO, bU, iP, iQ, ax, c4, iR, iS, iT, c5, c6 int32
	var bn, iU, iV, ay, c7, iW, iX, iY, c8, c9, az, iZ, i0, i1, i2, i3 int32
	var i4, q, a2, da, db, dc, dd, w, de, aA, df, i5, i6, i7, dg, dh int32
	var aB, di, i8, i9, ja, dj, dk, aC, dl, jb, jc, jd, dm, dn, aD, do int32
	var je, jf, jg, dp, dq, aE, dr, jh, ji, jj, ds, dt, du, dv, dw, jk int32
	var jl, aa, dx, jm, dy, aF, dz, jn, jo, jp, dA, dB, dC, dD, dE, jq int32
	var jr, ab, dF, js, dG, aG, dH, jt, ju, jv, dI, dJ, dK, dL, dM, jw int32
	var jx, ac, dN, jy, dO, aH, dP, jz, jA, jB, dQ, dR, dS, dT, dU, jC int32
	var jD, ad, dV, jE, dW, aI, dX, jF, jG, jH, dY, dZ, d0, d1, F, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, aJ, d2, d3, jQ, jR, jS, d4, d5, jT int32
	var jU, G, jV, d6, jW, d7, jX, jY, aK, bV, d8, d9, jZ, j0, aL, ea int32
	var eb, bo, ec, j1, j2, j3, ed, ee, j4, j5, aM, ef, r, eg, eh, ei int32
	var f, bW, ej, ek, g, a3, bX, el, j6, j7, b, em, en, eo, ep, eq int32
	var er, j8, j9, es, et, bY, p, eu, ka, kb, ae, kc, kd, ke, ev, kf int32
	var kg, ew, ex, ey, ez, kh, ki, kj, eA, kk, kl, km, kn, eB, eC, ko int32
	var kp, eD, eE, eF, kq, kr, eG, bZ, ks, kt, a4, af, eH, eI, ku, kv int32
	var kw, eJ, kx, ky, eK, eL, eM, eN, kz, kA, ag, eO, kB, kC, kD, eP int32
	var kE, kF, eQ, eR, eS, eT, a5, kG, kH, kI, kJ, z, eU, kK, kL, kM int32
	var kN, kO, eV, kP, kQ, eW, eX, eY, eZ, a6, kR, kS, kT, kU, H, e0 int32
	var kV, kW, kX, kY, e1, kZ, k0, e2, e3, e4, e5, a7, k1, k2, k3, k4 int32
	var I, e6, k5, k6, k7, k8, e7, k9, la, e8, e9, fa, fb, a8, lb, lc int32
	var ld, le, J, fc, lf, lg, lh, li, fd, lj, lk, fe, ff, fg, fh, a9 int32
	var ll, lm, ln, lo, K, fi, lp, lq, lr, ls, fj, lt, lu, fk, fl, fm int32
	var fn, ba, lv, lw, lx, ly, L, fo, lz, lA, lB, lC, fp, lD, lE, fq int32
	var fr, fs, ft, bb, lF, lG, lH, lI, N, fu, lJ, lK, lL, lM, fv, lN int32
	var lO, fw, fx, fy, fz, bc, lP, lQ, lR, lS, A, fA, lT, lU, b0, fB int32
	var lV, lW, lX, fC, lY, lZ, fD, fE, fF, fG, fH, l1, l2, x, l3, l4 int32
	var l5, bd, aN, fI, fJ, fK, fL, fM, fN, l6, l7, l8, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, l9, ma, be, aO, fZ, f0, f1, f2, mb int32
	var mc, md, f3, f4, me, mf, O, mg, f5, mh, f6, mi, mj, f7, f8, f9 int32
	var ga, mk, ml, P, mm, gb, mn, gc, mo, mp, ah, gd, ge, mq, b1, mr int32
	var ai, gf, aP, gg, gh, gi, gj, gk, gl, gm, ms, mt, mu, gn, gp, mv int32
	var mw, Q, mx, gq, my, gr, mz, mA, aj, gs, gt, b2, gu, mB, ak, gv int32
	var aQ, gw, gx, gy, gz, gA, gB, gC, mC, mD, mE, gD, gE, mF, mG, R int32
	var mH, gF, mI, gG, mJ, mK, al, gH, gI, b3, mL, gJ, mM, am, gK, aR int32
	var gL, gM, gN, gO, gP, gQ, gR, mN, mO, mP, gS, gT, mQ, mR, S, mS int32
	var gU, mT, gV, mU, mV, an, gW, gX, mW, b4, mX, ao, gY, aS, gZ, g0 int32
	var g1, g2, g3, g4, g5, mY, mZ, m0, g6, g7, aT, g8, g9, m1, m2, m3 int32
	var ha, hb, hc, hd, he, hf, ap, aq, ar, hg, hh, hi, hj, hk, T, U int32
	var V, W, X, Y, hl, hm, hn, ho, hp, hq, hr, t, u, v, bp, i int32
	var h, j, k, l, n, o, hs, ht, bq, br, bs, bt, bu, bv, hu, hv int32
	var aU, aV, aW, aX, aY, bw, bx, by, bz, bA, hw, hx, as, at, au, av int32
	var hy, hz, B, C, D, hA, hB, hC, hD, hE, b5, b6, hF, hG, m4, m5 int32
	var m6, b7, b8, hH, hI, hJ, hK, d, e, m7, hL, m8, m9, b9, hM, bB int32
	var na, hN, hO, nb, nc, nd, ne, nf, ng, hP, ca int32
	_, _, _, _, _, _, _, _, _, _, _ = hZ, kK, kL, kV, k5, lf, lp, lz, lJ, lT, l3
	hQ = m.G0
	c = hQ - 256
	m.G0 = c
	hR = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[18])))
	if cb == 0 {
		goto aK
	}
	if cb != l0 {
		goto aL
	}
	ca = 0
n:
	m.G0 = c + 256
	return ca
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cc {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc + 1
aM:
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[18]))) = l0
	bf = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[19]))) = bf
	bC = 0
	if bf != 0 {
		goto aN
	}
	d = 1
	e = bC
a:
	m7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[18])))
	if hL == 0 {
		goto aO
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[19])))
	if e^1|base.B2i32(m9 == 0) != 0 {
		bB = hL
		goto aP
	}
	b9 = m.G1
	Fn2925(m, b9+4581, d, b9+873)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[18])))
	if hM == 0 {
		goto f
	}
	bB = hM
aP:
	na = m.G1
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[18]))) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
f:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[18])))
	if ng != 0 {
		goto aQ
	}
	hP = -1
aR:
	ca = hP
	goto n
aL:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+100068)
	a = m.M
	ca = -1
	goto n
aN:
	ce = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ce {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ce + 1
aS:
	cf = m.G1
	cg = m.Env.PyImport_AddModuleRef(m, cf+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[20]))) = cg
	if cg == 0 {
		d = 1
		e = bC
		goto a
	}
	ch = m.G1
	ci = m.Env.PyImport_AddModuleRef(m, ch+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[21]))) = ci
	if ci == 0 {
		d = 1
		e = bC
		goto a
	}
	cj = 0
	bD = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	hW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[20])))
	hX = m.Env.PyObject_SetAttrString(m, hV, bD+88571, hW)
	a = m.M
	if !(cj <= hX) {
		d = 1
		e = cj
		goto a
	}
	hY = m.G7
	bE = *(*int32)(unsafe.Add(a, uint32(hY)))
	if bE&-65536 == 51314688 {
		goto aT
	}
	ck = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bE)>>(uint(ck)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF + 4586
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF + 58132
	cl = c + 48
	hZ = m.Env.PyOS_snprintf(m, cl, int32(200), bF+79590, c+ck)
	a = m.M
	cm = 1
	bG = 0
	h0 = m.Env.PyErr_WarnEx(m, bG, cl, cm)
	a = m.M
	if h0 < bG {
		d = cm
		e = bG
		goto a
	}
aT:
	cn = 0
	h1 = m.G1
	co = m.Env.PyTuple_New(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[22]))) = co
	if co == 0 {
		d = 1
		e = cn
		goto a
	}
	cp = 0
	cq = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, cq+107423, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[23]))) = cr
	if cr == 0 {
		d = 1
		e = cp
		goto a
	}
	cs = 0
	ct = m.G1
	cu = m.Env.PyUnicode_FromStringAndSize(m, ct+107423, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[24]))) = cu
	if cu == 0 {
		d = 1
		e = cs
		goto a
	}
	bH = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bH, int32(5009))
	a = m.M
	if s == bH {
		d = 1
		e = bH
		goto a
	}
	aZ = s + 16
	cv = 0
	cw = cv
	bI = cv
aU:
	h2 = m.G1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+259344+bI))))
	aw = cw
	bg = h3 | 65280
	Z = bI + 1
aV:
	if bg&1 == 0 {
		goto aW
	}
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+259344+Z))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aw))) = uint8(h5)
	cx = 1
	bi = aw + cx
	bj = Z + cx
aX:
	if 5009 <= uint32(bi) {
		goto aY
	}
	if bg&512 == 0 {
		cw = bi
		bI = bj
		goto aU
	}
	aw = bi
	bg = int32(uint32(bg) >> 1)
	Z = bj
	goto aV
aY:
	if bj != 2952 {
		goto aZ
	}
	bN = 0
	bk = bN
	bO = bN
	bP = bN
a0:
	h9 = m.G1
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(h9+258848+bk))))
	cB = ia & 4095
	cC = 0
	bl = m.Env.PyUnicode_DecodeUTF8(m, aZ+bO, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	if bl == cC {
		bm = bl
		goto o
	}
	if uint32(bP) < 16 {
		bm = bl
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bm = ib
o:
	if bm != 0 {
		goto a1
	}
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	d = 1
	e = 0
	goto a
aW:
	cy = Z + 2
	h6 = m.G1
	cz = h6 + 259344 + Z
	cA = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	bJ = cA & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cz+1))))
	if cA <= -1 {
		goto a2
	}
	bK = cy
	bh = a0
	bL = bJ
q:
	bM = bh + 3
	if bM == 0 {
		goto a3
	}
	base.MemoryCopy(m, aZ+aw, aZ+(aw-(bL+bh))+-3, bM)
a3:
	bi = bM + aw
	bj = bK
	goto aX
a2:
	if !(base.I32_extend8_s(a0) < 0) {
		bK = cy
		bh = a0 & 31
		bL = a0<<2&384 + bJ
		goto q
	}
	h7 = m.G1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7+259344+Z+2))))
	bK = Z + 3
	bh = h8
	bL = a0<<7&16256 + bJ
	goto q
r:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = hJ
	e = hK
	goto a
aZ:
	m4 = m.G1
	m5 = m.G6
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m.Env.PyErr_SetString(m, m6, m4+78094)
	a = m.M
	b7 = 0
	b8 = 1
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hH {
		d = b8
		e = b7
		goto a
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hI
	if hI != 0 {
		d = b8
		e = b7
		goto a
	}
	hJ = b8
	hK = b7
	goto r
a4:
	id = m.G1
	y = aZ + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, y, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[25]))) = cH
	if cH == 0 {
		goto e
	}
	ie = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, y+41, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[26]))) = cI
	if cI == 0 {
		goto e
	}
	ig = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, y+58, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[27]))) = cJ
	if cJ == 0 {
		goto e
	}
	ih = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, y+109, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[28]))) = cK
	if cK == 0 {
		goto e
	}
	ii = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, y+168, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[29]))) = cL
	if cL == 0 {
		goto e
	}
	ij = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, y+268, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[30]))) = cM
	if cM == 0 {
		goto e
	}
	ik = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, y+319, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[31]))) = cN
	if cN == 0 {
		goto e
	}
	il = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, y+340, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[32]))) = cO
	if cO == 0 {
		goto e
	}
	im = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, y+342, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[33]))) = cP
	if cP == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto s
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bQ = 172
a5:
	cS = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in+932564+bQ)))
	ip = m.Env.PyObject_Hash(m, io)
	a = m.M
	if ip == -1 {
		goto a6
	}
	cT = bQ + 4
	if cT == 704 {
		goto a7
	}
	bQ = cT
	goto a5
a1:
	ic = m.G1
	*(*int32)(unsafe.Add(a, uint32(ic+932564+bk+172))) = bm
	cF = bO + cB
	cG = bP + 1
	if cG != 124 {
		bk = bk + 4
		bO = cF
		bP = cG
		goto a0
	}
	goto a4
e:
	b5 = 0
	b6 = 1
	hF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hF {
		d = b6
		e = b5
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hG
	if hG == 0 {
		hJ = b6
		hK = b5
		goto r
	}
	d = b6
	e = b5
	goto a
a7:
	cU = 1
	iq = m.G1
	cV = m.Env.PyLong_FromLong(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[34]))) = cV
	if cV == 0 {
		d = cU
		e = cS
		goto a
	}
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir != 0 {
		goto c
	}
	is = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = is
	cW = 1
	a1 = m.Env.PyTuple_Pack(m, cW, c)
	a = m.M
	if a1 == 0 {
		goto a8
	}
	cX = m.G1
	cY = Fn2907(m, 0, cX+745872, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[35]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cZ {
		c1 = cY
		goto a9
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = c0
	if c0 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ba:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[35])))
	c1 = iu
a9:
	if c1 != 0 {
		goto t
	}
a8:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto t
	}
	d = cW
	e = 1
	goto a
a6:
	d = 1
	e = cS
	goto a
c:
	hE = 1
	d = hE
	e = hE
	goto a
t:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw != 0 {
		goto c
	}
	bR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[35])))
	c2 = Fn2907(m, ix, bR+745960, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36]))) = c2
	if c2 != 0 {
		goto bb
	}
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto c
	}
bb:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[37])))
	if iA == 0 {
		goto bc
	}
	bS = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[18])))
	iC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[38])))
	iD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[39])))
	iE = m.Env.PyObject_SetAttr(m, iB, iC, iD)
	a = m.M
	if iE < 0 {
		goto c
	}
bc:
	bT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bT == 0 {
		goto c
	}
	iF = m.G1
	iG = m.Env.PyDict_GetItemString(m, bT, iF+4586)
	a = m.M
	if iG != 0 {
		goto bd
	}
	c3 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[18])))
	iI = m.Env.PyDict_SetItemString(m, bT, c3+4586, iH)
	a = m.M
	if iI < 0 {
		goto c
	}
bd:
	iJ = Fn2908(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn2909(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn2910(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn2911(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	iN = Fn2912(m)
	a = m.M
	if iN < 0 {
		goto c
	}
	E = 1
	iO = Fn2913(m)
	a = m.M
	if !(0 <= iO) {
		d = 1
		e = E
		goto a
	}
	bU = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[40])))
	ax = Fn2914(m, iQ, bU, bU)
	a = m.M
	if ax == 0 {
		d = 5
		e = E
		goto a
	}
	c4 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[19])))
	iS = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[40])))
	iT = m.Env.PyDict_SetItem(m, iR, iS, ax)
	a = m.M
	if 0 <= iT {
		goto be
	}
	t = 5
	u = ax
	v = bU
d:
	bp = 0
	i = t
	h = u
	j = v
	k = bp
	l = bp
	n = bp
	o = bp
b:
	hs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hs {
		goto u
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ht
	if ht != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if l == 0 {
		aU = i
		aV = j
		aW = k
		aX = n
		aY = o
		goto k
	}
	bq = i
	br = j
	bs = k
	bt = l
	bu = n
	bv = o
bf:
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hu {
		aU = bq
		aV = br
		aW = bs
		aX = bu
		aY = bv
		goto k
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hv
	if hv != 0 {
		aU = bq
		aV = br
		aW = bs
		aX = bu
		aY = bv
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aU = bq
	aV = br
	aW = bs
	aX = bu
	aY = bv
k:
	if aX == 0 {
		as = aU
		at = aV
		au = aW
		av = aY
		goto l
	}
	bw = aU
	bx = aV
	by = aW
	bz = aX
	bA = aY
bg:
	hw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hw {
		as = bw
		at = bx
		au = by
		av = bA
		goto l
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hx
	if hx != 0 {
		as = bw
		at = bx
		au = by
		av = bA
		goto l
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	as = bw
	at = bx
	au = by
	av = bA
l:
	if av == 0 {
		B = as
		C = at
		D = au
		goto j
	}
	hy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hy {
		B = as
		C = at
		D = au
		goto j
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hz
	if hz != 0 {
		B = as
		C = at
		D = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	B = as
	C = at
	D = au
j:
	if D == 0 {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto m
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if C == 0 {
		d = B
		e = E
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hC {
		d = B
		e = E
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hD
	if hD != 0 {
		d = B
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = B
	e = E
	goto a
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c5 {
		goto v
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6
	if c6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	bn = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[41])))
	ay = Fn2914(m, iV, bn, bn)
	a = m.M
	if ay == 0 {
		d = 6
		e = E
		goto a
	}
	c7 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[19])))
	iX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[41])))
	iY = m.Env.PyDict_SetItem(m, iW, iX, ay)
	a = m.M
	if !(0 <= iY) {
		t = 6
		u = ay
		v = bn
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	az = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[47])))
	q = Fn2914(m, i4, c+48, 5)
	a = m.M
	if q == 0 {
		d = 7
		e = E
		goto a
	}
	a2 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	db = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[45])))
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[44])))
	dd = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	w = 7
	de = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[42])))
	aA = Fn2915(m, q, de)
	a = m.M
	if aA == 0 {
		t = w
		u = q
		v = bn
		goto d
	}
	df = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[19])))
	i7 = m.Env.PyDict_SetItem(m, i6, de, aA)
	a = m.M
	if i7 < df {
		V = w
		W = q
		X = df
		Y = aA
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	aB = Fn2915(m, q, dd)
	a = m.M
	if aB == 0 {
		T = w
		U = q
		goto h
	}
	di = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[19])))
	ja = m.Env.PyDict_SetItem(m, i9, dd, aB)
	a = m.M
	if ja < di {
		V = w
		W = q
		X = di
		Y = aB
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	aC = Fn2915(m, q, dc)
	a = m.M
	if aC == 0 {
		T = w
		U = q
		goto h
	}
	dl = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[19])))
	jd = m.Env.PyDict_SetItem(m, jc, dc, aC)
	a = m.M
	if jd < dl {
		V = w
		W = q
		X = dl
		Y = aC
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dm {
		goto z
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	aD = Fn2915(m, q, db)
	a = m.M
	if aD == 0 {
		T = w
		U = q
		goto h
	}
	do = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[19])))
	jg = m.Env.PyDict_SetItem(m, jf, db, aD)
	a = m.M
	if jg < do {
		V = w
		W = q
		X = do
		Y = aD
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dp {
		goto A
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dq
	if dq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	aE = Fn2915(m, q, da)
	a = m.M
	if aE == 0 {
		T = w
		U = q
		goto h
	}
	dr = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[19])))
	jj = m.Env.PyDict_SetItem(m, ji, da, aE)
	a = m.M
	if jj < dr {
		V = w
		W = q
		X = dr
		Y = aE
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	dw = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[49])))
	aa = Fn2914(m, jl, c+48, 1)
	a = m.M
	if aa != 0 {
		goto bh
	}
	d = 14
	e = 1
	goto a
D:
	i = hm
	h = hn
	j = ho
	k = hp
	l = hq
	n = 0
	o = hr
	goto b
g:
	hl = 0
	hm = V
	hn = W
	ho = X
	hp = hl
	hq = Y
	hr = hl
	goto D
h:
	t = T
	u = U
	v = 0
	goto d
bh:
	dx = 14
	jm = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[48])))
	aF = Fn2915(m, aa, dy)
	a = m.M
	if aF == 0 {
		T = dx
		U = aa
		goto h
	}
	dz = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[19])))
	jp = m.Env.PyDict_SetItem(m, jo, dy, aF)
	a = m.M
	if jp < dz {
		V = dx
		W = aa
		X = dz
		Y = aF
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	dE = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[51])))
	ab = Fn2914(m, jr, c+48, 1)
	a = m.M
	if ab == 0 {
		d = 15
		e = 1
		goto a
	}
	dF = 15
	js = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[50])))
	aG = Fn2915(m, ab, dG)
	a = m.M
	if aG == 0 {
		T = dF
		U = ab
		goto h
	}
	dH = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[19])))
	jv = m.Env.PyDict_SetItem(m, ju, dG, aG)
	a = m.M
	if jv < dH {
		V = dF
		W = ab
		X = dH
		Y = aG
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	dM = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[53])))
	ac = Fn2914(m, jx, c+48, 1)
	a = m.M
	if ac == 0 {
		d = 16
		e = 1
		goto a
	}
	dN = 16
	jy = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[52])))
	aH = Fn2915(m, ac, dO)
	a = m.M
	if aH == 0 {
		T = dN
		U = ac
		goto h
	}
	dP = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[19])))
	jB = m.Env.PyDict_SetItem(m, jA, dO, aH)
	a = m.M
	if jB < dP {
		V = dN
		W = ac
		X = dP
		Y = aH
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	dU = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[55])))
	ad = Fn2914(m, jD, c+48, 1)
	a = m.M
	if ad == 0 {
		d = 17
		e = 1
		goto a
	}
	dV = 17
	jE = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[54])))
	aI = Fn2915(m, ad, dW)
	a = m.M
	if aI == 0 {
		T = dV
		U = ad
		goto h
	}
	dX = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[19])))
	jH = m.Env.PyDict_SetItem(m, jG, dW, aI)
	a = m.M
	if jH < dX {
		em = dV
		en = ad
		eo = aI
		ep = dX
		goto K
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	F = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jP
	aJ = Fn2916(m, c+48, 8)
	a = m.M
	if aJ != 0 {
		goto bi
	}
	d = 19
	e = 1
	goto a
N:
	d = 30
	e = 1
	goto a
O:
	i = 96
	h = g
	j = bZ
	k = 0
	l = f
	n = b
	o = p
	goto b
P:
	hk = 0
	bq = hg
	br = hk
	bs = hk
	bt = hh
	bu = hi
	bv = hj
	goto bf
bj:
	if f == r {
		goto Q
	}
	er = 0
	j8 = m.G1
	j9 = m.Env.PyDict_SetItemString(m, b, j8+88903, r)
	a = m.M
	if er <= j9 {
		goto Q
	}
	i = a3
	h = g
	j = er
	k = 0
	l = f
	n = b
	o = r
	goto b
K:
	eq = 0
	hm = em
	hn = en
	ho = eq
	hp = eq
	hq = eo
	hr = ep
	goto D
bi:
	d2 = 0
	d3 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[19])))
	jR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[61])))
	jS = m.Env.PyDict_SetItem(m, jQ, jR, aJ)
	a = m.M
	if !(d2 <= jS) {
		t = 19
		u = aJ
		v = d2
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d4 {
		goto R
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	if d5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[40])))
	G = Fn2917(m, jU)
	a = m.M
	if G == 0 {
		goto N
	}
	jV = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[62])))
	jW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if d7 == 0 {
		goto bk
	}
	jX = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, G, d6)
	a = m.M
	aK = jX
bl:
	if aK != 0 {
		goto bm
	}
	bV = 0
	bw = 30
	bx = bV
	by = bV
	bz = G
	bA = bV
	goto bg
bk:
	jY = m.Env.PyObject_GetAttr(m, G, d6)
	a = m.M
	aK = jY
	goto bl
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto S
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j0
	aL = Fn2918(m, aK, c+52, -2147483647)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if aL == 0 {
		goto N
	}
	bo = 0
	ec = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[19])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[64])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, aL)
	a = m.M
	if !(bo <= j3) {
		t = 30
		u = aL
		v = bo
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto U
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[43])))
	aM = Fn2917(m, j5)
	a = m.M
	if aM == 0 {
		d = 33
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	ef = 33
	r = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if r == 0 {
		t = ef
		u = aM
		v = bo
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto V
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eh
	if eh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
V:
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ei {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ei + 1
bn:
	f = Fn2919(m, r)
	a = m.M
	if f == 0 {
		bW = 0
		i = ef
		h = r
		j = bo
		k = bW
		l = bW
		n = bW
		o = r
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	g = Fn2920(m, f)
	a = m.M
	if g == 0 {
		hg = 33
		hh = f
		hi = 0
		hj = r
		goto P
	}
	a3 = 33
	bX = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[56])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[65])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[66])))
	b = Fn2921(m, g, f, el, el, j6, j7)
	a = m.M
	if b != 0 {
		goto bj
	}
	em = a3
	en = g
	eo = f
	ep = r
	goto K
Q:
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto X
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bY = 0
	p = m.Env.PyList_New(m, bY)
	a = m.M
	if p == 0 {
		eu = 0
		i = a3
		h = g
		j = bY
		k = eu
		l = f
		n = b
		o = eu
		goto b
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[54])))
	ae = Fn2917(m, kb)
	a = m.M
	if ae == 0 {
		i = 93
		h = g
		j = bY
		k = 0
		l = f
		n = b
		o = p
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kd = m.G9
	ke = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[67])))
	if kc != kd {
		goto bo
	}
	kf = m.Env.PyDict_SetItem(m, b, ev, ae)
	a = m.M
	ew = kf
bp:
	ex = 0
	if ex <= ew {
		goto bq
	}
	i = 93
	h = g
	j = ex
	k = ae
	l = f
	n = b
	o = p
	goto b
bo:
	kg = m.Env.PyObject_SetItem(m, b, ev, ae)
	a = m.M
	ew = kg
	goto bp
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ki = m.G9
	kj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[68])))
	if kh != ki {
		goto br
	}
	kk = m.G14
	kl = m.Env.PyDict_SetItem(m, b, eA, kk)
	a = m.M
	eB = kl
bs:
	eC = 0
	if eC <= eB {
		goto bt
	}
	i = 94
	h = g
	j = eC
	k = 0
	l = f
	n = b
	o = p
	goto b
br:
	km = m.G14
	kn = m.Env.PyObject_SetItem(m, b, eA, km)
	a = m.M
	eB = kn
	goto bs
bt:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kp = m.G9
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[69])))
	eF = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
	if ko != kp {
		goto bu
	}
	kq = m.Env.PyDict_SetItem(m, b, eF, eE)
	a = m.M
	eG = kq
bv:
	bZ = 0
	if bZ <= eG {
		goto bw
	}
	i = 95
	h = g
	j = bZ
	k = 0
	l = f
	n = b
	o = p
	goto b
bu:
	kr = m.Env.PyObject_SetItem(m, b, eF, eE)
	a = m.M
	eG = kr
	goto bv
bw:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[50])))
	a4 = Fn2917(m, kt)
	a = m.M
	if a4 == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	af = Fn2918(m, a4, c+52, -2147483648)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eH {
		goto Z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eI
	if eI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	if af == 0 {
		goto O
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kv = m.G9
	kw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[71])))
	if ku != kv {
		goto bx
	}
	kx = m.Env.PyDict_SetItem(m, b, eJ, af)
	a = m.M
	eK = kx
by:
	eL = 0
	if eL <= eK {
		goto bz
	}
	i = 96
	h = g
	j = eL
	k = af
	l = f
	n = b
	o = p
	goto b
bx:
	ky = m.Env.PyObject_SetItem(m, b, eJ, af)
	a = m.M
	eK = ky
	goto by
bz:
	eM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[52])))
	ag = Fn2917(m, kA)
	a = m.M
	if ag == 0 {
		eO = 0
		i = 97
		h = g
		j = eO
		k = eO
		l = f
		n = b
		o = p
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kC = m.G9
	kD = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[72])))
	if kB != kC {
		goto bA
	}
	kE = m.Env.PyDict_SetItem(m, b, eP, ag)
	a = m.M
	eQ = kE
bB:
	eR = 0
	if eR <= eQ {
		goto bC
	}
	i = 97
	h = g
	j = eR
	k = ag
	l = f
	n = b
	o = p
	goto b
bA:
	kF = m.Env.PyObject_SetItem(m, b, eP, ag)
	a = m.M
	eQ = kF
	goto bB
bC:
	eS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eS {
		goto ab
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eT
	if eT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	a5 = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[73])))
	kH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[65])))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	kJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[74])))
	z = Fn2922(m, a5+745744, kG, kH, kI, kJ)
	a = m.M
	if z == 0 {
		eU = 0
		i = 99
		h = g
		j = eU
		k = eU
		l = f
		n = b
		o = p
		goto b
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	kL = m.Env.PyList_Append(m, p, z)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kN = m.G9
	kO = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[75])))
	if kM != kN {
		goto bD
	}
	kP = m.Env.PyDict_SetItem(m, b, eV, z)
	a = m.M
	eW = kP
bE:
	eX = 0
	if eX <= eW {
		goto bF
	}
	i = 99
	h = g
	j = eX
	k = z
	l = f
	n = b
	o = p
	goto b
bD:
	kQ = m.Env.PyObject_SetItem(m, b, eV, z)
	a = m.M
	eW = kQ
	goto bE
bF:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	a6 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[76])))
	kS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[65])))
	kT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	kU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[77])))
	H = Fn2922(m, a6+745760, kR, kS, kT, kU)
	a = m.M
	if H == 0 {
		e0 = 0
		i = 106
		h = g
		j = e0
		k = e0
		l = f
		n = b
		o = p
		goto b
	}
	kV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kX = m.G9
	kY = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[78])))
	if kW != kX {
		goto bG
	}
	kZ = m.Env.PyDict_SetItem(m, b, e1, H)
	a = m.M
	e2 = kZ
bH:
	e3 = 0
	if e3 <= e2 {
		goto bI
	}
	i = 106
	h = g
	j = e3
	k = H
	l = f
	n = b
	o = p
	goto b
bG:
	k0 = m.Env.PyObject_SetItem(m, b, e1, H)
	a = m.M
	e2 = k0
	goto bH
bI:
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto ad
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	a7 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[79])))
	k2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[65])))
	k3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[19])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[80])))
	I = Fn2922(m, a7+745776, k1, k2, k3, k4)
	a = m.M
	if I == 0 {
		e6 = 0
		i = 124
		h = g
		j = e6
		k = e6
		l = f
		n = b
		o = p
		goto b
	}
	k5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k7 = m.G9
	k8 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[81])))
	if k6 != k7 {
		goto bJ
	}
	k9 = m.Env.PyDict_SetItem(m, b, e7, I)
	a = m.M
	e8 = k9
bK:
	e9 = 0
	if e9 <= e8 {
		goto bL
	}
	i = 124
	h = g
	j = e9
	k = I
	l = f
	n = b
	o = p
	goto b
bJ:
	la = m.Env.PyObject_SetItem(m, b, e7, I)
	a = m.M
	e8 = la
	goto bK
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto ae
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	a8 = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[82])))
	lc = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[65])))
	ld = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[19])))
	le = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[83])))
	J = Fn2922(m, a8+745792, lb, lc, ld, le)
	a = m.M
	if J == 0 {
		fc = 0
		i = 137
		h = g
		j = fc
		k = fc
		l = f
		n = b
		o = p
		goto b
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lh = m.G9
	li = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[84])))
	if lg != lh {
		goto bM
	}
	lj = m.Env.PyDict_SetItem(m, b, fd, J)
	a = m.M
	fe = lj
bN:
	ff = 0
	if ff <= fe {
		goto bO
	}
	i = 137
	h = g
	j = ff
	k = J
	l = f
	n = b
	o = p
	goto b
bM:
	lk = m.Env.PyObject_SetItem(m, b, fd, J)
	a = m.M
	fe = lk
	goto bN
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	a9 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[85])))
	lm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[65])))
	ln = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[19])))
	lo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[86])))
	K = Fn2922(m, a9+745808, ll, lm, ln, lo)
	a = m.M
	if K == 0 {
		fi = 0
		i = 157
		h = g
		j = fi
		k = fi
		l = f
		n = b
		o = p
		goto b
	}
	lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lr = m.G9
	ls = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[87])))
	if lq != lr {
		goto bP
	}
	lt = m.Env.PyDict_SetItem(m, b, fj, K)
	a = m.M
	fk = lt
bQ:
	fl = 0
	if fl <= fk {
		goto bR
	}
	i = 157
	h = g
	j = fl
	k = K
	l = f
	n = b
	o = p
	goto b
bP:
	lu = m.Env.PyObject_SetItem(m, b, fj, K)
	a = m.M
	fk = lu
	goto bQ
bR:
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fm {
		goto ag
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fn
	if fn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	ba = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[88])))
	lw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[65])))
	lx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[19])))
	ly = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[89])))
	L = Fn2922(m, ba+745824, lv, lw, lx, ly)
	a = m.M
	if L == 0 {
		fo = 0
		i = 172
		h = g
		j = fo
		k = fo
		l = f
		n = b
		o = p
		goto b
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = m.G9
	lC = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[90])))
	if lA != lB {
		goto bS
	}
	lD = m.Env.PyDict_SetItem(m, b, fp, L)
	a = m.M
	fq = lD
bT:
	fr = 0
	if fr <= fq {
		goto bU
	}
	i = 172
	h = g
	j = fr
	k = L
	l = f
	n = b
	o = p
	goto b
bS:
	lE = m.Env.PyObject_SetItem(m, b, fp, L)
	a = m.M
	fq = lE
	goto bT
bU:
	fs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	bb = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[91])))
	lG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[65])))
	lH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[19])))
	lI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[92])))
	N = Fn2922(m, bb+745840, lF, lG, lH, lI)
	a = m.M
	if N == 0 {
		fu = 0
		i = 193
		h = g
		j = fu
		k = fu
		l = f
		n = b
		o = p
		goto b
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lL = m.G9
	lM = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[93])))
	if lK != lL {
		goto bV
	}
	lN = m.Env.PyDict_SetItem(m, b, fv, N)
	a = m.M
	fw = lN
bW:
	fx = 0
	if fx <= fw {
		goto bX
	}
	i = 193
	h = g
	j = fx
	k = N
	l = f
	n = b
	o = p
	goto b
bV:
	lO = m.Env.PyObject_SetItem(m, b, fv, N)
	a = m.M
	fw = lO
	goto bW
bX:
	fy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fy {
		goto ai
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fz
	if fz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	bc = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[94])))
	lQ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[65])))
	lR = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[19])))
	lS = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[95])))
	A = Fn2922(m, bc+745856, lP, lQ, lR, lS)
	a = m.M
	if A == 0 {
		fA = 0
		i = 211
		h = g
		j = fA
		k = fA
		l = f
		n = b
		o = p
		goto b
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	lU = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = b0
	fB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fB + 1
bY:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lW = m.G9
	lX = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[97])))
	if lV != lW {
		goto bZ
	}
	lY = m.Env.PyDict_SetItem(m, b, fC, A)
	a = m.M
	fD = lY
b0:
	fE = 0
	if fE <= fD {
		goto b1
	}
	i = 211
	h = g
	j = fE
	k = A
	l = f
	n = b
	o = p
	goto b
bZ:
	lZ = m.Env.PyObject_SetItem(m, b, fC, A)
	a = m.M
	fD = lZ
	goto b0
b1:
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	fH = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[56])))
	x = Fn2923(m, g, l2, f, b)
	a = m.M
	if x == 0 {
		i = a3
		h = g
		j = fH
		k = 0
		l = f
		n = b
		o = p
		goto b
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[44])))
	bd = Fn2917(m, l5)
	a = m.M
	if bd == 0 {
		i = 32
		h = g
		j = fH
		k = x
		l = f
		n = b
		o = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aN = Fn2918(m, bd, c+52, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ak:
	if aN == 0 {
		i = 32
		h = g
		j = 0
		k = x
		l = f
		n = b
		o = p
		goto b
	}
	Fn2924(m, p, x)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	fM = 0
	fN = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[19])))
	l7 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[56])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, aN)
	a = m.M
	if l8 < fM {
		i = a3
		h = g
		j = aN
		k = x
		l = f
		n = b
		o = fM
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fO {
		goto am
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fP
	if fP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
am:
	fQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fQ {
		goto an
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fR
	if fR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	fS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fS {
		goto ao
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	if fT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	fU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto aq
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fX
	if fX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	fY = 233
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[56])))
	be = Fn2917(m, ma)
	a = m.M
	if be == 0 {
		d = fY
		e = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	aO = Fn2918(m, be, c+52, -2147483648)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ar:
	if aO == 0 {
		d = fY
		e = 1
		goto a
	}
	f1 = 0
	f2 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[19])))
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[57])))
	md = m.Env.PyDict_SetItem(m, mb, mc, aO)
	a = m.M
	if f1 <= md {
		goto b2
	}
	ap = 233
	aq = aO
	ar = f1
i:
	hg = ap
	hh = aq
	hi = ar
	hj = 0
	goto P
b2:
	f3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f3 {
		goto as
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f4
	if f4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[57])))
	O = Fn2917(m, mf)
	a = m.M
	if O == 0 {
		d = 235
		e = 1
		goto a
	}
	mg = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[71])))
	mh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if f6 == 0 {
		goto b3
	}
	mi = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, O, f5, 0)
	a = m.M
	f7 = mi
b4:
	f8 = 0
	if f8 <= f7 {
		goto b5
	}
	ap = 235
	aq = O
	ar = f8
	goto i
b3:
	mj = m.Env.PyObject_SetAttr(m, O, f5, int32(0))
	a = m.M
	f7 = mj
	goto b4
b5:
	f9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f9 {
		goto at
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ga
	if ga != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[57])))
	P = Fn2917(m, ml)
	a = m.M
	if P == 0 {
		d = 236
		e = 1
		goto a
	}
	mm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[98])))
	mn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gc == 0 {
		goto b6
	}
	mo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, P, gb)
	a = m.M
	ah = mo
b7:
	if ah != 0 {
		goto b8
	}
	t = 236
	u = P
	v = 0
	goto d
b6:
	mp = m.Env.PyObject_GetAttr(m, P, gb)
	a = m.M
	ah = mp
	goto b7
b8:
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	mq = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mq
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b1
	mr = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[99])))
	if ai == b1 {
		gk = ah
		goto b9
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gf {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gf + 1
ca:
	aP = m.Env.PyObject_Vectorcall(m, ah, c+52, int32(-2147483648), ai)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gg {
		goto av
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gh
	if gh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	gi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aw:
	if aP != 0 {
		goto cb
	}
	gk = 0
b9:
	B = 236
	C = b1
	D = gk
	goto j
cb:
	gl = 0
	gm = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[19])))
	mt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[58])))
	mu = m.Env.PyDict_SetItem(m, ms, mt, aP)
	a = m.M
	if !(gl <= mu) {
		ap = 236
		aq = aP
		ar = gl
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gn {
		goto ax
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gp
	if gp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ax:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[57])))
	Q = Fn2917(m, mw)
	a = m.M
	if Q == 0 {
		d = 237
		e = 1
		goto a
	}
	mx = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[98])))
	my = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gr == 0 {
		goto cc
	}
	mz = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, Q, gq)
	a = m.M
	aj = mz
cd:
	if aj != 0 {
		goto ce
	}
	t = 237
	u = Q
	v = 0
	goto d
cc:
	mA = m.Env.PyObject_GetAttr(m, Q, gq)
	a = m.M
	aj = mA
	goto cd
ce:
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	gu = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mB
	ak = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[101])))
	if ak == b2 {
		gA = aj
		goto cf
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv + 1
cg:
	aQ = m.Env.PyObject_Vectorcall(m, aj, c+52, int32(-2147483648), ak)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gw {
		goto az
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gx
	if gx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	gy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gy {
		goto aA
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gz
	if gz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	if aQ != 0 {
		goto ch
	}
	gA = 0
cf:
	hc = 237
	hd = gA
	he = b2
ci:
	hf = 0
	aU = hc
	aV = hf
	aW = hf
	aX = hd
	aY = he
	goto k
ch:
	gB = 0
	gC = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[19])))
	mD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[59])))
	mE = m.Env.PyDict_SetItem(m, mC, mD, aQ)
	a = m.M
	if !(gB <= mE) {
		ap = 237
		aq = aQ
		ar = gB
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gD {
		goto aB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE
	if gE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aB:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[57])))
	R = Fn2917(m, mG)
	a = m.M
	if R == 0 {
		d = 238
		e = 1
		goto a
	}
	mH = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[98])))
	mI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gG == 0 {
		goto cj
	}
	mJ = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, R, gF)
	a = m.M
	al = mJ
ck:
	if al != 0 {
		goto cl
	}
	t = 238
	u = R
	v = 0
	goto d
cj:
	mK = m.Env.PyObject_GetAttr(m, R, gF)
	a = m.M
	al = mK
	goto ck
cl:
	gH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gH {
		goto aC
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gI
	if gI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mL
	gJ = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mM
	am = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[102])))
	if am == b3 {
		gP = al
		goto cm
	}
	gK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gK + 1
cn:
	aR = m.Env.PyObject_Vectorcall(m, al, c+52, int32(-2147483648), am)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aD
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	gN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gN {
		goto aE
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gO
	if gO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	if aR != 0 {
		goto co
	}
	gP = 0
cm:
	B = 238
	C = b3
	D = gP
	goto j
co:
	gQ = 0
	gR = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[19])))
	mO = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[60])))
	mP = m.Env.PyDict_SetItem(m, mN, mO, aR)
	a = m.M
	if !(gQ <= mP) {
		ap = 238
		aq = aR
		ar = gQ
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gS {
		goto aF
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gT
	if gT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aF:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[59])))
	S = Fn2917(m, mR)
	a = m.M
	if S == 0 {
		d = 239
		e = 1
		goto a
	}
	mS = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[98])))
	mT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if gV == 0 {
		goto cp
	}
	mU = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, S, gU)
	a = m.M
	an = mU
cq:
	if an != 0 {
		goto cr
	}
	t = 239
	u = S
	v = 0
	goto d
cp:
	mV = m.Env.PyObject_GetAttr(m, S, gU)
	a = m.M
	an = mV
	goto cq
cr:
	gW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gW {
		goto aG
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gX
	if gX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	mW = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mW
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b4
	mX = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[103])))
	if ao == b4 {
		g3 = an
		goto cs
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY + 1
ct:
	aS = m.Env.PyObject_Vectorcall(m, an, c+52, int32(-2147483648), ao)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gZ {
		goto aH
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g0
	if g0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	g1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g1 {
		goto aI
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g2
	if g2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	if aS != 0 {
		goto cu
	}
	g3 = 0
cs:
	hc = 239
	hd = g3
	he = b4
	goto ci
cu:
	g4 = 0
	g5 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[19])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[104])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, aS)
	a = m.M
	if !(g4 <= m0) {
		ap = 239
		aq = aS
		ar = g4
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g6 {
		goto aJ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g7
	if g7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	g8 = 0
	g9 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[19])))
	m2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[105])))
	m3 = m.Env.PyDict_SetItem(m, m1, m2, aT)
	a = m.M
	if !(g8 <= m3) {
		ap = 1
		aq = aT
		ar = g8
		goto i
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ha {
		goto f
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hb
	if hb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
aO:
	nb = m.Env.PyErr_Occurred(m)
	a = m.M
	if nb != 0 {
		goto f
	}
	nc = m.G1
	nd = m.G3
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetString(m, ne, nc+4581)
	a = m.M
	goto f
aQ:
	hP = 0
	goto aR
}
func Fn4238(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4239(m, l0, a, 1)
	return b
}
func Fn6067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, gW, b, gX, d, aR, aS, b5, aT, b6, gY, gZ, g0, aU, b7, g1 int32
	var aV, b8, g2, g3, b9, g4, g5, g6, g7, ca, g8, g9, ha, hb, aW, cb int32
	var hc, aX, cc, hd, aY, cd, he, aZ, ce, hf, a0, cf, hg, a1, cg, hh int32
	var a2, ch, hi, hj, ci, hk, hl, hm, hn, cj, ho, hp, hq, hr, ck, hs int32
	var ht, hu, hv, cl, hw, hx, hy, hz, cm, hA, hB, hC, hD, cn, hE, hF int32
	var hG, hH, co, hI, hJ, hK, hL, cp, hM, hN, hO, a3, cq, hP, a4, cr int32
	var hQ, a5, cs, hR, a6, ct, hS, a7, cu, hT, a8, cv, hU, a9, cw, hV int32
	var ba, cx, hW, bb, cy, hX, bc, cz, hY, bd, cA, hZ, h0, cB, h1, h2 int32
	var h3, be, cC, h4, h5, cD, h6, h7, cE, aq, cF, bf, h8, ar, h9, ia int32
	var ib, as, cG, cH, bg, cI, ic, cJ, bh, cK, id, bi, cL, ie, ig, cM int32
	var ih, ii, ij, ik, cN, il, im, in, io, bj, cO, ip, bk, cP, iq, bl int32
	var cQ, ir, bm, cR, is, bn, cS, it, bo, cT, iu, bp, cU, iv, iw, cV int32
	var ix, iy, iz, iA, cW, iB, iC, iD, iE, cX, iF, iG, iH, iI, cY, iJ int32
	var iK, iL, iM, cZ, iN, iO, iP, iQ, c0, iR, iS, iT, iU, c1, iV, iW int32
	var iX, iY, c2, iZ, i0, i1, bq, c3, i2, br, c4, i3, bs, c5, i4, bt int32
	var c6, i5, bu, c7, i6, bv, c8, i7, bw, c9, i8, bx, da, i9, by, db int32
	var ja, bz, dc, jb, bA, dd, jc, jd, de, je, jf, jg, bB, df, jh, ji int32
	var dg, jj, jk, dh, at, di, au, dj, jl, dk, Z, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, av, E, jw, jx, jy, jz, jA, jB, jC, jD, e int32
	var jE, z, dl, dm, jF, jG, jH, k, f, dn, do, dp, jI, dq, jJ, dr int32
	var jK, N, jL, ds, dt, du, jM, jN, jO, bC, aw, dv, dw, dx, dy, jP int32
	var dz, dA, jQ, dB, jR, dC, jS, jT, dD, bD, dE, jU, bE, jV, aa, dF int32
	var dG, dH, jW, jX, jY, bF, jZ, bG, ab, dI, dJ, dK, j0, bH, j1, ac int32
	var dL, dM, j2, j3, j4, dN, C, j5, dO, j6, dP, j7, j8, A, dQ, dR int32
	var dS, dT, j9, bI, ka, ad, dU, dV, kb, kc, kd, dW, I, ke, kf, ax int32
	var bJ, dX, dY, dZ, d0, O, d1, d2, d3, bK, kg, kh, ae, d4, ay, az int32
	var d5, d6, d7, d8, bL, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ki int32
	var ej, kj, ek, kk, kl, el, em, km, en, kn, eo, ko, kp, ep, eq, kq int32
	var er, kr, es, ks, kt, et, eu, c, ku, kv, kw, ev, kx, ky, kz, ew int32
	var kA, kB, kC, ex, kD, kE, kF, ey, kG, kH, kI, ez, kJ, kK, kL, eA int32
	var kM, kN, kO, eB, kP, kQ, kR, eC, kS, kT, kU, eD, kV, kW, kX, eE int32
	var kY, kZ, k0, eF, k1, k2, k3, eG, k4, k5, k6, eH, k7, k8, k9, eI int32
	var la, lb, lc, eJ, ld, le, lf, eK, lg, lh, li, eL, lj, lk, ll, eM int32
	var lm, ln, lo, eN, lp, lq, lr, ls, lt, lu, F, eO, bM, lv, eP, lw int32
	var eQ, lx, ly, B, eR, eS, lz, lA, bN, lB, lC, bO, bP, eT, eU, eV int32
	var eW, aA, P, eX, eY, bQ, lD, lE, af, eZ, aB, bR, e0, e1, bS, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, lF, lG, lH, fc, lI, lJ, Q int32
	var fd, fe, ff, fg, lK, fh, fi, fj, fk, fl, lL, lM, fm, fn, fo, g int32
	var fp, lN, lO, R, fq, fr, fs, ft, lP, fu, fv, fw, fx, fy, fz, fA int32
	var fB, i, j, fC, S, lQ, lR, lS, fD, lT, lU, lV, fE, lW, lX, lY int32
	var fF, lZ, l4, l5, fG, l6, l7, l8, bT, l9, ma, mb, aC, fH, fI, fJ int32
	var fK, mc, md, me, mf, fL, fM, fN, fO, fP, fQ, bU, J, fR, mg, mh int32
	var mi, fS, fT, ag, D, mj, fU, bV, ah, ai, fV, mk, aD, fW, aj, ml int32
	var mm, T, fX, fY, mn, fZ, f0, G, mo, mp, mq, f1, ak, mr, ms, H int32
	var f2, f3, f4, aE, mt, f5, mu, f6, mv, mw, K, f7, f8, U, mx, my int32
	var aF, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, bW, bX, bY, aG, bZ int32
	var gj, gk, b0, b1, h, gl, t, u, o, v, w, x, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, b2, V, W, gw, gx, gy, gz, al, am, an, ao int32
	var ap, gA, l, p, q, n, r, s, y, aH, gB, gC, gD, gE, gF, gG int32
	var aI, gH, gI, gJ, b3, aJ, aK, aL, aM, aN, gK, gL, aO, X, L, Y int32
	var gM, gN, gO, gP, gQ, gR, b4, aP, gS, gT, gU, gV int32
	_, _, _ = ib, jL, jO
	aQ = 0
	gW = m.G0
	b = gW - 368
	m.G0 = b
	base.MemoryFill(m, b+208, aQ, int32(140))
	gX = m.G1
	base.MemoryCopy(m, b+64, gX+799152, int32(144))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aQ {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto l
	}
	if aR == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 87280
	jL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	ds = N + 7696
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	if l2 < 1 {
		goto az
	}
	dt = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dt
	if l2 < 1 {
		goto aB
	}
	du = N + 29060
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	jM = m.G16
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_Format(m, jN, N+106803, b)
	a = m.M
l:
	bC = 0
aD:
	aw = *(*int32)(unsafe.Add(a, uint32(b+208+bC)))
	if aw == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	dx = bC + 4
	if dx != 140 {
		bC = dx
		goto aD
	}
	dy = m.G1
	Fn5981(m, dy+83141, 500, dy+1665)
	a = m.M
	gV = 0
aE:
	m.G0 = b + 368
	return gV
z:
	dA = 0
	if dA <= dz {
		goto aF
	}
	V = dA
	W = 551
d:
	gw = V
	gx = f
	gy = e
	gz = W
aG:
	al = gw
	am = gx
	an = 0
	ao = gy
	ap = gz
f:
	gA = 0
	l = gA
	p = al
	q = am
	n = gA
	r = an
	s = ao
	y = ap
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aH == 0 {
		goto n
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gB {
		goto n
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gC
	if gC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gD {
		goto o
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gE
	if gE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gF {
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gG
	if gG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aI == 0 {
		goto q
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gH {
		goto q
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gI
	if gI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	gJ = m.G1
	Fn5981(m, gJ+83141, y, gJ+1665)
	a = m.M
	b3 = 0
	if p == b3 {
		aO = b3
		X = q
		L = r
		Y = s
		goto r
	}
	aJ = b3
	aK = p
	aL = q
	aM = r
	aN = s
aH:
	gK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gK {
		aO = aJ
		X = aL
		L = aM
		Y = aN
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gL
	if gL != 0 {
		aO = aJ
		X = aL
		L = aM
		Y = aN
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aO = aJ
	X = aL
	L = aM
	Y = aN
r:
	if L == 0 {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto A
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gQ {
		goto B
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gR
	if gR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	b4 = 0
aI:
	aP = *(*int32)(unsafe.Add(a, uint32(b+208+b4)))
	if aP == 0 {
		goto t
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gS {
		goto t
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gT
	if gT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	gU = b4 + 4
	if gU != 140 {
		b4 = gU
		goto aI
	}
	gV = aO
	goto aE
aJ:
	jP = m.Env.PyObject_SetAttr(m, k, dq, dm)
	a = m.M
	dz = jP
	goto z
g:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+340))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+336))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+328))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+324))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+316))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+308))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	js = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+292))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	E = *(*int32)(unsafe.Add(a, uint32(b)+280))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	z = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	f = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dp + 1
aL:
	jI = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[106])))
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(jJ)+76))
	if dr == 0 {
		goto aJ
	}
	jK = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, k, dq, dm)
	a = m.M
	dz = jK
	goto z
w:
	switch l2 + -1 {
	case 0:
		cH = aQ
		goto C
	case 1:
		goto aM
	default:
		goto aw
	}
x:
	gY = m.G1
	gZ = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, aR, gY+87280)
	a = m.M
	if gZ < 0 {
		goto l
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if g0 != 0 {
		goto aN
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aU
aN:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if g1 != 0 {
		goto aP
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b8 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b8 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV
aP:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if g2 != 0 {
		goto aR
	}
	g3 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < b9 {
		goto aS
	}
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g4))) = b9 + 1
aS:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g5
aR:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if g6 != 0 {
		goto aT
	}
	g7 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < ca {
		goto aU
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = ca + 1
aU:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g9
aT:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ha != 0 {
		goto aV
	}
	hb = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[107])))
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cb + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aW
aV:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hc != 0 {
		goto aX
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cc + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aX
aX:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if hd != 0 {
		goto aZ
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cd + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aY
aZ:
	he = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if he != 0 {
		goto a1
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ce + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aZ
a1:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if hf != 0 {
		goto a3
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cf {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a0
a3:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if hg != 0 {
		goto a5
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cg {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cg + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a1
a5:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hh != 0 {
		goto a7
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ch {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ch + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a2
a7:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if hi != 0 {
		goto a9
	}
	hj = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ci {
		goto ba
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = ci + 1
ba:
	hl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hl
a9:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if hm != 0 {
		goto bb
	}
	hn = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < cj {
		goto bc
	}
	ho = m.G5
	*(*int32)(unsafe.Add(a, uint32(ho))) = cj + 1
bc:
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hp
bb:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if hq != 0 {
		goto bd
	}
	hr = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < ck {
		goto be
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = ck + 1
be:
	ht = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ht
bd:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if hu != 0 {
		goto bf
	}
	hv = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < cl {
		goto bg
	}
	hw = m.G5
	*(*int32)(unsafe.Add(a, uint32(hw))) = cl + 1
bg:
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hx
bf:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if hy != 0 {
		goto bh
	}
	hz = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < cm {
		goto bi
	}
	hA = m.G5
	*(*int32)(unsafe.Add(a, uint32(hA))) = cm + 1
bi:
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hB
bh:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if hC != 0 {
		goto bj
	}
	hD = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < cn {
		goto bk
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = cn + 1
bk:
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hF
bj:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if hG != 0 {
		goto bl
	}
	hH = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < co {
		goto bm
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = co + 1
bm:
	hJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hJ
bl:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if hK != 0 {
		goto bn
	}
	hL = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < cp {
		goto bo
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = cp + 1
bo:
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hN
bn:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hO != 0 {
		goto bp
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cq + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a3
bp:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if hP != 0 {
		goto br
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cr {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a4
br:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hQ != 0 {
		goto bt
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cs {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cs + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a5
bt:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if hR != 0 {
		goto bv
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ct {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ct + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a6
bv:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if hS != 0 {
		goto bx
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a7
bx:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if hT != 0 {
		goto bz
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cv + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a8
bz:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if hU != 0 {
		goto bB
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cw {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cw + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a9
bB:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if hV != 0 {
		goto bD
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cx {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cx + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ba
bD:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if hW != 0 {
		goto bF
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cy + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bb
bF:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if hX != 0 {
		goto bH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cz {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cz + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bc
bH:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if hY != 0 {
		goto bJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bd
bJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if hZ != 0 {
		goto bL
	}
	h0 = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < cB {
		goto bM
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = cB + 1
bM:
	h2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = h2
bL:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if h3 != 0 {
		goto bN
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = be
bN:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if h4 != 0 {
		goto bP
	}
	h5 = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < cD {
		goto bQ
	}
	h6 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h6))) = cD + 1
bQ:
	h7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h7
bP:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cE != 0 {
		bf = cE
		goto bR
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cF + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aq
	bf = aq
bR:
	if l2 != 0 {
		au = bf
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if h8 != 0 {
		au = bf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 107423
	h9 = m.G16
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, ar+106803, b+32)
	a = m.M
	goto l
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b6 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aT
	goto x
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b5 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b5 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aS
	goto y
C:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cI {
		cJ = cH
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cI + 1
	ic = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cJ = ic
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bg
	if cJ != 0 {
		goto bW
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cK + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bh
bW:
	id = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if id != 0 {
		goto bY
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cL {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cL + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bi
bY:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ie != 0 {
		goto b0
	}
	ig = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < cM {
		goto b1
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = cM + 1
b1:
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ii
b0:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ij != 0 {
		goto b2
	}
	ik = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < cN {
		goto b3
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = cN + 1
b3:
	im = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = im
b2:
	in = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if in != 0 {
		goto b4
	}
	io = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[107])))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cO {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bj
b4:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ip != 0 {
		goto b6
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cP {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cP + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bk
b6:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if iq != 0 {
		goto b8
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cQ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cQ + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bl
b8:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ir != 0 {
		goto ca
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cR + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bm
ca:
	is = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if is != 0 {
		goto cc
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bn
cc:
	it = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if it != 0 {
		goto ce
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cT {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cT + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bo
ce:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if iu != 0 {
		goto cg
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cU {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cU + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp
cg:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if iv != 0 {
		goto ci
	}
	iw = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < cV {
		goto cj
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = cV + 1
cj:
	iy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iy
ci:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if iz != 0 {
		goto ck
	}
	iA = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < cW {
		goto cl
	}
	iB = m.G5
	*(*int32)(unsafe.Add(a, uint32(iB))) = cW + 1
cl:
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iC
ck:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if iD != 0 {
		goto cm
	}
	iE = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < cX {
		goto cn
	}
	iF = m.G5
	*(*int32)(unsafe.Add(a, uint32(iF))) = cX + 1
cn:
	iG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iG
cm:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if iH != 0 {
		goto co
	}
	iI = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < cY {
		goto cp
	}
	iJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iJ))) = cY + 1
cp:
	iK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iK
co:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if iL != 0 {
		goto cq
	}
	iM = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < cZ {
		goto cr
	}
	iN = m.G5
	*(*int32)(unsafe.Add(a, uint32(iN))) = cZ + 1
cr:
	iO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iO
cq:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if iP != 0 {
		goto cs
	}
	iQ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < c0 {
		goto ct
	}
	iR = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR))) = c0 + 1
ct:
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iS
cs:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if iT != 0 {
		goto cu
	}
	iU = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < c1 {
		goto cv
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = c1 + 1
cv:
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iW
cu:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if iX != 0 {
		goto cw
	}
	iY = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < c2 {
		goto cx
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = c2 + 1
cx:
	i0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i0
cw:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if i1 != 0 {
		goto cy
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bq
cy:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if i2 != 0 {
		goto cA
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = br
cA:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if i3 != 0 {
		goto cC
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c5 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bs
cC:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if i4 != 0 {
		goto cE
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = c6 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bt
cE:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if i5 != 0 {
		goto cG
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c7 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c7 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bu
cG:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if i6 != 0 {
		goto cI
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c8 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c8 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bv
cI:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if i7 != 0 {
		goto cK
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c9 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c9 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bw
cK:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if i8 != 0 {
		goto cM
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	da = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < da {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = da + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bx
cM:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if i9 != 0 {
		goto cO
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+72))
	db = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < db {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = db + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = by
cO:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ja != 0 {
		goto cQ
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dc {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dc + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bz
cQ:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if jb != 0 {
		goto cS
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+80))
	dd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dd {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dd + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bA
cS:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if jc != 0 {
		goto cU
	}
	jd = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < de {
		goto cV
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = de + 1
cV:
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jf
cU:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if jg != 0 {
		goto cW
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+84))
	df = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < df {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = df + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bB
cW:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if jh != 0 {
		goto cY
	}
	ji = m.G26
	dg = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < dg {
		goto cZ
	}
	jj = m.G26
	*(*int32)(unsafe.Add(a, uint32(jj))) = dg + 1
cZ:
	jk = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jk
cY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dh != 0 {
		au = dh
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+88))
	di = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < di {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = di + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = at
	au = at
	goto g
aM:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cG + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = as
	cH = as
	goto C
ax:
	ds = N + 8377
	goto ay
az:
	dt = 1
	goto aA
aB:
	du = N + 107423
	goto aC
aF:
	jQ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[108])))
	jR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if dC == 0 {
		goto c2
	}
	jS = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, k, dB, dl)
	a = m.M
	dD = jS
c3:
	bD = 0
	if bD <= dD {
		goto c4
	}
	V = bD
	W = 552
	goto d
c2:
	jT = m.Env.PyObject_SetAttr(m, k, dB, dl)
	a = m.M
	dD = jT
	goto c3
c4:
	dE = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[109])))
	bE = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[110])))
	jV = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, jU, bE, jV)
	a = m.M
	if aa == 0 {
		goto c5
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dF < 1073741824 {
		goto c6
	}
	if Z != aa {
		goto u
	}
e:
	ki = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[111])))
	kj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(kj)+76))
	if ek == 0 {
		goto c7
	}
	kk = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, k, ej, Z)
	a = m.M
	el = kk
c8:
	em = 0
	if em <= el {
		goto c9
	}
	V = em
	W = 559
	goto d
D:
	V = bD
	W = 553
	goto d
E:
	V = 0
	W = 554
	goto d
F:
	b2 = 0
	l = A
	p = b2
	q = f
	n = b2
	r = b2
	s = e
	y = 556
	goto b
G:
	al = 0
	am = f
	an = eu
	ao = e
	ap = gv
	goto f
H:
	gu = 0
	l = gu
	p = gp
	q = gq
	n = gr
	r = gu
	s = gs
	y = gt
	goto b
u:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dJ
	dK = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[109])))
	bH = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[112])))
	j1 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, j0, bH, j1)
	a = m.M
	if ac == dJ {
		goto da
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dL {
		C = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL + 1
	C = ac
I:
	j5 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[113])))
	j6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if dP == 0 {
		goto db
	}
	j7 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, C, dO)
	a = m.M
	A = j7
dc:
	dQ = 554
	if A != 0 {
		goto dd
	}
	gp = 0
	gq = f
	gr = C
	gs = e
	gt = dQ
	goto H
J:
	if 1073741823 < bG {
		goto K
	}
	dI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI
	if dI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	if Z != ab {
		goto u
	}
	goto e
c5:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto de
	}
	jW = m.G20
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, dH, jX)
	a = m.M
	if jY == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	bF = Fn5984(m, bE)
	a = m.M
	if bF == 0 {
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = jZ
	ab = bF
	goto J
c6:
	dG = dF + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG
	bG = dG
	ab = aa
	goto J
K:
	if Z == ab {
		goto e
	}
	goto u
da:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto df
	}
	j2 = m.G20
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, dM, j3)
	a = m.M
	if j4 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	dN = Fn5984(m, bH)
	a = m.M
	if dN == 0 {
		goto E
	}
	C = dN
	goto I
db:
	j8 = m.Env.PyObject_GetAttr(m, C, dO)
	a = m.M
	A = j8
	goto dc
dd:
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto L
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	dT = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[109])))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[114])))
	ka = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, j9, bI, ka)
	a = m.M
	if ad == 0 {
		goto dg
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dU {
		I = ad
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU + 1
	I = ad
M:
	ke = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kf = m.G32
	if ke == kf {
		goto dh
	}
	O = A
	d1 = 0
	d2 = b + 64 | 4
	d3 = -2147483647
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bK = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kh
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ae
	if ae == 0 {
		ee = O
		ef = I
		goto dj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d4 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = d4 + 1
dk:
	ay = m.Env.PyObject_Vectorcall(m, O, d2, d3, ae)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if az == 0 {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d5 {
		goto v
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d6
	if d6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
O:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if ay != 0 {
		goto dl
	}
	ee = 0
	ef = eb
dj:
	eg = 0
	l = ee
	p = eg
	q = f
	n = ef
	r = eg
	s = e
	y = dQ
	goto b
dg:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto dm
	}
	kb = m.G20
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, dV, kc)
	a = m.M
	if kd == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	dW = Fn5984(m, bI)
	a = m.M
	if dW == 0 {
		goto F
	}
	I = dW
	goto M
dh:
	ax = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ax
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dX + 1
dn:
	dY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dY + 1
do:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		goto Q
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	O = bJ
	d1 = ax
	d2 = b + 64
	d3 = 2
	goto di
dl:
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eh {
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei
	if ei != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
c7:
	kl = m.Env.PyObject_SetAttr(m, k, ej, Z)
	a = m.M
	el = kl
	goto c8
c9:
	km = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[118])))
	kn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kn)+76))
	if eo == 0 {
		goto dp
	}
	ko = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, k, en, dj)
	a = m.M
	ep = ko
dq:
	eq = 0
	if eq <= ep {
		goto dr
	}
	V = eq
	W = 560
	goto d
dp:
	kp = m.Env.PyObject_SetAttr(m, k, en, dj)
	a = m.M
	ep = kp
	goto dq
dr:
	kq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[119])))
	kr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kr)+76))
	if es == 0 {
		goto ds
	}
	ks = m.T0[es].(func(*base.Module, int32, int32, int32) int32)(m, k, er, dk)
	a = m.M
	et = ks
dt:
	eu = 0
	if eu <= et {
		goto du
	}
	gv = 561
	goto G
ds:
	kt = m.Env.PyObject_SetAttr(m, k, er, dk)
	a = m.M
	et = kt
	goto dt
du:
	c = m.Env.X_PyDict_NewPresized(m, int32(20))
	a = m.M
	if c == 0 {
		gv = 563
		goto G
	}
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[120])))
	kw = m.Env.PyDict_SetItem(m, c, kv, jH)
	a = m.M
	if 0 <= kw {
		goto dv
	}
	gl = 0
dw:
	t = f
	u = 0
	o = c
	v = gl
	w = e
	x = 563
c:
	gm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gm {
		goto R
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gn
	if gn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	gp = v
	gq = t
	gr = u
	gs = w
	gt = x
	goto H
dv:
	ev = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[121])))
	kz = m.Env.PyDict_SetItem(m, c, ky, jG)
	a = m.M
	if kz < ev {
		h = ev
		goto a
	}
	ew = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[122])))
	kC = m.Env.PyDict_SetItem(m, c, kB, z)
	a = m.M
	if kC < ew {
		h = ew
		goto a
	}
	ex = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[123])))
	kF = m.Env.PyDict_SetItem(m, c, kE, jD)
	a = m.M
	if kF < ex {
		h = ex
		goto a
	}
	ey = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[124])))
	kI = m.Env.PyDict_SetItem(m, c, kH, jC)
	a = m.M
	if kI < ey {
		h = ey
		goto a
	}
	ez = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[125])))
	kL = m.Env.PyDict_SetItem(m, c, kK, jm)
	a = m.M
	if kL < ez {
		h = ez
		goto a
	}
	eA = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[126])))
	kO = m.Env.PyDict_SetItem(m, c, kN, jB)
	a = m.M
	if kO < eA {
		h = eA
		goto a
	}
	eB = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[127])))
	kR = m.Env.PyDict_SetItem(m, c, kQ, jA)
	a = m.M
	if kR < eB {
		h = eB
		goto a
	}
	eC = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[128])))
	kU = m.Env.PyDict_SetItem(m, c, kT, jz)
	a = m.M
	if kU < eC {
		h = eC
		goto a
	}
	eD = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[129])))
	kX = m.Env.PyDict_SetItem(m, c, kW, jy)
	a = m.M
	if kX < eD {
		h = eD
		goto a
	}
	eE = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[130])))
	k0 = m.Env.PyDict_SetItem(m, c, kZ, jx)
	a = m.M
	if k0 < eE {
		h = eE
		goto a
	}
	eF = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[131])))
	k3 = m.Env.PyDict_SetItem(m, c, k2, jw)
	a = m.M
	if k3 < eF {
		h = eF
		goto a
	}
	eG = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[132])))
	k6 = m.Env.PyDict_SetItem(m, c, k5, jv)
	a = m.M
	if k6 < eG {
		h = eG
		goto a
	}
	eH = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[133])))
	k9 = m.Env.PyDict_SetItem(m, c, k8, jt)
	a = m.M
	if k9 < eH {
		h = eH
		goto a
	}
	eI = 0
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[134])))
	lc = m.Env.PyDict_SetItem(m, c, lb, js)
	a = m.M
	if lc < eI {
		h = eI
		goto a
	}
	eJ = 0
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[135])))
	lf = m.Env.PyDict_SetItem(m, c, le, jr)
	a = m.M
	if lf < eJ {
		h = eJ
		goto a
	}
	eK = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[136])))
	li = m.Env.PyDict_SetItem(m, c, lh, jq)
	a = m.M
	if li < eK {
		h = eK
		goto a
	}
	eL = 0
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[137])))
	ll = m.Env.PyDict_SetItem(m, c, lk, jp)
	a = m.M
	if ll < eL {
		h = eL
		goto a
	}
	eM = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[138])))
	lo = m.Env.PyDict_SetItem(m, c, ln, jo)
	a = m.M
	if lo < eM {
		h = eM
		goto a
	}
	eN = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[139])))
	lr = m.Env.PyDict_SetItem(m, c, lq, jn)
	a = m.M
	if lr < eN {
		h = eN
		goto a
	}
	ls = m.G5
	if av == ls {
		goto h
	}
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[112])))
	F = Fn5963(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = F
	eO = 585
	bM = 0
	if F == bM {
		goto S
	}
	lv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[113])))
	lw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if eQ == 0 {
		goto dx
	}
	lx = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, F, eP)
	a = m.M
	B = lx
dy:
	if B == 0 {
		goto S
	}
	eR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[114])))
	bN = Fn5963(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bN
	if bN != 0 {
		goto dz
	}
	l = 0
	p = c
	q = f
	n = B
	r = bM
	s = e
	y = 587
	goto b
a:
	gl = h
	goto dw
S:
	al = c
	am = f
	an = bM
	ao = e
	ap = eO
	goto f
h:
	fb = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[140])))
	lH = m.Env.PyDict_SetItem(m, c, lG, jl)
	a = m.M
	if fb <= lH {
		goto dA
	}
	al = c
	am = f
	an = fb
	ao = e
	ap = 590
	goto f
dx:
	ly = m.Env.PyObject_GetAttr(m, F, eP)
	a = m.M
	B = ly
	goto dy
dz:
	lB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lC = m.G32
	if lB == lC {
		goto dB
	}
	aA = 0
	P = B
	eX = b + 64 | 4
	eY = -2147483647
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bQ = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lE
	af = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = af
	if af == 0 {
		e7 = aA
		e8 = P
		goto dD
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eZ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ + 1
dE:
	aB = m.Env.PyObject_Vectorcall(m, P, eX, eY, af)
	a = m.M
	Fn5952(m, aA)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+360))
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e0 {
		goto U
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = e1
	if e1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+364))
	e2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < e2 {
		goto V
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e3
	if e3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto W
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if aB != 0 {
		goto dF
	}
	e6 = 0
	e7 = e6
	e8 = e6
dD:
	l = e7
	p = c
	q = f
	n = e8
	r = 0
	s = e
	y = eO
	goto b
dB:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eT {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eT + 1
dG:
	eU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eU {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eU + 1
dH:
	eV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	aA = bP
	P = bO
	eX = b + 64
	eY = 2
	goto dC
dF:
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e9 {
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fa
	if fa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
dA:
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fc {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fc + 1
dI:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[110])))
	Q = Fn5963(m, lJ)
	a = m.M
	if Q != 0 {
		goto dJ
	}
	b1 = 0
Y:
	t = f
	u = b1
	o = e
	v = c
	w = e
	x = 591
	goto c
dJ:
	fd = Fn6039(m, e, Q)
	a = m.M
	if fd < 0 {
		b1 = Q
		goto Y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto Z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if fd != 0 {
		goto dK
	}
	fg = 0
	lK = m.G5
	fh = Fn6039(m, e, lK)
	a = m.M
	if fh < fg {
		b1 = fg
		goto Y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto aa
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if fh != 0 {
		goto i
	}
	g = e
j:
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fp {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fp + 1
dL:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[110])))
	R = Fn5963(m, lO)
	a = m.M
	if R != 0 {
		goto dM
	}
	b0 = 0
ab:
	t = f
	u = b0
	o = f
	v = c
	w = g
	x = 593
	goto c
i:
	lL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+87)))
	if lM&16 != 0 {
		goto dN
	}
	g = e
	goto j
dK:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto i
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto i
dN:
	fm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fm {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fm + 1
dO:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fn {
		g = z
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fo
	if fo != 0 {
		g = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = z
	goto j
dM:
	fq = Fn6039(m, f, R)
	a = m.M
	if fq < 0 {
		b0 = R
		goto ab
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fr {
		goto ac
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fs
	if fs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	if fq != 0 {
		goto dP
	}
	ft = 0
	lP = m.G5
	fu = Fn6039(m, f, lP)
	a = m.M
	if fu < ft {
		b0 = ft
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fv {
		goto ad
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fw
	if fw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if fu != 0 {
		goto k
	}
	i = f
dQ:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto dR
	}
	gw = c
	gx = i
	gy = g
	gz = 597
	goto aG
k:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fz + 1
dS:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fA {
		goto ae
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fB
	if fB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	i = z
	goto dQ
dP:
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fx {
		goto k
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fy
	if fy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
dR:
	fC = 0
	S = 597
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[142])))
	lS = m.Env.PyDict_SetItem(m, j, lR, jF)
	a = m.M
	if !(fC <= lS) {
		t = i
		u = fC
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fD = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[143])))
	lV = m.Env.PyDict_SetItem(m, j, lU, jE)
	a = m.M
	if !(fD <= lV) {
		t = i
		u = fD
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fE = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[144])))
	lY = m.Env.PyDict_SetItem(m, j, lX, i)
	a = m.M
	if !(fE <= lY) {
		t = i
		u = fE
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fF = 0
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[145])))
	l5 = m.Env.PyDict_SetItem(m, j, l4, g)
	a = m.M
	if !(fF <= l5) {
		t = i
		u = fF
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fG = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[146])))
	l8 = m.Env.PyDict_SetItem(m, j, l7, ju)
	a = m.M
	if !(fG <= l8) {
		t = i
		u = fG
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	bT = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[147])))
	mb = m.Env.PyDict_SetItem(m, j, ma, au)
	a = m.M
	if !(bT <= mb) {
		t = i
		u = bT
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	aC = Fn6040(m, c, j)
	a = m.M
	if aC == 0 {
		t = i
		u = bT
		o = j
		v = c
		w = g
		x = 595
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fH {
		goto af
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fI
	if fI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto ag
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ag:
	mc = m.G26
	if E == mc {
		goto ah
	}
	md = m.G14
	if E == md {
		goto ah
	}
	me = m.G5
	if E != me {
		goto dT
	}
ah:
	mf = m.G26
	fN = base.B2i32(E == mf)
dU:
	if fN == 0 {
		goto dV
	}
	fO = *(*int32)(unsafe.Add(a, uint32(E)))
	if fO < 1073741824 {
		fQ = fO
		bU = E
		goto ai
	}
	J = E
aj:
	fR = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[148])))
	mi = m.Env.PyDict_SetItem(m, c, mh, J)
	a = m.M
	if fR <= mi {
		goto dW
	}
	l = 0
	p = c
	q = i
	n = J
	r = fR
	s = g
	y = 605
	goto b
dT:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fL <= fM {
		fN = fM
		goto dU
	}
	al = c
	am = i
	an = fL
	ao = g
	ap = 605
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(bU))) = fQ + 1
	J = bU
	goto aj
dV:
	fP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fP {
		J = av
		goto aj
	}
	fQ = fP
	bU = av
	goto ai
dW:
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto ak
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fT
	if fT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	ag = 0
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == ag {
		bY = ag
		aG = ag
		bZ = ag
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	mj = m.Env.PyDict_Size(m, c)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fU + 1
dX:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bV
	ah = bV
	ai = bV
am:
	fV = 1
	mk = Fn6041(m, c, mj, b+356, b+364, b+360, fV)
	a = m.M
	switch mk + fV {
	case 0:
		bY = ah
		aG = c
		bZ = ai
		goto al
	case 1:
		goto dY
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Fn5952(m, ai)
	a = m.M
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fW
	aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn5952(m, ah)
	a = m.M
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[110])))
	T = Fn5963(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = T
	if T == fW {
		goto dZ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	if aj == T {
		ah = aj
		ai = aD
		goto am
	}
	mn = m.Env.PyDict_SetItem(m, D, aD, aj)
	a = m.M
	if mn == 0 {
		ah = aj
		ai = aD
		goto am
	}
dZ:
	bY = aj
	aG = c
	bZ = aD
al:
	Fn5952(m, bZ)
	a = m.M
	Fn5952(m, bY)
	a = m.M
	gj = 607
	gk = 0
	if aG == gk {
		l = gk
		p = c
		q = i
		n = D
		r = ag
		s = g
		y = gj
		goto b
	}
	t = i
	u = D
	o = aG
	v = c
	w = g
	x = gj
	goto c
dY:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	Fn5952(m, ai)
	a = m.M
	Fn5952(m, ah)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = G
	if G != 0 {
		goto d0
	}
	mo = m.G1
	mp = m.G6
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	m.Env.PyErr_SetString(m, mq, mo+53166)
	a = m.M
	bW = 0
	bX = 609
ap:
	l = bW
	p = c
	q = i
	n = 0
	r = D
	s = g
	y = bX
	goto b
d0:
	f1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f1 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f1 + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = Fn5978(m, ms, b+68, -2147483646)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f2 {
		goto aq
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f3
	if f3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f4
	aE = 609
	if H == f4 {
		bW = ak
		bX = aE
		goto ap
	}
	mt = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[150])))
	mu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if f6 == 0 {
		goto d2
	}
	mv = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, H, f5)
	a = m.M
	K = mv
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = K
	if K != 0 {
		goto d4
	}
	l = ak
	p = c
	q = i
	n = H
	r = D
	s = g
	y = aE
	goto b
d2:
	mw = m.Env.PyObject_GetAttr(m, H, f5)
	a = m.M
	K = mw
	goto d3
d4:
	f7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f7 {
		goto ar
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f8
	if f8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	U = m.Env.PyDict_Copy(m, D)
	a = m.M
	if U == 0 {
		bW = ak
		bX = aE
		goto ap
	}
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[151])))
	aF = Fn6042(m, K, my, U)
	a = m.M
	if aF == 0 {
		l = ak
		p = c
		q = i
		n = U
		r = D
		s = g
		y = aE
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f9 {
		goto as
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ga
	if ga != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gb {
		goto at
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gc
	if gc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	gd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	gf = m.G5
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < gg {
		gi = gf
		goto d5
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = gg + 1
	gi = gh
d5:
	aJ = gi
	aK = c
	aL = i
	aM = D
	aN = g
	goto aH
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, jd, b, je, b8, b9, ds, ca, jf, jg, ae, bi, jh, ji, jj, bj int32
	var dt, c, bk, jk, du, jl, dv, jm, bl, jn, jo, jp, dw, dx, jq, G int32
	var dy, bm, jr, js, O, dz, cb, dA, dB, dC, dD, af, jt, dE, ju, dF int32
	var jv, jw, ag, dG, P, dH, dI, dJ, jx, bn, jy, dK, jz, jA, bo, ah int32
	var jB, dL, jC, jD, N, ai, jE, dM, dN, aj, jF, dO, dP, jG, jH, dQ int32
	var h, jI, dR, dS, ak, dT, dU, dV, bp, jJ, al, dW, jK, bq, cc, dX int32
	var dY, dZ, d0, aQ, aF, d1, d2, cd, br, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, aR, jL, ce, am, jM, ed, cf, ee, cg, ef, jN, bs, x int32
	var y, jO, eg, jP, eh, jQ, jR, E, ei, bt, jS, jT, f, ej, ch, ek int32
	var el, em, en, Q, eo, ep, jU, eq, jV, er, jW, jX, an, es, ci, et int32
	var eu, ev, jY, ew, jZ, ex, j0, j1, bu, cj, d, j2, ey, j3, ez, j4 int32
	var j5, R, eA, j6, eB, j7, eC, j8, j9, z, eD, eE, eF, ka, kb, eG int32
	var eH, eI, bv, kc, eJ, kd, ck, bw, bx, by, eK, bz, bA, aS, bB, o int32
	var g, ao, S, ap, ke, kf, eL, kg, cl, eM, cm, eN, eO, cn, bC, co int32
	var eP, kh, ki, kj, eQ, eR, kk, eS, kl, eT, km, kn, T, aT, aU, ko int32
	var eU, kp, eV, kq, kr, A, eW, eX, eY, ks, kt, eZ, e0, e1, bD, ku int32
	var e2, kv, bE, cp, bF, bG, e3, bH, bI, aV, cq, U, B, H, aq, ac int32
	var kw, kx, e4, ky, cr, e5, cs, e6, e7, ct, bJ, cu, e8, kz, kA, kB int32
	var e9, fa, fb, kC, fc, kD, fd, kE, kF, fe, ff, kG, fg, kH, fh, kI int32
	var kJ, fi, fj, fk, cv, cw, cx, w, fl, fm, fn, fo, kK, cy, kL, aW int32
	var fp, fq, kM, kN, kO, fr, cz, fs, aX, bK, ft, fu, fv, fw, kP, fx int32
	var kQ, fy, kR, kS, C, fz, kT, fA, kU, fB, kV, kW, ar, kX, kY, as int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, kZ, cA, k0, aY, fM, fN int32
	var k1, k2, k3, cB, cC, at, k4, fO, k5, fP, k6, k7, au, k8, k9, cD int32
	var aZ, fQ, fR, cE, cF, fS, fT, V, bL, bM, la, av, fU, bN, I, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, cG, f3, f4, f5, f6, f7, f8, f9, lb int32
	var lc, aG, ga, gb, gc, ld, gd, ge, gf, gg, le, gh, cH, gi, gj, gk int32
	var gl, gm, cI, cJ, cK, gn, a0, a1, a2, J, gp, gq, gr, gs, lf, lg int32
	var i, gt, gu, W, a3, gv, gw, lh, gx, li, cL, lj, a4, gy, gz, lk int32
	var ll, lm, gA, cM, a5, gB, gC, gD, gE, cN, ln, gF, lo, gG, lp, lq int32
	var e, lr, ls, lt, lu, gH, gI, gJ, aw, gK, gL, F, gM, gN, gO, gP int32
	var lv, cO, lw, a6, gQ, gR, lx, ly, lz, gS, K, lA, gT, lB, gU, lC int32
	var lD, bO, lE, gV, lF, gW, lG, lH, X, lI, gX, lJ, gY, lK, lL, aH int32
	var gZ, g0, lM, lN, cP, cQ, g1, g2, g3, g4, a7, aI, g5, g6, g7, lO int32
	var g8, g9, cR, ha, hb, hc, hd, he, hf, aJ, lP, hg, lQ, hh, lR, lS int32
	var hi, hj, hk, hl, hm, cS, hn, bP, ho, lT, lU, hp, lV, lW, lX, hq int32
	var hr, ax, bQ, bR, bS, bT, bU, cT, bV, hs, bW, ht, hu, hv, hw, hx int32
	var hy, lY, hz, lZ, hA, l4, l5, l6, hB, l7, l8, l9, ma, aK, hC, hD int32
	var hE, hF, hG, cU, hH, hI, hJ, hK, hL, hM, hN, hO, hP, cV, cW, cX int32
	var cY, cZ, c0, hQ, hR, hS, hT, hU, hV, hW, hX, c1, ad, bX, bY, Y int32
	var p, q, r, j, s, t, k, D, u, l, n, v, bZ, hY, hZ, h0 int32
	var b0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, b1, ic, id, ie int32
	var aL, Z, aM, aN, mb, ig, mc, md, me, ih, mf, mg, mh, mi, L, ii int32
	var ij, ik, il, mj, mk, ml, mm, mn, c2, im, in, mo, b2, a8, io, b3 int32
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, b4, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, c3, c4, c5, c6, c7 int32
	var c8, c9, da, aa, ab, aO, db, dc, dd, de, df, aP, dg, dh, di, b5 int32
	var iP, iQ, iR, iS, b6, iT, iU, iV, dj, dk, dl, dm, dn, do, dp, dq int32
	var a9, ba, bb, bc, bd, be, bf, bg, iW, iX, ay, az, aA, aB, aC, aD int32
	var aE, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, b7, ja, jb int32
	var jc, bh int32
	var mp int64
	_, _ = jj, jp
	dr = 0
	jd = m.G0
	b = jd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	je = m.G1
	mp = *(*int64)(unsafe.Add(a, uint32(je)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mp
	if l3 == dr {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto c
	}
	if b8 == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + 24544
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl + 107423
	jn = m.G16
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, bl+106803, b)
	a = m.M
c:
	jc = m.G1
	Fn6255(m, jc+24512, 1878, jc+2714)
	a = m.M
	bh = 0
e:
	m.G0 = b + 80
	return bh
ak:
	if G != 0 {
		goto bt
	}
	dD = 0
bu:
	af = 0
	db = af
	dc = af
	dd = af
	de = af
	df = 1879
	aP = dD
	dg = af
	dh = af
	di = af
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b5 == 0 {
		goto k
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iP {
		goto k
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iQ
	if iQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
k:
	if aP == 0 {
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iR {
		goto l
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iS
	if iS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
l:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b6 == 0 {
		goto m
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iT {
		goto m
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iU
	if iU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
m:
	iV = m.G1
	Fn6255(m, iV+24512, df, iV+2714)
	a = m.M
	dj = db
	dk = dc
	dl = 0
	dm = dd
	dn = de
	do = dg
	dp = dh
	dq = di
bv:
	if dj == 0 {
		ay = dk
		az = dl
		aA = dm
		aB = dn
		aC = do
		aD = dp
		aE = dq
		goto n
	}
	a9 = dj
	ba = dk
	bb = dl
	bc = dm
	bd = dn
	be = do
	bf = dp
	bg = dq
am:
	iW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iW {
		ay = ba
		az = bb
		aA = bc
		aB = bd
		aC = be
		aD = bf
		aE = bg
		goto n
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iX
	if iX != 0 {
		ay = ba
		az = bb
		aA = bc
		aB = bd
		aC = be
		aD = bf
		aE = bg
		goto n
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ay = ba
	az = bb
	aA = bc
	aB = bd
	aC = be
	aD = bf
	aE = bg
n:
	if aE == 0 {
		goto o
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iY {
		goto o
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iZ
	if iZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	if ay == 0 {
		goto p
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i0 {
		goto p
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i1
	if i1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	if aA == 0 {
		goto q
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i2 {
		goto q
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i3
	if i3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
q:
	if aB == 0 {
		goto r
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i4 {
		goto r
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i5
	if i5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	if aD == 0 {
		goto s
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i6 {
		goto s
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i7
	if i7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i8 {
		goto t
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i9
	if i9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 == 0 {
		bh = az
		goto e
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ja {
		bh = az
		goto e
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jb
	if jb != 0 {
		bh = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	bh = az
	goto e
bw:
	jq = m.Env.PyObject_GetAttr(m, c, du)
	a = m.M
	G = jq
	goto ak
bx:
	if ae == 0 {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto c
u:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	jk = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[153])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if dv == bk {
		goto bw
	}
	jm = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, c, du)
	a = m.M
	G = jm
	goto ak
ai:
	if l2 != 1 {
		goto bs
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dt {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dt + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	c = bj
	goto u
aj:
	ca = 0
	jf = m.G1
	jg = Fn6687(m, l3, l1+l2<<2, b+56, ca, b+52, l2, b8, jf+24544, ca)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if jg < ca {
		goto bx
	}
	if l2 != 0 {
		c = ae
		goto u
	}
	if ae != 0 {
		c = ae
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 24544
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 107423
	jh = m.G16
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bi+106803, b+32)
	a = m.M
	goto c
br:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ds {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ds + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	goto aj
bA:
	jt = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[154])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if dF == 0 {
		goto bB
	}
	jv = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	ag = jv
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	dG = 1880
	if ag == 0 {
		aa = dG
		ab = bm
		goto b
	}
	P = 0
	dH = Fn6847(m, O, ag)
	a = m.M
	if dH < P {
		aa = dG
		ab = P
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if dH == 0 {
		goto bD
	}
	jy = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[155])))
	if bn == 0 {
		goto bE
	}
	jz = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	bo = jz
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	if bo != 0 {
		goto bG
	}
	aa = 1881
	ab = P
b:
	aO = 0
	db = O
	dc = aO
	dd = aO
	de = aO
	df = aa
	aP = ab
	dg = aO
	dh = aO
	di = aO
	goto al
bt:
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dy {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dy + 1
bH:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	O = m.Env.PyObject_VectorcallMethod(m, js, b+56, int32(-2147483647), bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto v
	}
	cb = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cb
	if cb != 0 {
		dB = cb
		goto bI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto v
	}
	dB = dA
bI:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if O != 0 {
		goto bA
	}
	dD = bm
	goto bu
bB:
	jw = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	ag = jw
	goto bC
bD:
	jB = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[157])))
	if bn == 0 {
		goto bJ
	}
	jC = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	N = jC
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	ai = 1882
	if N == 0 {
		aa = ai
		ab = P
		goto b
	}
	jE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[158])))
	aj = m.Env.X_PyType_Lookup(m, dM, dN)
	a = m.M
	if aj == 0 {
		goto bL
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(jF)+136))
	if dO != 0 {
		goto bM
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dP {
		h = aj
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP + 1
	h = aj
ao:
	jI = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[159])))
	ak = m.Env.X_PyType_Lookup(m, dR, dS)
	a = m.M
	if ak == 0 {
		goto bN
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+136))
	if dU != 0 {
		goto bO
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dV {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = ak
	dW = dT
bQ:
	jK = m.G32
	if dW == jK {
		goto bR
	}
	aQ = al
	aF = 0
	d1 = -2147483648
	d2 = b + 60
bS:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	br = Fn6235(m, aQ, d2, d1, cd)
	a = m.M
	if aF == cd {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	d5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d5 {
		goto ap
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d6
	if d6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	if br == d7 {
		goto x
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ea {
		goto ar
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eb
	if eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	ec = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	ce = jL
bT:
	am = *(*int32)(unsafe.Add(a, uint32(ce)))
	if am == 0 {
		goto bU
	}
	jM = m.G5
	if am != jM {
		goto bV
	}
bU:
	ed = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if ed != 0 {
		ce = ed
		goto bT
	}
	cf = 0
	bs = cf
	x = cf
	y = cf
bW:
	jO = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[153])))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if eh == 0 {
		goto bX
	}
	jQ = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	E = jQ
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	if E != 0 {
		goto bZ
	}
	en = 0
b0:
	Q = 0
	p = Q
	q = Q
	r = Q
	j = Q
	s = Q
	t = Q
	k = en
	D = 1883
	u = O
	l = Q
	n = Q
	v = Q
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bZ == 0 {
		goto y
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hY {
		goto y
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hZ
	if hZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
y:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h0
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b0 == h0 {
		goto z
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h1 {
		goto z
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2
	if h2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
z:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h3
	if l == h3 {
		goto A
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h4 {
		goto A
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h5
	if h5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h6 {
		goto B
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h7
	if h7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h8 {
		goto C
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h9
	if h9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	ia = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ia {
		goto D
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ib
	if ib != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b1 == 0 {
		goto E
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ic {
		goto E
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = id
	if id != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
E:
	ie = m.G1
	Fn6255(m, ie+24512, D, ie+2714)
	a = m.M
	Fn6697(m, aR, b+76, b+72, b+68)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if aN == 0 {
		a8 = Z
		goto F
	}
	mb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(mb)+64))
	if ig != 0 {
		goto b1
	}
	mc = m.Env.PyObject_Call(m, h, aN, int32(0))
	a = m.M
	L = mc
as:
	ii = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ii {
		goto at
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ij
	if ij != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	ik = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ik {
		goto au
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = il
	if il != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
au:
	if L == 0 {
		a8 = Z
		goto F
	}
	mj = m.G26
	if L == mj {
		goto av
	}
	mk = m.G14
	if L == mk {
		goto av
	}
	ml = m.G5
	if L != ml {
		goto b2
	}
av:
	mm = m.G26
	c2 = base.B2i32(L == mm)
b3:
	im = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < im {
		goto aw
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = in
	if in != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	if c2 < 0 {
		a8 = Z
		goto F
	}
	if c2 != 0 {
		goto b4
	}
	mo = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6286(m, mo, aL, Z, aM)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	a8 = b2
F:
	io = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = bs
	if b3 == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ip {
		goto G
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iq
	if iq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
G:
	if x == 0 {
		goto H
	}
	ir = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ir {
		goto H
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = is
	if is != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if y != 0 {
		goto b5
	}
ax:
	c3 = p
	c4 = q
	c5 = r
	c6 = a8
	c7 = s
	c8 = t
	c9 = v
	da = u
ay:
	db = da
	dc = c3
	dd = c4
	de = c5
	df = ai
	aP = c6
	dg = c7
	dh = c8
	di = c9
	goto al
bE:
	jA = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	bo = jA
	goto bF
bG:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	a9 = O
	ba = ah
	bb = bo
	bc = ah
	bd = ah
	be = ah
	bf = ah
	bg = ah
	goto am
bJ:
	jD = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	N = jD
	goto bK
bM:
	dQ = m.T0[dO].(func(*base.Module, int32, int32, int32) int32)(m, aj, N, dM)
	a = m.M
	if dQ == 0 {
		aa = ai
		ab = P
		goto b
	}
	h = dQ
	goto ao
bL:
	jG = m.G4
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	m.Env.PyErr_SetObject(m, jH, dN)
	a = m.M
	aa = ai
	ab = P
	goto b
f:
	Y = 0
	p = Y
	q = Y
	r = Y
	j = Y
	s = Y
	t = Y
	k = bX
	D = bY
	u = f
	l = Y
	n = Y
	v = Y
	goto a
g:
	ad = 0
	p = ad
	q = ad
	r = ad
	j = ad
	s = ad
	t = ad
	k = cj
	D = eA
	u = f
	l = ad
	n = ad
	v = d
	goto a
az:
	c1 = 0
	p = J
	q = i
	r = g
	j = c1
	s = c1
	t = c1
	k = hU
	D = hV
	u = f
	l = hW
	n = hX
	v = d
	goto a
aA:
	hT = 0
	hU = hR
	hV = hS
	hW = hT
	hX = hT
	goto az
I:
	hQ = 0
	p = J
	q = i
	r = cV
	j = cW
	s = hQ
	t = hQ
	k = cX
	D = cY
	u = f
	l = cZ
	n = c0
	v = d
	goto a
aB:
	cV = hL
	cW = 0
	cX = hM
	cY = hN
	cZ = hO
	c0 = hP
	goto I
aC:
	hK = 0
	hL = hH
	hM = hI
	hN = hJ
	hO = hK
	hP = hK
	goto aB
J:
	hH = F
	hI = cU
	hJ = 1892
	goto aC
aD:
	hG = 0
	cV = F
	cW = K
	cX = W
	cY = 1893
	cZ = hG
	c0 = hG
	goto I
K:
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = bs
	if bW == 0 {
		goto L
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ht {
		goto L
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hu
	if hu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
L:
	if x == 0 {
		goto M
	}
	hv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hv {
		goto M
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hw
	if hw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if y == 0 {
		goto N
	}
	hx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hx {
		goto N
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hy
	if hy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	lY = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[160])))
	lZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(lZ)+64))
	if hA != 0 {
		goto b6
	}
	l4 = m.Env.PyObject_Call(m, h, hz, int32(0))
	a = m.M
	aK = l4
aE:
	hC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hC {
		goto aF
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hD
	if hD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	if aK != 0 {
		goto b7
	}
	c3 = bV
	c4 = bQ
	c5 = bR
	c6 = 0
	c7 = bS
	c8 = bU
	c9 = bT
	da = f
	goto ay
b8:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	bQ = ax
	bR = ax
	bS = ax
	bT = ax
	bU = ax
	cT = bu
	bV = ax
	goto K
x:
	hq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hq {
		aa = ai
		ab = P
		goto b
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hr
	if hr != 0 {
		aa = ai
		ab = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aa = ai
	ab = P
	goto b
bN:
	lW = m.G4
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	m.Env.PyErr_SetObject(m, lX, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto x
bO:
	bp = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, ak, N, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	if bp == 0 {
		goto x
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	al = bp
	dW = jJ
	goto bQ
bR:
	bq = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dX {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dX + 1
b9:
	dY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dY + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dZ {
		goto aG
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d0
	if d0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	aQ = bq
	aF = cc
	d1 = 1
	d2 = b + 56
	goto bS
bV:
	ee = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ee {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ee + 1
cb:
	cg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ef {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ef + 1
cc:
	jN = m.Env.PyException_GetTraceback(m, am)
	a = m.M
	bs = am
	x = cg
	y = jN
	goto bW
bX:
	jR = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	E = jR
	goto bY
cd:
	eo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eo {
		goto aH
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ep
	if ep != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	jU = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[154])))
	jV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if er == 0 {
		goto ce
	}
	jW = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	an = jW
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	es = 1884
	if an == 0 {
		bX = bt
		bY = es
		goto f
	}
	ci = 0
	et = Fn6847(m, f, an)
	a = m.M
	if et < ci {
		bX = ci
		bY = es
		goto f
	}
	eu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eu {
		goto aI
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ev
	if ev != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	if et == 0 {
		goto cg
	}
	jY = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[155])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if ex == 0 {
		goto ch
	}
	j0 = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	bu = j0
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if bu != 0 {
		goto b8
	}
	bX = ci
	bY = 1885
	goto f
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ei {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ei + 1
cj:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	f = m.Env.PyObject_VectorcallMethod(m, jT, b+56, int32(-2147483647), bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	ej = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ej {
		goto O
	}
	ch = ej + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		el = ch
		goto ck
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ek {
		goto O
	}
	el = ek
ck:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	if em != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if f != 0 {
		goto cd
	}
	en = bt
	goto b0
ce:
	jX = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	an = jX
	goto cf
cg:
	cj = 0
	d = m.Env.PyList_New(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto cl
	}
	bX = cj
	bY = 1886
	goto f
ch:
	j1 = m.Env.PyObject_GetAttr(m, c, ew)
	a = m.M
	bu = j1
	goto ci
cl:
	j2 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[153])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if ez == 0 {
		goto cm
	}
	j4 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	R = j4
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	eA = 1887
	if R == 0 {
		goto g
	}
	j6 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[161])))
	j7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if eC == 0 {
		goto co
	}
	j8 = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, R, eB)
	a = m.M
	z = j8
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z == 0 {
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eD {
		goto aJ
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eE
	if eE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aJ:
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ka = m.G11
	if eF == ka {
		goto cq
	}
	kb = m.G13
	if eF != kb {
		goto cr
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if eG <= 1073741823 {
		goto cs
	}
	bz = 0
	bA = z
	aS = 0
P:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	o = bB
	g = bB
	ao = bz
	S = bA
	ap = bB
ct:
	if aS != 0 {
		goto cu
	}
	ke = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kf = m.G11
	eL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if ke != kf {
		goto cv
	}
	if eL <= ao {
		goto h
	}
	kg = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(kg+ao<<2)))
	eM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eM < 1073741824 {
		eO = eM
		cn = cl
		goto aK
	}
	bC = cl
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	J = bC
	gp = ao + 1
cw:
	if ap == 0 {
		goto Q
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gq {
		goto Q
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gr
	if gr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Q:
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gs {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gs + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, lg, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto aM
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gu
	if gu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	W = 0
	if i != 0 {
		goto cy
	}
	a3 = 0
	p = J
	q = o
	r = g
	j = a3
	s = a3
	t = a3
	k = W
	D = 1888
	u = f
	l = a3
	n = a3
	v = d
	goto a
cm:
	j5 = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	R = j5
	goto cn
co:
	j9 = m.Env.PyObject_GetAttr(m, R, eB)
	a = m.M
	z = j9
	goto cp
aN:
	if 1073741823 < ck {
		bz = bw
		bA = bx
		aS = by
		goto P
	}
	eK = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		bz = bw
		bA = bx
		aS = by
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bz = bw
	bA = bx
	aS = by
	goto P
cr:
	bv = m.Env.PyObject_GetIter(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bv
	if bv == 0 {
		goto g
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kc)+112))
	if eJ == 0 {
		goto g
	}
	kd = *(*int32)(unsafe.Add(a, uint32(z)))
	ck = kd
	bw = -1
	bx = bv
	by = eJ
	goto aN
cs:
	eH = eG + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	eI = 0
	ck = eH
	bw = eI
	bx = z
	by = eI
	goto aN
cz:
	hH = cS
	hI = W
	hJ = 1895
	goto aC
d:
	a2 = 0
	p = ap
	q = o
	r = g
	j = a2
	s = a2
	t = a2
	k = a0
	D = a1
	u = f
	l = a2
	n = a2
	v = d
	goto a
h:
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto aO
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eR
	if eR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	kk = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[153])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if eT == 0 {
		goto cA
	}
	km = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, eS)
	a = m.M
	T = km
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	aT = 0
	aU = 1896
	if T == aT {
		a0 = aT
		a1 = aU
		goto d
	}
	ko = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[163])))
	kp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if eV == 0 {
		goto cC
	}
	kq = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, T, eU)
	a = m.M
	A = kq
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A == 0 {
		a0 = aT
		a1 = aU
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto aP
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aP:
	eY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ks = m.G11
	if eY == ks {
		goto cE
	}
	kt = m.G13
	if eY != kt {
		goto cF
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	eZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if eZ <= 1073741823 {
		goto cG
	}
	bH = A
	bI = 0
	aV = 0
R:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	U = bH
	B = cq
	H = cq
	aq = bI
	ac = ap
cH:
	if aV != 0 {
		goto cI
	}
	kw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kx = m.G11
	e4 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if kw != kx {
		goto cJ
	}
	if e4 <= aq {
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ky+aq<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if e5 < 1073741824 {
		e7 = e5
		ct = cr
		goto aQ
	}
	bJ = cr
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	w = bJ
	fl = aq + 1
cK:
	if ac == 0 {
		goto S
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	fo = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[164])))
	cy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[165])))
	kL = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kK, cy, kL)
	a = m.M
	if aW == 0 {
		goto cL
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fp {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = aW
cN:
	bK = 0
	ft = m.Env.PyObject_IsInstance(m, w, aX)
	a = m.M
	if ft != -1 {
		goto cO
	}
	cI = 0
	cJ = 1897
	cK = bK
aS:
	gn = 0
	p = w
	q = o
	r = g
	j = gn
	s = B
	t = H
	k = cI
	D = cJ
	u = f
	l = cK
	n = gn
	v = d
	goto a
cu:
	co = m.T0[aS].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	if co != 0 {
		J = co
		gp = ao
		goto cw
	}
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto h
	}
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = Fn6292(m, eP, ki)
	a = m.M
	if kj != 0 {
		goto cP
	}
	a0 = 0
	a1 = eA
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(cn))) = eO + 1
	bC = cn
	goto aL
cv:
	if eL <= ao {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S+ao<<2+16)))
	eN = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eN {
		bC = cm
		goto aL
	}
	eO = eN
	cn = cm
	goto aK
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
cA:
	kn = m.Env.PyObject_GetAttr(m, c, eS)
	a = m.M
	T = kn
	goto cB
cC:
	kr = m.Env.PyObject_GetAttr(m, T, eU)
	a = m.M
	A = kr
	goto cD
aT:
	if 1073741823 < cp {
		bH = bE
		bI = bF
		aV = bG
		goto R
	}
	e3 = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e3
	if e3 != 0 {
		bH = bE
		bI = bF
		aV = bG
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bH = bE
	bI = bF
	aV = bG
	goto R
cF:
	bD = m.Env.PyObject_GetIter(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	if bD == 0 {
		a0 = aT
		a1 = aU
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(ku)+112))
	if e2 == 0 {
		a0 = aT
		a1 = aU
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(A)))
	bE = bD
	cp = kv
	bF = -1
	bG = e2
	goto aT
cG:
	e0 = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = e0
	e1 = 0
	bE = A
	cp = e0
	bF = e1
	bG = e1
	goto aT
aU:
	cI = 0
	cJ = 1898
	cK = bK
	goto aS
aV:
	gm = 0
	p = w
	q = o
	r = g
	j = gm
	s = B
	t = as
	k = gj
	D = gk
	u = f
	l = gl
	n = gm
	v = d
	goto a
aW:
	gj = 0
	gk = gi
	gl = bK
	goto aV
cQ:
	cH = 0
	p = w
	q = o
	r = g
	j = cH
	s = I
	t = as
	k = gc
	D = gh
	u = f
	l = cH
	n = cH
	v = d
	goto a
T:
	cx = 0
	p = ac
	q = o
	r = g
	j = cx
	s = B
	t = H
	k = cv
	D = cw
	u = f
	l = cx
	n = cx
	v = d
	goto a
i:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		goto aX
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aX:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fb
	kC = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[155])))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(kD)+76))
	if fd == fb {
		goto cR
	}
	kE = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, c, fc, d)
	a = m.M
	fe = kE
cS:
	ff = 0
	if ff <= fe {
		goto cT
	}
	cv = ff
	cw = 1906
	goto T
cI:
	cu = m.T0[aV].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	if cu != 0 {
		w = cu
		fl = aq
		goto cK
	}
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto i
	}
	kz = m.G15
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = Fn6292(m, e8, kA)
	a = m.M
	if kB != 0 {
		goto cU
	}
	cv = 0
	cw = aU
	goto T
aQ:
	*(*int32)(unsafe.Add(a, uint32(ct))) = e7 + 1
	bJ = ct
	goto aR
cJ:
	if e4 <= aq {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U+aq<<2+16)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < e6 {
		bJ = cs
		goto aR
	}
	e7 = e6
	ct = cs
	goto aQ
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
cR:
	kF = m.Env.PyObject_SetAttr(m, c, fc, d)
	a = m.M
	fe = kF
	goto cS
cT:
	kG = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[154])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(kH)+76))
	if fh == 0 {
		goto cV
	}
	kI = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, f)
	a = m.M
	fi = kI
cW:
	fj = 0
	if fj <= fi {
		goto cX
	}
	cv = fj
	cw = 1907
	goto T
cV:
	kJ = m.Env.PyObject_SetAttr(m, c, fg, f)
	a = m.M
	fi = kJ
	goto cW
cX:
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(fk <= 1073741823) {
		bQ = o
		bR = g
		bS = B
		bT = d
		bU = H
		cT = d
		bV = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fk + 1
	bQ = o
	bR = g
	bS = B
	bT = d
	bU = H
	cT = d
	bV = ac
	goto K
cL:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aY
	}
	kM = m.G20
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, fq, kN)
	a = m.M
	if kO != 0 {
		goto cY
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	fs = fr
cZ:
	cI = fs
	cJ = 1897
	cK = 0
	goto aS
aY:
	cz = Fn6258(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	if cz != 0 {
		aX = cz
		goto cN
	}
	fs = 0
	goto cZ
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cO:
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fu {
		goto aZ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fv
	if fv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aZ:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fw
	if ft == fw {
		gf = B
		gg = H
		goto a0
	}
	kP = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[166])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fy == 0 {
		goto c0
	}
	kR = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	C = kR
c1:
	if C == 0 {
		goto aU
	}
	fz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fz {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fz + 1
c2:
	kT = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[166])))
	kU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if fB == 0 {
		goto c3
	}
	kV = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, w, fA)
	a = m.M
	ar = kV
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if ar != 0 {
		goto c5
	}
	p = w
	q = o
	r = g
	j = C
	s = B
	t = H
	k = C
	D = 1898
	u = f
	l = bK
	n = 0
	v = d
	goto a
a1:
	goto cQ
a0:
	le = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = le
	B = gf
	H = gg
	aq = fl
	ac = w
	goto cH
c0:
	kS = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	C = kS
	goto c1
c3:
	kW = m.Env.PyObject_GetAttr(m, w, fA)
	a = m.M
	ar = kW
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	as = m.Env.PyObject_VectorcallMethod(m, kY, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	fC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fC {
		goto a2
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fD
	if fD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a2:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto a3
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fG {
		goto a4
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fH
	if fH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	if as == 0 {
		goto aU
	}
	if H == 0 {
		goto U
	}
	fI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fI {
		goto U
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fJ
	if fJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fK
	fL = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[164])))
	cA = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[165])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cA, k0)
	a = m.M
	if aY == fK {
		goto c6
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fM {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fM + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	at = aY
c8:
	k4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[153])))
	k5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if fP == 0 {
		goto c9
	}
	k6 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, w, fO)
	a = m.M
	au = k6
da:
	if au != 0 {
		goto db
	}
	gi = 1900
	goto aW
c6:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto a5
	}
	k1 = m.G20
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, fN, k2)
	a = m.M
	if k3 != 0 {
		goto dc
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	gj = cB
	gk = 1899
	gl = cB
	goto aV
a5:
	cC = Fn6258(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	if cC != 0 {
		at = cC
		goto c8
	}
	gi = 1899
	goto aW
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
c9:
	k7 = m.Env.PyObject_GetAttr(m, w, fO)
	a = m.M
	au = k7
	goto da
db:
	k8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	k9 = m.G32
	if k8 == k9 {
		goto dd
	}
	V = 0
	bL = -2147483648
	bM = ec
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	la = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[168])))
	if av == 0 {
		f3 = au
		f4 = V
		goto de
	}
	fU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fU {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fU + 1
df:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = m.Env.PyObject_Vectorcall(m, bN, bM, bL, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	if V == 0 {
		goto W
	}
	fV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fV {
		goto W
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fW
	if fW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	fX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a6:
	fZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fZ {
		goto a7
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f0
	if f0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a7:
	f1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < f1 {
		goto a8
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = f2
	if f2 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a8:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	if I != 0 {
		goto dg
	}
	f3 = cG
	f4 = cG
de:
	f5 = 0
	p = w
	q = o
	r = g
	j = f3
	s = B
	t = as
	k = f4
	D = 1899
	u = f
	l = f5
	n = f5
	v = d
	goto a
dd:
	cD = *(*int32)(unsafe.Add(a, uint32(at)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fQ + 1
dh:
	fR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fR {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fR + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	cE = 1
	cF = b + 56
	fS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fS {
		V = aZ
		bL = cE
		bM = cF
		goto V
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fT
	if fT != 0 {
		V = aZ
		bL = cE
		bM = cF
		goto V
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	V = aZ
	bL = cE
	bM = cF
	goto V
dg:
	if B == 0 {
		goto X
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f6 {
		goto X
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f7
	if f7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	f8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f8 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = f8 + 1
dj:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f9
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	aG = m.Env.PyObject_VectorcallMethod(m, lc, b+56, int32(-2147483647), f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	ga = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gc
	if aG == 0 {
		gh = 1904
		goto a1
	}
	ld = m.Env.PyList_Extend(m, d, aG)
	a = m.M
	if ld == -1 {
		gh = 1903
		goto a1
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gd {
		goto ba
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ge
	if ge != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gf = I
	gg = as
	goto a0
cy:
	if o == 0 {
		goto Y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gv {
		goto Y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gw
	if gw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lh = m.G5
	if i == lh {
		hp = g
		goto dk
	}
	gx = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[164])))
	cL = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[170])))
	lj = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, li, cL, lj)
	a = m.M
	if a4 == 0 {
		goto dl
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gy {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gy + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = a4
dn:
	gB = m.Env.PyObject_IsInstance(m, J, a5)
	a = m.M
	if gB == -1 {
		cN = W
		goto Z
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gC {
		goto bb
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gD
	if gD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bb:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gE
	if gB == gE {
		goto do
	}
	cS = g
dp:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hn <= bP {
		goto bc
	}
	if bP <= hn>>1 {
		goto bc
	}
	ho = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ho {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ho + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bP + 1
	lT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(lT+bP<<2))) = i
dr:
	hp = cS
dk:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o = i
	g = hp
	ao = gp
	S = lV
	ap = J
	goto ct
do:
	ln = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[171])))
	lo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if gG == 0 {
		goto ds
	}
	lp = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, i, gF)
	a = m.M
	e = lp
dt:
	if e != 0 {
		goto du
	}
	hR = W
	hS = 1891
	goto aA
Z:
	hR = cN
	hS = 1890
	goto aA
dl:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto bd
	}
	lk = m.G20
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, gz, ll)
	a = m.M
	if lm != 0 {
		goto dv
	}
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	cN = gA
	goto Z
bd:
	cM = Fn6258(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	if cM == 0 {
		cN = W
		goto Z
	}
	a5 = cM
	goto dn
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
ds:
	lq = m.Env.PyObject_GetAttr(m, i, gF)
	a = m.M
	e = lq
	goto dt
du:
	lr = m.G26
	if e == lr {
		goto be
	}
	ls = m.G14
	if e == ls {
		goto be
	}
	lt = m.G5
	if e != lt {
		goto dw
	}
be:
	lu = m.G26
	gJ = base.B2i32(e == lu)
dx:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if gJ != 0 {
		goto dy
	}
	if 1073741823 < aw {
		goto bf
	}
	gK = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gK
	if gK != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	gL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gL {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gL + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	F = J
j:
	if g == 0 {
		goto aa
	}
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gM {
		goto aa
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gN
	if gN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gO
	gP = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[164])))
	cO = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[172])))
	lw = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lv, cO, lw)
	a = m.M
	if a6 == gO {
		goto dA
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gQ {
		K = a6
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gQ + 1
	K = a6
bg:
	lA = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[173])))
	lB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if gU == 0 {
		goto dB
	}
	lC = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, F, gT)
	a = m.M
	bO = lC
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	if bO == 0 {
		goto aD
	}
	lE = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[166])))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if gW == 0 {
		goto dD
	}
	lG = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, c, gV)
	a = m.M
	X = lG
dE:
	if X == 0 {
		goto aD
	}
	lI = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[174])))
	lJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if gY == 0 {
		goto dF
	}
	lK = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, X, gX)
	a = m.M
	aH = lK
dG:
	if aH != 0 {
		goto dH
	}
	cV = F
	cW = K
	cX = W
	cY = 1893
	cZ = X
	c0 = 0
	goto I
dw:
	gH = 0
	gI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gH <= gI {
		gJ = gI
		goto dx
	}
	hU = 0
	hV = 1891
	hW = gH
	hX = e
	goto az
dy:
	if !(aw < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
		F = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if aw == 1073741823 {
		F = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		F = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = e
	goto j
dA:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dI
	}
	lx = m.G20
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, gR, ly)
	a = m.M
	if lz == 0 {
		cU = W
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	gS = Fn6258(m, cO)
	a = m.M
	if gS == 0 {
		cU = W
		goto J
	}
	K = gS
	goto bg
dB:
	lD = m.Env.PyObject_GetAttr(m, F, gT)
	a = m.M
	bO = lD
	goto dC
dD:
	lH = m.Env.PyObject_GetAttr(m, c, gV)
	a = m.M
	X = lH
	goto dE
dF:
	lL = m.Env.PyObject_GetAttr(m, X, gX)
	a = m.M
	aH = lL
	goto dG
dH:
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gZ {
		goto bh
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g0
	if g0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bh:
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lN = m.G32
	if lM == lN {
		goto dJ
	}
	a7 = K
	aI = 0
	g5 = -2147483646
	g6 = ec
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	g7 = 0
	lO = Fn6235(m, a7, g6, g5, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lO
	if aI == g7 {
		goto ab
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g8 {
		goto ab
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g9
	if g9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ab:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ha = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ha {
		goto bi
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hb
	if hb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hc {
		goto bj
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hd
	if hd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bj:
	he = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < he {
		goto bk
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hf
	if hf != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bk:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ != 0 {
		goto dL
	}
	cU = 0
	goto J
dJ:
	cP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < g1 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = g1 + 1
dM:
	g2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < g2 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = g2 + 1
dN:
	g3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g3 {
		goto bl
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g4
	if g4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bl:
	a7 = cP
	aI = cQ
	g5 = 3
	g6 = b + 56
	goto dK
dL:
	lP = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[175])))
	lQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(lQ)+76))
	if hh == 0 {
		goto dO
	}
	lR = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, i, hg, aJ)
	a = m.M
	hi = lR
dP:
	hj = 0
	if hj <= hi {
		goto dQ
	}
	hk = 0
	hL = F
	hM = hk
	hN = 1892
	hO = hk
	hP = hj
	goto aB
dO:
	lS = m.Env.PyObject_SetAttr(m, i, hg, aJ)
	a = m.M
	hi = lS
	goto dP
dQ:
	hl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hl {
		goto bm
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hm
	if hm != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cS = F
	goto dp
bc:
	lU = m.Env.PyList_Append(m, d, i)
	a = m.M
	if lU == -1 {
		goto cz
	}
	goto dr
b6:
	l5 = m.G1
	l6 = m.Env.Py_EnterRecursiveCall(m, l5+14034)
	a = m.M
	if l6 != 0 {
		goto bn
	}
	hB = m.T0[hA].(func(*base.Module, int32, int32, int32) int32)(m, h, hz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hB != 0 {
		aK = hB
		goto aE
	}
	l7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l7 != 0 {
		goto bn
	}
	l8 = m.G1
	l9 = m.G24
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	m.Env.PyErr_SetString(m, ma, l8+53319)
	a = m.M
bn:
	aK = 0
	goto aE
b7:
	hE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hE {
		goto bo
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hF
	if hF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bo:
	a9 = f
	ba = bV
	bb = cT
	bc = bQ
	bd = bR
	be = bS
	bf = bU
	bg = bT
	goto am
bp:
	dj = u
	dk = p
	dl = iO
	dm = q
	dn = r
	do = s
	dp = t
	dq = v
	goto bv
dR:
	iN = m.G5
	*(*int32)(unsafe.Add(a, uint32(iN))) = iK + 1
	iO = iN
	goto bp
b5:
	iL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iL {
		goto ax
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iM
	if iM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c3 = p
	c4 = q
	c5 = r
	c6 = a8
	c7 = s
	c8 = t
	c9 = v
	da = u
	goto ay
b4:
	if aL == 0 {
		goto ac
	}
	it = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < it {
		goto ac
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iu
	if iu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iv
	if Z == iv {
		goto ad
	}
	iw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iw {
		goto ad
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ix
	if ix != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iy
	if aM == iy {
		goto ae
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iz {
		goto ae
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iA
	if iA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ae:
	iB = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = bs
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iC
	if b4 == iC {
		goto af
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iD {
		goto af
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iE
	if iE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
af:
	if x == 0 {
		goto ag
	}
	iF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iF {
		goto ag
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iG
	if iG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	if y == 0 {
		goto ah
	}
	iH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iH {
		goto ah
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iI
	if iI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	iJ = m.G5
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if iK <= 1073741823 {
		goto dR
	}
	iO = iJ
	goto bp
b1:
	md = m.G1
	me = m.Env.Py_EnterRecursiveCall(m, md+14034)
	a = m.M
	if me != 0 {
		goto bq
	}
	ih = m.T0[ig].(func(*base.Module, int32, int32, int32) int32)(m, h, aN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ih != 0 {
		L = ih
		goto as
	}
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf != 0 {
		goto bq
	}
	mg = m.G1
	mh = m.G24
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	m.Env.PyErr_SetString(m, mi, mg+53319)
	a = m.M
bq:
	L = 0
	goto as
b2:
	mn = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	c2 = mn
	goto b3
}
func Fn10560(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, ii, b, c7, ak, ij, cf, C, ik, c8, aH, c9, bb, da, il, D int32
	var E, x, im, db, in, dc, io, ip, y, iq, dd, ir, de, is, it, cg int32
	var df, dg, ch, dh, di, dj, dk, dl, dm, dn, do, aI, iu, iv, iw, ci int32
	var bc, dp, ix, dq, iy, iz, cj, dr, iA, iB, iC, ck, ds, iD, bd, iE int32
	var iF, aJ, iG, dt, du, aK, iH, iI, iJ, al, iK, iL, iM, iN, iO, iP int32
	var c, dv, iQ, cl, iR, aL, dw, dx, iS, iT, iU, dy, cm, S, iV, dz int32
	var iW, dA, iX, iY, l, dB, dC, dD, dE, iZ, i0, am, dF, cn, dG, dH int32
	var dI, co, dJ, dK, cp, i1, dL, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, aM, dM, jd, cq, je, aN, dN, dO, jf, jg, jh, dP, cr, dQ int32
	var dR, dS, cs, dT, dU, dV, ji, be, jj, u, dW, dX, dY, jk, jl, jm int32
	var dZ, ct, d0, d1, jn, jo, jp, d2, cu, d3, d4, jq, cv, d5, d6, d7 int32
	var jr, an, d8, js, jt, d9, ao, ea, eb, ec, ap, ed, z, h, ee, ef int32
	var eg, ju, jv, jw, jx, eh, ei, bf, ej, bg, jy, cw, F, jz, ek, aO int32
	var el, bh, em, jA, aq, aP, aQ, en, jB, cx, jC, aR, eo, ep, jD, jE int32
	var jF, eq, cy, er, es, et, eu, T, jG, ev, jH, ew, jI, jJ, n, ex int32
	var ey, ez, eA, eB, eC, jK, jL, jM, jN, A, eD, eE, eF, jO, eG, jP int32
	var eH, jQ, jR, bi, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, j, i, eR int32
	var eS, eT, jS, cz, jT, aS, eU, eV, jU, jV, jW, cA, cB, eW, U, jX int32
	var eX, jY, eY, jZ, j0, v, cC, eZ, e0, e1, e2, j1, j2, ar, as, e3 int32
	var e4, cD, e5, e6, bj, V, G, bk, d, e7, e8, e9, fa, fb, fc, j3 int32
	var fd, j4, fe, j5, j6, ff, fg, fh, fi, cE, j7, fj, j8, aT, j9, ka int32
	var kb, kc, cF, kd, fk, ke, kf, H, cG, kg, fl, kh, fm, ki, kj, w int32
	var fn, fo, kk, kl, at, au, fp, fq, cH, fr, fs, bl, W, bm, aU, aV int32
	var ft, fu, aW, fv, fw, km, kn, I, cI, ko, fx, kp, fy, kq, kr, bn int32
	var fz, fA, cJ, cK, cL, fB, fC, bo, av, ks, kt, cM, ku, kv, kw, fD int32
	var fE, kx, J, ky, kz, kA, kB, kC, kD, bp, fF, fG, fH, kE, kF, kG int32
	var cN, fI, fJ, bq, kH, kI, kJ, kK, kL, kM, kN, aX, kO, kP, aw, kQ int32
	var cO, cP, fK, fL, fM, kR, K, fN, kS, kT, ax, fO, fP, fQ, fR, kU int32
	var fS, fT, fU, kV, L, N, O, br, kW, P, kX, kY, kZ, k0, k1, k2 int32
	var k3, cQ, fV, aY, k4, k5, k6, cR, X, fW, k7, k8, bs, k9, fX, ay int32
	var fY, fZ, bt, la, Q, f0, lb, lc, az, f1, f2, f3, f4, f5, cS, ld int32
	var f6, f7, f8, aZ, a0, bu, bv, bw, le, lf, lg, cT, o, p, q, r int32
	var s, t, bx, aA, by, bz, bA, cU, bB, aB, Y, bC, f9, ga, gb, bD int32
	var gc, gd, ge, bE, gf, gg, gh, gi, gj, bF, gk, gl, gm, bG, gn, gp int32
	var gq, bH, gr, gs, gt, B, lh, cV, li, gu, gv, cW, gw, a1, gx, cX int32
	var gy, gz, gA, gB, aC, lj, cY, Z, lk, gC, cZ, gD, c0, gE, ll, aa int32
	var ab, ac, gF, lm, c1, ln, a2, gG, gH, lo, lp, lq, c2, gI, lr, ls int32
	var lt, lu, c3, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, c4, gS, gT, gU int32
	var lv, ad, lw, lx, ly, lz, lA, bI, gV, gW, gX, gY, bJ, lB, bK, bL int32
	var gZ, g0, g1, g2, g3, g4, aD, bM, bN, lC, lD, bO, g5, g6, g7, g8 int32
	var g9, ha, aE, hb, bP, lE, bQ, bR, hc, hd, he, hf, hg, hh, bS, hi int32
	var hj, hk, bT, hl, hm, hn, bU, ho, hp, bV, a3, hq, hr, hs, ht, lF int32
	var lG, lH, lI, a4, c5, hu, hv, aF, hw, hx, hy, hz, hA, hB, hC, ae int32
	var hD, lJ, lK, lL, hE, hF, bW, bX, hG, hH, hI, bY, lM, R, hJ, lN int32
	var lO, aG, hK, hL, hM, hN, hO, hP, hQ, hR, e, f, g, bZ, a5, a6 int32
	var a7, a8, a9, b0, ba, b1, hS, hT, b2, hU, hV, b3, hW, hX, b4, hY int32
	var hZ, b5, h0, h1, b6, h2, h3, h4, c6, b7, b8, b9, ca, cb, cc, cd int32
	var h5, h6, af, ce, ag, ah, ai, aj, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih int32
	_ = lD
	k = 0
	ii = m.G0
	b = ii - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	c7 = 4
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	cf = ij
a5:
	C = *(*int32)(unsafe.Add(a, uint32(cf)))
	if C == 0 {
		goto a6
	}
	ik = m.G5
	if C != ik {
		goto a7
	}
a6:
	c8 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if c8 != 0 {
		cf = c8
		goto a5
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	D = aH
	E = aH
	x = aH
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	im = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[176])))
	in = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dc == 0 {
		goto a9
	}
	io = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, l0, db)
	a = m.M
	y = io
ba:
	if y == 0 {
		goto af
	}
	iq = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[177])))
	ir = *(*int32)(unsafe.Add(a, uint32(y)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if de == 0 {
		goto bb
	}
	is = m.T0[de].(func(*base.Module, int32, int32) int32)(m, y, dd)
	a = m.M
	cg = is
bc:
	if cg == 0 {
		goto af
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto ag
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ch
	if E == ch {
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dh {
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = di
	if di != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if D == dj {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dm
	if x == dm {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto i
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c = cg
bd:
	dv = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[178])))
	cl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[179])))
	iR = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cl, iR)
	a = m.M
	if aL == 0 {
		goto be
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	S = aL
bg:
	iV = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[180])))
	iW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if dA == 0 {
		goto bh
	}
	iX = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, S, dz)
	a = m.M
	l = iX
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	dB = 108
	if l != 0 {
		goto bj
	}
	e = 0
	f = c
	g = dB
a:
	bZ = 0
	a5 = bZ
	a6 = bZ
	a7 = e
	a8 = f
	a9 = bZ
	b0 = g
	ba = bZ
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == 0 {
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hS {
		goto k
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hT
	if hT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 == 0 {
		goto l
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hU {
		goto l
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hV
	if hV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b3 == 0 {
		goto m
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hW {
		goto m
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hX
	if hX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 == 0 {
		goto n
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hY {
		goto n
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hZ
	if hZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b5 == 0 {
		goto o
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h0 {
		goto o
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h1
	if h1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b6 == 0 {
		goto p
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h2 {
		goto p
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = h3
	if h3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	h4 = m.G1
	Fn10501(m, h4+79146, b0, h4+3392)
	a = m.M
	c6 = 0
	if a8 == c6 {
		af = a5
		ce = c6
		ag = a6
		ah = a7
		ai = a9
		aj = ba
		goto q
	}
	b7 = a5
	b8 = c6
	b9 = a6
	ca = a7
	cb = a8
	cc = a9
	cd = ba
bk:
	h5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h5 {
		af = b7
		ce = b8
		ag = b9
		ah = ca
		ai = cc
		aj = cd
		goto q
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h6
	if h6 != 0 {
		af = b7
		ce = b8
		ag = b9
		ah = ca
		ai = cc
		aj = cd
		goto q
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	af = b7
	ce = b8
	ag = b9
	ah = ca
	ai = cc
	aj = cd
q:
	if af == 0 {
		goto r
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h7 {
		goto r
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h8
	if h8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if ag == 0 {
		goto s
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h9 {
		goto s
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ia
	if ia != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if ai == 0 {
		goto t
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ib {
		goto t
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ic
	if ic != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if aj == 0 {
		goto u
	}
	id = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < id {
		goto u
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ie
	if ie != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ig {
		goto v
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ih
	if ih != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	m.G0 = b + 80
	return ce
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c9 + 1
bl:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	da = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < da {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = da + 1
bm:
	il = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	E = bb
	x = il
	goto a8
a9:
	ip = m.Env.PyObject_GetAttr(m, l0, db)
	a = m.M
	y = ip
	goto ba
af:
	Fn10489(m, y)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn10489(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	iu = m.G4
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn10500(m, ak, iv)
	a = m.M
	if iw != 0 {
		goto bn
	}
	Fn10505(m, ak, E, D, x)
	a = m.M
	e = 0
	f = aI
	g = 101
	goto a
bb:
	it = m.Env.PyObject_GetAttr(m, y, dd)
	a = m.M
	cg = it
	goto bc
bn:
	ci = m.G1
	Fn10501(m, ci+79146, 101, ci+3392)
	a = m.M
	Fn10502(m, ak, b+60, b+64, b+56)
	a = m.M
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10497(m, bc, b+52, b+48, b+44)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[181])))
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dq == 0 {
		goto bo
	}
	iy = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, l0, dp)
	a = m.M
	cj = iy
bp:
	if cj != 0 {
		goto bq
	}
	dr = 0
	Fn10489(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dr
	iA = m.G4
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = Fn10500(m, bc, iB)
	a = m.M
	if iC != 0 {
		goto br
	}
	aK = 104
d:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10505(m, bc, iH, iI, iJ)
	a = m.M
	Fn10505(m, ak, E, D, x)
	a = m.M
	e = 0
	f = aI
	g = aK
	goto a
bo:
	iz = m.Env.PyObject_GetAttr(m, l0, dp)
	a = m.M
	cj = iz
	goto bp
bq:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	iK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10489(m, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	iL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10489(m, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	iM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10489(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	iN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10489(m, iN)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10489(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	iP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10489(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	Fn10505(m, ak, E, D, x)
	a = m.M
	c = cj
	goto bd
br:
	ck = m.G1
	Fn10501(m, ck+79146, 104, ck+3392)
	a = m.M
	Fn10502(m, bc, b+40, b+36, b+32)
	a = m.M
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	iD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iD
	bd = 106
	iE = m.G16
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	aJ = Fn10504(m, iF, b+4, -2147483647)
	a = m.M
	if aJ == ds {
		aK = bd
		goto d
	}
	iG = m.G5
	Fn10553(m, aJ, iG)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		aK = bd
		goto d
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		aK = bd
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aK = bd
	goto d
be:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ah
	}
	iS = m.G20
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, dx, iT)
	a = m.M
	if iU != 0 {
		goto bs
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
	e = dy
	f = c
	g = 108
	goto a
ah:
	cm = Fn10508(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	if cm != 0 {
		S = cm
		goto bg
	}
	e = 0
	f = c
	g = 108
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bh:
	iY = m.Env.PyObject_GetAttr(m, S, dz)
	a = m.M
	l = iY
	goto bi
bj:
	dC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dE + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	am = m.Env.PyObject_VectorcallMethod(m, i0, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if dF < 1073741824 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
w:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co
	if am == co {
		e = co
		f = c
		g = dB
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if am == l0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = m.G33
	if cp != i1 {
		goto bw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = c
by:
	hD = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	lL = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	hF = Fn10565(m, b, lL+26, hE<<25>>31+int32(uint32(hE)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hF
	bW = 0
	bX = 109
	if hF == bW {
		e = bW
		f = c
		g = bX
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hG {
		goto ak
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hH
	if hH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ak:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	bY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	lM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if R == 0 {
		e = bW
		f = c
		g = bX
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ + 1
bz:
	lN = m.G3
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	aG = m.Env.PyObject_Vectorcall(m, lO, b+24, int32(-2147483647), R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn10489(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hK {
		goto al
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hL
	if hL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hM {
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hN
	if hN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hO
	if aG == hO {
		e = bW
		f = c
		g = bX
		goto a
	}
	Fn10553(m, aG, 0)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hP {
		goto an
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hQ
	if hQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
an:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hR
	e = hR
	f = c
	g = bX
	goto a
bu:
	cn = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dH = cn
bB:
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dI
	if dI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto w
bA:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG
	goto bB
bv:
	dM = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[178])))
	cq = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[187])))
	je = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cq, je)
	a = m.M
	if aN == 0 {
		goto bC
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dN + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	dQ = aN
bE:
	dR = 0
	dS = m.Env.PySequence_Contains(m, dQ, c)
	a = m.M
	if dS < dR {
		dX = dR
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dV = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[178])))
	be = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[187])))
	jj = *(*int32)(unsafe.Add(a, uint32(be)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ji, be, jj)
	a = m.M
	if dS != 1 {
		goto bF
	}
	if u == 0 {
		goto bG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dW {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dW + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	a3 = u
bI:
	hq = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+52))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if hs == 0 {
		goto aq
	}
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	if ht == 0 {
		goto aq
	}
	lF = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, a3, c)
	a = m.M
	a4 = lF
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	if a4 == 0 {
		goto as
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hu {
		goto at
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hv
	if hv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
at:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	hw = aF
	hx = a4
	hy = b + 64
	hz = aF
	hA = aF
	hB = aF
	hC = aF
bJ:
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	b7 = hC
	b8 = hx
	b9 = hz
	ca = hA
	cb = c
	cc = hB
	cd = hw
	goto bk
bw:
	i2 = m.G27
	if cp != i2 {
		goto bK
	}
	i3 = m.G27
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+44))
	i5 = m.T0[i4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aM = i5
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aM != 0 {
		ae = aM
		goto by
	}
	e = 0
	f = c
	g = 109
	goto a
bK:
	i6 = m.G25
	if cp == i6 {
		i7 = m.G25
		i8 = *(*int32)(unsafe.Add(a, uint32(i7)+44))
		i9 = m.T0[i8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aM = i9
		goto au
	}
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[188])))
	jc = m.Env.PyObject_Format(m, c, jb)
	a = m.M
	aM = jc
	goto au
as:
	e = 0
	f = c
	g = 111
	goto a
bF:
	if u == 0 {
		goto bL
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d0 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	d3 = u
bN:
	d4 = 0
	jq = m.Env.PyObject_SetItem(m, d3, c, l0)
	a = m.M
	if jq < d4 {
		ed = d4
		goto av
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d5 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d5 {
		goto aw
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = d6
	if d6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		an = c
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
	jr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = jr
bO:
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	d8 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[190])))
	d9 = 0
	ao = m.Env.PyObject_VectorcallMethod(m, jt, b, int32(-2147483646), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if an == d9 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ec = 114
	if ao != 0 {
		goto bP
	}
	ap = 0
	bx = ap
	aA = ap
	by = ap
	bz = ap
	bA = ap
	cU = ec
	bB = ap
ax:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bC == Y {
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f9 {
		goto y
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ga
	if ga != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gb
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bD == gb {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
z:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ge
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bE == ge {
		goto A
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		goto A
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gg
	if gg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gh
	if aA == gh {
		goto B
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gi {
		goto B
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gj
	if gj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF == 0 {
		goto C
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gk {
		goto C
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gl
	if gl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
C:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bG == gm {
		goto D
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gn {
		goto D
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gp
	if gp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
D:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gq
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bH == gq {
		goto E
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gr {
		goto E
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gs
	if gs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
E:
	gt = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	B = *(*int32)(unsafe.Add(a, uint32(gt)))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gt))) = lh
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	if B == cV {
		goto bQ
	}
	li = m.G5
	if B != li {
		goto bR
	}
bQ:
	if B == 0 {
		goto F
	}
	gu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gu {
		goto F
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gv
	if gv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	gy = 0
	gz = gy
	gA = gy
	gB = cV
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	Fn10502(m, aB, b+76, b+72, b+68)
	a = m.M
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cY = lj
bT:
	Z = *(*int32)(unsafe.Add(a, uint32(cY)))
	if Z == 0 {
		goto bU
	}
	lk = m.G5
	if Z != lk {
		goto bV
	}
bU:
	gC = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if gC != 0 {
		cY = gC
		goto bT
	}
	cZ = 0
	aa = cZ
	ab = cZ
	ac = cZ
bW:
	gF = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[178])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[187])))
	ln = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lm, c1, ln)
	a = m.M
	if a2 == 0 {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gG + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	gI = a2
bZ:
	lr = m.Env.PyObject_DelItem(m, gI, c)
	a = m.M
	if -1 < lr {
		goto b0
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gS = lt
	gT = ls
	gU = lu
b1:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10489(m, lv)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	lw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10489(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	lx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10489(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn10489(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn10489(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	Fn10489(m, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ly = m.G21
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = Fn10500(m, aC, lz)
	a = m.M
	if lA == ad {
		goto b2
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = gV
	if bI == gV {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
G:
	Fn10505(m, aC, ac, ab, aa)
	a = m.M
e:
	gY = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gY)))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gY))) = lB
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == 0 {
		goto H
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gZ {
		goto H
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g0
	if g0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	if bL == 0 {
		goto I
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g1 {
		goto I
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g2
	if g2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if bK == 0 {
		goto J
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto J
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
J:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN == 0 {
		goto ay
	}
	lC = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if lC == aD {
		goto ay
	}
	lD = m.Env.PyException_SetTraceback(m, bN, aD)
	a = m.M
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = bN
	if bO == 0 {
		goto K
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g5 {
		goto K
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g6
	if g6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	if bM == 0 {
		goto L
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g7 {
		goto L
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g8
	if g8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
L:
	if aD == 0 {
		goto M
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g9 {
		goto M
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ha
	if ha != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	a5 = bx
	a6 = by
	a7 = bz
	a8 = c
	a9 = bA
	b0 = cU
	ba = bB
	goto j
bG:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto az
	}
	jk = m.G20
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, dY, jl)
	a = m.M
	if jm != 0 {
		goto b3
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	e = dZ
	f = c
	g = 111
	goto a
ao:
	e = dX
	f = c
	g = 110
	goto a
bC:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto aA
	}
	jf = m.G20
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, dO, jg)
	a = m.M
	if jh != 0 {
		goto b4
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	e = dP
	f = c
	g = 110
	goto a
aA:
	cr = Fn10508(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	if cr != 0 {
		dQ = cr
		goto bE
	}
	dX = 0
	goto ao
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
az:
	ct = Fn10508(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	if ct != 0 {
		a3 = ct
		goto bI
	}
	goto as
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bP:
	z = 0
	h = Fn10561(m, ao, z, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if h == z {
		bx = z
		aA = z
		by = z
		bz = z
		bA = z
		cU = ec
		bB = z
		goto ax
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	ju = m.G26
	if h == ju {
		goto aC
	}
	jv = m.G14
	if h == jv {
		goto aC
	}
	jw = m.G5
	if h != jw {
		goto b5
	}
aC:
	jx = m.G26
	ej = base.B2i32(h == jx)
b6:
	if ej == 0 {
		goto b7
	}
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	cw = jy
b8:
	F = *(*int32)(unsafe.Add(a, uint32(cw)))
	if F == 0 {
		goto b9
	}
	jz = m.G5
	if F != jz {
		goto ca
	}
b9:
	ek = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if ek != 0 {
		cw = ek
		goto b8
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aq = aO
	aP = aO
	aQ = aO
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	en = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[178])))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[179])))
	jC = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cx, jC)
	a = m.M
	if aR == 0 {
		goto cc
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eo {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eo + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	T = aR
ce:
	jG = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[180])))
	jH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if ew == 0 {
		goto cf
	}
	jI = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, T, ev)
	a = m.M
	n = jI
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	if n != 0 {
		goto ch
	}
	br = 0
N:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10489(m, kW)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	kX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10489(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	kY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10489(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn10489(m, P)
	a = m.M
	Fn10489(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10489(m, kZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10489(m, k0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	k1 = m.G21
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = Fn10500(m, bg, k2)
	a = m.M
	if k3 != 0 {
		goto ci
	}
	aZ = P
	a0 = 117
f:
	bu = aZ
	bv = 0
	bw = a0
O:
	le = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10505(m, bg, le, lf, lg)
	a = m.M
	cT = 0
	o = bu
	p = bv
	q = cT
	r = cT
	s = bw
	t = cT
b:
	bx = h
	aA = o
	by = p
	bz = q
	bA = r
	cU = s
	bB = t
	goto ax
av:
	e = ed
	f = c
	g = 112
	goto a
bL:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aD
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, d1, jo)
	a = m.M
	if jp != 0 {
		goto cj
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	e = d2
	f = c
	g = 112
	goto a
aD:
	cu = Fn10508(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	if cu != 0 {
		d3 = cu
		goto bN
	}
	ed = 0
	goto av
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b5:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if eh <= ei {
		ej = ei
		goto b6
	}
	bf = 0
	o = eh
	p = bf
	q = bf
	r = bf
	s = 115
	t = bf
	goto b
P:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eR + 1
ck:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[178])))
	cz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[191])))
	jT = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jS, cz, jT)
	a = m.M
	if aS == eS {
		goto cl
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eU {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eU + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	U = aS
cn:
	jX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[192])))
	jY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if eY == 0 {
		goto co
	}
	jZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, U, eX)
	a = m.M
	v = jZ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	cC = 126
	if v != 0 {
		goto cq
	}
	eZ = 0
	o = eZ
	p = j
	q = eZ
	r = i
	s = cC
	t = l0
	goto b
b7:
	er = 0
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		j = er
		i = es
		goto P
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	j = er
	i = eu
	goto P
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = el + 1
cr:
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	em = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < em {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = em + 1
cs:
	jA = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aq = jA
	aP = F
	aQ = bh
	goto cb
cc:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aE
	}
	jD = m.G20
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, ep, jE)
	a = m.M
	if jF != 0 {
		goto ct
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eq
	br = eq
	goto N
aE:
	cy = Fn10508(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	if cy != 0 {
		T = cy
		goto ce
	}
	br = 0
	goto N
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cf:
	jJ = m.Env.PyObject_GetAttr(m, T, ev)
	a = m.M
	n = jJ
	goto cg
ch:
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ex {
		goto aF
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ey
	if ey != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+52))
	eB = *(*int32)(unsafe.Add(a, uint32(ez)+56))
	if eB == 0 {
		goto aG
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto aG
	}
	jK = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, n, h)
	a = m.M
	A = jK
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if A == 0 {
		br = n
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto aI
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	if eE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	jO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[193])))
	jP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if eH == eF {
		goto cu
	}
	jQ = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, A, eG)
	a = m.M
	bi = jQ
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	if bi != 0 {
		goto cw
	}
	bu = 0
	bv = A
	bw = 122
	goto O
aG:
	if eA == 0 {
		goto cx
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if jL != 0 {
		jM = Fn10562(m, n, h)
		a = m.M
		A = jM
		goto aH
	}
cx:
	jN = Fn10563(m, n, h)
	a = m.M
	A = jN
	goto aH
cu:
	jR = m.Env.PyObject_GetAttr(m, A, eG)
	a = m.M
	bi = jR
	goto cv
cw:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	if aQ == eI {
		goto Q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL
	if aP == eL {
		goto R
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto R
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	if aq == eO {
		goto S
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto S
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eQ
	if eQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = A
	i = bi
	goto P
cl:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto aJ
	}
	jU = m.G20
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, eV, jV)
	a = m.M
	if jW != 0 {
		goto cy
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	o = cA
	p = j
	q = cA
	r = i
	s = 126
	t = l0
	goto b
aJ:
	cB = Fn10508(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB != 0 {
		U = cB
		goto cn
	}
	eW = 0
	o = eW
	p = j
	q = eW
	r = i
	s = 126
	t = l0
	goto b
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
co:
	j0 = m.Env.PyObject_GetAttr(m, U, eX)
	a = m.M
	v = j0
	goto cp
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e0 {
		goto aK
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e1
	if e1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j2 = m.G32
	if j1 == j2 {
		goto cz
	}
	bj = b | c7
	V = v
	G = e2
	bk = -2147483645
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	d = Fn10504(m, V, bj, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if G == 0 {
		goto U
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e7 {
		goto U
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e8
	if e8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto aL
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if d != 0 {
		goto cA
	}
	o = e9
	p = j
	q = 0
	r = i
	s = cC
	t = l0
	goto b
cz:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e3 + 1
cB:
	e4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e4 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e4 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	cD = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e5 {
		bj = b
		V = as
		G = ar
		bk = cD
		goto T
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e6
	if e6 != 0 {
		bj = b
		V = as
		G = ar
		bk = cD
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bj = b
	V = as
	G = ar
	bk = cD
	goto T
cA:
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fc + 1
cD:
	j3 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[176])))
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(j4)+76))
	if fe == 0 {
		goto cE
	}
	j5 = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, l0, fd, d)
	a = m.M
	ff = j5
cF:
	fg = 0
	if ff < fg {
		L = fg
		N = d
		O = cC
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fh {
		goto aM
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fi
	if fi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aM:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	j7 = m.G5
	if d != j7 {
		goto cG
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fj
	j8 = m.G1
	aT = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aT != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	j9 = m.G5
	o = fj
	p = j
	q = j9
	r = i
	s = 128
	t = l0
	goto b
cE:
	j6 = m.Env.PyObject_SetAttr(m, l0, fd, d)
	a = m.M
	ff = j6
	goto cF
c:
	o = L
	p = j
	q = N
	r = i
	s = O
	t = l0
	goto b
aN:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[194])))
	aw = m.Env.PyUnicode_Concat(m, kP, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	kQ = m.G5
	cO = 0
	cP = 128
	if aw == cO {
		L = cO
		N = kQ
		O = cP
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fK {
		goto aO
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fL
	if fL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	fM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM
	kR = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	if K == 0 {
		goto cI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fN {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fN + 1
cJ:
	kS = m.G68
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	ax = m.Env.PyObject_Vectorcall(m, kT, b+4, int32(-2147483647), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	Fn10489(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto aQ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ax != 0 {
		goto cK
	}
cI:
	kU = m.G5
	o = cO
	p = j
	q = kU
	r = i
	s = cP
	t = l0
	goto b
cG:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fk
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[191])))
	H = Fn10498(m, kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	cG = 129
	if H == fk {
		L = cE
		N = d
		O = cG
		goto c
	}
	kg = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[195])))
	kh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fm == 0 {
		goto cL
	}
	ki = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, H, fl)
	a = m.M
	w = ki
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if w == 0 {
		L = cE
		N = d
		O = cG
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kl = m.G32
	if kk == kl {
		goto cN
	}
	bl = b + c7
	W = w
	bm = -2147483646
	aU = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = Fn10504(m, W, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	Fn10489(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ft {
		goto aS
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fu
	if fu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	if aV == aW {
		L = aW
		N = d
		O = cG
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto aT
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aT:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[179])))
	I = Fn10498(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	cI = 131
	if I == 0 {
		L = aW
		N = d
		O = cI
		goto c
	}
	ko = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[180])))
	kp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fy == 0 {
		goto cO
	}
	kq = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, I, fx)
	a = m.M
	bn = kq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	if bn == 0 {
		L = aW
		N = d
		O = cI
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto aU
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	cK = Fn10564(m, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	if cK == cJ {
		L = cJ
		N = d
		O = cI
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fB {
		goto aV
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = fC
	if fC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10497(m, av, b+48, b+44, b+68)
	a = m.M
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[187])))
	cM = Fn10498(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	if cM == bo {
		fD = bo
		fE = bo
		goto cQ
	}
	ku = m.Env.PyObject_DelItem(m, cM, c)
	a = m.M
	if -1 < ku {
		goto cR
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fD = kv
	fE = kw
cQ:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10489(m, kx)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	ky = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10489(m, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	Fn10489(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	Fn10489(m, J)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10489(m, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Fn10489(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	kA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10489(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	kB = m.G21
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = Fn10500(m, av, kC)
	a = m.M
	if kD == J {
		goto cS
	}
	bp = *(*int32)(unsafe.Add(a, uint32(av)+88))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = fF
	if bp == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10505(m, av, kE, kF, kG)
	a = m.M
cT:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hw = l0
	hx = kK
	hy = b + 52
	hz = j
	hA = d
	hB = i
	hC = h
	goto bJ
cH:
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[188])))
	kb = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kc = m.G33
	if kb == kc {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
		aX = aT
		goto aN
	}
	cF = Fn10552(m, aT, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	kd = m.G5
	if cF != 0 {
		aX = cF
		goto aN
	}
	o = 0
	p = j
	q = kd
	r = i
	s = 128
	t = l0
	goto b
cL:
	kj = m.Env.PyObject_GetAttr(m, H, fl)
	a = m.M
	w = kj
	goto cM
cN:
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fp {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fp + 1
cU:
	fq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fq {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fq + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	cH = 3
	fr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fr {
		bl = b
		W = au
		bm = cH
		aU = at
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fs
	if fs != 0 {
		bl = b
		W = au
		bm = cH
		aU = at
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bl = b
	W = au
	bm = cH
	aU = at
	goto V
cO:
	kr = m.Env.PyObject_GetAttr(m, I, fx)
	a = m.M
	bn = kr
	goto cP
cS:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10505(m, av, kL, kM, kN)
	a = m.M
	a5 = h
	a6 = j
	a7 = d
	a8 = c
	a9 = i
	b0 = 134
	ba = l0
	goto j
cR:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fI {
		goto aW
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fJ
	if fJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aW:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	kH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10489(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	kI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10489(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10489(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	goto cT
cK:
	Fn10553(m, ax, 0)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fS {
		goto aX
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fT
	if fT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aX:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fU
	kV = m.G5
	o = fU
	p = j
	q = kV
	r = i
	s = cP
	t = l0
	goto b
ci:
	cQ = m.G1
	Fn10501(m, cQ+79146, 117, cQ+3392)
	a = m.M
	Fn10502(m, bg, b+56, b+64, b+60)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fV
	aY = m.Env.PyObject_Repr(m, h)
	a = m.M
	if aY == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		aZ = fV
		a0 = 119
		goto f
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[188])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	k6 = m.G33
	if k5 != k6 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	X = aY
cX:
	fW = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	bs = 119
	k9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	ay = Fn10565(m, b, k9+26, fX<<25>>31+int32(uint32(fX)>>2)&7)
	a = m.M
	if ay != 0 {
		goto cY
	}
	aZ = 0
	a0 = bs
	goto f
cW:
	cR = Fn10552(m, aY, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cR
	if cR != 0 {
		X = cR
		goto cX
	}
	aZ = 0
	a0 = 119
	goto f
cY:
	fY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fY {
		goto aY
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fZ
	if fZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	la = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if Q == bt {
		bu = ay
		bv = bt
		bw = bs
		goto O
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f0 + 1
cZ:
	lb = m.G3
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	az = m.Env.PyObject_Vectorcall(m, lc, b+24, int32(-2147483647), Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	f1 = 0
	Fn10489(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f2 {
		goto aZ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f3
	if f3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aZ:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a0:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	if az == cS {
		bu = cS
		bv = bt
		bw = bs
		goto O
	}
	ld = m.G5
	Fn10553(m, az, ld)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a1:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f8
	aZ = f8
	a0 = bs
	goto f
bR:
	cW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gw {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gw + 1
c0:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a1 != 0 {
		goto c1
	}
	cX = 0
a2:
	gz = cW
	gA = cX
	gB = B
	goto bS
c1:
	gx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gx {
		cX = a1
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx + 1
	cX = a1
	goto a2
bV:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gD {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gD + 1
c2:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gE + 1
c3:
	ll = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aa = ll
	ab = Z
	ac = c0
	goto bW
b2:
	Fn10505(m, aC, ac, ab, aa)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hb)))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hb))) = lE
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bP == 0 {
		goto X
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto X
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
X:
	if bR == 0 {
		goto Y
	}
	he = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < he {
		goto Y
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hf
	if hf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if bQ == 0 {
		goto Z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hg {
		goto Z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh
	if hh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Z:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bS == 0 {
		goto aa
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hi {
		goto aa
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hj
	if hj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aa:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hk
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT == hk {
		goto ab
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hl {
		goto ab
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hm
	if hm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ab:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hn
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU == hn {
		goto ac
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ho {
		goto ac
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hp
	if hp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ac:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	a5 = bx
	a6 = by
	a7 = bz
	a8 = c
	a9 = bA
	b0 = 134
	ba = bB
	goto j
a3:
	c4 = 0
	gS = c4
	gT = c4
	gU = c4
	goto b1
bX:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto c4
	}
	lo = m.G20
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, gH, lp)
	a = m.M
	if lq == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	c2 = Fn10508(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2
	if c2 == 0 {
		goto a3
	}
	gI = c2
	goto bZ
b0:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gJ {
		goto a4
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = gK
	if gK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
a4:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gL
	if ac == gL {
		goto ad
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gM {
		goto ad
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gN
	if gN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if ab == 0 {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	if aa == 0 {
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gQ {
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gR
	if gR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
aq:
	if hr == 0 {
		goto c5
	}
	lG = *(*int32)(unsafe.Add(a, uint32(hr)+12))
	if lG != 0 {
		lH = Fn10562(m, a3, c)
		a = m.M
		a4 = lH
		goto ar
	}
c5:
	lI = Fn10563(m, a3, c)
	a = m.M
	a4 = lI
	goto ar
}
func Fn12153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var hx, b, d, hy, hz, cL, hA, hB, hC, hD, cM, bM, hE, cN, hF, hG int32
	var D, hH, cO, bN, hI, cP, hJ, hK, L, cQ, cR, cS, cT, cU, cV, cW int32
	var hL, cX, hM, a0, hN, hO, hP, cY, t, hQ, cZ, bO, hR, a1, hS, hT int32
	var hU, c0, E, c1, hV, hW, c2, hX, hY, c3, c4, c5, c6, c7, ad, c8 int32
	var c9, da, db, hZ, h0, ae, dc, dd, a2, bP, de, df, dg, h1, bQ, h2 int32
	var af, dh, di, h3, h4, h5, dj, R, dk, dl, h6, h7, e, dm, dn, do int32
	var h8, h9, dp, dq, a3, dr, ia, ds, bR, dt, du, ag, ib, ic, id, ie int32
	var bS, dv, dw, dx, ig, ih, ii, a4, dy, bT, dz, bU, dA, dB, ah, ai int32
	var dC, dD, i, dE, dF, ij, bV, N, aj, dG, ik, il, dH, dI, dJ, dK int32
	var dL, ak, al, bW, dM, dN, bX, dO, dP, S, dQ, dR, im, in, f, dS int32
	var dT, dU, io, ip, dV, dW, a5, dX, iq, dY, bY, dZ, d0, am, ir, is int32
	var it, iu, bZ, d1, d2, d3, iv, iw, ix, a6, d4, b0, d5, d6, d7, b1 int32
	var an, ao, d8, d9, j, ea, eb, iy, b2, O, ap, ec, iz, iA, ed, ee int32
	var ef, eg, eh, aq, ar, b3, ei, ej, b4, ek, el, em, en, eo, ep, eq int32
	var er, es, iB, et, eu, ev, iC, ew, ex, iD, iE, iF, P, iG, ey, ez int32
	var eA, iH, b5, iI, b6, eB, iJ, iK, iL, iM, T, as, iN, iO, at, eC int32
	var eD, b7, eE, eF, U, eG, iP, iQ, iR, u, eH, eI, iS, iT, iU, iV int32
	var eJ, eK, eL, eM, eN, eO, iW, eP, a7, iX, iY, iZ, eQ, v, i0, eR int32
	var i1, a8, i2, i3, i4, eS, F, i5, i6, eT, i7, i8, eU, eV, eW, eX int32
	var eY, au, eZ, e0, e1, e2, i9, ja, av, e3, e4, a9, b8, e5, e6, jb int32
	var e7, e8, e9, fa, h, fb, jc, ba, jd, fc, je, fd, jf, jg, G, jh int32
	var fe, b9, bb, ji, jj, jk, ff, r, fg, fh, jl, fi, ca, jm, fj, jn int32
	var jo, H, jp, fk, cb, bc, jq, jr, js, fl, I, fm, fn, jt, ju, fo int32
	var jv, jw, fp, fq, fr, fs, ft, aw, fu, fv, fw, fx, jx, jy, fy, fz int32
	var fA, fB, fC, cc, fD, fE, V, fF, fG, jz, jA, g, fH, fI, fJ, jB int32
	var jC, fK, fL, bd, fM, jD, fN, cd, fO, fP, ax, jE, jF, jG, jH, ce int32
	var fQ, fR, fS, jI, jJ, jK, be, fT, cf, fU, fV, fW, cg, ay, az, fX int32
	var fY, k, fZ, f0, jL, ch, Q, aA, f1, jM, jN, f2, f3, f4, f5, f6 int32
	var aB, aC, f7, jO, jP, f8, jQ, jR, f9, W, ga, jS, jT, jU, w, gb int32
	var gc, jV, jW, jX, jY, gd, ge, x, y, z, gf, jZ, j0, gg, bf, gh int32
	var j1, gi, bg, gj, gk, j2, gl, bh, gm, j3, gn, j4, gp, bi, j5, j6 int32
	var j7, gq, l, j8, bj, j9, bk, ka, kb, kc, gr, A, kd, ke, bl, kf int32
	var kg, kh, gs, J, ci, ki, kj, kk, gt, gu, kl, km, kn, cj, ck, cl int32
	var cm, gv, aD, gw, gx, gy, gz, gA, gB, ko, kp, aE, gC, gD, bm, cn int32
	var gE, gF, co, cp, gG, gH, gI, gJ, cq, gK, kq, gL, bn, gM, kr, ks int32
	var kt, B, ku, kv, kw, kx, gN, gO, gP, gQ, gR, bo, gS, ky, gT, kz int32
	var gU, bp, kA, kB, kC, gV, s, kD, cr, aF, kE, bq, kF, kG, kH, gW int32
	var C, kI, kJ, br, kK, kL, kM, gX, K, cs, kN, kO, kP, gY, gZ, kQ int32
	var kR, kS, ct, cu, cv, cw, g0, aG, g1, g2, g3, g4, g5, g6, kT, kU int32
	var aH, g7, g8, bs, cx, g9, ha, bt, bu, bv, bw, bx, hb, hc, hd, he int32
	var kV, cy, hf, hg, hh, hi, kW, kX, kY, by, bz, hj, hk, cz, cA, cB int32
	var bA, bB, bC, bD, cC, cD, cE, cF, cG, aI, aJ, aK, aL, aM, aN, hl int32
	var hm, cH, cI, cJ, hn, aO, aP, aQ, aR, aS, bE, bF, bG, bH, bI, ho int32
	var hp, X, Y, Z, aa, n, o, p, q, hq, hr, aT, aU, aV, bJ, bK int32
	var bL, hs, ht, aW, aX, aY, aZ, hu, hv, c, cK, kZ, hw, ab, ac int32
	_, _, _, _, _, _, _, _ = ie, ii, iu, ix, iF, jH, jK, kY
	hx = m.G0
	b = hx - 176
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hy {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	default:
		ac = 0
	}
f:
	m.G0 = b + 176
	return ac
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11830(m, l0)
	a = m.M
	ac = ab
	goto f
a:
	cK = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if kZ == cK {
		ab = cK
		goto e
	}
	hw = m.G1
	Fn12027(m)
	a = m.M
	Fn11819(m, hw+72971, c, hw+1278)
	a = m.M
	ab = cK
	goto e
p:
	hu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hu {
		c = aY
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hv
	if hv != 0 {
		c = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	c = aY
	goto a
h:
	if aX == 0 {
		c = aW
		goto a
	}
	aY = aW
	aZ = aX
	goto p
y:
	hs = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hs {
		aW = bJ
		aX = bL
		goto h
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ht
	if ht != 0 {
		aW = bJ
		aX = bL
		goto h
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aW = bJ
	aX = bL
	goto h
i:
	if aU == 0 {
		aW = aT
		aX = aV
		goto h
	}
	bJ = aT
	bK = aU
	bL = aV
	goto y
b:
	hq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hq {
		aT = n
		aU = p
		aV = q
		goto i
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hr
	if hr != 0 {
		aT = n
		aU = p
		aV = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aT = n
	aU = p
	aV = q
	goto i
g:
	if Y == 0 {
		aT = X
		aU = Z
		aV = aa
		goto i
	}
	n = X
	o = Y
	p = Z
	q = aa
	goto b
z:
	ho = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ho {
		X = bF
		Y = bG
		Z = bH
		aa = bI
		goto g
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hp
	if hp != 0 {
		X = bF
		Y = bG
		Z = bH
		aa = bI
		goto g
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	X = bF
	Y = bG
	Z = bH
	aa = bI
	goto g
j:
	if aO == 0 {
		X = aP
		Y = aQ
		Z = aR
		aa = aS
		goto g
	}
	bE = aO
	bF = aP
	bG = aQ
	bH = aR
	bI = aS
	goto z
q:
	hn = 0
	aO = cH
	aP = cI
	aQ = cJ
	aR = hn
	aS = hn
	goto j
r:
	hl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hl {
		aO = aJ
		aP = aK
		aQ = aL
		aR = aM
		aS = aN
		goto j
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hm
	if hm != 0 {
		aO = aJ
		aP = aK
		aQ = aL
		aR = aM
		aS = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
	goto j
s:
	aI = cC
	aJ = cD
	aK = cE
	aL = cF
	aM = cG
	aN = 0
	goto r
k:
	cC = bA
	cD = bB
	cE = bC
	cF = bD
	cG = 0
	goto s
t:
	bA = cz
	bB = cA
	bC = cB
	bD = 0
	goto k
A:
	cz = hj
	cA = 0
	cB = hk
	goto t
u:
	if by == 0 {
		c = bz
		goto a
	}
	hj = by
	hk = bz
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hf
	hh = m.G1
	if cy == 0 {
		goto aZ
	}
	hi = 107423
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hh + hi
	kW = m.G34
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, hh+55889, b+32)
	a = m.M
	by = cy
	bz = hg
	goto u
C:
	hc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hc {
		goto D
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hd
	if hd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	he = 840
	kV = Fn12080(m)
	a = m.M
	if kV != 0 {
		by = Q
		bz = he
		goto u
	}
	cy = Q
	hf = hb
	hg = he
	goto B
l:
	aI = bt
	aJ = bu
	aK = bv
	aL = bw
	aM = 0
	aN = bx
	goto r
E:
	gI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gI {
		goto F
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gJ
	if gJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if gH == 0 {
		goto a1
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gK {
		gL = cq
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gK + 1
	kq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gL = kq
a2:
	Fn11841(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ac = gL
	goto f
v:
	gG = 0
	n = co
	o = cp
	p = gG
	q = gG
	goto b
G:
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gg = Fn12048(m, jZ, j0)
	a = m.M
	if 0 <= gg {
		goto a3
	}
	c = 853
	goto a
c:
	gf = 0
	bE = x
	bF = y
	bG = gf
	bH = gf
	bI = z
	goto z
d:
	f7 = 841
	jO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f8 = Fn12026(m, jO, jP)
	a = m.M
	if f8 < 0 {
		c = f7
		goto a
	}
	if f8 == 0 {
		goto G
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f9 = Fn12026(m, jQ, jR)
	a = m.M
	if f9 < 0 {
		c = f7
		goto a
	}
	if f9 == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ga {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ga + 1
a4:
	jS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jS
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	w = m.Env.PyObject_VectorcallMethod(m, jU, b+128, int32(-2147483646), int32(0))
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gb {
		goto H
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gc
	if gc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	if w != 0 {
		goto a5
	}
	c = 842
	goto a
w:
	iG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyObject_IsInstance(m, iG, P)
	a = m.M
	if ey != -1 {
		goto a6
	}
	x = P
	y = 828
	z = 0
	goto c
I:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	iC = Fn12080(m)
	a = m.M
	if iC != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = et
	ew = m.G1
	if N != 0 {
		goto a8
	}
	ex = 29060
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew + ex
	iD = m.G34
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, ew+55889, b+80)
	a = m.M
a7:
	X = 844
	Y = N
	Z = 0
	aa = 0
	goto g
K:
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto L
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	es = 847
	iB = Fn12080(m)
	a = m.M
	if iB == 0 {
		cy = O
		hf = ep
		hg = es
		goto B
	}
	by = O
	bz = es
	goto u
M:
	em = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < en {
		ab = em
		goto e
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = en + 1
	ab = eo
	goto e
aY:
	if l2 != 0 {
		goto M
	}
	c = 856
	goto a
aX:
	if l2 != 0 {
		goto M
	}
	c = 854
	goto a
aW:
	if l2 != 0 {
		goto ba
	}
	c = 846
	goto a
aV:
	if l2 != 0 {
		goto bb
	}
	c = 843
	goto a
aU:
	hz = m.G5
	if l2 == hz {
		goto bc
	}
	cL = 788
	if l2 == 0 {
		c = cL
		goto a
	}
	hA = m.G1
	hB = m.G16
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+38801)
	a = m.M
	c = cL
	goto a
bc:
	hD = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[197])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cN == 0 {
		goto bd
	}
	hF = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, bM, cM)
	a = m.M
	D = hF
be:
	if D != 0 {
		goto bf
	}
	c = 824
	goto a
bd:
	hG = m.Env.PyObject_GetAttr(m, bM, cM)
	a = m.M
	D = hG
	goto be
bf:
	hH = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[197])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if cP == 0 {
		goto bg
	}
	hJ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, bN, cO)
	a = m.M
	L = hJ
bh:
	cQ = 824
	if L == 0 {
		hj = D
		hk = cQ
		goto A
	}
	cR = 0
	cS = Fn12048(m, D, L)
	a = m.M
	if cS < cR {
		bA = D
		bB = L
		bC = cQ
		bD = cR
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	cV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if cS != 0 {
		goto bi
	}
	hL = m.G1
	cX = 826
	hM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = m.Env.PyObject_Str(m, hM)
	a = m.M
	if a0 == 0 {
		c = cX
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[199])))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	hP = m.G33
	if hO == hP {
		t = a0
		goto bj
	}
	cY = Fn12006(m, a0, hN)
	a = m.M
	if cY == 0 {
		c = cX
		goto a
	}
	t = cY
bj:
	hQ = m.G1
	cZ = 826
	bO = 0
	hR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = m.Env.PyObject_Str(m, hR)
	a = m.M
	if a1 != 0 {
		goto bk
	}
	n = cZ
	o = t
	p = 0
	q = bO
	goto b
bg:
	hK = m.Env.PyObject_GetAttr(m, bN, cO)
	a = m.M
	L = hK
	goto bh
bi:
	dg = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[200])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[201])))
	h2 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, h1, bQ, h2)
	a = m.M
	if af == 0 {
		goto bl
	}
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dh {
		P = af
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dh + 1
	P = af
	goto w
bk:
	hS = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[199])))
	hT = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hU = m.G33
	if hT == hU {
		E = a1
		goto P
	}
	c0 = Fn12006(m, a1, hS)
	a = m.M
	if c0 != 0 {
		E = c0
		goto P
	}
	n = cZ
	o = t
	p = 0
	q = bO
	goto b
P:
	c1 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	hX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c4 = 25
	c5 = 31
	c6 = 2
	c7 = 7
	ad = Fn12049(m, b+128, 4, hX+hY+33, c3<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c3)>>(uint(c6)%32))&c7|(c2<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c2)>>(uint(c6)%32))&c7))
	a = m.M
	if ad == 0 {
		n = 825
		o = t
		p = E
		q = bO
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto Q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto R
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	ae = Fn11812(m, h0, b+168, -2147483647)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto S
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	a2 = 825
	if ae == 0 {
		c = a2
		goto a
	}
	bP = 0
	Fn11853(m, ae, bP, bP, bP)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		c = a2
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		c = a2
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	c = a2
	goto a
bl:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto T
	}
	h3 = m.G20
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, di, h4)
	a = m.M
	if h5 != 0 {
		goto bm
	}
	c = 828
	goto a
T:
	dj = Fn11826(m, bQ)
	a = m.M
	if dj != 0 {
		P = dj
		goto w
	}
	c = 828
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bb:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dk + 1
bn:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	e = m.Env.PyObject_VectorcallMethod(m, h7, b+128, int32(-2147483647), dl)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto U
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if e == 0 {
		c = 844
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h8 = m.G13
	if do == h8 {
		goto bo
	}
	h9 = m.G11
	if do != h9 {
		goto bp
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp != 2 {
		ag = dp
		goto V
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dr {
		ds = dq
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dr + 1
	ia = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = ia
bq:
	bR = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dt <= 1073741823 {
		bU = bR
		dA = dt
		dB = a3
		goto W
	}
	ah = bR
	ai = a3
X:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		ak = ah
		al = ai
		goto m
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD == 0 {
		dJ = ah
		dK = e
		dL = ai
		goto Y
	}
	ak = ah
	al = ai
m:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	dM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dM {
		goto Z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = dN
	if dN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	dO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dO {
		goto d
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = dP
	if dP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto d
Y:
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	ak = dJ
	al = dL
	goto m
br:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto aa
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ij = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ij)+112))
	N = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if N != 0 {
		goto bs
	}
	et = 0
	goto I
ab:
	x = e
	y = 844
	z = 0
	goto c
bp:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto br
	}
	goto ab
W:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dA + 1
	ah = bU
	ai = dB
	goto X
bt:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dy + 1
bu:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741824 <= dz {
		ah = bT
		ai = a4
		goto X
	}
	bU = bT
	dA = dz
	dB = a4
	goto W
V:
	if ag < 3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ib = m.G1
	ic = m.G34
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, ib+106887, b+48)
	a = m.M
	goto ab
bo:
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if du == 2 {
		goto bt
	}
	ag = du
	goto V
bv:
	bS = 0
	dv = 844
	if ag < bS {
		x = e
		y = dv
		z = bS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	dw = m.G1
	if ag == 1 {
		goto bw
	}
	dx = 29060
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw + dx
	ig = m.G34
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, dw+55889, b+64)
	a = m.M
	x = e
	y = dv
	z = bS
	goto c
bw:
	dx = 107423
	goto bx
bs:
	aj = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aj == 0 {
		et = 1
		goto I
	}
	dG = 0
	ik = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	il = Fn12081(m, ik, 2)
	a = m.M
	if !(dG <= il) {
		bt = aj
		bu = dG
		bv = 844
		bw = N
		bx = i
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		ak = aj
		al = N
		goto m
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		ak = aj
		al = N
		goto m
	}
	dJ = aj
	dK = i
	dL = N
	goto Y
ba:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dQ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ + 1
by:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dR
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	f = m.Env.PyObject_VectorcallMethod(m, in, b+128, int32(-2147483647), dR)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dS {
		goto ac
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dT
	if dT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if f == 0 {
		c = 847
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	io = m.G13
	if dU == io {
		goto bz
	}
	ip = m.G11
	if dU != ip {
		goto bA
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dV != 2 {
		am = dV
		goto ad
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dX {
		dY = dW
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dX + 1
	iq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dY = iq
bB:
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if dZ <= 1073741823 {
		d6 = a5
		d7 = dZ
		b1 = bY
		goto ae
	}
	an = a5
	ao = bY
af:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d8 {
		aq = an
		ar = ao
		goto n
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d9
	if d9 == 0 {
		ef = an
		eg = f
		eh = ao
		goto ag
	}
	aq = an
	ar = ao
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	ei = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ei {
		goto ah
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ej
	if ej != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ah:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	ek = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ek {
		goto d
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = el
	if el != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto d
ag:
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	aq = ef
	ar = eh
	goto n
bC:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto ai
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	iy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(iy)+112))
	O = m.T0[b2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if O != 0 {
		goto bD
	}
	ep = 0
	goto K
aj:
	x = f
	y = 847
	z = 0
	goto c
bA:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto bC
	}
	goto aj
ae:
	*(*int32)(unsafe.Add(a, uint32(b1))) = d7 + 1
	an = d6
	ao = b1
	goto af
bE:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d4 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = d4 + 1
bF:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= d5 {
		an = a6
		ao = b0
		goto af
	}
	d6 = a6
	d7 = d5
	b1 = b0
	goto ae
ad:
	if am < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	ir = m.G1
	is = m.G34
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, ir+106887, b+96)
	a = m.M
	goto aj
bz:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d0 == 2 {
		goto bE
	}
	am = d0
	goto ad
bG:
	bZ = 0
	d1 = 847
	if am < bZ {
		x = f
		y = d1
		z = bZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	d2 = m.G1
	if am == 1 {
		goto bH
	}
	d3 = 29060
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d2 + d3
	iv = m.G34
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, d2+55889, b+112)
	a = m.M
	x = f
	y = d1
	z = bZ
	goto c
bH:
	d3 = 107423
	goto bI
bD:
	ap = m.T0[b2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ap == 0 {
		ep = 1
		goto K
	}
	ec = 0
	iz = m.T0[b2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	iA = Fn12081(m, iz, 2)
	a = m.M
	if !(ec <= iA) {
		bt = O
		bu = ec
		bv = 847
		bw = ap
		bx = j
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ed {
		aq = O
		ar = ap
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		aq = O
		ar = ap
		goto n
	}
	ef = O
	eg = j
	eh = ap
	goto ag
a8:
	ex = 107423
	goto a9
a6:
	ez = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ez {
		goto ak
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eA
	if eA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	if ey != 0 {
		goto bJ
	}
	iH = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[205])))
	iI = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 == iI {
		goto bK
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+84))
	iK = m.G33
	if eB == iK {
		goto al
	}
	if iJ&268435456 == 0 {
		goto al
	}
bK:
	iL = m.Env.PyNumber_Remainder(m, b5, b6)
	a = m.M
	T = iL
bL:
	as = 829
	if T == 0 {
		c = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	iN = m.G16
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	at = Fn11812(m, iO, b+132, -2147483647)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	if at == 0 {
		c = as
		goto a
	}
	b7 = 0
	Fn11853(m, at, b7, b7, b7)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		c = as
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	if eF != 0 {
		c = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	c = as
	goto a
bJ:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eG + 1
bM:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iP
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	u = m.Env.PyObject_VectorcallMethod(m, iR, b+128, int32(-2147483646), int32(0))
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eH {
		goto an
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eI
	if eI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	if u != 0 {
		goto bN
	}
	c = 831
	goto a
al:
	iM = m.Env.PyUnicode_Format(m, b5, b6)
	a = m.M
	T = iM
	goto bL
bN:
	iS = m.G26
	if u == iS {
		goto ao
	}
	iT = m.G14
	if u == iT {
		goto ao
	}
	iU = m.G5
	if u != iU {
		goto bO
	}
ao:
	iV = m.G26
	eL = base.B2i32(u == iV)
bP:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto ap
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eL != 0 {
		goto bQ
	}
	iW = m.G1
	eP = 832
	a7 = m.Env.PyObject_Str(m, eO)
	a = m.M
	if a7 == 0 {
		c = eP
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[199])))
	iY = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iZ = m.G33
	if iY == iZ {
		v = a7
		goto bR
	}
	eQ = Fn12006(m, a7, iX)
	a = m.M
	if eQ == 0 {
		c = eP
		goto a
	}
	v = eQ
bR:
	i0 = m.G1
	eR = 832
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = m.Env.PyObject_Str(m, i1)
	a = m.M
	if a8 == 0 {
		aY = eR
		aZ = v
		goto p
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[199])))
	i3 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	i4 = m.G33
	if i3 == i4 {
		F = a8
		goto bS
	}
	eS = Fn12006(m, a8, i2)
	a = m.M
	if eS == 0 {
		aY = eR
		aZ = v
		goto p
	}
	F = eS
bS:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	eT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	i7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eV = 25
	eW = 31
	eX = 2
	eY = 7
	au = Fn12049(m, b+164, 3, i7+i8+18, eU<<(uint(eV)%32)>>(uint(eW)%32)+int32(uint32(eU)>>(uint(eX)%32))&eY|(eT<<(uint(eV)%32)>>(uint(eW)%32)+int32(uint32(eT)>>(uint(eX)%32))&eY))
	a = m.M
	if au != 0 {
		goto bT
	}
	bJ = 832
	bK = F
	bL = v
	goto y
bO:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eJ <= eK {
		eL = eK
		goto bP
	}
	cH = u
	cI = 831
	cJ = eJ
	goto q
bQ:
	jb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e7 = Fn12048(m, eO, jb)
	a = m.M
	if 0 <= e7 {
		goto bU
	}
	c = 833
	goto a
bT:
	eZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eZ {
		goto aq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e0
	if e0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto ar
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	av = Fn11812(m, ja, b+132, -2147483647)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	a9 = 832
	if av == 0 {
		c = a9
		goto a
	}
	b8 = 0
	Fn11853(m, av, b8, b8, b8)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		c = a9
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e6
	if e6 != 0 {
		c = a9
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	c = a9
	goto a
bU:
	if e7 == 0 {
		goto bV
	}
	e8 = m.G5
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < e9 {
		ab = e8
		goto e
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = e9 + 1
	ab = fa
	goto e
bV:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		ba = h
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fb + 1
	jc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = jc
bW:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[207])))
	je = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto bX
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, ba, fc)
	a = m.M
	G = jf
bY:
	if G != 0 {
		goto bZ
	}
	co = 837
	cp = h
	goto v
bX:
	jg = m.Env.PyObject_GetAttr(m, ba, fc)
	a = m.M
	G = jg
	goto bY
bZ:
	jh = m.G1
	fe = 837
	b9 = 0
	bb = m.Env.PyObject_Str(m, G)
	a = m.M
	if bb == b9 {
		bA = G
		bB = b9
		bC = fe
		bD = h
		goto k
	}
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[199])))
	jj = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jk = m.G33
	if jj == jk {
		r = bb
		goto b0
	}
	ff = Fn12006(m, bb, ji)
	a = m.M
	if ff == 0 {
		bA = G
		bB = b9
		bC = fe
		bD = h
		goto k
	}
	r = ff
b0:
	fg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fg {
		goto at
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fh
	if fh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	jl = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[208])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fj == 0 {
		goto b1
	}
	jn = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, ca, fi)
	a = m.M
	H = jn
b2:
	if H != 0 {
		goto b3
	}
	n = 838
	o = h
	p = r
	q = 0
	goto b
b1:
	jo = m.Env.PyObject_GetAttr(m, ca, fi)
	a = m.M
	H = jo
	goto b2
b3:
	jp = m.G1
	fk = 838
	cb = 0
	bc = m.Env.PyObject_Str(m, H)
	a = m.M
	if bc == cb {
		cC = H
		cD = cb
		cE = fk
		cF = h
		cG = r
		goto s
	}
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[199])))
	jr = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	js = m.G33
	if jr == js {
		I = bc
		goto b4
	}
	fl = Fn12006(m, bc, jq)
	a = m.M
	if fl == 0 {
		cC = H
		cD = cb
		cE = fk
		cF = h
		cG = r
		goto s
	}
	I = fl
b4:
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto au
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	fo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	jv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fq = 25
	fr = 31
	fs = 2
	ft = 7
	aw = Fn12049(m, b+164, 3, jv+jw+1, fp<<(uint(fq)%32)>>(uint(fr)%32)+int32(uint32(fp)>>(uint(fs)%32))&ft|(fo<<(uint(fq)%32)>>(uint(fr)%32)+int32(uint32(fo)>>(uint(fs)%32))&ft))
	a = m.M
	if aw == 0 {
		n = 837
		o = h
		p = r
		q = I
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fw {
		goto aw
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fx
	if fx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	fy = m.Env.PyObject_VectorcallMethod(m, jy, b+128, int32(-2147483646), int32(0))
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fz {
		goto ax
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fA
	if fA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ax:
	fB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fB {
		goto ay
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	if fy == 0 {
		c = 837
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fy
	fD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fD {
		goto az
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fE
	if fE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
az:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fF {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fF + 1
b5:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fG
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	g = m.Env.PyObject_VectorcallMethod(m, jA, b+128, int32(-2147483647), fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	if g == 0 {
		c = 840
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jB = m.G13
	if fJ == jB {
		goto b6
	}
	jC = m.G11
	if fJ != jC {
		goto b7
	}
	fK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fK != 2 {
		ax = fK
		goto aB
	}
	fL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fM {
		fN = fL
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fM + 1
	jD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fN = jD
b8:
	cd = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fO <= 1073741823 {
		fV = bd
		fW = fO
		cg = cd
		goto aC
	}
	ay = bd
	az = cd
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		aB = ay
		aC = az
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY == 0 {
		f4 = ay
		f5 = g
		f6 = az
		goto aE
	}
	aB = ay
	aC = az
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	goto d
aE:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	aB = f4
	aC = f6
	goto o
b9:
	fZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fZ {
		goto aF
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f0
	if f0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	jL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	Q = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Q != 0 {
		goto ca
	}
	hb = 0
	goto C
aG:
	x = g
	y = 840
	z = 0
	goto c
b7:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto b9
	}
	goto aG
aC:
	*(*int32)(unsafe.Add(a, uint32(cg))) = fW + 1
	ay = fV
	az = cg
	goto aD
cb:
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fT + 1
cc:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741824 <= fU {
		ay = be
		az = cf
		goto aD
	}
	fV = be
	fW = fU
	cg = cf
	goto aC
aB:
	if ax < 3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jE = m.G1
	jF = m.G34
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+106887, b)
	a = m.M
	goto aG
b6:
	fP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fP == 2 {
		goto cb
	}
	ax = fP
	goto aB
cd:
	ce = 0
	fQ = 840
	if ax < ce {
		x = g
		y = fQ
		z = ce
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	fR = m.G1
	if ax == 1 {
		goto ce
	}
	fS = 29060
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fR + fS
	jI = m.G34
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fR+55889, b+16)
	a = m.M
	x = g
	y = fQ
	z = ce
	goto c
ce:
	fS = 107423
	goto cf
ca:
	aA = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aA == 0 {
		hb = 1
		goto C
	}
	f1 = 0
	jM = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	jN = Fn12081(m, jM, 2)
	a = m.M
	if !(f1 <= jN) {
		bt = Q
		bu = f1
		bv = 840
		bw = aA
		bx = k
		goto l
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f2 {
		aB = Q
		aC = aA
		goto o
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f3
	if f3 != 0 {
		aB = Q
		aC = aA
		goto o
	}
	f4 = Q
	f5 = k
	f6 = aA
	goto aE
a5:
	jV = m.G26
	if w == jV {
		goto aH
	}
	jW = m.G14
	if w == jW {
		goto aH
	}
	jX = m.G5
	if w != jX {
		goto cg
	}
aH:
	jY = m.G26
	gH = base.B2i32(w == jY)
	goto E
cg:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if gd <= ge {
		gH = ge
		goto E
	}
	cH = w
	cI = 842
	cJ = gd
	goto q
a3:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gg == 0 {
		goto ch
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gh {
		gi = bf
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gh + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gi = j1
ci:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bg == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gj {
		goto x
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk
	if gk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ac = gi
	goto f
ch:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gl = Fn12048(m, bf, j2)
	a = m.M
	if !(0 <= gl) {
		c = 855
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gl == 0 {
		goto cj
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gm {
		gn = bh
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gm + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gn = j3
ck:
	Fn11841(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ac = gn
	goto f
cj:
	j4 = m.G1
	gp = 861
	bi = m.Env.PyObject_Str(m, bh)
	a = m.M
	if bi == 0 {
		c = gp
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[199])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	j7 = m.G33
	if j6 == j7 {
		l = bi
		goto cl
	}
	gq = Fn12006(m, bi, j5)
	a = m.M
	if gq == 0 {
		c = gp
		goto a
	}
	l = gq
cl:
	j8 = m.G1
	bj = 861
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = m.Env.PyObject_Str(m, j9)
	a = m.M
	if bk == 0 {
		co = bj
		cp = l
		goto v
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[199])))
	kb = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kc = m.G33
	if kb == kc {
		A = bk
		goto cm
	}
	gr = Fn12006(m, bk, ka)
	a = m.M
	if gr == 0 {
		co = bj
		cp = l
		goto v
	}
	A = gr
cm:
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = m.Env.PyObject_Str(m, ke)
	a = m.M
	if bl == 0 {
		n = bj
		o = l
		p = A
		q = 0
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[199])))
	kg = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	kh = m.G33
	if kg == kh {
		J = bl
		goto aI
	}
	gs = Fn12006(m, bl, kf)
	a = m.M
	if gs != 0 {
		J = gs
		goto aI
	}
	n = bj
	o = l
	p = A
	q = 0
	goto b
aI:
	ci = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	gt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	gu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	kl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	km = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	gv = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aD = Fn12049(m, b+128, 6, kl+km+kn+45, gu<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gu)>>(uint(cl)%32))&cm|(gt<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gt)>>(uint(cl)%32))&cm)|(gv<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gv)>>(uint(cl)%32))&cm))
	a = m.M
	if aD == 0 {
		n = 859
		o = l
		p = A
		q = J
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		goto aJ
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gx
	if gx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	gy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gy {
		goto aK
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gz
	if gz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	gA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gA {
		goto aL
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gB
	if gB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	ko = m.G12
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	aE = Fn11812(m, kp, b+124, -2147483647)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gC {
		goto aM
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gD
	if gD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	bm = 859
	if aE == 0 {
		c = bm
		goto a
	}
	cn = 0
	Fn11853(m, aE, cn, cn, cn)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gE {
		c = bm
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gF
	if gF != 0 {
		c = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	c = bm
	goto a
a1:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gM {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gM + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	kr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kr
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[198])))
	B = m.Env.PyObject_VectorcallMethod(m, kt, b+128, int32(-2147483646), int32(0))
	a = m.M
	Fn11778(m, bn)
	a = m.M
	if B == 0 {
		c = 845
		goto a
	}
	ku = m.G26
	if B == ku {
		goto aN
	}
	kv = m.G14
	if B == kv {
		goto aN
	}
	kw = m.G5
	if B != kw {
		goto co
	}
aN:
	kx = m.G26
	gP = base.B2i32(B == kx)
cp:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto aO
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gP == 0 {
		goto cq
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gS {
		gT = bo
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gS + 1
	ky = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gT = ky
cr:
	Fn11841(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ac = gT
	goto f
co:
	gN = 0
	gO = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if gN <= gO {
		gP = gO
		goto cp
	}
	cH = B
	cI = 845
	cJ = gN
	goto q
cq:
	kz = m.G1
	gU = 852
	bp = m.Env.PyObject_Str(m, bo)
	a = m.M
	if bp == 0 {
		c = gU
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[199])))
	kB = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kC = m.G33
	if kB == kC {
		s = bp
		goto cs
	}
	gV = Fn12006(m, bp, kA)
	a = m.M
	if gV == 0 {
		c = gU
		goto a
	}
	s = gV
cs:
	kD = m.G1
	cr = 852
	aF = 0
	kE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = m.Env.PyObject_Str(m, kE)
	a = m.M
	if bq == aF {
		cz = s
		cA = aF
		cB = cr
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[199])))
	kG = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	kH = m.G33
	if kG == kH {
		C = bq
		goto ct
	}
	gW = Fn12006(m, bq, kF)
	a = m.M
	if gW == 0 {
		cz = s
		cA = aF
		cB = cr
		goto t
	}
	C = gW
ct:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = m.Env.PyObject_Str(m, kJ)
	a = m.M
	if br == 0 {
		goto aP
	}
	kK = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[199])))
	kL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kM = m.G33
	if kL == kM {
		K = br
		goto cu
	}
	gX = Fn12006(m, br, kK)
	a = m.M
	if gX == 0 {
		goto aP
	}
	K = gX
cu:
	cs = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	gY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	gZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	kQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ct = 25
	cu = 31
	cv = 2
	cw = 7
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aG = Fn12049(m, b+128, 6, kQ+kR+kS+45, gZ<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(gZ)>>(uint(cv)%32))&cw|(gY<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(gY)>>(uint(cv)%32))&cw)|(g0<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(g0)>>(uint(cv)%32))&cw))
	a = m.M
	if aG != 0 {
		goto cv
	}
	aI = s
	aJ = aF
	aK = 850
	aL = 0
	aM = K
	aN = C
	goto r
aP:
	bt = s
	bu = aF
	bv = cr
	bw = 0
	bx = C
	goto l
cv:
	g1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g1 {
		goto aQ
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g2
	if g2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g3 {
		goto aR
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g4
	if g4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	g5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g5 {
		goto aS
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g6
	if g6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	kT = m.G12
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	aH = Fn11812(m, kU, b+124, -2147483647)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g7 {
		goto aT
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g8
	if g8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	bs = 850
	if aH == 0 {
		c = bs
		goto a
	}
	cx = 0
	Fn11853(m, aH, cx, cx, cx)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		c = bs
		goto a
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		c = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = bs
	goto a
aZ:
	hi = 29060
	goto a0
}
