//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p17"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+116710)
	return b
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV + 36185
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV + 30796
	iz = m.G10
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, bV+124823, b+48)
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
	Fn389(m, id+36174, 6043, id+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + 36185
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd + 30796
	lt = m.G10
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, cd+124823, b+80)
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
	Fn389(m, hG+36174, b7, hG+2451)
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
	iD = Fn526(m, l3, du, b+112, cv, b+144, l2, bU, iC+36185, cv)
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
	iy = Fn526(m, l3, du, b+112, cp, b+144, l2, bU, ix+36185, cp)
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
	Fn389(m, hs+36174, l, hs+2451)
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
	e = Fn400(m, a5, ej, ek)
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
	f = Fn395(m, dK, g, er)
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
	Fn389(m, d5+36174, 6059, d5+2451)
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
	g = Fn646(m, aj, dK)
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
	q = Fn592(m, c, g, d0)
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
	iM = Fn598(m, v)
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
	dZ = Fn411(m, cB)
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
	es = Fn597(m, f, ja)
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
	S = Fn574(m, e, v, et)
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
	aq = Fn574(m, e, v, cJ)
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
	bX = Fn574(m, S, ap, ew)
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
	eE = Fn411(m, cI)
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
	eS = Fn400(m, a8, eQ, eR)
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
	e4 = Fn424(m, js)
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
	fa = Fn411(m, cN)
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
	i = Fn400(m, ba, fu, fv)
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
	c1 = Fn400(m, bg, ga, gb)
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
	kv = Fn555(m)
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
	gw = 30796
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gv + gw
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, gv+60307, b+32)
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
	j4 = m.Env.PyErr_Format(m, j3, j1+124907, b)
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
	fN = 30796
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fM + fN
	j5 = m.G25
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, fM+60307, b+16)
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
	fN = 125401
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
	ka = Fn558(m, j9)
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
	f5 = Fn411(m, cY)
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
	gw = 125401
	goto cK
bZ:
	aE = Fn646(m, aD, dL)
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
	V = Fn591(m, aE, kA)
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
	aF = Fn618(m, v, kC)
	a = m.M
	if aF == 0 {
		de = V
		goto R
	}
	gE = 0
	gF = Fn393(m, V, aF)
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
func Fn3667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, wV, b, c, fw, wW, wX, fx, jn, wY, wZ, w0, w1, jo, w2, w3 int32
	var aI, jp, dn, jq, w4, w5, w6, jr, js, w7, w8, w9, fy, jt, xa, xb int32
	var xc, ca, xd, xe, xf, xg, do, ju, fz, jv, jw, fA, jx, xh, fB, xi int32
	var cb, jy, jz, xj, xk, xl, jA, fC, jB, jC, fD, jD, xm, xn, fE, xo int32
	var jE, xp, bc, xq, xr, jF, xs, jG, jH, jI, jJ, jK, jL, jM, jN, xt int32
	var bz, xu, xv, xw, xx, xy, jO, fF, fG, fH, jP, xz, xA, xB, jQ, xC int32
	var jR, xD, xE, jS, jT, jU, fI, fJ, fK, jV, jW, jX, jY, jZ, xF, j0 int32
	var j1, j2, dp, xG, xH, fL, fM, j3, j4, fN, fO, fP, j5, j6, dq, dr int32
	var j7, cc, xI, fQ, j8, j9, fR, ka, kb, ds, xJ, kc, xK, xL, xM, xN int32
	var aJ, kd, xO, ke, xP, kf, xQ, xR, fS, kg, kh, xS, ki, cd, xT, xU int32
	var xV, xW, kj, kk, kl, km, xX, xY, kn, bA, xZ, x0, ko, kp, bB, fT int32
	var x1, x2, bC, fU, kq, kr, fV, fW, fX, ks, kt, ce, dt, du, x3, x4 int32
	var x5, ku, kv, fY, kw, kx, ky, kz, kA, fZ, kB, kC, kD, x6, dv, f0 int32
	var f1, dw, N, f2, kE, kF, kG, x7, x8, f3, bD, kH, kI, f4, kJ, kK int32
	var x9, ya, yb, dx, kL, kM, kN, kO, kP, yc, yd, ye, kQ, kR, kS, cf int32
	var kT, kU, yf, yg, yh, yi, yj, f5, yk, kV, kW, f6, kX, kY, kZ, bE int32
	var yl, ym, k0, f7, f8, yn, f9, bd, yo, k1, ga, k2, gb, k3, yp, aK int32
	var k4, yq, gc, yr, cg, k5, k6, ys, yt, yu, gd, aL, yv, yw, dy, ge int32
	var k7, k8, k9, la, bF, lb, lc, ld, yx, yy, le, lf, gf, lg, lh, li int32
	var lj, lk, dz, ll, lm, ln, dA, lo, lp, lq, lr, ls, yz, be, yA, yB int32
	var yC, yD, yE, dB, lt, lu, lv, yF, lw, yG, yH, yI, yJ, yK, yL, yM int32
	var lx, yN, gg, yO, ch, ly, lz, yP, yQ, yR, lA, gh, dC, yS, yT, ad int32
	var yU, yV, ci, yW, lB, yX, lC, yY, yZ, gi, gj, lD, lE, y0, y1, bG int32
	var cj, lF, lG, gk, gl, lH, lI, aM, ck, dD, dE, y2, y3, y4, y5, y6 int32
	var cl, lJ, y7, lK, y8, gm, lL, lM, gn, lN, lO, lP, lQ, lR, lS, lT int32
	var gp, lU, lV, lW, lX, gq, dF, lY, lZ, gr, gs, l3, cm, l4, y9, za int32
	var l5, l6, gt, gu, l7, zb, l8, gv, dG, H, cn, zc, zd, l9, ze, gw int32
	var ma, gx, mb, mc, gy, gz, md, me, zf, zg, zh, gA, mf, mg, bH, aN int32
	var mh, gB, mi, mj, mk, zi, zj, gC, zk, bI, gD, ml, mm, gE, gF, mn int32
	var mo, zl, zm, zn, dH, mp, mq, mr, ms, zo, zp, zq, gG, mt, mu, mv int32
	var co, mw, mx, zr, zs, zt, zu, zv, dI, zw, my, mz, dJ, mA, mB, mC int32
	var dK, zx, mD, mE, mF, mG, mH, zy, gH, zz, cp, mI, mJ, zA, zB, zC int32
	var mK, an, zD, mL, zE, mM, zF, zG, gI, mN, mO, mP, dL, zH, zI, mQ int32
	var gJ, mR, mS, mT, zJ, cq, zK, mU, gK, aO, gL, mV, zL, mW, zM, mX int32
	var zN, zO, mY, mZ, m0, zP, gM, zQ, cr, m1, m2, zR, zS, zT, m3, ao int32
	var zU, m4, zV, m5, zW, zX, gN, m6, m7, m8, m9, zY, zZ, na, gO, nb int32
	var nc, nd, z0, z1, cs, z2, ne, gP, aP, gQ, nf, z3, ng, z4, z5, z6 int32
	var nh, ni, ct, gR, z7, gS, gT, gU, nj, z8, z9, bf, nk, cu, nl, dM int32
	var nm, Aa, Ab, gV, nn, no, Ac, Ad, np, Ae, nq, gW, nr, ns, bJ, Af int32
	var Ag, ap, cv, Ah, nt, Ai, nu, Aj, Ak, dN, gX, nv, nw, nx, Al, ny int32
	var gY, Am, nz, An, Ao, gZ, g0, cw, Ap, nA, g1, Aq, Ar, cx, As, nB int32
	var At, nC, Au, Av, cy, g2, nD, nE, nF, Aw, nG, g3, Ax, nH, Ay, Az int32
	var g4, cz, AA, g5, g6, AB, AC, g7, g8, nI, AD, g9, bg, AE, nJ, ha int32
	var nK, hb, nL, AF, nM, nN, nO, AG, hc, AH, cA, nP, nQ, AI, AJ, AK int32
	var nR, aq, AL, AM, hd, cB, nS, nT, he, hf, nU, nV, bh, dO, dP, nW int32
	var AN, AO, dQ, nX, nY, nZ, n0, hg, hh, AP, n1, n2, bi, AQ, n3, n4 int32
	var n5, aQ, n6, AR, n7, n8, n9, bj, oa, ob, oc, dR, AS, od, bk, AT int32
	var hi, dS, oe, of, og, oh, oi, oj, ok, ol, AU, cC, dT, om, on, hj int32
	var oo, op, oq, or, os, ot, AV, AW, AX, AY, AZ, A0, dU, ou, ov, hk int32
	var cD, hl, ow, ox, A1, hm, bl, A2, oy, hn, oz, ho, oA, A3, oB, oC int32
	var oD, dV, oE, A4, A5, bm, hp, oF, oG, A6, A7, hq, ar, hr, ae, hs int32
	var ht, hu, as, at, hv, hw, dW, bK, cE, cF, E, aR, I, A8, A9, O int32
	var oH, hx, oI, Ba, Bb, oJ, oK, hy, oL, Bc, oM, hz, oN, oO, cG, Bd int32
	var Be, Bf, Bg, hA, oP, oQ, oR, Bh, Bi, Bj, dX, oS, hB, oT, cH, hC int32
	var oU, oV, oW, oX, oY, hD, oZ, o0, hE, o1, Bk, hF, aS, Bl, o2, o3 int32
	var hG, o4, o5, Bm, o6, o7, Bn, Bo, Bp, o8, Bq, Br, hH, o9, pa, pb int32
	var pc, pd, pe, cI, cJ, pf, dY, pg, ph, dZ, Bs, pi, pj, pk, pl, Bt int32
	var hI, Bu, cK, pm, pn, Bv, Bw, Bx, po, au, By, Bz, hJ, cL, pp, pq int32
	var hK, hL, pr, ps, bn, d0, d1, pt, BA, BB, d2, pu, pv, pw, px, py int32
	var d3, pz, pA, bL, pB, BC, BD, BE, BF, BG, pC, pD, pE, BH, cM, pF int32
	var pG, pH, pI, BI, hM, BJ, cN, pJ, pK, BK, BL, BM, pL, hN, d4, BN int32
	var BO, hO, cO, pM, pN, hP, hQ, hR, pO, pP, aT, d5, d6, BP, BQ, BR int32
	var pQ, pR, hS, pS, pT, aU, bM, hT, BS, pU, pV, bo, BT, pW, pX, pY int32
	var aV, BU, pZ, p0, p1, bp, p2, p3, p4, d7, BV, hU, p5, BW, hV, cP int32
	var p6, p7, hW, hX, hY, p8, p9, aW, d8, d9, qa, BX, BY, qb, qc, hZ int32
	var qd, qe, qf, ea, qg, qh, h0, qi, qj, BZ, h1, bq, B0, qk, h2, ql int32
	var h3, qm, B1, eb, ec, ed, ee, qn, B2, qo, h4, B3, B4, qp, ef, qq int32
	var qr, B5, h5, qs, qt, h6, qu, qv, h7, qw, qx, B6, B7, B8, B9, eg int32
	var qy, qz, eh, qA, qB, qC, ei, qD, qE, qF, ej, qG, qH, qI, ek, qJ int32
	var qK, qL, qM, Ca, Cb, Cc, bN, Cd, qN, Ce, Cf, Cg, qO, Ch, Ci, Cj int32
	var Ck, K, qP, qQ, qR, qS, Cl, Cm, Cn, Co, Cp, h8, qT, qU, Cq, Cr int32
	var Cs, Ct, h9, el, qV, qW, qX, em, qY, qZ, q0, en, q1, q2, q3, eo int32
	var q4, q5, q6, q7, q8, q9, ra, Cu, rb, Cv, rc, Cw, Cx, Cy, rd, Cz int32
	var CA, CB, CC, av, re, rf, rg, rh, bO, CD, ia, CE, CF, CG, ri, rj int32
	var rk, rl, CH, CI, rm, rn, F, G, CJ, cQ, cR, cS, ro, rp, aw, bP int32
	var rq, ep, rr, rs, rt, eq, ru, rv, rw, er, rx, ry, rz, es, rA, rB int32
	var rC, rD, rE, rF, CK, CL, CM, et, CN, rG, CO, CP, CQ, rH, CR, CS int32
	var CT, CU, br, rI, rJ, ib, rK, rL, rM, rN, rO, rP, CV, rQ, CW, CX int32
	var CY, CZ, C0, rR, C1, af, cT, bQ, aX, aY, C2, C3, C4, C5, C6, ic int32
	var rS, rT, C7, C8, C9, Da, id, bR, ax, ay, rU, eu, rV, rW, rX, rY int32
	var ev, rZ, r0, ew, r1, r2, r3, ex, r4, r5, r6, ey, r7, r8, r9, sa int32
	var ez, sb, sc, sd, se, sf, sg, P, Db, sh, Dc, si, Dd, De, Df, sj int32
	var Dg, Dh, Di, Dj, bs, sk, sl, sm, sn, so, sp, Dk, Dl, Dm, Dn, eA int32
	var sq, sr, cU, ss, st, o, p, d, l, Do, Dp, eB, su, Dq, bS, sv int32
	var sw, sx, ie, Dr, Ds, eC, sy, sz, Dt, Du, cV, Dv, Dw, ig, cW, sA int32
	var sB, ih, ii, ij, sC, sD, eD, cX, eE, Dx, Dy, Dz, DA, DB, ik, sE int32
	var sF, sG, eF, sH, sI, sJ, eG, sK, sL, sM, eH, sN, sO, sP, DC, bT int32
	var bU, DD, il, DE, sQ, DF, im, DG, DH, DI, DJ, DK, DL, DM, DN, cY int32
	var DO, sR, sS, DP, DQ, DR, sT, DS, sU, ag, sV, sW, cZ, DT, DU, DV int32
	var DW, sX, sY, sZ, c0, DX, DY, DZ, D0, s0, s1, s2, c1, D1, D2, D3 int32
	var D4, s3, s4, s5, D5, in, bt, D6, s6, io, s7, ip, s8, D7, Q, R int32
	var S, s9, ta, D8, iq, D9, c2, tb, tc, Ea, Eb, Ec, ir, eI, Ed, td int32
	var Ee, te, Ef, Eg, ah, eJ, is, tf, tg, c3, Eh, Ei, Ej, Ek, th, El int32
	var it, ti, Em, tj, tk, iu, tl, En, tm, bV, Eo, Ep, iv, tn, to, eK int32
	var Eq, bW, iw, tp, tq, Er, Es, ix, bX, tr, ts, iy, iz, tt, tu, eL int32
	var bu, eM, Et, Eu, Ev, Ew, Ex, Ey, Ez, aZ, tv, EA, eN, tw, tx, iA int32
	var ty, tz, tA, tB, tC, tD, tE, tF, tG, iB, tH, tI, EB, eO, tJ, tK int32
	var bY, iC, iD, a0, bZ, iE, b0, tL, tM, eP, tN, tO, tP, tQ, tR, tS int32
	var iF, iG, iH, iI, iJ, iK, iL, w, x, j, J, z, T, A, B, eQ int32
	var tT, tU, tV, eR, tW, tX, tY, eS, tZ, t0, t1, eT, t2, t3, t4, eU int32
	var t5, t6, t7, t8, EC, bv, a1, ED, t9, EE, EF, EG, EH, EI, iM, ua int32
	var iN, ub, EJ, uc, iO, ud, EK, EL, iP, eV, ue, EM, iQ, EN, c4, uf int32
	var ug, EO, EP, EQ, uh, iR, iS, iT, iU, iV, iW, az, ER, ES, iX, iY int32
	var ui, uj, uk, ul, c5, um, un, ET, EU, EV, eW, uo, up, uq, ur, us int32
	var ut, uu, iZ, uv, uw, i0, ux, uy, EW, EX, uz, uA, b1, uB, bw, uC int32
	var c6, uD, uE, eX, EY, EZ, eY, uF, uG, uH, uI, uJ, uK, i1, E0, E1 int32
	var E2, U, L, V, W, X, a2, Y, uL, eZ, uM, uN, uO, uP, c7, uQ int32
	var uR, e0, e1, E3, E4, E5, E6, E7, E8, uS, uT, E9, i2, uU, uV, s int32
	var t, r, u, v, uW, e2, e3, e4, e5, e6, e7, uX, uY, aA, aB, Z int32
	var aC, aD, uZ, e8, u0, u1, C, D, k, q, aE, u2, e9, u3, u4, u5 int32
	var fa, u6, u7, u8, fb, u9, va, vb, vc, Fa, bx, a3, Fb, vd, Fc, Fd int32
	var Fe, Ff, Fg, i3, ve, vf, i4, Fh, vg, i5, vh, Fi, Fj, i6, vi, Fk int32
	var Fl, vj, Fm, i7, Fn, c8, vk, vl, Fo, Fp, Fq, i8, a4, Fr, Fs, fc int32
	var i9, vm, vn, vo, vp, b2, c9, vq, vr, Ft, Fu, vs, vt, vu, vv, vw int32
	var vx, da, vy, vz, vA, ja, vB, vC, jb, jc, aF, jd, vD, b3, fd, fe int32
	var Fv, Fw, ff, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ int32
	var a5, a6, aa, a7, a8, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, je, vR int32
	var n, vS, db, vT, dc, vU, vV, fg, vW, vX, vY, vZ, v0, v1, a9, fh int32
	var fi, v2, v3, v4, fj, v5, v6, fk, fl, v7, v8, jf, v9, aG, FG, wa int32
	var wb, wc, jg, wd, dd, we, jh, wf, b4, b5, ji, FH, b6, b7, FI, jj int32
	var FJ, wg, FK, jk, FL, FM, FN, FO, FP, FQ, FR, FS, de, FT, wh, wi int32
	var FU, FV, FW, wj, FX, wk, ai, FY, fm, FZ, F0, wl, wm, wn, wo, fn int32
	var wp, wq, wr, ws, wt, wu, b8, fo, fp, F1, F2, fq, wv, ww, wx, wy int32
	var wz, wA, fr, f, g, e, h, i, wB, df, dg, dh, di, dj, dk, wC int32
	var wD, aj, ak, ab, al, am, fs, wE, wF, b9, dl, aH, ba, dm, ft, wG int32
	var wH, wI, wJ, fu, wK, wL, fv, wM, wN, F3, wO, bb, by, ac, F4, wP int32
	var wQ int32
	var wR, jl, jm, wS, wT, wU int64
	_, _, _, _, _, _, _, _, _, _ = ye, yh, zq, zt, Bg, Bj, Bp, EZ, Fw, F2
	y = 0
	wV = m.G0
	b = wV - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	fw = b + 116
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch wW {
	case 0:
		goto dN
	case 1:
		goto dO
	case 2:
		goto dP
	case 3:
		goto dQ
	case 4:
		goto dR
	case 5:
		goto dS
	case 6:
		goto dT
	case 7:
		goto dU
	case 8:
		goto dV
	case 9:
		goto dW
	default:
		wP = b
		wQ = y
	}
dX:
	m.G0 = wP + 176
	return wQ
d:
	F4 = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	wP = ac
	wQ = F4
	goto dX
g:
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = -1
	Fn3462(m, bb)
	a = m.M
	ac = by
	goto d
p:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+160))
	if ft == 0 {
		goto E
	}
	wG = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < wG {
		goto E
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = wH
	if wH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
E:
	if ba == 0 {
		goto F
	}
	wI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < wI {
		goto F
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = wJ
	if wJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
F:
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+156))
	if fu == 0 {
		goto G
	}
	wK = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < wK {
		goto G
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = wL
	if wL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
G:
	fv = *(*int32)(unsafe.Add(a, uint32(aH)+140))
	if fv == 0 {
		goto H
	}
	wM = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < wM {
		goto H
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = wN
	if wN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
H:
	F3 = *(*int32)(unsafe.Add(a, uint32(dl)+88))
	if F3 == 0 {
		bb = b9
		by = aH
		goto g
	}
	wO = m.G1
	Fn3657(m)
	a = m.M
	Fn3449(m, wO+45370, dm, wO+1025)
	a = m.M
	bb = b9
	by = aH
	goto g
h:
	fs = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if fs == 0 {
		b9 = aj
		dl = ak
		aH = ab
		ba = al
		dm = am
		goto p
	}
	wE = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < wE {
		b9 = aj
		dl = ak
		aH = ab
		ba = al
		dm = am
		goto p
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = wF
	if wF != 0 {
		b9 = aj
		dl = ak
		aH = ab
		ba = al
		dm = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	b9 = aj
	dl = ak
	aH = ab
	ba = al
	dm = am
	goto p
I:
	wC = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < wC {
		aj = df
		ak = dg
		ab = di
		al = dj
		am = dk
		goto h
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = wD
	if wD != 0 {
		aj = df
		ak = dg
		ab = di
		al = dj
		am = dk
		goto h
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	aj = df
	ak = dg
	ab = di
	al = dj
	am = dk
	goto h
a:
	wB = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if wB == 0 {
		aj = f
		ak = g
		ab = e
		al = h
		am = i
		goto h
	}
	df = f
	dg = g
	dh = wB
	di = e
	dj = h
	dk = i
	goto I
bJ:
	vV = *(*int32)(unsafe.Add(a, uint32(vR)+92))
	fg = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vU
	if fg == 0 {
		goto J
	}
	vW = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < vW {
		goto J
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = vX
	if vX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
J:
	if dc == 0 {
		goto K
	}
	vY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < vY {
		goto K
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = vZ
	if vZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
K:
	if db == 0 {
		goto L
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < v0 {
		goto L
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = v1
	if v1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
L:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(n)+148)) = fh
	*(*int32)(unsafe.Add(a, uint32(n)+152)) = fh
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if fi == fh {
		goto M
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < v2 {
		goto M
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = v3
	if v3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
M:
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = v4
	fj = *(*int32)(unsafe.Add(a, uint32(n)+156))
	if fj == v4 {
		goto N
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < v5 {
		goto N
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = v6
	if v6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
N:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(n)+140)) = fk
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = fk
	*(*int32)(unsafe.Add(a, uint32(n)+164)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if fl == fk {
		goto O
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < v7 {
		goto O
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = v8
	if v8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
O:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = jf
	v9 = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = jf
	if aG == jf {
		goto dY
	}
	FG = m.G5
	if aG != FG {
		goto dZ
	}
dY:
	wa = 0
	if aG == wa {
		goto P
	}
	wb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < wb {
		goto P
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = wc
	if wc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	wf = 0
	b4 = wf
	b5 = wf
	ji = wa
d0:
	Fn3647(m, a9, n+152, n+148, n+144)
	a = m.M
	FH = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(vS)+68))
	b7 = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[10])))
	if b7 == 0 {
		goto bK
	}
	FI = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[11])))
	if jj == 4 {
		goto d1
	}
	switch jj + -128 {
	case 0:
		goto d2
	case 1:
		goto bK
	case 2:
		goto d3
	default:
	}
	switch jj + -1 {
	case 0:
		goto d4
	default:
	case 2:
		goto d5
	}
bK:
	FS = m.G0
	de = FS - 16
	m.G0 = de
	FT = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[12])))
	if wh != 0 {
		wj = wh
		goto d6
	}
	wi = 0
	FU = Fn3681(m)
	a = m.M
	if FU < wi {
		wk = wi
		goto d7
	}
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[12])))
	wj = FW
d6:
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = 0
	FX = Fn3439(m, wj, de+12, -2147483647)
	a = m.M
	wk = FX
d7:
	m.G0 = de + 16
	ai = wk
q:
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = ai
	if ai != 0 {
		goto d8
	}
	Fn3653(m, a9, b5, ji, b4)
	a = m.M
	FY = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Fn3405(m, FY)
	a = m.M
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(n)+152)) = fm
	FZ = *(*int32)(unsafe.Add(a, uint32(n)+148))
	Fn3405(m, FZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+148)) = fm
	F0 = *(*int32)(unsafe.Add(a, uint32(n)+144))
	Fn3405(m, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = fm
	f = je
	g = a9
	e = n
	h = fm
	i = 272
	goto a
d9:
	FA = *(*int32)(unsafe.Add(a, uint32(k)+168))
	*(*int32)(unsafe.Add(a, uint32(q)+124)) = FA
	FB = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = FB
	FC = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(q)+132)) = FC
	FD = *(*int32)(unsafe.Add(a, uint32(k)+152))
	*(*int32)(unsafe.Add(a, uint32(q)+136)) = FD
	FE = *(*int32)(unsafe.Add(a, uint32(k)+148))
	*(*int32)(unsafe.Add(a, uint32(q)+140)) = FE
	FF = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(q)+148)) = FF
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = 7
	ac = k
	goto d
e:
	Fx = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	Fy = *(*int32)(unsafe.Add(a, uint32(aa)+148))
	Fz = *(*int32)(unsafe.Add(a, uint32(aa)+144))
	je = a5
	vR = a6
	n = aa
	vS = a7
	db = Fx
	vT = a8
	dc = Fz
	vU = Fy
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(vP))) = 0
	a5 = vL
	a6 = vM
	aa = vN
	a7 = vO
	a8 = vQ
	goto e
