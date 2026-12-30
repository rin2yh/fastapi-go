//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p40"
	"unsafe"
)

func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dt, iw, b, cj, bU, du, ck, dv, cl, dw, cm, dx, cn, dy, co, dz int32
	var cp, ix, iy, cq, dA, cr, dB, cs, dC, ct, dD, cu, dE, bV, iz, iA int32
	var iB, cv, iC, iD, dF, cw, dG, cx, iE, dH, dI, cy, ag, ah, iF, iG int32
	var iH, iI, dJ, c, dK, dL, R, v, iJ, iK, iL, dM, iM, iN, A, iO int32
	var iP, dN, dO, ai, dP, L, iQ, cz, cA, bW, dQ, N, dR, dS, dT, aj int32
	var g, dU, dV, dW, iR, cB, iS, a4, dX, dY, iT, iU, iV, dZ, z, d0 int32
	var q, cC, d1, iW, iX, ak, cD, d2, d3, d4, iY, iZ, i0, i1, i2, i3 int32
	var i4, i5, d5, d6, d7, i6, al, d8, d9, ea, eb, ec, am, ed, ee, i7 int32
	var i8, cE, cF, ef, eg, eh, ei, ej, an, a5, ek, e, el, em, en, eo int32
	var ep, eq, er, f, cG, ao, i9, ja, es, et, S, eu, ev, jb, jc, jd int32
	var ap, cH, ew, bX, ex, ey, ez, eA, eB, je, cI, jf, a6, eC, eD, jg int32
	var jh, ji, eE, w, cJ, eF, aq, eG, ar, eH, jj, jk, jl, a7, eI, eJ int32
	var eK, eL, jm, jn, cK, cL, eM, eN, eO, eP, as, a8, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, d, jo, e1, e2, jp, jq, jr, e3, js int32
	var e4, cM, jt, ju, e5, e6, e7, jv, cN, jw, a9, e8, e9, jx, jy, jz int32
	var fa, t, fb, jA, jB, at, cO, fc, fd, fe, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, ff, fg, jK, au, T, av, cP, fh, fi, fj, jL, jM, aw, cQ int32
	var fk, fl, fm, jN, jO, jP, jQ, jR, jS, jT, jU, fn, fo, jV, ax, fp int32
	var ay, jW, jX, cR, cS, fq, fr, fs, ft, ba, fu, az, fv, i, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, jY, jZ, fF, fG, bY, fH, j0, fI, cT int32
	var fJ, fK, bb, j1, j2, j3, j4, cU, fL, fM, fN, j5, j6, j7, bZ, fO int32
	var cV, fP, fQ, cW, fR, bc, bd, fS, fT, u, fU, fV, j8, cX, O, be int32
	var fW, j9, ka, fX, fY, fZ, f0, f1, x, h, f2, kb, cY, kc, bf, f3 int32
	var f4, kd, ke, kf, f5, B, kg, kh, cZ, c0, f6, f7, f8, f9, aA, bg int32
	var ga, gb, ki, kj, c1, gc, gd, ge, gf, gg, gh, gi, kk, kl, aB, c2 int32
	var gj, gk, gl, km, kn, ko, kp, kq, kr, ks, kt, gm, gn, ku, aC, c3 int32
	var gp, gq, gr, gs, gt, gu, kv, gv, gw, kw, kx, ky, c4, U, gx, gy int32
	var gz, aD, aE, gA, gB, kz, kA, V, gC, gD, kB, kC, aF, gE, gF, gG int32
	var gH, gI, gJ, gK, kD, kE, gL, c5, kF, gM, gN, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, r, gO, gP, kR, kS, gQ, c6, kT, gR, gS int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, gT, gU, k2, gV, gW, k3, P, gX int32
	var gY, gZ, y, g0, g1, g2, k4, k5, k6, s, g3, g4, g5, k7, k8, aG int32
	var c7, g6, g7, g8, k9, la, lb, lc, ld, le, lf, lg, g9, ha, lh, aH int32
	var aI, hb, hc, hd, li, lj, aJ, c8, he, hf, hg, lk, ll, lm, ln, lo int32
	var lp, lq, lr, hh, hi, ls, aK, c9, C, D, b0, hj, hk, hl, hm, hn int32
	var da, db, dc, dd, ho, hp, de, df, dg, dh, di, dj, hq, dk, dl, hr int32
	var bh, j, k, l, n, o, p, hs, ht, W, X, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, hu, hv, dm, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, hw, hx, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, hy, hz, bA, bB, Y, bC, bD, bE, bF, bG, hA int32
	var hB, E, F, G, H, I, J, K, hC, hD, Z, aa, ab, ac, ad, ae int32
	var b1, b2, b3, b4, b5, b6, hE, hF, bH, b7, bI, bJ, bK, hG, af, dn int32
	var do, dp, dq, dr, ds, bL, hH, hI, bM, bN, bO, bP, bQ, bR, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, Q, b8, hT, hU, b9, hV, hW, ca int32
	var hX, hY, cb, hZ, h0, cc, h1, h2, bS, cd, lt, lu, lv, ce, h3, h4 int32
	var cf, h5, h6, cg, h7, h8, ch, h9, ia, ci, ib, ic, id, bT int32
	var ie, lw, lx, ly, lz, lA, ig, ih, lB, lC, ii, ij, lD, lE, ik, il int64
	var lF, lG, im, in, lH, lI, io, ip, lJ, lK, iq, ir, lL, lM, is, it int64
	var lN, lO, iu, iv int64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX float64
	_, _, _, _, _ = iB, j4, j7, ky, lv
	dt = 0
	ie = 0
	iw = m.G0
	b = iw - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ie
	cj = m.G1
	lw = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ly
	if l3 == dt {
		goto X
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU < 0 {
		goto n
	}
	if bU == 0 {
		goto X
	}
	du = l1 + l2<<2
	switch l2 {
	case 0:
		goto bc
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV + 35490
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV + 30144
	iz = m.G10
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, bV+122397, b+48)
	a = m.M
o:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cf == 0 {
		goto w
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h5 {
		goto w
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h6
	if h6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cg == 0 {
		goto x
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h7 {
		goto x
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = h8
	if h8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ch == 0 {
		goto y
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < h9 {
		goto y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ia
	if ia != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ci == 0 {
		goto z
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ib {
		goto z
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ic
	if ic != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
z:
	id = m.G1
	Fn388(m, id+35479, 6043, id+2351)
	a = m.M
	bT = 0
p:
	m.G0 = b + 176
	return bT
n:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ce == 0 {
		goto o
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h3 {
		goto o
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h4
	if h4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + 35490
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd + 30144
	lt = m.G10
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, cd+122397, b+80)
	a = m.M
	goto n
bf:
	bS = ah + 2
	goto d
bg:
	bS = ah + 3
	goto d
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iK = m.G36
	if iJ != iK {
		goto bh
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if iL&2 != 0 {
		goto bi
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		ai = v
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dM + 1
	ai = v
ac:
	dP = m.Env.PyObject_Str(m, ai)
	a = m.M
	if dP != 0 {
		goto bj
	}
	L = 0
	X = ai
	aL = L
	aM = L
	aN = L
	aO = L
	aP = L
	aQ = 6059
	aR = L
	aS = L
	aT = L
r:
	hu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hu {
		goto ad
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hv
	if hv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	dm = 0
	if aL == dm {
		bi = dm
		bj = aM
		bk = aN
		bl = aO
		bm = aP
		bn = aQ
		bo = aR
		bp = aS
		bq = aT
		goto A
	}
	aU = dm
	aV = aL
	aW = aM
	aX = aN
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
	a2 = aS
	a3 = aT
B:
	hw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hw {
		bi = aU
		bj = aW
		bk = aX
		bl = aY
		bm = aZ
		bn = a0
		bo = a1
		bp = a2
		bq = a3
		goto A
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hx
	if hx != 0 {
		bi = aU
		bj = aW
		bk = aX
		bl = aY
		bm = aZ
		bn = a0
		bo = a1
		bp = a2
		bq = a3
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bi = aU
	bj = aW
	bk = aX
	bl = aY
	bm = aZ
	bn = a0
	bo = a1
	bp = a2
	bq = a3
A:
	if bk == 0 {
		bA = bi
		bB = bj
		Y = bl
		bC = bm
		bD = bn
		bE = bo
		bF = bp
		bG = bq
		goto C
	}
	br = bi
	bs = bj
	bt = bk
	bu = bl
	bv = bm
	bw = bn
	bx = bo
	by = bp
	bz = bq
ae:
	hy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hy {
		bA = br
		bB = bs
		Y = bu
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		goto C
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hz
	if hz != 0 {
		bA = br
		bB = bs
		Y = bu
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		goto C
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	bA = br
	bB = bs
	Y = bu
	bC = bv
	bD = bw
	bE = bx
	bF = by
	bG = bz
C:
	if Y == 0 {
		goto D
	}
	hA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hA {
		goto D
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hB
	if hB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if bB == 0 {
		Z = bA
		aa = bC
		ab = bD
		ac = bE
		ad = bF
		ae = bG
		goto e
	}
	E = bA
	F = bB
	G = bC
	H = bD
	I = bE
	J = bF
	K = bG
b:
	hC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hC {
		Z = E
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		goto e
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hD
	if hD != 0 {
		Z = E
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	Z = E
	aa = G
	ab = H
	ac = I
	ad = J
	ae = K
e:
	if Z == 0 {
		bH = aa
		b7 = ab
		bI = ac
		bJ = ad
		bK = ae
		goto E
	}
	b1 = Z
	b2 = aa
	b3 = ab
	b4 = ac
	b5 = ad
	b6 = ae
bk:
	hE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hE {
		bH = b2
		b7 = b3
		bI = b4
		bJ = b5
		bK = b6
		goto E
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hF
	if hF != 0 {
		bH = b2
		b7 = b3
		bI = b4
		bJ = b5
		bK = b6
		goto E
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bH = b2
	b7 = b3
	bI = b4
	bJ = b5
	bK = b6
E:
	hG = m.G1
	Fn388(m, hG+35479, b7, hG+2351)
	a = m.M
	af = 0
	if bK == af {
		bM = af
		bN = af
		bO = af
		bP = bH
		bQ = bI
		bR = bJ
		goto bl
	}
	dn = af
	do = af
	dp = af
	dq = bH
	dr = bI
	ds = bJ
	bL = bK
af:
	hH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hH {
		goto ag
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hI
	if hI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ag:
	bM = dn
	bN = dp
	bO = do
	bP = dq
	bQ = dr
	bR = ds
bl:
	if bR == 0 {
		goto F
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hJ {
		goto F
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hK
	if hK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
F:
	if bQ == 0 {
		goto G
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hL {
		goto G
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hM
	if hM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
G:
	if bP == 0 {
		goto H
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hN {
		goto H
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hO
	if hO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
H:
	if bM == 0 {
		goto I
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hP {
		goto I
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hQ
	if hQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
I:
	if bO == 0 {
		Q = bN
		goto s
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hR {
		Q = bN
		goto s
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hS
	if hS != 0 {
		Q = bN
		goto s
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	Q = bN
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 == 0 {
		goto J
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hT {
		goto J
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hU
	if hU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		goto K
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hV {
		goto K
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hW
	if hW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
K:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca == 0 {
		goto L
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hX {
		goto L
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hY
	if hY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
L:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cb == 0 {
		goto M
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hZ {
		goto M
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h0
	if h0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
M:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cc == 0 {
		bT = Q
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h1 {
		bT = Q
		goto p
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = h2
	if h2 != 0 {
		bT = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bT = Q
	goto p
ah:
	dF = (1 - l2) & 3
	if dF == 0 {
		cy = l2
		goto bm
	}
	cw = b + 144 + l2<<2
	dG = dF
	cx = l2
bn:
	iE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if iE == 0 {
		bS = cx
		goto d
	}
	dH = cx + 1
	dI = dG + -1
	if dI != 0 {
		cw = cw + 4
		dG = dI
		cx = dH
		goto bn
	}
	cy = dH
bm:
	if uint32(l2+-2) < 3 {
		goto q
	}
	ag = b + 144 + cy<<2
	ah = cy
bo:
	iF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if iF == 0 {
		bS = ah
		goto d
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if iG != 0 {
		goto bp
	}
	bS = ah + 1
	goto d
bc:
	cv = 0
	iC = m.G1
	iD = Fn524(m, l3, du, b+112, cv, b+144, l2, bU, iC+35490, cv)
	a = m.M
	if iD < cv {
		goto n
	}
	goto ah
X:
	if l2 != 5 {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dA {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dA + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dB + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dC + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dD + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	goto q
Y:
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dz {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dz + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = 0
	ix = m.G1
	iy = Fn524(m, l3, du, b+112, cp, b+144, l2, bU, ix+35490, cp)
	a = m.M
	if iy < cp {
		goto n
	}
	if 4 < uint32(l2) {
		goto q
	}
	goto ah
Z:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dy {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dy + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	goto Y
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dx {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dx + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cm
	goto Z
ab:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dw {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dw + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	goto aa
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dv {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dv + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	goto ab
bp:
	iH = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if iH == 0 {
		goto bf
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if iI == 0 {
		goto bg
	}
	dJ = ah + 4
	if dJ != 5 {
		ag = ag + 16
		ah = dJ
		goto bo
	}
	goto q
ai:
	W = 0
	aU = 0
	aV = ht
	aW = W
	aX = W
	aY = W
	aZ = W
	a0 = 6059
	a1 = W
	a2 = W
	a3 = W
	goto B
a:
	hs = m.G1
	Fn388(m, hs+35479, l, hs+2351)
	a = m.M
	dn = j
	do = k
	dp = 0
	dq = n
	dr = o
	ds = p
	bL = g
	goto af
N:
	bh = 0
	j = bh
	k = bh
	l = 6062
	n = bh
	o = bh
	p = bh
	goto a
O:
	ed = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ed {
		goto aj
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	i7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i8 = m.G43
	if i7 == i8 {
		goto bA
	}
	ej = b + 112 | 4
	an = 0
	a5 = z
	ek = -2147483645
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	e = Fn399(m, a5, ej, ek)
	a = m.M
	if an == 0 {
		goto P
	}
	el = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < el {
		goto P
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = em
	if em != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	en = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < en {
		goto ak
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eo
	if eo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ak:
	ep = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ep {
		goto al
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eq
	if eq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
al:
	if e == 0 {
		goto N
	}
	er = 0
	f = Fn394(m, dK, g, er)
	a = m.M
	if f != 0 {
		goto bC
	}
	cG = 0
	j = cG
	k = er
	l = 6065
	n = cG
	o = cG
	p = e
	goto a
am:
	ec = 0
	br = ec
	bs = ec
	bt = z
	bu = d9
	bv = ea
	bw = 6062
	bx = eb
	by = d0
	bz = g
	goto ae
f:
	if al != 0 {
		am = al
		goto O
	}
	d8 = 0
	d9 = q
	ea = d8
	eb = d8
	goto am
bD:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if d3 != 0 {
		goto bE
	}
	d7 = d6
bF:
	i6 = m.Env.PyLong_FromLong(m, d7+1)
	a = m.M
	al = i6
	goto f
an:
	d5 = m.G1
	Fn388(m, d5+35479, 6059, d5+2351)
	a = m.M
	Q = 0
	goto s
t:
	dR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if dR == -1 {
		ht = N
		goto ai
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	aj = m.Env.PyLong_FromSsize_t(m, dR)
	a = m.M
	if aj == 0 {
		goto an
	}
	g = Fn644(m, aj, dK)
	a = m.M
	if g == 0 {
		ht = aj
		goto ai
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dU {
		goto ap
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV
	if dV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	dW = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[3])))
	cB = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[4])))
	iS = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, iR, cB, iS)
	a = m.M
	if a4 == 0 {
		goto bG
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dX {
		z = a4
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dX + 1
	z = a4
aq:
	d0 = 0
	q = Fn590(m, c, g, d0)
	a = m.M
	if q != 0 {
		goto bH
	}
	cC = 0
	d9 = cC
	ea = cC
	eb = cC
	goto am
ar:
	if 1073741823 < cz {
		N = bW
		goto t
	}
	dQ = cz + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = dQ
	if dQ != 0 {
		N = bW
		goto t
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	N = bW
	goto t
as:
	if A == 0 {
		goto an
	}
	iO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iP = m.G17
	if iO != iP {
		ai = A
		goto ac
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if dN <= 1073741823 {
		goto bI
	}
	N = A
	goto t
bh:
	iN = m.Env.PyNumber_Absolute(m, v)
	a = m.M
	A = iN
	goto as
bi:
	iM = Fn596(m, v)
	a = m.M
	A = iM
	goto as
bI:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	cz = dO
	cA = A
	bW = A
	goto ar
bj:
	iQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	cz = iQ
	cA = ai
	bW = dP
	goto ar
bG:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bJ
	}
	iT = m.G11
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, dY, iU)
	a = m.M
	if iV == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dZ = Fn410(m, cB)
	a = m.M
	if dZ == 0 {
		goto N
	}
	z = dZ
	goto aq
bH:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iW = m.G36
	iX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[5])))
	if d1 != iW {
		goto bK
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cD&1 == 0 {
		goto bL
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d2 {
		am = ak
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2 + 1
	am = ak
	goto O
bK:
	i3 = m.G35
	if d1 != i3 {
		goto bM
	}
	lP = *(*float64)(unsafe.Add(a, uint32(q)+8))
	i4 = m.Env.PyFloat_FromDouble(m, base.F64_add(lP, float64(1)))
	a = m.M
	al = i4
	goto f
bL:
	d3 = cD & 2
	d4 = int32(uint32(cD) >> 3)
	if d4 == 1 {
		goto bD
	}
	if d4 != 2 {
		goto bN
	}
	lz = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	lA = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	ig = lz<<30 | lA
	if d3 != 0 {
		goto bO
	}
	ih = ig
bP:
	iY = m.Env.PyLong_FromLongLong(m, ih+1)
	a = m.M
	al = iY
	goto f
bN:
	iZ = m.G36
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+48))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, q, ak)
	a = m.M
	al = i2
	goto f
bO:
	ih = 0 - ig
	goto bP
bM:
	i5 = m.Env.PyNumber_Add(m, q, ak)
	a = m.M
	al = i5
	goto f
bE:
	d7 = 0 - d6
	goto bF
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ef {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ef + 1
bQ:
	eg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eg + 1
bR:
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	ej = b + 112
	an = cF
	a5 = cE
	ek = 4
	goto bB
bC:
	ao = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[6])))
	es = Fn595(m, f, ja)
	a = m.M
	if ao <= es {
		goto bS
	}
	dk = ao
	dl = 6066
au:
	hr = 0
	j = hr
	k = dk
	l = dl
	n = hr
	o = f
	p = e
	goto a
bS:
	if es == 0 {
		goto bT
	}
	et = 0
	S = Fn572(m, e, v, et)
	a = m.M
	if S != 0 {
		goto bU
	}
	eu = 0
	j = et
	k = eu
	l = 6067
	n = eu
	o = f
	p = e
	goto a
Q:
	hq = 0
	X = df
	aL = hq
	aM = dg
	aN = dh
	aO = di
	aP = hq
	aQ = dj
	aR = f
	aS = e
	aT = g
	goto r
u:
	jo = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[6])))
	if d == e1 {
		goto bV
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jp = m.G36
	if e2 != jp {
		goto bW
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = jq & 1
av:
	if cM == 0 {
		goto bX
	}
bV:
	jt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ju = m.G17
	if jt != ju {
		goto bY
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e5 {
		U = R
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = e5 + 1
	U = R
aw:
	gx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if gx == -1 {
		de = U
		goto R
	}
	gy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gy {
		goto ax
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gz
	if gz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	aD = m.Env.PyLong_FromSsize_t(m, gx)
	a = m.M
	if aD != 0 {
		goto bZ
	}
	hp = 0
b0:
	j = 0
	k = hp
	l = 6074
	n = d
	o = f
	p = e
	goto a
bT:
	eB = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[3])))
	cI = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[7])))
	jf = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, je, cI, jf)
	a = m.M
	if a6 == 0 {
		goto b1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eC {
		w = a6
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eC + 1
	w = a6
ay:
	cJ = 0
	eF = 6069
	aq = Fn572(m, e, v, cJ)
	a = m.M
	if aq != 0 {
		goto b2
	}
	eG = 0
	df = w
	dg = eG
	dh = cJ
	di = eG
	dj = eF
	goto Q
bU:
	ev = 6067
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[8])))
	jd = m.G5
	ap = m.Env.PyNumber_Power(m, jc, f, jd)
	a = m.M
	if ap == 0 {
		cH = 0
		df = S
		dg = cH
		dh = cH
		di = cH
		dj = ev
		goto Q
	}
	ew = 0
	bX = Fn572(m, S, ap, ew)
	a = m.M
	if bX == 0 {
		df = S
		dg = 0
		dh = ap
		di = ew
		dj = ev
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		goto az
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ez {
		d = bX
		goto u
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	if eA != 0 {
		d = bX
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = bX
	goto u
aA:
	dk = ao
	dl = 6069
	goto au
b1:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b3
	}
	jg = m.G11
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_GivenExceptionMatches(m, eD, jh)
	a = m.M
	if ji == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	eE = Fn410(m, cI)
	a = m.M
	if eE == 0 {
		goto aA
	}
	w = eE
	goto ay
b2:
	ar = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if ar != 0 {
		goto b4
	}
	eH = 0
	eI = eH
	eJ = eH
b5:
	X = w
	aL = aq
	aM = eI
	aN = cJ
	aO = eJ
	aP = 0
	aQ = eF
	aR = f
	aS = e
	aT = g
	goto r
b6:
	eK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eK {
		goto aB
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eL
	if eL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	jm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jn = m.G43
	if jm == jn {
		goto b7
	}
	as = 0
	a8 = w
	eQ = b + 116
	eR = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	eS = Fn399(m, a8, eQ, eR)
	a = m.M
	if as == 0 {
		goto S
	}
	eT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eT {
		goto S
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eU
	if eU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	eV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eV {
		goto aC
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eW
	if eW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aC:
	eX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eX {
		goto aD
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eY
	if eY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aD:
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eZ {
		goto aE
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e0
	if e0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aE:
	if eS != 0 {
		d = eS
		goto u
	}
	dk = 0
	dl = 6069
	goto au
b4:
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[8])))
	jl = m.G5
	a7 = m.Env.PyNumber_Power(m, jk, ar, jl)
	a = m.M
	if a7 != 0 {
		goto b6
	}
	eI = 0
	eJ = ar
	goto b5
b7:
	cK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eM + 1
b9:
	eN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < eN {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = eN + 1
ca:
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	as = cL
	a8 = cK
	eQ = b + 112
	eR = 3
	goto b8
R:
	E = 0
	F = de
	G = d
	H = 6074
	I = f
	J = e
	K = g
	goto b
T:
	ho = 0
	X = da
	aL = ho
	aM = db
	aN = ho
	aO = dc
	aP = d
	aQ = dd
	aR = f
	aS = e
	aT = g
	goto r
aG:
	da = hl
	db = hm
	dc = 0
	dd = hn
	goto T
g:
	b0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b0 != 0 {
		goto cb
	}
	j = C
	k = D
	l = 6083
	n = d
	o = f
	p = e
	goto a
bX:
	e7 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[3])))
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[9])))
	jw = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cN, jw)
	a = m.M
	if a9 == 0 {
		goto cc
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		t = a9
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8 + 1
	t = a9
aH:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jA = m.G36
	jB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[5])))
	if fb != jA {
		goto cd
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cO&1 == 0 {
		goto ce
	}
	fc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fc {
		T = at
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fc + 1
	T = at
aI:
	av = m.Env.PyNumber_Negative(m, T)
	a = m.M
	if av != 0 {
		goto cf
	}
	cP = 0
	aU = t
	aV = T
	aW = cP
	aX = cP
	aY = cP
	aZ = d
	a0 = 6079
	a1 = f
	a2 = e
	a3 = g
	goto B
bW:
	jr = m.G35
	if e2 == jr {
		lQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cM = base.F64_eq(lQ, float64(0))
		goto av
	}
	e3 = 0
	js = m.Env.PyObject_RichCompare(m, d, e1, int32(2))
	a = m.M
	e4 = Fn423(m, js)
	a = m.M
	if e3 <= e4 {
		cM = e4
		goto av
	}
	j = e3
	k = 0
	l = 6071
	n = d
	o = f
	p = e
	goto a
bY:
	e6 = m.Env.PyObject_Str(m, R)
	a = m.M
	if e6 != 0 {
		U = e6
		goto aw
	}
	hp = ao
	goto b0
U:
	j = 0
	k = c4
	l = 6079
	n = d
	o = f
	p = e
	goto a
cc:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cg
	}
	jx = m.G11
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, e9, jy)
	a = m.M
	if jz == 0 {
		c4 = ao
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fa = Fn410(m, cN)
	a = m.M
	if fa == 0 {
		c4 = ao
		goto U
	}
	t = fa
	goto aH
h:
	if au != 0 {
		T = au
		goto aI
	}
	b1 = t
	b2 = d
	b3 = 6079
	b4 = f
	b5 = e
	b6 = g
	goto bk
ch:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fd != 0 {
		goto ci
	}
	fg = ff
cj:
	jK = m.Env.PyLong_FromLong(m, fg+1)
	a = m.M
	au = jK
	goto h
cd:
	jH = m.G35
	if fb != jH {
		goto ck
	}
	lR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jI = m.Env.PyFloat_FromDouble(m, base.F64_add(lR, float64(1)))
	a = m.M
	au = jI
	goto h
ce:
	fd = cO & 2
	fe = int32(uint32(cO) >> 3)
	if fe == 1 {
		goto ch
	}
	if fe != 2 {
		goto cl
	}
	lB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	lC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ii = lB<<30 | lC
	if fd != 0 {
		goto cm
	}
	ij = ii
cn:
	jC = m.Env.PyLong_FromLongLong(m, ij+1)
	a = m.M
	au = jC
	goto h
cl:
	jD = m.G36
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+48))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	au = jG
	goto h
cm:
	ij = 0 - ii
	goto cn
ck:
	jJ = m.Env.PyNumber_Add(m, c, at)
	a = m.M
	au = jJ
	goto h
ci:
	fg = 0 - ff
	goto cj
cf:
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto aJ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = m.G36
	jM = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[5])))
	if fj != jL {
		goto co
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cQ&1 == 0 {
		goto cp
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		ay = aw
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fk + 1
	ay = aw
aK:
	jW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jX = m.G43
	if jW == jX {
		goto cq
	}
	ba = t
	fu = b + 112 | 4
	az = 0
	fv = -2147483645
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	i = Fn399(m, ba, fu, fv)
	a = m.M
	if az == 0 {
		goto V
	}
	fw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fw {
		goto V
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fx
	if fx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	fy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fy {
		goto aL
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fz
	if fz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aL:
	fA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fA {
		goto aM
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fB
	if fB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aM:
	fC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fC {
		goto aN
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fD
	if fD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aN:
	if i != 0 {
		goto cs
	}
	c4 = 0
	goto U
i:
	if ax != 0 {
		ay = ax
		goto aK
	}
	fp = 0
	br = t
	bs = fp
	bt = av
	bu = fp
	bv = d
	bw = 6079
	bx = f
	by = e
	bz = g
	goto ae
ct:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fl != 0 {
		goto cu
	}
	fo = fn
cv:
	jV = m.Env.PyLong_FromLong(m, fo+1)
	a = m.M
	ax = jV
	goto i
co:
	jS = m.G35
	if fj != jS {
		goto cw
	}
	lS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jT = m.Env.PyFloat_FromDouble(m, base.F64_add(lS, float64(1)))
	a = m.M
	ax = jT
	goto i
cp:
	fl = cQ & 2
	fm = int32(uint32(cQ) >> 3)
	if fm == 1 {
		goto ct
	}
	if fm != 2 {
		goto cx
	}
	lD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	lE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ik = lD<<30 | lE
	if fl != 0 {
		goto cy
	}
	il = ik
cz:
	jN = m.Env.PyLong_FromLongLong(m, il+1)
	a = m.M
	ax = jN
	goto i
cx:
	jO = m.G36
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+48))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	ax = jR
	goto i
cy:
	il = 0 - ik
	goto cz
cw:
	jU = m.Env.PyNumber_Add(m, c, aw)
	a = m.M
	ax = jU
	goto i
cu:
	fo = 0 - fn
	goto cv
cq:
	cR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fq {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fq + 1
cA:
	fr = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fr {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fr + 1
cB:
	fs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fs {
		goto aO
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ft
	if ft != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aO:
	ba = cR
	fu = b + 112
	az = cS
	fv = 4
	goto cr
cs:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jY = m.G21
	if fE == jY {
		goto cC
	}
	jZ = m.G20
	if fE != jZ {
		goto cD
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fF != 2 {
		bb = fF
		goto aP
	}
	fG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fH {
		fI = fG
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fH + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fI = j0
cE:
	cT = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fJ <= 1073741823 {
		fQ = bY
		cW = cT
		fR = fJ
		goto aQ
	}
	bc = bY
	bd = cT
aR:
	fS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fS {
		x = bc
		h = bd
		goto v
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fT
	if fT == 0 {
		fZ = bc
		f0 = bd
		f1 = i
		goto aS
	}
	x = bc
	h = bd
v:
	f2 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[3])))
	cY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[7])))
	kc = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, kb, cY, kc)
	a = m.M
	if bf == 0 {
		goto cF
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f3 {
		B = bf
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = f3 + 1
	B = bf
aT:
	kg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kh = m.G43
	if kg == kh {
		goto cG
	}
	aA = 0
	bg = B
	ga = b + 116
	gb = -2147483646
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kj
	c1 = Fn399(m, bg, ga, gb)
	a = m.M
	if aA == 0 {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ge {
		goto aU
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gf
	if gf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aU:
	if c1 != 0 {
		goto cI
	}
	j = x
	k = h
	l = 6080
	n = d
	o = f
	p = e
	goto a
aV:
	gs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gs {
		goto aW
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gt
	if gt != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aW:
	gu = 6079
	kv = Fn553(m)
	a = m.M
	if kv != 0 {
		Z = O
		aa = d
		ab = gu
		ac = f
		ad = e
		ae = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gr
	gv = m.G1
	if O != 0 {
		goto cJ
	}
	gw = 30144
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gv + gw
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, gv+59132, b+32)
	a = m.M
	Z = O
	aa = d
	ab = gu
	ac = f
	ad = e
	ae = g
	goto e
aS:
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	x = fZ
	h = f0
	goto v
cL:
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fU {
		goto aX
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fV
	if fV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aX:
	j8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	O = m.T0[cX].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if O != 0 {
		goto cM
	}
	gr = 0
	goto aV
aY:
	E = 0
	F = i
	G = d
	H = 6079
	I = f
	J = e
	K = g
	goto b
cD:
	u = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if u != 0 {
		goto cL
	}
	goto aY
aQ:
	*(*int32)(unsafe.Add(a, uint32(cW))) = fR + 1
	bc = fQ
	bd = cW
	goto aR
cN:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fO {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fO + 1
cO:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741824 <= fP {
		bc = bZ
		bd = cV
		goto aR
	}
	fQ = bZ
	cW = cV
	fR = fP
	goto aQ
aP:
	if bb < 3 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j1 = m.G1
	j2 = m.G25
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+122481, b)
	a = m.M
	goto aY
cC:
	fK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fK == 2 {
		goto cN
	}
	bb = fK
	goto aP
cP:
	cU = 0
	fL = 6079
	if bb < cU {
		E = cU
		F = i
		G = d
		H = fL
		I = f
		J = e
		K = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	fM = m.G1
	if bb == 1 {
		goto cQ
	}
	fN = 30144
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fM + fN
	j5 = m.G25
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, fM+59132, b+16)
	a = m.M
	E = cU
	F = i
	G = d
	H = fL
	I = f
	J = e
	K = g
	goto b
cQ:
	fN = 122975
	goto cR
cM:
	be = m.T0[cX].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if be == 0 {
		gr = 1
		goto aV
	}
	fW = 0
	j9 = m.T0[cX].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ka = Fn556(m, j9)
	a = m.M
	if !(fW <= ka) {
		aU = O
		aV = be
		aW = fW
		aX = u
		aY = 0
		aZ = d
		a0 = 6079
		a1 = f
		a2 = e
		a3 = g
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fX {
		x = O
		h = be
		goto v
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fY
	if fY != 0 {
		x = O
		h = be
		goto v
	}
	fZ = O
	f0 = be
	f1 = u
	goto aS
cF:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto aZ
	}
	kd = m.G11
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, f4, ke)
	a = m.M
	if kf != 0 {
		goto cS
	}
	j = x
	k = h
	l = 6080
	n = d
	o = f
	p = e
	goto a
aZ:
	f5 = Fn410(m, cY)
	a = m.M
	if f5 != 0 {
		B = f5
		goto aT
	}
	j = x
	k = h
	l = 6080
	n = d
	o = f
	p = e
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cG:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f6 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f6 + 1
cT:
	f7 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f7 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f7 + 1
cU:
	f8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f8 {
		goto a0
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f9
	if f9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	aA = c0
	bg = cZ
	ga = b + 112
	gb = 3
	goto cH
cI:
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kk = m.G36
	kl = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[5])))
	if gi != kk {
		goto cV
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c2&1 == 0 {
		goto cW
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gj {
		c3 = aB
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj + 1
	c3 = aB
a2:
	gp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gp {
		goto a3
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gq
	if gq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a3:
	C = c1
	D = c3
	goto g
j:
	if aC != 0 {
		c3 = aC
		goto a2
	}
	j = c1
	k = h
	l = 6081
	n = d
	o = f
	p = e
	goto a
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gk != 0 {
		goto cY
	}
	gn = gm
cZ:
	ku = m.Env.PyLong_FromLong(m, gn+1)
	a = m.M
	aC = ku
	goto j
cV:
	kr = m.G35
	if gi != kr {
		goto c0
	}
	lT = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ks = m.Env.PyFloat_FromDouble(m, base.F64_add(lT, float64(1)))
	a = m.M
	aC = ks
	goto j
cW:
	gk = c2 & 2
	gl = int32(uint32(c2) >> 3)
	if gl == 1 {
		goto cX
	}
	if gl != 2 {
		goto c1
	}
	lF = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	lG = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	im = lF<<30 | lG
	if gk != 0 {
		goto c2
	}
	in = im
c3:
	km = m.Env.PyLong_FromLongLong(m, in+1)
	a = m.M
	aC = km
	goto j
c1:
	kn = m.G36
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+48))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	aC = kq
	goto j
c2:
	in = 0 - im
	goto c3
c0:
	kt = m.Env.PyNumber_InPlaceAdd(m, h, aB)
	a = m.M
	aC = kt
	goto j
cY:
	gn = 0 - gm
	goto cZ
cJ:
	gw = 122975
	goto cK
bZ:
	aE = Fn644(m, aD, dL)
	a = m.M
	if aE == 0 {
		de = aD
		goto R
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gA {
		goto a4
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gB
	if gB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[5])))
	V = Fn589(m, aE, kA)
	a = m.M
	if V == 0 {
		hl = aE
		hm = 0
		hn = 6074
		goto aG
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto a5
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[6])))
	aF = Fn616(m, v, kC)
	a = m.M
	if aF == 0 {
		de = V
		goto R
	}
	gE = 0
	gF = Fn392(m, V, aF)
	a = m.M
	if !(gE <= gF) {
		da = aF
		db = V
		dc = gE
		dd = 6074
		goto T
	}
	gG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gG {
		goto a6
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gH
	if gH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a6:
	gI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gI {
		goto a7
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gJ
	if gJ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a7:
	if gF == 0 {
		goto c4
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = m.G36
	kE = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[5])))
	if gK != kD {
		goto c5
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c5&1 == 0 {
		goto c6
	}
	kF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	y = kF
k:
	if y != 0 {
		goto c7
	}
	g0 = 0
	j = g0
	k = g0
	l = 6075
	n = d
	o = f
	p = e
	goto a
c:
	if P != 0 {
		goto c8
	}
	E = 0
	F = r
	G = d
	H = 6077
	I = f
	J = e
	K = g
	goto b
c9:
	gV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if gR != 0 {
		goto da
	}
	gW = gV
db:
	k3 = m.Env.PyLong_FromLong(m, gW+-1)
	a = m.M
	P = k3
	goto c
dc:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gM != 0 {
		goto dd
	}
	gU = gT
de:
	k2 = m.Env.PyLong_FromLong(m, gU+-1)
	a = m.M
	y = k2
	goto k
c4:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[8])))
	kQ = m.G5
	r = m.Env.PyNumber_Power(m, kP, c, kQ)
	a = m.M
	if r != 0 {
		goto df
	}
	gO = 0
	j = gO
	k = gO
	l = 6077
	n = d
	o = f
	p = e
	goto a
c5:
	kL = m.G35
	if gK != kL {
		goto dg
	}
	lU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	kM = m.Env.PyFloat_FromDouble(m, base.F64_add(lU, float64(-1)))
	a = m.M
	y = kM
	goto k
c6:
	gM = c5 & 2
	gN = int32(uint32(c5) >> 3)
	if gN == 1 {
		goto dc
	}
	if gN != 2 {
		goto dh
	}
	lH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	lI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	io = lH<<30 | lI
	if gM != 0 {
		goto di
	}
	ip = io
dj:
	kG = m.Env.PyLong_FromLongLong(m, ip+-1)
	a = m.M
	y = kG
	goto k
dh:
	kH = m.G36
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+48))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	kK = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, c, gL)
	a = m.M
	y = kK
	goto k
di:
	ip = 0 - io
	goto dj
dg:
	kN = m.Env.PyNumber_Subtract(m, c, gL)
	a = m.M
	y = kN
	goto k
df:
	gP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kR = m.G36
	kS = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[5])))
	if gP != kR {
		goto dk
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c6&1 == 0 {
		goto dl
	}
	kT = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	P = kT
	goto c
dk:
	kZ = m.G35
	if gP != kZ {
		goto dm
	}
	lV = *(*float64)(unsafe.Add(a, uint32(r)+8))
	k0 = m.Env.PyFloat_FromDouble(m, base.F64_add(lV, float64(-1)))
	a = m.M
	P = k0
	goto c
dl:
	gR = c6 & 2
	gS = int32(uint32(c6) >> 3)
	if gS == 1 {
		goto c9
	}
	if gS != 2 {
		goto dn
	}
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	lK = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	iq = lJ<<30 | lK
	if gR != 0 {
		goto do
	}
	ir = iq
dp:
	kU = m.Env.PyLong_FromLongLong(m, ir+-1)
	a = m.M
	P = kU
	goto c
dn:
	kV = m.G36
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+48))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+4))
	kY = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, r, gQ)
	a = m.M
	P = kY
	goto c
do:
	ir = 0 - iq
	goto dp
dm:
	k1 = m.Env.PyNumber_Subtract(m, r, gQ)
	a = m.M
	P = k1
	goto c
dd:
	gU = 0 - gT
	goto de
da:
	gW = 0 - gV
	goto db
c8:
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gX {
		goto a8
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	if gY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	gZ = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if gZ != 0 {
		C = P
		D = gZ
		goto g
	}
	hl = P
	hm = 0
	hn = 6077
	goto aG
c7:
	g1 = 0
	g2 = 6075
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[8])))
	k6 = m.G5
	s = m.Env.PyNumber_Power(m, k5, y, k6)
	a = m.M
	if s == 0 {
		da = y
		db = 0
		dc = g1
		dd = g2
		goto T
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g3 {
		goto a9
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g4
	if g4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k7 = m.G36
	k8 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[5])))
	if g5 != k7 {
		goto dq
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if c7&1 == 0 {
		goto dr
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		aI = aG
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = g6 + 1
	aI = aG
ba:
	hb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hb {
		goto bb
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hc
	if hc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bb:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	li = m.G36
	lj = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[5])))
	if hd != li {
		goto ds
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c8&1 == 0 {
		goto dt
	}
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < he {
		C = aI
		D = aJ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = he + 1
	C = aI
	D = aJ
	goto g
l:
	if aH != 0 {
		aI = aH
		goto ba
	}
	E = 0
	F = s
	G = d
	H = 6075
	I = f
	J = e
	K = g
	goto b
du:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if g7 != 0 {
		goto dv
	}
	ha = g9
dw:
	lh = m.Env.PyLong_FromLong(m, ha+1)
	a = m.M
	aH = lh
	goto l
dq:
	le = m.G35
	if g5 != le {
		goto dx
	}
	lW = *(*float64)(unsafe.Add(a, uint32(s)+8))
	lf = m.Env.PyFloat_FromDouble(m, base.F64_add(lW, float64(1)))
	a = m.M
	aH = lf
	goto l
dr:
	g7 = c7 & 2
	g8 = int32(uint32(c7) >> 3)
	if g8 == 1 {
		goto du
	}
	if g8 != 2 {
		goto dy
	}
	lL = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	lM = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	is = lL<<30 | lM
	if g7 != 0 {
		goto dz
	}
	it = is
dA:
	k9 = m.Env.PyLong_FromLongLong(m, it+1)
	a = m.M
	aH = k9
	goto l
dy:
	la = m.G36
	lb = *(*int32)(unsafe.Add(a, uint32(la)+48))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, s, aG)
	a = m.M
	aH = ld
	goto l
dz:
	it = 0 - is
	goto dA
dx:
	lg = m.Env.PyNumber_Add(m, s, aG)
	a = m.M
	aH = lg
	goto l
dv:
	ha = 0 - g9
	goto dw
m:
	if aK != 0 {
		C = aI
		D = aK
		goto g
	}
	c9 = 0
	X = aI
	aL = c9
	aM = c9
	aN = c9
	aO = g1
	aP = d
	aQ = g2
	aR = f
	aS = e
	aT = g
	goto r
dB:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hf != 0 {
		goto dC
	}
	hi = 0 - hh
dD:
	ls = m.Env.PyLong_FromLong(m, hi+1)
	a = m.M
	aK = ls
	goto m
ds:
	lp = m.G35
	if hd != lp {
		goto dE
	}
	lX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	lq = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), lX))
	a = m.M
	aK = lq
	goto m
dt:
	hf = c8 & 2
	hg = int32(uint32(c8) >> 3)
	if hg == 1 {
		goto dB
	}
	if hg != 2 {
		goto dF
	}
	lN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	lO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	iu = lN<<30 | lO
	if hf != 0 {
		goto dG
	}
	iv = 0 - iu
dH:
	lk = m.Env.PyLong_FromLongLong(m, iv+1)
	a = m.M
	aK = lk
	goto m
dF:
	ll = m.G36
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+48))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	lo = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, aJ, c)
	a = m.M
	aK = lo
	goto m
dG:
	iv = iu
	goto dH
dE:
	lr = m.Env.PyNumber_Subtract(m, aJ, c)
	a = m.M
	aK = lr
	goto m
dC:
	hi = hh
	goto dD
cb:
	hj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hj {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hj + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = C
	hk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hk {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hk + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b0)+20)) = D
	dn = C
	do = D
	dp = b0
	dq = d
	dr = f
	ds = e
	bL = g
	goto af
}
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var il, b, dl, im, br, dm, b6, dn, b7, do, b8, in, io, b9, dp, ca int32
	var dq, bs, ip, iq, ir, cb, is, it, dr, cc, cd, ds, iu, dt, du, ce int32
	var ak, al, iv, iw, ix, iy, dv, E, h, dw, dx, iz, iA, q, dy, dz int32
	var cf, dA, iB, iC, iD, iE, dB, dC, dD, dE, dF, dG, iF, cg, dH, iG int32
	var iH, bt, dI, dJ, j, dK, dL, iI, iJ, ch, i, dM, dN, iK, iL, dO int32
	var iM, dP, iN, iO, bu, aH, dQ, ci, dR, iP, dS, dT, dU, dV, dW, d int32
	var cj, iQ, iR, dX, iS, dY, iT, dZ, iU, iV, am, d0, d1, iW, iX, d2 int32
	var iY, d3, iZ, i0, F, i1, d4, i2, d5, i3, i4, r, d6, d7, i5, i6 int32
	var i7, i8, d8, d9, ea, eb, ec, i9, ed, ja, ee, jb, jc, G, ef, jd int32
	var eg, je, eh, jf, jg, ac, ei, ej, ek, jh, ji, jj, el, em, en, aI int32
	var eo, ep, e, eq, jk, g, er, jl, bv, aJ, jm, es, et, bw, aK, ck int32
	var eu, f, jn, c, ev, ew, ex, cl, ey, bx, jo, aL, jp, jq, cm, jr int32
	var js, jt, ju, ez, H, jv, jw, jx, jy, jz, cn, eA, eB, eC, eD, jA int32
	var jB, aM, jC, jD, co, jE, jF, jG, eE, I, jH, jI, jJ, jK, jL, cp int32
	var eF, eG, eH, jM, aN, eI, eJ, eK, eL, eM, eN, jN, jO, jP, jQ, by int32
	var bz, bA, eO, eP, jR, aO, jS, jT, cq, jU, jV, jW, jX, eQ, J, jY int32
	var jZ, j0, j1, j2, cr, eR, eS, eT, eU, j3, aP, j4, j5, cs, j6, j7 int32
	var j8, j9, eV, K, ka, kb, kc, kd, ke, ct, eW, eX, eY, eZ, e0, kf int32
	var cu, kg, aQ, e1, e2, kh, ki, kj, e3, L, kk, e4, kl, e5, km, kn int32
	var N, cv, e6, e7, e8, ko, kp, cw, cx, e9, fa, fb, fc, aR, fd, fe int32
	var an, kq, ff, ao, fg, fh, fi, fj, bB, kr, ks, k, fk, fl, fm, fn int32
	var kt, cy, fo, ku, kv, fp, cz, fq, fr, kw, ap, kx, cA, ky, fs, kz int32
	var cB, kA, kB, kC, kD, kE, kF, kG, cC, kH, aS, ft, fu, kI, kJ, fv int32
	var fw, kK, fx, cD, kL, aT, fy, fz, kM, kN, fA, fB, kO, fC, l, fD int32
	var kP, fE, cE, fF, fG, cF, fH, fI, kQ, fJ, cG, fK, fL, fM, fN, fO int32
	var kR, cH, kS, aU, fP, fQ, kT, kU, kV, fR, O, kW, fS, kX, fT, kY int32
	var kZ, P, cI, fU, fV, k0, k1, cJ, cK, fW, fX, fY, fZ, aq, f0, f1 int32
	var aV, k2, f2, ar, f3, f4, f5, f6, bC, k3, k4, n, f7, f8, f9, ga int32
	var k5, cL, gb, k6, k7, gc, cM, gd, ge, k8, as, k9, cN, la, gf, lb int32
	var cO, lc, ld, le, lf, lg, lh, li, cP, lj, aW, gg, gh, lk, ll, gi int32
	var gj, lm, gk, cQ, ln, aX, gl, gm, lo, lp, gn, gp, lq, gq, o, gr int32
	var lr, gs, gt, gu, gv, gw, gx, ls, lt, lu, lv, gy, gz, gA, gB, gC int32
	var gD, cR, gE, gF, cS, gG, gH, gI, gJ, cT, cU, p, cV, lw, gK, lx int32
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, bD, s, ad, cW, lI, gL int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, aY, aa, lV, lW int32
	var gM, gN, lX, lY, cX, gO, gP, gQ, gR, Q, gS, gT, gU, gV, gW, bE int32
	var gX, lZ, l4, cY, gY, gZ, ae, af, g0, g1, g2, g3, g4, g5, g6, aZ int32
	var g7, g8, g9, ha, at, hb, l5, au, av, hc, hd, he, l6, cZ, l7, a0 int32
	var hf, hg, l8, l9, ma, hh, R, mb, hi, mc, hj, md, me, t, hk, hl int32
	var mf, mg, aw, c0, mh, mi, c1, c2, hm, hn, ho, hp, hq, ax, hr, ag int32
	var mj, ah, hs, bF, ht, hu, hv, hw, hx, hy, hz, hA, c3, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, c4, c5, c6, c7, bG, S, T, U, V, W int32
	var X, Y, Z, hK, u, v, w, x, y, z, A, B, C, D, hL, hM int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, hN, hO, ba, bb, bc, bd, be, bf, ai, bg, hP, hQ, bH, bI int32
	var bJ, bK, bL, bM, bN, hR, hS, bO, bP, bQ, bR, aj, bS, hT, hU, bT int32
	var c8, c9, da, db, hV, bU, bV, bW, bX, bY, bZ, dc, dd, de, df, dg int32
	var dh, di, dj, dk, hW, bh, bi, ab, bj, bk, bl, bm, bn, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, b0, h7, h8, h9, ia, b1, ib, ic, b2 int32
	var id, ie, bo, b3, mk, ml, mm, b4, ig, ih, b5, ii, ij, ik, bp, bq int32
	var mn int64
	_, _, _ = ir, lv, mm
	il = m.G0
	b = il - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	dl = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = im
	mn = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mn
	if l3 == 0 {
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto i
	}
	if br == 0 {
		goto Z
	}
	dm = l1 + l2<<2
	switch l2 {
	case 0:
		goto bd
	case 1:
		goto aa
	case 2:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs + 39305
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs + 30144
	ip = m.G10
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, bs+122397, b+16)
	a = m.M
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b5 == 0 {
		goto x
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ii {
		goto x
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ij
	if ij != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
x:
	ik = m.G1
	Fn8947(m, ik+39271, 1851, ik+918)
	a = m.M
	bp = b
	bq = 0
k:
	m.G0 = bp + 112
	return bq
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b4 == 0 {
		goto j
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ig {
		goto j
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ih
	if ih != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3 + 39305
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3 + 30144
	mk = m.G10
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, b3+122397, b+48)
	a = m.M
	goto i
bg:
	bo = ak + 2
	goto h
bh:
	bo = ak + 3
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dw {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dw + 1
bi:
	dx = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	q = m.Env.PyObject_VectorcallMethod(m, iA, b+96, int32(-2147483646), int32(0))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cf = 0
	if q != 0 {
		goto bj
	}
	dA = 0
	dD = dA
	dE = 1866
	dF = dA
bk:
	c8 = dD
	c9 = dE
	da = dF
	db = 0
ac:
	hV = 0
	bU = c8
	bV = hV
	bW = c9
	bX = da
	bY = db
	bZ = hV
y:
	dc = bU
	dd = bV
	de = b
	df = bW
	dg = cf
	dh = bX
	di = bY
	dj = bZ
	dk = 0
ad:
	hW = m.G1
	Fn8947(m, hW+39271, df, hW+918)
	a = m.M
	bh = dc
	bi = dd
	ab = de
	bj = dg
	bk = dh
	bl = di
	bm = dj
	bn = dk
bl:
	if bh == 0 {
		goto z
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hX {
		goto z
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hY
	if hY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	if bk == 0 {
		goto A
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hZ {
		goto A
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h0
	if h0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	if bl == 0 {
		goto B
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < h1 {
		goto B
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = h2
	if h2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
B:
	if bm == 0 {
		goto C
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h3 {
		goto C
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = h4
	if h4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
C:
	if bi == 0 {
		goto D
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < h5 {
		goto D
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = h6
	if h6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
D:
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	if b0 == 0 {
		goto E
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h7 {
		goto E
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h8
	if h8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
E:
	if bn == 0 {
		goto F
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h9 {
		goto F
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ia
	if ia != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if b1 == 0 {
		goto G
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		goto G
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ic
	if ic != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	if b2 == 0 {
		bp = ab
		bq = bj
		goto k
	}
	id = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < id {
		bp = ab
		bq = bj
		goto k
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ie
	if ie != 0 {
		bp = ab
		bq = bj
		goto k
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	bp = ab
	bq = bj
	goto k
ae:
	dr = (2 - l2) & 3
	if dr == 0 {
		ce = l2
		goto bm
	}
	cc = l2
	cd = b + 72 + l2<<2
	ds = dr
bn:
	iu = *(*int32)(unsafe.Add(a, uint32(cd)))
	if iu == 0 {
		bo = cc
		goto h
	}
	dt = cc + 1
	du = ds + -1
	if du != 0 {
		cc = dt
		cd = cd + 4
		ds = du
		goto bn
	}
	ce = dt
bm:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = ce
	al = b + 72 + ce<<2
bo:
	iv = *(*int32)(unsafe.Add(a, uint32(al)))
	if iv == 0 {
		bo = ak
		goto h
	}
	iw = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if iw != 0 {
		goto bp
	}
	bo = ak + 1
	goto h
bd:
	cb = 0
	is = m.G1
	it = Fn9245(m, l3, dm, b+96, cb, b+72, l2, br, is+39305, cb)
	a = m.M
	if it < cb {
		goto i
	}
	goto ae
Z:
	if l2 != 2 {
		goto bf
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dq {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dq + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	goto l
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < do {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = do + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = 0
	in = m.G1
	io = Fn9245(m, l3, dm, b+96, b8, b+72, l2, br, in+39305, b8)
	a = m.M
	if io < b8 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ae
be:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	goto aa
bp:
	ix = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if ix == 0 {
		goto bg
	}
	iy = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if iy == 0 {
		goto bh
	}
	dv = ak + 4
	if dv != 2 {
		ak = dv
		al = al + 16
		goto bo
	}
	goto l
af:
	if dG == 0 {
		goto bu
	}
	j = q
H:
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dK + 1
bv:
	dL = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	ch = 0
	i = m.Env.PyObject_VectorcallMethod(m, iJ, b+96, int32(-2147483646), ch)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto ag
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if i != 0 {
		goto bw
	}
	c8 = j
	c9 = 1870
	da = 0
	db = ch
	goto ac
bj:
	iB = m.G31
	if q == iB {
		goto ah
	}
	iC = m.G30
	if q == iC {
		goto ah
	}
	iD = m.G5
	if q != iD {
		goto bx
	}
ah:
	iE = m.G31
	dG = base.B2i32(q == iE)
	goto af
bx:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dB <= dC {
		dG = dC
		goto af
	}
	dD = q
	dE = 1867
	dF = dB
	goto bk
bu:
	iF = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[15])))
	dH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dH {
		bt = cg
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dH + 1
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[15])))
	bt = iH
by:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		j = bt
		goto H
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		j = bt
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = bt
	goto H
bw:
	iK = m.G5
	if i == iK {
		goto bz
	}
	iL = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[16])))
	iM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if dP == 0 {
		goto bA
	}
	iN = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, i, dO)
	a = m.M
	bu = iN
bB:
	if bu != 0 {
		goto bC
	}
	c8 = j
	c9 = 1872
	da = i
	db = ch
	goto ac
m:
	bU = j
	bV = cj
	bW = bT
	bX = i
	bY = d
	bZ = 0
	goto y
n:
	if aj == 0 {
		goto I
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hT {
		goto I
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hU
	if hU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	dc = j
	dd = bO
	de = b
	df = bP
	dg = cf
	dh = i
	di = bQ
	dj = bR
	dk = bS
	goto ad
ai:
	hR = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hR {
		bO = bI
		bP = bJ
		bQ = bK
		bR = bL
		aj = bM
		bS = bN
		goto n
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hS
	if hS != 0 {
		bO = bI
		bP = bJ
		bQ = bK
		bR = bL
		aj = bM
		bS = bN
		goto n
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	bO = bI
	bP = bJ
	bQ = bK
	bR = bL
	aj = bM
	bS = bN
	goto n
o:
	if ai == 0 {
		goto J
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hP {
		goto J
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hQ
	if hQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	if ba == 0 {
		bO = bb
		bP = bc
		bQ = bd
		bR = be
		aj = bf
		bS = bg
		goto n
	}
	bH = ba
	bI = bb
	bJ = bc
	bK = bd
	bL = be
	bM = bf
	bN = bg
	goto ai
p:
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		ba = ay
		bb = az
		bc = aB
		bd = aC
		be = aD
		bf = aE
		ai = aF
		bg = aG
		goto o
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		ba = ay
		bb = az
		bc = aB
		bd = aC
		be = aD
		bf = aE
		ai = aF
		bg = aG
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ba = ay
	bb = az
	bc = aB
	bd = aC
	be = aD
	bf = aE
	ai = aF
	bg = aG
	goto o
q:
	if a3 == 0 {
		ba = a1
		bb = a2
		bc = a4
		bd = a5
		be = a6
		bf = a7
		ai = a8
		bg = a9
		goto o
	}
	ay = a1
	az = a2
	aA = a3
	aB = a4
	aC = a5
	aD = a6
	aE = a7
	aF = a8
	aG = a9
	goto p
b:
	hL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hL {
		a1 = u
		a2 = w
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		a7 = B
		a8 = C
		a9 = D
		goto q
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hM
	if hM != 0 {
		a1 = u
		a2 = w
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		a7 = B
		a8 = C
		a9 = D
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	a1 = u
	a2 = w
	a3 = x
	a4 = y
	a5 = z
	a6 = A
	a7 = B
	a8 = C
	a9 = D
	goto q
a:
	hK = 0
	u = hK
	v = S
	w = T
	x = U
	y = V
	z = W
	A = X
	B = hK
	C = Y
	D = Z
	goto b
K:
	bG = 0
	S = c4
	T = bG
	U = bG
	V = c5
	W = c6
	X = c7
	Y = bG
	Z = bG
	goto a
L:
	cj = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[17])))
	dX = m.Env.PySequence_Contains(m, h, iR)
	a = m.M
	if cj <= dX {
		goto bD
	}
	bT = 1876
	goto m
bz:
	dU = m.G30
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < dV {
		d = dU
		goto L
	}
	dW = m.G30
	*(*int32)(unsafe.Add(a, uint32(dW))) = dV + 1
	d = dW
	goto L
bA:
	iO = m.Env.PyObject_GetAttr(m, i, dO)
	a = m.M
	bu = iO
	goto bB
bC:
	aH = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aH == 0 {
		dQ = 0
		c4 = bu
		c5 = 1872
		c6 = dQ
		c7 = dQ
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dR {
		dS = ci
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dR + 1
	iP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dS = iP
bE:
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dT + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = bu
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = i
	d = aH
	goto L
bD:
	if dX != 0 {
		goto d
	}
	iS = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[18])))
	iT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if dZ == 0 {
		goto bG
	}
	iU = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, E, dY)
	a = m.M
	am = iU
bH:
	if am != 0 {
		goto bI
	}
	bT = 1877
	goto m
d:
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto bJ
	}
	bT = 1882
	goto m
bG:
	iV = m.Env.PyObject_GetAttr(m, E, dY)
	a = m.M
	am = iV
	goto bH
bI:
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto aj
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d1
	if d1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	iW = m.G5
	if am == iW {
		goto d
	}
	iX = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[18])))
	iY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if d3 == 0 {
		goto bK
	}
	iZ = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, E, d2)
	a = m.M
	F = iZ
bL:
	if F != 0 {
		goto bM
	}
	bT = 1878
	goto m
bK:
	i0 = m.Env.PyObject_GetAttr(m, E, d2)
	a = m.M
	F = i0
	goto bL
bM:
	i1 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[19])))
	i2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if d5 == 0 {
		goto bN
	}
	i3 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, F, d4)
	a = m.M
	r = i3
bO:
	if r != 0 {
		goto bP
	}
	el = F
	em = 1878
	en = 0
bQ:
	aI = 0
	ay = aI
	az = aI
	aA = el
	aB = em
	aC = d
	aD = aI
	aE = en
	aF = aI
	aG = aI
	goto p
bN:
	i4 = m.Env.PyObject_GetAttr(m, F, d4)
	a = m.M
	r = i4
	goto bO
bR:
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		goto d
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ep
	if ep != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
bP:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	i5 = m.G31
	if r == i5 {
		goto al
	}
	i6 = m.G30
	if r == i6 {
		goto al
	}
	i7 = m.G5
	if r != i7 {
		goto bS
	}
al:
	i8 = m.G31
	ea = base.B2i32(r == i8)
bT:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	if ea == 0 {
		goto d
	}
	i9 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[18])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if ee == 0 {
		goto bU
	}
	jb = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, E, ed)
	a = m.M
	G = jb
bV:
	if G != 0 {
		goto bW
	}
	ef = 0
	bU = j
	bV = ef
	bW = 1880
	bX = i
	bY = d
	bZ = ef
	goto y
bS:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bT
	}
	c4 = r
	c5 = 1878
	c6 = d
	c7 = d8
	goto K
bU:
	jc = m.Env.PyObject_GetAttr(m, E, ed)
	a = m.M
	G = jc
	goto bV
bW:
	jd = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[19])))
	je = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if eh == 0 {
		goto bX
	}
	jf = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, G, eg)
	a = m.M
	ac = jf
bY:
	if ac != 0 {
		goto bZ
	}
	c4 = G
	c5 = 1880
	c6 = d
	c7 = 0
	goto K
bX:
	jg = m.Env.PyObject_GetAttr(m, G, eg)
	a = m.M
	ac = jg
	goto bY
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	ek = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[20])))
	jj = m.Env.PyObject_SetItem(m, h, ji, ac)
	a = m.M
	if ek <= jj {
		goto bR
	}
	el = ac
	em = 1879
	en = ek
	goto bQ
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eq + 1
b0:
	jk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jk))) = j
	g = m.Env.PySequence_List(m, h)
	a = m.M
	if g == 0 {
		bU = j
		bV = cj
		bW = 1883
		bX = i
		bY = d
		bZ = e
		goto y
	}
	er = 0
	jl = m.Env.PyList_Sort(m, g)
	a = m.M
	if !(er <= jl) {
		bv = 0
		ay = bv
		az = bv
		aA = g
		aB = 1883
		aC = d
		aD = e
		aE = er
		aF = bv
		aG = bv
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
	if aJ == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	jm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= jm {
		goto b1
	}
	es = 0
	au = es
	av = es
b2:
	hc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hc {
		goto ao
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hd
	if hd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	he = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[21])))
	cZ = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[22])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, l6, cZ, l7)
	a = m.M
	if a0 == 0 {
		goto b3
	}
	hf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hf {
		R = a0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf + 1
	R = a0
ap:
	mb = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[23])))
	mc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if hj == 0 {
		goto b4
	}
	md = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, R, hi)
	a = m.M
	t = md
b5:
	if t != 0 {
		goto b6
	}
	bH = R
	bI = au
	bJ = 1899
	bK = d
	bL = e
	bM = 0
	bN = av
	goto ai
b1:
	et = b + 88
	bw = 0
	aK = bw
	ck = bw
	eu = bw
	f = bw
b7:
	jn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = *(*int32)(unsafe.Add(a, uint32(jn+ck)))
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
b8:
	if aK == 0 {
		goto N
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto N
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		bx = cl
		goto b9
	}
	ey = cl + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	bx = ey
b9:
	jo = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[12])))
	jp = m.G5
	if aL != jp {
		goto ca
	}
	jq = m.G5
	if c != jq {
		goto r
	}
	aZ = bx
O:
	if 1073741823 < aZ {
		at = f
		goto s
	}
	g7 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	if g7 != 0 {
		at = f
		goto s
	}
	g8 = c
	g9 = f
cb:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	ha = g9
cc:
	at = ha
s:
	hb = eu + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hb < l5 {
		aK = c
		ck = ck + 4
		eu = hb
		f = at
		goto b7
	}
	au = c
	av = at
	goto b2
aq:
	S = g
	T = c
	U = c
	V = g6
	W = d
	X = e
	Y = 0
	Z = f
	goto a
ar:
	S = g
	T = c
	U = c
	V = g4
	W = d
	X = e
	Y = g5
	Z = f
	goto a
as:
	if eD == 0 {
		goto cd
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = jA
	goto O
r:
	ez = 1884
	H = m.Env.PyObject_RichCompare(m, c, aL, int32(2))
	a = m.M
	if H == 0 {
		g6 = ez
		goto aq
	}
	jv = m.G31
	if H == jv {
		goto at
	}
	jw = m.G30
	if H == jw {
		goto at
	}
	jx = m.G5
	if H != jx {
		goto ce
	}
at:
	jy = m.G31
	cn = base.B2i32(H == jy)
cf:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	eC = 0
	if cn < eC {
		g4 = ez
		g5 = eC
		goto ar
	}
	eD = cn
	goto as
ca:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jr = m.G35
	if cm == jr {
		goto r
	}
	js = m.G36
	if cm != js {
		goto cg
	}
	if c == aL {
		aZ = bx
		goto O
	}
	goto r
cg:
	jt = m.G17
	if cm != jt {
		goto r
	}
	if c == aL {
		aZ = bx
		goto O
	}
	ju = m.Env.PyUnicode_Equal(m, c, aL)
	a = m.M
	eD = base.B2i32(ju != 0)
	goto as
ce:
	jz = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	cn = jz
	goto cf
cd:
	jB = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[14])))
	jC = m.G5
	if aM != jC {
		goto ch
	}
	jD = m.G5
	if c != jD {
		goto t
	}
	aN = 1
u:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if aN != 0 {
		at = f
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+52))
	eM = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	if eM == 0 {
		goto aw
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	if eN == 0 {
		goto aw
	}
	jN = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	by = jN
ax:
	bz = 0
	if by != 0 {
		goto ci
	}
	ae = 1886
	af = f
e:
	g0 = 0
	g1 = ae
	g2 = af
cj:
	g3 = 0
	u = g3
	v = g
	w = c
	x = g0
	y = g1
	z = d
	A = e
	B = bz
	C = g3
	D = g2
	goto b
ck:
	jM = m.Env.PyUnicode_Equal(m, c, aM)
	a = m.M
	aN = base.B2i32(jM != 0)
	goto u
t:
	eE = 1884
	I = m.Env.PyObject_RichCompare(m, c, aM, int32(2))
	a = m.M
	if I == 0 {
		g6 = eE
		goto aq
	}
	jH = m.G31
	if I == jH {
		goto ay
	}
	jI = m.G30
	if I == jI {
		goto ay
	}
	jJ = m.G5
	if I != jJ {
		goto cl
	}
ay:
	jK = m.G31
	cp = base.B2i32(I == jK)
cm:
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
	eH = 0
	if cp < eH {
		g4 = eE
		g5 = eH
		goto ar
	}
	aN = cp
	goto u
ch:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = m.G35
	if co == jE {
		goto t
	}
	jF = m.G36
	if co != jF {
		goto cn
	}
	if c != aM {
		goto t
	}
	aN = 1
	goto u
cn:
	jG = m.G17
	if co != jG {
		goto t
	}
	if c != aM {
		goto ck
	}
	aN = 1
	goto u
cl:
	jL = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cp = jL
	goto cm
aw:
	if eL == 0 {
		goto co
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	if jO != 0 {
		jP = Fn9273(m, h, c)
		a = m.M
		by = jP
		goto ax
	}
co:
	jQ = Fn9274(m, h, c)
	a = m.M
	by = jQ
	goto ax
ci:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	if bA == 0 {
		goto P
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eO {
		goto P
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eP
	if eP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
P:
	jR = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[17])))
	jS = m.G5
	if aO != jS {
		goto cp
	}
	jT = m.G5
	if c != jT {
		goto v
	}
Q:
	fO = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[21])))
	cH = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[24])))
	kS = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cH, kS)
	a = m.M
	if aU == 0 {
		goto cq
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fP {
		O = aU
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP + 1
	O = aU
aA:
	kW = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[25])))
	kX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fT == 0 {
		goto cr
	}
	kY = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, O, fS)
	a = m.M
	P = kY
