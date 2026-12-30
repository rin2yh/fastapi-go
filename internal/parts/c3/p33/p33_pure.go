//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p32"
	"unsafe"
)

func Fn2576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, ii, ij, ik, il, cA, cB int64
	var im, b, bK, in, bL, bM, cC, bN, cD, bO, cE, bP, cF, io, ip, cG int32
	var iq, cH, ir, cI, bb, cJ, is, cK, it, cL, bc, iu, bQ, iv, bR, bd int32
	var cM, cN, be, cO, bS, bT, bU, cP, bV, cQ, iw, cR, ix, cS, bW, iy int32
	var cT, iz, cU, aS, iA, cV, cW, iB, iC, iD, C, W, iE, c, bX, iF int32
	var cX, iG, cY, iH, iI, z, bY, iJ, cZ, c0, X, iK, c1, c2, iL, iM int32
	var c3, h, iN, c4, c5, Y, c6, c7, c8, bf, iO, Z, c9, iP, bg, bZ int32
	var da, db, dc, dd, aT, aq, de, df, dg, aU, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, bh, iQ, b0, aa, iR, dr, b1, ds, b2, dt, iS, ab int32
	var n, o, iT, du, iU, dv, iV, iW, r, b3, iX, iY, iZ, i0, i1, dw int32
	var dx, i2, i3, b4, dy, dz, aV, dA, dB, dC, dD, bi, i4, i5, aW, dE int32
	var dF, i6, dG, i7, dH, i8, i9, ac, ja, dI, jb, jc, dJ, dK, dL, bj int32
	var jd, je, jf, jg, dM, dN, dO, dP, bk, jh, ji, ar, dQ, dR, b5, jj int32
	var dS, jk, dT, jl, jm, ad, b6, dU, dV, dW, dX, dY, dZ, d0, jn, jo int32
	var as, d1, d2, d3, jp, d4, d5, jq, jr, ae, d6, d7, d8, d9, js, ea int32
	var jt, eb, ju, jv, af, ec, ed, ee, ef, eg, eh, ei, ej, jw, ek, jx int32
	var el, jy, jz, s, em, en, eo, ep, jA, jB, bl, eq, b7, er, es, et int32
	var eu, ev, jC, ew, jD, ex, jE, jF, t, ey, b8, ez, eA, jG, jH, jI int32
	var jJ, eB, aX, bm, aY, eC, eD, eE, ag, bn, jK, jL, aZ, eF, eG, eH int32
	var eI, bo, eJ, eK, jM, jN, eL, bp, jO, jP, jQ, jR, a0, bq, eM, eN int32
	var eO, eP, jS, b9, jT, a1, eQ, eR, jU, jV, jW, eS, ca, eT, I, jX int32
	var jY, at, au, eU, eV, cb, cc, eW, eX, J, br, ah, bs, eY, av, eZ int32
	var e0, cd, e1, e2, e3, i, e4, e5, e6, ce, jZ, A, cf, e7, e8, j0 int32
	var j1, K, e9, fa, j2, fb, j3, fc, j4, j5, ai, fd, fe, ff, fg, fh int32
	var fi, j6, cg, j7, a2, fj, fk, j8, j9, ka, fl, fm, fn, D, kb, kc int32
	var ch, ci, fo, fp, fq, fr, a3, aw, fs, ft, fu, ax, fv, fw, fx, fy int32
	var fz, bt, d, fA, fB, fC, fD, kd, a4, ke, fE, kf, kg, kh, ki, kj int32
	var cj, fF, fG, kk, kl, ay, fH, fI, fJ, fK, km, fL, kn, fM, ko, kp int32
	var u, fN, fO, kq, kr, bu, fP, ck, fQ, fR, fS, fT, fU, ks, fV, kt int32
	var fW, ku, kv, v, fX, kw, kx, ky, kz, fY, fZ, f0, f1, f2, f3, f4 int32
	var kA, kB, az, f5, f6, f7, f8, cl, cm, cn, co, cp, L, N, O, P int32
	var cq, cr, cs, Q, aA, aj, ak, f9, aB, aC, kC, ga, gb, p, q, gc int32
	var kD, kE, a5, gd, ge, gf, gg, kF, gh, kG, gi, kH, kI, l, ct, gj int32
	var kJ, kK, aD, cu, gk, gl, gm, kL, kM, kN, kO, kP, kQ, kR, kS, gn int32
	var gp, kT, al, aE, gq, gr, gs, kU, gt, kV, gu, kW, kX, gv, gw, gx int32
	var gy, kY, gz, kZ, gA, k0, k1, w, gB, gC, gD, k2, k3, a6, gE, cv int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, k4, gS, k5 int32
	var gT, k6, e, f, g, gU, k7, k8, gV, k9, la, lb, lc, aF, gW, gX int32
	var gY, gZ, cw, g0, g1, g2, g3, g4, aG, aH, aI, aJ, g5, g6, ld, R int32
	var S, T, le, aK, cx, lf, x, j, k, U, g7, g8, g9, bv, ha, hb int32
	var hc, aL, aM, E, aN, lg, hd, lh, li, lj, he, lk, ll, lm, ln, y int32
	var hf, hg, hh, hi, lo, lp, lq, lr, ls, cy, hj, hk, lt, bw, am, hl int32
	var bx, hm, hn, ho, hp, hq, hr, F, G, H, by, hs, ht, V, aO, a7 int32
	var a8, bz, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var bA, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, an, ao, ap, hS, hT int32
	var hU, aP, B, aQ, aR, hV, hW, hX, hY, bB, hZ, h0, bC, h1, h2, bD int32
	var h3, h4, bE, h5, h6, h7, bF, lu, lv, lw, bG, h8, h9, bH, ia, ib int32
	var bI, ic, id, bJ, ie, ig, ih, a9, ba int32
	var lx, ly, lz float64
	_, _, _ = iA, iD, lw
	cz = 0
	im = m.G0
	b = im - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	bK = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = in
	ii = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ij
	if l3 == 0 {
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto q
	}
	if bL == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 4289
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 18628
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bh
	}
	cV = aS + 4318
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	if l2 < 2 {
		goto bj
	}
	cW = 4
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	iB = m.G13
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, aS+88888, b)
	a = m.M
m:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH == 0 {
		goto r
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ia {
		goto r
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ib
	if ib != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
r:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI == 0 {
		goto s
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ic {
		goto s
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = id
	if id != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ == 0 {
		goto t
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ie {
		goto t
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ig
	if ig != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
t:
	ih = m.G1
	Fn2503(m, ih+4277, 137, ih+2152)
	a = m.M
	a9 = 0
	ba = b
n:
	m.G0 = ba + 128
	return a9
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bG == 0 {
		goto m
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h8 {
		goto m
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h9
	if h9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto m
aj:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF + 4289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF + 18628
	lu = m.G13
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, bF+88888, b+32)
	a = m.M
	goto q
i:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	iF = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[3])))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if cY == bX {
		goto bl
	}
	iH = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	z = iH
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	if z != 0 {
		goto bn
	}
	bY = 0
	V = bY
	aO = b
	a7 = bY
	a8 = bY
o:
	bz = *(*int32)(unsafe.Add(a, uint32(aO)+120))
	if bz == 0 {
		goto u
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hu {
		goto u
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hv
	if hv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	if V == 0 {
		goto v
	}
	hw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hw {
		goto v
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hx
	if hx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	hy = m.G1
	Fn2503(m, hy+4277, 150, hy+2152)
	a = m.M
	aP = 0
	B = aO
	aQ = a7
	aR = a8
ak:
	if aR == 0 {
		goto w
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hV {
		goto w
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hW
	if hW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	if aQ == 0 {
		goto x
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hX {
		goto x
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hY
	if hY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(B)+96))
	if bB == 0 {
		goto y
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hZ {
		goto y
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = h0
	if h0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	bC = *(*int32)(unsafe.Add(a, uint32(B)+100))
	if bC == 0 {
		goto z
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h1 {
		goto z
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = h2
	if h2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
z:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if bD == 0 {
		goto A
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < h3 {
		goto A
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = h4
	if h4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
A:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+108))
	if bE == 0 {
		a9 = aP
		ba = B
		goto n
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h5 {
		a9 = aP
		ba = B
		goto n
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = h6
	if h6 != 0 {
		a9 = aP
		ba = B
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a9 = aP
	ba = B
	goto n
ae:
	bR = 0
	switch l2 + -2 {
	case 0:
		bS = bR
		bT = bR
		goto al
	case 1:
		cN = bR
		goto am
	case 2:
		goto bo
	default:
		goto bg
	}
af:
	io = m.G1
	ip = Fn2558(m, l3, l1+l2<<2, b+64, b+96, l2, bL, io+4289)
	a = m.M
	if ip < 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cG != 0 {
		bb = cG
		goto bp
	}
	iq = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < cH {
		goto bq
	}
	ir = m.G11
	*(*int32)(unsafe.Add(a, uint32(ir))) = cH + 1
bq:
	cI = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	bb = cI
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cJ != 0 {
		bc = cJ
		goto br
	}
	is = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < cK {
		goto bs
	}
	it = m.G5
	*(*int32)(unsafe.Add(a, uint32(it))) = cK + 1
bs:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	bc = cL
br:
	if 1 < uint32(l2) {
		C = bb
		W = bc
		goto i
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if iu == 0 {
		h7 = l2
		goto aj
	}
	bQ = l2 + 1
	if bQ == 2 {
		C = bb
		W = bc
		goto i
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b+96+bQ<<2)))
	if iv == 0 {
		h7 = bQ
		goto aj
	}
	C = bb
	W = bc
	goto i
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cF {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cF + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	goto af
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	goto ag
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cD {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cD + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	goto ah
bf:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cC {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cC + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	goto ai
al:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cP + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cQ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cQ + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	if bS != 0 {
		bW = bS
		goto bz
	}
	iw = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < cR {
		goto bA
	}
	ix = m.G11
	*(*int32)(unsafe.Add(a, uint32(ix))) = cR + 1
bA:
	cS = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	bW = cS
bz:
	if bT != 0 {
		C = bW
		W = bT
		goto i
	}
	iy = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < cT {
		goto bB
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = cT + 1
bB:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU
	C = bW
	W = cU
	goto i
am:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cO {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cO + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	bS = be
	bT = cN
	goto al
bo:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	cN = bd
	goto am
bh:
	cV = aS + 5029
	goto bi
bj:
	cW = 2
	goto bk
bl:
	iI = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	z = iI
	goto bm
e:
	hS = m.G5
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < hT {
		aP = hS
		B = an
		aQ = ao
		aR = ap
		goto ak
	}
	hU = m.G5
	*(*int32)(unsafe.Add(a, uint32(hU))) = hT + 1
	aP = hU
	B = an
	aQ = ao
	aR = ap
	goto ak
an:
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	an = b
	ao = hP
	ap = hQ
	goto e
bE:
	if aL == 0 {
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hz {
		goto B
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hA
	if hA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
B:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hB
	if aM == hB {
		goto C
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hC {
		goto C
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hD
	if hD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hE
	if E == hE {
		goto D
	}
	hF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hF {
		goto D
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hG
	if hG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	hH = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = ab
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hI
	if bA == hI {
		goto E
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hJ {
		goto E
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hK
	if hK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto F
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if n == 0 {
		an = b
		ao = j
		ap = k
		goto e
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hN {
		an = b
		ao = j
		ap = k
		goto e
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hO
	if hO != 0 {
		an = b
		ao = j
		ap = k
		goto e
	}
	hP = j
	hQ = k
	hR = n
	goto an
bn:
	iJ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[4])))
	X = m.Env.X_PyType_Lookup(m, cZ, c0)
	a = m.M
	if X == 0 {
		goto bF
	}
	iK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(iK)+136))
	if c1 != 0 {
		goto bG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c2 {
		h = X
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c2 + 1
	h = X
ao:
	iN = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[5])))
	Y = m.Env.X_PyType_Lookup(m, c4, c5)
	a = m.M
	if Y == 0 {
		goto bH
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+136))
	if c7 != 0 {
		goto bI
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c8 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	Z = Y
	c9 = c6
bK:
	iP = m.G28
	if c9 == iP {
		goto bL
	}
	aT = Z
	aq = 0
	de = b + 68
	df = -2147483648
bM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aU = Fn2517(m, aT, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	if aq == dg {
		goto G
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		goto G
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = di
	if di != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	dj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dj {
		goto ap
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dk
	if dk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ap:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	if aU == dl {
		goto H
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	dq = b + 68
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	b0 = iQ
bN:
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	if aa == 0 {
		goto bO
	}
	iR = m.G5
	if aa != iR {
		goto bP
	}
bO:
	dr = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if dr != 0 {
		b0 = dr
		goto bN
	}
	b1 = 0
	ab = b1
	n = b1
	o = b1
bQ:
	iT = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[6])))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if dv == 0 {
		goto bR
	}
	iV = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, c, du)
	a = m.M
	r = iV
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	b3 = 0
	if r != 0 {
		goto bT
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = iX
	j = 0
	k = b3
	U = 151
d:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g7
	if x == g7 {
		goto I
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto I
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto J
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ha {
		goto J
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hb
	if hb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	hc = m.G1
	Fn2503(m, hc+4277, U, hc+2152)
	a = m.M
	Fn2504(m, bh, b+120, b+124, b+116)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aN = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aN == 0 {
		am = E
		goto K
	}
	lg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(lg)+64))
	if hd != 0 {
		goto bU
	}
	lh = m.Env.PyObject_Call(m, h, aN, int32(0))
	a = m.M
	y = lh
as:
	hf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hf {
		goto at
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hg
	if hg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	hh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hh {
		goto au
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hi
	if hi != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
au:
	if y == 0 {
		am = E
		goto K
	}
	lo = m.G11
	if y == lo {
		goto av
	}
	lp = m.G12
	if y == lp {
		goto av
	}
	lq = m.G5
	if y != lq {
		goto bV
	}
av:
	lr = m.G11
	cy = base.B2i32(y == lr)
bW:
	hj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hj {
		goto aw
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hk
	if hk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	if cy < 0 {
		am = E
		goto K
	}
	if cy != 0 {
		goto bE
	}
	lt = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2556(m, lt, aL, aM, E)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	am = bw
K:
	hl = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ab
	if bx == 0 {
		goto L
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hm {
		goto L
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hn
	if hn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ho {
		goto M
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hp
	if hp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if n == 0 {
		F = am
		G = j
		H = k
		goto j
	}
	hq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hq {
		F = am
		G = j
		H = k
		goto j
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hr
	if hr != 0 {
		F = am
		G = j
		H = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = am
	G = j
	H = k
j:
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if by == 0 {
		V = F
		aO = b
		a7 = G
		a8 = H
		goto o
	}
	hs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hs {
		V = F
		aO = b
		a7 = G
		a8 = H
		goto o
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ht
	if ht != 0 {
		V = F
		aO = b
		a7 = G
		a8 = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	V = F
	aO = b
	a7 = G
	a8 = H
	goto o
f:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	lf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = lf
	j = cx
	k = cx
	U = aK
	goto d
b:
	le = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = le
	j = R
	k = S
	U = T
	goto d
p:
	g5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g5 {
		R = aH
		S = aI
		T = aJ
		goto b
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g6
	if g6 != 0 {
		R = aH
		S = aI
		T = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = ld
	j = aH
	k = aI
	U = aJ
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g4
	aG = cw
	aH = g1
	aI = g2
	aJ = g3
	goto p
N:
	gW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gW {
		goto ay
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gX
	if gX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	if aF != 0 {
		goto bX
	}
	F = 0
	G = p
	H = q
	goto j
bY:
	k7 = m.G1
	k8 = m.Env.Py_EnterRecursiveCall(m, k7+9520)
	a = m.M
	if k8 != 0 {
		goto az
	}
	gV = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, h, gS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gV != 0 {
		aF = gV
		goto N
	}
	k9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k9 != 0 {
		goto az
	}
	la = m.G1
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	m.Env.PyErr_SetString(m, lc, la+36487)
	a = m.M
az:
	aF = 0
	goto N
a:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gU == 0 {
		R = e
		S = f
		T = g
		goto b
	}
	aG = gU
	aH = e
	aI = f
	aJ = g
	goto p
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto aB
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	if dB == 0 {
		goto bZ
	}
	bi = 152
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[7])))
	aW = Fn2512(m, i5)
	a = m.M
	if aW == 0 {
		aB = b3
		aC = bi
		goto g
	}
	Fn2566(m, aW)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		aK = bi
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF
	if dF != 0 {
		aK = bi
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aK = bi
	goto f
k:
	dA = 0
	F = aV
	G = dA
	H = dA
	goto j
bG:
	c3 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, X, z, cZ)
	a = m.M
	if c3 != 0 {
		h = c3
		goto ao
	}
	aV = 0
	goto k
bF:
	iL = m.G4
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	m.Env.PyErr_SetObject(m, iM, c0)
	a = m.M
	aV = 0
	goto k
H:
	b4 = 0
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		aV = b4
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		aV = b4
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aV = b4
	goto k
bH:
	i2 = m.G4
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	m.Env.PyErr_SetObject(m, i3, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto H
bI:
	bf = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, Y, z, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	if bf == 0 {
		goto H
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Z = bf
	c9 = iO
	goto bK
bL:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < da {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = da + 1
b0:
	db = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < db {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = db + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	dc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dc {
		goto aC
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dd
	if dd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	aT = bg
	aq = bZ
	de = b + 64
	df = 1
	goto bM
bP:
	ds = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ds {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds + 1
b2:
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dt {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dt + 1
b3:
	iS = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	n = iS
	o = b2
	goto bQ
bR:
	iW = m.Env.PyObject_GetAttr(m, c, du)
	a = m.M
	r = iW
	goto bS
bT:
	iY = m.G11
	if r == iY {
		goto aD
	}
	iZ = m.G12
	if r == iZ {
		goto aD
	}
	i0 = m.G5
	if r != i0 {
		goto b4
	}
aD:
	i1 = m.G11
	dB = base.B2i32(r == i1)
	goto aA
b4:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dw <= dx {
		dB = dx
		goto aA
	}
	e = dw
	f = 0
	g = 151
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gc + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = m.Env.PyObject_VectorcallMethod(m, kE, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto aE
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ge
	if ge != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if a5 != 0 {
		goto b6
	}
	e = p
	f = q
	g = 173
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	p = ga
	q = gb
	goto O
g:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = kC
	j = 0
	k = aB
	U = aC
	goto d
bZ:
	i6 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[9])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dH == 0 {
		goto b7
	}
	i8 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	ac = i8
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	if ac != 0 {
		goto b9
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = ja
	j = 0
	k = b3
	U = 153
	goto d
b7:
	i9 = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	ac = i9
	goto b8
b9:
	dI = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[10])))
	dJ = Fn2577(m, ac, jc)
	a = m.M
	if !(dI <= dJ) {
		e = dI
		f = 0
		g = 153
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto aG
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aG:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	if dJ == bj {
		p = bj
		q = bj
		goto O
	}
	jd = m.G11
	if C == jd {
		goto aH
	}
	je = m.G12
	if C == je {
		goto aH
	}
	jf = m.G5
	if C != jf {
		goto ca
	}
aH:
	jg = m.G11
	dO = base.B2i32(C == jg)
cb:
	if dO != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
cd:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, ji, b+64, int32(-2147483647), bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto aI
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dR
	if dR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b5 = 155
	if ar != 0 {
		goto ce
	}
	e = bk
	f = 0
	g = b5
	goto a
ca:
	dM = 0
	dN = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if dM <= dN {
		dO = dN
		goto cb
	}
	e = dM
	f = 0
	g = 154
	goto a
h:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if Q == f9 {
		R = aj
		S = i
		T = ak
		goto b
	}
	aG = Q
	aH = aj
	aI = i
	aJ = ak
	goto p
P:
	Q = cq
	aA = cr
	aj = A
	ak = cs
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	e = N
	f = O
	g = P
	goto a
Q:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	L = cl
	N = cn
	O = co
	P = cp
	goto c
cf:
	eK = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[10])))
	eL = Fn2565(m, W, jN)
	a = m.M
	if eK <= eL {
		goto cg
	}
	e = eK
	f = 0
	g = 162
	goto a
ch:
	eH = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eH
	eI = b + 120
	bo = 0
	eJ = 156
	if eH != 0 {
		L = eI
		N = bo
		O = bo
		P = eJ
		goto c
	}
	cl = eI
	cm = as
	cn = bo
	co = bo
	cp = eJ
	goto Q
cc:
	jp = m.G5
	if W != jp {
		goto cf
	}
ci:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d4 + 1
cj:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, jr, b+64, int32(-2147483647), d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto aJ
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	d8 = 158
	d9 = 0
	if ae == d9 {
		ey = d8
		goto aK
	}
	js = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[9])))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if eb == 0 {
		goto ck
	}
	ju = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, c, ea)
	a = m.M
	af = ju
cl:
	if af == 0 {
		b8 = ae
		ez = d8
		goto aL
	}
	ec = 0
	ed = Fn2578(m, ae, af)
	a = m.M
	if ec <= ed {
		goto cm
	}
	ee = 0
	cw = af
	g0 = ae
	g1 = ee
	g2 = ee
	g3 = 158
	g4 = ec
	goto ax
ce:
	jj = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[9])))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if dT == 0 {
		goto cn
	}
	jl = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	ad = jl
co:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	if ad != 0 {
		goto cp
	}
	e = bk
	f = 0
	g = b5
	goto a
cn:
	jm = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	ad = jm
	goto co
cp:
	b6 = 0
	dU = Fn2578(m, ar, ad)
	a = m.M
	if dU < b6 {
		e = b6
		f = b6
		g = b5
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dV {
		goto aM
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dW
	if dW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	d0 = 0
	if dU == d0 {
		p = dX
		q = d0
		goto O
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[12])))
	as = Fn2512(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	if as == 0 {
		d1 = 0
		e = d1
		f = d1
		g = 156
		goto a
	}
	Fn2566(m, as)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if d2 <= 1073741823 {
		goto ch
	}
	d3 = 0
	L = b + 120
	N = d3
	O = d3
	P = 156
	goto c
cq:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	bn = 161
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[7])))
	aZ = Fn2512(m, jL)
	a = m.M
	if aZ == ag {
		aB = ag
		aC = bn
		goto g
	}
	Fn2566(m, aZ)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eF {
		aB = ag
		aC = bn
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eG
	if eG != 0 {
		aB = ag
		aC = bn
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aB = ag
	aC = bn
	goto g
aO:
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eD {
		goto aP
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eE
	if eE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aP:
	if eC == 0 {
		goto ci
	}
	goto cq
R:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	if aX == aY {
		R = aY
		S = en
		T = bm
		goto b
	}
	aG = aX
	aH = aY
	aI = en
	aJ = bm
	goto p
cr:
	jG = m.G11
	if t == jG {
		goto aQ
	}
	jH = m.G12
	if t == jH {
		goto aQ
	}
	jI = m.G5
	if t != jI {
		goto cs
	}
aQ:
	jJ = m.G11
	eC = base.B2i32(t == jJ)
	goto aO
aL:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	x = b8
	j = d9
	k = eA
	U = ez
	goto d
aK:
	b8 = 0
	ez = ey
	goto aL
ck:
	jv = m.Env.PyObject_GetAttr(m, c, ea)
	a = m.M
	af = jv
	goto cl
cm:
	ef = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ef {
		goto aR
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eg
	if eg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eh {
		goto aS
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ei
	if ei != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	if ed == 0 {
		ej = 0
		ga = ej
		gb = ej
		goto aF
	}
	jw = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[3])))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if el == 0 {
		goto ct
	}
	jy = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	s = jy
cu:
	em = 159
	en = 0
	if s != 0 {
		goto cv
	}
	aX = 0
	bm = em
	goto R
ct:
	jz = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	s = jz
	goto cu
cv:
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eo + 1
cw:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bl = m.Env.PyObject_VectorcallMethod(m, jB, b+64, int32(-2147483647), ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto S
	}
	b7 = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		es = b7
		goto cx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto S
	}
	es = er
cx:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	if et != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	if bl == 0 {
		aX = 0
		bm = em
		goto R
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eu {
		goto aT
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ev
	if ev != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	jC = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[6])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if ex == 0 {
		goto cy
	}
	jE = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	t = jE
cz:
	if t != 0 {
		goto cr
	}
	ey = 160
	goto aK
cy:
	jF = m.Env.PyObject_GetAttr(m, c, ew)
	a = m.M
	t = jF
	goto cz
cs:
	eB = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto aO
	}
	aX = t
	bm = 160
	goto R
cg:
	if eL == 0 {
		goto cA
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jP
	jQ = m.G38
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	a0 = Fn2517(m, jR, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = 163
	if a0 == bp {
		aB = bp
		aC = bq
		goto g
	}
	Fn2566(m, a0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		aK = bq
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		aK = bq
		goto f
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aK = bq
	goto f
cA:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eO
	eP = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[15])))
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[16])))
	jT = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, jS, b9, jT)
	a = m.M
	if a1 == eO {
		goto cB
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eQ {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eQ + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	I = a1
cD:
	jX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jY = m.G28
	if jX == jY {
		goto cE
	}
	J = 0
	br = -2147483648
	ah = I
	bs = dq
T:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	av = Fn2517(m, ah, bs, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	if J == eY {
		goto U
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e1 {
		goto aU
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e2
	if e2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e3 = 165
	if av != 0 {
		goto cF
	}
	e = cd
	f = 0
	g = e3
	goto a
cB:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto aV
	}
	jU = m.G15
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, eR, jV)
	a = m.M
	if jW != 0 {
		goto cG
	}
	eS = 0
	L = b + 120
	N = eS
	O = eS
	P = 165
	goto c
aV:
	ca = Fn2522(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	if ca != 0 {
		I = ca
		goto cD
	}
	eT = 0
	e = eT
	f = eT
	g = 165
	goto a
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cE:
	at = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	au = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eU + 1
cH:
	eV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eV {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eV + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	cb = 1
	cc = b + 64
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		J = at
		br = cb
		ah = au
		bs = cc
		goto T
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		J = at
		br = cb
		ah = au
		bs = cc
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = at
	br = cb
	ah = au
	bs = cc
	goto T
cF:
	i = Fn2579(m, av, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	e4 = 0
	if i == e4 {
		e = cd
		f = e4
		g = e3
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto aW
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e6
	if e6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aW:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	A = ce
	cf = jZ
cJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
cK:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, j1, b+64, int32(-2147483647), e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aX
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	if K == 0 {
		goto aY
	}
	j2 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[9])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if fc == 0 {
		goto cL
	}
	j4 = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	ai = j4
cM:
	if ai == 0 {
		goto aY
	}
	fd = Fn2578(m, K, ai)
	a = m.M
	if 0 <= fd {
		goto cN
	}
	cw = ai
	g0 = K
	g1 = A
	g2 = i
	g3 = 166
	g4 = cf
	goto ax
cO:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f4
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[7])))
	az = Fn2512(m, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	if az != 0 {
		goto cP
	}
	e = d
	f = i
	g = 172
	goto a
V:
	kb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kc = m.G28
	if kb == kc {
		goto cQ
	}
	a3 = D
	aw = 0
	fs = -2147483648
	ft = dq
cR:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = Fn2517(m, a3, ft, fs)
	a = m.M
	if aw == fu {
		goto W
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fv {
		goto W
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fw
	if fw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	fx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fx {
		goto aZ
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fy
	if fy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aZ:
	fz = 167
	bt = 0
	if ax != 0 {
		goto cS
	}
	cq = bt
	cr = 0
	cs = fz
	goto P
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	x = K
	j = A
	k = i
	U = 166
	goto d
cL:
	j5 = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	ai = j5
	goto cM
cN:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto a0
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	fg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fg {
		goto a1
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fh
	if fh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	if fd == 0 {
		ga = A
		gb = i
		goto aF
	}
	fi = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[15])))
	cg = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[16])))
	j7 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, j6, cg, j7)
	a = m.M
	if a2 == 0 {
		goto cT
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		D = a2
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fj + 1
	D = a2
	goto V
cT:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto a2
	}
	j8 = m.G15
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, fk, j9)
	a = m.M
	if ka != 0 {
		goto cU
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fl
	R = A
	S = i
	T = 167
	goto b
a2:
	fm = Fn2522(m, cg)
	a = m.M
	if fm != 0 {
		D = fm
		goto V
	}
	fn = 0
	cq = fn
	cr = fn
	cs = 167
	goto P
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cQ:
	ch = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fo {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fo + 1
cV:
	fp = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fp {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fp + 1
cW:
	fq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fq {
		goto a3
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fr
	if fr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	a3 = ch
	aw = ci
	fs = 1
	ft = b + 64
	goto cR
cS:
	d = Fn2580(m, i, ax)
	a = m.M
	if d == 0 {
		cq = ax
		cr = 0
		cs = fz
		goto P
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fA {
		goto a4
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fB
	if fB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a4:
	if A == 0 {
		goto X
	}
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto X
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	kd = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[17])))
	ke = m.G5
	if a4 == ke {
		goto a5
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kf = m.G27
	if fE != kf {
		goto cX
	}
	lx = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ly = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	if base.F64_le(lx, ly) != 0 {
		goto Y
	}
cY:
	km = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[3])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fM == 0 {
		goto cZ
	}
	ko = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, c, fL)
	a = m.M
	u = ko
c0:
	fN = 170
	if u != 0 {
		goto c1
	}
	Q = bt
	aA = 0
	aj = d
	ak = fN
	goto h
Y:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[12])))
	ay = Fn2512(m, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	if ay != 0 {
		goto c2
	}
	e = d
	f = i
	g = 169
	goto a
a6:
	fF = 0
	if fF <= cj {
		goto c3
	}
	Q = 0
	aA = fF
	aj = d
	ak = 168
	goto h
a5:
	ki = m.Env.PyObject_RichCompare(m, d, a4, int32(1))
	a = m.M
	kj = Fn2564(m, ki)
	a = m.M
	cj = kj
	goto a6
cX:
	kg = m.G26
	if fE != kg {
		goto a5
	}
	if d == a4 {
		goto Y
	}
	kh = Fn2581(m, d, a4)
	a = m.M
	cj = kh
	goto a6
c3:
	if cj == 0 {
		goto cY
	}
	goto Y
c2:
	Fn2566(m, ay)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if !(fH <= 1073741823) {
		L = b + 116
		N = d
		O = i
		P = 169
		goto c
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fI
	fJ = b + 116
	fK = 169
	if fI == 0 {
		cl = fJ
		cm = ay
		cn = d
		co = i
		cp = fK
		goto Q
	}
	L = fJ
	N = d
	O = i
	P = fK
	goto c
cZ:
	kp = m.Env.PyObject_GetAttr(m, c, fL)
	a = m.M
	u = kp
	goto c0
c1:
	fO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fO {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fO + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bu = m.Env.PyObject_VectorcallMethod(m, kr, b+64, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fP {
		goto Z
	}
	ck = fP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		fR = ck
		goto c5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fQ {
		goto Z
	}
	fR = fQ
c5:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fS
	if fS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if bu == 0 {
		Q = bt
		aA = 0
		aj = d
		ak = fN
		goto h
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fT {
		goto a7
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fU
	if fU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a7:
	ks = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[6])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fW == 0 {
		goto c6
	}
	ku = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	v = ku
c7:
	fX = 171
	if v != 0 {
		goto c8
	}
	Q = bt
	aA = 0
	aj = d
	ak = fX
	goto h
c6:
	kv = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	v = kv
	goto c7
c8:
	kw = m.G11
	if v == kw {
		goto a8
	}
	kx = m.G12
	if v == kx {
		goto a8
	}
	ky = m.G5
	if v != ky {
		goto c9
	}
a8:
	kz = m.G11
	f0 = base.B2i32(v == kz)
da:
	f1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f1 {
		goto a9
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f2
	if f2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a9:
	f3 = 0
	if f0 == f3 {
		A = d
		cf = f3
		goto cJ
	}
	goto cO
c9:
	fY = 0
	fZ = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fZ < fY {
		Q = fY
		aA = v
		aj = d
		ak = fX
		goto h
	}
	f0 = fZ
	goto da
cP:
	Fn2566(m, az)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if !(f5 <= 1073741823) {
		L = b + 116
		N = d
		O = i
		P = 172
		goto c
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f6
	f7 = b + 116
	f8 = 172
	if f6 != 0 {
		L = f7
		N = d
		O = i
		P = f8
		goto c
	}
	cl = f7
	cm = az
	cn = d
	co = i
	cp = f8
	goto Q
b6:
	gf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gf {
		goto ba
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gg
	if gg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ba:
	kF = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[18])))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kG)+72))
	if gi == 0 {
		goto db
	}
	kH = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, c, gh)
	a = m.M
	l = kH
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	ct = 174
	if l == 0 {
		e = p
		f = q
		g = ct
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kJ = m.G26
	kK = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[19])))
	if gj != kJ {
		goto dd
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cu&1 == 0 {
		goto de
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gk {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gk + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = aD
dg:
	gq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gq {
		goto bb
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gr
	if gr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bb:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gs
	kU = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[18])))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kV)+76))
	if gu == gs {
		goto dh
	}
	kW = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, c, gt, aE)
	a = m.M
	gv = kW
di:
	if gv < 0 {
		e = p
		f = q
		g = ct
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gw {
		goto bc
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gx
	if gx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bc:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gy
	kY = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[20])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if gA == gy {
		goto dj
	}
	k0 = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	w = k0
dk:
	gB = 175
	if w == 0 {
		R = p
		S = q
		T = gB
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gC + 1
dl:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gD
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	a6 = m.Env.PyObject_VectorcallMethod(m, k3, b+64, int32(-2147483647), gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	gE = *(*int32)(unsafe.Add(a, uint32(w)))
	if gE < 1073741824 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
aa:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gI
	if a6 == gI {
		R = p
		S = q
		T = gB
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gJ {
		goto bd
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gK
	if gK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	if o == gL {
		goto ab
	}
	gM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gM {
		goto ab
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gN
	if gN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	if ab == 0 {
		goto ac
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto ac
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gP
	if gP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gQ {
		goto ad
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gR
	if gR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	k4 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[22])))
	k5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(k5)+64))
	if gT != 0 {
		goto bY
	}
	k6 = m.Env.PyObject_Call(m, h, gS, int32(0))
	a = m.M
	aF = k6
	goto N
db:
	kI = m.Env.PyObject_GetAttr(m, c, gh)
	a = m.M
	l = kI
	goto dc
l:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	if al == 0 {
		e = p
		f = q
		g = ct
		goto a
	}
	aE = al
	goto dg
dn:
	gn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gl != 0 {
		goto do
	}
	gp = gn
dp:
	kT = m.Env.PyLong_FromLong(m, gp+1)
	a = m.M
	al = kT
	goto l
dd:
	kQ = m.G27
	if gj != kQ {
		goto dq
	}
	lz = *(*float64)(unsafe.Add(a, uint32(l)+8))
	kR = m.Env.PyFloat_FromDouble(m, base.F64_add(lz, float64(1)))
	a = m.M
	al = kR
	goto l
de:
	gl = cu & 2
	gm = int32(uint32(cu) >> 3)
	if gm == 1 {
		goto dn
	}
	if gm != 2 {
		goto dr
	}
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	il = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	cA = ik<<30 | il
	if gl != 0 {
		goto ds
	}
	cB = cA
dt:
	kL = m.Env.PyLong_FromLongLong(m, cB+1)
	a = m.M
	al = kL
	goto l
dr:
	kM = m.G26
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+48))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, l, aD)
	a = m.M
	al = kP
	goto l
ds:
	cB = 0 - cA
	goto dt
dq:
	kS = m.Env.PyNumber_InPlaceAdd(m, l, aD)
	a = m.M
	al = kS
	goto l
do:
	gp = 0 - gn
	goto dp
dh:
	kX = m.Env.PyObject_SetAttr(m, c, gt, aE)
	a = m.M
	gv = kX
	goto di
dj:
	k1 = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	w = k1
	goto dk
dm:
	cv = gE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv == 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gG = cv
dv:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gH
	if gH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto aa
du:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gF {
		goto aa
	}
	gG = gF
	goto dv
bX:
	gY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gY {
		an = b
		ao = p
		ap = q
		goto e
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gZ
	if gZ != 0 {
		an = b
		ao = p
		ap = q
		goto e
	}
	hP = p
	hQ = q
	hR = aF
	goto an
bU:
	li = m.G1
	lj = m.Env.Py_EnterRecursiveCall(m, li+9520)
	a = m.M
	if lj != 0 {
		goto be
	}
	he = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, h, aN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if he != 0 {
		y = he
		goto as
	}
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk != 0 {
		goto be
	}
	ll = m.G1
	lm = m.G16
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+36487)
	a = m.M
be:
	y = 0
	goto as
bV:
	ls = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	cy = ls
	goto bW
}
func Fn4698(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4699(m, b)
	a = m.M
	return c
}
func Fn4768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var oW, b, gF, oX, oY, oZ, o0, o1, o2, o3, gG, gH, o4, W, o5, o6 int32
	var o7, o8, o9, pa, gI, gJ, gK, pb, pc, gL, pd, pe, gM, pf, fa, pg int32
	var cY, gN, gO, ph, pi, pj, gP, ay, pk, pl, fb, fc, gQ, gR, gS, gT int32
	var gU, cZ, bO, gV, pm, pn, gW, aV, gX, gY, gZ, g0, po, g1, pp, g2 int32
	var pq, pr, ap, N, g3, g4, a2, X, ps, g5, pt, g6, fd, fe, pu, pv int32
	var g7, pw, px, py, pz, g8, aW, g9, ha, hb, hc, pA, hd, pB, he, pC int32
	var pD, aj, Q, hf, hg, hh, ff, pE, pF, d7, hi, fg, hj, hk, hl, hm int32
	var Y, hn, n, d8, d9, S, ho, pG, pH, hp, pI, pJ, hq, pK, pL, pM int32
	var pN, pO, hr, pP, pQ, pR, hs, pS, ht, pT, pU, az, fh, pV, hu, pW int32
	var hv, fi, pX, pY, hw, fj, hx, pZ, p0, p1, p2, hy, hz, c, hA, hB int32
	var p3, hC, p4, hD, p5, p6, ak, al, p7, hE, p8, hF, p9, qa, fk, hG int32
	var hH, qb, hI, hJ, hK, hL, T, e, hM, hN, hO, qc, qd, hP, qe, qf int32
	var qg, aA, aq, qh, hQ, qi, hR, qj, qk, ab, hS, hT, hU, ql, hV, qm int32
	var hW, qn, qo, hX, hY, hZ, qp, fl, h0, aX, h1, h2, qq, h3, qr, h4 int32
	var qs, qt, ac, h5, h6, qu, h7, qv, h8, qw, qx, h9, ia, ib, qy, fm int32
	var ic, aY, id, ie, qz, ig, qA, ih, qB, qC, ad, ii, ij, qD, ik, qE int32
	var il, qF, qG, im, in, io, qH, fn, ip, d, iq, ir, qI, is, qJ, it int32
	var qK, qL, ar, iu, aB, qM, iv, qN, iw, fo, qO, qP, fp, ix, qQ, qR int32
	var qS, qT, iy, iz, f, iA, iB, qU, iC, qV, iD, qW, qX, iE, qY, qZ int32
	var q0, Z, q1, a3, iF, q2, q3, iG, iH, iI, q4, ea, am, q5, iJ, q6 int32
	var fq, q7, fr, eb, ec, ed, iK, u, ee, c0, iL, ae, a4, af, q8, q9 int32
	var iM, ra, fs, iN, ft, iO, iP, fu, fv, iQ, iR, rb, rc, rd, re, iS int32
	var rf, iT, rg, rh, O, iU, iV, ri, rj, iW, iX, ef, iY, rk, iZ, fw int32
	var i0, i1, c1, rl, rm, rn, ro, rp, fx, i2, rq, i3, i4, rr, rs, rt int32
	var ru, eg, i5, fy, i6, i7, i8, fz, c2, c3, i9, ja, fA, rv, ag, jb int32
	var jc, rw, fB, a5, c4, jd, rx, ry, rz, bP, je, jf, jg, jh, ji, P int32
	var U, jj, jk, jl, jm, rA, a6, rB, rC, fC, rD, rE, rF, fD, fE, rG int32
	var rH, rI, jn, rJ, rK, aC, rL, rM, rN, rO, rP, fF, jo, jp, jq, rQ int32
	var jr, js, eh, jt, ju, rR, rS, jv, jw, jx, jy, rT, bQ, rU, jz, rV int32
	var jA, rW, jB, jC, j, k, i, jD, rX, fG, rY, c5, jE, jF, rZ, r0 int32
	var r1, jG, aD, r2, r3, c6, c7, jH, jI, fH, fI, jJ, jK, a7, aZ, ei int32
	var ej, jL, g, jM, jN, jO, jP, c8, r4, r5, jQ, r6, jR, r7, r8, an int32
	var r9, sa, sb, sc, jS, jT, jU, jV, jW, sd, jX, se, jY, sf, sg, fJ int32
	var jZ, fK, sh, j0, si, sj, j1, j2, ek, j3, sk, j4, el, j5, j6, c9 int32
	var sl, sm, sn, so, fL, j7, j8, j9, sp, sq, sr, em, ka, en, kb, ah int32
	var ss, fM, bR, fN, kc, st, su, bS, kd, ke, o, l, fO, kf, sv, sw int32
	var kg, kh, ki, sx, fP, sy, as, sz, sA, sB, sC, kj, kk, eo, kl, km int32
	var kn, fQ, ko, kp, kq, kr, fR, sD, ks, sE, sF, sG, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, ep, aE, kt, sP, sQ, sR, ku, kv, eq, da, kw, kx int32
	var ky, kz, p, at, kA, kB, sS, sT, sU, kC, kD, sV, sW, sX, kE, kF int32
	var sY, sZ, s0, fS, kG, s1, s2, s3, au, kH, kI, fT, kJ, kK, kL, fU int32
	var s4, kM, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, er, av, fV int32
	var tg, kN, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, es, aF, ts int32
	var tt, kO, tu, tv, kP, kQ, kR, kS, kT, et, kU, kV, kW, kX, q, r int32
	var s, R, t, kY, kZ, tw, tx, h, k0, k1, ty, k2, tz, fW, tA, db int32
	var k3, k4, tB, tC, tD, k5, k6, k7, tE, tF, aw, k8, k9, tG, tH, tI int32
	var tJ, tK, la, lb, tL, lc, ld, le, lf, lg, lh, tM, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, bT, tV, tW, tX, li, lj, lk, ll, lm, v, tY, tZ int32
	var t0, t1, ln, t2, lo, fX, t3, lp, t4, t5, t6, t7, t8, t9, ua, ub int32
	var uc, ud, ue, eu, uf, lq, ax, fY, ug, lr, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, ur, ev, us, aG, ut, uu, ls, lt, uv, uw, ux, lu int32
	var lv, lw, lx, ew, ly, lz, lA, lB, lC, a8, lD, uy, lE, lF, lG, lH int32
	var lI, lJ, lK, lL, aH, uz, uA, fZ, f0, lM, lN, lO, lP, a9, lQ, bU int32
	var lR, lS, uB, ba, lT, a0, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7 int32
	var l8, uC, uD, ex, l9, ma, mb, mc, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, ao, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, uE, md, uF, me, uG, uH, mf, mg, mh, mi, mj, dc int32
	var mk, ml, mm, mn, mo, mp, uI, mq, mr, uJ, uK, uL, gf, gg, gh, dd int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, de, bV, bW int32
	var gi, bX, bY, bZ, b0, b1, ms, df, mt, mu, mv, uM, uN, mw, mx, uO int32
	var uP, uQ, uR, my, b2, eL, eM, eN, mz, mA, mB, mC, mD, mE, mF, eO int32
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, gj, gk, gl, gm, gn int32
	var dg, dh, di, aa, gp, eP, eQ, eR, uS, uT, uU, mR, mS, mT, V, gq int32
	var gr, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, ne, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY int32
	var nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe int32
	var dj, b3, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, of, og, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, oh, oi, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, gE, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, oj, ok, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ol, om, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, a1, on, oo, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var op, oq, bM, bN, ai, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, or, e9, os, ot, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD int32
	var oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int32
	var oU, oV int32
	_, _, _, _, _, _, _ = ro, rt, so, sr, tQ, uL, uQ
	oW = m.G0
	b = oW - 160
	m.G0 = b
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gF + 1
bS:
	oX = m.G5
	if l2 == oX {
		goto bT
	}
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[23])))
	if oZ == 0 {
		goto A
	}
	o0 = m.G11
	if l1 == o0 {
		goto ai
	}
	o1 = m.G12
	if l1 == o1 {
		goto ai
	}
	o2 = m.G5
	if l1 != o2 {
		goto bU
	}
ai:
	o3 = m.G11
	ho = base.B2i32(l1 == o3)
bV:
	if ho == 0 {
		goto bW
	}
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[24])))
	hp = 0
	pI = m.G50
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	Fn4683(m, pJ, pH, hp)
	a = m.M
	hq = hp
bX:
	bM = hq
	bN = 35
c:
	ai = 0
	w = l1
	x = b
	y = bM
	z = ai
	A = ai
	B = ai
	C = ai
	D = ai
	E = ai
	F = ai
	G = ai
	H = ai
	I = ai
	J = ai
	K = ai
	L = bN
a:
	or = m.G1
	Fn4649(m, or+67996, L, or+1526)
	a = m.M
	e9 = w
	os = x
	ot = 0
	dU = y
	dV = z
	dW = A
	dX = B
	dY = C
	dZ = D
	d0 = E
	d1 = F
	d2 = G
	d3 = H
	d4 = I
	d5 = J
	d6 = K
bY:
	if d6 == 0 {
		goto B
	}
	ou = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ou {
		goto B
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ov
	if ov != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
B:
	if d5 == 0 {
		goto C
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ow {
		goto C
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ox
	if ox != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
C:
	if d4 == 0 {
		goto D
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < oy {
		goto D
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = oz
	if oz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
D:
	if d3 == 0 {
		goto E
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < oA {
		goto E
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = oB
	if oB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
E:
	if d2 == 0 {
		goto F
	}
	oC = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oC {
		goto F
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oD
	if oD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
F:
	if d1 == 0 {
		goto G
	}
	oE = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oE {
		goto G
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oF
	if oF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
G:
	if d0 == 0 {
		goto H
	}
	oG = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oG {
		goto H
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oH
	if oH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
H:
	if dZ == 0 {
		goto I
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oI {
		goto I
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oJ
	if oJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
I:
	if dY == 0 {
		goto J
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oK {
		goto J
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oL
	if oL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
J:
	if dX == 0 {
		goto K
	}
	oM = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oM {
		goto K
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oN
	if oN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
K:
	if dW == 0 {
		goto L
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oO {
		goto L
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = oP
	if oP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
L:
	if dV == 0 {
		goto M
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oQ {
		goto M
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = oR
	if oR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
M:
	if dU == 0 {
		goto N
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < oS {
		goto N
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = oT
	if oT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
N:
	oU = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < oU {
		goto aj
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = oV
	if oV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
aj:
	m.G0 = os + 160
	return ot
ak:
	op = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < op {
		w = eS
		x = eT
		y = eV
		z = eW
		A = eX
		B = eY
		C = eZ
		D = e0
		E = e1
		F = e2
		G = e3
		H = e4
		I = e5
		J = e6
		K = e7
		L = e8
		goto a
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = oq
	if oq != 0 {
		w = eS
		x = eT
		y = eV
		z = eW
		A = eX
		B = eY
		C = eZ
		D = e0
		E = e1
		F = e2
		G = e3
		H = e4
		I = e5
		J = e6
		K = e7
		L = e8
		goto a
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	w = eS
	x = eT
	y = eV
	z = eW
	A = eX
	B = eY
	C = eZ
	D = e0
	E = e1
	F = e2
	G = e3
	H = e4
	I = e5
	J = e6
	K = e7
	L = e8
	goto a
h:
	if a1 == 0 {
		goto O
	}
	on = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < on {
		goto O
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oo
	if oo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	if cJ == 0 {
		w = cH
		x = cI
		y = cK
		z = cL
		A = cM
		B = cN
		C = cO
		D = cP
		E = cQ
		F = cR
		G = cS
		H = cT
		I = cU
		J = cV
		K = cW
		L = cX
		goto a
	}
	eS = cH
	eT = cI
	eU = cJ
	eV = cK
	eW = cL
	eX = cM
	eY = cN
	eZ = cO
	e0 = cP
	e1 = cQ
	e2 = cR
	e3 = cS
	e4 = cT
	e5 = cU
	e6 = cV
	e7 = cW
	e8 = cX
	goto ak
o:
	ol = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ol {
		cH = co
		cI = cp
		cJ = cq
		cK = cr
		cL = cs
		cM = ct
		cN = cu
		cO = cv
		cP = cw
		cQ = cx
		cR = cy
		cS = cz
		cT = cA
		cU = cB
		cV = cC
		cW = cD
		cX = cE
		a1 = cG
		goto h
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = om
	if om != 0 {
		cH = co
		cI = cp
		cJ = cq
		cK = cr
		cL = cs
		cM = ct
		cN = cu
		cO = cv
		cP = cw
		cQ = cx
		cR = cy
		cS = cz
		cT = cA
		cU = cB
		cV = cC
		cW = cD
		cX = cE
		a1 = cG
		goto h
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	cH = co
	cI = cp
	cJ = cq
	cK = cr
	cL = cs
	cM = ct
	cN = cu
	cO = cv
	cP = cw
	cQ = cx
	cR = cy
	cS = cz
	cT = cA
	cU = cB
	cV = cC
	cW = cD
	cX = cE
	a1 = cG
	goto h
d:
	if bK == 0 {
		cH = bt
		cI = bu
		cJ = bv
		cK = bw
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		cV = bH
		cW = bI
		cX = bJ
		a1 = bL
		goto h
	}
	co = bt
	cp = bu
	cq = bv
	cr = bw
	cs = bx
	ct = by
	cu = bz
	cv = bA
	cw = bB
	cx = bC
	cy = bD
	cz = bE
	cA = bF
	cB = bG
	cC = bH
	cD = bI
	cE = bJ
	cF = bK
	cG = bL
	goto o
p:
	oj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < oj {
		bt = b4
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		bB = cd
		bC = ce
		bD = cf
		bE = cg
		bF = ch
		bG = ci
		bH = cj
		bI = ck
		bJ = cl
		bK = cm
		bL = cn
		goto d
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ok
	if ok != 0 {
		bt = b4
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		bB = cd
		bC = ce
		bD = cf
		bE = cg
		bF = ch
		bG = ci
		bH = cj
		bI = ck
		bJ = cl
		bK = cm
		bL = cn
		goto d
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bt = b4
	bu = b6
	bv = b7
	bw = b8
	bx = b9
	by = ca
	bz = cb
	bA = cc
	bB = cd
	bC = ce
	bD = cf
	bE = cg
	bF = ch
	bG = ci
	bH = cj
	bI = ck
	bJ = cl
	bK = cm
	bL = cn
	goto d
q:
	gE = 0
	if dC == gE {
		bt = dB
		bu = dD
		bv = gE
		bw = dE
		bx = dF
		by = dG
		bz = dH
		bA = dI
		bB = dJ
		bC = dK
		bD = dL
		bE = dM
		bF = dN
		bG = dO
		bH = dP
		bI = dQ
		bJ = dR
		bK = dS
		bL = dT
		goto d
	}
	b4 = dB
	b5 = dC
	b6 = dD
	b7 = gE
	b8 = dE
	b9 = dF
	ca = dG
	cb = dH
	cc = dI
	cd = dJ
	ce = dK
	cf = dL
	cg = dM
	ch = dN
	ci = dO
	cj = dP
	ck = dQ
	cl = dR
	cm = dS
	cn = dT
	goto p
i:
	oh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oh {
		dB = l1
		dC = bb
		dD = b
		dE = bd
		dF = be
		dG = bf
		dH = bg
		dI = bh
		dJ = bi
		dK = bj
		dL = bk
		dM = bl
		dN = bm
		dO = bn
		dP = bo
		dQ = bp
		dR = bq
		dS = br
		dT = bs
		goto q
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = oi
	if oi != 0 {
		dB = l1
		dC = bb
		dD = b
		dE = bd
		dF = be
		dG = bf
		dH = bg
		dI = bh
		dJ = bi
		dK = bj
		dL = bk
		dM = bl
		dN = bm
		dO = bn
		dP = bo
		dQ = bp
		dR = bq
		dS = br
		dT = bs
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	dB = l1
	dC = bb
	dD = b
	dE = bd
	dF = be
	dG = bf
	dH = bg
	dI = bh
	dJ = bi
	dK = bj
	dL = bk
	dM = bl
	dN = bm
	dO = bn
	dP = bo
	dQ = bp
	dR = bq
	dS = br
	dT = bs
	goto q
r:
	of = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < of {
		goto al
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = og
	if og != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
al:
	if dk == 0 {
		dB = l1
		dC = dj
		dD = b
		dE = dl
		dF = dm
		dG = dn
		dH = do
		dI = dp
		dJ = dq
		dK = dr
		dL = ds
		dM = dt
		dN = du
		dO = dv
		dP = dw
		dQ = dx
		dR = dy
		dS = dz
		dT = dA
		goto q
	}
	bb = dj
	bc = dk
	bd = dl
	be = dm
	bf = dn
	bg = do
	bh = dp
	bi = dq
	bj = dr
	bk = ds
	bl = dt
	bm = du
	bn = dv
	bo = dw
	bp = dx
	bq = dy
	br = dz
	bs = dA
	goto i
am:
	oe = 0
	dj = nX
	b3 = nY
	dk = nZ
	dl = n0
	dm = n1
	dn = n2
	do = n3
	dp = n4
	dq = n5
	dr = n6
	ds = n7
	dt = n8
	du = n9
	dv = oa
	dw = ob
	dx = oc
	dy = od
	dz = oe
	dA = oe
	goto r
an:
	nX = 0
	nY = nH
	nZ = nI
	n0 = nJ
	n1 = nK
	n2 = nL
	n3 = nM
	n4 = nN
	n5 = nO
	n6 = nP
	n7 = nQ
	n8 = nR
	n9 = nS
	oa = nT
	ob = nU
	oc = nV
	od = nW
	goto am
ao:
	nG = 0
	nH = ns
	nI = nG
	nJ = nG
	nK = nt
	nL = nu
	nM = nv
	nN = nw
	nO = nx
	nP = ny
	nQ = nz
	nR = nA
	nS = nB
	nT = nC
	nU = nD
	nV = nE
	nW = nF
	goto an
ap:
	ns = nf
	nt = 0
	nu = ng
	nv = nh
	nw = ni
	nx = nj
	ny = nk
	nz = nl
	nA = nm
	nB = nn
	nC = no
	nD = np
	nE = nq
	nF = nr
	goto ao
P:
	gD = 0
	nf = gt
	ng = gD
	nh = gD
	ni = gD
	nj = gu
	nk = gv
	nl = gw
	nm = gx
	nn = gy
	no = gz
	np = gA
	nq = gB
	nr = gC
	goto ap
aq:
	gs = 0
	gt = m8
	gu = gs
	gv = gs
	gw = gs
	gx = m9
	gy = na
	gz = nb
	gA = nc
	gB = nd
	gC = ne
	goto P
ar:
	m8 = m2
	m9 = 0
	na = m3
	nb = m4
	nc = m5
	nd = m6
	ne = m7
	goto aq
as:
	m2 = mX
	m3 = 0
	m4 = mY
	m5 = mZ
	m6 = m0
	m7 = m1
	goto ar
at:
	mX = az
	mY = 0
	mZ = mU
	m0 = mV
	m1 = mW
	goto as
Q:
	mU = gq
	mV = 0
	mW = gr
	goto at
au:
	V = 0
	bb = V
	bc = mR
	bd = V
	be = V
	bf = V
	bg = V
	bh = V
	bi = V
	bj = V
	bk = V
	bl = V
	bm = V
	bn = V
	bo = mS
	bp = c
	bq = mT
	br = V
	bs = V
	goto i
s:
	uS = m.G1
	uT = m.G16
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	m.Env.PyErr_SetString(m, uU, uS+36487)
	a = m.M
	mR = eP
	mS = eQ
	mT = eR
	goto au
R:
	mX = gp
	mY = hS
	mZ = e
	m0 = c
	m1 = 39
	goto as
j:
	aa = 0
	bb = aa
	bc = dg
	bd = aa
	be = aa
	bf = aa
	bg = aa
	bh = aa
	bi = aa
	bj = aa
	bk = aa
	bl = aa
	bm = aa
	bn = aa
	bo = e
	bp = c
	bq = dh
	br = aa
	bs = di
	goto i
S:
	dg = gn
	dh = 39
	di = 0
	goto j
T:
	dg = gl
	dh = 39
	di = gm
	goto j
U:
	m8 = ar
	m9 = gj
	na = 0
	nb = d
	nc = e
	nd = c
	ne = gk
	goto aq
av:
	nH = mG
	nI = mH
	nJ = 0
	nK = mI
	nL = mJ
	nM = mK
	nN = mL
	nO = mM
	nP = mN
	nQ = mO
	nR = mP
	nS = f
	nT = d
	nU = e
	nV = c
	nW = mQ
	goto an
aw:
	eO = 0
	mG = mz
	mH = mA
	mI = eO
	mJ = eO
	mK = eO
	mL = eO
	mM = mB
	mN = mC
	mO = mD
	mP = mE
	mQ = mF
	goto av
t:
	mz = u
	mA = O
	mB = eL
	mC = af
	mD = ae
	mE = eM
	mF = eN
	goto aw
ax:
	mu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mu {
		goto ay
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mv
	if mv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	uM = m.G5
	uN = Fn4776(m)
	a = m.M
	if uN != 0 {
		my = uM
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mt
	mw = m.G1
	if a5 != 0 {
		goto b0
	}
	mx = 18628
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mw + mx
	uO = m.G38
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_Format(m, uP, mw+37992, b+96)
	a = m.M
	uR = m.G5
	my = uR
bZ:
	b2 = 0
	nX = a5
	nY = u
	nZ = b2
	n0 = b2
	n1 = b2
	n2 = b2
	n3 = b2
	n4 = b2
	n5 = 0
	n6 = af
	n7 = ae
	n8 = my
	n9 = f
	oa = d
	ob = e
	oc = c
	od = fA
	goto am
az:
	df = 0
	w = l1
	x = b
	y = ms
	z = df
	A = df
	B = df
	C = df
	D = df
	E = j
	F = k
	G = i
	H = f
	I = d
	J = e
	K = c
	L = 48
	goto a
aA:
	ms = 0
	goto az
e:
	w = l1
	x = b
	y = bX
	z = bY
	A = bZ
	B = b0
	C = 0
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = e
	K = c
	L = b1
	goto a
f:
	gi = 0
	bX = bV
	bY = gi
	bZ = gi
	b0 = gi
	b1 = bW
	goto e
V:
	de = 0
	if ey == de {
		cH = l1
		cI = b
		cJ = de
		cK = ez
		cL = eA
		cM = eB
		cN = eC
		cO = eD
		cP = eE
		cQ = eF
		cR = eG
		cS = eH
		cT = f
		cU = d
		cV = eI
		cW = c
		cX = eJ
		a1 = eK
		goto h
	}
	dj = de
	b3 = ey
	dk = de
	dl = ez
	dm = eA
	dn = eB
	do = eC
	dp = eD
	dq = eE
	dr = eF
	ds = eG
	dt = eH
	du = f
	dv = d
	dw = eI
	dx = c
	dy = eJ
	dz = de
	dA = eK
	goto r
W:
	dd = 0
	ey = gf
	ez = dd
	eA = dd
	eB = dd
	eC = dd
	eD = dd
	eE = g
	eF = j
	eG = k
	eH = i
	eI = e
	eJ = gg
	eK = gh
	goto V
aB:
	mm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mm {
		goto aC
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mn
	if mn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	mo = 52
	mp = 0
	uI = Fn4776(m)
	a = m.M
	if uI != 0 {
		gf = bR
		gg = mo
		gh = mp
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ml
	mq = m.G1
	if bR != 0 {
		goto b2
	}
	mr = 18628
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mq + mr
	uJ = m.G38
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_Format(m, uK, mq+37992, b+48)
	a = m.M
	gf = bR
	gg = mo
	gh = mp
	goto W
aD:
	bX = fP
	bY = 0
	bZ = l
	b0 = o
	b1 = mk
	goto e
k:
	nf = at
	ng = l
	nh = p
	ni = dc
	nj = g
	nk = j
	nl = k
	nm = i
	nn = f
	no = d
	np = e
	nq = c
	nr = 55
	goto ap
b:
	uE = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[25])))
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	me = *(*int32)(unsafe.Add(a, uint32(uF)+76))
	if me == 0 {
		goto b4
	}
	uG = m.T0[me].(func(*base.Module, int32, int32, int32) int32)(m, l0, md, ao)
	a = m.M
	mf = uG
b5:
	if 0 <= mf {
		goto b6
	}
	w = ao
	x = b
	y = aI
	z = aJ
	A = aK
	B = aL
	C = aM
	D = aN
	E = aO
	F = aP
	G = aQ
	H = aR
	I = aS
	J = aT
	K = aU
	L = 72
	goto a
X:
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ao = f1
	aI = f2
	aJ = f3
	aK = f4
	aL = f5
	aM = f6
	aN = f7
	aO = f8
	aP = f9
	aQ = ga
	aR = gb
	aS = gc
	aT = gd
	aU = ge
	goto b
A:
	pR = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[26])))
	pS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if ht == 0 {
		goto b7
	}
	pT = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, l2, hs)
	a = m.M
	az = pT
b8:
	fh = 0
	if az != 0 {
		goto b9
	}
	bM = fh
	bN = 37
	goto c
bW:
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[23])))
	if pL == 0 {
		goto A
	}
	pM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if pM == 0 {
		goto A
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[27])))
	hr = 0
	pP = m.G50
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	Fn4683(m, pQ, pO, hr)
	a = m.M
	bM = hr
	bN = 36
	goto c
bT:
	o4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o4 != 0 {
		goto ca
	}
	W = 0
	ao = l1
	aI = W
	aJ = W
	aK = W
	aL = W
	aM = W
	aN = W
	aO = W
	aP = W
	aQ = W
	aR = W
	aS = W
	aT = W
	aU = W
	goto b
bU:
	gG = 0
	gH = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gG <= gH {
		ho = gH
		goto bV
	}
	hq = gG
	goto bX
ca:
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[23])))
	if o6 == 0 {
		goto cb
	}
	o7 = m.G11
	if l1 == o7 {
		goto aE
	}
	o8 = m.G12
	if l1 == o8 {
		goto aE
	}
	o9 = m.G5
	if l1 != o9 {
		goto cc
	}
aE:
	pa = m.G11
	gK = base.B2i32(l1 == pa)
cd:
	if gK != 0 {
		pb = m.G1
		pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[28])))
		gL = 0
		pd = m.G50
		pe = *(*int32)(unsafe.Add(a, uint32(pd)))
		Fn4683(m, pe, pc, gL)
		a = m.M
		bM = gL
		bN = 69
		goto c
	}
cb:
	gM = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[29])))
	fa = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[30])))
	pg = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, pf, fa, pg)
	a = m.M
	if cY == 0 {
		goto ce
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gN {
		ay = cY
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gN + 1
	ay = cY
aF:
	pk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	pl = m.G28
	if pk == pl {
		goto cf
	}
	gU = b + 116
	cZ = ay
	bO = 0
	gV = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pn
	gW = 0
	aV = Fn4644(m, cZ, gU, gV, gW)
	a = m.M
	if bO == gW {
		goto Y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto Y
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Y:
	gZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gZ {
		goto aG
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = g0
	if g0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aG:
	if aV == 0 {
		goto Z
	}
	po = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[32])))
	pp = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if g2 == 0 {
		goto ch
	}
	pq = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, aV, g1)
	a = m.M
	ap = pq
ci:
	if ap != 0 {
		goto cj
	}
	N = 0
	b4 = l1
	b5 = aV
	b6 = b
	b7 = N
	b8 = N
	b9 = N
	ca = N
	cb = N
	cc = N
	cd = N
	ce = N
	cf = N
	cg = N
	ch = N
	ci = N
	cj = N
	ck = N
	cl = 70
	cm = N
	cn = N
	goto p
cc:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cd
	}
	bM = gI
	bN = 69
	goto c
Z:
	bM = 0
	bN = 70
	goto c
ce:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto ck
	}
	ph = m.G15
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, gO, pi)
	a = m.M
	if pj == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gP = Fn4652(m, fa)
	a = m.M
	if gP == 0 {
		goto Z
	}
	ay = gP
	goto aF
cf:
	fb = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < gQ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = gQ + 1
cl:
	gR = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < gR {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = gR + 1
cm:
	gS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gS {
		goto aH
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gT
	if gT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aH:
	gU = b + 112
	cZ = fb
	bO = fc
	gV = 2
	goto cg
ch:
	pr = m.Env.PyObject_GetAttr(m, aV, g1)
	a = m.M
	ap = pr
	goto ci
cj:
	g3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g3 {
		goto aI
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g4
	if g4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aI:
	a2 = m.Env.PyDict_Copy(m, l3)
	a = m.M
	if a2 == 0 {
		X = 0
		eS = l1
		eT = b
		eU = ap
		eV = X
		eW = X
		eX = X
		eY = X
		eZ = X
		e0 = X
		e1 = X
		e2 = X
		e3 = X
		e4 = X
		e5 = X
		e6 = X
		e7 = X
		e8 = 70
		goto ak
	}
	ps = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[33])))
	pt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(pt)+64))
	if g6 == 0 {
		goto cn
	}
	fd = 70
	fe = 0
	pu = m.G1
	pv = m.Env.Py_EnterRecursiveCall(m, pu+9520)
	a = m.M
	if pv != 0 {
		d8 = fe
		d9 = fd
		goto aa
	}
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, ap, g5, a2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g7 != 0 {
		aW = g7
		goto aJ
	}
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw != 0 {
		d8 = fe
		d9 = fd
		goto aa
	}
	px = m.G1
	py = m.G16
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	m.Env.PyErr_SetString(m, pz, px+36487)
	a = m.M
	d8 = fe
	d9 = fd
aa:
	S = 0
	b4 = l1
	b5 = a2
	b6 = b
	b7 = ap
	b8 = S
	b9 = S
	ca = S
	cb = S
	cc = S
	cd = S
	ce = S
	cf = S
	cg = S
	ch = S
	ci = S
	cj = S
	ck = d8
	cl = d9
	cm = S
	cn = S
	goto p
aJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g9 {
		goto aK
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ha
	if ha != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	hb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hb {
		goto aL
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hc
	if hc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aL:
	pA = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[34])))
	pB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	he = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if he == 0 {
		goto co
	}
	pC = m.T0[he].(func(*base.Module, int32, int32) int32)(m, aW, hd)
	a = m.M
	aj = pC
cp:
	if aj != 0 {
		goto cq
	}
	Q = 0
	co = l1
	cp = b
	cq = Q
	cr = Q
	cs = Q
	ct = Q
	cu = Q
	cv = Q
	cw = Q
	cx = Q
	cy = Q
	cz = Q
	cA = Q
	cB = Q
	cC = Q
	cD = Q
	cE = 70
	cF = aW
	cG = Q
	goto o
cn:
	g8 = m.Env.PyObject_Call(m, ap, g5, a2)
	a = m.M
	if g8 != 0 {
		aW = g8
		goto aJ
	}
	d8 = 0
	d9 = 70
	goto aa
co:
	pD = m.Env.PyObject_GetAttr(m, aW, hd)
	a = m.M
	aj = pD
	goto cp
cq:
	hf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hf {
		goto aM
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hg
	if hg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	hh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hh + 1
cr:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ff
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	d7 = m.Env.PyObject_VectorcallMethod(m, pF, b+112, int32(-2147483647), ff)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hi {
		goto ab
	}
	fg = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		hk = fg
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj
cs:
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hl
	if hl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	if d7 == 0 {
		bM = ff
		bN = 70
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(hm <= 1073741823) {
		Y = 0
		ao = d7
		aI = Y
		aJ = Y
		aK = Y
		aL = Y
		aM = Y
		aN = Y
		aO = Y
		aP = Y
		aQ = Y
		aR = Y
		aS = Y
		aT = Y
		aU = Y
		goto b
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hn
	n = 0
	if hn != 0 {
		ao = d7
		aI = n
		aJ = n
		aK = n
		aL = n
		aM = n
		aN = n
		aO = n
		aP = n
		aQ = n
		aR = n
		aS = n
		aT = n
		aU = n
		goto b
	}
	f1 = d7
	f2 = n
	f3 = n
	f4 = n
	f5 = n
	f6 = n
	f7 = n
	f8 = n
	f9 = n
	ga = n
	gb = n
	gc = n
	gd = n
	ge = n
	goto X
b7:
	pU = m.Env.PyObject_GetAttr(m, l2, hs)
	a = m.M
	az = pU
	goto b8
b9:
	pV = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[36])))
	pW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(pW)+64))
	if hv == 0 {
		goto ct
	}
	fi = 37
	pX = m.G1
	pY = m.Env.Py_EnterRecursiveCall(m, pX+9520)
	a = m.M
	if pY == 0 {
		goto cu
	}
	hw = 0
	mU = hw
	mV = hw
	mW = fi
	goto at
aN:
	hA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hA {
		goto aO
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hB
	if hB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	p3 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[26])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if hD == 0 {
		goto cv
	}
	p5 = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l2, hC)
	a = m.M
	ak = p5
cw:
	if ak != 0 {
		goto cx
	}
	al = 0
	w = l1
	x = b
	y = fh
	z = al
	A = al
	B = al
	C = al
	D = al
	E = al
	F = al
	G = al
	H = al
	I = al
	J = al
	K = c
	L = 38
	goto a
ct:
	hy = 0
	hz = m.Env.PyObject_Call(m, az, hu, hy)
	a = m.M
	if hz != 0 {
		c = hz
		goto aN
	}
	gq = hy
	gr = 37
	goto Q
cu:
	fj = 0
	hx = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, az, hu, fj)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hx != 0 {
		c = hx
		goto aN
	}
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ != 0 {
		gq = fj
		gr = fi
		goto Q
	}
	p0 = m.G1
	p1 = m.G16
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	m.Env.PyErr_SetString(m, p2, p0+36487)
	a = m.M
	gq = fj
	gr = fi
	goto Q
cv:
	p6 = m.Env.PyObject_GetAttr(m, l2, hC)
	a = m.M
	ak = p6
	goto cw
cx:
	p7 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[37])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(p8)+64))
	if hF == 0 {
		goto cy
	}
	p9 = m.G1
	qa = m.Env.Py_EnterRecursiveCall(m, p9+9520)
	a = m.M
	if qa == 0 {
		goto cz
	}
	hK = 38
	hL = 0
cA:
	T = 0
	bb = T
	bc = ak
	bd = T
	be = T
	bf = T
	bg = T
	bh = T
	bi = T
	bj = T
	bk = T
	bl = T
	bm = T
	bn = T
	bo = T
	bp = c
	bq = hK
	br = T
	bs = hL
	goto i
aP:
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto aQ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	hO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qc = m.G9
	qd = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[38])))
	if hO == qc {
		goto cB
	}
	qe = m.G22
	if hO != qe {
		goto cC
	}
cB:
	qf = Fn4772(m, l2, hP)
	a = m.M
	aA = qf
cD:
	if aA != 0 {
		goto cE
	}
	aq = 0
	w = l1
	x = b
	y = fh
	z = aq
	A = aq
	B = aq
	C = aq
	D = aq
	E = aq
	F = aq
	G = aq
	H = aq
	I = aq
	J = e
	K = c
	L = 39
	goto a
cy:
	hI = 0
	hJ = m.Env.PyObject_Call(m, ak, hE, hI)
	a = m.M
	if hJ != 0 {
		e = hJ
		goto aP
	}
	hK = 38
	hL = hI
	goto cA
cz:
	fk = 0
	hG = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, ak, hE, fk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hG != 0 {
		e = hG
		goto aP
	}
	hH = 38
	qb = m.Env.PyErr_Occurred(m)
	a = m.M
	if qb != 0 {
		mR = ak
		mS = fk
		mT = hH
		goto au
	}
	eP = ak
	eQ = fk
	eR = hH
	goto s
cC:
	qg = m.Env.PyObject_GetItem(m, l2, hP)
	a = m.M
	aA = qg
	goto cD
cE:
	qh = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[32])))
	qi = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if hR == 0 {
		goto cF
	}
	qj = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, aA, hQ)
	a = m.M
	ab = qj
cG:
	hS = 0
	if ab == hS {
		gp = aA
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hT {
		goto aR
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hU
	if hU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aR:
	ql = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[39])))
	qm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(qm)+64))
	if hW == 0 {
		goto cH
	}
	qn = m.G1
	qo = m.Env.Py_EnterRecursiveCall(m, qn+9520)
	a = m.M
	if qo != 0 {
		gn = ab
		goto S
	}
	hX = 0
	hY = m.T0[hW].(func(*base.Module, int32, int32, int32) int32)(m, ab, hV, hX)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY != 0 {
		aX = hY
		goto aS
	}
	hZ = 39
	qp = m.Env.PyErr_Occurred(m)
	a = m.M
	if qp == 0 {
		eP = ab
		eQ = e
		eR = hZ
		goto s
	}
	dg = ab
	dh = hZ
	di = hX
	goto j
cF:
	qk = m.Env.PyObject_GetAttr(m, aA, hQ)
	a = m.M
	ab = qk
	goto cG
aS:
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h1 {
		goto aT
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h2
	if h2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	qq = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[32])))
	qr = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if h4 == 0 {
		goto cI
	}
	qs = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, aX, h3)
	a = m.M
	ac = qs
