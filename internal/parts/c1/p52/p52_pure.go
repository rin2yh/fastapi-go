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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 28427
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 107542
	iW = m.G16
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bh+106922, b+80)
	a = m.M
e:
	c9 = m.G1
	Fn780(m, c9+28400, 2198, c9+2244)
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
	Fn780(m, iC+28400, am, iC+2244)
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
	iQ = Fn927(m, l3, l1+l2<<2, b+168, bV, b+140, l2, bT, iP+28427, bV)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf + 28427
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf + 107542
	iR = m.G16
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, bf+106922, b+112)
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
	lD = m.Env.Py_EnterRecursiveCall(m, lC+14230)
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
	lS = m.Env.PyErr_Format(m, lR, lP+71878, b+64)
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
	eN = 29282
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM + eN
	ka = m.G34
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, eM+55781, b+48)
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
	j4 = m.Env.PyErr_Format(m, j3, j1+107006, b+16)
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
	eA = 29282
db:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez + eA
	j5 = m.G34
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, ez+55781, b+32)
	a = m.M
	f = d
	x = cf
	z = U
	j = e
	goto b
da:
	eA = 107542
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
	eN = 107542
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
	Fn780(m, fL+28400, z, fL+2244)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = gH + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ll
		lm = m.G16
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		lo = m.Env.PyErr_Format(m, ln, gH+29047, b)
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
	m.Env.PyErr_SetString(m, lH, lF+53211)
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
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, hW, v, hX, co, cp, dn, cq, hY, hZ, aO, b1, h0, h1, h2, b2 int32
	var do, K, cr, dp, cs, h3, h4, b3, h5, h6, h7, dq, dr, ds, dt, aP int32
	var h8, h9, ct, aK, du, dv, dw, dx, dy, dz, dA, dB, ia, cu, dC, ib int32
	var ic, dD, bo, Y, b, c, y, j, W, X, n, o, dE, dF, id, ie int32
	var a1, dG, dH, dI, dJ, dK, dL, ig, ih, a2, cv, dM, dN, dO, ii, ij int32
	var ik, il, im, in, io, ip, dP, dQ, dR, dS, iq, a3, p, dT, dU, dV int32
	var dW, ir, is, dX, dY, dZ, d0, d1, d2, it, b4, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, f, bp, b5, bq, cw, br, d, bs, b6, bt, w, bu, iu int32
	var ad, iv, eb, iw, cx, ix, ec, au, iy, iz, iA, iB, iC, b7, ed, ee int32
	var iD, bv, cy, ef, cz, eg, eh, ei, ej, bw, ek, el, cA, cB, cC, iE int32
	var iF, cD, em, iG, iH, bx, iI, iJ, by, en, b8, eo, ep, eq, iK, iL int32
	var k, er, es, et, eu, iM, iN, u, ev, ew, a4, ex, iO, b9, iP, iQ int32
	var iR, ey, iS, ez, eA, iT, iU, iV, iW, eB, eC, iX, eD, eE, iY, eF int32
	var iZ, eG, i0, eH, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, cE, jb int32
	var eI, eJ, jc, eK, eL, jd, je, jf, eM, ca, jg, eN, eO, jh, ji, eP int32
	var jj, jk, jl, eQ, eR, jm, eS, jn, eT, jo, eU, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, ae, jz, cb, cF, eV, af, eW, eX, x, eY, eZ int32
	var e0, e1, jA, jB, jC, e2, e3, e4, e5, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, bz, Z, jL, e6, e7, jM, jN, jO, jP, e8, cc, e9, fa, av, jQ int32
	var fb, fc, aQ, aR, fd, fe, ff, jR, jS, a5, cG, fg, fh, fi, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, fj, j1, j2, j3, fk, bA, aw, bB, cH, fl int32
	var cI, fm, fn, fo, fp, bC, fq, fr, cJ, cK, cL, j4, j5, cM, fs, j6 int32
	var j7, j8, j9, ka, cd, ft, fu, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, fv, fw, kb, a6, a7, fx, kc, kd, ce, fy, fz, fA, fB, fC, fD int32
	var fE, fF, cN, cO, cP, cQ, cR, ke, kf, bN, fG, cf, fH, aS, aL, aT int32
	var aU, aV, aW, aX, aY, aZ, fI, fJ, cg, fK, fL, e, g, i, l, s int32
	var t, r, aa, q, fM, fN, kg, kh, h, fO, fP, fQ, fR, ki, fS, fT int32
	var kj, kk, kl, km, kn, fU, cS, fV, cT, ko, fW, kp, bO, kq, bP, fX int32
	var fY, fZ, f0, kr, ks, kt, ku, kv, f1, cU, kw, ch, kx, bQ, ky, ag int32
	var f2, f3, f4, f5, kz, kA, ah, f6, cV, f7, f8, f9, ga, gb, kB, kC int32
	var a8, gc, cW, gd, ge, gf, kD, kE, ab, gg, gh, gi, kF, kG, a9, cX int32
	var gj, gk, gl, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var gm, gn, kU, ba, ax, gp, cY, kV, cZ, kW, bR, kX, ai, gq, gr, gs int32
	var gt, gu, gv, kY, kZ, bb, gw, c0, gx, gy, gz, k0, k1, k2, k3, k4 int32
	var bS, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, z, gK, gL, k5, k6 int32
	var ay, gM, gN, gO, ci, gP, k7, k8, gQ, gR, gS, gT, gU, cj, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, gV, gW, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aM, gX, gY, gZ, g0, L, N, O, P, Q int32
	var R, S, T, U, V, ac, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, g1, g2, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, g3, g4 int32
	var A, B, C, J, D, E, F, G, H, I, g5, dc, dd, g6, g7, g8 int32
	var g9, ha, de, hb, hc, hd, he, k9, hf, hg, df, hh, hi, hj, dg, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, dh, di, dj int32
	var bT, bU, bV, bW, bX, bY, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, ck, cl, cm, hK, hL, a0, aN, cn, hM, hN, bZ, b0 int32
	var la, lb, lc, hO, hP, ld, le, lf, hQ, hR, lg, lh, hS, hT int64
	var li, bn, lj, lk, hU, dk, ll, hV, dl, lm, ln, lo, lp, lq float64
	_, _, _, _, _, _, _ = h2, h7, i9, jx, kv, kT, k4
	dm = 0
	hW = m.G0
	v = hW - 160
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = dm
	hX = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(hX)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(v)+144)) = la
	if l3 == dm {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto g
	}
	if co == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(v+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = b3 + 51966
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = b3 + 3522
	*(*int32)(unsafe.Add(a, uint32(v)+92)) = b3 + 107542
	h5 = m.G16
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, b3+106922, v+80)
	a = m.M
g:
	dt = m.G1
	Fn2591(m, dt+51952, 73, dt+2886)
	a = m.M
	bZ = 0
	b0 = v
n:
	m.G0 = b0 + 160
	return bZ