cs:
	cI = 1888
	if P == 0 {
		gy = O
		gz = cI
		gA = bz
		gB = f
		goto aB
	}
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fU {
		goto aC
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fV
	if fV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	k0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k1 = m.G43
	if k0 == k1 {
		goto ct
	}
	aq = 0
	f0 = -2147483647
	f1 = et
	aV = P
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k2
	f2 = 0
	ar = Fn8957(m, aV, f1, f0, f2)
	a = m.M
	if aq == f2 {
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f3 {
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f4
	if f4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f5 {
		goto aD
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f6
	if f6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aD:
	bC = 0
	if ar == bC {
		gI = cI
		gJ = bC
		goto aE
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[26])))
	n = m.Env.PyUnicode_Join(m, k4, ar)
	a = m.M
	if n == 0 {
		S = g
		T = c
		U = ar
		V = cI
		W = d
		X = e
		Y = bC
		Z = f
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	if f == 0 {
		goto S
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	k5 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[27])))
	gb = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gb {
		gc = cL
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gb + 1
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[27])))
	gc = k7
cv:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gd {
		goto aG
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ge
	if ge != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aG:
	k8 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[28])))
	if as == 0 {
		goto cw
	}
	k9 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[29])))
	if cN == 4 {
		goto cx
	}
	switch cN + -128 {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	default:
	}
	switch cN + -1 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	}