Q:
	vD = m.Env.PyThreadState_Get(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+160))
	fd = *(*int32)(unsafe.Add(a, uint32(aF)+156))
	fe = *(*int32)(unsafe.Add(a, uint32(aF)+168))
	if fe == 0 {
		goto bM
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	if Fv == b3 {
		goto bM
	}
	Fw = m.Env.PyException_SetTraceback(m, fe, b3)
	a = m.M
bM:
	ff = *(*int32)(unsafe.Add(a, uint32(vD)+88))
	*(*int32)(unsafe.Add(a, uint32(vD)+88)) = fe
	if ff == 0 {
		goto R
	}
	vE = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < vE {
		goto R
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = vF
	if vF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
R:
	if fd == 0 {
		goto S
	}
	vG = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < vG {
		goto S
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = vH
	if vH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
S:
	if b3 == 0 {
		goto T
	}
	vI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < vI {
		goto T
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = vJ
	if vJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
T:
	vK = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+168)) = vK
	*(*int32)(unsafe.Add(a, uint32(aF)+156)) = vK
	vL = jb
	vM = jc
	vN = aF
	vO = jd
	vP = aF + 160
	vQ = 270
	goto bL
r:
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = u2
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+140))
	if e9 == u2 {
		goto U
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < u3 {
		goto U
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = u4
	if u4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
U:
	u5 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = u5
	fa = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if fa == u5 {
		goto V
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < u6 {
		goto V
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = u7
	if u7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
V:
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = u8
	fb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if fb == u8 {
		goto W
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < u9 {
		goto W
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = va
	if va != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
W:
	vb = 0
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = vb
	vc = *(*int32)(unsafe.Add(a, uint32(D)+88))
	Fa = m.G70
	if vc == vb {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = aE
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(vc)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(Fa)))
	if bx == a3 {
		goto X
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	vd = *(*int32)(unsafe.Add(a, uint32(Fb)+84))
	if vd&67108864 == 0 {
		goto ea
	}
	Fc = Fn3646(m, bx, a3)
	a = m.M
	i6 = Fc
bN:
	if i6 == 0 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = aE
		goto e
	}
X:
	vi = m.G1
	Fn3449(m, vi+45303, aE, vi+1025)
	a = m.M
	Fn3647(m, D, k+156, k+168, k+160)
	a = m.M
	Fk = *(*int32)(unsafe.Add(a, uint32(q)+36))
	Fl = m.G5
	if Fk == Fl {
		jb = C
		jc = D
		aF = k
		jd = q
		goto Q
	}
	vj = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[13])))
	i7 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[14])))
	Fn = *(*int32)(unsafe.Add(a, uint32(i7)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, Fm, i7, Fn)
	a = m.M
	if c8 == 0 {
		goto eb
	}
	vk = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < vk {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = vk + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = c8
	a4 = c8
ed:
	Fr = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Fs = m.G43
	if Fr == Fs {
		goto ee
	}
	b2 = 0
	c9 = a4
	vq = k + 116
	vr = -2147483647
ef:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = b2
	Ft = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+116)) = Ft
	Fu = Fn3439(m, c9, vq, vr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = Fu
	if b2 == 0 {
		goto Y
	}
	vs = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < vs {
		goto Y
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = vt
	if vt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
Y:
	vu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < vu {
		goto bO
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = vv
	if vv != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bO:
	vw = 0
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = vw
	vx = 268
	da = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if da == vw {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = vx
		goto e
	}
	vy = Fn3668(m, C, da, k+172)
	a = m.M
	vz = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < vz {
		goto bP
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = vA
	if vA != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = 0
	if vy == 1 {
		goto d9
	}
	if vy != 0 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = vx
		goto e
	}
	ja = *(*int32)(unsafe.Add(a, uint32(k)+172))
	vB = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < vB {
		goto bQ
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = vC
	if vC != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(k)+172)) = 0
	jb = C
	jc = D
	aF = k
	jd = q
	goto Q
k:
	uZ = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+168)) = uZ
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)+156))
	if e8 == uZ {
		C = aA
		D = aB
		k = Z
		q = aC
		aE = aD
		goto r
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < u0 {
		C = aA
		D = aB
		k = Z
		q = aC
		aE = aD
		goto r
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = u1
	if u1 != 0 {
		C = aA
		D = aB
		k = Z
		q = aC
		aE = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	C = aA
	D = aB
	k = Z
	q = aC
	aE = aD
	goto r
bR:
	uX = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < uX {
		aA = e2
		aB = e3
		Z = e4
		aC = e5
		aD = e7
		goto k
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = uY
	if uY != 0 {
		aA = e2
		aB = e3
		Z = e4
		aC = e5
		aD = e7
		goto k
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	aA = e2
	aB = e3
	Z = e4
	aC = e5
	aD = e7
	goto k
b:
	uW = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if uW == 0 {
		aA = s
		aB = t
		Z = r
		aC = u
		aD = v
		goto k
	}
	e2 = s
	e3 = t
	e4 = r
	e5 = u
	e6 = uW
	e7 = v
	goto bR
x:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = e0
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = e1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = e1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = e1
	E3 = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = E4
	E5 = m.G67
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	E7 = Fn3439(m, E6, d+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = E7
	E8 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	Fn3405(m, E8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = e1
	uS = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if uS != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	C = o
	D = p
	k = d
	q = l
	aE = 265
	goto r
f:
	uL = *(*int32)(unsafe.Add(a, uint32(L)+92))
	eZ = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = a2
	if eZ == 0 {
		goto Z
	}
	uM = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < uM {
		goto Z
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = uN
	if uN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
Z:
	if W == 0 {
		goto aa
	}
	uO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uO {
		goto aa
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = uP
	if uP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aa:
	c7 = 0
	if Y == c7 {
		f = U
		g = L
		e = V
		h = c7
		i = X
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < uQ {
		f = U
		g = L
		e = V
		h = c7
		i = X
		goto a
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = uR
	if uR != 0 {
		f = U
		g = L
		e = V
		h = c7
		i = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	f = U
	g = L
	e = V
	h = c7
	i = X
	goto a
eh:
	E0 = *(*int32)(unsafe.Add(a, uint32(j)+164))
	*(*int32)(unsafe.Add(a, uint32(J)+124)) = E0
	E1 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = E1
	*(*int32)(unsafe.Add(a, uint32(J)+148)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+136)) = B
	E2 = *(*int32)(unsafe.Add(a, uint32(j)+140))
	*(*int32)(unsafe.Add(a, uint32(J)+132)) = E2
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = 9
	ac = j
	goto d
bS:
	uE = m.Env.PyThreadState_Get(m)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b1)+160))
	if c6 == 0 {
		goto bT
	}
	EY = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if EY == bw {
		goto bT
	}
	EZ = m.Env.PyException_SetTraceback(m, c6, bw)
	a = m.M
bT:
	eY = *(*int32)(unsafe.Add(a, uint32(uE)+88))
	*(*int32)(unsafe.Add(a, uint32(uE)+88)) = c6
	if eY == 0 {
		goto ab
	}
	uF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < uF {
		goto ab
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = uG
	if uG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
ab:
	if eX == 0 {
		goto ac
	}
	uH = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < uH {
		goto ac
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = uI
	if uI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
ac:
	if bw == 0 {
		goto ad
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < uJ {
		goto ad
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = uK
	if uK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ad:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+164)) = i1
	*(*int32)(unsafe.Add(a, uint32(b1)+160)) = i1
	*(*int32)(unsafe.Add(a, uint32(b1)+140)) = i1
	U = uz
	L = uA
	V = b1
	W = uB
	X = 285
	a2 = uC
	Y = uD
	goto f
ae:
	ER = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ES = m.G43
	if ER == ES {
		goto ei
	}
	c5 = az
	um = j + 116
	un = -2147483647
ej:
	ET = *(*int32)(unsafe.Add(a, uint32(j)+168))
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = ET
	EU = *(*int32)(unsafe.Add(a, uint32(J)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = EU
	EV = Fn3439(m, c5, um, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = EV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+168))
	if eW == 0 {
		goto af
	}
	uo = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < uo {
		goto af
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = up
	if up != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = 0
	uq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < uq {
		goto bU
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ur
	if ur != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bU:
	us = 284
	ut = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if ut == 0 {
		U = w
		L = x
		V = j
		W = z
		X = us
		a2 = A
		Y = B
		goto f
	}
	uu = Fn3668(m, w, ut, j+172)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+156))
	uv = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < uv {
		goto bV
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = uw
	if uw != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	if uu == 1 {
		goto eh
	}
	if uu != 0 {
		U = w
		L = x
		V = j
		W = z
		X = us
		a2 = A
		Y = B
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	ux = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < ux {
		goto bW
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = uy
	if uy != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = 0
	EW = *(*int32)(unsafe.Add(a, uint32(j)+140))
	EX = *(*int32)(unsafe.Add(a, uint32(j)+164))
	uz = w
	uA = x
	b1 = j
	uB = z
	bw = EW
	uC = A
	c6 = EX
	uD = B
	goto bS
ag:
	U = iR
	L = iS
	V = iT
	W = iU
	X = 284
	a2 = iV
	Y = iW
	goto f
i:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+168))
	if eQ == 0 {
		goto ah
	}
	tT = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < tT {
		goto ah
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = tU
	if tU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
ah:
	tV = 0
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = tV
	eR = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if eR == tV {
		goto ai
	}
	tW = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < tW {
		goto ai
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = tX
	if tX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
ai:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = tY
	eS = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if eS == tY {
		goto aj
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < tZ {
		goto aj
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = t0
	if t0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aj:
	t1 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = t1
	eT = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if eT == t1 {
		goto ak
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < t2 {
		goto ak
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = t3
	if t3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ak:
	t4 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = t4
	eU = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if eU == t4 {
		goto al
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < t5 {
		goto al
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = t6
	if t6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
al:
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = t7
	t8 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	EC = m.G70
	if t8 == t7 {
		U = w
		L = x
		V = j
		W = z
		X = T
		a2 = A
		Y = B
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t8)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(EC)))
	if bv == a1 {
		goto am
	}
	ED = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	t9 = *(*int32)(unsafe.Add(a, uint32(ED)+84))
	if t9&67108864 == 0 {
		goto ek
	}
	EE = Fn3646(m, bv, a1)
	a = m.M
	iP = EE
bX:
	if iP == 0 {
		U = w
		L = x
		V = j
		W = z
		X = T
		a2 = A
		Y = B
		goto f
	}
am:
	eV = m.G1
	Fn3449(m, eV+45303, T, eV+1025)
	a = m.M
	Fn3647(m, x, j+160, j+164, j+140)
	a = m.M
	ue = 0
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = ue
	EM = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[13])))
	iQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[14])))
	EN = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	c4 = m.Env.X_PyDict_GetItem_KnownHash(m, EM, iQ, EN)
	a = m.M
	if c4 == ue {
		goto el
	}
	uf = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < uf {
		az = c4
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = uf + 1
	az = c4
	goto ae
an:
	w = iF
	x = iG
	j = iH
	J = iI
	z = iJ
	T = 276
	A = iK
	B = iL
	goto i
ao:
	tL = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+160)) = tL
	tM = *(*int32)(unsafe.Add(a, uint32(iC)+92))
	eP = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = iE
	*(*int32)(unsafe.Add(a, uint32(a0)+172)) = iD
	if eP == tL {
		goto ap
	}
	tN = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < tN {
		goto ap
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = tO
	if tO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ap:
	if bZ == 0 {
		goto aq
	}
	tP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < tP {
		goto aq
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = tQ
	if tQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	if b0 == 0 {
		bb = bY
		by = a0
		goto g
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < tR {
		bb = bY
		by = a0
		goto g
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = tS
	if tS != 0 {
		bb = bY
		by = a0
		goto g
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bb = bY
	by = a0
	goto g
y:
	Do = *(*int32)(unsafe.Add(a, uint32(l)+36))
	Dp = m.G5
	if Do != Dp {
		goto em
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = eB
	su = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < su {
		bS = eB
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = su + 1
	Dq = *(*int32)(unsafe.Add(a, uint32(d)+168))
	bS = Dq
en:
	sv = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if sv != -1 {
		goto eo
	}
	e2 = o
	e3 = p
	e4 = d
	e5 = l
	e6 = bS
	e7 = 262
	goto bR
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ss = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ss {
		o = l0
		p = l1
		d = b
		l = c
		goto y
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = st
	if st != 0 {
		o = l0
		p = l1
		d = b
		l = c
		goto y
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	o = l0
	p = l1
	d = b
	l = c
	goto y
s:
	if P == 0 {
		o = l0
		p = l1
		d = b
		l = c
		goto y
	}
	Db = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[16])))
	Dc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	si = *(*int32)(unsafe.Add(a, uint32(Dc)+64))
	if si != 0 {
		goto ep
	}
	Dd = m.Env.PyObject_Call(m, P, sh, int32(0))
	a = m.M
	bs = Dd
bY:
	sk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sk {
		goto bZ
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sl
	if sl != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bZ:
	sm = 252
	if bs == 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = sm
		goto b
	}
	sn = Fn3668(m, l0, bs, b+172)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < so {
		goto b0
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = sp
	if sp != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
b0:
	if sn == 1 {
		goto eq
	}
	if sn != 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = sm
		goto b
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cU = Dk
	goto ar
er:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ew == 0 {
		goto as
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < r1 {
		goto as
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = r2
	if r2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
as:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r3
	ex = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ex == r3 {
		goto at
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < r4 {
		goto at
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = r5
	if r5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
at:
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r6
	ey = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ey == r6 {
		goto au
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < r7 {
		goto au
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = r8
	if r8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
au:
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ez = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = cT
	if ez == r9 {
		goto av
	}
	sb = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < sb {
		goto av
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = sc
	if sc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
av:
	if aX == 0 {
		goto aw
	}
	sd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < sd {
		goto aw
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = se
	if se != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aw:
	if aY == 0 {
		P = bQ
		goto s
	}
	sf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sf {
		P = bQ
		goto s
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sg
	if sg != 0 {
		P = bQ
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	P = bQ
	goto s
l:
	rU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = bR
	if eu == 0 {
		goto ax
	}
	rV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < rV {
		goto ax
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = rW
	if rW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
ax:
	if ax == 0 {
		goto ay
	}
	rX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < rX {
		goto ay
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = rY
	if rY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	ev = 252
	if ay == 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = ev
		goto b
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rZ {
		s = l0
		t = l1
		r = b
		u = c
		v = ev
		goto b
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = r0
	if r0 != 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = ev
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	s = l0
	t = l1
	r = b
	u = c
	v = ev
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	C2 = m.G31
	if af == C2 {
		goto b1
	}
	C3 = m.G30
	if af == C3 {
		goto b1
	}
	C4 = m.G5
	if af != C4 {
		goto es
	}
b1:
	C5 = m.G31
	ic = base.B2i32(af == C5)
et:
	rS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rS {
		goto b2
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rT
	if rT != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b2:
	if ic < 0 {
		bR = cT
		ax = aX
		ay = aY
		goto l
	}
	if ic != 0 {
		goto er
	}
	C7 = m.Env.PyThreadState_Get(m)
	a = m.M
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Da = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3479(m, C7, C8, C9, Da)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = id
	bR = cT
	ax = aX
	ay = aY
	goto l
aA:
	dW = hq
	bK = hr
	cE = hs
	cF = ht
	E = hu
	aR = hv
	I = hw
aB:
	switch dW {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
	}
	Fn3405(m, aR)
	a = m.M
	Fn3405(m, cF)
	a = m.M
	Fn3405(m, I)
	a = m.M
	if E == 0 {
		bO = I
		goto t
	}
	Cu = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[16])))
	Cv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(Cv)+64))
	if rc != 0 {
		goto ew
	}
	Cw = m.Env.PyObject_Call(m, E, rb, int32(0))
	a = m.M
	av = Cw
aC:
	re = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < re {
		goto b3
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = rf
	if rf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b3:
	if av == 0 {
		goto aD
	}
	rg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rg {
		bO = av
		goto t
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rh
	if rh == 0 {
		ia = av
		goto b4
	}
	bO = av
t:
	CD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rm = CD
	rn = bO
ex:
	dW = 0
	bK = rm
	I = rn
	goto aB
ey:
	A6 = m.G4
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	m.Env.PyErr_SetObject(m, A7, n2)
	a = m.M
	s = l0
	t = l1
	r = b
	u = c
	v = hg
	goto b
u:
	hp = 252
	oF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oF {
		s = l0
		t = l1
		r = b
		u = c
		v = hp
		goto b
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oG
	if oG != 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = hp
		goto b
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	s = l0
	t = l1
	r = b
	u = c
	v = hp
	goto b
ez:
	A4 = m.G4
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	m.Env.PyErr_SetObject(m, A5, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bm = aQ
	goto u
aE:
	ow = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ow {
		goto b5
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ox
	if ox != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	A1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	hm = A1
eA:
	bl = *(*int32)(unsafe.Add(a, uint32(hm)))
	if bl == 0 {
		goto eB
	}
	A2 = m.G5
	if bl != A2 {
		goto eC
	}
eB:
	oy = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	if oy != 0 {
		hm = oy
		goto eA
	}
	hn = 0
	oB = hn
	oC = hn
	oD = hn
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hk
	dV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	oE = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oE {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = oE + 1
eE:
	hq = 0
	ar = oB
	hr = dV
	ae = hl
	hs = 0
	ht = y
	hu = y
	as = oC
	at = oD
	hv = y
	hw = y
	goto aA
v:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g7
	g8 = m.Env.PyList_New(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g8
	if g8 != 0 {
		goto eF
	}
	f = l0
	g = l1
	e = b
	h = g7
	i = 250
	goto a
eG:
	cx = 229
	if ap == 0 {
		f = l0
		g = l1
		e = b
		h = bJ
		i = cx
		goto a
	}
	As = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[17])))
	At = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(At)+72))
	if nC == 0 {
		goto eH
	}
	Au = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, ap, nB)
	a = m.M
	cy = Au
eI:
	if cy == 0 {
		f = l0
		g = l1
		e = b
		h = bJ
		i = cx
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nD = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < nD {
		goto b6
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = nE
	if nE != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
b6:
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nF
	Aw = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[18])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ax = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(Ax)+72))
	if nH == nF {
		goto eJ
	}
	Ay = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, g3, nG)
	a = m.M
	g4 = Ay
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g4
	if g4 != 0 {
		goto eL
	}
	f = l0
	g = l1
	e = b
	h = cy
	i = cx
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dN
	if dN == 0 {
		f = l0
		g = l1
		e = b
		h = bJ
		i = cv
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nv = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nv {
		goto b8
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = nw
	if nw != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
b8:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nx
	Al = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[18])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Am = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if nz == nx {
		goto eM
	}
	An = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, gY, ny)
	a = m.M
	gZ = An
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gZ
	g0 = 0
	if gZ == g0 {
		f = l0
		g = l1
		e = b
		h = g0
		i = cv
		goto a
	}
	cw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cw == 0 {
		f = l0
		g = l1
		e = b
		h = g0
		i = cv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = dN
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(cw)+20)) = Ap
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nA
	g1 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g1
	if g1 != 0 {
		goto eO
	}
	f = l0
	g = l1
	e = b
	h = cw
	i = cv
	goto a
eP:
	Ak = m.Env.PyObject_GetAttr(m, ap, nt)
	a = m.M
	dN = Ak
	goto b7
b9:
	f = l0
	g = l1
	e = b
	h = 0
	i = 226
	goto a
ca:
	Ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nq = m.Env.PyObject_IsInstance(m, Ae, np)
	a = m.M
	if nq == -1 {
		goto b9
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nr = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < nr {
		goto cb
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = ns
	if ns != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
cb:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[19])))
	ap = Fn3434(m, Ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	if nq == bJ {
		goto eG
	}
	cv = 227
	if ap == 0 {
		f = l0
		g = l1
		e = b
		h = bJ
		i = cv
		goto a
	}
	Ah = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[20])))
	Ai = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(Ai)+72))
	if nu == 0 {
		goto eP
	}
	Aj = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, ap, nt)
	a = m.M
	dN = Aj
	goto b7
cc:
	f = l0
	g = l1
	e = b
	h = 0
	i = 240
	goto a
cd:
	f = l0
	g = l1
	e = b
	h = 0
	i = 241
	goto a
eQ:
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3653(m, l1, Ac, Ad, aK)
	a = m.M
	f = l0
	g = l1
	e = b
	h = be
	i = 221
	goto a
aF:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gq
	if dF == 0 {
		goto aG
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lY {
		goto aG
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = lZ
	if lZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aG:
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 0
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gr
	gs = m.Env.PyList_New(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gs
	if gs != 0 {
		goto eR
	}
	f = l0
	g = l1
	e = b
	h = gr
	i = 239
	goto a
z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	yl = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ym = m.G17
	if yl != ym {
		goto eS
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < k0 {
		f8 = bE
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = k0 + 1
	f8 = bE
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	yn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	f9 = yn
eT:
	bd = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bd == 0 {
		goto eU
	}
	yo = m.G5
	if bd != yo {
		goto eV
	}
eU:
	k1 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if k1 != 0 {
		f9 = k1
		goto eT
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ga
	aK = ga
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	k4 = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[13])))
	gc = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[21])))
	yr = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, yq, gc, yr)
	a = m.M
	if cg == 0 {
		goto eX
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < k5 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = k5 + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	aL = cg
eZ:
	yv = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	yw = m.G43
	if yv == yw {
		goto e0
	}
	bF = 0
	lb = aL
	lc = b + 116
	ld = -2147483647
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bF
	yx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = yx
	yy = Fn3439(m, lb, lc, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = yy
	if bF == 0 {
		goto aH
	}
	le = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < le {
		goto aH
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = lf
	if lf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aH:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lg {
		goto cf
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = lh
	if lh != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
cf:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if lj == li {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = lj
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lk
	dz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dz == lk {
		goto aJ
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ll {
		goto aJ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lm
	if lm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aJ:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ln
	dA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dA == ln {
		goto aK
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lo {
		goto aK
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lp
	if lp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aK:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq
	if aK == lq {
		goto aL
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lr {
		goto aL
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ls
	if ls != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
e2:
	yL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yM = m.G5
	if yL == yM {
		goto e3
	}
	lx = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[13])))
	gg = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[22])))
	yO = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, yN, gg, yO)
	a = m.M
	if ch == 0 {
		goto e4
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ly {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ly + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	np = ch
	goto ca
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dv
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f0
	f1 = Fn3640(m, dv, f0, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f1
	dw = 217
	if f1 != 0 {
		goto e6
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = dw
	goto a
aN:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	x1 = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	x2 = m.G43
	if x1 == x2 {
		goto e7
	}
	ce = 0
	dt = b + 116
	du = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ce
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	x5 = Fn3439(m, x4, dt, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x5
	Fn3405(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ku {
		goto cg
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kv
	if kv != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cg:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kw = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < kw {
		goto ch
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = kx
	if kx != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ch:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if kz != 0 {
		goto e8
	}
	aj = l0
	ak = l1
	ab = b
	al = ky
	am = 216
	goto h
ci:
	f = l0
	g = l1
	e = b
	h = 0
	i = 216
	goto a
cj:
	xG = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	xH = m.G43
	if xG == xH {
		goto e9
	}
	dq = b + 116
	dr = -2147483648
aP:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j7
	cc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	xI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fQ = Fn3439(m, xI, dq, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fQ
	if cc == j7 {
		goto aQ
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j8 {
		goto aQ
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j9
	if j9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ka = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < ka {
		goto ck
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = kb
	if kb != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
ck:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	if fQ != 0 {
		goto fa
	}
	f = l0
	g = l1
	e = b
	h = ds
	i = 212
	goto a
fb:
	hq = 1
	ar = jG
	hr = y
	ae = jF
	hs = jI
	ht = jM
	hu = jK
	as = jH
	at = jJ
	hv = jL
	hw = jN
	goto aA
dW:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	wU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = wU
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = wU
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jY
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xF
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jZ
	if l2 != 0 {
		uz = l0
		uA = l1
		b1 = b
		uB = j0
		bw = jZ
		uC = j2
		c6 = jX
		uD = j1
		goto bS
	}
	iR = l0
	iS = l1
	iT = b
	iU = j0
	iV = j2
	iW = j1
	goto ag
dV:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = jV
	if l2 == jV {
		iF = l0
		iG = l1
		iH = b
		iI = c
		iJ = fI
		iK = fK
		iL = fJ
		goto an
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jW {
		bY = l0
		iC = l1
		iD = l2
		a0 = b
		bZ = fI
		iE = fK
		b0 = fJ
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jW + 1
	bY = l0
	iC = l1
	iD = l2
	a0 = b
	bZ = fI
	iE = fK
	b0 = fJ
	goto ao
dU:
	xC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jR
	xD = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	wT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = wT
	jS = *(*int32)(unsafe.Add(a, uint32(c)+140))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = wT
	jU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xC
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jT
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jS
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jU
	if l2 != 0 {
		jb = l0
		jc = l1
		aF = b
		jd = c
		goto Q
	}
	je = l0
	vR = l1
	n = b
	vS = c
	db = jT
	vT = 268
	dc = jU
	vU = jS
	goto bJ
dT:
	wS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = wS
	xz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	xA = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = wS
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xz
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xA
	if l2 != 0 {
		goto fc
	}
	s = l0
	t = l1
	r = b
	u = c
	v = 252
	goto b
dS:
	xt = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bz
	xu = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xv = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = jm
	xw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	xx = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = jm
	xy = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xt
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xv
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xu
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xx
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xy
	jO = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bz
	fF = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bz
	fG = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bz
	fH = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = jm
	if l2 == bz {
		bR = fG
		ax = fF
		ay = fH
		goto l
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jP {
		af = l2
		cT = fG
		bQ = jO
		aX = fF
		aY = fH
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jP + 1
	af = l2
	cT = fG
	bQ = jO
	aX = fF
	aY = fH
	goto az
dR:
	xp = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bc
	xq = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xr = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = jl
	jF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	xs = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = jl
	jG = *(*int32)(unsafe.Add(a, uint32(c)+152))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xp
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xr
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xs
	jI = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bc
	jK = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bc
	jL = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bc
	jM = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bc
	jN = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bc
	if l2 == bc {
		goto fb
	}
	hq = 2
	ar = jG
	hr = y
	ae = jF
	hs = jI
	ht = jM
	hu = jK
	as = jH
	at = jJ
	hv = jL
	hw = jN
	goto aA
dQ:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jD
	xm = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xn = *(*int32)(unsafe.Add(a, uint32(c)+128))
	wR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = wR
	fE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	xo = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = wR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xn
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xm
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xo
	if l2 == jD {
		bm = fE
		goto u
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jE {
		hk = l2
		cD = fD
		hl = fE
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jE + 1
	hk = l2
	cD = fD
	hl = fE
	goto aE
dP:
	if l2 != 0 {
		goto fd
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = 232
	goto a
dO:
	if l2 == 0 {
		goto ci
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jB {
		dv = l2
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jB + 1
	dv = l2
	goto aM
dN:
	wX = m.G5
	if l2 == wX {
		goto fe
	}
	fx = 0
	jn = 145
	if l2 == fx {
		f = l0
		g = l1
		e = b
		h = fx
		i = jn
		goto a
	}
	wY = m.G1
	wZ = m.G10
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	m.Env.PyErr_SetString(m, w0, wY+79133)
	a = m.M
	f = l0
	g = l1
	e = b
	h = fx
	i = jn
	goto a
fe:
	w1 = m.G5
	jo = *(*int32)(unsafe.Add(a, uint32(w1)))
	if 1073741823 < jo {
		goto ff
	}
	w2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(w2))) = jo + 1
ff:
	w3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w3
	aI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aI
	if aI == 0 {
		aj = l0
		ak = l1
		ab = b
		al = 0
		am = 196
		goto h
	}
	jp = 0
	dn = 196
	jq = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[23])))
	w5 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[24])))
	w6 = m.Env.PyDict_SetItem(m, aI, w4, w5)
	a = m.M
	if w6 < jp {
		f = l0
		g = l1
		e = b
		h = jp
		i = dn
		goto a
	}
	jr = 0
	js = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[25])))
	w8 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[26])))
	w9 = m.Env.PyDict_SetItem(m, aI, w7, w8)
	a = m.M
	if w9 < jr {
		f = l0
		g = l1
		e = b
		h = jr
		i = dn
		goto a
	}
	fy = 0
	jt = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[27])))
	xb = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[28])))
	xc = m.Env.PyDict_SetItem(m, aI, xa, xb)
	a = m.M
	if xc < fy {
		f = l0
		g = l1
		e = b
		h = fy
		i = dn
		goto a
	}
	ca = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[29])))
	xe = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[30])))
	xf = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[13])))
	xg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[31])))
	do = Fn3438(m, ca+720600, 8, xd, c, xe, xf, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	if do == 0 {
		f = l0
		g = l1
		e = b
		h = fy
		i = dn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = aI
	ju = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ju {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ju + 1
	fz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jv = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jv {
		goto aR
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = jw
	if jw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = do
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	jx = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[13])))
	fB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[32])))
	xi = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, xh, fB, xi)
	a = m.M
	if cb == fA {
		goto fg
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jy {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = jy + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	dp = cb
	goto cj
fg:
	jz = m.Env.PyErr_Occurred(m)
	a = m.M
	if jz == 0 {
		goto cl
	}
	xj = m.G11
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_GivenExceptionMatches(m, jz, xk)
	a = m.M
	if xl != 0 {
		goto fi
	}
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jA
	f = l0
	g = l1
	e = b
	h = jA
	i = 212
	goto a
cl:
	fC = Fn3452(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fC
	if fC != 0 {
		dp = fC
		goto cj
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = 212
	goto a
fi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cl
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l2
	jC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jC {
		gq = l2
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jC + 1
	gq = l2
	goto aF
fc:
	jQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jQ {
		cU = l2
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jQ + 1
	cU = l2
	goto ar
e9:
	fL = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < j3 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = j3 + 1
fj:
	j4 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < j4 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = j4 + 1
fk:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fM
	fO = 1
	fP = b + 112
	j5 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < j5 {
		dq = fP
		dr = fO
		goto aP
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = j6
	if j6 != 0 {
		dq = fP
		dr = fO
		goto aP
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	dq = fP
	dr = fO
	goto aP
fa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fQ
	xJ = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if 1073741823 < kc {
		goto fl
	}
	xK = m.G5
	*(*int32)(unsafe.Add(a, uint32(xK))) = kc + 1
fl:
	xL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = xL
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[19])))
	aJ = Fn3434(m, xN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	kd = 214
	if aJ == 0 {
		f = l0
		g = l1
		e = b
		h = ds
		i = kd
		goto a
	}
	xO = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[33])))
	xP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(xP)+72))
	if kf == 0 {
		goto fm
	}
	xQ = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, aJ, ke)
	a = m.M
	fS = xQ
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS
	if fS == 0 {
		f = l0
		g = l1
		e = b
		h = ds
		i = kd
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kg {
		goto cm
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kh
	if kh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cm:
	xS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xS
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ki
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ki
	cd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	xT = m.G31
	if cd == xT {
		goto cn
	}
	xU = m.G30
	if cd == xU {
		goto cn
	}
	xV = m.G5
	if cd != xV {
		goto fo
	}
cn:
	xW = m.G31
	kl = base.B2i32(cd == xW)
fp:
	if kl == 0 {
		goto z
	}
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = km
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[34])))
	kn = Fn3434(m, xY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kn
	if kn != 0 {
		goto fq
	}
	b9 = l0
	dl = l1
	aH = b
	ba = km
	dm = 216
	goto p
fm:
	xR = m.Env.PyObject_GetAttr(m, aJ, ke)
	a = m.M
	fS = xR
	goto fn
fo:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if kj <= kk {
		kl = kk
		goto fp
	}
	f = l0
	g = l1
	e = b
	h = kj
	i = 215
	goto a
fq:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	xZ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	x0 = m.G17
	if xZ != x0 {
		goto fr
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ko {
		bB = bA
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ko + 1
	bB = bA
	goto aN
fr:
	kp = m.Env.PyObject_Str(m, bA)
	a = m.M
	if kp != 0 {
		bB = kp
		goto aN
	}
	goto ci
e7:
	bC = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kq {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = kq + 1
fs:
	kr = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < kr {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = kr + 1
ft:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fU
	fW = 3
	fX = b + 112
	ks = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < ks {
		ce = bC
		dt = fX
		du = fW
		goto aO
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = kt
	if kt != 0 {
		ce = bC
		dt = fX
		du = fW
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
	ce = bC
	dt = fX
	du = fW
	goto aO
e8:
	kA = Fn3668(m, l0, kz, b+172)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kB = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < kB {
		goto co
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kC
	if kC != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
co:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kD
	if kA == 1 {
		goto fu
	}
	if kA != 0 {
		f = l0
		g = l1
		e = b
		h = kD
		i = 216
		goto a
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dv = x6
	goto aM
fu:
	Fn3472(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ac = b
	goto d
e6:
	N = m.Env.PyObject_GetIter(m, f1)
	a = m.M
	if N == 0 {
		f = l0
		g = l1
		e = b
		h = 0
		i = dw
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kE = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < kE {
		goto cp
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = kF
	if kF != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
cp:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kG
	x7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+112))
	f3 = m.T0[x8].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if f3 == kG {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f3
	bD = m.Env.PySequence_List(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	if bD == 0 {
		df = l0
		dg = l1
		dh = f3
		di = b
		dj = N
		dk = 217
		goto I
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kQ {
		goto cq
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kR
	if kR != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cq:
	kS = 0
	cf = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if kS < cf {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf + 1
	kT = m.G1
	if cf != 0 {
		goto fx
	}
	kU = 125401
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kT + kU
	yf = m.G25
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = m.Env.PyErr_Format(m, yg, kT+60307, b+96)
	a = m.M
	f = l0
	g = l1
	e = b
	h = kS
	i = 217
	goto a
fv:
	kH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kH {
		goto cr
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kI
	if kI != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cr:
	f4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(f4)+88))
	if kJ == 0 {
		goto m
	}
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	if kK == 0 {
		goto m
	}
	x9 = m.G22
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	yb = Fn3485(m, kK, ya)
	a = m.M
	if yb != 0 {
		goto fz
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = dw
	goto a
m:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kO
	kP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kP + 30796
	yc = m.G25
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_Format(m, yd, kP+60307, b+80)
	a = m.M
	f = l0
	g = l1
	e = b
	h = kO
	i = dw
	goto a
fz:
	dx = *(*int32)(unsafe.Add(a, uint32(f4)+88))
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(f4)+88)) = kL
	if dx == kL {
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kM {
		goto m
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kN
	if kN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto m
fw:
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = cf + -1
	yi = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	yj = *(*int32)(unsafe.Add(a, uint32(yi+cf<<2+-4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = yk
	kV = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < kV {
		goto cs
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = kW
	if kW != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = yj
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < kY {
		goto z
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = kZ
	if kZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	goto z
fx:
	kU = 30796
	goto fy
eS:
	f7 = m.Env.PyObject_Str(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f7
	if f7 != 0 {
		f8 = f7
		goto ce
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = 219
	goto a
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	k2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k2 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = k2 + 1
fA:
	gb = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gb
	k3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < k3 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = k3 + 1
fB:
	yp = m.Env.PyException_GetTraceback(m, bd)
	a = m.M
	aK = yp
	goto eW
aI:
	yz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3405(m, yz)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	yA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3405(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be
	Fn3405(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	yB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn3405(m, yB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	yC = m.G25
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	yE = Fn3652(m, l1, yD)
	a = m.M
	if yE == be {
		goto eQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = lt
	if dB == lt {
		goto aS
	}
	lu = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lu {
		goto aS
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = lv
	if lv != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
aS:
	yF = m.G5
	lw = *(*int32)(unsafe.Add(a, uint32(yF)))
	if 1073741823 < lw {
		goto fC
	}
	yG = m.G5
	*(*int32)(unsafe.Add(a, uint32(yG))) = lw + 1
fC:
	yH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = yI
	Fn3405(m, yH)
	a = m.M
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	yK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3653(m, l1, yJ, yK, aK)
	a = m.M
	goto e2
eX:
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 == 0 {
		goto fD
	}
	ys = m.G11
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = m.Env.PyErr_GivenExceptionMatches(m, k6, yt)
	a = m.M
	if yu == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fD:
	gd = Fn3452(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	if gd == 0 {
		goto aI
	}
	aL = gd
	goto eZ
e0:
	dy = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < k7 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = k7 + 1
fE:
	k8 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < k8 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = k8 + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dy
	k9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < k9 {
		goto ct
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = la
	if la != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ct:
	bF = ge
	lb = dy
	lc = b + 112
	ld = 2
	goto e1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dC = 232
	yS = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[34])))
	ad = Fn3434(m, yT)
	a = m.M
	if ad != 0 {
		goto fG
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = dC
	goto a
e4:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto cu
	}
	yP = m.G11
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_GivenExceptionMatches(m, lz, yQ)
	a = m.M
	if yR != 0 {
		goto fH
	}
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lA
	f = l0
	g = l1
	e = b
	h = lA
	i = 226
	goto a
cu:
	gh = Fn3452(m, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gh
	if gh != 0 {
		np = gh
		goto ca
	}
	goto b9
fH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
fG:
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[19])))
	ci = Fn3434(m, yV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	if ci == 0 {
		aj = l0
		ak = l1
		ab = b
		al = ad
		am = 233
		goto h
	}
	yW = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[35])))
	yX = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(yX)+72))
	if lC == 0 {
		goto fI
	}
	yY = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, ci, lB)
	a = m.M
	gi = yY
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gi
	if gi != 0 {
		goto fK
	}
	f = l0
	g = l1
	e = b
	h = ad
	i = 233
	goto a
fI:
	yZ = m.Env.PyObject_GetAttr(m, ci, lB)
	a = m.M
	gi = yZ
	goto fJ
fK:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lD = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < lD {
		goto cv
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = lE
	if lE != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cv:
	y0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	y1 = m.G43
	if y0 == y1 {
		goto fL
	}
	aM = ad
	ck = 0
	dD = b + 112 | 4
	dE = -2147483646
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y2
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y3
	y4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y4
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y5
	y6 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	if cl != 0 {
		goto fM
	}
	f = l0
	g = l1
	e = b
	h = aM
	i = dC
	goto a
fL:
	bG = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lF {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = lF + 1
fN:
	lG = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lG {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = lG + 1
fO:
	gk = 3
	gl = b + 112
	lH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lH {
		aM = cj
		ck = bG
		dD = gl
		dE = gk
		goto aT
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lI
	if lI != 0 {
		aM = cj
		ck = bG
		dD = gl
		dE = gk
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aM = cj
	ck = bG
	dD = gl
	dE = gk
	goto aT
fM:
	lJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lJ {
		lK = cl
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lJ + 1
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lK = y7
fP:
	y8 = m.Env.PyObject_Vectorcall(m, aM, dD, dE, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y8
	Fn3405(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lL = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < lL {
		goto cw
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = lM
	if lM != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lN = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lN {
		goto cx
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = lO
	if lO != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cx:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lQ {
		goto cy
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lR
	if lR != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cy:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if lS == 0 {
		f = l0
		g = l1
		e = b
		h = lP
		i = dC
		goto a
	}
	lT = Fn3668(m, l0, lS, b+172)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lU = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < lU {
		goto cz
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lV
	if lV != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cz:
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lW
	if lT == 1 {
		goto fQ
	}
	if lT != 0 {
		f = l0
		g = l1
		e = b
		h = lW
		i = dC
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gq = lX
	goto aF
fQ:
	Fn3472(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ac = b
	goto d
eR:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = gs
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l4 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	y9 = m.G20
	if l4 == y9 {
		goto fR
	}
	za = m.G21
	if l4 != za {
		goto fS
	}
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cm
	l5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < l5 {
		gv = 0
		dG = l3
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = l5 + 1
	l6 = 0
	gv = l6
	dG = l6
cA:
	H = gv
j:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dG != 0 {
		goto fT
	}
	zc = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	zd = m.G20
	l9 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if zc != zd {
		goto fU
	}
	if l9 <= H {
		goto A
	}
	ze = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(ze+H<<2)))
	ma = *(*int32)(unsafe.Add(a, uint32(gw)))
	if ma < 1073741824 {
		mc = ma
		gy = gw
		goto cB
	}
	gz = gw
cC:
	bH = gz
	aN = H + 1
fV:
	mh = m.Env.PyObject_GetIter(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mh
	gB = 240
	if mh == 0 {
		f = l0
		g = l1
		e = b
		h = bH
		i = gB
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mi {
		goto cD
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mj
	if mj != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cD:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	zi = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+112))
	gC = m.T0[zj].(func(*base.Module, int32) int32)(m, mk)
	a = m.M
	if gC == 0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gC
	zk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bI = m.Env.PySequence_List(m, zk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	if bI != 0 {
		goto fX
	}
	df = l0
	dg = l1
	dh = gC
	di = b
	dj = 0
	dk = 240
	goto I
fS:
	gt = m.Env.PyObject_GetIter(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gt
	gu = 0
	l7 = 240
	if gt == gu {
		f = l0
		g = l1
		e = b
		h = gu
		i = l7
		goto a
	}
	zb = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(zb)+112))
	if l8 == 0 {
		f = l0
		g = l1
		e = b
		h = gu
		i = l7
		goto a
	}
	gv = -1
	dG = l8
	goto cA
A:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	mf = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < mf {
		goto v
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = mg
	if mg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	goto v
fT:
	md = m.T0[dG].(func(*base.Module, int32) int32)(m, cn)
	a = m.M
	if md != 0 {
		bH = md
		aN = H
		goto fV
	}
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto A
	}
	zf = m.G22
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = Fn3485(m, me, zg)
	a = m.M
	if zh == 0 {
		goto cc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
cB:
	*(*int32)(unsafe.Add(a, uint32(gy))) = mc + 1
	gz = gy
	goto cC
fU:
	if l9 <= H {
		goto A
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cn+H<<2+16)))
	mb = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mb {
		gz = gx
		goto cC
	}
	mc = mb
	gy = gx
	goto cB
fX:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mt = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < mt {
		goto cE
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = mu
	if mu != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
cE:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mv
	co = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if mv < co {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co + 1
	mw = m.G1
	if co != 0 {
		goto fZ
	}
	mx = 125401
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mw + mx
	zr = m.G25
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = m.Env.PyErr_Format(m, zs, mw+60307, b+16)
	a = m.M
	goto cc
fW:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ml = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ml {
		goto cF
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = mm
	if mm != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
cF:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gE
	gF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(gF)+88))
	if mn == gE {
		goto n
	}
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	if mo == 0 {
		goto n
	}
	zl = m.G22
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	zn = Fn3485(m, mo, zm)
	a = m.M
	if zn != 0 {
		goto f1
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = gB
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ms = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ms + 30796
	zo = m.G25
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = m.Env.PyErr_Format(m, zp, ms+60307, b)
	a = m.M
	f = l0
	g = l1
	e = b
	h = gE
	i = gB
	goto a
f1:
	dH = *(*int32)(unsafe.Add(a, uint32(gF)+88))
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(gF)+88)) = mp
	if dH == mp {
		goto n
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mq {
		goto n
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = mr
	if mr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	goto n
fY:
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = co + -1
	zu = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	zv = *(*int32)(unsafe.Add(a, uint32(zu+co<<2+-4)))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = zw
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = zv
	if dI == 0 {
		goto aU
	}
	my = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < my {
		goto aU
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = mz
	if mz != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bI
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mA
	if dJ == mA {
		goto aV
	}
	mB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < mB {
		goto aV
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = mC
	if mC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aV:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	zx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = zx
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mD
	if dK == mD {
		goto aW
	}
	mE = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < mE {
		goto aW
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = mF
	if mF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aW:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mG
	mH = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[13])))
	gH = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[19])))
	zz = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, zy, gH, zz)
	a = m.M
	if cp == mG {
		goto f2
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mI {
		an = cp
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mI + 1
	an = cp
cG:
	zD = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[20])))
	zE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(zE)+72))
	if mM == 0 {
		goto f3
	}
	zF = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, an, mL)
	a = m.M
	gI = zF
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gI
	mN = 241
	if gI == 0 {
		f = l0
		g = l1
		e = b
		h = an
		i = mN
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mO {
		goto cH
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mP
	if mP != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cH:
	dL = 0
	zH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mQ = Fn3669(m, zH, zI)
	a = m.M
	if mQ < dL {
		f = l0
		g = l1
		e = b
		h = dL
		i = mN
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mR = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < mR {
		goto cI
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = mS
	if mS != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
cI:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mT
	if mQ == mT {
		goto cJ
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if zJ != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	cq = 0
	zK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mU = Fn3640(m, zK, cq, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mU
	gK = 243
	if mU == cq {
		f = l0
		g = l1
		e = b
		h = cq
		i = gK
		goto a
	}
	aO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aO == 0 {
		f = l0
		g = l1
		e = b
		h = cq
		i = gK
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mV = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mV {
		mW = gL
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = mV + 1
	zL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mW = zL
f5:
	zM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = zM
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = mW
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mX
	zN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	zO = m.Env.PyList_Insert(m, zN, mX, aO)
	a = m.M
	if zO != -1 {
		goto f6
	}
	f = l0
	g = l1
	e = b
	h = aO
	i = gK
	goto a
fZ:
	mx = 30796
	goto f0
f2:
	mJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mJ == 0 {
		goto f7
	}
	zA = m.G11
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = m.Env.PyErr_GivenExceptionMatches(m, mJ, zB)
	a = m.M
	if zC == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f7:
	mK = Fn3452(m, gH)
	a = m.M
	if mK == 0 {
		goto cd
	}
	an = mK
	goto cG
f3:
	zG = m.Env.PyObject_GetAttr(m, an, mL)
	a = m.M
	gI = zG
	goto f4
cJ:
	m0 = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[13])))
	gM = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[19])))
	zQ = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, zP, gM, zQ)
	a = m.M
	if cr == 0 {
		goto f8
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < m1 {
		ao = cr
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = m1 + 1
	ao = cr
cK:
	zU = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[17])))
	zV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(zV)+72))
	if m5 == 0 {
		goto f9
	}
	zW = m.T0[m5].(func(*base.Module, int32, int32) int32)(m, ao, m4)
	a = m.M
	gN = zW
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gN
	m6 = 244
	if gN != 0 {
		goto gb
	}
	f = l0
	g = l1
	e = b
	h = ao
	i = m6
	goto a
f6:
	mY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mY {
		H = aN
		goto j
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mZ
	if mZ != 0 {
		H = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	H = aN
	goto j
f8:
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 == 0 {
		goto cL
	}
	zR = m.G11
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	zT = m.Env.PyErr_GivenExceptionMatches(m, m2, zS)
	a = m.M
	if zT != 0 {
		goto gc
	}
	f = l0
	g = l1
	e = b
	h = dL
	i = 244
	goto a
cL:
	m3 = Fn3452(m, gM)
	a = m.M
	if m3 != 0 {
		ao = m3
		goto cK
	}
	f = l0
	g = l1
	e = b
	h = dL
	i = 244
	goto a
gc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cL
f9:
	zX = m.Env.PyObject_GetAttr(m, ao, m4)
	a = m.M
	gN = zX
	goto ga
gb:
	m7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < m7 {
		goto cM
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = m8
	if m8 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cM:
	m9 = 0
	zY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	na = Fn3669(m, zY, zZ)
	a = m.M
	if na < m9 {
		f = l0
		g = l1
		e = b
		h = m9
		i = m6
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nb = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nb {
		goto cN
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = nc
	if nc != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
cN:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nd
	if na == nd {
		goto aX
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if z0 != 0 {
		goto aX
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if z1 == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1
	cs = 0
	z2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ne = Fn3640(m, z2, cs, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ne
	gP = 246
	if ne == cs {
		f = l0
		g = l1
		e = b
		h = cs
		i = gP
		goto a
	}
	aP = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aP == 0 {
		f = l0
		g = l1
		e = b
		h = cs
		i = gP
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nf = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < nf {
		ng = gQ
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = nf + 1
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ng = z3
gd:
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = z4
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	z5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	z6 = m.Env.PyList_Insert(m, z5, int32(1), aP)
	a = m.M
	if z6 != -1 {
		goto ge
	}
	f = l0
	g = l1
	e = b
	h = aP
	i = gP
	goto a
aX:
	ct = 0
	gR = 248
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gS = Fn3640(m, z7, ct, ct)
	a = m.M
	if gS == ct {
		f = l0
		g = l1
		e = b
		h = ct
		i = gR
		goto a
	}
	gT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gT
	if gT != 0 {
		goto gf
	}
	f = l0
	g = l1
	e = b
	h = gS
	i = gR
	goto a
ge:
	nh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nh {
		H = aN
		goto j
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ni
	if ni != 0 {
		H = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	H = aN
	goto j
gf:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nj = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < nj {
		bf = gT
		nk = gU
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = nj + 1
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bf = z9
	nk = z8
gg:
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = gS
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = nk
	cu = *(*int32)(unsafe.Add(a, uint32(c)+88))
	nl = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if nl <= dM {
		goto cO
	}
	if dM <= nl>>1 {
		goto cO
	}
	nm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nm {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = nm + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = dM + 1
	Aa = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(Aa+dM<<2))) = bf
gi:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nn = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < nn {
		goto cP
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = no
	if no != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	H = aN
	goto j
cO:
	Ab = m.Env.PyList_Append(m, cu, bf)
	a = m.M
	if Ab == -1 {
		f = l0
		g = l1
		e = b
		h = ct
		i = gR
		goto a
	}
	goto gi
eM:
	Ao = m.Env.PyObject_GetAttr(m, gY, ny)
	a = m.M
	gZ = Ao
	goto eN
eO:
	Aq = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = cw
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Ar
	goto v
eH:
	Av = m.Env.PyObject_GetAttr(m, ap, nB)
	a = m.M
	cy = Av
	goto eI
eJ:
	Az = m.Env.PyObject_GetAttr(m, g3, nG)
	a = m.M
	g4 = Az
	goto eK
eL:
	cz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	if cz == 0 {
		f = l0
		g = l1
		e = b
		h = cy
		i = cx
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = cy
	AA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = AA
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g5
	g6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g6
	if g6 == g5 {
		f = l0
		g = l1
		e = b
		h = g5
		i = cx
		goto a
	}
	AB = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	*(*int32)(unsafe.Add(a, uint32(AB))) = cz
	AC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = AC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto v
eF:
	nI = b + 116
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	AD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	g9 = AD
gj:
	bg = *(*int32)(unsafe.Add(a, uint32(g9)))
	if bg == 0 {
		goto gk
	}
	AE = m.G5
	if bg != AE {
		goto gl
	}
gk:
	nJ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if nJ != 0 {
		g9 = nJ
		goto gj
	}
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ha
	nM = ha
gm:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nN
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nM
	nO = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[13])))
	hc = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[37])))
	AH = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, AG, hc, AH)
	a = m.M
	if cA == nN {
		goto gn
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nP {
		aq = cA
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = nP + 1
	aq = cA
cQ:
	AL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	AM = m.G43
	if AL == AM {
		goto gp
	}
	bh = aq
	dO = nI
	dP = -2147483648
aY:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nW
	AN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = AN
	AO = Fn3439(m, bh, dO, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = AO
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dQ == nW {
		goto aZ
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < nX {
		goto aZ
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nY
	if nY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nZ {
		goto cR
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = n0
	if n0 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cR:
	hg = 252
	hh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hh == 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = hg
		goto b
	}
	AP = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[38])))
	bi = m.Env.X_PyType_Lookup(m, n1, n2)
	a = m.M
	if bi == 0 {
		goto ey
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(AQ)+136))
	if n3 != 0 {
		goto gq
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < n4 {
		aQ = bi
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = n4 + 1
	aQ = bi
cS:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n6
	AR = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[39])))
	bj = m.Env.X_PyType_Lookup(m, n8, n9)
	a = m.M
	if bj == n6 {
		goto ez
	}
	oa = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+136))
	if ob != 0 {
		goto gr
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oc {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = oc + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	od = oa
	bk = bj
gt:
	AT = m.G43
	if od == AT {
		goto gu
	}
	oi = bk
	oj = -2147483648
	ok = nI
gv:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ol
	AU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = AU
	cC = Fn3439(m, oi, ok, oj)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dT == ol {
		goto a0
	}
	om = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < om {
		goto a0
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = on
	if on != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oo = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < oo {
		goto cT
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = op
	if op != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cT:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oq
	if cC == oq {
		bm = aQ
		goto u
	}
	or = Fn3668(m, l0, cC, b+172)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < os {
		goto cU
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ot
	if ot != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cU:
	if or == 1 {
		goto gw
	}
	if or != 0 {
		bm = aQ
		goto u
	}
	AV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	AW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hk = AV
	cD = AW
	hl = aQ
	goto aE
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	nK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nK {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = nK + 1
gx:
	hb = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hb
	nL = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nL {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = nL + 1
gy:
	AF = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	nM = AF
	goto gm
gn:
	nQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nQ == 0 {
		goto cV
	}
	AI = m.G11
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	AK = m.Env.PyErr_GivenExceptionMatches(m, nQ, AJ)
	a = m.M
	if AK != 0 {
		goto gz
	}
	s = l0
	t = l1
	r = b
	u = c
	v = 252
	goto b
cV:
	nR = Fn3452(m, hc)
	a = m.M
	if nR != 0 {
		aq = nR
		goto cQ
	}
	s = l0
	t = l1
	r = b
	u = c
	v = 252
	goto b
gz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cV
gp:
	hd = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hd
	cB = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < nS {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = nS + 1
gA:
	nT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nT {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = nT + 1
gB:
	he = 1
	hf = b + 112
	nU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nU {
		bh = cB
		dO = hf
		dP = he
		goto aY
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nV
	if nV != 0 {
		bh = cB
		dO = hf
		dP = he
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bh = cB
	dO = hf
	dP = he
	goto aY
gq:
	n5 = m.T0[n3].(func(*base.Module, int32, int32, int32) int32)(m, bi, hh, n1)
	a = m.M
	if n5 == 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = hg
		goto b
	}
	aQ = n5
	goto cS
gr:
	dR = m.T0[ob].(func(*base.Module, int32, int32, int32) int32)(m, bj, n7, n8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	if dR == 0 {
		bm = aQ
		goto u
	}
	AS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	od = AS
	bk = dR
	goto gt
gu:
	hi = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hi
	dS = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < oe {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = oe + 1
gC:
	of = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < of {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = of + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dS
	og = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < og {
		goto cW
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oh
	if oh != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cW:
	oi = dS
	oj = 1
	ok = b + 112
	goto gv
gw:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aQ
	AX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = AX
	AY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = AY
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = A0
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dU == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ou = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ou {
		goto a1
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ov
	if ov != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ac = b
	goto d
eC:
	oz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oz {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = oz + 1
gE:
	ho = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < oA {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = oA + 1
gF:
	A3 = m.Env.PyException_GetTraceback(m, bl)
	a = m.M
	oB = bl
	oC = ho
	oD = A3
	goto eD
o:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = rq
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ep == rq {
		goto a2
	}
	rr = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < rr {
		goto a2
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = rs
	if rs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
a2:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = rt
	eq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eq == rt {
		goto a3
	}
	ru = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ru {
		goto a3
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = rv
	if rv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a3:
	rw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rw
	er = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if er == rw {
		goto a4
	}
	rx = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < rx {
		goto a4
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = ry
	if ry != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
a4:
	rz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = rz
	es = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if es == rz {
		goto a5
	}
	rA = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < rA {
		goto a5
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = rB
	if rB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
a5:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rC
	if aw == rC {
		goto a6
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < rD {
		goto a6
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = rE
	if rE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	rF = m.G1
	Fn3449(m, rF+45303, bP, rF+1025)
	a = m.M
	Fn3647(m, l1, b+164, b+168, b+156)
	a = m.M
	CK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = CK
	CL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = CL
	CM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = CM
	et = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = et
	if et == 0 {
		bR = ar
		ax = as
		ay = at
		goto l
	}
	CN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(CN)+64))
	if rG != 0 {
		goto gG
	}
	CO = m.Env.PyObject_Call(m, ae, et, int32(0))
	a = m.M
	br = CO
cX:
	rI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < rI {
		goto cY
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rJ
	if rJ != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cY:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rK = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rK {
		goto cZ
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rL
	if rL != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
cZ:
	rM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rM
	if br == rM {
		bR = ar
		ax = as
		ay = at
		goto l
	}
	rN = Fn3668(m, l0, br, b+172)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rO {
		goto c0
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rP
	if rP != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
c0:
	if rN == 1 {
		goto gH
	}
	if rN != 0 {
		bR = ar
		ax = as
		ay = at
		goto l
	}
	CV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rQ
	af = CV
	cT = ar
	bQ = rQ
	aX = as
	aY = at
	goto az
c1:
	if cQ == 0 {
		aw = cR
		bP = cS
		goto o
	}
	ro = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ro {
		aw = cR
		bP = cS
		goto o
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = rp
	if rp != 0 {
		aw = cR
		bP = cS
		goto o
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aw = cR
	bP = cS
	goto o
c:
	CJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cQ = CJ
	cR = F
	cS = G
	goto c1
a7:
	F = 0
	G = 254
	goto c
aD:
	F = 0
	G = 256
	goto c
gI:
	dW = 2
	cE = hx
	cF = eb
	E = aV
	aR = ec
	I = ed
	goto aB
c2:
	dW = 1
	cE = hx
	cF = eb
	E = aV
	aR = ec
	I = ed
	goto aB
gJ:
	CH = m.G4
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	m.Env.PyErr_SetObject(m, CI, pV)
	a = m.M
	F = aU
	G = bM
	goto c
gK:
	rk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rk {
		goto c3
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rl
	if rl != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Fn3405(m, as)
	a = m.M
	Fn3405(m, ar)
	a = m.M
	Fn3405(m, at)
	a = m.M
	P = ae
	goto s
a8:
	ri = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ri {
		F = aU
		G = bM
		goto c
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rj
	if rj != 0 {
		F = aU
		G = bM
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	F = aU
	G = bM
	goto c
gL:
	CF = m.G4
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	m.Env.PyErr_SetObject(m, CG, p1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto a8
b4:
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rm = CE
	rn = ia
	goto ex
ev:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if eh == 0 {
		goto a9
	}
	qA = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < qA {
		goto a9
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = qB
	if qB != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
a9:
	qC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qC
	ei = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ei == qC {
		goto ba
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < qD {
		goto ba
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qE
	if qE != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ba:
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qF
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ej == qF {
		goto bb
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qG {
		goto bb
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qH
	if qH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bb:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qI
	ek = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ek == qI {
		goto bc
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qJ {
		goto bc
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qK
	if qK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bc:
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qL
	qM = m.G1
	Fn3449(m, qM+45303, 257, qM+1025)
	a = m.M
	Fn3647(m, l1, b+160, b+156, b+168)
	a = m.M
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Cb
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Cc
	bN = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if bN == qL {
		goto bd
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(Cd)+64))
	if qN != 0 {
		goto gM
	}
	Ce = m.Env.PyObject_Call(m, E, bN, int32(0))
	a = m.M
	K = Ce
be:
	qP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qP {
		goto c4
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qQ
	if qQ != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
c4:
	qR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qR {
		goto c5
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qS
	if qS != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c5:
	if K == 0 {
		goto bd
	}
	Cl = m.G31
	if K == Cl {
		goto c6
	}
	Cm = m.G30
	if K == Cm {
		goto c6
	}
	Cn = m.G5
	if K != Cn {
		goto gN
	}
c6:
	Co = m.G31
	h8 = base.B2i32(K == Co)
gO:
	qT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qT {
		goto c7
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qU
	if qU != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c7:
	if h8 < 0 {
		goto bd
	}
	if h8 != 0 {
		goto gP
	}
	Cq = m.Env.PyThreadState_Get(m)
	a = m.M
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3479(m, Cq, Cr, Cs, Ct)
	a = m.M
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h9
bd:
	Fn3653(m, l1, aR, cF, I)
	a = m.M
	goto aD
eu:
	A8 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if A8 <= cE {
		goto gK
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A9+cE<<2)))
	oH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < oH {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = oH + 1
gQ:
	hx = cE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	oI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Ba = m.G21
	if oI == Ba {
		goto gR
	}
	Bb = m.G20
	if oI != Bb {
		goto gS
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if oJ != 2 {
		cG = oJ
		goto c8
	}
	oK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < oL {
		oM = oK
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = oL + 1
	Bc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	oM = Bc
gT:
	hz = *(*int32)(unsafe.Add(a, uint32(oM)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < oN {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = oN + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hz
	cH = hy
c9:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oU = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < oU {
		cI = b + 160
		cJ = cH
		goto B
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = oV
	oW = b + 160
	if oV == 0 {
		pc = hC
		pd = oW
		pe = cH
		goto da
	}
	cI = oW
	cJ = cH
B:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = pf
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cJ
	if dY == pf {
		goto bf
	}
	pg = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pg {
		goto bf
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ph
	if ph != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bf:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Bs
	if dZ == 0 {
		goto bg
	}
	pi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pi {
		goto bg
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pj
	if pj != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
bg:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pk
	pl = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[13])))
	hI = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[26])))
	Bu = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, Bt, hI, Bu)
	a = m.M
	if cK == pk {
		goto gV
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < pm {
		au = cK
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = pm + 1
	au = cK
db:
	By = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Bz = m.G43
	if By == Bz {
		goto gW
	}
	bn = au
	d0 = -2147483648
	d1 = fw
bh:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pt
	BA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = BA
	BB = Fn3439(m, bn, d1, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = BB
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == pt {
		goto bi
	}
	pu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pu {
		goto bi
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pv
	if pv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	pw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pw {
		goto dc
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = px
	if px != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dc:
	py = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if py == 0 {
		goto a7
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = py
	if d3 == 0 {
		goto bj
	}
	pz = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pz {
		goto bj
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = pA
	if pA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	pB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pB {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = pB + 1
gX:
	BC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = BC
	BD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = BD
	BE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = BE
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	pC = m.Env.PyObject_VectorcallMethod(m, BG, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pD {
		cM = pC
		goto gY
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = pE
	if pE != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
gZ:
	BH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cM = BH
gY:
	if cM != 0 {
		goto g0
	}
	F = 0
	G = 255
	goto c
da:
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
	cI = pd
	cJ = pe
	goto B
gS:
	oX = m.Env.PyObject_GetIter(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oX
	oY = 253
	if oX != 0 {
		goto g1
	}
	aw = 0
	bP = oY
	goto o
g2:
	dX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	oS = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oS {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = oS + 1
g3:
	hB = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hB
	oT = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < oT {
		cH = dX
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = oT + 1
	cH = dX
	goto c9
c8:
	if cG < 3 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	Bd = m.G1
	Be = m.G25
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	Bg = m.Env.PyErr_Format(m, Bf, Bd+124907, b+32)
	a = m.M
	F = 0
	G = 253
	goto c
gR:
	oO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if oO == 2 {
		goto g2
	}
	cG = oO
	goto c8
g4:
	hA = 0
	oP = 253
	if cG < hA {
		F = hA
		G = oP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	oQ = m.G1
	if cG == 1 {
		goto g5
	}
	oR = 30796
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oQ + oR
	Bh = m.G25
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	Bj = m.Env.PyErr_Format(m, Bi, oQ+60307, b+48)
	a = m.M
	F = hA
	G = oP
	goto c
g5:
	oR = 125401
	goto g6
g1:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oZ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < oZ {
		goto dd
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = o0
	if o0 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
dd:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hE
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Bk = *(*int32)(unsafe.Add(a, uint32(o1)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(Bk)+112))
	aS = m.T0[hF].(func(*base.Module, int32) int32)(m, o1)
	a = m.M
	if aS == hE {
		o3 = hE
		goto g7
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o2 = m.T0[hF].(func(*base.Module, int32) int32)(m, Bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o2
	if o2 != 0 {
		goto g8
	}
	o3 = 1
g7:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o4 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < o4 {
		goto de
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = o5
	if o5 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Bm = Fn3670(m)
	a = m.M
	if Bm != 0 {
		aw = aS
		bP = oY
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o3
	o6 = m.G1
	if aS != 0 {
		goto g9
	}
	o7 = 30796
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o6 + o7
	Bn = m.G25
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bp = m.Env.PyErr_Format(m, Bo, o6+60307, b+64)
	a = m.M
	F = aS
	G = 253
	goto c
g8:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Bq = m.T0[hF].(func(*base.Module, int32) int32)(m, o8)
	a = m.M
	Br = Fn3671(m, Bq, 2)
	a = m.M
	if 0 <= Br {
		goto hb
	}
	cQ = o8
	cR = aS
	cS = 253
	goto c1
g9:
	o7 = 125401
	goto ha
hb:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o9 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < o9 {
		cI = b + 168
		cJ = aS
		goto B
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = pa
	pb = b + 168
	if pa != 0 {
		cI = pb
		cJ = aS
		goto B
	}
	pc = hH
	pd = pb
	pe = aS
	goto da
gV:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto hc
	}
	Bv = m.G11
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	Bx = m.Env.PyErr_GivenExceptionMatches(m, pn, Bw)
	a = m.M
	if Bx == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hc:
	po = Fn3452(m, hI)
	a = m.M
	if po == 0 {
		goto a7
	}
	au = po
	goto db
gW:
	hJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hJ
	cL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < pp {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = pp + 1
hd:
	pq = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pq {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = pq + 1
he:
	hK = 1
	hL = b + 112
	pr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < pr {
		bn = cL
		d0 = hK
		d1 = hL
		goto bh
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ps
	if ps != 0 {
		bn = cL
		d0 = hK
		d1 = hL
		goto bh
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bn = cL
	d0 = hK
	d1 = hL
	goto bh
g0:
	pF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pF {
		goto df
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pG
	if pG != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
df:
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pH
	pI = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[13])))
	hM = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[41])))
	BJ = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, BI, hM, BJ)
	a = m.M
	if cN == pH {
		goto hf
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pJ {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pJ + 1
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	d4 = cN
hh:
	BN = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	BO = m.G43
	if BN != BO {
		aT = 0
		d5 = -2147483647
		d6 = fw
		goto bk
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pM {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pM + 1
hi:
	pN = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < pN {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = pN + 1
hj:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hO
	hQ = 2
	hR = b + 112
	pO = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < pO {
		aT = cO
		d5 = hQ
		d6 = hR
		goto bk
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pP
	if pP != 0 {
		aT = cO
		d5 = hQ
		d6 = hR
		goto bk
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
	aT = cO
	d5 = hQ
	d6 = hR
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	BP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = BP
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	BR = Fn3439(m, BQ, d6, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = BR
	if aT == 0 {
		goto bl
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pQ {
		goto bl
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = pR
	if pR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bl:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	pS = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < pS {
		goto dg
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = pT
	if pT != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
dg:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aU
	bM = 256
	hT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hT == aU {
		F = aU
		G = bM
		goto c
	}
	BS = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[42])))
	bo = m.Env.X_PyType_Lookup(m, pU, pV)
	a = m.M
	if bo == 0 {
		goto gJ
	}
	BT = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(BT)+136))
	if pW != 0 {
		goto hk
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pX {
		aV = bo
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = pX + 1
	aV = bo
dh:
	BU = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[43])))
	bp = m.Env.X_PyType_Lookup(m, p0, p1)
	a = m.M
	if bp == 0 {
		goto gL
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+136))
	if p3 != 0 {
		goto hl
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < p4 {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = p4 + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	hU = bp
	p5 = p2
hn:
	BW = m.G43
	if p5 != BW {
		aW = 0
		d8 = fw
		d9 = -2147483648
		goto bm
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	p6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < p6 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = p6 + 1
ho:
	p7 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < p7 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = p7 + 1
hp:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hV
	hX = 1
	hY = b + 112
	p8 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < p8 {
		aW = cP
		d8 = hY
		d9 = hX
		goto bm
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = p9
	if p9 != 0 {
		aW = cP
		d8 = hY
		d9 = hX
		goto bm
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	aW = cP
	d8 = hY
	d9 = hX
bm:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	BX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	BY = Fn3439(m, BX, d8, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = BY
	if aW == qa {
		goto bn
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qb {
		goto bn
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = qc
	if qc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bn:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qd = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < qd {
		goto di
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = qe
	if qe != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
di:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qf
	ea = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ea == qf {
		goto a8
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qg {
		goto dj
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qh
	if qh != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	qi = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < qi {
		goto dk
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = qj
	if qj != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	BZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	h1 = BZ
hq:
	bq = *(*int32)(unsafe.Add(a, uint32(h1)))
	if bq == 0 {
		goto hr
	}
	B0 = m.G5
	if bq != B0 {
		goto hs
	}
hr:
	qk = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	if qk != 0 {
		h1 = qk
		goto hq
	}
	h2 = 0
	eb = h2
	ec = h2
	ed = h2
ht:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	qn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qn {
		qo = ee
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = qn + 1
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qo = B2
hu:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qo
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[44])))
	qp = m.Env.PyObject_VectorcallMethod(m, B4, b+112, int32(-2147483647), h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qp
	ef = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ef == h4 {
		h5 = qp
		goto hv
	}
	qq = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < qq {
		goto dl
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = qr
	if qr != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
dl:
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	h5 = B5
hv:
	qs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qs
	if h5 == qs {
		goto c2
	}
	qt = Fn3668(m, l0, h5, b+172)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	qu = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < qu {
		goto dm
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = qv
	if qv != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if qt == 1 {
		goto hw
	}
	if qt != 0 {
		goto c2
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qw = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < qw {
		goto dn
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = qx
	if qx != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto gI
hf:
	pK = m.Env.PyErr_Occurred(m)
	a = m.M
	if pK == 0 {
		goto do
	}
	BK = m.G11
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	BM = m.Env.PyErr_GivenExceptionMatches(m, pK, BL)
	a = m.M
	if BM != 0 {
		goto hx
	}
	pL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pL
	F = pL
	G = 256
	goto c
do:
	hN = Fn3452(m, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hN
	if hN == 0 {
		goto aD
	}
	d4 = hN
	goto hh
hx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto do
hk:
	pY = m.T0[pW].(func(*base.Module, int32, int32, int32) int32)(m, bo, hT, pU)
	a = m.M
	if pY == 0 {
		F = aU
		G = bM
		goto c
	}
	aV = pY
	goto dh
hl:
	d7 = m.T0[p3].(func(*base.Module, int32, int32, int32) int32)(m, bp, pZ, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	if d7 == 0 {
		goto a8
	}
	BV = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	hU = d7
	p5 = BV
	goto hn
hs:
	ql = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ql {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ql + 1
hy:
	h3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < qm {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = qm + 1
hz:
	B1 = m.Env.PyException_GetTraceback(m, bq)
	a = m.M
	eb = bq
	ec = h3
	ed = B1
	goto ht
hw:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = eb
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ae
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = B7
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = B8
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = B9
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hx
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eg == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < qy {
		goto bo
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = qz
	if qz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ac = b
	goto d
gP:
	el = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if el == 0 {
		goto bp
	}
	qV = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < qV {
		goto bp
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = qW
	if qW != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bp:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qX
	em = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if em == qX {
		goto bq
	}
	qY = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < qY {
		goto bq
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = qZ
	if qZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bq:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q0
	en = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if en == q0 {
		goto br
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < q1 {
		goto br
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = q2
	if q2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
br:
	q3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = cF
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q4
	if eo == q4 {
		goto bs
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < q5 {
		goto bs
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = q6
	if q6 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bs:
	if aR == 0 {
		goto bt
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < q7 {
		goto bt
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = q8
	if q8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bt:
	if I == 0 {
		bO = I
		goto t
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < q9 {
		bO = I
		goto t
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ra
	if ra == 0 {
		ia = I
		goto b4
	}
	bO = I
	goto t
gM:
	Cf = m.G1
	Cg = m.Env.Py_EnterRecursiveCall(m, Cf+19531)
	a = m.M
	if Cg != 0 {
		K = 0
		goto be
	}
	qO = m.T0[qN].(func(*base.Module, int32, int32, int32) int32)(m, E, bN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if qO != 0 {
		K = qO
		goto be
	}
	Ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ch != 0 {
		goto hA
	}
	Ci = m.G1
	Cj = m.G12
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	m.Env.PyErr_SetString(m, Ck, Ci+56327)
	a = m.M
hA:
	K = 0
	goto be
gN:
	Cp = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	h8 = Cp
	goto gO
ew:
	Cx = m.G1
	Cy = m.Env.Py_EnterRecursiveCall(m, Cx+19531)
	a = m.M
	if Cy != 0 {
		av = 0
		goto aC
	}
	rd = m.T0[rc].(func(*base.Module, int32, int32, int32) int32)(m, E, rb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rd != 0 {
		av = rd
		goto aC
	}
	Cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cz != 0 {
		goto hB
	}
	CA = m.G1
	CB = m.G12
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	m.Env.PyErr_SetString(m, CC, CA+56327)
	a = m.M
hB:
	av = 0
	goto aC
gG:
	CP = m.G1
	CQ = m.Env.Py_EnterRecursiveCall(m, CP+19531)
	a = m.M
	if CQ != 0 {
		goto dp
	}
	rH = m.T0[rG].(func(*base.Module, int32, int32, int32) int32)(m, ae, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rH != 0 {
		br = rH
		goto cX
	}
	CR = m.Env.PyErr_Occurred(m)
	a = m.M
	if CR != 0 {
		goto dp
	}
	CS = m.G1
	CT = m.G12
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	m.Env.PyErr_SetString(m, CU, CS+56327)
	a = m.M
dp:
	br = 0
	goto cX
gH:
	CW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = CW
	CX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = CX
	CY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = CY
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = CZ
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = C0
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = rR
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = rR
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = C1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ac = b
	goto d
es:
	C6 = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	ic = C6
	goto et
ep:
	De = m.G1
	Df = m.Env.Py_EnterRecursiveCall(m, De+19531)
	a = m.M
	if Df != 0 {
		goto dq
	}
	sj = m.T0[si].(func(*base.Module, int32, int32, int32) int32)(m, P, sh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if sj != 0 {
		bs = sj
		goto bY
	}
	Dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dg != 0 {
		goto dq
	}
	Dh = m.G1
	Di = m.G12
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	m.Env.PyErr_SetString(m, Dj, Dh+56327)
	a = m.M
dq:
	bs = 0
	goto bY
eq:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = Dl
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Dm
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Dn
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eA == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	sq = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < sq {
		goto bu
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = sr
	if sr != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ac = b
	goto d
em:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if eF == 0 {
		goto bv
	}
	sH = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < sH {
		goto bv
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = sI
	if sI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bv:
	sJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = sJ
	eG = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if eG == sJ {
		goto bw
	}
	sK = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < sK {
		goto bw
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = sL
	if sL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bw:
	sM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = sM
	eH = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if eH == sM {
		goto bx
	}
	sN = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < sN {
		goto bx
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = sO
	if sO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bx:
	sP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = sP
	DC = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(l)+68))
	bU = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[10])))
	if bU == sP {
		goto dr
	}
	DD = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[11])))
	if il == 4 {
		goto hC
	}
	switch il + -128 {
	case 0:
		goto hD
	case 1:
		goto dr
	case 2:
		goto hE
	default:
	}
	switch il + -1 {
	case 0:
		goto hF
	default:
	case 2:
		goto hG
	}
dr:
	DN = m.G0
	cY = DN - 16
	m.G0 = cY
	DO = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[12])))
	if sR != 0 {
		sT = sR
		goto hH
	}
	sS = 0
	DP = Fn3681(m)
	a = m.M
	if DP < sS {
		sU = sS
		goto hI
	}
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[12])))
	sT = DR
hH:
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = 0
	DS = Fn3439(m, sT, cY+12, -2147483647)
	a = m.M
	sU = DS
hI:
	m.G0 = cY + 16
	ag = sU
w:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ag
	if ag != 0 {
		goto hJ
	}
	f = o
	g = p
	e = d
	h = 0
	i = 272
	goto a
eo:
	sw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < sw {
		goto ds
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = sx
	if sx != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	if sv != 1 {
		goto hK
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l)+68))
	Dr = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	if Dr == 0 {
		goto hL
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(Ds)))
	sy = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < sy {
		e0 = eC
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = sy + 1
	e0 = eC
	goto x
hK:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[45])))
	cV = Fn3434(m, Du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = cV
	if cV != 0 {
		goto hM
	}
	s = o
	t = p
	r = d
	u = l
	v = 263
	goto b
hL:
	sz = Fn3643(m, ie, 0)
	a = m.M
	if sz != 0 {
		e0 = sz
		goto x
	}
	aA = o
	aB = p
	Z = d
	aC = l
	aD = 261
	goto k
hM:
	Dv = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	Dw = m.G43
	if Dv == Dw {
		goto hN
	}
	eD = d + 116
	cX = 0
	eE = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = cX
	Dx = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = Dx
	Dy = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = Dz
	DA = *(*int32)(unsafe.Add(a, uint32(d)+160))
	DB = Fn3439(m, DA, eD, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = DB
	Fn3405(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(d)+160))
	sE = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < sE {
		goto dt
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = sF
	if sF != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 0
	sG = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if sG != 0 {
		e0 = sG
		goto x
	}
	aA = o
	aB = p
	Z = d
	aC = l
	aD = 263
	goto k
hN:
	ig = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	sA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sA {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = sA + 1
hO:
	sB = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < sB {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = sB + 1
hP:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ig
	ii = 3
	ij = d + 112
	sC = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < sC {
		eD = ij
		cX = cW
		eE = ii
		goto by
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = sD
	if sD != 0 {
		eD = ij
		cX = cW
		eE = ii
		goto by
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	eD = ij
	cX = cW
	eE = ii
	goto by
hF:
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[47])))
	DM = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, bT, DL)
	a = m.M
	ag = DM
	goto w
hG:
	DH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[47])))
	DJ = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bT, DI, 0)
	a = m.M
	ag = DJ
	goto w
hE:
	im = 0
	DG = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, bT, im, im, im)
	a = m.M
	ag = DG
	goto w
hD:
	sQ = 0
	DF = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bT, sQ, sQ)
	a = m.M
	ag = DF
	goto w
hC:
	DE = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, bT, 0)
	a = m.M
	ag = DE
	goto w
hJ:
	sV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sV {
		goto du
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = sW
	if sW != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+100))
	DT = m.G31
	if cZ == DT {
		goto dv
	}
	DU = m.G30
	if cZ == DU {
		goto dv
	}
	DV = m.G5
	if cZ != DV {
		goto hQ
	}
dv:
	DW = m.G31
	sZ = base.B2i32(cZ == DW)
hR:
	if sZ != 0 {
		goto dw
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+104))
	DX = m.G31
	if c0 == DX {
		goto dx
	}
	DY = m.G30
	if c0 == DY {
		goto dx
	}
	DZ = m.G5
	if c0 != DZ {
		goto hS
	}
dx:
	D0 = m.G31
	s2 = base.B2i32(c0 == D0)
hT:
	if s2 != 0 {
		goto dw
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	D1 = m.G31
	if c1 == D1 {
		goto dy
	}
	D2 = m.G30
	if c1 == D2 {
		goto dy
	}
	D3 = m.G5
	if c1 != D3 {
		goto hU
	}
dy:
	D4 = m.G31
	s5 = base.B2i32(c1 == D4)
hV:
	if s5 == 0 {
		goto hW
	}
dw:
	D5 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	in = D5
hX:
	bt = *(*int32)(unsafe.Add(a, uint32(in)))
	if bt == 0 {
		goto hY
	}
	D6 = m.G5
	if bt != D6 {
		goto hZ
	}
hY:
	s6 = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if s6 != 0 {
		in = s6
		goto hX
	}
	io = 0
	Q = io
	R = io
	S = io
h0:
	s9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = s9
	ta = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[13])))
	iq = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[48])))
	D9 = *(*int32)(unsafe.Add(a, uint32(iq)+12))
	c2 = m.Env.X_PyDict_GetItem_KnownHash(m, D8, iq, D9)
	a = m.M
	if c2 == s9 {
		goto h1
	}
	tb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < tb {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = tb + 1
h2:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = c2
	eI = c2
h3:
	Ed = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[49])))
	Ee = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	te = *(*int32)(unsafe.Add(a, uint32(Ee)+72))
	if te == 0 {
		goto h4
	}
	Ef = m.T0[te].(func(*base.Module, int32, int32) int32)(m, eI, td)
	a = m.M
	ah = Ef
h5:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = ah
	eJ = 276
	if ah == 0 {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = eJ
		A = R
		B = S
		goto i
	}
	is = *(*int32)(unsafe.Add(a, uint32(d)+156))
	tf = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < tf {
		goto dz
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = tg
	if tg != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+104))
	Eh = m.G31
	if c3 == Eh {
		goto dA
	}
	Ei = m.G30
	if c3 == Ei {
		goto dA
	}
	Ej = m.G5
	if c3 != Ej {
		goto h6
	}
dA:
	Ek = m.G31
	tk = base.B2i32(c3 == Ek)
h7:
	if tk == 0 {
		goto h8
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l)+104))
	tl = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < tl {
		tm = iu
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = tl + 1
	En = *(*int32)(unsafe.Add(a, uint32(l)+104))
	tm = En
h9:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = tm
bz:
	Er = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Es = m.G43
	if Er == Es {
		goto ia
	}
	eL = d + 112 | 4
	bu = ah
	eM = -2147483647
bA:
	Et = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = Et
	Eu = m.G30
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = Eu
	Ev = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = Ev
	Ew = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = Ew
	Ex = *(*int32)(unsafe.Add(a, uint32(l)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = Ex
	Ey = *(*int32)(unsafe.Add(a, uint32(l)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = Ey
	Ez = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = aZ
	if aZ == 0 {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = eJ
		A = R
		B = S
		goto i
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tv {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tv + 1
ib:
	EA = m.Env.PyObject_Vectorcall(m, bu, eL, eM, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = EA
	eN = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if eN == 0 {
		goto bB
	}
	tw = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < tw {
		goto bB
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = tx
	if tx != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ty = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ty {
		goto dB
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = tz
	if tz != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	tA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tA {
		goto dC
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tB
	if tB != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	tC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < tC {
		goto dD
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = tD
	if tD != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dD:
	tE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if tF == tE {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = eJ
		A = R
		B = S
		goto i
	}
	tG = Fn3668(m, o, tF, d+172)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(d)+160))
	tH = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < tH {
		goto dE
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = tI
	if tI != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
dE:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 0
	if tG == 1 {
		goto ic
	}
	if tG != 0 {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = eJ
		A = R
		B = S
		goto i
	}
	EB = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bY = o
	iC = p
	iD = EB
	a0 = d
	bZ = Q
	iE = R
	b0 = S
	goto ao
hQ:
	sX = 0
	sY = m.Env.PyObject_IsTrue(m, cZ)
	a = m.M
	if sX <= sY {
		sZ = sY
		goto hR
	}
	f = o
	g = p
	e = d
	h = sX
	i = 274
	goto a
hW:
	El = *(*int32)(unsafe.Add(a, uint32(d)+172))
	it = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ti = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < ti {
		tj = it
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = ti + 1
	Em = *(*int32)(unsafe.Add(a, uint32(l)+36))
	tj = Em
id:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = tj
	Fn3405(m, El)
	a = m.M
	bb = o
	by = d
	goto g
hS:
	s0 = 0
	s1 = m.Env.PyObject_IsTrue(m, c0)
	a = m.M
	if s0 <= s1 {
		s2 = s1
		goto hT
	}
	f = o
	g = p
	e = d
	h = s0
	i = 274
	goto a
hU:
	s3 = 0
	s4 = m.Env.PyObject_IsTrue(m, c1)
	a = m.M
	if s3 <= s4 {
		s5 = s4
		goto hV
	}
	f = o
	g = p
	e = d
	h = s3
	i = 274
	goto a
hZ:
	s7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < s7 {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = s7 + 1
ie:
	ip = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < s8 {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = s8 + 1
ig:
	D7 = m.Env.PyException_GetTraceback(m, bt)
	a = m.M
	Q = ip
	R = bt
	S = D7
	goto h0
h1:
	tc = m.Env.PyErr_Occurred(m)
	a = m.M
	if tc == 0 {
		goto dF
	}
	Ea = m.G11
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	Ec = m.Env.PyErr_GivenExceptionMatches(m, tc, Eb)
	a = m.M
	if Ec != 0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	iF = o
	iG = p
	iH = d
	iI = l
	iJ = Q
	iK = R
	iL = S
	goto an
dF:
	ir = Fn3452(m, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = ir
	if ir == 0 {
		iF = o
		iG = p
		iH = d
		iI = l
		iJ = Q
		iK = R
		iL = S
		goto an
	}
	eI = ir
	goto h3
ih:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dF
h4:
	Eg = m.Env.PyObject_GetAttr(m, eI, td)
	a = m.M
	ah = Eg
	goto h5
h6:
	th = m.Env.PyObject_IsTrue(m, c3)
	a = m.M
	if 0 <= th {
		tk = th
		goto h7
	}
	w = o
	x = p
	j = d
	J = l
	z = Q
	T = 279
	A = R
	B = S
	goto i
h8:
	bV = *(*int32)(unsafe.Add(a, uint32(l)+72))
	Eo = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	Ep = m.G17
	if Eo != Ep {
		goto ii
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iv {
		to = iv
		goto ij
	}
	tn = iv + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = tn
	to = tn
ij:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bV
	bW = bV
	iw = to
ik:
	if 1073741823 < iw {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = iw + 1
il:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = bW
	tp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < tp {
		goto bz
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = tq
	if tq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto bz
ii:
	eK = m.Env.PyObject_Str(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = eK
	if eK == 0 {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = 279
		A = R
		B = S
		goto i
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(eK)))
	bW = eK
	iw = Eq
	goto ik
ia:
	ix = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ix
	bX = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	tr = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < tr {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = tr + 1
im:
	ts = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ts {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ts + 1
in:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = bX
	iy = 2
	iz = d + 112
	tt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < tt {
		eL = iz
		bu = bX
		eM = iy
		goto bA
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = tu
	if tu != 0 {
		eL = iz
		bu = bX
		eM = iy
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	eL = iz
	bu = bX
	eM = iy
	goto bA
ic:
	*(*int32)(unsafe.Add(a, uint32(l)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+124)) = S
	eO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eO == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	tJ = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < tJ {
		goto bC
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = tK
	if tK != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = 8
	ac = d
	goto d
ek:
	EF = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+84))
	if -1 < EG {
		goto C
	}
	if -1 < t9 {
		goto C
	}
	EH = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	if EH&1073741824 == 0 {
		goto C
	}
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if EI&64 == 0 {
		goto C
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bv)+172))
	if iM == 0 {
		goto io
	}
	ua = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	if ua < 1 {
		U = w
		L = x
		V = j
		W = z
		X = T
		a2 = A
		Y = B
		goto f
	}
	iN = iM + 16
	ub = ua
ip:
	EJ = *(*int32)(unsafe.Add(a, uint32(iN)))
	if EJ == a1 {
		goto am
	}
	uc = ub + -1
	if uc == 0 {
		U = w
		L = x
		V = j
		W = z
		X = T
		a2 = A
		Y = B
		goto f
	}
	iN = iN + 4
	ub = uc
	goto ip
C:
	EL = m.Env.PyErr_GivenExceptionMatches(m, bv, a1)
	a = m.M
	iP = EL
	goto bX
io:
	iO = bv
iq:
	if iO == 0 {
		goto ir
	}
	ud = *(*int32)(unsafe.Add(a, uint32(iO)+128))
	if ud != a1 {
		iO = ud
		goto iq
	}
	goto am
ir:
	EK = m.G14
	iP = base.B2i32(a1 == EK)
	goto bX
el:
	ug = m.Env.PyErr_Occurred(m)
	a = m.M
	if ug == 0 {
		goto is
	}
	EO = m.G11
	EP = *(*int32)(unsafe.Add(a, uint32(EO)))
	EQ = m.Env.PyErr_GivenExceptionMatches(m, ug, EP)
	a = m.M
	if EQ == 0 {
		iR = w
		iS = x
		iT = j
		iU = z
		iV = A
		iW = B
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
is:
	uh = Fn3452(m, iQ)
	a = m.M
	if uh != 0 {
		az = uh
		goto ae
	}
	iR = w
	iS = x
	iT = j
	iU = z
	iV = A
	iW = B
	goto ag
ei:
	iX = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < ui {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = ui + 1
it:
	uj = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < uj {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = uj + 1
iu:
	uk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uk {
		goto dG
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ul
	if ul != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dG:
	c5 = iY
	um = j + 112
	un = 2
	goto ej
eg:
	uT = 0
	E9 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Fn3484(m, uS, uT, uT, E9)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	uU = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < uU {
		goto dH
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = uV
	if uV != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	s = o
	t = p
	r = d
	u = l
	v = 265
	goto b
ea:
	Fd = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+84))
	if -1 < Fe {
		goto D
	}
	if -1 < vd {
		goto D
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(bx)+84))
	if Ff&1073741824 == 0 {
		goto D
	}
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if Fg&64 == 0 {
		goto D
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bx)+172))
	if i3 == 0 {
		goto iv
	}
	ve = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if ve < 1 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = aE
		goto e
	}
	vf = ve
	i4 = i3 + 16
iw:
	Fh = *(*int32)(unsafe.Add(a, uint32(i4)))
	if Fh == a3 {
		goto X
	}
	vg = vf + -1
	if vg == 0 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = aE
		goto e
	}
	vf = vg
	i4 = i4 + 4
	goto iw
D:
	Fj = m.Env.PyErr_GivenExceptionMatches(m, bx, a3)
	a = m.M
	i6 = Fj
	goto bN
iv:
	i5 = bx
ix:
	if i5 == 0 {
		goto iy
	}
	vh = *(*int32)(unsafe.Add(a, uint32(i5)+128))
	if vh != a3 {
		i5 = vh
		goto ix
	}
	goto X
iy:
	Fi = m.G14
	i6 = base.B2i32(a3 == Fi)
	goto bN
eb:
	vl = m.Env.PyErr_Occurred(m)
	a = m.M
	if vl == 0 {
		goto dI
	}
	Fo = m.G11
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	Fq = m.Env.PyErr_GivenExceptionMatches(m, vl, Fp)
	a = m.M
	if Fq != 0 {
		goto iz
	}
	vL = C
	vM = D
	vN = k
	vO = q
	vP = k + 140
	vQ = 268
	goto bL
dI:
	i8 = Fn3452(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = i8
	if i8 == 0 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = 268
		goto e
	}
	a4 = i8
	goto ed
iz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dI
ee:
	fc = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	vm = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < vm {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = vm + 1
iA:
	vn = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < vn {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = vn + 1
iB:
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = fc
	vo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < vo {
		goto dJ
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = vp
	if vp != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dJ:
	b2 = i9
	c9 = fc
	vq = k + 112
	vr = 2
	goto ef
dZ:
	jg = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < wd {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = wd + 1
iC:
	dd = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if dd != 0 {
		goto iD
	}
	jh = 0
dK:
	b4 = jh
	b5 = jg
	ji = aG
	goto d0
iD:
	we = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < we {
		jh = dd
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = we + 1
	jh = dd
	goto dK
d4:
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[47])))
	FR = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b6, FQ)
	a = m.M
	ai = FR
	goto q
d5:
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[47])))
	FO = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b6, FN, 0)
	a = m.M
	ai = FO
	goto q
d3:
	jk = 0
	FL = m.T0[b7].(func(*base.Module, int32, int32, int32, int32) int32)(m, b6, jk, jk, jk)
	a = m.M
	ai = FL
	goto q
d2:
	wg = 0
	FK = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b6, wg, wg)
	a = m.M
	ai = FK
	goto q
d1:
	FJ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b6, 0)
	a = m.M
	ai = FJ
	goto q
d8:
	wl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < wl {
		goto dL
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = wm
	if wm != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dL:
	wn = 0
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = wn
	wo = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	fn = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = ji
	if fn == wn {
		goto bD
	}
	wp = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < wp {
		goto bD
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = wq
	if wq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bD:
	if b5 == 0 {
		goto bE
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < wr {
		goto bE
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ws
	if ws != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bE:
	if b4 == 0 {
		goto bF
	}
	wt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wt {
		goto bF
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = wu
	if wu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bF:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+144))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+152))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if fp == 0 {
		goto dM
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(fp)+20))
	if F1 == b8 {
		goto dM
	}
	F2 = m.Env.PyException_SetTraceback(m, fp, b8)
	a = m.M
dM:
	fq = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = fp
	if fq == 0 {
		goto bG
	}
	wv = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < wv {
		goto bG
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ww
	if ww != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bG:
	if fo == 0 {
		goto bH
	}
	wx = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < wx {
		goto bH
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = wy
	if wy != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bH:
	if b8 == 0 {
		goto bI
	}
	wz = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wz {
		goto bI
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = wA
	if wA != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bI:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(n)+148)) = fr
	*(*int32)(unsafe.Add(a, uint32(n)+152)) = fr
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = fr
	f = je
	g = a9
	e = n
	h = fr
	i = vT
	goto a
}
func Fn11916(m *base.Module, l0 int32) int32 {
	a := m.M
	var er, sr, b, ss, gF, st, su, sv, gG, gH, es, e0, gI, gJ, gK, gL int32
	var gM, gN, e1, sw, sx, sy, sz, e2, gO, e3, gP, sA, gQ, e4, sB, gR int32
	var sC, gS, gT, gU, gV, gW, gX, gY, e5, F, cW, gZ, g0, e6, sD, sE int32
	var bW, et, bj, sF, sG, g1, g2, sH, g3, g4, e7, cX, sI, sJ, e8, eu int32
	var e9, fa, ev, ew, fb, fc, ex, fd, sK, sL, g5, g6, ey, sM, ez, g7 int32
	var g8, sN, g9, ha, fe, eA, hb, sO, hc, hd, ff, fg, he, hf, hg, hh int32
	var hi, fh, hj, sP, sQ, sR, hk, eB, sS, hl, hm, sT, hn, ho, sU, cY int32
	var cZ, hp, hq, hr, hs, ht, sV, hu, sW, sX, sY, hv, c0, hw, hx, hy int32
	var hz, sZ, s0, fi, s1, s2, s3, hA, hB, hC, hD, hE, hF, hG, s4, s5 int32
	var s6, s7, fj, s8, hH, s9, ta, tb, fk, tc, td, te, tf, fl, tg, th int32
	var hI, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw int32
	var tx, ty, tz, tA, tB, z, tC, fm, tD, tE, tF, tG, c1, tH, tI, bk int32
	var hJ, tJ, tK, tL, hK, hL, c2, tM, tN, bl, hM, tO, tP, tQ, hN, hO int32
	var c3, tR, tS, bm, hP, tT, tU, tV, hQ, hR, c4, tW, tX, bn, hS, tY int32
	var tZ, t0, hT, hU, c5, t1, t2, bo, hV, t3, t4, t5, hW, hX, c6, t6 int32
	var t7, bp, hY, t8, t9, ua, hZ, h0, c7, ub, uc, bq, h1, ud, ue, uf int32
	var h2, h3, c8, ug, uh, br, h4, ui, uj, uk, h5, h6, h7, ul, fn, um int32
	var aq, h8, un, h9, bX, ia, uo, up, uq, ib, ic, id, ie, fo, ur, us int32
	var ig, ut, ar, ih, uu, ii, bY, ij, uv, uw, ux, ik, il, im, in, fp int32
	var uy, uz, io, uA, as, ip, uB, iq, bZ, ir, uC, uD, uE, is, it, iu int32
	var iv, fq, uF, uG, iw, uH, at, ix, uI, iy, b0, iz, uJ, uK, uL, iA int32
	var iB, iC, iD, fr, uM, uN, iE, uO, au, iF, uP, iG, b1, iH, uQ, uR int32
	var uS, iI, iJ, iK, iL, fs, uT, uU, iM, uV, av, iN, uW, iO, b2, iP int32
	var uX, uY, uZ, iQ, iR, iS, iT, ft, u0, u1, iU, u2, aw, iV, u3, iW int32
	var b3, iX, u4, u5, u6, iY, iZ, i0, i1, fu, u7, u8, i2, u9, ax, i3 int32
	var va, i4, b4, i5, vb, vc, vd, i6, i7, i8, i9, ve, vf, ay, vg, ja int32
	var vh, jb, vi, vj, b5, jc, jd, je, vk, vl, az, jf, jg, vm, jh, vn int32
	var ji, vo, vp, bs, jj, jk, jl, jm, vq, vr, vs, jn, jo, c9, jp, vt int32
	var vu, vv, vw, aA, vx, vy, fv, jq, jr, js, vz, vA, vB, jt, ju, da int32
	var jv, vC, vD, vE, vF, aB, vG, vH, fw, jw, fx, jx, vI, vJ, vK, jy int32
	var jz, vL, vM, aC, vN, jA, vO, jB, vP, vQ, bt, jC, jD, jE, fy, C int32
	var jF, jG, jH, g, jI, jJ, p, db, fz, jK, vR, vS, c, jL, jM, jN int32
	var jO, jP, jQ, vT, vU, jR, jS, jT, q, jU, vV, vW, vX, jV, vY, vZ int32
	var v0, v1, jW, fA, D, jX, v2, v3, v4, v5, jY, v6, v7, v8, v9, jZ int32
	var wa, wb, wc, wd, j0, we, wf, wg, wh, fB, dc, wi, wj, wk, wl, T int32
	var wm, wn, dd, wo, wp, wq, j1, wr, ws, j2, j3, j4, j5, fC, de, wt int32
	var wu, wv, ww, X, wx, wy, wz, wA, wB, j6, wC, wD, j7, j8, j9, ka int32
	var kb, wE, wF, b6, bu, kc, kd, wG, wH, wI, ke, wJ, wK, kf, kg, kh int32
	var ki, fD, df, wL, wM, wN, wO, aD, wP, wQ, wR, wS, kj, wT, wU, kk int32
	var kl, km, kn, fE, dg, wV, wW, wX, wY, aE, wZ, w0, w1, w2, ko, w3 int32
	var w4, kp, kq, kr, ks, fF, dh, w5, w6, w7, w8, aF, w9, xa, xb, xc int32
	var kt, xd, xe, ku, kv, kw, kx, fG, di, xf, xg, xh, xi, aG, xj, xk int32
	var xl, xm, ky, xn, xo, kz, kA, kB, kC, fH, dj, xp, xq, xr, xs, aH int32
	var xt, xu, xv, xw, kD, xx, xy, kE, kF, kG, kH, fI, dk, xz, xA, xB int32
	var xC, aI, xD, xE, xF, xG, kI, xH, xI, kJ, kK, kL, kM, fJ, dl, xJ int32
	var xK, xL, xM, aJ, xN, xO, xP, xQ, kN, xR, xS, kO, kP, kQ, kR, Y int32
	var kS, kT, xT, xU, xV, xW, fK, dm, xX, xY, xZ, x0, Z, x1, dn, x2 int32
	var x3, x4, kU, x5, x6, kV, kW, kX, kY, I, kZ, k0, x7, x8, x9, ya int32
	var k1, yb, yc, yd, ye, fL, do, yf, yg, yh, yi, aa, yj, dp, yk, yl int32
	var ym, k2, yn, yo, k3, k4, k5, k6, fM, dq, yp, yq, yr, ys, ab, yt int32
	var yu, fN, k7, yv, yw, yx, k8, yy, yz, k9, la, lb, lc, fO, dr, yA int32
	var yB, yC, yD, aK, yE, yF, yG, yH, ld, yI, yJ, le, lf, lg, lh, fP int32
	var ds, yK, yL, yM, yN, aL, yO, yP, yQ, yR, li, yS, yT, lj, lk, ll int32
	var lm, fQ, dt, yU, yV, yW, yX, aM, yY, yZ, y0, y1, ln, y2, y3, lo int32
	var lp, lq, lr, fR, du, y4, y5, y6, y7, ac, y8, y9, fS, ls, za, zb int32
	var zc, lt, zd, ze, lu, lv, lw, lx, fT, dv, zf, zg, zh, zi, ad, zj int32
	var zk, zl, zm, zn, ly, zo, zp, lz, lA, lB, lC, fU, dw, zq, zr, zs int32
	var zt, aN, zu, zv, zw, zx, lD, zy, zz, lE, lF, lG, lH, zA, zB, aO int32
	var lI, zC, lJ, lK, lL, lM, zD, zE, zF, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, zG, zH, b7, lV, lW, zI, zJ, zK, lX, lY, b8, b9, zL, zM, ca int32
	var lZ, zN, zO, zP, l1, l2, l3, eC, zQ, zR, aP, zS, l4, zT, l5, zU int32
	var zV, ae, l6, l7, l8, l9, zW, zX, zY, ma, mb, zZ, z0, z1, mc, md int32
	var z2, fV, z3, z4, z5, z6, z7, cb, cc, cd, z8, z9, Aa, af, eD, me int32
	var mf, mg, Ab, Ac, Ad, eE, dx, Ae, Af, Ag, Ah, bv, Ai, mh, Aj, Ak int32
	var Al, mi, mj, Am, An, aQ, Ao, mk, Ap, ml, Aq, Ar, ag, mm, mn, As int32
	var mo, At, mp, Au, Av, bw, eF, mq, mr, fW, ms, Aw, Ax, Ay, mt, mu int32
	var Az, AA, aR, AB, mv, AC, mw, AD, AE, ah, mx, my, AF, mz, AG, mA int32
	var AH, AI, bx, eG, mB, mC, fX, mD, AJ, AK, AL, mE, mF, AM, AN, aS int32
	var AO, mG, AP, mH, AQ, AR, ai, mI, mJ, AS, mK, AT, mL, AU, AV, by int32
	var eH, mM, mN, mO, mP, AW, AX, AY, mQ, mR, fY, dy, AZ, A0, A1, A2 int32
	var G, A3, A4, A5, mS, mT, fZ, A6, A7, mU, A8, A9, mV, mW, Ba, Bb int32
	var Bc, mX, mY, f0, dz, Bd, Be, Bf, Bg, bz, Bh, mZ, Bi, Bj, Bk, m0 int32
	var m1, m2, dA, Bl, Bm, Bn, Bo, bA, Bp, m3, Bq, Br, Bs, m4, m5, m6 int32
	var dB, Bt, Bu, Bv, Bw, bB, Bx, m7, By, Bz, BA, m8, m9, na, dC, BB int32
	var BC, BD, BE, bC, BF, nb, BG, BH, BI, nc, nd, ne, eI, BJ, nf, BK int32
	var BL, r, ng, dD, f1, BM, BN, BO, BP, aT, BQ, BR, BS, BT, nh, BU int32
	var BV, ni, nj, nk, nl, nm, eJ, dE, BW, BX, BY, BZ, aU, B0, B1, B2 int32
	var B3, nn, B4, B5, no, np, nq, nr, ns, eK, dF, B6, B7, B8, B9, aV int32
	var Ca, Cb, Cc, Cd, nt, Ce, Cf, nu, nv, nw, nx, ny, f2, dG, Cg, Ch int32
	var Ci, Cj, aW, Ck, Cl, Cm, Cn, nz, Co, Cp, nA, nB, nC, nD, nE, eL int32
	var dH, Cq, Cr, Cs, Ct, aX, Cu, Cv, Cw, Cx, nF, Cy, Cz, nG, nH, nI int32
	var nJ, nK, eM, dI, CA, CB, CC, CD, aY, CE, CF, CG, CH, nL, CI, CJ int32
	var nM, nN, nO, nP, nQ, eN, dJ, CK, CL, CM, CN, aZ, CO, CP, CQ, CR int32
	var nR, CS, CT, nS, nT, nU, nV, nW, f3, dK, CU, CV, CW, CX, aj, CY int32
	var CZ, f4, nX, C0, C1, C2, nY, C3, C4, nZ, n0, n1, n2, n3, C5, C6 int32
	var n4, C7, bD, C8, n5, n6, C9, Da, Db, n7, n8, n9, oa, ak, ob, oc int32
	var Dc, Dd, De, Df, eO, dL, Dg, Dh, Di, Dj, a0, Dk, dM, od, oe, Dl int32
	var Dm, Dn, of, og, Do, Dp, a1, Dq, oh, Dr, oi, Ds, Dt, bE, oj, ok int32
	var f5, dN, Du, Dv, Dw, Dx, ce, Dy, ol, cf, om, on, oo, op, oq, or int32
	var Dz, DA, DB, os, ot, dO, DC, DD, DE, DF, a2, DG, DH, f6, ou, ov int32
	var ow, DI, DJ, DK, ox, oy, a3, oz, DL, DM, DN, DO, eP, dP, DP, DQ int32
	var DR, DS, a4, DT, dQ, f7, oA, DU, DV, DW, oB, oC, DX, DY, a5, DZ int32
	var oD, D0, oE, D1, D2, bF, oF, oG, oH, oI, A, f8, oJ, oK, oL, E int32
	var oM, oN, oO, H, oP, f9, oQ, D3, D4, B, oR, oS, D5, D6, oT, oU int32
	var oV, ga, J, oW, gb, dR, D7, D8, D9, Ea, al, Eb, Ec, Ed, Ee, Ef int32
	var oX, Eg, Eh, oY, oZ, o0, gc, dS, Ei, Ej, Ek, El, am, Em, En, gd int32
	var o1, Eo, Ep, Eq, o2, Er, Es, o3, o4, o5, Et, Eu, a6, o6, o7, o8 int32
	var Ev, o9, pa, pb, pc, Ew, Ex, Ey, ge, gf, gg, pd, pe, pf, pg, ph int32
	var pi, pj, pk, gh, dT, Ez, EA, EB, EC, bG, ED, pl, EE, EF, EG, gi int32
	var gj, gk, pm, pn, po, a7, pp, EH, EI, EJ, EK, eQ, dU, EL, EM, EN int32
	var EO, a8, EP, dV, pq, pr, EQ, ER, ES, ps, pt, gl, dW, ET, EU, EV int32
	var EW, bH, EX, pu, EY, EZ, E0, pv, pw, gm, dX, E1, E2, E3, E4, bI int32
	var E5, px, E6, E7, E8, py, pz, gn, dY, E9, Fa, Fb, Fc, bJ, Fd, pA int32
	var Fe, Ff, Fg, pB, pC, Fh, Fi, cg, Fj, Fk, dZ, pD, ch, pE, pF, pG int32
	var pH, pI, pJ, Fl, Fm, Fn, pK, pL, Fo, Fp, a9, Fq, pM, Fr, pN, Fs int32
	var Ft, ci, pO, pP, pQ, cj, pR, pS, pT, pU, Fu, Fv, Fw, pV, pW, pX int32
	var ck, pY, Fx, Fy, Fz, pZ, p0, cl, p1, p2, FA, FB, FC, p3, p4, gp int32
	var d0, FD, FE, FF, FG, bK, FH, p5, FI, FJ, FK, p6, p7, gq, d1, FL int32
	var FM, FN, FO, bL, FP, p8, FQ, FR, FS, p9, qa, gr, d2, FT, FU, FV int32
	var FW, bM, FX, qb, FY, FZ, F0, qc, qd, gs, d3, F1, F2, F3, F4, bN int32
	var F5, qe, F6, F7, F8, qf, qg, gt, d4, F9, Ga, Gb, Gc, bO, Gd, qh int32
	var Ge, Gf, Gg, qi, qj, gu, d5, Gh, Gi, Gj, Gk, bP, Gl, qk, Gm, Gn int32
	var Go, ql, qm, gv, d6, Gp, Gq, Gr, Gs, bQ, Gt, qn, Gu, Gv, Gw, qo int32
	var qp, Gx, Gy, cm, qq, qr, Gz, GA, GB, qs, qt, GC, GD, cn, qu, qv int32
	var GE, GF, GG, qw, qx, GH, GI, co, qy, qz, GJ, GK, GL, qA, qB, GM int32
	var GN, cp, qC, qD, GO, GP, GQ, qE, qF, GR, GS, cq, qG, qH, GT, GU int32
	var GV, qI, qJ, GW, GX, cr, qK, qL, GY, GZ, G4, qM, qN, Ha, Hb, cs int32
	var qO, qP, Hc, Hd, He, qQ, qR, Hf, Hg, ct, qS, qT, Hh, Hi, Hj, qU int32
	var qV, Hk, Hl, cu, qW, qX, Hm, Hn, Ho, qY, qZ, cv, U, Hp, Hq, Hr int32
	var Hs, Ht, Hu, Hv, Hw, Hx, d7, Hy, cw, an, Hz, HA, HB, HC, HD, HE int32
	var HF, HG, HH, gw, q0, bR, HI, HJ, HK, q1, q2, q3, q4, q5, q6, HL int32
	var HM, cx, q7, HN, HO, HP, q8, q9, ra, HQ, HR, cy, rb, HS, HT, HU int32
	var rc, rd, re, HV, HW, cz, rf, HX, HY, HZ, rg, rh, ri, H0, H1, cA int32
	var rj, H2, H3, H4, rk, rl, rm, H5, H6, cB, rn, H7, H8, H9, ro, rp int32
	var rq, Ia, Ib, cC, rr, Ic, Id, Ie, rs, rt, ru, If, Ig, cD, rv, Ih int32
	var Ii, Ij, rw, rx, ry, Ik, Il, cE, rz, Im, In, Io, rA, rB, rC, Ip int32
	var Iq, cF, rD, Ir, Is, It, rE, rF, Iu, gx, Iv, Iw, gy, Ix, Iy, Iz int32
	var eR, rG, rH, rI, IA, IB, IC, cG, rJ, rK, ID, IE, IF, rL, rM, ao int32
	var K, L, IG, IH, II, eS, rN, rO, rP, gz, d8, d9, ea, rQ, rR, rS int32
	var rT, rU, rV, rW, w, x, y, rX, rY, rZ, r0, r1, r2, r3, r4, V int32
	var W, r5, ba, bb, bc, s, t, u, v, cH, cI, cJ, cK, cL, r6, i int32
	var h, j, k, l, n, o, r7, r8, eT, eU, eV, eW, eX, eY, N, O int32
	var P, Q, R, S, r9, sa, eb, ec, ed, ee, ef, cM, cN, cO, cP, cQ int32
	var sb, sc, eg, eh, ei, ej, ek, el, bd, be, bf, bg, bh, bi, sd, se int32
	var em, en, eo, ep, eq, cR, cS, cT, cU, cV, sf, sg, bS, bT, bU, bV int32
	var sh, si, sj, IJ, IK, IL, gA, gB, sk, sl, e, d, f, IM, sm, IN int32
	var IO, gC, sn, eZ, IP, so, sp, IQ, IR, IS, IT, ap, IU, IV, sq, gD int32
	var gE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sA, vx, vG, wm, wn, wx, wy, wP, wZ, w9, xj, xt, xD, xN, x1, yj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yt, yE, yO, yY, y8, zj, zk, zu, zC, Ai, A3, Bh, Bp, Bx, BF, BQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = B0, Ca, Ck, Cu, CE, CO, CY, C8, Dk, Dy, DG, DT, Eb, Ec, Em, Ev
	_, _, _, _, _, _, _, _, _, _, _, _ = ED, EP, EX, E5, Fd, FH, FP, FX, F5, Gd, Gl, Gt
	er = 0
	sr = m.G0
	b = sr - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	ss = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[51])))
	if gF == er {
		goto cC
	}
	if gF == l0 {
		gD = b
		gE = er
		goto G
	}
	st = m.G1
	su = m.G6
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	m.Env.PyErr_SetString(m, sv, st+121412)
	a = m.M
	gD = b
	gE = -1
G:
	m.G0 = gD + 272
	return gE
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gG {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gG + 1
cD:
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[51]))) = l0
	es = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[52]))) = es
	e0 = 0
	if es != 0 {
		goto cE
	}
	e = e0
	d = b
	f = 1
a:
	IM = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[51])))
	if sm == 0 {
		goto cF
	}
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[52])))
	if e^1|base.B2i32(IO == 0) != 0 {
		eZ = sm
		goto cG
	}
	gC = m.G1
	Fn11952(m, gC+26574, f, gC+1743)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[51])))
	if sn == 0 {
		ap = d
		goto i
	}
	eZ = sn
cG:
	IP = m.G1
	*(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[51]))) = 0
	so = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < so {
		ap = d
		goto i
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = sp
	if sp != 0 {
		ap = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	ap = d
i:
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[51])))
	if IV != 0 {
		goto cH
	}
	sq = -1
cI:
	gD = ap
	gE = sq
	goto G
cE:
	gI = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < gI {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = gI + 1
cJ:
	gJ = m.G1
	gK = m.Env.PyImport_AddModuleRef(m, gJ+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[53]))) = gK
	if gK == 0 {
		e = e0
		d = b
		f = 1
		goto a
	}
	gL = m.G1
	gM = m.Env.PyImport_AddModuleRef(m, gL+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[54]))) = gM
	if gM == 0 {
		e = e0
		d = b
		f = 1
		goto a
	}
	gN = 0
	e1 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[51])))
	sx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[53])))
	sy = m.Env.PyObject_SetAttrString(m, sw, e1+106005, sx)
	a = m.M
	if !(gN <= sy) {
		e = gN
		d = b
		f = 1
		goto a
	}
	sz = m.G7
	e2 = *(*int32)(unsafe.Add(a, uint32(sz)))
	if e2&-65536 == 51314688 {
		goto cK
	}
	gO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(e2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(e2)>>(uint(gO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3 + 26579
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e3 + 61814
	gP = b + 64
	sA = m.Env.PyOS_snprintf(m, gP, int32(200), e3+92658, b+gO)
	a = m.M
	gQ = 1
	e4 = 0
	sB = m.Env.PyErr_WarnEx(m, e4, gP, gQ)
	a = m.M
	if sB < e4 {
		e = e4
		d = b
		f = gQ
		goto a
	}
cK:
	gR = 0
	sC = m.G1
	gS = m.Env.PyTuple_New(m, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[55]))) = gS
	if gS == 0 {
		e = gR
		d = b
		f = 1
		goto a
	}
	gT = 0
	gU = m.G1
	gV = m.Env.PyBytes_FromStringAndSize(m, gU+125401, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[56]))) = gV
	if gV == 0 {
		e = gT
		d = b
		f = 1
		goto a
	}
	gW = 0
	gX = m.G1
	gY = m.Env.PyUnicode_FromStringAndSize(m, gX+125401, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[57]))) = gY
	if gY == 0 {
		e = gW
		d = b
		f = 1
		goto a
	}
	e5 = 0
	F = m.Env.PyBytes_FromStringAndSize(m, e5, int32(8976))
	a = m.M
	if F == e5 {
		e = e5
		d = b
		f = 1
		goto a
	}
	cW = F + 16
	gZ = 0
	g0 = gZ
	e6 = gZ
cL:
	sD = m.G1
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(sD+548288+e6))))
	bW = g0
	et = sE | 65280
	bj = e6 + 1
cM:
	if et&1 == 0 {
		goto cN
	}
	sF = m.G1
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(sF+548288+bj))))
	*(*uint8)(unsafe.Add(a, uint32(cW+bW))) = uint8(sG)
	g1 = 1
	ev = bW + g1
	ew = bj + g1
cO:
	if 8976 <= uint32(ev) {
		goto cP
	}
	if et&512 == 0 {
		g0 = ev
		e6 = ew
		goto cL
	}
	bW = ev
	et = int32(uint32(et) >> 1)
	bj = ew
	goto cM
cP:
	if ew != 5865 {
		goto cQ
	}
	fb = 0
	fc = fb
	ex = fb
	fd = fb
cR:
	sK = m.G1
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(sK+546656+ex))))
	g5 = sL & 511
	g6 = 0
	ey = m.Env.PyUnicode_DecodeUTF8(m, cW+fc, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ey
	if ey == g6 {
		ez = ey
		goto H
	}
	if uint32(fd) < 43 {
		ez = ey
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ez = sM
H:
	if ez != 0 {
		goto cS
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g7 {
		goto I
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g8
	if g8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	e = 0
	d = b
	f = 1
	goto a
cN:
	g2 = bj + 2
	sH = m.G1
	g3 = sH + 548288 + bj
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(g3))))
	e7 = g4 & 255
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g3+1))))
	if g4 <= -1 {
		goto cT
	}
	e8 = g2
	eu = cX
	e9 = e7
J:
	fa = eu + 3
	if fa == 0 {
		goto cU
	}
	base.MemoryCopy(m, cW+bW, cW+(bW-(e9+eu))+-3, fa)
cU:
	ev = fa + bW
	ew = e8
	goto cO
cT:
	if !(base.I32_extend8_s(cX) < 0) {
		e8 = g2
		eu = cX & 31
		e9 = cX<<2&384 + e7
		goto J
	}
	sI = m.G1
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(sI+548288+bj+2))))
	e8 = bj + 3
	eu = sJ
	e9 = cX<<7&16256 + e7
	goto J
cQ:
	IJ = m.G1
	IK = m.G6
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	m.Env.PyErr_SetString(m, IL, IJ+90949)
	a = m.M
	gA = 0
	gB = 1
	sk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sk {
		e = gA
		d = b
		f = gB
		goto a
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = sl
	if sl != 0 {
		e = gA
		d = b
		f = gB
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = gA
	d = b
	f = gB
	goto a
cV:
	fe = g9
	eA = -220
cW:
	hb = m.G1
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(hb+548064+eA+220))))
	hc = sO & 1023
	hd = m.Env.PyBytes_FromStringAndSize(m, cW+fe, hc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb+1003508+eA+2108))) = hd
	if hd != 0 {
		goto cX
	}
	ff = 0
	fg = 1
	he = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < he {
		e = ff
		d = b
		f = fg
		goto a
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hf
	if hf != 0 {
		e = ff
		d = b
		f = fg
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = ff
	d = b
	f = fg
	goto a
cS:
	sN = m.G1
	*(*int32)(unsafe.Add(a, uint32(sN+1003508+ex+480))) = ez
	g9 = fc + g5
	ha = fd + 1
	if ha != 352 {
		fc = g9
		ex = ex + 4
		fd = ha
		goto cR
	}
	goto cV
cY:
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto K
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hi
	if hi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	fh = 480
cZ:
	hj = 1
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP+1003508+fh)))
	sR = m.Env.PyObject_Hash(m, sQ)
	a = m.M
	if sR == -1 {
		goto c0
	}
	hk = fh + 4
	if hk != 2108 {
		fh = hk
		goto cZ
	}
	eB = 0
	sS = m.G1
	hl = m.Env.PyLong_FromLong(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[58]))) = hl
	if hl == eB {
		e = eB
		d = b
		f = hj
		goto a
	}
	hm = 1
	sT = m.G1
	hn = m.Env.PyLong_FromLong(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[59]))) = hn
	if hn == 0 {
		e = eB
		d = b
		f = hm
		goto a
	}
	ho = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ho == 0 {
		goto o
	}
	sU = m.G1
	cY = m.Env.PyUnicode_FromStringAndSize(m, sU+114226, int32(9))
	a = m.M
	if cY == 0 {
		goto o
	}
	cZ = m.Env.PyObject_GetItem(m, ho, cY)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hp {
		goto L
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hq
	if hq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
L:
	if cZ == 0 {
		goto o
	}
	hr = m.Env.PyObject_IsTrue(m, cZ)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hs {
		goto M
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ht
	if ht != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
M:
	if hr == -1 {
		goto o
	}
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[60]))) = hr
c1:
	sY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = sY
	hv = 1
	c0 = m.Env.PyTuple_Pack(m, hv, b)
	a = m.M
	if c0 == 0 {
		goto c2
	}
	hw = m.G1
	hx = Fn11917(m, 0, hw+869408, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[61]))) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hy {
		fi = hx
		goto c3
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hz
	if hz != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
c4:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[61])))
	fi = s0
c3:
	if fi != 0 {
		hA = fi
		goto N
	}
c2:
	s1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s1 == 0 {
		goto c5
	}
	e = 1
	d = b
	f = hv
	goto a
cX:
	hg = eA + 4
	if hg != 0 {
		fe = fe + hc
		eA = hg
		goto cW
	}
	goto cY
c0:
	e = 0
	d = b
	f = hj
	goto a
o:
	hu = 1
	sW = m.G1
	*(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[60]))) = hu
	sX = m.Env.PyErr_Occurred(m)
	a = m.M
	if sX == 0 {
		goto c1
	}
	e = 1
	d = b
	f = hu
	goto a
N:
	hB = m.G1
	hC = 0
	hD = Fn11917(m, hA, hB+869496, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[62]))) = hD
	if hD == hC {
		goto c6
	}
	hE = m.G1
	hF = 0
	hG = Fn11917(m, hF, hE+869516, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[63]))) = hG
	if hG != 0 {
		goto c7
	}
c6:
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 != 0 {
		goto e
	}
c7:
	s5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s5 != 0 {
		goto e
	}
	s6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s6 != 0 {
		goto e
	}
	s7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s7 != 0 {
		goto e
	}
	fj = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[61])))
	hH = Fn11917(m, s8, fj+870096, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[64]))) = hH
	if hH != 0 {
		goto c8
	}
	s9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s9 != 0 {
		goto e
	}
c8:
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[65])))
	if tb == 0 {
		goto c9
	}
	fk = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[51])))
	td = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[66])))
	te = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[67])))
	tf = m.Env.PyObject_SetAttr(m, tc, td, te)
	a = m.M
	if tf < 0 {
		goto e
	}
c9:
	fl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fl == 0 {
		goto e
	}
	tg = m.G1
	th = m.Env.PyDict_GetItemString(m, fl, tg+26579)
	a = m.M
	if th != 0 {
		goto da
	}
	hI = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[51])))
	tj = m.Env.PyDict_SetItemString(m, fl, hI+26579, ti)
	a = m.M
	if tj < 0 {
		goto e
	}
da:
	tk = Fn11918(m)
	a = m.M
	if tk < 0 {
		goto e
	}
	tl = Fn11919(m)
	a = m.M
	if tl < 0 {
		goto e
	}
	tm = Fn11920(m)
	a = m.M
	if tm < 0 {
		goto e
	}
	tn = Fn11921(m)
	a = m.M
	if tn < 0 {
		goto e
	}
	to = Fn11922(m)
	a = m.M
	if to < 0 {
		goto e
	}
	tp = Fn11923(m)
	a = m.M
	if tp < 0 {
		goto e
	}
	tq = Fn11924(m)
	a = m.M
	if tq < 0 {
		goto e
	}
	tr = Fn11925(m)
	a = m.M
	if tr < 0 {
		goto e
	}
	ts = Fn11926(m)
	a = m.M
	if ts < 0 {
		goto e
	}
	tt = Fn11927(m)
	a = m.M
	if tt < 0 {
		goto e
	}
	tu = Fn11928(m)
	a = m.M
	if tu < 0 {
		goto e
	}
	tv = Fn11929(m)
	a = m.M
	if tv < 0 {
		goto e
	}
	tw = Fn11930(m)
	a = m.M
	if tw < 0 {
		goto e
	}
	tx = Fn11931(m)
	a = m.M
	if tx < 0 {
		goto e
	}
	ty = Fn11932(m)
	a = m.M
	if ty < 0 {
		goto e
	}
	tz = Fn11933(m)
	a = m.M
	if tz < 0 {
		goto e
	}
	tA = Fn11934(m)
	a = m.M
	if tA < 0 {
		goto e
	}
	tB = Fn11935(m)
	a = m.M
	if tB < 0 {
		goto e
	}
	z = 1
	tC = Fn11936(m)
	a = m.M
	if 0 <= tC {
		goto db
	}
	e = z
	d = b
	f = 1
	goto a
c5:
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[61])))
	hA = s3
	goto N
e:
	sj = 1
	e = sj
	d = b
	f = sj
	goto a
db:
	fm = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[52])))
	tE = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[68])))
	tF = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[69])))
	tG = m.Env.PyDict_SetItem(m, tD, tE, tF)
	a = m.M
	if !(0 <= tG) {
		e = z
		d = b
		f = 3
		goto a
	}
	c1 = 0
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[70])))
	bk = Fn11937(m, tI, c1, c1, c1, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	if bk == 0 {
		e = z
		d = b
		f = 13
		goto a
	}
	hJ = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[52])))
	tK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[71])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, bk)
	a = m.M
	if 0 <= tL {
		goto dc
	}
	s = 13
	t = bk
	u = c1
	v = 0
c:
	cH = s
	cI = t
	cJ = u
	cK = v
	cL = 0
l:
	r6 = 0
	i = cH
	h = cI
	j = r6
	k = cJ
	l = cK
	n = cL
	o = r6
b:
	r7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r7 {
		goto O
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = r8
	if r8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	eT = i
	eU = k
	eV = n
	eW = l
	eX = o
	eY = j
P:
	if eU == 0 {
		eb = eT
		ec = eV
		ed = eW
		ee = eX
		ef = eY
		goto q
	}
	N = eT
	O = eU
	P = eV
	Q = eW
	R = eX
	S = eY
j:
	r9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < r9 {
		eb = N
		ec = P
		ed = Q
		ee = R
		ef = S
		goto q
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sa
	if sa != 0 {
		eb = N
		ec = P
		ed = Q
		ee = R
		ef = S
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	eb = N
	ec = P
	ed = Q
	ee = R
	ef = S
q:
	if ef == 0 {
		eg = z
		eh = b
		ei = eb
		ej = ec
		ek = ed
		el = ee
		goto r
	}
	cM = eb
	cN = ec
	cO = ed
	cP = ee
	cQ = ef
s:
	sb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < sb {
		eg = z
		eh = b
		ei = cM
		ej = cN
		ek = cO
		el = cP
		goto r
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = sc
	if sc != 0 {
		eg = z
		eh = b
		ei = cM
		ej = cN
		ek = cO
		el = cP
		goto r
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	eg = z
	eh = b
	ei = cM
	ej = cN
	ek = cO
	el = cP
r:
	if el == 0 {
		em = eg
		en = eh
		eo = ei
		ep = ej
		eq = ek
		goto t
	}
	bd = eg
	be = eh
	bf = ei
	bg = ej
	bh = ek
	bi = el
m:
	sd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sd {
		em = bd
		en = be
		eo = bf
		ep = bg
		eq = bh
		goto t
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = se
	if se != 0 {
		em = bd
		en = be
		eo = bf
		ep = bg
		eq = bh
		goto t
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	em = bd
	en = be
	eo = bf
	ep = bg
	eq = bh
t:
	if ep == 0 {
		bS = em
		bT = en
		bU = eo
		bV = eq
		goto u
	}
	cR = em
	cS = en
	cT = eo
	cU = ep
	cV = eq
v:
	sf = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < sf {
		bS = cR
		bT = cS
		bU = cT
		bV = cV
		goto u
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = sg
	if sg != 0 {
		bS = cR
		bT = cS
		bU = cT
		bV = cV
		goto u
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	bS = cR
	bT = cS
	bU = cT
	bV = cV
u:
	if bV == 0 {
		e = bS
		d = bT
		f = bU
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sh {
		e = bS
		d = bT
		f = bU
		goto a
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = si
	if si != 0 {
		e = bS
		d = bT
		f = bU
		goto a
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	e = bS
	d = bT
	f = bU
	goto a
dc:
	hK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hK {
		goto Q
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hL
	if hL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Q:
	c2 = 0
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[72])))
	bl = Fn11937(m, tN, c2, c2, c2, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	if bl == 0 {
		e = z
		d = b
		f = 14
		goto a
	}
	hM = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[52])))
	tP = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[72])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, bl)
	a = m.M
	if !(0 <= tQ) {
		s = 14
		t = bl
		u = c2
		v = 0
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hN {
		goto R
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hO
	if hO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
R:
	c3 = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[73])))
	bm = Fn11937(m, tS, c3, c3, c3, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	if bm == 0 {
		e = z
		d = b
		f = 15
		goto a
	}
	hP = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[52])))
	tU = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[73])))
	tV = m.Env.PyDict_SetItem(m, tT, tU, bm)
	a = m.M
	if !(0 <= tV) {
		s = 15
		t = bm
		u = c3
		v = 0
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hQ {
		goto S
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hR
	if hR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	c4 = 0
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[74])))
	bn = Fn11937(m, tX, c4, c4, c4, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if bn == 0 {
		e = z
		d = b
		f = 16
		goto a
	}
	hS = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[52])))
	tZ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[74])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, bn)
	a = m.M
	if !(0 <= t0) {
		s = 16
		t = bn
		u = c4
		v = 0
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hT {
		goto T
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hU
	if hU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
T:
	c5 = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[75])))
	bo = Fn11937(m, t2, c5, c5, c5, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	if bo == 0 {
		e = z
		d = b
		f = 17
		goto a
	}
	hV = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[52])))
	t4 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[75])))
	t5 = m.Env.PyDict_SetItem(m, t3, t4, bo)
	a = m.M
	if !(0 <= t5) {
		s = 17
		t = bo
		u = c5
		v = 0
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hW {
		goto U
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hX
	if hX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
U:
	c6 = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[76])))
	bp = Fn11937(m, t7, c6, c6, c6, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	if bp == 0 {
		e = z
		d = b
		f = 18
		goto a
	}
	hY = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[52])))
	t9 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[76])))
	ua = m.Env.PyDict_SetItem(m, t8, t9, bp)
	a = m.M
	if !(0 <= ua) {
		s = 18
		t = bp
		u = c6
		v = 0
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hZ {
		goto V
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h0
	if h0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	c7 = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[77])))
	bq = Fn11937(m, uc, c7, c7, c7, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	if bq == 0 {
		e = z
		d = b
		f = 19
		goto a
	}
	h1 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[52])))
	ue = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[77])))
	uf = m.Env.PyDict_SetItem(m, ud, ue, bq)
	a = m.M
	if !(0 <= uf) {
		s = 19
		t = bq
		u = c7
		v = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h2 {
		goto W
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h3
	if h3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
W:
	c8 = 0
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[78])))
	br = Fn11937(m, uh, c8, c8, c8, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	if br == 0 {
		e = z
		d = b
		f = 20
		goto a
	}
	h4 = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[52])))
	uj = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[78])))
	uk = m.Env.PyDict_SetItem(m, ui, uj, br)
	a = m.M
	if !(0 <= uk) {
		s = 20
		t = br
		u = c8
		v = 0
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h5 {
		goto X
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h6
	if h6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
X:
	h7 = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ul
	fn = 0
	um = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[77])))
	aq = Fn11937(m, um, b+64, 1, fn, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	if aq == 0 {
		e = 1
		d = b
		f = 21
		goto a
	}
	h8 = 21
	un = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[79])))
	bX = Fn11938(m, aq, h9)
	a = m.M
	if bX == 0 {
		ba = h8
		bb = aq
		bc = fn
		goto k
	}
	ia = 0
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[52])))
	uq = m.Env.PyDict_SetItem(m, up, h9, bX)
	a = m.M
	if ia <= uq {
		goto dd
	}
	s = h8
	t = aq
	u = bX
	v = ia
	goto c