cJ:
	if ac == 0 {
		gp = aX
		goto R
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto aU
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aU:
	qu = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[40])))
	qv = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(qv)+64))
	if h8 == 0 {
		goto cK
	}
	qw = m.G1
	qx = m.Env.Py_EnterRecursiveCall(m, qw+9520)
	a = m.M
	if qx != 0 {
		gn = ac
		goto S
	}
	h9 = 0
	ia = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, ac, h7, h9)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ia != 0 {
		aY = ia
		goto aV
	}
	ib = 39
	qy = m.Env.PyErr_Occurred(m)
	a = m.M
	if qy == 0 {
		eP = ac
		eQ = e
		eR = ib
		goto s
	}
	dg = ac
	dh = ib
	di = h9
	goto j
cH:
	fl = 0
	h0 = m.Env.PyObject_Call(m, ab, hV, fl)
	a = m.M
	if h0 == fl {
		gl = ab
		gm = fl
		goto T
	}
	aX = h0
	goto aS
cI:
	qt = m.Env.PyObject_GetAttr(m, aX, h3)
	a = m.M
	ac = qt
	goto cJ
aV:
	id = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < id {
		goto aW
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ie
	if ie != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	qz = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[32])))
	qA = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(qA)+72))
	if ih == 0 {
		goto cL
	}
	qB = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, aY, ig)
	a = m.M
	ad = qB
cM:
	if ad == 0 {
		gp = aY
		goto R
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ii {
		goto aX
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ij
	if ij != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aX:
	qD = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[41])))
	qE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qE)+64))
	if il == 0 {
		goto cN
	}
	qF = m.G1
	qG = m.Env.Py_EnterRecursiveCall(m, qF+9520)
	a = m.M
	if qG != 0 {
		gn = ad
		goto S
	}
	im = 0
	in = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, ad, ik, im)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if in != 0 {
		d = in
		goto aY
	}
	io = 39
	qH = m.Env.PyErr_Occurred(m)
	a = m.M
	if qH == 0 {
		eP = ad
		eQ = e
		eR = io
		goto s
	}
	dg = ad
	dh = io
	di = im
	goto j
cK:
	fm = 0
	ic = m.Env.PyObject_Call(m, ac, h7, fm)
	a = m.M
	if ic == fm {
		gl = ac
		gm = fm
		goto T
	}
	aY = ic
	goto aV
cL:
	qC = m.Env.PyObject_GetAttr(m, aY, ig)
	a = m.M
	ad = qC
	goto cM
aY:
	iq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iq {
		goto aZ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ir
	if ir != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aZ:
	qI = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[26])))
	qJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	it = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if it == 0 {
		goto cO
	}
	qK = m.T0[it].(func(*base.Module, int32, int32) int32)(m, l2, is)
	a = m.M
	ar = qK
cP:
	iu = 0
	if ar != 0 {
		goto cQ
	}
	aB = 0
	w = l1
	x = b
	y = iu
	z = aB
	A = aB
	B = aB
	C = aB
	D = aB
	E = aB
	F = aB
	G = aB
	H = aB
	I = d
	J = e
	K = c
	L = 40
	goto a
cN:
	fn = 0
	ip = m.Env.PyObject_Call(m, ad, ik, fn)
	a = m.M
	if ip == fn {
		gl = ad
		gm = fn
		goto T
	}
	d = ip
	goto aY
cO:
	qL = m.Env.PyObject_GetAttr(m, l2, is)
	a = m.M
	ar = qL
	goto cP
cQ:
	qM = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[42])))
	qN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(qN)+64))
	if iw == 0 {
		goto cR
	}
	fo = 40
	qO = m.G1
	qP = m.Env.Py_EnterRecursiveCall(m, qO+9520)
	a = m.M
	if qP == 0 {
		goto cS
	}
	m2 = ar
	m3 = 0
	m4 = d
	m5 = e
	m6 = c
	m7 = fo
	goto ar
a0:
	iA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iA {
		goto a1
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iB
	if iB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	qU = m.G5
	iC = *(*int32)(unsafe.Add(a, uint32(qU)))
	if 1073741823 < iC {
		goto cT
	}
	qV = m.G5
	*(*int32)(unsafe.Add(a, uint32(qV))) = iC + 1
cT:
	iD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qW = m.G9
	qX = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[43])))
	if iD == qW {
		goto cU
	}
	qY = m.G22
	if iD != qY {
		goto cV
	}
cU:
	qZ = Fn4772(m, l2, iE)
	a = m.M
	Z = qZ
cW:
	q1 = m.G5
	if Z != 0 {
		goto cX
	}
	a3 = 0
	w = l1
	x = b
	y = iu
	z = a3
	A = a3
	B = a3
	C = a3
	D = a3
	E = a3
	F = a3
	G = q1
	H = f
	I = d
	J = e
	K = c
	L = 43
	goto a
cR:
	iy = 0
	iz = m.Env.PyObject_Call(m, ar, iv, iy)
	a = m.M
	if iz != 0 {
		f = iz
		goto a0
	}
	gj = iy
	gk = 40
	goto U
cS:
	fp = 0
	ix = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, ar, iv, fp)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ix != 0 {
		f = ix
		goto a0
	}
	qQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qQ != 0 {
		gj = fp
		gk = fo
		goto U
	}
	qR = m.G1
	qS = m.G16
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	m.Env.PyErr_SetString(m, qT, qR+36487)
	a = m.M
	gj = fp
	gk = fo
	goto U
cV:
	q0 = m.Env.PyObject_GetItem(m, l2, iE)
	a = m.M
	Z = q0
	goto cW
cX:
	iF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q2 = m.G20
	if iF == q2 {
		goto cY
	}
	q3 = m.G21
	if iF != q3 {
		goto cZ
	}
cY:
	iG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if iG <= 1073741823 {
		goto c0
	}
	u = Z
	ee = 0
	c0 = 0
ac:
	iL = 0
	ae = iL
	a4 = ee
	af = iL
c1:
	if c0 != 0 {
		goto c2
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q9 = m.G20
	iM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if q8 != q9 {
		goto c3
	}
	if iM <= a4 {
		goto u
	}
	ra = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ra+a4<<2)))
	iN = *(*int32)(unsafe.Add(a, uint32(fs)))
	if iN < 1073741824 {
		iP = iN
		fu = fs
		goto a2
	}
	fv = fs
a3:
	O = fv
	iU = a4 + 1
c4:
	iV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ri = m.G21
	if iV == ri {
		goto c5
	}
	rj = m.G20
	if iV != rj {
		goto c6
	}
	iW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if iW != 2 {
		c1 = iW
		goto a4
	}
	iX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iY {
		iZ = iX
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = iY + 1
	rk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iZ = rk
c7:
	fw = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if i0 <= 1073741823 {
		i7 = ef
		i8 = i0
		fz = fw
		goto a5
	}
	c2 = ef
	c3 = fw
a6:
	i9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i9 {
		P = c2
		U = c3
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ja
	if ja == 0 {
		jg = c2
		jh = O
		ji = c3
		goto a7
	}
	P = c2
	U = c3
v:
	if ae == 0 {
		goto ad
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jj {
		goto ad
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jk
	if jk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	if af == 0 {
		goto ae
	}
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto ae
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	rA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[44])))
	rB = m.G5
	if a6 != rB {
		goto c8
	}
	rC = m.G5
	if P != rC {
		goto w
	}
l:
	jt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jt {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = jt + 1
c9:
	ju = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	jv = 0
	jw = m.Env.PyObject_VectorcallMethod(m, rS, b+112, int32(-2147483646), jv)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jx {
		goto a8
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jy
	if jy != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a8:
	rT = m.G5
	if jw != 0 {
		goto da
	}
	bQ = 0
	ey = u
	ez = bQ
	eA = bQ
	eB = bQ
	eC = bQ
	eD = bQ
	eE = bQ
	eF = U
	eG = P
	eH = rT
	eI = e
	eJ = 45
	eK = jv
	goto V
a9:
	if 1073741823 < fr {
		u = eb
		ee = ec
		c0 = ed
		goto ac
	}
	iK = fr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iK
	if iK != 0 {
		u = eb
		ee = ec
		c0 = ed
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	u = eb
	ee = ec
	c0 = ed
	goto ac
cZ:
	q4 = m.G5
	ea = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if ea != 0 {
		goto db
	}
	am = 0
	bb = am
	bc = Z
	bd = am
	be = am
	bf = am
	bg = am
	bh = am
	bi = am
	bj = am
	bk = am
	bl = q4
	bm = f
	bn = d
	bo = e
	bp = c
	bq = 43
	br = am
	bs = am
	goto i
c0:
	iH = iG + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iH
	iI = 0
	fr = iH
	eb = Z
	ec = iI
	ed = iI
	goto a9
db:
	q5 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(q5)+112))
	q6 = m.G5
	if iJ == 0 {
		fq = 0
		mz = ea
		mA = Z
		mB = fq
		mC = fq
		mD = fq
		mE = q6
		mF = 43
		goto aw
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	fr = q7
	eb = ea
	ec = -1
	ed = iJ
	goto a9
x:
	jD = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[29])))
	fG = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[47])))
	rY = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, rX, fG, rY)
	a = m.M
	if c5 == 0 {
		goto dc
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jE {
		aD = c5
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = jE + 1
	aD = c5
ba:
	r2 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	r3 = m.G28
	if r2 == r3 {
		goto dd
	}
	a7 = aD
	aZ = 0
	ei = -2147483647
	ej = b + 116
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	jL = 0
	g = Fn4644(m, a7, ej, ei, jL)
	a = m.M
	if aZ == jL {
		goto ag
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jM {
		goto ag
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jN
	if jN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	jO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jO {
		goto bb
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jP
	if jP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	c8 = 0
	if g == c8 {
		ms = c8
		goto az
	}
	r4 = m.G5
	if g == r4 {
		goto bc
	}
	r5 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[48])))
	r6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if jR == 0 {
		goto de
	}
	r7 = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, g, jQ)
	a = m.M
	an = r7
df:
	if an != 0 {
		goto dg
	}
	bV = c8
	bW = 49
	goto f
u:
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	rf = m.G5
	if 1073741823 < iS {
		j = af
		k = ae
		i = rf
		goto x
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iT
	rg = m.G5
	if iT != 0 {
		j = af
		k = ae
		i = rg
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	rh = m.G5
	j = af
	k = ae
	i = rh
	goto x
c2:
	iQ = m.T0[c0].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if iQ != 0 {
		O = iQ
		iU = a4
		goto c4
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto u
	}
	rb = m.G37
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.G5
	re = Fn4684(m, iR, rc)
	a = m.M
	if re != 0 {
		goto dh
	}
	gt = u
	gu = 0
	gv = af
	gw = ae
	gx = rd
	gy = f
	gz = d
	gA = e
	gB = c
	gC = 43
	goto P
a2:
	*(*int32)(unsafe.Add(a, uint32(fu))) = iP + 1
	fv = fu
	goto a3
c3:
	if iM <= a4 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u+16+a4<<2)))
	iO = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < iO {
		fv = ft
		goto a3
	}
	iP = iO
	fu = ft
	goto a2
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
a7:
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
	P = jg
	U = ji
	goto v
c6:
	fA = 43
	rv = m.G5
	ag = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if ag != 0 {
		goto di
	}
	eL = 0
	eM = rv
	eN = fA
	goto t
a5:
	*(*int32)(unsafe.Add(a, uint32(fz))) = i8 + 1
	c2 = i7
	c3 = fz
	goto a6
dj:
	eg = *(*int32)(unsafe.Add(a, uint32(O)+16))
	i5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < i5 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = i5 + 1
dk:
	fy = *(*int32)(unsafe.Add(a, uint32(O)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741824 <= i6 {
		c2 = eg
		c3 = fy
		goto a6
	}
	i7 = eg
	i8 = i6
	fz = fy
	goto a5
a4:
	if c1 < 3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	rl = m.G1
	rm = m.G38
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+88972, b+64)
	a = m.M
	rp = m.G5
	eL = 0
	eM = rp
	eN = 43
	goto t
c5:
	i1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if i1 == 2 {
		goto dj
	}
	c1 = i1
	goto a4
dl:
	fx = 0
	i2 = 43
	rq = m.G5
	if c1 < fx {
		eL = fx
		eM = rq
		eN = i2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	i3 = m.G1
	if c1 == 1 {
		goto dm
	}
	i4 = 18628
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3 + i4
	rr = m.G38
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = m.Env.PyErr_Format(m, rs, i3+37992, b+80)
	a = m.M
	ru = m.G5
	eL = fx
	eM = ru
	eN = i2
	goto t
dm:
	i4 = 89434
	goto dn
di:
	jb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jb {
		goto bd
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jc
	if jc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bd:
	rw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(rw)+112))
	a5 = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	if a5 == 0 {
		mt = 0
		goto ax
	}
	c4 = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	if c4 == 0 {
		mt = 1
		goto ax
	}
	jd = 0
	rx = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	ry = Fn4773(m, rx, 2)
	a = m.M
	rz = m.G5
	if !(jd <= ry) {
		bP = 0
		dj = a5
		b3 = u
		dk = bP
		dl = bP
		dm = bP
		dn = bP
		do = bP
		dp = bP
		dq = jd
		dr = af
		ds = ae
		dt = rz
		du = f
		dv = d
		dw = e
		dx = c
		dy = fA
		dz = c4
		dA = ag
		goto r
	}
	je = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < je {
		P = a5
		U = c4
		goto v
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jf
	if jf != 0 {
		P = a5
		U = c4
		goto v
	}
	jg = a5
	jh = ag
	ji = c4
	goto a7
y:
	if eh == 0 {
		ae = P
		a4 = iU
		af = U
		goto c1
	}
	goto l
w:
	rK = m.G5
	aC = m.Env.PyObject_RichCompare(m, P, a6, int32(2))
	a = m.M
	if aC != 0 {
		goto do
	}
	jr = 0
	js = rK
dp:
	gt = u
	gu = jr
	gv = U
	gw = P
	gx = js
	gy = f
	gz = d
	gA = e
	gB = c
	gC = 44
	goto P
c8:
	fC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	rD = m.G27
	if fC == rD {
		goto w
	}
	rE = m.G26
	if fC != rE {
		goto dq
	}
	if P == a6 {
		goto l
	}
	goto w
dq:
	rF = m.G32
	if fC != rF {
		goto w
	}
	if P == a6 {
		goto l
	}
	fD = 0
	fE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	rG = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if fE != rG {
		eh = fD
		goto y
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if rH != rI {
		eh = fD
		goto y
	}
	if fE == 1 {
		goto l
	}
	jn = 16
	rJ = m.Env.Memcmp(m, P+jn, a6+jn, fE)
	a = m.M
	if rJ == 0 {
		goto l
	}
	eh = fD
	goto y
do:
	rL = m.G11
	if aC == rL {
		goto be
	}
	rM = m.G12
	if aC == rM {
		goto be
	}
	rN = m.G5
	if aC != rN {
		goto dr
	}
be:
	rO = m.G11
	fF = base.B2i32(aC == rO)
ds:
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto bf
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bf:
	jq = 0
	rQ = m.G5
	if jq <= fF {
		eh = fF
		goto y
	}
	jr = jq
	js = rQ
	goto dp
dr:
	rP = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	fF = rP
	goto ds
da:
	rU = m.G5
	jz = *(*int32)(unsafe.Add(a, uint32(rU)))
	if 1073741823 < jz {
		goto bg
	}
	rV = m.G5
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(rV))) = jA
	if jA != 0 {
		goto bg
	}
	rW = m.G5
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
bg:
	jB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jB {
		goto bh
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jC
	if jC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	j = U
	k = P
	i = jw
	goto x
dc:
	jF = m.Env.PyErr_Occurred(m)
	a = m.M
	if jF == 0 {
		goto dt
	}
	rZ = m.G15
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = m.Env.PyErr_GivenExceptionMatches(m, jF, r0)
	a = m.M
	if r1 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	jG = Fn4652(m, fG)
	a = m.M
	if jG == 0 {
		goto aA
	}
	aD = jG
	goto ba
dd:
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jH {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jH + 1
du:
	jI = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jI {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = jI + 1
dv:
	fH = 2
	fI = b + 112
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jJ {
		a7 = c6
		aZ = c7
		ei = fH
		ej = fI
		goto af
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jK
	if jK != 0 {
		a7 = c6
		aZ = c7
		ei = fH
		ej = fI
		goto af
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	a7 = c6
	aZ = c7
	ei = fH
	ej = fI
	goto af
g:
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kY {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kY + 1
dw:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kZ
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	h = m.Env.PyObject_VectorcallMethod(m, tx, b+112, int32(-2147483647), kZ)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k0 {
		goto bi
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = k1
	if k1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bi:
	if h != 0 {
		goto dx
	}
	w = l1
	x = b
	y = 0
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 60
	goto a
bc:
	sh = m.G5
	if e == sh {
		goto dy
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	si = m.G21
	if j0 == si {
		goto dz
	}
	sj = m.G20
	if j0 != sj {
		goto dA
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j1 != 2 {
		c9 = j1
		goto bj
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < j3 {
		j4 = j2
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = j3 + 1
	sk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j4 = sk
dB:
	el = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < j5 {
		o = ek
		l = el
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = j5 + 1
	o = ek
	l = el
z:
	fO = 0
	kf = 53
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[49])))
	kg = m.Env.PySequence_Contains(m, o, sw)
	a = m.M
	if fO <= kg {
		goto dC
	}
	bX = 0
	bY = fO
	bZ = l
	b0 = o
	b1 = kf
	goto e
de:
	r8 = m.Env.PyObject_GetAttr(m, g, jQ)
	a = m.M
	an = r8
	goto df
dg:
	r9 = m.G11
	if an == r9 {
		goto bk
	}
	sa = m.G12
	if an == sa {
		goto bk
	}
	sb = m.G5
	if an != sb {
		goto dD
	}
bk:
	sc = m.G11
	jU = base.B2i32(an == sc)
dE:
	jV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jV {
		goto bl
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jW
	if jW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bl:
	if jU == 0 {
		goto bc
	}
	sd = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[50])))
	se = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(se)+72))
	if jY == 0 {
		goto dF
	}
	sf = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, g, jX)
	a = m.M
	fJ = sf
dG:
	jZ = 0
	if fJ == jZ {
		goto dH
	}
	fK = 0
	q = fK
	r = fK
	s = fK
	R = fJ
	t = e
	goto g
dD:
	jS = 0
	jT = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if jS <= jT {
		jU = jT
		goto dE
	}
	gf = an
	gg = 49
	gh = jS
	goto W
dF:
	sg = m.Env.PyObject_GetAttr(m, g, jX)
	a = m.M
	fJ = sg
	goto dG
dH:
	bV = jZ
	bW = 50
	goto f
m:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at != 0 {
		goto dI
	}
	bX = 0
	bY = fO
	bZ = l
	b0 = p
	b1 = 55
	goto e
bm:
	kq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bn:
	if kp == 0 {
		goto dJ
	}
	p = o
	goto m
dy:
	kl = m.G5
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < km {
		fQ = kl
		goto dK
	}
	kn = m.G5
	*(*int32)(unsafe.Add(a, uint32(kn))) = km + 1
	fQ = kn
dK:
	ko = 0
	q = 0
	r = ko
	s = ko
	R = fQ
	t = fQ
	goto g
dA:
	ah = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ah != 0 {
		goto dL
	}
	bV = c8
	bW = 52
	goto f
dM:
	em = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ka {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = ka + 1
dN:
	en = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < kb {
		o = em
		l = en
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = kb + 1
	o = em
	l = en
	goto z
bj:
	if c9 < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	sl = m.G1
	sm = m.G38
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, sl+88972, b+16)
	a = m.M
	bV = c8
	bW = 52
	goto f
dz:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j6 == 2 {
		goto dM
	}
	c9 = j6
	goto bj
dO:
	fL = 0
	j7 = 52
	if c9 < fL {
		bV = fL
		bW = j7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	j8 = m.G1
	if c9 == 1 {
		goto dP
	}
	j9 = 18628
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j8 + j9
	sp = m.G38
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, j8+37992, b+32)
	a = m.M
	bV = fL
	bW = j7
	goto f
dP:
	j9 = 89434
	goto dQ
dL:
	ss = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ss)+112))
	bR = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	if bR == 0 {
		ml = 0
		goto aB
	}
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	if fN == 0 {
		ml = 1
		goto aB
	}
	kc = 0
	st = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	su = Fn4773(m, st, 2)
	a = m.M
	if !(kc <= su) {
		bS = 0
		dj = bS
		b3 = bR
		dk = ah
		dl = bS
		dm = bS
		dn = bS
		do = bS
		dp = kc
		dq = g
		dr = j
		ds = k
		dt = i
		du = f
		dv = d
		dw = e
		dx = c
		dy = 52
		dz = fN
		dA = bS
		goto r
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kd {
		goto bo
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ke
	if ke != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	o = bR
	l = fN
	goto z
dC:
	if kg != 1 {
		p = o
		goto m
	}
	kh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kh {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kh + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ki = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sx
	fP = 0
	sy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[52])))
	as = m.Env.PyObject_VectorcallMethod(m, sy, b+112, int32(-2147483646), fP)
	a = m.M
	Fn4624(m, o)
	a = m.M
	if as == fP {
		mk = kf
		goto aD
	}
	sz = m.G11
	if as == sz {
		goto bp
	}
	sA = m.G12
	if as == sA {
		goto bp
	}
	sB = m.G5
	if as != sB {
		goto dS
	}
bp:
	sC = m.G11
	kp = base.B2i32(as == sC)
	goto bm
dS:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if kj <= kk {
		kp = kk
		goto bm
	}
	eo = 0
	bt = l1
	bu = b
	bv = eo
	bw = eo
	bx = eo
	by = l
	bz = o
	bA = kj
	bB = g
	bC = j
	bD = k
	bE = i
	bF = f
	bG = d
	bH = e
	bI = c
	bJ = 53
	bK = as
	bL = eo
	goto d
dJ:
	fR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sD = m.G10
	if fR != sD {
		goto dT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ks {
		aE = o
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ks + 1
	aE = o
bq:
	kt = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sP
	sQ = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sQ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	sR = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ku = 2
	kv = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	eq = Fn4774(m, b+148, 3, sR+ku, kv<<25>>31+int32(uint32(kv)>>(uint(ku)%32))&7)
	a = m.M
	if eq != 0 {
		goto dU
	}
	da = 0
	co = l1
	cp = b
	cq = da
	cr = da
	cs = da
	ct = l
	cu = o
	cv = da
	cw = g
	cx = j
	cy = k
	cz = i
	cA = f
	cB = d
	cC = e
	cD = c
	cE = 54
	cF = aE
	cG = da
	goto o
dT:
	sE = m.G26
	if fR != sE {
		goto dV
	}
	sF = m.G26
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+44))
	sH = m.T0[sG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ep = sH
br:
	if ep != 0 {
		aE = ep
		goto bq
	}
	mk = 54
	goto aD
dV:
	sI = m.G27
	if fR == sI {
		sJ = m.G27
		sK = *(*int32)(unsafe.Add(a, uint32(sJ)+44))
		sL = m.T0[sK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		ep = sL
		goto br
	}
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[54])))
	sO = m.Env.PyObject_Format(m, o, sN)
	a = m.M
	ep = sO
	goto br
dU:
	kw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kw {
		goto bs
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kx
	if kx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bs:
	ky = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ky {
		p = eq
		goto m
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kz
	if kz != 0 {
		p = eq
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = eq
	goto m
dI:
	kA = 0
	kB = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[55])))
	sT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[56])))
	sU = m.Env.PyDict_SetItem(m, at, sS, sT)
	a = m.M
	if sU < kA {
		dc = kA
		goto k
	}
	kC = 0
	kD = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[57])))
	sW = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[58])))
	sX = m.Env.PyDict_SetItem(m, at, sV, sW)
	a = m.M
	if sX < kC {
		dc = kC
		goto k
	}
	kE = 0
	kF = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[59])))
	sZ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[56])))
	s0 = m.Env.PyDict_SetItem(m, at, sY, sZ)
	a = m.M
	if s0 < kE {
		dc = kE
		goto k
	}
	fS = 0
	kG = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[60])))
	s2 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[58])))
	s3 = m.Env.PyDict_SetItem(m, at, s1, s2)
	a = m.M
	if s3 < fS {
		dc = fS
		goto k
	}
	au = Fn4772(m, at, c)
	a = m.M
	if au == 0 {
		dc = fS
		goto k
	}
	kH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kH {
		goto bt
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kI
	if kI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bt:
	fT = 0
	kJ = 56
	kK = Fn4775(m, l, au)
	a = m.M
	if kK < fT {
		bX = fT
		bY = au
		bZ = l
		b0 = p
		b1 = kJ
		goto e
	}
	if kK == 0 {
		goto dW
	}
	kL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kL {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kL + 1
dX:
	q = au
	r = l
	s = p
	R = p
	t = e
	goto g
dW:
	fU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s4 = m.G10
	if fU != s4 {
		goto dY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kM {
		av = p
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kM + 1
	av = p
bu:
	fV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	tg = m.G10
	if fV != tg {
		goto dZ
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kN {
		aF = l
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kN + 1
	aF = l
bv:
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = tt
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = av
	kO = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	tu = *(*int32)(unsafe.Add(a, uint32(av)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kQ = 25
	kR = 31
	kS = 2
	kT = 7
	et = Fn4774(m, b+148, 3, tu+tv+1, kP<<(uint(kQ)%32)>>(uint(kR)%32)+int32(uint32(kP)>>(uint(kS)%32))&kT|(kO<<(uint(kQ)%32)>>(uint(kR)%32)+int32(uint32(kO)>>(uint(kS)%32))&kT))
	a = m.M
	if et != 0 {
		goto d0
	}
	mG = av
	mH = aF
	mI = au
	mJ = l
	mK = p
	mL = 0
	mM = g
	mN = j
	mO = k
	mP = i
	mQ = 56
	goto av
dY:
	s5 = m.G26
	if fU != s5 {
		goto d1
	}
	s6 = m.G26
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+44))
	s8 = m.T0[s7].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	er = s8
bw:
	if er == 0 {
		bX = fT
		bY = au
		bZ = l
		b0 = p
		b1 = kJ
		goto e
	}
	av = er
	goto bu
d1:
	s9 = m.G27
	if fU == s9 {
		ta = m.G27
		tb = *(*int32)(unsafe.Add(a, uint32(ta)+44))
		tc = m.T0[tb].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		er = tc
		goto bw
	}
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[54])))
	tf = m.Env.PyObject_Format(m, p, te)
	a = m.M
	er = tf
	goto bw
dZ:
	th = m.G26
	if fV != th {
		goto d2
	}
	ti = m.G26
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+44))
	tk = m.T0[tj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	es = tk
bx:
	if es != 0 {
		aF = es
		goto bv
	}
	ns = av
	nt = au
	nu = l
	nv = p
	nw = 0
	nx = g
	ny = j
	nz = k
	nA = i
	nB = f
	nC = d
	nD = e
	nE = c
	nF = 56
	goto ao
d2:
	tl = m.G27
	if fV == tl {
		tm = m.G27
		tn = *(*int32)(unsafe.Add(a, uint32(tm)+44))
		to = m.T0[tn].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		es = to
		goto bx
	}
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[54])))
	tr = m.Env.PyObject_Format(m, l, tq)
	a = m.M
	es = tr
	goto bx
