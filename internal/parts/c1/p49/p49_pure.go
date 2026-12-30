//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p48"
	"unsafe"
)

func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ih, b, c, ii, ij, b2, c0, ik, il, im, c1, c2, in, b3, io int32
	var aO, c3, c4, ip, iq, ir, c5, b4, c6, d, e, f, c7, af, is, it int32
	var iu, c8, c9, iv, b5, iw, aP, da, db, ix, iy, iz, dc, r, iA, iB int32
	var bf, b6, dd, de, df, dg, dh, ag, di, dj, iC, iD, aQ, dk, iE, bg int32
	var dl, dm, b7, dn, do, dp, dq, t, iF, dr, ds, H, iG, dt, du, b8 int32
	var bh, dv, iH, dw, dx, I, dy, dz, dA, bi, iI, J, dB, iJ, bj, bk int32
	var dC, dD, dE, dF, aR, ah, dG, dH, dI, bl, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, iK, b9, u, iL, dS, aS, dT, bm, dU, iM, ca, dV, cb int32
	var dW, iN, cc, iO, aT, dX, dY, iP, iQ, iR, dZ, cd, d0, d1, d2, d3 int32
	var d4, iS, iT, iU, iV, iW, d5, d6, d7, bn, d8, bo, iX, iY, v, iZ int32
	var i0, ce, cf, d9, ea, eb, ec, ed, bp, ee, ai, i1, i2, w, ef, K int32
	var eg, eh, ei, ej, ek, el, i3, i4, L, cg, i5, i6, x, i7, i8, ch int32
	var ci, em, en, eo, ep, cj, aU, eq, er, es, bq, et, eu, ev, ew, ex int32
	var ey, aV, i9, ja, y, jb, ez, jc, eA, jd, je, l, eB, eC, eD, eE int32
	var jf, eF, ck, jg, eG, jh, ji, z, eH, jj, aj, eI, jk, jl, A, jm int32
	var eJ, jn, jo, ak, eK, eL, eM, eN, eO, eP, eQ, eR, eS, br, eT, eU int32
	var eV, eW, jp, jq, jr, js, jt, ju, al, cl, jv, cm, cn, jw, co, jx int32
	var jy, jz, eX, eY, o, s, am, an, ao, jA, jB, jC, jD, eZ, e0, e1 int32
	var e2, e3, cp, bs, e4, e5, e6, bt, e7, e8, e9, bu, fa, fb, fc, jE int32
	var fd, jF, fe, jG, jH, jI, ff, jJ, jK, jL, jM, ap, fg, fh, fi, fj int32
	var fk, fl, fm, jN, jO, fn, fo, fp, fq, cq, cr, cs, ct, cu, fr, aq int32
	var ar, as, N, O, P, at, jP, aW, jQ, jR, fs, cv, cw, cx, aX, bv int32
	var p, ft, fu, fv, fw, jS, jT, jU, jV, jW, cy, fx, fy, fz, jX, cz int32
	var jY, jZ, j0, cA, j1, j2, j3, bw, Q, R, j4, j5, j6, j7, j8, aY int32
	var cB, fA, fB, fC, bx, fD, fE, fF, by, fG, fH, fI, bz, fJ, fK, fL int32
	var bA, fM, fN, fO, fP, fQ, fR, fS, fT, S, T, U, V, W, X, n int32
	var aZ, j9, ka, kb, cC, fU, fV, Y, kc, kd, ke, kf, kg, kh, fW, B int32
	var ki, fX, kj, fY, kk, kl, k, bB, fZ, f0, f1, km, f2, cD, kn, f3 int32
	var ko, kp, C, cE, kq, kr, D, f4, ks, kt, au, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, bC, gd, ge, gf, gg, cF, gh, gi, a0, bD, bE, bF, gj int32
	var gk, gl, bG, gm, gn, gp, bH, gq, gr, gs, Z, ku, gt, kv, gu, kw int32
	var kx, ky, kz, gv, kA, kB, kC, kD, aa, gw, gx, cG, gy, gz, a1, a2 int32
	var a3, a4, a5, ab, ac, a6, a7, a8, bI, gA, bJ, gB, gC, gD, gE, gF int32
	var gG, bK, gH, gI, gJ, gK, gL, gM, cH, cI, cJ, av, bL, q, gN, gO int32
	var gP, gQ, gR, kE, kF, kG, kH, kI, cK, gS, gT, gU, kJ, cL, kK, kL int32
	var kM, cM, kN, kO, kP, aw, ax, ay, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, kQ, az, aA, aB, aC, ad, aD, aE, cN, aF, aG, g4, bM, g5, g6 int32
	var g7, g8, g9, ha, E, kR, kS, bN, bO, hb, hc, hd, he, hf, aH, a9 int32
	var hg, kT, kU, cO, hh, hi, hj, hk, hl, cP, hm, kV, cQ, kW, ba, hn int32
	var ho, kX, kY, kZ, hp, cR, F, k0, hq, cS, k1, hr, k2, k3, aI, hs int32
	var k4, k5, bP, bQ, ht, hu, hv, hw, aJ, bb, hx, hy, aK, hz, hA, hB int32
	var hC, hD, hE, cT, hF, hG, hH, hI, bR, hJ, hK, k6, bS, k7, cU, ae int32
	var k8, hL, cV, hM, cW, hN, k9, la, hO, bT, hP, hQ, hR, lb, aL, bU int32
	var hS, hT, lc, hU, hV, hW, hX, ld, le, hY, cX, hZ, h0, g, h, i int32
	var bV, h1, h2, bc, G, bd, bW, h3, h4, bX, h5, h6, h7, h8, bY, h9 int32
	var ia, bZ, ib, ic, b0, id, ie, lf, ig, be, lg, b1, aM, aN int32
	var cY, cZ int64
	j = 0
	ih = m.G0
	b = ih - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ii {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	case 3:
		goto bk
	case 4:
		goto bl
	default:
		aM = b
		aN = j
	}
f:
	m.G0 = aM + 80
	return aN
ac:
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = aL
	m.Env.PyObject_GC_Track(m, b1)
	a = m.M
	aM = b
	aN = b1
	goto f
i:
	lg = *(*int32)(unsafe.Add(a, uint32(be)+76))
	aM = be
	aN = lg
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4129(m, l0)
	a = m.M
	be = b
	goto i
g:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW == 0 {
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h3 {
		goto m
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h4
	if h4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bX == 0 {
		goto n
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h5 {
		goto n
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h6
	if h6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h7 {
		goto o
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h8
	if h8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bY == 0 {
		goto p
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h9 {
		goto p
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ia
	if ia != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bZ == 0 {
		goto q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ib {
		goto q
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ic
	if ic != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
q:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b0 == 0 {
		goto r
	}
	id = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < id {
		goto r
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ie
	if ie != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
r:
	lf = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if lf == 0 {
		goto j
	}
	ig = m.G1
	Fn4261(m)
	a = m.M
	Fn4118(m, ig+46746, bd, ig+924)
	a = m.M
	goto j
a:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV == 0 {
		bc = g
		G = h
		bd = i
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h1 {
		bc = g
		G = h
		bd = i
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h2
	if h2 != 0 {
		bc = g
		G = h
		bd = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	bc = g
	G = h
	bd = i
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cU = k7
bm:
	ae = *(*int32)(unsafe.Add(a, uint32(cU)))
	if ae == 0 {
		goto bn
	}
	k8 = m.G5
	if ae != k8 {
		goto bo
	}
bn:
	hL = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if hL != 0 {
		cU = hL
		goto bm
	}
	cV = 0
	hO = cV
	bT = bS
	hP = cV
	hQ = cV
bp:
	hR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hR {
		aL = bT
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hR + 1
	lb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = lb
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hO
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bU == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hS {
		goto t
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hT
	if hT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	lc = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[0])))
	if hU == 0 {
		goto br
	}
	hV = m.G1
	hW = hU + -1
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[0]))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(hV+911108+hW<<2+712)))
	m.Env.X_Py_NewReference(m, hX)
	a = m.M
	b1 = hX
	goto ac
ad:
	k0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[1])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if hr == 0 {
		goto bs
	}
	k2 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, cS, hq)
	a = m.M
	aI = k2
bt:
	hs = 45
	if aI != 0 {
		goto bu
	}
	g = l1
	h = 0
	i = hs
	goto a
ae:
	g = l1
	h = 0
	i = 45
	goto a
af:
	kR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kS = m.G32
	if kR == kS {
		goto bv
	}
	hf = b + 4
	aH = 0
	a9 = E
	hg = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kU
	cO = Fn4114(m, a9, hf, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	if aH == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto ag
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hl
	if hl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if cO != 0 {
		goto bx
	}
	g = l1
	h = hj
	i = 42
	goto a
v:
	g4 = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cN
	if bM == 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g5 {
		goto w
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6
	if g6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aG == 0 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g9 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ha
	if ha != 0 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	g = ad
	h = aD
	i = aE
	goto a
d:
	ad = l1
	aD = az
	aE = 58
	cN = aA
	aF = aB
	aG = aC
	goto v
y:
	az = 0
	aA = d
	aB = e
	aC = f
	goto d
b:
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < g3 {
		goto j
	}
	kQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kQ))) = g3 + 1
	goto j
ah:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	goto b
z:
	if ax == 0 {
		goto A
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gV {
		goto A
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gW
	if gW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if ay == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gZ {
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g0
	if g0 != 0 {
		goto b
	}
	g1 = ay
	goto ah
k:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == gA {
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
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gD
	if ac == gD {
		goto D
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bK == gG {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
E:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gJ
	if ab == gJ {
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gK {
		goto F
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gL
	if gL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	gM = m.G1
	Fn4118(m, gM+46726, bI, gM+924)
	a = m.M
	Fn4254(m, l1, b+72, b+64, b+44)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	av = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	if av == 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = Fn4155(m, bL, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	gN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gN {
		goto ai
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gO
	if gO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gP {
		goto aj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gQ
	if gQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gR
	if q == gR {
		goto G
	}
	kE = m.G33
	if q == kE {
		goto ak
	}
	kF = m.G34
	if q == kF {
		goto ak
	}
	kG = m.G5
	if q != kG {
		goto by
	}
ak:
	kH = m.G33
	cK = base.B2i32(q == kH)
bz:
	gS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gS {
		goto al
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gT
	if gT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gU
	if cK < gU {
		goto G
	}
	if cK != 0 {
		goto bA
	}
	kJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4147(m, kJ, cH, cI, cJ)
	a = m.M
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
G:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4259(m, l1, kK, kL, kM)
	a = m.M
	az = 0
	aA = a6
	aB = a7
	aC = a8
	goto d
h:
	ab = 0
	ac = a1
	a6 = a2
	a7 = a3
	a8 = a4
	bI = a5
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	gw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gw {
		goto am
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gx
	if gx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	if aa == cG {
		az = cG
		aA = bD
		aB = bE
		aC = bF
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gy {
		goto an
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gz
	if gz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aw = bD
	ax = bE
	ay = bF
	goto z
bB:
	ky = m.G1
	kz = m.Env.Py_EnterRecursiveCall(m, ky+12836)
	a = m.M
	if kz != 0 {
		goto ao
	}
	gv = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, Z, gt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gv != 0 {
		aa = gv
		goto H
	}
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA != 0 {
		goto ao
	}
	kB = m.G1
	kC = m.G28
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+47128)
	a = m.M
ao:
	aa = 0
	goto H
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ca
	kx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kx
	Fn4140(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	be = b
	goto i
ap:
	if a0 == 0 {
		goto I
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gj {
		goto I
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gk
	if gk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bG == gl {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gp
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bH == gp {
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gq {
		goto K
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gr
	if gr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gs
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == gs {
		aw = bD
		ax = bE
		ay = bF
		goto z
	}
	ku = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[3])))
	kv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kv)+64))
	if gu != 0 {
		goto bB
	}
	kw = m.Env.PyObject_Call(m, Z, gt, int32(0))
	a = m.M
	aa = kw
	goto H
aq:
	ki = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[4])))
	kj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fY == 0 {
		goto bD
	}
	kk = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, B, fX)
	a = m.M
	k = kk
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bB = 59
	if k == 0 {
		a1 = B
		a2 = d
		a3 = e
		a4 = f
		a5 = bB
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f1 + 1
bF:
	km = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[5])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f3 == 0 {
		goto bG
	}
	ko = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, cD, f2)
	a = m.M
	C = ko
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	if C != 0 {
		goto bI
	}
	ab = k
	ac = 0
	a6 = d
	a7 = e
	a8 = f
	bI = 60
	goto k
l:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW
	az = fW
	aA = d
	aB = e
	aC = f
	goto d
c:
	n = 0
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn4102(m, S)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4102(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	ka = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4102(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn4102(m, n)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4102(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Fn4102(m, U)
	a = m.M
	Fn4260(m, aZ, b+48, b+40, b+28)
	a = m.M
	Fn4254(m, aZ, b+60, b+56, b+52)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
as:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	kc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn4259(m, aZ, kc, kd, ke)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4147(m, aZ, kf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	ad = aZ
	aD = n
	aE = T
	cN = V
	aF = W
	aG = X
	goto v
at:
	fT = 0
	S = fT
	T = bo
	U = fT
	V = d
	W = e
	X = f
	goto c
L:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j4 != 0 {
		goto bJ
	}
	j5 = m.Env.PyThreadState_Get(m)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4147(m, j5, j6, j7, j8)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	S = aY
	T = 56
	U = aY
	V = bw
	W = Q
	X = R
	goto c
e:
	Fn4102(m, aq)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4102(m, jP)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4102(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	Fn4102(m, at)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4102(m, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	Fn4102(m, as)
	a = m.M
	fs = m.G1
	Fn4118(m, fs+46726, ar, fs+924)
	a = m.M
	Fn4254(m, l1, b+68, b+36, b+32)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	aX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aX == aW {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = Fn4155(m, bv, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	ft = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ft {
		goto au
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fu
	if fu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fv {
		goto av
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fw
	if fw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	if p == 0 {
		goto M
	}
	jS = m.G33
	if p == jS {
		goto aw
	}
	jT = m.G34
	if p == jT {
		goto aw
	}
	jU = m.G5
	if p != jU {
		goto bK
	}
aw:
	jV = m.G33
	cy = base.B2i32(p == jV)
bL:
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	if cy < fz {
		goto M
	}
	if cy != 0 {
		goto bM
	}
	jX = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4147(m, jX, cv, cw, cx)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
M:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4259(m, l1, jY, jZ, j0)
	a = m.M
	S = aW
	T = 49
	U = 0
	V = N
	W = O
	X = P
	goto c
N:
	fr = 0
	aq = fr
	ar = cq
	as = fr
	N = cr
	O = cs
	P = ct
	at = cu
	goto e
ay:
	cq = 51
	cr = fn
	cs = fo
	ct = fp
	cu = fq
	goto N
bN:
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.Env.PyErr_SetObject(m, jO, ds)
	a = m.M
	goto l
az:
	fl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	S = 0
	T = bo
	U = 0
	V = d
	W = e
	X = f
	goto c
O:
	jA = m.G33
	if o == jA {
		goto aB
	}
	jB = m.G34
	if o == jB {
		goto aB
	}
	jC = m.G5
	if o != jC {
		goto bO
	}
aB:
	jD = m.G33
	e1 = base.B2i32(o == jD)
bP:
	e2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.B2i32(e1 != cp)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bs == cp {
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bt == e6 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu == e9 {
		goto R
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fa {
		goto R
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fb
	if fb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	if s == fc {
		bw = am
		Q = an
		R = ao
		goto L
	}
	jE = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[3])))
	jF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jF)+64))
	if fe != 0 {
		goto bQ
	}
	jG = m.Env.PyObject_Call(m, s, fd, int32(0))
	a = m.M
	ap = jG
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	if ap != 0 {
		goto bR
	}
	S = fi
	T = 49
	U = 0
	V = am
	W = an
	X = ao
	goto c
bS:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	o = eY
	s = L
	am = d
	an = e
	ao = f
	goto O
bl:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cZ
	cm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cZ
	jw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	co = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jz
	if l2 == al {
		fn = cn
		fo = cl
		fp = cm
		fq = al
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	eX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eX {
		o = l2
		s = co
		am = cn
		an = cl
		ao = cm
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eX + 1
	o = l2
	s = co
	am = cn
	an = cl
	ao = cm
	goto O
bT:
	d7 = m.G1
	Fn4118(m, d7+46726, 47, d7+924)
	a = m.M
	Fn4254(m, l1, b+44, b+64, b+72)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d8 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	bo = 49
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[6])))
	v = Fn4113(m, iY)
	a = m.M
	if v == 0 {
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i0 = m.G32
	if iZ == i0 {
		goto bV
	}
	ed = b + 4
	bp = 0
	ee = -2147483648
	ai = v
bW:
	i1 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	i2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if w != 0 {
		goto bX
	}
	S = ai
	T = bo
	U = bp
	V = d
	W = e
	X = f
	goto c
S:
	d5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d5 {
		goto l
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d6
	if d6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto l
bY:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto S
bk:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cY
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cY
	iT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	if l2 != 0 {
		a0 = d4
		bD = d0
		bE = d1
		bF = d2
		goto ap
	}
	a1 = d3
	a2 = d0
	a3 = d1
	a4 = d2
	a5 = 59
	goto h
bj:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c7
	if l2 != 0 {
		goto bZ
	}
	af = 0
	Fn4102(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	Fn4102(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	Fn4102(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	is = m.G66
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = Fn4253(m, l1, it)
	a = m.M
	if iu != 0 {
		goto bT
	}
	ad = l1
	aD = c7
	aE = 47
	cN = d
	aF = e
	aG = f
	goto v
bi:
	if l2 == 0 {
		goto ae
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		bS = l2
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
	bS = l2
	goto s
bh:
	ij = m.G5
	if l2 == ij {
		goto b0
	}
	b2 = 0
	c0 = 32
	if l2 == b2 {
		g = l1
		h = b2
		i = c0
		goto a
	}
	ik = m.G1
	il = m.G26
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.Env.PyErr_SetString(m, im, ik+35803)
	a = m.M
	g = l1
	h = b2
	i = c0
	goto a
b0:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	c2 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[8])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[9])))
	io = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, in, b3, io)
	a = m.M
	if aO == c1 {
		goto b1
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c3 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	E = aO
	goto af
b1:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aF
	}
	ip = m.G8
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, c4, iq)
	a = m.M
	if ir != 0 {
		goto b3
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5
	g = l1
	h = c5
	i = 42
	goto a
aF:
	b4 = Fn4121(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	if b4 != 0 {
		E = b4
		goto af
	}
	g = l1
	h = 0
	i = 42
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bZ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[8])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[6])))
	iw = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iv, b5, iw)
	a = m.M
	if aP == c8 {
		goto b4
	}
	da = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < da {
		r = aP
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = da + 1
	r = aP
aG:
	iA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iB = m.G32
	if iA == iB {
		goto b5
	}
	dh = b + 4
	ag = r
	di = -2147483648
	dj = 0
b6:
	iC = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iC
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	iD = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aQ == 0 {
		az = ag
		aA = d
		aB = e
		aC = f
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dk + 1
b7:
	iE = m.Env.PyObject_Vectorcall(m, ag, dh, di, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iE
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg == 0 {
		goto T
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dl {
		goto T
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dm
	if dm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto aH
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = do
	if do != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto aI
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aI:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t != 0 {
		goto b8
	}
	az = 0
	aA = d
	aB = e
	aC = f
	goto d
b4:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto b9
	}
	ix = m.G8
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, db, iy)
	a = m.M
	if iz == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dc = Fn4121(m, b5)
	a = m.M
	if dc == 0 {
		goto y
	}
	r = dc
	goto aG
b5:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dd {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dd + 1
ca:
	de = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < de {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = de + 1
cb:
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto aJ
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dg
	if dg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	dh = b
	ag = b6
	di = 1
	dj = bf
	goto b6
b8:
	iF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[5])))
	H = m.Env.X_PyType_Lookup(m, dr, ds)
	a = m.M
	if H == 0 {
		goto bN
	}
	iG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(iG)+136))
	if dt != 0 {
		goto cc
	}
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < du {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = du + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bh = H
ce:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dv
	iH = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[1])))
	I = m.Env.X_PyType_Lookup(m, dw, dx)
	a = m.M
	if I == dv {
		goto bY
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	if dz != 0 {
		goto cf
	}
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dA + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = I
	dB = dy
ch:
	iJ = m.G32
	if dB == iJ {
		goto ci
	}
	aR = J
	ah = 0
	dG = b + 4
	dH = -2147483648
cj:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	bl = Fn4114(m, aR, dG, dH)
	a = m.M
	if ah == dI {
		goto U
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		goto aK
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	if bl == dN {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dO {
		goto aL
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dP
	if dP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto aM
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = iK
ck:
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	if u == 0 {
		goto cl
	}
	iL = m.G5
	if u != iL {
		goto cm
	}
cl:
	dS = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dS != 0 {
		b9 = dS
		goto ck
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	ca = aS
	dV = aS
	cb = aS
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	dW = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[8])))
	cc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[10])))
	iO = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iN, cc, iO)
	a = m.M
	if aT == 0 {
		goto co
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	B = aT
	goto aq
cc:
	b8 = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, H, t, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	if b8 == 0 {
		goto y
	}
	bh = b8
	goto ce
cf:
	bi = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, I, t, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if bi == 0 {
		goto S
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = bi
	dB = iI
	goto ch
ci:
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC + 1
cq:
	dD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dD {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dD + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	dE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dE {
		goto aN
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dF
	if dF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	aR = bk
	ah = bj
	dG = b
	dH = 1
	goto cj
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dT + 1
cs:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	dU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dU + 1
ct:
	iM = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	ca = bm
	dV = u
	cb = iM
	goto cn
co:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aO
	}
	iP = m.G8
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, dY, iQ)
	a = m.M
	if iR != 0 {
		goto cu
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	a1 = dZ
	a2 = d
	a3 = e
	a4 = f
	a5 = 59
	goto h
aO:
	cd = Fn4121(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	if cd != 0 {
		B = cd
		goto aq
	}
	a1 = 0
	a2 = d
	a3 = e
	a4 = f
	a5 = 59
	goto h
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
bV:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cv:
	ea = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ea {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ea + 1
cw:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto aP
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aP:
	ed = b
	bp = cf
	ee = 1
	ai = ce
	goto bW
bX:
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ef + 1
cx:
	K = m.Env.PyObject_Vectorcall(m, ai, ed, ee, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	Fn4102(m, bp)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eg {
		goto aQ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eh
	if eh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		goto aR
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ek
	if ek != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	el = 0
	if K == el {
		S = ei
		T = bo
		U = el
		V = d
		W = e
		X = f
		goto c
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[5])))
	L = Fn4255(m, K, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		goto at
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[1])))
	x = Fn4255(m, K, i6)
	a = m.M
	if x == cg {
		goto az
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i8 = m.G32
	if i7 == i8 {
		goto cy
	}
	cj = cg
	aU = x
	eq = b + 4
	er = -2147483648
cz:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	bq = Fn4114(m, aU, eq, er)
	a = m.M
	Fn4102(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	if bq == 0 {
		goto az
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ev {
		goto aT
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ew
	if ew != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto aU
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn4256(m, l1, b+48, b+52, b+56)
	a = m.M
	aV = 51
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[10])))
	y = Fn4113(m, ja)
	a = m.M
	if y != 0 {
		goto cA
	}
	cq = aV
	cr = d
	cs = e
	ct = f
	cu = 0
	goto N
cy:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < em {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = em + 1
cB:
	en = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < en {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = en + 1
cC:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto aV
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	cj = ci
	aU = ch
	eq = b
	er = 1
	goto cz
cA:
	jb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[4])))
	jc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eA == 0 {
		goto cD
	}
	jd = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, y, ez)
	a = m.M
	l = jd
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l != 0 {
		goto cF
	}
	eB = 0
	aq = eB
	ar = aV
	as = y
	N = d
	O = e
	P = f
	at = eB
	goto e
cD:
	je = m.Env.PyObject_GetAttr(m, y, ez)
	a = m.M
	l = je
	goto cE
cF:
	eC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eC {
		goto aW
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eD
	if eD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eE {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eE + 1
cG:
	jf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[5])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eG == 0 {
		goto cH
	}
	jh = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, ck, eF)
	a = m.M
	z = jh
cI:
	if z != 0 {
		goto cJ
	}
	eH = 0
	aq = l
	ar = 52
	as = eH
	N = d
	O = e
	P = f
	at = eH
	goto e
cH:
	ji = m.Env.PyObject_GetAttr(m, ck, eF)
	a = m.M
	z = ji
	goto cI
cJ:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = Fn4257(m, jj)
	a = m.M
	if aj == 0 {
		aq = l
		ar = 52
		as = z
		N = d
		O = e
		P = f
		at = 0
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eI
	jk = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jk
	jl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	jm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jm
	if A == 0 {
		aq = l
		ar = aV
		as = z
		N = d
		O = e
		P = f
		at = aj
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eJ + 1
cK:
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[12])))
	ak = m.Env.PyObject_VectorcallMethod(m, jo, b, int32(-2147483643), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	Fn4102(m, l)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		goto aX
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eM {
		goto aY
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eN
	if eN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto aZ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		goto a0
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eS
	if eS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a0:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	if ak == br {
		aq = br
		ar = aV
		as = br
		N = d
		O = e
		P = f
		at = eQ
		goto e
	}
	eT = Fn4258(m, l0, ak, b+76)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		goto a1
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eV
	if eV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a1:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW
	if eT == 1 {
		goto cL
	}
	if eT == 0 {
		goto bS
	}
	cq = aV
	cr = d
	cs = e
	ct = f
	cu = eW
	goto N
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bn
	jp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	be = b
	goto i
bO:
	eZ = 0
	e0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if e0 < eZ {
		fn = am
		fo = an
		fp = ao
		fq = eZ
		goto ay
	}
	e1 = e0
	goto bP
bQ:
	jH = m.G1
	jI = m.Env.Py_EnterRecursiveCall(m, jH+12836)
	a = m.M
	if jI != 0 {
		goto a2
	}
	ff = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, s, fd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ff != 0 {
		ap = ff
		goto aD
	}
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto a2
	}
	jK = m.G1
	jL = m.G28
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+47128)
	a = m.M
a2:
	ap = 0
	goto aD
bR:
	fj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fj {
		goto a3
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fk
	if fk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = am
	Q = an
	R = ao
	goto L
bM:
	Fn4102(m, cv)
	a = m.M
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	Fn4102(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA
	Fn4102(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4259(m, l1, j1, j2, j3)
	a = m.M
	bw = N
	Q = O
	R = P
	goto L
bK:
	jW = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	cy = jW
	goto bL
bJ:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fA {
		goto a4
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fB
	if fB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a4:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fC
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bx == fC {
		goto V
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fD {
		goto V
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fE
	if fE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
V:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
W:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fI
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bz == fI {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bw
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	if bA == fM {
		goto Y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fN {
		goto Y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fO
	if fO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Y:
	if Q == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto Z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if R == 0 {
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		goto b
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS == 0 {
		g1 = R
		goto ah
	}
	goto b
bD:
	kl = m.Env.PyObject_GetAttr(m, B, fX)
	a = m.M
	k = kl
	goto bE
bG:
	kp = m.Env.PyObject_GetAttr(m, cD, f2)
	a = m.M
	C = kp
	goto bH
bI:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	kq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kq
	kr = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		ab = k
		ac = C
		a6 = d
		a7 = e
		a8 = f
		bI = bB
		goto k
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f4 + 1
cM:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[12])))
	au = m.Env.PyObject_VectorcallMethod(m, kt, b, int32(-2147483643), D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	f5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f5 {
		goto a5
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f6
	if f6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	f7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f7 {
		goto a6
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f8
	if f8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gb {
		goto a8
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gc
	if gc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a8:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	if au == bC {
		ab = bC
		ac = bC
		a6 = d
		a7 = e
		a8 = f
		bI = bB
		goto k
	}
	gd = Fn4258(m, l0, au, b+76)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a9:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	if gd == 1 {
		goto bC
	}
	if gd != 0 {
		a1 = gg
		a2 = d
		a3 = e
		a4 = f
		a5 = bB
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gh = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gh {
		goto ba
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gi
	if gi != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a0 = ca
	bD = d
	bE = e
	bF = f
	goto ap
bA:
	Fn4102(m, cH)
	a = m.M
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	Fn4102(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn4102(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	kN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4259(m, l1, kN, kO, kP)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	goto z
by:
	kI = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	cK = kI
	goto bz
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hb + 1
cN:
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	hd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hd {
		goto bb
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = he
	if he != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bb:
	hf = b
	aH = bN
	a9 = bO
	hg = 2
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	hm = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[8])))
	cQ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[13])))
	kW = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cQ, kW)
	a = m.M
	if ba == cP {
		goto cP
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hn {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hn + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	F = ba
	goto ad
cP:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto bc
	}
	kX = m.G8
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, ho, kY)
	a = m.M
	if kZ != 0 {
		goto cR
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp
	g = l1
	h = hp
	i = 45
	goto a
bc:
	cR = Fn4121(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	if cR != 0 {
		F = cR
		goto ad
	}
	goto ae
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
bs:
	k3 = m.Env.PyObject_GetAttr(m, cS, hq)
	a = m.M
	aI = k3
	goto bt
bu:
	k4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k5 = m.G32
	if k4 == k5 {
		goto cS
	}
	aJ = 0
	bb = F
	hx = b + 4
	hy = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = Fn4114(m, bb, hx, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	if aJ == 0 {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hB {
		goto bd
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hC
	if hC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bd:
	hD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hD {
		goto be
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE
	if hE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	if aK == cT {
		g = l1
		h = cT
		i = hs
		goto a
	}
	hF = Fn4258(m, l0, aK, b+76)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hG {
		goto bf
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	if hH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bf:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	if hF == 1 {
		goto cU
	}
	if hF == 0 {
		goto cV
	}
	bc = l1
	G = hI
	bd = 45
	goto g
cS:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ht {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ht + 1
cW:
	hu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hu {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hu + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hv {
		goto bg
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	if hw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	aJ = bP
	bb = bQ
	hx = b
	hy = 2
	goto cT
cV:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bS = k6
	goto s
cU:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hJ {
		goto ab
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hK
	if hK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	be = b
	goto i
bo:
	hM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hM {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM + 1
cY:
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hN {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hN + 1
cZ:
	k9 = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hO = k9
	bT = la
	hP = cW
	hQ = ae
	goto bp
br:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[14])))
	hY = m.Env.X_PyObject_GC_New(m, le)
	a = m.M
	if hY != 0 {
		b1 = hY
		goto ac
	}
	cX = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hZ {
		aM = b
		aN = cX
		goto f
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h0
	if h0 != 0 {
		aM = b
		aN = cX
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aM = b
	aN = cX
	goto f
}
func Fn7899(m *base.Module) int32 {
	a := m.M
	var cA, b, aP, c, Y, cB, cC, cD, cE, cF, aQ, Z, cG, cH, cI, cJ int32
	var cK, aR, aa, cL, cM, cN, cO, cP, aS, ab, cQ, cR, cS, cT, cU, aT int32
	var ac, cV, cW, cX, cY, cZ, aU, ad, c0, c1, c2, c3, c4, aV, ae, c5 int32
	var c6, c7, c8, c9, aW, w, da, db, dc, dd, de, df, dg, dh, aX, aY int32
	var aH, di, dj, dk, aZ, a0, aI, dl, dm, dn, a1, af, do, dp, dq, dr int32
	var ds, a2, D, dt, du, dv, dw, dx, dy, a3, B, dz, dA, dB, dC, dD int32
	var dE, dF, a4, h, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, a5, a6, aJ, dT, dU, dV, a7, a8, aK, dW, dX, dY, a9, as, dZ int32
	var d0, d1, d2, ba, at, d3, d4, d5, d6, bb, ag, d7, d8, d9, ea, eb int32
	var bc, au, ec, ed, ee, ef, bd, av, eg, eh, ei, ej, be, E, ek, el int32
	var em, en, eo, ep, bf, ah, eq, bg, er, es, et, bh, o, eu, ev, ew int32
	var ex, ey, ez, eA, bi, ai, eB, eC, eD, eE, eF, bj, C, eG, eH, eI int32
	var eJ, eK, eL, eM, bk, p, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bl int32
	var F, eW, eX, eY, eZ, e0, e1, bm, G, e2, e3, e4, e5, e6, e7, bn int32
	var H, e8, e9, fa, fb, fc, fd, bo, I, fe, ff, fg, fh, fi, fj, bp int32
	var J, fk, fl, fm, fn, fo, fp, bq, K, fq, fr, fs, ft, fu, fv, br int32
	var L, fw, fx, fy, fz, fA, fB, bs, N, fC, fD, fE, fF, fG, fH, bt int32
	var O, fI, fJ, fK, fL, fM, fN, bu, P, fO, fP, fQ, fR, fS, fT, bv int32
	var Q, fU, fV, fW, fX, fY, fZ, bw, R, f0, f1, f2, f3, f4, f5, bx int32
	var S, f6, f7, f8, f9, ga, gb, by, q, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, bz, aj, gl, gm, gn, gp, gq, bA, r, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, bB, T, gA, gB, gC, gD, gE, gF, bC, aw, gG, gH int32
	var gI, gJ, bD, ax, gK, gL, gM, gN, bE, ay, gO, gP, gQ, gR, bF, k int32
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, bG, e, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, bH, s, hi, hj int32
	var hk, hl, hm, bI, hn, ho, hp, bJ, x, hq, hr, hs, ht, hu, hv, hw int32
	var hx, bK, U, hy, hz, hA, hB, hC, hD, bL, az, hE, hF, hG, hH, bM int32
	var l, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, bN, ak, hT, bO int32
	var hU, hV, hW, bP, t, hX, hY, hZ, h0, h1, h2, h3, h4, h5, bQ, aA int32
	var h6, h7, h8, h9, bR, aB, ia, ib, ic, id, bS, al, ie, ig, ih, ii int32
	var ij, bT, i, ik, il, im, in, io, ip, iq, ir, is, it, bU, iu, iv int32
	var iw, bV, y, ix, iy, iz, iA, bW, iB, iC, iD, bX, d, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, aL int32
	var bY, bZ, iW, iX, iY, b0, aC, iZ, i0, i1, i2, b1, n, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, b2, f, jd, je, jf, aM, jg, jh, ji int32
	var jj, jk, jl, jm, b3, jn, jo, jp, b4, g, jq, jr, js, b5, b6, jt int32
	var ju, jv, jw, b7, jx, jy, jz, jA, b8, z, jB, jC, jD, jE, jF, jG int32
	var jH, jI, b9, j, jJ, jK, jL, jM, jN, ca, cb, cc, cd, jO, jP, jQ int32
	var jR, ce, am, jS, jT, jU, jV, jW, cf, V, jX, jY, jZ, j0, j1, j2 int32
	var cg, W, j3, j4, j5, j6, j7, j8, ch, aD, j9, ka, kb, kc, ci, an int32
	var kd, ke, kf, kg, kh, cj, A, ki, kj, kk, kl, km, kn, ko, kp, ck int32
	var ao, kq, kr, ks, kt, ku, cl, u, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, cm, ap, kE, kF, kG, kH, kI, cn, aE, kJ, kK, kL, kM, co, aF int32
	var kN, kO, kP, kQ, cp, aq, kR, kS, kT, kU, kV, cq, X, kW, kX, kY int32
	var kZ, k0, k1, cr, v, k2, k3, k4, k5, k6, k7, k8, k9, la, cs, ar int32
	var lb, ct, lc, ld, le, cu, cv, cw, aN, cx, aO, cy, cz, aG int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	var lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l0 int64
	var l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int64
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int64
	var mx, my, mz, mA, mB, mC, mD int64
	cA = m.G0
	b = cA - 784
	m.G0 = b
	aP = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aG = aP
		goto b
	}
	Y = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cC
	lf = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lf
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	cF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	aQ = Fn7936(m, b+664, b+672, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21]))) = aQ
	if aQ == 0 {
		goto a
	}
	Z = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cH
	lg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lg
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18])))
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	aR = Fn7936(m, b+656, b+672, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[26]))) = aR
	if aR == 0 {
		goto a
	}
	aa = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cM
	lh = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lh
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[28])))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	aS = Fn7936(m, b+648, b+672, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29]))) = aS
	if aS == 0 {
		goto a
	}
	ab = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cR
	li = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = li
	cS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[18])))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[32])))
	aT = Fn7936(m, b+640, b+672, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[33]))) = aT
	if aT == 0 {
		goto a
	}
	ac = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cW
	lj = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lj
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	aU = Fn7936(m, b+632, b+672, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[36]))) = aU
	if aU == 0 {
		goto a
	}
	ad = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c1
	lk = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lk
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[18])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[32])))
	aV = Fn7936(m, b+624, b+672, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[39]))) = aV
	if aV == 0 {
		goto a
	}
	ae = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c6
	ll = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ll
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[18])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	aW = Fn7936(m, b+616, b+672, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45]))) = aW
	if aW == 0 {
		goto a
	}
	w = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = de
	lm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lm
	df = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	aX = Fn7936(m, b+608, b+672, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54]))) = aX
	if aX == 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = aY
	aH = m.G1
	ln = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ln
	di = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[18])))
	dj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[56])))
	dk = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[57])))
	aZ = Fn7936(m, b+600, b+672, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[58]))) = aZ
	if aZ == aY {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a0
	aI = m.G1
	lo = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lo
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[18])))
	dm = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[56])))
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[57])))
	a1 = Fn7936(m, b+592, b+672, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[60]))) = a1
	if a1 == a0 {
		goto a
	}
	af = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dp
	lp = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lp
	dq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	ds = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[65])))
	a2 = Fn7936(m, b+584, b+672, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dv
	lq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lq
	dw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	a3 = Fn7936(m, b+576, b+672, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71]))) = a3
	if a3 == 0 {
		goto a
	}
	B = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dC
	lr = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lr
	dD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	a4 = Fn7936(m, b+568, b+672, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75]))) = a4
	if a4 == 0 {
		goto a
	}
	h = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dP
	ls = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lt
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	a5 = Fn7936(m, b+560, b+672, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a6
	aJ = m.G1
	lu = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lu
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[18])))
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[87])))
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[88])))
	a7 = Fn7936(m, b+552, b+672, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[89]))) = a7
	if a7 == a6 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a8
	aK = m.G1
	lv = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lv
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[18])))
	dX = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[91])))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[92])))
	a9 = Fn7936(m, b+544, b+672, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[93]))) = a9
	if a9 == a8 {
		goto a
	}
	as = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dZ
	lw = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lw
	d0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[18])))
	d1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[96])))
	ba = Fn7936(m, b+536, b+672, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[97]))) = ba
	if ba == 0 {
		goto a
	}
	at = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d3
	lx = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lx
	d4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	d5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[100])))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[101])))
	bb = Fn7936(m, b+528, b+672, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[102]))) = bb
	if bb == 0 {
		goto a
	}
	ag = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = d8
	ly = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ly
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	ea = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	bc = Fn7936(m, b+520, b+672, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ec
	lz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lz
	ed = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[18])))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[43])))
	ef = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[109])))
	bd = Fn7936(m, b+512, b+672, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[110]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eg
	lA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lA
	eh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
	ei = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[56])))
	ej = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[113])))
	be = Fn7936(m, b+504, b+672, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[114]))) = be
	if be == 0 {
		goto a
	}
	E = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = em
	lB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lB
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119])))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	bf = Fn7936(m, b+496, b+672, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121]))) = bf
	if bf == 0 {
		goto a
	}
	ah = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eq
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bg
	lC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lC
	er = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	es = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123])))
	et = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[124])))
	bh = Fn7936(m, b+488, b+672, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[125]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ex
	lD = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_rotl(lF, int64(32))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	bi = Fn7936(m, b+480, b+672, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133]))) = bi
	if bi == 0 {
		goto a
	}
	ai = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eC
	lG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lG
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[136])))
	bj = Fn7936(m, b+472, b+672, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[137]))) = bj
	if bj == 0 {
		goto a
	}
	C = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eJ
	lH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lH
	eK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	eL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	eM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	bk = Fn7936(m, b+464, b+672, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143]))) = bk
	if bk == 0 {
		goto a
	}
	p = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eS
	lI = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lI
	eT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	eU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	eV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	bl = Fn7936(m, b+456, b+672, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152]))) = bl
	if bl == 0 {
		goto a
	}
	F = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eY
	lJ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lJ
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	bm = Fn7936(m, b+448, b+672, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[156]))) = bm
	if bm == 0 {
		goto a
	}
	G = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = e4
	lK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lK
	e5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160])))
	bn = Fn7936(m, b+440, b+672, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[161]))) = bn
	if bn == 0 {
		goto a
	}
	H = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fa
	lL = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lL
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[163])))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[164])))
	bo = Fn7936(m, b+432, b+672, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[165]))) = bo
	if bo == 0 {
		goto a
	}
	I = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fg
	lM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lM
	fh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[167])))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[168])))
	bp = Fn7936(m, b+424, b+672, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[169]))) = bp
	if bp == 0 {
		goto a
	}
	J = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fm
	lN = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lN
	fn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[171])))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[172])))
	bq = Fn7936(m, b+416, b+672, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173]))) = bq
	if bq == 0 {
		goto a
	}
	K = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fs
	lO = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lO
	ft = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	fu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[175])))
	fv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176])))
	br = Fn7936(m, b+408, b+672, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177]))) = br
	if br == 0 {
		goto a
	}
	L = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fy
	lP = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lP
	fz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[179])))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[168])))
	bs = Fn7936(m, b+400, b+672, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[180]))) = bs
	if bs == 0 {
		goto a
	}
	N = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fE
	lQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lQ
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[182])))
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[160])))
	bt = Fn7936(m, b+392, b+672, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[183]))) = bt
	if bt == 0 {
		goto a
	}
	O = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fK
	lR = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lR
	fL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	fM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[185])))
	fN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164])))
	bu = Fn7936(m, b+384, b+672, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186]))) = bu
	if bu == 0 {
		goto a
	}
	P = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fQ
	lS = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lS
	fR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[18])))
	fS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[188])))
	fT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	bv = Fn7936(m, b+376, b+672, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[189]))) = bv
	if bv == 0 {
		goto a
	}
	Q = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fW
	lT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lT
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[191])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
	bw = Fn7936(m, b+368, b+672, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[192]))) = bw
	if bw == 0 {
		goto a
	}
	R = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f2
	lU = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lU
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[194])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[176])))
	bx = Fn7936(m, b+360, b+672, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[195]))) = bx
	if bx == 0 {
		goto a
	}
	S = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f8
	lV = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lV
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[197])))
	gb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[168])))
	by = Fn7936(m, b+352, b+672, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[198]))) = by
	if by == 0 {
		goto a
	}
	q = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gh
	lW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lW
	gi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	gk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	bz = Fn7936(m, b+344, b+672, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207]))) = bz
	if bz == 0 {
		goto a
	}
	aj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gm
	lX = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lX
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[18])))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[211])))
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[212])))
	bA = Fn7936(m, b+336, b+672, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[213]))) = bA
	if bA == 0 {
		goto a
	}
	r = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gw
	lY = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lY
	gx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	bB = Fn7936(m, b+328, b+672, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gC
	lZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lZ
	gD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	gE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[224])))
	gF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[225])))
	bC = Fn7936(m, b+320, b+672, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[226]))) = bC
	if bC == 0 {
		goto a
	}
	aw = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gG
	l0 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l0
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[18])))
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[228])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[229])))
	bD = Fn7936(m, b+312, b+672, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[230]))) = bD
	if bD == 0 {
		goto a
	}
	ax = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gK
	l1 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l1
	gL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[18])))
	gM = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[232])))
	gN = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[233])))
	bE = Fn7936(m, b+304, b+672, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[234]))) = bE
	if bE == 0 {
		goto a
	}
	ay = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gO
	l2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l2
	gP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[18])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[236])))
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[233])))
	bF = Fn7936(m, b+296, b+672, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[237]))) = bF
	if bF == 0 {
		goto a
	}
	k = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[245])))
	l3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l3
	bG = Fn7936(m, b+288, b+672, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[247]))) = bG
	if bG == 0 {
		goto a
	}
	e = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = he
	l4 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l4
	hf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	bH = Fn7936(m, b+280, b+672, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254]))) = bH
	if bH == 0 {
		goto a
	}
	s = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hm
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bI
	l5 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l5
	hn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	ho = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[258])))
	hp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[259])))
	bJ = Fn7936(m, b+272, b+672, hn, ho, hp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[260]))) = bJ
	if bJ == 0 {
		goto a
	}
	x = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hu
	l6 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l6
	hv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	hw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[262])))
	hx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[263])))
	bK = Fn7936(m, b+264, b+672, hv, hw, hx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[264]))) = bK
	if bK == 0 {
		goto a
	}
	U = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hA
	l7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l7
	hB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	hC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[267])))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[268])))
	bL = Fn7936(m, b+256, b+672, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[269]))) = bL
	if bL == 0 {
		goto a
	}
	az = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hE
	l8 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l8
	hF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
	hG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[236])))
	hH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[271])))
	bM = Fn7936(m, b+248, b+672, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[272]))) = bM
	if bM == 0 {
		goto a
	}
	l = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	hR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	hS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276])))
	l9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l9
	bN = Fn7936(m, b+240, b+672, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278]))) = bN
	if bN == 0 {
		goto a
	}
	ak = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hT
	bO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bO
	ma = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ma
	hU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[18])))
	hV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[280])))
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[281])))
	bP = Fn7936(m, b+232, b+672, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[282]))) = bP
	if bP == 0 {
		goto a
	}
	t = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = h2
	mb = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mb
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[267])))
	h5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286])))
	bQ = Fn7936(m, b+224, b+672, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287]))) = bQ
	if bQ == 0 {
		goto a
	}
	aA = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = h6
	mc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mc
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[18])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[289])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[290])))
	bR = Fn7936(m, b+216, b+672, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[291]))) = bR
	if bR == 0 {
		goto a
	}
	aB = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ia
	md = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = md
	ib = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	ic = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[293])))
	id = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[294])))
	bS = Fn7936(m, b+208, b+672, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[295]))) = bS
	if bS == 0 {
		goto a
	}
	al = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ig
	me = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = me
	ih = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[18])))
	ii = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[298])))
	ij = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[299])))
	bT = Fn7936(m, b+200, b+672, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[300]))) = bT
	if bT == 0 {
		goto a
	}
	i = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = il
	im = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = im
	in = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = in
	io = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = is
	it = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = it
	bU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = bU
	mf = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mf
	iu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	iv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	iw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[310])))
	bV = Fn7936(m, b+192, b+672, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311]))) = bV
	if bV == 0 {
		goto a
	}
	y = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iA
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bW
	mg = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mg
	iB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	iC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[314])))
	iD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[315])))
	bX = Fn7936(m, b+184, b+672, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[316]))) = bX
	if bX == 0 {
		goto a
	}
	d = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = iV
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = aL
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = bZ
	iW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	mh = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mh
	b0 = Fn7936(m, b+176, b+672, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334]))) = b0
	if b0 == 0 {
		goto a
	}
	aC = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iZ
	mi = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mi
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[324])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[336])))
	b1 = Fn7936(m, b+168, b+672, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[337]))) = b1
	if b1 == 0 {
		goto a
	}
	n = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	jb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[344])))
	jc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[345])))
	mj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mj
	b2 = Fn7936(m, b+160, b+672, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[347]))) = b2
	if b2 == 0 {
		goto a
	}
	f = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jf
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aM
	jg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = aM
	jl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jm
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = b3
	mk = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mk
	jn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	jo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
	jp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[359])))
	b4 = Fn7936(m, b+152, b+672, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[360]))) = b4
	if b4 == 0 {
		goto a
	}
	g = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = js
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b6
	jt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jw
	ml = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = ml
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b7
	jx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = jx
	mm = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mm
	jy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	jz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[369])))
	jA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	b8 = Fn7936(m, b+144, b+672, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[371]))) = b8
	if b8 == 0 {
		goto a
	}
	z = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jF
	mn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mn
	jG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	jH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[376])))
	jI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[377])))
	b9 = Fn7936(m, b+136, b+672, jG, jH, jI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[378]))) = b9
	if b9 == 0 {
		goto a
	}
	j = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jN
	ca = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = cd
	jO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = jO
	mo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mo
	jP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	jQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[384])))
	jR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[385])))
	ce = Fn7936(m, b+128, b+672, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[386]))) = ce
	if ce == 0 {
		goto a
	}
	am = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jT
	mp = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mp
	jU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[18])))
	jV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	jW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[388])))
	cf = Fn7936(m, b+120, b+672, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[389]))) = cf
	if cf == 0 {
		goto a
	}
	V = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jZ
	mq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mq
	j0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[18])))
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[131])))
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[392])))
	cg = Fn7936(m, b+112, b+672, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[393]))) = cg
	if cg == 0 {
		goto a
	}
	W = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = j5
	mr = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mr
	j6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	j7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[267])))
	j8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[395])))
	ch = Fn7936(m, b+104, b+672, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[396]))) = ch
	if ch == 0 {
		goto a
	}
	aD = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j9
	ms = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ms
	ka = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[18])))
	kb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[289])))
	kc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[290])))
	ci = Fn7936(m, b+96, b+672, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[398]))) = ci
	if ci == 0 {
		goto a
	}
	an = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ke
	mt = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mt
	kf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[18])))
	kg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[232])))
	kh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[401])))
	cj = Fn7936(m, b+88, b+672, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[402]))) = cj
	if cj == 0 {
		goto a
	}
	A = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = km
	mu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mu
	kn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	kp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[405])))
	ck = Fn7936(m, b+80, b+672, kn, ko, kp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[406]))) = ck
	if ck == 0 {
		goto a
	}
	ao = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kr
	mv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mv
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[18])))
	kt = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[232])))
	ku = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[408])))
	cl = Fn7936(m, b+72, b+672, ks, kt, ku, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[409]))) = cl
	if cl == 0 {
		goto a
	}
	u = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kA
	mw = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mw
	kB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	kC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	kD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[412])))
	cm = Fn7936(m, b+64, b+672, kB, kC, kD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[413]))) = cm
	if cm == 0 {
		goto a
	}
	ap = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kF
	mx = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mx
	kG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	kH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[415])))
	kI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[416])))
	cn = Fn7936(m, b+56, b+672, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[417]))) = cn
	if cn == 0 {
		goto a
	}
	aE = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kJ
	my = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = my
	kK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[18])))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[419])))
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[420])))
	co = Fn7936(m, b+48, b+672, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[421]))) = co
	if co == 0 {
		goto a
	}
	aF = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kN
	mz = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mz
	kO = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[18])))
	kP = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[131])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[420])))
	cp = Fn7936(m, b+40, b+672, kO, kP, kQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[423]))) = cp
	if cp == 0 {
		goto a
	}
	aq = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kS
	mA = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mA
	kT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[18])))
	kU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	kV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[425])))
	cq = Fn7936(m, b+32, b+672, kT, kU, kV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[426]))) = cq
	if cq == 0 {
		goto a
	}
	X = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kY
	mB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mB
	kZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	k0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[429])))
	k1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[430])))
	cr = Fn7936(m, b+24, b+672, kZ, k0, k1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[431]))) = cr
	if cr == 0 {
		goto a
	}
	v = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = k7
	mC = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mC
	k8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	k9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[267])))
	la = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[436])))
	cs = Fn7936(m, b+16, b+672, k8, k9, la, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[437]))) = cs
	if cs == 0 {
		goto a
	}
	ar = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lb
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ct
	mD = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mD
	lc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[18])))
	ld = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[440])))
	le = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[441])))
	cu = Fn7936(m, b+8, b+672, lc, ld, le, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[442]))) = cu
	if cu == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		aG = 0
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	aN = 0
	if cw == aN {
		cz = aN
		goto c
	}
	aG = aN
b:
	m.G0 = b + 784
	return aG
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = cz
	goto b
a:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		aG = aP
		goto b
	}
	aO = -1
	cy = cx + aO
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		aG = aO
		goto b
	}
	cz = aO
	goto c
}
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bo, jf, b, c, jg, jh, dh, ji, jj, jk, di, jl, b4, jm, aJ, dj int32
	var dk, jn, jo, jp, dl, dm, dn, jq, jr, js, jt, A, ju, do, jv, dp int32
	var jw, jx, n, dq, dr, ds, jy, jz, jA, i, dt, b5, du, dv, dw, dx int32
	var jB, jC, dy, dz, bp, dA, jD, dB, b6, dC, dD, aK, jE, jF, jG, jH int32
	var b7, dE, dF, dG, jI, jJ, jK, bq, dH, b8, dI, dJ, b9, dK, aL, aM int32
	var dL, dM, j, dN, dO, jL, ca, Q, aN, dP, jM, jN, dQ, dR, dS, dT int32
	var dU, aO, al, dV, jO, cb, jP, aP, dW, dX, jQ, jR, jS, dY, B, jT int32
	var jU, cc, cd, dZ, d0, d1, d2, am, aQ, d3, d4, jV, r, d5, d6, d7 int32
	var d8, jW, jX, jY, jZ, d9, ea, eb, ec, ed, j0, j1, aR, j2, j3, j4 int32
	var j5, ee, aS, j6, j7, j8, j9, ef, eg, aT, ka, kb, kc, kd, eh, ce int32
	var ke, kf, ei, kg, kh, R, ki, kj, cf, cg, ej, ek, el, em, ch, aU int32
	var en, eo, kk, s, ep, eq, kl, km, kn, ko, er, es, et, eu, ev, kp int32
	var kq, S, kr, ks, ci, cj, ew, ex, ey, ez, an, aV, eA, eB, kt, ku int32
	var kv, kw, kx, ky, kz, af, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ck int32
	var cl, eL, kA, eM, kB, eN, eO, eP, kC, kD, T, kE, kF, cm, cn, eQ int32
	var eR, eS, eT, co, aW, eU, eV, kG, t, eW, eX, kH, kI, kJ, kK, eY int32
	var eZ, e0, e1, e2, aX, kL, kM, kN, kO, e3, kP, kQ, e4, e5, e6, kR int32
	var kS, U, kT, kU, cp, cq, e7, e8, e9, fa, cr, aY, fb, fc, kV, u int32
	var fd, fe, kW, kX, kY, kZ, ff, fg, fh, fi, fj, k0, k1, fk, k2, k3 int32
	var fl, cs, aZ, fm, k4, k5, fn, fo, br, k6, fp, fq, fr, fs, ft, fu int32
	var h, fv, fw, bs, fx, ct, V, bt, ao, k, k7, k8, fy, k9, cu, fz int32
	var cv, fA, cw, fB, cx, fC, fD, cy, cz, fE, fF, cA, fG, la, o, fH int32
	var lb, cB, lc, a0, fI, fJ, ld, le, lf, fK, lg, lh, li, fL, C, lj int32
	var lk, a1, a2, fM, fN, cC, cD, fO, fP, bu, W, ag, bv, ll, lm, ap int32
	var fQ, fR, fS, fT, a3, ln, lo, a4, a5, fU, fV, cE, cF, fW, fX, bw int32
	var D, X, bx, lp, lq, lr, ls, lt, ah, fY, l, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, lu, lv, f8, f9, ga, gb, by, gc, lw, gd, lx, cG int32
	var ge, gf, gg, gh, Y, Z, bz, ly, lz, gi, lA, cH, gj, cI, gk, cJ int32
	var gl, cK, gm, gn, lB, lC, lD, ai, bA, bB, gp, gq, gr, gs, gt, gu int32
	var lE, gv, aq, gw, gx, gy, bC, gz, gA, gB, lF, cL, lG, a6, gC, gD int32
	var lH, lI, lJ, gE, E, lK, gF, lL, gG, lM, lN, p, gH, gI, gJ, gK int32
	var lO, lP, lQ, lR, gL, gM, gN, cM, gO, gP, gQ, bD, gR, gS, cN, cO int32
	var cP, gT, gU, lS, lT, aa, lU, lV, cQ, cR, gV, gW, gX, gY, gZ, cS int32
	var a7, g0, lW, v, g1, g2, lX, lY, lZ, l3, g3, g4, g5, g6, g7, g8 int32
	var l4, l5, ab, l6, l7, cT, cU, g9, ha, hb, hc, bE, ar, hd, he, l8 int32
	var l9, ma, mb, mc, md, aj, hf, a8, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, cV, hq, hr, hs, me, mf, ac, mg, mh, cW, cX, ht, hu, hv int32
	var hw, as, bF, hx, hy, mi, mj, mk, ml, mm, mn, ak, hz, a9, hA, hB int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, cY, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, mo, hT, mp, mq, hU, ba, mr, ms, mt, mu, hV, hW, mv, mw int32
	var F, mx, my, ad, mz, mA, cZ, c0, hX, hY, hZ, h0, h1, bb, c1, h2 int32
	var mB, mC, bc, h3, h4, mD, mE, c2, c3, h5, h6, h7, h8, bd, c4, h9 int32
	var ia, mF, w, ib, ic, id, ie, mG, mH, mI, mJ, ig, ih, mK, mL, x int32
	var ii, mM, mN, ae, mO, mP, c5, c6, ij, ik, il, im, c7, in, be, io int32
	var mQ, mR, bf, ip, iq, mS, mT, c8, c9, ir, is, it, iu, iv, da, bg int32
	var iw, mU, y, ix, iy, iz, iA, mV, mW, mX, mY, iB, iC, G, H, I int32
	var at, au, av, aw, iD, iE, iF, iG, iH, bG, bH, bI, bJ, bK, bL, iI int32
	var iJ, iK, db, iL, mZ, iM, dc, dd, iN, iO, iP, iQ, de, iR, m0, iS int32
	var bM, iT, iU, m1, iV, iW, df, iX, iY, iZ, i0, i1, m2, i2, i3, m3 int32
	var m4, m5, bN, bO, bP, dg, bQ, bR, bS, bT, bU, bV, i4, i5, ax, ay int32
	var az, aA, aB, bh, bi, bj, bk, bl, i6, i7, aC, aD, aE, aF, aG, aH int32
	var aI, bW, bX, bY, bZ, b0, b1, b2, i8, i9, J, K, L, N, O, P int32
	var ja, jb, jc, jd, d, f, e, g, m6, je, q, z, b3, m7, bm, bn int32
	_, _, _ = jH, jK, m5
	bo = 0
	jf = m.G0
	b = jf - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jg {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	case 4:
		goto br
	case 5:
		goto bs
	default:
		bm = b
		bn = bo
	}