o:
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+140))
	if cn == 0 {
		bZ = a0
		b0 = aN
		goto n
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hM {
		bZ = a0
		b0 = aN
		goto n
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hN
	if hN != 0 {
		bZ = a0
		b0 = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bZ = a0
	b0 = aN
	goto n
aa:
	hK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hK {
		a0 = ck
		aN = cm
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hL
	if hL != 0 {
		a0 = ck
		aN = cm
		goto o
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	a0 = ck
	aN = cm
	goto o
ab:
	if bY == 0 {
		goto y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hy {
		goto y
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hz
	if hz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
y:
	if bT == 0 {
		goto z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hA {
		goto z
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hB
	if hB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
z:
	if bU == 0 {
		goto A
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hC {
		goto A
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hD
	if hD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
A:
	if bV == 0 {
		goto B
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hE {
		goto B
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hF
	if hF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
B:
	if bX == 0 {
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hG {
		goto C
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hH
	if hH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hI {
		goto D
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hJ
	if hJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if di == 0 {
		a0 = dh
		aN = dj
		goto o
	}
	ck = dh
	cl = di
	cm = dj
	goto aa
ac:
	dh = hp
	di = hr
	dj = hs
	bT = hq
	bU = hu
	bV = hv
	bW = hw
	bX = hx
	bY = ht
	goto ab
ad:
	if 1073741823 < df {
		goto ae
	}
	ho = df + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ho
	if ho != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ae:
	hp = hf
	hq = hg
	hr = hi
	hs = hh
	ht = hj
	hu = hk
	hv = hl
	hw = hm
	hx = hn
	goto ac
af:
	k9 = *(*int32)(unsafe.Add(a, uint32(de)))
	hf = 0
	hg = g7
	df = k9
	hh = g8
	hi = g9
	hj = ha
	dg = de
	hk = hb
	hl = hc
	hm = hd
	hn = he
	goto ad
E:
	g6 = m.G1
	Fn2591(m, g6+51952, dc, g6+2886)
	a = m.M
	g7 = Y
	g8 = b
	g9 = c
	ha = dd
	de = j
	hb = W
	hc = X
	hd = n
	he = o
	goto af
a:
	g5 = m.G1
	Fn2591(m, g5+51952, J, g5+2886)
	a = m.M
	if D == 0 {
		goto a7
	}
	g7 = C
	g8 = A
	g9 = B
	ha = I
	de = D
	hb = E
	hc = F
	hd = G
	he = H
	goto af
p:
	g3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g3 {
		A = bd
		B = be
		C = bf
		J = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		goto a
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g4
	if g4 != 0 {
		A = bd
		B = be
		C = bf
		J = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	A = bd
	B = be
	C = bf
	J = bg
	D = bh
	E = bi
	F = bj
	G = bk
	H = bl
	I = bm
	goto a
c:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g1 {
		goto ag
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g2
	if g2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ag:
	if aj == 0 {
		A = ak
		B = al
		C = am
		J = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		I = at
		goto a
	}
	bc = aj
	bd = ak
	be = al
	bf = am
	bg = an
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	bl = as
	bm = at
	goto p
a8:
	ia = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[19])))
	dC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dC {
		dD = cu
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dC + 1
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[19])))
	dD = ic
a9:
	bo = 0
	Y = bo
	b = v
	c = ct
	y = dD
	j = dy
	W = bo
	X = bo
	n = bo
	o = bo
F:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	dF = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	a1 = m.Env.PyObject_VectorcallMethod(m, ie, b+144, int32(-2147483645), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto ah
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if a1 != 0 {
		goto bb
	}
	dc = 78
	dd = y
	goto E
ai:
	dB = m.G1
	Fn2591(m, dB+51952, dz, dB+2886)
	a = m.M
	ck = 0
	cl = dA
	cm = v
	goto aa
G:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[20])))
	ct = m.Env.PyUnicode_Concat(m, h9, aP)
	a = m.M
	if ct != 0 {
		goto bc
	}
	aK = 0
	ac = aP
	aj = aK
	ak = v
	al = K
	am = aK
	an = 75
	ao = aK
	ap = aK
	aq = aK
	ar = aK
	as = aK
	at = aK
	goto c
bd:
	ds = m.Env.PyObject_Str(m, K)
	a = m.M
	if ds != 0 {
		aP = ds
		goto G
	}
	dz = 75
	dA = K
	goto ai
be:
	if aO == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
H:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		cs = cr
		goto bf
	}
	dp = cr + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	cs = dp
bf:
	h3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h4 = m.G33
	if h3 != h4 {
		goto bd
	}
	if 1073741823 < cs {
		aP = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
	aP = K
	goto G
Y:
	if l2 != 1 {
		goto a6
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < do {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = do + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = b2
	K = b2
	goto H
Z:
	cq = 0
	hY = m.G1
	hZ = Fn2694(m, l3, l1+l2<<2, v+144, cq, v+140, l2, co, hY+51966, cq)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if hZ < cq {
		goto be
	}
	if l2 != 0 {
		K = aO
		goto H
	}
	if aO != 0 {
		K = aO
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+120)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+112)) = b1 + 51966
	*(*int32)(unsafe.Add(a, uint32(v)+116)) = b1 + 3522
	*(*int32)(unsafe.Add(a, uint32(v)+124)) = b1 + 107542
	h0 = m.G16
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, b1+106922, v+112)
	a = m.M
	goto g
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dn + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = cp
	goto Z
bc:
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dy = m.Env.PyList_New(m, int32(0))
	a = m.M
	if dy != 0 {
		goto a8
	}
	dz = 76
	dA = ct
	goto ai
b:
	A = L
	B = N
	C = P
	J = Q
	D = R
	E = S
	F = T
	G = U
	H = O
	I = V
	goto a
h:
	gX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gX {
		goto al
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gY
	if gY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
al:
	if az == 0 {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gZ {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g0
	if g0 != 0 {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	L = aA
	N = aB
	O = aC
	P = aD
	Q = aE
	R = aF
	S = aG
	T = aH
	U = aI
	V = aJ
	goto b
bi:
	gV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gV {
		goto am
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gW
	if gW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
am:
	if db == 0 {
		A = c1
		B = c2
		C = c3
		J = c4
		D = c5
		E = c6
		F = c7
		G = c8
		H = c9
		I = da
		goto a
	}
	az = 0
	aA = c1
	aB = c2
	aC = c9
	aD = c3
	aE = c4
	aF = c5
	aG = c6
	aH = c7
	aI = c8
	aJ = da
	aM = db
	goto h
bb:
	dI = Fn2716(m, a1, y)
	a = m.M
	if !(0 <= dI) {
		bc = a1
		bd = b
		be = c
		bf = Y
		bg = 78
		bh = j
		bi = W
		bj = X
		bk = n
		bl = o
		bm = y
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if dI == 0 {
		goto bj
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ig = m.G27
	ih = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[22])))
	if dL != ig {
		goto bk
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cv&1 == 0 {
		goto bl
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dM {
		p = a2
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dM + 1
	p = a2
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	dW = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dX = m.Env.PyObject_VectorcallMethod(m, is, b+144, int32(-2147483645), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if dX != 0 {
		goto bn
	}
	dc = 80
	dd = p
	goto E
j:
	if a3 != 0 {
		p = a3
		goto ao
	}
	dc = 79
	dd = y
	goto E
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dN != 0 {
		goto bp
	}
	dS = dR
bq:
	iq = m.Env.PyLong_FromLong(m, dS+1)
	a = m.M
	a3 = iq
	goto j
bj:
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if dP <= 1073741823 {
		goto br
	}
	hp = j
	hq = Y
	hr = c
	hs = b
	ht = y
	hu = W
	hv = X
	hw = n
	hx = o
	goto ac
bk:
	in = m.G25
	if dL != in {
		goto bs
	}
	li = *(*float64)(unsafe.Add(a, uint32(y)+8))
	io = m.Env.PyFloat_FromDouble(m, base.F64_add(li, float64(1)))
	a = m.M
	a3 = io
	goto j
bl:
	dN = cv & 2
	dO = int32(uint32(cv) >> 3)
	if dO == 1 {
		goto bo
	}
	if dO != 2 {
		goto bt
	}
	lb = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	lc = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	hO = lb<<30 | lc
	if dN != 0 {
		goto bu
	}
	hP = hO
bv:
	ii = m.Env.PyLong_FromLongLong(m, hP+1)
	a = m.M
	a3 = ii
	goto j
bt:
	ij = m.G27
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+48))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.T0[il].(func(*base.Module, int32, int32) int32)(m, y, a2)
	a = m.M
	a3 = im
	goto j
bu:
	hP = 0 - hO
	goto bv
bs:
	ip = m.Env.PyNumber_InPlaceAdd(m, y, a2)
	a = m.M
	a3 = ip
	goto j
br:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	hf = j
	hg = Y
	df = dQ
	hh = b
	hi = c
	hj = y
	dg = j
	hk = W
	hl = X
	hm = n
	hn = o
	goto ad
bp:
	dS = 0 - dR
	goto bq
bn:
	if Y == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
bw:
	it = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[19])))
	d3 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d3 + 1
bx:
	if W == 0 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if X == 0 {
		goto ar
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		d8 = X
		goto as
	}
	d9 = 0
	ea = X
by:
	bp = p
	bq = b4
	br = d9
	bs = dX
	bt = ea
	bu = b4
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
at:
	switch cw {
	case 0:
		goto bz
	default:
	}
	iu = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[19])))
	iv = m.G5
	if ad == iv {
		goto au
	}
	if d == ad {
		aQ = ad
		aR = w
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iw = m.G25
	if eb != iw {
		goto bA
	}
	bn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 15 < uint32(cx) {
		goto bB
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if base.F64_gt(bn, base.F64_convert_i32_s(ix*(1-cx&3))) == 0 {
		av = w
		goto d
	}
q:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	eq = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	k = m.Env.PyObject_VectorcallMethod(m, iL, b+144, int32(-2147483644), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if k != 0 {
		goto bD
	}
	A = b
	B = c
	C = d
	J = 83
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
as:
	d9 = 1
	ea = d8
	goto by
ar:
	d8 = W
	goto as
ax:
	goto bi
f:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fM + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = q
	fN = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = g
	h = m.Env.PyObject_VectorcallMethod(m, kh, e+144, int32(-2147483644), int32(0))
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		goto ay
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fP
	if fP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	if h != 0 {
		goto bF
	}
	A = e
	B = g
	C = i
	J = 89
	D = l
	E = s
	F = t
	G = r
	H = aa
	I = q
	goto a
az:
	if fH != 0 {
		goto bG
	}
	e = aS
	g = aL
	i = aT
	l = aU
	s = aV
	t = aW
	r = aX
	aa = aY
	q = aZ
	goto f
r:
	fH = int32(uint32(cf) >> 31)
	aS = b
	aL = c
	aT = d
	aU = j
	aV = f
	aW = aR
	aX = n
	aY = o
	aZ = p
	goto az
K:
	if bN != 0 {
		goto bH
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
bI:
	bp = ce
	bq = x
	br = 0
	bs = f
	bt = f
	bu = x
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
	goto at
bJ:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bN = ke - kf
	goto K
L:
	bp = cN
	bq = cO
	br = 1
	bs = cP
	bt = cQ
	bu = cR
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
	goto at
bz:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	cN = f
	cO = b5
	cP = d
	cQ = b6
	cR = b5
	goto L
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aA
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		cN = ce
		cO = x
		cP = f
		cQ = f
		cR = x
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF == 0 {
		goto bI
	}
	cN = ce
	cO = x
	cP = f
	cQ = f
	cR = x
	goto L
bL:
	ac = c
	aj = f
	ak = b
	al = c
	am = d
	an = 86
	ao = j
	ap = f
	aq = x
	ar = n
	as = o
	at = p
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	fx = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ce = m.Env.PyObject_VectorcallMethod(m, kd, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto aB
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fz
	if fz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	fA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if ce != 0 {
		goto bK
	}
	bc = f
	bd = b
	be = c
	bf = d
	bg = 86
	bh = j
	bi = f
	bj = x
	bk = n
	bl = o
	bm = p
	goto p
k:
	if a6 == 0 {
		goto bL
	}
	a7 = a6
	goto M
bM:
	fv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fh != 0 {
		goto bN
	}
	fw = fv
bO:
	kb = m.Env.PyLong_FromLong(m, fw+1)
	a = m.M
	a6 = kb
	goto k
s:
	if 0 <= bD {
		fH = bD
		aS = bE
		aL = bF
		aT = bG
		aU = bH
		aV = bI
		aW = bJ
		aX = bK
		aY = bL
		aZ = bM
		goto az
	}
	A = bE
	B = bF
	C = bG
	J = 87
	D = bH
	E = bI
	F = bJ
	G = bK
	H = bL
	I = bM
	goto a
bP:
	j6 = m.G26
	if aw == j6 {
		goto aD
	}
	j7 = m.G14
	if aw == j7 {
		goto aD
	}
	j8 = m.G5
	if aw != j8 {
		goto bQ
	}
aD:
	j9 = m.G26
	cd = base.B2i32(aw == j9)
bR:
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		bD = cd
		bE = b
		bF = c
		bG = d
		bH = j
		bI = f
		bJ = bA
		bK = n
		bL = o
		bM = p
		goto s
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fu
	if fu != 0 {
		bD = cd
		bE = b
		bF = c
		bG = d
		bH = j
		bI = f
		bJ = bA
		bK = n
		bL = o
		bM = p
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bD = cd
	bE = b
	bF = c
	bG = d
	bH = j
	bI = f
	bJ = bA
	bK = n
	bL = o
	bM = p
	goto s
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if bB != cH {
		goto bT
	}
	bC = int32(uint32(bB) >> 3)
bU:
	if bC != 0 {
		goto bV
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
aE:
	aw = m.Env.PyObject_RichCompare(m, d, fk, int32(0))
	a = m.M
	if aw != 0 {
		goto bP
	}
	A = b
	B = c
	C = d
	J = 87
	D = j
	E = f
	F = bA
	G = n
	H = o
	I = p
	goto a
bW:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j1 = m.G25
	if fj != j1 {
		goto bX
	}
	j2 = Fn2719(m, d, aQ)
	a = m.M
	bD = j2
	bE = b
	bF = c
	bG = d
	bH = j
	bI = f
	bJ = aR
	bK = n
	bL = o
	bM = p
	goto s
bY:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fd + 1
bZ:
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fe + 1
b0:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jR = m.G27
	jS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[22])))
	if ff != jR {
		goto b1
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cG&1 == 0 {
		goto b2
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fg {
		a7 = a5
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fg + 1
	a7 = a5
	goto M
b3:
	bc = Z
	bd = b
	be = c
	bf = d
	bg = 84
	bh = j
	bi = f
	bj = x
	bk = n
	bl = o
	bm = p
	goto p
av:
	if d != aQ {
		goto bW
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
d:
	jQ = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[19])))
	fc = m.G5
	if fb == fc {
		fk = fc
		bA = av
		goto aE
	}
	aQ = fb
	aR = av
	goto av
aF:
	if eo == 0 {
		av = w
		goto d
	}
	goto q
t:
	eo = base.B2i32(0 < b8)
	goto aF
N:
	if by == 0 {
		av = w
		goto d
	}
	if bv&2 != 0 {
		goto b4
	}
	en = by
b5:
	b8 = en
	goto t
b6:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	by = iI - iJ
	goto N
u:
	if 0 <= bx {
		eo = bx
		goto aF
	}
	A = b
	B = c
	C = d
	J = 82
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
au:
	iG = m.Env.PyObject_RichCompare(m, d, ad, int32(4))
	a = m.M
	iH = Fn2717(m, iG)
	a = m.M
	bx = iH
	goto u
bA:
	iD = m.G27
	if eb != iD {
		goto au
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bv != cy {
		goto b7
	}
	bw = int32(uint32(bv) >> 3)
b8:
	if bw == 0 {
		av = w
		goto d
	}
	if bw == 1 {
		goto b6
	}
	ek = bw << 2
	el = 8
	cA = ad + ek + el
	cB = d + ek + el
	cC = bw
b9:
	iE = *(*int32)(unsafe.Add(a, uint32(cB)))
	iF = *(*int32)(unsafe.Add(a, uint32(cA)))
	cD = iE - iF
	if uint32(cC) < 2 {
		by = cD
		goto N
	}
	em = -4
	if cD == 0 {
		cA = cA + em
		cB = cB + em
		cC = cC + -1
		goto b9
	}
	by = cD
	goto N
bB:
	if uint64(base.I64_reinterpret_f64(bn)<<1) < 18437736874454810624 {
		goto ca
	}
	if base.F64_gt(bn, float64(0)) != 0 {
		goto q
	}
	av = w
	goto d
ca:
	ec = cx & 3
	if base.F64_ge(bn, float64(0)) == 0 {
		goto cb
	}
	if 1 < uint32(ec) {
		goto q
	}
	if base.F64_lt(bn, float64(1.073741824e+09)) != 0 {
		av = w
		goto d
	}
cc:
	au = m.Env.PyObject_RichCompare(m, d, ad, int32(4))
	a = m.M
	if au != 0 {
		goto cd
	}
	A = b
	B = c
	C = d
	J = 82
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
cb:
	if ec == 0 {
		av = w
		goto d
	}
	if base.F64_gt(bn, float64(-1.073741824e+09)) != 0 {
		goto q
	}
	goto cc
cd:
	iy = m.G26
	if au == iy {
		goto aG
	}
	iz = m.G14
	if au == iz {
		goto aG
	}
	iA = m.G5
	if au != iA {
		goto ce
	}
aG:
	iB = m.G26
	b7 = base.B2i32(au == iB)
cf:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		bx = b7
		goto u
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		bx = b7
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bx = b7
	goto u
ce:
	iC = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	b7 = iC
	goto cf
b7:
	ef = 3
	cz = bv & ef
	eg = cy & ef
	if !(uint32(cz) <= uint32(eg)) {
		b8 = -1
		goto t
	}
	if !(uint32(eg) <= uint32(cz)) {
		b8 = 1
		goto t
	}
	eh = 3
	ei = int32(uint32(bv) >> (uint(eh) % 32))
	ej = (ei - int32(uint32(cy)>>(uint(eh)%32))) * (1 - cz)
	if ej != 0 {
		b8 = ej
		goto t
	}
	bw = ei
	goto b8
b4:
	en = 0 - by
	goto b5
bD:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	eu = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	u = m.Env.PyObject_VectorcallMethod(m, iN, b+144, int32(-2147483644), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto aH
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	a4 = 83
	if u == 0 {
		ac = k
		aj = 0
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iO = m.G25
	if ex != iO {
		goto ch
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iP = m.G25
	if b9 != iP {
		goto ci
	}
	lj = *(*float64)(unsafe.Add(a, uint32(k)+8))
	lk = *(*float64)(unsafe.Add(a, uint32(u)+8))
	iQ = m.Env.PyFloat_FromDouble(m, base.F64_sub(lj, lk))
	a = m.M
	ae = iQ
e:
	if ae == 0 {
		ac = k
		aj = u
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = ae
	cF = jz
cj:
	if 1073741823 < cF {
		af = cb
		goto l
	}
	eV = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eV
	if eV != 0 {
		af = cb
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	af = cb
l:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto aI
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	x = Fn2718(m, w, af, 1)
	a = m.M
	if x != 0 {
		goto ck
	}
	cj = af
	c1 = b
	c2 = c
	c3 = d
	c4 = 83
	c5 = j
	c6 = f
	c7 = w
	c8 = n
	c9 = o
	da = p
	db = 0
	goto ax
cl:
	jy = m.Env.PyNumber_Subtract(m, k, u)
	a = m.M
	ae = jy
	goto e
O:
	eQ = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	if eQ == 0 {
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if eR == 0 {
		goto v
	}
	jm = m.G39
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if jm != eS {
		ae = eS
		goto e
	}
	jn = m.G39
	eT = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < eT {
		goto v
	}
	jo = m.G39
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = eU
	if eU != 0 {
		goto v
	}
	jp = m.G39
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	jq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	js = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	ju = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 144
	jv = m.G16
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+107322, b+64)
	a = m.M
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
cm:
	ji = m.G25
	if cE != ji {
		goto O
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(eP) {
		goto cn
	}
	jj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dl = base.F64_convert_i32_s(jj * (1 - eP&3))
aJ:
	lm = *(*float64)(unsafe.Add(a, uint32(u)+8))
	jl = m.Env.PyFloat_FromDouble(m, base.F64_sub(dl, lm))
	a = m.M
	ae = jl
	goto e
aK:
	jg = m.G27
	eN = *(*int32)(unsafe.Add(a, uint32(jg)+48))
	if eN == 0 {
		goto O
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if eO == 0 {
		goto O
	}
	jh = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	ae = jh
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	cb = k
	cF = ca
	goto cj
ch:
	ja = m.G27
	if ex != ja {
		goto cl
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jb = m.G27
	if cE != jb {
		goto cm
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(eI) {
		goto co
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(eJ) {
		goto aK
	}
	jc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = jc * (1 - eJ&3)
	if eK != 0 {
		goto cp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if eL <= 1073741823 {
		goto cq
	}
	af = k
	goto l
ci:
	iR = m.G27
	if b9 != iR {
		goto cr
	}
	ey = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(ey) {
		goto cs
	}
	iS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ez = iS * (1 - ey&3)
	if ez != 0 {
		goto ct
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if eA <= 1073741823 {
		goto cu
	}
	af = k
	goto l
cr:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if iV&1 == 0 {
		goto Q
	}
	iW = m.G25
	eB = *(*int32)(unsafe.Add(a, uint32(iW)+48))
	if eB == 0 {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto Q
	}
	iX = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	ae = iX
	goto e
R:
	ll = *(*float64)(unsafe.Add(a, uint32(k)+8))
	iU = m.Env.PyFloat_FromDouble(m, base.F64_sub(ll, dk))
	a = m.M
	ae = iU
	goto e
ct:
	dk = base.F64_convert_i32_s(ez)
	goto R
cs:
	hU = m.Env.PyLong_AsDouble(m, u)
	a = m.M
	if base.F64_ne(hU, float64(-1)) != 0 {
		dk = hU
		goto R
	}
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		dk = float64(-1)
		goto R
	}
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
cu:
	ca = eA + 1
	goto P
Q:
	eD = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	if eD == 0 {
		goto w
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto w
	}
	iY = m.G39
	eF = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if iY != eF {
		ae = eF
		goto e
	}
	iZ = m.G39
	eG = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < eG {
		goto w
	}
	i0 = m.G39
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = eH
	if eH != 0 {
		goto w
	}
	i1 = m.G39
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	i2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i3
	i6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, i6+107322, b+48)
	a = m.M
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
co:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if jf&1 == 0 {
		goto aK
	}
	eM = *(*int32)(unsafe.Add(a, uint32(k)))
	if eM <= 1073741823 {
		goto cv
	}
	af = k
	goto l
cp:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	je = m.Env.PyLong_FromSsize_t(m, jd*(1-eI&3)-eK)
	a = m.M
	ae = je
	goto e
cq:
	ca = eL + 1
	goto P
cv:
	ca = eM + 1
	goto P
cn:
	hV = m.Env.PyLong_AsDouble(m, k)
	a = m.M
	if base.F64_ne(hV, float64(-1)) != 0 {
		dl = hV
		goto aJ
	}
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk != 0 {
		ac = k
		aj = u
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	dl = float64(-1)
	goto aJ
ck:
	eY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	e0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e0 {
		goto aM
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e1
	if e1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	jA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jB = m.G27
	jC = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[27])))
	if jA != jB {
		goto cw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if e3&1 == 0 {
		goto cx
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		Z = x
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e4 + 1
	Z = x
aN:
	jL = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[19])))
	if Z != e6 {
		goto cy
	}
	cc = 1
S:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e9 {
		goto aO
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa
	if fa != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	if cc == 0 {
		goto bY
	}
	av = x
	goto d
cy:
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jM = m.G27
	if e7 != jM {
		goto cz
	}
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cc = jN & 1
	goto S
cA:
	A = b
	B = c
	C = d
	J = 84
	D = j
	E = f
	F = x
	G = n
	H = o
	I = p
	goto a
x:
	if bz == 0 {
		goto cA
	}
	Z = bz
	goto aN
cB:
	jJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jK = m.Env.PyLong_FromLong(m, jJ&1)
	a = m.M
	bz = jK
	goto x
cw:
	jI = m.Env.PyNumber_Remainder(m, x, e2)
	a = m.M
	bz = jI
	goto x
cx:
	e5 = int32(uint32(e3) >> 3)
	if e5 == 1 {
		goto cB
	}
	if e5 == 2 {
		ld = int64(*(*uint32)(unsafe.Add(a, uint32(x)+12)))
		jD = m.Env.PyLong_FromLongLong(m, ld&1)
		a = m.M
		bz = jD
		goto x
	}
	jE = m.G27
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+48))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	jH = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, x, e2)
	a = m.M
	bz = jH
	goto x
cz:
	jO = m.G25
	if e7 == jO {
		ln = *(*float64)(unsafe.Add(a, uint32(Z)+8))
		cc = base.F64_eq(ln, float64(0))
		goto S
	}
	jP = m.Env.PyObject_RichCompare(m, Z, e6, int32(2))
	a = m.M
	e8 = Fn2717(m, jP)
	a = m.M
	if e8 < 0 {
		goto b3
	}
	cc = e8
	goto S
b1:
	jY = m.G25
	if ff != jY {
		goto cC
	}
	lo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jZ = m.Env.PyFloat_FromDouble(m, base.F64_add(lo, float64(1)))
	a = m.M
	a6 = jZ
	goto k
b2:
	fh = cG & 2
	fi = int32(uint32(cG) >> 3)
	if fi == 1 {
		goto bM
	}
	if fi != 2 {
		goto cD
	}
	le = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	lf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hQ = le<<30 | lf
	if fh != 0 {
		goto cE
	}
	hR = hQ
cF:
	jT = m.Env.PyLong_FromLongLong(m, hR+1)
	a = m.M
	a6 = jT
	goto k
cD:
	jU = m.G27
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+48))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.T0[jW].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	a6 = jX
	goto k
cE:
	hR = 0 - hQ
	goto cF
cC:
	j0 = m.Env.PyNumber_Add(m, d, a5)
	a = m.M
	a6 = j0
	goto k
bX:
	j3 = m.G27
	if fj == j3 {
		goto bS
	}
	fk = aQ
	bA = aR
	goto aE
bT:
	fl = 3
	cI = bB & fl
	fm = cH & fl
	if !(uint32(cI) <= uint32(fm)) {
		cf = -1
		goto r
	}
	if !(uint32(fm) <= uint32(cI)) {
		cf = 1
		goto r
	}
	fn = 3
	fo = int32(uint32(bB) >> (uint(fn) % 32))
	fp = (fo - int32(uint32(cH)>>(uint(fn)%32))) * (1 - cI)
	if fp != 0 {
		cf = fp
		goto r
	}
	bC = fo
	goto bU
bV:
	if bC == 1 {
		goto bJ
	}
	fq = bC << 2
	fr = 8
	cJ = aQ + fq + fr
	cK = d + fq + fr
	cL = bC
cG:
	j4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cM = j4 - j5
	if uint32(cL) < 2 {
		bN = cM
		goto K
	}
	fs = -4
	if cM == 0 {
		cJ = cJ + fs
		cK = cK + fs
		cL = cL + -1
		goto cG
	}
	bN = cM
	goto K
bQ:
	ka = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	cd = ka
	goto bR
bN:
	fw = 0 - fv
	goto bO
bH:
	if bB&2 != 0 {
		goto cH
	}
	fG = bN
cI:
	cf = fG
	goto r
cH:
	fG = 0 - bN
	goto cI
bG:
	fI = 88
	fJ = m.Env.PyObject_Size(m, aL)
	a = m.M
	if fJ == -1 {
		A = aS
		B = aL
		C = aT
		J = fI
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		goto a
	}
	cg = m.Env.PyLong_FromSsize_t(m, fJ)
	a = m.M
	if cg == 0 {
		A = aS
		B = aL
		C = aT
		J = fI
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fK {
		e = aS
		g = aL
		i = cg
		l = aU
		s = aV
		t = aW
		r = aX
		aa = aY
		q = aZ
		goto f
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fL
	if fL != 0 {
		e = aS
		g = aL
		i = cg
		l = aU
		s = aV
		t = aW
		r = aX
		aa = aY
		q = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	e = aS
	g = aL
	i = cg
	l = aU
	s = aV
	t = aW
	r = aX
	aa = aY
	q = aZ
	goto f
bF:
	if aa == 0 {
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fQ {
		goto T
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fR
	if fR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	ki = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[28])))
	if h == fS {
		goto cJ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kj = m.G27
	if fT != kj {
		goto cK
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if kk&-6 != 10 {
		goto aP
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = base.B2i32(kl == 1)
aQ:
	if cS == 0 {
		goto aP
	}
cJ:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fV)+56))
	if cT == 0 {
		goto aR
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if ko == 0 {
		goto aR
	}
	fW = 91
	kp = m.G5
	bO = m.Env.PySlice_New(m, q, i, kp)
	a = m.M
	if bO == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = fW
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bP = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, g, bO)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fX {
		goto aS
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fY
	if fY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aS:
	if bP == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = fW
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	if r == 0 {
		z = bP
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		z = bP
		goto i
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 == 0 {
		gJ = bP
		goto aT
	}
	z = bP
i:
	gK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gK {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gK + 1
cL:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gL
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = z
	ay = m.Env.PyObject_VectorcallMethod(m, k6, e+144, int32(-2147483647), gL)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	if ay != 0 {
		goto cM
	}
	L = e
	N = g
	O = h
	P = i
	Q = 94
	R = l
	S = s
	T = t
	U = z
	V = q
	goto b
aT:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	z = gJ
	goto i
aP:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f1)+56))
	if cU == 0 {
		goto aV
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if kw == 0 {
		goto aV
	}
	ch = 93
	kx = m.G5
	bQ = m.Env.PySlice_New(m, q, h, kx)
	a = m.M
	if bQ == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ag = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, g, bQ)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f2 {
		goto aW
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f3
	if f3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aW:
	if ag == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4 + 1
cN:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = f5
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ag
	ah = m.Env.PyObject_VectorcallMethod(m, kA, e+144, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f6 {
		goto U
	}
	cV = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV
	if cV != 0 {
		f8 = cV
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7
cO:
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
U:
	if ah == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ga {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ga + 1
cP:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gb
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ah
	a8 = m.Env.PyObject_VectorcallMethod(m, kC, e+144, int32(-2147483647), gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto V
	}
	cW = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		ge = cW
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd
cQ:
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gf
	if gf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	if a8 == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[25])))
	ab = m.Env.PyNumber_Add(m, a8, kE)
	a = m.M
	if ab != 0 {
		goto cR
	}
	gA = a8
	gB = 93
	gC = 0
cS:
	cj = gA
	c1 = e
	c2 = g
	c3 = i
	c4 = gB
	c5 = l
	c6 = s
	c7 = t
	c8 = r
	c9 = h
	da = q
	db = gC
	goto ax
cK:
	km = m.G25
	if fT == km {
		lp = *(*float64)(unsafe.Add(a, uint32(h)+8))
		cS = base.F64_eq(lp, float64(-1))
		goto aQ
	}
	kn = m.Env.PyObject_RichCompare(m, h, fS, int32(2))
	a = m.M
	fU = Fn2717(m, kn)
	a = m.M
	if 0 <= fU {
		cS = fU
		goto aQ
	}
	L = e
	N = g
	O = h
	P = i
	Q = 90
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
aR:
	kr = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = kr
	ks = m.G1
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, ks+71878, e)
	a = m.M
	L = e
	N = g
	O = h
	P = i
	Q = 91
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gD {
		goto aX
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gE
	if gE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	gF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gF {
		goto aY
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gG
	if gG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aY:
	if r == 0 {
		z = bS
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gH {
		z = bS
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gI
	if gI != 0 {
		z = bS
		goto i
	}
	gJ = bS
	goto aT
W:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gp)+56))
	if cY == 0 {
		goto aZ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if kV == 0 {
		goto aZ
	}
	cZ = 93
	kW = m.G5
	bR = m.Env.PySlice_New(m, ax, i, kW)
	a = m.M
	if bR == 0 {
		az = ax
		aA = e
		aB = g
		aC = h
		aD = i
		aE = cZ
		aF = l
		aG = s
		aH = t
		aI = r
		aJ = q
		aM = ab
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	ai = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, g, bR)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a0:
	if ai == 0 {
		az = ax
		aA = e
		aB = g
		aC = h
		aD = i
		aE = cZ
		aF = l
		aG = s
		aH = t
		aI = r
		aJ = q
		aM = ab
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gs {
		goto a1
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	gu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gu {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gu + 1
cU:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gv
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ai
	bb = m.Env.PyObject_VectorcallMethod(m, kZ, e+144, int32(-2147483647), gv)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gw {
		goto X
	}
	c0 = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		gy = c0
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gx {
		goto X
	}
	gy = gx
cV:
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	if bb != 0 {
		goto cW
	}
	az = 0
	aA = e
	aB = g
	aC = h
	aD = i
	aE = cZ
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
m:
	if ba != 0 {
		ax = ba
		goto W
	}
	az = 0
	aA = e
	aB = g
	aC = h
	aD = i
	aE = 93
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gk != 0 {
		goto cY
	}
	gn = gm
cZ:
	kU = m.Env.PyLong_FromLong(m, gn+1)
	a = m.M
	ba = kU
	goto m
aV:
	kP = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = kP
	kQ = m.G1
	kR = m.G16
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+71878, e+16)
	a = m.M
	L = e
	N = g
	O = h
	P = i
	Q = 93
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
cR:
	gg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a2:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kF = m.G27
	kG = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[22])))
	if gi != kF {
		goto c0
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cX&1 == 0 {
		goto c1
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gj {
		ax = a9
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gj + 1
	ax = a9
	goto W
c0:
	kM = m.G25
	if gi != kM {
		goto c2
	}
	lq = *(*float64)(unsafe.Add(a, uint32(h)+8))
	kN = m.Env.PyFloat_FromDouble(m, base.F64_add(lq, float64(1)))
	a = m.M
	ba = kN
	goto m
c1:
	gk = cX & 2
	gl = int32(uint32(cX) >> 3)
	if gl == 1 {
		goto cX
	}
	if gl != 2 {
		goto c3
	}
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	lh = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	hS = lg<<30 | lh
	if gk != 0 {
		goto c4
	}
	hT = hS
c5:
	kH = m.Env.PyLong_FromLongLong(m, hT+1)
	a = m.M
	ba = kH
	goto m
c3:
	kI = m.G27
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+48))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, h, a9)
	a = m.M
	ba = kL
	goto m
c4:
	hT = 0 - hS
	goto c5
c2:
	kO = m.Env.PyNumber_Add(m, h, a9)
	a = m.M
	ba = kO
	goto m
cY:
	gn = 0 - gm
	goto cZ
cW:
	bS = Fn2718(m, ab, bb, 0)
	a = m.M
	if bS != 0 {
		goto cT
	}
	gA = bb
	gB = 93
	gC = ab
	goto cS
aZ:
	k0 = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k0
	k1 = m.G1
	k2 = m.G16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+71878, e+32)
	a = m.M
	az = ax
	aA = e
	aB = g
	aC = h
	aD = i
	aE = 93
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
cM:
	gO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gO <= ci {
		goto a3
	}
	if ci <= gO>>1 {
		goto a3
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gP {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ci + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(k7+ci<<2))) = ay
c7:
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		goto a4
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gR
	if gR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gS + 1
c8:
	gT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gT {
		Y = i
		b = e
		c = g
		y = i
		j = l
		W = s
		X = t
		n = z
		o = h
		goto F
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gU
	if gU != 0 {
		Y = i
		b = e
		c = g
		y = i
		j = l
		W = s
		X = t
		n = z
		o = h
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = i
	b = e
	c = g
	y = i
	j = l
	W = s
	X = t
	n = z
	o = h
	goto F
a3:
	k8 = m.Env.PyList_Append(m, l, ay)
	a = m.M
	if k8 != -1 {
		goto c7
	}
	ac = ay
	aj = 0
	ak = e
	al = g
	am = i
	an = 94
	ao = l
	ap = s
	aq = t
	ar = z
	as = h
	at = q
	goto c
a7:
	dh = 0
	di = B
	dj = A
	bT = C
	bU = E
	bV = F
	bW = G
	bX = H
	bY = I
	goto ab
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79323)
	a = m.M
	return 0
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j0, b, dq, j1, bT, dr, cu, ds, cv, dt, j2, j3, cw, du, cx, dv int32
	var bU, j4, j5, j6, j7, j8, dw, cy, cz, dx, j9, dy, dz, cA, a8, a9 int32
	var ka, kb, kc, kd, dA, dB, bV, cB, at, dC, ke, dD, dE, bg, kf, kg int32
	var dF, dG, dH, dI, dJ, D, dK, E, cC, cD, dL, dM, F, kh, ki, kj int32
	var kk, dN, dO, bW, dP, dQ, au, dR, kl, km, dS, dT, bX, kn, dU, R int32
	var g, cE, dV, dW, cF, av, A, S, d, e, n, j, k, i, h, f int32
	var aw, ko, kp, dX, kq, cG, dY, cH, dZ, cI, d0, cJ, d1, d2, kr, ks int32
	var kt, d3, d4, bY, d5, d6, c, bh, d7, d8, d9, ku, cK, kv, bi, ea int32
	var eb, kw, kx, ky, ec, ay, kz, kA, cL, cM, ed, ee, ef, eg, ba, bj int32
	var eh, ei, ej, p, ek, el, em, en, cN, eo, ep, eq, er, es, kB, kC int32
	var et, kD, cO, kE, bk, eu, ev, kF, kG, kH, ew, az, kI, kJ, cP, cQ int32
	var ex, ey, ez, eA, bb, bl, eB, eC, kK, eD, s, eE, eF, eG, eH, bZ int32
	var b0, eI, kL, kM, eJ, eK, b1, eL, kN, eM, cR, eN, eO, bm, kO, kP int32
	var kQ, kR, cS, eP, eQ, kS, kT, kU, b2, eR, cT, eS, cU, eT, eU, bn int32
	var bo, eV, eW, G, b3, eX, eY, kV, cV, aL, bp, kW, kX, eZ, e0, e1 int32
	var e2, e3, aE, aF, e4, e5, e6, e7, kY, cW, kZ, bq, e8, e9, k0, k1 int32
	var k2, k3, k4, fa, aA, k5, k6, cX, cY, fb, fc, fd, fe, bc, br, ff int32
	var fg, fh, l, fi, fj, fk, fl, cZ, k7, fm, fn, fo, b4, fp, k8, fq int32
	var fr, aM, k9, la, fs, ft, fu, fv, aG, fw, fx, lb, bs, lc, ld, le int32
	var lf, lg, aH, fy, fz, b5, lh, bd, fA, bt, c0, fB, fC, li, fD, lj int32
	var lk, fE, fF, fG, ll, fH, t, fI, fJ, fK, fL, fM, lm, ln, fN, fO int32
	var b6, fP, lo, fQ, c1, fR, fS, bu, lp, lq, lr, ls, lt, c2, fT, lu int32
	var fU, fV, lv, lw, lx, ly, b7, fW, c3, fX, fY, c4, fZ, bv, bw, f0 int32
	var f1, b8, lz, H, f2, f3, lA, c5, aI, bx, f4, lB, lC, lD, f5, f6 int32
	var f7, f8, f9, o, v, ga, gb, gc, gd, ge, lE, c6, lF, by, gf, gg int32
	var lG, lH, lI, lJ, lK, gh, aB, lL, lM, c7, c8, gi, gj, gk, gl, be int32
	var aN, gm, gn, lN, lO, aO, gp, T, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, lP, gA, gB, lQ, gC, lR, gD, lS, lT, r, c9, lU, gE, gF int32
	var lV, lW, lX, lY, b9, lZ, aJ, l4, gG, l5, gH, l6, l7, aP, l8, gI int32
	var gJ, gK, l9, gL, gM, ma, mb, da, mc, md, me, mf, gN, mg, gO, mh int32
	var mi, aC, db, mj, mk, gP, ml, gQ, mm, mn, ca, mo, gR, gS, mp, I int32
	var gT, gU, gV, gW, mq, dc, mr, bz, gX, gY, ms, mt, mu, mv, mw, gZ int32
	var aD, mx, my, dd, de, g0, g1, g2, g3, aQ, g4, bf, g5, mz, aR, g6 int32
	var u, g7, g8, g9, ha, hb, hc, hd, he, hf, mA, hg, mB, mC, hh, hi int32
	var cb, hj, mD, hk, df, hl, hm, bA, mE, mF, mG, mH, mI, dg, hn, mJ int32
	var ho, hp, mK, mL, mM, mN, cc, hq, dh, hr, di, hs, ht, bB, bC, hu int32
	var hv, dj, mO, J, hw, hx, mP, dk, aS, bD, hy, mQ, mR, mS, hz, hA int32
	var hB, hC, hD, aT, aU, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, mT, mU, mV, mW, mX, mY, q, K, L, N, O, P, Q, B, mZ int32
	var m0, m1, m2, hQ, hR, hS, m3, m4, hT, m5, hU, m6, m7, aV, hV, hW int32
	var hX, m8, hY, hZ, h0, h1, h2, m9, na, h3, h4, nb, nc, nd, ne, h5 int32
	var cd, ce, cf, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, im, dl, dm, dn, do, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, dp, nf, ng, iy, iz, nh, ni, nj, nk, cg, ch, ci, iA, iB int32
	var iC, iD, iE, iF, iG, iH, nl, iI, iJ, nm, nn, no, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cj int32
	var ck, cl, cm, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, i3, w int32
	var ai, x, aj, C, ak, al, am, an, ao, ap, aq, ar, as, y, z, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, cn, jq, ax, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, aK, a7, jP, jQ, co int32
	var jR, jS, cp, jT, jU, bR, cq, np, nq, nr, cr, jV, jW, cs, jX, jY int32
	var jZ, bS int32
	var ns, ct int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = j6, kf, kR, kU, k9, ls, lx, mH, mM, mX, nd, nj, no, nr
	j0 = m.G0
	b = j0 - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 0
	dq = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j1
	ns = *(*int64)(unsafe.Add(a, uint32(dq)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ns
	if l3 == 0 {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto e
	}
	if bT == 0 {
		goto ac
	}
	dr = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ad
	case 2:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU + 23288
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU + 29282
	j4 = m.G16
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, bU+106922, b+160)
	a = m.M
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cs == 0 {
		goto s
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jX {
		goto s
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jY
	if jY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	jZ = m.G1
	Fn4659(m, jZ+23261, 1075, jZ+1823)
	a = m.M
	bS = 0
g:
	m.G0 = b + 256
	return bS
e:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cr == 0 {
		goto f
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jV {
		goto f
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jW
	if jW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+208))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 2
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq + 23288
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cq + 29282
	np = m.G16
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, cq+106922, b+192)
	a = m.M
	goto e
bt:
	bR = a8 + 2
	goto c
bu:
	bR = a8 + 3
	goto c
h:
	dB = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[35])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	at = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[36])))
	if dC < 1 {
		goto ae
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if ke != 12 {
		goto ae
	}
	dD = m.G1
	dE = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[36]))) = dE
	bg = *(*int32)(unsafe.Add(a, uint32(dD+946612+dE<<2)+3860))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = 0
	kf = m.Env.PyObject_Init(m, bg, bV)
	a = m.M
	m.Env.PyObject_GC_Track(m, bg)
	a = m.M
	D = bg
bv:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cB
	dK = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dK + 1
bw:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bx
	}
	cC = 1079
	cD = D
af:
	dL = m.G1
	Fn4659(m, dL+23261, cC, dL+1823)
	a = m.M
	aK = 0
	a7 = cD
i:
	jP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jP {
		goto ag
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jQ
	if jQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if co == 0 {
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jR {
		goto t
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jS
	if jS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cp == 0 {
		bS = aK
		goto g
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jT {
		bS = aK
		goto g
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jU
	if jU != 0 {
		bS = aK
		goto g
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bS = aK
	goto g
ah:
	dw = (2 - l2) & 3
	if dw == 0 {
		cA = l2
		goto by
	}
	cy = l2
	cz = b + 216 + l2<<2
	dx = dw
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if j9 == 0 {
		bR = cy
		goto c
	}
	dy = cy + 1
	dz = dx + -1
	if dz != 0 {
		cy = dy
		cz = cz + 4
		dx = dz
		goto bz
	}
	cA = dy
by:
	if uint32(l2+1) < 3 {
		goto h
	}
	a8 = cA
	a9 = b + 216 + cA<<2
bA:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ka == 0 {
		bR = a8
		goto c
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if kb != 0 {
		goto bB
	}
	bR = a8 + 1
	goto c
bq:
	j7 = m.G1
	j8 = Fn4926(m, l3, dr, b+224, b+216, l2, bT, j7+23288)
	a = m.M
	if j8 < 0 {
		goto e
	}
	goto ah
ac:
	if l2 != 2 {
		goto bs
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < du {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = du + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dv + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	goto h
ad:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dt {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dt + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cv
	j2 = m.G1
	j3 = Fn4926(m, l3, dr, b+224, b+216, l2, bT, j2+23288)
	a = m.M
	if j3 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto ah
br:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ds + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cu
	goto ad
bB:
	kc = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if kc == 0 {
		goto bt
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if kd == 0 {
		goto bu
	}
	dA = a8 + 4
	if dA != 2 {
		a8 = dA
		a9 = a9 + 16
		goto bA
	}
	goto h
bx:
	dM = 0
	F = m.Env.PyList_New(m, dM)
	a = m.M
	if F != 0 {
		goto bG
	}
	cn = 1080
u:
	jq = m.G1
	Fn4659(m, jq+23261, cn, jq+1823)
	a = m.M
	ax = 0
	aW = ax
	aX = ax
	aY = dM
	aZ = ax
	a0 = ax
	a1 = ax
	a2 = ax
	a3 = ax
	a4 = ax
	a5 = ax
	a6 = ax
v:
	jr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jr {
		goto ai
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = js
	if js != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	if F == 0 {
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if aY == 0 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if aZ == 0 {
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jx {
		goto y
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jy
	if jy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jz {
		goto z
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jA
	if jA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if a1 == 0 {
		goto A
	}
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jB {
		goto A
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jC
	if jC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jD {
		goto B
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jE
	if jE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	jF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jF {
		goto C
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jG
	if jG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a4 == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a5 == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if aX == 0 {
		aK = aW
		a7 = D
		goto i
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jN {
		aK = aW
		a7 = D
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jO
	if jO != 0 {
		aK = aW
		a7 = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aK = aW
	a7 = D
	goto i
ae:
	kg = *(*int32)(unsafe.Add(a, uint32(bV)+152))
	dF = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, bV, 0)
	a = m.M
	if dF != 0 {
		D = dF
		goto bv
	}
	dG = 1075
	dH = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		cC = dG
		cD = dH
		goto af
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI + 1
	cC = dG
	cD = dJ
	goto af
bG:
	kh = m.G26
	if at == kh {
		goto aj
	}
	ki = m.G14
	if at == ki {
		goto aj
	}
	kj = m.G5
	if at != kj {
		goto bH
	}
aj:
	kk = m.G26
	dO = base.B2i32(at == kk)
bI:
	if dO != 0 {
		goto bJ
	}
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bW != 0 {
		goto bK
	}
	cn = 1082
	goto u
bH:
	dN = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if 0 <= dN {
		dO = dN
		goto bI
	}
	cn = 1081
	goto u
bJ:
	dR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kl = m.G11
	if dR == kl {
		goto bL
	}
	km = m.G13
	if dR != km {
		goto bM
	}
bL:
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		dT = 0
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dS + 1
	dT = 0
bN:
	g = at
	cE = dT
	dV = 0
bO:
	dW = b + 228
	cF = b + 224 | 4
	av = 0
	A = av
	S = av
	d = av
	e = av
	n = av
	j = av
	k = av
	i = av
	h = av
	f = av
	aw = dV
j:
	if cE != 0 {
		goto bP
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kp = m.G11
	dX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ko != kp {
		goto bQ
	}
	if dX <= aw {
		goto k
	}
	kq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(kq+aw<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if dY < 1073741824 {
		cI = cG
		d0 = dY
		goto ak
	}
	cJ = cG
al:
	c = cJ
	bh = aw + 1
bR:
	if S == 0 {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	if d8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	d9 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[37])))
	cK = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[38])))
	kv = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cK, kv)
	a = m.M
	if bi == 0 {
		goto bS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ea {
		ay = bi
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ea + 1
	ay = bi
am:
	kz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kA = m.G32
	if kz == kA {
		goto bT
	}
	ba = 0
	bj = ay
	eh = -2147483647
	ei = dW
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ba
	ej = 0
	p = Fn4655(m, bj, ei, eh, ej)
	a = m.M
	if ba == ej {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
H:
	em = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
an:
	cN = 0
	if p != 0 {
		goto bV
	}
	cj = c
	ck = A
	cl = 1084
	cm = cN
I:
	bE = cj
	bF = ck
	bG = g
	bH = d
	bI = e
	bJ = j
	bK = k
	bL = i
	bM = h
	bN = f
	bO = cl
	bP = n
	bQ = cm
l:
	U = bE
	V = 0
	W = bF
	X = bG
	Y = bH
	Z = bI
	aa = bJ
	ab = bK
	ac = bL
	ad = bM
	ae = bN
	af = bO
	ag = bP
	ah = bQ
a:
	i3 = 0
	w = i3
	ai = U
	x = V
	aj = W
	C = X
	ak = Y
	al = Z
	am = aa
	an = ab
	ao = ac
	ap = ad
	aq = ae
	ar = af
	as = ag
	y = ah
	z = i3
b:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto ao
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if y == 0 {
		goto J
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i6 {
		goto J
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i7
	if i7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if x == 0 {
		goto K
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i8 {
		goto K
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i9
	if i9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if w == 0 {
		goto L
	}
	ja = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ja {
		goto L
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jb
	if jb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if z == 0 {
		goto M
	}
	jc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jc {
		goto M
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jd
	if jd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	je = aj
	jf = ai
	jg = ak
	jh = al
	ji = as
	jj = am
	jk = an
	jl = ao
	jm = ap
	jn = aq
	jo = ar
bW:
	jp = m.G1
	Fn4659(m, jp+23261, jo, jp+1823)
	a = m.M
	aW = 0
	aX = je
	aY = jf
	aZ = jg
	a0 = jh
	a1 = ji
	a2 = jj
	a3 = jk
	a4 = jl
	a5 = jm
	a6 = jn
	goto v
bK:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dP + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = E
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = F
	au = 0
	aW = bW
	aX = au
	aY = au
	aZ = au
	a0 = au
	a1 = au
	a2 = au
	a3 = au
	a4 = au
	a5 = au
	a6 = au
	goto v
bM:
	bX = m.Env.PyObject_GetIter(m, at)
	a = m.M
	if bX == 0 {
		cn = 1083
		goto u
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	if dU != 0 {
		g = bX
		cE = dU
		dV = -1
		goto bO
	}
	R = 0
	bE = R
	bF = R
	bG = bX
	bH = R
	bI = R
	bJ = R
	bK = R
	bL = R
	bM = R
	bN = R
	bO = 1083
	bP = R
	bQ = R
	goto l
ap:
	cj = c
	ck = A
	cl = 1084
	cm = 0
	goto I
aq:
	bE = c
	bF = p
	bG = g
	bH = iU
	bI = iV
	bJ = iX
	bK = iY
	bL = iZ
	bM = i0
	bN = i1
	bO = i2
	bP = iW
	bQ = cN
	goto l
ar:
	iU = d
	iV = e
	iW = n
	iX = j
	iY = k
	iZ = i
	i0 = h
	i1 = f
	i2 = 1085
	goto aq
as:
	U = c
	V = iK
	W = p
	X = g
	Y = iL
	Z = iM
	aa = iO
	ab = iP
	ac = iQ
	ad = iR
	ae = iS
	af = iT
	ag = iN
	ah = 0
	goto a
at:
	iG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iG {
		goto au
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iH
	if iH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
au:
	nl = Fn4931(m)
	a = m.M
	if nl != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iF
	iI = m.G1
	if aL != 0 {
		goto b0
	}
	iJ = 29282
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iI + iJ
	nm = m.G34
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, iI+55781, b+144)
	a = m.M
bZ:
	U = c
	V = aL
	W = p
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = bZ
	ag = n
	ah = 0
	goto a
av:
	cj = c
	ck = iE
	cl = 1087
	cm = cN
	goto I
aw:
	U = c
	V = cZ
	W = iD
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = c0
	ag = l
	ah = 0
	goto a
ax:
	w = b5
	ai = c
	x = bd
	aj = iB
	C = g
	ak = d
	al = e
	am = j
	an = k
	ao = i
	ap = h
	aq = f
	ar = iC
	as = l
	y = aH
	z = 0
	goto b
m:
	iA = 0
	w = t
	ai = c
	x = iA
	aj = cg
	C = g
	ak = d
	al = e
	am = j
	an = k
	ao = i
	ap = h
	aq = f
	ar = ch
	as = l
	y = ci
	z = iA
	goto b
ay:
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iw {
		goto az
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ix
	if ix != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	dp = 0
	nf = m.G5
	ng = Fn4931(m)
	a = m.M
	if ng == dp {
		goto b2
	}
	U = c
	V = aI
	W = nf
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = b8
	ag = l
	ah = dp
	goto a
aA:
	bE = c
	bF = iu
	bG = g
	bH = d
	bI = e
	bJ = v
	bK = o
	bL = i
	bM = h
	bN = f
	bO = 1091
	bP = l
	bQ = 0
	goto l
aB:
	it = 0
	w = it
	ai = c
	x = it
	aj = in
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = io
	aq = ip
	ar = iq
	as = l
	y = ir
	z = is
	goto b
N:
	in = dl
	io = dm
	ip = dn
	iq = do
	ir = 0
	is = c9
	goto aB
aC:
	dl = il
	dm = r
	dn = f
	do = im
	goto N
aD:
	w = ie
	ai = c
	x = 0
	aj = ig
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = r
	aq = ih
	ar = ii
	as = l
	y = ij
	z = ik
	goto b
aE:
	ie = ib
	ig = ic
	ih = f
	ii = id
	ij = 0
	ik = c9
	goto aD
aF:
	ia = 0
	w = ia
	ai = c
	x = h7
	aj = h8
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = r
	aq = f
	ar = h9
	as = l
	y = ia
	z = c9
	goto b
aG:
	dl = h6
	dm = r
	dn = I
	do = 1097
	goto N
n:
	U = c
	V = u
	W = cd
	X = g
	Y = d
	Z = e
	aa = v
	ab = o
	ac = T
	ad = r
	ae = I
	af = ce
	ag = l
	ah = cf
	goto a
b3:
	h1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h1 {
		goto aH
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h2
	if h2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	m9 = m.G5
	na = Fn4931(m)
	a = m.M
	if na != 0 {
		h5 = m9
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h0
	h3 = m.G1
	if aS != 0 {
		goto b5
	}
	h4 = 29282
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3 + h4
	nb = m.G34
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, h3+55781, b+48)
	a = m.M
	ne = m.G5
	h5 = ne
b4:
	in = h5
	io = r
	ip = I
	iq = dj
	ir = 0
	is = aS
	goto aB
k:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aI
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	bY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bY != 0 {
		goto b7
	}
	je = A
	jf = S
	jg = d
	jh = e
	ji = n
	jj = j
	jk = k
	jl = i
	jm = h
	jn = f
	jo = 1104
	goto bW
bP:
	d1 = m.T0[cE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if d1 != 0 {
		c = d1
		bh = aw
		goto bR
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto k
	}
	kr = m.G15
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = Fn4694(m, d2, ks)
	a = m.M
	if kt != 0 {
		goto b8
	}
	cj = S
	ck = A
	cl = 1083
	cm = 0
	goto I
ak:
	*(*int32)(unsafe.Add(a, uint32(cI))) = d0 + 1
	cJ = cI
	goto al
bQ:
	if dX <= aw {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g+16+aw<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dZ {
		cJ = cH
		goto al
	}
	cI = cH
	d0 = dZ
	goto ak
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
b7:
	d5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d5 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d5 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = E
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d6 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = F
	aW = bY
	aX = A
	aY = S
	aZ = d
	a0 = e
	a1 = n
	a2 = j
	a3 = k
	a4 = i
	a5 = h
	a6 = f
	goto v
bS:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto cb
	}
	kw = m.G20
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eb, kx)
	a = m.M
	if ky == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	ec = Fn4666(m, cK)
	a = m.M
	if ec == 0 {
		goto ap
	}
	ay = ec
	goto am
bT:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ed {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ed + 1
cc:
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
cd:
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto aJ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	ba = cM
	bj = cL
	eh = 2
	ei = b + 224
	goto bU
bV:
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eo {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eo + 1
ce:
	if A == 0 {
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	kB = m.G5
	kC = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[37])))
	if p == kB {
		goto cf
	}
	kD = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[39])))
	kE = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, et, cO, kE)
	a = m.M
	if bk == 0 {
		goto cg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eu {
		az = bk
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eu + 1
	az = bk
aL:
	kI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kJ = m.G32
	if kI == kJ {
		goto ch
	}
	bb = 0
	bl = az
	eB = -2147483645
	eC = cF
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bb
	kK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kK
	eD = 0
	s = Fn4655(m, bl, eC, eB, eD)
	a = m.M
	if bb == eD {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aM:
	bZ = 1085
	b0 = 0
	if s == b0 {
		iK = b0
		iL = d
		iM = e
		iN = n
		iO = j
		iP = k
		iQ = i
		iR = h
		iS = f
		iT = bZ
		goto as
	}
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kL = m.G13
	if eI == kL {
		goto cj
	}
	kM = m.G11
	if eI != kM {
		goto ck
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eJ != 2 {
		bm = eJ
		goto aN
	}
	eK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eL {
		eM = eK
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL + 1
	kN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eM = kN
cl:
	cR = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if eN <= 1073741823 {
		cU = cR
		eT = eN
		eU = b1
		goto aO
	}
	bn = cR
	bo = b1
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eV {
		aE = bn
		aF = bo
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eW
	if eW == 0 {
		e1 = bn
		e2 = s
		e3 = bo
		goto aQ
	}
	aE = bn
	aF = bo
o:
	if d == 0 {
		goto Q
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto Q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if e == 0 {
		q = aE
		K = n
		L = j
		N = k
		O = i
		P = h
		Q = f
		B = aF
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		q = aE
		K = n
		L = j
		N = k
		O = i
		P = h
		Q = f
		B = aF
		goto d
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 == 0 {
		hI = aE
		hJ = n
		hK = j
		hL = k
		hM = i
		hN = h
		hO = f
		hP = aF
		goto aR
	}
	q = aE
	K = n
	L = j
	N = k
	O = i
	P = h
	Q = f
	B = aF
d:
	mZ = m.G26
	if q == mZ {
		goto aS
	}
	m0 = m.G14
	if q == m0 {
		goto aS
	}
	m1 = m.G5
	if q != m1 {
		goto cm
	}
aS:
	m2 = m.G26
	hS = base.B2i32(q == m2)
cn:
	if hS == 0 {
		goto co
	}
	m3 = m.Env.PyList_Extend(m, F, q)
	a = m.M
	if m3 != -1 {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	hW = 1101
cp:
	iU = B
	iV = q
	iW = K
	iX = L
	iY = N
	iZ = O
	i0 = P
	i1 = Q
	i2 = hW
	goto aq
aT:
	goto b3
aU:
	q = aT
	K = l
	L = v
	N = o
	O = T
	P = r
	Q = I
	B = aU
	goto d
cq:
	mT = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = mT
	mU = m.G1
	mV = m.G16
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+38654, b)
	a = m.M
	mY = m.G5
	iB = mY
	iC = 1088
	goto ax
aR:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = hI
	K = hJ
	L = hK
	N = hL
	O = hM
	P = hN
	Q = hO
	B = hP
	goto d
cf:
	kY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[40])))
	kZ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, et, cW, kZ)
	a = m.M
	if bq == 0 {
		goto cr
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e8 {
		aA = bq
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = e8 + 1
	aA = bq
aV:
	k5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	k6 = m.G32
	if k5 == k6 {
		goto cs
	}
	bc = 0
	br = aA
	ff = -2147483647
	fg = dW
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bc
	fh = 0
	l = Fn4655(m, br, fg, ff, fh)
	a = m.M
	if bc == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	fk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	cZ = 0
	k7 = m.G5
	if l != 0 {
		goto cu
	}
	U = c
	V = cZ
	W = k7
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = 1087
	ag = n
	ah = 0
	goto a
cg:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cv
	}
	kF = m.G20
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, ev, kG)
	a = m.M
	if kH == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	ew = Fn4666(m, cO)
	a = m.M
	if ew == 0 {
		goto ar
	}
	az = ew
	goto aL
ch:
	cP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ex {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ex + 1
cw:
	ey = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ey {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = ey + 1
cx:
	ez = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ez {
		goto aX
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eA
	if eA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	bb = cQ
	bl = cP
	eB = 4
	eC = b + 224
	goto ci
aQ:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	aE = e1
	aF = e3
	goto o
cy:
	eX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eX {
		goto aY
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eY
	if eY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	kV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(kV)+112))
	aL = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aL != 0 {
		goto cz
	}
	iF = 0
	goto at
p:
	U = c
	V = b3
	W = p
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = bZ
	ag = n
	ah = s
	goto a
ck:
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if G != 0 {
		goto cy
	}
	b3 = b0
	goto p
aO:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eT + 1
	bn = cU
	bo = eU
	goto aP
cA:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eR + 1
cB:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741824 <= eS {
		bn = cT
		bo = b2
		goto aP
	}
	cU = cT
	eT = eS
	eU = b2
	goto aO
aN:
	if bm < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	kO = m.G1
	kP = m.G34
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+107006, b+112)
	a = m.M
	b3 = b0
	goto p
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eO == 2 {
		goto cA
	}
	bm = eO
	goto aN
cC:
	cS = 0
	if bm < cS {
		b3 = cS
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	eP = m.G1
	if bm == 1 {
		goto cD
	}
	eQ = 29282
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eP + eQ
	kS = m.G34
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, eP+55781, b+128)
	a = m.M
	b3 = cS
	goto p
cD:
	eQ = 107542
	goto cE
cz:
	bp = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bp == 0 {
		iF = 1
		goto at
	}
	kW = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	kX = Fn4934(m, kW, 2)
	a = m.M
	if !(0 <= kX) {
		w = bp
		ai = c
		x = aL
		aj = p
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = bZ
		as = n
		y = 0
		z = G
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		aE = bp
		aF = aL
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		aE = bp
		aF = aL
		goto o
	}
	e1 = bp
	e2 = G
	e3 = aL
	goto aQ
cr:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cF
	}
	k0 = m.G20
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.G5
	k3 = m.Env.PyErr_GivenExceptionMatches(m, e9, k1)
	a = m.M
	if k3 == 0 {
		iE = k2
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	k4 = m.G5
	fa = Fn4666(m, cW)
	a = m.M
	if fa == 0 {
		iE = k4
		goto av
	}
	aA = fa
	goto aV
cs:
	cX = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fb {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fb + 1
cG:
	fc = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fd {
		goto aZ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fe
	if fe != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aZ:
	bc = cY
	br = cX
	ff = 2
	fg = b + 224
	goto ct
cu:
	if n == 0 {
		goto S
	}
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	fo = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[41])))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[42])))
	if fp < 1 {
		goto a0
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if k8 != 32 {
		goto a0
	}
	fq = m.G1
	fr = fp + -1
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[42]))) = fr
	aM = *(*int32)(unsafe.Add(a, uint32(fq+946612+fr<<2)+3896))
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM))) = ct
	k9 = m.Env.PyObject_Init(m, aM, b4)
	a = m.M
	m.Env.PyObject_GC_Track(m, aM)
	a = m.M
	aG = aM
cI:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = D
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fw + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = l
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fx + 1
cK:
	lb = m.G2
	bs = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[43])))
	ld = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	le = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[45])))
	lf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[46])))
	lg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[47])))
	aH = Fn4943(m, lc, lb+2559, ld, aG, le, lf, lg)
	a = m.M
	if aH == 0 {
		bt = aG
		goto T
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a1:
	b5 = 0
	lh = m.G5
	bd = Fn4965(m, l, b5, b5)
	a = m.M
	if bd == 0 {
		fA = 0
		w = b5
		ai = c
		x = fA
		aj = lh
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = 1089
		as = l
		y = aH
		z = fA
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	if fF == 0 {
		goto cq
	}
	fG = m.T0[fF].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	if fG != 0 {
		t = fG
		goto a2
	}
	ll = m.G5
	fH = Fn4944(m, bd)
	a = m.M
	if fH != 0 {
		t = fH
		goto a2
	}
	iB = ll
	iC = 1088
	goto ax
T:
	c0 = 1089
	fB = m.G1
	Fn4659(m, fB+34570, c0, fB+1823)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bt)))
	li = m.G5
	if 1073741823 < fC {
		iD = li
		goto aw
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fD
	lj = m.G5
	if fD != 0 {
		iD = lj
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	lk = m.G5
	U = c
	V = cZ
	W = lk
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = c0
	ag = l
	ah = 0
	goto a
a0:
	la = *(*int32)(unsafe.Add(a, uint32(b4)+152))
	fs = m.T0[la].(func(*base.Module, int32, int32) int32)(m, b4, 0)
	a = m.M
	if fs != 0 {
		aG = fs
		goto cI
	}
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		bt = ft
		goto T
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	bt = fv
	goto T
a2:
	fI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fI {
		goto a3
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fJ
	if fJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	fK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fK {
		goto a4
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fL
	if fL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lm = m.G13
	if fM == lm {
		goto cL
	}
	ln = m.G11
	if fM != ln {
		goto cM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fN != 2 {
		bu = fN
		goto a5
	}
	fO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fP {
		fQ = fO
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fP + 1
	lo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fQ = lo
cN:
	c1 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fR <= 1073741823 {
		fY = fR
		c4 = c1
		fZ = b6
		goto a6
	}
	bv = c1
	bw = b6
a7:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		o = bv
		v = bw
		goto q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 == 0 {
		f7 = t
		f8 = bv
		f9 = bw
		goto a8
	}
	o = bv
	v = bw
q:
	if j == 0 {
		goto U
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto U
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		goto V
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	ge = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[37])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[48])))
	lF = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c6, lF)
	a = m.M
	if by == 0 {
		goto cO
	}
	gf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gf {
		aB = by
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gf + 1
	aB = by
a9:
	lL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lM = m.G32
	if lL == lM {
		goto cP
	}
	be = aB
	aN = 0
	gm = -2147483646
	gn = cF
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aN
	lN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	lO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[49])))
	if aO != 0 {
		goto cR
	}
	gx = be
	gy = aN
cS:
	gz = 0
	lP = m.G5
	w = gz
	ai = c
	x = gx
	aj = lP
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = i
	ap = h
	aq = f
	ar = 1091
	as = l
	y = gy
	z = gz
	goto b
a8:
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
	o = f8
	v = f9
	goto q
cM:
	b8 = 1088
	lz = m.G5
	H = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if H != 0 {
		goto cT
	}
	cg = lz
	ch = b8
	ci = 0
	goto m
a6:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fY + 1
	bv = c4
	bw = fZ
	goto a7
cU:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fW {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fW + 1
cV:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741824 <= fX {
		bv = c3
		bw = b7
		goto a7
	}
	fY = fX
	c4 = c3
	fZ = b7
	goto a6
a5:
	if bu < 3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	lp = m.G1
	lq = m.G34
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, lp+107006, b+64)
	a = m.M
	lt = m.G5
	cg = lt
	ch = 1088
	ci = 0
	goto m
cL:
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fS == 2 {
		goto cU
	}
	bu = fS
	goto a5
cW:
	c2 = 0
	fT = 1088
	lu = m.G5
	if bu < c2 {
		cg = lu
		ch = fT
		ci = c2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	fU = m.G1
	if bu == 1 {
		goto cX
	}
	fV = 29282
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fU + fV
	lv = m.G34
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, fU+55781, b+80)
	a = m.M
	ly = m.G5
	cg = ly
	ch = fT
	ci = c2
	goto m
cX:
	fV = 107542
	goto cY
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f2 {
		goto ba
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f3
	if f3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	lA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(lA)+112))
	aI = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aI == 0 {
		iv = 0
		goto ay
	}
	bx = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bx == 0 {
		iv = 1
		goto ay
	}
	f4 = 0
	lB = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	lC = Fn4934(m, lB, 2)
	a = m.M
	lD = m.G5
	if !(f4 <= lC) {
		w = f4
		ai = c
		x = aI
		aj = lD
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = b8
		as = l
		y = bx
		z = H
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		o = bx
		v = aI
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		o = bx
		v = aI
		goto q
	}
	f7 = H
	f8 = bx
	f9 = aI
	goto a8
cO:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cZ
	}
	lG = m.G20
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.G5
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gg, lH)
	a = m.M
	if lJ == 0 {
		iu = lI
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	lK = m.G5
	gh = Fn4666(m, c6)
	a = m.M
	if gh == 0 {
		iu = lK
		goto aA
	}
	aB = gh
	goto a9
cP:
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gi + 1
c0:
	gj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gj {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gj + 1
c1:
	gk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gk {
		goto bb
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl
	if gl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bb:
	be = c7
	aN = c8
	gm = 3
	gn = b + 224
	goto cQ
c2:
	if i == 0 {
		goto W
	}
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto W
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	lQ = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[50])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if gD == 0 {
		goto c3
	}
	lS = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, c, gC)
	a = m.M
	r = lS
c4:
	c9 = 0
	lU = m.G5
	if r != 0 {
		goto c5
	}
	dl = lU
	dm = h
	dn = f
	do = 1092
	goto N
cR:
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp + 1
c6:
	T = m.Env.PyObject_Vectorcall(m, be, gn, gm, aO)
	a = m.M
	if aN == 0 {
		goto X
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gq {
		goto X
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gr
	if gr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	gs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gs {
		goto bc
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gt
	if gt != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bc:
	gu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gu {
		goto bd
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gv
	if gv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bd:
	if T != 0 {
		goto c2
	}
	gw = 0
	gx = gw
	gy = gw
	goto cS
c3:
	lT = m.Env.PyObject_GetAttr(m, c, gC)
	a = m.M
	r = lT
	goto c4
c5:
	if h == 0 {
		goto Y
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[51])))
	if lW == 0 {
		goto c7
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[52])))
	b9 = 1093
	lZ = m.G5
	aJ = Fn4654(m, lY)
	a = m.M
	if aJ == 0 {
		il = lZ
		im = b9
		goto aC
	}
	l4 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[53])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gH == 0 {
		goto c8
	}
	l6 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, aJ, gG)
	a = m.M
	aP = l6
c9:
	l8 = m.G5
	if aP == 0 {
		ib = aJ
		ic = l8
		id = b9
		goto aE
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gI {
		goto be
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gJ
	if gJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	gK = m.Env.PyObject_IsInstance(m, r, aP)
	a = m.M
	l9 = m.G5
	if gK == -1 {
		h7 = aP
		h8 = l9
		h9 = b9
		goto aF
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bf:
	if gK == 0 {
		ma = m.G1
		mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[54])))
		da = 0
		mc = m.G12
		md = *(*int32)(unsafe.Add(a, uint32(mc)))
		Fn4693(m, md, mb, da, da)
		a = m.M
		me = m.G5
		bE = c
		bF = me
		bG = g
		bH = d
		bI = e
		bJ = v
		bK = o
		bL = T
		bM = r
		bN = f
		bO = b9
		bP = l
		bQ = da
		goto l
	}
c7:
	mf = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[55])))
	mg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gO == 0 {
		goto da
	}
	mh = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, r, gN)
	a = m.M
	aC = mh
db:
	db = 1096
	mj = m.G5
	if aC == 0 {
		il = mj
		im = db
		goto aC
	}
	mk = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[56])))
	ml = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if gQ == 0 {
		goto dc
	}
	mm = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, aC, gP)
	a = m.M
	ca = mm
dd:
	mo = m.G5
	if ca == 0 {
		h7 = aC
		h8 = mo
		h9 = db
		goto aF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gR {
		goto bg
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gS
	if gS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bg:
	mp = m.G5
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I == 0 {
		ib = ca
		ic = mp
		id = db
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ca
	gT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gT {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gT + 1
de:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	if f == 0 {
		goto Z
	}
	gU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gU {
		goto Z
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gV
	if gV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	gW = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[37])))
	dc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[57])))
	mr = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mq, dc, mr)
	a = m.M
	if bz == 0 {
		goto df
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gX {
		aD = bz
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX + 1
	aD = bz
bh:
	mx = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	my = m.G32
	if mx == my {
		goto dg
	}
	aQ = 0
	g4 = -2147483648
	bf = aD
	g5 = cF
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aQ
	mz = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[58])))
	if aR != 0 {
		goto di
	}
	he = aQ
	hf = bf
dj:
	mA = m.G5
	ie = he
	ig = mA
	ih = I
	ii = 1097
	ij = 0
	ik = hf
	goto aD
c8:
	l7 = m.Env.PyObject_GetAttr(m, aJ, gG)
	a = m.M
	aP = l7
	goto c9
da:
	mi = m.Env.PyObject_GetAttr(m, r, gN)
	a = m.M
	aC = mi
	goto db
dc:
	mn = m.Env.PyObject_GetAttr(m, aC, gP)
	a = m.M
	ca = mn
	goto dd
df:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dk
	}
	ms = m.G20
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.G5
	mv = m.Env.PyErr_GivenExceptionMatches(m, gY, mt)
	a = m.M
	if mv == 0 {
		h6 = mu
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	mw = m.G5
	gZ = Fn4666(m, dc)
	a = m.M
	if gZ == 0 {
		h6 = mw
		goto aG
	}
	aD = gZ
	goto bh
dg:
	dd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g0 + 1
dl:
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g1 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g1 + 1
dm:
	g2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g2 {
		goto bi
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g3
	if g3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	aQ = de
	g4 = 1
	bf = dd
	g5 = b + 224
	goto dh
dn:
	hg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mB = m.G13
	if hg == mB {
		goto do
	}
	mC = m.G11
	if hg != mC {
		goto dp
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hh != 2 {
		bA = hh
		goto bj
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hj {
		hk = hi
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hj + 1
	mD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hk = mD
dq:
	df = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(df)))
	if hl <= 1073741823 {
		di = df
		hs = hl
		ht = cb
		goto bk
	}
	bB = df
	bC = cb
bl:
	hu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hu {
		aT = bB
		aU = bC
		goto r
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hv
	if hv == 0 {
		hB = bB
		hC = u
		hD = bC
		goto bm
	}
	aT = bB
	aU = bC
r:
	if d == 0 {
		goto aa
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto aa
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if e == 0 {
		goto aU
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hG {
		goto aU
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hH
	if hH != 0 {
		q = aT
		K = l
		L = v
		N = o
		O = T
		P = r
		Q = I
		B = aU
		goto d
	}
	hI = aT
	hJ = l
	hK = v
	hL = o
	hM = T
	hN = r
	hO = I
	hP = aU
	goto aR
di:
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = g6 + 1
dr:
	u = m.Env.PyObject_Vectorcall(m, bf, g5, g4, aR)
	a = m.M
	if aQ == 0 {
		goto ab
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto ab
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g9 {
		goto bn
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ha
	if ha != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bn:
	hb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hb {
		goto bo
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hc
	if hc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bo:
	if u != 0 {
		goto dn
	}
	hd = 0
	he = hd
	hf = hd
	goto dj
bm:
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	aT = hB
	aU = hD
	goto r
dp:
	dj = 1097
	mO = m.G5
	J = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if J != 0 {
		goto ds
	}
	cd = mO
	ce = dj
	cf = 0
	goto n
bk:
	*(*int32)(unsafe.Add(a, uint32(di))) = hs + 1
	bB = di
	bC = ht
	goto bl
dt:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hq {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hq + 1
du:
	dh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741824 <= hr {
		bB = dh
		bC = cc
		goto bl
	}
	di = dh
	hs = hr
	ht = cc
	goto bk
bj:
	if bA < 3 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mE = m.G1
	mF = m.G34
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+107006, b+16)
	a = m.M
	mI = m.G5
	cd = mI
	ce = 1097
	cf = 0
	goto n
do:
	hm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hm == 2 {
		goto dt
	}
	bA = hm
	goto bj
dv:
	dg = 0
	hn = 1097
	mJ = m.G5
	if bA < dg {
		cd = mJ
		ce = hn
		cf = dg
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	ho = m.G1
	if bA == 1 {
		goto dw
	}
	hp = 29282
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ho + hp
	mK = m.G34
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_Format(m, mL, ho+55781, b+32)
	a = m.M
	mN = m.G5
	cd = mN
	ce = hn
	cf = dg
	goto n
dw:
	hp = 107542
	goto dx
ds:
	hw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bp:
	mP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(mP)+112))
	aS = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aS == 0 {
		h0 = 0
		goto aT
	}
	bD = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bD == 0 {
		h0 = 1
		goto aT
	}
	hy = 0
	mQ = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	mR = Fn4934(m, mQ, 2)
	a = m.M
	mS = m.G5
	if !(hy <= mR) {
		w = J
		ai = c
		x = hy
		aj = mS
		C = g
		ak = d
		al = e
		am = v
		an = o
		ao = T
		ap = r
		aq = I
		ar = dj
		as = l
		y = bD
		z = aS
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hz {
		aT = bD
		aU = aS
		goto r
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hA
	if hA != 0 {
		aT = bD
		aU = aS
		goto r
	}
	hB = bD
	hC = J
	hD = aS
	goto bm
cm:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if hQ <= hR {
		hS = hR
		goto cn
	}
	iK = hQ
	iL = B
	iM = q
	iN = K
	iO = L
	iP = N
	iQ = O
	iR = P
	iS = Q
	iT = 1100
	goto as
dy:
	hX = 0
	m8 = m.Env.PyDict_SetItem(m, E, aV, B)
	a = m.M
	if hX <= m8 {
		goto dz
	}
	U = c
	V = aV
	W = p
	X = g
	Y = B
	Z = q
	aa = L
	ab = N
	ac = O
	ad = P
	ae = Q
	af = hV
	ag = K
	ah = hX
	goto a
co:
	m4 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[59])))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(m5)+72))
	if hU == 0 {
		goto dA
	}
	m6 = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, c, hT)
	a = m.M
	aV = m6
dB:
	hV = 1103
	if aV != 0 {
		goto dy
	}
	hW = hV
	goto cp
dA:
	m7 = m.Env.PyObject_GetAttr(m, c, hT)
	a = m.M
	aV = m7
	goto dB
dz:
	hY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hY {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hZ
	if hZ != 0 {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	A = p
	S = c
	d = B
	e = q
	n = K
	j = L
	k = N
	i = O
	h = P
	f = Q
	aw = bh
	goto j
b5:
	h4 = 107542
	goto b6
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iv
	iy = m.G1
	if aI != 0 {
		goto dC
	}
	iz = 29282
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	nh = m.G34
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, iy+55781, b+96)
	a = m.M
	nk = m.G5
	U = c
	V = aI
	W = nk
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = b8
	ag = l
	ah = dp
	goto a
dC:
	iz = 107542
	goto dD
b0:
	iJ = 107542
	goto b1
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
	base.MemoryCopy(m, b+64, gX+799312, int32(144))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 87399
	jL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	ds = N + 7868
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
	du = N + 29282
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	jM = m.G16
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_Format(m, jN, N+106922, b)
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
	Fn5981(m, dy+83227, 500, dy+1665)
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
	Fn5981(m, gJ+83227, y, gJ+1665)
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
	dq = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[60])))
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
	gZ = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, aR, gY+87399)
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
	aW = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 107542
	h9 = m.G16
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, ar+106922, b+32)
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
	bj = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[61])))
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
	ds = N + 8549
	goto ay
az:
	dt = 1
	goto aA
aB:
	du = N + 107542
	goto aC
aF:
	jQ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[62])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[63])))
	bE = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[64])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[65])))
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
	j0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[63])))
	bH = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[66])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[67])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[63])))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[68])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kh
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[71])))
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
	en = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[72])))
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
	er = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[73])))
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
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[74])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[75])))
	kz = m.Env.PyDict_SetItem(m, c, ky, jG)
	a = m.M
	if kz < ev {
		h = ev
		goto a
	}
	ew = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[76])))
	kC = m.Env.PyDict_SetItem(m, c, kB, z)
	a = m.M
	if kC < ew {
		h = ew
		goto a
	}
	ex = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[77])))
	kF = m.Env.PyDict_SetItem(m, c, kE, jD)
	a = m.M
	if kF < ex {
		h = ex
		goto a
	}
	ey = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[78])))
	kI = m.Env.PyDict_SetItem(m, c, kH, jC)
	a = m.M
	if kI < ey {
		h = ey
		goto a
	}
	ez = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[79])))
	kL = m.Env.PyDict_SetItem(m, c, kK, jm)
	a = m.M
	if kL < ez {
		h = ez
		goto a
	}
	eA = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[80])))
	kO = m.Env.PyDict_SetItem(m, c, kN, jB)
	a = m.M
	if kO < eA {
		h = eA
		goto a
	}
	eB = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[81])))
	kR = m.Env.PyDict_SetItem(m, c, kQ, jA)
	a = m.M
	if kR < eB {
		h = eB
		goto a
	}
	eC = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[82])))
	kU = m.Env.PyDict_SetItem(m, c, kT, jz)
	a = m.M
	if kU < eC {
		h = eC
		goto a
	}
	eD = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[83])))
	kX = m.Env.PyDict_SetItem(m, c, kW, jy)
	a = m.M
	if kX < eD {
		h = eD
		goto a
	}
	eE = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[84])))
	k0 = m.Env.PyDict_SetItem(m, c, kZ, jx)
	a = m.M
	if k0 < eE {
		h = eE
		goto a
	}
	eF = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[85])))
	k3 = m.Env.PyDict_SetItem(m, c, k2, jw)
	a = m.M
	if k3 < eF {
		h = eF
		goto a
	}
	eG = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[86])))
	k6 = m.Env.PyDict_SetItem(m, c, k5, jv)
	a = m.M
	if k6 < eG {
		h = eG
		goto a
	}
	eH = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[87])))
	k9 = m.Env.PyDict_SetItem(m, c, k8, jt)
	a = m.M
	if k9 < eH {
		h = eH
		goto a
	}
	eI = 0
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[88])))
	lc = m.Env.PyDict_SetItem(m, c, lb, js)
	a = m.M
	if lc < eI {
		h = eI
		goto a
	}
	eJ = 0
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[89])))
	lf = m.Env.PyDict_SetItem(m, c, le, jr)
	a = m.M
	if lf < eJ {
		h = eJ
		goto a
	}
	eK = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[90])))
	li = m.Env.PyDict_SetItem(m, c, lh, jq)
	a = m.M
	if li < eK {
		h = eK
		goto a
	}
	eL = 0
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[91])))
	ll = m.Env.PyDict_SetItem(m, c, lk, jp)
	a = m.M
	if ll < eL {
		h = eL
		goto a
	}
	eM = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[92])))
	lo = m.Env.PyDict_SetItem(m, c, ln, jo)
	a = m.M
	if lo < eM {
		h = eM
		goto a
	}
	eN = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[93])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[66])))
	F = Fn5963(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = F
	eO = 585
	bM = 0
	if F == bM {
		goto S
	}
	lv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[67])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[68])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[94])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lE
	af = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[71])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[64])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[64])))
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
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[96])))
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
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[97])))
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
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[98])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[99])))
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
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[100])))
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
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[101])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[102])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[64])))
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
	m.Env.PyErr_SetString(m, mq, mo+53058)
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[103])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[104])))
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
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[105])))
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
	mp = *(*int64)(unsafe.Add(a, uint32(je)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + 24766
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl + 107542
	jn = m.G16
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, bl+106922, b)
	a = m.M
c:
	jc = m.G1
	Fn6255(m, jc+24734, 1878, jc+2714)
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
	Fn6255(m, iV+24734, df, iV+2714)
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
	du = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[107])))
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
	jg = Fn6687(m, l3, l1+l2<<2, b+56, ca, b+52, l2, b8, jf+24766, ca)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 24766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 107542
	jh = m.G16
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bi+106922, b+32)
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
	dE = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[108])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[109])))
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[110])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[111])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[112])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[113])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[107])))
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
	Fn6255(m, ie+24734, D, ie+2714)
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
	hz = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[114])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[108])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[109])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[110])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[107])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[115])))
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
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[116])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[107])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[117])))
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
	kK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[118])))
	cy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[119])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[109])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[108])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[120])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[120])))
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
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[121])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[118])))
	cA = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[119])))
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
	fO = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[107])))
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
	av = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[122])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[123])))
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
	li = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[118])))
	cL = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[124])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[125])))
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
	lv = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[118])))
	cO = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[126])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[127])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[120])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[128])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[129])))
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
	l6 = m.Env.Py_EnterRecursiveCall(m, l5+14230)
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
	m.Env.PyErr_SetString(m, ma, l8+53211)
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
	me = m.Env.Py_EnterRecursiveCall(m, md+14230)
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
	m.Env.PyErr_SetString(m, mi, mg+53211)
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
func Fn10572(m *base.Module, l0 int32) int32 {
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
	db = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[130])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[131])))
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
	iQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[132])))
	cl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[133])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[134])))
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
	Fn10513(m, h4+79232, b0, h4+3392)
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
	Fn10501(m, y)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn10501(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	iu = m.G4
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn10512(m, ak, iv)
	a = m.M
	if iw != 0 {
		goto bn
	}
	Fn10517(m, ak, E, D, x)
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
	Fn10513(m, ci+79232, 101, ci+3392)
	a = m.M
	Fn10514(m, ak, b+60, b+64, b+56)
	a = m.M
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10509(m, bc, b+52, b+48, b+44)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[135])))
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
	Fn10501(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dr
	iA = m.G4
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = Fn10512(m, bc, iB)
	a = m.M
	if iC != 0 {
		goto br
	}
	aK = 104
d:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10517(m, bc, iH, iI, iJ)
	a = m.M
	Fn10517(m, ak, E, D, x)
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
	Fn10501(m, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	iL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10501(m, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	iM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10501(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	iN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10501(m, iN)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10501(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	iP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10501(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	Fn10517(m, ak, E, D, x)
	a = m.M
	c = cj
	goto bd
br:
	ck = m.G1
	Fn10513(m, ck+79232, 104, ck+3392)
	a = m.M
	Fn10514(m, bc, b+40, b+36, b+32)
	a = m.M
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	iD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iD
	bd = 106
	iE = m.G16
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	aJ = Fn10516(m, iF, b+4, -2147483647)
	a = m.M
	if aJ == ds {
		aK = bd
		goto d
	}
	iG = m.G5
	Fn10565(m, aJ, iG)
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
	cm = Fn10520(m, cl)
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[137])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	lL = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	hF = Fn10577(m, b, lL+26, hE<<25>>31+int32(uint32(hE)>>2)&7)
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
	R = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[140])))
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
	Fn10501(m, hI)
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
	Fn10565(m, aG, 0)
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
	jd = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[132])))
	cq = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[141])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[132])))
	be = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[141])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[142])))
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
	js = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[144])))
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
	Fn10514(m, aB, b+76, b+72, b+68)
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
	lm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[132])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[141])))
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
	Fn10501(m, lv)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	lw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10501(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	lx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10501(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn10501(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn10501(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	Fn10501(m, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ly = m.G21
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = Fn10512(m, aC, lz)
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
	Fn10517(m, aC, ac, ab, aa)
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
	cr = Fn10520(m, cq)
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
	ct = Fn10520(m, be)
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
	h = Fn10573(m, ao, z, z)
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
	jB = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[132])))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[133])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[134])))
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
	Fn10501(m, kW)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	kX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10501(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	kY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10501(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn10501(m, P)
	a = m.M
	Fn10501(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10501(m, kZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10501(m, k0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	k1 = m.G21
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = Fn10512(m, bg, k2)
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
	Fn10517(m, bg, le, lf, lg)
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
	cu = Fn10520(m, be)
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
	jS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[132])))
	cz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[145])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[146])))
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
	cy = Fn10520(m, cx)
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
	eG = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[147])))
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
		jM = Fn10574(m, n, h)
		a = m.M
		A = jM
		goto aH
	}