k:
	s = ba
	t = bb
	u = bc
	v = 0
	goto c
dd:
	ib = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ib {
		goto Y
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ic
	if ic != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Y:
	id = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < id {
		goto Z
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ie
	if ie != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	fo = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[81])))
	ig = 1
	ut = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[82])))
	ar = Fn11937(m, us, b+64, ig, ut, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	if ar == 0 {
		e = 1
		d = b
		f = 23
		goto a
	}
	ih = 23
	uu = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[80])))
	bY = Fn11938(m, ar, ii)
	a = m.M
	if bY == 0 {
		V = ih
		W = ar
		goto g
	}
	ij = 0
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[52])))
	ux = m.Env.PyDict_SetItem(m, uw, ii, bY)
	a = m.M
	if ux < ij {
		s = ih
		t = ar
		u = bY
		v = ij
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ik {
		goto aa
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = il
	if il != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aa:
	im = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < im {
		goto ab
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = in
	if in != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	fp = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uy
	uz = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[81])))
	io = 1
	uA = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[82])))
	as = Fn11937(m, uz, b+64, io, uA, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	if as != 0 {
		goto de
	}
	e = 1
	d = b
	f = 24
	goto a
g:
	r5 = 0
	s = V
	t = W
	u = r5
	v = r5
	goto c
de:
	ip = 24
	uB = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[83])))
	bZ = Fn11938(m, as, iq)
	a = m.M
	if bZ == 0 {
		V = ip
		W = as
		goto g
	}
	ir = 0
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[52])))
	uE = m.Env.PyDict_SetItem(m, uD, iq, bZ)
	a = m.M
	if uE < ir {
		s = ip
		t = as
		u = bZ
		v = ir
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < is {
		goto ac
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = it
	if it != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ac:
	iu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iu {
		goto ad
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iv
	if iv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fq = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[81])))
	iw = 1
	uH = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[82])))
	at = Fn11937(m, uG, b+64, iw, uH, iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	if at == 0 {
		e = 1
		d = b
		f = 25
		goto a
	}
	ix = 25
	uI = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[84])))
	b0 = Fn11938(m, at, iy)
	a = m.M
	if b0 == 0 {
		V = ix
		W = at
		goto g
	}
	iz = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[52])))
	uL = m.Env.PyDict_SetItem(m, uK, iy, b0)
	a = m.M
	if uL < iz {
		s = ix
		t = at
		u = b0
		v = iz
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iA {
		goto ae
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iB
	if iB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ae:
	iC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iC {
		goto af
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iD
	if iD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
af:
	fr = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uM
	uN = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[81])))
	iE = 1
	uO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[82])))
	au = Fn11937(m, uN, b+64, iE, uO, iE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	if au == 0 {
		e = 1
		d = b
		f = 26
		goto a
	}
	iF = 26
	uP = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[85])))
	b1 = Fn11938(m, au, iG)
	a = m.M
	if b1 == 0 {
		V = iF
		W = au
		goto g
	}
	iH = 0
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[52])))
	uS = m.Env.PyDict_SetItem(m, uR, iG, b1)
	a = m.M
	if uS < iH {
		s = iF
		t = au
		u = b1
		v = iH
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iI {
		goto ag
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iJ
	if iJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ag:
	iK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iK {
		goto ah
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iL
	if iL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	fs = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[81])))
	iM = 1
	uV = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[82])))
	av = Fn11937(m, uU, b+64, iM, uV, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	if av == 0 {
		e = 1
		d = b
		f = 27
		goto a
	}
	iN = 27
	uW = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[86])))
	b2 = Fn11938(m, av, iO)
	a = m.M
	if b2 == 0 {
		V = iN
		W = av
		goto g
	}
	iP = 0
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[52])))
	uZ = m.Env.PyDict_SetItem(m, uY, iO, b2)
	a = m.M
	if uZ < iP {
		s = iN
		t = av
		u = b2
		v = iP
		goto c
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iQ {
		goto ai
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iR
	if iR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ai:
	iS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iS {
		goto aj
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iT
	if iT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	ft = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u0
	u1 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[81])))
	iU = 1
	u2 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[82])))
	aw = Fn11937(m, u1, b+64, iU, u2, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	if aw == 0 {
		e = 1
		d = b
		f = 28
		goto a
	}
	iV = 28
	u3 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[87])))
	b3 = Fn11938(m, aw, iW)
	a = m.M
	if b3 == 0 {
		V = iV
		W = aw
		goto g
	}
	iX = 0
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[52])))
	u6 = m.Env.PyDict_SetItem(m, u5, iW, b3)
	a = m.M
	if u6 < iX {
		s = iV
		t = aw
		u = b3
		v = iX
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iY {
		goto ak
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iZ
	if iZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ak:
	i0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i0 {
		goto al
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i1
	if i1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	fu = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u7
	u8 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[81])))
	i2 = 1
	u9 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[82])))
	ax = Fn11937(m, u8, b+64, i2, u9, i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if ax == 0 {
		e = 1
		d = b
		f = 29
		goto a
	}
	i3 = 29
	va = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[88])))
	b4 = Fn11938(m, ax, i4)
	a = m.M
	if b4 == 0 {
		V = i3
		W = ax
		goto g
	}
	i5 = 0
	vb = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[52])))
	vd = m.Env.PyDict_SetItem(m, vc, i4, b4)
	a = m.M
	if vd < i5 {
		s = i3
		t = ax
		u = b4
		v = i5
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto am
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i7
	if i7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
am:
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i8 {
		goto an
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i9
	if i9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
an:
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[75])))
	ay = Fn11939(m, vf)
	a = m.M
	if ay == 0 {
		goto ao
	}
	vg = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[89])))
	vh = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if jb == 0 {
		goto df
	}
	vi = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, ay, ja)
	a = m.M
	b5 = vi