i:
	m.G0 = bm + 80
	return bn
o:
	m7 = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	bm = b3
	bn = m7
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	Fn8289(m, q)
	a = m.M
	b3 = z
	goto o
a:
	m6 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if m6 == 0 {
		q = d
		z = e
		goto b
	}
	je = m.G1
	Fn8445(m)
	a = m.M
	Fn8278(m, je+71304, g, je+3209)
	a = m.M
	q = d
	z = e
	goto b
e:
	if P == 0 {
		goto p
	}
	ja = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ja {
		goto p
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jb
	if jb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if L == 0 {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jc {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jd
	if jd != 0 {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = J
	f = K
	e = N
	g = O
	goto a
H:
	i8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i8 {
		J = bW
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		goto e
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i9
	if i9 != 0 {
		J = bW
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	J = bW
	K = bX
	L = bY
	N = bZ
	O = b0
	P = b1
	goto e
g:
	if aI == 0 {
		J = aC
		K = aD
		L = aE
		N = aF
		O = aG
		P = aH
		goto e
	}
	bW = aC
	bX = aD
	bY = aE
	bZ = aF
	b0 = aG
	b1 = aH
	b2 = aI
	goto H
q:
	i6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i6 {
		aC = l0
		aD = l1
		aE = bh
		aF = b
		aG = bj
		aH = bk
		aI = bl
		goto g
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i7
	if i7 != 0 {
		aC = l0
		aD = l1
		aE = bh
		aF = b
		aG = bj
		aH = bk
		aI = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aC = l0
	aD = l1
	aE = bh
	aF = b
	aG = bj
	aH = bk
	aI = bl
	goto g
h:
	if ay == 0 {
		aC = l0
		aD = l1
		aE = ax
		aF = b
		aG = az
		aH = aA
		aI = aB
		goto g
	}
	bh = ax
	bi = ay
	bj = az
	bk = aA
	bl = aB
	goto q
I:
	i4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i4 {
		ax = bQ
		ay = bR
		az = bS
		aA = bT
		aB = bU
		goto h
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i5
	if i5 != 0 {
		ax = bQ
		ay = bR
		az = bS
		aA = bT
		aB = bU
		goto h
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ax = bQ
	ay = bR
	az = bS
	aA = bT
	aB = bU
	goto h
j:
	dg = 0
	bQ = dg
	bR = bN
	bS = bO
	bT = dg
	bU = dg
	bV = bP
	goto I
J:
	iY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iY {
		goto K
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iZ
	if iZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	i0 = 92
	i1 = 0
	m2 = Fn8444(m)
	a = m.M
	if m2 != 0 {
		J = l0
		K = l1
		L = i1
		N = b
		O = i0
		P = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iX
	i2 = m.G1
	if Q != 0 {
		goto bt
	}
	i3 = 26280
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i2 + i3
	m3 = m.G39
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, i2+49410, b+32)
	a = m.M
	J = l0
	K = l1
	L = i1
	N = b
	O = i0
	P = Q
	goto e
L:
	df = 0
	bh = df
	bi = F
	bj = 96
	bk = df
	bl = df
	goto q
k:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < iU {
		goto bv
	}
	m1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1))) = iU + 1
bv:
	if bM == 0 {
		q = l0
		z = b
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iV {
		q = l0
		z = b
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iW
	if iW != 0 {
		q = l0
		z = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	q = l0
	z = b
	goto b
M:
	iP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iP {
		goto N
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iQ
	if iQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if iO == 0 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iR = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < iR {
		iS = de
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = iR + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iS = m0
bw:
	Fn8300(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bm = b
	bn = iS
	goto i
r:
	iN = 0
	bW = l0
	bX = l1
	bY = iN
	bZ = b
	b0 = dc
	b1 = iN
	b2 = dd
	goto H
O:
	iJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iJ {
		goto P
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iK
	if iK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if iI == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iL {
		iM = db
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iL + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iM = mZ
bx:
	Fn8300(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bm = b
	bn = iM
	goto i
s:
	if bL == 0 {
		ax = bG
		ay = bH
		az = bI
		aA = bJ
		aB = bK
		goto h
	}
	bQ = bG
	bR = bH
	bS = bI
	bT = bJ
	bU = bK
	bV = bL
	goto I
Q:
	bG = iD
	bH = 0
	bI = iE
	bJ = iF
	bK = iG
	bL = iH
	goto s
f:
	iD = at
	iE = au
	iF = av
	iG = 0
	iH = aw
	goto Q
c:
	at = G
	au = H
	av = 0
	aw = I
	goto f
R:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mr = m.G33
	if ba == mr {
		goto S
	}
	ms = m.G34
	if ba == ms {
		goto S
	}
	mt = m.G5
	if ba != mt {
		goto by
	}
S:
	mu = m.G33
	hW = base.B2i32(ba == mu)
bz:
	if hW == 0 {
		goto bA
	}
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[443])))
	F = Fn8270(m, mw)
	a = m.M
	if F != 0 {
		goto bB
	}
	d = l0
	f = l1
	e = b
	g = 96
	goto a
T:
	if hT == 0 {
		goto R
	}
	mp = m.G42
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	hU = 0
	Fn8313(m, mq, hU, hU)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 94
	goto a
d:
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		q = l0
		z = b
		goto b
	}
	mo = m.G5
	*(*int32)(unsafe.Add(a, uint32(mo))) = hS + 1
	q = l0
	z = b
	goto b
U:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto d
V:
	ax = 0
	ay = hM
	az = hN
	aA = hO
	aB = hP
	goto h
W:
	if gT == 0 {
		goto X
	}
	gU = 104
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[444])))
	aa = Fn8270(m, lT)
	a = m.M
	if aa == 0 {
		d = l0
		f = l1
		e = b
		g = gU
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lV = m.G32
	if lU == lV {
		goto bC
	}
	gZ = b + 52
	cS = 0
	a7 = aa
	g0 = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	lW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lW
	v = Fn8271(m, a7, gZ, g0)
	a = m.M
	Fn8246(m, cS)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Y:
	if v == 0 {
		d = l0
		f = l1
		e = b
		g = gU
		goto a
	}
	lX = m.G33
	if v == lX {
		goto Z
	}
	lY = m.G34
	if v == lY {
		goto Z
	}
	lZ = m.G5
	if v != lZ {
		goto bE
	}
Z:
	l3 = m.G33
	g5 = base.B2i32(v == l3)
bF:
	g6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g6 {
		goto aa
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g7
	if g7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if g5 == 0 {
		goto X
	}
	g8 = 105
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[445])))
	ab = Fn8270(m, l5)
	a = m.M
	if ab == 0 {
		d = l0
		f = l1
		e = b
		g = g8
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	l7 = m.G32
	if l6 == l7 {
		goto bG
	}
	bE = 0
	ar = ab
	hd = b + 48 | 4
	he = -2147483644
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l9
	md = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[446])))
	if aj == 0 {
		hl = bE
		hm = ar
		goto bI
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hf {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hf + 1
bJ:
	a8 = m.Env.PyObject_Vectorcall(m, ar, hd, he, aj)
	a = m.M
	Fn8246(m, bE)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hg {
		goto ab
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hh
	if hh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	hi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hi {
		goto ac
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hj
	if hj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	if a8 != 0 {
		goto bK
	}
	hk = 0
	hl = hk
	hm = hk
bI:
	aC = l0
	aD = l1
	aE = 0
	aF = b
	aG = 105
	aH = hl
	aI = hm
	goto g
t:
	at = 0
	au = 127
	av = cP
	aw = h
	goto f
u:
	at = 0
	au = 129
	av = cN
	aw = cO
	goto f
ad:
	ct = ft
	V = fu
	bt = fv
	ao = fw
	k = fx
ae:
	switch ct {
	case 0:
		goto bL
	default:
	}
	if bt != 0 {
		goto bM
	}
	Y = V
	Z = ao
	bz = k
bN:
	ly = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lz = m.G22
	gi = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ly != lz {
		goto bO
	}
	if gi <= Z {
		ai = Y
		bA = Z
		bB = bz
		goto l
	}
	lA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(lA+Z<<2)))
	gj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if gj < 1073741824 {
		cJ = cH
		gl = gj
		goto af
	}
	cK = cH
ag:
	gv = cK
	aq = Y
	gw = 0
	gx = Z + 1
	gy = bz
bP:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gv
	if bC == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	gB = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[447])))
	cL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[448])))
	lG = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lF, cL, lG)
	a = m.M
	if a6 == 0 {
		goto bQ
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gC {
		E = a6
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gC + 1
	E = a6
ah:
	lK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[449])))
	lL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gG == 0 {
		goto bR
	}
	lM = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, E, gF)
	a = m.M
	p = lM
bS:
	gH = 129
	if p == 0 {
		at = E
		au = gH
		av = aq
		aw = h
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gI {
		goto ai
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gJ
	if gJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gK + 1
bT:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	gL = 0
	gM = m.Env.PyObject_VectorcallMethod(m, lR, b+48, int32(-2147483645), gL)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gN {
		goto w
	}
	cM = gN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		gP = cM
		goto bU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gO {
		goto w
	}
	gP = gO
bU:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gQ
	if gQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if gM == 0 {
		at = gL
		au = gH
		av = aq
		aw = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gy
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bD == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gR {
		goto x
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS
	if gS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	bm = b
	bn = gM
	goto i
y:
	ju = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[449])))
	jv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if dp == 0 {
		goto bV
	}
	jw = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, A, do)
	a = m.M
	n = jw
bW:
	if n != 0 {
		goto bX
	}
	dc = 92
	dd = A
	goto r
bs:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 == 0 {
		cN = dm
		cO = dn
		goto u
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	js = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ft = 1
	fu = dm
	h = dn
	fv = jq
	fw = jr
	bs = js
	fx = jt
	goto ad
br:
	if l2 != 0 {
		goto d
	}
	d = l0
	f = l1
	e = b
	g = 108
	goto a
bq:
	if l2 != 0 {
		goto d
	}
	d = l0
	f = l1
	e = b
	g = 105
	goto a
bp:
	if l2 != 0 {
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 101
	goto a
bo:
	if l2 != 0 {
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 97
	goto a
bn:
	jh = m.G5
	if l2 == jh {
		goto bY
	}
	dh = 90
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = dh
		goto a
	}
	ji = m.G1
	jj = m.G26
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetString(m, jk, ji+35711)
	a = m.M
	d = l0
	f = l1
	e = b
	g = dh
	goto a
bY:
	di = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[447])))
	b4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[448])))
	jm = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jl, b4, jm)
	a = m.M
	if aJ == 0 {
		goto bZ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dj {
		A = aJ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj + 1
	A = aJ
	goto y
bZ:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto aj
	}
	jn = m.G8
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dk, jo)
	a = m.M
	if jp != 0 {
		goto b0
	}
	d = l0
	f = l1
	e = b
	g = 92
	goto a
aj:
	dl = Fn8285(m, b4)
	a = m.M
	if dl != 0 {
		A = dl
		goto y
	}
	d = l0
	f = l1
	e = b
	g = 92
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bV:
	jx = m.Env.PyObject_GetAttr(m, A, do)
	a = m.M
	n = jx
	goto bW
bX:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ds + 1
b1:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	i = m.Env.PyObject_VectorcallMethod(m, jA, b+48, int32(-2147483646), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto z
	}
	b5 = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		dv = b5
		goto b2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto z
	}
	dv = du
b2:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if i == 0 {
		d = l0
		f = l1
		e = b
		g = 92
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jB = m.G16
	if dx == jB {
		goto b3
	}
	jC = m.G22
	if dx != jC {
		goto b4
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dy != 2 {
		aK = dy
		goto al
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dA {
		dB = dz
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA + 1
	jD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dB = jD
b5:
	b6 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dC <= 1073741823 {
		dJ = dC
		b9 = b6
		dK = bp
		goto am
	}
	aL = b6
	aM = bp
an:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		aO = aL
		al = aM
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM == 0 {
		dS = aL
		dT = aM
		dU = i
		goto ao
	}
	aO = aL
	al = aM
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	dV = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[447])))
	cb = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[452])))
	jP = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cb, jP)
	a = m.M
	if aP == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		B = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dW + 1
	B = aP
ap:
	jT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jU = m.G32
	if jT == jU {
		goto b7
	}
	am = 0
	aQ = B
	d3 = b + 52
	d4 = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	jV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jV
	r = Fn8271(m, aQ, d3, d4)
	a = m.M
	if am == 0 {
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		goto A
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d6
	if d6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d7 {
		goto aq
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	if r != 0 {
		goto b9
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
ao:
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	aO = dS
	al = dT
	goto m
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	jL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	Q = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Q != 0 {
		goto cb
	}
	iX = 0
	goto J
as:
	bN = 0
	bO = 92
	bP = i
	goto j
b4:
	j = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if j != 0 {
		goto ca
	}
	goto as
am:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dJ + 1
	aL = b9
	aM = dK
	goto an
cc:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dH {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dH + 1
cd:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741824 <= dI {
		aL = b8
		aM = bq
		goto an
	}
	dJ = dI
	b9 = b8
	dK = bq
	goto am
al:
	if aK < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jE = m.G1
	jF = m.G39
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+98481, b)
	a = m.M
	goto as
b3:
	dD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dD == 2 {
		goto cc
	}
	aK = dD
	goto al
ce:
	b7 = 0
	dE = 92
	if aK < b7 {
		bN = b7
		bO = dE
		bP = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	dF = m.G1
	if aK == 1 {
		goto cf
	}
	dG = 26280
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF + dG
	jI = m.G39
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, dF+49410, b+16)
	a = m.M
	bN = b7
	bO = dE
	bP = i
	goto j
cf:
	dG = 99017
	goto cg
cb:
	aN = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aN == 0 {
		iX = 1
		goto J
	}
	dP = 0
	jM = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	jN = Fn8441(m, jM, 2)
	a = m.M
	if !(dP <= jN) {
		bh = dP
		bi = aN
		bj = 92
		bk = Q
		bl = j
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		aO = aN
		al = Q
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		aO = aN
		al = Q
		goto m
	}
	dS = aN
	dT = Q
	dU = j
	goto ao
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto at
	}
	jQ = m.G8
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, dX, jR)
	a = m.M
	if jS != 0 {
		goto ch
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
at:
	dY = Fn8285(m, cb)
	a = m.M
	if dY != 0 {
		B = dY
		goto ap
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
b7:
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dZ + 1
ci:
	d0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d0 + 1
cj:
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	am = cd
	aQ = cc
	d3 = b + 48
	d4 = 2
	goto b8
b9:
	jW = m.G33
	if r == jW {
		goto av
	}
	jX = m.G34
	if r == jX {
		goto av
	}
	jY = m.G5
	if r != jY {
		goto ck
	}
av:
	jZ = m.G33
	eb = base.B2i32(r == jZ)
cl:
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	if eb != 0 {
		goto cm
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[453])))
	if j1 == 0 {
		goto R
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j2 = m.G33
	if aR == j2 {
		goto ax
	}
	j3 = m.G34
	if aR == j3 {
		goto ax
	}
	j4 = m.G5
	if aR != j4 {
		goto cn
	}
ax:
	j5 = m.G33
	hT = base.B2i32(aR == j5)
	goto T
ck:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto cl
	}
	G = d9
	H = 93
	I = r
	goto c
cm:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j6 = m.G33
	if aS == j6 {
		goto ay
	}
	j7 = m.G34
	if aS == j7 {
		goto ay
	}
	j8 = m.G5
	if aS != j8 {
		goto co
	}
ay:
	j9 = m.G33
	eg = base.B2i32(aS == j9)
cp:
	if eg != 0 {
		goto cq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ka = m.G33
	if aT == ka {
		goto az
	}
	kb = m.G34
	if aT == kb {
		goto az
	}
	kc = m.G5
	if aT != kc {
		goto cr
	}
az:
	kd = m.G33
	gT = base.B2i32(aT == kd)
	goto W
cn:
	ee = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if 0 <= ee {
		hT = ee
		goto T
	}
	d = l0
	f = l1
	e = b
	g = 94
	goto a
co:
	ef = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if 0 <= ef {
		eg = ef
		goto cp
	}
	d = l0
	f = l1
	e = b
	g = 103
	goto a
cq:
	ce = 114
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ei = Fn8442(m, ke, kf)
	a = m.M
	if ei < 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	if ei == 0 {
		goto aA
	}
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[452])))
	R = Fn8270(m, kh)
	a = m.M
	if R == 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kj = m.G32
	if ki == kj {
		goto cs
	}
	ch = 0
	aU = R
	en = b + 52
	eo = -2147483647
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ch
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kk
	s = Fn8271(m, aU, en, eo)
	a = m.M
	Fn8246(m, ch)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	if s == 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	kl = m.G33
	if s == kl {
		goto aC
	}
	km = m.G34
	if s == km {
		goto aC
	}
	kn = m.G5
	if s != kn {
		goto cu
	}
aC:
	ko = m.G33
	et = base.B2i32(s == ko)
cv:
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	if et == 0 {
		goto aA
	}
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[454])))
	S = Fn8270(m, kq)
	a = m.M
	if S != 0 {
		goto cw
	}
	d = l0
	f = l1
	e = b
	g = 115
	goto a