cx:
	jN = Fn10575(m, n, h)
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
	cB = Fn10520(m, cz)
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
	d = Fn10516(m, V, bj, bk)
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
	fd = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[130])))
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
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[148])))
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
	K = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[140])))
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
	Fn10501(m, fM)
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
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[145])))
	H = Fn10510(m, kf)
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
	fl = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[149])))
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
	aV = Fn10516(m, W, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	Fn10501(m, aU)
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
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[133])))
	I = Fn10510(m, kn)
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
	fx = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[134])))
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
	cK = Fn10576(m, bn, c)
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
	Fn10509(m, av, b+48, b+44, b+68)
	a = m.M
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[141])))
	cM = Fn10510(m, kt)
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
	Fn10501(m, kx)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	ky = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10501(m, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	Fn10501(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	Fn10501(m, J)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10501(m, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Fn10501(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	kA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10501(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	kB = m.G21
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = Fn10512(m, av, kC)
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
	Fn10517(m, av, kE, kF, kG)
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
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[142])))
	kb = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kc = m.G33
	if kb == kc {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
		aX = aT
		goto aN
	}
	cF = Fn10564(m, aT, ka)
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
	Fn10517(m, av, kL, kM, kN)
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
	Fn10501(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	kI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10501(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10501(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	goto cT
cK:
	Fn10565(m, ax, 0)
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
	Fn10513(m, cQ+79232, 117, cQ+3392)
	a = m.M
	Fn10514(m, bg, b+56, b+64, b+60)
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
	k4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[142])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	k6 = m.G33
	if k5 != k6 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	X = aY
cX:
	fW = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	bs = 119
	k9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	ay = Fn10577(m, b, k9+26, fX<<25>>31+int32(uint32(fX)>>2)&7)
	a = m.M
	if ay != 0 {
		goto cY
	}
	aZ = 0
	a0 = bs
	goto f
cW:
	cR = Fn10564(m, aY, k4)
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
	Q = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[140])))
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
	Fn10501(m, f1)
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
	Fn10565(m, az, ld)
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
	Fn10517(m, aC, ac, ab, aa)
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
	c2 = Fn10520(m, c1)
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
		lH = Fn10574(m, a3, c)
		a = m.M
		a4 = lH
		goto ar
	}
c5:
	lI = Fn10575(m, a3, c)
	a = m.M
	a4 = lI
	goto ar
}