d0:
	kU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kU {
		goto by
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kV
	if kV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
by:
	kW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if !(kW <= 1073741823) {
		q = au
		r = l
		s = p
		R = et
		t = e
		goto g
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kX
	if kX != 0 {
		q = au
		r = l
		s = p
		R = et
		t = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	q = au
	r = l
	s = p
	R = et
	t = e
	goto g
dx:
	ty = m.G5
	if R == ty {
		goto d3
	}
	k2 = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[29])))
	fW = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[61])))
	tA = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, tz, fW, tA)
	a = m.M
	if db == 0 {
		goto d4
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < k3 {
		aH = db
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = k3 + 1
	aH = db
bz:
	uz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	uA = m.G28
	if uz == uA {
		goto d5
	}
	a9 = 0
	lQ = -2147483648
	bU = aH
	lR = b + 112 | 4
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	lS = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = uB
	ba = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[62])))
	if ba == 0 {
		l5 = a9
		l6 = bU
		goto d7
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = lT + 1
d8:
	a0 = m.Env.PyObject_Vectorcall(m, bU, lR, lQ, ba)
	a = m.M
	if a9 == 0 {
		goto ah
	}
	lU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lU {
		goto ah
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lV
	if lV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	lW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lW {
		goto bA
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lX
	if lX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bA:
	lY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lY {
		goto bB
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lZ
	if lZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bB:
	if a0 != 0 {
		goto d9
	}
	l4 = 0
	l5 = l4
	l6 = l4
d7:
	ey = l5
	ez = h
	eA = q
	eB = r
	eC = s
	eD = R
	eE = g
	eF = j
	eG = k
	eH = i
	eI = t
	eJ = 62
	eK = l6
	goto V
d3:
	k6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k6 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k6 + 1
ea:
	k7 = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aw = m.Env.PyObject_VectorcallMethod(m, tF, b+112, int32(-2147483646), int32(0))
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k8 {
		goto bC
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k9
	if k9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bC:
	tG = m.G5
	if aw != 0 {
		goto eb
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = tG
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 64
	goto a
d4:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 == 0 {
		goto bD
	}
	tB = m.G15
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_GivenExceptionMatches(m, k4, tC)
	a = m.M
	if tD != 0 {
		goto ec
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 62
	goto a
bD:
	k5 = Fn4652(m, fW)
	a = m.M
	if k5 != 0 {
		aH = k5
		goto bz
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 62
	goto a
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
eb:
	tH = m.G11
	if aw == tH {
		goto bE
	}
	tI = m.G12
	if aw == tI {
		goto bE
	}
	tJ = m.G5
	if aw != tJ {
		goto ed
	}
bE:
	tK = m.G11
	lc = base.B2i32(aw == tK)
ee:
	ld = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ld {
		goto bF
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = le
	if le != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bF:
	if lc == 0 {
		v = d
		goto bG
	}
	lf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+56))
	if lg == 0 {
		goto ef
	}
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	if lh != 0 {
		goto eg
	}
ef:
	tM = *(*int32)(unsafe.Add(a, uint32(lf)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = tM
	tN = m.G1
	tO = m.G13
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_Format(m, tP, tN+52105, b)
	a = m.M
	tR = m.G5
	lL = tR
eh:
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = lL
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 66
	goto a
ed:
	la = 0
	lb = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	tL = m.G5
	if la <= lb {
		lc = lb
		goto ee
	}
	bt = l1
	bu = b
	bv = la
	bw = h
	bx = q
	by = r
	bz = s
	bA = tL
	bB = g
	bC = j
	bD = k
	bE = i
	bF = f
	bG = d
	bH = t
	bI = c
	bJ = 64
	bK = aw
	bL = 0
	goto d
bH:
	lK = 0
	co = l1
	cp = b
	cq = lK
	cr = h
	cs = q
	ct = r
	cu = s
	cv = lG
	cw = g
	cx = j
	cy = k
	cz = i
	cA = f
	cB = lH
	cC = t
	cD = c
	cE = lI
	cF = lJ
	cG = lK
	goto o
bG:
	tY = m.G11
	if h == tY {
		goto bI
	}
	tZ = m.G12
	if h == tZ {
		goto bI
	}
	t0 = m.G5
	if h != t0 {
		goto ei
	}
bI:
	t1 = m.G11
	lo = base.B2i32(h == t1)
ej:
	if lo == 0 {
		goto ek
	}
	fX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t3 = m.G10
	if fX != t3 {
		goto el
	}
	lp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lp {
		ax = v
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lp + 1
	ax = v
bJ:
	fY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ug = m.G10
	if fY != ug {
		goto em
	}
	lr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lr {
		aG = h
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lr + 1
	aG = h
bK:
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = uu
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	ls = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	lt = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	uv = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	uw = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ux = m.G5
	lu = 25
	lv = 31
	lw = 2
	lx = 7
	ew = Fn4774(m, b+148, 3, uw+uv+1, lt<<(uint(lu)%32)>>(uint(lv)%32)+int32(uint32(lt)>>(uint(lw)%32))&lx|(ls<<(uint(lu)%32)>>(uint(lv)%32)+int32(uint32(ls)>>(uint(lw)%32))&lx))
	a = m.M
	if ew != 0 {
		goto en
	}
	ly = 0
	b4 = l1
	b5 = aG
	b6 = b
	b7 = ly
	b8 = h
	b9 = q
	ca = r
	cb = s
	cc = ux
	cd = g
	ce = j
	cf = k
	cg = i
	ch = f
	ci = v
	cj = t
	ck = c
	cl = 67
	cm = ax
	cn = ly
	goto p
eg:
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[65])))
	tU = m.G5
	bT = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, d, tT)
	a = m.M
	if bT == 0 {
		lL = tU
		goto eh
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[66])))
	tX = m.G5
	li = m.Env.PyNumber_Add(m, tW, bT)
	a = m.M
	if li == 0 {
		lG = tX
		lH = d
		lI = 66
		lJ = bT
		goto bH
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lj {
		goto bL
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lk
	if lk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bL:
	ll = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ll {
		goto bM
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lm
	if lm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bM:
	v = li
	goto bG
ei:
	ln = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	t2 = m.G5
	if 0 <= ln {
		lo = ln
		goto ej
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = t2
	D = g
	E = j
	F = k
	G = i
	H = f
	I = v
	J = t
	K = c
	L = 67
	goto a
n:
	lD = *(*int32)(unsafe.Add(a, uint32(l1)))
	uy = m.G5
	if 1073741823 < lD {
		ao = a8
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = uy
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = v
		aT = t
		aU = c
		goto b
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = lE
	lF = m.G5
	if lE == 0 {
		f1 = a8
		f2 = h
		f3 = q
		f4 = r
		f5 = s
		f6 = lF
		f7 = g
		f8 = j
		f9 = k
		ga = i
		gb = f
		gc = v
		gd = t
		ge = c
		goto X
	}
	ao = a8
	aI = h
	aJ = q
	aK = r
	aL = s
	aM = lF
	aN = g
	aO = j
	aP = k
	aQ = i
	aR = f
	aS = v
	aT = t
	aU = c
	goto b
ek:
	lq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lq {
		a8 = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lq + 1
	a8 = v
	goto n
el:
	t4 = m.G26
	if fX != t4 {
		goto eo
	}
	t5 = m.G26
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+44))
	t7 = m.T0[t6].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	eu = t7
bN:
	uf = m.G5
	if eu != 0 {
		ax = eu
		goto bJ
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = uf
	D = g
	E = j
	F = k
	G = i
	H = f
	I = v
	J = t
	K = c
	L = 67
	goto a
eo:
	t8 = m.G27
	if fX == t8 {
		t9 = m.G27
		ua = *(*int32)(unsafe.Add(a, uint32(t9)+44))
		ub = m.T0[ua].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		eu = ub
		goto bN
	}
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[54])))
	ue = m.Env.PyObject_Format(m, v, ud)
	a = m.M
	eu = ue
	goto bN
em:
	uh = m.G26
	if fY != uh {
		goto ep
	}
	ui = m.G26
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+44))
	uk = m.T0[uj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ev = uk
bO:
	us = m.G5
	if ev != 0 {
		aG = ev
		goto bK
	}
	lG = us
	lH = v
	lI = 67
	lJ = ax
	goto bH
ep:
	ul = m.G27
	if fY == ul {
		um = m.G27
		un = *(*int32)(unsafe.Add(a, uint32(um)+44))
		uo = m.T0[un].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ev = uo
		goto bO
	}
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[54])))
	ur = m.Env.PyObject_Format(m, h, uq)
	a = m.M
	ev = ur
	goto bO
en:
	lz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lz {
		goto bP
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lA
	if lA != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bP:
	lB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lB {
		a8 = ew
		goto n
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lC
	if lC != 0 {
		a8 = ew
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	a8 = ew
	goto n
d5:
	fZ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < lM {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = lM + 1
eq:
	lN = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < lN {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = lN + 1
er:
	lO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lO {
		goto bQ
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lP
	if lP != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bQ:
	a9 = f0
	lQ = 1
	bU = fZ
	lR = b + 112
	goto d6
d9:
	l7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < l7 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = l7 + 1
es:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[35])))
	ex = m.Env.PyObject_VectorcallMethod(m, uD, b+112, int32(-2147483647), l8)
	a = m.M
	Fn4624(m, a0)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < l9 {
		goto bR
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ma
	if ma != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bR:
	if ex == 0 {
		w = l1
		x = b
		y = h
		z = q
		A = r
		B = s
		C = R
		D = g
		E = j
		F = k
		G = i
		H = f
		I = d
		J = t
		K = c
		L = 62
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < mb {
		ao = ex
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = R
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = d
		aT = t
		aU = c
		goto b
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = mc
	if mc != 0 {
		ao = ex
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = R
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = d
		aT = t
		aU = c
		goto b
	}
	f1 = ex
	f2 = h
	f3 = q
	f4 = r
	f5 = s
	f6 = R
	f7 = g
	f8 = j
	f9 = k
	ga = i
	gb = f
	gc = d
	gd = t
	ge = c
	goto X
b4:
	uH = m.Env.PyObject_SetAttr(m, l0, md, ao)
	a = m.M
	mf = uH
	goto b5
b6:
	mg = m.G5
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < mh {
		mj = mg
		goto et
	}
	mi = m.G5
	*(*int32)(unsafe.Add(a, uint32(mi))) = mh + 1
	mj = mi
et:
	e9 = ao
	os = b
	ot = mj
	dU = aI
	dV = aJ
	dW = aK
	dX = aL
	dY = aM
	dZ = aN
	d0 = aO
	d1 = aP
	d2 = aQ
	d3 = aR
	d4 = aS
	d5 = aT
	d6 = aU
	goto bY
b2:
	mr = 89434
	goto b3
b0:
	mx = 89434
	goto b1
}
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ne, b, b0, nf, er, es, fO, et, fP, eu, fQ, ev, ng, nh, fR, ni int32
	var fS, nj, fT, b1, fU, nk, fV, nl, fW, b2, fX, nm, fY, nn, fZ, b3 int32
	var f0, no, f1, np, f2, b4, f3, nq, f4, nr, f5, b5, ns, ew, nt, ex int32
	var nu, ey, f6, ez, f7, eA, f8, nv, cS, nw, f9, nx, ny, nz, ga, nA int32
	var nB, nC, cT, nD, gb, nE, b6, nF, cU, nG, nH, nI, bg, i, S, bh int32
	var bi, T, U, c, gc, nJ, nK, gd, ge, nL, nM, gf, N, gg, gh, gi int32
	var nN, nO, nP, nQ, gj, gk, ao, gl, gm, gn, nR, nS, gp, nT, nU, nV int32
	var gq, nW, gr, nX, nY, gs, gt, nZ, gu, n0, gv, n1, n2, gw, eB, n3 int32
	var gx, n4, eC, n5, b7, gy, gz, n6, n7, n8, gA, V, n9, oa, eD, eE int32
	var gB, gC, gD, gE, bj, gF, b8, gG, gH, gI, gJ, gK, gL, gM, gN, ai int32
	var ob, gO, oc, gP, od, oe, gQ, gR, cV, gS, gT, of, gU, og, gV, oh int32
	var oi, gW, eF, gX, b9, d, gY, oj, eG, ok, ca, gZ, g0, ol, om, on int32
	var g1, W, oo, g2, op, g3, oq, or, ap, g4, g5, g6, g7, g8, os, g9 int32
	var ot, ha, ou, ov, cb, hb, hc, hd, ow, eH, ox, cc, he, hf, oy, oz int32
	var oA, hg, X, oB, hh, oC, hi, oD, oE, Y, cd, hj, hk, oF, oG, ce int32
	var cf, hl, hm, eI, eJ, hn, ho, aq, aj, cW, cX, hp, O, hq, hr, hs int32
	var ht, cg, eK, oH, oI, oJ, oK, hu, hv, hw, hx, hy, hz, oL, eL, oM int32
	var ch, hA, hB, oN, oO, oP, hC, Z, oQ, hD, oR, hE, oS, oT, aa, hF int32
	var hG, oU, oV, ci, cj, hH, hI, eM, eN, hJ, hK, ar, ak, cY, cZ, hL int32
	var P, hM, hN, hO, hP, oW, oX, oY, oZ, hQ, hR, hS, hT, hU, hV, o0 int32
	var eO, o1, ck, hW, hX, o2, o3, o4, hY, ab, o5, o6, cl, cm, hZ, h0 int32
	var eP, eQ, h1, h2, c0, al, as, c1, h3, at, h4, h5, h6, h7, o7, h8 int32
	var o8, h9, o9, pa, ia, ib, ic, id, pb, pc, eR, pd, eS, ie, pe, pf int32
	var ig, pg, ph, ih, pi, ii, pj, pk, ij, pl, ik, pm, pn, il, im, e int32
	var po, eT, eU, pp, pq, D, in, pr, ps, io, ip, iq, ir, is, c2, eV int32
	var eW, eX, eY, eZ, pt, it, iu, iv, iw, ix, iy, iz, iA, iB, e0, pu int32
	var e1, c3, c4, c5, iC, j, c6, cn, e2, q, r, s, ac, pv, pw, iD int32
	var px, e3, iE, e4, iF, e5, iG, e6, iH, iI, py, pz, pA, iJ, iK, n int32
	var c7, iL, pB, pC, iM, iN, c8, iO, pD, e7, c9, iP, pE, iQ, e8, iR int32
	var iS, co, pF, pG, pH, pI, e9, iT, iU, iV, pJ, pK, pL, da, iW, db int32
	var iX, fa, iY, iZ, i0, i1, fb, cp, cq, cr, i2, i3, u, i4, i5, pM int32
	var i6, pN, dc, bk, pO, bl, pP, cs, i7, pQ, pR, i8, i9, ja, jb, jc int32
	var jd, l, p, o, je, jf, jg, jh, ji, jj, pS, jk, pT, jl, pU, pV int32
	var dd, jm, jn, am, pW, pX, jo, jp, au, Q, jq, jr, js, jt, ju, jv int32
	var pY, pZ, p0, p1, p2, jw, fc, p3, jx, jy, jz, ad, p4, jA, p5, p6 int32
	var jB, p7, p8, p9, jC, av, jD, jE, jF, jG, qa, jH, qb, jI, qc, qd int32
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, f, g, h, qe, qf, qg, ae int32
	var qh, jS, qi, jT, qj, qk, aw, de, ql, qm, fd, fe, jU, jV, jW, jX int32
	var bm, jY, df, jZ, qn, ax, j0, ay, j1, j2, j3, j4, j5, j6, ff, j7 int32
	var j8, j9, ka, qo, kb, qp, kc, qq, qr, kd, ke, kf, kg, qs, qt, kh int32
	var qu, ki, qv, qw, qx, qy, kj, qz, bn, af, kk, qA, qB, kl, km, kn int32
	var dg, dh, fg, qC, ko, fh, E, di, ag, ah, qD, qE, kp, qF, fi, kq int32
	var fj, kr, ks, fk, fl, kt, ku, qG, qH, qI, kv, kw, qJ, kx, qK, ky int32
	var qL, qM, kz, kA, kB, kC, qN, kD, qO, kE, qP, qQ, az, kF, qR, qS int32
	var kG, kH, kI, qT, kJ, qU, kK, qV, qW, G, kL, kM, kN, qX, qY, dj int32
	var kO, fm, kP, kQ, kR, kS, kT, H, dk, kU, kV, kW, kX, qZ, q0, bo int32
	var kY, kZ, q1, k0, k1, k2, k3, q2, q3, an, q4, q5, ct, cu, k4, k5 int32
	var fn, fo, k6, k7, aA, dl, cv, dm, k, k8, k9, la, q6, q7, lb, lc int32
	var dn, ld, q8, fp, do, le, q9, lf, fq, lg, lh, cw, ra, rb, rc, rd int32
	var fr, li, lj, lk, re, rf, rg, dp, ll, dq, lm, fs, ln, lo, ft, lp int32
	var lq, cx, cy, cz, lr, ls, v, lt, lu, rh, ri, dr, aB, lv, rj, bp int32
	var rk, cA, lw, rl, rm, lx, ly, lz, lA, lB, lC, R, F, I, rn, lD int32
	var ro, lE, rp, rq, lF, lG, fu, lH, lI, rr, lJ, rs, lK, rt, ru, lL int32
	var lM, lN, lO, rv, lP, rw, lQ, rx, ry, lR, lS, lT, lU, lV, lW, lX int32
	var fv, ds, fw, lY, lZ, l4, fx, rz, rA, rB, rC, rD, aC, aD, aE, aF int32
	var aG, aH, l5, cB, cC, cD, l6, l7, l8, l9, rE, fy, fz, fA, ma, mb int32
	var rF, rG, rH, rI, rJ, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var fB, fC, fD, mc, md, me, cE, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var mf, mg, dN, fE, fF, fG, fH, fI, fJ, fK, fL, mh, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, mi, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, mj, mk, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ml, mm, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, mn, mo, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, mp, mq, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, mr, ms, mt, mu, J, K, L, mv, be, bf, fM, w, x int32
	var y, z, A, B, C, mw, bV, bW, t, bX, bY, cP, bZ, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, mG, d9, mH, mI, ea, mJ, mK, eb, mL, mM int32
	var ec, mN, mO, ed, mP, mQ, ee, mR, mS, ef, mT, mU, eg, mV, mW, fN int32
	var eh, rK, rL, rM, ei, mX, mY, ej, mZ, m0, ek, m1, m2, el, m3, m4 int32
	var em, m5, m6, en, m7, m8, eo, m9, na, ep, nb, nc, nd, cQ, cR int32
	var eq, rN, rO, rP, rQ int64
	_, _, _, _, _, _, _, _ = nI, pI, pL, rd, rg, rD, rJ, rM
	ne = m.G0
	b = ne - 240
	m.G0 = b
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eq
	b0 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nf
	rN = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rQ
	if l3 == 0 {
		goto as
	}
	er = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if er < 0 {
		goto y
	}
	if er == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto bO
	default:
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU + 18628
	nG = m.G13
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_Format(m, nH, cU+88888, b+96)
	a = m.M
m:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ej == 0 {
		goto z
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < mZ {
		goto z
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = m0
	if m0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
z:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ek == 0 {
		goto A
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < m1 {
		goto A
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = m2
	if m2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
A:
	el = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if el == 0 {
		goto B
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < m3 {
		goto B
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = m4
	if m4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
B:
	em = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if em == 0 {
		goto C
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < m5 {
		goto C
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = m6
	if m6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
C:
	en = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if en == 0 {
		goto D
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < m7 {
		goto D
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = m8
	if m8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
D:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eo == 0 {
		goto E
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < m9 {
		goto E
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = na
	if na != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
E:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ep == 0 {
		goto F
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nb {
		goto F
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = nc
	if nc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
F:
	nd = m.G1
	Fn6328(m, nd+66474, 221, nd+2057)
	a = m.M
	cQ = b
	cR = 0
n:
	m.G0 = cQ + 240
	return cR
y:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ei == 0 {
		goto m
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < mX {
		goto m
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = mY
	if mY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eh + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eh + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh + 18628
	rK = m.G13
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_Format(m, rL, eh+88888, b+128)
	a = m.M
	goto y
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+216))
	U = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gc + 1
bQ:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[72])))
	if nK == 0 {
		goto aw
	}
	gd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gd {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gd + 1
bR:
	ge = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	gf = 0
	N = m.Env.PyObject_VectorcallMethod(m, nM, b+160, int32(-2147483646), gf)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto ax
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	gi = 232
	if N == 0 {
		be = gf
		bf = gi
		goto d
	}
	nN = m.G11
	if N == nN {
		goto ay
	}
	nO = m.G12
	if N == nO {
		goto ay
	}
	nP = m.G5
	if N != nP {
		goto bS
	}
ay:
	nQ = m.G11
	gl = base.B2i32(N == nQ)
bT:
	gm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	if gl != 0 {
		goto aw
	}
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[75])))
	gp = 0
	nT = m.G50
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	Fn6363(m, nU, nS, gp)
	a = m.M
	be = gp
	bf = gi
d:
	fM = 0
	w = fM
	x = fM
	y = b
	z = be
	A = i
	B = fM
	C = bf
a:
	mw = m.G1
	Fn6328(m, mw+66474, C, mw+2057)
	a = m.M
	bV = w
	bW = x
	t = y
	bX = 0
	bY = z
	cP = A
	bZ = B
aA:
	if bV == 0 {
		goto H
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < mx {
		goto H
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = my
	if my != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	if bW == 0 {
		goto I
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mz {
		goto I
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mA
	if mA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	if bZ == 0 {
		goto J
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mB {
		goto J
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mC
	if mC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
J:
	if bY == 0 {
		goto K
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mD {
		goto K
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mE
	if mE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
K:
	mF = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mF {
		goto aB
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = mG
	if mG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+208))
	if d9 == 0 {
		goto L
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mH {
		goto L
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mI
	if mI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(t)+212))
	if ea == 0 {
		goto M
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mJ {
		goto M
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mK
	if mK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
M:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if eb == 0 {
		goto N
	}
	mL = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < mL {
		goto N
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = mM
	if mM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
N:
	ec = *(*int32)(unsafe.Add(a, uint32(t)+220))
	if ec == 0 {
		goto O
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mN {
		goto O
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mO
	if mO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
O:
	ed = *(*int32)(unsafe.Add(a, uint32(t)+224))
	if ed == 0 {
		goto P
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mP {
		goto P
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mQ
	if mQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
P:
	ee = *(*int32)(unsafe.Add(a, uint32(t)+228))
	if ee == 0 {
		goto Q
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mR {
		goto Q
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mS
	if mS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(t)+232))
	if ef == 0 {
		goto R
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mT {
		goto R
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = mU
	if mU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
R:
	eg = *(*int32)(unsafe.Add(a, uint32(t)+236))
	if eg == 0 {
		cQ = t
		cR = bX
		goto n
	}
	mV = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mV {
		cQ = t
		cR = bX
		goto n
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = mW
	if mW != 0 {
		cQ = t
		cR = bX
		goto n
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	cQ = t
	cR = bX
	goto n
as:
	if l2 != 3 {
		goto bP
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < f6 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = f6 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < f7 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = f7 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < f8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = f8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eA
	nv = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(nv)))
	if cS < 1073741824 {
		goto bX
	}
	nw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nw
aC:
	ny = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ny
	nz = m.G11
	ga = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < ga {
		goto bY
	}
	nA = m.G11
	*(*int32)(unsafe.Add(a, uint32(nA))) = ga + 1
bY:
	nB = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nB
	nC = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(nC)))
	if cT < 1073741824 {
		goto bZ
	}
	nD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nD
aD:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b6
	nF = m.G11
	bg = nF
	i = b6
	S = b6
	bh = b6
	bi = b6
	goto f
at:
	ev = 0
	ng = m.G1
	nh = Fn6525(m, l3, l1+l2<<2, b+160, ev, b+208, l2, er, ng+68419, ev)
	a = m.M
	if nh < ev {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if fR != 0 {
		b1 = fR
		goto b0
	}
	ni = m.G5
	fS = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < fS {
		goto b1
	}
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(nj))) = fS + 1
b1:
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fT
	b1 = fT
b0:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fU != 0 {
		b2 = fU
		goto b2
	}
	nk = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < fV {
		goto b3
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = fV + 1
b3:
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fW
	b2 = fW
b2:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fX != 0 {
		b3 = fX
		goto b4
	}
	nm = m.G11
	fY = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < fY {
		goto b5
	}
	nn = m.G11
	*(*int32)(unsafe.Add(a, uint32(nn))) = fY + 1
b5:
	fZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fZ
	b3 = fZ
b4:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if f0 != 0 {
		b4 = f0
		goto b6
	}
	no = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < f1 {
		goto b7
	}
	np = m.G5
	*(*int32)(unsafe.Add(a, uint32(np))) = f1 + 1
b7:
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f2
	b4 = f2
b6:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if f3 != 0 {
		b5 = f3
		goto b8
	}
	nq = m.G5
	f4 = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < f4 {
		goto b9
	}
	nr = m.G5
	*(*int32)(unsafe.Add(a, uint32(nr))) = f4 + 1
b9:
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f5
	b5 = f5
b8:
	if 2 < uint32(l2) {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b+208+l2<<2)))
	if ns != 0 {
		goto ca
	}
	fN = l2
	goto G
au:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	fQ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = fQ + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eu
	goto at
av:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < fP {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = fP + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et
	goto au
bO:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < fO {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = fO + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = es
	goto av
ca:
	ew = l2 + 1
	if ew == 3 {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b+208+ew<<2)))
	if nt == 0 {
		fN = ew
		goto G
	}
	ex = l2 + 2
	if ex == 3 {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b+208+ex<<2)))
	if nu == 0 {
		fN = ex
		goto G
	}
	bg = b3
	i = b1
	S = b2
	bh = b4
	bi = b5
	goto f
bX:
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = cS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f9
	if cS == 1073741823 {
		goto aC
	}
	nx = m.G5
	*(*int32)(unsafe.Add(a, uint32(nx))) = cS + 2
	goto aC
bZ:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = cT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gb
	if cT == 1073741823 {
		goto aD
	}
	nE = m.G5
	*(*int32)(unsafe.Add(a, uint32(nE))) = cT + 2
	goto aD
aE:
	be = eB
	bf = 235
	goto d
b:
	mv = 0
	w = d
	x = mv
	y = b
	z = J
	A = K
	B = mv
	C = L
	goto a
aF:
	J = eF
	K = i
	L = 239
	goto b
o:
	if bc == 0 {
		goto S
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mr {
		goto S
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ms
	if ms != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
S:
	if bd == 0 {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mt {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mu
	if mu != 0 {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	w = a5
	x = a6
	y = a7
	z = a8
	A = a9
	B = ba
	C = bb
	goto a
aG:
	mp = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < mp {
		a5 = dZ
		a6 = d0
		a7 = d1
		a8 = d2
		a9 = d3
		ba = d5
		bb = d6
		bc = d7
		bd = d8
		goto o
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = mq
	if mq != 0 {
		a5 = dZ
		a6 = d0
		a7 = d1
		a8 = d2
		a9 = d3
		ba = d5
		bb = d6
		bc = d7
		bd = d8
		goto o
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	a5 = dZ
	a6 = d0
	a7 = d1
	a8 = d2
	a9 = d3
	ba = d5
	bb = d6
	bc = d7
	bd = d8
	goto o
p:
	if cK == 0 {
		a5 = cF
		a6 = cG
		a7 = cH
		a8 = cI
		a9 = cJ
		ba = cL
		bb = cM
		bc = cN
		bd = cO
		goto o
	}
	dZ = cF
	d0 = cG
	d1 = cH
	d2 = cI
	d3 = cJ
	d4 = cK
	d5 = cL
	d6 = cM
	d7 = cN
	d8 = cO
	goto aG
aH:
	mn = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mn {
		cF = dO
		cG = dP
		cH = dQ
		cI = dR
		cJ = dS
		cK = dT
		cL = dV
		cM = dW
		cN = dX
		cO = dY
		goto p
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = mo
	if mo != 0 {
		cF = dO
		cG = dP
		cH = dQ
		cI = dR
		cJ = dS
		cK = dT
		cL = dV
		cM = dW
		cN = dX
		cO = dY
		goto p
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	cF = dO
	cG = dP
	cH = dQ
	cI = dR
	cJ = dS
	cK = dT
	cL = dV
	cM = dW
	cN = dX
	cO = dY
	goto p
g:
	if bQ == 0 {
		cF = bL
		cG = bM
		cH = b
		cI = bN
		cJ = bO
		cK = bP
		cL = bR
		cM = bS
		cN = bT
		cO = bU
		goto p
	}
	dO = bL
	dP = bM
	dQ = b
	dR = bN
	dS = bO
	dT = bP
	dU = bQ
	dV = bR
	dW = bS
	dX = bT
	dY = bU
	goto aH
h:
	ml = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ml {
		bL = aU
		bM = aW
		bN = aX
		bO = aY
		bP = aZ
		bQ = a0
		bR = a1
		bS = a2
		bT = a3
		bU = a4
		goto g
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mm
	if mm != 0 {
		bL = aU
		bM = aW
		bN = aX
		bO = aY
		bP = aZ
		bQ = a0
		bR = a1
		bS = a2
		bT = a3
		bU = a4
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bL = aU
	bM = aW
	bN = aX
	bO = aY
	bP = aZ
	bQ = a0
	bR = a1
	bS = a2
	bT = a3
	bU = a4
	goto g
i:
	if bB == 0 {
		bL = bA
		bM = bC
		bN = bD
		bO = bE
		bP = bF
		bQ = bG
		bR = bH
		bS = bI
		bT = bJ
		bU = bK
		goto g
	}
	aU = bA
	aV = bB
	aW = bC
	aX = bD
	aY = bE
	aZ = bF
	a0 = bG
	a1 = bH
	a2 = bI
	a3 = bJ
	a4 = bK
	goto h
j:
	mj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mj {
		bA = aI
		bB = aJ
		bC = aK
		bD = aM
		bE = aN
		bF = aO
		bG = aP
		bH = aQ
		bI = aR
		bJ = aS
		bK = aT
		goto i
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mk
	if mk != 0 {
		bA = aI
		bB = aJ
		bC = aK
		bD = aM
		bE = aN
		bF = aO
		bG = aP
		bH = aQ
		bI = aR
		bJ = aS
		bK = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bA = aI
	bB = aJ
	bC = aK
	bD = aM
	bE = aN
	bF = aO
	bG = aP
	bH = aQ
	bI = aR
	bJ = aS
	bK = aT
	goto i
e:
	mi = 0
	aI = bq
	aJ = br
	aK = bs
	aL = bt
	aM = bu
	aN = bv
	aO = bw
	aP = bx
	aQ = by
	aR = bz
	aS = mi
	aT = mi
	goto j
T:
	mh = 0
	bq = fE
	br = fF
	bs = fG
	bt = fH
	bu = fI
	bv = fJ
	bw = mh
	bx = mh
	by = fK
	bz = fL
	goto e
aI:
	dN = 0
	fE = d
	fF = dN
	fG = dN
	fH = mf
	fI = dN
	fJ = i
	fK = dN
	fL = mg
	goto T
U:
	J = 0
	K = i
	L = 241
	goto b
q:
	bA = d
	bB = dE
	bC = dF
	bD = dG
	bE = dH
	bF = dI
	bG = dJ
	bH = dK
	bI = dL
	bJ = dM
	bK = 0
	goto i
aJ:
	cE = 0
	dE = md
	dF = me
	dG = cE
	dH = i
	dI = cE
	dJ = cE
	dK = cE
	dL = 241
	dM = cE
	goto q
aK:
	J = cg
	K = i
	L = 243
	goto b
V:
	mc = 0
	aU = d
	aV = n
	aW = q
	aX = r
	aY = e
	aZ = mc
	a0 = j
	a1 = s
	a2 = fC
	a3 = mc
	a4 = fD
	goto h
W:
	fB = 0
	if dw == fB {
		bA = dt
		bB = du
		bC = dv
		bD = dx
		bE = dy
		bF = dz
		bG = dA
		bH = dB
		bI = dC
		bJ = dD
		bK = fB
		goto i
	}
	aI = dt
	aJ = du
	aK = dv
	aL = dw
	aM = dx
	aN = dy
	aO = dz
	aP = dA
	aQ = dB
	aR = dC
	aS = dD
	aT = fB
	goto j
aw:
	nV = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[76])))
	nW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nW)+76))
	if gr == 0 {
		goto ce
	}
	nX = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, c, gq, U)
	a = m.M
	gs = nX
cf:
	gt = 0
	if gt <= gs {
		goto cg
	}
	be = gt
	bf = 233
	goto d
bS:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if gj <= gk {
		gl = gk
		goto bT
	}
	ao = 0
	dt = ao
	du = ao
	dv = ao
	dw = N
	dx = ao
	dy = i
	dz = ao
	dA = ao
	dB = ao
	dC = 232
	dD = gj
	goto W
ce:
	nY = m.Env.PyObject_SetAttr(m, c, gq, U)
	a = m.M
	gs = nY
	goto cf
cg:
	nZ = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[77])))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(n0)+76))
	if gv == 0 {
		goto ch
	}
	n1 = m.T0[gv].(func(*base.Module, int32, int32, int32) int32)(m, c, gu, T)
	a = m.M
	gw = n1
ci:
	eB = 0
	if eB <= gw {
		goto cj
	}
	be = eB
	bf = 234
	goto d
ch:
	n2 = m.Env.PyObject_SetAttr(m, c, gu, T)
	a = m.M
	gw = n2
	goto ci
cj:
	n3 = m.G5
	if S != n3 {
		goto ck
	}
	gx = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[78])))
	eC = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[79])))
	n5 = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, n4, eC, n5)
	a = m.M
	if b7 == 0 {
		goto cl
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gy {
		V = b7
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gy + 1
	V = b7
aL:
	n9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oa = m.G28
	if n9 == oa {
		goto cm
	}
	bj = 0
	gF = b + 164
	b8 = V
	gG = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	gH = 0
	gI = Fn6326(m, b8, gF, gG, gH)
	a = m.M
	if bj == gH {
		goto X
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gJ {
		goto X
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gK
	if gK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
X:
	gL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gL {
		goto aM
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gM
	if gM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aM:
	if gI != 0 {
		ai = gI
		goto Y
	}
	be = 0
	bf = 235
	goto d
Y:
	ob = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[80])))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(oc)+76))
	if gP == 0 {
		goto co
	}
	od = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, c, gO, ai)
	a = m.M
	gQ = od
cp:
	gR = 0
	if gR <= gQ {
		goto cq
	}
	cV = 0
	fE = gR
	fF = cV
	fG = cV
	fH = ai
	fI = cV
	fJ = i
	fK = cV
	fL = 235
	goto T
ck:
	gN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gN {
		ai = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gN + 1
	ai = S
	goto Y
cl:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cr
	}
	n6 = m.G15
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, gz, n7)
	a = m.M
	if n8 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	gA = Fn6335(m, eC)
	a = m.M
	if gA == 0 {
		goto aE
	}
	V = gA
	goto aL
cm:
	eD = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gB {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gB + 1
cs:
	gC = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < gC {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = gC + 1
ct:
	gD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gD {
		goto aN
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gE
	if gE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	bj = eE
	gF = b + 160
	b8 = eD
	gG = 2
	goto cn
co:
	oe = m.Env.PyObject_SetAttr(m, c, gO, ai)
	a = m.M
	gQ = oe
	goto cp
cq:
	gS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gS {
		goto aO
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gT
	if gT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	of = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[81])))
	og = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(og)+76))
	if gV == 0 {
		goto cu
	}
	oh = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, c, gU, bg)
	a = m.M
	gW = oh
cv:
	eF = 0
	if eF <= gW {
		goto cw
	}
	be = eF
	bf = 236
	goto d
cu:
	oi = m.Env.PyObject_SetAttr(m, c, gU, bg)
	a = m.M
	gW = oi
	goto cv
cw:
	gX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gX + 1
cx:
	b9 = b + 164
	d = T
Z:
	gY = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[78])))
	eG = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[82])))
	ok = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, oj, eG, ok)
	a = m.M
	if ca == 0 {
		goto cy
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gZ {
		W = ca
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gZ + 1
	W = ca
aP:
	oo = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[83])))
	op = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if g3 == 0 {
		goto cz
	}
	oq = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, W, g2)
	a = m.M
	ap = oq
cA:
	if ap != 0 {
		goto cB
	}
	mf = W
	mg = 239
	goto aI
aa:
	ma = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ma {
		goto aQ
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mb
	if mb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aQ:
	rF = Fn6559(m)
	a = m.M
	if rF != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	rG = m.G1
	rH = m.G38
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = m.Env.PyErr_Format(m, rI, rG+37992, b+80)
	a = m.M
cC:
	dt = d
	du = 0
	dv = q
	dw = fy
	dx = r
	dy = e
	dz = bk
	dA = j
	dB = s
	dC = 251
	dD = 0
	goto W
aR:
	rE = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, rE, l9)
	a = m.M
	bq = d
	br = l7
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = 252
	goto e
aS:
	l6 = 0
	aI = d
	aJ = ad
	aK = p
	aL = Q
	aM = o
	aN = e
	aO = l6
	aP = j
	aQ = l
	aR = 252
	aS = l6
	aT = 0
	goto j
k:
	Fn6289(m, cD)
	a = m.M
	dE = cB
	dF = f
	dG = g
	dH = e
	dI = cC
	dJ = af
	dK = h
	dL = 259
	dM = bn
	goto q
c:
	l5 = 0
	dO = d
	dP = aC
	dQ = b
	dR = aD
	dS = e
	dT = aE
	dU = aF
	dV = aG
	dW = aH
	dX = l5
	dY = l5
	goto aH
r:
	qe = m.G5
	if bi == qe {
		goto s
	}
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[84])))
	ae = Fn6325(m, qg)
	a = m.M
	if ae != 0 {
		goto cD
	}
	w = d
	x = f
	y = b
	z = g
	A = e
	B = h
	C = 254
	goto a
t:
	e2 = 0
	q = e2
	r = e2
	s = e2
	ac = c6
ab:
	if cn != 0 {
		goto cE
	}
	pv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pw = m.G20
	iD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if pv != pw {
		goto cF
	}
	if iD <= ac {
		goto u
	}
	px = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(px+ac<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(e3)))
	if iE < 1073741824 {
		e5 = e3
		iG = iE
		goto aT
	}
	e6 = e3
aU:
	n = e6
	c7 = ac + 1
cG:
	iL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pB = m.G21
	if iL == pB {
		goto cH
	}
	pC = m.G20
	if iL != pC {
		goto cI
	}
	iM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iM != 3 {
		co = iM
		goto aV
	}
	iN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iO {
		e7 = iN
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iO + 1
	pD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e7 = pD
cJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iP {
		iQ = e7
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iP + 1
	pE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iQ = pE
cK:
	e8 = *(*int32)(unsafe.Add(a, uint32(iQ)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(e8)))
	if iR <= 1073741823 {
		iZ = iR
		i0 = c9
		i1 = c8
		fb = e8
		goto aW
	}
	cp = c9
	cq = c8
	cr = e8
aX:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i2 {
		l = cp
		p = cq
		o = cr
		goto v
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i3
	if i3 == 0 {
		ja = n
		jb = cp
		jc = cq
		jd = cr
		goto aY
	}
	l = cp
	p = cq
	o = cr
v:
	if q == 0 {
		goto ac
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < je {
		goto ac
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jf
	if jf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	if s == 0 {
		goto ad
	}
	jg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jg {
		goto ad
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jh
	if jh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	if r == 0 {
		goto ae
	}
	ji = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ji {
		goto ae
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jj
	if jj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	pS = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[85])))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(pT)+72))
	if jl == 0 {
		goto cL
	}
	pU = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, c, jk)
	a = m.M
	dd = pU
cM:
	jm = 0
	jn = 252
	if dd != 0 {
		goto cN
	}
	jN = jn
	jO = 0
	jP = jm
cO:
	bL = d
	bM = p
	bN = o
	bO = e
	bP = 0
	bQ = j
	bR = l
	bS = jN
	bT = jO
	bU = jP
	goto g
aZ:
	if 1073741823 < e1 {
		j = c3
		c6 = c4
		cn = c5
		goto t
	}
	iC = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iC
	if iC != 0 {
		j = c3
		c6 = c4
		cn = c5
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = c3
	c6 = c4
	cn = c5
	goto t
cP:
	pu = *(*int32)(unsafe.Add(a, uint32(D)))
	e1 = pu
	c3 = c2
	c4 = -1
	c5 = it
	goto aZ
a0:
	e0 = 0
	aU = d
	aV = iv
	aW = e0
	aX = e0
	aY = iw
	aZ = ix
	a0 = iy
	a1 = e0
	a2 = iz
	a3 = iA
	a4 = iB
	goto h
cQ:
	pt = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pt)+112))
	if it != 0 {
		goto cP
	}
	iu = 0
	iv = D
	iw = e
	ix = iu
	iy = c2
	iz = is
	iA = iu
	iB = ir
	goto a0
af:
	eZ = 0
	iv = eV
	iw = eW
	ix = eZ
	iy = eZ
	iz = eX
	iA = eZ
	iB = eY
	goto a0
cR:
	hd = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[78])))
	eH = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[86])))
	ox = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, ow, eH, ox)
	a = m.M
	if cc == 0 {
		goto cS
	}
	he = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < he {
		X = cc
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = he + 1
	X = cc
a1:
	oB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[87])))
	oC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if hi == 0 {
		goto cT
	}
	oD = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, X, hh)
	a = m.M
	Y = oD