cr:
	eh = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if 0 <= eh {
		gT = eh
		goto W
	}
	d = l0
	f = l1
	e = b
	g = 104
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eN
	eP = 119
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[452])))
	T = Fn8270(m, kD)
	a = m.M
	if T == 0 {
		d = l0
		f = l1
		e = b
		g = eP
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kF = m.G32
	if kE == kF {
		goto cx
	}
	co = 0
	aW = T
	eU = b + 52
	eV = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG
	t = Fn8271(m, aW, eU, eV)
	a = m.M
	Fn8246(m, co)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		goto aF
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aF:
	if t == 0 {
		d = l0
		f = l1
		e = b
		g = eP
		goto a
	}
	kH = m.G33
	if t == kH {
		goto aG
	}
	kI = m.G34
	if t == kI {
		goto aG
	}
	kJ = m.G5
	if t != kJ {
		goto cz
	}
aG:
	kK = m.G33
	e0 = base.B2i32(t == kK)
cA:
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e1 {
		goto aH
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	if e0 == 0 {
		goto cB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kL = m.G33
	if aX == kL {
		goto aI
	}
	kM = m.G34
	if aX == kM {
		goto aI
	}
	kN = m.G5
	if aX != kN {
		goto cC
	}
aI:
	kO = m.G33
	e5 = base.B2i32(aX == kO)
cD:
	if e5 == 0 {
		goto aJ
	}
	e6 = 120
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[444])))
	U = Fn8270(m, kS)
	a = m.M
	if U == 0 {
		d = l0
		f = l1
		e = b
		g = e6
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kU = m.G32
	if kT == kU {
		goto cE
	}
	cr = 0
	aY = U
	fb = b + 52
	fc = -2147483647
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	kV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kV
	u = Fn8271(m, aY, fb, fc)
	a = m.M
	Fn8246(m, cr)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		goto aK
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aK:
	if u == 0 {
		d = l0
		f = l1
		e = b
		g = e6
		goto a
	}
	kW = m.G33
	if u == kW {
		goto aL
	}
	kX = m.G34
	if u == kX {
		goto aL
	}
	kY = m.G5
	if u != kY {
		goto cG
	}
aL:
	kZ = m.G33
	fh = base.B2i32(u == kZ)
cH:
	fi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	if fh == 0 {
		goto aJ
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[445])))
	fk = Fn8270(m, k1)
	a = m.M
	if fk != 0 {
		cs = fk
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 121
	goto a
aA:
	ck = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ck != 0 {
		goto cI
	}
	d = l0
	f = l1
	e = b
	g = 118
	goto a
cs:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ej {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ej + 1
cJ:
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
cK:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto aN
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	ch = cg
	aU = cf
	en = b + 48
	eo = 2
	goto ct
cu:
	er = 0
	es = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if er <= es {
		et = es
		goto cv
	}
	G = er
	H = 114
	I = s
	goto c
cw:
	kr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ks = m.G32
	if kr == ks {
		goto cL
	}
	an = S
	aV = 0
	eA = b + 48 | 4
	eB = -2147483643
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	kt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kv = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ku
	ky = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kt
	kz = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[446])))
	if af == 0 {
		eJ = an
		eK = aV
		goto cN
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eC + 1
cO:
	eD = m.Env.PyObject_Vectorcall(m, an, eA, eB, af)
	a = m.M
	Fn8246(m, aV)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eE {
		goto aO
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eF
	if eF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eG {
		goto aP
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eH
	if eH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	if eD != 0 {
		eN = eD
		eO = aV
		goto aE
	}
	eI = 0
	eJ = eI
	eK = eI
cN:
	hM = eJ
	hN = 115
	hO = eK
	hP = 0
	goto V
cL:
	ci = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ew {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ew + 1
cP:
	ex = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ex {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ex + 1
cQ:
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aQ
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	an = ci
	aV = cj
	eA = b + 48
	eB = 6
	goto cM
cI:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eL {
		eM = cl
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eL + 1
	kA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eM = kA
cR:
	kB = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(kB))) = eM
	eN = ck
	eO = al
	goto aE
cx:
	cm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eQ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eQ + 1
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eR {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eR + 1
cT:
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	co = cn
	aW = cm
	eU = b + 48
	eV = 2
	goto cy
cz:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eY <= eZ {
		e0 = eZ
		goto cA
	}
	G = eY
	H = 119
	I = t
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cs
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	k4 = m.G22
	if fm == k4 {
		goto cU
	}
	k5 = m.G16
	if fm != k5 {
		goto cV
	}
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		fo = 0
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fn + 1
	fo = 0
cW:
	fq = aZ
	fr = fo
	fs = 0
cX:
	ft = 0
	fu = eO
	h = fq
	fv = bo
	fw = bo
	bs = fr
	fx = fs
	goto ad
cB:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[455])))
	e4 = Fn8270(m, kQ)
	a = m.M
	if e4 != 0 {
		cs = e4
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 125
	goto a
cC:
	e3 = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if 0 <= e3 {
		e5 = e3
		goto cD
	}
	d = l0
	f = l1
	e = b
	g = 120
	goto a
aJ:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[456])))
	fl = Fn8270(m, k3)
	a = m.M
	if fl != 0 {
		cs = fl
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 123
	goto a
cE:
	cp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e7 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e7 + 1
cY:
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e8 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e8 + 1
cZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	cr = cq
	aY = cp
	fb = b + 48
	fc = 2
	goto cF
cG:
	ff = 0
	fg = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ff <= fg {
		fh = fg
		goto cH
	}
	G = ff
	H = 120
	I = u
	goto c
cV:
	br = m.Env.PyObject_GetIter(m, aZ)
	a = m.M
	if br == 0 {
		d = l0
		f = l1
		e = b
		g = 126
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if fp != 0 {
		fq = br
		fr = fp
		fs = -1
		goto cX
	}
	bN = 0
	bO = 126
	bP = br
	goto j
C:
	ct = 0
	V = ai
	ao = bA
	k = bB
	goto ae
n:
	gr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gr {
		goto aT
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gs
	if gs != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < gu {
		q = l0
		z = b
		goto b
	}
	lE = m.G5
	*(*int32)(unsafe.Add(a, uint32(lE))) = gu + 1
	q = l0
	z = b
	goto b
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
l:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto C
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto C
bM:
	gm = m.T0[bt].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if gm != 0 {
		gv = gm
		aq = V
		gw = bt
		gx = ao
		gy = k
		goto bP
	}
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		ai = V
		bA = ao
		bB = k
		goto l
	}
	lB = m.G37
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = Fn8302(m, gn, lC)
	a = m.M
	if lD == 0 {
		cP = V
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ai = V
	bA = ao
	bB = k
	goto l
bL:
	if bs != 0 {
		goto c1
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k8 = m.G22
	fy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k7 != k8 {
		goto c2
	}
	if fy <= k {
		goto n
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(k9+k<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fz < 1073741824 {
		cw = cu
		fB = fz
		goto aU
	}
	cx = cu
aV:
	fD = cx
	cy = k + 1
c3:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fE {
		goto aW
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fF
	if fF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aW:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fG {
		o = cA
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fG + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = la
c4:
	fH = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[447])))
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[457])))
	lc = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, lb, cB, lc)
	a = m.M
	if a0 == 0 {
		goto c5
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fI {
		C = a0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fI + 1
	C = a0
aX:
	lj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lk = m.G32
	if lj == lk {
		goto c6
	}
	bu = -2147483646
	W = 0
	ag = C
	bv = b + 52
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	ll = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lm
	ap = Fn8271(m, ag, bv, bu)
	a = m.M
	if W == 0 {
		goto E
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto E
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fR
	if fR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		goto aY
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT
	if fT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aY:
	a3 = 127
	if ap != 0 {
		goto c7
	}
	at = 0
	au = a3
	av = o
	aw = h
	goto f
c5:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto c8
	}
	lg = m.G8
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, fK, lh)
	a = m.M
	if li == 0 {
		cP = o
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	fL = Fn8285(m, cB)
	a = m.M
	if fL == 0 {
		cP = o
		goto t
	}
	C = fL
	goto aX
c9:
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ == 0 {
		goto n
	}
	ld = m.G37
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn8302(m, fJ, le)
	a = m.M
	if lf != 0 {
		goto c0
	}
	G = 0
	H = 126
	I = h
	goto c
c1:
	fC = m.T0[bs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if fC == 0 {
		goto c9
	}
	fD = fC
	cy = k
	goto c3
aU:
	*(*int32)(unsafe.Add(a, uint32(cw))) = fB + 1
	cx = cw
	goto aV
c2:
	if fy <= k {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+k<<2+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fA {
		cx = cv
		goto aV
	}
	cw = cv
	fB = fA
	goto aU
c6:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fM {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fM + 1
da:
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fN + 1
db:
	cC = 3
	cD = b + 48
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		bu = cC
		W = a2
		ag = a1
		bv = cD
		goto D
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		bu = cC
		W = a2
		ag = a1
		bv = cD
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bu = cC
	W = a2
	ag = a1
	bv = cD
	goto D
c7:
	ln = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lo = m.G32
	if ln == lo {
		goto dc
	}
	bw = -2147483644
	D = 0
	X = o
	bx = b + 48 | 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	lp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ls
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lp
	lt = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[446])))
	if ah != 0 {
		goto dd
	}
	iD = ap
	iE = a3
	iF = X
	iG = D
	iH = h
	goto Q
dc:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU + 1
de:
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV + 1
df:
	cE = 5
	cF = b + 48
	fW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fW {
		bw = cE
		D = a5
		X = a4
		bx = cF
		goto F
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fX
	if fX != 0 {
		bw = cE
		D = a5
		X = a4
		bx = cF
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bw = cE
	D = a5
	X = a4
	bx = cF
	goto F
dd:
	fY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fY + 1
dg:
	l = m.Env.PyObject_Vectorcall(m, X, bx, bw, ah)
	a = m.M
	if D == 0 {
		goto G
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto G
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto aZ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto a1
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	if l == 0 {
		G = 0
		H = a3
		I = h
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lu = m.G22
	if f7 == lu {
		goto dh
	}
	lv = m.G16
	if f7 != lv {
		goto di
	}
dh:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if f8 <= 1073741823 {
		goto dj
	}
	Y = l
	Z = 0
	bz = cy
	goto bN
a2:
	if 1073741823 < cG {
		goto a3
	}
	gh = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	ct = 1
	V = ge
	bt = gf
	ao = gg
	k = cy
	goto ae
di:
	gb = 0
	by = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if by != 0 {
		goto dk
	}
	gc = 0
	bG = gb
	bH = l
	bI = a3
	bJ = gc
	bK = gc
	bL = h
	goto s
dj:
	f9 = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = f9
	ga = 0
	cG = f9
	ge = l
	gf = ga
	gg = ga
	goto a2
dk:
	lw = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lw)+112))
	if gd == 0 {
		bG = gb
		bH = l
		bI = a3
		bJ = by
		bK = 0
		bL = h
		goto s
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = lx
	ge = by
	gf = gd
	gg = -1
	goto a2
af:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gl + 1
	cK = cJ
	goto ag
bO:
	if gi <= Z {
		ai = Y
		bA = Z
		bB = bz
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2+16)))
	gk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gk {
		cK = cI
		goto ag
	}
	cJ = cI
	gl = gk
	goto af
bQ:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto dl
	}
	lH = m.G8
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gD, lI)
	a = m.M
	if lJ == 0 {
		cN = aq
		cO = h
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	gE = Fn8285(m, cL)
	a = m.M
	if gE == 0 {
		cN = aq
		cO = h
		goto u
	}
	E = gE
	goto ah
bR:
	lN = m.Env.PyObject_GetAttr(m, E, gF)
	a = m.M
	p = lN
	goto bS
X:
	hs = 108
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[456])))
	ac = Fn8270(m, mf)
	a = m.M
	if ac == 0 {
		d = l0
		f = l1
		e = b
		g = hs
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mh = m.G32
	if mg == mh {
		goto dm
	}
	as = ac
	bF = 0
	hx = b + 48 | 4
	hy = -2147483644
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	mi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj
	mn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[446])))
	if ak == 0 {
		hF = as
		hG = bF
		goto do
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hz + 1
dp:
	a9 = m.Env.PyObject_Vectorcall(m, as, hx, hy, ak)
	a = m.M
	Fn8246(m, bF)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hA {
		goto a4
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hB
	if hB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a4:
	hC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hC {
		goto a5
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hD
	if hD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	if a9 != 0 {
		goto dq
	}
	hE = 0
	hF = hE
	hG = hE
do:
	hM = hF
	hN = 108
	hO = 0
	hP = hG
	goto V
bC:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gV {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gV + 1
dr:
	gW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gW {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gW + 1
ds:
	gX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gX {
		goto a6
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY
	if gY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	gZ = b + 48
	cS = cR
	a7 = cQ
	g0 = 2
	goto bD
bE:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto bF
	}
	G = g3
	H = 104
	I = v
	goto c
bG:
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < g9 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = g9 + 1
dt:
	ha = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ha {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ha + 1
du:
	hb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	bE = cU
	ar = cT
	hd = b + 48
	he = 5
	goto bH
bK:
	hn = Fn8443(m, l0, a8, b+76)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ho {
		goto a8
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hp
	if hp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a8:
	if hn == 1 {
		goto dv
	}
	if hn != 0 {
		d = l0
		f = l1
		e = b
		g = g8
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hq {
		goto d
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = hr
	if hr != 0 {
		goto d
	}
	hQ = cV
	goto U
dv:
	Fn8300(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	b3 = b
	goto o
dm:
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ht {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ht + 1
dw:
	hu = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hu {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hu + 1
dx:
	hv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hv {
		goto a9
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hw
	if hw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	as = cW
	bF = cX
	hx = b + 48
	hy = 5
	goto dn
dq:
	hH = Fn8443(m, l0, a9, b+76)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hI {
		goto ba
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hJ
	if hJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ba:
	if hH == 1 {
		goto dy
	}
	if hH != 0 {
		d = l0
		f = l1
		e = b
		g = hs
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hK {
		goto d
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hL
	if hL == 0 {
		hQ = cY
		goto U
	}
	goto d
dy:
	Fn8300(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	b3 = b
	goto o
by:
	hV = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if 0 <= hV {
		hW = hV
		goto bz
	}
	d = l0
	f = l1
	e = b
	g = 95
	goto a
bA:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[458])))
	x = Fn8270(m, mL)
	a = m.M
	if x != 0 {
		goto dz
	}
	d = l0
	f = l1
	e = b
	g = 100
	goto a
bB:
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[457])))
	ad = Fn8270(m, my)
	a = m.M
	if ad == 0 {
		goto L
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mA = m.G32
	if mz == mA {
		goto dA
	}
	h1 = b + 52
	bb = ad
	c1 = 0
	h2 = -2147483646
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mC
	bc = Fn8271(m, bb, h1, h2)
	a = m.M
	Fn8246(m, c1)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h3 {
		goto bb
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h4
	if h4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bb:
	if bc == 0 {
		goto L
	}
	mD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mE = m.G32
	if mD == mE {
		goto dC
	}
	bd = F
	c4 = 0
	h9 = b + 52
	ia = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	mF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	w = Fn8271(m, bd, h9, ia)
	a = m.M
	Fn8246(m, c4)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ib {
		goto bc
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ic
	if ic != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	id = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < id {
		goto bd
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ie
	if ie != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bd:
	if w != 0 {
		goto dE
	}
	d = l0
	f = l1
	e = b
	g = 96
	goto a
dA:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hX {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = hX + 1
dF:
	hY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hY {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hY + 1
dG:
	hZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hZ {
		goto be
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h0
	if h0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
be:
	h1 = b + 48
	bb = cZ
	c1 = c0
	h2 = 3
	goto dB
dC:
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h5 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = h5 + 1
dH:
	h6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < h6 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = h6 + 1
dI:
	h7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h7 {
		goto bf
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h8
	if h8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bf:
	bd = c2
	c4 = c3
	h9 = b + 48
	ia = 3
	goto dD
dE:
	mG = m.G33
	if w == mG {
		goto bg
	}
	mH = m.G34
	if w == mH {
		goto bg
	}
	mI = m.G5
	if w != mI {
		goto dJ
	}
bg:
	mJ = m.G33
	iO = base.B2i32(w == mJ)
	goto M
dJ:
	ig = 0
	ih = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if ig <= ih {
		iO = ih
		goto M
	}
	G = ig
	H = 96
	I = w
	goto c
dz:
	ii = 100
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[457])))
	ae = Fn8270(m, mN)
	a = m.M
	if ae == 0 {
		dc = ii
		dd = x
		goto r
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mP = m.G32
	if mO == mP {
		goto dK
	}
	c7 = 0
	in = b + 52
	be = ae
	io = -2147483646
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mR
	bf = Fn8271(m, be, in, io)
	a = m.M
	Fn8246(m, c7)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ip {
		goto bh
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iq
	if iq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bh:
	if bf == 0 {
		dc = ii
		dd = x
		goto r
	}
	mS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mT = m.G32
	if mS == mT {
		goto dM
	}
	iv = b + 52
	da = 0
	bg = x
	iw = -2147483646
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	mU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	y = Fn8271(m, bg, iv, iw)
	a = m.M
	Fn8246(m, da)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	iz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iz {
		goto bj
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iA
	if iA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bj:
	if y != 0 {
		goto dO
	}
	d = l0
	f = l1
	e = b
	g = 100
	goto a
dK:
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ij {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ij + 1
dP:
	ik = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ik {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ik + 1
dQ:
	il = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < il {
		goto bk
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = im
	if im != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	c7 = c6
	in = b + 48
	be = c5
	io = 3
	goto dL
dM:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ir {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ir + 1
dR:
	is = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < is {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = is + 1
dS:
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < it {
		goto bl
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iu
	if iu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bl:
	iv = b + 48
	da = c9
	bg = c8
	iw = 3
	goto dN
dO:
	mV = m.G33
	if y == mV {
		goto bm
	}
	mW = m.G34
	if y == mW {
		goto bm
	}
	mX = m.G5
	if y != mX {
		goto dT
	}
bm:
	mY = m.G33
	iI = base.B2i32(y == mY)
	goto O
dT:
	iB = 0
	iC = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if iB <= iC {
		iI = iC
		goto O
	}
	G = iB
	H = 100
	I = y
	goto c
bt:
	i3 = 99017
	goto bu
}
func Fn9227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, iF, b, iG, b1, b2, dc, b3, iH, iI, Y, bo, iJ, iK, iL, bp int32
	var dd, j, b4, iM, de, iN, df, iO, bq, iP, iQ, iR, dg, dh, iS, k int32
	var b5, di, dj, dk, dl, iT, b6, iU, aM, dm, dn, iV, iW, iX, do, l int32
	var dp, iY, iZ, ao, b7, dq, dr, ds, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var dt, du, i8, ap, aq, dv, dw, i9, ja, ar, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, jb, dG, jc, jd, b8, je, jf, dH, jg, dI, jh, ji, jj int32
	var jk, f, dJ, dK, P, br, aN, dL, as, dM, jl, b9, jm, aO, dN, dO int32
	var jn, jo, jp, dP, ca, aP, dQ, dR, dS, dT, dU, dV, dW, cb, aQ, jq int32
	var jr, Q, js, jt, cc, cd, dX, dY, dZ, d0, d1, aR, ce, d2, ju, jv int32
	var d3, at, d4, d5, au, d6, d7, jw, d8, jx, d9, jy, jz, Z, ea, eb int32
	var jA, jB, ec, ed, ee, cf, av, ef, cg, jC, eg, bs, ch, jD, jE, jF int32
	var eh, ei, jG, jH, aw, ej, ek, el, ci, em, en, jI, cj, aS, jJ, jK int32
	var R, jL, jM, ck, cl, eo, ep, eq, er, es, aT, cm, et, jN, jO, eu int32
	var ax, ev, ew, ay, ex, ey, cn, aU, jP, co, aa, jQ, ez, cp, eA, cq int32
	var eB, jR, ab, o, s, eC, t, eD, jS, eE, jT, jU, jV, jW, aV, jX int32
	var jY, jZ, j0, eF, eG, j1, j2, j3, eH, v, eI, j4, cr, F, eJ, j5 int32
	var eK, w, eL, eM, eN, eO, j6, j7, eP, j8, j9, cs, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, ka, kb, kc, kd, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, ke, bt, ac, S, kf, e8, kg, kh, ki, kj, kk, ct, e9, cu int32
	var fa, kl, fb, cv, fc, km, kn, cw, fd, ad, ko, cx, ae, kp, fe, cy int32
	var ff, cz, fg, kq, af, p, u, fh, x, fi, kr, fj, ks, kt, ku, kv int32
	var aW, kw, kx, ky, kz, fk, fl, kA, kB, kC, fm, y, fn, kD, fo, G int32
	var fp, fq, fr, fs, kE, kF, kG, cA, ft, kH, kI, aX, fu, fv, fw, fx int32
	var fy, fz, fA, kJ, kK, kL, kM, fB, fC, fD, fE, fF, fG, fH, aY, kN int32
	var ag, T, kO, fI, kP, kQ, kR, kS, kT, cB, fJ, cC, fK, kU, fL, cD int32
	var fM, kV, kW, cE, kX, bu, fN, bv, fO, fP, kY, cF, fQ, kZ, k0, aZ int32
	var fR, bw, fS, fT, fU, fV, fW, fX, fY, bx, fZ, f0, f1, f2, by, f3 int32
	var f4, z, f5, bz, f6, f7, f8, f9, a0, ga, gb, gc, bA, gd, ge, gf int32
	var B, C, D, bB, gg, gh, gi, bC, gj, gk, gl, bD, gm, gn, gp, bE int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, c, d, n, e, q, k1 int32
	var gA, k2, k3, k4, k5, k6, cG, k7, k8, k9, la, gB, gC, gD, cH, lb int32
	var lc, a1, gE, gF, gG, gH, bF, ld, le, H, cI, lf, lg, az, a2, gI int32
	var gJ, cJ, cK, gK, gL, a3, ah, bG, bH, gM, aA, gN, gO, cL, bI, gP int32
	var gQ, bJ, lh, cM, ai, li, gR, cN, gS, cO, gT, lj, aB, I, J, gU int32
	var lk, ll, lm, ln, lo, gV, cP, i, gW, gX, lp, lq, gY, gZ, g0, lr int32
	var ls, g1, g2, g3, g4, g5, g6, g7, g8, lt, lu, lv, cQ, g9, ha, lw int32
	var cR, lx, a4, hb, hc, ly, lz, lA, cS, cT, hd, lB, cU, he, lC, cV int32
	var hf, lD, cW, U, lE, lF, aC, aD, hg, hh, cX, cY, hi, hj, V, aj int32
	var bK, bL, hk, aE, hl, hm, hn, ho, hp, cZ, hq, hr, hs, ak, al, bM int32
	var ht, hu, hv, hw, hx, A, E, hy, bN, hz, hA, hB, bO, hC, hD, hE int32
	var hF, lG, am, W, lH, hG, lI, lJ, lK, lL, lM, c0, hH, hI, c1, lN int32
	var hJ, c2, hK, lO, lP, c3, bP, lQ, c4, lR, a5, hL, hM, lS, lT, lU int32
	var hN, K, lV, lW, a6, a7, hO, hP, c5, c6, hQ, hR, X, an, bQ, bR int32
	var hS, a8, hT, hU, hV, hW, bS, c7, hX, hY, r, hZ, bT, h0, h1, h2 int32
	var h3, a9, h4, h5, ba, bb, bc, h6, h7, h8, h9, ia, bd, be, bf, aF int32
	var bg, c8, g, h, c9, ib, ic, id, ie, ig, bU, bV, bW, da, L, N int32
	var O, aG, aH, aI, aJ, aK, bX, ih, ii, bY, ij, ik, il, im, bZ, in int32
	var io, ip, iq, ir, bh, aL, bi, bj, bk, bl, is, it, iu, iv, iw, ix int32
	var iy, iz, b0, iA, iB, iC, bm, bn int32
	var lX, lY, lZ, iD, iE int64
	var l4 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iL, iR, jW, j0, j3, kd, kv, kz, kC, kM, k4, lm, lv
	db = 0
	iF = m.G0
	b = iF - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = db
	iG = m.G1
	lX = *(*int64)(unsafe.Add(a, uint32(iG)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lX
	if l3 == db {
		goto ao
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto d
	}
	if b1 == 0 {
		goto ao
	}
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq + 13818
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq + 99017
	iP = m.G26
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, bq+98397, b+176)
	a = m.M
d:
	iC = m.G1
	Fn9099(m, iC+13793, 305, iC+1117)
	a = m.M
	bm = 0
	bn = b
k:
	m.G0 = bn + 256
	return bm
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	b5 = 0
	di = 306
	if k != 0 {
		goto bb
	}
	dj = 0
	bU = dj
	bV = dj
	bW = b5
s:
	da = 0
	L = bU
	N = bV
	O = b
	aG = da
	aH = bW
	aI = da
	aJ = di
	aK = da
h:
	bX = *(*int32)(unsafe.Add(a, uint32(O)+252))
	if bX == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)+248))
	if bY == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
u:
	if L == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+244))
	if bZ == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	ip = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ip {
		goto x
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iq
	if iq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	ir = m.G1
	Fn9099(m, ir+13793, aJ, ir+1117)
	a = m.M
	bh = 0
	aL = O
	bi = aG
	bj = aH
	bk = aI
	bl = aK
bc:
	if bl == 0 {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < is {
		goto y
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = it
	if it != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
y:
	if bk == 0 {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto z
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	if bi == 0 {
		goto A
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iw {
		goto A
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ix
	if ix != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	if bj == 0 {
		goto B
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iy {
		goto B
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iz
	if iz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)+228))
	if b0 == 0 {
		bm = bh
		bn = aL
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iA {
		bm = bh
		bn = aL
		goto k
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iB
	if iB != 0 {
		bm = bh
		bn = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bm = bh
	bn = aL
	goto k
bd:
	iS = m.Env.PyObject_GetAttr(m, j, de)
	a = m.M
	k = iS
	goto aq
be:
	if Y == 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dh
	if dh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
C:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b4
	iM = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[460])))
	iN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if df == b4 {
		goto bd
	}
	iO = m.T0[df].(func(*base.Module, int32, int32) int32)(m, j, de)
	a = m.M
	k = iO
	goto aq
ao:
	if l2 != 1 {
		goto ba
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dd + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bp
	j = bp
	goto C
ap:
	b3 = 0
	iH = m.G1
	iI = Fn9199(m, l3, l1+l2<<2, b+232, b3, b+228, l2, b1, iH+13818, b3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if iI < b3 {
		goto be
	}
	if l2 != 0 {
		j = Y
		goto C
	}
	if Y != 0 {
		j = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bo + 13818
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bo + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo + 99017
	iJ = m.G26
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bo+98397, b+208)
	a = m.M
	goto d
a9:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dc {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dc + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	goto ap
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dk + 1
bh:
	dl = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[461])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[462])))
	iU = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iT, b6, iU)
	a = m.M
	if aM == 0 {
		goto bi
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		l = aM
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm + 1
	l = aM
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iY = m.G11
	iZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[463])))
	if dp != iY {
		goto bj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if b7&1 == 0 {
		goto bk
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		aq = ao
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq + 1
	aq = ao
as:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aq
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	ar = m.Env.PyObject_VectorcallMethod(m, ja, b+232, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto au
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dD
	if ar != 0 {
		goto bl
	}
	dE = 0
	bU = dE
	bV = dD
	bW = dE
	goto s
ax:
	bU = k
	bV = 0
	bW = b5
	goto s
bi:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bm
	}
	iV = m.G8
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dn, iW)
	a = m.M
	if iX == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	do = Fn9102(m, b6)
	a = m.M
	if do == 0 {
		goto ax
	}
	l = do
	goto ar
i:
	if ap == 0 {
		bU = k
		bV = l
		bW = b5
		goto s
	}
	aq = ap
	goto as
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dr != 0 {
		goto bo
	}
	du = dt
bp:
	i8 = m.Env.PyLong_FromLong(m, du+1)
	a = m.M
	ap = i8
	goto i
bj:
	i5 = m.G12
	if dp != i5 {
		goto bq
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	i6 = m.Env.PyFloat_FromDouble(m, base.F64_add(l4, float64(1)))
	a = m.M
	ap = i6
	goto i
bk:
	dr = b7 & 2
	ds = int32(uint32(b7) >> 3)
	if ds == 1 {
		goto bn
	}
	if ds != 2 {
		goto br
	}
	lY = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	lZ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	iD = lY<<30 | lZ
	if dr != 0 {
		goto bs
	}
	iE = iD
bt:
	i0 = m.Env.PyLong_FromLongLong(m, iE+1)
	a = m.M
	ap = i0
	goto i
br:
	i1 = m.G11
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	ap = i4
	goto i
bs:
	iE = 0 - iD
	goto bt
bq:
	i7 = m.Env.PyNumber_Add(m, l, ao)
	a = m.M
	ap = i7
	goto i
bo:
	du = 0 - dt
	goto bp
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dF = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jb
	dG = b + 236
	jc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[466])))
	jd = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if jc != b8 {
		goto bu
	}
	dH = 24
bv:
	jg = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(jg+dH)))
	if dI == 0 {
		goto ay
	}
	jh = m.G15
	ji = m.T0[dI].(func(*base.Module, int32, int32, int32, int32) int32)(m, jh, dG, -2147483646, 0)
	a = m.M
	f = ji
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = P
	if f == P {
		L = P
		N = P
		O = b
		aG = P
		aH = P
		aI = P
		aJ = di
		aK = P
		goto h
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = br
	aN = 307
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dL == -1 {
		g = br
		h = aN
		goto a
	}
	as = m.Env.PyLong_FromSsize_t(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as == 0 {
		g = br
		h = aN
		goto a
	}
	dM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[461])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[462])))
	jm = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jl, b9, jm)
	a = m.M
	if aO == 0 {
		goto bx
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dN {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dN + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = aO
bz:
	dQ = 0
	dR = Fn9220(m, as, aP)
	a = m.M
	if dR < dQ {
		g = dQ
		h = aN
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dS {
		goto aA
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dT
	if dT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aB:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dW
	if dR == dW {
		goto bA
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cb
	aQ = 308
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[467])))
	Q = Fn9080(m, jr)
	a = m.M
	if Q == cb {
		g = cb
		h = aQ
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jt = m.G32
	if js == jt {
		goto bB
	}
	d1 = b + 236
	aR = Q
	ce = 0
	d2 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ce
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jv
	d3 = 0
	at = Fn9083(m, aR, d1, d2, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = at
	Fn9066(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aC:
	if at == 0 {
		c8 = aQ
		goto D
	}
	au = 0
	Fn9136(m, at, au, au, au)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d6 {
		aF = au
		bg = aQ
		goto l
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d7
	if d7 != 0 {
		aF = au
		bg = aQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aF = au
	bg = aQ
l:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	g = aF
	h = bg
a:
	c9 = 0
	ib = c9
	ic = g
	id = c9
	ie = c9
	ig = h
bD:
	L = ib
	N = ic
	O = b
	aG = id
	aH = ie
	aI = 0
	aJ = ig
	aK = f
	goto h
ay:
	jj = m.G15
	jk = m.Env.PyObject_VectorcallDict(m, jj, dG, int32(-2147483646), int32(0))
	a = m.M
	f = jk
	goto bw
bu:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+85)))
	if je&8 == 0 {
		goto ay
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	dH = jf
	goto bv
bx:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto aD
	}
	jn = m.G8
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dO, jo)
	a = m.M
	if jp != 0 {
		goto bE
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dP
	g = dP
	h = aN
	goto a
aD:
	ca = Fn9102(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ca
	if ca == 0 {
		g = br
		h = aN
		goto a
	}
	aP = ca
	goto bz
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
D:
	g = 0
	h = c8
	goto a
bA:
	jw = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[469])))
	jx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if d9 == 0 {
		goto bF
	}
	jy = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, j, d8)
	a = m.M
	Z = jy
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	ea = 309
	if Z == 0 {
		c8 = ea
		goto D
	}
	eb = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[470])))
	ec = Fn9228(m, Z, jB)
	a = m.M
	if ec < eb {
		g = eb
		h = ea
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ed {
		goto aE
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ee
	if ee != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cf
	if ec == cf {
		goto aF
	}
	av = m.Env.PyObject_Repr(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = av
	ef = 310
	if av == 0 {
		g = cf
		h = ef
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = av
	cg = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jC
	eg = b + 236
	bs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[472])))
	ch = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[466])))
	if ch != jD {
		goto bH
	}
	eh = 24
bI:
	ei = *(*int32)(unsafe.Add(a, uint32(bs+eh)))
	if ei == 0 {
		goto aG
	}
	jG = m.T0[ei].(func(*base.Module, int32, int32, int32, int32) int32)(m, bs, eg, -2147483646, 0)
	a = m.M
	aw = jG
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aw
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = el
	if aw != 0 {
		goto bK
	}
	ci = 0
	ib = ci
	ic = ci
	id = el
	ie = ci
	ig = ef
	goto bD
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dX + 1
bL:
	dY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dY + 1
bM:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	d1 = b + 232
	aR = cc
	ce = cd
	d2 = 2
	goto bC
bF:
	jz = m.Env.PyObject_GetAttr(m, j, d8)
	a = m.M
	Z = jz
	goto bG
aF:
	jI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if jI != 0 {
		goto bN
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cj
	aS = 314
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[473])))
	R = Fn9080(m, jK)
	a = m.M
	if R == cj {
		g = cj
		h = aS
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jM = m.G32
	if jL == jM {
		goto bO
	}
	es = b + 236
	aT = R
	cm = 0
	et = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cm
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jO
	eu = 0
	ax = Fn9083(m, aT, es, et, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn9066(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ev {
		goto aJ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ew
	if ew != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aJ:
	if ax == 0 {
		c8 = aS
		goto D
	}
	ay = 0
	Fn9136(m, ax, ay, ay, ay)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ex {
		aF = ay
		bg = aS
		goto l
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey
	if ey != 0 {
		aF = ay
		bg = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	g = ay
	h = aS
	goto a
aG:
	jH = m.Env.PyObject_VectorcallDict(m, bs, eg, int32(-2147483646), int32(0))
	a = m.M
	aw = jH
	goto bJ
bH:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+85)))
	if jE&8 == 0 {
		goto aG
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	eh = jF
	goto bI
bK:
	em = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < em {
		goto aK
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = en
	if en != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto aF
bN:
	cn = b + 236
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	co = jP
bQ:
	aa = *(*int32)(unsafe.Add(a, uint32(co)))
	if aa == 0 {
		goto bR
	}
	jQ = m.G5
	if aa != jQ {
		goto bS
	}
bR:
	ez = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if ez != 0 {
		co = ez
		goto bQ
	}
	cp = 0
	ab = cp
	o = cp
	s = cp
bT:
	eC = 0
	t = m.Env.PyUnicode_Split(m, f, eC, int32(2))
	a = m.M
	if t == eC {
		goto bU
	}
	eD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jS = m.G22
	if eD == jS {
		goto bV
	}
	eE = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE + 7338
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jT
	jU = m.G26
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, eE+26051, b+160)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e4 {
		goto F
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e5
	if e5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
G:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	ke = m.G39
	bt = 317
	if e7 == e6 {
		z = bt
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ke)))
	if ac == S {
		goto H
	}
	kf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kf)+84))
	if e8&67108864 == 0 {
		goto bW
	}
	kg = Fn9110(m, ac, S)
	a = m.M
	cw = kg
aL:
	if cw == 0 {
		z = bt
		goto c
	}
H:
	fd = m.G1
	Fn9099(m, fd+13793, 317, fd+1117)
	a = m.M
	Fn9200(m, aU, b+248, b+244, b+252)
	a = m.M
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	cx = ko
bX:
	ae = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ae == 0 {
		goto bY
	}
	kp = m.G5
	if ae != kp {
		goto bZ
	}
bY:
	fe = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if fe != 0 {
		cx = fe
		goto bX
	}
	cy = 0
	af = cy
	p = cy
	u = cy
b0:
	fh = 0
	x = m.Env.PyUnicode_Split(m, f, fh, int32(1))
	a = m.M
	if x == fh {
		goto j
	}
	fi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kr = m.G22
	if fi == kr {
		goto b1
	}
	fj = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj + 7338
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ks
	kt = m.G26
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, fj+26051, b+96)
	a = m.M
I:
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto j
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		goto j
	}
	fH = x
b2:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	kN = m.G39
	if aY == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	T = *(*int32)(unsafe.Add(a, uint32(kN)))
	if ag != T {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = 0
	bv = aY
b4:
	fO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fO {
		goto J
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fP
	if fP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	kY = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[475])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fQ {
		aZ = cF
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fQ + 1
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[475])))
	aZ = k0
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = af
	if bw == 0 {
		goto K
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fS {
		goto K
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fT
	if fT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	if p == 0 {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fU {
		goto L
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fV
	if fV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	fW = 0
	if u != 0 {
		goto b6
	}
	B = 0
	C = fW
	D = aZ
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bB == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
M:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gi
	bC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bC == gi {
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
N:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gl
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bD == gl {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
O:
	gp = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = ab
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq
	if bE == gq {
		goto P
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gr {
		goto P
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gs
	if gs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gt {
		goto Q
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gu
	if gu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if s == 0 {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gw
	if gw != 0 {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gx = B
	gy = C
	gz = D
b7:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = b
	d = gx
	n = gy
	e = gz
	q = f
f:
	k1 = m.G5
	if e != k1 {
		goto b8
	}
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA + 49840
	k2 = m.G4
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, gA+98657, c)
	a = m.M
	k5 = m.G5
	bd = 0
	be = k5
	bf = 325
n:
	L = 0
	N = bd
	O = c
	aG = d
	aH = n
	aI = be
	aJ = bf
	aK = q
	goto h
bO:
	ck = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eo {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eo + 1
b9:
	ep = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ep {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ep + 1
ca:
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	es = b + 232
	aT = ck
	cm = cl
	et = 2
	goto bP
bS:
	eA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eB + 1
cc:
	jR = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	o = cq
	s = jR
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto F
bV:
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aV == 3 {
		goto cd
	}
	if aV < 4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	jX = m.G1
	jY = m.G39
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, jX+98481, b+128)
	a = m.M
	goto E
cd:
	eH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		cr = eH
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eI + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cr = j4
cf:
	F = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		eK = cr
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eJ + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eK = j5
cg:
	w = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eL + 1
ch:
	eM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eM {
		goto aN
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eN
	if eN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j6 = m.G15
	if eO == j6 {
		goto ci
	}
	j7 = m.G5
	if v != j7 {
		eW = eO
		goto aO
	}
ci:
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j8 = m.G15
	if eP == j8 {
		goto cj
	}
	j9 = m.G5
	if w != j9 {
		eW = eP
		goto aO
	}
cj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cs
	if o == cs {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if ab == 0 {
		goto S
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eS {
		goto S
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eT
	if eT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	if s == 0 {
		c = b
		d = F
		n = w
		e = v
		q = f
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		c = b
		d = F
		n = w
		e = v
		q = f
		goto f
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV == 0 {
		gx = F
		gy = w
		gz = v
		goto b7
	}
	c = b
	d = F
	n = w
	e = v
	q = f
	goto f
ce:
	if aV < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	eF = m.G1
	if aV == 1 {
		goto ck
	}
	eG = 26280
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eF + eG
	j1 = m.G39
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_Format(m, j2, eF+49410, b+144)
	a = m.M
	goto E
ck:
	eG = 99017
	goto cl
aO:
	eX = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ka
	kb = m.G26
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eX+26051, b+112)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aQ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto G
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto G
aR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	B = gd
	C = ge
	D = gf
	goto e
cm:
	gc = fX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gc
	bA = 0
	if gc != 0 {
		B = bA
		C = bA
		D = aZ
		goto e
	}
	gd = bA
	ge = bA
	gf = aZ
	goto aR
c:
	f5 = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = ab
	if bz == 0 {
		goto T
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f6 {
		goto T
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f7
	if f7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f8 {
		goto U
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f9
	if f9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	a0 = 0
	if s == a0 {
		g = a0
		h = z
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ga {
		g = a0
		h = z
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gb
	if gb != 0 {
		g = a0
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = a0
	h = z
	goto a
bW:
	kh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+84))
	if -1 < ki {
		goto o
	}
	if -1 < e8 {
		goto o
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if kj&1073741824 == 0 {
		goto o
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if kk&64 == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if ct == 0 {
		goto cn
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if e9 < 1 {
		z = bt
		goto c
	}
	cu = ct + 16
	fa = e9
co:
	kl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if kl == S {
		goto H
	}
	fb = fa + -1
	if fb == 0 {
		z = bt
		goto c
	}
	cu = cu + 4
	fa = fb
	goto co
o:
	kn = m.Env.PyErr_GivenExceptionMatches(m, ac, S)
	a = m.M
	cw = kn
	goto aL
cn:
	cv = ac
cp:
	if cv == 0 {
		goto cq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if fc != S {
		cv = fc
		goto cp
	}
	goto H
cq:
	km = m.G30
	cw = base.B2i32(S == km)
	goto aL
bZ:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ff + 1
cr:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cs:
	kq = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	p = cz
	u = kq
	goto b0
b1:
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aW == 2 {
		goto ct
	}
	if aW < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kw = m.G1
	kx = m.G39
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+98481, b+64)
	a = m.M
	goto I
ct:
	fm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		fo = fm
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fn + 1
	kD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fo = kD
cv:
	G = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fp {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fp + 1
cw:
	fq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fq {
		goto aS
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fr
	if fr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kE = m.G15
	if fs == kE {
		goto cx
	}
	kF = m.G5
	if y != kF {
		goto cy
	}
cx:
	kG = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[475])))
	ft = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ft {
		aX = cA
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ft + 1
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[475])))
	aX = kI
cz:
	if p == 0 {
		goto V
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fu {
		goto V
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fv
	if fv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	if af == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	if u == 0 {
		B = G
		C = aX
		D = y
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		B = G
		C = aX
		D = y
		goto e
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz == 0 {
		gd = G
		ge = aX
		gf = y
		goto aR
	}
	B = G
	C = aX
	D = y
	goto e
cu:
	if aW < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	fk = m.G1
	if aW == 1 {
		goto cA
	}
	fl = 26280
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fk + fl
	kA = m.G39
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, fk+49410, b+80)
	a = m.M
	goto I
cA:
	fl = 99017
	goto cB
cy:
	fA = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kJ
	kK = m.G26
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, fA+26051, b+48)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fB {
		goto aT
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fC
	if fC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto j
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto j
	}
	fH = y
	goto b2
m:
	fY = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = af
	if bx == 0 {
		goto X
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		goto X
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
X:
	if p == 0 {
		goto Y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto Y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	by = 320
	if u == 0 {
		z = by
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f3 {
		z = by
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f4
	if f4 != 0 {
		z = by
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = by
	goto c
b3:
	kO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kO)+84))
	if fI&67108864 == 0 {
		goto cC
	}
	kP = Fn9110(m, ag, T)
	a = m.M
	cE = kP
aU:
	if cE == 0 {
		goto m
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	bu = kX
aV:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = fN
	if bu == fN {
		goto J
	}
	bv = bu
	goto b4
cC:
	kQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+84))
	if -1 < kR {
		goto p
	}
	if -1 < fI {
		goto p
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if kS&1073741824 == 0 {
		goto p
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if kT&64 == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cB == 0 {
		goto cD
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if fJ < 1 {
		goto m
	}
	cC = cB + 16
	fK = fJ
cE:
	kU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if kU == T {
		bu = aY
		goto aV
	}
	fL = fK + -1
	if fL == 0 {
		goto m
	}
	cC = cC + 4
	fK = fL
	goto cE
p:
	kW = m.Env.PyErr_GivenExceptionMatches(m, ag, T)
	a = m.M
	cE = kW
	goto aU
cD:
	cD = ag
cF:
	if cD == 0 {
		goto cG
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cD)+128))
	if fM != T {
		cD = fM
		goto cF
	}
	bu = aY
	goto aV
cG:
	kV = m.G30
	cE = base.B2i32(T == kV)
	goto aU
b6:
	fX = *(*int32)(unsafe.Add(a, uint32(u)))
	if fX <= 1073741823 {
		goto cm
	}
	B = 0
	C = fW
	D = aZ
	goto e
b8:
	k6 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[476])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+87)))
	if k8&4 == 0 {
		goto cH
	}
	k9 = Fn9229(m, e, cG)
	a = m.M
	gB = k9
cI:
	gC = 0
	switch gB + 1 {
	case 0:
		L = gC
		N = gC
		O = c
		aG = d
		aH = n
		aI = e
		aJ = 325
		aK = q
		goto h
	case 1:
		goto cJ
	default:
	}
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	cM = lh
cK:
	ai = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ai == 0 {
		goto cL
	}
	li = m.G5
	if ai != li {
		goto cM
	}
cL:
	gR = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if gR != 0 {
		cM = gR
		goto cK
	}
	cN = 0
	aB = cN
	I = cN
	J = cN
cN:
	if d != 0 {
		goto cO
	}
	gU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gU + 13824
	lk = m.G50
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, gU+9653, c+16)
	a = m.M
	ak = 331
	al = 0
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if bM == 0 {
		A = ak
		E = al
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ht {
		A = ak
		E = al
		goto g
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hu
	if hu != 0 {
		A = ak
		E = al
		goto g
	}
	hv = bM
	hw = ak
	hx = al
cP:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	A = hw
	E = hx
g:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hy
	bN = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if bN == hy {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aa:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = hB
	bO = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if bO == hB {
		goto ab
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hC {
		goto ab
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hD
	if hD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	lG = m.G39
	if hF == hE {
		r = A
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	W = *(*int32)(unsafe.Add(a, uint32(lG)))
	if am == W {
		goto ac
	}
	lH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(lH)+84))
	if hG&67108864 == 0 {
		goto cQ
	}
	lI = Fn9110(m, am, W)
	a = m.M
	c3 = lI
aW:
	if c3 == 0 {
		r = A
		goto b
	}
ac:
	bP = m.G1
	Fn9099(m, bP+13793, A, bP+1117)
	a = m.M
	Fn9200(m, bJ, c+252, c+244, c+248)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[461])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[477])))
	lR = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, c4, lR)
	a = m.M
	if a5 == 0 {
		goto cR
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hL {
		K = a5
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hL + 1
	K = a5
aX:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G32
	if lV == lW {
		goto cS
	}
	X = 0
	an = K
	bQ = -2147483647
	bR = cn
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = X
	hS = 0
	a8 = Fn9083(m, an, bR, bQ, hS)
	a = m.M
	if X == hS {
		goto ae
	}
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto ae
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	if hU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	hV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hV {
		goto aY
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hW
	if hW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	bS = 335
	if a8 == 0 {
		r = bS
		goto b
	}
	c7 = 0
	Fn9136(m, a8, c7, c7, c7)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hX {
		r = bS
		goto b
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hY
	if hY != 0 {
		r = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	r = bS
b:
	hZ = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aB
	if bT == 0 {
		goto af
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h0 {
		goto af
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h1
	if h1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
af:
	if J == 0 {
		goto ag
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h2 {
		goto ag
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h3
	if h3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	a9 = 0
	if I == a9 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h4 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h5
	if h5 != 0 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ba = a9
	bb = r
	bc = E
q:
	h6 = 0
	h7 = ba
	h8 = n
	h9 = bb
	ia = bc
cT:
	L = h6
	N = h7
	O = c
	aG = ia
	aH = h8
	aI = e
	aJ = h9
	aK = q
	goto h
cH:
	la = m.Env.PyUnicode_Tailmatch(m, e, cG, int32(0), int32(2147483647), int32(-1))
	a = m.M
	gB = la
	goto cI
cJ:
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gD {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gD + 1
cU:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = cH
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = j
	a1 = m.Env.PyObject_VectorcallMethod(m, lc, c+232, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = a1
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gE {
		goto aZ
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gF
	if gF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	if a1 == 0 {
		bd = cH
		be = e
		bf = 326
		goto n
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		goto a0
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gH
	if gH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = bF
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[477])))
	H = Fn9080(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = H
	cI = 327
	if H == bF {
		bd = bF
		be = e
		bf = cI
		goto n
	}
	lf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lg = m.G32
	if lf == lg {
		goto cV
	}
	a3 = 0
	ah = H
	bG = -2147483647
	bH = cn
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = a3
	gM = 0
	aA = Fn9083(m, ah, bH, bG, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = aA
	Fn9066(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a1:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = cL
	if aA == cL {
		bd = cL
		be = e
		bf = cI
		goto n
	}
	bI = 0
	Fn9136(m, aA, bI, bI, bI)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 0
	bd = bI
	be = e
	bf = cI
	goto n
cV:
	az = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gI {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gI + 1
cW:
	gJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gJ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gJ + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = az
	cJ = 2
	cK = c + 232
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		a3 = a2
		ah = az
		bG = cJ
		bH = cK
		goto ah
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		a3 = a2
		ah = az
		bG = cJ
		bH = cK
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	a3 = a2
	ah = az
	bG = cJ
	bH = cK
	goto ah
cM:
	gS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gS {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gS + 1
cY:
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gT {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gT + 1
cZ:
	lj = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aB = ai
	I = lj
	J = cO
	goto cN
cO:
	ln = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lo = m.G11
	if ln != lo {
		goto c0
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gV + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	i = d
c2:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[479])))
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = gY
	gZ = 332
	g0 = Fn9230(m, i, lq)
	a = m.M
	if g0 < gY {
		ak = gZ
		al = i
		goto Z
	}
	if g0 != 0 {
		goto a4
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[480])))
	g1 = Fn9228(m, i, ls)
	a = m.M
	if g1 < 0 {
		ak = gZ
		al = i
		goto Z
	}
	if g1 != 0 {
		goto a4
	}
	if J == 0 {
		goto ai
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g2 {
		goto ai
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g3
	if g3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	if aB == 0 {
		goto aj
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g4 {
		goto aj
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g5
	if g5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	if I == 0 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g6 {
		goto ak
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g7
	if g7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if n != 0 {
		goto c3
	}
	g8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g8 + 42747
	lt = m.G50
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, g8+9653, c+32)
	a = m.M
	cQ = 0
	h6 = cQ
	h7 = cQ
	h8 = cQ
	h9 = 336
	ia = i
	goto cT
c0:
	cP = m.Env.PyNumber_Long(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cP
	if cP != 0 {
		i = cP
		goto c2
	}
	A = 331
	E = d
	goto g
al:
	ak = 333
	al = i
	goto Z
a5:
	lE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lF = m.G32
	if lE == lF {
		goto c4
	}
	V = 0
	aj = U
	bK = -2147483647
	bL = cn
am:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = V
	hk = 0
	aE = Fn9083(m, aj, bL, bK, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = aE
	if V == hk {
		goto an
	}
	hl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hp
	if aE == hp {
		goto al
	}
	cZ = 0
	Fn9136(m, aE, cZ, cZ, cZ)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if hq <= 1073741823 {
		goto c5
	}
	A = 333
	E = i
	goto g
c3:
	cT = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = cT
	if cT != 0 {
		goto c6
	}
	ba = 0
	bb = 336
	bc = i
	goto q
a4:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = g9
	ha = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[461])))
	cR = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[477])))
	lx = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cR, lx)
	a = m.M
	if a4 == g9 {
		goto c7
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hb + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = a4
	U = a4
	goto a5
c7:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto a7
	}
	ly = m.G8
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, hc, lz)
	a = m.M
	if lA != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	goto al
a7:
	cS = Fn9102(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = cS
	if cS != 0 {
		U = cS
		goto a5
	}
	goto al
c9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hd {
		cU = cT
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hd + 1
	lB = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cU = lB
da:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = e
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		cV = cU
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = he + 1
	lC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cV = lC
db:
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = i
	hf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hf {
		cW = cV
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hf + 1
	lD = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cW = lD
dc:
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	bh = cW
	aL = c
	bi = i
	bj = n
	bk = e
	bl = q
	goto bc
c4:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hg {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hg + 1
dd:
	hh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hh {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hh + 1
de:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = aD
	cX = 2
	cY = c + 232
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		V = aC
		aj = aD
		bK = cX
		bL = cY
		goto am
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hj
	if hj != 0 {
		V = aC
		aj = aD
		bK = cX
		bL = cY
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = aC
	aj = aD
	bK = cX
	bL = cY
	goto am
c5:
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hr
	hs = 333
	if hr != 0 {
		A = hs
		E = i
		goto g
	}
	hv = aE
	hw = hs
	hx = i
	goto cP
cQ:
	lJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+84))
	if -1 < lK {
		goto r
	}
	if -1 < hG {
		goto r
	}
	lL = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if lL&1073741824 == 0 {
		goto r
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if lM&64 == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if c0 == 0 {
		goto df
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if hH < 1 {
		r = A
		goto b
	}
	hI = hH
	c1 = c0 + 16
dg:
	lN = *(*int32)(unsafe.Add(a, uint32(c1)))
	if lN == W {
		goto ac
	}
	hJ = hI + -1
	if hJ == 0 {
		r = A
		goto b
	}
	hI = hJ
	c1 = c1 + 4
	goto dg
r:
	lP = m.Env.PyErr_GivenExceptionMatches(m, am, W)
	a = m.M
	c3 = lP
	goto aW
df:
	c2 = am
dh:
	if c2 == 0 {
		goto di
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if hK != W {
		c2 = hK
		goto dh
	}
	goto ac
di:
	lO = m.G30
	c3 = base.B2i32(W == lO)
	goto aW
cR:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto a8
	}
	lS = m.G8
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, hM, lT)
	a = m.M
	if lU != 0 {
		goto dj
	}
	r = 335
	goto b
a8:
	hN = Fn9102(m, c4)
	a = m.M
	if hN != 0 {
		K = hN
		goto aX
	}
	r = 335
	goto b
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cS:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hO {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hO + 1
dk:
	hP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hP {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hP + 1
dl:
	c5 = 2
	c6 = c + 232
	hQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hQ {
		X = a7
		an = a6
		bQ = c5
		bR = c6
		goto ad
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hR
	if hR != 0 {
		X = a7
		an = a6
		bQ = c5
		bR = c6
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	X = a7
	an = a6
	bQ = c5
	bR = c6
	goto ad
}
func Fn9519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iQ, b, da, iR, b2, b3, db, b4, dc, iS, iT, dd, iU, de, iV, df int32
	var b5, iW, bo, iX, iY, iZ, bp, dg, dh, bq, di, b6, b7, dj, i0, dk int32
	var i1, dl, j, f, dm, br, d, aF, i2, dn, do, dp, i3, i4, i5, bs int32
	var dq, dr, ds, i6, dt, i7, du, i8, i9, aa, ja, dv, jb, dw, jc, jd int32
	var ab, je, dx, b8, bt, jf, jg, jh, dy, z, dz, dA, ji, dB, jj, dC int32
	var jk, jl, ao, jm, dD, bu, jn, jo, jp, dE, ac, dF, dG, jq, jr, dH int32
	var js, jt, dI, dJ, dK, dL, dM, A, dN, dO, aT, dP, dQ, dR, dS, dT int32
	var bv, dU, ju, jv, dV, dW, jw, jx, dX, jy, dY, jz, jA, b9, jB, jC int32
	var dZ, jD, d0, jE, h, d1, ca, jF, jG, aG, d2, d3, g, d4, d5, d6 int32
	var jH, bw, cb, d7, d8, jI, d9, ea, bx, B, C, cc, eb, jJ, i, ec int32
	var ed, jK, jL, ee, ef, by, eg, jM, eh, cd, ei, ej, aU, jN, jO, jP int32
	var jQ, ek, el, em, jR, jS, jT, bz, en, ce, eo, ep, cf, eq, aV, aW int32
	var er, es, o, et, eu, jU, cg, ap, aX, jV, jW, ev, ew, ex, ey, ez int32
	var c, e, eA, eB, eC, eD, jX, aY, jY, jZ, ch, j0, j1, j2, j3, eE int32
	var D, j4, j5, j6, j7, j8, ci, eF, eG, eH, eI, E, eJ, j9, aZ, ka int32
	var kb, cj, kc, kd, ke, kf, eK, F, kg, kh, ki, kj, kk, ck, eL, eM int32
	var eN, eO, kl, km, kn, eP, ko, eQ, kp, kq, a0, kr, ks, kt, t, eR int32
	var eS, eT, eU, ku, kv, kw, kx, G, eV, eW, ky, cl, eX, bA, kz, kA int32
	var kB, eY, p, eZ, e0, e1, kC, cm, kD, a1, e2, e3, kE, kF, kG, e4 int32
	var aq, cn, co, aH, e5, e6, kH, bB, kI, kJ, kK, e7, ad, e8, e9, kL int32
	var kM, fa, kN, kO, fb, fc, fd, fe, ff, H, fg, fh, fi, fj, fk, bC int32
	var fl, kP, kQ, cp, kR, kS, kT, kU, fm, I, kV, kW, kX, kY, kZ, cq int32
	var fn, fo, fp, fq, k0, k1, k2, fr, k3, fs, k4, k5, u, ft, fu, fv int32
	var fw, k6, k7, k8, k9, J, fx, fy, la, cr, fz, bD, lb, lc, ld, fA int32
	var q, fB, fC, fD, le, fE, fF, fG, bE, lf, lg, fH, fI, fJ, cs, lh int32
	var li, lj, lk, ll, a2, lm, ln, ct, lo, lp, lq, lr, fK, K, ls, lt int32
	var lu, lv, lw, cu, fL, fM, fN, fO, lx, ly, lz, fP, lA, fQ, lB, lC int32
	var v, fR, fS, fT, fU, lD, lE, lF, lG, L, fV, fW, lH, cv, fX, bF int32
	var lI, lJ, lK, fY, r, fZ, f0, f1, lL, cw, lM, a3, f2, f3, lN, lO int32
	var lP, f4, ar, cx, cy, aI, f5, f6, lQ, bG, lR, lS, lT, f7, ae, f8 int32
	var f9, lU, lV, ga, lW, lX, gb, gc, gd, ge, gf, N, gg, gh, gi, gj int32
	var gk, bH, gl, lY, lZ, l4, gm, l5, gn, l6, l7, as, gp, gq, gr, gs int32
	var l8, l9, ma, mb, gt, gu, mc, gv, md, gw, me, mf, w, gx, gy, gz int32
	var gA, mg, mh, mi, mj, O, gB, gC, mk, cz, gD, bI, ml, mm, mn, gE int32
	var P, gF, gG, mo, gH, cA, bJ, mp, mq, mr, gI, af, ms, mt, gJ, mu int32
	var mv, gK, gL, gM, gN, gO, Q, gP, gQ, gR, gS, gT, bK, gU, mw, mx int32
	var gV, gW, gX, my, gY, mz, gZ, mA, mB, x, g0, g1, g2, g3, mC, mD int32
	var mE, mF, k, g4, g5, g6, mG, mH, g7, g8, g9, mI, cB, bL, ha, s int32
	var hb, bM, hc, mJ, mK, hd, he, hf, hg, hh, cC, at, mL, mM, ag, hi int32
	var hj, hk, hl, mN, mO, hm, mP, mQ, hn, ho, hp, hq, hr, R, hs, ht int32
	var hu, hv, hw, bN, hx, mR, mS, hy, hz, hA, hB, hC, bO, bP, hD, hE int32
	var hF, S, T, U, V, hG, hH, a4, hI, hJ, hK, cD, cE, cF, cG, W int32
	var X, Y, cH, hL, hM, hN, cI, cJ, l, n, hO, mT, mU, cK, cL, cM int32
	var hP, hQ, mV, cN, mW, a5, hR, hS, mX, mY, mZ, hT, Z, m0, m1, cO int32
	var cP, hU, hV, hW, hX, a6, aJ, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, m2, h8, h9, m3, m4, m5, cQ, bQ, bR, bS, bT, ia, ib, ic, id int32
	var ie, ig, ih, ii, y, ah, ai, aj, ak, al, am, an, ij, ik, a7, cR int32
	var cS, cT, cU, cV, cW, cX, aK, aL, aM, aN, aO, aP, aQ, aR, aS, il int32
	var im, a8, a9, ba, bb, bc, bd, be, bf, au, av, aw, ax, ay, az, aA int32
	var aB, in, io, bU, bV, bW, bX, bY, aC, aD, ip, iq, ir, is, it, cY int32
	var cZ, c0, iu, iv, iw, ix, iy, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var iz, bg, bh, aE, bi, bZ, bj, bk, bl, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, b0, iM, iN, b1, iO, iP, bm, bn int32
	var m6 int64
	_, _, _, _, _, _ = iZ, i2, i5, jQ, jT, m5
	iQ = m.G0
	b = iQ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	da = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iR
	m6 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m6
	if l3 == 0 {
		goto U
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto t
	}
	if b2 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto bI
	default:
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 51899
	i2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bK
	}
	dn = aF + 7019
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	if l2 < 1 {
		goto bM
	}
	do = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	if l2 < 1 {
		goto bO
	}
	dp = aF + 26280
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	i3 = m.G26
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, aF+98397, b)
	a = m.M
g:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	ds = m.G1
	Fn9379(m, ds+51879, 420, ds+2242)
	a = m.M
	bm = b
	bn = 0
h:
	m.G0 = bm + 144
	return bn
X:
	if bk == 0 {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
v:
	if bl == 0 {
		goto w
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iC {
		goto w
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iD
	if iD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	if bi == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iE {
		goto x
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iF
	if iF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iG {
		goto y
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iH
	if iH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if bh == 0 {
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iI {
		goto z
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iJ
	if iJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	iK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iK {
		goto Y
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL
	if iL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if b0 == 0 {
		goto A
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iM {
		goto A
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iN
	if iN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+116))
	if b1 == 0 {
		bm = aE
		bn = bj
		goto h
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iO {
		bm = aE
		bn = bj
		goto h
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iP
	if iP != 0 {
		bm = aE
		bn = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bm = aE
	bn = bj
	goto h
B:
	iz = m.G1
	Fn9379(m, iz+51879, c8, iz+2242)
	a = m.M
	bg = c1
	bh = c2
	aE = c3
	bi = c4
	bZ = c5
	bj = c6
	bk = c7
	bl = c9
	goto X
Z:
	iy = 0
	c1 = iy
	c2 = iy
	c3 = b
	c4 = iu
	c5 = iv
	c6 = br
	c7 = d
	c8 = iw
	c9 = ix
	goto B
C:
	iu = 0
	iv = cY
	iw = cZ
	ix = c0
	goto Z
aa:
	cY = j
	cZ = it
	c0 = 0
	goto C
bQ:
	i6 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[483])))
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if du == 0 {
		goto bR
	}
	i8 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	aa = i8
bS:
	if aa != 0 {
		goto bT
	}
	it = 424
	goto aa
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dm + 1
bU:
	br = 0
	d = m.Env.PyList_New(m, br)
	a = m.M
	if d != 0 {
		goto bQ
	}
	it = 423
	goto aa
U:
	switch l2 + -1 {
	case 0:
		b6 = 0
		goto ab
	case 1:
		goto bV
	default:
		goto bJ
	}
t:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dg {
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dh
	if dh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto g
V:
	iS = m.G1
	iT = Fn9470(m, l3, l1+l2<<2, b+120, b+112, l2, b2, iS+51899)
	a = m.M
	if iT < 0 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dd != 0 {
		b5 = dd
		goto bW
	}
	iU = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < de {
		goto bX
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = de + 1
bX:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = df
	b5 = df
bW:
	if l2 != 0 {
		j = b5
		goto i
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iW != 0 {
		j = b5
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 51899
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 99017
	iX = m.G26
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, bo+98397, b+80)
	a = m.M
	goto t
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dc + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	goto V
bI:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < db {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = db + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	goto W
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dj {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dj + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	if b6 != 0 {
		j = b6
		goto i
	}
	i0 = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < dk {
		goto b1
	}
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i1))) = dk + 1
b1:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	j = dl
	goto i
bV:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < di {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	b6 = bq
	goto ab
bK:
	dn = aF + 7679
	goto bL
bM:
	do = 1
	goto bN
bO:
	dp = aF + 99017
	goto bP
bR:
	i9 = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	aa = i9
	goto bS
bT:
	ja = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[484])))
	jb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if dw == 0 {
		goto b3
	}
	jc = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, f, dv)
	a = m.M
	ab = jc
b4:
	if ab != 0 {
		goto b5
	}
	cY = j
	cZ = 427
	c0 = aa
	goto C
b3:
	jd = m.Env.PyObject_GetAttr(m, f, dv)
	a = m.M
	ab = jd
	goto b4
b5:
	je = m.G1
	dx = 427
	b8 = 0
	bt = m.Env.PyObject_Str(m, ab)
	a = m.M
	if bt == b8 {
		bQ = ab
		bR = b8
		bS = j
		bT = dx
		goto j
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[485])))
	jg = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	jh = m.G15
	if jg == jh {
		z = bt
		goto b6
	}
	dy = Fn9488(m, bt, jf)
	a = m.M
	if dy == 0 {
		bQ = ab
		bR = b8
		bS = j
		bT = dx
		goto j
	}
	z = dy
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	ji = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[486])))
	jj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if dC == 0 {
		goto b7
	}
	jk = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, f, dB)
	a = m.M
	ao = jk
b8:
	if ao != 0 {
		goto b9
	}
	dN = 0
	dO = 427
ca:
	aT = 0
	aK = aT
	aL = dN
	aM = aT
	aN = aT
	aO = j
	aP = dO
	aQ = z
	aR = aT
	aS = aT
D:
	il = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < il {
		a8 = aK
		a9 = aL
		ba = aM
		bb = aN
		bc = aO
		bd = aP
		be = aR
		bf = aS
		goto E
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = im
	if im != 0 {
		a8 = aK
		a9 = aL
		ba = aM
		bb = aN
		bc = aO
		bd = aP
		be = aR
		bf = aS
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	a8 = aK
	a9 = aL
	ba = aM
	bb = aN
	bc = aO
	bd = aP
	be = aR
	bf = aS
E:
	if a9 == 0 {
		bU = a8
		bV = ba
		bW = bb
		bX = bc
		bY = bd
		aC = be
		aD = bf
		goto F
	}
	au = a8
	av = a9
	aw = ba
	ax = bb
	ay = bc
	az = bd
	aA = be
	aB = bf
k:
	in = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < in {
		bU = au
		bV = aw
		bW = ax
		bX = ay
		bY = az
		aC = aA
		aD = aB
		goto F
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = io
	if io != 0 {
		bU = au
		bV = aw
		bW = ax
		bX = ay
		bY = az
		aC = aA
		aD = aB
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bU = au
	bV = aw
	bW = ax
	bX = ay
	bY = az
	aC = aA
	aD = aB
F:
	if aC == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ip {
		goto G
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iq
	if iq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if aD == 0 {
		goto H
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ir {
		goto H
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = is
	if is != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	c1 = bV
	c2 = bW
	c3 = b
	c4 = bU
	c5 = bX
	c6 = br
	c7 = d
	c8 = bY
	c9 = aa
	goto B
ad:
	cX = 0
	if cV == cX {
		a8 = a7
		a9 = a7
		ba = cR
		bb = cS
		bc = cT
		bd = cU
		be = cW
		bf = cX
		goto E
	}
	aK = a7
	aL = a7
	aM = cR
	aN = cS
	aO = cT
	aP = cU
	aQ = cV
	aR = cW
	aS = cX
	goto D
e:
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto ae
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ik
	if ik != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	a7 = ah
	cR = ai
	cS = aj
	cT = ak
	cU = al
	cV = an
	cW = am
	goto ad
af:
	ii = 0
	y = ib
	ah = ic
	ai = id
	aj = ie
	ak = ig
	al = ih
	am = ii
	an = ii
	goto e
j:
	ia = 0
	ib = bQ
	ic = bR
	id = ia
	ie = ia
	ig = bS
	ih = bT
	goto af
b7:
	jl = m.Env.PyObject_GetAttr(m, f, dB)
	a = m.M
	ao = jl
	goto b8
ag:
	cQ = 0
	y = ao
	ah = cQ
	ai = dD
	aj = cQ
	ak = j
	al = 427
	am = cQ
	an = z
	goto e
cb:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dT <= bv {
		goto aj
	}
	if bv <= dT>>1 {
		goto aj
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dU + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv + 1
	ju = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ju+bv<<2))) = A
cd:
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto ak
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	jw = m.G5
	if j != jw {
		h = j
		goto al
	}
	jx = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[487])))
	jy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dY == 0 {
		goto ce
	}
	jz = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, f, dX)
	a = m.M
	b9 = jz
cf:
	jB = m.G5
	if b9 != 0 {
		goto cg
	}
	cY = jB
	cZ = 431
	c0 = aa
	goto C
b9:
	jm = m.G1
	dD = 0
	bu = m.Env.PyObject_Str(m, ao)
	a = m.M
	if bu == dD {
		goto ag
	}
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[485])))
	jo = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	jp = m.G15
	if jo == jp {
		ac = bu
		goto ch
	}
	dE = Fn9488(m, bu, jn)
	a = m.M
	if dE == 0 {
		goto ag
	}
	ac = dE
ch:
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	dH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	js = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	A = Fn9489(m, b+120, 3, js+jt+1, dI<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dI)>>(uint(dL)%32))&dM|(dH<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dH)>>(uint(dL)%32))&dM))
	a = m.M
	if A != 0 {
		goto cb
	}
	dN = ac
	dO = 427
	goto ca
aj:
	jv = m.Env.PyList_Append(m, d, A)
	a = m.M
	if jv != -1 {
		goto cd
	}
	bQ = A
	bR = 0
	bS = j
	bT = 427
	goto j
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d1 + 1
ci:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, jG, b+136, int32(-2147483647), ca)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		goto an
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if aG != 0 {
		goto cj
	}
	iu = ca
	iv = h
	iw = 432
	ix = aa
	goto Z
ce:
	jA = m.Env.PyObject_GetAttr(m, f, dX)
	a = m.M
	b9 = jA
	goto cf
cg:
	jC = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < dZ {
		goto ao
	}
	jD = m.G5
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = d0
	if d0 != 0 {
		goto ao
	}
	jE = m.G5
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
ao:
	h = b9
	goto al
cj:
	g = m.Env.PySequence_List(m, aG)
	a = m.M
	if g == 0 {
		bQ = aG
		bR = 0
		bS = h
		bT = 432
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ap:
	d6 = 0
	jH = m.Env.PyList_Sort(m, g)
	a = m.M
	if !(d6 <= jH) {
		bw = 0
		au = d6
		av = g
		aw = bw
		ax = bw
		ay = h
		az = 432
		aA = bw
		aB = bw
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		d8 = cb
		goto ck
	}
	d7 = cb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	d8 = d7
ck:
	jI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= jI {
		goto cl
	}
	d9 = 0
	cK = d9
	cL = d8
	cM = d9
cm:
	if 1073741823 < cL {
		goto aq
	}
	hP = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	hQ = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[490])))
	cN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[491])))
	mW = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mV, cN, mW)
	a = m.M
	if a5 == 0 {
		goto cn
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hR {
		Z = a5
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hR + 1
	Z = a5
ar:
	m0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m1 = m.G32
	if m0 == m1 {
		goto co
	}
	a6 = Z
	aJ = 0
	hY = b + 140
	hZ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	h0 = Fn9371(m, a6, hY, hZ)
	a = m.M
	if aJ == 0 {
		goto I
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h1 {
		goto I
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h2
	if h2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
I:
	h3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h3 {
		goto as
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h4
	if h4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
as:
	if h0 == 0 {
		goto J
	}
	bg = cK
	bh = cM
	aE = b
	bi = g
	bZ = h
	bj = h0
	bk = d
	bl = aa
	goto X
at:
	h6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < h6 {
		goto au
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h7
	if h7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	m2 = Fn9490(m)
	a = m.M
	if m2 != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h5
	h8 = m.G1
	if ap != 0 {
		goto cr
	}
	h9 = 26280
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h8 + h9
	m3 = m.G39
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, h8+49410, b+64)
	a = m.M
cq:
	a7 = g
	cR = B
	cS = C
	cT = h
	cU = 433
	cV = ap
	cW = 0
	goto ad
cl:
	ea = b + 140
	bx = 0
	B = bx
	C = bx
	cc = bx
	eb = bx
ct:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(jJ+cc)))
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
cu:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jK = m.G16
	if ed == jK {
		goto cv
	}
	jL = m.G22
	if ed != jL {
		goto cw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee != 2 {
		aU = ee
		goto av
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eg {
		eh = ef
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eg + 1
	jM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eh = jM
cx:
	cd = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ei <= 1073741823 {
		ep = by
		cf = cd
		eq = ei
		goto aw
	}
	aV = by
	aW = cd
ax:
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		c = aV
		e = aW
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = es
	if es == 0 {
		ex = aV
		ey = i
		ez = aW
		goto ay
	}
	c = aV
	e = aW
l:
	if B == 0 {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto K
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if C == 0 {
		goto L
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto L
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	jX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[492])))
	jY = m.G5
	if aY != jY {
		goto cy
	}
	jZ = m.G5
	if e != jZ {
		goto m
	}
a:
	hO = eb + 1
	mT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hO < mT {
		B = c
		C = e
		cc = cc + 4
		eb = hO
		goto ct
	}
	mU = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = c
	cL = mU
	cM = e
	goto cm
ay:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	c = ex
	e = ez
	goto l
cz:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	jU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(jU)+112))
	ap = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap != 0 {
		goto cA
	}
	h5 = 0
	goto at
aA:
	ib = i
	ic = g
	id = B
	ie = C
	ig = h
	ih = 433
	goto af
cw:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto cz
	}
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = eq + 1
	aV = ep
	aW = cf
	goto ax
cB:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	en = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < en {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = en + 1
cC:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741824 <= eo {
		aV = bz
		aW = ce
		goto ax
	}
	ep = bz
	cf = ce
	eq = eo
	goto aw
av:
	if aU < 3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jN = m.G1
	jO = m.G39
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, jN+98481, b+32)
	a = m.M
	goto aA
cv:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ej == 2 {
		goto cB
	}
	aU = ej
	goto av
cD:
	ek = 0
	if aU < ek {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	el = m.G1
	if aU == 1 {
		goto cF
	}
	em = 26280
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el + em
	jR = m.G39
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, el+49410, b+48)
	a = m.M
cE:
	y = i
	ah = g
	ai = B
	aj = C
	ak = h
	al = 433
	am = 0
	an = ek
	goto e
cF:
	em = 99017
	goto cG
cA:
	aX = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aX == 0 {
		h5 = 1
		goto at
	}
	jV = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	jW = Fn9485(m, jV, 2)
	a = m.M
	if !(0 <= jW) {
		aK = g
		aL = g
		aM = B
		aN = C
		aO = h
		aP = 433
		aQ = ap
		aR = aX
		aS = o
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ev {
		c = ap
		e = aX
		goto l
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ew
	if ew != 0 {
		c = ap
		e = aX
		goto l
	}
	ex = ap
	ey = o
	ez = aX
	goto ay
b:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = l
	aA = 0
	aB = n
	goto k
aB:
	if eI != 0 {
		goto a
	}
	E = 0
	eJ = m.Env.PySequence_Contains(m, h, c)
	a = m.M
	if E <= eJ {
		goto cH
	}
	l = 436
	n = E
	goto b
m:
	eE = 434
	D = m.Env.PyObject_RichCompare(m, e, aY, int32(2))
	a = m.M
	if D != 0 {
		goto cI
	}
	l = eE
	n = 0
	goto b
cy:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j0 = m.G12
	if ch == j0 {
		goto m
	}
	j1 = m.G11
	if ch != j1 {
		goto cJ
	}
	if e == aY {
		goto a
	}
	goto m
cJ:
	j2 = m.G15
	if ch != j2 {
		goto m
	}
	if e == aY {
		goto a
	}
	j3 = m.Env.PyUnicode_Equal(m, e, aY)
	a = m.M
	eI = base.B2i32(j3 != 0)
	goto aB
cI:
	j4 = m.G33
	if D == j4 {
		goto aC
	}
	j5 = m.G34
	if D == j5 {
		goto aC
	}
	j6 = m.G5
	if D != j6 {
		goto cK
	}
aC:
	j7 = m.G33
	ci = base.B2i32(D == j7)
cL:
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	eH = 0
	if ci < eH {
		l = eE
		n = eH
		goto b
	}
	eI = ci
	goto aB
cK:
	j8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	ci = j8
	goto cL
cH:
	if eJ == 0 {
		goto a
	}
	j9 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[493])))
	ka = m.G5
	if aZ != ka {
		goto cM
	}
	kb = m.G5
	if c != kb {
		goto n
	}
M:
	kl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+87)))
	if km&1 == 0 {
		goto aE
	}
	kn = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[487])))
	ko = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if eQ == 0 {
		goto cN
	}
	kp = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, f, eP)
	a = m.M
	t = kp
cO:
	if t != 0 {
		goto cP
	}
	l = 439
	n = E
	goto b
N:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = cI
	aA = cJ
	aB = 0
	goto k
aF:
	hN = 0
	y = hL
	ah = g
	ai = c
	aj = e
	ak = h
	al = hM
	am = hN
	an = hN
	goto e
O:
	hL = cH
	hM = 439
	goto aF
c:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = W
	aA = X
	aB = Y
	goto k
P:
	y = cD
	ah = g
	ai = c
	aj = e
	ak = h
	al = cE
	am = cF
	an = cG
	goto e
aG:
	y = p
	ah = g
	ai = c
	aj = e
	ak = h
	al = co
	am = 0
	an = aH
	goto e
aH:
	cD = hI
	cE = hJ
	cF = hK
	cG = 0
	goto P
f:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto a
aI:
	hG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hG {
		goto a
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hH
	if hH != 0 {
		goto a
	}
	a4 = H
	goto f
d:
	aK = g
	aL = g
	aM = c
	aN = e
	aO = h
	aP = S
	aQ = T
	aR = U
	aS = V
	goto D
aJ:
	S = hD
	T = hE
	U = hF
	V = 0
	goto d
o:
	hD = bO
	hE = bP
	hF = 0
	goto aJ
aK:
	hB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hB {
		goto a
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hC
	if hC != 0 {
		goto a
	}
	a4 = R
	goto f
aL:
	hA = 0
	y = hz
	ah = g
	ai = c
	aj = e
	ak = h
	al = hy
	am = hA
	an = hA
	goto e
p:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[494])))
	ag = m.Env.PyObject_Format(m, at, mM)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hi {
		goto aM
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hj
	if hj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	hk = 441
	hl = 0
	if ag != 0 {
		goto cQ
	}
	S = hk
	T = q
	U = 0
	V = hl
	goto d
aN:
	ll = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[495])))
	lm = m.G5
	if a2 != lm {
		goto cR
	}
	ln = m.G5
	if c != ln {
		goto q
	}
Q:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+87)))
	if ly&16 == 0 {
		goto aO
	}
	lz = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[487])))
	lA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fQ == 0 {
		goto cS
	}
	lB = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, f, fP)
	a = m.M
	v = lB
cT:
	if v != 0 {
		goto cU
	}
	l = 443
	n = E
	goto b
r:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0)+87)))
	if k1&1 == 0 {
		goto aN
	}
	k2 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[487])))
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fs == 0 {
		goto cV
	}
	k4 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, f, fr)
	a = m.M
	u = k4
cW:
	if u != 0 {
		goto cX
	}
	l = 441
	n = E
	goto b
aP:
	if fq == 0 {
		goto aN
	}
	goto r
s:
	fm = 440
	I = m.Env.PyObject_RichCompare(m, c, a0, int32(2))
	a = m.M
	if I == 0 {
		l = fm
		n = E
		goto b
	}
	kV = m.G33
	if I == kV {
		goto aQ
	}
	kW = m.G34
	if I == kW {
		goto aQ
	}
	kX = m.G5
	if I != kX {
		goto cY
	}
aQ:
	kY = m.G33
	cq = base.B2i32(I == kY)
cZ:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	fp = 0
	if cq < fp {
		cI = fm
		cJ = fp
		goto N
	}
	fq = cq
	goto aP
c0:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kR = m.G12
	if cp == kR {
		goto s
	}
	kS = m.G11
	if cp != kS {
		goto c1
	}
	if c == a0 {
		goto r
	}
	goto s
cN:
	kt = m.Env.PyObject_GetAttr(m, f, eP)
	a = m.M
	t = kt
	goto cO
aE:
	kq = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[496])))
	kr = m.G5
	if a0 != kr {
		goto c0
	}
	ks = m.G5
	if c != ks {
		goto s
	}
	goto r