dg:
	if b5 != 0 {
		goto dh
	}
	gi = 34
	gj = 0
	gk = ay
ap:
	pm = 0
	cM = gi
	cN = pm
	cO = gj
	cP = pm
	cQ = gk
	goto s
ao:
	e = 1
	d = b
	f = 34
	goto a
df:
	vj = m.Env.PyObject_GetAttr(m, ay, ja)
	a = m.M
	b5 = vj
	goto dg
aq:
	s = r2
	t = r3
	u = 0
	v = r4
	goto c
ar:
	r1 = 0
	N = rX
	O = rY
	P = r1
	Q = r1
	R = rZ
	S = r0
	goto j
d:
	rX = w
	rY = x
	rZ = 0
	r0 = y
	goto ar
as:
	s = 409
	t = rV
	u = rW
	v = 0
	goto c
at:
	s = 410
	t = rT
	u = rU
	v = 0
	goto c
au:
	s = 411
	t = rR
	u = rS
	v = 0
	goto c
n:
	rQ = 0
	cH = d8
	cI = d9
	cJ = rQ
	cK = rQ
	cL = ea
	goto l
av:
	e = 1
	d = b
	f = 698
	goto a
aw:
	gz = 0
	N = 730
	O = a3
	P = gz
	Q = gz
	R = gz
	S = rP
	goto j