cz:
	cP = m.G1
	lj = m.G0
	aW = lj - 16
	m.G0 = aW
	gg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
	if gg != 0 {
		gi = gg
		goto cD
	}
	gh = 0
	lk = Fn9411(m, cP+952412)
	a = m.M
	if lk < gh {
		gk = gh
		goto cE
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
	gi = ll
cD:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = n
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = gj
	lm = Fn8957(m, gi, aW+12, -2147483647, gj)
	a = m.M
	gk = lm
cE:
	m.G0 = aW + 16
	o = gk
f:
	if o != 0 {
		goto cF
	}
	S = g
	T = c
	U = 0
	V = 1890
	W = d
	X = e
	Y = bC
	Z = n
	goto a
aH:
	ae = 1888
	af = f
	goto e
c:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lw = m.G17
	if cV != lw {
		goto cG
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gK {
		s = c
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gK + 1
	s = c
aI:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lI = m.G17
	if cW != lI {
		goto cH
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		aa = ad
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gL + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aY = lJ
T:
	if aY != 0 {
		aa = aY
		goto aJ
	}
	g0 = s
	g1 = 1897
	g2 = p
	goto cj
U:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	p = cU
	goto c
aE:
	S = g
	T = c
	U = 0
	V = gI
	W = d
	X = e
	Y = gJ
	Z = f
	goto a
cI:
	gD = Fn9460(m, b+108, o)
	a = m.M
	if gD != 0 {
		goto cJ
	}
	cR = 0
	u = cR
	v = g
	w = c
	x = cR
	y = 1890
	z = d
	A = e
	B = o
	C = cR
	D = n
	goto b
aB:
	gC = 0
	u = gy
	v = g
	w = c
	x = gC
	y = gz
	z = d
	A = e
	B = gA
	C = gC
	D = gB
	goto b
aK:
	gx = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx + 30210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ls
	lt = m.G10
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, gx+29915, b)
	a = m.M
	gy = gs
	gz = gu
	gA = gv
	gB = gw
	goto aB
aL:
	S = g
	T = c
	U = fM
	V = fN
	W = d
	X = e
	Y = 0
	Z = f
	goto a
aM:
	if eU != 0 {
		goto Q
	}
	j3 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[20])))
	j4 = m.G5
	if aP != j4 {
		goto cK
	}
	j5 = m.G5
	if c != j5 {
		goto w
	}
V:
	e0 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[21])))
	cu = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[24])))
	kg = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cu, kg)
	a = m.M
	if aQ == 0 {
		goto cL
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		L = aQ
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e1 + 1
	L = aQ
aN:
	kk = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[25])))
	kl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if e5 == 0 {
		goto cM
	}
	km = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, L, e4)
	a = m.M
	N = km
cN:
	cv = 1892
	if N != 0 {
		goto cO
	}
	e6 = 0
	u = e6
	v = g
	w = c
	x = e6
	y = cv
	z = d
	A = e
	B = bz
	C = L
	D = f
	goto b
v:
	eQ = 1887
	J = m.Env.PyObject_RichCompare(m, c, aO, int32(2))
	a = m.M
	if J == 0 {
		ae = eQ
		af = f
		goto e
	}
	jY = m.G31
	if J == jY {
		goto aO
	}
	jZ = m.G30
	if J == jZ {
		goto aO
	}
	j0 = m.G5
	if J != j0 {
		goto cP
	}
aO:
	j1 = m.G31
	cr = base.B2i32(J == j1)
cQ:
	eR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eR {
		goto aP
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eS
	if eS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	eT = 0
	if cr < eT {
		fM = eT
		fN = eQ
		goto aL
	}
	eU = cr
	goto aM
cp:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jU = m.G35
	if cq == jU {
		goto v
	}
	jV = m.G36
	if cq != jV {
		goto cR
	}
	if c == aO {
		goto Q
	}
	goto v
cR:
	jW = m.G17
	if cq != jW {
		goto v
	}
	if c == aO {
		goto Q
	}
	jX = m.Env.PyUnicode_Equal(m, c, aO)
	a = m.M
	eU = base.B2i32(jX != 0)
	goto aM
cP:
	j2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cr = j2
	goto cQ
aQ:
	ae = 1892
	af = f
	goto e
cS:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fJ = m.Env.PyObject_Repr(m, kQ)
	a = m.M
	if fJ != 0 {
		goto cT
	}
	ae = 1896
	af = f
	goto e
aR:
	if eZ == 0 {
		goto cS
	}
	goto V
w:
	eV = 1891
	K = m.Env.PyObject_RichCompare(m, c, aP, int32(2))
	a = m.M
	if K == 0 {
		ae = eV
		af = f
		goto e
	}
	ka = m.G31
	if K == ka {
		goto aS
	}
	kb = m.G30
	if K == kb {
		goto aS
	}
	kc = m.G5
	if K != kc {
		goto cU
	}
aS:
	kd = m.G31
	ct = base.B2i32(K == kd)
cV:
	eW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eW {
		goto aT
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eX
	if eX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	eY = 0
	if ct < eY {
		fM = eY
		fN = eV
		goto aL
	}
	eZ = ct
	goto aR
cK:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j6 = m.G35
	if cs == j6 {
		goto w
	}
	j7 = m.G36
	if cs != j7 {
		goto cW
	}
	if c == aP {
		goto V
	}
	goto w
cW:
	j8 = m.G17
	if cs != j8 {
		goto w
	}
	if c == aP {
		goto V
	}
	j9 = m.Env.PyUnicode_Equal(m, c, aP)
	a = m.M
	eZ = base.B2i32(j9 != 0)
	goto aR
cU:
	ke = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	ct = ke
	goto cV
cL:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cX
	}
	kh = m.G11
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, e2, ki)
	a = m.M
	if kj == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	e3 = Fn8967(m, cu)
	a = m.M
	if e3 == 0 {
		goto aQ
	}
	L = e3
	goto aN
cM:
	kn = m.Env.PyObject_GetAttr(m, L, e4)
	a = m.M
	N = kn
	goto cN
cO:
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e7 {
		goto aU
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e8
	if e8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	ko = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kp = m.G43
	if ko == kp {
		goto cY
	}
	aR = N
	fd = -2147483647
	fe = et
	an = 0
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	kq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kq
	ff = 0
	ao = Fn8957(m, aR, fe, fd, ff)
	a = m.M
	if an == ff {
		goto W
	}
	fg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fg {
		goto W
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fh
	if fh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	fi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fi {
		goto aV
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fj
	if fj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aV:
	bB = 0
	if ao == bB {
		gI = cv
		gJ = bB
		goto aE
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[26])))
	k = m.Env.PyUnicode_Join(m, ks, ao)
	a = m.M
	if k == 0 {
		S = g
		T = c
		U = ao
		V = cv
		W = d
		X = e
		Y = bB
		Z = f
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aW:
	if f == 0 {
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto X
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	kt = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[31])))
	fo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fo {
		fp = cy
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fo + 1
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[31])))
	fp = kv
c0:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fq {
		goto aX
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fr
	if fr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aX:
	kw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[28])))
	if ap == 0 {
		goto c1
	}
	kx = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[29])))
	if cA == 4 {
		goto c2
	}
	switch cA + -128 {
	case 0:
		goto c3
	case 1:
		goto c4
	case 2:
		goto c5
	default:
	}
	switch cA + -1 {
	case 0:
		goto c6
	default:
	case 2:
		goto c7
	}
c4:
	cC = m.G1
	kH = m.G0
	aS = kH - 16
	m.G0 = aS
	ft = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[30])))
	if ft != 0 {
		fv = ft
		goto c8
	}
	fu = 0
	kI = Fn9411(m, cC+952412)
	a = m.M
	if kI < fu {
		fx = fu
		goto c9
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[30])))
	fv = kJ
c8:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = k
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = fw
	kK = Fn8957(m, fv, aS+12, -2147483647, fw)
	a = m.M
	fx = kK
c9:
	m.G0 = aS + 16
	l = fx
g:
	if l != 0 {
		goto da
	}
	S = g
	T = c
	U = 0
	V = 1894
	W = d
	X = e
	Y = bB
	Z = k
	goto a
cY:
	cw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e9 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e9 + 1
db:
	fa = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fa {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fa + 1
dc:
	fb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fb {
		goto aY
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fc
	if fc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aY:
	aR = cw
	fd = 2
	fe = b + 84
	an = cx
	goto cZ
c1:
	cD = m.G1
	kL = m.G0
	aT = kL - 16
	m.G0 = aT
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[30])))
	if fy != 0 {
		fA = fy
		goto dd
	}
	fz = 0
	kM = Fn9411(m, cD+952412)
	a = m.M
	if kM < fz {
		fC = fz
		goto de
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[30])))
	fA = kN
dd:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = k
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = fB
	kO = Fn8957(m, fA, aT+12, -2147483647, fB)
	a = m.M
	fC = kO
de:
	m.G0 = aT + 16
	l = fC
	goto g
c6:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[32])))
	kG = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, kF)
	a = m.M
	l = kG
	goto g
c7:
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[32])))
	kD = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, k, kC, 0)
	a = m.M
	l = kD
	goto g
c5:
	cB = 0
	kA = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, cB, cB, cB)
	a = m.M
	l = kA
	goto g
c3:
	fs = 0
	kz = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, k, fs, fs)
	a = m.M
	l = kz
	goto g
c2:
	ky = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	l = ky
	goto g
da:
	fD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kP = m.G17
	if fD != kP {
		gs = l
		gt = fD
		gu = 1894
		gv = 0
		gw = k
		goto aK
	}
	fE = Fn9460(m, b+108, l)
	a = m.M
	if fE == 0 {
		cE = 0
		u = l
		v = g
		w = c
		x = cE
		y = 1894
		z = d
		A = e
		B = cE
		C = cE
		D = k
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto aZ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fG
	if fG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	fH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fH {
		p = k
		goto c
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fI
	if fI == 0 {
		cT = cF
		cU = k
		goto U
	}
	p = k
	goto c
cT:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if !(fK <= 1073741823) {
		p = f
		goto c
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fL
	if fL != 0 {
		p = f
		goto c
	}
	cT = cG
	cU = f
	goto U
cq:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto df
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fQ, kU)
	a = m.M
	if kV == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fR = Fn8967(m, cH)
	a = m.M
	if fR == 0 {
		goto aH
	}
	O = fR
	goto aA
cr:
	kZ = m.Env.PyObject_GetAttr(m, O, fS)
	a = m.M
	P = kZ
	goto cs
ct:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fW {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fW + 1
dg:
	fX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fX + 1
dh:
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto a0
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a0:
	aq = cK
	f0 = 2
	f1 = b + 84
	aV = cJ
	goto cu
cw:
	cQ = m.G1
	ln = m.G0
	aX = ln - 16
	m.G0 = aX
	gl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[30])))
	if gl != 0 {
		gn = gl
		goto di
	}
	gm = 0
	lo = Fn9411(m, cQ+952412)
	a = m.M
	if lo < gm {
		gq = gm
		goto dj
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[30])))
	gn = lp
di:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = n
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = gp
	lq = Fn8957(m, gn, aX+12, -2147483647, gp)
	a = m.M
	gq = lq
dj:
	m.G0 = aX + 16
	o = gq
	goto f
cB:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[32])))
	li = m.T0[as].(func(*base.Module, int32, int32) int32)(m, n, lh)
	a = m.M
	o = li
	goto f
cC:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[32])))
	lf = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, n, le, 0)
	a = m.M
	o = lf
	goto f
cA:
	cO = 0
	lc = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, cO, cO, cO)
	a = m.M
	o = lc
	goto f
cy:
	gf = 0
	lb = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, n, gf, gf)
	a = m.M
	o = lb
	goto f
cx:
	la = m.T0[as].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	o = la
	goto f
cF:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lr = m.G17
	if gr == lr {
		goto cI
	}
	gs = 0
	gt = gr
	gu = 1890
	gv = o
	gw = n
	goto aK
cJ:
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gE {
		goto a1
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gF
	if gF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a1:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gD
	gG = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gG {
		p = n
		goto c
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = gH
	if gH == 0 {
		cT = cS
		cU = n
		goto U
	}
	p = n
	goto c
cG:
	lx = m.G36
	if cV != lx {
		goto dk
	}
	ly = m.G36
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+44))
	lA = m.T0[lz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bD = lA
a2:
	if bD != 0 {
		s = bD
		goto aI
	}
	ae = 1897
	af = p
	goto e
dk:
	lB = m.G35
	if cV == lB {
		lC = m.G35
		lD = *(*int32)(unsafe.Add(a, uint32(lC)+44))
		lE = m.T0[lD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bD = lE
		goto a2
	}
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[33])))
	lH = m.Env.PyObject_Format(m, c, lG)
	a = m.M
	bD = lH
	goto a2
aJ:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	gM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	gN = 1897
	lX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cX = 2
	gO = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gP = 25
	gQ = 31
	gR = 7
	Q = Fn9300(m, b+96, 3, lX+lY+cX, gO<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(gO)>>(uint(cX)%32))&gR|(gM<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(gM)>>(uint(cX)%32))&gR))
	a = m.M
	if Q != 0 {
		goto dl
	}
	u = aa
	v = g
	w = c
	x = s
	y = gN
	z = d
	A = e
	B = bz
	C = 0
	D = p
	goto b
cH:
	lK = m.G36
	if cW == lK {
		lL = m.G36
		lM = *(*int32)(unsafe.Add(a, uint32(lL)+44))
		lN = m.T0[lM].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		aY = lN
		goto T
	}
	lO = m.G35
	if cW == lO {
		lP = m.G35
		lQ = *(*int32)(unsafe.Add(a, uint32(lP)+44))
		lR = m.T0[lQ].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		aY = lR
		goto T
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[33])))
	lU = m.Env.PyObject_Format(m, ad, lT)
	a = m.M
	aY = lU
	goto T
dl:
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gS {
		goto a3
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gT
	if gT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a3:
	gU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gU {
		goto a4
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gV
	if gV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a4:
	gW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gW <= bE {
		goto a5
	}
	if bE <= gW>>1 {
		goto a5
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bE + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(lZ+bE<<2))) = Q
dn:
	gY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gY {
		ha = p
		goto cc
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gZ
	if gZ != 0 {
		at = p
		goto s
	}
	g8 = Q
	g9 = p
	goto cb
a5:
	l4 = m.Env.PyList_Append(m, e, Q)
	a = m.M
	if l4 != -1 {
		goto dn
	}
	cY = 0
	u = cY
	v = g
	w = c
	x = cY
	y = gN
	z = d
	A = e
	B = Q
	C = cY
	D = p
	goto b
a6:
	dc = j
	dd = au
	de = b
	df = 1899
	dg = cf
	dh = i
	di = d
	dj = e
	dk = av
	goto ad
b3:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto do
	}
	l8 = m.G11
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, hg, l9)
	a = m.M
	if ma == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	hh = Fn8967(m, cZ)
	a = m.M
	if hh == 0 {
		goto a6
	}
	R = hh
	goto ap
b4:
	me = m.Env.PyObject_GetAttr(m, R, hi)
	a = m.M
	t = me
	goto b5