aS:
	if eO == 0 {
		goto aE
	}
	goto M
n:
	eK = 438
	F = m.Env.PyObject_RichCompare(m, c, aZ, int32(2))
	a = m.M
	if F == 0 {
		l = eK
		n = E
		goto b
	}
	kg = m.G33
	if F == kg {
		goto aT
	}
	kh = m.G34
	if F == kh {
		goto aT
	}
	ki = m.G5
	if F != ki {
		goto c2
	}
aT:
	kj = m.G33
	ck = base.B2i32(F == kj)
c3:
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		goto aU
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eM
	if eM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aU:
	eN = 0
	if ck < eN {
		cI = eK
		cJ = eN
		goto N
	}
	eO = ck
	goto aS
cM:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = m.G12
	if cj == kc {
		goto n
	}
	kd = m.G11
	if cj != kd {
		goto c4
	}
	if c == aZ {
		goto M
	}
	goto n
c4:
	ke = m.G15
	if cj != ke {
		goto n
	}
	if c == aZ {
		goto M
	}
	kf = m.Env.PyUnicode_Equal(m, c, aZ)
	a = m.M
	eO = base.B2i32(kf != 0)
	goto aS
c2:
	kk = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ck = kk
	goto c3
cP:
	eR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+52))
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	if eT == 0 {
		goto aV
	}
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if eU == 0 {
		goto aV
	}
	ku = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, t, c)
	a = m.M
	G = ku