cU:
	if Y != 0 {
		goto cV
	}
	cd = 0
	dZ = d
	d0 = cd
	d1 = b
	d2 = cd
	d3 = i
	d4 = X
	d5 = cd
	d6 = 241
	d7 = cd
	d8 = cd
	goto aG
cy:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto cW
	}
	ol = m.G15
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, g0, om)
	a = m.M
	if on == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	g1 = Fn6335(m, eG)
	a = m.M
	if g1 == 0 {
		goto aF
	}
	W = g1
	goto aP
cz:
	or = m.Env.PyObject_GetAttr(m, W, g2)
	a = m.M
	ap = or
	goto cA
cB:
	g4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g4 {
		goto a2
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g5
	if g5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	g6 = m.Env.PyObject_IsInstance(m, d, ap)
	a = m.M
	if g6 == -1 {
		eV = ap
		eW = i
		eX = 239
		eY = 0
		goto af
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g7 {
		goto a3
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g8
	if g8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	if g6 == 0 {
		goto cR
	}
	os = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[88])))
	ot = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if ha == 0 {
		goto cX
	}
	ou = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, d, g9)
	a = m.M
	cb = ou
cY:
	if cb != 0 {
		goto cZ
	}
	J = 0
	K = i
	L = 240
	goto b
cX:
	ov = m.Env.PyObject_GetAttr(m, d, g9)
	a = m.M
	cb = ov
	goto cY
cZ:
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hb {
		d = cb
		goto Z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hc
	if hc != 0 {
		d = cb
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = cb
	goto Z
cS:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto c0
	}
	oy = m.G15
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, hf, oz)
	a = m.M
	if oA == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	hg = Fn6335(m, eH)
	a = m.M
	if hg == 0 {
		goto U
	}
	X = hg
	goto a1
cT:
	oE = m.Env.PyObject_GetAttr(m, X, hh)
	a = m.M
	Y = oE
	goto cU
cV:
	hj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hj {
		goto a4
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hk
	if hk != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	oF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	oG = m.G28
	if oF == oG {
		goto c1
	}
	aq = Y
	aj = 0
	cW = -2147483647
	cX = b9
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	hp = 0
	O = Fn6326(m, aq, cX, cW, hp)
	a = m.M
	if aj == hp {
		goto ah
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hq {
		goto ah
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hr
	if hr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	hs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hs {
		goto a5
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ht
	if ht != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a5:
	cg = 0
	eK = 241
	if O == cg {
		J = cg
		K = i
		L = eK
		goto b
	}
	oH = m.G11
	if O == oH {
		goto a6
	}
	oI = m.G12
	if O == oI {
		goto a6
	}
	oJ = m.G5
	if O != oJ {
		goto c2
	}
a6:
	oK = m.G11
	hw = base.B2i32(O == oK)
c3:
	hx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hx {
		goto a7
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hy
	if hy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	if hw != 0 {
		goto a8
	}
	hz = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[78])))
	eL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[86])))
	oM = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, oL, eL, oM)
	a = m.M
	if ch == 0 {
		goto c4
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hA {
		Z = ch
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hA + 1
	Z = ch
a9:
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[89])))
	oR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hE == 0 {
		goto c5
	}
	oS = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, Z, hD)
	a = m.M
	aa = oS
c6:
	if aa != 0 {
		goto c7
	}
	mf = Z
	mg = 241
	goto aI
c1:
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hl + 1
c8:
	hm = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hm {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hm + 1
c9:
	eI = 2
	eJ = b + 160
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		aq = ce
		aj = cf
		cW = eI
		cX = eJ
		goto ag
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		aq = ce
		aj = cf
		cW = eI
		cX = eJ
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aq = ce
	aj = cf
	cW = eI
	cX = eJ
	goto ag
c2:
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if hv < hu {
		md = O
		me = hu
		goto aJ
	}
	hw = hv
	goto c3
ai:
	po = m.G5
	if bh != po {
		goto da
	}
	eT = 0
	f = eT
	g = eT
	h = eT
	goto r
db:
	pk = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[85])))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(pl)+76))
	if ik == 0 {
		goto dc
	}
	pm = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, c, ij, T)
	a = m.M
	il = pm
dd:
	im = 0
	if im <= il {
		e = i
		goto ai
	}
	J = im
	K = i
	L = 248
	goto b
a8:
	hV = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[78])))
	eO = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[90])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eO, o1)
	a = m.M
	if ck == 0 {
		goto de
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hW {
		ab = ck
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hW + 1
	ab = ck
ba:
	o5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o6 = m.G28
	if o5 == o6 {
		goto df
	}
	c0 = -2147483647
	al = 0
	as = ab
	c1 = b9
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	h3 = 0
	at = Fn6326(m, as, c1, c0, h3)
	a = m.M
	if al == h3 {
		goto ak
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h4 {
		goto ak
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h5
	if h5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ak:
	h6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h6 {
		goto bb
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h7
	if h7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	if at != 0 {
		goto dg
	}
	J = 0
	K = i
	L = 243
	goto b
c4:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dh
	}
	oN = m.G15
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, hB, oO)
	a = m.M
	if oP == 0 {
		J = cg
		K = i
		L = eK
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	hC = Fn6335(m, eL)
	a = m.M
	if hC == 0 {
		J = cg
		K = i
		L = eK
		goto b
	}
	Z = hC
	goto a9
c5:
	oT = m.Env.PyObject_GetAttr(m, Z, hD)
	a = m.M
	aa = oT
	goto c6
c7:
	hF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hF {
		goto bc
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hG
	if hG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bc:
	oU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oV = m.G28
	if oU == oV {
		goto di
	}
	ar = aa
	ak = 0
	cY = -2147483647
	cZ = b9
al:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	hL = 0
	P = Fn6326(m, ar, cZ, cY, hL)
	a = m.M
	if ak == hL {
		goto am
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	hO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hO {
		goto bd
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hP
	if hP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	if P == 0 {
		goto U
	}
	oW = m.G11
	if P == oW {
		goto be
	}
	oX = m.G12
	if P == oX {
		goto be
	}
	oY = m.G5
	if P != oY {
		goto dj
	}
be:
	oZ = m.G11
	hS = base.B2i32(P == oZ)
dk:
	hT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hT {
		goto bf
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hU
	if hU != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	if hS == 0 {
		goto db
	}
	goto a8
di:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hH + 1
dl:
	hI = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hI + 1
dm:
	eM = 2
	eN = b + 160
	hJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hJ {
		ar = ci
		ak = cj
		cY = eM
		cZ = eN
		goto al
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hK
	if hK != 0 {
		ar = ci
		ak = cj
		cY = eM
		cZ = eN
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ar = ci
	ak = cj
	cY = eM
	cZ = eN
	goto al
dj:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if hR < hQ {
		md = P
		me = hQ
		goto aJ
	}
	hS = hR
	goto dk
de:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto dn
	}
	o2 = m.G15
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, hX, o3)
	a = m.M
	if o4 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hY = Fn6335(m, eO)
	a = m.M
	if hY == 0 {
		goto aK
	}
	ab = hY
	goto ba
df:
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hZ + 1
do:
	h0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < h0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = h0 + 1
dp:
	eP = 2
	eQ = b + 160
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h1 {
		c0 = eP
		al = cm
		as = cl
		c1 = eQ
		goto aj
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h2
	if h2 != 0 {
		c0 = eP
		al = cm
		as = cl
		c1 = eQ
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c0 = eP
	al = cm
	as = cl
	c1 = eQ
	goto aj
dg:
	o7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[85])))
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(o8)+76))
	if h9 == 0 {
		goto dq
	}
	o9 = m.T0[h9].(func(*base.Module, int32, int32, int32) int32)(m, c, h8, at)
	a = m.M
	ia = o9
dr:
	ib = 0
	if ib <= ia {
		goto ds
	}
	eV = at
	eW = i
	eX = 243
	eY = ib
	goto af
dq:
	pa = m.Env.PyObject_SetAttr(m, c, h8, at)
	a = m.M
	ia = pa
	goto dr
ds:
	ic = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ic {
		goto bg
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = id
	if id != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bg:
	pb = m.G5
	if i != pb {
		e = i
		goto ai
	}
	pc = m.G5
	eR = m.Env.PyList_New(m, int32(1))
	a = m.M
	if eR == 0 {
		J = 0
		K = pc
		L = 245
		goto b
	}
	pd = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[91])))
	ie = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ie {
		ig = eS
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = ie + 1
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[91])))
	ig = pf
dt:
	pg = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(pg))) = ig
	ph = m.G5
	ih = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < ih {
		goto bh
	}
	pi = m.G5
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = ii
	if ii != 0 {
		goto bh
	}
	pj = m.G5
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
bh:
	e = eR
	goto ai
dc:
	pn = m.Env.PyObject_SetAttr(m, c, ij, T)
	a = m.M
	il = pn
	goto dd
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[92])))
	D = Fn6326(m, pq, b+164, -2147483647, eU)
	a = m.M
	if D == 0 {
		J = eU
		K = e
		L = 251
		goto b
	}
	in = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pr = m.G20
	if in == pr {
		goto du
	}
	ps = m.G21
	if in != ps {
		goto dv
	}
du:
	io = *(*int32)(unsafe.Add(a, uint32(D)))
	if io <= 1073741823 {
		goto dw
	}
	j = D
	c6 = 0
	cn = 0
	goto t
dv:
	ir = 0
	is = 251
	c2 = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if c2 != 0 {
		goto cQ
	}
	eV = D
	eW = e
	eX = is
	eY = ir
	goto af
dw:
	ip = io + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ip
	iq = 0
	e1 = ip
	c3 = D
	c4 = iq
	c5 = iq
	goto aZ
u:
	iJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iJ {
		f = q
		g = r
		h = s
		goto r
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iK
	if iK != 0 {
		f = q
		g = r
		h = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = q
	g = r
	h = s
	goto r
cE:
	iH = m.T0[cn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if iH != 0 {
		n = iH
		c7 = ac
		goto cG
	}
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto u
	}
	py = m.G37
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = Fn6364(m, iI, pz)
	a = m.M
	if pA != 0 {
		goto dx
	}
	aC = q
	aD = r
	aE = 0
	aF = j
	aG = s
	aH = 251
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(e5))) = iG + 1
	e6 = e5
	goto aU
cF:
	if iD <= ac {
		goto u
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j+16+ac<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < iF {
		e6 = e4
		goto aU
	}
	e5 = e4
	iG = iF
	goto aT
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aY:
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
	l = jb
	p = jc
	o = jd
	goto v
dy:
	i4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i4 {
		goto bi
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i5
	if i5 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bi:
	pM = m.G1
	i6 = 0
	pN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(pN)+112))
	bk = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bk != 0 {
		goto dz
	}
	fy = i6
	fz = pM + 18628
	fA = 0
	goto aa
bj:
	fC = 251
	fD = 0
	goto V
cI:
	u = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if u != 0 {
		goto dy
	}
	goto bj
aW:
	*(*int32)(unsafe.Add(a, uint32(fb))) = iZ + 1
	cp = i0
	cq = i1
	cr = fb
	goto aX
dA:
	da = *(*int32)(unsafe.Add(a, uint32(n)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iW {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iW + 1
dB:
	db = *(*int32)(unsafe.Add(a, uint32(n)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iX {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iX + 1
dC:
	fa = *(*int32)(unsafe.Add(a, uint32(n)+24))
	iY = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741824 <= iY {
		cp = db
		cq = da
		cr = fa
		goto aX
	}
	iZ = iY
	i0 = db
	i1 = da
	fb = fa
	goto aW
aV:
	if co < 4 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	pF = m.G1
	pG = m.G38
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = m.Env.PyErr_Format(m, pH, pF+88972, b+48)
	a = m.M
	goto bj
cH:
	iS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iS == 3 {
		goto dA
	}
	co = iS
	goto aV
dD:
	e9 = 0
	iT = 251
	if co < e9 {
		fC = iT
		fD = e9
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	iU = m.G1
	if co == 1 {
		goto dE
	}
	iV = 18628
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iU + iV
	pJ = m.G38
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_Format(m, pK, iU+37992, b+64)
	a = m.M
	fC = iT
	fD = e9
	goto V
dE:
	iV = 89434
	goto dF
dz:
	pO = m.G1
	bl = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bl == 0 {
		fy = i6
		fz = pO + 89434
		fA = 1
		goto aa
	}
	pP = m.G1
	cs = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if cs == 0 {
		fy = bl
		fz = pP + 18628
		fA = 2
		goto aa
	}
	i7 = 0
	pQ = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	pR = Fn6558(m, pQ, 3)
	a = m.M
	if !(i7 <= pR) {
		aI = d
		aJ = i7
		aK = q
		aL = bl
		aM = r
		aN = e
		aO = bk
		aP = j
		aQ = s
		aR = 251
		aS = cs
		aT = u
		goto j
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i8 {
		l = bl
		p = bk
		o = cs
		goto v
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i9
	if i9 != 0 {
		l = bl
		p = bk
		o = cs
		goto v
	}
	ja = u
	jb = bl
	jc = bk
	jd = cs
	goto aY
cL:
	pV = m.Env.PyObject_GetAttr(m, c, jk)
	a = m.M
	dd = pV
	goto cM
dG:
	jQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jQ {
		q = p
		r = o
		s = l
		ac = c7
		goto ab
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jR
	if jR != 0 {
		q = p
		r = o
		s = l
		ac = c7
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	q = p
	r = o
	s = l
	ac = c7
	goto ab
cN:
	am = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if am != 0 {
		goto dH
	}
	jq = dd
	jr = 0
dI:
	aU = d
	aV = jq
	aW = p
	aX = o
	aY = e
	aZ = 0
	a0 = j
	a1 = l
	a2 = jn
	a3 = jr
	a4 = jm
	goto h
bk:
	jN = 252
	jO = jL
	jP = jM
	goto cO
dJ:
	js = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < js {
		goto bl
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jt
	if jt != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bl:
	ju = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ju {
		goto bm
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jv
	if jv != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	pY = m.G1
	pZ = m.G5
	p0 = m.G13
	if o != pZ {
		goto dK
	}
	l7 = 0
	l8 = p0
	l9 = pY + 48097
	goto aR
dH:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = dd
	pW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pX = m.G21
	if pW != pX {
		goto dL
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jo {
		au = l
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = jo + 1
	au = l
bn:
	Q = m.Env.PyNumber_Add(m, am, au)
	a = m.M
	if Q != 0 {
		goto dJ
	}
	jq = au
	jr = am
	goto dI
dL:
	jp = m.Env.PySequence_Tuple(m, l)
	a = m.M
	if jp != 0 {
		au = jp
		goto bn
	}
	jL = am
	jM = 0
	goto bk
dK:
	p1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p2 = m.G9
	if p1 != p2 {
		goto dM
	}
	jw = m.Env.PyDict_Copy(m, o)
	a = m.M
	if jw != 0 {
		ad = jw
		goto bo
	}
	jy = 0
	jz = 252
dN:
	bq = d
	br = jy
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = jz
	goto e
bo:
	p4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(p4)+64))
	if jA == 0 {
		goto dO
	}
	p5 = m.G1
	p6 = m.Env.Py_EnterRecursiveCall(m, p5+9520)
	a = m.M
	if p6 != 0 {
		goto aS
	}
	jB = m.T0[jA].(func(*base.Module, int32, int32, int32) int32)(m, p, Q, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jB != 0 {
		av = jB
		goto bp
	}
	p7 = m.G1
	p8 = m.G16
	p9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p9 != 0 {
		goto aS
	}
	l7 = ad
	l8 = p8
	l9 = p7 + 36487
	goto aR
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fc
	p3 = m.G9
	jx = Fn6326(m, p3, b+164, -2147483647, fc)
	a = m.M
	if jx != 0 {
		ad = jx
		goto bo
	}
	jy = fc
	jz = 252
	goto dN
bp:
	jD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jD {
		goto bq
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jE
	if jE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bq:
	jF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jF {
		goto br
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jG
	if jG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
br:
	qa = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[85])))
	qb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(qb)+76))
	if jI == 0 {
		goto dP
	}
	qc = m.T0[jI].(func(*base.Module, int32, int32, int32) int32)(m, c, jH, av)
	a = m.M
	jJ = qc
dQ:
	jK = 0
	if jK <= jJ {
		goto dG
	}
	jL = av
	jM = jK
	goto bk
dO:
	jC = m.Env.PyObject_Call(m, p, Q, ad)
	a = m.M
	if jC != 0 {
		av = jC
		goto bp
	}
	bq = d
	br = ad
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = 252
	goto e
dP:
	qd = m.Env.PyObject_SetAttr(m, c, jH, av)
	a = m.M
	jJ = qd
	goto dQ
s:
	qs = m.G5
	if e != qs {
		goto dR
	}
	qt = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[93])))
	qu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(qu)+76))
	if ki == 0 {
		goto dS
	}
	qv = m.G5
	qw = m.T0[ki].(func(*base.Module, int32, int32, int32) int32)(m, c, kh, qv)
	a = m.M
	kj = qw
dT:
	qz = m.G5
	if 0 <= kj {
		goto l
	}
	w = d
	x = f
	y = b
	z = g
	A = qz
	B = h
	C = 257
	goto a
cD:
	qh = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[85])))
	qi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if jT == 0 {
		goto dU
	}
	qj = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, c, jS)
	a = m.M
	aw = qj
dV:
	if aw != 0 {
		goto dW
	}
	de = 0
	aU = d
	aV = ae
	aW = f
	aX = g
	aY = e
	aZ = de
	a0 = de
	a1 = h
	a2 = 254
	a3 = de
	a4 = de
	goto h
dU:
	qk = m.Env.PyObject_GetAttr(m, c, jS)
	a = m.M
	aw = qk
	goto dV
dW:
	ql = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	qm = m.G28
	if ql == qm {
		goto dX
	}
	bm = ae
	jY = -2147483647
	df = 0
	jZ = b9
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	qn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[94])))
	if ax == 0 {
		j7 = bm
		j8 = aw
		j9 = df
		goto dZ
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = j0 + 1
d0:
	ay = m.Env.PyObject_Vectorcall(m, bm, jZ, jY, ax)
	a = m.M
	Fn6289(m, df)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < j1 {
		goto bs
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = j2
	if j2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bs:
	j3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j3 {
		goto bt
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j4
	if j4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bt:
	j5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < j5 {
		goto bu
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = j6
	if j6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bu:
	if ay != 0 {
		goto d1
	}
	ff = 0
	j7 = ff
	j8 = ff
	j9 = ff
dZ:
	ka = 0
	dt = d
	du = j7
	dv = f
	dw = j8
	dx = g
	dy = e
	dz = ka
	dA = ka
	dB = h
	dC = 254
	dD = j9
	goto W
dX:
	fd = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < jU {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = jU + 1
d2:
	jV = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < jV {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = jV + 1
d3:
	jW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jW {
		goto bv
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jX
	if jX != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bv:
	bm = fd
	jY = 2
	df = fe
	jZ = b + 160
	goto dY
d1:
	qo = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[85])))
	qp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(qp)+76))
	if kc == 0 {
		goto d4
	}
	qq = m.T0[kc].(func(*base.Module, int32, int32, int32) int32)(m, c, kb, ay)
	a = m.M
	kd = qq
d5:
	ke = 0
	if ke <= kd {
		goto d6
	}
	aC = f
	aD = g
	aE = ke
	aF = ay
	aG = h
	aH = 254
	goto c
d4:
	qr = m.Env.PyObject_SetAttr(m, c, kb, ay)
	a = m.M
	kd = qr
	goto d5
d6:
	kf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kf {
		goto s
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kg
	if kg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto s
l:
	k3 = 263
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[95])))
	an = Fn6325(m, q3)
	a = m.M
	if an == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = k3
		goto a
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	q5 = m.G28
	if q4 == q5 {
		goto d7
	}
	aA = an
	dl = -2147483647
	cv = 0
	dm = b9
an:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	k = Fn6326(m, aA, dm, dl, 0)
	a = m.M
	Fn6289(m, cv)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < k8 {
		goto bw
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = k9
	if k9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bw:
	if k == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = k3
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q6 = m.G21
	if la == q6 {
		goto d8
	}
	q7 = m.G20
	if la != q7 {
		goto d9
	}
	lb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if lb != 3 {
		cw = lb
		goto bx
	}
	lc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ld {
		fp = lc
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = ld + 1
	q8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fp = q8
ea:
	do = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	le = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < le {
		lf = fp
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = le + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	lf = q9
eb:
	fq = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lg <= 1073741823 {
		lo = dn
		ft = fq
		lp = do
		lq = lg
		goto by
	}
	cx = dn
	cy = fq
	cz = do
bz:
	lr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lr {
		R = cx
		F = cy
		I = cz
		goto w
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ls
	if ls == 0 {
		lz = cx
		lA = cy
		lB = cz
		lC = k
		goto bA
	}
	R = cx
	F = cy
	I = cz
w:
	rn = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[96])))
	ro = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(ro)+76))
	if lE == 0 {
		goto ec
	}
	rp = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, c, lD, R)
	a = m.M
	lF = rp
ed:
	lG = 0
	fu = 263
	if lF < lG {
		bq = d
		br = R
		bs = f
		bt = F
		bu = g
		bv = e
		bw = I
		bx = lG
		by = h
		bz = fu
		goto e
	}
	lH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lH {
		goto bB
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lI
	if lI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bB:
	rr = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[97])))
	rs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(rs)+76))
	if lK == 0 {
		goto ee
	}
	rt = m.T0[lK].(func(*base.Module, int32, int32, int32) int32)(m, c, lJ, I)
	a = m.M
	lL = rt
ef:
	lM = 0
	if lM <= lL {
		goto eg
	}
	bq = d
	br = lM
	bs = f
	bt = F
	bu = g
	bv = e
	bw = I
	bx = 0
	by = h
	bz = fu
	goto e
dR:
	bn = 0
	af = m.Env.PySet_New(m, bn)
	a = m.M
	if af == bn {
		cB = bn
		cC = bn
		cD = bn
		goto k
	}
	kk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qA = m.G20
	if kk == qA {
		goto eh
	}
	qB = m.G21
	if kk != qB {
		goto ei
	}
eh:
	kl = 0
	km = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < km {
		fh = kl
		E = e
		di = kl
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = km + 1
	kn = 0
	fh = kn
	E = e
	di = kn
bC:
	ag = fh
	ah = 0
ao:
	if di != 0 {
		goto ej
	}
	qD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	qE = m.G20
	kp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if qD != qE {
		goto ek
	}
	if kp <= ag {
		goto x
	}
	qF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(qF+ag<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(fi)))
	if kq < 1073741824 {
		ks = kq
		fk = fi
		goto bD
	}
	fl = fi
bE:
	H = fl
	dk = ag + 1
el:
	if ah == 0 {
		goto ap
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kU {
		goto ap
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kV
	if kV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	kW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kW {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kW + 1
em:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kX
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	bo = m.Env.PyObject_VectorcallMethod(m, q0, b+160, int32(-2147483647), kX)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kY {
		goto bF
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kZ
	if kZ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bF:
	if bo != 0 {
		goto en
	}
	k0 = 0
eo:
	cB = E
	cC = k0
	cD = H
	goto k
dS:
	qx = m.G5
	qy = m.Env.PyObject_SetAttr(m, c, kh, qx)
	a = m.M
	kj = qy
	goto dT
ei:
	dg = 0
	dh = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if dh == dg {
		cB = dg
		cC = dg
		cD = dg
		goto k
	}
	fg = 0
	qC = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(qC)+112))
	if ko == fg {
		cB = dh
		cC = fg
		cD = fg
		goto k
	}
	fh = -1
	E = dh
	di = ko
	goto bC
x:
	kv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kv {
		goto bG
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kw
	if kw != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bG:
	Fn6289(m, ah)
	a = m.M
	qJ = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[93])))
	qK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(qK)+76))
	if ky == 0 {
		goto ep
	}
	qL = m.T0[ky].(func(*base.Module, int32, int32, int32) int32)(m, c, kx, af)
	a = m.M
	kz = qL
eq:
	kA = 0
	if kA <= kz {
		goto er
	}
	aC = f
	aD = g
	aE = kA
	aF = af
	aG = h
	aH = 259
	goto c
ej:
	kt = m.T0[di].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if kt != 0 {
		H = kt
		dk = ag
		goto el
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto x
	}
	qG = m.G37
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = Fn6364(m, ku, qH)
	a = m.M
	if qI != 0 {
		goto es
	}
	cB = E
	cC = 0
	cD = ah
	goto k
bD:
	*(*int32)(unsafe.Add(a, uint32(fk))) = ks + 1
	fl = fk
	goto bE
ek:
	if kp <= ag {
		goto x
	}
	fj = *(*int32)(unsafe.Add(a, uint32(E+16+ag<<2)))
	kr = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kr {
		fl = fj
		goto bE
	}
	ks = kr
	fk = fj
	goto bD
es:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ep:
	qM = m.Env.PyObject_SetAttr(m, c, kx, af)
	a = m.M
	kz = qM
	goto eq
er:
	kB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kB {
		goto bH
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kC
	if kC != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bH:
	qN = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[93])))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(qO)+72))
	if kE == 0 {
		goto et
	}
	qP = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	az = qP
eu:
	if az != 0 {
		goto ev
	}
	w = d
	x = f
	y = b
	z = g
	A = e
	B = h
	C = 260
	goto a
et:
	qQ = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	az = qQ
	goto eu
ev:
	kF = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[91])))
	kG = m.Env.PySequence_Contains(m, az, qS)
	a = m.M
	if !(kF <= kG) {
		aC = f
		aD = g
		aE = kF
		aF = az
		aG = h
		aH = 260
		goto c
	}
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kH {
		goto bI
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kI
	if kI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bI:
	if kG != 1 {
		goto l
	}
	qT = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[93])))
	qU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qU)+72))
	if kK == 0 {
		goto ew
	}
	qV = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, c, kJ)
	a = m.M
	G = qV
ex:
	kL = 261
	if G == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = kL
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kM {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = kM + 1
ey:
	kN = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	dj = m.Env.PyObject_VectorcallMethod(m, qY, b+160, int32(-2147483646), int32(0))
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kO {
		goto aq
	}
	fm = kO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		kQ = fm
		goto ez
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kP {
		goto aq
	}
	kQ = kP
ez:
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kR
	if kR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	if dj == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = kL
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kS {
		goto l
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kT
	if kT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto l
ew:
	qW = m.Env.PyObject_GetAttr(m, c, kJ)
	a = m.M
	G = qW
	goto ex
eA:
	k1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < k1 {
		ag = dk
		ah = H
		goto ao
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = k2
	if k2 != 0 {
		ag = dk
		ah = H
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ag = dk
	ah = H
	goto ao
en:
	q1 = m.Env.PySet_Add(m, af, bo)
	a = m.M
	if q1 == 0 {
		goto eA
	}
	k0 = bo
	goto eo
d7:
	ct = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k4 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = k4 + 1
eB:
	k5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k5 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = k5 + 1
eC:
	fn = 2
	fo = b + 160
	k6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < k6 {
		aA = ct
		dl = fn
		cv = cu
		dm = fo
		goto an
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = k7
	if k7 != 0 {
		aA = ct
		dl = fn
		cv = cu
		dm = fo
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aA = ct
	dl = fn
	cv = cu
	dm = fo
	goto an
ar:
	lY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lY {
		goto bJ
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lZ
	if lZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bJ:
	l4 = 263
	fx = 0
	rz = Fn6559(m)
	a = m.M
	if rz == fx {
		goto eD
	}
	dE = aB
	dF = f
	dG = g
	dH = e
	dI = ds
	dJ = fx
	dK = h
	dL = l4
	dM = 0
	goto q
bA:
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	R = lz
	F = lA
	I = lB
	goto w
eE:
	lt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lt {
		goto bK
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lu
	if lu != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bK:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ri)+112))
	aB = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aB != 0 {
		goto eF
	}
	lv = 0
	fv = rh + 18628
	ds = lv
	fw = lv
	goto ar
bL:
	aC = f
	aD = g
	aE = 0
	aF = k
	aG = h
	aH = 263
	goto c
d9:
	v = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if v != 0 {
		goto eE
	}
	goto bL
by:
	*(*int32)(unsafe.Add(a, uint32(ft))) = lq + 1
	cx = lo
	cy = ft
	cz = lp
	goto bz
eG:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ll = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ll {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ll + 1
eH:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	lm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lm {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = lm + 1
eI:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ln = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741824 <= ln {
		cx = dp
		cy = fs
		cz = dq
		goto bz
	}
	lo = dp
	ft = fs
	lp = dq
	lq = ln
	goto by
bx:
	if cw < 4 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ra = m.G1
	rb = m.G38
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_Format(m, rc, ra+88972, b)
	a = m.M
	goto bL
d8:
	lh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if lh == 3 {
		goto eG
	}
	cw = lh
	goto bx
eJ:
	fr = 0
	li = 263
	if cw < fr {
		aC = f
		aD = g
		aE = fr
		aF = k
		aG = h
		aH = li
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	lj = m.G1
	if cw == 1 {
		goto eK
	}
	lk = 18628
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lj + lk
	re = m.G38
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_Format(m, rf, lj+37992, b+16)
	a = m.M
	aC = f
	aD = g
	aE = fr
	aF = k
	aG = h
	aH = li
	goto c
eK:
	lk = 89434
	goto eL
eF:
	rj = m.G1
	bp = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bp == 0 {
		fv = rj + 89434
		ds = 0
		fw = 1
		goto ar
	}
	rk = m.G1
	cA = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cA == 0 {
		fv = rk + 18628
		ds = bp
		fw = 2
		goto ar
	}
	lw = 0
	rl = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	rm = Fn6558(m, rl, 3)
	a = m.M
	if !(lw <= rm) {
		aI = d
		aJ = aB
		aK = f
		aL = cA
		aM = g
		aN = e
		aO = bp
		aP = lw
		aQ = h
		aR = 263
		aS = v
		aT = 0
		goto j
	}
	lx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lx {
		R = aB
		F = cA
		I = bp
		goto w
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ly
	if ly != 0 {
		R = aB
		F = cA
		I = bp
		goto w
	}
	lz = aB
	lA = cA
	lB = bp
	lC = v
	goto bA
ec:
	rq = m.Env.PyObject_SetAttr(m, c, lD, R)
	a = m.M
	lF = rq
	goto ed
ee:
	ru = m.Env.PyObject_SetAttr(m, c, lJ, I)
	a = m.M
	lL = ru
	goto ef
eg:
	lN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lN {
		goto bM
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lO
	if lO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	rv = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[101])))
	rw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(rw)+76))
	if lQ == 0 {
		goto eM
	}
	rx = m.T0[lQ].(func(*base.Module, int32, int32, int32) int32)(m, c, lP, F)
	a = m.M
	lR = rx
eN:
	lS = 0
	if lR < lS {
		fE = d
		fF = lS
		fG = f
		fH = F
		fI = g
		fJ = e
		fK = h
		fL = fu
		goto T
	}
	lT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lT {
		goto bN
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lU
	if lU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bN:
	lV = m.G5
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < lW {
		bV = d
		bW = f
		t = b
		bX = lV
		bY = g
		cP = e
		bZ = h
		goto aA
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = lW + 1
	bV = d
	bW = f
	t = b
	bX = lX
	bY = g
	cP = e
	bZ = h
	goto aA
eM:
	ry = m.Env.PyObject_SetAttr(m, c, lP, F)
	a = m.M
	lR = ry
	goto eN
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv
	rA = m.G1
	rB = m.G38
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+37992, b+32)
	a = m.M
	dE = aB
	dF = f
	dG = g
	dH = e
	dI = ds
	dJ = fx
	dK = h
	dL = l4
	dM = 0
	goto q
}
func Fn7731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b7, j7, b, i, db, j8, S, bo, T, b8, dc, dd, b9, de, j9, df int32
	var ka, kb, bp, ca, dg, kc, dh, di, dj, cb, dk, kd, dl, ke, aK, dm int32
	var kf, kg, kh, ki, kj, kk, kl, dn, do, cc, km, bq, kn, dp, dq, dr int32
	var cd, ds, ko, dt, ce, du, kp, aL, dv, kq, kr, ks, kt, ku, kv, kw int32
	var dw, dx, dy, dz, dA, f, dB, kx, ky, kz, a5, kA, dC, kB, kC, cf int32
	var kD, dD, U, kE, kF, kG, kH, kI, br, dE, dF, kJ, dG, kK, bs, cg int32
	var dH, dI, dJ, dK, a6, dL, ch, ci, cj, kL, kM, dM, dN, kN, ck, kO int32
	var dO, V, kP, kQ, kR, kS, kT, bt, dP, dQ, kU, kV, kW, kX, kY, dR int32
	var kZ, k0, k1, k2, k3, dS, k4, k5, k6, k7, W, k8, k9, la, lb, lc int32
	var bu, dT, dU, cl, cm, al, dV, ld, le, am, aM, dW, lf, lg, lh, li int32
	var lj, lk, ll, dX, dY, dZ, d0, d1, d2, lm, d3, ln, lo, lp, an, d4 int32
	var lq, lr, ls, d5, d6, d7, d8, d9, cn, lt, a7, ea, a8, eb, ec, lu int32
	var aN, ed, ee, ef, lv, lw, lx, ly, lz, co, lA, c, eg, eh, lB, ei int32
	var lC, cp, lD, a9, ej, ek, lE, lF, lG, el, cq, X, lH, lI, lJ, lK int32
	var em, en, eo, ep, eq, er, lL, es, lM, et, eu, lN, lO, ev, lP, ew int32
	var lQ, ex, lR, lS, bv, d, e, ey, w, lT, cr, ay, lU, ez, cs, eA int32
	var ct, eB, lV, Y, g, h, eC, eD, lW, lX, lY, eE, eF, eG, eH, eI int32
	var lZ, cu, l5, ba, eJ, eK, l6, l7, l8, cv, ao, eL, l9, cw, ma, bb int32
	var eM, eN, mb, mc, md, eO, Z, me, eP, mf, eQ, mg, mh, C, eR, eS int32
	var eT, eU, mi, mj, eV, bc, eW, cx, eX, eY, eZ, bw, mk, ml, bx, by int32
	var e0, e1, e2, e3, aO, bd, e4, e5, be, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, mm, cy, mn, bf, fg, fh, mo, mp, mq, fi, aa, mr, ms int32
	var bz, cz, fj, fk, fl, fm, bg, fn, fo, fp, mt, bA, fq, fr, fs, ft int32
	var fu, bB, fv, fw, ap, mu, cA, az, mv, fx, cB, fy, cC, fz, mw, aq int32
	var q, o, fA, mx, cD, my, bh, fB, fC, mz, mA, mB, cE, ar, mC, fD int32
	var mD, fE, mE, mF, L, fF, fG, mG, mH, bC, cF, fH, fI, fJ, fK, bi int32
	var N, fL, fM, mI, as, fN, fO, fP, fQ, fR, fS, fT, fU, fV, cG, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, bD, f6, f7, f8, f9, ga, bE int32
	var gb, gc, p, bF, gd, ge, gf, gg, mJ, bj, aA, at, mK, gh, mL, mM int32
	var mN, mO, mP, cH, gi, cI, gj, mQ, gk, cJ, gl, mR, mS, cK, gm, D int32
	var gn, mT, mU, mV, gp, gq, mW, gr, mX, mY, mZ, gs, gt, m0, m1, m2 int32
	var aP, m3, m4, aB, gu, m5, m6, bG, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, bH, gG, gH, gI, bI, gJ, gK, gL, bJ, bK, gM, gN, m7 int32
	var gO, aC, au, m8, gP, m9, na, nb, nc, nd, cL, gQ, cM, gR, ne, gS int32
	var cN, gT, nf, ng, cO, bL, nh, cP, ni, bk, gU, gV, nj, nk, nl, gW int32
	var ab, nm, gX, nn, gY, no, np, E, cQ, gZ, g0, g1, nq, nr, bM, O int32
	var g2, cR, g3, g4, g5, ns, nt, nu, nv, g6, g7, g8, g9, ha, hb, bN int32
	var nw, nx, av, ny, hc, nz, hd, nA, nB, F, he, hf, hg, nC, nD, aQ int32
	var P, hh, cS, hi, hj, hk, nE, nF, nG, nH, hl, hm, hn, ho, hp, hq int32
	var aR, hr, nI, nJ, nK, nL, nM, nN, nO, hs, ht, hu, hv, Q, hw, nP int32
	var nQ, nR, hx, hy, nS, hz, nT, nU, nV, hA, hB, nW, nX, nY, aS, nZ int32
	var n0, aD, hC, n1, n2, bO, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, n3, hO, n4, n5, bl, hP, hQ, bP, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, n6, h4, n7, cT, h5, h6, cU, h7, h8, cV int32
	var h9, ia, ib, ic, bQ, id, ie, ig, ih, n8, ii, n9, ij, oa, ob, oc int32
	var od, oe, aT, ik, il, im, aU, aV, in, j, k, l, n, aW, aX, aY int32
	var aZ, a0, io, bR, ip, iq, ir, is, it, iu, bS, bT, iv, iw, ix, iy int32
	var ac, ad, ae, af, ag, bU, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, R, bV, iK, iL, iM, bW, iN, iO, iP, cW, of, aE, aw, og, iQ int32
	var oh, oi, oj, ok, ol, cX, iR, cY, iS, om, iT, cZ, iU, on, oo, c0 int32
	var iV, op, c1, oq, aF, ax, or, iW, os, ot, ou, ov, ow, c2, iX, c3 int32
	var iY, ox, iZ, c4, i0, oy, oz, c5, i1, a1, i2, oA, oB, oC, oD, oE int32
	var oF, oG, i3, i4, oH, i5, oI, c6, i6, i7, c7, i8, i9, c8, ja, jb int32
	var jc, bX, jd, je, jf, jg, jh, oJ, ji, oK, jj, oL, jk, jl, jm, jn int32
	var oM, jo, a2, bY, bZ, oN, oO, b0, jp, jq, jr, js, jt, ju, c9, G int32
	var jv, b1, jw, jx, jy, jz, jA, jB, oP, da, jC, b2, jD, jE, jF, b3 int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, x, y, z, A, jQ, jR int32
	var jS, jT, ah, ai, H, B, I, J, K, b4, jU, jV, aG, aj, aH, aI int32
	var aJ, b5, jW, jX, b6, jY, jZ, j0, r, s, t, u, v, j1, j2, j3 int32
	var j4, a3, ak, a4, j5, j6 int32
	var oQ, oR, bm, bn float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kh, ks, kz, lh, lp, ls, lz, lY, mV, mZ, m2, nK, nR, nV, nY, oC
	_ = oO
	b7 = 0
	j7 = m.G0
	b = j7 - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b7
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	db = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = db + 1
bT:
	j8 = m.G66
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(j8)))
	if S == bo {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if T != 0 {
		goto bU
	}
	b8 = S
bV:
	if b8 == 0 {
		goto bW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b8)+128))
	if dc != bo {
		b8 = dc
		goto bV
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aK != 0 {
		goto bX
	}
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dm + 57013
	kf = m.G19
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, dm+48262, b)
	a = m.M
t:
	ah = 0
	ai = 978
f:
	H = l4
	B = b
	I = 0
	J = ah
	K = ai
j:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+300))
	if b4 == 0 {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jU {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jV
	if jV != 0 {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	aG = H
	aj = B
	aH = I
	aI = J
	aJ = K
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)+296))
	if b5 == 0 {
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jW {
		goto B
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jX
	if jX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+292))
	if b6 == 0 {
		goto C
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jY {
		goto C
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jZ
	if jZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
C:
	j0 = m.G1
	Fn7499(m, j0+58183, aJ, j0+2191)
	a = m.M
	r = 0
	s = aG
	t = aj
	u = aH
	v = aI
d:
	if u == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if v == 0 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j3 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = j4
	if j4 != 0 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	a3 = r
	ak = s
	a4 = t
q:
	if ak == 0 {
		goto E
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j5 {
		goto E
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j6
	if j6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
E:
	m.G0 = a4 + 304
	return a3
aB:
	ah = jT
	ai = 978
	goto f
u:
	ah = 0
	ai = 984
	goto f
c:
	jQ = m.G5
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < jR {
		r = jQ
		s = x
		t = y
		u = z
		v = A
		goto d
	}
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(jS))) = jR + 1
	r = jS
	s = x
	t = y
	u = z
	v = A
	goto d
aC:
	if dA == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if f != 0 {
		goto bY
	}
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dB + 50378
	kx = m.G19
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, dB+48262, b+208)
	a = m.M
	goto t
F:
	dz = 0
	x = l4
	y = b
	z = dz
	A = dz
	goto c
G:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aL != 0 {
		goto bZ
	}
	dv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv + 12227
	kq = m.G19
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, dv+48262, b+240)
	a = m.M
	ah = 0
	ai = 1032
	goto f