b6:
	hk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hk {
		goto a7
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hl
	if hl != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[35])))
	aw = m.Env.PyUnicode_Join(m, mg, e)
	a = m.M
	if aw == 0 {
		c0 = 0
		ay = c0
		az = au
		aA = t
		aB = 1899
		aC = d
		aD = e
		aE = c0
		aF = c0
		aG = av
		goto p
	}
	mh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mi = m.G43
	if mh == mi {
		goto dp
	}
	hq = b + 88
	ax = t
	hr = -2147483647
	ag = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	mj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[36])))
	if ah == 0 {
		hB = aw
		hC = ax
		hD = ag
		goto dr
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hs {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hs + 1
ds:
	bF = m.Env.PyObject_Vectorcall(m, ax, hq, hr, ah)
	a = m.M
	if ag == 0 {
		goto Y
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ht {
		goto Y
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hu
	if hu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	hv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hv {
		goto a8
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hw
	if hw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a8:
	hx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hx {
		goto a9
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hy
	if hy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	hz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hz {
		goto ba
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hA
	if hA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ba:
	if bF != 0 {
		goto dt
	}
	c3 = 0
	hB = c3
	hC = c3
	hD = c3
dr:
	a1 = hB
	a2 = au
	a3 = hC
	a4 = 1899
	a5 = d
	a6 = e
	a7 = hD
	a8 = 0
	a9 = av
	goto q
dp:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hm {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hm + 1
du:
	hn = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hn {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn + 1
dv:
	ho = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ho {
		goto bb
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	if hp != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	hq = b + 84
	ax = c1
	hr = 2
	ag = c2
	goto dq
dt:
	hE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hE {
		goto bc
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hF
	if hF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bc:
	hG = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < hH {
		hJ = hG
		goto dw
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = hH + 1
	hJ = hI
dw:
	bh = j
	bi = au
	ab = b
	bj = hJ
	bk = i
	bl = d
	bm = e
	bn = av
	goto bl
}
func Fn10262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, hv, b, c, hw, hx, cf, hy, hz, hA, hB, cg, bw, hC, ch, hD int32
	var hE, R, hF, ci, cj, X, hG, ck, cl, cm, S, hH, cn, co, Y, cp int32
	var cq, cr, aO, hI, Z, cs, hJ, aP, bx, ct, cu, cv, cw, aA, an, cx int32
	var cy, cz, ao, cA, cB, cC, cD, cE, cF, cG, cH, by, hK, aQ, cI, cJ int32
	var bz, hL, cK, cL, bA, bB, aR, cM, aa, bC, cN, cO, hM, bD, ab, hN int32
	var cP, bE, cQ, bF, cR, hO, aB, aC, aD, ac, cS, cT, hP, hQ, ap, cU int32
	var cV, cW, cX, cY, cZ, c0, bG, c1, c2, aS, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, hR, hS, hT, bH, bI, bJ, di int32
	var dj, dk, dl, dm, dn, do, hU, hV, ad, bK, dp, dq, hW, hX, d, e int32
	var f, g, hY, dr, bL, hZ, ds, h0, h1, aT, h2, dt, bM, h3, du, h4 int32
	var h5, v, bN, dv, h6, h7, aq, bO, dw, dx, dy, h8, h9, ia, ib, ic int32
	var id, ie, ig, dz, dA, ih, ae, ar, dB, dC, dD, ii, dE, bP, ij, dF int32
	var ik, il, dG, dH, dI, T, dJ, im, in, as, bQ, dK, dL, dM, io, ip int32
	var iq, ir, is, it, iu, iv, dN, dO, iw, af, aE, ix, dP, bR, iy, dQ int32
	var iz, iA, ag, dR, dS, dT, dU, dV, dW, B, aU, dX, iB, iC, at, dY int32
	var dZ, d0, d1, d2, d3, d4, bS, d5, d6, aV, d7, d8, d9, iD, iE, au int32
	var ea, eb, ec, ed, ee, ef, eg, bT, eh, ei, ej, D, h, w, x, bU int32
	var ek, iF, el, em, iG, en, bV, iH, eo, iI, iJ, y, ep, eq, iK, iL int32
	var er, bW, iM, es, et, iN, iO, iP, iQ, iR, iS, iT, iU, eu, ev, iV int32
	var z, ew, ex, ey, iW, ez, bX, iX, eA, iY, iZ, eB, eC, eD, ah, eE int32
	var eF, i0, i1, aW, eG, eH, eI, eJ, eK, aX, eL, eM, eN, eO, eP, eQ int32
	var eR, bY, eS, i2, eT, i3, eU, i4, i5, i6, eV, i7, i8, i9, ja, ai int32
	var eW, eX, eY, eZ, e0, e1, e2, jb, aY, e3, e4, bZ, b0, aZ, e5, aF int32
	var l, n, o, p, A, H, a0, a1, e6, e7, e8, a2, e9, fa, fb, a3 int32
	var fc, fd, fe, I, b1, jc, ff, fg, fh, b2, fi, aG, fj, b3, fk, J int32
	var K, b4, jd, fl, b5, je, fm, jf, jg, q, b6, fn, jh, ji, fo, b7 int32
	var jj, fp, fq, jk, jl, jm, jn, jo, jp, jq, jr, fr, fs, js, C, ft int32
	var fu, fv, jt, fw, b8, ju, fx, jv, jw, fy, fz, fA, fB, aj, fC, b9 int32
	var jx, jy, aH, fD, fE, fF, fG, fH, a4, fI, fJ, fK, fL, fM, fN, fO int32
	var av, a5, a6, jz, jA, a7, fP, fQ, fR, fS, fT, fU, ca, aI, aJ, fV int32
	var a8, fW, fX, fY, fZ, f0, f1, a9, f2, f3, f4, ba, f5, f6, f7, bb int32
	var f8, f9, ga, bc, bd, be, bf, bg, bh, bi, gb, gc, r, s, k, t int32
	var u, E, gd, bj, ge, gf, gg, bk, gh, gi, gj, gk, jB, jC, jD, aw int32
	var jE, gl, jF, jG, jH, gm, jI, jJ, jK, jL, ak, gn, gp, gq, gr, gs int32
	var gt, gu, jM, gv, gw, jN, jO, jP, al, F, aK, L, U, V, jQ, jR int32
	var jS, jT, jU, cb, gx, gy, jV, jW, jX, jY, cc, G, ax, N, O, gz int32
	var bl, gA, gB, gC, gD, bm, gE, gF, bn, gG, gH, gI, bo, gJ, gK, gL int32
	var bp, gM, gN, gO, bq, gP, gQ, gR, gS, gT, gU, gV, jZ, gW, j0, gX int32
	var j1, j2, j3, gY, j4, j5, j6, j7, am, gZ, g0, g1, g2, g3, g4, g5 int32
	var j8, br, g6, g7, cd, ce, g8, g9, ha, j9, i, j, bs, hb, hc, ay int32
	var aL, W, aM, bt, hd, he, bu, hf, hg, ka, hh, az, aN, P, kb, hi int32
	var hj int32
	var hk, hl, hm, bv, kc, kd, hn, ho, ke, kf, hp, hq, kg, kh, hr, hs int64
	var ki, kj, ht, hu int64
	var kk, kl, km, kn float64
	_ = jA
	Q = 0
	hv = m.G0
	b = hv - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hw {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 6:
		goto a4
	case 7:
		goto a5
	default:
		hi = b
		hj = Q
	}
a6:
	m.G0 = hi + 48
	return hj
d:
	kb = *(*int32)(unsafe.Add(a, uint32(P)+44))
	hi = P
	hj = kb
	goto a6
g:
	*(*int32)(unsafe.Add(a, uint32(az)+56)) = -1
	Fn10033(m, az)
	a = m.M
	P = aN
	goto d
h:
	bt = *(*int32)(unsafe.Add(a, uint32(W)+36))
	if bt == 0 {
		goto r
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hd {
		goto r
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = he
	if he != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if bu == 0 {
		goto s
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hf {
		goto s
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hg
	if hg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	ka = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if ka == 0 {
		az = ay
		aN = W
		goto g
	}
	hh = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, hh+14236, aM, hh+1667)
	a = m.M
	az = ay
	aN = W
	goto g
a:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bs == 0 {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hb {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hc
	if hc != 0 {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	ay = l0
	aL = i
	W = b
	aM = j
	goto h
i:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < ha {
		az = l0
		aN = b
		goto g
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = ha + 1
	az = l0
	aN = b
	goto g
ae:
	if 1073741823 < ce {
		goto i
	}
	g8 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = g8
	if g8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto i
a7:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bn == 0 {
		goto t
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gG {
		goto t
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gH
	if gH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
t:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gI
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo == gI {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bp == gL {
		goto v
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		goto v
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gN
	if gN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
v:
	gO = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = aK
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gP
	if bq == gP {
		goto w
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gQ {
		goto w
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gR
	if gR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	gS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gS {
		goto x
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gT
	if gT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if V == 0 {
		goto y
	}
	gU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gU {
		goto y
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gV
	if gV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if L == 0 {
		goto i
	}
	jZ = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[37])))
	j0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(j0)+64))
	if gX != 0 {
		goto a8
	}
	j1 = m.Env.PyObject_Call(m, L, gW, int32(0))
	a = m.M
	am = j1
af:
	gZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gZ {
		goto ag
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g0
	if g0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	g1 = 518
	if am == 0 {
		i = al
		j = g1
		goto a
	}
	g2 = Fn10201(m, l0, am, b+44)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto ah
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g4
	if g4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	if g2 == 1 {
		goto a9
	}
	if g2 != 0 {
		i = al
		j = g1
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	j8 = *(*int32)(unsafe.Add(a, uint32(g5)))
	cd = g5
	ce = j8
	goto ae
f:
	gz = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = ax
	if bl == 0 {
		goto z
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gA {
		goto z
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gB
	if gB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	gC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gC {
		goto A
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gD
	if gD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	bm = 518
	if O == 0 {
		i = G
		j = bm
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gE {
		i = G
		j = bm
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gF
	if gF != 0 {
		i = G
		j = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	i = G
	j = bm
	goto a
B:
	jQ = m.G31
	if F == jQ {
		goto ai
	}
	jR = m.G30
	if F == jR {
		goto ai
	}
	jS = m.G5
	if F != jS {
		goto ba
	}
ai:
	jT = m.G31
	cb = base.B2i32(F == jT)
bb:
	gx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gx {
		goto aj
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gy
	if gy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if cb < 0 {
		G = al
		ax = aK
		N = U
		O = V
		goto f
	}
	if cb != 0 {
		goto a7
	}
	jV = m.Env.PyThreadState_Get(m)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10050(m, jV, jW, jX, jY)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	G = al
	ax = aK
	N = U
	O = V
	goto f
c:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gd
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bj == gd {
		goto C
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ge {
		goto C
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gf
	if gf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gg
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bk == gg {
		goto D
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gh {
		goto D
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gi
	if gi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gj
	gk = m.G1
	Fn10022(m, gk+14078, E, gk+1667)
	a = m.M
	Fn10204(m, r, b+40, b+36, b+32)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jD
	aw = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if aw == gj {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	jE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jE)+64))
	if gl != 0 {
		goto bc
	}
	jF = m.Env.PyObject_Call(m, k, aw, int32(0))
	a = m.M
	ak = jF
ak:
	gn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gn {
		goto al
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gp
	if gp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	gq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
am:
	if ak == 0 {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	gs = Fn10201(m, l0, ak, b+44)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gt {
		goto an
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gu
	if gu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	if gs == 1 {
		goto bd
	}
	if gs != 0 {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gv
	al = r
	F = jM
	aK = s
	L = gv
	U = t
	V = u
	goto B
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		r = bc
		s = be
		k = bf
		t = bg
		u = bh
		E = bi
		goto c
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		r = bc
		s = be
		k = bf
		t = bg
		u = bh
		E = bi
		goto c
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	r = bc
	s = be
	k = bf
	t = bg
	u = bh
	E = bi
	goto c
b:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a1 == a0 {
		goto E
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e6 {
		goto E
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e7
	if e7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
E:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e8
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a2 == e8 {
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		goto F
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fa
	if fa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
F:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a3 == fb {
		goto G
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fc {
		goto G
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fd
	if fd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	fe = *(*int32)(unsafe.Add(a, uint32(H)+92))
	I = *(*int32)(unsafe.Add(a, uint32(fe)))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1
	if I == b1 {
		goto be
	}
	jc = m.G5
	if I != jc {
		goto bf
	}
be:
	ff = 0
	if I == ff {
		goto H
	}
	fg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fg {
		goto H
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fh
	if fh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	fk = 0
	J = fk
	K = fk
	b4 = ff
bg:
	Fn10204(m, H, b+28, b+24, b+20)
	a = m.M
	jd = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[38])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	je = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fm == 0 {
		goto bh
	}
	jf = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, b5, fl)
	a = m.M
	q = jf
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	b6 = 530
	if q != 0 {
		goto bj
	}
	aI = 0
	aJ = b6
I:
	fV = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = b4
	if a8 == 0 {
		goto J
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fW {
		goto J
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fX
	if fX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if K == 0 {
		goto K
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto K
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	if J == 0 {
		goto L
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f0 {
		goto L
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f1
	if f1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a9 == 0 {
		goto M
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f2 {
		goto M
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f3
	if f3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
M:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f4
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ba == f4 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
N:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f7
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bb == f7 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ga
	if aI == ga {
		r = H
		s = l
		k = n
		t = o
		u = p
		E = aJ
		goto c
	}
	bc = H
	bd = aI
	be = l
	bf = n
	bg = o
	bh = p
	bi = aJ
	goto ao
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	az = l0
	aN = b
	goto g
ap:
	if 1073741823 < b0 {
		aF = aZ
		goto j
	}
	e5 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e5
	if e5 != 0 {
		aF = aZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	aF = aZ
	goto j
e:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ek {
		el = bU
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ek + 1
	iF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	el = iF
bk:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = em
	iG = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[38])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if eo == em {
		goto bl
	}
	iI = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, bV, en)
	a = m.M
	y = iI
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	ep = 530
	if y == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = ep
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iK = m.G36
	iL = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[39])))
	if eq != iK {
		goto bn
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bW&1 == 0 {
		goto bo
	}
	iM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	z = iM
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if z == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = ep
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto aq
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey
	iW = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[38])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iX)+76))
	if eA == ey {
		goto bp
	}
	iY = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, bX, ez, z)
	a = m.M
	eB = iY
bq:
	if 0 <= eB {
		goto br
	}
	bc = l1
	bd = z
	be = D
	bf = h
	bg = w
	bh = x
	bi = 530
	goto ao
ar:
	hY = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[38])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if ds == 0 {
		goto bs
	}
	h0 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, bL, dr)
	a = m.M
	aT = h0
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	if aT != 0 {
		goto bu
	}
	l = d
	n = e
	o = f
	p = g
	A = 521
	goto b
p:
	i = l1
	j = 518
	goto a
bv:
	hW = m.G4
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	m.Env.PyErr_SetObject(m, hX, cj)
	a = m.M
	goto p
l:
	bK = 518
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		i = l1
		j = bK
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		i = l1
		j = bK
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	i = l1
	j = bK
	goto a
bw:
	hU = m.G4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	m.Env.PyErr_SetObject(m, hV, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ad = S
	goto l
a5:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dm
	if l2 == dm {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dn {
		aF = dl
		goto j
	}
	do = dn + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = do
	bZ = l2
	b0 = do
	aZ = dl
	goto ap
a4:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 == 0 {
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dk
	cd = l2
	ce = dk
	goto ae
a3:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bv
	hS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	bH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hS
	if l2 == 0 {
		G = l1
		ax = bH
		N = bI
		O = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < di {
		al = l1
		F = l2
		aK = bH
		L = dh
		U = bI
		V = bJ
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = di + 1
	al = l1
	F = l2
	aK = bH
	L = dh
	U = bI
	V = bJ
	goto B
a2:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hm
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hm
	if l2 != 0 {
		D = dg
		h = de
		w = dd
		x = df
		goto e
	}
	l = dg
	n = de
	o = dd
	p = df
	A = 527
	goto b
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hl
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hl
	if l2 != 0 {
		D = dc
		h = da
		w = c9
		x = db
		goto e
	}
	l = dc
	n = da
	o = c9
	p = db
	A = 525
	goto b
a0:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hk
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hk
	if l2 != 0 {
		d = c8
		e = c6
		f = c5
		g = c7
		goto ar
	}
	r = l1
	s = c8
	k = c6
	t = c5
	u = c7
	E = 519
	goto c
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cN {
		goto as
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO
	if cO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bD = hM
bx:
	ab = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ab == 0 {
		goto by
	}
	hN = m.G5
	if ab != hN {
		goto bz
	}
by:
	cP = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if cP != 0 {
		bD = cP
		goto bx
	}
	bE = 0
	aB = bE
	aC = bE
	aD = bE
bA:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS + 1
bB:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ap = m.Env.PyObject_VectorcallMethod(m, hQ, b+8, int32(-2147483647), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	cX = 519
	if ap == cW {
		r = l1
		s = aB
		k = aa
		t = aC
		u = aD
		E = cX
		goto c
	}
	cY = Fn10201(m, l0, ap, b+44)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	if cY == 1 {
		goto bC
	}
	if cY != 0 {
		r = l1
		s = aB
		k = aa
		t = aC
		u = aD
		E = cX
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c1 {
		goto av
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = c2
	if c2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = aB
	e = aa
	f = aC
	g = aD
	goto ar
aw:
	if 1073741823 < bB {
		aa = aR
		goto q
	}
	cM = bB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM
	if cM != 0 {
		aa = aR
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aa = aR
	goto q
aZ:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hL
	if l2 == 0 {
		ad = bz
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cK {
		aa = bz
		goto q
	}
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cL
	bA = l2
	bB = cL
	aR = bz
	goto aw
aY:
	hx = m.G5
	if l2 == hx {
		goto bD
	}
	cf = 511
	if l2 == 0 {
		i = l1
		j = cf
		goto a
	}
	hy = m.G1
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+77816)
	a = m.M
	i = l1
	j = cf
	goto a
bD:
	hB = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[41])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if ch == 0 {
		goto bE
	}
	hD = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, bw, cg)
	a = m.M
	R = hD
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R != 0 {
		goto bG
	}
	ay = l0
	aL = l1
	W = b
	aM = 518
	goto h
bE:
	hE = m.Env.PyObject_GetAttr(m, bw, cg)
	a = m.M
	R = hE
	goto bF
bG:
	hF = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[42])))
	X = m.Env.X_PyType_Lookup(m, ci, cj)
	a = m.M
	if X == 0 {
		goto bv
	}
	hG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(hG)+136))
	if ck != 0 {
		goto bH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		S = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cl + 1
	S = X
ax:
	hH = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[43])))
	Y = m.Env.X_PyType_Lookup(m, cn, co)
	a = m.M
	if Y == 0 {
		goto bw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+136))
	if cq != 0 {
		goto bI
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = Y
	cs = cp
bK:
	hJ = m.G43
	if cs == hJ {
		goto bL
	}
	aA = Z
	an = 0
	cx = b + 12
	cy = -2147483648
bM:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = Fn10021(m, aA, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if an == cz {
		goto P
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	cC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cC {
		goto ay
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cD
	if cD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cE
	if ao == cE {
		ad = S
		goto l
	}
	cF = Fn10201(m, l0, ao, b+44)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cG {
		goto az
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH
	if cH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if cF == 1 {
		goto bN
	}
	if cF != 0 {
		ad = S
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = by
	bB = hK
	aR = S
	goto aw
bH:
	cm = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, X, R, ci)
	a = m.M
	if cm == 0 {
		goto p
	}
	S = cm
	goto ax
bI:
	aO = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, Y, R, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO == 0 {
		ad = S
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Z = aO
	cs = hI
	goto bK
bL:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ct {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ct + 1
bO:
	cu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cu + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto aA
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aA:
	aA = aP
	an = bx
	cx = b + 8
	cy = 1
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto d
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ + 1
bQ:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cR + 1
bR:
	hO = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	aB = ab
	aC = bF
	aD = hO
	goto bA
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto d
bs:
	h1 = m.Env.PyObject_GetAttr(m, bL, dr)
	a = m.M
	aT = h1
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	h2 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[38])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	du = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if du == 0 {
		goto bS
	}
	h4 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, bM, dt)
	a = m.M
	v = h4
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	bN = 522
	if v == 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h6 = m.G36
	h7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[39])))
	if dv != h6 {
		goto bU
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bO&1 == 0 {
		goto bV
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	ar = aq
bX:
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dD
	ii = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[38])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if dF == dD {
		goto bY
	}
	ik = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, bP, dE, ar)
	a = m.M
	dG = ik
bZ:
	if dG < 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dH {
		goto aC
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dI
	if dI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	im = m.G36
	in = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[39])))
	if dJ != im {
		goto b0
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bQ&1 == 0 {
		goto b1
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dK + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	aE = as
b3:
	ix = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[44])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dQ == 0 {
		goto b4
	}
	iz = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bR, dP)
	a = m.M
	ag = iz
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	dR = 523
	if ag == 0 {
		l = d
		n = e
		o = f
		p = g
		A = dR
		goto b
	}
	dS = Fn10263(m, aE, ag)
	a = m.M
	if dS < 0 {
		l = d
		n = e
		o = f
		p = g
		A = dR
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dT {
		goto aD
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dU
	if dU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dV {
		goto aE
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW
	if dW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if dS == 0 {
		goto b6
	}
	if 1073741823 < aU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
b7:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dX
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	at = m.Env.PyObject_VectorcallMethod(m, iC, b+8, int32(-2147483647), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto aF
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0
	d1 = 525
	if at == d0 {
		l = d
		n = e
		o = f
		p = g
		A = d1
		goto b
	}
	d2 = Fn10201(m, l0, at, b+44)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		goto aG
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d4
	if d4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if d2 == 1 {
		goto b8
	}
	if d2 != 0 {
		l = d
		n = e
		o = f
		p = g
		A = d1
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d5 {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = d6
	if d6 != 0 {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	ej = bS
b9:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	D = d
	h = e
	w = f
	x = g
	goto e
bS:
	h5 = m.Env.PyObject_GetAttr(m, bM, dt)
	a = m.M
	v = h5
	goto bT
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	if ae == 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	ar = ae
	goto bX
ca:
	dz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if dx != 0 {
		goto cb
	}
	dA = dz
cc:
	ih = m.Env.PyLong_FromLong(m, dA+1)
	a = m.M
	ae = ih
	goto m
bU:
	id = m.G35
	if dv != id {
		goto cd
	}
	kk = *(*float64)(unsafe.Add(a, uint32(v)+8))
	ie = m.Env.PyFloat_FromDouble(m, base.F64_add(kk, float64(1)))
	a = m.M
	ae = ie
	goto m
bV:
	dx = bO & 2
	dy = int32(uint32(bO) >> 3)
	if dy == 1 {
		goto ca
	}
	if dy != 2 {
		goto ce
	}
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	hn = kc<<30 | kd
	if dx != 0 {
		goto cf
	}
	ho = hn
cg:
	h8 = m.Env.PyLong_FromLongLong(m, ho+1)
	a = m.M
	ae = h8
	goto m
ce:
	h9 = m.G36
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+48))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, v, aq)
	a = m.M
	ae = ic
	goto m
cf:
	ho = 0 - hn
	goto cg
cd:
	ig = m.Env.PyNumber_InPlaceAdd(m, v, aq)
	a = m.M
	ae = ig
	goto m
cb:
	dA = 0 - dz
	goto cc
bY:
	il = m.Env.PyObject_SetAttr(m, bP, dE, ar)
	a = m.M
	dG = il
	goto bZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	if af != 0 {
		aE = af
		goto b3
	}
	l = d
	n = e
	o = f
	p = g
	A = 523
	goto b
ch:
	dN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dL != 0 {
		goto ci
	}
	dO = dN
cj:
	iw = m.Env.PyLong_FromLong(m, dO+1)
	a = m.M
	af = iw
	goto n
b0:
	it = m.G35
	if dJ != it {
		goto ck
	}
	kl = *(*float64)(unsafe.Add(a, uint32(T)+8))
	iu = m.Env.PyFloat_FromDouble(m, base.F64_add(kl, float64(1)))
	a = m.M
	af = iu
	goto n
b1:
	dL = bQ & 2
	dM = int32(uint32(bQ) >> 3)
	if dM == 1 {
		goto ch
	}
	if dM != 2 {
		goto cl
	}
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(T)+16)))
	kf = int64(*(*uint32)(unsafe.Add(a, uint32(T)+12)))
	hp = ke<<30 | kf
	if dL != 0 {
		goto cm
	}
	hq = hp
cn:
	io = m.Env.PyLong_FromLongLong(m, hq+1)
	a = m.M
	af = io
	goto n
cl:
	ip = m.G36
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+48))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, T, as)
	a = m.M
	af = is
	goto n
cm:
	hq = 0 - hp
	goto cn
ck:
	iv = m.Env.PyNumber_Add(m, T, as)
	a = m.M
	af = iv
	goto n
ci:
	dO = 0 - dN
	goto cj
b4:
	iA = m.Env.PyObject_GetAttr(m, bR, dP)
	a = m.M
	ag = iA
	goto b5
b6:
	if 1073741823 < aU {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
co:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	au = m.Env.PyObject_VectorcallMethod(m, iE, b+8, int32(-2147483647), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		goto aH
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	ed = 527
	if au == ec {
		l = d
		n = e
		o = f
		p = g
		A = ed
		goto b
	}
	ee = Fn10201(m, l0, au, b+44)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ee == 1 {
		goto cp
	}
	if ee != 0 {
		l = d
		n = e
		o = f
		p = g
		A = ed
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eh {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ei
	if ei == 0 {
		ej = bT
		goto b9
	}
	D = d
	h = e
	w = f
	x = g
	goto e
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d7 {
		goto S
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d8
	if d8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto d
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	Fn10043(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto d
bl:
	iJ = m.Env.PyObject_GetAttr(m, bV, en)
	a = m.M
	y = iJ
	goto bm
cq:
	eu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if es != 0 {
		goto cr
	}
	ev = eu
cs:
	iV = m.Env.PyLong_FromLong(m, ev+-1)
	a = m.M
	z = iV
	goto k
bn:
	iS = m.G35
	if eq != iS {
		goto ct
	}
	km = *(*float64)(unsafe.Add(a, uint32(y)+8))
	iT = m.Env.PyFloat_FromDouble(m, base.F64_add(km, float64(-1)))
	a = m.M
	z = iT
	goto k
bo:
	es = bW & 2
	et = int32(uint32(bW) >> 3)
	if et == 1 {
		goto cq
	}
	if et != 2 {
		goto cu
	}
	kg = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	kh = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	hr = kg<<30 | kh
	if es != 0 {
		goto cv
	}
	hs = hr
cw:
	iN = m.Env.PyLong_FromLongLong(m, hs+-1)
	a = m.M
	z = iN
	goto k
cu:
	iO = m.G36
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+48))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	iR = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, y, er)
	a = m.M
	z = iR
	goto k
cv:
	hs = 0 - hr
	goto cw
ct:
	iU = m.Env.PyNumber_InPlaceSubtract(m, y, er)
	a = m.M
	z = iU
	goto k
cr:
	ev = 0 - eu
	goto cs
bp:
	iZ = m.Env.PyObject_SetAttr(m, bX, ez, z)
	a = m.M
	eB = iZ
	goto bq
br:
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eC {
		goto aJ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	if eD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eE + 1
cx:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	aW = m.Env.PyObject_VectorcallMethod(m, i1, b+8, int32(-2147483647), eF)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eG {
		goto aK
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eH
	if eH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if aW == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = 532
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eI {
		goto aL
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eJ
	if eJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	if aX == eL {
		goto T
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eM {
		goto T
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eN
	if eN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if w == 0 {
		goto U
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto U
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eP
	if eP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eS
	if h == eS {
		aF = bY
		goto j
	}
	i2 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[37])))
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(i3)+64))
	if eU != 0 {
		goto cy
	}
	i4 = m.Env.PyObject_Call(m, h, eT, int32(0))
	a = m.M
	ai = i4
aM:
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eW {
		goto aN
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	eY = 518
	if ai == 0 {
		i = l1
		j = eY
		goto a
	}
	eZ = Fn10201(m, l0, ai, b+44)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	if eZ == 1 {
		goto cz
	}
	if eZ != 0 {
		i = l1
		j = eY
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(e2)))
	bZ = e2
	b0 = jb
	aZ = bY
	goto ap
cy:
	i5 = m.G1
	i6 = m.Env.Py_EnterRecursiveCall(m, i5+19140)
	a = m.M
	if i6 != 0 {
		goto aP
	}
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, h, eT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eV != 0 {
		ai = eV
		goto aM
	}
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 != 0 {
		goto aP
	}
	i8 = m.G1
	i9 = m.G12
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	m.Env.PyErr_SetString(m, ja, i8+55227)
	a = m.M
aP:
	ai = 0
	goto aM
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto W
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	P = b
	goto d
bf:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fi + 1
cA:
	aG = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aG != 0 {
		goto cB
	}
	b3 = 0
aQ:
	J = b3
	K = b2
	b4 = I
	goto bg
cB:
	fj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fj {
		b3 = aG
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fj + 1
	b3 = aG
	goto aQ
bh:
	jg = m.Env.PyObject_GetAttr(m, b5, fl)
	a = m.M
	q = jg
	goto bi
bj:
	fn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jh = m.G36
	ji = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[39])))
	if fn != jh {
		goto cC
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b7&1 == 0 {
		goto cD
	}
	jj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	C = jj
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	if C == 0 {
		aI = q
		aJ = b6
		goto I
	}
	ft = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ft {
		goto aR
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fu
	if fu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	jt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[38])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if fx == fv {
		goto cE
	}
	jv = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, b8, fw, C)
	a = m.M
	fy = jv
cF:
	fz = 0
	if fy < fz {
		aI = fz
		aJ = b6
		goto I
	}
	fA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aS:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	fC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fC {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fC + 1
cG:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	aH = m.Env.PyObject_VectorcallMethod(m, jy, b+8, int32(-2147483647), b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	fD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fD {
		goto aT
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fE
	if fE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aH != 0 {
		goto cH
	}
	aI = b9
	aJ = 532
	goto I
cI:
	fr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if fp != 0 {
		goto cJ
	}
	fs = fr
cK:
	js = m.Env.PyLong_FromLong(m, fs+-1)
	a = m.M
	C = js
	goto o
cC:
	jp = m.G35
	if fn != jp {
		goto cL
	}
	kn = *(*float64)(unsafe.Add(a, uint32(q)+8))
	jq = m.Env.PyFloat_FromDouble(m, base.F64_add(kn, float64(-1)))
	a = m.M
	C = jq
	goto o
cD:
	fp = b7 & 2
	fq = int32(uint32(b7) >> 3)
	if fq == 1 {
		goto cI
	}
	if fq != 2 {
		goto cM
	}
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	kj = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	ht = ki<<30 | kj
	if fp != 0 {
		goto cN
	}
	hu = ht
cO:
	jk = m.Env.PyLong_FromLongLong(m, hu+-1)
	a = m.M
	C = jk
	goto o
cM:
	jl = m.G36
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+48))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	jo = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, q, fo)
	a = m.M
	C = jo
	goto o
cN:
	hu = 0 - ht
	goto cO
cL:
	jr = m.Env.PyNumber_InPlaceSubtract(m, q, fo)
	a = m.M
	C = jr
	goto o
cJ:
	fs = 0 - fr
	goto cK
cE:
	jw = m.Env.PyObject_SetAttr(m, b8, fw, C)
	a = m.M
	fy = jw
	goto cF
cH:
	fF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fF {
		goto aU
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fG
	if fG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	fH = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = b4
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	if a4 == fI {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
X:
	if K == 0 {
		goto Y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	if J == 0 {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a6 == 0 {
		goto aV
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if jz == av {
		goto aV
	}
	jA = m.Env.PyException_SetTraceback(m, a6, av)
	a = m.M
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = a6
	if a7 == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aa:
	if a5 == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	if av == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	r = H
	s = l
	k = n
	t = o
	u = p
	E = A
	goto c
bc:
	jG = m.G1
	jH = m.Env.Py_EnterRecursiveCall(m, jG+19140)
	a = m.M
	if jH != 0 {
		goto aW
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, k, aw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		ak = gm
		goto ak
	}
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		goto aW
	}
	jJ = m.G1
	jK = m.G12
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	m.Env.PyErr_SetString(m, jL, jJ+55227)
	a = m.M
aW:
	ak = 0
	goto ak
bd:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gw
	jN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	jP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jP
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto d
ba:
	jU = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	cb = jU
	goto bb
a8:
	j2 = m.G1
	j3 = m.Env.Py_EnterRecursiveCall(m, j2+19140)
	a = m.M
	if j3 != 0 {
		goto aX
	}
	gY = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, L, gW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gY != 0 {
		am = gY
		goto af
	}
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto aX
	}
	j5 = m.G1
	j6 = m.G12
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.Env.PyErr_SetString(m, j7, j5+55227)
	a = m.M
aX:
	am = 0
	goto af
a9:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if br == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g6 {
		goto ad
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g7
	if g7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	P = b
	goto d
}
func Fn11057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gK, b, bX, gL, aM, bY, bg, bZ, bh, b0, gM, gN, bi, b1, bj, b2 int32
	var aN, gO, gP, gQ, gR, gS, b3, bk, bl, b4, gT, b5, b6, bm, aa, ab int32
	var gU, gV, gW, gX, b7, c, d, F, b8, bn, gY, gZ, g0, g1, aO, g2 int32
	var b9, g3, ca, g4, cb, g5, g6, O, bo, bp, g7, as, cc, g8, g9, ha int32
	var bq, at, cd, ce, cf, hb, hc, au, cg, ch, aP, hd, he, ac, ci, cj int32
	var aQ, ck, cl, hf, cm, hg, cn, hh, hi, u, co, hj, hk, hl, hm, cp int32
	var cq, cr, cs, ct, br, hn, ho, hp, hq, ad, aR, ae, cu, cv, hr, cw int32
	var hs, cx, ht, hu, Q, cy, cz, bs, hv, cA, hw, hx, hy, hz, af, aS int32
	var ag, cB, cC, hA, hB, hC, hD, cD, cE, cF, cG, cH, cI, hE, cJ, hF int32
	var cK, hG, hH, v, hI, hJ, hK, hL, cL, cM, cN, cO, cP, cQ, hM, aT int32
	var hN, cR, hO, hP, R, cS, hQ, bt, hR, av, cT, cU, hS, hT, hU, cV int32
	var G, hV, cW, hW, cX, hX, hY, S, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, hZ, bu, h0, aw, da, db, h1, h2, h3, dc, H, h4 int32
	var dd, h5, de, h6, h7, D, df, dg, dh, h8, h9, aU, aV, di, dj, dk int32
	var dl, ax, ah, dm, dn, ia, ib, ay, do, dp, dq, dr, ds, dt, du, ic int32
	var dv, id, dw, ie, ig, l, dx, bv, dy, ih, ii, ai, bw, dz, dA, dB int32
	var ij, ik, il, im, in, io, ip, iq, dC, dD, ir, T, is, dE, it, iu int32
	var w, dF, dG, iv, iw, ix, iy, dH, dI, dJ, dK, dL, bx, x, iz, by int32
	var U, iA, dM, bz, dN, bA, dO, iB, P, n, o, iC, dP, iD, dQ, iE int32
	var iF, y, dR, iG, iH, i, dS, bB, dT, dU, dV, dW, aj, bC, dX, iI int32
	var iJ, iK, dY, dZ, d0, d1, iL, az, bD, d2, d3, ak, iM, aW, d4, d5 int32
	var p, d6, d7, d8, d9, iN, iO, iP, iQ, ea, aA, aB, iR, k, iS, V int32
	var iT, z, iU, iV, iW, aC, bE, bF, eb, ec, bG, bH, ed, bI, iX, bJ int32
	var ee, iY, ef, bK, eg, bL, bM, eh, ei, bN, ej, iZ, q, aX, i0, i1 int32
	var i2, i3, aY, ek, W, el, em, en, eo, aZ, ep, eq, er, es, et, eu int32
	var i4, ev, i5, i6, i7, i8, i9, ew, ex, ey, ez, ja, jb, jc, jd, je int32
	var jf, jg, eA, r, eB, eC, eD, jh, ji, a0, eE, eF, eG, eH, jj, eI int32
	var jk, bO, eJ, eK, bP, eL, eM, eN, bQ, eO, eP, eQ, eR, a1, eS, eT int32
	var jl, jm, jn, jo, jp, jq, bR, eU, eV, eW, eX, eY, eZ, a2, al, am int32
	var an, e0, jr, e1, js, e2, e3, e4, e5, e6, e7, aD, aE, e8, a3, e9 int32
	var fa, fb, fc, jt, fd, ju, fe, jv, jw, ff, fg, s, t, fh, jx, fi int32
	var jy, fj, jz, jA, X, fk, bS, jB, fl, jC, fm, jD, jE, ao, jF, jG int32
	var aF, fn, fo, fp, fq, fr, fs, ft, fu, fv, A, j, jH, fw, jI, fx int32
	var jJ, jK, E, fy, jL, jM, fz, a4, fA, jN, fB, jO, jP, jQ, bT, a5 int32
	var fC, fD, bU, fE, fF, jR, fG, jS, fH, jT, jU, bV, fI, ap, aG, Y int32
	var fJ, fK, fL, fM, jV, fN, jW, fO, jX, jY, fP, fQ, fR, fS, fT, bW int32
	var jZ, j0, aH, fU, fV, fW, fX, fY, fZ, f0, f1, f2, aq, f3, f4, f5 int32
	var j1, f6, j2, f7, j3, j4, f8, f9, ga, gb, gc, gd, ge, gf, gg, ar int32
	var aI, I, J, e, f, g, h, j5, gh, aJ, gi, gj, gk, gl, gm, a6 int32
	var Z, a7, a8, a9, gn, gp, gq, gr, ba, gs, gt, gu, K, L, N, gv int32
	var gw, B, C, gx, gy, bb, gz, gA, bc, gB, gC, aK, bd, j6, j7, j8 int32
	var be, gD, gE, bf, gF, gG, gH, aL int32
	var j9, ka, kb, gI, gJ int64
	var kc float64
	_, _ = gQ, j8
	gK = m.G0
	b = gK - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bX = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gL
	j9 = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j9
	if l3 == 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto j
	}
	if aM == 0 {
		goto O
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto P
	case 2:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 70159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 30144
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aN+122397, b)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf == 0 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gF {
		goto s
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gG
	if gG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	gH = m.G1
	Fn10781(m, gH+69890, 1060, gH+884)
	a = m.M
	aL = 0
l:
	m.G0 = b + 112
	return aL
j:
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gD {
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gE
	if gE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 70159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 30144
	j6 = m.G10
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, bd+122397, b+32)
	a = m.M
	goto j
aS:
	aK = aa + 2
	goto g
aT:
	aK = aa + 3
	goto g
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b8 + 1
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	gZ = m.G38
	if bn == gZ {
		goto n
	}
	if gY&134217728 != 0 {
		goto n
	}
	g0 = m.G38
	g1 = m.Env.PyType_IsSubtype(m, bn, g0)
	a = m.M
	if g1 != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = m.G82
	if aO == g2 {
		goto n
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	g3 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[50])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if cb == b9 {
		goto aV
	}
	g5 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, aO, ca)
	a = m.M
	O = g5
aW:
	bo = 0
	bp = 1063
	if O != 0 {
		goto aX
	}
	e = d
	f = 0
	g = bo
	h = bp
a:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gh = e
	aJ = j5
	gi = f
	gj = g
	gk = h
aY:
	if aJ == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gl {
		goto t
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gm
	if gm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	a6 = gh
	Z = gi
	a7 = gj
	a8 = gk
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == 0 {
		goto v
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gn {
		goto v
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gp
	if gp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gq {
		goto w
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto x
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gs {
		goto x
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gt
	if gt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
x:
	gu = m.G1
	Fn10781(m, gu+69890, a8, gu+884)
	a = m.M
	K = a6
	L = 0
	N = a7
h:
	if N == 0 {
		B = K
		C = L
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gv {
		B = K
		C = L
		goto d
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gw
	if gw != 0 {
		B = K
		C = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = K
	C = L
d:
	if B == 0 {
		goto y
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gx {
		goto y
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gy
	if gy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == 0 {
		goto z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gz {
		goto z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gA
	if gA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc == 0 {
		aL = C
		goto l
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gB {
		aL = C
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	if gC != 0 {
		aL = C
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aL = C
	goto l
Q:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bm = l2
		goto aZ
	}
	bk = l2
	bl = b + 56 + l2<<2
	b4 = b3
a0:
	gT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gT == 0 {
		aK = bk
		goto g
	}
	b5 = bk + 1
	b6 = b4 + -1
	if b6 != 0 {
		bk = b5
		bl = bl + 4
		b4 = b6
		goto a0
	}
	bm = b5
aZ:
	if uint32(l2+1) < 3 {
		goto m
	}
	aa = bm
	ab = b + 56 + bm<<2
a1:
	gU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gU == 0 {
		aK = aa
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gV != 0 {
		goto a2
	}
	aK = aa + 1
	goto g
aP:
	gR = m.G1
	gS = Fn10947(m, l3, bY, b+64, b+56, l2, aM, gR+70159)
	a = m.M
	if gS < 0 {
		goto j
	}
	goto Q
O:
	if l2 != 2 {
		goto aR
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b1 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	goto m
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	gM = m.G1
	gN = Fn10947(m, l3, bY, b+64, b+56, l2, aM, gM+70159)
	a = m.M
	if gN < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto Q
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bZ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bZ + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	goto P
a2:
	gW = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gW == 0 {
		goto aS
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gX == 0 {
		goto aT
	}
	b7 = aa + 4
	if b7 != 2 {
		aa = b7
		ab = ab + 16
		goto a1
	}
	goto m
c:
	a6 = d
	Z = 0
	a7 = I
	a8 = J
	goto u
n:
	hf = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[51])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cn == 0 {
		goto a7
	}
	hh = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	u = hh
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	co = 0
	if u != 0 {
		goto a9
	}
	I = co
	J = 1064
	goto c
aV:
	g6 = m.Env.PyObject_GetAttr(m, aO, ca)
	a = m.M
	O = g6
	goto aW
aX:
	g7 = m.G1
	as = m.Env.PyObject_Repr(m, O)
	a = m.M
	if as == 0 {
		cc = 0
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
		e = d
		f = O
		g = cc
		h = bp
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[52])))
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ha = m.G17
	if g9 != ha {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = as
bb:
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	cf = 1062
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[53])))
	au = m.Env.PyUnicode_Concat(m, hc, at)
	a = m.M
	if au != 0 {
		goto bc
	}
	e = d
	f = 0
	g = bo
	h = cf
	goto a
ba:
	bq = Fn10985(m, as, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	if bq == 0 {
		e = d
		f = O
		g = bo
		h = bp
		goto a
	}
	at = bq
	goto bb
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	ac = Fn10786(m, he, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	if ac == 0 {
		e = d
		f = aP
		g = 0
		h = cf
		goto a
	}
	aQ = 0
	Fn10831(m, ac, aQ, aQ, aQ)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	I = aQ
	J = 1062
	goto c
a7:
	hi = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	u = hi
	goto a8
a9:
	hj = m.G31
	if u == hj {
		goto V
	}
	hk = m.G30
	if u == hk {
		goto V
	}
	hl = m.G5
	if u != hl {
		goto bd
	}
V:
	hm = m.G31
	cr = base.B2i32(u == hm)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if cr == 0 {
		goto bf
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ho
	hp = m.G6
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	ad = Fn10786(m, hq, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	aR = 1065
	if ad == br {
		I = br
		J = aR
		goto c
	}
	ae = 0
	Fn10831(m, ad, ae, ae, ae)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		ar = ae
		aI = aR
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	if cv != 0 {
		ar = ae
		aI = aR
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ar = ae
	aI = aR
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	I = ar
	J = aI
	goto c
bd:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cp <= cq {
		cr = cq
		goto be
	}
	e = d
	f = cp
	g = 0
	h = 1064
	goto a
bf:
	hr = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[55])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cx == 0 {
		goto bg
	}
	ht = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	Q = ht
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if Q != 0 {
		goto bi
	}
	I = co
	J = 1066
	goto c
bg:
	hu = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	Q = hu
	goto bh
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	hv = m.G5
	if Q == hv {
		goto bj
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	af = Fn10786(m, hz, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	aS = 1067
	if af == cA {
		I = bs
		J = aS
		goto c
	}
	ag = 0
	Fn10831(m, af, ag, ag, ag)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		ar = ag
		aI = aS
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		ar = ag
		aI = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	I = ag
	J = aS
	goto c
bj:
	hA = m.G31
	if d == hA {
		goto Y
	}
	hB = m.G30
	if d == hB {
		goto Y
	}
	hC = m.G5
	if d != hC {
		goto bk
	}
Y:
	hD = m.G31
	cF = base.B2i32(d == hD)
bl:
	if cF != 0 {
		goto bm
	}
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		B = d
		C = cG
		goto d
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	B = d
	C = cI
	goto d
bk:
	cD = 0
	cE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cD <= cE {
		cF = cE
		goto bl
	}
	e = d
	f = cD
	g = 0
	h = 1068
	goto a
bm:
	hE = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[57])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if cK == 0 {
		goto bn
	}
	hG = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	v = hG
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto bp
	}
	I = bs
	J = 1071
	goto c
bn:
	hH = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	v = hH
	goto bo
bp:
	hI = m.G31
	if v == hI {
		goto Z
	}
	hJ = m.G30
	if v == hJ {
		goto Z
	}
	hK = m.G5
	if v != hK {
		goto bq
	}
Z:
	hL = m.G31
	cN = base.B2i32(v == hL)
br:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if cN == cQ {
		goto bs
	}
	hN = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[57])))
	if aT == 0 {
		goto bt
	}
	hO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	R = hO
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	if R != 0 {
		goto bv
	}
	I = 0
	J = 1072
	goto c
bq:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cL <= cM {
		cN = cM
		goto br
	}
	e = d
	f = cL
	g = 0
	h = 1071
	goto a
ab:
	gg = 0
	e = d
	f = gg
	g = gg
	h = 1072
	goto a
ac:
	gf = 0
	e = d
	f = gf
	g = gf
	h = 1073
	goto a
ad:
	f3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f3 {
		goto ae
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f4
	if f4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f5
	j1 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[57])))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(j2)+76))
	if f7 == f5 {
		goto bw
	}
	j3 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, c, f6, aq)
	a = m.M
	f8 = j3
bx:
	f9 = 0
	if f9 <= f8 {
		goto by
	}
	e = d
	f = f9
	g = 0
	h = bv
	goto a
bs:
	is = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[58])))
	if aT == 0 {
		goto bz
	}
	it = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	w = it
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	dF = 1077
	if w != 0 {
		goto bB
	}
	dG = 0
	e = d
	f = dG
	g = dG
	h = dF
	goto a
bt:
	hP = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	R = hP
	goto bu
bv:
	cS = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[59])))
	bt = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[60])))
	hR = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, bt, hR)
	a = m.M
	if av == 0 {
		goto bC
	}
	cT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cT {
		G = av
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cT + 1
	G = av
af:
	hV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[61])))
	hW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if cX == 0 {
		goto bD
	}
	hX = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, G, cW)
	a = m.M
	S = hX
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	cY = 1072
	if S != 0 {
		goto bF
	}
	e = d
	f = G
	g = 0
	h = cY
	goto a
bC:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bG
	}
	hS = m.G11
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, cU, hT)
	a = m.M
	if hU == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cV = Fn10802(m, bt)
	a = m.M
	if cV == 0 {
		goto ab
	}
	G = cV
	goto af
bD:
	hY = m.Env.PyObject_GetAttr(m, G, cW)
	a = m.M
	S = hY
	goto bE
bF:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto ag
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	c1 = 0
	c2 = Fn11058(m, R, S)
	a = m.M
	if !(c1 <= c2) {
		e = d
		f = c1
		g = 0
		h = cY
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c3 {
		goto ah
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c4
	if c4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	if c2 == c7 {
		goto p
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	c9 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[59])))
	bu = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[62])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hZ, bu, h0)
	a = m.M
	if aw == c8 {
		goto bH
	}
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < da {
		H = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = da + 1
	H = aw
aj:
	h4 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[63])))
	h5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if de == 0 {
		goto bI
	}
	h6 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, H, dd)
	a = m.M
	D = h6
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	df = 1073
	if D != 0 {
		goto bK
	}
	e = d
	f = H
	g = 0
	h = df
	goto a
p:
	ic = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[57])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if dw == 0 {
		goto bL
	}
	ie = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	l = ie
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	dx = 0
	bv = 1074
	if l != 0 {
		goto bN
	}
	e = d
	f = dx
	g = 0
	h = bv
	goto a
bH:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bO
	}
	h1 = m.G11
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_GivenExceptionMatches(m, db, h2)
	a = m.M
	if h3 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dc = Fn10802(m, bu)
	a = m.M
	if dc == 0 {
		goto ac
	}
	H = dc
	goto aj
bI:
	h7 = m.Env.PyObject_GetAttr(m, H, dd)
	a = m.M
	D = h7
	goto bJ
bK:
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	h8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h9 = m.G43
	if h8 == h9 {
		goto bP
	}
	ax = D
	ah = 0
	dm = b + 68
	dn = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ib
	ay = Fn10786(m, ax, dm, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if ah == 0 {
		goto A
	}
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto A
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ay != 0 {
		goto bR
	}
	e = d
	f = dq
	g = 0
	h = df
	goto a
bP:
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < di {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = di + 1
bS:
	dj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dj {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dj + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	ax = aV
	ah = aU
	dm = b + 64
	dn = 2
	goto bQ
bR:
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto p
bL:
	ig = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	l = ig
	goto bM
bN:
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ih = m.G36
	ii = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[65])))
	if dy != ih {
		goto bU
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bw&1 == 0 {
		goto bV
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aq = ai
	goto ad
i:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	if T != 0 {
		aq = T
		goto ad
	}
	e = d
	f = dx
	g = 0
	h = bv
	goto a
bX:
	dC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dA != 0 {
		goto bY
	}
	dD = dC
bZ:
	ir = m.Env.PyLong_FromLong(m, dD+1)
	a = m.M
	T = ir
	goto i
bU:
	io = m.G35
	if dy != io {
		goto b0
	}
	kc = *(*float64)(unsafe.Add(a, uint32(l)+8))
	ip = m.Env.PyFloat_FromDouble(m, base.F64_add(kc, float64(1)))
	a = m.M
	T = ip
	goto i
bV:
	dA = bw & 2
	dB = int32(uint32(bw) >> 3)
	if dB == 1 {
		goto bX
	}
	if dB != 2 {
		goto b1
	}
	ka = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	kb = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	gI = ka<<30 | kb
	if dA != 0 {
		goto b2
	}
	gJ = gI
b3:
	ij = m.Env.PyLong_FromLongLong(m, gJ+1)
	a = m.M
	T = ij
	goto i
b1:
	ik = m.G36
	il = *(*int32)(unsafe.Add(a, uint32(ik)+48))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.T0[im].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	T = in
	goto i
b2:
	gJ = 0 - gI
	goto b3
b0:
	iq = m.Env.PyNumber_InPlaceAdd(m, l, ai)
	a = m.M
	T = iq
	goto i
bY:
	dD = 0 - dC
	goto bZ
bz:
	iu = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	w = iu
	goto bA
bB:
	iv = m.G31
	if w == iv {
		goto an
	}
	iw = m.G30
	if w == iw {
		goto an
	}
	ix = m.G5
	if w != ix {
		goto b4
	}
an:
	iy = m.G31
	dJ = base.B2i32(w == iy)
b5:
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	if dJ == bx {
		goto b6
	}
	A = bx
	j = d
B:
	jH = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[58])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if fx == 0 {
		goto b7
	}
	jJ = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c, fw)
	a = m.M
	E = jJ
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	fy = 0
	if E != 0 {
		goto b9
	}
	a6 = j
	Z = fy
	a7 = A
	a8 = 1096
	goto u
b4:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto b5
	}
	e = d
	f = dH
	g = 0
	h = dF
	goto a
b6:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(x)+92))
	by = iz
ca:
	U = *(*int32)(unsafe.Add(a, uint32(by)))
	if U == 0 {
		goto cb
	}
	iA = m.G5
	if U != iA {
		goto cc
	}
cb:
	dM = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if dM != 0 {
		by = dM
		goto ca
	}
	bz = 0
	P = bz
	n = bz
	o = bz
cd:
	iC = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[66])))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if dQ == 0 {
		goto ce
	}
	iE = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	y = iE
cf:
	if y == 0 {
		goto ap
	}
	dR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dR + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	i = m.Env.PyObject_VectorcallMethod(m, iH, b+64, int32(-2147483646), int32(0))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(y)))
	if dS < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dW
	if i == dW {
		goto ap
	}
	aj = m.Env.PyMemoryView_FromObject(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	bC = 1089
	if aj == 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dX + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	iI = m.G5
	if i != iI {
		goto cj
	}
	aW = 0
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	p = m.Env.PySequence_GetSlice(m, aj, aW, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p == 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	iN = m.G31
	if p == iN {
		goto at
	}
	iO = m.G30
	if p == iO {
		goto at
	}
	iP = m.G5
	if p != iP {
		goto ck
	}
at:
	iQ = m.G31
	e0 = base.B2i32(p == iQ)
cl:
	if e0 != 0 {
		goto cm
	}
	jr = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < e1 {
		goto cn
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = e1 + 1
cn:
	aD = p
	aE = i
co:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = P
	if a3 == 0 {
		goto E
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e9 {
		goto E
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fa
	if fa != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fb {
		goto F
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fc
	if fc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	jt = m.G5
	if o == 0 {
		K = aD
		L = jt
		N = aE
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(o)))
	ju = m.G5
	if 1073741823 < fd {
		K = aD
		L = ju
		N = aE
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fe
	jv = m.G5
	if fe != 0 {
		K = aD
		L = jv
		N = aE
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	jw = m.G5
	K = aD
	L = jw
	N = aE
	goto h
cc:
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dN + 1
cp:
	bA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dO + 1
cq:
	iB = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	P = U
	n = bA
	o = iB
	goto cd
ce:
	iF = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	y = iF
	goto cf
e:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
cr:
	jx = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[68])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fj == 0 {
		goto cs
	}
	jz = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, c, fi)
	a = m.M
	X = jz
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	fk = 0
	bS = 1093
	if X != 0 {
		goto cu
	}
	e = t
	f = fk
	g = s
	h = bS
	goto a
au:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = ff
	t = fg
	goto e
f:
	Fn10783(m, x, n, P, o)
	a = m.M
	e = al
	f = 0
	g = am
	h = an
	goto a
ap:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if aB == aA {
		k = aA
		goto cv
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	k = iR
cv:
	iS = m.G80
	V = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = m.G79
	if k == V {
		W = aB
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(iT)))
	if k == z {
		W = aB
		goto G
	}
	iU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < iV {
		goto av
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if iW&64 == 0 {
		goto av
	}
	if V == 0 {
		goto cw
	}
	aC = 1
	if k == V {
		q = aC
		goto b
	}
	if k == z {
		q = aC
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bE != 0 {
		goto cx
	}
	bF = k
cy:
	if bF == 0 {
		goto cz
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if eb != V {
		bF = eb
		goto cy
	}
	q = aC
b:
	aX = q
H:
	aY = aB
	ek = aX
cA:
	if ek == 0 {
		goto cB
	}
	W = aY
G:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = el
	if W == el {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < em {
		goto I
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	if en != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = P
	if aZ == 0 {
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ep {
		goto J
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eq
	if eq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	et = 0
	if o != 0 {
		goto cC
	}
	s = et
	t = d
	goto e
ch:
	bB = dS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB == 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dU = bB
cE:
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto C
cD:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT
	goto cE
cj:
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+87)))
	if iK&1 == 0 {
		goto cF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dZ = int32(uint32(dY) >> 3)
	switch dZ {
	case 0:
		aW = dZ
		goto D
	case 1:
		goto cG
	default:
	}
	iL = m.Env.PyLong_AsSsize_t(m, i)
	a = m.M
	ak = iL
q:
	if ak != -1 {
		aW = ak
		goto D
	}
cH:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM != 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	aW = -1
	goto D
cF:
	az = m.Env.PyNumber_Index(m, i)
	a = m.M
	if az == 0 {
		goto cH
	}
	bD = Fn11059(m, az)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		ak = bD
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d3
	if d3 != 0 {
		ak = bD
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ak = bD
	goto q
cG:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dY&2 != 0 {
		goto cI
	}
	d1 = d0
cJ:
	ak = d1
	goto q
cI:
	d1 = 0 - d0
	goto cJ
ck:
	ea = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ea {
		e0 = ea
		goto cl
	}
	al = p
	am = i
	an = 1090
	goto f
aw:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(eX))) = a2
	*(*int32)(unsafe.Add(a, uint32(eZ))) = a2
	*(*int32)(unsafe.Add(a, uint32(eW))) = a2
	al = d
	am = a2
	an = eY
	goto f
cK:
	eU = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eU
	eV = 0
	if eU != 0 {
		s = eV
		t = d
		goto e
	}
	ff = eV
	fg = d
	goto au
cB:
	if aY != 0 {
		goto cL
	}
	ev = 0
cM:
	i5 = m.G75
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.G74
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = Fn10835(m, ev, i8, i6)
	a = m.M
	if i9 == 0 {
		goto cN
	}
	ew = m.G1
	Fn10781(m, ew+69890, 1080, ew+884)
	a = m.M
	ex = b + 108
	ey = b + 100
	ez = b + 104
	Fn10782(m, x, ex, ey, ez)
	a = m.M
	ja = m.Env.PyThreadState_Get(m)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10827(m, ja, jb, jc, jd)
	a = m.M
	eW = ez
	eX = ey
	eY = 1084
	eZ = ex
	goto aw
av:
	i0 = m.Env.PyErr_GivenExceptionMatches(m, k, V)
	a = m.M
	if i0 == 0 {
		goto cO
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	W = i1
	goto G
cw:
	ef = 1
	if k == z {
		q = ef
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bK == 0 {
		goto cP
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 1 <= eg {
		goto cQ
	}
	aX = 0
	goto H
cz:
	iX = m.G14
	if V == iX {
		q = aC
		goto b
	}
	bJ = k
cR:
	if bJ == 0 {
		goto cS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if ee != z {
		bJ = ee
		goto cR
	}
	q = aC
	goto b
cx:
	ec = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if !(1 <= ec) {
		aX = 0
		goto H
	}
	bG = bE + 16
	bH = ec + -1
cT:
	ed = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = base.B2i32(ed == V) | base.B2i32(ed == z)
	if bI != 0 {
		q = bI
		goto b
	}
	if bH != 0 {
		bG = bG + 4
		bH = bH + -1
		goto cT
	}
	q = bI
	goto b
cS:
	iY = m.G14
	aX = base.B2i32(z == iY)
	goto H
cP:
	bN = k
cU:
	if bN == 0 {
		goto cV
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if ej != z {
		bN = ej
		goto cU
	}
	q = ef
	goto b
cQ:
	bL = bK + 16
	bM = eg + -1
cW:
	eh = *(*int32)(unsafe.Add(a, uint32(bL)))
	ei = base.B2i32(eh == z)
	if eh == z {
		q = ei
		goto b
	}
	if bM != 0 {
		bL = bL + 4
		bM = bM + -1
		goto cW
	}
	q = ei
	goto b
cV:
	iZ = m.G14
	q = base.B2i32(z == iZ)
	goto b
cO:
	i2 = m.Env.PyErr_GivenExceptionMatches(m, k, z)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aY = i3
	ek = i2
	goto cA
cC:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if eu <= 1073741823 {
		goto cK
	}
	s = et
	t = d
	goto e
cL:
	i4 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ev = i4
	goto cM
cN:
	je = m.G70
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = Fn10780(m, x, jf)
	a = m.M
	if jg == 0 {
		al = d
		am = 0
		an = 1080
		goto f
	}
	eA = m.G1
	Fn10781(m, eA+69890, 1080, eA+884)
	a = m.M
	Fn10782(m, x, b+104, b+100, b+108)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eB {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eB + 1
cX:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	eD = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a0 = m.Env.PyObject_VectorcallMethod(m, ji, b+64, int32(-2147483645), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto ax
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if a0 == 0 {
		goto cZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto ay
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ay:
	jj = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < eI {
		goto c0
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = eI + 1
c0:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eL {
		goto aA
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM
	if eM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if eN < 1073741824 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
L:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eR
	aD = d
	aE = eR
	goto co
cZ:
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn10976(m, a1, b+84, b+80, b+76)
	a = m.M
	Fn10782(m, a1, b+96, b+92, b+88)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10783(m, a1, jl, jm, jn)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10827(m, a1, jo, jp, jq)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	eW = b + 76
	eX = b + 80
	eY = 1086
	eZ = b + 84
	goto aw
c1:
	bQ = eN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ == 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eP = bQ
c3:
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto L
c2:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eO {
		goto L
	}
	eP = eO
	goto c3
cm:
	if n == 0 {
		goto M
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e2 {
		goto M
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e3
	if e3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if P == 0 {
		goto N
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto N
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	if o == 0 {
		s = i
		t = p
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e6 {
		s = i
		t = p
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e7
	if e7 == 0 {
		ff = i
		fg = p
		goto au
	}
	s = i
	t = p
	goto e
cs:
	jA = m.Env.PyObject_GetAttr(m, c, fi)
	a = m.M
	X = jA
	goto ct
cu:
	jB = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[71])))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fm == 0 {
		goto c4
	}
	jD = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	ao = jD
c5:
	if ao != 0 {
		goto c6
	}
	e = t
	f = fk
	g = s
	h = bS
	goto a
c4:
	jE = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	ao = jE
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fp {
		goto aD
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fq
	if fq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fs {
		goto aE
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ft
	if ft != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aE:
	if aF == 0 {
		e = t
		f = fr
		g = s
		h = bS
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		A = s
		j = t
		goto B
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fv
	if fv != 0 {
		A = s
		j = t
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	A = s
	j = t
	goto B
b7:
	jK = m.Env.PyObject_GetAttr(m, c, fw)
	a = m.M
	E = jK
	goto b8
b9:
	jL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jM = m.G20
	if jL != jM {
		goto c7
	}
	fz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fz <= a4 {
		goto aF
	}
	if a4 <= fz>>1 {
		goto aF
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fA + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a4 + 1
	jN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(jN+a4<<2))) = j
r:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fE {
		goto aG
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fF
	if fF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aG:
	jR = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[73])))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if fH == 0 {
		goto c9
	}
	jT = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, c, fG)
	a = m.M
	bV = jT
da:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	if bV != 0 {
		goto db
	}
	a6 = j
	Z = fy
	a7 = A
	a8 = 1097
	goto u
aH:
	e = j
	f = f2
	g = A
	h = 1096
	goto a
c7:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	bT = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, jQ, b+64, int32(-2147483646), bT)
	a = m.M
	if a5 == bT {
		f2 = bT
		goto aH
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto r
aF:
	fB = 0
	jO = m.Env.PyList_Append(m, E, j)
	a = m.M
	if fB <= jO {
		goto r
	}
	f2 = fB
	goto aH
c9:
	jU = m.Env.PyObject_GetAttr(m, c, fG)
	a = m.M
	bV = jU
	goto da
db:
	fI = m.Env.PyObject_Size(m, j)
	a = m.M
	if fI == -1 {
		goto aI
	}
	ap = m.Env.PyLong_FromSsize_t(m, fI)
	a = m.M
	if ap == 0 {
		goto aI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Y = Fn11060(m, aG, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	if Y != 0 {
		goto dc
	}
	gh = j
	aJ = aG
	gi = ap
	gj = A
	gk = 1097
	goto aY
aI:
	e = j
	f = 0
	g = A
	h = 1097
	goto a
dc:
	fJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	jV = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[73])))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if fO == 0 {
		goto dd
	}
	jX = m.T0[fO].(func(*base.Module, int32, int32, int32) int32)(m, c, fN, Y)
	a = m.M
	fP = jX
de:
	fQ = 0
	if fQ <= fP {
		goto df
	}
	e = j
	f = fQ
	g = A
	h = 1097
	goto a
dd:
	jY = m.Env.PyObject_SetAttr(m, c, fN, Y)
	a = m.M
	fP = jY
	goto de
df:
	fR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fR {
		goto aL
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fS
	if fS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fT {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fT + 1
dg:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, j0, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto aM
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fV
	if fV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if aH == 0 {
		e = j
		f = bW
		g = A
		h = 1098
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto aN
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fY = m.G5
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < fZ {
		f1 = fY
		goto dh
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = fZ + 1
	f1 = f0
dh:
	K = j
	L = f1
	N = A
	goto h
bw:
	j4 = m.Env.PyObject_SetAttr(m, c, f6, aq)
	a = m.M
	f8 = j4
	goto bx
by:
	ga = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ga {
		goto aO
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gb
	if gb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		B = d
		C = gc
		goto d
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	B = d
	C = ge
	goto d
}
func Fn11954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ho, b, cS, hp, cT, bY, bZ, cU, b0, cV, b1, hq, hr, cW, a5, cX int32
	var b2, hs, a6, ht, hu, hv, a7, cY, cZ, a8, c0, b3, b4, c1, a9, c2 int32
	var R, k, c, c3, F, c4, hw, hx, hy, al, hz, c5, c6, c7, hA, hB int32
	var hC, ba, c8, c9, da, db, hD, hE, am, b5, dc, dd, de, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, df, dg, hN, an, b6, bb, dh, di, hO, dj, hP int32
	var b7, hQ, av, dk, dl, hR, hS, hT, dm, G, hU, dn, hV, do, hW, hX int32
	var H, aw, dp, dq, hY, hZ, b8, b9, dr, ds, dt, du, ao, ax, dv, dw int32
	var dx, bc, dy, dz, dA, dB, dC, dD, L, dE, h0, h1, h2, h3, dF, bd int32
	var h4, h5, z, dG, dH, h6, h7, h8, h9, dI, dJ, dK, dL, dM, dN, ca int32
	var ia, ib, A, dO, dP, ic, id, ie, ig, dQ, dR, ap, dS, ih, ii, ij int32
	var ik, il, im, in, dT, dU, dV, dW, dX, cb, io, ip, B, dY, dZ, iq int32
	var ir, is, it, d0, d1, d2, d3, d4, be, N, iu, iv, C, d5, d6, d7 int32
	var iw, cc, ix, ay, d8, d9, iy, iz, iA, ea, q, iB, iC, iD, cd, ce int32
	var eb, ec, ed, ee, aq, az, ef, eg, iE, eh, bf, ei, ej, ek, el, cf int32
	var em, en, S, eo, iF, iG, iH, ep, iI, iJ, eq, bg, er, es, et, eu int32
	var ev, ew, ex, ey, bh, iK, iL, T, ez, eA, eB, iM, iN, I, iO, eC int32
	var iP, iQ, iR, cg, iS, iT, ch, ci, eD, eE, eF, eG, cj, eH, eI, aA int32
	var iU, bi, eJ, eK, ck, eL, eM, U, eN, iV, iW, iX, eO, iY, iZ, eP int32
	var bj, eQ, eR, eS, eT, eU, eV, eW, eX, f, O, eY, i0, i1, i2, i3 int32
	var P, i4, eZ, i5, i6, i7, bk, cl, e0, e1, cm, e2, e3, e4, i8, i9 int32
	var ja, cn, e5, e6, aB, e7, co, cp, cq, jb, jc, cr, e8, jd, je, cs int32
	var jf, jg, ct, e9, fa, bl, e, fb, l, fc, jh, ji, jj, jk, jl, jm int32
	var jn, cu, fd, fe, jo, cv, bm, n, cw, ff, jp, d, fg, fh, fi, fj int32
	var fk, jq, jr, D, fl, fm, fn, aC, js, jt, ju, jv, fo, fp, fq, fr int32
	var fs, ft, jw, cx, jx, aD, fu, fv, jy, jz, jA, fw, J, jB, fx, jC int32
	var fy, jD, jE, E, fz, fA, fB, jF, fC, jG, fD, jH, jI, ar, fE, fF int32
	var jJ, jK, cy, fG, jL, jM, jN, fH, jO, fI, jP, jQ, cz, fJ, fK, jR int32
	var jS, cA, fL, fM, fN, fO, jT, fP, fQ, jU, jV, bn, fR, fS, jW, jX int32
	var fT, fU, fV, as, jY, jZ, cB, cC, fW, fX, fY, fZ, at, f0, aE, f1 int32
	var f2, aF, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, o, ge, bo int32
	var gf, j0, j1, gg, j2, j3, cD, g, p, gh, bp, gi, j4, j5, j6, j7 int32
	var gj, j8, gk, j9, ka, r, kb, kc, kd, ke, gl, gm, gn, gp, gq, gr int32
	var gs, kf, kg, au, gt, gu, V, gv, kh, ki, kj, gw, kk, kl, bq, gx int32
	var gy, gz, gA, W, gB, km, kn, ko, gC, kp, kq, br, gD, gE, gF, gG int32
	var bs, bt, bu, gH, gI, aG, aH, aI, aJ, gJ, gK, gL, gM, bv, bw, gN int32
	var gO, cE, gP, gQ, gR, gS, cF, kr, ks, bx, gT, gU, gV, gW, gX, gY int32
	var gZ, cG, cH, cI, by, X, Y, Z, aa, ab, ac, ad, ae, cJ, cK, bz int32
	var cL, cM, cN, cO, cP, cQ, g0, g1, bA, bB, bC, bD, bE, bF, bG, bH int32
	var g2, g3, aK, aL, aM, aN, aO, aP, aQ, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, g4, g5, bQ, bR, bS, bT, bU, bV, af, g6, g7, cR, g8, h, i int32
	var j, s, t, u, v, w, x, g9, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, ha, hb, ag, ah, ai, aj, ak, hc, hd, he, hf, Q int32
	var K, y, hg, hh, bW, hi, hj, bX, hk, hl, a3, a4 int32
	var kt, ku, kv, hm, hn int64
	var kw float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hy, hz, hC, h2, ij, iH, iR, iX, i2, ja, jj, j6, kj, ko
	ho = m.G0
	b = ho - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	cS = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hp
	kt = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kt
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto K
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bY < 0 {
		goto r
	}
	if bY == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 59923
	hz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a5
	}
	c5 = al + 6181
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	if l2 < 1 {
		goto a7
	}
	c6 = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c6
	if l2 < 1 {
		goto a9
	}
	c7 = al + 30144
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, al+122397, b)
	a = m.M
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ba == 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	da = m.G1
	Fn11698(m, da+59902, 838, da+1643)
	a = m.M
	a3 = 0
	a4 = b
h:
	m.G0 = a4 + 272
	return a3
e:
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto N
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	bW = *(*int32)(unsafe.Add(a, uint32(y)+248))
	if bW == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
t:
	bX = *(*int32)(unsafe.Add(a, uint32(y)+252))
	if bX == 0 {
		a3 = K
		a4 = y
		goto h
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hk {
		a3 = K
		a4 = y
		goto h
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hl
	if hl != 0 {
		a3 = K
		a4 = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	a3 = K
	a4 = y
	goto h
i:
	if ak == 0 {
		goto u
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hc {
		goto u
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hd
	if hd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if aj == 0 {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < he {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hf
	if hf != 0 {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = ag
	K = ah
	y = ai
	goto e
v:
	ha = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ha {
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		goto i
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hb
	if hb != 0 {
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
	goto i
j:
	if aW == 0 {
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		goto i
	}
	aX = aR
	aY = aS
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
	goto v
b:
	g9 = m.G1
	Fn11698(m, g9+59902, x, g9+1643)
	a = m.M
	aR = s
	aS = 0
	aT = t
	aU = u
	aV = v
	aW = w
	goto j
a:
	s = c
	t = b
	u = 0
	v = h
	w = i
	x = j
	goto b
w:
	g8 = 0
	h = g8
	i = g8
	j = cR
	goto a
x:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b6
	if bb == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	hO = m.G5
	if R == hO {
		goto k
	}
	dj = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[78])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[79])))
	hQ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hP, b7, hQ)
	a = m.M
	if av == 0 {
		goto bb
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		G = av
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
	G = av
O:
	hU = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[80])))
	hV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if do == 0 {
		goto bc
	}
	hW = m.T0[do].(func(*base.Module, int32, int32) int32)(m, G, dn)
	a = m.M
	H = hW
bd:
	if H != 0 {
		goto be
	}
	aw = 0
	bA = G
	bB = c
	bC = aw
	bD = aw
	bE = 843
	bF = aw
	bG = aw
	bH = aw
bf:
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g2 {
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		aQ = bH
		goto z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g3
	if g3 != 0 {
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		aQ = bH
		goto z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aK = bB
	aL = bC
	aM = bD
	aN = bE
	aO = bF
	aP = bG
	aQ = bH
z:
	if aP == 0 {
		bQ = aK
		bR = b
		bS = aL
		bT = aM
		bU = aN
		bV = aO
		af = aQ
		goto A
	}
	bI = aK
	bJ = b
	bK = aL
	bL = aM
	bM = aN
	bN = aO
	bO = aP
	bP = aQ
bg:
	g4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g4 {
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = bN
		af = bP
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g5
	if g5 != 0 {
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = bN
		af = bP
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bQ = bI
	bR = bJ
	bS = bK
	bT = bL
	bU = bM
	bV = bN
	af = bP
A:
	if af == 0 {
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	s = bQ
	t = bR
	u = bV
	v = bT
	w = bS
	x = bU
	goto b
P:
	cR = 840
	goto w
bh:
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hD = m.G36
	hE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[81])))
	if db != hD {
		goto bi
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b5&1 == 0 {
		goto bj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dc {
		b6 = am
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dc + 1
	b6 = am
	goto x
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bk:
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if F != 0 {
		goto bh
	}
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c4 + 89774
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, c4+76502, b+32)
	a = m.M
	goto P
K:
	switch l2 + -1 {
	case 0:
		b3 = 0
		goto Q
	case 1:
		goto bl
	default:
		goto a4
	}
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if a7 == 0 {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cY {
		goto g
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cZ
	if cZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto g
L:
	b1 = 0
	hq = m.G1
	hr = Fn11866(m, l3, l1+l2<<2, b+256, b1, b+248, l2, bY, hq+59923, b1)
	a = m.M
	if hr < b1 {
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cW != 0 {
		b2 = cW
		goto bm
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a5
	b2 = a5
bm:
	if l2 != 0 {
		R = b2
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if hs != 0 {
		R = b2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+240))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a6 + 59923
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a6 + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a6 + 122975
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, a6+122397, b+224)
	a = m.M
	goto r
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cV {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cV + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b0
	goto L
a3:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cU + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bZ
	goto M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c1 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b4
	if b3 != 0 {
		R = b3
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a9
	R = a9
	goto l
bl:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c0 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a8
	b3 = a8
	goto Q
a5:
	c5 = al + 7131
	goto a6
a7:
	c6 = 1
	goto a8
a9:
	c7 = al + 122975
	goto ba
f:
	if an != 0 {
		b6 = an
		goto x
	}
	goto P
bt:
	df = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dd != 0 {
		goto bu
	}
	dg = df
bv:
	hN = m.Env.PyLong_FromLong(m, dg+1)
	a = m.M
	an = hN
	goto f
bi:
	hK = m.G35
	if db != hK {
		goto bw
	}
	kw = *(*float64)(unsafe.Add(a, uint32(F)+8))
	hL = m.Env.PyFloat_FromDouble(m, base.F64_add(kw, float64(1)))
	a = m.M
	an = hL
	goto f
bj:
	dd = b5 & 2
	de = int32(uint32(b5) >> 3)
	if de == 1 {
		goto bt
	}
	if de != 2 {
		goto bx
	}
	ku = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	kv = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	hm = ku<<30 | kv
	if dd != 0 {
		goto by
	}
	hn = hm
bz:
	hF = m.Env.PyLong_FromLongLong(m, hn+1)
	a = m.M
	an = hF
	goto f
bx:
	hG = m.G36
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+48))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, F, am)
	a = m.M
	an = hJ
	goto f
by:
	hn = 0 - hm
	goto bz
bw:
	hM = m.Env.PyNumber_InPlaceAdd(m, F, am)
	a = m.M
	an = hM
	goto f
bu:
	dg = 0 - df
	goto bv
C:
	cR = 843
	goto w
k:
	L = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if L != 0 {
		goto bA
	}
	dE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE + 36187
	h0 = m.G15
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, dE+76502, b+48)
	a = m.M
	cR = 845
	goto w
bb:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bB
	}
	hR = m.G11
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, dl, hS)
	a = m.M
	if hT == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	dm = Fn11701(m, b7)
	a = m.M
	if dm == 0 {
		goto C
	}
	G = dm
	goto O
bc:
	hX = m.Env.PyObject_GetAttr(m, G, dn)
	a = m.M
	H = hX
	goto bd
be:
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	hY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hZ = m.G43
	if hY == hZ {
		goto bC
	}
	ao = 0
	ax = H
	dv = b + 260
	dw = -2147483646
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ao
	dx = 0
	bc = Fn11686(m, ax, dv, dw, dx)
	a = m.M
	if ao == dx {
		goto D
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dy {
		goto D
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	if dz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	dA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dA {
		goto S
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dB
	if dB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	if bc == 0 {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto k
bC:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dr {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dr + 1
bE:
	ds = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ds + 1
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	ao = b9
	ax = b8
	dv = b + 256
	dw = 3
	goto bD
bA:
	h3 = m.G5
	if L == h3 {
		goto U
	}
	dF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dF + 1
bG:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bd
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = L
	z = m.Env.PyObject_VectorcallMethod(m, h5, b+256, int32(-2147483647), bd)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if z != 0 {
		goto bH
	}
	h = 0
	i = bd
	j = 845
	goto a
W:
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g0 {
		goto X
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g1
	if g1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	if cJ == 0 {
		aK = cK
		aL = cL
		aM = cM
		aN = cN
		aO = cO
		aP = cP
		aQ = cQ
		goto z
	}
	bA = cJ
	bB = cK
	bC = cL
	bD = cM
	bE = cN
	bF = cO
	bG = cP
	bH = cQ
	goto bf
c:
	cJ = X
	cK = Y
	bz = Z
	cL = aa
	cM = ab
	cN = ac
	cO = ad
	cP = ae
	cQ = 0
	goto W
E:
	by = 0
	X = by
	Y = c
	Z = cG
	aa = cH
	ab = by
	ac = cI
	ad = by
	ae = by
	goto c
Y:
	gQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gQ {
		goto Z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gR
	if gR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	if gP != 0 {
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gS + 1
bI:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	bx = m.Env.PyObject_VectorcallMethod(m, ks, b+256, int32(-2147483647), cF)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto aa
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gU
	if gU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if bx != 0 {
		goto bJ
	}
	h = 0
	i = cF
	j = 848
	goto a
bK:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ap != 0 {
		goto bL
	}
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS + 23920
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, dS+76502, b+64)
	a = m.M
	dV = bd
bM:
	h = 0
	i = dV
	j = 851
	goto a
U:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bN:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ca
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	A = m.Env.PyObject_VectorcallMethod(m, ib, b+256, int32(-2147483647), ca)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto ab
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if A != 0 {
		goto bO
	}
	h = 0
	i = ca
	j = 846
	goto a
bH:
	h6 = m.G31
	if z == h6 {
		goto ac
	}
	h7 = m.G30
	if z == h7 {
		goto ac
	}
	h8 = m.G5
	if z != h8 {
		goto bP
	}
ac:
	h9 = m.G31
	dK = base.B2i32(z == h9)
bQ:
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	if dK == 0 {
		goto bK
	}
	goto U
bP:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bQ
	}
	cG = z
	cH = dI
	cI = 845
	goto E
bO:
	ic = m.G31
	if A == ic {
		goto ae
	}
	id = m.G30
	if A == id {
		goto ae
	}
	ie = m.G5
	if A != ie {
		goto bR
	}
ae:
	ig = m.G31
	gP = base.B2i32(A == ig)
	goto Y
bR:
	dQ = 0
	dR = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dQ <= dR {
		gP = dR
		goto Y
	}
	cG = A
	cH = dQ
	cI = 846
	goto E
af:
	if dW != 0 {
		f = 0
		goto ag
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bS:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cb
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	B = m.Env.PyObject_VectorcallMethod(m, ip, b+256, int32(-2147483647), cb)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ah
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if B != 0 {
		goto bT
	}
	h = 0
	i = cb
	j = 852
	goto a
bL:
	ik = m.G31
	if ap == ik {
		goto ai
	}
	il = m.G30
	if ap == il {
		goto ai
	}
	im = m.G5
	if ap != im {
		goto bU
	}
ai:
	in = m.G31
	dW = base.B2i32(ap == in)
	goto af
bU:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if dT <= dU {
		dW = dU
		goto af
	}
	dV = dT
	goto bM
F:
	h = cE
	i = C
	j = 858
	goto a
aj:
	h = gO
	i = T
	j = 864
	goto a
ak:
	aR = c
	aS = gN
	aT = b
	aU = 0
	aV = 0
	aW = T
	goto j
n:
	X = 0
	Y = d
	Z = l
	aa = f
	ab = e
	ac = bv
	ad = bw
	ae = aC
	goto c
al:
	bv = 881
	bw = n
	goto n
am:
	cJ = 0
	cK = d
	bz = l
	cL = f
	cM = e
	cN = gM
	cO = n
	cP = aC
	cQ = E
	goto W
o:
	gJ = m.G5
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if gK <= 1073741823 {
		goto bV
	}
	aR = aH
	aS = gJ
	aT = b
	aU = aI
	aV = aJ
	aW = aG
	goto j
an:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	aG = gH
	aH = g
	aI = p
	aJ = e
	goto o
p:
	aG = f
	aH = bs
	aI = bt
	aJ = bu
	goto o
bW:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l != 0 {
		goto bX
	}
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc + 51241
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, fc+76502, b+96)
	a = m.M
	s = c
	t = b
	u = bl
	v = e
	w = f
	x = 873
	goto b
ao:
	fb = 0
	bs = c
	bt = fb
	bu = fb
	goto p
q:
	bl = 0
	e = m.Env.PyList_New(m, bl)
	a = m.M
	if e != 0 {
		goto bW
	}
	s = c
	t = b
	u = bl
	v = 0
	w = f
	x = 871
	goto b
ap:
	if fa == 0 {
		goto ao
	}
	goto q
aq:
	e9 = 0
	if e9 <= ct {
		fa = ct
		goto ap
	}
	h = e9
	i = f
	j = 868
	goto a
ar:
	jf = m.Env.PyObject_RichCompare(m, P, O, int32(2))
	a = m.M
	jg = Fn11885(m, jf)
	a = m.M
	ct = jg
	goto aq
as:
	if aB == 0 {
		goto q
	}
	if aB == 1 {
		goto bY
	}
	e7 = aB<<2 + 8
	co = O + e7
	cp = aB
	cq = P + e7
bZ:
	jb = *(*int32)(unsafe.Add(a, uint32(cq)))
	jc = *(*int32)(unsafe.Add(a, uint32(co)))
	cr = jb - jc
	if uint32(cp) < 2 {
		cs = cr
		goto at
	}
	e8 = -4
	if cr == 0 {
		co = co + e8
		cp = cp + -1
		cq = cq + e8
		goto bZ
	}
	cs = cr
at:
	fa = base.B2i32(cs == 0)
	goto ap
b0:
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e4 + 51241
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, e4+76502, b+192)
	a = m.M
	cn = 858
	e5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e5 {
		h = N
		i = C
		j = cn
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e6
	if e6 != 0 {
		h = N
		i = C
		j = cn
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = N
	i = C
	j = cn
	goto a
ag:
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if O != 0 {
		goto b1
	}
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY + 20260
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, eY+76502, b+80)
	a = m.M
	h = 0
	i = f
	j = 868
	goto a
bT:
	iq = m.G31
	if B == iq {
		goto au
	}
	ir = m.G30
	if B == ir {
		goto au
	}
	is = m.G5
	if B != is {
		goto b2
	}
au:
	it = m.G31
	d2 = base.B2i32(B == it)
b3:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if d2 == 0 {
		goto b4
	}
	if 1073741823 < be {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
b5:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = N
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	C = m.Env.PyObject_VectorcallMethod(m, iv, b+256, int32(-2147483647), N)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		goto aw
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if C != 0 {
		goto b6
	}
	h = N
	i = 0
	j = 856
	goto a
b2:
	d0 = 0
	d1 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if d0 <= d1 {
		d2 = d1
		goto b3
	}
	cG = B
	cH = d0
	cI = 852
	goto E
b4:
	if 1073741823 < be {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
b7:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bh
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	T = m.Env.PyObject_VectorcallMethod(m, iL, b+256, int32(-2147483647), bh)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto ax
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	if eA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if T != 0 {
		goto b8
	}
	h = bh
	i = 0
	j = 862
	goto a
b6:
	d7 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[78])))
	cc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[86])))
	ix = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iw, cc, ix)
	a = m.M
	if ay == 0 {
		goto b9
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		q = ay
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8 + 1
	q = ay
ay:
	iB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iB == 0 {
		goto b0
	}
	iC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iD = m.G43
	if iC == iD {
		goto ca
	}
	aq = 0
	az = q
	ef = b + 260
	eg = -2147483646
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aq
	iE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iE
	eh = 0
	bf = Fn11686(m, az, ef, eg, eh)
	a = m.M
	if aq == eh {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	ek = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ek {
		goto az
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = el
	if el != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	cf = 0
	if bf == cf {
		cE = cf
		goto F
	}
	em = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aA:
	S = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if S != 0 {
		goto cc
	}
	eo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eo + 36187
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, eo+76502, b+208)
	a = m.M
	h = cf
	i = C
	j = 859
	goto a
b9:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cd
	}
	iy = m.G11
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, d9, iz)
	a = m.M
	if iA == 0 {
		cE = N
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ea = Fn11701(m, cc)
	a = m.M
	if ea == 0 {
		cE = N
		goto F
	}
	q = ea
	goto ay
ca:
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eb {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eb + 1
ce:
	ec = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ec + 1
cf:
	ed = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	aq = ce
	az = cd
	ef = b + 256
	eg = 3
	goto cb
cc:
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ep + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = C
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = S
	eq = 0
	bg = m.Env.PyObject_VectorcallMethod(m, iJ, b+256, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	if bg == 0 {
		h = eq
		i = C
		j = 859
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aD:
	ev = 0
	ew = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if !(ex <= 1073741823) {
		aX = c
		aY = ew
		aZ = b
		a0 = 0
		a1 = ev
		a2 = C
		goto v
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = ex + 1
	aX = c
	aY = ey
	aZ = b
	a0 = 0
	a1 = ev
	a2 = C
	goto v
b8:
	eB = m.G5
	if T == eB {
		f = eB
		goto ag
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[86])))
	I = Fn11685(m, iN)
	a = m.M
	if I == 0 {
		gO = bh
		goto aj
	}
	iO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iO == 0 {
		eC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC + 51241
		iP = m.G15
		iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
		iR = m.Env.PyErr_Format(m, iQ, eC+76502, b+160)
		a = m.M
		cg = 0
		bI = c
		bJ = b
		bK = T
		bL = cg
		bM = 864
		bN = cg
		bO = I
		bP = cg
		goto bg
	}
	iS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iT = m.G43
	if iS == iT {
		goto ch
	}
	cj = 0
	eH = b + 260
	eI = -2147483646
	aA = I
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cj
	iU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iU
	bi = Fn11686(m, aA, eH, eI, 0)
	a = m.M
	Fn11661(m, cj)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	ck = 0
	if bi == ck {
		gO = ck
		goto aj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eL {
		goto aF
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eM
	if eM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	U = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if U != 0 {
		goto cj
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eN + 36187
	iV = m.G15
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, eN+76502, b+176)
	a = m.M
	eS = ck
ck:
	h = eS
	i = T
	j = 865
	goto a
ch:
	ch = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eD {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eD + 1
cl:
	eE = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eE {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eE + 1
cm:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	cj = ci
	eH = b + 256
	eI = 3
	aA = ch
	goto ci
cn:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto aH
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aH:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		gN = eV
		goto ak
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	gN = eX
	goto ak
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eO {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eO + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = T
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = U
	eP = 0
	bj = m.Env.PyObject_VectorcallMethod(m, iZ, b+256, int32(-2147483646), eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto aI
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eR
	if eR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	if bj != 0 {
		goto cn
	}
	eS = eP
	goto ck
b1:
	i3 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != i3 {
		goto cp
	}
	i4 = m.G5
	if P == i4 {
		goto q
	}
	goto ar
cp:
	if P == O {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i5 = m.G35
	if eZ == i5 {
		i6 = Fn11880(m, P, O)
		a = m.M
		ct = i6
		goto aq
	}
	i7 = m.G36
	if eZ != i7 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if bk == cl {
		aB = int32(uint32(bk) >> 3)
		goto as
	}
	e0 = 3
	e1 = bk & e0
	if e1 != cl&e0 {
		goto ao
	}
	cm = 0
	e2 = 3
	e3 = int32(uint32(bk) >> (uint(e2) % 32))
	if base.B2i32(e3-int32(uint32(cl)>>(uint(e2)%32)) != cm)&base.B2i32(e1 != 1) == cm {
		aB = e3
		goto as
	}
	bs = c
	bt = cm
	bu = 0
	goto p
bY:
	jd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	je = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cs = jd - je
	goto at
bX:
	jk = m.G5
	if l == jk {
		jl = m.G1
		jm = m.G10
		jn = *(*int32)(unsafe.Add(a, uint32(jm)))
		m.Env.PyErr_SetString(m, jn, jl+81099)
		a = m.M
		s = c
		t = b
		u = bl
		v = e
		w = f
		x = 873
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		fe = cu
		goto cq
	}
	fd = cu + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	fe = fd
cq:
	jo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= jo {
		goto cr
	}
	cD = fe
	g = c
	p = 0
cs:
	if 1073741823 < cD {
		goto aJ
	}
	gh = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bp != 0 {
		goto ct
	}
	gi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi + 36187
	j4 = m.G15
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, gi+76502, b+112)
	a = m.M
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 890
	goto b
cr:
	cv = 0
	bm = c
	n = cv
	cw = cv
	ff = cv
cu:
	jp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = *(*int32)(unsafe.Add(a, uint32(jp+cw)))
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fg {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fg + 1
cv:
	fh = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aK:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fj {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fj + 1
cw:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fk
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	D = m.Env.PyObject_VectorcallMethod(m, jr, b+256, int32(-2147483647), fk)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	fn = 874
	aC = 0
	if D == aC {
		bv = fn
		bw = n
		goto n
	}
	js = m.G31
	if D == js {
		goto aM
	}
	jt = m.G30
	if D == jt {
		goto aM
	}
	ju = m.G5
	if D != ju {
		goto cx
	}
aM:
	jv = m.G31
	fq = base.B2i32(D == jv)
cy:
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fr {
		goto aN
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fs
	if fs != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	if fq == 0 {
		goto cz
	}
	ft = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[78])))
	cx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[88])))
	jx = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, jw, cx, jx)
	a = m.M
	if aD == 0 {
		goto cA
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fu {
		J = aD
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu + 1
	J = aD
aO:
	jB = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[89])))
	jC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fy == 0 {
		goto cB
	}
	jD = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	E = jD
cC:
	fz = 881
	if E != 0 {
		goto cD
	}
	X = J
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fz
	ad = n
	ae = aC
	goto c
cE:
	j3 = *(*int32)(unsafe.Add(a, uint32(l)))
	cD = j3
	g = d
	p = o
	goto cs
cx:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if fo <= fp {
		fq = fp
		goto cy
	}
	X = fo
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fn
	ad = n
	ae = D
	goto c
d:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ge <= bo {
		goto aP
	}
	if bo <= ge>>1 {
		goto aP
	}
	gf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gf {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gf + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j0+bo<<2))) = o
cG:
	gg = ff + 1
	j2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gg < j2 {
		bm = d
		n = o
		cw = cw + 4
		ff = gg
		goto cu
	}
	goto cE
aQ:
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	o = gc
	goto d
H:
	jY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jZ = m.G43
	if jY == jZ {
		goto cH
	}
	at = 0
	f0 = -2147483647
	aE = E
	f1 = b + 260
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
	f2 = 0
	aF = Fn11686(m, aE, f1, f0, f2)
	a = m.M
	if at == f2 {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f3 {
		goto I
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f4
	if f4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	f7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f7 {
		goto aS
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f8
	if f8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aS:
	if aF != 0 {
		goto cJ
	}
	f9 = 0
	X = f9
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fz
	ad = n
	ae = f9
	goto c
cz:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ + 1
cK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fK
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	cA = m.Env.PyObject_VectorcallMethod(m, jS, b+256, int32(-2147483647), fK)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aT
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	if cA != 0 {
		goto cL
	}
	bv = 885
	bw = n
	goto n
cA:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cM
	}
	jy = m.G11
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fv, jz)
	a = m.M
	if jA == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fw = Fn11701(m, cx)
	a = m.M
	if fw == 0 {
		goto al
	}
	J = fw
	goto aO
cB:
	jE = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	E = jE
	goto cC
cD:
	fA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fA {
		goto aU
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fB
	if fB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	jF = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[90])))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fD == 0 {
		goto cN
	}
	jH = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	ar = jH
cO:
	if ar != 0 {
		goto cP
	}
	gM = 882
	goto am
cN:
	jI = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	ar = jI
	goto cO
cP:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto aV
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aV:
	jJ = m.G5
	if ar != jJ {
		goto cQ
	}
	jK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[91])))
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fG {
		as = cy
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fG + 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[91])))
	as = jM
	goto H
cQ:
	jN = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[90])))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if fI == 0 {
		goto cR
	}
	jP = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, d, fH)
	a = m.M
	cz = jP
cS:
	if cz != 0 {
		as = cz
		goto H
	}
	gM = 883
	goto am
cR:
	jQ = m.Env.PyObject_GetAttr(m, d, fH)
	a = m.M
	cz = jQ
	goto cS
cL:
	if n == 0 {
		goto J
	}
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto J
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fO
	if fO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	jT = m.G5
	if cA != jT {
		o = cA
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fP {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fP + 1
cT:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fQ
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	bn = m.Env.PyObject_VectorcallMethod(m, jV, b+256, int32(-2147483647), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto aW
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	if fS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	jW = m.G5
	if bn == 0 {
		bv = 887
		bw = jW
		goto n
	}
	jX = m.G5
	fT = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < fT {
		o = bn
		goto d
	}
	fU = m.G5
	fV = fT + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV
	if fV != 0 {
		o = bn
		goto d
	}
	gc = bn
	gd = fU
	goto aQ
cH:
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fW {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fW + 1
cU:
	fX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fX {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fX + 1
cV:
	fY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fY {
		goto aX
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fZ
	if fZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	at = cC
	f0 = 2
	aE = cB
	f1 = b + 256
	goto cI
cJ:
	if n == 0 {
		o = aF
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ga {
		o = aF
		goto d
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gb
	if gb != 0 {
		o = aF
		goto d
	}
	gc = aF
	gd = n
	goto aQ
aP:
	j1 = m.Env.PyList_Append(m, e, o)
	a = m.M
	if j1 != -1 {
		goto cG
	}
	X = 0
	Y = d
	Z = l
	aa = f
	ab = e
	ac = 888
	ad = o
	ae = aC
	goto c
ct:
	j7 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[93])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gk == 0 {
		goto cW
	}
	j9 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, bp, gj)
	a = m.M
	r = j9
cX:
	if r != 0 {
		goto cY
	}
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 890
	goto b
cW:
	ka = m.Env.PyObject_GetAttr(m, bp, gj)
	a = m.M
	r = ka
	goto cX
cY:
	kb = m.G31
	if r == kb {
		goto aY
	}
	kc = m.G30
	if r == kc {
		goto aY
	}
	kd = m.G5
	if r != kd {
		goto cZ
	}
aY:
	ke = m.G31
	gn = base.B2i32(r == ke)
c0:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto aZ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	if gn == 0 {
		goto c1
	}
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gr + 1
c2:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	au = m.Env.PyObject_VectorcallMethod(m, kg, b+256, int32(-2147483647), gs)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		goto a0
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	if au != 0 {
		goto c3
	}
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 894
	goto b
cZ:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if gl <= gm {
		gn = gm
		goto c0
	}
	X = gl
	Y = g
	Z = r
	aa = f
	ab = e
	ac = 890
	ad = p
	ae = 0
	goto c
c1:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		goto c4
	}
	gB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gB + 36187
	km = m.G15
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, gB+76502, b+128)
	a = m.M
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 897
	goto b
c3:
	Fn11661(m, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if V != 0 {
		goto c5
	}
	gv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gv + 36187
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, gv+76502, b+144)
	a = m.M
c6:
	s = g
	t = b
	u = p
	v = e
	w = au
	x = 895
	goto b
c7:
	gz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gz {
		aG = au
		aH = g
		aI = p
		aJ = e
		goto o
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gA
	if gA != 0 {
		aG = au
		aH = g
		aI = p
		aJ = e
		goto o
	}
	gH = au
	gI = bq
	goto an
c5:
	gw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gw {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gw + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = V
	bq = m.Env.PyObject_VectorcallMethod(m, kl, b+256, int32(-2147483646), int32(0))
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto a1
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gy
	if gy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a1:
	if bq != 0 {
		goto c7
	}
	goto c6
c4:
	gC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gC {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gC + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = W
	br = m.Env.PyObject_VectorcallMethod(m, kq, b+256, int32(-2147483646), int32(0))
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gD {
		goto a2
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gE
	if gE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	if br == 0 {
		s = g
		t = b
		u = p
		v = e
		w = f
		x = 897
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		bs = g
		bt = p
		bu = e
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG == 0 {
		gH = f
		gI = br
		goto an
	}
	bs = g
	bt = p
	bu = e
	goto p
bV:
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(gL))) = gK + 1
	aR = aH
	aS = gL
	aT = b
	aU = aI
	aV = aJ
	aW = aG
	goto j
m:
	gX = m.G5
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < gY {
		Q = c
		K = gX
		y = b
		goto e
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = gY + 1
	Q = c
	K = gZ
	y = b
	goto e
bJ:
	gV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gV {
		goto m
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gW
	if gW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto m
}
func Fn13150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gI, b, b1, gJ, bd, be, b2, bf, b3, bg, gK, gL, b4, gM, aN, b5 int32
	var bh, gN, aO, gO, gP, gQ, aP, b6, b7, aQ, b8, bi, bj, b9, gR, aR int32
	var ca, F, c, aj, gS, gT, cb, ak, gU, cc, cd, ce, gV, gW, gX, aS int32
	var cf, cg, ch, ci, bk, gY, gZ, cj, ck, cl, cm, g0, g1, g2, g3, cn int32
	var co, cp, cq, g4, cr, g5, cs, g6, g7, G, g8, g9, ha, hb, ct, cu int32
	var cv, cw, cx, hc, cy, hd, he, f, d, hf, cz, hg, cA, hh, hi, Q int32
	var hj, cB, hk, cC, hl, hm, H, cD, cE, hn, ho, hp, hq, cF, cG, cH int32
	var cI, cJ, hr, aT, hs, aU, ht, hu, R, hv, cK, hw, cL, hx, hy, h int32
	var cM, cN, hz, hA, hB, hC, cO, cP, ad, cQ, cR, hD, cS, hE, cT, hF int32
	var hG, s, cU, cV, cW, hH, bl, hI, aw, cX, cY, hJ, hK, hL, cZ, hM int32
	var hN, S, hO, c0, hP, c1, hQ, hR, I, c2, c3, hS, hT, hU, hV, c4 int32
	var c5, c6, c7, c8, hW, c9, hX, da, hY, hZ, t, aV, db, dc, h0, bm int32
	var h1, ax, dd, de, h2, h3, h4, df, al, h5, h6, J, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, h7, h8, h9, ia, dp, ib, bn, dq, ic, id, dr int32
	var ds, dt, du, bo, ie, ig, ih, ii, am, dv, dw, dx, ay, ij, dy, ik int32
	var dz, il, im, K, dA, dB, in, io, bp, dC, bq, dD, dE, dF, dG, dH int32
	var an, ip, iq, L, dI, dJ, dK, dL, dM, dN, dO, az, br, e, dP, dQ int32
	var dR, ir, is, it, iu, dS, dT, iv, dU, iw, dV, ix, iy, T, iz, dW int32
	var iA, dX, iB, iC, p, bs, iD, iE, iF, iG, iH, iI, iJ, aA, dY, dZ int32
	var d0, iK, bt, d1, d2, U, d3, iL, d4, iM, d5, iN, iO, bu, iP, iQ int32
	var iR, iS, d6, bv, ao, d7, d8, d9, ea, eb, iT, ec, iU, ed, iV, iW int32
	var ee, ef, eg, W, iX, bw, ae, iY, eh, bx, ei, by, ej, iZ, af, u int32
	var v, i0, ek, i1, el, i2, i3, N, em, i4, i5, ap, en, bz, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, X, bA, eB, aq, eC int32
	var ar, eD, V, o, i6, eE, i7, eF, i8, i9, q, ja, jb, jc, jd, eG int32
	var je, eH, bB, eI, eJ, bC, eK, jf, eL, bD, eM, jg, aB, eN, bE, bF int32
	var eO, jh, eP, bG, as, ji, jj, jk, aW, bH, eQ, bI, eR, jl, eS, bJ int32
	var eT, jm, eU, aC, bK, jn, aX, eV, eW, jo, jp, aY, eX, eY, eZ, e0 int32
	var e1, e2, bL, e3, bM, e4, e5, bN, e6, e7, e8, aZ, e9, fa, fb, a0 int32
	var fc, fd, fe, ff, fg, fh, fi, z, ag, jq, jr, js, jt, fj, fk, aD int32
	var fl, a1, fm, fn, fo, fp, aE, fq, fr, r, ah, ju, jv, jw, jx, fs int32
	var ft, fu, fv, jy, fw, fx, jz, jA, jB, jC, fy, fz, jD, fA, jE, fB int32
	var jF, jG, Y, jH, fC, jI, fD, jJ, jK, fE, fF, fG, fH, jL, bO, fI int32
	var jM, jN, jO, fJ, fK, jP, jQ, bP, a2, fL, g, i, fM, jR, jS, fN int32
	var jT, fO, bQ, jU, jV, jW, jX, fP, fQ, jY, jZ, fR, j0, fS, j1, fT int32
	var j2, j3, j4, j5, j6, fU, j7, fV, fW, fX, j8, fY, bR, j9, bS, ka int32
	var fZ, f0, kb, kc, f1, f2, kd, f3, ke, f4, kf, f5, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, O, kr, bT, f6, a3, at, bU, f7, f8 int32
	var f9, ks, ga, kt, gb, ku, kv, gc, gd, ge, gf, gg, gh, au, av, gi int32
	var gj, gk, w, x, y, ai, aF, aG, aH, gl, gm, kw, bV, gn, kx, ky int32
	var gp, gq, j, k, l, n, a4, gr, gs, A, B, C, D, a5, gt, gu int32
	var aI, Z, aJ, aK, a6, gv, gw, gx, gy, gz, bW, bX, a7, kz, a8, bY int32
	var bZ, a9, ba, gA, aa, ab, ac, gB, gC, P, E, bb, gD, gE, bc, gF int32
	var gG, aL, aM int32
	var kA int64
	var gH, b0, kB float64
	_, _, _, _, _ = gQ, gU, gX, jp, ko
	gI = m.G0
	b = gI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b1 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gJ
	kA = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kA
	if l3 == 0 {
		goto aa
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto w
	}
	if bd == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 90971
	gU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bd
	}
	cc = ak + 6181
be:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	if l2 < 1 {
		goto bf
	}
	cd = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	if l2 < 1 {
		goto bh
	}
	ce = ak + 30144
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, ak+122397, b)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	ch = m.G1
	Fn13086(m, ch+90842, 72, ch+1308)
	a = m.M
	aL = 0
	aM = b
p:
	m.G0 = aM + 112
	return aL
e:
	bb = *(*int32)(unsafe.Add(a, uint32(E)+80))
	if bb == 0 {
		goto y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gD {
		goto y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gE
	if gE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if bc == 0 {
		aL = P
		aM = E
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gF {
		aL = P
		aM = E
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gG
	if gG != 0 {
		aL = P
		aM = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aL = P
	aM = E
	goto p
g:
	if ac == 0 {
		P = aa
		E = ab
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gB {
		P = aa
		E = ab
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gC
	if gC != 0 {
		P = aa
		E = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = aa
	E = ab
	goto e
ad:
	if 1073741823 < bZ {
		aa = a8
		ab = a9
		ac = ba
		goto g
	}
	gA = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gA
	if gA != 0 {
		aa = a8
		ab = a9
		ac = ba
		goto g
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	aa = a8
	ab = a9
	ac = ba
	goto g
ae:
	if a7 != 0 {
		goto bj
	}
	aa = bW
	ab = b
	ac = bX
	goto g
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gv {
		goto z
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw
	if gw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if Z == 0 {
		goto A
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gx {
		goto A
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gy
	if gy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	gz = m.G1
	Fn13086(m, gz+90842, aJ, gz+1308)
	a = m.M
	bW = 0
	bX = aI
	a7 = aK
	goto ae
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a5 == 0 {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gt {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gu
	if gu != 0 {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aI = A
	Z = B
	aJ = C
	aK = D
	goto h
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gr {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gs
	if gs != 0 {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = j
	B = k
	C = l
	D = n
	goto c
af:
	gq = 0
	j = gq
	k = aj
	l = gp
	n = gq
	goto a
bk:
	if cb == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bm:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cj = m.Env.PyObject_VectorcallMethod(m, gZ, b+88, int32(-2147483647), bk)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cj != 0 {
		P = cj
		E = b
		goto e
	}
	cm = 0
	A = cm
	B = bk
	C = 74
	D = cm
	goto c
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[98])))
	cb = Fn13151(m, F, gT)
	a = m.M
	if aj <= cb {
		goto bk
	}
	gp = 73
	goto af
aa:
	switch l2 + -1 {
	case 0:
		bi = 0
		goto ah
	case 1:
		goto bn
	default:
		goto bc
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aP == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ab:
	bg = 0
	gK = m.G1
	gL = Fn13133(m, l3, l1+l2<<2, b+88, bg, b+80, l2, bd, gK+90971, bg)
	a = m.M
	if gL < bg {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b4 != 0 {
		bh = b4
		goto bo
	}
	gM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[99])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b5 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	bh = aN
bo:
	if l2 != 0 {
		F = bh
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gN != 0 {
		F = bh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 90971
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO + 122975
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aO+122397, b+48)
	a = m.M
	goto w
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	goto ab
bb:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	goto ac
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b9 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	if bi != 0 {
		F = bi
		goto q
	}
	gR = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[99])))
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ca {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ca + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	F = aR
	goto q
bn:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b8 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	bi = aQ
	goto ah
bd:
	cc = ak + 7131
	goto be
bf:
	cd = 1
	goto bg
bh:
	ce = ak + 122975
	goto bi
bl:
	g0 = m.G31
	if F == g0 {
		goto ai
	}
	g1 = m.G30
	if F == g1 {
		goto ai
	}
	g2 = m.G5
	if F != g2 {
		goto bv
	}
ai:
	g3 = m.G31
	cq = base.B2i32(F == g3)
bw:
	if cq == 0 {
		goto aj
	}
	g4 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[100])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cs == 0 {
		goto bx
	}
	g6 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	G = g6
by:
	if G != 0 {
		goto bz
	}
	gp = 76
	goto af
bv:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if cn <= co {
		cq = co
		goto bw
	}
	cp = 0
	j = cp
	k = cp
	l = 76
	n = cn
	goto a
aj:
	kw = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[101])))
	gn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gn {
		P = bV
		E = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gn + 1
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[101])))
	P = ky
	E = b
	goto e
bx:
	g7 = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	G = g7
	goto by
bz:
	g8 = m.G31
	if G == g8 {
		goto ak
	}
	g9 = m.G30
	if G == g9 {
		goto ak
	}
	ha = m.G5
	if G != ha {
		goto bA
	}
ak:
	hb = m.G31
	cv = base.B2i32(G == hb)
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto al
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cv != 0 {
		goto aj
	}
	hc = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cy {
		goto bC
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cy + 1
bC:
	he = m.G5
	f = 0
	d = he
bD:
	hf = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[102])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cA == 0 {
		goto bE
	}
	hh = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	Q = hh
bF:
	if Q == 0 {
		goto am
	}
	hj = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[103])))
	hk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if cC == 0 {
		goto bG
	}
	hl = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, Q, cB)
	a = m.M
	H = hl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	if H != 0 {
		goto bI
	}
	ai = Q
	aF = f
	aG = 82
	aH = d
r:
	gl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gl {
		goto an
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gm
	if gm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	j = aF
	k = aj
	l = aG
	n = aH
	goto a
bA:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if ct <= cu {
		cv = cu
		goto bB
	}
	ai = G
	aF = 0
	aG = 76
	aH = ct
	goto r
b:
	j = w
	k = 0
	l = x
	n = y
	goto a
am:
	w = f
	x = 82
	y = d
	goto b
ao:
	w = f
	x = 83
	y = d
	goto b
ap:
	ju = m.G31
	if r == ju {
		goto aq
	}
	jv = m.G30
	if r == jv {
		goto aq
	}
	jw = m.G5
	if r != jw {
		goto bJ
	}
aq:
	jx = m.G31
	fu = base.B2i32(r == jx)
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fu != 0 {
		goto bL
	}
	jy = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[100])))
	fx = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if fx == 0 {
		goto bM
	}
	jz = m.G31
	jA = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, c, fw, jz)
	a = m.M
	fy = jA
bN:
	fz = 0
	if fz <= fy {
		goto bO
	}
	au = fz
	av = 107
i:
	j = ah
	k = au
	l = av
	n = r
	goto a
j:
	r = d
	ah = e
	goto ap
B:
	j = e
	k = 0
	l = 88
	n = d
	goto a
bP:
	fl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = af
	if a1 == 0 {
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto C
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	if u == 0 {
		goto D
	}
	fo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fo {
		goto D
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fp
	if fp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	aE = 0
	if v == aE {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fq {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fr
	if fr != 0 {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = e
	k = aE
	l = aD
	n = d
	goto a
bE:
	hi = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	Q = hi
	goto bF
bG:
	hm = m.Env.PyObject_GetAttr(m, Q, cB)
	a = m.M
	H = hm
	goto bH
bI:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	hn = m.G31
	if H == hn {
		goto as
	}
	ho = m.G30
	if H == ho {
		goto as
	}
	hp = m.G5
	if H != hp {
		goto bQ
	}
as:
	hq = m.G31
	cG = base.B2i32(H == hq)
bR:
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		goto at
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cI
	if cI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	hr = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[102])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cG == cJ {
		goto bS
	}
	if aU == 0 {
		goto bT
	}
	ht = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	R = ht
bU:
	if R == 0 {
		goto ao
	}
	hv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[104])))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if cL == 0 {
		goto bV
	}
	hx = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, R, cK)
	a = m.M
	h = hx
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto bX
	}
	ai = R
	aF = f
	aG = 83
	aH = d
	goto r
bQ:
	cF = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if cF < 0 {
		goto am
	}
	cG = cF
	goto bR
au:
	goto bP
k:
	jq = m.G31
	if z == jq {
		goto av
	}
	jr = m.G30
	if z == jr {
		goto av
	}
	js = m.G5
	if z != js {
		goto bY
	}
av:
	jt = m.G31
	fk = base.B2i32(z == jt)
bZ:
	if fk == 0 {
		f = ag
		d = z
		goto bD
	}
	r = z
	ah = ag
	goto ap
f:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	if f == dP {
		goto E
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ir = m.G31
	if e == ir {
		goto aw
	}
	is = m.G30
	if e == is {
		goto aw
	}
	it = m.G5
	if e != it {
		goto b0
	}
aw:
	iu = m.G31
	dT = base.B2i32(e == iu)
b1:
	if dT == 0 {
		goto j
	}
	iv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[105])))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if dV == 0 {
		goto b2
	}
	ix = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	T = ix
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto b4
	}
	A = e
	B = 0
	C = 88
	D = d
	goto c
ax:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = br
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	L = m.Env.PyObject_VectorcallMethod(m, iq, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	if L == dO {
		w = f
		x = cU
		y = d
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	e = L
	goto f
bS:
	if aU == 0 {
		goto b6
	}
	hM = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	S = hM
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S == 0 {
		goto aB
	}
	hO = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[107])))
	hP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if c1 == 0 {
		goto b8
	}
	hQ = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, S, c0)
	a = m.M
	I = hQ
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto ca
	}
	A = f
	B = 0
	C = 96
	D = d
	goto c
bT:
	hu = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	R = hu
	goto bU
bV:
	hy = m.Env.PyObject_GetAttr(m, R, cK)
	a = m.M
	h = hy
	goto bW
bX:
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cM {
		goto aC
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	if cN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	hz = m.G31
	if h == hz {
		goto aD
	}
	hA = m.G30
	if h == hA {
		goto aD
	}
	hB = m.G5
	if h != hB {
		goto cb
	}
aD:
	hC = m.G31
	cP = base.B2i32(h == hC)
cc:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if cP != 0 {
		goto cd
	}
	if 1073741823 < ad {
		goto aE
	}
	cQ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	hD = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[108])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cT == cR {
		goto ce
	}
	hF = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	s = hF
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	cU = 84
	if s != 0 {
		goto cg
	}
	w = f
	x = cU
	y = d
	goto b
cb:
	cO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cO < 0 {
		goto ao
	}
	cP = cO
	goto cc
cg:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV + 1
ch:
	cW = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[109])))
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[110])))
	hI = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hH, bl, hI)
	a = m.M
	if aw == 0 {
		goto ci
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cX {
		an = aw
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cX + 1
	an = aw
	goto F
cd:
	if ad < 1073741824 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e = h
	goto f
ce:
	hG = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	s = hG
	goto cf
cj:
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if ad == 1073741823 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad == 0 {
		br = h
		goto ax
	}
	e = h
	goto f
ci:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto aF
	}
	hJ = m.G11
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, cY, hK)
	a = m.M
	if hL != 0 {
		goto ck
	}
	ai = s
	aF = f
	aG = 84
	aH = d
	goto r
aF:
	cZ = Fn13088(m, bl)
	a = m.M
	if cZ != 0 {
		an = cZ
		goto F
	}
	ai = s
	aF = f
	aG = 84
	aH = d
	goto r
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b6:
	hN = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	S = hN
	goto b7
aB:
	w = f
	x = 96
	y = d
	goto b
b8:
	hR = m.Env.PyObject_GetAttr(m, S, c0)
	a = m.M
	I = hR
	goto b9
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto aG
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	hS = m.G31
	if I == hS {
		goto aH
	}
	hT = m.G30
	if I == hT {
		goto aH
	}
	hU = m.G5
	if I != hU {
		goto cl
	}
aH:
	hV = m.G31
	c5 = base.B2i32(I == hV)
cm:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto aI
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	if c5 == c8 {
		goto cn
	}
	hW = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[108])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if da == 0 {
		goto co
	}
	hY = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	t = hY
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aV = 97
	if t == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = db + 1
cq:
	dc = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[109])))
	bm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[110])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bm, h1)
	a = m.M
	if ax == 0 {
		goto cr
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dd {
		al = ax
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dd + 1
	al = ax
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	J = m.Env.PyObject_VectorcallMethod(m, h6, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto aK
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto aL
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dm
	if J == dm {
		w = f
		x = aV
		y = d
		goto b
	}
	if f == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h7 = m.G31
	if J == h7 {
		goto aN
	}
	h8 = m.G30
	if J == h8 {
		goto aN
	}
	h9 = m.G5
	if J != h9 {
		goto cs
	}
aN:
	ia = m.G31
	du = base.B2i32(J == ia)
ct:
	if du == 0 {
		goto cu
	}
	ay = J
cv:
	ij = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[102])))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if dz == 0 {
		goto cw
	}
	il = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	K = il
cx:
	dA = 103
	if K == 0 {
		w = ay
		x = dA
		y = d
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dB + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bp = m.Env.PyObject_VectorcallMethod(m, io, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	dC = *(*int32)(unsafe.Add(a, uint32(K)))
	if dC < 1073741824 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	if bp == 0 {
		w = ay
		x = dA
		y = d
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto aO
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = bp
	ag = ay
	goto k
cl:
	c4 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if c4 < 0 {
		goto aB
	}
	c5 = c4
	goto cm
cn:
	ib = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[101])))
	dq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dq {
		dr = bn
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dq + 1
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[101])))
	dr = id
cA:
	if f == 0 {
		goto I
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	ay = dr
	goto cv
co:
	hZ = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	t = hZ
	goto cp
cr:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto cB
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, de, h3)
	a = m.M
	if h4 == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	df = Fn13088(m, bm)
	a = m.M
	if df == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	al = df
	goto aJ
cs:
	dp = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if 0 <= dp {
		du = dp
		goto ct
	}
	j = J
	k = 0
	l = 98
	n = d
	goto a
cu:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ig
	ih = m.G73
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	am = Fn13089(m, ii, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am == 0 {
		aI = J
		Z = bo
		aJ = 99
		aK = d
		goto h
	}
	Fn13134(m, am)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto aP
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aP:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx
	A = J
	B = dx
	C = 99
	D = d
	goto c
cw:
	im = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	K = im
	goto cx
cz:
	bq = dC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dE = bq
cD:
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto H
cC:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD
	goto cD
b5:
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if az == 1073741823 {
		e = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az
	if az != 0 {
		e = L
		goto f
	}
	br = L
	goto ax
b0:
	dS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dS {
		dT = dS
		goto b1
	}
	j = e
	k = 0
	l = 85
	n = d
	goto a
b2:
	iy = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	T = iy
	goto b3
b4:
	iz = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[113])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if dX == 0 {
		goto cE
	}
	iB = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	p = iB
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	bs = 89
	if p != 0 {
		goto cG
	}
	j = e
	k = 0
	l = bs
	n = d
	goto a
cE:
	iC = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	p = iC
	goto cF
cG:
	iD = m.G5
	if p == iD {
		iE = m.G1
		iF = m.G10
		iG = *(*int32)(unsafe.Add(a, uint32(iF)))
		m.Env.PyErr_SetString(m, iG, iE+76398)
		a = m.M
		j = e
		k = 0
		l = bs
		n = d
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iI = m.G9
	if iH != iI {
		goto cH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if iJ != 1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	U = p
s:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	iL = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[114])))
	iM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(iM)+64))
	if d5 == d3 {
		goto cJ
	}
	iN = m.G1
	iO = m.Env.Py_EnterRecursiveCall(m, iN+19140)
	a = m.M
	if iO != 0 {
		goto J
	}
	bu = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, T, d4, U)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	ao = bu
cL:
	d7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d7 {
		goto aQ
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d8
	if d8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d9 {
		goto aR
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ea
	if ea != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eb
	iT = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[102])))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iU)+76))
	if ed == eb {
		goto cM
	}
	iV = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, c, ec, ao)
	a = m.M
	ee = iV
cN:
	if ee < 0 {
		goto B
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		goto aS
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = iX
cO:
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ae == 0 {
		goto cP
	}
	iY = m.G5
	if ae != iY {
		goto cQ
	}
cP:
	eh = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if eh != 0 {
		bw = eh
		goto cO
	}
	bx = 0
	af = bx
	u = bx
	v = bx
cR:
	i0 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[102])))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if el == 0 {
		goto cS
	}
	i2 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	N = i2
cT:
	if N == 0 {
		goto aT
	}
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < em {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = em + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ap = m.Env.PyObject_VectorcallMethod(m, i5, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if en < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
K:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = er
	if ap == er {
		goto aT
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto aU
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eu
	if u == eu {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if af == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	if v != 0 {
		goto cW
	}
	z = ap
	ag = e
	goto k
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d0
	iK = m.G9
	bt = Fn13089(m, iK, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	if bt == d0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aV
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	U = bt
	goto s
cI:
	aA = m.Env.PyDict_Copy(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA == 0 {
		j = e
		k = 0
		l = bs
		n = d
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(dY <= 1073741823) {
		U = aA
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		U = aA
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	U = aA
	goto s
cJ:
	bv = m.Env.PyObject_Call(m, T, d4, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	if bv == 0 {
		goto B
	}
	ao = bv
	goto cL
J:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	j = e
	k = d6
	l = 88
	n = d
	goto a
cK:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP != 0 {
		goto J
	}
	iQ = m.G1
	iR = m.G12
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	m.Env.PyErr_SetString(m, iS, iQ+55227)
	a = m.M
	goto J
cM:
	iW = m.Env.PyObject_SetAttr(m, c, ec, ao)
	a = m.M
	ee = iW
	goto cN
cQ:
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei + 1
cX:
	by = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ej {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ej + 1
cY:
	iZ = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	u = by
	v = iZ
	goto cR
cS:
	i3 = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	N = i3
	goto cT
aT:
	X = *(*int32)(unsafe.Add(a, uint32(W)+88))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if X != 0 {
		goto cZ
	}
	eB = 0
	V = eB
	o = eB
N:
	i6 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[115])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if eF == 0 {
		goto c0
	}
	i8 = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	q = i8
c1:
	if q != 0 {
		goto c2
	}
	aD = 92
	goto au
cV:
	bz = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz == 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ep = bz
c4:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto K
c3:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto K
	}
	ep = eo
	goto c4
cW:
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(ez <= 1073741823) {
		z = ap
		ag = e
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eA
	if eA != 0 {
		z = ap
		ag = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	z = ap
	ag = e
	goto k
cZ:
	aq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC + 1
c5:
	ar = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar == 0 {
		V = 0
		o = aq
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		V = ar
		o = aq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD + 1
	V = ar
	o = aq
	goto N
c0:
	i9 = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	q = i9
	goto c1
c2:
	if o == q {
		aX = 1
		goto t
	}
	ja = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+84))
	if -1 < jb {
		goto O
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if jc&64 == 0 {
		goto O
	}
	jd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < eG {
		goto aW
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if je&64 == 0 {
		goto aW
	}
	eH = 1
	if o == q {
		aB = eH
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bB == 0 {
		goto c6
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if eJ < 1 {
		aB = eI
		goto l
	}
	bC = bB + 16
	eK = eJ
c7:
	jf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if jf == q {
		goto c8
	}
	eL = eK + -1
	if eL == 0 {
		aB = eI
		goto l
	}
	bC = bC + 4
	eK = eL
	goto c7
t:
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aX:
	if X == 0 {
		goto aY
	}
	jo = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if jo == V {
		goto aY
	}
	jp = m.Env.PyException_SetTraceback(m, X, V)
	a = m.M
aY:
	aY = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = X
	if aY == 0 {
		goto P
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eX {
		goto P
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eY
	if eY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if V == 0 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e1 {
		goto R
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e2
	if e2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
R:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	if aX != 0 {
		goto c9
	}
	aD = 91
	goto au
O:
	jn = m.Env.PyErr_GivenExceptionMatches(m, o, q)
	a = m.M
	aX = jn
	goto t
aW:
	if eG&67108864 == 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= bE {
		goto da
	}
	bK = 0
aZ:
	aX = bK
	goto t
a0:
	aX = eN
	goto t
l:
	eN = aB
	goto a0
c6:
	bD = o
db:
	if bD == 0 {
		goto dc
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if eM != q {
		bD = eM
		goto db
	}
	aB = eH
	goto l
c8:
	eN = 1
	goto a0
dc:
	jg = m.G14
	aB = base.B2i32(q == jg)
	goto l
da:
	bF = q + 16
	eO = bE
dd:
	jh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if o == jh {
		goto de
	}
	eP = eO + -1
	if eP != 0 {
		bF = bF + 4
		eO = eP
		goto dd
	}
	bG = 0
df:
	as = *(*int32)(unsafe.Add(a, uint32(q+16+bG<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(as)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	if -1 < jj {
		goto m
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if jk&64 == 0 {
		goto m
	}
	aW = 1
	if o == as {
		aC = aW
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bH == 0 {
		goto dg
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if eQ < 1 {
		goto m
	}
	bI = bH + 16
	eR = eQ
dh:
	jl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if jl == as {
		aC = aW
		goto n
	}
	eS = eR + -1
	if eS == 0 {
		goto m
	}
	bI = bI + 4
	eR = eS
	goto dh
de:
	bK = 1
	goto aZ
n:
	bK = aC
	goto aZ
di:
	aC = 0
	goto n
m:
	eU = bG + 1
	if eU != bE {
		bG = eU
		goto df
	}
	goto di
dg:
	bJ = o
dj:
	if bJ == 0 {
		goto dk
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if eT != as {
		bJ = eT
		goto dj
	}
	aC = aW
	goto n
dk:
	jm = m.G14
	if as == jm {
		aC = aW
		goto n
	}
	goto m
c9:
	e3 = m.G1
	Fn13086(m, e3+90842, 91, e3+1308)
	a = m.M
	Fn13148(m, W, b+104, b+108, b+100)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e4 {
		goto a1
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e5
	if e5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e6 {
		goto a2
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = e7
	if e7 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a2:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e8
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == e8 {
		goto S
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto S
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
S:
	fb = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = af
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fc
	if a0 == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	if u == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v == 0 {
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fh {
		goto j
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fi
	if fi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto j
bY:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= fj {
		fk = fj
		goto bZ
	}
	w = ag
	x = 104
	y = z
	goto b
a3:
	A = ah
	B = gj
	C = gk
	D = r
	goto c
a4:
	bW = gi
	bX = ah
	a7 = r
	goto ae
a5:
	w = ah
	x = a2
	y = r
	goto b
bJ:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fs <= ft {
		fu = ft
		goto bK
	}
	au = fs
	av = 106
	goto i
bL:
	jO = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[116])))
	fK = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if fK == 0 {
		goto dl
	}
	jP = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	bP = jP
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	if bP != 0 {
		goto dn
	}
	gj = 0
	gk = 110
	goto a3
bM:
	jB = m.G31
	jC = m.Env.PyObject_SetAttr(m, c, fw, jB)
	a = m.M
	fy = jC
	goto bN
bO:
	jD = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[116])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if fB == 0 {
		goto do
	}
	jF = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, c, fA)
	a = m.M
	Y = jF
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y != 0 {
		goto dq
	}
	gj = 0
	gk = 108
	goto a3
do:
	jG = m.Env.PyObject_GetAttr(m, c, fA)
	a = m.M
	Y = jG
	goto dp
dq:
	jH = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[117])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jI)+76))
	if fD == 0 {
		goto dr
	}
	jJ = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, c, fC, Y)
	a = m.M
	fE = jJ
ds:
	fF = 0
	if fF <= fE {
		goto dt
	}
	au = fF
	av = 108
	goto i
dr:
	jK = m.Env.PyObject_SetAttr(m, c, fC, Y)
	a = m.M
	fE = jK
	goto ds
dt:
	fG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fG {
		goto a6
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fH
	if fH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jL = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[101])))
	fI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fI {
		gi = bO
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fI + 1
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[101])))
	gi = jN
	goto a4
dl:
	jQ = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	bP = jQ
	goto dm
dn:
	a2 = 110
	fL = m.Env.PyObject_Size(m, r)
	a = m.M
	if fL == -1 {
		goto a5
	}
	g = m.Env.PyLong_FromSsize_t(m, fL)
	a = m.M
	if g == 0 {
		goto a5
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jR = m.G35
	if fM != jR {
		goto du
	}
	jS = m.G5
	if g == jS {
		goto dv
	}
	fN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fN) {
		goto dw
	}
	jT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fO = jT * (1 - fN&3)
	if fO != 0 {
		goto dx
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bQ < 1073741824 {
		bT = bQ
		goto V
	}
	a3 = bQ
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	at = i
	bU = a3
dy:
	if 1073741823 < bU {
		goto a7
	}
	f7 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a8:
	ks = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[116])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kt)+76))
	if gb == 0 {
		goto dz
	}
	ku = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, c, ga, at)
	a = m.M
	gc = ku
dA:
	gd = 0
	if gc < gd {
		au = gd
		av = a2
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if gg <= 1073741823 {
		goto dB
	}
	aa = r
	ab = b
	ac = ah
	goto g
V:
	f6 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	a3 = f6
	goto W
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if O == 0 {
		au = g
		av = a2
		goto i
	}
	kr = *(*int32)(unsafe.Add(a, uint32(i)))
	at = O
	bU = kr
	goto dy
dC:
	kq = m.Env.PyLong_FromSsize_t(m, fY+fV)
	a = m.M
	O = kq
	goto d
dD:
	kp = m.Env.PyNumber_InPlaceAdd(m, i, g)
	a = m.M
	O = kp
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	au = g
	av = a2
	goto i
du:
	j5 = m.G36
	if fM != j5 {
		goto dD
	}
	j6 = m.G5
	if g == j6 {
		goto Y
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(fU) {
		goto dE
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = j7 * (1 - fU&3)
	if fV != 0 {
		goto dF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		O = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fW + 1
	O = g
	goto d
dv:
	jW = m.G5
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if fP == 0 {
		goto u
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ == 0 {
		goto u
	}
	jY = m.G41
	jZ = m.G5
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, i, jZ)
	a = m.M
	if jY != fR {
		O = fR
		goto d
	}
	j0 = m.G41
	fS = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < fS {
		goto u
	}
	j1 = m.G41
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = fT
	if fT != 0 {
		goto u
	}
	j2 = m.G41
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
u:
	j3 = m.G1
	j4 = m.G5
	Fn13154(m, i, j4, j3+122354, 1)
	a = m.M
	goto X
Z:
	kB = *(*float64)(unsafe.Add(a, uint32(i)+8))
	jV = m.Env.PyFloat_FromDouble(m, base.F64_add(b0, kB))
	a = m.M
	O = jV
	goto d
dw:
	gH = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(gH, float64(-1)) != 0 {
		b0 = gH
		goto Z
	}
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU != 0 {
		goto X
	}
	b0 = float64(-1)
	goto Z
dx:
	b0 = base.F64_convert_i32_s(fO)
	goto Z
Y:
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kc)+48))
	if f1 == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 == 0 {
		goto v
	}
	kd = m.G41
	f3 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, i, g)
	a = m.M
	if kd != f3 {
		O = f3
		goto d
	}
	ke = m.G41
	f4 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < f4 {
		goto v
	}
	kf = m.G41
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = f5
	if f5 != 0 {
		goto v
	}
	kg = m.G41
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ki
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 88
	km = m.G10
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, kl+122758, b+32)
	a = m.M
	goto X
ba:
	ka = m.G36
	fZ = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	if fZ == 0 {
		goto Y
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if f0 == 0 {
		goto Y
	}
	kb = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, i, g)
	a = m.M
	O = kb
	goto d
dE:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if j9&1 == 0 {
		goto ba
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if bS < 1073741824 {
		bT = bS
		goto V
	}
	a3 = bS
	goto W
dF:
	fX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fX) {
		goto ba
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fY = j8 * (1 - fX&3)
	if fY != 0 {
		goto dC
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bR {
		a3 = bR
		goto W
	}
	bT = bR
	goto V
dz:
	kv = m.Env.PyObject_SetAttr(m, c, ga, at)
	a = m.M
	gc = kv
	goto dA
dB:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	a8 = r
	bY = r
	bZ = gh
	a9 = b
	ba = ah
	goto ad
bj:
	kz = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = bW
	bY = a7
	bZ = kz
	a9 = b
	ba = bX
	goto ad
}
func Fn13406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eO, b, br, eP, an, bs, aQ, bt, aR, bu, eQ, bv, eR, aS, bw, aT int32
	var bx, ao, eS, eT, eU, eV, by, eW, bz, aU, aV, bA, eX, bB, bC, aW int32
	var N, O, eY, eZ, e0, e1, bD, f, j, aX, e2, bE, e3, bF, e4, e5 int32
	var u, e6, e7, bG, bH, E, e8, bI, bJ, e9, fa, fb, fc, bK, c, fd int32
	var bL, bM, F, bN, bO, bP, ap, fe, G, bQ, ff, aq, aY, bR, bS, bT int32
	var bU, V, P, bV, bW, bX, H, bY, bZ, b0, b1, b2, fg, b3, b4, b5 int32
	var b6, b7, ar, as, W, fh, aZ, I, fi, b8, a0, b9, a1, ca, fj, A int32
	var k, l, fk, cb, fl, cc, fm, fn, d, B, cd, fo, a2, fp, X, ce int32
	var cf, fq, fr, fs, a3, Y, cg, ch, ci, cj, ck, ft, a4, fu, Z, cl int32
	var cm, fv, fw, fx, a5, aa, cn, co, cp, cq, cr, fy, a6, fz, ab, cs int32
	var ct, fA, fB, fC, a7, ac, cu, cv, cw, cx, cy, cz, fD, cA, fE, cB int32
	var fF, fG, e, a8, fH, fI, cC, at, cD, fJ, fK, fL, fM, cE, au, cF int32
	var cG, cH, cI, fN, cJ, fO, cK, av, cL, cM, cN, cO, cP, cQ, fP, cR int32
	var fQ, cS, fR, cT, cU, cV, cW, cX, cY, cZ, c0, fS, c1, fT, c2, fU int32
	var n, h, fV, fW, c3, a9, ba, bb, ad, v, c4, c5, c6, c7, fX, fY int32
	var fZ, f0, f1, bc, c8, c9, f2, bd, f3, f4, f5, da, f6, f7, f8, f9 int32
	var Q, db, dc, ga, dd, de, gb, gc, df, gd, ge, gf, gg, R, dg, dh int32
	var gh, di, gi, dj, gj, gk, gl, gm, gn, be, bf, dk, dl, gp, dm, gq int32
	var aw, ax, ae, gr, bg, J, gs, dn, bh, do, bi, dp, gt, K, g, i int32
	var dq, gu, gv, ay, az, dr, ds, dt, du, S, dv, af, dw, T, dx, dy int32
	var dz, dA, gw, dB, dC, dD, dE, dF, dG, dH, dI, dJ, w, gx, dK, gy int32
	var aA, aB, L, C, gz, dL, gA, gB, gC, gD, gE, bj, gF, dM, bk, dN int32
	var gG, dO, bl, dP, gH, gI, bm, gJ, bn, gK, bo, gL, ag, dQ, dR, gM int32
	var gN, gO, gP, gQ, dS, x, gR, dT, gS, dU, gT, gU, y, gV, dV, dW int32
	var dX, gW, gX, bp, bq, dY, dZ, d0, d1, U, ah, d2, d3, gY, gZ, aC int32
	var d4, d5, d6, d7, g0, d8, d9, aD, ea, eb, aE, ec, ed, aF, ee, ef int32
	var eg, aG, eh, ei, ej, ek, el, em, en, eo, ep, o, p, q, eq, aH int32
	var er, es, et, eu, ev, ew, ai, r, s, t, aI, ex, ey, aj, D, ak int32
	var aJ, ez, eA, aK, eB, eC, eD, eE, g1, z, aL, eF, eG, aM, eH, eI int32
	var al, aN, g2, g3, g4, aO, eJ, eK, aP, eL, eM, eN, am int32
	var g5 int64
	_, _ = eU, g4
	eO = m.G0
	b = eO - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	br = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	g5 = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g5
	if l3 == 0 {
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto T
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto U
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 59884
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 30144
	eS = m.G10
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, ao+122397, b)
	a = m.M
h:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto q
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eL {
		goto q
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eM
	if eM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	eN = m.G1
	Fn13203(m, eN+59852, 403, eN+2479)
	a = m.M
	am = 0
i:
	m.G0 = b + 96
	return am
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO == 0 {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eJ {
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eK
	if eK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 59884
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 30144
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, aN+122397, b+32)
	a = m.M
	goto g
aF:
	al = N + 2
	goto e
aG:
	al = N + 3
	goto e
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	e2 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[120])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bF == aX {
		goto aH
	}
	e4 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, j, bE)
	a = m.M
	u = e4
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	e6 = m.G1
	if u != 0 {
		goto aJ
	}
	aj = 415
	D = 0
	ak = e6 + 2479
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == 0 {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		goto r
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK == 0 {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		goto s
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if D == 0 {
		goto t
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto t
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	g1 = m.G1
	Fn13203(m, g1+59852, aj, ak)
	a = m.M
	z = 0
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eG
	if eG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		am = z
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eH {
		am = z
		goto i
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eI
	if eI != 0 {
		am = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	am = z
	goto i
V:
	bz = (2 - l2) & 3
	if bz == 0 {
		aW = l2
		goto aK
	}
	aU = l2
	aV = b + 64 + l2<<2
	bA = bz
aL:
	eX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eX == 0 {
		al = aU
		goto e
	}
	bB = aU + 1
	bC = bA + -1
	if bC != 0 {
		aU = bB
		aV = aV + 4
		bA = bC
		goto aL
	}
	aW = bB
aK:
	if uint32(l2+1) < 3 {
		goto j
	}
	N = aW
	O = b + 64 + aW<<2
aM:
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if eY == 0 {
		al = N
		goto e
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if eZ != 0 {
		goto aN
	}
	al = N + 1
	goto e
aC:
	eV = m.G1
	by = 0
	eW = Fn13324(m, l3, bs, b+72, b+64, l2, an, eV+59884, by)
	a = m.M
	if eW < by {
		goto g
	}
	goto V
T:
	if l2 != 2 {
		goto aE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bw {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bw + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bx {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bx + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto j
U:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bu {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bu + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	eQ = m.G1
	bv = 0
	eR = Fn13324(m, l3, bs, b+72, b+64, l2, an, eQ+59884, bv)
	a = m.M
	if eR < bv {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto V
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bt {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bt + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	goto U
aN:
	e0 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if e0 == 0 {
		goto aF
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if e1 == 0 {
		goto aG
	}
	bD = N + 4
	if bD != 2 {
		N = bD
		O = O + 16
		goto aM
	}
	goto j
aH:
	e5 = m.Env.PyObject_GetAttr(m, j, bE)
	a = m.M
	u = e5
	goto aI
aJ:
	e7 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[121])))
	E = m.Env.X_PyType_Lookup(m, bG, bH)
	a = m.M
	if E == 0 {
		goto aS
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e8)+136))
	if bI != 0 {
		goto aT
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		c = E
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ + 1
	c = E
W:
	fd = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[122])))
	F = m.Env.X_PyType_Lookup(m, bL, bM)
	a = m.M
	if F == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+136))
	if bO != 0 {
		goto aV
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bP + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = F
	bQ = bN
aX:
	ff = m.G43
	if bQ == ff {
		goto aY
	}
	V = G
	P = 0
	bV = -2147483648
	bW = b + 76
aZ:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	H = Fn13193(m, V, bW, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if P == bX {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	fg = m.G1
	if H == b2 {
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	b7 = b + 76
	if H != 0 {
		goto a0
	}
	ar = 415
a1:
	if H != 0 {
		goto a2
	}
	as = fg + 2479
a3:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aZ = fh
a4:
	I = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if I == 0 {
		goto a5
	}
	fi = m.G5
	if I != fi {
		goto a6
	}
a5:
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if b8 != 0 {
		aZ = b8
		goto a4
	}
	a0 = 0
	A = a0
	k = a0
	l = a0
a7:
	fk = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[123])))
	fl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cc == 0 {
		goto a8
	}
	fm = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, j, cb)
	a = m.M
	d = fm
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	B = 416
	if d != 0 {
		goto ba
	}
	n = 0
	h = B
a:
	Fn13174(m, n)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn13174(m, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn13174(m, fW)
	a = m.M
	c3 = m.G1
	Fn13203(m, c3+59852, h, c3+2479)
	a = m.M
	Fn13334(m, W, b+92, b+88, b+84)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	ad = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if ad == 0 {
		goto x
	}
	v = Fn13200(m, c, ad)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	if v == 0 {
		goto x
	}
	fX = m.G31
	if v == fX {
		goto ac
	}
	fY = m.G30
	if v == fY {
		goto ac
	}
	fZ = m.G5
	if v != fZ {
		goto bb
	}
ac:
	f0 = m.G31
	bc = base.B2i32(v == f0)
bc:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if bc < 0 {
		goto x
	}
	if bc != 0 {
		goto bd
	}
	f2 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, f2, a9, ba, bb)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
x:
	Fn13335(m, W, k, A, l)
	a = m.M
	f3 = m.G1
	ai = f3 + 2479
l:
	r = 415
	s = 0
	t = ai
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI == 0 {
		aj = r
		D = s
		ak = t
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		aj = r
		D = s
		ak = t
		goto k
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		aj = r
		D = s
		ak = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aj = r
	D = s
	ak = t
	goto k
aT:
	fc = m.G1
	bK = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, E, u, bG)
	a = m.M
	if bK != 0 {
		c = bK
		goto W
	}
	ai = fc + 2479
	goto l
aS:
	e9 = m.G4
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	m.Env.PyErr_SetObject(m, fa, bH)
	a = m.M
	fb = m.G1
	ai = fb + 2479
	goto l
b:
	eq = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = K
	if aH == 0 {
		goto y
	}
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < er {
		goto y
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = es
	if es != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		goto z
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eu
	if eu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if i == 0 {
		r = o
		s = p
		t = q
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ev {
		r = o
		s = p
		t = q
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ew
	if ew != 0 {
		r = o
		s = p
		t = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = o
	s = p
	t = q
	goto c
d:
	en = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < eo {
		z = en
		goto f
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = eo + 1
	z = ep
	goto f
A:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
m:
	bn = m.G1
	Fn13203(m, bn+59852, aA, aB)
	a = m.M
	Fn13334(m, ae, b+84, b+92, b+88)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[124])))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[125])))
	gL = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bo, gL)
	a = m.M
	if ag == 0 {
		goto be
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dQ {
		x = ag
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dQ + 1
	x = ag
ae:
	gR = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[126])))
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dU == 0 {
		goto bf
	}
	gT = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, x, dT)
	a = m.M
	y = gT
bg:
	gV = m.G1
	dV = 422
	if y != 0 {
		goto bh
	}
	o = dV
	p = x
	q = gV + 2479
	goto b
bi:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	gJ = m.G1
	r = bf
	s = be
	t = gJ + 2479
	goto c
n:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bg = gr
bj:
	J = *(*int32)(unsafe.Add(a, uint32(bg)))
	if J == 0 {
		goto bk
	}
	gs = m.G5
	if J != gs {
		goto bl
	}
bk:
	dn = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if dn != 0 {
		bg = dn
		goto bj
	}
	bh = 0
	K = bh
	g = bh
	i = bh
bm:
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dq {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dq + 1
bn:
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G43
	if gu == gv {
		goto bo
	}
	S = 0
	dv = -2147483647
	af = f
	dw = b7
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = Fn13193(m, af, dw, dv)
	a = m.M
	if S == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dx {
		goto B
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dy
	if dy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	gw = m.G1
	if T == 0 {
		goto bq
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if g == 0 {
		goto C
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dD {
		goto C
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	if dE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if K == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if i == 0 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto d
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI == 0 {
		goto A
	}
	goto d
bd:
	Fn13174(m, a9)
	a = m.M
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	Fn13174(m, ba)
	a = m.M
	Fn13174(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
	Fn13335(m, W, k, A, l)
	a = m.M
	gq = m.G1
	aw = h
	ax = gq + 2479
	goto n
w:
	gn = m.G1
	be = 0
	bf = 415
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto br
	}
	r = bf
	s = be
	t = gn + 2479
	goto c
aU:
	gl = m.G4
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	m.Env.PyErr_SetObject(m, gm, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto w
aV:
	ap = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, F, u, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	if ap == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = ap
	bQ = fe
	goto aX
aY:
	aq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bR + 1
bs:
	bS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bS {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bS + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto ah
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	V = aq
	P = aY
	bV = 1
	bW = b + 72
	goto aZ
a0:
	ar = 0
	goto a1
a2:
	as = 0
	goto a3
a6:
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b9 + 1
bu:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ca {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ca + 1
bv:
	fj = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	A = I
	k = a1
	l = fj
	goto a7
a8:
	fn = m.Env.PyObject_GetAttr(m, j, cb)
	a = m.M
	d = fn
	goto a9
E:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	gh = m.G1
	if R != 0 {
		goto bw
	}
	ai = gh + 2479
	goto l
bx:
	gb = m.G1
	gc = m.Env.Py_EnterRecursiveCall(m, gb+19140)
	a = m.M
	if gc != 0 {
		goto aj
	}
	df = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, c, cR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if df != 0 {
		R = df
		goto E
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		goto aj
	}
	ge = m.G1
	gf = m.G12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+55227)
	a = m.M
aj:
	R = 0
	goto E
F:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	ga = m.G1
	if Q != 0 {
		goto by
	}
	ai = ga + 2479
	goto l
bz:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+19140)
	a = m.M
	if f5 != 0 {
		goto al
	}
	da = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, c, c1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if da != 0 {
		Q = da
		goto F
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto al
	}
	f7 = m.G1
	f8 = m.G12
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+55227)
	a = m.M
al:
	Q = 0
	goto F
ba:
	cd = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[124])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[127])))
	fp = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a2, fp)
	a = m.M
	if X == 0 {
		goto bA
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ce + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	Y = X
bC:
	cg = Fn13358(m, d, Y)
	a = m.M
	if cg < 0 {
		n = d
		h = B
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		goto am
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci
	if ci != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	if cg == cj {
		goto an
	}
	ck = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[124])))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[128])))
	fu = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a4, fu)
	a = m.M
	if Z == 0 {
		goto bD
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = Z
bF:
	cn = Fn13358(m, d, aa)
	a = m.M
	if cn < 0 {
		n = d
		h = B
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto ao
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	if cn == cq {
		goto an
	}
	cr = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[124])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[129])))
	fz = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a6, fz)
	a = m.M
	if ab == 0 {
		goto bG
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = ab
bI:
	cu = Fn13358(m, d, ac)
	a = m.M
	if cu < 0 {
		n = d
		h = B
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto ap
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto aq
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cz
	if cu == cz {
		goto ar
	}
	fD = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[130])))
	fE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cB == 0 {
		goto bJ
	}
	fF = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, j, cA)
	a = m.M
	e = fF
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	a8 = 417
	if e != 0 {
		goto bL
	}
	n = 0
	h = a8
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	n = d
	h = B
	goto a
bA:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bM
	}
	fq = m.G11
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cf, fr)
	a = m.M
	if fs == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	a3 = Fn13206(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	if a3 == 0 {
		n = d
		h = B
		goto a
	}
	Y = a3
	goto bC
ar:
	if k == 0 {
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto H
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if A == 0 {
		goto I
	}
	cX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	fS = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[131])))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if c2 != 0 {
		goto bz
	}
	fU = m.Env.PyObject_Call(m, c, c1, int32(0))
	a = m.M
	Q = fU
	goto F
an:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto as
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ar
bD:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bN
	}
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cm, fw)
	a = m.M
	if fx == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	a5 = Fn13206(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	if a5 == 0 {
		n = d
		h = B
		goto a
	}
	aa = a5
	goto bF
bG:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bO
	}
	fA = m.G11
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ct, fB)
	a = m.M
	if fC == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	a7 = Fn13206(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	if a7 == 0 {
		n = d
		h = B
		goto a
	}
	ac = a7
	goto bI
bJ:
	fG = m.Env.PyObject_GetAttr(m, j, cA)
	a = m.M
	e = fG
	goto bK
bL:
	fH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = m.G20
	if fH != fI {
		goto bP
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cC <= at {
		goto at
	}
	if at <= cC>>1 {
		goto at
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cD + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fJ+at<<2))) = f
o:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto au
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fN = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < cJ {
		goto bR
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = cJ + 1
bR:
	cK = *(*int32)(unsafe.Add(a, uint32(W)+92))
	av = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = A
	if av == 0 {
		goto K
	}
	cL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	if k == 0 {
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if l == 0 {
		goto M
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto M
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	fP = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[131])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if cS != 0 {
		goto bx
	}
	fR = m.Env.PyObject_Call(m, c, cR, int32(0))
	a = m.M
	R = fR
	goto E
bP:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	cE = 0
	au = m.Env.PyObject_VectorcallMethod(m, fM, b+72, int32(-2147483646), cE)
	a = m.M
	if au == cE {
		n = e
		h = a8
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto o
at:
	fK = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= fK {
		goto o
	}
	n = e
	h = a8
	goto a
bb:
	f1 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bc = f1
	goto bc
by:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(dd <= 1073741823) {
		aw = ar
		ax = as
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		aw = ar
		ax = as
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aw = ar
	ax = as
	goto n
bw:
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	gi = m.G5
	if 1073741823 < di {
		z = gi
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	gj = m.G5
	if dj != 0 {
		z = gj
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	gk = m.G5
	z = gk
	goto f
br:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	gp = m.G1
	if dl == 0 {
		goto bi
	}
	r = bf
	s = be
	t = gp + 2479
	goto c
bl:
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < do {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = do + 1
bS:
	bi = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dp {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dp + 1
bT:
	gt = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	g = bi
	i = gt
	goto bm
bo:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr + 1
bU:
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ds + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		goto av
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	if du != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	S = ay
	dv = 2
	af = az
	dw = b + 72
	goto bp
bq:
	dJ = 420
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	gx = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	gy = m.G11
	if dK == 0 {
		o = dJ
		p = w
		q = gx + 2479
		goto b
	}
	if T != 0 {
		goto bW
	}
	aA = 420
bX:
	if T != 0 {
		goto bY
	}
	aB = gw + 2479
bZ:
	L = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	C = *(*int32)(unsafe.Add(a, uint32(gy)))
	if L == C {
		goto m
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gz)+84))
	if dL&67108864 == 0 {
		goto b0
	}
	gA = Fn13392(m, L, C)
	a = m.M
	bm = gA
aw:
	if bm != 0 {
		goto m
	}
	o = aA
	p = w
	q = aB
	goto b
bW:
	aA = aw
	goto bX
bY:
	aB = ax
	goto bZ
b0:
	gB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+84))
	if -1 < gC {
		goto p
	}
	if -1 < dL {
		goto p
	}
	gD = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gD&1073741824 == 0 {
		goto p
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gE&64 == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bj == 0 {
		goto b1
	}
	gF = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if 1 <= dM {
		goto b2
	}
	o = dJ
	p = w
	q = gF + 2479
	goto b
p:
	gI = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bm = gI
	goto aw
b1:
	bl = L
b3:
	if bl == 0 {
		goto b4
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dP == C {
		goto m
	}
	bl = dP
	goto b3
b2:
	bk = bj + 16
	dN = dM
b5:
	gG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gG == C {
		goto m
	}
	dO = dN + -1
	if dO != 0 {
		bk = bk + 4
		dN = dO
		goto b5
	}
	o = aA
	p = w
	q = aB
	goto b
b4:
	gH = m.G14
	bm = base.B2i32(C == gH)
	goto aw
be:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto ax
	}
	gM = m.G1
	gN = m.G11
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dR, gO)
	a = m.M
	if gP != 0 {
		goto b6
	}
	o = 422
	p = w
	q = gM + 2479
	goto b
ax:
	gQ = m.G1
	dS = Fn13206(m, bo)
	a = m.M
	if dS != 0 {
		x = dS
		goto ae
	}
	o = 422
	p = w
	q = gQ + 2479
	goto b
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bf:
	gU = m.Env.PyObject_GetAttr(m, x, dT)
	a = m.M
	y = gU
	goto bg
bh:
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dW {
		goto ay
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dX
	if dX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gX = m.G43
	if gW == gX {
		goto b7
	}
	U = 0
	ah = y
	d2 = -2147483646
	d3 = b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gZ
	aC = Fn13193(m, ah, d3, d2)
	a = m.M
	if U == 0 {
		goto N
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d4 {
		goto N
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d5
	if d5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d6 {
		goto az
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7
	if d7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	g0 = m.G1
	if aC != 0 {
		goto b9
	}
	o = dV
	p = 0
	q = g0 + 2479
	goto b
b7:
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dY + 1
ca:
	dZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dZ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dZ + 1
cb:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d0 {
		goto aA
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d1
	if d1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	U = bq
	ah = bp
	d2 = 3
	d3 = b + 72
	goto b8
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d8 {
		goto aB
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d9
	if d9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto O
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ea {
		goto O
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eb
	if eb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == 0 {
		goto P
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == 0 {
		goto Q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto Q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ef
	if ef != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	eg = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = K
	if aG == 0 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eh {
		goto R
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ei
	if ei != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if i == 0 {
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto d
	}
	goto A
	goto A
}