aW:
	if G == 0 {
		cH = t
		goto O
	}
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	ky = m.G1
	cl = 0
	eX = 439
	bA = m.Env.PyObject_Str(m, G)
	a = m.M
	if bA == cl {
		W = eX
		X = G
		Y = cl
		goto c
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[485])))
	kA = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kB = m.G15
	if kA == kB {
		p = bA
		goto c5
	}
	eY = Fn9488(m, bA, kz)
	a = m.M
	if eY == 0 {
		W = eX
		X = G
		Y = cl
		goto c
	}
	p = eY
c5:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aY
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	e1 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[490])))
	cm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[497])))
	kD = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cm, kD)
	a = m.M
	if a1 == 0 {
		goto c6
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e2 {
		aq = a1
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = e2 + 1
	aq = a1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	co = 439
	aH = Fn9371(m, aq, ea, -2147483647)
	a = m.M
	if aH == cn {
		cD = p
		cE = co
		cF = aq
		cG = cn
		goto P
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e5 {
		goto a0
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e6
	if e6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a0:
	kH = m.G1
	bB = m.Env.PyObject_Str(m, aH)
	a = m.M
	if bB == 0 {
		goto aG
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[485])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	kK = m.G15
	if kJ == kK {
		ad = bB
		goto c7
	}
	e7 = Fn9488(m, bB, kI)
	a = m.M
	if e7 == 0 {
		goto aG
	}
	ad = e7
c7:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		goto a1
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9
	if e9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a1:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	fa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	kN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	fc = 25
	fd = 31
	fe = 2
	ff = 7
	H = Fn9489(m, b+120, 3, kN+kO+1, fb<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fb)>>(uint(fe)%32))&ff|(fa<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fa)>>(uint(fe)%32))&ff))
	a = m.M
	if H == 0 {
		hI = p
		hJ = co
		hK = ad
		goto aH
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto a2
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fi {
		goto a3
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fj
	if fj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a3:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fk <= bC {
		goto a4
	}
	if bC <= fk>>1 {
		goto a4
	}
	fl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fl + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	kP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kP+bC<<2))) = H
	goto aI
aV:
	if eS == 0 {
		goto c9
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	if kv != 0 {
		kw = Fn9486(m, t, c)
		a = m.M
		G = kw
		goto aW
	}
c9:
	kx = Fn9487(m, t, c)
	a = m.M
	G = kx
	goto aW
c6:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto da
	}
	kE = m.G8
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, e3, kF)
	a = m.M
	if kG == 0 {
		cH = p
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	e4 = Fn9372(m, cm)
	a = m.M
	if e4 == 0 {
		cH = p
		goto O
	}
	aq = e4
	goto aZ
a4:
	kQ = m.Env.PyList_Append(m, d, H)
	a = m.M
	if kQ != -1 {
		goto aI
	}
	bO = 439
	bP = H
	goto o
c1:
	kT = m.G15
	if cp != kT {
		goto s
	}
	if c == a0 {
		goto r
	}
	kU = m.Env.PyUnicode_Equal(m, c, a0)
	a = m.M
	fq = base.B2i32(kU != 0)
	goto aP
cY:
	kZ = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cq = kZ
	goto cZ
cV:
	k5 = m.Env.PyObject_GetAttr(m, f, fr)
	a = m.M
	u = k5
	goto cW
cX:
	ft = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+56))
	if fv == 0 {
		goto a5
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw == 0 {
		goto a5
	}
	k6 = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, u, c)
	a = m.M
	J = k6
a6:
	if J != 0 {
		goto db
	}
	bO = 441
	bP = u
	goto o
a5:
	if fu == 0 {
		goto dc
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if k7 != 0 {
		k8 = Fn9486(m, u, c)
		a = m.M
		J = k8
		goto a6
	}
dc:
	k9 = Fn9487(m, u, c)
	a = m.M
	J = k9
	goto a6
db:
	fx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fx {
		goto a7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fy
	if fy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	la = m.G1
	cr = 0
	fz = 441
	bD = m.Env.PyObject_Str(m, J)
	a = m.M
	if bD == cr {
		W = fz
		X = J
		Y = cr
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[485])))
	lc = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ld = m.G15
	if lc == ld {
		q = bD
		goto dd
	}
	fA = Fn9488(m, bD, lb)
	a = m.M
	if fA == 0 {
		W = fz
		X = J
		Y = cr
		goto c
	}
	q = fA
dd:
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto a8
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	fD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+87)))
	if le&1 == 0 {
		goto de
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		at = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fE + 1
	at = e
	goto p
de:
	fF = *(*int32)(unsafe.Add(a, uint32(fD)+48))
	if fF == 0 {
		goto R
	}
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if fG == 0 {
		goto R
	}
	bE = m.T0[fG].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bE == 0 {
		goto R
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lg = m.G11
	if lf == lg {
		at = bE
		goto p
	}
	fH = Fn9481(m, bE)
	a = m.M
	if fH != 0 {
		at = fH
		goto p
	}
	fI = 0
	S = 441
	T = q
	U = fI
	V = fI
	goto d
R:
	fJ = 441
	cs = 0
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != cs {
		S = fJ
		T = q
		U = cs
		V = 0
		goto d
	}
	li = m.G1
	lj = m.G26
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+68582)
	a = m.M
	S = fJ
	T = q
	U = cs
	V = 0
	goto d
S:
	hL = cC
	hM = 443
	goto aF
a9:
	y = r
	ah = g
	ai = c
	aj = e
	ak = h
	al = cy
	am = 0
	an = aI
	goto e
ba:
	hg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hg {
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hh
	if hh != 0 {
		goto a
	}
	a4 = N
	goto f
aO:
	l4 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[498])))
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gn == 0 {
		goto df
	}
	l6 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, f, gm)
	a = m.M
	as = l6
dg:
	if as != 0 {
		goto dh
	}
	l = 444
	n = E
	goto b
bb:
	if fO == 0 {
		goto aO
	}
	goto Q
q:
	fK = 442
	K = m.Env.PyObject_RichCompare(m, c, a2, int32(2))
	a = m.M
	if K == 0 {
		l = fK
		n = E
		goto b
	}
	ls = m.G33
	if K == ls {
		goto bc
	}
	lt = m.G34
	if K == lt {
		goto bc
	}
	lu = m.G5
	if K != lu {
		goto di
	}
bc:
	lv = m.G33
	cu = base.B2i32(K == lv)
dj:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto bd
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bd:
	fN = 0
	if cu < fN {
		cI = fK
		cJ = fN
		goto N
	}
	fO = cu
	goto bb
cR:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lo = m.G12
	if ct == lo {
		goto q
	}
	lp = m.G11
	if ct != lp {
		goto dk
	}
	if c == a2 {
		goto Q
	}
	goto q
dk:
	lq = m.G15
	if ct != lq {
		goto q
	}
	if c == a2 {
		goto Q
	}
	lr = m.Env.PyUnicode_Equal(m, c, a2)
	a = m.M
	fO = base.B2i32(lr != 0)
	goto bb
di:
	lw = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	cu = lw
	goto dj
cS:
	lC = m.Env.PyObject_GetAttr(m, f, fP)
	a = m.M
	v = lC
	goto cT
cU:
	fR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+52))
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+56))
	if fT == 0 {
		goto be
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if fU == 0 {
		goto be
	}
	lD = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	L = lD
bf:
	if L == 0 {
		cC = v
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fV {
		goto bg
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fW
	if fW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bg:
	lH = m.G1
	cv = 0
	fX = 443
	bF = m.Env.PyObject_Str(m, L)
	a = m.M
	if bF == cv {
		W = fX
		X = L
		Y = cv
		goto c
	}
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[485])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	lK = m.G15
	if lJ == lK {
		r = bF
		goto dl
	}
	fY = Fn9488(m, bF, lI)
	a = m.M
	if fY == 0 {
		W = fX
		X = L
		Y = cv
		goto c
	}
	r = fY
dl:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto bh
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bh:
	f1 = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[490])))
	cw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[499])))
	lM = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, lL, cw, lM)
	a = m.M
	if a3 == 0 {
		goto dm
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f2 {
		ar = a3
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f2 + 1
	ar = a3
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = 443
	aI = Fn9371(m, ar, ea, -2147483647)
	a = m.M
	if aI == cx {
		cD = r
		cE = cy
		cF = ar
		cG = cx
		goto P
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f5 {
		goto bj
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f6
	if f6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	lQ = m.G1
	bG = m.Env.PyObject_Str(m, aI)
	a = m.M
	if bG == 0 {
		goto a9
	}
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[485])))
	lS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lT = m.G15
	if lS == lT {
		ae = bG
		goto dn
	}
	f7 = Fn9488(m, bG, lR)
	a = m.M
	if f7 == 0 {
		goto a9
	}
	ae = f7
dn:
	f8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f8 {
		goto bk
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f9
	if f9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bk:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	ga = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	lW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	gc = 25
	gd = 31
	ge = 2
	gf = 7
	N = Fn9489(m, b+120, 3, lW+lX+1, gb<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(gb)>>(uint(ge)%32))&gf|(ga<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(ga)>>(uint(ge)%32))&gf))
	a = m.M
	if N == 0 {
		hI = r
		hJ = cy
		hK = ae
		goto aH
	}
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto bl
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bl:
	gi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gi {
		goto bm
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gj
	if gj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bm:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gk <= bH {
		goto bn
	}
	if bH <= gk>>1 {
		goto bn
	}
	gl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gl {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gl + 1
do:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH + 1
	lY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(lY+bH<<2))) = N
	goto ba
be:
	if fS == 0 {
		goto dp
	}
	lE = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if lE != 0 {
		lF = Fn9486(m, v, c)
		a = m.M
		L = lF
		goto bf
	}
dp:
	lG = Fn9487(m, v, c)
	a = m.M
	L = lG
	goto bf
dm:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto dq
	}
	lN = m.G8
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, f3, lO)
	a = m.M
	if lP == 0 {
		cC = r
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	f4 = Fn9372(m, cw)
	a = m.M
	if f4 == 0 {
		cC = r
		goto S
	}
	ar = f4
	goto bi
bn:
	lZ = m.Env.PyList_Append(m, d, N)
	a = m.M
	if lZ != -1 {
		goto ba
	}
	bO = 443
	bP = N
	goto o
df:
	l7 = m.Env.PyObject_GetAttr(m, f, gm)
	a = m.M
	as = l7
	goto dg
dh:
	gp = 0
	gq = m.Env.PySequence_Contains(m, as, c)
	a = m.M
	if !(gp <= gq) {
		hD = 444
		hE = as
		hF = gp
		goto aJ
	}
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		goto bo
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	if gq != 1 {
		goto dr
	}
	l8 = m.G33
	if e == l8 {
		goto bp
	}
	l9 = m.G34
	if e == l9 {
		goto bp
	}
	ma = m.G5
	if e != ma {
		goto ds
	}
bp:
	mb = m.G33
	gX = base.B2i32(e == mb)
dt:
	if gX == 0 {
		goto a
	}
	my = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[487])))
	mz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if gZ == 0 {
		goto du
	}
	mA = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, f, gY)
	a = m.M
	x = mA