di:
	pn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < pn {
		goto ax
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = po
	if po != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ax:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 != 0 {
		goto dj
	}
	e = 1
	d = b
	f = 796
	goto a
dh:
	jc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jc {
		goto ay
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jd
	if jd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = je
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vl
	az = Fn11940(m, b5, b+68, -2147483647, je)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jf {
		goto az
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jg
	if jg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
az:
	if az == 0 {
		goto ao
	}
	vm = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[90])))
	vn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(vn)+72))
	if ji == 0 {
		goto dk
	}
	vo = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, az, jh)
	a = m.M
	bs = vo
dl:
	if bs != 0 {
		goto dm
	}
	V = 34
	W = az
	goto g
dk:
	vp = m.Env.PyObject_GetAttr(m, az, jh)
	a = m.M
	bs = vp
	goto dl
dm:
	jj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jj {
		goto aA
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jk
	if jk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	jl = 0
	jm = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[52])))
	vr = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[91])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, bs)
	a = m.M
	if !(jl <= vs) {
		bd = z
		be = b
		bf = 34
		bg = jl
		bh = 0
		bi = bs
		goto m
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jn {
		goto aB
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jo
	if jo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aB:
	c9 = m.G1
	jp = 0
	vt = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[92])))
	vu = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[93])))
	vv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[52])))
	vw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[94])))
	aA = Fn11941(m, c9+868576, jp, vt, jp, vu, vv, vw)
	a = m.M
	if aA == 0 {
		e = 1
		d = b
		f = 37
		goto a
	}
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	vy = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fv
	jq = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jq {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = jq + 1
dn:
	jr = 0
	js = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[52])))
	vA = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[92])))
	vB = m.Env.PyDict_SetItem(m, vz, vA, aA)
	a = m.M
	if !(jr <= vB) {
		bd = z
		be = b
		bf = 37
		bg = jr
		bh = 0
		bi = aA
		goto m
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jt {
		goto aC
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ju
	if ju != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	da = m.G1
	jv = 0
	vC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[96])))
	vD = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[93])))
	vE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[52])))
	vF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[97])))
	aB = Fn11941(m, da+868592, jv, vC, jv, vD, vE, vF)
	a = m.M
	if aB == 0 {
		e = 1
		d = b
		f = 44
		goto a
	}
	vG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	vH = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = fw
	jw = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < jw {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = jw + 1
do:
	fx = 0
	jx = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[52])))
	vJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[96])))
	vK = m.Env.PyDict_SetItem(m, vI, vJ, aB)
	a = m.M
	if !(fx <= vK) {
		bd = z
		be = b
		bf = 44
		bg = fx
		bh = 0
		bi = aB
		goto m
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jy {
		goto aD
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jz
	if jz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[86])))
	aC = Fn11939(m, vM)
	a = m.M
	if aC == 0 {
		e = 1
		d = b
		f = 56
		goto a
	}
	vN = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[98])))
	vO = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if jB == 0 {
		goto dp
	}
	vP = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, aC, jA)
	a = m.M
	bt = vP