b0:
	ce = S
b1:
	if ce == 0 {
		goto b2
	}
	du = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if du != bq {
		ce = du
		goto b1
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dr < 1 {
		goto G
	}
	cd = T + 16
	ds = dr
b3:
	ko = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ko == dq {
		goto F
	}
	dt = ds + -1
	if dt == 0 {
		goto G
	}
	cd = cd + 4
	ds = dt
	goto b3
b4:
	if T == 0 {
		goto b0
	}
	dq = bq
	goto aD
b5:
	kn = m.G62
	dp = *(*int32)(unsafe.Add(a, uint32(kn)))
	if S != dp {
		dq = dp
		goto aD
	}
	goto F
aE:
	cc = 0
	km = m.G62
	bq = *(*int32)(unsafe.Add(a, uint32(km)))
	if S != bq {
		goto b4
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
b6:
	ke = m.G18
	if bp != ke {
		goto aE
	}
	goto e
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dj < 1 {
		goto b5
	}
	cb = T + 16
	dk = dj
b7:
	kd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if kd == di {
		goto e
	}
	dl = dk + -1
	if dl == 0 {
		goto aE
	}
	cb = cb + 4
	dk = dl
	goto b7
b8:
	kc = m.G61
	dh = *(*int32)(unsafe.Add(a, uint32(kc)))
	if S == dh {
		goto e
	}
	di = dh
	goto aF
aG:
	kb = m.G61
	bp = *(*int32)(unsafe.Add(a, uint32(kb)))
	if S == bp {
		goto e
	}
	if T != 0 {
		di = bp
		goto aF
	}
	ca = S
b9:
	if ca == 0 {
		goto b6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	if dg != bp {
		ca = dg
		goto b9
	}
	goto e
bW:
	ka = m.G18
	if bo == ka {
		goto e
	}
	goto aG
bU:
	dd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dd < 1 {
		goto b8
	}
	b9 = T + 16
	de = dd
ca:
	j9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if j9 == bo {
		goto e
	}
	df = de + -1
	if df == 0 {
		goto aG
	}
	b9 = b9 + 4
	de = df
	goto ca
bX:
	ki = m.G11
	if aK == ki {
		goto aH
	}
	kj = m.G12
	if aK == kj {
		goto aH
	}
	kk = m.G5
	if aK != kk {
		goto cb
	}
aH:
	kl = m.G11
	dA = base.B2i32(aK == kl)
	goto aC
cb:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if dn <= do {
		dA = do
		goto aC
	}
	jT = dn
	goto aB
b2:
	kp = m.G18
	if bq != kp {
		goto G
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
bZ:
	kt = m.G11
	if aL == kt {
		goto aI
	}
	ku = m.G12
	if aL == ku {
		goto aI
	}
	kv = m.G5
	if aL != kv {
		goto cc
	}
aI:
	kw = m.G11
	dy = base.B2i32(aL == kw)
cd:
	if dy != 0 {
		goto F
	}
	Fn7732(m)
	a = m.M
	ah = 0
	ai = 1033
	goto f
cc:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if dw <= dx {
		dy = dx
		goto cd
	}
	ah = dw
	ai = 1032
	goto f
a:
	lm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if lm != 0 {
		goto ce
	}
	d3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d3 + 49435
	ln = m.G19
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, d3+48262, b+16)
	a = m.M
	goto u
bY:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kA = m.G27
	if a5 != kA {
		goto cf
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kB = m.G27
	if dC != kB {
		goto cg
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	oR = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(oQ, oR) != 0 {
		goto a
	}
g:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aM != 0 {
		goto ch
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dW + 12227
	lf = m.G19
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, dW+48262, b+224)
	a = m.M
	ah = 0
	ai = 979
	goto f
h:
	if am == 0 {
		goto a
	}
	goto g
ci:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	le = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = base.B2i32(ld-le == 0)
	goto h
k:
	dV = 0
	if al < dV {
		jT = dV
		goto aB
	}
	am = al
	goto h
H:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	al = cm
	goto k
n:
	W = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if W == 0 {
		goto t
	}
	k8 = m.G11
	if W == k8 {
		goto aJ
	}
	k9 = m.G12
	if W == k9 {
		goto aJ
	}
	la = m.G5
	if W != la {
		goto cj
	}
aJ:
	lb = m.G11
	bu = base.B2i32(W == lb)
ck:
	dT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dT {
		al = bu
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dU
	if dU != 0 {
		al = bu
		goto k
	}
	cl = W
	cm = bu
	goto H
cf:
	kJ = m.G26
	if a5 != kJ {
		goto cl
	}
	if l1 == f {
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kK = m.G26
	if dG != kK {
		goto cm
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bs != cg {
		goto cn
	}
	a6 = int32(uint32(bs) >> 3)
co:
	if a6 == 0 {
		goto g
	}
	if a6 == 1 {
		goto ci
	}
	dL = a6<<2 + 8
	ch = f + dL
	ci = a6
	cj = l1 + dL
cp:
	kL = *(*int32)(unsafe.Add(a, uint32(cj)))
	kM = *(*int32)(unsafe.Add(a, uint32(ch)))
	dM = kL - kM
	if uint32(ci) < 2 {
		goto cq
	}
	dN = -4
	if dM == 0 {
		ch = ch + dN
		ci = ci + -1
		cj = cj + dN
		goto cp
	}
cq:
	am = base.B2i32(dM == 0)
	goto h
cg:
	kC = m.G26
	if dC != kC {
		goto n
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cf) {
		goto cr
	}
	kD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(bm, base.F64_convert_i32_s(kD*(1-cf&3))) != 0 {
		goto a
	}
	goto g
cr:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bm)<<1) {
		goto a
	}
	dD = cf & 3
	if base.F64_ge(bm, float64(0)) == 0 {
		goto cs
	}
	if 1 < uint32(dD) {
		goto a
	}
	if base.F64_lt(bm, float64(1.073741824e+09)) != 0 {
		goto a
	}
ct:
	U = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if U == 0 {
		goto t
	}
	kE = m.G11
	if U == kE {
		goto aK
	}
	kF = m.G12
	if U == kF {
		goto aK
	}
	kG = m.G5
	if U != kG {
		goto cu
	}
aK:
	kH = m.G11
	br = base.B2i32(U == kH)
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dE {
		al = br
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dF
	if dF == 0 {
		cl = U
		cm = br
		goto H
	}
	al = br
	goto k
cs:
	if dD == 0 {
		goto a
	}
	if base.F64_gt(bm, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto ct
cu:
	kI = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	br = kI
	goto cv
cl:
	kU = m.G10
	if a5 != kU {
		goto cw
	}
	if l1 == f {
		goto g
	}
	kV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = m.G10
	if kV != kW {
		goto n
	}
	kX = m.Env.PyUnicode_Equal(m, l1, f)
	a = m.M
	am = base.B2i32(kX != 0)
	goto h
cm:
	kN = m.G27
	if dG != kN {
		goto n
	}
	bn = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(ck) {
		goto cx
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(bn, base.F64_convert_i32_s(kO*(1-ck&3))) != 0 {
		goto g
	}
	goto a
cn:
	dH = 3
	dI = bs & dH
	if dI != cg&dH {
		goto a
	}
	dJ = 3
	dK = int32(uint32(bs) >> (uint(dJ) % 32))
	if base.B2i32(dK-int32(uint32(cg)>>(uint(dJ)%32)) != 0)&base.B2i32(dI != 1) != 0 {
		goto a
	}
	a6 = dK
	goto co
cx:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bn)<<1) {
		goto a
	}
	dO = ck & 3
	if base.F64_ge(bn, float64(0)) == 0 {
		goto cy
	}
	if 1 < uint32(dO) {
		goto a
	}
	if base.F64_lt(bn, float64(1.073741824e+09)) != 0 {
		goto a
	}
cz:
	V = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if V == 0 {
		goto t
	}
	kP = m.G11
	if V == kP {
		goto aL
	}
	kQ = m.G12
	if V == kQ {
		goto aL
	}
	kR = m.G5
	if V != kR {
		goto cA
	}
aL:
	kS = m.G11
	bt = base.B2i32(V == kS)
cB:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		al = bt
		goto k
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ == 0 {
		cl = V
		cm = bt
		goto H
	}
	al = bt
	goto k
cy:
	if dO == 0 {
		goto a
	}
	if base.F64_gt(bn, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cz
cA:
	kT = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	bt = kT
	goto cB
cw:
	kY = m.G32
	if a5 != kY {
		goto cC
	}
	if l1 == f {
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kZ = m.G32
	if dR != kZ {
		goto cD
	}
	k0 = Fn7733(m, l1, f)
	a = m.M
	am = k0
	goto h
cC:
	k3 = m.G41
	if a5 != k3 {
		goto n
	}
	if l1 == f {
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k4 = m.G41
	if dS != k4 {
		goto cE
	}
	k5 = Fn7735(m, l1, f)
	a = m.M
	am = k5
	goto h
cD:
	k1 = m.G41
	if dR != k1 {
		goto n
	}
	k2 = Fn7734(m, l1, f)
	a = m.M
	am = k2
	goto h
cE:
	k6 = m.G32
	if dS != k6 {
		goto n
	}
	k7 = Fn7736(m, l1, f)
	a = m.M
	am = k7
	goto h
cj:
	lc = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	bu = lc
	goto ck
ch:
	li = m.G11
	if aM == li {
		goto aM
	}
	lj = m.G12
	if aM == lj {
		goto aM
	}
	lk = m.G5
	if aM != lk {
		goto cF
	}
aM:
	ll = m.G11
	dZ = base.B2i32(aM == ll)
cG:
	if dZ == 0 {
		goto cH
	}
	d0 = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		a3 = d0
		ak = l4
		a4 = b
		goto q
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 + 1
	a3 = d2
	ak = l4
	a4 = b
	goto q
cF:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if dX <= dY {
		dZ = dY
		goto cG
	}
	ah = dX
	ai = 979
	goto f
cH:
	Fn7732(m)
	a = m.M
	ah = 0
	ai = 981
	goto f
ce:
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if an == 0 {
		d4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d4 + 50378
		lq = m.G19
		lr = *(*int32)(unsafe.Add(a, uint32(lq)))
		ls = m.Env.PyErr_Format(m, lr, d4+48262, b+32)
		a = m.M
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = an
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d5 + 1
cI:
	d6 = m.Env.PyObject_Size(m, an)
	a = m.M
	if d6 == -1 {
		goto u
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		goto aN
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d9)+56))
	if cn == 0 {
		goto aO
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if lt == 0 {
		goto aO
	}
	a7 = m.Env.PyLong_FromSsize_t(m, d6)
	a = m.M
	if a7 == 0 {
		goto I
	}
	ea = m.G5
	a8 = m.Env.PySlice_New(m, a7, ea, ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eb {
		goto aP
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ec
	if ec != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aP:
	if a8 == 0 {
		goto I
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aN = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, l1, a8)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ed {
		goto aQ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ee
	if ee != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aN
	if aN == 0 {
		ef = 0
		aG = l4
		aj = b
		aH = ef
		aI = ef
		aJ = 984
		goto m
	}
	lA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = Fn7648(m, lA, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	if c == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lB = m.G5
	if l4 == lB {
		goto cJ
	}
	ei = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[102])))
	cp = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[103])))
	lD = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lC, cp, lD)
	a = m.M
	if a9 == 0 {
		goto cK
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ej {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ej + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a9
	X = a9
cM:
	lH = m.G11
	if X == lH {
		goto aS
	}
	lI = m.G12
	if X == lI {
		goto aS
	}
	lJ = m.G5
	if X != lJ {
		goto cN
	}
aS:
	lK = m.G11
	eo = base.B2i32(X == lK)
cO:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto aT
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	if eo != 0 {
		goto cP
	}
cJ:
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < er {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = er + 1
cQ:
	lL = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < es {
		goto cR
	}
	lM = m.G5
	*(*int32)(unsafe.Add(a, uint32(lM))) = es + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lN = m.G5
	d = lN
	e = l1
J:
	ey = b + 260
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cr = lT
cS:
	ay = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ay == 0 {
		goto cT
	}
	lU = m.G5
	if ay != lU {
		goto cU
	}
cT:
	ez = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if ez != 0 {
		cr = ez
		goto cS
	}
	cs = 0
	Y = cs
	g = cs
	h = cs
cV:
	eC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if eC != 0 {
		goto cW
	}
	eD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eD + 50378
	lW = m.G19
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, eD+48262, b+80)
	a = m.M
	eG = 0
cX:
	bS = 995
	bT = eG
K:
	iv = 0
	iw = bS
	ix = bT
cY:
	iy = 0
	ac = iv
	ad = iw
	ae = ix
	af = iy
	ag = iy
r:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bU == 0 {
		goto L
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto L
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
L:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iB
	if ag == iB {
		goto M
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iC {
		goto M
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iD
	if iD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	if af == 0 {
		goto N
	}
	iE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iE {
		goto N
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iF
	if iF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	if ac == 0 {
		goto O
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iG {
		goto O
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iH
	if iH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	if ae == 0 {
		R = ad
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iI {
		R = ad
		goto v
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iJ
	if iJ != 0 {
		R = ad
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	R = ad
v:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bV == 0 {
		goto P
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iK {
		goto P
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iL
	if iL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
P:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	bW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bW == iM {
		goto Q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iN {
		goto Q
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iO
	if iO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Q:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iP
	cW = *(*int32)(unsafe.Add(a, uint32(w)+88))
	of = m.G62
	if cW == iP {
		G = R
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(of)))
	if aE != aw {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = 0
	b2 = cW
c0:
	jD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jD {
		goto R
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jE
	if jE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
R:
	jF = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = Y
	if b3 == 0 {
		goto S
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jG {
		goto S
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jH
	if jH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
S:
	if g == 0 {
		goto T
	}
	jI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jI {
		goto T
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jJ
	if jJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if h == 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jK {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jL
	if jL != 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jM = d
	jN = b
	jO = c
	jP = e
c1:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = jM
	y = jN
	z = jO
	A = jP
	goto c
I:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = co
	aG = l4
	aj = b
	aH = co
	aI = co
	aJ = 984
	goto m
aO:
	lv = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lv
	lw = m.G1
	lx = m.G13
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_Format(m, ly, lw+52105, b+48)
	a = m.M
	goto I
cP:
	lO = m.G5
	if l3 != lO {
		goto c2
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ev <= 1073741823 {
		goto c3
	}
	d = l4
	e = l1
	goto J
cK:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto aV
	}
	lE = m.G15
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.Env.PyErr_GivenExceptionMatches(m, ek, lF)
	a = m.M
	if lG != 0 {
		goto c4
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = el
	H = l4
	B = b
	I = c
	J = el
	K = 987
	goto j
aV:
	cq = Fn7512(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cq
	if cq != 0 {
		X = cq
		goto cM
	}
	H = l4
	B = b
	I = c
	J = 0
	K = 987
	goto j
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cN:
	em = 0
	en = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if em <= en {
		eo = en
		goto cO
	}
	H = l4
	B = b
	I = c
	J = em
	K = 987
	goto j
c2:
	lP = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[104])))
	lQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if ex == 0 {
		goto c5
	}
	lR = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, l3, ew)
	a = m.M
	bv = lR
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bv
	if bv != 0 {
		goto c7
	}
	aG = l4
	aj = b
	aH = c
	aI = 0
	aJ = 992
	goto m
c3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ev + 1
	d = l4
	e = l1
	goto J
c5:
	lS = m.Env.PyObject_GetAttr(m, l3, ew)
	a = m.M
	bv = lS
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	d = l4
	e = bv
	goto J
cU:
	eA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eA {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA + 1
c8:
	ct = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eB {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eB + 1
c9:
	lV = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	Y = ay
	g = ct
	h = lV
	goto cV
aW:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = jC
	if da == jC {
		goto R
	}
	b2 = da
	goto c0
aX:
	oP = *(*int32)(unsafe.Add(a, uint32(w)+88))
	da = oP
	goto aW
i:
	jv = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = Y
	if b1 == 0 {
		goto U
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jw {
		goto U
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jx
	if jx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
U:
	if g == 0 {
		goto V
	}
	jy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jy {
		goto V
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jz
	if jz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if h == 0 {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	jA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jA {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jB
	if jB != 0 {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = d
	B = b
	I = c
	J = e
	K = G
	goto j
da:
	jo = m.Env.PyThreadState_Get(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bZ == 0 {
		goto aY
	}
	oN = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if oN == a2 {
		goto aY
	}
	oO = m.Env.PyException_SetTraceback(m, bZ, a2)
	a = m.M
aY:
	b0 = *(*int32)(unsafe.Add(a, uint32(jo)+88))
	*(*int32)(unsafe.Add(a, uint32(jo)+88)) = bZ
	if b0 == 0 {
		goto W
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jp {
		goto W
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jq
	if jq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	if bY == 0 {
		goto X
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jr {
		goto X
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = js
	if js != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
X:
	if a2 == 0 {
		goto Y
	}
	jt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jt {
		goto Y
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ju
	if ju != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Y:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c9
	G = 1028
	goto i
aZ:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	oM = m.G5
	r = oM
	s = jk
	t = jl
	u = jm
	v = jn
	goto d
db:
	if eF == 0 {
		goto a0
	}
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eH
	eI = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[102])))
	cu = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[105])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, cu, l5)
	a = m.M
	if ba == eH {
		goto dc
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eJ + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ba
	ao = ba
de:
	eL = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[102])))
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[106])))
	ma = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cw, ma)
	a = m.M
	if bb == 0 {
		goto df
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eM {
		Z = bb
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eM + 1
	Z = bb
a1:
	me = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[107])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if eQ == 0 {
		goto dg
	}
	mg = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, Z, eP)
	a = m.M
	C = mg
dh:
	eR = 998
	if C != 0 {
		goto di
	}
	iv = Z
	iw = eR
	ix = 0
	goto cY
cW:
	eE = 0
	eF = Fn7633(m, l1, eC)
	a = m.M
	if eE <= eF {
		goto db
	}
	eG = eE
	goto cX
a2:
	bS = 998
	bT = 0
	goto K
a3:
	bS = 999
	bT = 0
	goto K
Z:
	io = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = aq
	if bR == 0 {
		goto aa
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ip {
		goto aa
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iq
	if iq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ir {
		goto ab
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = is
	if is != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	if q == 0 {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < it {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iu
	if iu != 0 {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ac = aW
	ad = aX
	ae = aY
	af = aZ
	ag = a0
	goto r
b:
	aW = j
	aX = k
	aY = l
	aZ = n
	a0 = 0
	goto Z
o:
	in = 0
	j = aU
	k = aV
	l = in
	n = in
	goto b
a4:
	im = 0
	j = p
	k = 1015
	l = im
	n = im
	goto b
a5:
	il = 0
	j = il
	k = ik
	l = bM
	n = il
	goto b
a6:
	if h3 == 0 {
		goto dj
	}
	n6 = m.G5
	h4 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < h4 {
		goto dk
	}
	n7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n7))) = h4 + 1
dk:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	h5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h5 {
		goto a7
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h6
	if h6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	h7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < h7 {
		goto a8
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = h8
	if h8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	h9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < h9 {
		goto a9
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ia
	if ia != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
a9:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ib
	Fn7501(m, ap, o, aq, q)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = Y
	if bQ == ib {
		goto ac
	}
	id = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < id {
		goto ac
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ie
	if ie != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ac:
	if g == 0 {
		goto ad
	}
	ig = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ig {
		goto ad
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ih
	if ih != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	n8 = m.G5
	if h == 0 {
		r = n8
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h)))
	n9 = m.G5
	if 1073741823 < ii {
		r = n9
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ij
	oa = m.G5
	if ij == 0 {
		jk = d
		jl = b
		jm = c
		jn = e
		goto aZ
	}
	r = oa
	s = d
	t = b
	u = c
	v = e
	goto d
l:
	if g == 0 {
		goto ae
	}
	hX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hX {
		goto ae
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hY
	if hY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	if Y == 0 {
		goto af
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto af
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if h == 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h1 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h2
	if h2 != 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jM = d
	jN = b
	jO = c
	jP = e
	goto c1
ba:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto l
s:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = aq
	if bP == hP {
		goto ag
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hR {
		goto ag
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hS
	if hS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	hT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hT {
		goto ah
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hU
	if hU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if q == 0 {
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hV {
		goto l
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hW
	if hW != 0 {
		goto l
	}
	goto ba
bb:
	ha = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ha {
		goto bc
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hb
	if hb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bc:
	if g9 == 0 {
		goto bd
	}
	bN = 1016
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[106])))
	av = Fn7491(m, nx)
	a = m.M
	if av == 0 {
		ik = bN
		goto a5
	}
	ny = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[107])))
	nz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if hd == 0 {
		goto dl
	}
	nA = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, av, hc)
	a = m.M
	F = nA
dm:
	if F != 0 {
		goto dn
	}
	j = av
	k = bN
	l = bM
	n = 0
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	R = 998
	goto v
a0:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fe
	ff = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[102])))
	cy = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[108])))
	mn = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cy, mn)
	a = m.M
	if bf == fe {
		goto do
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fg {
		aa = bf
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fg + 1
	aa = bf
be:
	mr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ms = m.G28
	if mr == ms {
		goto dp
	}
	bg = aa
	fn = -2147483645
	fo = 0
	fp = b + 256 | 4
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fo
	mt = Fn7493(m, bg, fp, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mt
	bA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bA == 0 {
		goto aj
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fq {
		goto aj
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fr
	if fr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aj:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ft {
		goto bf
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fu
	if fu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bB != 0 {
		goto dr
	}
	bS = 999
	bT = fs
	goto K
dc:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto ds
	}
	l6 = m.G15
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_GivenExceptionMatches(m, eK, l7)
	a = m.M
	if l8 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	cv = Fn7512(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cv
	if cv == 0 {
		goto ai
	}
	ao = cv
	goto de
df:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto dt
	}
	mb = m.G15
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, eN, mc)
	a = m.M
	if md == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	eO = Fn7512(m, cw)
	a = m.M
	if eO == 0 {
		goto a2
	}
	Z = eO
	goto a1
dg:
	mh = m.Env.PyObject_GetAttr(m, Z, eP)
	a = m.M
	C = mh
	goto dh
di:
	eS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eS {
		goto bg
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eT
	if eT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eU + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = C
	eV = 0
	bc = m.Env.PyObject_VectorcallMethod(m, mj, b+256, int32(-2147483646), eV)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		goto ak
	}
	cx = eW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		eY = cx
		goto dv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto ak
	}
	eY = eX
dv:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	bw = 0
	if bc == bw {
		ac = bw
		ad = eR
		ae = eV
		af = bw
		ag = bw
		goto r
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ml = m.G28
	if mk == ml {
		goto dw
	}
	aO = 0
	bd = ao
	e4 = -2147483646
	e5 = ey
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aO
	be = Fn7493(m, bd, e5, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = be
	if aO == 0 {
		goto al
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e6 {
		goto al
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e7
	if e7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		goto bh
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bh:
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		goto bi
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bi:
	if be == 0 {
		goto ai
	}
	fc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fc {
		goto bj
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fd
	if fd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	goto a0
dw:
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = e0 + 1
dy:
	e1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < e1 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = e1 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = by
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e2 {
		goto bk
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e3
	if e3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bk:
	aO = bx
	bd = by
	e4 = 3
	e5 = b + 256
	goto dx
do:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto dA
	}
	mo = m.G15
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fh, mp)
	a = m.M
	if mq == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	fi = Fn7512(m, cy)
	a = m.M
	if fi == 0 {
		goto a3
	}
	aa = fi
	goto be
dp:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bz
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fj {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fj + 1
dB:
	fk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fk {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fk + 1
dC:
	fl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fl {
		goto bl
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fm
	if fm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bl:
	bg = cz
	fn = 4
	fo = bz
	fp = b + 256
	goto dq
dr:
	fv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fv {
		goto bm
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fw
	if fw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	cA = mu
dD:
	az = *(*int32)(unsafe.Add(a, uint32(cA)))
	if az == 0 {
		goto dE
	}
	mv = m.G5
	if az != mv {
		goto dF
	}
dE:
	fx = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if fx != 0 {
		cA = fx
		goto dD
	}
	cB = 0
	aq = cB
	q = cB
	o = cB
dG:
	fA = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[102])))
	cD = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[106])))
	my = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mx, cD, my)
	a = m.M
	if bh == 0 {
		goto dH
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fB + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bh
	ar = bh
dJ:
	mC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[110])))
	mD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if fE == 0 {
		goto dK
	}
	mE = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, ar, fD)
	a = m.M
	L = mE
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = L
	if L == 0 {
		bD = ar
		goto bn
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fF {
		goto bo
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fG
	if fG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bo:
	mG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mH = m.G28
	if mG == mH {
		goto dM
	}
	bi = L
	N = 0
	fL = ey
	fM = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = N
	mI = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = as
	if as == 0 {
		goto dO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fN {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fN + 1
dP:
	fO = m.Env.PyObject_Vectorcall(m, bi, fL, fM, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fO
	if N == 0 {
		goto am
	}
	fP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fP {
		goto am
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	fR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fR {
		goto bp
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fS
	if fS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fT {
		goto bq
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fU
	if fU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fV
	if fO == fV {
		goto dQ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	fW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fW {
		goto br
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fX
	if fX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
br:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fY
	if o == fY {
		goto an
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fZ {
		goto an
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f0
	if f0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	if aq == 0 {
		goto ao
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f1 {
		goto ao
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f2
	if f2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ao:
	if q == 0 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto l
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 == 0 {
		goto ba
	}
	goto l
dF:
	fy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fy {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fy + 1
dR:
	cC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fz + 1
dS:
	mw = m.Env.PyException_GetTraceback(m, az)
	a = m.M
	aq = az
	q = mw
	o = cC
	goto dG
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bE == 0 {
		goto ap
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ap:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = p
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bF == p {
		goto aq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	mJ = m.G61
	bj = 1002
	if gg == gf {
		aU = p
		aV = bj
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	at = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if aA == at {
		goto ar
	}
	mK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if gh&67108864 == 0 {
		goto dT
	}
	mL = Fn7517(m, aA, at)
	a = m.M
	cK = mL
bs:
	if cK == 0 {
		goto as
	}
ar:
	gm = m.G1
	Fn7499(m, gm+58183, 1002, gm+2191)
	a = m.M
	Fn7500(m, ap, b+300, b+296, b+292)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D != 0 {
		goto dU
	}
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gn + 14413
	mT = m.G19
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_Format(m, mU, gn+48262, b+96)
	a = m.M
	gp = 0
	j = p
	k = 1004
	l = gp
	n = gp
	goto b
dO:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f8
	if N == f8 {
		goto p
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f9 {
		goto p
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ga
	if ga != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto p
bn:
	f6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto w
dQ:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if f5 == 0 {
		goto w
	}
	bD = f5
	goto bn
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto p
dH:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto dV
	}
	mz = m.G15
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_GivenExceptionMatches(m, fC, mA)
	a = m.M
	if mB == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dV:
	cE = Fn7512(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cE
	if cE == 0 {
		goto bt
	}
	ar = cE
	goto dJ
dK:
	mF = m.Env.PyObject_GetAttr(m, ar, fD)
	a = m.M
	L = mF
	goto dL
dM:
	bC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fH {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fH + 1
dW:
	fI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fI + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bC
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fJ {
		goto bu
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fK
	if fK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bi = bC
	N = cF
	fL = b + 256
	fM = 2
	goto dN
as:
	m7 = m.G66
	gO = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if gO == 0 {
		aU = p
		aV = bj
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	au = *(*int32)(unsafe.Add(a, uint32(m7)))
	if aC == au {
		goto at
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(m8)+84))
	if gP&67108864 == 0 {
		goto dY
	}
	m9 = Fn7517(m, aC, au)
	a = m.M
	cO = m9
bv:
	if cO == 0 {
		aU = p
		aV = bj
		goto o
	}
at:
	bL = m.G1
	Fn7499(m, bL+58183, 1002, bL+2191)
	a = m.M
	Fn7500(m, ap, b+292, b+296, b+300)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[102])))
	cP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[106])))
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, nh, cP, ni)
	a = m.M
	if bk == 0 {
		goto dZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gU {
		ab = bk
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gU + 1
	ab = bk
bw:
	nm = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[107])))
	nn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if gY == 0 {
		goto d0
	}
	no = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, ab, gX)
	a = m.M
	E = no
d1:
	cQ = 1015
	if E != 0 {
		goto d2
	}
	j = p
	k = cQ
	l = 0
	n = ab
	goto b
dT:
	mM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+84))
	if -1 < mN {
		goto x
	}
	if -1 < gh {
		goto x
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if mO&1073741824 == 0 {
		goto x
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if mP&64 == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if cH == 0 {
		goto d3
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if gi < 1 {
		goto as
	}
	cI = cH + 16
	gj = gi
d4:
	mQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if mQ == at {
		goto ar
	}
	gk = gj + -1
	if gk == 0 {
		goto as
	}
	cI = cI + 4
	gj = gk
	goto d4
x:
	mS = m.Env.PyErr_GivenExceptionMatches(m, aA, at)
	a = m.M
	cK = mS
	goto bs
d3:
	cJ = aA
d5:
	if cJ == 0 {
		goto d6
	}
	gl = *(*int32)(unsafe.Add(a, uint32(cJ)+128))
	if gl != at {
		cJ = gl
		goto d5
	}
	goto ar
d6:
	mR = m.G18
	cK = base.B2i32(at == mR)
	goto bs
dU:
	gq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gq {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gq + 1
d7:
	mW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if mW == 0 {
		gr = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = gr + 12227
		mX = m.G19
		mY = *(*int32)(unsafe.Add(a, uint32(mX)))
		mZ = m.Env.PyErr_Format(m, mY, gr+48262, b+112)
		a = m.M
		j = p
		k = 1004
		l = D
		n = 0
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if gs == 0 {
		gt = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = gt + 50378
		m0 = m.G19
		m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
		m2 = m.Env.PyErr_Format(m, m1, gt+48262, b+128)
		a = m.M
		j = p
		k = 1005
		l = D
		n = 0
		goto b
	}
	aP = Fn7737(m, l1, gs)
	a = m.M
	if aP == 0 {
		j = p
		k = 1005
		l = D
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aP
	m3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = m3
	m4 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[112])))
	if aB == 0 {
		gC = D
		gD = aP
		goto d8
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gu {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gu + 1
d9:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[113])))
	bG = m.Env.PyObject_VectorcallMethod(m, m6, b+256, int32(-2147483646), aB)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gv {
		goto bx
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gw
	if gw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	gx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gx {
		goto by
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy
	if gy != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
by:
	gz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gz {
		goto bz
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gA
	if gA != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bz:
	if bG != 0 {
		goto ea
	}
	gB = 0
	gC = gB
	gD = gB
d8:
	j = p
	k = 1004
	l = gC
	n = gD
	goto b
ea:
	gE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gE {
		goto bA
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gF
	if gF != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bA:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bH == 0 {
		goto au
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gG {
		goto au
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gH
	if gH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
au:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gI
	bI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bI == gI {
		goto av
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gJ {
		goto av
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gK
	if gK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
av:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gL
	bJ = b + 292
	bK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bK == gL {
		bl = bJ
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gM {
		bl = bJ
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gN
	if gN != 0 {
		bl = bJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	bl = bJ
	goto s
dY:
	na = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+84))
	if -1 < nb {
		goto y
	}
	if -1 < gP {
		goto y
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if nc&1073741824 == 0 {
		goto y
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if nd&64 == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aC)+172))
	if cL == 0 {
		goto eb
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if gQ < 1 {
		aU = p
		aV = bj
		goto o
	}
	cM = cL + 16
	gR = gQ
ec:
	ne = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ne == au {
		goto at
	}
	gS = gR + -1
	if gS == 0 {
		aU = p
		aV = bj
		goto o
	}
	cM = cM + 4
	gR = gS
	goto ec
y:
	ng = m.Env.PyErr_GivenExceptionMatches(m, aC, au)
	a = m.M
	cO = ng
	goto bv
eb:
	cN = aC
ed:
	if cN == 0 {
		goto ee
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	if gT != au {
		cN = gT
		goto ed
	}
	goto at
ee:
	nf = m.G18
	cO = base.B2i32(au == nf)
	goto bv
dZ:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto ef
	}
	nj = m.G15
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, gV, nk)
	a = m.M
	if nl == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	gW = Fn7512(m, cP)
	a = m.M
	if gW == 0 {
		goto a4
	}
	ab = gW
	goto bw
d0:
	np = m.Env.PyObject_GetAttr(m, ab, gX)
	a = m.M
	E = np
	goto d1
d2:
	gZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gZ {
		goto bB
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g0
	if g0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g1 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = g1 + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = E
	bM = 0
	O = m.Env.PyObject_VectorcallMethod(m, nr, b+256, int32(-2147483646), bM)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g2 {
		goto aw
	}
	cR = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR != 0 {
		g4 = cR
		goto eh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3
eh:
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g5
	if g5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	if O == 0 {
		ik = cQ
		goto a5
	}
	ns = m.G11
	if O == ns {
		goto bC
	}
	nt = m.G12
	if O == nt {
		goto bC
	}
	nu = m.G5
	if O != nu {
		goto ei
	}
bC:
	nv = m.G11
	g9 = base.B2i32(O == nv)
	goto bb
ei:
	g6 = 0
	g7 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if g6 <= g7 {
		g9 = g7
		goto bb
	}
	g8 = 0
	aW = g6
	aX = cQ
	aY = g8
	aZ = g8
	a0 = O
	goto Z
ej:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q != 0 {
		goto ek
	}
	hw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hw + 14413
	nP = m.G19
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, hw+48262, b+160)
	a = m.M
	hx = 0
	j = aQ
	k = 1020
	l = hx
	n = hx
	goto b
bd:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aR != 0 {
		goto el
	}
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hr + 12227
	nI = m.G19
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hr+48262, b+144)
	a = m.M
	hu = bM
em:
	hv = 0
	j = hv
	k = 1017
	l = hu
	n = hv
	goto b
dl:
	nB = m.Env.PyObject_GetAttr(m, av, hc)
	a = m.M
	F = nB
	goto dm
dn:
	he = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < he {
		goto bD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hf
	if hf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bD:
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hg {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hg + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	aQ = 0
	P = m.Env.PyObject_VectorcallMethod(m, nD, b+256, int32(-2147483646), aQ)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto ax
	}
	cS = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		hj = cS
		goto eo
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		goto ax
	}
	hj = hi
eo:
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	if P == 0 {
		aU = aQ
		aV = bN
		goto o
	}
	nE = m.G11
	if P == nE {
		goto bE
	}
	nF = m.G12
	if P == nF {
		goto bE
	}
	nG = m.G5
	if P != nG {
		goto ep
	}
bE:
	nH = m.G11
	ho = base.B2i32(P == nH)
eq:
	hp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hp {
		goto bF
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hq
	if hq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bF:
	if ho == 0 {
		goto ej
	}
	goto bd
ep:
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if hl <= hm {
		ho = hm
		goto eq
	}
	hn = 0
	aW = hn
	aX = bN
	aY = hn
	aZ = hl
	a0 = P
	goto Z
el:
	nL = m.G11
	if aR == nL {
		goto bG
	}
	nM = m.G12
	if aR == nM {
		goto bG
	}
	nN = m.G5
	if aR != nN {
		goto er
	}
bG:
	nO = m.G11
	h3 = base.B2i32(aR == nO)
	goto a6
er:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if hs <= ht {
		h3 = ht
		goto a6
	}
	hu = hs
	goto em
ek:
	hy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hy {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = hy + 1
es:
	nS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if nS == 0 {
		hz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = hz + 12227
		nT = m.G19
		nU = *(*int32)(unsafe.Add(a, uint32(nT)))
		nV = m.Env.PyErr_Format(m, nU, hz+48262, b+176)
		a = m.M
		j = aQ
		k = 1020
		l = 0
		n = Q
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if hA != 0 {
		goto et
	}
	hB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hB + 50378
	nW = m.G19
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, hB+48262, b+192)
	a = m.M
eu:
	j = aQ
	k = 1021
	l = 0
	n = Q
	goto b
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aS
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nZ
	n0 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[112])))
	if aD == 0 {
		hK = aS
		hL = Q
		goto ew
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hC {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hC + 1
ex:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[113])))
	bO = m.Env.PyObject_VectorcallMethod(m, n2, b+256, int32(-2147483646), aD)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto bH
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bH:
	hF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hF {
		goto bI
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hG
	if hG != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	hH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hH {
		goto bJ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hI
	if hI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bJ:
	if bO != 0 {
		goto ey
	}
	hJ = 0
	hK = hJ
	hL = hJ
ew:
	j = aQ
	k = 1020
	l = hK
	n = hL
	goto b
et:
	aS = Fn7737(m, l1, hA)
	a = m.M
	if aS != 0 {
		goto ev
	}
	goto eu
ey:
	hM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hM {
		goto bK
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hN
	if hN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bK:
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn7474(m, n3)
	a = m.M
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hO
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn7474(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hO
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn7474(m, n5)
	a = m.M
	bl = b + 300
	goto s
dj:
	ob = m.Env.PyThreadState_Get(m)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	od = *(*int32)(unsafe.Add(a, uint32(b)+296))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn7534(m, ob, oc, od, oe)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aT
	j = aT
	k = 1019
	l = aT
	n = aT
	goto b
cZ:
	og = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(og)+84))
	if iQ&67108864 == 0 {
		goto ez
	}
	oh = Fn7517(m, aE, aw)
	a = m.M
	c0 = oh
bL:
	iV = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if c0 == 0 {
		c1 = iV
		goto bM
	}
	da = iV
	goto aW
bM:
	oq = m.G54
	if c1 == 0 {
		G = R
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(oq)))
	if aF == ax {
		goto ay
	}
	or = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(or)+84))
	if iW&67108864 == 0 {
		goto eA
	}
	os = Fn7517(m, aF, ax)
	a = m.M
	c5 = os
bN:
	if c5 == 0 {
		G = R
		goto i
	}
ay:
	i1 = m.G1
	Fn7499(m, i1+58183, R, i1+2191)
	a = m.M
	Fn7500(m, w, b+300, b+296, b+292)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a1 != 0 {
		goto eB
	}
	i2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i2 + 12227
	oA = m.G19
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, i2+48262, b+64)
	a = m.M
	G = 1026
	goto i
bO:
	op = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c1 = op
	goto bM
ez:
	oi = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+84))
	if -1 < oj {
		goto z
	}
	if -1 < iQ {
		goto z
	}
	ok = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if ok&1073741824 == 0 {
		goto z
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ol&64 == 0 {
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+172))
	if cX == 0 {
		goto eC
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if iR < 1 {
		goto bO
	}
	cY = cX + 16
	iS = iR
eD:
	om = *(*int32)(unsafe.Add(a, uint32(cY)))
	if om == aw {
		goto aX
	}
	iT = iS + -1
	if iT == 0 {
		goto bO
	}
	cY = cY + 4
	iS = iT
	goto eD
eE:
	oo = m.G18
	c0 = base.B2i32(aw == oo)
	goto bL
z:
	on = m.Env.PyErr_GivenExceptionMatches(m, aE, aw)
	a = m.M
	c0 = on
	goto bL
eC:
	cZ = aE
eF:
	if cZ == 0 {
		goto eE
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if iU == aw {
		goto aX
	}
	cZ = iU
	goto eF
eA:
	ot = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if -1 < ou {
		goto A
	}
	if -1 < iW {
		goto A
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if ov&1073741824 == 0 {
		goto A
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if ow&64 == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if c2 == 0 {
		goto eG
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if iX < 1 {
		G = R
		goto i
	}
	c3 = c2 + 16
	iY = iX
eH:
	ox = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ox == ax {
		goto ay
	}
	iZ = iY + -1
	if iZ == 0 {
		G = R
		goto i
	}
	c3 = c3 + 4
	iY = iZ
	goto eH
A:
	oz = m.Env.PyErr_GivenExceptionMatches(m, aF, ax)
	a = m.M
	c5 = oz
	goto bN
eG:
	c4 = aF
eI:
	if c4 == 0 {
		goto eJ
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c4)+128))
	if i0 != ax {
		c4 = i0
		goto eI
	}
	goto ay
eJ:
	oy = m.G18
	c5 = base.B2i32(ax == oy)
	goto bN
eB:
	oD = m.G11
	if a1 == oD {
		goto bP
	}
	oE = m.G12
	if a1 == oE {
		goto bP
	}
	oF = m.G5
	if a1 != oF {
		goto eK
	}
bP:
	oG = m.G11
	i4 = base.B2i32(a1 == oG)
eL:
	if i4 == 0 {
		goto da
	}
	oH = m.G5
	i5 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < i5 {
		goto eM
	}
	oI = m.G5
	*(*int32)(unsafe.Add(a, uint32(oI))) = i5 + 1
eM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < i6 {
		goto bQ
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = i7
	if i7 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	i8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < i8 {
		goto bR
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = i9
	if i9 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ja = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ja {
		goto bS
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jb
	if jb != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bS:
	jc = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = Y
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jd
	if bX == jd {
		goto az
	}
	je = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < je {
		goto az
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jf
	if jf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
az:
	if g == 0 {
		goto aA
	}
	jg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jg {
		goto aA
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jh
	if jh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	oJ = m.G5
	if h == 0 {
		r = oJ
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(h)))
	oK = m.G5
	if 1073741823 < ji {
		r = oK
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jj
	oL = m.G5
	if jj != 0 {
		r = oL
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	jk = d
	jl = b
	jm = c
	jn = e
	goto aZ
eK:
	i3 = m.Env.PyObject_IsTrue(m, a1)
	a = m.M
	if 0 <= i3 {
		i4 = i3
		goto eL
	}
	G = 1026
	goto i
}
func Fn9789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bT, l6, b, l7, dq, l8, dr, l9, ma, A, ds, mb, mc, md, me, dt int32
	var du, dv, dw, dx, dy, dz, dA, aQ, mf, mg, mh, dB, dC, dD, bU, cy int32
	var mi, mj, mk, dE, dF, ml, mm, B, dG, dH, dI, dJ, P, mn, mo, bV int32
	var dK, cz, dL, dM, dN, dO, dP, mp, dQ, mq, dR, mr, ms, C, dS, mt int32
	var mu, mv, mw, dT, dU, dV, dW, dX, mx, bW, my, dY, mz, mA, D, dZ int32
	var d0, a4, mB, mC, r, d1, cA, d2, d3, d4, mD, d5, mE, d6, mF, mG int32
	var aA, bX, d7, a5, aR, d8, d9, ea, eb, mH, ec, mI, ed, mJ, mK, ee int32
	var ef, eg, eh, mL, ei, mM, ej, mN, mO, E, ek, el, mP, mQ, bY, bZ int32
	var em, cB, en, eo, ep, eq, er, mR, es, mS, et, mT, mU, Q, cC, mV int32
	var eu, mW, ev, mX, mY, R, mZ, ew, m0, ex, m1, m2, ey, ez, aB, eA int32
	var eB, eC, eD, m3, eE, m4, m5, S, cD, m6, eF, m7, eG, m8, m9, T int32
	var eH, eI, eJ, eK, a6, na, eL, nb, eM, nc, nd, eN, eO, a7, eP, eQ int32
	var eR, eS, eT, eU, eV, c, ne, eW, nf, eX, ng, nh, U, cE, ni, eY int32
	var nj, eZ, nk, nl, V, nm, e0, nn, e1, no, np, e2, e3, e4, e5, e6 int32
	var e7, nq, e8, nr, e9, ns, nt, W, cF, cG, nu, fa, nv, fb, nw, nx int32
	var X, ny, fc, nz, fd, nA, nB, fe, ff, fg, fh, fi, fj, nC, fk, nD int32
	var fl, nE, nF, F, fm, L, nG, nH, nI, nJ, fn, fo, fp, fq, fr, nK int32
	var fs, nL, ft, nM, nN, aC, cH, nO, nP, a8, fu, fv, fw, fx, fy, fz int32
	var cI, nQ, nR, b0, nS, nT, bC, a9, fA, fB, nU, fC, nV, fD, nW, nX int32
	var aD, cJ, cK, nY, nZ, ba, fE, fF, fG, fH, fI, fJ, cL, n0, n1, b1 int32
	var n2, n3, bD, bb, fK, fL, n4, fM, n5, fN, n6, n7, Y, bE, n8, fO int32
	var n9, fP, oa, ob, aE, fQ, fR, oc, od, bc, fS, N, aF, fT, fU, fV int32
	var fW, oe, of, og, oh, fX, fY, aS, fZ, f0, f1, oi, b2, oj, f2, ok int32
	var ol, G, f3, om, on, oo, op, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, cM, oq, gk, Z, or, gl, os, ot, w int32
	var cN, gm, ou, ov, aG, gn, ow, gp, ox, gq, oy, oz, x, gr, gs, gt int32
	var gu, oA, oB, aH, gv, oC, gw, oD, gx, oE, oF, aa, oG, gy, oH, gz int32
	var oI, oJ, aT, gA, gB, oK, gC, oL, gD, oM, oN, ab, gE, oO, gF, oP int32
	var gG, oQ, oR, aI, gH, gI, gJ, gK, oS, gL, oT, gM, oU, oV, ac, gN int32
	var oW, gO, oX, gP, oY, oZ, bd, gQ, gR, o0, o1, cO, cP, gS, gT, gU int32
	var gV, cQ, gW, bF, gX, bG, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var aJ, o2, o3, b3, g8, g9, ha, hb, cR, hc, hd, o4, he, o5, hf, o6 int32
	var o7, H, cS, hg, b4, o8, o9, aU, hh, cT, hi, hj, hk, pa, hl, pb int32
	var hm, pc, pd, ad, pe, hn, pf, ho, pg, ph, hp, hq, hr, hs, aV, ht int32
	var hu, hv, hw, pi, hx, pj, pk, I, b5, hy, b6, pl, pm, aK, hz, cU int32
	var hA, hB, hC, pn, hD, po, hE, pp, pq, ae, pr, hF, ps, hG, pt, pu int32
	var hH, hI, hJ, hK, hL, hM, pv, hN, pw, hO, px, py, o, b7, b8, hP int32
	var pz, hQ, pA, hR, pB, pC, af, be, pD, hS, pE, hT, pF, pG, bf, bH int32
	var hU, hV, pH, pI, b9, hW, hX, hY, hZ, h0, h1, bI, h2, h3, pJ, h4 int32
	var pK, h5, pL, pM, p, ca, h6, pN, h7, pO, h8, pP, pQ, y, h9, pR int32
	var ia, pS, ib, pT, pU, bg, cb, pV, pW, bJ, ic, id, ie, ig, ih, ii int32
	var pX, pY, cc, ij, ik, il, im, in, io, bK, ip, iq, pZ, ir, p0, is int32
	var p1, p2, q, cd, it, p3, iu, p4, iv, p5, p6, ag, p7, iw, p8, ix int32
	var p9, qa, bh, bL, iy, iz, qb, qc, ce, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, s, qd, iL, qe, iM, qf, qg, ah, cf, qh, iN, qi int32
	var iO, qj, qk, aL, iP, iQ, ql, iR, qm, iS, qn, qo, aW, qp, iT, iU int32
	var iV, iW, qq, iX, qr, iY, qs, qt, O, bM, qu, iZ, qv, i0, qw, qx int32
	var ai, qy, i1, qz, i2, qA, qB, aM, i3, i4, qC, i5, qD, i6, qE, qF int32
	var aj, qG, i7, qH, i8, qI, qJ, aX, i9, bi, ja, jb, jc, qK, bj, jd int32
	var je, jf, jg, jh, ji, qL, jj, qM, jk, qN, qO, ak, qP, jl, qQ, jm int32
	var qR, qS, qT, qU, jn, jo, jp, jq, jr, js, jt, ju, cV, cW, cX, aY int32
	var jv, bk, cY, cZ, al, c0, c1, c2, c3, c4, c5, jw, jx, jy, jz, c6 int32
	var jA, jB, jC, jD, jE, jF, jG, jH, c7, c8, jI, jJ, jK, aN, jL, jM int32
	var aZ, bN, aO, jN, jO, jP, cg, ch, ci, cj, bl, c9, da, db, J, K int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, ka, bO, kb, kc, kd, ke, kf, kg, a0, dc, dd, de int32
	var df, dg, bm, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, a1 int32
	var a2, a3, bn, bo, bp, bq, kt, ku, kv, kw, kx, bP, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, kI, br, bs, kJ, kK, kL, aP, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, d, e, t, u, v, f, g, h, i, j, k, l int32
	var n, bt, ck, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, lc, ld, le, lf, lg, lh, li, ax, dh, qV, lj, lk, di, ll, bQ int32
	var lm, dj, ln, ay, az, dk, qW, lo, qX, lp, qY, qZ, z, q0, lq, q1 int32
	var lr, q2, q3, q4, q5, ls, lt, lu, lv, cl, lw, lx, ly, lz, lA, lB int32
	var bu, cm, cn, q6, q7, co, lC, lD, lE, lF, lG, lH, dl, lI, cp, lJ int32
	var lK, lL, lM, lN, lO, cq, lP, lQ, lR, cr, lS, lT, lU, cs, ct, lV int32
	var lW, bR, bS, dm, dn, do, dp, cu, cv, cw, cx, lX, lY, bv, bw, bx int32
	var lZ, by, bz, bA, l2, l3, l4, l5, bB int32
	_ = q7
	bT = 0
	l6 = m.G0
	b = l6 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT
	l7 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[116])))
	l8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if dr == bT {
		goto bG
	}
	l9 = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, l1, dq)
	a = m.M
	A = l9
bH:
	if A != 0 {
		goto bI
	}
	ds = 0
	bv = 1371
	bw = ds
	bx = ds
f:
	lZ = m.G1
	Fn9467(m, lZ+45788, bv, lZ+2593)
	a = m.M
	by = 0
	bz = bw
	bA = bx
V:
	if bz == 0 {
		goto n
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < l2 {
		goto n
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = l3
	if l3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
n:
	if bA == 0 {
		bB = by
		goto g
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < l4 {
		bB = by
		goto g
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = l5
	if l5 != 0 {
		bB = by
		goto g
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	bB = by
g:
	m.G0 = b + 48
	return bB
bG:
	ma = m.Env.PyObject_GetAttr(m, l1, dq)
	a = m.M
	A = ma
	goto bH
bI:
	mb = m.G11
	if A == mb {
		goto W
	}
	mc = m.G12
	if A == mc {
		goto W
	}
	md = m.G5
	if A != md {
		goto bJ
	}
W:
	me = m.G11
	dv = base.B2i32(A == me)
bK:
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	if dv == 0 {
		goto bL
	}
	dy = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < dz {
		bB = dy
		goto g
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = dz + 1
	bB = dA
	goto g
Y:
	lX = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lX {
		bv = cv
		bw = cw
		bx = cx
		goto f
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lY
	if lY != 0 {
		bv = cv
		bw = cw
		bx = cx
		goto f
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bv = cv
	bw = cw
	bx = cx
	goto f
Z:
	if dm == 0 {
		bv = dn
		bw = do
		bx = dp
		goto f
	}
	cu = dm
	cv = dn
	cw = do
	cx = dp
	goto Y
bJ:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dt <= du {
		dv = du
		goto bK
	}
	dm = A
	dn = 1371
	do = 0
	dp = dt
	goto Z
bL:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aQ != 0 {
		goto bM
	}
	mf = m.G1
	mg = m.G6
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	m.Env.PyErr_SetString(m, mh, mf+36336)
	a = m.M
	br = 0
	bs = 1374
h:
	kJ = br
	kK = bs
	kL = 0
bN:
	aP = 0
	kM = kJ
	kN = aP
	kO = kK
	kP = aP
	kQ = kL
	kR = aP
	kS = aP
	kT = aP
	kU = aP
	kV = aP
	kW = aP
bO:
	kX = 0
	d = kM
	e = kN
	t = kO
	u = kX
	v = kX
	f = kP
	g = kQ
	h = kR
	i = kS
	j = kT
	k = kU
	l = kV
	n = kW
a:
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	if e == ck {
		goto o
	}
	kY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kY {
		goto o
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kZ
	if kZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k0 {
		goto p
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k1
	if k1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k2 {
		goto q
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k3
	if k3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k4 {
		goto r
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k5
	if k5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k6 {
		goto s
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = k7
	if k7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k8 {
		goto t
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = k9
	if k9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	la = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < la {
		goto u
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lb
	if lb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	lc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lc {
		goto v
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ld
	if ld != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	le = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < le {
		goto w
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lf
	if lf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	lg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lg {
		goto x
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lh
	if lh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	li = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(li)))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(li))) = dh
	if ax == dh {
		goto bP
	}
	qV = m.G5
	if ax != qV {
		goto bQ
	}
bP:
	if ax == 0 {
		goto y
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lj {
		goto y
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lk
	if lk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
y:
	ln = 0
	ay = ln
	az = ln
	dk = dh
bR:
	Fn9468(m, bt, b+44, b+40, b+36)
	a = m.M
	qW = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[119])))
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if lp == 0 {
		goto bS
	}
	qY = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, l1, lo)
	a = m.M
	z = qY
bT:
	if z == 0 {
		goto aa
	}
	q0 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[120])))
	q1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(q1)+76))
	if lr == 0 {
		goto bU
	}
	q2 = m.G12
	q3 = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, z, lq, q2)
	a = m.M
	ls = q3
bV:
	if ls < 0 {
		goto aa
	}
	lt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lt {
		goto ab
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lu
	if lu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	lv = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	cl = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = dk
	if cl == 0 {
		goto z
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lw {
		goto z
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lx
	if lx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ly {
		goto A
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lz
	if lz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	lA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lA {
		goto B
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lB
	if lB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cn == 0 {
		goto ac
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if q6 == bu {
		goto ac
	}
	q7 = m.Env.PyException_SetTraceback(m, cn, bu)
	a = m.M
ac:
	co = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	*(*int32)(unsafe.Add(a, uint32(bt)+88)) = cn
	if co == 0 {
		goto C
	}
	lC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lC {
		goto C
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lD
	if lD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
C:
	if cm == 0 {
		goto D
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lE {
		goto D
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lF
	if lF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
D:
	if bu == 0 {
		goto E
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lG {
		goto E
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lH
	if lH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
E:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	bR = dl
	bS = t
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dm = bR
	dn = bS
	do = u
	dp = v
	goto Z
bM:
	dB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dC = b + 4
	dD = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[117])))
	cy = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[118])))
	if cy != mi {
		goto bX
	}
	dE = 24
bY:
	dF = *(*int32)(unsafe.Add(a, uint32(bU+dE)))
	if dF == 0 {
		goto ad
	}
	ml = m.T0[dF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, dC, -2147483646, 0)
	a = m.M
	B = ml
bZ:
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto ae
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ae:
	dI = 1374
	if B != 0 {
		goto b0
	}
	br = 0
	bs = dI
	goto h
ad:
	mm = m.Env.PyObject_VectorcallDict(m, bU, dC, int32(-2147483646), int32(0))
	a = m.M
	B = mm
	goto bZ
bX:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+85)))
	if mj&8 == 0 {
		goto ad
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cy)+28))
	dE = mk
	goto bY
b0:
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ + 1
b1:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bV = m.Env.PyObject_VectorcallMethod(m, mo, b, int32(-2147483647), P)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dK {
		goto F
	}
	cz = dK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		dM = cz
		goto b2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL
b2:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if bV == 0 {
		br = P
		bs = dI
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
af:
	mp = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[122])))
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if dR == 0 {
		goto b3
	}
	mr = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l1, dQ)
	a = m.M
	C = mr
b4:
	dS = 1376
	if C == 0 {
		br = P
		bs = dS
		goto h
	}
	mt = m.G11
	if C == mt {
		goto ag
	}
	mu = m.G12
	if C == mu {
		goto ag
	}
	mv = m.G5
	if C != mv {
		goto b5
	}
ag:
	mw = m.G11
	dV = base.B2i32(C == mw)
b6:
	dW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dW {
		goto ah
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	mx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if dV == 0 {
		goto b7
	}
	my = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[122])))
	if bW == 0 {
		goto b8
	}
	mz = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, l1, dY)
	a = m.M
	D = mz
b9:
	dZ = 1377
	if D == 0 {
		br = P
		bs = dZ
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d0 + 1
ca:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	r = m.Env.PyObject_VectorcallMethod(m, mC, b, int32(-2147483647), a4)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto G
	}
	cA = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		d3 = cA
		goto cb
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto G
	}
	d3 = d2
cb:
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4
	if d4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if r != 0 {
		goto cc
	}
	kJ = 0
	kK = dZ
	kL = a4
	goto bN
b3:
	ms = m.Env.PyObject_GetAttr(m, l1, dQ)
	a = m.M
	C = ms
	goto b4
c:
	kI = 0
	d = am
	e = kI
	t = an
	u = ao
	v = kI
	f = ap
	g = aq
	h = ar
	i = as
	j = at
	k = au
	l = av
	n = aw
	goto a
ai:
	am = ky
	an = kz
	ao = kA
	ap = kB
	aq = kC
	ar = 0
	as = kD
	at = kE
	au = kF
	av = kG
	aw = kH
	goto c
aj:
	bP = 0
	ky = kt
	kz = ku
	kA = kv
	kB = bP
	kC = kw
	kD = kx
	kE = bP
	kF = bP
	kG = bP
	kH = bP
	goto ai
e:
	kt = bn
	ku = bo
	kv = bp
	kw = bq
	kx = 0
	goto aj
d:
	bn = 0
	bo = a1
	bp = a2
	bq = a3
	goto e
ak:
	ks = 0
	d = kh
	e = ki
	t = kj
	u = kk
	v = ks
	f = kl
	g = km
	h = ks
	i = kn
	j = ko
	k = kp
	l = kq
	n = kr
	goto a
H:
	bm = 0
	kh = dc
	ki = dd
	kj = de
	kk = df
	kl = bm
	km = dg
	kn = bm
	ko = bm
	kp = bm
	kq = bm
	kr = bm
	goto ak
al:
	dc = 0
	dd = aA
	de = bX
	df = r
	dg = a4
	goto H
am:
	a0 = 0
	d = kb
	e = kc
	t = kd
	u = ke
	v = a0
	f = a0
	g = kf
	h = kg
	i = a0
	j = a0
	k = a0
	l = a0
	n = a0
	goto a
an:
	bO = 0
	ky = j6
	kz = j7
	kA = j8
	kB = j9
	kC = ka
	kD = bO
	kE = bO
	kF = bO
	kG = bO
	kH = bO
	goto ai
ao:
	j6 = 0
	j7 = j3
	j8 = r
	j9 = j4
	ka = j5
	goto an
ap:
	j2 = 0
	bn = j2
	bo = j0
	bp = j1
	bq = j2
	goto e
aq:
	kM = jQ
	kN = jR
	kO = jS
	kP = jT
	kQ = jU
	kR = 0
	kS = jV
	kT = jW
	kU = jX
	kV = jY
	kW = jZ
	goto bO
i:
	ne = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[124])))
	nf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if eX == 0 {
		goto cd
	}
	ng = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, l1, eW)
	a = m.M
	U = ng
ce:
	cE = 1383
	if U == 0 {
		J = P
		K = cE
		goto b
	}
	ni = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[125])))
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if eZ == 0 {
		goto cf
	}
	nk = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, l1, eY)
	a = m.M
	V = nk
cg:
	if V == 0 {
		c9 = P
		da = cE
		db = U
		goto I
	}
	nm = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[126])))
	nn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(nn)+76))
	if e1 == 0 {
		goto ch
	}
	no = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, V, e0, U)
	a = m.M
	e2 = no
ci:
	e3 = 0
	if e2 < e3 {
		cg = e3
		ch = V
		ci = cE
		cj = U
		goto m
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e4 {
		goto ar
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e5
	if e5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	e6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e6 {
		goto as
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e7
	if e7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	nq = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[127])))
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if e9 == 0 {
		goto cj
	}
	ns = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, l1, e8)
	a = m.M
	W = ns
ck:
	cF = 1384
	cG = 0
	if W == cG {
		J = cG
		K = cF
		goto b
	}
	nu = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[125])))
	nv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if fb == 0 {
		goto cl
	}
	nw = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, l1, fa)
	a = m.M
	X = nw
cm:
	if X == 0 {
		jN = cG
		jO = W
		jP = cF
		goto at
	}
	ny = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[128])))
	nz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(nz)+76))
	if fd == 0 {
		goto cn
	}
	nA = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, X, fc, W)
	a = m.M
	fe = nA
co:
	ff = 0
	if fe < ff {
		cg = ff
		ch = W
		ci = cF
		cj = X
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fg {
		goto au
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fh
	if fh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	fi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fi {
		goto av
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fj
	if fj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	nC = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[129])))
	nD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if fl == 0 {
		goto cp
	}
	nE = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, l1, fk)
	a = m.M
	F = nE
cq:
	fm = 1386
	L = 0
	if F == L {
		bN = fm
		goto j
	}
	nG = m.G11
	if F == nG {
		goto aw
	}
	nH = m.G12
	if F == nH {
		goto aw
	}
	nI = m.G5
	if F != nI {
		goto cr
	}
aw:
	nJ = m.G11
	fp = base.B2i32(F == nJ)
cs:
	fq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fq {
		goto ax
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fr
	if fr != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	if fp != 0 {
		goto ay
	}
	nK = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[127])))
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if ft == 0 {
		goto ct
	}
	nM = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, l1, fs)
	a = m.M
	aC = nM
cu:
	cH = 1387
	if aC == 0 {
		bN = cH
		goto j
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[130])))
	a8 = Fn9465(m, nP)
	a = m.M
	if a8 == 0 {
		jL = cH
		jM = aC
		goto az
	}
	fu = 0
	fv = Fn9677(m, aC, a8)
	a = m.M
	if fv < fu {
		cg = fu
		ch = a8
		ci = cH
		cj = aC
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	fy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fy {
		goto aB
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fz
	if fz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aB:
	if fv == 0 {
		goto cv
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nR
	b0 = 1388
	nS = m.G6
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bC = Fn9476(m, nT, b+4, -2147483647)
	a = m.M
	if bC == cI {
		J = cI
		K = b0
		goto b
	}
	a9 = 0
	Fn9517(m, bC, a9, a9, a9)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fA {
		J = a9
		K = b0
		goto b
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fB
	if fB != 0 {
		J = a9
		K = b0
		goto b
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bn = a9
	bo = b0
	bp = c
	bq = 0
	goto e
aC:
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	c = eU
	goto i
cw:
	na = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[132])))
	nb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if eM == 0 {
		goto cx
	}
	nc = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, T, eL, S)
	a = m.M
	eN = nc
cy:
	eO = 0
	if eO <= eN {
		goto cz
	}
	a7 = 0
	jQ = a7
	jR = S
	jS = cD
	jT = T
	jU = eO
	jV = a7
	jW = a7
	jX = a7
	jY = a7
	jZ = a7
	goto aq
aD:
	a6 = 0
	jQ = eH
	jR = eI
	jS = eJ
	jT = a6
	jU = eK
	jV = a6
	jW = a6
	jX = a6
	jY = a6
	jZ = a6
	goto aq
b5:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if dT <= dU {
		dV = dU
		goto b6
	}
	eH = 0
	eI = C
	eJ = dS
	eK = dT
	goto aD
b7:
	m3 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[127])))
	if bW == 0 {
		goto cA
	}
	m4 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, l1, eE)
	a = m.M
	S = m4
cB:
	cD = 1382
	if S == 0 {
		br = P
		bs = cD
		goto h
	}
	m6 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[125])))
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if eG == 0 {
		goto cC
	}
	m8 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l1, eF)
	a = m.M
	T = m8
cD:
	if T != 0 {
		goto cw
	}
	eH = P
	eI = S
	eJ = cD
	eK = 0
	goto aD
b8:
	mA = m.Env.PyObject_GetAttr(m, l1, dY)
	a = m.M
	D = mA
	goto b9
cc:
	mD = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[133])))
	mE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if d6 == 0 {
		goto cE
	}
	mF = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, l1, d5)
	a = m.M
	aA = mF
cF:
	bX = 1378
	if aA == 0 {
		a1 = bX
		a2 = r
		a3 = a4
		goto d
	}
	d7 = m.Env.PyObject_Size(m, r)
	a = m.M
	if d7 == -1 {
		goto al
	}
	a5 = m.Env.PyLong_FromSsize_t(m, d7)
	a = m.M
	if a5 == 0 {
		goto al
	}
	aR = Fn9787(m, aA, a5)
	a = m.M
	if aR != 0 {
		goto cG
	}
	kb = 0
	kc = aA
	kd = bX
	ke = r
	kf = a4
	kg = a5
	goto am
cE:
	mG = m.Env.PyObject_GetAttr(m, l1, d5)
	a = m.M
	aA = mG
	goto cF
cG:
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		goto aE
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d9
	if d9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	ea = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ea {
		goto aF
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eb
	if eb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aF:
	mH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[133])))
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(mI)+76))
	if ed == 0 {
		goto cH
	}
	mJ = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, l1, ec, aR)
	a = m.M
	ee = mJ
cI:
	ef = 0
	if ee < ef {
		j3 = bX
		j4 = aR
		j5 = ef
		goto ao
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aG:
	mL = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[134])))
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if ej == 0 {
		goto cJ
	}
	mN = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, l1, ei)
	a = m.M
	E = mN