dv:
	if x != 0 {
		goto dw
	}
	l = 446
	n = 0
	goto b
dr:
	mc = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[487])))
	md = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gw == 0 {
		goto dx
	}
	me = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, f, gv)
	a = m.M
	w = me
dy:
	if w != 0 {
		goto dz
	}
	l = 448
	n = 0
	goto b
ds:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gt <= gu {
		gX = gu
		goto dt
	}
	l = 445
	n = gt
	goto b
dx:
	mf = m.Env.PyObject_GetAttr(m, f, gv)
	a = m.M
	w = mf
	goto dy
dz:
	gx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+52))
	gz = *(*int32)(unsafe.Add(a, uint32(gx)+56))
	if gz == 0 {
		goto bq
	}
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	if gA == 0 {
		goto bq
	}
	mg = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, w, c)
	a = m.M
	O = mg
br:
	if O != 0 {
		goto dA
	}
	bO = 448
	bP = w
	goto o
bq:
	if gy == 0 {
		goto dB
	}
	mh = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if mh != 0 {
		mi = Fn9486(m, w, c)
		a = m.M
		O = mi
		goto br
	}
dB:
	mj = Fn9487(m, w, c)
	a = m.M
	O = mj
	goto br
dA:
	gB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gB {
		goto bs
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gC
	if gC != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	mk = m.G1
	cz = 0
	gD = 448
	bI = m.Env.PyObject_Str(m, O)
	a = m.M
	if bI == cz {
		W = gD
		X = O
		Y = cz
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[485])))
	mm = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	mn = m.G15
	if mm == mn {
		P = bI
		goto dC
	}
	gE = Fn9488(m, bI, ml)
	a = m.M
	if gE == 0 {
		W = gD
		X = O
		Y = cz
		goto c
	}
	P = gE
dC:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto bt
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bt:
	mo = m.G1
	gH = 448
	cA = 0
	bJ = m.Env.PyObject_Str(m, e)
	a = m.M
	if bJ == cA {
		goto bu
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[485])))
	mq = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	mr = m.G15
	if mq == mr {
		af = bJ
		goto dD
	}
	gI = Fn9488(m, bJ, mp)
	a = m.M
	if gI == 0 {
		goto bu
	}
	af = gI
dD:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	mu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gL = 25
	gM = 31
	gN = 2
	gO = 7
	Q = Fn9489(m, b+120, 3, mu+mv+1, gK<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gK)>>(uint(gN)%32))&gO|(gJ<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gJ)>>(uint(gN)%32))&gO))
	a = m.M
	if Q != 0 {
		goto dE
	}
	S = gH
	T = P
	U = af
	V = cA
	goto d
bu:
	S = gH
	T = P
	U = 0
	V = cA
	goto d
dE:
	gP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gP {
		goto bv
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gQ
	if gQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bv:
	gR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gR {
		goto bw
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gS
	if gS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bw:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gT <= bK {
		goto bx
	}
	if bK <= gT>>1 {
		goto bx
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gU {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gU + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK + 1
	mw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mw+bK<<2))) = Q
dG:
	gV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gV {
		goto a
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gW
	if gW != 0 {
		goto a
	}
	a4 = Q
	goto f
bx:
	mx = m.Env.PyList_Append(m, d, Q)
	a = m.M
	if mx != -1 {
		goto dG
	}
	hy = 448
	hz = Q
	goto aL
du:
	mB = m.Env.PyObject_GetAttr(m, f, gY)
	a = m.M
	x = mB
	goto dv
dw:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+52))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+56))
	if g2 == 0 {
		goto by
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 == 0 {
		goto by
	}
	mC = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, x, c)
	a = m.M
	k = mC
bz:
	g4 = 0
	if k == g4 {
		hf = x
		goto bA
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g5 {
		goto bB
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	mG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mH = m.G15
	if mG != mH {
		goto dH
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if g7 <= 1073741823 {
		goto dI
	}
	s = k
T:
	hb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hb <= bM {
		goto bC
	}
	if bM <= hb>>1 {
		goto bC
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hc + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mJ+bM<<2))) = s
dK:
	hd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hd {
		goto a
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	if he != 0 {
		goto a
	}
	a4 = s
	goto f
by:
	if g1 == 0 {
		goto dL
	}
	mD = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	if mD != 0 {
		mE = Fn9486(m, x, c)
		a = m.M
		k = mE
		goto bz
	}
dL:
	mF = Fn9487(m, x, c)
	a = m.M
	k = mF
	goto bz
bA:
	S = 446
	T = hf
	U = 0
	V = g4
	goto d
bD:
	if 1073741823 < cB {
		s = bL
		goto T
	}
	ha = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ha
	if ha != 0 {
		s = bL
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = bL
	goto T
dH:
	g9 = m.Env.PyObject_Str(m, k)
	a = m.M
	if g9 != 0 {
		goto dM
	}
	W = 446
	X = k
	Y = 0
	goto c
dI:
	g8 = g7 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = g8
	cB = g8
	bL = k
	goto bD
dM:
	mI = *(*int32)(unsafe.Add(a, uint32(k)))
	cB = mI
	bL = g9
	goto bD
bC:
	mK = m.Env.PyList_Append(m, d, s)
	a = m.M
	if mK == -1 {
		hf = s
		goto bA
	}
	goto dK
cQ:
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	hm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	mP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	R = Fn9489(m, b+120, 3, mP+mQ+1, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hm<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hm)>>(uint(hq)%32))&hr))
	a = m.M
	if R == 0 {
		S = hk
		T = q
		U = ag
		V = hl
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto bE
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bE:
	hu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hu {
		goto bF
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hv
	if hv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bF:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hw <= bN {
		goto bG
	}
	if bN <= hw>>1 {
		goto bG
	}
	hx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hx + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN + 1
	mR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mR+bN<<2))) = R
	goto aK
bG:
	mS = m.Env.PyList_Append(m, d, R)
	a = m.M
	if mS != -1 {
		goto aK
	}
	hy = 441
	hz = R
	goto aL
J:
	c1 = cK
	c2 = cM
	c3 = b
	c4 = g
	c5 = h
	c6 = br
	c7 = d
	c8 = 451
	c9 = aa
	goto B
cn:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto dO
	}
	mX = m.G8
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, hS, mY)
	a = m.M
	if mZ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	hT = Fn9372(m, cN)
	a = m.M
	if hT == 0 {
		goto J
	}
	Z = hT
	goto ar
co:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hU {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hU + 1
dP:
	hV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hV + 1
dQ:
	hW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hW {
		goto bH
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hX
	if hX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bH:
	a6 = cO
	aJ = cP
	hY = b + 136
	hZ = 2
	goto cp
cr:
	h9 = 99017
	goto cs
}
func Fn11778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eK, kF, kG, kH, kI, eL, eM, kJ, kK, eN, eO, kL, kM, eP, eQ int64
	var kN, b, dt, kO, du, dv, eR, dw, eS, dx, eT, dy, eU, kP, kQ, eV int32
	var kR, eW, kS, eX, cb, eY, kT, eZ, kU, e0, cc, kV, dz, kW, dA, cd int32
	var e1, e2, ce, e3, dB, dC, dD, e4, dE, e5, kX, e6, kY, e7, dF, kZ int32
	var e8, k0, e9, bc, k1, fa, fb, k2, k3, k4, T, U, f, fc, fd, fe int32
	var k5, dG, k6, bd, ff, k7, fg, fh, k8, k9, la, dH, lb, dI, be, fi int32
	var lc, ld, dJ, le, lf, s, fj, fk, lg, lh, fl, ap, fm, fn, fo, fp int32
	var li, lj, lk, fq, fr, g, fs, ll, dK, lm, bf, ft, fu, ln, lo, lp int32
	var fv, I, lq, fw, lr, fx, ls, lt, J, fy, fz, fA, lu, lv, dL, dM int32
	var fB, fC, fD, fE, fF, bg, aq, fG, t, fH, fI, fJ, fK, dN, lw, lx int32
	var ly, fL, fM, fN, lz, dO, cf, fO, c, fP, lA, dP, lB, bh, fQ, fR int32
	var lC, lD, lE, fS, K, lF, fT, lG, fU, lH, lI, L, N, fV, fW, lJ int32
	var lK, dQ, dR, fX, fY, fZ, f0, ar, bi, f1, f2, lL, lM, i, f3, f4 int32
	var f5, f6, dS, f7, lN, dT, lO, bj, f8, f9, lP, lQ, lR, ga, O, lS int32
	var gb, lT, gc, lU, lV, X, as, gd, ge, gf, gg, gh, gi, gj, cg, gk int32
	var gl, gm, l, dU, gn, gp, gq, lW, dV, bk, gr, dW, lX, j, gs, gt int32
	var gu, gv, gw, lY, lZ, at, gx, gy, gz, bl, o, gA, gB, gC, l4, gD int32
	var l5, l6, l7, l8, bm, dX, gE, gF, l9, gG, ma, mb, mc, md, me, gH int32
	var mf, gI, mg, bn, gJ, mh, gK, ch, gL, gM, gN, ci, mi, cj, gO, mj int32
	var mk, gP, ml, dY, mm, bo, gQ, gR, mn, mo, mp, gS, v, gT, gU, mq int32
	var mr, bp, gV, gW, bq, ms, mt, dZ, d0, gX, gY, gZ, g0, g1, br, g2 int32
	var au, P, g3, g4, g5, g6, g7, g8, g9, ck, ha, mu, mv, hb, hc, hd int32
	var mw, mx, d1, cl, he, bs, my, mz, d2, hf, hg, hh, k, hi, h, mA int32
	var d3, hj, mB, mC, d4, d5, hk, hl, mD, hm, cm, bt, w, d6, d, hn int32
	var mE, e, ho, hp, hq, hr, hs, mF, mG, av, ht, hu, p, hv, hw, hx int32
	var mH, hy, mI, mJ, mK, mL, bu, d7, hz, hA, mM, hB, mN, mO, mP, mQ int32
	var mR, hC, mS, hD, mT, bv, hE, mU, hF, hG, cn, hH, hI, hJ, co, mV int32
	var cp, hK, mW, mX, hL, hM, mY, mZ, x, hN, hO, hP, cq, hQ, hR, m0 int32
	var m1, n, hS, d8, hT, hU, hV, hW, hX, hY, m2, d9, m3, bw, hZ, h0 int32
	var m4, m5, m6, h1, r, h2, h3, m7, m8, cr, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, m9, na, nb, nc, bx, q, ic, id, ie, ig, nd, ne, aw, ea int32
	var ih, ii, ij, nf, ng, nh, ni, nj, nk, nl, nm, ik, il, nn, ax, Q int32
	var im, no, np, ay, eb, in, io, ip, nq, nr, ns, nt, nu, nv, nw, nx int32
	var iq, ir, ny, az, is, Y, it, aA, iu, iv, iw, ec, nz, nA, by, nB int32
	var u, ix, iy, iz, iA, iB, iC, nC, nD, iD, iE, iF, nE, ed, cs, iG int32
	var V, ee, W, iH, iI, iJ, iK, iL, iM, nF, iN, ef, nG, nH, iO, nI int32
	var nJ, nK, nL, eg, iP, R, iQ, iR, iS, iT, iU, ct, iV, nM, nN, nO int32
	var nP, nQ, nR, nS, iW, iX, iY, nT, nU, aB, eh, iZ, i0, i1, nV, nW int32
	var nX, nY, nZ, n0, n1, n2, i2, i3, n3, aC, Z, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, jd, cu, cv, je, n4, n5, ei, cw, cx, cy, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, aD, aa, ab, aE, aF, cz, jq int32
	var jr, js, ej, aG, aH, aI, aJ, cA, cB, cC, cD, jt, ju, jv, jw, jx int32
	var jy, jz, jA, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, jB, cO, cP int32
	var cQ, ek, el, cR, jC, jD, jE, jF, cS, em, en, eo, ep, eq, er, es int32
	var et, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, eu, ac, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, jS, jT, bM, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, jU, jV, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, jW, jX, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, jY, jZ, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, j0 int32
	var j1, j2, j3, eH, eI, eJ, b0, j4, j5, bb, y, z, A, B, C, D int32
	var E, F, G, H, j6, b1, b2, S, b3, b4, dj, b5, b6, b7, b8, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, dk int32
	var kn, ko, dl, kp, kq, dm, kr, ks, dn, kt, ku, kv, do, n6, n7, n8 int32
	var dp, kw, kx, dq, ky, kz, dr, kA, kB, ds, kC, kD, kE, b9, ca int32
	var n9, oa, ob float64
	_, _, _, _ = k1, k4, nS, n8
	eK = 0
	kN = m.G0
	b = kN - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	dt = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kO
	kF = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kG
	if l3 == 0 {
		goto ac
	}
	du = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if du < 0 {
		goto t
	}
	if du == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto by
	default:
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 51238
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc + 26280
	k1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bA
	}
	fa = bc + 7019
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	if l2 < 2 {
		goto bC
	}
	fb = 4
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	k2 = m.G26
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, bc+98397, b)
	a = m.M
j:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dq == 0 {
		goto u
	}
	ky = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ky {
		goto u
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kz
	if kz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
u:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dr == 0 {
		goto v
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kA {
		goto v
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kB
	if kB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
v:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ds == 0 {
		goto w
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kC {
		goto w
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kD
	if kD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
w:
	kE = m.G1
	Fn11639(m, kE+51231, 211, kE+3007)
	a = m.M
	b9 = 0
	ca = b
k:
	m.G0 = ca + 128
	return b9
t:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dp == 0 {
		goto j
	}
	kw = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kw {
		goto j
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kx
	if kx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do + 51238
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do + 26280
	n6 = m.G26
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, do+98397, b+48)
	a = m.M
	goto t
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fc + 1
bE:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fe = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[503])))
	dG = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[504])))
	k6 = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, k5, dG, k6)
	a = m.M
	if bd == 0 {
		goto bF
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ff < 1073741824 {
		goto bG
	}
	k7 = m.G5
	if bd == k7 {
		goto x
	}
	g = 0
d:
	fs = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[503])))
	dK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[504])))
	lm = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ll, dK, lm)
	a = m.M
	if bf == 0 {
		goto bH
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ft {
		I = bf
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ft + 1
	I = bf
ai:
	lq = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[505])))
	lr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fx == 0 {
		goto bI
	}
	ls = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, I, fw)
	a = m.M
	J = ls
bJ:
	if J != 0 {
		goto bK
	}
	fy = 0
	gg = I
	gh = fy
	gi = 225
	gj = fy
bL:
	cg = 0
	jt = gg
	ju = cg
	jv = cg
	jw = gh
	jx = cg
	jy = gi
	jz = gj
	jA = cg
bM:
	cE = jt
	cF = ju
	cG = 0
	cH = jv
	cI = jw
	cJ = f
	cK = jx
	cL = jy
	cM = jz
	cN = jA
y:
	jB = 0
	cT = cE
	cU = cF
	cV = cG
	cW = cH
	cX = cI
	cY = cJ
	cZ = g
	c0 = cK
	c1 = cL
	c2 = cM
	c3 = jB
	c4 = jB
	c5 = cN
bN:
	jW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jW {
		bN = cU
		bO = cV
		bP = b
		bQ = cW
		bR = cX
		bS = cY
		bT = cZ
		bU = c0
		bV = c1
		bW = c2
		bX = c3
		bY = c4
		bZ = c5
		goto z
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jX
	if jX != 0 {
		bN = cU
		bO = cV
		bP = b
		bQ = cW
		bR = cX
		bS = cY
		bT = cZ
		bU = c0
		bV = c1
		bW = c2
		bX = c3
		bY = c4
		bZ = c5
		goto z
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bN = cU
	bO = cV
	bP = b
	bQ = cW
	bR = cX
	bS = cY
	bT = cZ
	bU = c0
	bV = c1
	bW = c2
	bX = c3
	bY = c4
	bZ = c5
z:
	if bO == 0 {
		ad = bN
		ae = bP
		af = bQ
		ag = bR
		ah = bS
		ai = bT
		aj = bU
		ak = bV
		al = bW
		am = bX
		an = bY
		ao = bZ
		goto A
	}
	c6 = bN
	c7 = bO
	c8 = bP
	c9 = bQ
	da = bR
	db = bS
	dc = bT
	dd = bU
	de = bV
	df = bW
	dg = bX
	dh = bY
	di = bZ
bO:
	jY = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jY {
		ad = c6
		ae = c8
		af = c9
		ag = da
		ah = db
		ai = dc
		aj = dd
		ak = de
		al = df
		am = dg
		an = dh
		ao = di
		goto A
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jZ
	if jZ != 0 {
		ad = c6
		ae = c8
		af = c9
		ag = da
		ah = db
		ai = dc
		aj = dd
		ak = de
		al = df
		am = dg
		an = dh
		ao = di
		goto A
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	ad = c6
	ae = c8
	af = c9
	ag = da
	ah = db
	ai = dc
	aj = dd
	ak = de
	al = df
	am = dg
	an = dh
	ao = di
A:
	if an == 0 {
		goto B
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < j0 {
		goto B
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = j1
	if j1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	if am == 0 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j2 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j3
	if j3 != 0 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
	E = aj
	F = ak
	G = al
	H = ao
a:
	j6 = m.G1
	Fn11639(m, j6+51231, F, j6+3007)
	a = m.M
	b1 = 0
	b2 = y
	S = z
	b3 = A
	b4 = B
	dj = C
	b5 = D
	b6 = E
	b7 = G
	b8 = H
bP:
	if b5 == 0 {
		goto C
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < j7 {
		goto C
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = j8
	if j8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
C:
	if b4 == 0 {
		goto D
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < j9 {
		goto D
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ka
	if ka != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
D:
	if b7 == 0 {
		goto E
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kb {
		goto E
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kc
	if kc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
E:
	if b3 == 0 {
		goto F
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kd {
		goto F
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ke
	if ke != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
F:
	if b2 == 0 {
		goto G
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kf {
		goto G
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kg
	if kg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	if b8 == 0 {
		goto H
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kh {
		goto H
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ki
	if ki != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
H:
	if b6 == 0 {
		goto I
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kj {
		goto I
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kk
	if kk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
I:
	kl = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kl {
		goto aj
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = km
	if km != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aj:
	dk = *(*int32)(unsafe.Add(a, uint32(S)+80))
	if dk == 0 {
		goto J
	}
	kn = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kn {
		goto J
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ko
	if ko != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
J:
	dl = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if dl == 0 {
		goto K
	}
	kp = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kp {
		goto K
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kq
	if kq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if dm == 0 {
		goto L
	}
	kr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kr {
		goto L
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ks
	if ks != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
L:
	dn = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if dn == 0 {
		b9 = b1
		ca = S
		goto k
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kt {
		b9 = b1
		ca = S
		goto k
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = ku
	if ku != 0 {
		b9 = b1
		ca = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	b9 = b1
	ca = S
	goto k
ac:
	dA = 0
	switch l2 + -2 {
	case 0:
		dB = dA
		dC = dA
		goto ak
	case 1:
		e2 = dA
		goto al
	case 2:
		goto bQ
	default:
		goto bz
	}
ad:
	kP = m.G1
	kQ = Fn11735(m, l3, l1+l2<<2, b+96, b+80, l2, du, kP+51238)
	a = m.M
	if kQ < 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eV != 0 {
		cb = eV
		goto bR
	}
	kR = m.G34
	eW = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < eW {
		goto bS
	}
	kS = m.G34
	*(*int32)(unsafe.Add(a, uint32(kS))) = eW + 1
bS:
	eX = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eX
	cb = eX
bR:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eY != 0 {
		cc = eY
		goto bT
	}
	kT = m.G34
	eZ = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < eZ {
		goto bU
	}
	kU = m.G34
	*(*int32)(unsafe.Add(a, uint32(kU))) = eZ + 1
bU:
	e0 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e0
	cc = e0
bT:
	if 1 < uint32(l2) {
		T = cb
		U = cc
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if kV == 0 {
		kv = l2
		goto ah
	}
	dz = l2 + 1
	if dz == 2 {
		T = cb
		U = cc
		goto c
	}
	kW = *(*int32)(unsafe.Add(a, uint32(b+80+dz<<2)))
	if kW == 0 {
		kv = dz
		goto ah
	}
	T = cb
	U = cc
	goto c
ae:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eU + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dy
	goto ad
af:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < eT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = eT + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	goto ae
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	goto af
by:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eR + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dv
	goto ag
ak:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < e4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = e4 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e5 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = e5 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
	if dB != 0 {
		dF = dB
		goto b1
	}
	kX = m.G34
	e6 = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < e6 {
		goto b2
	}
	kY = m.G34
	*(*int32)(unsafe.Add(a, uint32(kY))) = e6 + 1
b2:
	e7 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e7
	dF = e7
b1:
	if dC != 0 {
		T = dF
		U = dC
		goto c
	}
	kZ = m.G34
	e8 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < e8 {
		goto b3
	}
	k0 = m.G34
	*(*int32)(unsafe.Add(a, uint32(k0))) = e8 + 1
b3:
	e9 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	T = dF
	U = e9
	goto c
al:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < e3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = e3 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	dB = ce
	dC = e2
	goto ak
bQ:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < e1 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = e1 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	e2 = cd
	goto al
bA:
	fa = bc + 7679
	goto bB
bC:
	fb = 2
	goto bD
am:
	bb = 0
	y = bb
	z = b
	A = bb
	B = bb
	C = f
	D = bb
	E = j4
	F = j5
	G = bb
	H = bb
	goto a
an:
	j4 = 0
	j5 = 219
	goto am
M:
	b0 = 0
	y = b0
	z = b
	A = b0
	B = b0
	C = f
	D = eH
	E = eI
	F = eJ
	G = b0
	H = b0
	goto a
e:
	if aY == 0 {
		bN = aZ
		bO = a0
		bP = b
		bQ = a1
		bR = a2
		bS = a3
		bT = a4
		bU = a5
		bV = a6
		bW = a7
		bX = a8
		bY = a9
		bZ = ba
		goto z
	}
	cT = aY
	cU = aZ
	cV = a0
	cW = a1
	cX = a2
	cY = a3
	cZ = a4
	c0 = a5
	c1 = a6
	c2 = a7
	c3 = a8
	c4 = a9
	c5 = ba
	goto bN
l:
	jU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jU {
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aO
		a2 = aP
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = aV
		a9 = aW
		ba = aX
		goto e
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jV
	if jV != 0 {
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aO
		a2 = aP
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = aV
		a9 = aW
		ba = aX
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aY = aK
	aZ = aL
	a0 = aM
	a1 = aO
	a2 = aP
	a3 = aQ
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = aU
	a8 = aV
	a9 = aW
	ba = aX
	goto e
ao:
	if ex == 0 {
		aY = bM
		aZ = ev
		a0 = ew
		a1 = ey
		a2 = bM
		a3 = ez
		a4 = eA
		a5 = eB
		a6 = eC
		a7 = eD
		a8 = eE
		a9 = eF
		ba = eG
		goto e
	}
	aK = bM
	aL = ev
	aM = ew
	aN = ex
	aO = ey
	aP = bM
	aQ = ez
	aR = eA
	aS = eB
	aT = eC
	aU = eD
	aV = eE
	aW = eF
	aX = eG
	goto l
f:
	jS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jS {
		goto ap
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jT
	if jT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	bM = bD
	ev = bz
	ew = bA
	ex = bB
	ey = bC
	ez = bE
	eA = bF
	eB = bK
	eC = bG
	eD = bH
	eE = bI
	eF = bJ
	eG = bL
	goto ao
aq:
	eu = 0
	ac = jH
	bz = jI
	bA = eu
	bB = jJ
	bC = jK
	bD = jL
	bE = jM
	bF = jN
	bG = jO
	bH = jP
	bI = eu
	bJ = eu
	bK = jQ
	bL = jR
	goto f
N:
	jG = 0
	jH = em
	jI = en
	jJ = jG
	jK = eo
	jL = ep
	jM = f
	jN = eq
	jO = er
	jP = es
	jQ = jG
	jR = et
	goto aq
ar:
	cS = 0
	em = jC
	en = cS
	eo = cS
	ep = jD
	eq = jE
	er = jF
	es = cS
	et = cS
	goto N
x:
	dJ = 0
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[506])))
	s = Fn11632(m, lf, dJ, dJ)
	a = m.M
	if s != 0 {
		goto b6
	}
	j4 = dJ
	j5 = 220
	goto am
as:
	if 1073741823 < dI {
		goto at
	}
	fi = dI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fi
	if fi != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	lc = m.G5
	if be == lc {
		goto x
	}
	g = 0
	goto d
bF:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto b7
	}
	k8 = m.G8
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fh, k9)
	a = m.M
	if la == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dH = Fn11659(m, dG)
	a = m.M
	if dH == 0 {
		goto an
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = lb
	be = dH
	goto as
bG:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg
	dI = fg
	be = bd
	goto as
at:
	ld = m.G5
	if be == ld {
		goto x
	}
	g = 0
	goto d
b6:
	fj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fj {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fj + 1
b8:
	fk = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	fl = 0
	ap = m.Env.PyObject_VectorcallMethod(m, lh, b+96, int32(-2147483646), fl)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fm {
		goto au
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fn
	if fn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if ap == 0 {
		eH = s
		eI = fl
		eJ = 222
		goto M
	}
	fo = 0
	fp = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[503])))
	lj = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[504])))
	lk = m.Env.PyDict_SetItem(m, li, lj, ap)
	a = m.M
	if !(fo <= lk) {
		jC = ap
		jD = fo
		jE = s
		jF = 222
		goto ar
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		g = s
		goto d
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		g = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = s
	goto d
av:
	eH = g
	eI = 0
	eJ = 225
	goto M
bH:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto b9
	}
	ln = m.G8
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_GivenExceptionMatches(m, fu, lo)
	a = m.M
	if lp == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fv = Fn11659(m, dK)
	a = m.M
	if fv == 0 {
		goto av
	}
	I = fv
	goto ai
bI:
	lt = m.Env.PyObject_GetAttr(m, I, fw)
	a = m.M
	J = lt
	goto bJ
O:
	cR = 0
	y = cR
	z = b
	A = cR
	B = c
	C = f
	D = g
	E = el
	F = 226
	G = cR
	H = cR
	goto a
m:
	ek = 0
	y = ek
	z = b
	A = ek
	B = c
	C = cO
	D = g
	E = cP
	F = cQ
	G = i
	H = ek
	goto a
aw:
	cO = f
	cP = dS
	cQ = 228
	goto m
ca:
	gk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gk {
		goto ax
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gl
	if gl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	if gf == 0 {
		goto cb
	}
	gm = 0
	l = m.Env.PyList_New(m, gm)
	a = m.M
	if l != 0 {
		goto cc
	}
	cO = f
	cP = gm
	cQ = 229
	goto m
bK:
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto ay
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	lu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lv = m.G32
	if lu == lv {
		goto cd
	}
	fF = b + 100
	bg = J
	aq = 0
	fG = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	t = Fn11643(m, bg, fF, fG)
	a = m.M
	if aq == 0 {
		goto P
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fH {
		goto P
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fI
	if fI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
P:
	fJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
az:
	dN = 0
	if t != 0 {
		goto cf
	}
	eH = g
	eI = dN
	eJ = 225
	goto M
cd:
	dL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fB {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = fB + 1
cg:
	fC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < fC {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = fC + 1
ch:
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	fF = b + 96
	bg = dL
	aq = dM
	fG = 2
	goto ce
cf:
	lw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lx = m.G22
	if lw != lx {
		goto aB
	}
	ly = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, t)
	a = m.M
	if ly == 0 {
		goto aB
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if fL <= 1073741823 {
		goto ci
	}
	c = t
Q:
	fP = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[503])))
	dP = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[504])))
	lB = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lA, dP, lB)
	a = m.M
	if bh == 0 {
		goto cj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fQ {
		K = bh
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fQ + 1
	K = bh
aC:
	lF = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[509])))
	lG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fU == 0 {
		goto ck
	}
	lH = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, K, fT)
	a = m.M
	L = lH
cl:
	if L != 0 {
		goto cm
	}
	N = 0
	aK = N
	aL = N
	aM = N
	aN = K
	aO = N
	aP = c
	aQ = f
	aR = g
	aS = N
	aT = 226
	aU = N
	aV = N
	aW = N
	aX = N
	goto l
aD:
	if 1073741823 < dO {
		c = cf
		goto Q
	}
	fO = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fO
	if fO != 0 {
		c = cf
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = cf
	goto Q
aB:
	fN = m.Env.PySequence_List(m, t)
	a = m.M
	if fN != 0 {
		goto cn
	}
	jC = t
	jD = 0
	jE = g
	jF = 225
	goto ar
ci:
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	dO = fM
	cf = t
	goto aD
cn:
	lz = *(*int32)(unsafe.Add(a, uint32(t)))
	dO = lz
	cf = fN
	goto aD
cj:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto co
	}
	lC = m.G8
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, fR, lD)
	a = m.M
	if lE == 0 {
		el = dN
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fS = Fn11659(m, dP)
	a = m.M
	if fS == 0 {
		el = dN
		goto O
	}
	K = fS
	goto aC
ck:
	lI = m.Env.PyObject_GetAttr(m, K, fT)
	a = m.M
	L = lI
	goto cl
cm:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	lJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lK = m.G32
	if lJ == lK {
		goto cp
	}
	ar = 0
	bi = L
	f1 = b + 100
	f2 = -2147483646
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fd
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lM
	i = Fn11643(m, bi, f1, f2)
	a = m.M
	if ar == 0 {
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f3 {
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f4
	if f4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f5 {
		goto aF
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f6
	if f6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	dS = 0
	if i == dS {
		el = dS
		goto O
	}
	f7 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[503])))
	dT = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[511])))
	lO = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lN, dT, lO)
	a = m.M
	if bj == 0 {
		goto cr
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f8 {
		O = bj
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = f8 + 1
	O = bj
aG:
	lS = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[512])))
	lT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if gc == 0 {
		goto cs
	}
	lU = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, O, gb)
	a = m.M
	X = lU
ct:
	if X != 0 {
		goto cu
	}
	as = 0
	c6 = as
	c7 = O
	c8 = b
	c9 = as
	da = c
	db = f
	dc = g
	dd = as
	de = 228
	df = i
	dg = as
	dh = as
	di = as
	goto bO
cp:
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < fX {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = fX + 1
cv:
	fY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < fY {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fY + 1
cw:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto aH
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	ar = dR
	bi = dQ
	f1 = b + 96
	f2 = 3
	goto cq
cr:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cx
	}
	lP = m.G8
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, f9, lQ)
	a = m.M
	if lR == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	ga = Fn11659(m, dT)
	a = m.M
	if ga == 0 {
		goto aw
	}
	O = ga
	goto aG
cs:
	lV = m.Env.PyObject_GetAttr(m, O, gb)
	a = m.M
	X = lV
	goto ct
cu:
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	gf = m.Env.PyObject_IsInstance(m, f, X)
	a = m.M
	if gf != -1 {
		goto ca
	}
	gg = X
	gh = c
	gi = 228
	gj = i
	goto bL
n:
	jt = c
	ju = j
	jv = l
	jw = c
	jx = 0
	jy = cC
	jz = i
	jA = cD
	goto bM
o:
	cE = c
	cF = e
	cG = cA
	cH = h
	cI = c
	cJ = k
	cK = w
	cL = cB
	cM = i
	cN = d
	goto y
aJ:
	cE = c
	cF = e
	cG = cq
	cH = h
	cI = c
	cJ = k
	cK = n
	cL = 245
	cM = i
	cN = d
	goto y
b:
	aK = c
	aL = e
	aM = aG
	aN = r
	aO = h
	aP = c
	aQ = k
	aR = g
	aS = n
	aT = aH
	aU = i
	aV = aI
	aW = aJ
	aX = d
	goto l
S:
	aG = 0
	aH = ee
	aI = ej
	aJ = W
	goto b
p:
	cz = m.Env.PyList_AsTuple(m, aa)
	a = m.M
	if cz != 0 {
		goto cy
	}
	y = aD
	z = b
	A = aa
	B = c
	C = ab
	D = g
	E = aE
	F = 251
	G = i
	H = aF
	goto a
aK:
	aD = jl
	aa = jm
	ab = jn
	aE = jo
	aF = jp
	goto p
aL:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	jl = jg
	jm = jh
	jn = ji
	jo = jj
	jp = jk
	goto aK
cb:
	my = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my)+87)))
	if mz&4 != 0 {
		k = f
		goto aM
	}
	d2 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d2 != 0 {
		goto cz
	}
	cO = f
	cP = 0
	cQ = 237
	goto m
cc:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		gp = dU
		goto cA
	}
	gn = dU + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gn
	gp = gn
cA:
	gq = 0
	lW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lW < 1 {
		d1 = gp
		cl = gq
		goto aN
	}
	dV = 0
	bk = dV
	gr = dV
	dW = dV
cB:
	lX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(lX+dW)))
	gs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gs {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gs + 1
cC:
	if bk == 0 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	gv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gv + 1
cD:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gw
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	at = m.Env.PyObject_VectorcallMethod(m, lZ, b+96, int32(-2147483647), gw)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gx {
		goto aO
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gy
	if gy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	gz = 231
	bl = 0
	if at == bl {
		cC = gz
		cD = bl
		goto n
	}
	o = Fn11767(m, at, -1, 1)
	a = m.M
	if o != 0 {
		goto cE
	}
	cE = c
	cF = j
	cG = at
	cH = l
	cI = c
	cJ = f
	cK = 0
	cL = gz
	cM = i
	cN = bl
	goto y
aN:
	if d1 <= 1073741823 {
		goto cF
	}
	aD = cl
	aa = l
	ab = f
	aE = gq
	aF = 0
	goto p
cG:
	mx = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = mx
	cl = j
	goto aN
cE:
	gA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gA {
		goto aP
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gB
	if gB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	gC = 1
	l4 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[514])))
	if o == gD {
		ch = gC
		goto U
	}
	l5 = m.G5
	if o == l5 {
		goto aQ
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l7 = m.G15
	if l6 != l7 {
		goto cH
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if l8 != 1 {
		goto aQ
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dX = bm & 32
	gE = int32(uint32(bm)>>2) & 7
	if gE == 1 {
		goto cI
	}
	if gE != 2 {
		goto cJ
	}
	if dX == 0 {
		goto cK
	}
	if bm&64 != 0 {
		goto cL
	}
	gF = 28
cM:
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(o+gF))))
	bn = l9
q:
	if bn == 37 {
		ch = gC
		goto U
	}
aQ:
	ch = 0
U:
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	if ch == 0 {
		goto cN
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	mi = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[514])))
	if gN <= ci {
		goto aS
	}
	if ci <= gN>>1 {
		goto aS
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gO {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gO + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ci + 1
	mj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mj+ci<<2))) = cj
r:
	hd = gr + 1
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hd < mw {
		bk = j
		gr = hd
		dW = dW + 4
		goto cB
	}
	goto cG
cH:
	gJ = 0
	mh = m.Env.PyObject_RichCompare(m, o, gD, int32(2))
	a = m.M
	gK = Fn11752(m, mh)
	a = m.M
	if gJ <= gK {
		ch = gK
		goto U
	}
	em = o
	en = j
	eo = l
	ep = c
	eq = g
	er = 231
	es = i
	et = gJ
	goto N
cJ:
	if dX == 0 {
		goto cP
	}
	if bm&64 != 0 {
		goto cQ
	}
	gH = 28
cR:
	gI = o + gH
cS:
	mg = *(*int32)(unsafe.Add(a, uint32(gI)))
	bn = mg
	goto q
cK:
	md = *(*int32)(unsafe.Add(a, uint32(o)+28))
	me = int32(*(*uint16)(unsafe.Add(a, uint32(md))))
	bn = me
	goto q
cI:
	if dX == 0 {
		goto cT
	}
	if bm&64 != 0 {
		goto cU
	}
	gG = 28
cV:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(o+gG))))
	bn = ma
	goto q