dq:
	if bt != 0 {
		goto dr
	}
	bd = z
	be = b
	bf = 56
	bg = fx
	bh = 0
	bi = aC
	goto m
dp:
	vQ = m.Env.PyObject_GetAttr(m, aC, jA)
	a = m.M
	bt = vQ
	goto dq
dr:
	jC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jC {
		goto aE
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jD
	if jD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	jE = 56
	fy = 0
	C = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if C == fy {
		r2 = jE
		r3 = bt
		r4 = fy
		goto aq
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jF {
		goto aF
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jG
	if jG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aF:
	jH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jH {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = jH + 1
ds:
	g = Fn11942(m, C)
	a = m.M
	if g != 0 {
		goto dt
	}
	jL = jE
	jM = C
	jN = 0
	jO = fy
du:
	jP = 0
	i = jL
	h = jM
	j = jP
	k = jN
	l = jO
	n = jP
	o = C
	goto b
dv:
	if g == C {
		goto aG
	}
	jQ = 0
	vT = m.G1
	vU = m.Env.PyDict_SetItemString(m, c, vT+106098, C)
	a = m.M
	if jQ <= vU {
		goto aG
	}
	i = db
	h = p
	j = c
	k = g
	l = jQ
	n = 0
	o = C
	goto b
dt:
	jI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jI {
		goto aH
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jJ
	if jJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	p = Fn11943(m, g)
	a = m.M
	if p == 0 {
		rX = 56
		rY = g
		rZ = C
		r0 = 0
		goto ar
	}
	db = 56
	fz = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[99])))
	vR = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[93])))
	vS = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[100])))
	c = Fn11944(m, p, g, jK, jK, vR, vS)
	a = m.M
	if c != 0 {
		goto dv
	}
	jL = db
	jM = p
	jN = g
	jO = 0
	goto du
aG:
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		goto aI
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	jT = 0
	q = m.Env.PyList_New(m, jT)
	a = m.M
	if q == 0 {
		jU = 0
		i = db
		h = p
		j = c
		k = g
		l = jT
		n = jU
		o = jU
		goto b
	}
	vV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vW = m.G9
	vX = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[101])))
	if vV != vW {
		goto dw
	}
	vY = m.G31
	vZ = m.Env.PyDict_SetItem(m, c, jV, vY)
	a = m.M
	jW = vZ
dx:
	fA = 0
	if fA <= jW {
		goto dy
	}
	i = 82
	h = p
	j = c
	k = g
	l = fA
	n = 0
	o = q
	goto b
dw:
	v0 = m.G31
	v1 = m.Env.PyObject_SetItem(m, c, jV, v0)
	a = m.M
	jW = v1
	goto dx
dy:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		i = 84
		h = p
		j = c
		k = g
		l = fA
		n = 0
		o = q
		goto b
	}
	jX = 0
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[102])))
	v4 = m.G5
	v5 = m.Env.PyDict_SetItem(m, D, v3, v4)
	a = m.M
	if !(jX <= v5) {
		i = 84
		h = p
		j = c
		k = g
		l = jX
		n = D
		o = q
		goto b
	}
	jY = 0
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[103])))
	v8 = m.G5
	v9 = m.Env.PyDict_SetItem(m, D, v7, v8)
	a = m.M
	if !(jY <= v9) {
		i = 84
		h = p
		j = c
		k = g
		l = jY
		n = D
		o = q
		goto b
	}
	jZ = 0
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[104])))
	wc = m.G5
	wd = m.Env.PyDict_SetItem(m, D, wb, wc)
	a = m.M
	if !(jZ <= wd) {
		i = 84
		h = p
		j = c
		k = g
		l = jZ
		n = D
		o = q
		goto b
	}
	j0 = 0
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[105])))
	wg = m.G30
	wh = m.Env.PyDict_SetItem(m, D, wf, wg)
	a = m.M
	if !(j0 <= wh) {
		i = 84
		h = p
		j = c
		k = g
		l = j0
		n = D
		o = q
		goto b
	}
	fB = 0
	dc = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[106])))
	wj = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[93])))
	wk = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[52])))
	wl = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[107])))
	T = Fn11941(m, dc+868608, fB, wi, fB, wj, wk, wl)
	a = m.M
	if T == 0 {
		i = 84
		h = p
		j = c
		k = g
		l = fB
		n = D
		o = q
		goto b
	}
	wm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	wn = m.Env.PyList_Append(m, q, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = D
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dd + 1
	if dd == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	wo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wp = m.G9
	wq = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[108])))
	if wo != wp {
		goto dz
	}
	wr = m.Env.PyDict_SetItem(m, c, j1, T)
	a = m.M
	j2 = wr
dA:
	j3 = 0
	if j3 <= j2 {
		goto dB
	}
	i = 84
	h = p
	j = c
	k = g
	l = T
	n = j3
	o = q
	goto b
dz:
	ws = m.Env.PyObject_SetItem(m, c, j1, T)
	a = m.M
	j2 = ws
	goto dA
dB:
	j4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j4 {
		goto aJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j5
	if j5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fC = 0
	de = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[109])))
	wu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[93])))
	wv = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[52])))
	ww = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[110])))
	X = Fn11941(m, de+868624, fC, wt, fC, wu, wv, ww)
	a = m.M
	if X == 0 {
		i = 124
		h = p
		j = c
		k = g
		l = fC
		n = 0
		o = q
		goto b
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	wy = m.Env.PyList_Append(m, q, X)
	a = m.M
	wz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wA = m.G9
	wB = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[111])))
	if wz != wA {
		goto dC
	}
	wC = m.Env.PyDict_SetItem(m, c, j6, X)
	a = m.M
	j7 = wC
dD:
	j8 = 0
	if j8 <= j7 {
		goto dE
	}
	i = 124
	h = p
	j = c
	k = g
	l = X
	n = j8
	o = q
	goto b
dC:
	wD = m.Env.PyObject_SetItem(m, c, j6, X)
	a = m.M
	j7 = wD
	goto dD
dE:
	j9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j9 {
		goto aK
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ka
	if ka != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	kb = 0
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[79])))
	b6 = Fn11939(m, wF)
	a = m.M
	if b6 == 0 {
		i = 135
		h = p
		j = c
		k = g
		l = 0
		n = kb
		o = q
		goto b
	}
	bu = Fn11945(m, b6)
	a = m.M
	if bu == 0 {
		i = 135
		h = p
		j = c
		k = g
		l = b6
		n = kb
		o = q
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kc {
		goto aL
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kd
	if kd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aL:
	wG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wH = m.G9
	wI = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[112])))
	if wG != wH {
		goto dF
	}
	wJ = m.Env.PyDict_SetItem(m, c, ke, bu)
	a = m.M
	kf = wJ
dG:
	kg = 0
	if kg <= kf {
		goto dH
	}
	i = 135
	h = p
	j = c
	k = g
	l = kg
	n = bu
	o = q
	goto b
dF:
	wK = m.Env.PyObject_SetItem(m, c, ke, bu)
	a = m.M
	kf = wK
	goto dG
dH:
	kh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kh {
		goto aM
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ki
	if ki != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aM:
	fD = 0
	df = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[113])))
	wM = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[93])))
	wN = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[52])))
	wO = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[114])))
	aD = Fn11941(m, df+868640, fD, wL, fD, wM, wN, wO)
	a = m.M
	if aD == 0 {
		i = 137
		h = p
		j = c
		k = g
		l = fD
		n = 0
		o = q
		goto b
	}
	wP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wR = m.G9
	wS = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[115])))
	if wQ != wR {
		goto dI
	}
	wT = m.Env.PyDict_SetItem(m, c, kj, aD)
	a = m.M
	kk = wT
dJ:
	kl = 0
	if kl <= kk {
		goto dK
	}
	i = 137
	h = p
	j = c
	k = g
	l = kl
	n = aD
	o = q
	goto b
dI:
	wU = m.Env.PyObject_SetItem(m, c, kj, aD)
	a = m.M
	kk = wU
	goto dJ
dK:
	km = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < km {
		goto aN
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kn
	if kn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aN:
	fE = 0
	dg = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[116])))
	wW = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[93])))
	wX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[52])))
	wY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[117])))
	aE = Fn11941(m, dg+868656, fE, wV, fE, wW, wX, wY)
	a = m.M
	if aE == 0 {
		i = 140
		h = p
		j = c
		k = g
		l = fE
		n = 0
		o = q
		goto b
	}
	wZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w1 = m.G9
	w2 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[118])))
	if w0 != w1 {
		goto dL
	}
	w3 = m.Env.PyDict_SetItem(m, c, ko, aE)
	a = m.M
	kp = w3
dM:
	kq = 0
	if kq <= kp {
		goto dN
	}
	i = 140
	h = p
	j = c
	k = g
	l = kq
	n = aE
	o = q
	goto b
dL:
	w4 = m.Env.PyObject_SetItem(m, c, ko, aE)
	a = m.M
	kp = w4
	goto dM
dN:
	kr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kr {
		goto aO
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ks
	if ks != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aO:
	fF = 0
	dh = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[119])))
	w6 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[93])))
	w7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
	w8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[120])))
	aF = Fn11941(m, dh+868672, fF, w5, fF, w6, w7, w8)
	a = m.M
	if aF == 0 {
		i = 143
		h = p
		j = c
		k = g
		l = fF
		n = 0
		o = q
		goto b
	}
	w9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	xa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xb = m.G9
	xc = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[121])))
	if xa != xb {
		goto dO
	}
	xd = m.Env.PyDict_SetItem(m, c, kt, aF)
	a = m.M
	ku = xd
dP:
	kv = 0
	if kv <= ku {
		goto dQ
	}
	i = 143
	h = p
	j = c
	k = g
	l = kv
	n = aF
	o = q
	goto b
dO:
	xe = m.Env.PyObject_SetItem(m, c, kt, aF)
	a = m.M
	ku = xe
	goto dP
dQ:
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kw {
		goto aP
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kx
	if kx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	fG = 0
	di = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[122])))
	xg = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[93])))
	xh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[52])))
	xi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[123])))
	aG = Fn11941(m, di+868688, fG, xf, fG, xg, xh, xi)
	a = m.M
	if aG == 0 {
		i = 146
		h = p
		j = c
		k = g
		l = fG
		n = 0
		o = q
		goto b
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xl = m.G9
	xm = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[124])))
	if xk != xl {
		goto dR
	}
	xn = m.Env.PyDict_SetItem(m, c, ky, aG)
	a = m.M
	kz = xn
dS:
	kA = 0
	if kA <= kz {
		goto dT
	}
	i = 146
	h = p
	j = c
	k = g
	l = kA
	n = aG
	o = q
	goto b
dR:
	xo = m.Env.PyObject_SetItem(m, c, ky, aG)
	a = m.M
	kz = xo
	goto dS
dT:
	kB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kB {
		goto aQ
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kC
	if kC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aQ:
	fH = 0
	dj = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[125])))
	xq = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[93])))
	xr = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[52])))
	xs = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[126])))
	aH = Fn11941(m, dj+868704, fH, xp, fH, xq, xr, xs)
	a = m.M
	if aH == 0 {
		i = 149
		h = p
		j = c
		k = g
		l = fH
		n = 0
		o = q
		goto b
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	xu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xv = m.G9
	xw = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[127])))
	if xu != xv {
		goto dU
	}
	xx = m.Env.PyDict_SetItem(m, c, kD, aH)
	a = m.M
	kE = xx
dV:
	kF = 0
	if kF <= kE {
		goto dW
	}
	i = 149
	h = p
	j = c
	k = g
	l = kF
	n = aH
	o = q
	goto b
dU:
	xy = m.Env.PyObject_SetItem(m, c, kD, aH)
	a = m.M
	kE = xy
	goto dV
dW:
	kG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kG {
		goto aR
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kH
	if kH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aR:
	fI = 0
	dk = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[128])))
	xA = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[93])))
	xB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[52])))
	xC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[129])))
	aI = Fn11941(m, dk+868720, fI, xz, fI, xA, xB, xC)
	a = m.M
	if aI == 0 {
		i = 152
		h = p
		j = c
		k = g
		l = fI
		n = 0
		o = q
		goto b
	}
	xD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xF = m.G9
	xG = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[130])))
	if xE != xF {
		goto dX
	}
	xH = m.Env.PyDict_SetItem(m, c, kI, aI)
	a = m.M
	kJ = xH
dY:
	kK = 0
	if kK <= kJ {
		goto dZ
	}
	i = 152
	h = p
	j = c
	k = g
	l = kK
	n = aI
	o = q
	goto b
dX:
	xI = m.Env.PyObject_SetItem(m, c, kI, aI)
	a = m.M
	kJ = xI
	goto dY
dZ:
	kL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kL {
		goto aS
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kM
	if kM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aS:
	fJ = 0
	dl = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[131])))
	xK = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[93])))
	xL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[52])))
	xM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[132])))
	aJ = Fn11941(m, dl+868736, fJ, xJ, fJ, xK, xL, xM)
	a = m.M
	if aJ == 0 {
		i = 155
		h = p
		j = c
		k = g
		l = fJ
		n = 0
		o = q
		goto b
	}
	xN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	xO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xP = m.G9
	xQ = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[133])))
	if xO != xP {
		goto d0
	}
	xR = m.Env.PyDict_SetItem(m, c, kN, aJ)
	a = m.M
	kO = xR
d1:
	kP = 0
	if kP <= kO {
		goto d2
	}
	i = 155
	h = p
	j = c
	k = g
	l = kP
	n = aJ
	o = q
	goto b
d0:
	xS = m.Env.PyObject_SetItem(m, c, kN, aJ)
	a = m.M
	kO = xS
	goto d1
d2:
	kQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kQ {
		goto aT
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kR
	if kR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aT:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		kS = 0
		i = 158
		h = p
		j = c
		k = g
		l = kS
		n = kS
		o = q
		goto b
	}
	kT = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[134])))
	xV = m.G5
	xW = m.Env.PyDict_SetItem(m, Y, xU, xV)
	a = m.M
	if !(kT <= xW) {
		i = 158
		h = p
		j = c
		k = g
		l = kT
		n = Y
		o = q
		goto b
	}
	fK = 0
	dm = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[135])))
	xY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[93])))
	xZ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[52])))
	x0 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[136])))
	Z = Fn11941(m, dm+868752, fK, xX, fK, xY, xZ, x0)
	a = m.M
	if Z == 0 {
		i = 158
		h = p
		j = c
		k = g
		l = fK
		n = Y
		o = q
		goto b
	}
	x1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = Y
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn + 1
	if dn == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x3 = m.G9
	x4 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[137])))
	if x2 != x3 {
		goto d3
	}
	x5 = m.Env.PyDict_SetItem(m, c, kU, Z)
	a = m.M
	kV = x5
d4:
	kW = 0
	if kW <= kV {
		goto d5
	}
	i = 158
	h = p
	j = c
	k = g
	l = Z
	n = kW
	o = q
	goto b
d3:
	x6 = m.Env.PyObject_SetItem(m, c, kU, Z)
	a = m.M
	kV = x6
	goto d4