cK:
	ek = 1379
	if E == 0 {
		j0 = ek
		j1 = r
		goto ap
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = el + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bY = 0
	bZ = m.Env.PyObject_VectorcallMethod(m, mQ, b, int32(-2147483646), bY)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto J
	}
	cB = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		eo = cB
		goto cM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto J
	}
	eo = en
cM:
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bZ == 0 {
		a1 = ek
		a2 = r
		a3 = bY
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eq {
		goto aH
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = er
	if er != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aH:
	mR = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[133])))
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if et == 0 {
		goto cN
	}
	mT = m.T0[et].(func(*base.Module, int32, int32) int32)(m, l1, es)
	a = m.M
	Q = mT
cO:
	cC = 1380
	if Q == 0 {
		a1 = cC
		a2 = r
		a3 = bY
		goto d
	}
	mV = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[125])))
	mW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if ev == 0 {
		goto cP
	}
	mX = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l1, eu)
	a = m.M
	R = mX
cQ:
	if R == 0 {
		j3 = cC
		j4 = Q
		j5 = bY
		goto ao
	}
	mZ = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[132])))
	m0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(m0)+76))
	if ex == 0 {
		goto cR
	}
	m1 = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, R, ew, Q)
	a = m.M
	ey = m1
cS:
	ez = 0
	if ez <= ey {
		goto cT
	}
	aB = 0
	d = aB
	e = R
	t = cC
	u = r
	v = aB
	f = Q
	g = ez
	h = aB
	i = aB
	j = aB
	k = aB
	l = aB
	n = aB
	goto a