cL:
	gF = 20
	goto cM
cT:
	mb = *(*int32)(unsafe.Add(a, uint32(o)+28))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	bn = mc
	goto q
cU:
	gG = 20
	goto cV
cP:
	mf = *(*int32)(unsafe.Add(a, uint32(o)+28))
	gI = mf
	goto cS
cQ:
	gH = 20
	goto cR
cN:
	gP = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[503])))
	dY = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[515])))
	mm = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, ml, dY, mm)
	a = m.M
	if bo == 0 {
		goto cW
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gQ {
		v = bo
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gQ + 1
	v = bo
aT:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gT {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gT + 1
cX:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gU
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bp = m.Env.PyObject_VectorcallMethod(m, mr, b+96, int32(-2147483647), gU)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gV {
		goto aU
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gW
	if gW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aU:
	if bp != 0 {
		goto cY
	}
	bq = 0
	aK = c
	aL = j
	aM = bq
	aN = v
	aO = l
	aP = c
	aQ = f
	aR = g
	aS = bq
	aT = 234
	aU = i
	aV = bq
	aW = bq
	aX = bq
	goto l
aS:
	mk = m.Env.PyList_Append(m, l, cj)
	a = m.M
	if mk != -1 {
		goto r
	}
	cC = 232
	cD = bl
	goto n
aV:
	cC = 234
	cD = bl
	goto n
cW:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto cZ
	}
	mn = m.G8
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_GivenExceptionMatches(m, gR, mo)
	a = m.M
	if mp == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gS = Fn11659(m, dY)
	a = m.M
	if gS == 0 {
		goto aV
	}
	v = gS
	goto aT
cY:
	ms = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mt = m.G32
	if ms == mt {
		goto c0
	}
	g1 = -2147483644
	br = v
	g2 = b + 96 | 4
	au = 0
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	P = Fn11643(m, br, g2, g1)
	a = m.M
	if au == 0 {
		goto V
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g3 {
		goto V
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g4
	if g4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	g5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g5 {
		goto aW
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g6
	if g6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aW:
	g7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g7 {
		goto aX
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g8
	if g8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aX:
	if P != 0 {
		goto c2
	}
	cC = 234
	cD = 0
	goto n
c0:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gX + 1
c3:
	gY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gY {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gY + 1
c4:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gZ {
		goto aY
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g0
	if g0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	g1 = 5
	br = dZ
	g2 = b + 96
	au = d0
	goto c1
c2:
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if g9 <= ck {
		goto aZ
	}
	if ck <= g9>>1 {
		goto aZ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ha {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ha + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ck + 1
	mu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mu+ck<<2))) = P
c6:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto r
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto r
aZ:
	mv = m.Env.PyList_Append(m, l, P)
	a = m.M
	if mv != -1 {
		goto c6
	}
	em = P
	en = j
	eo = l
	ep = c
	eq = g
	er = 234
	es = i
	et = 0
	goto N
cF:
	he = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = he
	bs = 0
	if he == bs {
		jg = cl
		jh = l
		ji = f
		jj = bs
		jk = bs
		goto aL
	}
	aD = cl
	aa = l
	ab = f
	aE = bs
	aF = bs
	goto p
aM:
	hi = 0
	h = m.Env.PyList_New(m, hi)
	a = m.M
	if h != 0 {
		goto c7
	}
	cO = k
	cP = hi
	cQ = 238
	goto m
cz:
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hf + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(d2)+16)) = f
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto a0
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hh
	if hh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a0:
	k = d2
	goto aM
c7:
	mA = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[516])))
	hj = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < hj {
		d4 = d3
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = hj + 1
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[516])))
	d4 = mC
c9:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		hl = d5
		goto da
	}
	hk = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hk
	hl = hk
da:
	mD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= mD {
		goto db
	}
	hm = 0
	ei = hl
	cw = hm
	cx = hm
	cy = d4
dc:
	if 1073741823 < ei {
		jl = cw
		jm = h
		jn = k
		jo = cx
		jp = cy
		goto aK
	}
	jf = ei + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jf
	if jf != 0 {
		aD = cw
		aa = h
		ab = k
		aE = cx
		aF = cy
		goto p
	}
	jg = cw
	jh = h
	ji = k
	jj = cx
	jk = cy
	goto aL
db:
	cm = 0
	bt = cm
	w = cm
	d6 = cm
	d = d4
	hn = cm
dd:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(mE+d6)))
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ho {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ho + 1
de:
	if bt == 0 {
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hp {
		goto W
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hq
	if hq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
W:
	hr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hr {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hr + 1
df:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hs
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	av = m.Env.PyObject_VectorcallMethod(m, mG, b+96, int32(-2147483647), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ht {
		goto a1
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hu
	if hu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	if av != 0 {
		goto dg
	}
	cA = 0
	cB = 241
	goto o
dh:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = n5
	cw = e
	cx = cu
	cy = cv
	goto dc
dg:
	p = Fn11767(m, av, -1, 1)
	a = m.M
	if p == 0 {
		jH = av
		jI = e
		jJ = 0
		jK = h
		jL = c
		jM = k
		jN = g
		jO = 241
		jP = i
		jQ = w
		jR = d
		goto aq
	}
	hv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hv {
		goto a2
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hw
	if hw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a2:
	hx = 1
	mH = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[514])))
	if p == hy {
		cn = hx
		goto X
	}
	mI = m.G5
	if p == mI {
		goto a3
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mK = m.G15
	if mJ != mK {
		goto di
	}
	mL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mL != 1 {
		goto a3
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d7 = bu & 32
	hz = int32(uint32(bu)>>2) & 7
	if hz == 1 {
		goto dj
	}
	if hz != 2 {
		goto dk
	}
	if d7 == 0 {
		goto dl
	}
	if bu&64 != 0 {
		goto dm
	}
	hA = 28
dn:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(p+hA))))
	bv = mM
s:
	if bv == 37 {
		cn = hx
		goto X
	}
a3:
	cn = 0
X:
	hH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hH {
		goto a4
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hI
	if hI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	if cn == 0 {
		goto do
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	mV = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[514])))
	if hJ <= co {
		goto a5
	}
	if co <= hJ>>1 {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hK + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = co + 1
	mW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(mW+co<<2))) = cp
	cu = w
	cv = d
a6:
	je = hn + 1
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if je < n4 {
		bt = e
		w = cu
		d6 = d6 + 4
		d = cv
		hn = je
		goto dd
	}
	goto dh
di:
	hE = 0
	mU = m.Env.PyObject_RichCompare(m, p, hy, int32(2))
	a = m.M
	hF = Fn11752(m, mU)
	a = m.M
	if hE <= hF {
		cn = hF
		goto X
	}
	hG = 0
	bM = c
	ev = e
	ew = hE
	ex = p
	ey = h
	ez = k
	eA = g
	eB = w
	eC = 241
	eD = i
	eE = hG
	eF = hG
	eG = d
	goto ao
dk:
	if d7 == 0 {
		goto dq
	}
	if bu&64 != 0 {
		goto dr
	}
	hC = 28
ds:
	hD = p + hC
dt:
	mT = *(*int32)(unsafe.Add(a, uint32(hD)))
	bv = mT
	goto s
dl:
	mQ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(mQ))))
	bv = mR
	goto s
dj:
	if d7 == 0 {
		goto du
	}
	if bu&64 != 0 {
		goto dv
	}
	hB = 28
dw:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(p+hB))))
	bv = mN
	goto s
dm:
	hA = 20
	goto dn
du:
	mO = *(*int32)(unsafe.Add(a, uint32(p)+28))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	bv = mP
	goto s
dv:
	hB = 20
	goto dw
dq:
	mS = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hD = mS
	goto dt
dr:
	hC = 20
	goto ds
do:
	hL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hL {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hL + 1
dx:
	hM = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	x = m.Env.PyObject_VectorcallMethod(m, mZ, b+96, int32(-2147483646), int32(0))
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto a7
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a7:
	hP = 244
	cq = 0
	if x == cq {
		cA = cq
		cB = hP
		goto o
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hQ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hQ + 1
dy:
	hR = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	n = m.Env.PyObject_VectorcallMethod(m, m1, b+96, int32(-2147483646), int32(0))
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hS {
		goto Y
	}
	d8 = hS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		hU = d8
		goto dz
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hT {
		goto Y
	}
	hU = hT
dz:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hV
	if hV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if n == 0 {
		cA = cq
		cB = hP
		goto o
	}
	if w == 0 {
		goto Z
	}
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto Z
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hX
	if hX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	hY = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[503])))
	d9 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[515])))
	m3 = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, m2, d9, m3)
	a = m.M
	if bw == 0 {
		goto dA
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hZ {
		r = bw
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hZ + 1
	r = bw
a8:
	h2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h2 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h2 + 1
dB:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h3
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	cr = m.Env.PyObject_VectorcallMethod(m, m8, b+96, int32(-2147483647), h3)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h4 {
		goto a9
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h5
	if h5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a9:
	h6 = 0
	if cr != 0 {
		goto dC
	}
	h7 = 0
	aG = h7
	aH = 245
	aI = h6
	aJ = h7
	goto b
a5:
	mX = m.Env.PyList_Append(m, h, cp)
	a = m.M
	if mX != -1 {
		cu = w
		cv = d
		goto a6
	}
	cA = 0
	cB = 242
	goto o
dA:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto dD
	}
	m4 = m.G8
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, h0, m5)
	a = m.M
	if m6 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	h1 = Fn11659(m, d9)
	a = m.M
	if h1 == 0 {
		goto aJ
	}
	r = h1
	goto a8
dC:
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(h8)+56))
	if ia == 0 {
		goto ba
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	if ib == 0 {
		goto ba
	}
	m9 = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	bx = m9
bb:
	if bx != 0 {
		goto dE
	}
	aG = 0
	aH = 246
	aI = h6
	aJ = cr
	goto b
ba:
	if h9 == 0 {
		goto dF
	}
	na = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	if na != 0 {
		nb = Fn11765(m, k, d)
		a = m.M
		bx = nb
		goto bb
	}
dF:
	nc = Fn11766(m, k, d)
	a = m.M
	bx = nc
	goto bb
dE:
	q = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if q == 0 {
		ic = 0
		ac = bx
		bz = e
		bA = ic
		bB = r
		bC = h
		bD = c
		bE = k
		bF = g
		bG = 245
		bH = i
		bI = ic
		bJ = cr
		bK = n
		bL = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cr
	id = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < id {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = id + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = T
	ie = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ie {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ie + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = U
	ig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nd = m.G11
	ne = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[520])))
	if ig != nd {
		goto dI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ea&1 == 0 {
		goto dJ
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ih {
		Q = aw
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ih + 1
	Q = aw
bc:
	im = *(*int32)(unsafe.Add(a, uint32(d)+4))
	no = m.G11
	np = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[520])))
	if im != no {
		goto dK
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eb&1 == 0 {
		goto dL
	}
	in = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < in {
		Y = ay
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = in + 1
	Y = ay
bd:
	it = 249
	aA = Fn11768(m, Y, n, 0)
	a = m.M
	if aA != 0 {
		goto dM
	}
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = it
	bH = i
	bI = 0
	bJ = Y
	bK = n
	bL = d
	goto f
dN:
	ja = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ja {
		goto be
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jb
	if jb != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	jc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jc {
		goto bf
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jd
	if jd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	cu = n
	cv = i4
	goto a6
bg:
	aY = c
	aZ = e
	a0 = 0
	a1 = h
	a2 = c
	a3 = k
	a4 = g
	a5 = n
	a6 = i7
	a7 = i
	a8 = i8
	a9 = i9
	ba = d
	goto e
bh:
	iW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iW {
		goto bi
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iX
	if iX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	iY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nT = m.G11
	nU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[520])))
	if iY != nT {
		goto dO
	}
	eh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eh&1 == 0 {
		goto dP
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		Z = aB
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = iZ + 1
	Z = aB
bj:
	i4 = Fn11768(m, d, Z, 1)
	a = m.M
	if i4 != 0 {
		goto dN
	}
	i5 = 250
	i6 = Z
dQ:
	i7 = i5
	i8 = i6
	i9 = 0
	goto bg
aa:
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = it
	bH = i
	bI = aA
	bJ = 0
	bK = n
	bL = d
	goto f
bk:
	nO = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nO
	nP = m.G1
	nQ = m.G26
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, nP+62991, b+32)
	a = m.M
	goto aa
dR:
	iJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iJ {
		goto bl
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iK
	if iK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bl:
	iL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iL {
		goto bm
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iM
	if iM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	nF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(nF)+64))
	if iN == 0 {
		goto dS
	}
	ef = 0
	nG = m.G1
	nH = m.Env.Py_EnterRecursiveCall(m, nG+12836)
	a = m.M
	if nH != 0 {
		ej = ef
		goto S
	}
	iO = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, r, W, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iO != 0 {
		R = iO
		goto bn
	}
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		ej = ef
		goto S
	}
	nJ = m.G1
	nK = m.G28
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	m.Env.PyErr_SetString(m, nL, nJ+47128)
	a = m.M
	aG = 0
	aH = ee
	aI = ef
	aJ = W
	goto b
bo:
	aG = q
	aH = iH
	aI = iI
	aJ = 0
	goto b
g:
	if ax != 0 {
		Q = ax
		goto bc
	}
	iH = 249
	iI = 0
	goto bo
dT:
	ik = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ii != 0 {
		goto dU
	}
	il = ik
dV:
	nn = m.Env.PyLong_FromLong(m, il+1)
	a = m.M
	ax = nn
	goto g
dI:
	nk = m.G12
	if ig != nk {
		goto dW
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	nl = m.Env.PyFloat_FromDouble(m, base.F64_add(n9, float64(1)))
	a = m.M
	ax = nl
	goto g
dJ:
	ii = ea & 2
	ij = int32(uint32(ea) >> 3)
	if ij == 1 {
		goto dT
	}
	if ij != 2 {
		goto dX
	}
	kH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	kI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eL = kH<<30 | kI
	if ii != 0 {
		goto dY
	}
	eM = eL
dZ:
	nf = m.Env.PyLong_FromLongLong(m, eM+1)
	a = m.M
	ax = nf
	goto g
dX:
	ng = m.G11
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+48))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	ax = nj
	goto g
dY:
	eM = 0 - eL
	goto dZ
dW:
	nm = m.Env.PyNumber_Add(m, d, aw)
	a = m.M
	ax = nm
	goto g
dU:
	il = 0 - ik
	goto dV
h:
	if az != 0 {
		Y = az
		goto bd
	}
	is = 0
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = 249
	bH = i
	bI = is
	bJ = is
	bK = n
	bL = d
	goto f
d0:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if io != 0 {
		goto d1
	}
	ir = iq
d2:
	ny = m.Env.PyLong_FromLong(m, ir+1)
	a = m.M
	az = ny
	goto h
dK:
	nv = m.G12
	if im != nv {
		goto d3
	}
	oa = *(*float64)(unsafe.Add(a, uint32(d)+8))
	nw = m.Env.PyFloat_FromDouble(m, base.F64_add(oa, float64(1)))
	a = m.M
	az = nw
	goto h
dL:
	io = eb & 2
	ip = int32(uint32(eb) >> 3)
	if ip == 1 {
		goto d0
	}
	if ip != 2 {
		goto d4
	}
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eN = kJ<<30 | kK
	if io != 0 {
		goto d5
	}
	eO = eN
d6:
	nq = m.Env.PyLong_FromLongLong(m, eO+1)
	a = m.M
	az = nq
	goto h
d4:
	nr = m.G11
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+48))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	az = nu
	goto h
d5:
	eO = 0 - eN
	goto d6
d3:
	nx = m.Env.PyNumber_Add(m, d, ay)
	a = m.M
	az = nx
	goto h
d1:
	ir = 0 - iq
	goto d2
dM:
	iu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iu {
		goto bp
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iv
	if iv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bp:
	iw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iw)+56))
	if ec == 0 {
		goto bk
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if nz == 0 {
		goto bk
	}
	nA = m.G5
	by = m.Env.PySlice_New(m, Q, aA, nA)
	a = m.M
	if by == 0 {
		goto aa
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	u = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, k, by)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ix {
		goto bq
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iy
	if iy != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bq:
	if u == 0 {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iz {
		goto br
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iA
	if iA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	iB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iB {
		goto bs
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iC
	if iC != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bs:
	nC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nD = m.G16
	if nC != nD {
		goto d7
	}
	iD = *(*int32)(unsafe.Add(a, uint32(u)))
	if iD <= 1073741823 {
		goto d8
	}
	V = u
ab:
	ee = 245
	W = m.Env.PyNumber_Add(m, q, V)
	a = m.M
	if W != 0 {
		goto dR
	}
	iH = ee
	iI = V
	goto bo
bt:
	if 1073741823 < ed {
		V = cs
		goto ab
	}
	iG = ed + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iG
	if iG != 0 {
		V = cs
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	V = cs
	goto ab
d7:
	iF = m.Env.PySequence_Tuple(m, u)
	a = m.M
	if iF != 0 {
		goto d9
	}
	aG = q
	aH = 245
	aI = 0
	aJ = u
	goto b
d8:
	iE = iD + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = iE
	ed = iE
	cs = u
	goto bt
d9:
	nE = *(*int32)(unsafe.Add(a, uint32(u)))
	ed = nE
	cs = iF
	goto bt
bn:
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto bu
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bu:
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iS {
		goto bv
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iT
	if iT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	iU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iU <= ct {
		goto bw
	}
	if ct <= iU>>1 {
		goto bw
	}
	iV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iV {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = iV + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ct + 1
	nM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(nM+ct<<2))) = R
	goto bh
dS:
	eg = 0
	iP = m.Env.PyObject_Call(m, r, W, eg)
	a = m.M
	if iP == eg {
		ej = eg
		goto S
	}
	R = iP
	goto bn
bw:
	nN = m.Env.PyList_Append(m, h, R)
	a = m.M
	if nN != -1 {
		goto bh
	}
	i7 = 245
	i8 = R
	i9 = 0
	goto bg
i:
	if aC != 0 {
		Z = aC
		goto bj
	}
	i5 = 250
	i6 = 0
	goto dQ
eb:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if i0 != 0 {
		goto ec
	}
	i3 = i2
ed:
	n3 = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	aC = n3
	goto i
dO:
	n0 = m.G12
	if iY != n0 {
		goto ee
	}
	ob = *(*float64)(unsafe.Add(a, uint32(n)+8))
	n1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ob, float64(1)))
	a = m.M
	aC = n1
	goto i
dP:
	i0 = eh & 2
	i1 = int32(uint32(eh) >> 3)
	if i1 == 1 {
		goto eb
	}
	if i1 != 2 {
		goto ef
	}
	kL = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	eP = kL<<30 | kM
	if i0 != 0 {
		goto eg
	}
	eQ = eP
eh:
	nV = m.Env.PyLong_FromLongLong(m, eQ+1)
	a = m.M
	aC = nV
	goto i
ef:
	nW = m.G11
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+48))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, aB, n)
	a = m.M
	aC = nZ
	goto i
eg:
	eQ = 0 - eP
	goto eh
ee:
	n2 = m.Env.PyNumber_Add(m, aB, n)
	a = m.M
	aC = n2
	goto i
ec:
	i3 = 0 - i2
	goto ed
cy:
	jq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jq {
		goto bx
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jr
	if jr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bx:
	js = m.Env.PyNumber_Remainder(m, i, cz)
	a = m.M
	if js != 0 {
		b1 = js
		b2 = aD
		S = b
		b3 = aa
		b4 = c
		dj = cz
		b5 = g
		b6 = aE
		b7 = i
		b8 = aF
		goto bP
	}
	y = aD
	z = b
	A = aa
	B = c
	C = cz
	D = g
	E = aE
	F = 253
	G = i
	H = aF
	goto a
}