d5:
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kX {
		goto aU
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kY
	if kY != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aU:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		kZ = 0
		i = 181
		h = p
		j = c
		k = g
		l = kZ
		n = kZ
		o = q
		goto b
	}
	k0 = 0
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[134])))
	x9 = m.G5
	ya = m.Env.PyDict_SetItem(m, I, x8, x9)
	a = m.M
	if !(k0 <= ya) {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = k0
		o = q
		goto b
	}
	k1 = 0
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[138])))
	yd = m.G5
	ye = m.Env.PyDict_SetItem(m, I, yc, yd)
	a = m.M
	if !(k1 <= ye) {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = k1
		o = q
		goto b
	}
	fL = 0
	do = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[139])))
	yg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[93])))
	yh = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[52])))
	yi = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[140])))
	aa = Fn11941(m, do+868768, fL, yf, fL, yg, yh, yi)
	a = m.M
	if aa == 0 {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = fL
		o = q
		goto b
	}
	yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dp + 1
	if dp == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	yk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yl = m.G9
	ym = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[141])))
	if yk != yl {
		goto d6
	}
	yn = m.Env.PyDict_SetItem(m, c, k2, aa)
	a = m.M
	k3 = yn
d7:
	k4 = 0
	if k4 <= k3 {
		goto d8
	}
	i = 181
	h = p
	j = c
	k = g
	l = k4
	n = aa
	o = q
	goto b
d6:
	yo = m.Env.PyObject_SetItem(m, c, k2, aa)
	a = m.M
	k3 = yo
	goto d7
d8:
	k5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k5 {
		goto aV
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k6
	if k6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	fM = 0
	dq = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[142])))
	yq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[93])))
	yr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[52])))
	ys = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[143])))
	ab = Fn11941(m, dq+868784, fM, yp, fM, yq, yr, ys)
	a = m.M
	if ab == 0 {
		i = 192
		h = p
		j = c
		k = g
		l = fM
		n = 0
		o = q
		goto b
	}
	yt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	yu = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = fN
	k7 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < k7 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = k7 + 1
d9:
	yv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yw = m.G9
	yx = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[144])))
	if yv != yw {
		goto ea
	}
	yy = m.Env.PyDict_SetItem(m, c, k8, ab)
	a = m.M
	k9 = yy
eb:
	la = 0
	if la <= k9 {
		goto ec
	}
	i = 192
	h = p
	j = c
	k = g
	l = la
	n = ab
	o = q
	goto b
ea:
	yz = m.Env.PyObject_SetItem(m, c, k8, ab)
	a = m.M
	k9 = yz
	goto eb
ec:
	lb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lb {
		goto aW
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lc
	if lc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aW:
	fO = 0
	dr = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[145])))
	yB = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[93])))
	yC = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[52])))
	yD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[146])))
	aK = Fn11941(m, dr+868800, fO, yA, fO, yB, yC, yD)
	a = m.M
	if aK == 0 {
		i = 234
		h = p
		j = c
		k = g
		l = fO
		n = 0
		o = q
		goto b
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yG = m.G9
	yH = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[147])))
	if yF != yG {
		goto ed
	}
	yI = m.Env.PyDict_SetItem(m, c, ld, aK)
	a = m.M
	le = yI
ee:
	lf = 0
	if lf <= le {
		goto ef
	}
	i = 234
	h = p
	j = c
	k = g
	l = lf
	n = aK
	o = q
	goto b
ed:
	yJ = m.Env.PyObject_SetItem(m, c, ld, aK)
	a = m.M
	le = yJ
	goto ee
ef:
	lg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lg {
		goto aX
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lh
	if lh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aX:
	fP = 0
	ds = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[148])))
	yL = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[93])))
	yM = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[52])))
	yN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[149])))
	aL = Fn11941(m, ds+868816, fP, yK, fP, yL, yM, yN)
	a = m.M
	if aL == 0 {
		i = 242
		h = p
		j = c
		k = g
		l = fP
		n = 0
		o = q
		goto b
	}
	yO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yQ = m.G9
	yR = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[150])))
	if yP != yQ {
		goto eg
	}
	yS = m.Env.PyDict_SetItem(m, c, li, aL)
	a = m.M
	lj = yS
eh:
	lk = 0
	if lk <= lj {
		goto ei
	}
	i = 242
	h = p
	j = c
	k = g
	l = lk
	n = aL
	o = q
	goto b
eg:
	yT = m.Env.PyObject_SetItem(m, c, li, aL)
	a = m.M
	lj = yT
	goto eh
ei:
	ll = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ll {
		goto aY
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lm
	if lm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	fQ = 0
	dt = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[151])))
	yV = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[93])))
	yW = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[52])))
	yX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[152])))
	aM = Fn11941(m, dt+868832, fQ, yU, fQ, yV, yW, yX)
	a = m.M
	if aM == 0 {
		i = 256
		h = p
		j = c
		k = g
		l = fQ
		n = 0
		o = q
		goto b
	}
	yY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y0 = m.G9
	y1 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[153])))
	if yZ != y0 {
		goto ej
	}
	y2 = m.Env.PyDict_SetItem(m, c, ln, aM)
	a = m.M
	lo = y2
ek:
	lp = 0
	if lp <= lo {
		goto el
	}
	i = 256
	h = p
	j = c
	k = g
	l = lp
	n = aM
	o = q
	goto b
ej:
	y3 = m.Env.PyObject_SetItem(m, c, ln, aM)
	a = m.M
	lo = y3
	goto ek
el:
	lq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lq {
		goto aZ
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lr
	if lr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aZ:
	fR = 0
	du = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[154])))
	y5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[93])))
	y6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[52])))
	y7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[155])))
	ac = Fn11941(m, du+868848, fR, y4, fR, y5, y6, y7)
	a = m.M
	if ac == 0 {
		i = 275
		h = p
		j = c
		k = g
		l = fR
		n = 0
		o = q
		goto b
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	y9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = fS
	ls = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < ls {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = ls + 1
em:
	za = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zb = m.G9
	zc = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[156])))
	if za != zb {
		goto en
	}
	zd = m.Env.PyDict_SetItem(m, c, lt, ac)
	a = m.M
	lu = zd
eo:
	lv = 0
	if lv <= lu {
		goto ep
	}
	i = 275
	h = p
	j = c
	k = g
	l = lv
	n = ac
	o = q
	goto b
en:
	ze = m.Env.PyObject_SetItem(m, c, lt, ac)
	a = m.M
	lu = ze
	goto eo
ep:
	lw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lw {
		goto a0
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lx
	if lx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a0:
	fT = 0
	dv = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[157])))
	zg = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[93])))
	zh = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[52])))
	zi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[158])))
	ad = Fn11941(m, dv+868864, fT, zf, fT, zg, zh, zi)
	a = m.M
	if ad == 0 {
		i = 292
		h = p
		j = c
		k = g
		l = fT
		n = 0
		o = q
		goto b
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zk = m.Env.PyList_Append(m, q, ad)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zm = m.G9
	zn = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[159])))
	if zl != zm {
		goto eq
	}
	zo = m.Env.PyDict_SetItem(m, c, ly, ad)
	a = m.M
	lz = zo
er:
	lA = 0
	if lA <= lz {
		goto es
	}
	i = 292
	h = p
	j = c
	k = g
	l = lA
	n = ad
	o = q
	goto b
eq:
	zp = m.Env.PyObject_SetItem(m, c, ly, ad)
	a = m.M
	lz = zp
	goto er
es:
	lB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lB {
		goto a1
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lC
	if lC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a1:
	fU = 0
	dw = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[160])))
	zr = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[93])))
	zs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[52])))
	zt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[161])))
	aN = Fn11941(m, dw+868880, fU, zq, fU, zr, zs, zt)
	a = m.M
	if aN == 0 {
		i = 368
		h = p
		j = c
		k = g
		l = fU
		n = 0
		o = q
		goto b
	}
	zu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	zv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zw = m.G9
	zx = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[162])))
	if zv != zw {
		goto et
	}
	zy = m.Env.PyDict_SetItem(m, c, lD, aN)
	a = m.M
	lE = zy
eu:
	lF = 0
	if lF <= lE {
		goto ev
	}
	i = 368
	h = p
	j = c
	k = g
	l = lF
	n = aN
	o = q
	goto b
et:
	zz = m.Env.PyObject_SetItem(m, c, lD, aN)
	a = m.M
	lE = zz
	goto eu
ev:
	lG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lG {
		goto a2
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lH
	if lH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[99])))
	aO = Fn11946(m, p, zB, g, c)
	a = m.M
	if aO == 0 {
		lI = 0
		i = db
		h = p
		j = c
		k = g
		l = lI
		n = lI
		o = q
		goto b
	}
	zC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	Fn11947(m, q, aO)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lJ {
		goto a3
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lK
	if lK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	lL = 0
	lM = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[52])))
	zE = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[99])))
	zF = m.Env.PyDict_SetItem(m, zD, zE, aO)
	a = m.M
	if !(lL <= zF) {
		i = db
		h = p
		j = c
		k = g
		l = lL
		n = aO
		o = 0
		goto b
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lN {
		goto a4
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lO
	if lO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a4:
	lP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lP {
		goto a5
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lQ
	if lQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	lR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lR {
		goto a6
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lS
	if lS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	lT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lT {
		goto a7
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lU
	if lU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a7:
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[99])))
	b7 = Fn11939(m, zH)
	a = m.M
	if b7 == 0 {
		e = 1
		d = b
		f = 386
		goto a
	}
	lV = 0
	lW = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[52])))
	zJ = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[163])))
	zK = m.Env.PyDict_SetItem(m, zI, zJ, b7)
	a = m.M
	if !(lV <= zK) {
		w = 386
		x = b7
		y = lV
		goto d
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lX {
		goto a8
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lY
	if lY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a8:
	b8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11948(m, b8, b+60, b+56, b+52)
	a = m.M
	b9 = 0
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[164])))
	ca = Fn11937(m, zM, b9, b9, b9, b9)
	a = m.M
	if ca == b9 {
		goto a9
	}
	lZ = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[52])))
	zO = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[164])))
	zP = m.Env.PyDict_SetItem(m, zN, zO, ca)
	a = m.M
	if zP < 0 {
		goto a9
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < l1 {
		goto ba
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = l2
	if l2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ba:
	l3 = 0
	eC = 395
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[164])))
	aP = Fn11939(m, zR)
	a = m.M
	if aP != 0 {
		goto ew
	}
	cb = eC
	cc = l3
	cd = 0
p:
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11950(m, b8, z8, z9, Aa)
	a = m.M
	af = 0
	if cc == af {
		eT = cb
		eU = cd
		eV = af
		eW = af
		eX = af
		eY = af
		goto P
	}
	i = cb
	h = cc
	j = af
	k = cd
	l = af
	n = af
	o = af
	goto b
bb:
	eE = 0
	dx = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[165])))
	Af = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[93])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[52])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[166])))
	bv = Fn11941(m, dx+868896, eE, Ae, eE, Af, Ag, Ah)
	a = m.M
	if bv != 0 {
		goto ex
	}
	e = 1
	d = b
	f = 398
	goto a
ey:
	eD = *(*int32)(unsafe.Add(a, uint32(b8)+88))
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b8)+88)) = me
	if eD == me {
		goto z
	}
	mf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mf {
		goto z
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mg
	if mg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
z:
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11950(m, b8, Ab, Ac, Ad)
	a = m.M
	goto bb
a9:
	Fn11915(m, ca)
	a = m.M
	z5 = m.G3
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	z7 = Fn11949(m, b8, z6)
	a = m.M
	if z7 != 0 {
		goto ey
	}
	cb = 390
	cc = 0
	cd = b9
	goto p
ew:
	zS = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[99])))
	zT = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(zT)+72))
	if l5 == 0 {
		goto ez
	}
	zU = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, aP, l4)
	a = m.M
	ae = zU
eA:
	if ae == 0 {
		cb = eC
		cc = l3
		cd = aP
		goto p
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < l6 {
		goto bc
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = l7
	if l7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	l8 = 0
	l9 = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[52])))
	zX = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[99])))
	zY = m.Env.PyDict_SetItem(m, zW, zX, ae)
	a = m.M
	if l8 <= zY {
		goto eB
	}
	cb = eC
	cc = ae
	cd = l8
	goto p
ez:
	zV = m.Env.PyObject_GetAttr(m, aP, l4)
	a = m.M
	ae = zV
	goto eA
eB:
	ma = 0
	mb = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[52])))
	z0 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[167])))
	z1 = m.Env.PyDict_SetItem(m, zZ, z0, ae)
	a = m.M
	if !(ma <= z1) {
		cb = eC
		cc = ae
		cd = ma
		goto p
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mc {
		goto bd
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = md
	if md != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bd:
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11915(m, z2)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fV
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11915(m, z3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11915(m, z4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fV
	goto bb
ex:
	Ai = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	mh = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[52])))
	Ak = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[165])))
	Al = m.Env.PyDict_SetItem(m, Aj, Ak, bv)
	a = m.M
	if !(0 <= Al) {
		s = 398
		t = bv
		u = eE
		v = 0
		goto c
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mi {
		goto be
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mj
	if mj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
be:
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[71])))
	aQ = Fn11939(m, An)
	a = m.M
	if aQ == 0 {
		e = 1
		d = b
		f = 409
		goto a
	}
	Ao = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[86])))
	Ap = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(Ap)+72))
	if ml == 0 {
		goto eC
	}
	Aq = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, aQ, mk)
	a = m.M
	ag = Aq
eD:
	if ag == 0 {
		rV = aQ
		rW = eE
		goto as
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mm {
		goto bf
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mn
	if mn != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bf:
	As = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[168])))
	At = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(At)+72))
	if mp == 0 {
		goto eE
	}
	Au = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, ag, mo)
	a = m.M
	bw = Au
eF:
	if bw != 0 {
		goto eG
	}
	eF = 0
	N = 409
	O = ag
	P = eF
	Q = eF
	R = eF
	S = eF
	goto j
eC:
	Ar = m.Env.PyObject_GetAttr(m, aQ, mk)
	a = m.M
	ag = Ar
	goto eD
eE:
	Av = m.Env.PyObject_GetAttr(m, ag, mo)
	a = m.M
	bw = Av
	goto eF
eG:
	mq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mq {
		goto bg
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mr
	if mr != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bg:
	fW = 0
	ms = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[52])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[168])))
	Ay = m.Env.PyDict_SetItem(m, Aw, Ax, bw)
	a = m.M
	if Ay < fW {
		rV = bw
		rW = fW
		goto as
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mt {
		goto bh
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mu
	if mu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bh:
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[71])))
	aR = Fn11939(m, AA)
	a = m.M
	if aR == 0 {
		e = 1
		d = b
		f = 410
		goto a
	}
	AB = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[86])))
	AC = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(AC)+72))
	if mw == 0 {
		goto eH
	}
	AD = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, aR, mv)
	a = m.M
	ah = AD
eI:
	if ah == 0 {
		rT = aR
		rU = fW
		goto at
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mx {
		goto bi
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = my
	if my != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bi:
	AF = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[169])))
	AG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(AG)+72))
	if mA == 0 {
		goto eJ
	}
	AH = m.T0[mA].(func(*base.Module, int32, int32) int32)(m, ah, mz)
	a = m.M
	bx = AH
eK:
	if bx != 0 {
		goto eL
	}
	eG = 0
	N = 410
	O = ah
	P = eG
	Q = eG
	R = eG
	S = eG
	goto j
eH:
	AE = m.Env.PyObject_GetAttr(m, aR, mv)
	a = m.M
	ah = AE
	goto eI
eJ:
	AI = m.Env.PyObject_GetAttr(m, ah, mz)
	a = m.M
	bx = AI
	goto eK
eL:
	mB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mB {
		goto bj
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mC
	if mC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bj:
	fX = 0
	mD = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[52])))
	AK = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[169])))
	AL = m.Env.PyDict_SetItem(m, AJ, AK, bx)
	a = m.M
	if AL < fX {
		rT = bx
		rU = fX
		goto at
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mE {
		goto bk
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mF
	if mF != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bk:
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[71])))
	aS = Fn11939(m, AN)
	a = m.M
	if aS == 0 {
		e = 1
		d = b
		f = 411
		goto a
	}
	AO = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[86])))
	AP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(AP)+72))
	if mH == 0 {
		goto eM
	}
	AQ = m.T0[mH].(func(*base.Module, int32, int32) int32)(m, aS, mG)
	a = m.M
	ai = AQ
eN:
	if ai == 0 {
		rR = aS
		rS = fX
		goto au
	}
	mI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mI {
		goto bl
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mJ
	if mJ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bl:
	AS = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[170])))
	AT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(AT)+72))
	if mL == 0 {
		goto eO
	}
	AU = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, ai, mK)
	a = m.M
	by = AU
eP:
	if by != 0 {
		goto eQ
	}
	eH = 0
	N = 411
	O = ai
	P = eH
	Q = eH
	R = eH
	S = eH
	goto j
eM:
	AR = m.Env.PyObject_GetAttr(m, aS, mG)
	a = m.M
	ai = AR
	goto eN
eO:
	AV = m.Env.PyObject_GetAttr(m, ai, mK)
	a = m.M
	by = AV
	goto eP
eQ:
	mM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mM {
		goto bm
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mN
	if mN != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bm:
	mO = 0
	mP = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[52])))
	AX = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[170])))
	AY = m.Env.PyDict_SetItem(m, AW, AX, by)
	a = m.M
	if AY < mO {
		rR = by
		rS = mO
		goto au
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mQ {
		goto bn
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mR
	if mR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bn:
	fY = 0
	dy = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[171])))
	A0 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[93])))
	A1 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[52])))
	A2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[172])))
	G = Fn11941(m, dy+868912, 8, AZ, fY, A0, A1, A2)
	a = m.M
	if G == 0 {
		e = 1
		d = b
		f = 414
		goto a
	}
	A3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[173])))
	mS = 0
	mT = m.Env.PyObject_CallObject(m, A5, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = mT
	fZ = 414
	if mT == mS {
		ba = fZ
		bb = G
		bc = fY
		goto k
	}
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[170])))
	mU = Fn11939(m, A7)
	a = m.M
	if mU == 0 {
		ba = fZ
		bb = G
		bc = fY
		goto k
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(A8)+8)) = mU
	A9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = A9 + 7375
	mV = 0
	mW = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[52])))
	Bb = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[171])))
	Bc = m.Env.PyDict_SetItem(m, Ba, Bb, G)
	a = m.M
	if Bc < mV {
		ba = fZ
		bb = G
		bc = mV
		goto k
	}
	mX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mX {
		goto bo
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mY
	if mY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bo:
	f0 = 0
	dz = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[174])))
	Be = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[93])))
	Bf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[52])))
	Bg = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[175])))
	bz = Fn11941(m, dz+868928, f0, Bd, f0, Be, Bf, Bg)
	a = m.M
	if bz == 0 {
		e = 1
		d = b
		f = 444
		goto a
	}
	Bh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	mZ = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[52])))
	Bj = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[174])))
	Bk = m.Env.PyDict_SetItem(m, Bi, Bj, bz)
	a = m.M
	if !(0 <= Bk) {
		s = 444
		t = bz
		u = f0
		v = 0
		goto c
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m0 {
		goto bp
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = m1
	if m1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bp:
	m2 = 0
	dA = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[176])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[93])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[52])))
	Bo = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[177])))
	bA = Fn11941(m, dA+868944, 8, Bl, m2, Bm, Bn, Bo)
	a = m.M
	if bA == 0 {
		e = 1
		d = b
		f = 449
		goto a
	}
	Bp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	m3 = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[52])))
	Br = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[176])))
	Bs = m.Env.PyDict_SetItem(m, Bq, Br, bA)
	a = m.M
	if !(0 <= Bs) {
		s = 449
		t = bA
		u = m2
		v = 0
		goto c
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m4 {
		goto bq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = m5
	if m5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bq:
	m6 = 0
	dB = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[178])))
	Bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[93])))
	Bv = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[52])))
	Bw = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[179])))
	bB = Fn11941(m, dB+868960, 8, Bt, m6, Bu, Bv, Bw)
	a = m.M
	if bB == 0 {
		e = 1
		d = b
		f = 497
		goto a
	}
	Bx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	m7 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[52])))
	Bz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[178])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, bB)
	a = m.M
	if !(0 <= BA) {
		s = 497
		t = bB
		u = m6
		v = 0
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m8 {
		goto br
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = m9
	if m9 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
br:
	na = 0
	dC = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[180])))
	BC = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[93])))
	BD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[52])))
	BE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[181])))
	bC = Fn11941(m, dC+868976, 8, BB, na, BC, BD, BE)
	a = m.M
	if bC == 0 {
		e = 1
		d = b
		f = 545
		goto a
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	nb = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[52])))
	BH = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[180])))
	BI = m.Env.PyDict_SetItem(m, BG, BH, bC)
	a = m.M
	if !(0 <= BI) {
		s = 545
		t = bC
		u = na
		v = 0
		goto c
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nc {
		goto bs
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nd
	if nd != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bs:
	ne = 0
	eI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[55])))
	nf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[182])))
	BK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[93])))
	BL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[183])))
	r = Fn11944(m, ne, BJ, nf, nf, BK, BL)
	a = m.M
	if r == 0 {
		e = 1
		d = b
		f = 567
		goto a
	}
	ng = 574
	dD = m.G1
	f1 = 0
	BM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[184])))
	BN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[93])))
	BO = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[52])))
	BP = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[185])))
	aT = Fn11941(m, dD+868992, f1, BM, f1, BN, BO, BP)
	a = m.M
	if aT == f1 {
		ba = ng
		bb = r
		bc = ne
		goto k
	}
	BQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	BR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	BS = m.G9
	BT = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[108])))
	if BR != BS {
		goto eR
	}
	BU = m.Env.PyDict_SetItem(m, r, nh, aT)
	a = m.M
	ni = BU
eS:
	nj = 0
	if nj <= ni {
		goto eT
	}
	s = ng
	t = r
	u = aT
	v = nj
	goto c
eR:
	BV = m.Env.PyObject_SetItem(m, r, nh, aT)
	a = m.M
	ni = BV
	goto eS
eT:
	nk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nk {
		goto bt
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nl
	if nl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bt:
	nm = 591
	eJ = 0
	dE = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[186])))
	BX = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[93])))
	BY = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[52])))
	BZ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[187])))
	aU = Fn11941(m, dE+869008, eJ, BW, eJ, BX, BY, BZ)
	a = m.M
	if aU == eJ {
		ba = nm
		bb = r
		bc = eJ
		goto k
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	B1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B2 = m.G9
	B3 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[188])))
	if B1 != B2 {
		goto eU
	}
	B4 = m.Env.PyDict_SetItem(m, r, nn, aU)
	a = m.M
	no = B4
eV:
	np = 0
	if np <= no {
		goto eW
	}
	s = nm
	t = r
	u = aU
	v = np
	goto c
eU:
	B5 = m.Env.PyObject_SetItem(m, r, nn, aU)
	a = m.M
	no = B5
	goto eV
eW:
	nq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nq {
		goto bu
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nr
	if nr != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	ns = 594
	eK = 0
	dF = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[189])))
	B7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[93])))
	B8 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[52])))
	B9 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[190])))
	aV = Fn11941(m, dF+869024, eK, B6, eK, B7, B8, B9)
	a = m.M
	if aV == eK {
		ba = ns
		bb = r
		bc = eK
		goto k
	}
	Ca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	Cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cc = m.G9
	Cd = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[191])))
	if Cb != Cc {
		goto eX
	}
	Ce = m.Env.PyDict_SetItem(m, r, nt, aV)
	a = m.M
	nu = Ce
eY:
	nv = 0
	if nv <= nu {
		goto eZ
	}
	s = ns
	t = r
	u = aV
	v = nv
	goto c
eX:
	Cf = m.Env.PyObject_SetItem(m, r, nt, aV)
	a = m.M
	nu = Cf
	goto eY
eZ:
	nw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nw {
		goto bv
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nx
	if nx != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bv:
	ny = 597
	f2 = 0
	dG = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[192])))
	Ch = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[93])))
	Ci = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[52])))
	Cj = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[193])))
	aW = Fn11941(m, dG+869040, 8, Cg, f2, Ch, Ci, Cj)
	a = m.M
	if aW == f2 {
		ba = ny
		bb = r
		bc = f2
		goto k
	}
	Ck = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	Cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cm = m.G9
	Cn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[194])))
	if Cl != Cm {
		goto e0
	}
	Co = m.Env.PyDict_SetItem(m, r, nz, aW)
	a = m.M
	nA = Co
e1:
	nB = 0
	if nB <= nA {
		goto e2
	}
	s = ny
	t = r
	u = aW
	v = nB
	goto c
e0:
	Cp = m.Env.PyObject_SetItem(m, r, nz, aW)
	a = m.M
	nA = Cp
	goto e1
e2:
	nC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nC {
		goto bw
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nD
	if nD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bw:
	nE = 604
	eL = 0
	dH = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[195])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[93])))
	Cs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[52])))
	Ct = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[196])))
	aX = Fn11941(m, dH+869056, eL, Cq, eL, Cr, Cs, Ct)
	a = m.M
	if aX == eL {
		r2 = nE
		r3 = r
		r4 = eL
		goto aq
	}
	Cu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cw = m.G9
	Cx = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[90])))
	if Cv != Cw {
		goto e3
	}
	Cy = m.Env.PyDict_SetItem(m, r, nF, aX)
	a = m.M
	nG = Cy
e4:
	nH = 0
	if nH <= nG {
		goto e5
	}
	s = nE
	t = r
	u = aX
	v = nH
	goto c
e3:
	Cz = m.Env.PyObject_SetItem(m, r, nF, aX)
	a = m.M
	nG = Cz
	goto e4
e5:
	nI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nI {
		goto bx
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nJ
	if nJ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bx:
	nK = 611
	eM = 0
	dI = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[197])))
	CB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[93])))
	CC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[52])))
	CD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[198])))
	aY = Fn11941(m, dI+869072, eM, CA, eM, CB, CC, CD)
	a = m.M
	if aY == eM {
		d8 = nK
		d9 = r
		ea = eM
		goto n
	}
	CE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	CF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	CG = m.G9
	CH = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[199])))
	if CF != CG {
		goto e6
	}
	CI = m.Env.PyDict_SetItem(m, r, nL, aY)
	a = m.M
	nM = CI
e7:
	nN = 0
	if nN <= nM {
		goto e8
	}
	cH = nK
	cI = r
	cJ = aY
	cK = 0
	cL = nN
	goto l
e6:
	CJ = m.Env.PyObject_SetItem(m, r, nL, aY)
	a = m.M
	nM = CJ
	goto e7
e8:
	nO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nO {
		goto by
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nP
	if nP != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
by:
	nQ = 618
	eN = 0
	dJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[200])))
	CL = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[93])))
	CM = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[52])))
	CN = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[201])))
	aZ = Fn11941(m, dJ+869088, eN, CK, eN, CL, CM, CN)
	a = m.M
	if aZ == eN {
		d8 = nQ
		d9 = r
		ea = eN
		goto n
	}
	CO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	CP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	CQ = m.G9
	CR = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[202])))
	if CP != CQ {
		goto e9
	}
	CS = m.Env.PyDict_SetItem(m, r, nR, aZ)
	a = m.M
	nS = CS
fa:
	nT = 0
	if nT <= nS {
		goto fb
	}
	cH = nQ
	cI = r
	cJ = aZ
	cK = 0
	cL = nT
	goto l
e9:
	CT = m.Env.PyObject_SetItem(m, r, nR, aZ)
	a = m.M
	nS = CT
	goto fa
fb:
	nU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nU {
		goto bz
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nV
	if nV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bz:
	nW = 627
	f3 = 0
	dK = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[203])))
	CV = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[93])))
	CW = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[52])))
	CX = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[204])))
	aj = Fn11941(m, dK+869104, 8, CU, f3, CV, CW, CX)
	a = m.M
	if aj == f3 {
		d8 = nW
		d9 = r
		ea = f3
		goto n
	}
	CY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	CZ = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = f4
	nX = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < nX {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = nX + 1
fc:
	C0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C1 = m.G9
	C2 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[206])))
	if C0 != C1 {
		goto fd
	}
	C3 = m.Env.PyDict_SetItem(m, r, nY, aj)
	a = m.M
	nZ = C3
fe:
	n0 = 0
	if n0 <= nZ {
		goto ff
	}
	cH = nW
	cI = r
	cJ = aj
	cK = 0
	cL = n0
	goto l
fd:
	C4 = m.Env.PyObject_SetItem(m, r, nY, aj)
	a = m.M
	nZ = C4
	goto fe
ff:
	n1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n1 {
		goto bA
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = n2
	if n2 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	n3 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[55])))
	C6 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[182])))
	n4 = 567
	C7 = m.G8
	bD = Fn11946(m, C7, C6, C5, r)
	a = m.M
	if bD == 0 {
		V = n4
		W = r
		goto g
	}
	C8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	n5 = 0
	n6 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[52])))
	Da = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[182])))
	Db = m.Env.PyDict_SetItem(m, C9, Da, bD)
	a = m.M
	if !(n5 <= Db) {
		cH = n4
		cI = r
		cJ = bD
		cK = 0
		cL = n5
		goto l
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < n7 {
		goto bB
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = n8
	if n8 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bB:
	n9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < n9 {
		goto bC
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oa
	if oa != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bC:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		e = 1
		d = b
		f = 642
		goto a
	}
	ob = 0
	oc = 642
	Dc = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[207])))
	De = m.G5
	Df = m.Env.PyDict_SetItem(m, ak, Dd, De)
	a = m.M
	if Df < ob {
		d8 = oc
		d9 = ak
		ea = ob
		goto n
	}
	eO = 0
	dL = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[208])))
	Dh = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[93])))
	Di = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[52])))
	Dj = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[209])))
	a0 = Fn11941(m, dL+869120, eO, Dg, eO, Dh, Di, Dj)
	a = m.M
	if a0 == eO {
		d8 = oc
		d9 = ak
		ea = eO
		goto n
	}
	Dk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = ak
	dM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dM {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM + 1
	if dM == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	od = 0
	oe = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[52])))
	Dm = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[208])))
	Dn = m.Env.PyDict_SetItem(m, Dl, Dm, a0)
	a = m.M
	if !(od <= Dn) {
		w = 642
		x = a0
		y = od
		goto d
	}
	of = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < of {
		goto bD
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = og
	if og != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bD:
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[77])))
	a1 = Fn11939(m, Dp)
	a = m.M
	if a1 == 0 {
		goto av
	}
	Dq = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[210])))
	Dr = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(Dr)+72))
	if oi == 0 {
		goto fg
	}
	Ds = m.T0[oi].(func(*base.Module, int32, int32) int32)(m, a1, oh)
	a = m.M
	bE = Ds