cH:
	mK = m.Env.PyObject_SetAttr(m, l1, ec, aR)
	a = m.M
	ee = mK
	goto cI
cJ:
	mO = m.Env.PyObject_GetAttr(m, l1, ei)
	a = m.M
	E = mO
	goto cK
cN:
	mU = m.Env.PyObject_GetAttr(m, l1, es)
	a = m.M
	Q = mU
	goto cO
cP:
	mY = m.Env.PyObject_GetAttr(m, l1, eu)
	a = m.M
	R = mY
	goto cQ
cR:
	m2 = m.Env.PyObject_SetAttr(m, R, ew, Q)
	a = m.M
	ey = m2
	goto cS
cT:
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		c = r
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD == 0 {
		eU = r
		eV = R
		goto aC
	}
	c = r
	goto i
cA:
	m5 = m.Env.PyObject_GetAttr(m, l1, eE)
	a = m.M
	S = m5
	goto cB
cC:
	m9 = m.Env.PyObject_GetAttr(m, l1, eF)
	a = m.M
	T = m9
	goto cD
cx:
	nd = m.Env.PyObject_SetAttr(m, T, eL, S)
	a = m.M
	eN = nd
	goto cy
cz:
	eP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eP {
		goto aJ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ
	if eQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		c = 0
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	eT = 0
	if eS != 0 {
		c = eT
		goto i
	}
	eU = eT
	eV = T
	goto aC
cd:
	nh = m.Env.PyObject_GetAttr(m, l1, eW)
	a = m.M
	U = nh
	goto ce
b:
	bn = J
	bo = K
	bp = c
	bq = 0
	goto e
cf:
	nl = m.Env.PyObject_GetAttr(m, l1, eY)
	a = m.M
	V = nl
	goto cg
I:
	j6 = c9
	j7 = da
	j8 = c
	j9 = db
	ka = 0
	goto an
ch:
	np = m.Env.PyObject_SetAttr(m, V, e0, U)
	a = m.M
	e2 = np
	goto ci
m:
	bl = 0
	kh = cg
	ki = ch
	kj = ci
	kk = c
	kl = cj
	km = bl
	kn = bl
	ko = bl
	kp = bl
	kq = bl
	kr = bl
	goto ak
cj:
	nt = m.Env.PyObject_GetAttr(m, l1, e8)
	a = m.M
	W = nt
	goto ck
cl:
	nx = m.Env.PyObject_GetAttr(m, l1, fa)
	a = m.M
	X = nx
	goto cm
at:
	dc = jN
	dd = jO
	de = jP
	df = c
	dg = 0
	goto H
cn:
	nB = m.Env.PyObject_SetAttr(m, X, fc, W)
	a = m.M
	fe = nB
	goto co
cp:
	nF = m.Env.PyObject_GetAttr(m, l1, fk)
	a = m.M
	F = nF
	goto cq
j:
	aO = 0
	am = aO
	an = bN
	ao = c
	ap = aO
	aq = aO
	ar = L
	as = aO
	at = aO
	au = aO
	av = aO
	aw = aO
	goto c
cr:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fo < fn {
		c9 = fn
		da = fm
		db = F
		goto I
	}
	fp = fo
	goto cs
az:
	aZ = 0
	am = aZ
	an = jL
	ao = c
	ap = jM
	aq = aZ
	ar = L
	as = aZ
	at = aZ
	au = aZ
	av = aZ
	aw = aZ
	goto c
ay:
	n4 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[125])))
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if fN == 0 {
		goto cU
	}
	n6 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, l1, fM)
	a = m.M
	Y = n6
cV:
	bE = 1393
	if Y == 0 {
		bN = bE
		goto j
	}
	n8 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[136])))
	n9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if fP == 0 {
		goto cW
	}
	oa = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, Y, fO)
	a = m.M
	aE = oa
cX:
	if aE == 0 {
		jL = bE
		jM = Y
		goto az
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[137])))
	bc = Fn9465(m, od)
	a = m.M
	if bc != 0 {
		goto cY
	}
	fS = 0
	kb = fS
	kc = aE
	kd = bE
	ke = c
	kf = fS
	kg = L
	goto am
ct:
	nN = m.Env.PyObject_GetAttr(m, l1, fs)
	a = m.M
	aC = nN
	goto cu
cv:
	nU = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[133])))
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(nV)+72))
	if fD == 0 {
		goto cZ
	}
	nW = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, l1, fC)
	a = m.M
	aD = nW
c0:
	cJ = 1389
	cK = 0
	if aD == cK {
		J = cK
		K = cJ
		goto b
	}
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[130])))
	ba = Fn9465(m, nZ)
	a = m.M
	if ba == 0 {
		jN = cK
		jO = aD
		jP = cJ
		goto at
	}
	fE = 0
	fF = Fn9677(m, aD, ba)
	a = m.M
	if fF < fE {
		cg = fE
		ch = aD
		ci = cJ
		cj = ba
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fG {
		goto aL
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fH
	if fH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	fI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fI {
		goto aM
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fJ
	if fJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aM:
	if fF == 0 {
		goto ay
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n1
	b1 = 1390
	n2 = m.G6
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	bD = Fn9476(m, n3, b+4, -2147483647)
	a = m.M
	if bD == cL {
		J = cL
		K = b1
		goto b
	}
	bb = 0
	Fn9517(m, bD, bb, bb, bb)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fK {
		J = bb
		K = b1
		goto b
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fL
	if fL != 0 {
		J = bb
		K = b1
		goto b
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	bn = bb
	bo = b1
	bp = c
	bq = 0
	goto e
cZ:
	nX = m.Env.PyObject_GetAttr(m, l1, fC)
	a = m.M
	aD = nX
	goto c0
cU:
	n7 = m.Env.PyObject_GetAttr(m, l1, fM)
	a = m.M
	Y = n7
	goto cV
cW:
	ob = m.Env.PyObject_GetAttr(m, Y, fO)
	a = m.M
	aE = ob
	goto cX
cY:
	N = Fn9710(m, aE, bc)
	a = m.M
	if N == 0 {
		aF = 0
		d = aF
		e = aE
		t = bE
		u = c
		v = aF
		f = bc
		g = aF
		h = L
		i = aF
		j = aF
		k = aF
		l = aF
		n = aF
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	fV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fV {
		goto aO
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aO:
	oe = m.G11
	if N == oe {
		goto aP
	}
	of = m.G12
	if N == of {
		goto aP
	}
	og = m.G5
	if N != og {
		goto c1
	}
aP:
	oh = m.G11
	fZ = base.B2i32(N == oh)
c2:
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto aQ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if fZ == 0 {
		goto c3
	}
	oj = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[129])))
	if b2 == 0 {
		goto c4
	}
	ok = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, l1, f2)
	a = m.M
	G = ok
c5:
	f3 = 1395
	if G == 0 {
		bN = f3
		goto j
	}
	om = m.G11
	if G == om {
		goto aR
	}
	on = m.G12
	if G == on {
		goto aR
	}
	oo = m.G5
	if G != oo {
		goto c6
	}
aR:
	op = m.G11
	f6 = base.B2i32(G == op)
c7:
	f7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f7 {
		goto aS
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f8
	if f8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	if f6 == 0 {
		goto c8
	}
	f9 = m.G1
	ga = f9 + 837288
	gb = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[139])))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	if gc < 1073741824 {
		gh = ga
		gi = gb
		gj = gc
		goto aT
	}
	cM = ga
aU:
	oq = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[134])))
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	or = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gl == 0 {
		goto c9
	}
	os = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l1, gk)
	a = m.M
	w = os
da:
	cN = 1396
	if w == 0 {
		c7 = cN
		c8 = Z
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gm + 1
db:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[140])))
	aG = Fn9465(m, ov)
	a = m.M
	if aG != 0 {
		goto dc
	}
	gn = 0
	gr = gn
	gs = gn
dd:
	c3 = gr
	c4 = gs
	c5 = 0
aV:
	jw = c3
	jx = c4
	jy = c5
	jz = 0
de:
	c6 = 0
	jA = jw
	jB = jx
	jC = L
	jD = jy
	jE = jz
	jF = c6
	jG = c6
	jH = c6
df:
	d = jA
	e = w
	t = cN
	u = c
	v = Z
	f = w
	g = jB
	h = jC
	i = jD
	j = jE
	k = jF
	l = jG
	n = jH
	goto a
c1:
	fX = 0
	fY = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if fX <= fY {
		fZ = fY
		goto c2
	}
	aS = 0
	am = fX
	an = bE
	ao = c
	ap = aS
	aq = aS
	ar = N
	as = aS
	at = aS
	au = aS
	av = aS
	aw = aS
	goto c
aW:
	aN = 0
	d = jI
	e = aN
	t = jJ
	u = c
	v = jK
	f = aN
	g = aN
	h = L
	i = aN
	j = aN
	k = aN
	l = aN
	n = aN
	goto a
K:
	jI = 0
	jJ = c7
	jK = c8
	goto aW
L:
	d = c0
	e = w
	t = 1397
	u = c
	v = Z
	f = w
	g = aH
	h = L
	i = x
	j = c1
	k = aT
	l = c2
	n = 0
	goto a
M:
	al = 0
	d = cY
	e = al
	t = cZ
	u = c
	v = Z
	f = al
	g = al
	h = al
	i = al
	j = al
	k = al
	l = al
	n = al
	goto a
aX:
	bk = 0
	am = jv
	an = ca
	ao = c
	ap = bk
	aq = bk
	ar = p
	as = p
	at = bk
	au = bk
	av = bk
	aw = bk
	goto c
k:
	qd = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[119])))
	qe = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(qe)+72))
	if iM == 0 {
		goto dg
	}
	qf = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, l1, iL)
	a = m.M
	ah = qf
dh:
	cf = 1410
	if ah == 0 {
		c7 = cf
		c8 = s
		goto K
	}
	qh = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[141])))
	qi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if iO == 0 {
		goto di
	}
	qj = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, ah, iN)
	a = m.M
	aL = qj
dj:
	if aL == 0 {
		jt = ah
		ju = cf
		goto aY
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iP {
		goto aZ
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iQ
	if iQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	ql = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[125])))
	qm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(qm)+72))
	if iS == 0 {
		goto dk
	}
	qn = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, l1, iR)
	a = m.M
	aW = qn
dl:
	if aW == 0 {
		jI = aL
		jJ = cf
		jK = s
		goto aW
	}
	qp = Fn9692(m, aL, aW)
	a = m.M
	if qp == -1 {
		cV = aL
		cW = aW
		cX = cf
		goto N
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iT {
		goto a0
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iU
	if iU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a0:
	iV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iV {
		goto a1
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iW
	if iW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a1:
	qq = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[125])))
	qr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if iY == 0 {
		goto dm
	}
	qs = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, l1, iX)
	a = m.M
	O = qs
dn:
	bM = 1411
	if O == 0 {
		c7 = bM
		c8 = s
		goto K
	}
	qu = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[119])))
	qv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if i0 == 0 {
		goto do
	}
	qw = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, l1, iZ)
	a = m.M
	ai = qw
dp:
	if ai == 0 {
		jt = O
		ju = bM
		goto aY
	}
	qy = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[142])))
	qz = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if i2 == 0 {
		goto dq
	}
	qA = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, ai, i1)
	a = m.M
	aM = qA
dr:
	if aM == 0 {
		cV = ai
		cW = O
		cX = bM
		goto N
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i3 {
		goto a2
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i4
	if i4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a2:
	qC = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[125])))
	qD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(qD)+72))
	if i6 == 0 {
		goto ds
	}
	qE = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, l1, i5)
	a = m.M
	aj = qE
dt:
	if aj != 0 {
		goto du
	}
	i9 = 0
dv:
	bi = 0
	d = i9
	e = O
	t = bM
	u = c
	v = s
	f = bi
	g = bi
	h = L
	i = bi
	j = bi
	k = bi
	l = bi
	n = aM
	goto a
a3:
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	s = iK
	goto k
c3:
	pi = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[134])))
	if b2 == 0 {
		goto dw
	}
	pj = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, l1, hx)
	a = m.M
	I = pj
dx:
	b5 = 1404
	if I == 0 {
		bN = b5
		goto j
	}
	hy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hy {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hy + 1
dy:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	aK = m.Env.PyObject_VectorcallMethod(m, pm, b, int32(-2147483647), b6)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hz {
		goto O
	}
	cU = hz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		hB = cU
		goto dz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hA {
		goto O
	}
	hB = hA
dz:
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hC
	if hC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if aK == 0 {
		a1 = b5
		a2 = c
		a3 = b6
		goto d
	}
	pn = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[119])))
	po = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if hE == 0 {
		goto dA
	}
	pp = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, l1, hD)
	a = m.M
	ae = pp
dB:
	if ae == 0 {
		bn = aK
		bo = b5
		bp = c
		bq = b6
		goto e
	}
	pr = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[144])))
	ps = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(ps)+76))
	if hG == 0 {
		goto dC
	}
	pt = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, ae, hF, aK)
	a = m.M
	hH = pt
dD:
	hI = 0
	if hH < hI {
		dc = aK
		dd = ae
		de = b5
		df = c
		dg = hI
		goto H
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hJ {
		goto a4
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hK
	if hK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a4:
	hL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hL {
		goto a5
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM
	if hM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a5:
	pv = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[134])))
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if hO == 0 {
		goto dE
	}
	px = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, l1, hN)
	a = m.M
	o = px
dF:
	b7 = 1405
	b8 = 0
	if o == b8 {
		a1 = b7
		a2 = c
		a3 = b8
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hP {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = hP + 1
dG:
	pz = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[125])))
	pA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if hR == 0 {
		goto dH
	}
	pB = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l1, hQ)
	a = m.M
	af = pB
dI:
	if af != 0 {
		goto dJ
	}
	be = 0
	am = o
	an = b7
	ao = c
	ap = be
	aq = b8
	ar = o
	as = be
	at = be
	au = be
	av = be
	aw = be
	goto c
c4:
	ol = m.Env.PyObject_GetAttr(m, l1, f2)
	a = m.M
	G = ol
	goto c5
c6:
	f4 = 0
	f5 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if f5 < f4 {
		c9 = f4
		da = f3
		db = G
		goto I
	}
	f6 = f5
	goto c7
aT:
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj + 1
	cM = gh
	goto aU
c8:
	gd = m.G1
	ge = gd + 837284
	gf = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[145])))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < gg {
		cM = ge
		goto aU
	}
	gh = ge
	gi = gf
	gj = gg
	goto aT
c9:
	ot = m.Env.PyObject_GetAttr(m, l1, gk)
	a = m.M
	w = ot
	goto da
dK:
	gt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gt {
		goto a6
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gu
	if gu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a6:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[146])))
	aH = Fn9465(m, oB)
	a = m.M
	if aH != 0 {
		goto dL
	}
	gv = 0
	c3 = gv
	c4 = gv
	c5 = x
	goto aV
dc:
	ow = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[147])))
	ox = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if gq == 0 {
		goto dM
	}
	oy = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aG, gp)
	a = m.M
	x = oy
dN:
	if x != 0 {
		goto dK
	}
	gr = 0
	gs = aG
	goto dd
dM:
	oz = m.Env.PyObject_GetAttr(m, aG, gp)
	a = m.M
	x = oz
	goto dN
dL:
	oC = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[125])))
	oD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if gx == 0 {
		goto dO
	}
	oE = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, l1, gw)
	a = m.M
	aa = oE
dP:
	if aa != 0 {
		goto dQ
	}
	c3 = 0
	c4 = aH
	c5 = x
	goto aV
dO:
	oF = m.Env.PyObject_GetAttr(m, l1, gw)
	a = m.M
	aa = oF
	goto dP
dQ:
	oG = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[126])))
	oH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if gz == 0 {
		goto dR
	}
	oI = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aa, gy)
	a = m.M
	aT = oI
dS:
	if aT != 0 {
		goto dT
	}
	jw = 0
	jx = aH
	jy = x
	jz = aa
	goto de
dR:
	oJ = m.Env.PyObject_GetAttr(m, aa, gy)
	a = m.M
	aT = oJ
	goto dS
dT:
	gA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gA {
		goto a7
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gB
	if gB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a7:
	oK = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[125])))
	oL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if gD == 0 {
		goto dU
	}
	oM = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, l1, gC)
	a = m.M
	ab = oM
dV:
	if ab != 0 {
		goto dW
	}
	gE = 0
	gH = gE
	gI = gE
dX:
	c0 = gH
	c1 = gI
	c2 = 0
	goto L
dU:
	oN = m.Env.PyObject_GetAttr(m, l1, gC)
	a = m.M
	ab = oN
	goto dV
dY:
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gJ {
		goto a8
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gK
	if gK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a8:
	oS = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[125])))
	oT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if gM == 0 {
		goto dZ
	}
	oU = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, l1, gL)
	a = m.M
	ac = oU
d0:
	if ac != 0 {
		goto d1
	}
	gN = 0
	c0 = gN
	c1 = gN
	c2 = aI
	goto L
dW:
	oO = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[132])))
	oP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(oP)+72))
	if gG == 0 {
		goto d2
	}
	oQ = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, ab, gF)
	a = m.M
	aI = oQ
d3:
	if aI != 0 {
		goto dY
	}
	gH = 0
	gI = ab
	goto dX
d2:
	oR = m.Env.PyObject_GetAttr(m, ab, gF)
	a = m.M
	aI = oR
	goto d3
dZ:
	oV = m.Env.PyObject_GetAttr(m, l1, gL)
	a = m.M
	ac = oV
	goto d0
d1:
	oW = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[128])))
	oX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if gP == 0 {
		goto d4
	}
	oY = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, ac, gO)
	a = m.M
	bd = oY
d5:
	if bd != 0 {
		goto d6
	}
	c0 = 0
	c1 = ac
	c2 = aI
	goto L
d4:
	oZ = m.Env.PyObject_GetAttr(m, ac, gO)
	a = m.M
	bd = oZ
	goto d5
d6:
	gQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gQ {
		goto a9
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gR
	if gR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	o0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	o1 = m.G28
	if o0 == o1 {
		goto d7
	}
	cQ = 0
	gW = b | 4
	bF = x
	gX = -2147483643
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	bG = Fn9476(m, bF, gW, gX)
	a = m.M
	Fn9445(m, cQ)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gY {
		goto ba
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gZ
	if gZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ba:
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g0 {
		goto bb
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g1
	if g1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bb:
	g2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g2 {
		goto bc
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g3
	if g3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bc:
	g4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g4 {
		goto bd
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g5
	if g5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bd:
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g6 {
		goto be
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g7
	if g7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
be:
	if bG != 0 {
		goto d9
	}
	aJ = 0
	jA = aJ
	jB = aJ
	jC = aJ
	jD = aJ
	jE = aJ
	jF = aJ
	jG = aJ
	jH = aJ
	goto df
d7:
	cO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gS {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gS + 1
ea:
	gT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gT {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gT + 1
eb:
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gU {
		goto bf
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gV
	if gV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	cQ = cP
	gW = b
	bF = cO
	gX = 6
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	b3 = m.Env.PyObject_VectorcallMethod(m, o3, b, int32(-2147483646), int32(0))
	a = m.M
	Fn9445(m, w)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g8 {
		goto bg
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g9
	if g9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bg:
	ha = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ha {
		goto bh
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bh:
	cR = 0
	if b3 == cR {
		cY = cR
		cZ = cN
		goto M
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hc {
		goto bi
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hd
	if hd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bi:
	o4 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[134])))
	o5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if hf == 0 {
		goto ec
	}
	o6 = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l1, he)
	a = m.M
	H = o6
ed:
	cS = 1398
	if H == 0 {
		cY = cR
		cZ = cS
		goto M
	}
	hg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hg {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hg + 1
ee:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aU = m.Env.PyObject_VectorcallMethod(m, o9, b, int32(-2147483647), b4)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hh {
		goto P
	}
	cT = hh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cT
	if cT != 0 {
		hj = cT
		goto ef
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hi {
		goto P
	}
	hj = hi
ef:
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hk
	if hk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	if aU == 0 {
		cY = b4
		cZ = cS
		goto M
	}
	pa = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[119])))
	pb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if hm == 0 {
		goto eg
	}
	pc = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, l1, hl)
	a = m.M
	ad = pc
eh:
	if ad != 0 {
		goto ei
	}
	hr = b4
	hs = 0
ej:
	aV = 0
	d = hr
	e = aV
	t = cS
	u = c
	v = Z
	f = aV
	g = hs
	h = aU
	i = aV
	j = aV
	k = aV
	l = aV
	n = aV
	goto a
ec:
	o7 = m.Env.PyObject_GetAttr(m, l1, he)
	a = m.M
	H = o7
	goto ed
eg:
	pd = m.Env.PyObject_GetAttr(m, l1, hl)
	a = m.M
	ad = pd
	goto eh
ek:
	ht = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ht {
		goto bj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hu
	if hu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bj:
	hv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hv {
		s = Z
		goto k
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hw
	if hw == 0 {
		iJ = ad
		iK = Z
		goto a3
	}
	s = Z
	goto k
ei:
	pe = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[144])))
	pf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(pf)+76))
	if ho == 0 {
		goto el
	}
	pg = m.T0[ho].(func(*base.Module, int32, int32, int32) int32)(m, ad, hn, aU)
	a = m.M
	hp = pg
em:
	hq = 0
	if hq <= hp {
		goto ek
	}
	hr = ad
	hs = hq
	goto ej
el:
	ph = m.Env.PyObject_SetAttr(m, ad, hn, aU)
	a = m.M
	hp = ph
	goto em
dw:
	pk = m.Env.PyObject_GetAttr(m, l1, hx)
	a = m.M
	I = pk
	goto dx
dA:
	pq = m.Env.PyObject_GetAttr(m, l1, hD)
	a = m.M
	ae = pq
	goto dB
dC:
	pu = m.Env.PyObject_SetAttr(m, ae, hF, aK)
	a = m.M
	hH = pu
	goto dD
dE:
	py = m.Env.PyObject_GetAttr(m, l1, hN)
	a = m.M
	o = py
	goto dF
dH:
	pC = m.Env.PyObject_GetAttr(m, l1, hQ)
	a = m.M
	af = pC
	goto dI
dJ:
	pD = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[148])))
	pE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if hT == 0 {
		goto en
	}
	pF = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, af, hS)
	a = m.M
	bf = pF
eo:
	if bf != 0 {
		goto ep
	}
	bH = 0
	am = o
	an = b7
	ao = c
	ap = af
	aq = b8
	ar = o
	as = bH
	at = bH
	au = bH
	av = bH
	aw = bH
	goto c
en:
	pG = m.Env.PyObject_GetAttr(m, af, hS)
	a = m.M
	bf = pG
	goto eo
ep:
	hU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hU {
		goto bk
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hV
	if hV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	b9 = m.Env.PyObject_VectorcallMethod(m, pI, b, int32(-2147483646), int32(0))
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hW {
		goto bl
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hX
	if hX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bl:
	hY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hY {
		goto bm
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hZ
	if hZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	h0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < h0 {
		goto bn
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h1
	if h1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bn:
	bI = 0
	if b9 == bI {
		J = bI
		K = b7
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h2 {
		goto bo
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h3
	if h3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bo:
	pJ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[134])))
	pK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if h5 == 0 {
		goto eq
	}
	pL = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l1, h4)
	a = m.M
	p = pL
er:
	ca = 1406
	if p == 0 {
		J = bI
		K = ca
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h6 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = h6 + 1
es:
	pN = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[125])))
	pO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if h8 == 0 {
		goto et
	}
	pP = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, l1, h7)
	a = m.M
	y = pP
eu:
	if y == 0 {
		jv = bI
		goto aX
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h9 + 1
ev:
	pR = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[129])))
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if ib == 0 {
		goto ew
	}
	pT = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, l1, ia)
	a = m.M
	bg = pT
ex:
	if bg != 0 {
		goto ey
	}
	cb = 0
	am = bI
	an = ca
	ao = c
	ap = y
	aq = cb
	ar = p
	as = p
	at = cb
	au = cb
	av = cb
	aw = y
	goto c
eq:
	pM = m.Env.PyObject_GetAttr(m, l1, h4)
	a = m.M
	p = pM
	goto er
et:
	pQ = m.Env.PyObject_GetAttr(m, l1, h7)
	a = m.M
	y = pQ
	goto eu
ew:
	pU = m.Env.PyObject_GetAttr(m, l1, ia)
	a = m.M
	bg = pU
	goto ex
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	bJ = m.Env.PyObject_VectorcallMethod(m, pW, b, int32(-2147483646), int32(0))
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ic {
		goto bp
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = id
	if id != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bp:
	ie = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ie {
		goto bq
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ig
	if ig != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bq:
	ih = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ih {
		goto br
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ii
	if ii != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
br:
	if bJ == 0 {
		jv = 0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	cc = m.Env.PyObject_VectorcallMethod(m, pY, b, int32(-2147483646), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ij {
		goto bs
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ik
	if ik != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bs:
	il = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < il {
		goto bt
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = im
	if im != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto bu
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bu:
	bK = 0
	if cc == bK {
		a1 = ca
		a2 = c
		a3 = bK
		goto d
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ip {
		goto bv
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iq
	if iq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bv:
	pZ = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[134])))
	p0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	is = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if is == 0 {
		goto ez
	}
	p1 = m.T0[is].(func(*base.Module, int32, int32) int32)(m, l1, ir)
	a = m.M
	q = p1
eA:
	cd = 1407
	if q == 0 {
		a1 = cd
		a2 = c
		a3 = bK
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < it {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = it + 1
eB:
	p3 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[119])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if iv == 0 {
		goto eC
	}
	p5 = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l1, iu)
	a = m.M
	ag = p5
eD:
	if ag != 0 {
		goto eE
	}
	kt = q
	ku = cd
	kv = c
	kw = bK
	kx = q
	goto aj
ez:
	p2 = m.Env.PyObject_GetAttr(m, l1, ir)
	a = m.M
	q = p2
	goto eA
eC:
	p6 = m.Env.PyObject_GetAttr(m, l1, iu)
	a = m.M
	ag = p6
	goto eD
eE:
	p7 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[144])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if ix == 0 {
		goto eF
	}
	p9 = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, ag, iw)
	a = m.M
	bh = p9
eG:
	if bh != 0 {
		goto eH
	}
	bL = 0
	am = q
	an = cd
	ao = c
	ap = bL
	aq = bK
	ar = ag
	as = q
	at = bL
	au = bL
	av = bL
	aw = bL
	goto c
eF:
	qa = m.Env.PyObject_GetAttr(m, ag, iw)
	a = m.M
	bh = qa
	goto eG
eH:
	iy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iy {
		goto bw
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iz
	if iz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ce = m.Env.PyObject_VectorcallMethod(m, qc, b, int32(-2147483646), int32(0))
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iA {
		goto bx
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iB
	if iB != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bx:
	iC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iC {
		goto by
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iD
	if iD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
by:
	iE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iE {
		goto bz
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iF
	if iF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bz:
	if ce == 0 {
		j0 = cd
		j1 = c
		goto ap
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iG {
		s = 0
		goto k
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iH
	iI = 0
	if iH != 0 {
		s = iI
		goto k
	}
	iJ = ce
	iK = iI
	goto a3
dg:
	qg = m.Env.PyObject_GetAttr(m, l1, iL)
	a = m.M
	ah = qg
	goto dh
di:
	qk = m.Env.PyObject_GetAttr(m, ah, iN)
	a = m.M
	aL = qk
	goto dj
N:
	aY = 0
	d = cV
	e = cW
	t = cX
	u = c
	v = s
	f = aY
	g = aY
	h = L
	i = aY
	j = aY
	k = aY
	l = aY
	n = aY
	goto a
aY:
	cV = 0
	cW = jt
	cX = ju
	goto N
dk:
	qo = m.Env.PyObject_GetAttr(m, l1, iR)
	a = m.M
	aW = qo
	goto dl
dm:
	qt = m.Env.PyObject_GetAttr(m, l1, iX)
	a = m.M
	O = qt
	goto dn
do:
	qx = m.Env.PyObject_GetAttr(m, l1, iZ)
	a = m.M
	ai = qx
	goto dp
dq:
	qB = m.Env.PyObject_GetAttr(m, ai, i1)
	a = m.M
	aM = qB
	goto dr
ds:
	qF = m.Env.PyObject_GetAttr(m, l1, i5)
	a = m.M
	aj = qF
	goto dt
eI:
	ja = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ja {
		goto bA
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jb
	if jb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	jc = 0
	qK = m.Env.PyObject_SetItem(m, aM, aX, O)
	a = m.M
	if jc <= qK {
		goto eJ
	}
	bj = 0
	d = jc
	e = O
	t = bM
	u = c
	v = s
	f = bj
	g = bj
	h = bj
	i = aX
	j = bj
	k = bj
	l = bj
	n = aM
	goto a
du:
	qG = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[151])))
	qH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if i8 == 0 {
		goto eK
	}
	qI = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aj, i7)
	a = m.M
	aX = qI
eL:
	if aX != 0 {
		goto eI
	}
	i9 = aj
	goto dv
eK:
	qJ = m.Env.PyObject_GetAttr(m, aj, i7)
	a = m.M
	aX = qJ
	goto eL
eJ:
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		goto bB
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bB:
	jf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jf {
		goto bC
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jg
	if jg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bC:
	jh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jh {
		goto bD
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ji
	if ji != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bD:
	qL = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[119])))
	qM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if jk == 0 {
		goto eM
	}
	qN = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, l1, jj)
	a = m.M
	ak = qN
eN:
	if ak != 0 {
		goto eO
	}
	bv = 1413
	bw = c
	bx = s
	goto f
eM:
	qO = m.Env.PyObject_GetAttr(m, l1, jj)
	a = m.M
	ak = qO
	goto eN
eO:
	qP = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[120])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(qQ)+76))
	if jm == 0 {
		goto eP
	}
	qR = m.G12
	qS = m.T0[jm].(func(*base.Module, int32, int32, int32) int32)(m, ak, jl, qR)
	a = m.M
	jn = qS
eQ:
	if 0 <= jn {
		goto eR
	}
	cu = ak
	cv = 1413
	cw = c
	cx = s
	goto Y
eP:
	qT = m.G12
	qU = m.Env.PyObject_SetAttr(m, ak, jl, qT)
	a = m.M
	jn = qU
	goto eQ
eR:
	jo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jo {
		goto bE
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jp
	if jp != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bE:
	jq = m.G5
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < jr {
		by = jq
		bz = c
		bA = s
		goto V
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = jr + 1
	by = js
	bz = c
	bA = s
	goto V
bQ:
	di = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ll {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = ll + 1
eS:
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bQ != 0 {
		goto eT
	}
	dj = 0
bF:
	ay = di
	az = dj
	dk = ax
	goto bR
eT:
	lm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lm {
		dj = bQ
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lm + 1
	dj = bQ
	goto bF
bS:
	qZ = m.Env.PyObject_GetAttr(m, l1, lo)
	a = m.M
	z = qZ
	goto bT
aa:
	lI = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = dk
	if cp == 0 {
		goto Q
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lJ {
		goto Q
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lK
	if lK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
Q:
	if ay == 0 {
		goto R
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lL {
		goto R
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lM
	if lM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
R:
	if az == 0 {
		goto S
	}
	lN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lN {
		goto S
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lO
	if lO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cq == 0 {
		goto T
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lP {
		goto T
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lQ
	if lQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
T:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lR
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cr == lR {
		goto U
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lS {
		goto U
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lT
	if lT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
U:
	lU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lU
	cs = 1413
	ct = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ct == lU {
		bR = z
		bS = cs
		goto l
	}
	lV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lV {
		bR = z
		bS = cs
		goto l
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lW
	if lW != 0 {
		bR = z
		bS = cs
		goto l
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	bR = z
	bS = cs
	goto l
bU:
	q4 = m.G12
	q5 = m.Env.PyObject_SetAttr(m, z, lq, q4)
	a = m.M
	ls = q5
	goto bV
}