fh:
	if bE != 0 {
		goto fi
	}
	gi = 698
	gj = 0
	gk = a1
	goto ap
fg:
	Dt = m.Env.PyObject_GetAttr(m, a1, oh)
	a = m.M
	bE = Dt
	goto fh
fi:
	oj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oj {
		goto bE
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ok
	if ok != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bE:
	f5 = 0
	dN = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[211])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[93])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[52])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[212])))
	ce = Fn11941(m, dN+869136, f5, Du, f5, Dv, Dw, Dx)
	a = m.M
	if ce == 0 {
		cR = z
		cS = b
		cT = 698
		cU = bE
		cV = f5
		goto v
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ol
	cf = Fn11940(m, bE, b+68, -2147483647, ol)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < om {
		goto bF
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = on
	if on != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bF:
	oo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oo {
		goto bG
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = op
	if op != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bG:
	if cf == 0 {
		goto av
	}
	oq = 0
	or = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[52])))
	DA = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[211])))
	DB = m.Env.PyDict_SetItem(m, Dz, DA, cf)
	a = m.M
	if !(oq <= DB) {
		w = 698
		x = cf
		y = oq
		goto d
	}
	os = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < os {
		goto bH
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ot
	if ot != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bH:
	dO = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[213])))
	DD = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[93])))
	DE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[52])))
	DF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[214])))
	a2 = Fn11941(m, dO+869152, 8, DC, 0, DD, DE, DF)
	a = m.M
	if a2 == 0 {
		e = 1
		d = b
		f = 710
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	DH = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = f6
	ou = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ou {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = ou + 1
fj:
	ov = 0
	ow = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[52])))
	DJ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[213])))
	DK = m.Env.PyDict_SetItem(m, DI, DJ, a2)
	a = m.M
	if !(ov <= DK) {
		w = 710
		x = a2
		y = ov
		goto d
	}
	ox = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ox {
		goto bI
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oy
	if oy != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bI:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		e = 1
		d = b
		f = 730
		goto a
	}
	oz = 0
	DL = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[102])))
	DN = m.G5
	DO = m.Env.PyDict_SetItem(m, a3, DM, DN)
	a = m.M
	if DO < oz {
		rP = oz
		goto aw
	}
	eP = 0
	dP = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[215])))
	DQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[93])))
	DR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[52])))
	DS = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[216])))
	a4 = Fn11941(m, dP+869168, eP, DP, eP, DQ, DR, DS)
	a = m.M
	if a4 == eP {
		rP = eP
		goto aw
	}
	DT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+68)) = a3
	dQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dQ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dQ + 1
	if dQ == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dQ
	if dQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	f7 = 0
	oA = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[52])))
	DV = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[215])))
	DW = m.Env.PyDict_SetItem(m, DU, DV, a4)
	a = m.M
	if !(f7 <= DW) {
		cR = z
		cS = b
		cT = 730
		cU = a4
		cV = f7
		goto v
	}
	oB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oB {
		goto bJ
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oC
	if oC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bJ:
	DX = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[86])))
	a5 = Fn11939(m, DY)
	a = m.M
	if a5 == 0 {
		e = 1
		d = b
		f = 762
		goto a
	}
	DZ = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[217])))
	D0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(D0)+72))
	if oE == 0 {
		goto fk
	}
	D1 = m.T0[oE].(func(*base.Module, int32, int32) int32)(m, a5, oD)
	a = m.M
	bF = D1
fl:
	if bF != 0 {
		goto fm
	}
	cR = z
	cS = b
	cT = 762
	cU = a5
	cV = f7
	goto v
fk:
	D2 = m.Env.PyObject_GetAttr(m, a5, oD)
	a = m.M
	bF = D2
	goto fl
fm:
	oF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < oF {
		goto bK
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = oG
	if oG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	oH = 762
	oI = 0
	A = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if A == 0 {
		f8 = 0
		N = oH
		O = bF
		P = f8
		Q = f8
		R = oI
		S = f8
		goto j
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < oJ {
		goto bL
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = oK
	if oK != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bL:
	oL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oL {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = oL + 1
fn:
	E = Fn11942(m, A)
	a = m.M
	if E == 0 {
		oM = 0
		N = oH
		O = A
		P = A
		Q = oM
		R = oI
		S = oM
		goto j
	}
	oN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oN {
		goto bM
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oO
	if oO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bM:
	H = Fn11943(m, E)
	a = m.M
	if H == 0 {
		oP = 0
		cM = 762
		cN = A
		cO = oP
		cP = oP
		cQ = E
		goto s
	}
	f9 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[218])))
	D3 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[93])))
	D4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[219])))
	B = Fn11944(m, H, E, oQ, oQ, D3, D4)
	a = m.M
	if B == 0 {
		oR = 0
		N = 762
		O = H
		P = A
		Q = oR
		R = oR
		S = E
		goto j
	}
	if E == A {
		goto bN
	}
	oS = 0
	D5 = m.G1
	D6 = m.Env.PyDict_SetItemString(m, B, D5+106098, A)
	a = m.M
	if oS <= D6 {
		goto bN
	}
	o6 = 762
	o7 = oS
	o8 = A
fo:
	i = o6
	h = B
	j = E
	k = H
	l = o7
	n = o8
	o = 0
	goto b
fp:
	pd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pd {
		goto bO
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pe
	if pe != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bO:
	pf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pf {
		goto bP
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pg
	if pg != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	ph = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ph {
		goto bQ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pi
	if pi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bQ:
	pj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pj {
		goto bR
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pk
	if pk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bR:
	gh = 0
	dT = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[220])))
	EA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[93])))
	EB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[52])))
	EC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[221])))
	bG = Fn11941(m, dT+869216, gh, Ez, gh, EA, EB, EC)
	a = m.M
	if bG != 0 {
		goto fq
	}
	e = 1
	d = b
	f = 791
	goto a
C:
	i = ge
	h = B
	j = E
	k = H
	l = 0
	n = gf
	o = gg
	goto b
fr:
	Ev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Fn11947(m, J, a6)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < o9 {
		goto bS
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pa
	if pa != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bS:
	pb = 0
	pc = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[52])))
	Ex = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[218])))
	Ey = m.Env.PyDict_SetItem(m, Ew, Ex, a6)
	a = m.M
	if pb <= Ey {
		goto fp
	}
	ge = ga
	gf = pb
	gg = a6
	goto C
bN:
	oT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oT {
		goto bT
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oU
	if oU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bT:
	oV = 0
	ga = 762
	J = m.Env.PyList_New(m, oV)
	a = m.M
	if J == 0 {
		oW = 0
		i = ga
		h = B
		j = E
		k = H
		l = oW
		n = oW
		o = oV
		goto b
	}
	gb = 0
	dR = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[222])))
	D8 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[93])))
	D9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[52])))
	Ea = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[223])))
	al = Fn11941(m, dR+869184, gb, D7, gb, D8, D9, Ea)
	a = m.M
	if al == 0 {
		ge = 770
		gf = J
		gg = gb
		goto C
	}
	Eb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	Ec = m.Env.PyList_Append(m, J, al)
	a = m.M
	Ed = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ee = m.G9
	Ef = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[108])))
	if Ed != Ee {
		goto fs
	}
	Eg = m.Env.PyDict_SetItem(m, B, oX, al)
	a = m.M
	oY = Eg
ft:
	if 0 <= oY {
		goto fu
	}
	i = 770
	h = B
	j = E
	k = H
	l = 0
	n = J
	o = al
	goto b
fs:
	Eh = m.Env.PyObject_SetItem(m, B, oX, al)
	a = m.M
	oY = Eh
	goto ft
fu:
	oZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oZ {
		goto bU
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = o0
	if o0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bU:
	gc = 0
	dS = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[224])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[93])))
	Ek = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[52])))
	El = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[225])))
	am = Fn11941(m, dS+869200, gc, Ei, gc, Ej, Ek, El)
	a = m.M
	if am == 0 {
		ge = 776
		gf = J
		gg = gc
		goto C
	}
	Em = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	En = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = gd
	o1 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < o1 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = o1 + 1
fv:
	Eo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ep = m.G9
	Eq = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[144])))
	if Eo != Ep {
		goto fw
	}
	Er = m.Env.PyDict_SetItem(m, B, o2, am)
	a = m.M
	o3 = Er
fx:
	if 0 <= o3 {
		goto fy
	}
	i = 776
	h = B
	j = E
	k = H
	l = 0
	n = J
	o = am
	goto b
fw:
	Es = m.Env.PyObject_SetItem(m, B, o2, am)
	a = m.M
	o3 = Es
	goto fx
fy:
	o4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < o4 {
		goto bV
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = o5
	if o5 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bV:
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[218])))
	a6 = Fn11946(m, H, Eu, E, B)
	a = m.M
	if a6 != 0 {
		goto fr
	}
	o6 = ga
	o7 = 0
	o8 = J
	goto fo
fq:
	ED = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	pl = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[52])))
	EF = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[220])))
	EG = m.Env.PyDict_SetItem(m, EE, EF, bG)
	a = m.M
	if 0 <= EG {
		goto di
	}
	gi = 791
	gj = gh
	gk = bG
	goto ap
dj:
	pp = 0
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[226])))
	EJ = m.G30
	EK = m.Env.PyDict_SetItem(m, a7, EI, EJ)
	a = m.M
	if EK < pp {
		rN = pp
		goto bW
	}
	eQ = 0
	dU = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[227])))
	EM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[93])))
	EN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[52])))
	EO = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[228])))
	a8 = Fn11941(m, dU+869232, eQ, EL, eQ, EM, EN, EO)
	a = m.M
	if a8 == eQ {
		rN = eQ
		goto bW
	}
	EP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+68)) = a7
	dV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dV {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dV + 1
	if dV == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	pq = 0
	pr = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[52])))
	ER = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[227])))
	ES = m.Env.PyDict_SetItem(m, EQ, ER, a8)
	a = m.M
	if pq <= ES {
		goto fz
	}
	w = 796
	x = a8
	y = pq
	goto d
bW:
	rO = 0
	cM = 796
	cN = rN
	cO = rO
	cP = rO
	cQ = a7
	goto s
fz:
	ps = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ps {
		goto bX
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pt
	if pt != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bX:
	gl = 0
	dW = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[229])))
	EU = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[93])))
	EV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[52])))
	EW = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[230])))
	bH = Fn11941(m, dW+869248, gl, ET, gl, EU, EV, EW)
	a = m.M
	if bH == 0 {
		e = 1
		d = b
		f = 942
		goto a
	}
	EX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	pu = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[52])))
	EZ = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[229])))
	E0 = m.Env.PyDict_SetItem(m, EY, EZ, bH)
	a = m.M
	if !(0 <= E0) {
		w = 942
		x = bH
		y = gl
		goto d
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pv {
		goto bY
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pw
	if pw != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bY:
	gm = 0
	dX = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[231])))
	E2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[93])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[52])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[232])))
	bI = Fn11941(m, dX+869264, gm, E1, gm, E2, E3, E4)
	a = m.M
	if bI == 0 {
		e = 1
		d = b
		f = 1019
		goto a
	}
	E5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	px = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[52])))
	E7 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[231])))
	E8 = m.Env.PyDict_SetItem(m, E6, E7, bI)
	a = m.M
	if !(0 <= E8) {
		w = 1019
		x = bI
		y = gm
		goto d
	}
	py = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < py {
		goto bZ
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pz
	if pz != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bZ:
	gn = 0
	dY = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[233])))
	Fa = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[93])))
	Fb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[52])))
	Fc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[234])))
	bJ = Fn11941(m, dY+869280, gn, E9, gn, Fa, Fb, Fc)
	a = m.M
	if bJ == 0 {
		e = 1
		d = b
		f = 1042
		goto a
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	pA = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[52])))
	Ff = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[233])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, bJ)
	a = m.M
	if !(0 <= Fg) {
		w = 1042
		x = bJ
		y = gn
		goto d
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pB {
		goto b0
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pC
	if pC != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b0:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[233])))
	cg = Fn11939(m, Fi)
	a = m.M
	if cg == 0 {
		goto b1
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[99])))
	dZ = Fn11939(m, Fk)
	a = m.M
	if dZ != 0 {
		goto fA
	}
	V = 1069
	W = cg
	goto g
b1:
	e = 1
	d = b
	f = 1069
	goto a
fA:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	ch = Fn11940(m, cg, b+68, -2147483647, pD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pE {
		goto b2
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pF
	if pF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
b2:
	pG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pG {
		goto b3
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pH
	if pH != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b3:
	if ch == 0 {
		goto b1
	}
	pI = 0
	pJ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[52])))
	Fm = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[235])))
	Fn = m.Env.PyDict_SetItem(m, Fl, Fm, ch)
	a = m.M
	if !(pI <= Fn) {
		w = 1069
		x = ch
		y = pI
		goto d
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pK {
		goto b4
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = pL
	if pL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b4:
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[78])))
	a9 = Fn11939(m, Fp)
	a = m.M
	if a9 == 0 {
		goto b5
	}
	Fq = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[236])))
	Fr = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(Fr)+72))
	if pN == 0 {
		goto fB
	}
	Fs = m.T0[pN].(func(*base.Module, int32, int32) int32)(m, a9, pM)
	a = m.M
	ci = Fs
fC:
	if ci != 0 {
		goto fD
	}
	pO = 0
	bd = z
	be = b
	bf = 1075
	bg = pO
	bh = pO
	bi = a9
	goto m
b5:
	e = 1
	d = b
	f = 1075
	goto a
fB:
	Ft = m.Env.PyObject_GetAttr(m, a9, pM)
	a = m.M
	ci = Ft
	goto fC
fD:
	pP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pP {
		goto b6
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pQ
	if pQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cj = Fn11940(m, ci, b+68, -2147483648, 0)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pR {
		goto b7
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pS
	if pS != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b7:
	if cj == 0 {
		goto b5
	}
	pT = 0
	pU = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[52])))
	Fv = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[237])))
	Fw = m.Env.PyDict_SetItem(m, Fu, Fv, cj)
	a = m.M
	if !(pT <= Fw) {
		w = 1075
		x = cj
		y = pT
		goto d
	}
	pV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < pV {
		goto b8
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = pW
	if pW != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b8:
	pX = 0
	ck = m.Env.PySet_New(m, pX)
	a = m.M
	if ck == 0 {
		e = 1
		d = b
		f = 1076
		goto a
	}
	pY = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[52])))
	Fy = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[238])))
	Fz = m.Env.PyDict_SetItem(m, Fx, Fy, ck)
	a = m.M
	if !(0 <= Fz) {
		w = 1076
		x = ck
		y = pX
		goto d
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pZ {
		goto b9
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = p0
	if p0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b9:
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		e = 1
		d = b
		f = 1080
		goto a
	}
	p1 = 0
	p2 = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[52])))
	FB = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[239])))
	FC = m.Env.PyDict_SetItem(m, FA, FB, cl)
	a = m.M
	if !(p1 <= FC) {
		w = 1080
		x = cl
		y = p1
		goto d
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < p3 {
		goto ca
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = p4
	if p4 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ca:
	gp = 0
	d0 = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[240])))
	FE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[93])))
	FF = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[52])))
	FG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[241])))
	bK = Fn11941(m, d0+869296, gp, FD, gp, FE, FF, FG)
	a = m.M
	if bK == 0 {
		e = 1
		d = b
		f = 1083
		goto a
	}
	FH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	p5 = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[52])))
	FJ = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[240])))
	FK = m.Env.PyDict_SetItem(m, FI, FJ, bK)
	a = m.M
	if !(0 <= FK) {
		w = 1083
		x = bK
		y = gp
		goto d
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p6 {
		goto cb
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = p7
	if p7 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cb:
	gq = 0
	d1 = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[242])))
	FM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[93])))
	FN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[52])))
	FO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[243])))
	bL = Fn11941(m, d1+869312, gq, FL, gq, FM, FN, FO)
	a = m.M
	if bL == 0 {
		e = 1
		d = b
		f = 1088
		goto a
	}
	FP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	p8 = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[52])))
	FR = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[242])))
	FS = m.Env.PyDict_SetItem(m, FQ, FR, bL)
	a = m.M
	if !(0 <= FS) {
		w = 1088
		x = bL
		y = gq
		goto d
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cc:
	gr = 0
	d2 = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[244])))
	FU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[93])))
	FV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[52])))
	FW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[245])))
	bM = Fn11941(m, d2+869328, gr, FT, gr, FU, FV, FW)
	a = m.M
	if bM == 0 {
		e = 1
		d = b
		f = 1093
		goto a
	}
	FX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	qb = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[52])))
	FZ = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[244])))
	F0 = m.Env.PyDict_SetItem(m, FY, FZ, bM)
	a = m.M
	if !(0 <= F0) {
		w = 1093
		x = bM
		y = gr
		goto d
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qc {
		goto cd
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qd
	if qd != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cd:
	gs = 0
	d3 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[246])))
	F2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[93])))
	F3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[52])))
	F4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[247])))
	bN = Fn11941(m, d3+869344, gs, F1, gs, F2, F3, F4)
	a = m.M
	if bN == 0 {
		e = 1
		d = b
		f = 1101
		goto a
	}
	F5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	qe = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[52])))
	F7 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[246])))
	F8 = m.Env.PyDict_SetItem(m, F6, F7, bN)
	a = m.M
	if !(0 <= F8) {
		w = 1101
		x = bN
		y = gs
		goto d
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qf {
		goto ce
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qg
	if qg != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ce:
	gt = 0
	d4 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[248])))
	Ga = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[93])))
	Gb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[52])))
	Gc = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[249])))
	bO = Fn11941(m, d4+869360, gt, F9, gt, Ga, Gb, Gc)
	a = m.M
	if bO == 0 {
		e = 1
		d = b
		f = 1109
		goto a
	}
	Gd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	qh = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[52])))
	Gf = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[248])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, bO)
	a = m.M
	if !(0 <= Gg) {
		w = 1109
		x = bO
		y = gt
		goto d
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qi {
		goto cf
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qj
	if qj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cf:
	gu = 0
	d5 = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[250])))
	Gi = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[93])))
	Gj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[52])))
	Gk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[251])))
	bP = Fn11941(m, d5+869376, gu, Gh, gu, Gi, Gj, Gk)
	a = m.M
	if bP == 0 {
		e = 1
		d = b
		f = 1118
		goto a
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	qk = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[52])))
	Gn = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[250])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, bP)
	a = m.M
	if !(0 <= Go) {
		w = 1118
		x = bP
		y = gu
		goto d
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ql {
		goto cg
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qm
	if qm != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cg:
	gv = 0
	d6 = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[252])))
	Gq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[93])))
	Gr = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[52])))
	Gs = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[253])))
	bQ = Fn11941(m, d6+869392, gv, Gp, gv, Gq, Gr, Gs)
	a = m.M
	if bQ == 0 {
		e = 1
		d = b
		f = 1123
		goto a
	}
	Gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	qn = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[52])))
	Gv = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[252])))
	Gw = m.Env.PyDict_SetItem(m, Gu, Gv, bQ)
	a = m.M
	if !(0 <= Gw) {
		w = 1123
		x = bQ
		y = gv
		goto d
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qo {
		goto ch
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qp
	if qp != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ch:
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[92])))
	cm = Fn11939(m, Gy)
	a = m.M
	if cm == 0 {
		e = 1
		d = b
		f = 1128
		goto a
	}
	qq = 0
	qr = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[52])))
	GA = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[254])))
	GB = m.Env.PyDict_SetItem(m, Gz, GA, cm)
	a = m.M
	if !(qq <= GB) {
		w = 1128
		x = cm
		y = qq
		goto d
	}
	qs = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < qs {
		goto ci
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = qt
	if qt != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ci:
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[240])))
	cn = Fn11939(m, GD)
	a = m.M
	if cn == 0 {
		e = 1
		d = b
		f = 1129
		goto a
	}
	qu = 0
	qv = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[52])))
	GF = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[255])))
	GG = m.Env.PyDict_SetItem(m, GE, GF, cn)
	a = m.M
	if !(qu <= GG) {
		w = 1129
		x = cn
		y = qu
		goto d
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < qw {
		goto cj
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = qx
	if qx != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cj:
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[242])))
	co = Fn11939(m, GI)
	a = m.M
	if co == 0 {
		e = 1
		d = b
		f = 1130
		goto a
	}
	qy = 0
	qz = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[52])))
	GK = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[256])))
	GL = m.Env.PyDict_SetItem(m, GJ, GK, co)
	a = m.M
	if !(qy <= GL) {
		w = 1130
		x = co
		y = qy
		goto d
	}
	qA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qA {
		goto ck
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = qB
	if qB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ck:
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[250])))
	cp = Fn11939(m, GN)
	a = m.M
	if cp == 0 {
		e = 1
		d = b
		f = 1131
		goto a
	}
	qC = 0
	qD = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[52])))
	GP = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[257])))
	GQ = m.Env.PyDict_SetItem(m, GO, GP, cp)
	a = m.M
	if !(qC <= GQ) {
		w = 1131
		x = cp
		y = qC
		goto d
	}
	qE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qE {
		goto cl
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qF
	if qF != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cl:
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[252])))
	cq = Fn11939(m, GS)
	a = m.M
	if cq == 0 {
		e = 1
		d = b
		f = 1132
		goto a
	}
	qG = 0
	qH = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[52])))
	GU = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[258])))
	GV = m.Env.PyDict_SetItem(m, GT, GU, cq)
	a = m.M
	if !(qG <= GV) {
		w = 1132
		x = cq
		y = qG
		goto d
	}
	qI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qI {
		goto cm
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qJ
	if qJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cm:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[244])))
	cr = Fn11939(m, GX)
	a = m.M
	if cr == 0 {
		e = 1
		d = b
		f = 1133
		goto a
	}
	qK = 0
	qL = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[52])))
	GZ = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[259])))
	G4 = m.Env.PyDict_SetItem(m, GY, GZ, cr)
	a = m.M
	if !(qK <= G4) {
		w = 1133
		x = cr
		y = qK
		goto d
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qM {
		goto cn
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qN
	if qN != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cn:
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[246])))
	cs = Fn11939(m, Hb)
	a = m.M
	if cs == 0 {
		e = 1
		d = b
		f = 1134
		goto a
	}
	qO = 0
	qP = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[52])))
	Hd = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[260])))
	He = m.Env.PyDict_SetItem(m, Hc, Hd, cs)
	a = m.M
	if !(qO <= He) {
		w = 1134
		x = cs
		y = qO
		goto d
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qQ {
		goto co
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = qR
	if qR != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
co:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[248])))
	ct = Fn11939(m, Hg)
	a = m.M
	if ct == 0 {
		e = 1
		d = b
		f = 1135
		goto a
	}
	qS = 0
	qT = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[52])))
	Hi = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[261])))
	Hj = m.Env.PyDict_SetItem(m, Hh, Hi, ct)
	a = m.M
	if !(qS <= Hj) {
		w = 1135
		x = ct
		y = qS
		goto d
	}
	qU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qU {
		goto cp
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qV
	if qV != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cp:
	Hk = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[96])))
	cu = Fn11939(m, Hl)
	a = m.M
	if cu == 0 {
		e = 1
		d = b
		f = 1136
		goto a
	}
	qW = 0
	qX = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[52])))
	Hn = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[262])))
	Ho = m.Env.PyDict_SetItem(m, Hm, Hn, cu)
	a = m.M
	if !(qW <= Ho) {
		w = 1136
		x = cu
		y = qW
		goto d
	}
	qY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qY {
		goto cq
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qZ
	if qZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cq:
	cv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11948(m, cv, b+52, b+56, b+60)
	a = m.M
	U = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Hw
	Hx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Hx
	d7 = 0
	Hy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[164])))
	cw = Fn11937(m, Hy, b+64, 9, d7, d7)
	a = m.M
	if cw == d7 {
		gy = d7
		goto E
	}
	an = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = HD
	HE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = HE
	HF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = HF
	HG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = HG
	HH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = HH
	gw = 0
fE:
	q0 = *(*int32)(unsafe.Add(a, uint32(b+64+gw)))
	bR = Fn11938(m, cw, q0)
	a = m.M
	if bR == 0 {
		gy = bR
		goto E
	}
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[52])))
	HK = m.Env.PyDict_SetItem(m, HJ, q0, bR)
	a = m.M
	if HK < 0 {
		gy = bR
		goto E
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < q1 {
		goto cr
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = q2
	if q2 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cr:
	q3 = gw + 4
	if q3 != 36 {
		gw = q3
		goto fE
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < q4 {
		goto cs
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = q5
	if q5 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cs:
	q6 = 1146
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[92])))
	cx = Fn11939(m, HM)
	a = m.M
	if cx == 0 {
		ao = q6
		goto h
	}
	q7 = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[52])))
	HO = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[263])))
	HP = m.Env.PyDict_SetItem(m, HN, HO, cx)
	a = m.M
	if HP < 0 {
		K = q6
		L = cx
		goto f
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < q8 {
		goto ct
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = q9
	if q9 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ct:
	ra = 1147
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[240])))
	cy = Fn11939(m, HR)
	a = m.M
	if cy == 0 {
		ao = ra
		goto h
	}
	rb = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[52])))
	HT = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[264])))
	HU = m.Env.PyDict_SetItem(m, HS, HT, cy)
	a = m.M
	if HU < 0 {
		K = ra
		L = cy
		goto f
	}
	rc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < rc {
		goto cu
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = rd
	if rd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cu:
	re = 1148
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[242])))
	cz = Fn11939(m, HW)
	a = m.M
	if cz == 0 {
		ao = re
		goto h
	}
	rf = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[52])))
	HY = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[265])))
	HZ = m.Env.PyDict_SetItem(m, HX, HY, cz)
	a = m.M
	if HZ < 0 {
		K = re
		L = cz
		goto f
	}
	rg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < rg {
		goto cv
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = rh
	if rh != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cv:
	ri = 1149
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[250])))
	cA = Fn11939(m, H1)
	a = m.M
	if cA == 0 {
		ao = ri
		goto h
	}
	rj = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[52])))
	H3 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[266])))
	H4 = m.Env.PyDict_SetItem(m, H2, H3, cA)
	a = m.M
	if H4 < 0 {
		K = ri
		L = cA
		goto f
	}
	rk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < rk {
		goto cw
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = rl
	if rl != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cw:
	rm = 1150
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[252])))
	cB = Fn11939(m, H6)
	a = m.M
	if cB == 0 {
		ao = rm
		goto h
	}
	rn = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[52])))
	H8 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[267])))
	H9 = m.Env.PyDict_SetItem(m, H7, H8, cB)
	a = m.M
	if H9 < 0 {
		K = rm
		L = cB
		goto f
	}
	ro = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ro {
		goto cx
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rp
	if rp != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cx:
	rq = 1151
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[244])))
	cC = Fn11939(m, Ib)
	a = m.M
	if cC == 0 {
		ao = rq
		goto h
	}
	rr = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[52])))
	Id = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[268])))
	Ie = m.Env.PyDict_SetItem(m, Ic, Id, cC)
	a = m.M
	if Ie < 0 {
		K = rq
		L = cC
		goto f
	}
	rs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rs {
		goto cy
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rt
	if rt != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cy:
	ru = 1152
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[246])))
	cD = Fn11939(m, Ig)
	a = m.M
	if cD == 0 {
		ao = ru
		goto h
	}
	rv = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[52])))
	Ii = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[269])))
	Ij = m.Env.PyDict_SetItem(m, Ih, Ii, cD)
	a = m.M
	if Ij < 0 {
		K = ru
		L = cD
		goto f
	}
	rw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rw {
		goto cz
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rx
	if rx != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cz:
	ry = 1153
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[248])))
	cE = Fn11939(m, Il)
	a = m.M
	if cE == 0 {
		ao = ry
		goto h
	}
	rz = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[52])))
	In = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[270])))
	Io = m.Env.PyDict_SetItem(m, Im, In, cE)
	a = m.M
	if Io < 0 {
		K = ry
		L = cE
		goto f
	}
	rA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rA {
		goto cA
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rB
	if rB != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cA:
	rC = 1154
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[96])))
	cF = Fn11939(m, Iq)
	a = m.M
	if cF == 0 {
		ao = rC
		goto h
	}
	rD = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[52])))
	Is = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[271])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, cF)
	a = m.M
	if It < 0 {
		K = rC
		L = cF
		goto f
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rE {
		goto cB
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rF
	if rF != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cB:
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11915(m, Iu)
	a = m.M
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gx
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11915(m, Iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11915(m, Iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gx
fF:
	cG = m.Env.PyDict_New(m)
	a = m.M
	if cG == 0 {
		goto e
	}
	rJ = 0
	rK = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[52])))
	IE = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[272])))
	IF = m.Env.PyDict_SetItem(m, ID, IE, cG)
	a = m.M
	if rJ <= IF {
		goto fG
	}
	w = 1
	x = cG
	y = rJ
	goto d
f:
	IG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	II = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11950(m, cv, IG, IH, II)
	a = m.M
	eS = 0
	eT = K
	eU = L
	eV = eS
	eW = eS
	eX = eS
	eY = eS
	goto P
h:
	K = ao
	L = 0
	goto f
E:
	Fn11915(m, cw)
	a = m.M
	Fn11915(m, gy)
	a = m.M
	Ix = m.G3
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)))
	Iz = Fn11949(m, cv, Iy)
	a = m.M
	if Iz == 0 {
		K = 1139
		L = d7
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+88)) = rG
	if eR == rG {
		goto F
	}
	rH = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < rH {
		goto F
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = rI
	if rI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
F:
	IA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11950(m, cv, IA, IB, IC)
	a = m.M
	goto fF
fG:
	rL = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < rL {
		ap = b
		goto i
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = rM
	if rM != 0 {
		ap = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	ap = b
	goto i
cF:
	IQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if IQ != 0 {
		ap = d
		goto i
	}
	IR = m.G1
	IS = m.G3
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	m.Env.PyErr_SetString(m, IT, IR+26574)
	a = m.M
	ap = d
	goto i
cH:
	sq = 0
	goto cI
}
