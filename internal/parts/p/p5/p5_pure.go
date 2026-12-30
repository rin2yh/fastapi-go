//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p4"
	"math"
	"unsafe"
)

func Fn230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var li, b, lj, lk, ev, ew, ll, bJ, ap, lm, aq, ln, s, bK, ex, lo int32
	var ey, bL, lp, lq, lr, ls, ez, eA, lt, R, ag, ah, lu, ar, as, bM int32
	var eB, eC, eD, eE, eF, eG, bN, eH, eI, bO, at, lv, au, lw, lx, ly int32
	var lz, bP, lA, lB, t, bQ, eJ, lC, eK, bR, lD, lE, lF, lG, lH, eL int32
	var eM, eN, eO, eP, eQ, bS, bT, bU, c, eR, eS, eT, g, av, lI, bV int32
	var j, S, aw, eU, bW, eV, eW, h, ax, lJ, bX, k, T, ay, eX, bY int32
	var eY, eZ, i, az, lK, bZ, l, U, aA, e0, b0, e1, e2, lL, lM, lN int32
	var lO, b1, lP, lQ, u, b2, e3, lR, e4, b3, lS, lT, lU, lV, lW, aB int32
	var b4, lX, lY, v, b5, e5, lZ, e6, b6, ma, mb, mc, md, me, b7, b8 int32
	var mf, b9, ca, cb, cc, cd, ce, aC, V, aD, cf, aE, cg, e7, aF, e8 int32
	var ai, mg, mh, mi, e9, mj, mk, fa, ml, aG, n, aH, ch, fb, ci, fc int32
	var fd, fe, ff, mm, fg, aI, fh, cj, W, mn, fi, mo, mp, ck, fj, mq int32
	var aJ, X, aK, cl, aL, cm, fk, aM, fl, aj, mr, ms, mt, fm, mu, mv int32
	var fn, mw, aN, o, aO, cn, fo, co, fp, fq, fr, fs, mx, ft, aP, fu int32
	var cp, Y, my, fv, mz, mA, cq, fw, mB, aQ, Z, aR, cr, aS, cs, fx int32
	var aT, fy, ak, mC, mD, mE, fz, mF, mG, fA, mH, aU, p, aV, ct, fB int32
	var cu, fC, fD, fE, fF, mI, fG, aW, fH, cv, aa, mJ, fI, mK, mL, cw int32
	var fJ, mM, fK, fL, al, cx, aX, mN, w, cy, fM, mO, fN, cz, mP, mQ int32
	var mR, mS, mT, fO, cA, fP, fQ, fR, fS, mU, fT, cB, mV, aY, mW, x int32
	var cC, fU, mX, fV, cD, mY, mZ, m0, m1, m2, fW, am, fX, cE, aZ, m3 int32
	var y, cF, fY, m4, fZ, cG, m5, m6, m7, m8, m9, f0, cH, cI, f1, f2 int32
	var f3, na, f4, cJ, nb, a0, nc, z, cK, f5, nd, f6, cL, ne, nf, ng int32
	var nh, ni, f7, a1, a2, f8, f9, ga, a3, nj, gb, nk, nl, gc, a4, gd int32
	var cM, cN, ge, ab, gf, cO, nm, gg, cP, cQ, cR, r, nn, no, a5, np int32
	var gh, cS, nq, A, cT, gi, cU, gj, nr, gk, cV, cW, ns, nt, nu, nv int32
	var nw, cX, cY, nx, gl, ny, nz, gm, nA, gn, a6, nB, B, cZ, gp, nC int32
	var gq, c0, nD, nE, nF, nG, nH, gr, c1, a7, nI, nJ, nK, gs, gt, a8 int32
	var gu, a9, nL, C, c2, gv, nM, gw, c3, nN, nO, nP, nQ, nR, gx, c4 int32
	var c5, gy, gz, gA, gB, c6, nS, ba, nT, D, c7, gC, nU, gD, c8, nV int32
	var nW, nX, nY, nZ, gE, c9, n0, da, n1, bb, n2, E, db, gF, n3, gG int32
	var dc, n4, n5, n6, n7, n8, gH, n9, oa, gI, dd, ob, oc, de, od, bc int32
	var oe, F, df, gJ, of, gK, dg, og, oh, oi, oj, ok, ol, gL, gM, G int32
	var dh, di, gN, om, on, bd, oo, H, dj, gO, op, gP, dk, oq, or, os int32
	var ot, ou, gQ, dl, ov, ow, ox, oy, be, oz, I, dm, gR, oA, gS, dn int32
	var oB, oC, oD, oE, oF, gT, do, oG, oH, bf, oI, J, dp, gU, oJ, gV int32
	var dq, oK, oL, oM, oN, oO, gW, gX, ac, oP, oQ, oR, dr, oS, oT, oU int32
	var gY, oV, gZ, bg, oW, K, ds, g0, oX, g1, dt, oY, oZ, o0, o1, du int32
	var o2, g2, g3, an, o3, dv, dw, g4, g5, g6, g7, bh, o4, g8, g9, ha int32
	var L, o5, hb, o6, hc, o7, hd, o8, he, o9, ao, pa, bi, pb, N, dx int32
	var hf, pc, hg, dy, pd, pe, pf, pg, ph, hh, hi, hj, pi, e, f, pj int32
	var hk, bj, bk, pk, hl, hm, hn, pl, ho, pm, hp, pn, hq, po, hr, pp int32
	var hs, pq, ht, hu, bl, hv, hw, hx, hy, hz, dz, ad, bm, pr, hA, ps int32
	var pt, q, hB, hC, hD, ae, hE, pu, hF, dA, af, pv, hG, pw, hH, bn int32
	var px, py, pz, pA, pB, bo, hI, pC, hJ, d, pD, bp, hK, bq, hL, pE int32
	var pF, hM, hN, pG, pH, pI, pJ, pK, pL, dB, hO, pM int32
	var pN, pO, hP, pP, hQ, dC, hR, pQ, pR, pS, dD, pT, dE, pU, hS, dF int64
	var hT, dG, hU, dH, hV, dI, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int64
	var h6, h7, pV, dJ, pW, dK, pX, h8, dL, h9, dM, ia, dN, ib, dO, ic int64
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, pY, dP, pZ, dQ, p0 int64
	var ip, dR, iq, dS, ir, dT, is, dU, it, iu, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, iE, p1, p2, iF, dV, iG, iH, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, dW, iW, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, dX, jc, jd, je, jf, jg, jh int64
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, dY, dZ, d0, d1, p3, d2, p4 int64
	var d3, p5, d4, br, d5, d6, d7, jr, O, js, jt, ju, bs, jv, jw, bt int64
	var jx, jy, bu, jz, jA, jB, bv, jC, jD, jE, jF, jG, jH, jI, jJ, jK int64
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, d8, jV, jW, bw, jX, p6 int64
	var jY, p7, jZ, j0, p8, p9, d9, ea, eb, ec, qa, ed, qb, ee, qc, ef int64
	var bx, eg, eh, ei, j1, j2, by, j3, j4, bz, j5, P, j6, j7, bA, j8 int64
	var j9, ka, kb, bB, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, kq, kr, ks, kt, ku, ej, kv, kw, bC, kx, qd, ky, qe, kz int64
	var kA, qf, qg, ek, el, em, en, qh, eo, qi, ep, qj, eq, bD, er, es int64
	var et, kB, kC, bE, kD, kE, bF, kF, Q, kG, kH, bG, kI, kJ, kK, kL int64
	var bH, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0 int64
	var k1, k2, k3, k4, eu, k5, k6, bI, k7, qk, k8, ql, k9, la, qm, qn int64
	var lb, lc, ld, le, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, lf, lg int64
	var qy, qz, lh, qA, qB, qC, qD, qE, qF, qG, qH int64
	_, _, _ = mk, mv, mG
	li = m.G0
	b = li - 480
	m.G0 = b
	lj = m.G1
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[0]))))
	if lk != 1 {
		goto ag
	}
	ev = m.G1
	pN = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	pO = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[2])))
	hQ = pN
	dC = pO
ah:
	bJ = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	*(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[2]))) = dC + 1
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ap
	hR = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+211)) = ap
	pQ = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pR
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 16384
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if lm == ap {
		goto p
	}
	aq = b + 152
	ln = m.G0
	s = ln - 16
	m.G0 = s
	bK = 4
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	lo = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ey = ex << 1
	if uint32(bK) < uint32(ey) {
		goto ai
	}
	bL = bK
aj:
	Fn3040(m, s+bK, ex, lo, bL, 4, 8)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if lp != 1 {
		goto ak
	}
	lq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, lq, lr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ew = m.G1
	Fn2248(m, b+112)
	a = m.M
	ll = 1
	*(*uint8)(unsafe.Add(a, uint32(ew)+uint32(_consts[0]))) = uint8(ll)
	hP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[1]))) = hP
	pP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	hQ = hP
	dC = pP
	goto ah
p:
	eA = 4
	base.MemoryCopy(m, b+8|eA, b+112|eA, int32(100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	if l6 == 0 {
		goto al
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lt | 1024
al:
	R = b + 60
	ag = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l7)))
	lu = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	ar = b + 72
	as = b + 48
	bM = lu
q:
	switch bM {
	case 0:
		goto am
	case 1:
		goto r
	default:
	}
an:
	base.MemoryCopy(m, b+112, b+8, int32(104))
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 17179869184
	al = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = al
	lb = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lb
	cx = base.I32_wrap_i64(lb)
	if al == fL {
		goto ao
	}
	if al != cx {
		fO = cx
		goto s
	}
	aX = b + 336
	mN = m.G0
	w = mN - 16
	m.G0 = w
	cy = 4
	fM = *(*int32)(unsafe.Add(a, uint32(aX)))
	mO = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fN = fM << 1
	if uint32(cy) < uint32(fN) {
		goto ap
	}
	cz = cy
aq:
	Fn3040(m, w+cy, fM, mO, cz, 4, 16)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if mP != 1 {
		goto ar
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, mQ, mR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(ez))) = 56
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	goto p
ai:
	bL = ey
	goto aj
ak:
	ls = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bL
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ls
	m.G0 = s + 16
	goto as
e:
	c = bT
at:
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	eS = eR + -2
	if uint32(eR) < uint32(eS) {
		goto au
	}
	eT = eS
av:
	switch eT {
	default:
	case 1:
		goto c
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b1 != lP {
		goto t
	}
	lQ = m.G0
	u = lQ - 16
	m.G0 = u
	b2 = 4
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	lR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e4 = e3 << 1
	if uint32(b2) < uint32(e4) {
		goto aA
	}
	b3 = b2
aB:
	Fn3040(m, u+b2, e3, lR, b3, 4, 16)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if lS != 1 {
		goto aC
	}
	lT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, lT, lU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	eP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if eP == 0 {
		goto an
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = eQ + eP*28
	bT = eQ
	bU = 2
	goto e
u:
	at = eI
aE:
	lv = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	switch au + -51 {
	case 0:
		goto aF
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto d
	case 14:
		goto aG
	default:
	}
	if au == 5 {
		goto aH
	}
	if au == 90 {
		goto aI
	}
d:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bP != lA {
		goto v
	}
	lB = m.G0
	t = lB - 16
	m.G0 = t
	bQ = 4
	eJ = *(*int32)(unsafe.Add(a, uint32(as)))
	lC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eK = eJ << 1
	if uint32(bQ) < uint32(eK) {
		goto aJ
	}
	bR = bQ
aK:
	Fn3040(m, t+bQ, eJ, lC, bR, 4, 8)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if lD != 1 {
		goto aL
	}
	lE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, lE, lF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eF = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if eF == 0 {
		goto aD
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bN = ag
	eH = eG + eF<<3
	eI = eG
	bO = 2
	goto u
am:
	eB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if eB != 0 {
		eC = *(*int32)(unsafe.Add(a, uint32(ah)+8))
		bN = ah
		eH = eC + eB<<3
		eI = eC
		bO = 1
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if eD == 0 {
		goto r
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	bS = eE + eD*28
	bT = eE
	bU = 1
	goto e
aM:
	eN = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if eN == 0 {
		bM = bO
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bS = eO + eN*28
	bT = eO
	bU = bO
	goto e
aF:
	lz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+110)) = uint8(lz)
	goto d
aI:
	ly = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+109)) = uint8(ly)
	goto d
aH:
	lx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(lx)
	goto d
aG:
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(lw)
	goto d
v:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eL = lH + bP<<3
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = lv
	*(*int32)(unsafe.Add(a, uint32(eL))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP + 1
	eM = at + 8
	if eM != eH {
		at = eM
		goto aE
	}
	goto aM
aJ:
	bR = eK
	goto aK
aL:
	lG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = bR
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = lG
	m.G0 = t + 16
	goto v
c:
	fK = c + 28
	if fK == bS {
		bM = bU
		goto q
	}
	c = fK
	goto at
f:
	kB = er | base.I64_extend_i32_u(g+4)<<56
	kC = kB ^ eq
	bE = 16
	kD = kC + es
	kE = base.I64_rotl(kC, bE) ^ kD
	bF = 21
	kF = bD + et
	Q = 32
	kG = kE + base.I64_rotl(kF, Q)
	kH = base.I64_rotl(kE, bF) ^ kG
	bG = 13
	kI = base.I64_rotl(bD, bG) ^ kF
	kJ = kD + kI
	kK = kH + (base.I64_rotl(kJ, Q) ^ 255)
	kL = base.I64_rotl(kH, bE) ^ kK
	bH = 17
	kM = kJ ^ base.I64_rotl(kI, bH)
	kN = kG ^ kB + kM
	kO = kL + base.I64_rotl(kN, Q)
	kP = base.I64_rotl(kL, bF) ^ kO
	kQ = kN ^ base.I64_rotl(kM, bG)
	kR = kQ + kK
	kS = kP + base.I64_rotl(kR, Q)
	kT = base.I64_rotl(kP, bE) ^ kS
	kU = kR ^ base.I64_rotl(kQ, bH)
	kV = kU + kO
	kW = kT + base.I64_rotl(kV, Q)
	kX = base.I64_rotl(kT, bF) ^ kW
	kY = base.I64_rotl(kU, bG) ^ kV
	kZ = kY + kS
	k0 = kX + base.I64_rotl(kZ, Q)
	k1 = base.I64_rotl(kY, bH) ^ kZ
	k2 = base.I64_rotl(k1, bG) ^ (k1 + kW)
	k3 = k2 + k0
	k4 = base.I64_rotl(base.I64_rotl(kX, bE)^k0, bF) ^ base.I64_rotl(k2, bH) ^ int64(uint64(k3)>>(uint(Q)%64)) ^ k3
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = base.I32_wrap_i64(k4)
	fx = aS & cs
	aT = fx
	fy = 0
aN:
	eu = *(*int64)(unsafe.Add(a, uint32(cr+aT)))
	k5 = eu ^ int64(uint64(k4)>>25)&127*72340172838076673
	k6 = (k5 ^ -1) & (k5 + -72340172838076673) & -9187201950435737472
	if k6 == 0 {
		goto aO
	}
	bI = k6
aP:
	ak = cr + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI)))>>3)+aT)&aS)*28
	mC = *(*int32)(unsafe.Add(a, uint32(ak+-24)))
	if mC != g {
		goto aQ
	}
	mD = *(*int32)(unsafe.Add(a, uint32(ak+-28)))
	mE = m.Env.Memcmp(m, mD, j, g)
	a = m.M
	if mE == 0 {
		goto aR
	}
aQ:
	k7 = (bI + -1) & bI
	if k7 != 0 {
		bI = k7
		goto aP
	}
aO:
	if eu&(eu<<1)&-9187201950435737472 != 0 {
		goto aS
	}
	fz = fy + 8
	aT = (aT + fz) & aS
	fy = fz
	goto aN
w:
	if 4 <= uint32(bW) {
		goto aT
	}
	Z = 0
	eo = 0
aU:
	if uint32(bW) <= uint32(Z|1) {
		aR = Z
		ep = eo
		goto aV
	}
	qi = int64(*(*uint16)(unsafe.Add(a, uint32(j+aQ+Z))))
	aR = Z | 2
	ep = qi<<(uint(base.I64_extend_i32_u(Z<<3))%64) | eo
aV:
	if uint32(bW) <= uint32(aR) {
		eq = ek
		bD = el
		er = ep
		es = em
		et = en
		goto f
	}
	qj = int64(*(*uint8)(unsafe.Add(a, uint32(j+(aR+aQ)))))
	eq = ek
	bD = el
	er = qj<<(uint(base.I64_extend_i32_u(aR<<3))%64) | ep
	es = em
	et = en
	goto f
g:
	j1 = eg | base.I64_extend_i32_u(h+4)<<56
	j2 = j1 ^ ef
	by = 16
	j3 = j2 + eh
	j4 = base.I64_rotl(j2, by) ^ j3
	bz = 21
	j5 = bx + ei
	P = 32
	j6 = j4 + base.I64_rotl(j5, P)
	j7 = base.I64_rotl(j4, bz) ^ j6
	bA = 13
	j8 = base.I64_rotl(bx, bA) ^ j5
	j9 = j3 + j8
	ka = j7 + (base.I64_rotl(j9, P) ^ 255)
	kb = base.I64_rotl(j7, by) ^ ka
	bB = 17
	kc = j9 ^ base.I64_rotl(j8, bB)
	kd = j6 ^ j1 + kc
	ke = kb + base.I64_rotl(kd, P)
	kf = base.I64_rotl(kb, bz) ^ ke
	kg = kd ^ base.I64_rotl(kc, bA)
	kh = kg + ka
	ki = kf + base.I64_rotl(kh, P)
	kj = base.I64_rotl(kf, by) ^ ki
	kk = kh ^ base.I64_rotl(kg, bB)
	kl = kk + ke
	km = kj + base.I64_rotl(kl, P)
	kn = base.I64_rotl(kj, bz) ^ km
	ko = base.I64_rotl(kk, bA) ^ kl
	kp = ko + ki
	kq = kn + base.I64_rotl(kp, P)
	kr = base.I64_rotl(ko, bB) ^ kp
	ks = base.I64_rotl(kr, bA) ^ (kr + km)
	kt = ks + kq
	ku = base.I64_rotl(base.I64_rotl(kn, by)^kq, bz) ^ base.I64_rotl(ks, bB) ^ int64(uint64(kt)>>(uint(P)%64)) ^ kt
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cm = base.I32_wrap_i64(ku)
	fk = aL & cm
	aM = fk
	fl = 0
aW:
	ej = *(*int64)(unsafe.Add(a, uint32(cl+aM)))
	kv = ej ^ int64(uint64(ku)>>25)&127*72340172838076673
	kw = (kv ^ -1) & (kv + -72340172838076673) & -9187201950435737472
	if kw == 0 {
		goto aX
	}
	bC = kw
aY:
	aj = cl + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bC)))>>3)+aM)&aL)*28
	mr = *(*int32)(unsafe.Add(a, uint32(aj+-24)))
	if mr != h {
		goto aZ
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aj+-28)))
	mt = m.Env.Memcmp(m, ms, k, h)
	a = m.M
	if mt == 0 {
		goto a0
	}
aZ:
	kx = (bC + -1) & bC
	if kx != 0 {
		bC = kx
		goto aY
	}
aX:
	if ej&(ej<<1)&-9187201950435737472 != 0 {
		goto a1
	}
	fm = fl + 8
	aM = (aM + fm) & aL
	fl = fm
	goto aW
x:
	if 4 <= uint32(bY) {
		goto a2
	}
	X = 0
	ed = 0
a3:
	if uint32(bY) <= uint32(X|1) {
		aK = X
		ee = ed
		goto a4
	}
	qb = int64(*(*uint16)(unsafe.Add(a, uint32(k+aJ+X))))
	aK = X | 2
	ee = qb<<(uint(base.I64_extend_i32_u(X<<3))%64) | ed
a4:
	if uint32(bY) <= uint32(aK) {
		ef = d9
		bx = ea
		eg = ee
		eh = eb
		ei = ec
		goto g
	}
	qc = int64(*(*uint8)(unsafe.Add(a, uint32(k+(aK+aJ)))))
	ef = d9
	bx = ea
	eg = qc<<(uint(base.I64_extend_i32_u(aK<<3))%64) | ee
	eh = eb
	ei = ec
	goto g
h:
	jr = d7 + br
	O = 32
	js = d5 | base.I64_extend_i32_u(i+4)<<56
	jt = js ^ d4
	ju = d6 + jt
	bs = 16
	jv = ju ^ base.I64_rotl(jt, bs)
	jw = base.I64_rotl(jr, O) + jv
	bt = 13
	jx = jr ^ base.I64_rotl(br, bt)
	jy = jx + ju
	bu = 17
	jz = jy ^ base.I64_rotl(jx, bu)
	jA = jw ^ js + jz
	jB = jA ^ base.I64_rotl(jz, bt)
	bv = 21
	jC = jw ^ base.I64_rotl(jv, bv)
	jD = base.I64_rotl(jy, O) ^ 255 + jC
	jE = jB + jD
	jF = jE ^ base.I64_rotl(jB, bu)
	jG = jD ^ base.I64_rotl(jC, bs)
	jH = jG + base.I64_rotl(jA, O)
	jI = jF + jH
	jJ = base.I64_rotl(jF, bt) ^ jI
	jK = base.I64_rotl(jG, bv) ^ jH
	jL = jK + base.I64_rotl(jE, O)
	jM = jJ + jL
	jN = base.I64_rotl(jJ, bu) ^ jM
	jO = base.I64_rotl(jK, bs) ^ jL
	jP = jO + base.I64_rotl(jI, O)
	jQ = base.I64_rotl(jN, bt) ^ (jN + jP)
	jR = base.I64_rotl(jO, bv) ^ jP
	jS = jR + base.I64_rotl(jM, O)
	jT = jQ + jS
	jU = base.I64_rotl(jQ, bu) ^ base.I64_rotl(base.I64_rotl(jR, bs)^jS, bv) ^ int64(uint64(jT)>>(uint(O)%64)) ^ jT
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cg = base.I32_wrap_i64(jU)
	e7 = aE & cg
	aF = e7
	e8 = 0
a5:
	d8 = *(*int64)(unsafe.Add(a, uint32(cf+aF)))
	jV = d8 ^ int64(uint64(jU)>>25)&127*72340172838076673
	jW = (jV ^ -1) & (jV + -72340172838076673) & -9187201950435737472
	if jW == 0 {
		goto a6
	}
	bw = jW
a7:
	ai = cf + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3)+aF)&aE)*28
	mg = *(*int32)(unsafe.Add(a, uint32(ai+-24)))
	if mg != i {
		goto a8
	}
	mh = *(*int32)(unsafe.Add(a, uint32(ai+-28)))
	mi = m.Env.Memcmp(m, mh, l, i)
	a = m.M
	if mi == 0 {
		goto a9
	}
a8:
	jX = (bw + -1) & bw
	if jX != 0 {
		bw = jX
		goto a7
	}
a6:
	if d8&(d8<<1)&-9187201950435737472 != 0 {
		goto ba
	}
	e9 = e8 + 8
	aF = (aF + e9) & aE
	e8 = e9
	goto a5
y:
	if 4 <= uint32(b0) {
		goto bb
	}
	V = 0
	d2 = 0
bc:
	if uint32(b0) <= uint32(V|1) {
		aD = V
		d3 = d2
		goto bd
	}
	p4 = int64(*(*uint16)(unsafe.Add(a, uint32(l+aC+V))))
	aD = V | 2
	d3 = p4<<(uint(base.I64_extend_i32_u(V<<3))%64) | d2
bd:
	if uint32(b0) <= uint32(aD) {
		d4 = dY
		br = dZ
		d5 = d3
		d6 = d0
		d7 = d1
		goto h
	}
	p5 = int64(*(*uint8)(unsafe.Add(a, uint32(l+(aD+aC)))))
	d4 = dY
	br = dZ
	d5 = p5<<(uint(base.I64_extend_i32_u(aD<<3))%64) | d3
	d6 = d0
	d7 = d1
	goto h
be:
	cd = e1
	jb = iC
	dX = iy
	jc = iD
	jd = iE
bf:
	je = *(*int64)(unsafe.Add(a, uint32(l+cd)))
	jf = je ^ jb
	jg = jf + jc
	jh = jd + dX
	ji = jh ^ base.I64_rotl(dX, int64(13))
	jj = jg + ji
	jk = jj ^ base.I64_rotl(ji, int64(17))
	jl = jg ^ base.I64_rotl(jf, int64(16))
	jm = 32
	jn = jl + base.I64_rotl(jh, jm)
	jo = base.I64_rotl(jl, int64(21)) ^ jn
	jp = base.I64_rotl(jj, jm)
	jq = jn ^ je
	ce = cd + 8
	if uint32(ce) < uint32(e2) {
		cd = ce
		jb = jo
		dX = jk
		jc = jp
		jd = jq
		goto bf
	}
	aC = ce
	dY = jo
	dZ = jk
	d0 = jp
	d1 = jq
	goto y
bg:
	cb = eY
	iV = im
	dW = ii
	iW = in
	iX = io
bh:
	iY = *(*int64)(unsafe.Add(a, uint32(k+cb)))
	iZ = iY ^ iV
	i0 = iZ + iW
	i1 = iX + dW
	i2 = i1 ^ base.I64_rotl(dW, int64(13))
	i3 = i0 + i2
	i4 = i3 ^ base.I64_rotl(i2, int64(17))
	i5 = i0 ^ base.I64_rotl(iZ, int64(16))
	i6 = 32
	i7 = i5 + base.I64_rotl(i1, i6)
	i8 = base.I64_rotl(i5, int64(21)) ^ i7
	i9 = base.I64_rotl(i3, i6)
	ja = i7 ^ iY
	cc = cb + 8
	if uint32(cc) < uint32(eZ) {
		cb = cc
		iV = i8
		dW = i4
		iW = i9
		iX = ja
		goto bh
	}
	aJ = cc
	d9 = i8
	ea = i4
	eb = i9
	ec = ja
	goto x
bi:
	b9 = eV
	iF = h5
	dV = h1
	iG = h6
	iH = h7
bj:
	iI = *(*int64)(unsafe.Add(a, uint32(j+b9)))
	iJ = iI ^ iF
	iK = iJ + iG
	iL = iH + dV
	iM = iL ^ base.I64_rotl(dV, int64(13))
	iN = iK + iM
	iO = iN ^ base.I64_rotl(iM, int64(17))
	iP = iK ^ base.I64_rotl(iJ, int64(16))
	iQ = 32
	iR = iP + base.I64_rotl(iL, iQ)
	iS = base.I64_rotl(iP, int64(21)) ^ iR
	iT = base.I64_rotl(iN, iQ)
	iU = iR ^ iI
	ca = b9 + 8
	if uint32(ca) < uint32(eW) {
		b9 = ca
		iF = iS
		dV = iO
		iG = iT
		iH = iU
		goto bj
	}
	aQ = ca
	ek = iS
	el = iO
	em = iT
	en = iU
	goto w
az:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b4 != lX {
		goto z
	}
	lY = m.G0
	v = lY - 16
	m.G0 = v
	b5 = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	lZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e6 = e5 << 1
	if uint32(b5) < uint32(e6) {
		goto bk
	}
	b6 = b5
bl:
	Fn3040(m, v+b5, e5, lZ, b6, 4, 20)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ma != 1 {
		goto bm
	}
	mb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	mc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, mb, mc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = 4
	lK = base.B2i32(uint32(i) < uint32(az))
	if uint32(i) < uint32(az) {
		goto bn
	}
	bZ = az
bo:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lK == 0 {
		goto bp
	}
	U = 0
	dP = 0
bq:
	if uint32(bZ) <= uint32(U|1) {
		aA = U
		dQ = dP
		goto br
	}
	pZ = int64(*(*uint16)(unsafe.Add(a, uint32(l+U))))
	aA = U | 2
	dQ = pZ<<(uint(base.I64_extend_i32_u(U<<3))%64) | dP
br:
	if uint32(bZ) <= uint32(aA) {
		ip = dQ
		goto bs
	}
	p0 = int64(*(*uint8)(unsafe.Add(a, uint32(l+aA))))
	ip = p0<<(uint(base.I64_extend_i32_u(aA<<3))%64) | dQ
bs:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	iq = dR ^ 8387220255154660723
	dS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ir = dS ^ 7816392313619706465
	dT = dR ^ 7237128888997146477
	is = dS ^ 8317987319222330741
	dU = ip<<32 | base.I64_extend_i32_u(i)
	if uint32(i) < uint32(az) {
		d4 = iq
		br = dT
		d5 = dU
		d6 = ir
		d7 = is
		goto h
	}
	it = dU ^ iq
	iu = it + ir
	iv = dT + is
	iw = base.I64_rotl(dT, int64(13)) ^ iv
	ix = iu + iw
	iy = ix ^ base.I64_rotl(iw, int64(17))
	iz = iu ^ base.I64_rotl(it, int64(16))
	iA = 32
	iB = iz + base.I64_rotl(iv, iA)
	iC = base.I64_rotl(iz, int64(21)) ^ iB
	iD = base.I64_rotl(ix, iA)
	iE = iB ^ dU
	e0 = i + -4
	b0 = e0 & 7
	e1 = 4
	e2 = e0 & -8
	if e2 != 0 {
		goto be
	}
	aC = e1
	dY = iC
	dZ = iy
	d0 = iD
	d1 = iE
	goto y
ax:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = 4
	lJ = base.B2i32(uint32(h) < uint32(ax))
	if uint32(h) < uint32(ax) {
		goto bt
	}
	bX = ax
bu:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lJ == 0 {
		goto bv
	}
	T = 0
	dJ = 0
bw:
	if uint32(bX) <= uint32(T|1) {
		ay = T
		dK = dJ
		goto bx
	}
	pW = int64(*(*uint16)(unsafe.Add(a, uint32(k+T))))
	ay = T | 2
	dK = pW<<(uint(base.I64_extend_i32_u(T<<3))%64) | dJ
bx:
	if uint32(bX) <= uint32(ay) {
		h8 = dK
		goto by
	}
	pX = int64(*(*uint8)(unsafe.Add(a, uint32(k+ay))))
	h8 = pX<<(uint(base.I64_extend_i32_u(ay<<3))%64) | dK
by:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	h9 = dL ^ 8387220255154660723
	dM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ia = dM ^ 7816392313619706465
	dN = dL ^ 7237128888997146477
	ib = dM ^ 8317987319222330741
	dO = h8<<32 | base.I64_extend_i32_u(h)
	if uint32(h) < uint32(ax) {
		ef = h9
		bx = dN
		eg = dO
		eh = ia
		ei = ib
		goto g
	}
	ic = dO ^ h9
	id = ic + ia
	ie = dN + ib
	ig = base.I64_rotl(dN, int64(13)) ^ ie
	ih = id + ig
	ii = ih ^ base.I64_rotl(ig, int64(17))
	ij = id ^ base.I64_rotl(ic, int64(16))
	ik = 32
	il = ij + base.I64_rotl(ie, ik)
	im = base.I64_rotl(ij, int64(21)) ^ il
	in = base.I64_rotl(ih, ik)
	io = il ^ dO
	eX = h + -4
	bY = eX & 7
	eY = 4
	eZ = eX & -8
	if eZ != 0 {
		goto bg
	}
	aJ = eY
	d9 = im
	ea = ii
	eb = in
	ec = io
	goto x
aw:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = 4
	lI = base.B2i32(uint32(g) < uint32(av))
	if uint32(g) < uint32(av) {
		goto bz
	}
	bV = av
bA:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lI == 0 {
		goto bB
	}
	S = 0
	dD = 0
bC:
	if uint32(bV) <= uint32(S|1) {
		aw = S
		dE = dD
		goto bD
	}
	pT = int64(*(*uint16)(unsafe.Add(a, uint32(j+S))))
	aw = S | 2
	dE = pT<<(uint(base.I64_extend_i32_u(S<<3))%64) | dD
bD:
	if uint32(bV) <= uint32(aw) {
		hS = dE
		goto bE
	}
	pU = int64(*(*uint8)(unsafe.Add(a, uint32(j+aw))))
	hS = pU<<(uint(base.I64_extend_i32_u(aw<<3))%64) | dE
bE:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	hT = dF ^ 8387220255154660723
	dG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	hU = dG ^ 7816392313619706465
	dH = dF ^ 7237128888997146477
	hV = dG ^ 8317987319222330741
	dI = hS<<32 | base.I64_extend_i32_u(g)
	if uint32(g) < uint32(av) {
		eq = hT
		bD = dH
		er = dI
		es = hU
		et = hV
		goto f
	}
	hW = dI ^ hT
	hX = hW + hU
	hY = dH + hV
	hZ = base.I64_rotl(dH, int64(13)) ^ hY
	h0 = hX + hZ
	h1 = h0 ^ base.I64_rotl(hZ, int64(17))
	h2 = hX ^ base.I64_rotl(hW, int64(16))
	h3 = 32
	h4 = h2 + base.I64_rotl(hY, h3)
	h5 = base.I64_rotl(h2, int64(21)) ^ h4
	h6 = base.I64_rotl(h0, h3)
	h7 = h4 ^ dI
	eU = g + -4
	bW = eU & 7
	eV = 4
	eW = eU & -8
	if eW != 0 {
		goto bi
	}
	aQ = eV
	ek = h5
	el = h1
	em = h6
	en = h7
	goto w
au:
	eT = 0
	goto av
bz:
	bV = g
	goto bA
bB:
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	S = 4
	dD = pS
	goto bC
bt:
	bX = h
	goto bu
bv:
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	T = 4
	dJ = pV
	goto bw
bn:
	bZ = i
	goto bo
bp:
	pY = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	U = 4
	dP = pY
	goto bq
t:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = lW + b1<<4
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = lL
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = lM
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = lN
	*(*int32)(unsafe.Add(a, uint32(aB))) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1 + 1
	goto c
aA:
	b3 = e4
	goto aB
aC:
	lV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = lV
	m.G0 = u + 16
	goto t
z:
	me = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b7 = me + b4*20
	b8 = c + 4
	p1 = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = p2
	mf = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4 + 1
	goto c
bk:
	b6 = e6
	goto bl
bm:
	md = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = b6
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = md
	m.G0 = v + 16
	goto z
bb:
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(l+aC))))
	V = 4
	d2 = p3
	goto bc
A:
	mq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fj+-4))) = mq
	goto c
B:
	p9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ck+-20))) = p9
	fj = ck
	goto A
a9:
	mp = *(*int32)(unsafe.Add(a, uint32(ai+-20)))
	if mp != 0 {
		fj = ai
		goto A
	}
	ck = ai
	goto B
ba:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mj != 0 {
		aG = aE
		n = cf
		aH = e7
		goto bF
	}
	mk = Fn3053(m, b+16, dS, dR)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = fa
	n = ml
	aH = fa & cg
bF:
	p6 = *(*int64)(unsafe.Add(a, uint32(n+aH)))
	jY = p6 & -9187201950435737472
	if jY != 0 {
		j0 = jY
		fc = aH
		goto bG
	}
	ch = 8
	fb = aH
bH:
	ci = (fb + ch) & aG
	p7 = *(*int64)(unsafe.Add(a, uint32(n+ci)))
	jZ = p7 & -9187201950435737472
	if jZ == 0 {
		ch = ch + 8
		fb = ci
		goto bH
	}
	j0 = jZ
	fc = ci
bG:
	fd = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(j0)))>>3) + fc) & aG
	fe = int32(*(*int8)(unsafe.Add(a, uint32(n+fd))))
	if fe < 0 {
		fg = fe
		aI = fd
		goto bI
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(n)))
	ff = int32(uint32(base.I32_wrap_i64(base.I64_ctz(p8&-9187201950435737472))) >> 3)
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(n+ff))))
	fg = mm
	aI = ff
bI:
	fh = int32(uint32(cg) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(n+aI))) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint32(n+(aI+-8)&aG+8))) = uint8(fh)
	cj = 0
	W = n + (cj-aI)*28
	*(*int32)(unsafe.Add(a, uint32(W+-4))) = cj
	*(*int64)(unsafe.Add(a, uint32(W+-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(W+-20))) = cj
	*(*int32)(unsafe.Add(a, uint32(W+-24))) = i
	*(*int32)(unsafe.Add(a, uint32(W+-28))) = l
	mn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mn + fi
	mo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mo - fg&fi
	ck = W
	goto B
a2:
	qa = int64(*(*uint32)(unsafe.Add(a, uint32(k+aJ))))
	X = 4
	ed = qa
	goto a3
C:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fw+-8))) = mB
	goto c
D:
	qg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(cq+-20))) = qg
	fw = cq
	goto C
a0:
	mA = *(*int32)(unsafe.Add(a, uint32(aj+-20)))
	if mA != 0 {
		fw = aj
		goto C
	}
	cq = aj
	goto D
a1:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mu != 0 {
		aN = aL
		o = cl
		aO = fk
		goto bJ
	}
	mv = Fn3053(m, b+16, dM, dL)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = fn
	o = mw
	aO = fn & cm
bJ:
	qd = *(*int64)(unsafe.Add(a, uint32(o+aO)))
	ky = qd & -9187201950435737472
	if ky != 0 {
		kA = ky
		fp = aO
		goto bK
	}
	cn = 8
	fo = aO
bL:
	co = (fo + cn) & aN
	qe = *(*int64)(unsafe.Add(a, uint32(o+co)))
	kz = qe & -9187201950435737472
	if kz == 0 {
		cn = cn + 8
		fo = co
		goto bL
	}
	kA = kz
	fp = co
bK:
	fq = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(kA)))>>3) + fp) & aN
	fr = int32(*(*int8)(unsafe.Add(a, uint32(o+fq))))
	if fr < 0 {
		ft = fr
		aP = fq
		goto bM
	}
	qf = *(*int64)(unsafe.Add(a, uint32(o)))
	fs = int32(uint32(base.I32_wrap_i64(base.I64_ctz(qf&-9187201950435737472))) >> 3)
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(o+fs))))
	ft = mx
	aP = fs
bM:
	fu = int32(uint32(cm) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(o+aP))) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(o+(aP+-8)&aN+8))) = uint8(fu)
	cp = 0
	Y = o + (cp-aP)*28
	*(*int32)(unsafe.Add(a, uint32(Y+-4))) = cp
	*(*int64)(unsafe.Add(a, uint32(Y+-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(Y+-20))) = cp
	*(*int32)(unsafe.Add(a, uint32(Y+-24))) = h
	*(*int32)(unsafe.Add(a, uint32(Y+-28))) = k
	my = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = my + fv
	mz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mz - ft&fv
	cq = Y
	goto D
aT:
	qh = int64(*(*uint32)(unsafe.Add(a, uint32(j+aQ))))
	Z = 4
	eo = qh
	goto aU
E:
	mM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fJ+-12))) = mM
	goto c
F:
	qn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(cw+-20))) = qn
	fJ = cw
	goto E
aR:
	mL = *(*int32)(unsafe.Add(a, uint32(ak+-20)))
	if mL != 0 {
		fJ = ak
		goto E
	}
	cw = ak
	goto F
aS:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mF != 0 {
		aU = aS
		p = cr
		aV = fx
		goto bN
	}
	mG = Fn3053(m, b+16, dG, dF)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = fA
	p = mH
	aV = fA & cs
bN:
	qk = *(*int64)(unsafe.Add(a, uint32(p+aV)))
	k8 = qk & -9187201950435737472
	if k8 != 0 {
		la = k8
		fC = aV
		goto bO
	}
	ct = 8
	fB = aV
bP:
	cu = (fB + ct) & aU
	ql = *(*int64)(unsafe.Add(a, uint32(p+cu)))
	k9 = ql & -9187201950435737472
	if k9 == 0 {
		ct = ct + 8
		fB = cu
		goto bP
	}
	la = k9
	fC = cu
bO:
	fD = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(la)))>>3) + fC) & aU
	fE = int32(*(*int8)(unsafe.Add(a, uint32(p+fD))))
	if fE < 0 {
		fG = fE
		aW = fD
		goto bQ
	}
	qm = *(*int64)(unsafe.Add(a, uint32(p)))
	fF = int32(uint32(base.I32_wrap_i64(base.I64_ctz(qm&-9187201950435737472))) >> 3)
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(p+fF))))
	fG = mI
	aW = fF
bQ:
	fH = int32(uint32(cs) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(p+aW))) = uint8(fH)
	*(*uint8)(unsafe.Add(a, uint32(p+(aW+-8)&aU+8))) = uint8(fH)
	cv = 0
	aa = p + (cv-aW)*28
	*(*int32)(unsafe.Add(a, uint32(aa+-4))) = cv
	*(*int64)(unsafe.Add(a, uint32(aa+-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aa+-20))) = cv
	*(*int32)(unsafe.Add(a, uint32(aa+-24))) = g
	*(*int32)(unsafe.Add(a, uint32(aa+-28))) = j
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mJ + fI
	mK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mK - fG&fI
	cw = aa
	goto F
i:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 17179869184
	am = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ld
	cE = base.I32_wrap_i64(ld)
	if am == fX {
		goto bR
	}
	if am != cE {
		f0 = cE
		goto G
	}
	aZ = b + 352
	m3 = m.G0
	y = m3 - 16
	m.G0 = y
	cF = 4
	fY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m4 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fZ = fY << 1
	if uint32(cF) < uint32(fZ) {
		goto bS
	}
	cG = cF
bT:
	Fn3040(m, y+cF, fY, m4, cG, 4, 20)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if m5 != 1 {
		goto bU
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, m6, m7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cB != mV {
		goto I
	}
	aY = b + 152
	mW = m.G0
	x = mW - 16
	m.G0 = x
	cC = 4
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	mX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fV = fU << 1
	if uint32(cC) < uint32(fV) {
		goto bV
	}
	cD = cC
bW:
	Fn3040(m, x+cC, fU, mX, cD, 4, 8)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if mY != 1 {
		goto bX
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, mZ, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if cx == 0 {
		goto i
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+340))
	m.Env.Free(m, mU)
	a = m.M
	goto i
s:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+340))
	fP = cA + al<<4
	lc = 0
	*(*int64)(unsafe.Add(a, uint32(fP))) = lc
	*(*int64)(unsafe.Add(a, uint32(fP)+8)) = lc
	fQ = al + 1
	if uint32(fO) <= uint32(fQ) {
		fT = cA
		goto H
	}
	fR = fQ << 4
	fS = m.Env.Realloc(m, cA, fR)
	a = m.M
	if fS != 0 {
		fT = fS
		goto H
	}
	Fn194(m, 4, fR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+336))
	fO = mT
	goto s
ap:
	cz = fN
	goto aq
ar:
	mS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cz
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = mS
	m.G0 = w + 16
	goto bY
I:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fW = m2 + cB<<3
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(fW))) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB + 1
	goto i
bV:
	cD = fV
	goto bW
bX:
	m1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cD
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = m1
	m.G0 = x + 16
	goto I
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 536870911 < uint32(a1) {
		goto k
	}
	a2 = a1 << 3
	if 2147483645 <= uint32(a2) {
		goto k
	}
	if a2 != 0 {
		goto bZ
	}
	f9 = 4
	ga = 0
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = a3
	nj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a3 + nj + gb
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = a3 + 8
	qo = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = (qo ^ -1) & -9187201950435737472
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b + 364
	Fn3098(m, b+428, b+376)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if nk != gb {
		goto b1
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+400))
	gc = nl + 1
	if gc != 0 {
		goto b2
	}
	a4 = -1
b3:
	if 107374183 <= uint32(a4) {
		goto k
	}
	gd = 4
	if uint32(gd) < uint32(a4) {
		goto b4
	}
	cM = gd
b5:
	cN = cM * 20
	if cN != 0 {
		goto b6
	}
	ab = 4
	gf = 0
b7:
	cO = b + 432
	nm = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = nm
	qp = *(*int64)(unsafe.Add(a, uint32(cO)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = qq
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gf
	qr = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qv
	cP = b + 456
	cQ = ab
	cR = 20
	r = gg
b8:
	Fn3098(m, b+452, b+216)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if nn != 1 {
		goto b9
	}
	no = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if r != no {
		cX = cQ
		goto J
	}
	a5 = b + 416
	np = *(*int32)(unsafe.Add(a, uint32(b)+240))
	gh = np + 1
	if gh != 0 {
		goto ca
	}
	cS = -1
cb:
	nq = m.G0
	A = nq - 16
	m.G0 = A
	cT = cS + r
	if uint32(cS) <= uint32(cT) {
		goto cc
	}
	gi = 0
	Fn257(m, gi, gi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cJ != nb {
		goto L
	}
	a0 = b + 152
	nc = m.G0
	z = nc - 16
	m.G0 = z
	cK = 4
	f5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	nd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f6 = f5 << 1
	if uint32(cK) < uint32(f6) {
		goto cd
	}
	cL = cK
ce:
	Fn3040(m, z+cK, f5, nd, cL, 4, 8)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ne != 1 {
		goto cf
	}
	nf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, nf, ng)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	if cE == 0 {
		goto j
	}
	na = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.Env.Free(m, na)
	a = m.M
	goto j
G:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+356))
	cI = cH + am*20
	le = 0
	*(*int64)(unsafe.Add(a, uint32(cI))) = le
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = le
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = 0
	f1 = am + 1
	if uint32(f0) <= uint32(f1) {
		f4 = cH
		goto K
	}
	f2 = f1 * 20
	f3 = m.Env.Realloc(m, cH, f2)
	a = m.M
	if f3 != 0 {
		f4 = f3
		goto K
	}
	Fn194(m, 4, f2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	f0 = m9
	goto G
bS:
	cG = fZ
	goto bT
bU:
	m8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cG
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = m8
	m.G0 = y + 16
	goto cg
L:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f7 = ni + cJ<<3
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(f7))) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cJ + 1
	goto j
cd:
	cL = f6
	goto ce
cf:
	nh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cL
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = nh
	m.G0 = z + 16
	goto L
l:
	if dd&1 != 0 {
		goto ch
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(b)+213)))
	if ob&1 != 0 {
		goto ci
	}
ch:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	G = oc
cj:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+372))
	di = *(*int32)(unsafe.Add(a, uint32(b)+368))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+364))
	om = *(*int32)(unsafe.Add(a, uint32(b)+200))
	on = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != on {
		goto M
	}
	bd = b + 152
	oo = m.G0
	H = oo - 16
	m.G0 = H
	dj = 4
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	op = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gP = gO << 1
	if uint32(dj) < uint32(gP) {
		goto ck
	}
	dk = dj
cl:
	Fn3040(m, H+dj, gO, op, dk, 4, 8)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if oq != 1 {
		goto cm
	}
	or = *(*int32)(unsafe.Add(a, uint32(H)+8))
	os = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, or, os)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn194(m, 4, gz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if c9 != 0 {
		dd = c9
		goto l
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+212)))
	if n0&1 == 0 {
		dd = c9
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+160))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if da != n1 {
		gH = 0
		goto O
	}
	bb = b + 152
	n2 = m.G0
	E = n2 - 16
	m.G0 = E
	db = 4
	gF = *(*int32)(unsafe.Add(a, uint32(bb)))
	n3 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gG = gF << 1
	if uint32(db) < uint32(gG) {
		goto co
	}
	dc = db
cp:
	Fn3040(m, E+db, gF, n3, dc, 4, 8)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if n4 != 1 {
		goto cq
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, n5, n6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if a8 != gu {
		gx = gu
		goto Q
	}
	a9 = b + 416
	nL = m.G0
	C = nL - 16
	m.G0 = C
	c2 = 4
	gv = *(*int32)(unsafe.Add(a, uint32(a9)))
	nM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gw = gv << 1
	if uint32(c2) < uint32(gw) {
		goto cr
	}
	c3 = c2
cs:
	Fn3040(m, C+c2, gv, nM, c3, 4, 20)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if nN != 1 {
		goto ct
	}
	nO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, nO, nP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fn194(m, 4, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	Fn194(m, 4, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gt = m.G1
	Fn217(m, gt+202154, 35, gt+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	f8 = m.Env.Malloc(m, a2)
	a = m.M
	if f8 == 0 {
		goto cv
	}
	f9 = f8
	ga = a1
	goto b0
R:
	a7 = gr + c1*20
	*(*int64)(unsafe.Add(a, uint32(a7)+12)) = 0
	nI = m.G10
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = nI
	nJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = nJ
	nK = m.G1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nK + 30301
	gs = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gs
	a8 = gs
	goto P
S:
	a6 = b + 416
	nB = m.G0
	B = nB - 16
	m.G0 = B
	cZ = 4
	gp = *(*int32)(unsafe.Add(a, uint32(a6)))
	nC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gq = gp << 1
	if uint32(cZ) < uint32(gq) {
		goto cw
	}
	c0 = cZ
cx:
	Fn3040(m, B+cZ, gp, nC, c0, 4, 20)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if nD != 1 {
		goto cy
	}
	nE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, nE, nF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	nA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if nA == 2 {
		goto N
	}
	gn = gm
	goto S
b2:
	a4 = gc
	goto b3
b6:
	ge = m.Env.Malloc(m, cN)
	a = m.M
	if ge == 0 {
		goto cu
	}
	ab = ge
	gf = cM
	goto b7
b4:
	cM = a4
	goto b5
b9:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ny == 2 {
		a8 = r
		goto P
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if r == nz {
		gn = r
		goto S
	}
	gr = cQ
	c1 = r
	goto R
J:
	cY = cX + cR
	qw = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cY))) = qw
	nx = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = nx
	qx = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = qx
	gl = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gl
	cQ = cX
	cR = cR + 20
	r = gl
	goto b8
ca:
	cS = gh
	goto cb
cz:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cX = nw
	goto J
cc:
	cU = 4
	gj = *(*int32)(unsafe.Add(a, uint32(a5)))
	nr = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gk = gj << 1
	if uint32(cT) < uint32(gk) {
		goto cA
	}
	cV = cT
cB:
	if uint32(cV) < uint32(cU) {
		goto cC
	}
	cW = cV
cD:
	Fn3040(m, A+cU, gj, nr, cW, 4, 20)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ns != 1 {
		goto cE
	}
	nt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn257(m, nt, nu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	cV = gk
	goto cB
cC:
	cW = cU
	goto cD
cE:
	nv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cW
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = nv
	m.G0 = A + 16
	goto cz
cF:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+420))
	gr = nH
	c1 = gn
	goto R
cw:
	c0 = gq
	goto cx
cy:
	nG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c0
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = nG
	m.G0 = B + 16
	goto cF
Q:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	c5 = c4 + a8*20
	lf = 0
	*(*int64)(unsafe.Add(a, uint32(c5))) = lf
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = lf
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = 0
	gy = a8 + 1
	if uint32(gx) <= uint32(gy) {
		gB = c4
		goto cG
	}
	gz = gy * 20
	gA = m.Env.Realloc(m, c4, gz)
	a = m.M
	if gA == 0 {
		goto cn
	}
	gB = gA
cG:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 != nS {
		goto T
	}
	ba = b + 152
	nT = m.G0
	D = nT - 16
	m.G0 = D
	c7 = 4
	gC = *(*int32)(unsafe.Add(a, uint32(ba)))
	nU = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gD = gC << 1
	if uint32(c7) < uint32(gD) {
		goto cH
	}
	c8 = c7
cI:
	Fn3040(m, D+c7, gC, nU, c8, 4, 8)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if nV != 1 {
		goto cJ
	}
	nW = *(*int32)(unsafe.Add(a, uint32(D)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, nW, nX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	gx = nR
	goto Q
cr:
	c3 = gw
	goto cs
ct:
	nQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = c3
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = nQ
	m.G0 = C + 16
	goto cK
T:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gE = nZ + c6<<3
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(gE))) = 73
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6 + 1
	goto N
cH:
	c8 = gD
	goto cI
cJ:
	nY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = c8
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = nY
	m.G0 = D + 16
	goto T
O:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gI = oa + da<<3
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = n9 + 30
	*(*int32)(unsafe.Add(a, uint32(gI))) = 44
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da + 1
	dd = gH
	goto l
cL:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	gH = n8
	goto O
co:
	dc = gG
	goto cp
cq:
	n7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bb))) = dc
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = n7
	m.G0 = E + 16
	goto cL
ci:
	de = *(*int32)(unsafe.Add(a, uint32(b)+160))
	od = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if de != od {
		goto U
	}
	bc = b + 152
	oe = m.G0
	F = oe - 16
	m.G0 = F
	df = 4
	gJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	of = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gK = gJ << 1
	if uint32(df) < uint32(gK) {
		goto cM
	}
	dg = df
cN:
	Fn3040(m, F+df, gJ, of, dg, 4, 8)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if og != 1 {
		goto cO
	}
	oh = *(*int32)(unsafe.Add(a, uint32(F)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn257(m, oh, oi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gL = ol + de<<3
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = ok + 31
	*(*int32)(unsafe.Add(a, uint32(gL))) = 39
	gM = de + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gM
	G = gM
	goto cj
cM:
	dg = gK
	goto cN
cO:
	oj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dg
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = oj
	m.G0 = F + 16
	goto U
M:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gQ = ou + G<<3
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = om
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 48
	dl = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(b)+211)))
	if ov != 0 {
		goto cP
	}
	ow = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ow | 128
cP:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dl != oy {
		goto V
	}
	be = b + 152
	oz = m.G0
	I = oz - 16
	m.G0 = I
	dm = 4
	gR = *(*int32)(unsafe.Add(a, uint32(be)))
	oA = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gS = gR << 1
	if uint32(dm) < uint32(gS) {
		goto cQ
	}
	dn = dm
cR:
	Fn3040(m, I+dm, gR, oA, dn, 4, 8)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if oB != 1 {
		goto cS
	}
	oC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, oC, oD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	goto M
ck:
	dk = gP
	goto cl
cm:
	ot = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dk
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ot
	m.G0 = H + 16
	goto cT
V:
	oF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gT = oF + dl<<3
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = ox
	*(*int32)(unsafe.Add(a, uint32(gT))) = 52
	do = G + 2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = do
	oG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if do != oH {
		goto W
	}
	bf = b + 152
	oI = m.G0
	J = oI - 16
	m.G0 = J
	dp = 4
	gU = *(*int32)(unsafe.Add(a, uint32(bf)))
	oJ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gV = gU << 1
	if uint32(dp) < uint32(gV) {
		goto cU
	}
	dq = dp
cV:
	Fn3040(m, J+dp, gU, oJ, dq, 4, 8)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if oK != 1 {
		goto cW
	}
	oL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, oL, oM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	goto V
cQ:
	dn = gS
	goto cR
cS:
	oE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = dn
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = oE
	m.G0 = I + 16
	goto cX
W:
	oO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gW = 3
	gX = oO + do<<(uint(gW)%32)
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = oG
	*(*int32)(unsafe.Add(a, uint32(gX))) = 71
	ac = G + gW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+214)))
	if oP != 0 {
		an = ac
		goto X
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oQ != 2 {
		goto cY
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dr = *(*int32)(unsafe.Add(a, uint32(oR)+96))
	if dr == 0 {
		an = ac
		goto X
	}
	oS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+214)) = uint8(oS)
	oT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ac == oT {
		gZ = dr
		goto Y
	}
	du = dr
Z:
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g2 = o2 + ac<<3
	*(*int32)(unsafe.Add(a, uint32(g2)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(g2))) = 51
	g3 = G + 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g3
	an = g3
X:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if o3 == 0 {
		ao = an
		goto aa
	}
	if an != 0 {
		goto cZ
	}
	ao = 0
aa:
	pa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ao != pa {
		goto ab
	}
	bi = b + 152
	pb = m.G0
	N = pb - 16
	m.G0 = N
	dx = 4
	hf = *(*int32)(unsafe.Add(a, uint32(bi)))
	pc = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hg = hf << 1
	if uint32(dx) < uint32(hg) {
		goto c0
	}
	dy = dx
c1:
	Fn3040(m, N+dx, hf, pc, dy, 4, 8)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if pd != 1 {
		goto c2
	}
	pe = *(*int32)(unsafe.Add(a, uint32(N)+8))
	pf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, pe, pf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	goto W
cU:
	dq = gV
	goto cV
cW:
	oN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = dq
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = oN
	m.G0 = J + 16
	goto c3
Y:
	bg = b + 152
	oW = m.G0
	K = oW - 16
	m.G0 = K
	ds = 4
	g0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	oX = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	g1 = g0 << 1
	if uint32(ds) < uint32(g1) {
		goto c4
	}
	dt = ds
c5:
	Fn3040(m, K+ds, g0, oX, dt, 4, 8)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if oY != 1 {
		goto c6
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	o0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, oZ, o0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	oU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+214)) = uint8(oU)
	gY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ac != oV {
		du = gY
		goto Z
	}
	gZ = gY
	goto Y
c7:
	du = gZ
	goto Z
c4:
	dt = g1
	goto c5
c6:
	o1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(bg))) = dt
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = o1
	m.G0 = K + 16
	goto c7
cZ:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dw = 3
	g4 = an << (uint(dw) % 32)
	g5 = g4 + -8
	g6 = (int32(uint32(g5)>>(uint(dw)%32)) + 1) & dw
	if g6 == 0 {
		ha = dv
		goto c8
	}
	g7 = g6 << 3
	bh = dv
c9:
	o4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if o4 != 91 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 45
da:
	g8 = bh + 8
	g9 = g7 + -8
	if g9 != 0 {
		g7 = g9
		bh = g8
		goto c9
	}
	ha = g8
c8:
	if uint32(g5) < 24 {
		goto db
	}
	L = ha
dc:
	o5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if o5 != 91 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 45
dd:
	hb = L + 8
	o6 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if o6 != 91 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = 45
de:
	hc = L + 16
	o7 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if o7 != 91 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = 45
df:
	hd = L + 24
	o8 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if o8 != 91 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = 45
dg:
	he = L + 32
	if he != dv+g4 {
		L = he
		goto dc
	}
db:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ao = o9
	goto aa
ab:
	ph = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(ph+ao<<3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = l8
	if l10 != 0 {
		goto dh
	}
	hh = 8
di:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hh
	hi = m.G1
	if l10 != 0 {
		goto dj
	}
	hj = hi + 206154
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hj
	pi = m.G2
	lg = base.I64_extend_i32_u(pi+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lg | base.I64_extend_i32_u(b+428)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lg | base.I64_extend_i32_u(b+452)
	Fn214(m, b+376, hi+480, b+216)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qy
	e = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 7 < uint32(e) {
		goto dl
	}
	if e == 0 {
		goto a
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if pj != 0 {
		goto dm
	}
	q = 0
b:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+384))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+380))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if hD == -1 {
		dA = hB
		af = hC
		goto ac
	}
	ae = m.Env.Malloc(m, int32(16))
	a = m.M
	if ae != 0 {
		goto dn
	}
	Fn2748(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	goto ab
c0:
	dy = hg
	goto c1
c2:
	pg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bi))) = dy
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = pg
	m.G0 = N + 16
	goto do
dh:
	hh = l11
	goto di
dj:
	hj = l10
	goto dk
dp:
	Fn193(m, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if pG == 0 {
		goto dq
	}
	pH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m.Env.Free(m, pH)
	a = m.M
dq:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if pI == 0 {
		goto dr
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	m.Env.Free(m, pJ)
	a = m.M
dr:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if pK == 0 {
		goto ds
	}
	pL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	m.Env.Free(m, pL)
	a = m.M
ds:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dB == 0 {
		goto ad
	}
	hO = dB * 28 & -8
	if hO+dB == -41 {
		goto ad
	}
	pM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m.Env.Free(m, pM-hO+-32)
	a = m.M
ad:
	m.G0 = b + 480
	return
ae:
	m.Env.Free(m, hN)
	a = m.M
	goto m
n:
	if dh == 0 {
		goto dt
	}
	bq = di
	hL = dh
du:
	pE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(pE) < 2 {
		goto dv
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	m.Env.Free(m, pF)
	a = m.M
dv:
	hM = hL + -1
	if hM != 0 {
		bq = bq + 8
		hL = hM
		goto du
	}
dt:
	if gN == 0 {
		goto m
	}
	hN = di
	goto ae
ac:
	qz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+204)))
	lh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l12
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 96
	pv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = pv
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 262237
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 99
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 262239
	hG = m.Env.PyType_FromSlots(m, b+216)
	a = m.M
	if hG == 0 {
		goto dw
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+210)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(pw)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gN
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(hH)
	if dA != 0 {
		hN = af
		goto ae
	}
	goto m
dx:
	q = bm + ad
	goto b
a:
	Fn421(m, b, b+216)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(b)))
	dA = ps
	af = pt
	goto ac
o:
	if e == ad {
		goto a
	}
	bm = 0
dy:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(f+ad+bm))))
	if pr == 0 {
		goto dx
	}
	hA = bm + 1
	if e-ad != hA {
		bm = hA
		goto dy
	}
	goto a
af:
	bl = hu
dz:
	hv = 16843008
	hw = f + bl
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hw+4)))
	hz = -2139062144
	if (hv-hx|hx)&(hv-hy|hy)&hz != hz {
		ad = bl
		goto o
	}
	dz = bl + 8
	if uint32(dz) <= uint32(ht) {
		bl = dz
		goto dz
	}
	ad = dz
	goto o
dA:
	ht = e + -8
	hu = 0
	goto af
dm:
	hn = 1
	if e == hn {
		goto a
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if pl == 0 {
		q = hn
		goto b
	}
	ho = 2
	if e == ho {
		goto a
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if pm == 0 {
		q = ho
		goto b
	}
	hp = 3
	if e == hp {
		goto a
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if pn == 0 {
		q = hp
		goto b
	}
	hq = 4
	if e == hq {
		goto a
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if po == 0 {
		q = hq
		goto b
	}
	hr = 5
	if e == hr {
		goto a
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if pp == 0 {
		q = hr
		goto b
	}
	hs = 6
	if e == hs {
		goto a
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if pq == 0 {
		q = hs
		goto b
	}
	goto a
dl:
	hk = (f + 3) & -4
	if hk == f {
		goto dA
	}
	bj = hk - f
	bk = 0
dB:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(f+bk))))
	if pk == 0 {
		q = bk
		goto b
	}
	hl = bk + 1
	if bj != hl {
		bk = hl
		goto dB
	}
	hm = e + -8
	if uint32(hm) < uint32(bj) {
		ad = bj
		goto o
	}
	ht = hm
	hu = bj
	goto af
dn:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = hB
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = hC
	*(*int32)(unsafe.Add(a, uint32(ae))) = hD
	hE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(hE)
	pu = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = pu + 526676
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae
	hF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hF
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(l0))) = hF
	goto n
dw:
	bn = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bn == 0 {
		goto dC
	}
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[5])))
	if pz == 2 {
		goto dD
	}
	Fn187(m, b+479)
	a = m.M
dD:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[6])))
	if py == pB {
		goto dp
	}
	bo = b + 304
	hI = 0
	pC = m.G0
	hJ = 48
	d = pC - hJ
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hI)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(hI)
	pD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(pD)
	Fn3039(m, d+36, d+47)
	a = m.M
	qA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(bo)+24)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(bo))) = qD
	m.G0 = d + hJ
dE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bp = b + 304
	qE = *(*int64)(unsafe.Add(a, uint32(bp)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(bp)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qH
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(hK)
	if dA == hK {
		goto n
	}
	m.Env.Free(m, af)
	a = m.M
	goto n
dC:
	Fn189(m, b+304)
	a = m.M
	goto dE
}
func Fn563(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if c != 3 {
		d = Fn615(m, l0)
		a = m.M
		return d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		return l0 + 24
	}
a:
	b = m.G1
	Fn217(m, b+211340, 81, b+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var yu, b, kp, c, yv, yw, yx, yy, yz, yA, yB, yC, cK, cf, bt, kq int32
	var yD, kr, yE, yF, yG, yH, yI, yJ, yK, ez, cg, bu, ks, yL, kt, yM int32
	var yN, yO, yP, yQ, ku, kv, yR, yS, yT, yU, yV, ch, eA, yW, bv, yX int32
	var kw, yY, yZ, y0, y1, kx, ky, eB, y2, eC, y3, y4, at, y5, y6, y7 int32
	var kz, kA, y8, kB, y9, za, zb, zc, zd, ze, eD, kC, zf, eE, zg, eF int32
	var eG, zh, zi, au, zj, zk, zl, kD, kE, zm, kF, zn, zo, zp, zq, eH int32
	var zr, eI, zs, zt, av, zu, zv, zw, kG, kH, zx, kI, zy, zz, zA, zB int32
	var eJ, kJ, zC, eK, zD, kK, kL, zE, zF, zG, eL, kM, zH, eM, zI, kN int32
	var eN, eO, zJ, zK, aw, zL, zM, zN, kO, kP, zO, kQ, zP, zQ, kR, zR int32
	var zS, zT, zU, eP, kS, zV, eQ, zW, kT, eR, bw, kU, zX, zY, kV, kW int32
	var kX, eS, zZ, z0, ax, z1, z2, z3, kY, kZ, z4, k0, z5, z6, k1, eT int32
	var bx, k2, z7, z8, k3, k4, k5, eU, z9, Aa, ay, Ab, Ac, Ad, k6, k7 int32
	var Ae, k8, Af, Ag, cL, Ah, Ai, Aj, k9, Ak, eV, Al, Am, az, An, Ao int32
	var Ap, la, lb, Aq, lc, Ar, As, ld, At, le, Au, Av, Aw, Ax, Ay, lf int32
	var Az, lg, AA, ci, AB, AC, AD, lh, AE, eW, AF, AG, aA, AH, AI, AJ int32
	var li, lj, AK, lk, AL, AM, ll, AN, lm, AO, AP, AQ, ln, AR, lo, AS int32
	var eX, AT, AU, l, AV, eY, AW, Y, lp, eZ, AX, AY, aB, AZ, A0, A1 int32
	var lq, lr, A2, ls, A3, lt, lu, A4, lv, lw, e0, A5, e1, A6, A7, aC int32
	var A8, A9, Ba, lx, ly, Bb, lz, Bc, Bd, Be, e2, Bf, lA, Bg, aD, Bh int32
	var Bi, Bj, lB, lC, Bk, lD, Bl, Bm, Bn, Bo, e3, Bp, Bq, n, Br, e4 int32
	var Bs, Z, lE, e5, Bt, Bu, aE, Bv, Bw, Bx, lF, lG, By, lH, Bz, lI int32
	var lJ, BA, lK, lL, i, BB, BC, BD, lM, BE, e6, BF, BG, BH, aF, BI int32
	var BJ, BK, lN, lO, BL, lP, BM, BN, lQ, BO, lR, BP, cM, BQ, BR, e7 int32
	var e8, BS, e9, lS, cN, lT, BT, BU, fa, BV, BW, fb, lU, BX, lV, BY int32
	var lW, BZ, cO, B0, cP, lX, B1, B2, lY, B3, lZ, B4, B5, B6, B7, cQ int32
	var l5, B8, fc, fd, B9, fe, l6, cR, l7, Ca, Cb, ff, Cc, Cd, fg, l8 int32
	var Ce, l9, Cf, ma, fh, Cg, Ch, mb, Ci, aG, Cj, Ck, Cl, mc, md, Cm int32
	var me, Cn, Co, Cp, cS, cT, mf, aH, mg, Cq, Cr, Cs, Ct, mh, Cu, fi int32
	var Cv, Cw, Cx, aI, Cy, Cz, CA, mi, mj, CB, mk, CC, CD, ml, CE, mm int32
	var CF, cU, CG, CH, fj, fk, CI, fl, mn, cV, mo, CJ, CK, fm, CL, CM int32
	var fn, mp, CN, mq, CO, mr, A, CP, CQ, ms, aJ, cj, CR, fo, CS, J int32
	var mt, mu, CT, aK, CU, CV, CW, CX, CY, mv, CZ, fp, cW, C0, aL, fq int32
	var mw, mx, C1, my, mz, fr, fs, C2, C3, C4, C5, C6, ft, C7, C8, C9 int32
	var Da, mA, mB, mC, mD, mE, mF, fu, Db, Dc, by, Dd, fv, fw, De, fx int32
	var Df, Dg, mG, mH, mI, Dh, Di, mJ, Dj, mK, Dk, ck, mL, Dl, Dm, Dn int32
	var Do, mM, Dp, fy, Dq, Dr, Ds, aM, Dt, Du, Dv, mN, mO, Dw, mP, Dx int32
	var Dy, mQ, Dz, mR, DA, cX, DB, DC, fz, fA, DD, fB, mS, cY, mT, DE int32
	var DF, fC, DG, DH, fD, mU, DI, mV, DJ, mW, B, DK, DL, aN, cl, DM int32
	var fE, DN, K, mX, mY, DO, aO, DP, DQ, DR, DS, DT, mZ, DU, fF, cZ int32
	var DV, aP, fG, m0, m1, DW, m2, m3, fH, fI, DX, DY, DZ, D0, D1, fJ int32
	var D2, D3, D4, D5, m4, m5, m6, m7, m8, m9, fK, D6, D7, bz, D8, fL int32
	var fM, D9, fN, Ea, Eb, na, nb, nc, Ec, Ed, nd, Ee, ne, Ef, C, Eg int32
	var fO, Eh, Ei, Ej, Ek, El, nf, aa, ng, fP, Em, nh, En, aQ, Eo, Ep int32
	var Eq, ni, nj, Er, nk, Es, nl, nm, nn, no, Et, c0, Eu, fQ, fR, Ev int32
	var fS, c1, c2, np, Ew, Ex, fT, Ey, Ez, fU, nq, EA, fV, EB, nr, D int32
	var EC, ED, c3, c4, ns, EE, nt, nu, L, EF, EG, EH, nv, EI, fW, EJ int32
	var EK, EL, aR, EM, EN, EO, nw, nx, EP, ny, EQ, ER, nz, ES, nA, ET int32
	var c5, EU, EV, fX, fY, EW, fZ, nB, c6, nC, EX, EY, f0, EZ, E0, f1 int32
	var nD, E1, nE, E2, nF, E3, E4, nG, f2, E5, nH, c7, nI, E6, f3, E7 int32
	var E8, R, nJ, f4, nK, E9, Fa, Fb, Fc, f5, nL, nM, f6, Fd, Fe, bA int32
	var Ff, f7, f8, Fg, f9, Fh, Fi, nN, Fj, Fk, Fl, Fm, Fn, nO, Fo, Fp int32
	var Fq, Fr, Fs, Ft, nP, ga, c8, nQ, aS, Fu, Fv, Fw, o, Fx, Fy, gb int32
	var gc, Fz, gd, FA, FB, FC, FD, FE, ge, gf, FF, gg, FG, FH, FI, FJ int32
	var FK, FL, FM, nR, FN, FO, FP, FQ, FR, gh, nS, nT, nU, nV, gi, nW int32
	var nX, FS, FT, gj, nY, nZ, n0, n1, FU, n2, FV, n3, FW, ab, FX, FY int32
	var FZ, n4, F0, n5, F1, c9, n6, F2, F3, F4, F5, cm, F6, F7, F8, gk int32
	var F9, Ga, Gb, aT, Gc, Gd, Ge, n7, n8, Gf, n9, Gg, Gh, Gi, da, d int32
	var Gj, Gk, gl, gm, Gl, gn, oa, db, ob, Gm, Gn, gp, Go, Gp, gq, oc int32
	var Gq, od, Gr, oe, of, og, Gs, Gt, gr, oh, oi, gs, oj, ac, ok, gt int32
	var ol, Gu, S, om, Gv, Gw, Gx, aU, Gy, Gz, GA, GB, GC, GD, GE, GF int32
	var GG, on, GH, GI, GJ, GK, GL, GM, oo, gu, dc, op, aV, GN, GO, GP int32
	var p, GQ, GR, gv, gw, GS, gx, GT, GU, GV, GW, GX, gy, gz, GY, gA int32
	var GZ, G3, G7, G8, G9, Ha, Hb, oq, Hc, Hd, He, Hf, Hg, gB, or, os int32
	var ot, ou, Hh, Hi, gC, ov, ow, ox, oy, oz, oA, oB, oC, oD, Hj, Hk int32
	var q, Hl, Hm, oE, oF, gD, Hn, Ho, oG, Hp, aW, Hq, Hr, Hs, oH, oI int32
	var Ht, oJ, Hu, Hv, dd, e, Hw, Hx, gE, gF, Hy, gG, oK, de, oL, Hz int32
	var HA, gH, HB, HC, gI, oM, HD, oN, HE, oO, oP, oQ, oR, oS, HF, HG int32
	var gJ, oT, oU, gK, oV, ad, oW, gL, oX, HH, T, oY, HI, HJ, HK, aX int32
	var HL, HM, HN, HO, HP, HQ, HR, HS, HT, oZ, HU, HV, HW, HX, HY, HZ int32
	var o0, gM, df, o1, aY, H0, H1, H2, r, H3, H4, gN, gO, H5, gP, H6 int32
	var H7, H8, H9, Ia, gQ, gR, Ib, gS, Ic, Id, Ie, If, Ig, Ih, Ii, o2 int32
	var Ij, Ik, Il, Im, In, gT, o3, o4, o5, o6, Io, Ip, gU, o7, o8, o9 int32
	var pa, pb, pc, pd, pe, pf, Iq, Ir, dg, dh, Is, It, Iu, gV, gW, Iv int32
	var gX, pg, di, ph, Iw, Ix, gY, Iy, Iz, gZ, pi, IA, pj, IB, pk, g0 int32
	var IC, ID, pl, IE, aZ, IF, IG, IH, pm, pn, II, po, IJ, IK, IL, IM int32
	var g1, pp, IN, cn, g2, IO, pq, dj, pr, IP, g3, IQ, IR, U, ps, g4 int32
	var pt, IS, IT, IU, IV, g5, pu, pv, g6, IW, IX, bB, IY, g7, g8, IZ int32
	var g9, I0, I1, pw, I2, I3, I4, I5, I6, px, I7, I8, I9, Ja, Jb, Jc int32
	var py, ha, dk, pz, a0, Jd, Je, Jf, s, Jg, Jh, hb, hc, Ji, hd, Jj int32
	var Jk, Jl, Jm, Jn, he, hf, Jo, hg, Jp, Jq, Jr, Js, Jt, Ju, Jv, pA int32
	var Jw, Jx, Jy, Jz, JA, hh, pB, pC, pD, pE, hi, pF, pG, JB, JC, hj int32
	var pH, pI, pJ, pK, JD, pL, JE, pM, JF, ae, JG, JH, pN, JI, hk, JJ int32
	var JK, dl, pO, JL, JM, JN, JO, JP, JQ, pP, pQ, JR, JS, JT, hl, JU int32
	var JV, JW, dm, dn, JX, co, JY, pR, JZ, J0, pS, J1, J2, hm, J3, J4 int32
	var J5, pT, cp, J6, pU, J7, J8, pV, J9, Ka, Kb, pW, bC, pX, Kc, pY int32
	var Kd, pZ, p0, p1, Ke, Kf, hn, Kg, Kh, Ki, p2, p3, Kj, p4, af, Kk int32
	var bD, p5, Kl, Km, Kn, Ko, p6, Kp, bE, p7, p8, Kq, p9, qa, qb, qc int32
	var cq, qd, Kr, Ks, Kt, do, qe, Ku, Kv, Kw, Kx, dp, qf, qg, qh, qi int32
	var Ky, Kz, bF, ho, KA, KB, KC, KD, qj, qk, KE, KF, KG, KH, V, KI int32
	var KJ, KK, KL, KM, KN, KO, KP, ql, qm, KQ, KR, KS, qn, qo, k, KT int32
	var qp, KU, KV, hp, dq, KW, a1, hq, qq, qr, KX, qs, qt, hr, hs, KY int32
	var KZ, K0, K1, K2, ht, K3, K4, hu, K5, K6, K7, K8, K9, dr, La, Lb int32
	var qu, Lc, Ld, hv, qv, ag, qw, qx, hw, W, qy, a2, g, qz, qA, Le int32
	var Lf, Lg, cr, ds, qB, Lh, qC, Li, Lj, qD, Lk, Ll, Lm, Ln, qE, Lo int32
	var Lp, qF, Lq, N, hx, hy, qG, dt, qH, Lr, v, bG, qI, qJ, qK, Ls int32
	var Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, h, LC, LD, LE, hz, qL, LF int32
	var LG, qM, LH, qN, LI, qO, qP, qQ, LJ, LK, LL, du, qR, qS, a3, a4 int32
	var qT, LM, LN, qU, qV, qW, LO, qX, LP, LQ, LR, qY, qZ, q0, q1, LS int32
	var LT, O, LU, LV, hA, dv, LW, a5, hB, q2, q3, LX, q4, q5, hC, hD int32
	var LY, LZ, L0, L7, Ma, hE, Mb, Mc, Md, q6, q7, a6, Me, a7, Mf, hF int32
	var hG, Mg, hH, Mh, Mi, Mj, Mk, Ml, Mm, Mn, q8, Mo, q9, ra, Mp, Mq int32
	var rb, rc, hI, rd, re, rf, rg, dw, dx, rh, ri, rj, rk, dy, rl, rm int32
	var Mr, Ms, rn, ah, Mt, Mu, ro, x, E, F, Mv, Mw, rp, rq, hJ, rr int32
	var rs, rt, ru, rv, rw, cs, bH, rx, ry, Mx, ai, My, rz, Mz, aj, MA int32
	var hK, MB, P, rA, rB, MC, rC, rD, MD, ME, MF, MG, MH, MI, hL, rE int32
	var MJ, hM, MK, rF, ML, bI, MM, rG, MN, MO, hN, MP, MQ, MR, ak, dz int32
	var MS, MT, hO, hP, MU, hQ, rH, dA, rI, MV, MW, hR, MX, MY, hS, rJ int32
	var MZ, rK, M0, rL, M1, M2, hT, M3, M4, M5, a8, M6, M7, M8, rM, rN int32
	var M9, rO, Na, Nb, rP, hU, Nc, Nd, bJ, Ne, hV, hW, Nf, hX, Ng, Nh int32
	var rQ, rR, rS, hY, rT, rU, hZ, rV, Ni, Nj, Nk, dB, rW, rX, dC, rY int32
	var Nl, Nm, Nn, No, rZ, Np, h0, Nq, Nr, a9, Ns, Nt, Nu, r0, r1, Nv int32
	var r2, Nw, Nx, r3, Ny, r4, Nz, h1, NA, r5, NB, NC, ND, NE, r6, NF int32
	var r7, NG, dD, NH, NI, NJ, r8, NK, h2, NL, NM, NN, ba, NO, NP, NQ int32
	var r9, sa, NR, sb, NS, NT, sc, NU, sd, NV, dE, NW, NX, h3, h4, NY int32
	var h5, se, dF, sf, NZ, N0, h6, N1, N2, h7, sg, N3, sh, N4, si, N5 int32
	var N6, sj, h8, N7, N8, bK, N9, h9, ia, Oa, ib, Ob, Oc, sk, Od, Oe int32
	var sl, Of, sm, Og, ic, X, Oh, bL, dG, sn, Oi, so, sp, sq, sr, Oj int32
	var Ok, ss, st, id, ie, Ol, ig, Om, ih, su, sv, On, Oo, Op, sw, Oq int32
	var sx, Or, Os, Ot, Ou, Ov, dH, ct, cu, ii, Ow, Ox, bb, Oy, Oz, OA int32
	var sy, sz, OB, sA, OC, OD, dI, OE, bM, OF, OG, sB, OH, OI, dJ, sC int32
	var sD, sE, OJ, bc, bN, sF, OK, OL, OM, ON, ij, OO, OP, OQ, OR, OS int32
	var sG, sH, OT, OU, sI, OV, OW, OX, ik, OY, OZ, O0, O1, al, il, sJ int32
	var sK, O2, sL, sM, sN, sO, sP, sQ, O3, O4, sR, im, sS, O5, sT, sU int32
	var sV, sW, O6, in, dK, sX, O7, O8, sY, O9, io, sZ, Pa, dL, cv, Pb int32
	var dM, s0, Pc, dN, Pd, ip, dO, Pe, s1, Pf, s2, s3, iq, Pg, Ph, Pi int32
	var bd, Pj, Pk, Pl, s4, s5, Pm, s6, Pn, Po, Pp, cw, G, Pq, Pr, Ps int32
	var s7, s8, s9, ir, ta, Pt, tb, tc, td, Pu, cx, te, tf, Pv, tg, th int32
	var ti, Pw, dP, is, tj, tk, it, tl, Px, am, iu, tm, Py, Pz, tn, bO int32
	var to, PA, tp, PB, tq, tr, ts, PC, dQ, tt, PD, tu, PE, dR, PF, PG int32
	var PH, tv, iv, tw, dS, PI, tx, PJ, dT, PK, ty, PL, tz, PM, PN, iw int32
	var ix, PO, PP, tA, PQ, tB, PR, iy, tC, PS, PT, tD, bP, tE, PU, tF int32
	var PV, tG, tH, tI, PW, PX, tJ, PY, dU, PZ, tK, P0, tL, P1, tM, tN int32
	var P2, P3, tO, an, P4, P5, tP, bQ, tQ, P6, tR, P7, tS, tT, tU, P8 int32
	var P9, Qa, iz, iA, Qb, Qc, iB, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql int32
	var tV, tW, tX, Qm, y, Qn, Qo, iC, Qp, Qq, tY, dV, Qr, Qs, Qt, Qu int32
	var tZ, iD, Qv, Qw, Qx, t0, bR, dW, Qy, Qz, QA, t1, t2, t3, QB, t4 int32
	var QC, QD, t5, bS, dX, QE, QF, QG, t6, dY, cy, QH, QI, t7, t8, t9 int32
	var QJ, iE, QK, dZ, QL, be, iF, ua, QM, ub, iG, QN, QO, QP, QQ, QR int32
	var cz, QS, bT, bU, uc, bf, QT, iH, QU, QV, cA, QW, iI, ud, ue, QX int32
	var QY, iJ, QZ, Q, uf, ug, Q0, bg, Q1, bV, iK, uh, Q2, Q3, Q4, ui int32
	var uj, iL, Q5, uk, cB, ul, um, iM, iN, iO, iP, ao, iQ, un, Q6, Q7 int32
	var Q8, d0, uo, Q9, iR, Ra, d1, Rb, Rc, up, iS, uq, d2, Rd, ur, iT int32
	var iU, Re, Rf, us, Rg, iV, ut, Rh, Ri, Rj, uu, Rk, d3, Rl, uv, Rm int32
	var uw, Rn, d4, Ro, ux, Rp, uy, iW, uz, Rq, z, Rr, Rs, iX, Rt, Ru int32
	var uA, uB, uC, Rv, uD, uE, Rw, bW, uF, Rx, uG, Ry, uH, uI, uJ, Rz int32
	var RA, RB, iY, RC, RD, uK, cC, t, w, uL, iZ, u, d5, d6, d7, uM int32
	var RE, RF, i0, RG, RH, i1, uN, uO, RI, d8, i2, uP, RJ, i3, RK, i4 int32
	var RL, i5, cD, d9, RM, uQ, cE, RN, uR, ea, RO, j, RP, RQ, uS, uT int32
	var RR, RS, uU, RT, i6, RU, RV, RW, RX, uV, RY, bX, uW, RZ, uX, R0 int32
	var uY, uZ, u0, R1, R2, R3, R4, R5, R6, R7, i7, u1, u2, R8, bh, i8 int32
	var u3, u4, R9, u5, u6, i9, ja, Sa, Sb, Sc, Sd, Se, jb, Sf, Sg, Sh int32
	var Si, Sj, Sk, Sl, Sm, Sn, So, Sp, Sq, Sr, Ss, St, jc, u7, u8, Su int32
	var bi, jd, u9, va, Sv, vb, vc, je, jf, Sw, Sx, Sy, Sz, SA, jg, SB int32
	var H, SC, SD, SE, vd, SF, SG, SH, SI, SJ, ve, vf, SK, SL, SM, SN int32
	var SO, SP, SQ, SR, SS, ST, SU, vg, vh, vi, SV, bY, vj, SW, vk, SX int32
	var vl, vm, vn, vo, jh, bZ, vp, SY, SZ, vq, vr, vs, S0, S1, S2, vt int32
	var S3, ji, S4, S5, bj, S6, S7, S8, vu, vv, S9, vw, Ta, Tb, vx, eb int32
	var Tc, Td, vy, b0, ec, Te, Tf, Tg, vz, vA, vB, Th, vC, Ti, Tj, vD int32
	var b1, ed, Tk, Tl, Tm, vE, ap, vF, jj, Tn, To, bk, Tp, Tq, Tr, vG int32
	var vH, Ts, vI, Tt, vJ, vK, Tu, vL, Tv, Tw, vM, vN, Tx, Ty, vO, cF int32
	var Tz, TA, vP, b2, ee, TB, vQ, TC, TD, vR, vS, vT, TE, vU, TF, TG int32
	var vV, b3, ef, TH, vW, TI, TJ, vX, aq, vY, jk, TK, TL, bl, TM, TN int32
	var TO, vZ, v0, TP, v1, TQ, v2, v3, TR, v4, v5, TS, TT, b4, TU, cG int32
	var jl, jm, TV, TW, TX, TY, v6, v7, TZ, T1, cH, cI, T2, T3, T4, T5 int32
	var T6, T7, T8, eg, T9, Ua, v8, v9, eh, wa, wb, jn, wc, wd, we, wf int32
	var jo, Ub, wg, wh, Uc, Ud, Ue, Uf, Ug, jp, Uh, Ui, b5, Uj, jq, jr int32
	var Uk, js, Ul, Um, wi, ei, wj, wk, wl, b6, wm, Un, wn, Uo, wo, wp int32
	var wq, Up, Uq, Ur, Us, wr, b7, ws, Ut, wt, Uu, wu, wv, ww, Uv, Uw int32
	var wx, Ux, Uy, Uz, wy, wz, jt, ju, wA, UA, wB, UB, wC, UC, UD, UE int32
	var UF, ej, wD, wE, ek, wF, wG, wH, wI, wJ, b8, wK, UG, wL, UH, wM int32
	var wN, wO, UI, UJ, UK, UL, UM, jv, wP, jw, UN, UO, b9, UP, jx, jy int32
	var UQ, jz, UR, US, wQ, wR, wS, wT, wU, wV, wW, wX, jA, UT, jB, wY int32
	var wZ, w0, UU, jC, w1, jD, UV, UW, ca, UX, jE, jF, UY, jG, UZ, U0 int32
	var w2, w3, w4, w5, w6, w7, jH, U1, jI, w8, U2, w9, jJ, xa, ar, jK int32
	var cb, xb, bm, U3, xc, xd, jL, U4, U5, cc, U6, jM, jN, U7, jO, U8 int32
	var U9, xe, Va, Vb, Vc, Vd, Ve, Vf, Vg, Vh, Vi, Vj, Vk, xf, Vl, jP int32
	var el, Vm, bn, jQ, xg, xh, Vn, xi, xj, jR, jS, Vo, Vp, Vq, Vr, Vs int32
	var jT, Vt, Vu, Vv, Vw, xk, xl, xm, xn, em, en, xo, xp, xq, xr, xs int32
	var xt, xu, xv, xw, xx, Vx, Vy, Vz, bo, as, jU, xy, VA, VB, xz, xA int32
	var jV, VC, VD, cd, VE, jW, jX, VF, jY, VG, VH, xB, VI, VJ, VK, VL int32
	var VM, VN, VO, VP, VQ, VR, VS, xC, eo, bp, VT, bq, VU, VV, jZ, j0 int32
	var VW, j1, VX, VY, VZ, V0, V1, V2, V3, V4, xD, V5, V6, V7, j2, xE int32
	var xF, xG, xH, j3, xI, xJ, xK, j4, xL, xM, j5, ep, xN, j6, j7, V8 int32
	var j8, xO, V9, Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, xP, eq, br int32
	var Wk, bs, Wl, Wm, j9, ka, Wn, kb, Wo, Wp, Wq, Wr, Ws, Wt, Wu, Wv int32
	var xQ, Ww, Wx, Wy, kc, xR, xS, xT, xU, kd, xV, xW, xX, xY, xZ, Wz int32
	var ke, x0, kf, WA, WB, ce, WC, kg, kh, WD, ki, WE, WF, x1, WG, WH int32
	var WI, WJ, WK, kj, WL, x2, er, es, et, WM, x3, x4, eu, ev, ew, WN int32
	var x5 int32
	var WO, WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ, W0, W1, W2, W3 int64
	var W4, W5, W6, W7, W8, W9, Xa, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj int64
	var Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, Xw, Xx, Xy, Xz int64
	var XA, XB, XC, x6, XD, XE, XF, XG, XH, XI, x7, XJ, XK, XL, XM, XN int64
	var XO, x8, XP, XQ, XR, XS, XT, XU, XV, x9, XW, XX, XY, XZ, ya, X0 int64
	var X1, X2, X3, X4, X5, X6, X7, X8, X9, Ya, yb, Yb, Yc, Yd, Ye, yc int64
	var Yf, Yg, Yh, Yi, Yj, Yk, Yl, Ym, Yn, Yo, Yp, Yq, Yr, Ys, Yt, yd int64
	var Yu, Yv, Yw, Yx, Yy, Yz, YA, YB, YC, YD, YE, YF, YG, ye, YH, YI int64
	var YJ, YK, YL, YM, YN, YO, YP, YQ, YR, YS, YT, YU, YV, yf, YW, YX int64
	var YY, YZ, Y0, Y1, Y2, yg, Y3, Y4, Y5, Y6, Y7, Y8, Y9, Za, Zb, Zc int64
	var Zd, Ze, yh, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp, Zq, Zr int64
	var Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG, ZH int64
	var ZI, ZJ, ZK, ZL, ZM, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX int64
	var ZY, ZZ, Z0, Z1, Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9, aaa, yi, yj, yk int64
	var aab, aac, aad, aae, aaf, aag, aah, aai, aaj, aak, aal, aam, aan, yl, aao, aap int64
	var aaq, aar, ym, aas, aat, aau, aav, aaw, yn, aax, aay, aaz, aaA, aaB, aaC, aaD int64
	var aaE, kk, aaF, aaG, aaH, yo, aaI, aaJ, aaK, aaL, aaM, aaN, aaO, aaP, kl, aaQ int64
	var aaR, aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5, aa6 int64
	var aa7, aa8, aa9, aba, abb, abc, abd, abe, abf, km, yp, kn, ex, yq, ko, ey int64
	var abg, abh, abi, abj, abk, abl, abm, abn, abo, abp, abq, abr, abs, yr, abt, abu int64
	var abv, abw, abx, aby, abz, abA, abB, abC, abD, abE, abF, abG, abH, abI, abJ, abK int64
	var abL, abM, abN, abO, abP, ys, abQ, abR, abS, abT, abU, abV, abW, abX, abY, abZ int64
	var ab0, ab1, ab2, ab3, ab4, ab5, ab6, I, f, ab7, yt, ab8, ab9, aca, acb, acc int64
	var acd, ace, acf, acg, ach, aci, acj, ack, acl, acm, acn, aco, acp, acq, acr, acs int64
	var act, acu, acv, acw, acx, acy, acz, acA, acB, acC, acD, acE, acF, acG, acH, acI int64
	var acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS, acT, acU, acV, acW, acX, acY int64
	var acZ, ac0, ac1, ac2, ac3, ac4, ac5, ac6, ac7, ac8, ac9, ada, adb, adc, add, ade int64
	var adf, adg, adh, adi, adj, adk, adl, adm, adn, ado, adp, adq, adr, ads, adt, adu int64
	var adv, adw, adx, ady, adz, adA, adB, adC, adD int64
	var cJ float64
	_, _, _, _, _ = PK, PZ, Rl, Ro, T1
	yu = m.G0
	b = yu - 480
	m.G0 = b
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	c = l1
cN:
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch yv {
	default:
	case 1:
		goto cO
	case 2:
		goto cP
	case 3:
		goto cQ
	case 4:
		goto cR
	case 5:
		goto cS
	case 6:
		goto cT
	case 7:
		goto cU
	case 8:
		goto cV
	case 9:
		goto cW
	case 10:
		goto cX
	case 11:
		goto cY
	case 12:
		goto cZ
	case 13:
		goto c0
	case 14:
		goto c1
	case 15:
		goto c2
	case 16:
		goto c3
	case 17:
		goto c4
	case 18:
		goto c5
	case 19:
		goto c6
	case 20:
		goto c7
	case 21:
		goto c8
	case 22:
		goto c9
	case 23:
		goto da
	case 24:
		goto db
	case 25:
		goto dc
	case 26:
		goto dd
	case 27:
		goto de
	case 28:
		goto df
	case 29:
		goto dg
	case 30:
		goto dh
	case 31:
		goto di
	case 32:
		goto dj
	case 33:
		goto dk
	case 34:
		goto dl
	case 35:
		goto dm
	case 36:
		goto dn
	case 37:
		goto do
	case 38:
		goto dp
	case 39:
		goto dq
	case 40:
		goto dr
	case 41:
		goto ds
	case 42:
		goto dt
	case 43:
		goto du
	case 44:
		goto dv
	case 45:
		goto dw
	case 46:
		goto dx
	case 47:
		goto dy
	case 48:
		goto dz
	}
	Fn529(m, b+432, c+4, l2, l4)
	a = m.M
	yw = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if yw != 1 {
		goto dA
	}
	WO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = WO
	WP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = WP
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = WR
	yx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn530(m, b+248, b+64, yx, yy, l4)
	a = m.M
	yz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if yz == 0 {
		goto dB
	}
	WS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = WS
	WT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = WT
	WU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = WU
	WV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = WV
	Fn623(m, b+232, b+392)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yA
	WW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = WW
a:
	m.G0 = b + 480
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = yB
	adD = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = eu
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = ev
	WN = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = WN + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = adD
	x5 = b + 392
	Fn669(m, l0, ew+8, x5, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, x5)
	a = m.M
	goto a
w:
	if cf != 0 {
		goto dC
	}
	eu = 0
	ev = bt
	ew = cK
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = yJ
	adC = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = er
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = es
	WM = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = WM + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = adC
	x3 = b + 392
	Fn669(m, l0, et+8, x3, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, x3)
	a = m.M
	goto a
x:
	if cg != 0 {
		goto dD
	}
	er = 0
	es = bu
	et = ez
	goto l
y:
	WL = *(*int32)(unsafe.Add(a, uint32(kj)))
	c = WL + 8
	goto cN
g:
	WJ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if WJ == -1 {
		goto dE
	}
	WK = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = WK
	adB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = adB
	goto a
m:
	WG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn620(m, b+248, WG+8, l2, l3, l4)
	a = m.M
	WH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if WH == -1 {
		goto dF
	}
	WI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = WI
	adA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = adA
	goto g
ab:
	Fn335(m, b+248)
	a = m.M
	goto a
ac:
	Fn633(m, b+248)
	a = m.M
	goto a
ad:
	Fn637(m, b+248)
	a = m.M
	goto a
z:
	if cO == 0 {
		goto ae
	}
	xK = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < xK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = xK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = B0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	j4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j4 {
		xM = j4
		goto dG
	}
	xL = j4 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = xL
	xM = xL
dG:
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j5 == 0 {
		ke = xM
		goto af
	}
	ep = b + 256
	xN = 0
	j6 = xN
	j7 = xN
dH:
	V8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(V8+j6)))
	xO = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < xO {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = xO + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j8
	Fn520(m, b+248, b+392, j7)
	a = m.M
	V9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if V9 == 0 {
		goto dJ
	}
	ads = *(*int64)(unsafe.Add(a, uint32(ep)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ads
	adt = *(*int64)(unsafe.Add(a, uint32(ep)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = adt
	adu = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = adv
	Fn623(m, b+64, b+432)
	a = m.M
	adw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Wa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Wa
	*(*int64)(unsafe.Add(a, uint32(l0))) = adw
dK:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	xR = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < xR {
		goto ag
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = xS
	if xS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
ag:
	xT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < xT {
		goto ah
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = xU
	if xU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	Fn411(m, b+392)
	a = m.M
	goto a
A:
	if cS == 0 {
		goto ai
	}
	xw = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < xw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = xw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l5
	xx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xx
	Vx = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn410(m, b+248, Vx)
	a = m.M
	Vy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Vy != xx {
		goto dL
	}
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac6
	ac7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac8
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac9
	Fn623(m, b+392, b+432)
	a = m.M
	ada = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Vz = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Vz
	*(*int64)(unsafe.Add(a, uint32(l0))) = ada
	Fn411(m, b+64)
	a = m.M
	goto a
B:
	if c3 == 0 {
		goto aj
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < w9 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = w9 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 8
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jJ
	xa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < xa {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = xa + 1
dM:
	ar = b + 256
	jK = jJ
	cb = EC
dN:
	Fn297(m, b+248, C)
	a = m.M
	xb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xb == 2 {
		goto dO
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	acP = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = acP
	acQ = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = acQ
	acR = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = acR
	acS = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = acS
	if xb&1 == 0 {
		goto dP
	}
	acT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = acT
	acU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = acU
	acV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = acW
	Fn623(m, b+432, b+248)
	a = m.M
	acX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	U3 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U3
	*(*int64)(unsafe.Add(a, uint32(l0))) = acX
C:
	xm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < xm {
		goto ak
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = xn
	if xn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	Fn411(m, b+64)
	a = m.M
	goto a
dQ:
	acK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = acL
	acM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = acM
	acN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = acN
	Fn623(m, b+392, b+432)
	a = m.M
	acO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	U2 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U2
	*(*int64)(unsafe.Add(a, uint32(l0))) = acO
	goto a
n:
	w5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < w5 {
		goto al
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = w6
	if w6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	w7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= w7 {
		goto a
	}
	jH = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jH
	if jH != 0 {
		jI = jH
		goto dR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	U1 = *(*int32)(unsafe.Add(a, uint32(d)))
	jI = U1
dR:
	if 1073741823 < jI {
		goto a
	}
	w8 = jI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w8
	if w8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
am:
	if 1073741823 < jC {
		goto an
	}
	w1 = jC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w1
	if w1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	acJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = acJ
	jD = b + 248
	UV = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if UV == 1 {
		goto dS
	}
	UW = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+1)))
	if UW == 0 {
		goto dT
	}
	ca = *(*int32)(unsafe.Add(a, uint32(jD)+4))
	UX = *(*int32)(unsafe.Add(a, uint32(ca)))
	jE = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if UX != jE {
		jG = jE
		goto dU
	}
	jF = 1
	Fn255(m, ca, jE, jF, jF, jF)
	a = m.M
	UY = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	jG = UY
dU:
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = jG + 1
	UZ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	U0 = 125
	*(*uint8)(unsafe.Add(a, uint32(UZ+jG))) = uint8(U0)
dT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	w3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w3 {
		goto a
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w4
	if w4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
dV:
	UU = *(*int32)(unsafe.Add(a, uint32(d)))
	jC = UU
	goto am
o:
	wV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < wV {
		goto ao
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wW
	if wW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	wX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= wX {
		goto D
	}
	jA = wX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jA
	if jA != 0 {
		jB = jA
		goto dW
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	UT = *(*int32)(unsafe.Add(a, uint32(e)))
	jB = UT
dW:
	if 1073741823 < jB {
		goto D
	}
	wY = jB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wY
	if wY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	wZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < wZ {
		goto a
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = w0
	if w0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
ap:
	if 1073741823 < jv {
		goto aq
	}
	wP = jv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wP
	if wP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	acI = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = acI
	jw = b + 248
	UN = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	if UN == 1 {
		goto dX
	}
	UO = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+1)))
	if UO == 0 {
		goto dY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	UP = *(*int32)(unsafe.Add(a, uint32(b9)))
	jx = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if UP != jx {
		jz = jx
		goto dZ
	}
	jy = 1
	Fn255(m, b9, jx, jy, jy, jy)
	a = m.M
	UQ = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	jz = UQ
dZ:
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = jz + 1
	UR = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	US = 125
	*(*uint8)(unsafe.Add(a, uint32(UR+jz))) = uint8(US)
dY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	wR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < wR {
		goto ar
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wS
	if wS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	wT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < wT {
		goto a
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = wU
	if wU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
d0:
	UM = *(*int32)(unsafe.Add(a, uint32(e)))
	jv = UM
	goto ap
b:
	UK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if UK == -1 {
		goto d1
	}
	UL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = UL
	acH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acH
	goto a
E:
	wJ = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	b8 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	wK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wK {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = wK + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b8
	UG = Fn318(m, wJ, l2, b+392)
	a = m.M
	wL = UG & 255
	if wL != 39 {
		wM = wL
		goto d3
	}
	UH = Fn319(m, wJ, l2)
	a = m.M
	wM = UH & 255
d3:
	wN = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wN {
		goto as
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = wO
	if wO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
as:
	Fn671(m, b+248, wM, l2, l3, l4)
	a = m.M
	UI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if UI == -1 {
		goto d4
	}
	UJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UJ
	acG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = acG
	goto b
F:
	ju = *(*int32)(unsafe.Add(a, uint32(dm)))
	wA = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < wA {
		wB = ju
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = wA + 1
	UA = *(*int32)(unsafe.Add(a, uint32(dm)))
	wB = UA
d5:
	UB = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < wC {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = wC + 1
d6:
	UC = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = dn
	UD = *(*int32)(unsafe.Add(a, uint32(jt)))
	Fn620(m, b+248, UD+8, b+232, l3, l4)
	a = m.M
	UE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if UE == -1 {
		goto d7
	}
	UF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UF
	acF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = acF
d8:
	ej = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = UC
	if ej == 0 {
		goto G
	}
	wD = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < wD {
		goto G
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = wE
	if wE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
G:
	ek = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = UB
	if ek == 0 {
		goto H
	}
	wF = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < wF {
		goto H
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = wG
	if wG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
H:
	wH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < wH {
		goto b
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = wI
	if wI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto b
at:
	jt = c + 20
	goto F
I:
	if KA == 0 {
		goto b
	}
	if ho == 0 {
		goto d9
	}
	wx = *(*int32)(unsafe.Add(a, uint32(bF)))
	if wx == 0 {
		goto ea
	}
	m.T0[wx].(func(*base.Module, int32))(m, ho)
	a = m.M
ea:
	Ux = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if Ux == 0 {
		goto b
	}
	m.Env.Free(m, ho)
	a = m.M
	goto b
J:
	wr = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	b7 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ws {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ws + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b7
	Ut = Fn318(m, wr, l2, b+248)
	a = m.M
	wt = Ut & 255
	if wt != 39 {
		wu = wt
		goto ec
	}
	Uu = Fn319(m, wr, l2)
	a = m.M
	wu = Uu & 255
ec:
	wv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < wv {
		goto au
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ww
	if ww != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
au:
	Fn671(m, b+248, wu, l2, l3, l4)
	a = m.M
	Uv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Uv == -1 {
		goto ed
	}
	Uw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uw
	acE = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = acE
	goto I
d:
	Ur = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Ur == -1 {
		goto ee
	}
	Us = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Us
	acD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acD
	goto a
K:
	wl = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	wm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < wm {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = wm + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b6
	Un = Fn318(m, wl, l2, b+392)
	a = m.M
	wn = Un & 255
	if wn != 39 {
		wo = wn
		goto eg
	}
	Uo = Fn319(m, wl, l2)
	a = m.M
	wo = Uo & 255
eg:
	wp = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < wp {
		goto av
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = wq
	if wq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
av:
	Fn671(m, b+248, wo, l2, l3, l4)
	a = m.M
	Up = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Up == -1 {
		goto eh
	}
	Uq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Uq
	acC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acC
	goto d
e:
	ei = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = qo
	if ei == 0 {
		goto d
	}
	wj = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < wj {
		goto d
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = wk
	if wk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto d
aw:
	Ub = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ub == 0 {
		goto ax
	}
	wg = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if uint32(wg) <= uint32(jo) {
		goto ax
	}
	wh = b + 248
	Uc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ud = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Fn581(m, wh, wg, jo, Uc, Ud)
	a = m.M
	Fn626(m, b+48, wh)
	a = m.M
	goto e
ay:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wc = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < wc {
		goto az
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = wd
	if wd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
az:
	we = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < we {
		goto e
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = wf
	if wf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
p:
	Fn686(m, b+200)
	a = m.M
	goto ay
ei:
	acw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = acx
	acy = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = acy
	acz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = acz
	Fn626(m, b+48, b+392)
	a = m.M
	goto e
ej:
	T6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	T7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Fn580(m, b+248, T6, T7, V)
	a = m.M
	T8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if T8 != 0 {
		goto ek
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	Fn620(m, b+248, k+8, b+64, l3, l4)
	a = m.M
	T9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if T9 == -1 {
		goto el
	}
	Ua = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ua
	acr = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acr
em:
	v8 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < v8 {
		goto e
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = v9
	if v9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	goto e
dg:
	vO = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(vO)+uint32(_consts[7]))))
	if Tz != 3 {
		goto en
	}
	vR = vO + 511776
eo:
	vS = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	vT = *(*int32)(unsafe.Add(a, uint32(vR)))
	if vS == vT {
		goto aA
	}
	TE = m.Env.PyType_IsSubtype(m, vS, vT)
	a = m.M
	if TE != 0 {
		goto aA
	}
	vU = m.G1
	TF = int32(*(*uint8)(unsafe.Add(a, uint32(vU)+uint32(_consts[7]))))
	if TF != 3 {
		goto ep
	}
	vX = vU + 511776
eq:
	aq = *(*int32)(unsafe.Add(a, uint32(vX)))
	vY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < vY {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = vY + 1
er:
	jk = b + 248
	TK = m.G1
	TL = m.G0
	bl = TL - 16
	m.G0 = bl
	TM = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	TN = m.G15
	if cF == TN {
		goto es
	}
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if TO&255 != 0 {
		goto et
	}
	if TM != 0 {
		goto eu
	}
	vZ = 0
ev:
	Fn594(m, l4+144, vZ, TK+42339, 3, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk))) = -1
aB:
	m.G0 = bl + 16
	TQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if TQ != -1 {
		goto ew
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	v2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < v2 {
		goto a
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = v3
	if v3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
dh:
	vx = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	Tc = int32(*(*uint8)(unsafe.Add(a, uint32(vx)+uint32(_consts[8]))))
	if Tc != 3 {
		goto ex
	}
	vz = vx + 513256
ey:
	vA = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(vz)))
	if vA == vB {
		goto aC
	}
	Th = m.Env.PyType_IsSubtype(m, vA, vB)
	a = m.M
	if Th != 0 {
		goto aC
	}
	vC = m.G1
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(vC)+uint32(_consts[8]))))
	if Ti != 3 {
		goto ez
	}
	vE = vC + 513256
eA:
	ap = *(*int32)(unsafe.Add(a, uint32(vE)))
	vF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < vF {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = vF + 1
eB:
	jj = b + 248
	Tn = m.G1
	To = m.G0
	bk = To - 16
	m.G0 = bk
	Tp = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Tq = m.G15
	if eb == Tq {
		goto eC
	}
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Tr&255 != 0 {
		goto eD
	}
	if Tp != 0 {
		goto eE
	}
	vG = 0
eF:
	Fn594(m, l4+144, vG, Tn+43233, 14, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj))) = -1
aD:
	m.G0 = bk + 16
	Tt = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Tt != -1 {
		goto eG
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	vJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < vJ {
		goto a
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = vK
	if vK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
di:
	vo = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	jh = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	vp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < vp {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = vp + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bZ
	SY = Fn535(m, vo, l2, b+248, 33)
	a = m.M
	if SY&255 != 2 {
		vq = 0
		goto eI
	}
	SZ = Fn319(m, vo, l2)
	a = m.M
	vq = base.B2i32(SZ&255 != 33)
eI:
	vr = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < vr {
		goto aE
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = vs
	if vs != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aE:
	if vq != 0 {
		goto eJ
	}
	Fn392(m, b+248, l2)
	a = m.M
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if S0 == 0 {
		goto eK
	}
	acj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = acj
	ack = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ack
	acl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = acl
	acm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = acm
	Fn623(m, b+392, b+432)
	a = m.M
	acn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S1
	*(*int64)(unsafe.Add(a, uint32(l0))) = acn
	goto a
dj:
	vi = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	SV = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = *(*int32)(unsafe.Add(a, uint32(SV)+4))
	vj = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < vj {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = vj + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bY
	SW = Fn318(m, vi, l2, b+248)
	a = m.M
	vk = SW & 255
	if vk != 39 {
		vl = vk
		goto eM
	}
	SX = Fn319(m, vi, l2)
	a = m.M
	vl = SX & 255
eM:
	vm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < vm {
		goto aF
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = vn
	if vn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aF:
	Fn671(m, l0, vl, l2, l3, l4)
	a = m.M
	goto a
dk:
	Sg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch Sg {
	case 0, 2:
		goto eN
	default:
	}
	Sh = *(*int32)(unsafe.Add(a, uint32(l2)))
	Si = m.G15
	if Sh == Si {
		goto eO
	}
eN:
	Sj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Sk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Sl = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn567(m, b+64, Sj, Sk, Sl)
	a = m.M
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Sm == -1 {
		goto eP
	}
	Sn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = Sn
	acb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = acb
	So = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(So+33)<<32 | base.I64_extend_i32_u(b+432)
	Sp = m.G1
	Fn214(m, b+248, Sp+3861, b+392)
	a = m.M
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Sq == 0 {
		goto eQ
	}
	Sr = *(*int32)(unsafe.Add(a, uint32(b)+436))
	m.Env.Free(m, Sr)
	a = m.M
eQ:
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ss
	acc = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acc
	goto a
dl:
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch R1 {
	case 0, 2:
		goto eR
	default:
	}
	R2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	R3 = m.G15
	if R2 == R3 {
		goto eS
	}
eR:
	R4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn685(m, b+248, R4, l3)
	a = m.M
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if R5 == -1 {
		goto eT
	}
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R6
	aca = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aca
	goto a
dm:
	if kp&1 != 0 {
		goto eU
	}
	kj = c + 12
	goto y
dn:
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+196)))
	if Rz != 0 {
		goto eV
	}
	RA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn669(m, l0, RA+8, l2, l3, l4)
	a = m.M
	goto a
do:
	if kp&1 != 0 {
		goto eW
	}
	kj = c + 16
	goto y
dp:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	ul = 1
	if uint32(ul) < uint32(cB) {
		goto eX
	}
	um = ul
eY:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(um)
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iO = iN << 2
	iP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iN == iM {
		goto aG
	}
	ao = b + 152
	iQ = iP
	un = iO
eZ:
	Q6 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	Fn522(m, b+144, Q6+8, l2, l4)
	a = m.M
	Q7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Q7 != 0 {
		goto e0
	}
	Q8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	uA = Q8
	uB = cB
e1:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(uB)
	uC = b + 248
	Fn560(m, uC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = uA
	ab1 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	Rv = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Rv + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab1
	uD = b + 432
	Fn666(m, l0, uD, l3, l4)
	a = m.M
	Fn367(m, uC)
	a = m.M
	Fn402(m, uD)
	a = m.M
	goto a
dq:
	Pp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = Fn554(m, Pp, cw)
	a = m.M
	if G == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = G
	Pq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Pr = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn555(m, b+248, Pq, Pr, b+432)
	a = m.M
	Ps = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ps == 0 {
		goto e2
	}
	abh = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = abh
	abi = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = abi
	abj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = abj
	abk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = abk
	s7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < s7 {
		goto r
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = s8
	if s8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	abB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = abB
	abC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = abC
	abD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = abD
	abE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = abE
	tW = b + 432
	tX = 0
	Qm = m.G0
	y = Qm - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = tX
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967296
	Qn = m.G1
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Qn + 518148
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = y
	Qo = Fn438(m, b+248, y+12)
	a = m.M
	if Qo == tX {
		goto e3
	}
	iC = m.G1
	Fn223(m, iC+461977, 55, y+31, iC+495508, iC+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	ik = *(*int32)(unsafe.Add(a, uint32(l2)))
	OY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn553(m, b+248, c+4, ik, OY)
	a = m.M
	aba = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if aba != 1 {
		goto e4
	}
	abb = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = abb
	abc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = abc
	abd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = abd
	abe = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = abe
	Fn623(m, b+392, b+432)
	a = m.M
	OZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	abf = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = abf
	*(*int32)(unsafe.Add(a, uint32(l0))) = OZ
	goto a
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 13
	ij = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ij + 55250
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ij + 55263
	OO = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 479
	if OO != 2 {
		goto e5
	}
	OP = m.G1
	sG = OP + 604600
e6:
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if sH == 0 {
		goto e7
	}
	OT = *(*int32)(unsafe.Add(a, uint32(l2)))
	OU = *(*int32)(unsafe.Add(a, uint32(sG)))
	if OT != OU {
		goto e8
	}
e7:
	sI = b + 248
	OV = m.G1
	Fn655(m, sI, OV+42720, 37)
	a = m.M
	Fn656(m, b+432, sI)
	a = m.M
	OW = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OW
	aa4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa4
	goto a
dt:
	bc = m.Env.Malloc(m, int32(38))
	a = m.M
	if bc == 0 {
		goto e9
	}
	bN = m.G1
	aaY = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(bc)+30)) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = aaZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = aa0
	aa1 = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = aa1
	aa2 = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(bc))) = aa2
	sF = 38
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = sF
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sF
	OK = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(OK+33)<<32 | base.I64_extend_i32_u(b+248)
	Fn214(m, b+432, bN+3861, b+392)
	a = m.M
	OL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if OL == 0 {
		goto fa
	}
	OM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	m.Env.Free(m, OM)
	a = m.M
fa:
	ON = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ON
	aa3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa3
	goto a
du:
	Ov = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	ct = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu + 1
	if cu == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
L:
	if ct == Ov {
		goto fb
	}
	ii = b + 248
	Ow = m.G1
	Ox = m.G0
	bb = Ox - 16
	m.G0 = bb
	Oy = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Oz = m.G15
	if dH == Oz {
		goto fc
	}
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if OA&255 != 0 {
		goto fd
	}
	if Oy != 0 {
		goto fe
	}
	sy = 0
ff:
	Fn594(m, l4+144, sy, Ow+43846, 4, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii))) = -1
aH:
	m.G0 = bb + 16
	OC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if OC == -1 {
		goto fg
	}
	OD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OD
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaR
	goto a
dv:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == -1 {
		goto M
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(X)))
	bL = Oh
fh:
	if bL == 0 {
		goto M
	}
	if bL <= -1 {
		goto fi
	}
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	if dG == bL {
		goto fj
	}
	sn = dG
fk:
	*(*int32)(unsafe.Add(a, uint32(X))) = sn
	if dG != bL {
		bL = dG
		goto fh
	}
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(X)+12)))
	if Oi != 3 {
		goto M
	}
	so = *(*int32)(unsafe.Add(a, uint32(l2)))
	sp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sp == -1 {
		goto fl
	}
	sq = 8
fm:
	sr = sp + sq
	Oj = Fn344(m, l4, so, sr)
	a = m.M
	if Oj == 0 {
		goto fn
	}
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	ss = Ok + 1
	st = 255
	if uint32(ss) < uint32(st) {
		goto fo
	}
	id = st
fp:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(id)
	if uint32(id) < 50 {
		goto fq
	}
	ie = m.Env.Malloc(m, int32(8))
	a = m.M
	if ie == 0 {
		goto fr
	}
	Ol = m.G1
	*(*int32)(unsafe.Add(a, uint32(ie))) = Ol + 54767
	ih = ie
	su = 36
fs:
	*(*int32)(unsafe.Add(a, uint32(ih)+4)) = su
	sv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+276)) = uint8(sv)
	On = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = On + 493680
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sv
	Fn623(m, b+432, b+248)
	a = m.M
	aaQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	Oo = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Oo
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaQ
ft:
	sx = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = sx + -1
	if sx != 1 {
		goto a
	}
	Fn551(m, X)
	a = m.M
	goto a
dw:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	NH = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(NH)+87)))
	if NI&4 != 0 {
		goto fu
	}
	NJ = m.G16
	r8 = *(*int32)(unsafe.Add(a, uint32(NJ)))
	if 1073741823 < r8 {
		goto fv
	}
	NK = m.G16
	*(*int32)(unsafe.Add(a, uint32(NK))) = r8 + 1
fv:
	h2 = b + 248
	NL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	NM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	NN = m.G0
	ba = NN - 16
	m.G0 = ba
	NO = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	NP = m.G15
	if dD == NP {
		goto fw
	}
	NQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if NQ&255 != 0 {
		goto fx
	}
	if NO != 0 {
		goto fy
	}
	r9 = 0
fz:
	Fn594(m, l4+144, r9, NL, NM, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h2))) = -1
aI:
	m.G0 = ba + 16
	NS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if NS != -1 {
		goto fA
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	NT = m.G16
	sc = *(*int32)(unsafe.Add(a, uint32(NT)))
	if 1073741823 < sc {
		goto a
	}
	NU = m.G16
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(NU))) = sd
	if sd != 0 {
		goto a
	}
	NV = m.G16
	m.Env.X_Py_Dealloc(m, NV)
	a = m.M
	goto a
dx:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)))
	rY = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	Nl = m.G24
	if rY == Nl {
		goto aJ
	}
	Nm = m.G24
	Nn = m.Env.PyType_IsSubtype(m, rY, Nm)
	a = m.M
	if Nn != 0 {
		goto aJ
	}
	No = m.G24
	rZ = *(*int32)(unsafe.Add(a, uint32(No)))
	if 1073741823 < rZ {
		goto fB
	}
	Np = m.G24
	*(*int32)(unsafe.Add(a, uint32(Np))) = rZ + 1
fB:
	h0 = b + 248
	Nq = m.G1
	Nr = m.G0
	a9 = Nr - 16
	m.G0 = a9
	Ns = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Nt = m.G15
	if dC == Nt {
		goto fC
	}
	Nu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Nu&255 != 0 {
		goto fD
	}
	if Ns != 0 {
		goto fE
	}
	r0 = 0
fF:
	Fn594(m, l4+144, r0, Nq+53006, 7, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h0))) = -1
aK:
	m.G0 = a9 + 16
	Nw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Nw != -1 {
		goto fG
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	Nx = m.G24
	r3 = *(*int32)(unsafe.Add(a, uint32(Nx)))
	if 1073741823 < r3 {
		goto a
	}
	Ny = m.G24
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(Ny))) = r4
	if r4 != 0 {
		goto a
	}
	Nz = m.G24
	m.Env.X_Py_Dealloc(m, Nz)
	a = m.M
	goto a
dy:
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	rV = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < rV {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = rV + 1
fH:
	Ni = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = hZ
	Fn667(m, b+248, c+8, l2, l4, l3)
	a = m.M
	Nj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Nj == -1 {
		goto fI
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Nk
	aaF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaF
fJ:
	dB = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = Ni
	if dB == 0 {
		goto a
	}
	rW = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < rW {
		goto a
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = rX
	if rX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	goto a
dz:
	MO = *(*int32)(unsafe.Add(a, uint32(c+28)))
	hN = *(*int32)(unsafe.Add(a, uint32(l2)))
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn549(m, b+248, MO, hN, MP)
	a = m.M
	MQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if MQ != 1 {
		goto fK
	}
	aas = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aat
	aau = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aau
	aav = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aav
	Fn623(m, b+392, b+432)
	a = m.M
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	MR = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = MR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaw
	goto a
fL:
	rF = m.G1
	ML = m.G0
	bI = ML - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(bI))) = rF + 51197
	MM = m.G2
	rG = 8
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = base.I64_extend_i32_u(MM+rG)<<32 | base.I64_extend_i32_u(bI)
	MN = m.G1
	Fn217(m, MN+3861, bI+rG, rF+495700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	MI = *(*int32)(unsafe.Add(a, uint32(l3)))
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(MI-hL) {
		hM = hL
		goto fN
	}
	rE = 1
	Fn255(m, l3, hL, 4, rE, rE)
	a = m.M
	MJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hM = MJ
fN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hM + 4
	MK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(MK+hM))) = 1819047278
	goto a
fO:
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	MH = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	Fn681(m, l0, MG, ci+16, MH, l3)
	a = m.M
	goto a
fP:
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn680(m, l0, MF, l2, l3)
	a = m.M
	goto a
fQ:
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn679(m, l0, ME, b+8|4, l3)
	a = m.M
	goto a
fR:
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn678(m, l0, MD, l2, l3)
	a = m.M
	goto a
fS:
	*(*int32)(unsafe.Add(a, uint32(cP))) = lX + 1
	goto z
fT:
	*(*int32)(unsafe.Add(a, uint32(cT))) = mf + 1
	goto A
fU:
	rD = m.G1
	Fn217(m, rD+211340, 81, rD+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	rC = m.G1
	Fn217(m, rC+211340, 81, rC+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	aao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aao
	aap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aap
	aaq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aaq
	aar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aar
	hK = m.G1
	MB = m.G0
	P = MB - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(P))) = hK + 475994
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = hK + 492800
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b + 432
	rA = m.G2
	ym = 32
	rB = 8
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(rA+28)<<(uint(ym)%64) | base.I64_extend_i32_u(P+rB)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = base.I64_extend_i32_u(rA+rB)<<(uint(ym)%64) | base.I64_extend_i32_u(P)
	MC = m.G1
	Fn217(m, MC+3518, P+16, hK+494848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	*(*int32)(unsafe.Add(a, uint32(c4))) = ns + 1
	goto B
fY:
	rz = m.G1
	Mz = m.G0
	aj = Mz - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = rz + 50868
	MA = 1
	*(*uint16)(unsafe.Add(a, uint32(aj)+28)) = uint16(MA)
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = rz + 495604
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = aj + 12
	Fn2772(m, aj+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	ry = m.G1
	Mx = m.G0
	ai = Mx - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ry + 50868
	My = 1
	*(*uint16)(unsafe.Add(a, uint32(ai)+28)) = uint16(My)
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = ry + 495604
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ai + 12
	Fn2772(m, ai+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	KH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	KI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn571(m, b+432, KH, V, KI)
	a = m.M
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if KJ != 1 {
		goto f0
	}
	ZY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ZY
	ZZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ZZ
	Z0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z0
	Z1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z1
	Fn626(m, b+48, b+248)
	a = m.M
	goto d
de:
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if JH != 0 {
		goto f1
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if pN == 0 {
		goto f2
	}
	JI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	hk = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn583(m, b+432, JI, hk, pN)
	a = m.M
	JJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if JJ == 0 {
		goto f3
	}
	Zh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Zh
	Zi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Zj
	Zk = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Zk
	Fn626(m, b+64, b+248)
	a = m.M
	goto b
dd:
	Fn587(m, b+248, l2)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Iq != 1 {
		goto f4
	}
	YY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = YY
	YZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = YZ
	Y0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y0
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y1
	Fn623(m, b+392, b+432)
	a = m.M
	Y2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Ir = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ir
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y2
	goto a
dc:
	Fn588(m, b+248, l2)
	a = m.M
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Hj != 1 {
		goto f5
	}
	Yw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Yw
	Yx = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Yx
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Yy
	Yz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Yz
	Fn623(m, b+392, b+432)
	a = m.M
	YA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hk
	*(*int64)(unsafe.Add(a, uint32(l0))) = YA
	goto a
db:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	n6 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	F2 = m.G27
	if n6 == F2 {
		goto aL
	}
	F3 = m.G27
	F4 = m.Env.PyType_IsSubtype(m, n6, F3)
	a = m.M
	if F4 != 0 {
		goto aL
	}
	F5 = m.G27
	cm = *(*int32)(unsafe.Add(a, uint32(F5)))
	if 1073741823 < cm {
		goto N
	}
	F6 = m.G27
	*(*int32)(unsafe.Add(a, uint32(F6))) = cm + 1
	if cm == 1073741823 {
		goto N
	}
	F7 = m.G27
	*(*int32)(unsafe.Add(a, uint32(F7))) = cm
	if cm != 0 {
		goto N
	}
	F8 = m.G27
	m.Env.X_Py_Dealloc(m, F8)
	a = m.M
N:
	gk = b + 248
	F9 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ga = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Gb = m.G0
	aT = Gb - 16
	m.G0 = aT
	Gc = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Gd = m.G15
	if c9 == Gd {
		goto f6
	}
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ge&255 != 0 {
		goto f7
	}
	if Gc != 0 {
		goto f8
	}
	n7 = 0
f9:
	Fn594(m, l4+144, n7, F9, Ga, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk))) = -1
aM:
	m.G0 = aT + 16
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gg == -1 {
		goto ga
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Gh
	Ye = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ye
	goto a
da:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	EF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(EF)+87)))
	if EG&32 != 0 {
		goto gb
	}
	EH = m.G14
	nv = *(*int32)(unsafe.Add(a, uint32(EH)))
	if 1073741823 < nv {
		goto gc
	}
	EI = m.G14
	*(*int32)(unsafe.Add(a, uint32(EI))) = nv + 1
gc:
	fW = b + 248
	EJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	EK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	EL = m.G0
	aR = EL - 16
	m.G0 = aR
	EM = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	EN = m.G15
	if L == EN {
		goto gd
	}
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if EO&255 != 0 {
		goto ge
	}
	if EM != 0 {
		goto gf
	}
	nw = 0
gg:
	Fn594(m, l4+144, nw, EJ, EK, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fW))) = -1
aN:
	m.G0 = aR + 16
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if EQ != -1 {
		goto gh
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	ER = m.G14
	nz = *(*int32)(unsafe.Add(a, uint32(ER)))
	if 1073741823 < nz {
		goto a
	}
	ES = m.G14
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(ES))) = nA
	if nA != 0 {
		goto a
	}
	ET = m.G14
	m.Env.X_Py_Dealloc(m, ET)
	a = m.M
	goto a
c9:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	Eg = m.Env.PyIter_Check(m, C)
	a = m.M
	if 0 < Eg {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 15
	fO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fO + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fO + 43446
	Eh = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 479
	if Eh != 2 {
		goto gj
	}
	Ei = m.G1
	nf = Ei + 604884
gk:
	aa = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ng {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ng + 1
gl:
	fP = b + 248
	Em = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(l2)))
	En = m.G0
	aQ = En - 16
	m.G0 = aQ
	Eo = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ep = m.G15
	if nh == Ep {
		goto gm
	}
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Eq&255 != 0 {
		goto gn
	}
	if Eo != 0 {
		goto gp
	}
	ni = 0
gq:
	Fn594(m, l4+144, ni, Em+52888, 9, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP))) = -1
aO:
	m.G0 = aQ + 16
	Es = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Es != -1 {
		goto gr
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nl {
		goto a
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nm
	if nm != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
c8:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	mL = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	Dl = m.G23
	if mL == Dl {
		goto aP
	}
	Dm = m.G23
	Dn = m.Env.PyType_IsSubtype(m, mL, Dm)
	a = m.M
	if Dn != 0 {
		goto aP
	}
	Do = m.G23
	mM = *(*int32)(unsafe.Add(a, uint32(Do)))
	if 1073741823 < mM {
		goto gs
	}
	Dp = m.G23
	*(*int32)(unsafe.Add(a, uint32(Dp))) = mM + 1
gs:
	fy = b + 248
	Dq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Dr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Ds = m.G0
	aM = Ds - 16
	m.G0 = aM
	Dt = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Du = m.G15
	if ck == Du {
		goto gt
	}
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Dv&255 != 0 {
		goto gu
	}
	if Dt != 0 {
		goto gv
	}
	mN = 0
gw:
	Fn594(m, l4+144, mN, Dq, Dr, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy))) = -1
aQ:
	m.G0 = aM + 16
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Dx != -1 {
		goto gx
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	Dy = m.G23
	mQ = *(*int32)(unsafe.Add(a, uint32(Dy)))
	if 1073741823 < mQ {
		goto a
	}
	Dz = m.G23
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(Dz))) = mR
	if mR != 0 {
		goto a
	}
	DA = m.G23
	m.Env.X_Py_Dealloc(m, DA)
	a = m.M
	goto a
c7:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	mg = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Cq = m.G22
	if mg == Cq {
		goto aR
	}
	Cr = m.G22
	Cs = m.Env.PyType_IsSubtype(m, mg, Cr)
	a = m.M
	if Cs != 0 {
		goto aR
	}
	Ct = m.G22
	mh = *(*int32)(unsafe.Add(a, uint32(Ct)))
	if 1073741823 < mh {
		goto gy
	}
	Cu = m.G22
	*(*int32)(unsafe.Add(a, uint32(Cu))) = mh + 1
gy:
	fi = b + 248
	Cv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Cw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Cx = m.G0
	aI = Cx - 16
	m.G0 = aI
	Cy = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Cz = m.G15
	if aH == Cz {
		goto gz
	}
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if CA&255 != 0 {
		goto gA
	}
	if Cy != 0 {
		goto gB
	}
	mi = 0
gC:
	Fn594(m, l4+144, mi, Cv, Cw, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi))) = -1
aS:
	m.G0 = aI + 16
	CC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if CC != -1 {
		goto gD
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	CD = m.G22
	ml = *(*int32)(unsafe.Add(a, uint32(CD)))
	if 1073741823 < ml {
		goto a
	}
	CE = m.G22
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(CE))) = mm
	if mm != 0 {
		goto a
	}
	CF = m.G22
	m.Env.X_Py_Dealloc(m, CF)
	a = m.M
	goto a
c6:
	Fn540(m, b+248, l2)
	a = m.M
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if B5 != 1 {
		goto gE
	}
	XE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = XE
	XF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = XF
	XG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = XH
	Fn623(m, b+392, b+432)
	a = m.M
	XI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B6
	*(*int64)(unsafe.Add(a, uint32(l0))) = XI
	goto a
c5:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	BB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(BB)+87)))
	if BC&2 != 0 {
		goto gF
	}
	BD = m.G5
	lM = *(*int32)(unsafe.Add(a, uint32(BD)))
	if 1073741823 < lM {
		goto gG
	}
	BE = m.G5
	*(*int32)(unsafe.Add(a, uint32(BE))) = lM + 1
gG:
	e6 = b + 248
	BF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	BG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	BH = m.G0
	aF = BH - 16
	m.G0 = aF
	BI = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	BJ = m.G15
	if i == BJ {
		goto gH
	}
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if BK&255 != 0 {
		goto gI
	}
	if BI != 0 {
		goto gJ
	}
	lN = 0
gK:
	Fn594(m, l4+144, lN, BF, BG, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6))) = -1
aT:
	m.G0 = aF + 16
	BM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if BM != -1 {
		goto gL
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	BN = m.G5
	lQ = *(*int32)(unsafe.Add(a, uint32(BN)))
	if 1073741823 < lQ {
		goto a
	}
	BO = m.G5
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(BO))) = lR
	if lR != 0 {
		goto a
	}
	BP = m.G5
	m.Env.X_Py_Dealloc(m, BP)
	a = m.M
	goto a
c4:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Bp = Fn340(m, e3)
	a = m.M
	if Bp != 0 {
		goto fR
	}
	Bq = m.G0
	n = Bq - 80
	m.G0 = n
	Fn450(m, n+8)
	a = m.M
	Br = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if Br != 1 {
		goto gM
	}
	Xy = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = Xy
	Xz = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = XA
	XB = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = XB
	e4 = m.G1
	Fn223(m, e4+206064, 33, n+48, e4+525636, e4+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn539(m, b+248, l2)
	a = m.M
	Be = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Be != 1 {
		goto gN
	}
	e2 = b + 432
	Bf = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(l2)))
	Bg = m.G0
	aD = Bg - 16
	m.G0 = aD
	Bh = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Bi = m.G15
	if lA == Bi {
		goto gO
	}
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Bj&255 != 0 {
		goto gP
	}
	if Bh != 0 {
		goto gQ
	}
	lB = 0
gR:
	Fn594(m, l4+144, lB, Bf+52871, 4, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2))) = -1
aU:
	m.G0 = aD + 16
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Bl == -1 {
		goto gS
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bm
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xx
	Fn637(m, b+248)
	a = m.M
	goto a
c2:
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn385(m, b+8, e0)
	a = m.M
	A5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A5 != 1 {
		goto fQ
	}
	e1 = b + 248
	A6 = m.G1
	A7 = m.G0
	aC = A7 - 16
	m.G0 = aC
	A8 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	A9 = m.G15
	if e0 == A9 {
		goto gT
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ba&255 != 0 {
		goto gU
	}
	if A8 != 0 {
		goto gV
	}
	lx = 0
gW:
	Fn594(m, l4+144, lx, A6+52862, 9, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1))) = -1
aV:
	m.G0 = aC + 16
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Bc != -1 {
		goto gX
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	Fn538(m, b+8)
	a = m.M
	goto a
c1:
	eX = *(*int32)(unsafe.Add(a, uint32(l2)))
	AT = Fn338(m, eX)
	a = m.M
	if AT != 0 {
		goto fP
	}
	AU = m.G0
	l = AU - 80
	m.G0 = l
	Fn450(m, l+8)
	a = m.M
	AV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if AV != 1 {
		goto gY
	}
	Xr = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = Xr
	Xs = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = Xt
	Xu = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = Xu
	eY = m.G1
	Fn223(m, eY+206064, 33, l+48, eY+525636, eY+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	AB = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(AB)+87)))
	if AC&8 != 0 {
		goto fO
	}
	AD = m.G25
	lh = *(*int32)(unsafe.Add(a, uint32(AD)))
	if 1073741823 < lh {
		goto gZ
	}
	AE = m.G25
	*(*int32)(unsafe.Add(a, uint32(AE))) = lh + 1
gZ:
	eW = b + 248
	AF = m.G1
	AG = m.G0
	aA = AG - 16
	m.G0 = aA
	AH = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	AI = m.G15
	if ci == AI {
		goto g0
	}
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if AJ&255 != 0 {
		goto g1
	}
	if AH != 0 {
		goto g2
	}
	li = 0
g3:
	Fn594(m, l4+144, li, AF+461677, 5, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW))) = -1
aW:
	m.G0 = aA + 16
	AL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AL != -1 {
		goto g4
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	AM = m.G25
	ll = *(*int32)(unsafe.Add(a, uint32(AM)))
	if 1073741823 < ll {
		goto a
	}
	AN = m.G25
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(AN))) = lm
	if lm != 0 {
		goto a
	}
	AO = m.G25
	m.Env.X_Py_Dealloc(m, AO)
	a = m.M
	goto a
cZ:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ah = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(Ah)+87)))
	if Ai&16 != 0 {
		goto g5
	}
	Aj = m.G6
	k9 = *(*int32)(unsafe.Add(a, uint32(Aj)))
	if 1073741823 < k9 {
		goto g6
	}
	Ak = m.G6
	*(*int32)(unsafe.Add(a, uint32(Ak))) = k9 + 1
g6:
	eV = b + 248
	Al = m.G1
	Am = m.G0
	az = Am - 16
	m.G0 = az
	An = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ao = m.G15
	if cL == Ao {
		goto g7
	}
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ap&255 != 0 {
		goto g8
	}
	if An != 0 {
		goto g9
	}
	la = 0
ha:
	Fn594(m, l4+144, la, Al+52851, 3, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV))) = -1
aX:
	m.G0 = az + 16
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ar != -1 {
		goto hb
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	As = m.G6
	ld = *(*int32)(unsafe.Add(a, uint32(As)))
	if 1073741823 < ld {
		goto a
	}
	At = m.G6
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(At))) = le
	if le != 0 {
		goto a
	}
	Au = m.G6
	m.Env.X_Py_Dealloc(m, Au)
	a = m.M
	goto a
cY:
	k1 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	eT = *(*int32)(unsafe.Add(a, uint32(l2)))
	bx = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < k2 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = k2 + 1
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bx
	z7 = Fn535(m, k1, l2, b+248, 7)
	a = m.M
	if z7&255 != 2 {
		k3 = 0
		goto hd
	}
	z8 = Fn319(m, k1, l2)
	a = m.M
	k3 = base.B2i32(z8&255 != 7)
hd:
	k4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < k4 {
		goto aY
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = k5
	if k5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aY:
	if k3 != 0 {
		goto he
	}
	Fn671(m, l0, 7, l2, l3, l4)
	a = m.M
	goto a
cX:
	kT = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	eR = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kU {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = kU + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bw
	zX = Fn535(m, kT, l2, b+248, 6)
	a = m.M
	if zX&255 != 2 {
		kV = 0
		goto hg
	}
	zY = Fn319(m, kT, l2)
	a = m.M
	kV = base.B2i32(zY&255 != 6)
hg:
	kW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kW {
		goto aZ
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kX
	if kX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aZ:
	if kV != 0 {
		goto hh
	}
	Fn671(m, l0, 6, l2, l3, l4)
	a = m.M
	goto a
cW:
	eN = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn353(m, b+248, eN)
	a = m.M
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Xk != 1 {
		goto hi
	}
	eO = b + 432
	zJ = m.G1
	zK = m.G0
	aw = zK - 16
	m.G0 = aw
	zL = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zM = m.G15
	if eN == zM {
		goto hj
	}
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zN&255 != 0 {
		goto hk
	}
	if zL != 0 {
		goto hl
	}
	kO = 0
hm:
	Fn594(m, l4+144, kO, zJ+203292, 5, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO))) = -1
a0:
	m.G0 = aw + 16
	zP = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if zP == -1 {
		goto hn
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zQ
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xl
	Fn633(m, b+248)
	a = m.M
	goto a
cV:
	eH = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn314(m, b+248, eH)
	a = m.M
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if zr != 1 {
		goto ho
	}
	eI = b + 432
	zs = m.G1
	zt = m.G0
	av = zt - 16
	m.G0 = av
	zu = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zv = m.G15
	if eH == zv {
		goto hp
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zw&255 != 0 {
		goto hq
	}
	if zu != 0 {
		goto hr
	}
	kG = 0
hs:
	Fn594(m, l4+144, kG, zs+205062, 4, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI))) = -1
a1:
	m.G0 = av + 16
	zy = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if zy == -1 {
		goto ht
	}
	zz = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zz
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xj
	Fn335(m, b+248)
	a = m.M
	goto a
cU:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn346(m, b+248, eF)
	a = m.M
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Xh != 1 {
		goto hu
	}
	eG = b + 432
	zh = m.G1
	zi = m.G0
	au = zi - 16
	m.G0 = au
	zj = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zk = m.G15
	if eF == zk {
		goto hv
	}
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zl&255 != 0 {
		goto hw
	}
	if zj != 0 {
		goto hx
	}
	kD = 0
hy:
	Fn594(m, l4+144, kD, zh+203457, 3, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG))) = -1
a2:
	m.G0 = au + 16
	zn = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if zn != -1 {
		goto hz
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	Fn348(m, b+248)
	a = m.M
	goto a
cT:
	zb = *(*int32)(unsafe.Add(a, uint32(l2)))
	zc = m.G15
	if zb == zc {
		goto hA
	}
	zd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn669(m, l0, zd+8, l2, l3, l4)
	a = m.M
	goto a
cS:
	eB = *(*int32)(unsafe.Add(a, uint32(l2)))
	y2 = m.G15
	if eB == y2 {
		goto fM
	}
	eC = b + 248
	y3 = m.G1
	y4 = m.G0
	at = y4 - 16
	m.G0 = at
	y5 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	y6 = m.G15
	if eB == y6 {
		goto hB
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if y7&255 != 0 {
		goto hC
	}
	if y5 != 0 {
		goto hD
	}
	kz = 0
hE:
	Fn594(m, l4+144, kz, y3+203212, 4, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC))) = -1
a3:
	m.G0 = at + 16
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if y9 == -1 {
		goto hF
	}
	za = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = za
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xg
	goto a
cR:
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if yP == 1 {
		goto m
	}
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+200)))
	if ku == 2 {
		goto hG
	}
	kv = ku
hH:
	if kv&1 == 0 {
		goto m
	}
	yR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yS = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn533(m, b+104, yR, yS)
	a = m.M
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if yT != 1 {
		goto hI
	}
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W7
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W9
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Xa
	Fn626(m, b+392, b+248)
	a = m.M
	goto g
cQ:
	yO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = yO + 64
	goto y
cP:
	Fn667(m, b+248, c+8, l2, l4, l3)
	a = m.M
	yM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if yM == -1 {
		goto hJ
	}
	yN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yN
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W6
	goto a
cO:
	Fn531(m, b+432, c+4, l2, l4)
	a = m.M
	yE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if yE != 1 {
		goto hK
	}
	WX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = WY
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = WZ
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W0
	yF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn530(m, b+248, b+64, yF, yG, l4)
	a = m.M
	yH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if yH == 0 {
		goto hL
	}
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W1
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W2
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W4
	Fn623(m, b+232, b+392)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yI
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W5
	goto a
dB:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
dA:
	yB = *(*int32)(unsafe.Add(a, uint32(b)+440))
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if yC != 0 {
		goto hM
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cK == 0 {
		goto fL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bt = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bt == 0 {
		goto w
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= kq {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = kq + 1
	goto w
hM:
	yD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kr = 0
	eu = kr
	ev = kr
	ew = yD
	goto k
hL:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
hK:
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if yK != 0 {
		goto hN
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bu = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bu == 0 {
		goto x
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= ks {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ks + 1
	goto x
hN:
	yL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kt = 0
	er = kt
	es = kt
	et = yL
	goto l
hJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
hG:
	kv = yQ
	goto hH
hI:
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if yU != 1 {
		goto m
	}
	Fn451(m, b+248, l2)
	a = m.M
	yV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if yV == 1 {
		Xb = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = Xb
		Xc = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = Xc
		Xd = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = Xd
		Xe = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = Xe
		Fn626(m, b+392, b+432)
		a = m.M
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ch == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ch
	eA = b + 392
	yW = m.G0
	bv = yW - 16
	m.G0 = bv
	yX = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	kw = *(*int32)(unsafe.Add(a, uint32(b+248)))
	yY = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = yY
	yZ = *(*int32)(unsafe.Add(a, uint32(kw)+64))
	Fn620(m, bv+4, yZ+8, l2, l3, l4)
	a = m.M
	y0 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if y0 == -1 {
		goto hO
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	*(*int32)(unsafe.Add(a, uint32(eA)+8)) = y1
	Xf = *(*int64)(unsafe.Add(a, uint32(bv)+4))
	*(*int64)(unsafe.Add(a, uint32(eA))) = Xf
hP:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = yX
	m.G0 = bv + 16
	kx = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kx {
		goto g
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ky
	if ky != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto g
hO:
	*(*int32)(unsafe.Add(a, uint32(eA))) = -1
	goto hP
hB:
	*(*int32)(unsafe.Add(a, uint32(eC))) = -1
	goto a3
hC:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 40
	kA = m.G1
	*(*int32)(unsafe.Add(a, uint32(at))) = kA + 54873
	y8 = m.G2
	kB = 8
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(y8+kB)<<32 | base.I64_extend_i32_u(at)
	Fn214(m, eC, kA+3861, at+kB)
	a = m.M
	goto a3
hD:
	kz = l4 + 212
	goto hE
hF:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
hA:
	ze = *(*int32)(unsafe.Add(a, uint32(l3)))
	eD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(ze-eD) {
		eE = eD
		goto hQ
	}
	kC = 1
	Fn255(m, l3, eD, 4, kC, kC)
	a = m.M
	zf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eE = zf
hQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eE + 4
	zg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(zg+eE))) = 1819047278
	goto a
hz:
	zq = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zq
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xi
	Fn348(m, b+248)
	a = m.M
	goto a
hu:
	zo = *(*int32)(unsafe.Add(a, uint32(b)+260))
	zp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn631(m, l0, b+256, l3)
	a = m.M
	if zp < 1 {
		goto a
	}
	m.Env.Free(m, zo)
	a = m.M
	goto a
hv:
	*(*int32)(unsafe.Add(a, uint32(eG))) = -1
	goto a2
hw:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 40
	kE = m.G1
	*(*int32)(unsafe.Add(a, uint32(au))) = kE + 54873
	zm = m.G2
	kF = 8
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = base.I64_extend_i32_u(zm+kF)<<32 | base.I64_extend_i32_u(au)
	Fn214(m, eG, kE+3861, au+kF)
	a = m.M
	goto a2
hx:
	kD = l4 + 212
	goto hy
ht:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto ab
ho:
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if zA != 0 {
		goto hR
	}
	zB = *(*int32)(unsafe.Add(a, uint32(l3)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(zB-eJ) {
		eK = eJ
		goto hS
	}
	kJ = 1
	Fn255(m, l3, eJ, 5, kJ, kJ)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eK = zC
hS:
	zD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kK = zD + eK
	kL = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(kK))) = zE
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(kK)+4)) = uint8(zF)
	kN = eK + 5
hT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = kN
	goto ab
hp:
	*(*int32)(unsafe.Add(a, uint32(eI))) = -1
	goto a1
hq:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 40
	kH = m.G1
	*(*int32)(unsafe.Add(a, uint32(av))) = kH + 54873
	zx = m.G2
	kI = 8
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = base.I64_extend_i32_u(zx+kI)<<32 | base.I64_extend_i32_u(av)
	Fn214(m, eI, kH+3861, av+kI)
	a = m.M
	goto a1
hr:
	kG = l4 + 212
	goto hs
hR:
	zG = *(*int32)(unsafe.Add(a, uint32(l3)))
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(zG-eL) {
		eM = eL
		goto hU
	}
	kM = 1
	Fn255(m, l3, eL, 4, kM, kM)
	a = m.M
	zH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eM = zH
hU:
	zI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(zI+eM))) = 1702195828
	kN = eM + 4
	goto hT
hn:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto ac
hi:
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+256))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.F64_ne(cJ, cJ) != 0 {
		goto hV
	}
	if base.F64_eq(base.F64_abs(cJ), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto hW
	}
a4:
	Fn1229(m, l0, l3, cJ)
	a = m.M
s:
	goto ac
hj:
	*(*int32)(unsafe.Add(a, uint32(eO))) = -1
	goto a0
hk:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 40
	kP = m.G1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kP + 54873
	zO = m.G2
	kQ = 8
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = base.I64_extend_i32_u(zO+kQ)<<32 | base.I64_extend_i32_u(aw)
	Fn214(m, eO, kP+3861, aw+kQ)
	a = m.M
	goto a0
hl:
	kO = l4 + 212
	goto hm
a5:
	zU = *(*int32)(unsafe.Add(a, uint32(l3)))
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(zU-eP) {
		eQ = eP
		goto hX
	}
	kS = 1
	Fn255(m, l3, eP, 4, kS, kS)
	a = m.M
	zV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eQ = zV
hX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eQ + 4
	zW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(zW+eQ))) = 1819047278
	goto s
hY:
	if -1 < base.I64_reinterpret_f64(cJ) {
		goto hZ
	}
	zS = m.G1
	Fn676(m, l0, l3, zS+42092, 9)
	a = m.M
	goto s
h0:
	zR = m.G1
	Fn676(m, l0, l3, zR+75225, 3)
	a = m.M
	goto s
hW:
	switch kR & 255 {
	default:
		goto a5
	case 1:
		goto a4
	case 2:
		goto hY
	}
hV:
	switch kR & 255 {
	default:
		goto a5
	case 1:
		goto a4
	case 2:
		goto h0
	}
hZ:
	zT = m.G1
	Fn676(m, l0, l3, zT+42101, 8)
	a = m.M
	goto s
hh:
	eS = b + 248
	zZ = m.G1
	z0 = m.G0
	ax = z0 - 16
	m.G0 = ax
	z1 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	z2 = m.G15
	if eR == z2 {
		goto h1
	}
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if z3&255 != 0 {
		goto h2
	}
	if z1 != 0 {
		goto h3
	}
	kY = 0
h4:
	Fn594(m, l4+144, kY, zZ+203044, 7, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS))) = -1
a6:
	m.G0 = ax + 16
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if z5 == -1 {
		goto h5
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z6
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xm
	goto a
h1:
	*(*int32)(unsafe.Add(a, uint32(eS))) = -1
	goto a6
h2:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 40
	kZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kZ + 54873
	z4 = m.G2
	k0 = 8
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(z4+k0)<<32 | base.I64_extend_i32_u(ax)
	Fn214(m, eS, kZ+3861, ax+k0)
	a = m.M
	goto a6
h3:
	kY = l4 + 212
	goto h4
h5:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
he:
	eU = b + 248
	z9 = m.G1
	Aa = m.G0
	ay = Aa - 16
	m.G0 = ay
	Ab = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ac = m.G15
	if eT == Ac {
		goto h6
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ad&255 != 0 {
		goto h7
	}
	if Ab != 0 {
		goto h8
	}
	k6 = 0
h9:
	Fn594(m, l4+144, k6, z9+52843, 8, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU))) = -1
a7:
	m.G0 = ay + 16
	Af = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Af == -1 {
		goto ia
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ag
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xn
	goto a
h6:
	*(*int32)(unsafe.Add(a, uint32(eU))) = -1
	goto a7
h7:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 40
	k7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay))) = k7 + 54873
	Ae = m.G2
	k8 = 8
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_u(Ae+k8)<<32 | base.I64_extend_i32_u(ay)
	Fn214(m, eU, k7+3861, ay+k8)
	a = m.M
	goto a7
h8:
	k6 = l4 + 212
	goto h9
ia:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
hb:
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ax
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xp
	Ay = m.G6
	lf = *(*int32)(unsafe.Add(a, uint32(Ay)))
	if 1073741823 < lf {
		goto a
	}
	Az = m.G6
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(Az))) = lg
	if lg != 0 {
		goto a
	}
	AA = m.G6
	m.Env.X_Py_Dealloc(m, AA)
	a = m.M
	goto a
g5:
	Fn672(m, b+248, l3, cL)
	a = m.M
	Av = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Av == -1 {
		goto ib
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Aw
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xo
	goto a
g7:
	*(*int32)(unsafe.Add(a, uint32(eV))) = -1
	goto aX
g8:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 40
	lb = m.G1
	*(*int32)(unsafe.Add(a, uint32(az))) = lb + 54873
	Aq = m.G2
	lc = 8
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(Aq+lc)<<32 | base.I64_extend_i32_u(az)
	Fn214(m, eV, lb+3861, az+lc)
	a = m.M
	goto aX
g9:
	la = l4 + 212
	goto ha
ib:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g0:
	*(*int32)(unsafe.Add(a, uint32(eW))) = -1
	goto aW
g1:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 40
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lj + 54873
	AK = m.G2
	lk = 8
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = base.I64_extend_i32_u(AK+lk)<<32 | base.I64_extend_i32_u(aA)
	Fn214(m, eW, lj+3861, aA+lk)
	a = m.M
	goto aW
g2:
	li = l4 + 212
	goto g3
g4:
	AP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AP
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xq
	AQ = m.G25
	ln = *(*int32)(unsafe.Add(a, uint32(AQ)))
	if 1073741823 < ln {
		goto a
	}
	AR = m.G25
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(AR))) = lo
	if lo != 0 {
		goto a
	}
	AS = m.G25
	m.Env.X_Py_Dealloc(m, AS)
	a = m.M
	goto a
a8:
	eZ = b + 248
	AX = m.G1
	AY = m.G0
	aB = AY - 16
	m.G0 = aB
	AZ = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	A0 = m.G15
	if eX == A0 {
		goto ic
	}
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if A1&255 != 0 {
		goto id
	}
	if AZ != 0 {
		goto ie
	}
	lq = 0
ig:
	Fn594(m, l4+144, lq, AX+52854, 8, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ))) = -1
a9:
	m.G0 = aB + 16
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if A3 != -1 {
		goto ih
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lt {
		goto a
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = lu
	if lu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto a
ii:
	Y = *(*int32)(unsafe.Add(a, uint32(AW)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = lp + 1
	goto a8
gY:
	AW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 80
	goto ii
ic:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = -1
	goto a9
id:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 40
	lr = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lr + 54873
	A2 = m.G2
	ls = 8
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = base.I64_extend_i32_u(A2+ls)<<32 | base.I64_extend_i32_u(aB)
	Fn214(m, eZ, lr+3861, aB+ls)
	a = m.M
	goto a9
ie:
	lq = l4 + 212
	goto ig
ih:
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A4
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xv
	lv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lv {
		goto a
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = lw
	if lw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto a
gT:
	*(*int32)(unsafe.Add(a, uint32(e1))) = -1
	goto aV
gU:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 40
	ly = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ly + 54873
	Bb = m.G2
	lz = 8
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = base.I64_extend_i32_u(Bb+lz)<<32 | base.I64_extend_i32_u(aC)
	Fn214(m, e1, ly+3861, aC+lz)
	a = m.M
	goto aV
gV:
	lx = l4 + 212
	goto gW
gX:
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bd
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xw
	Fn538(m, b+8)
	a = m.M
	goto a
gS:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto ad
gN:
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn673(m, l0, Bn, Bo, l3)
	a = m.M
	goto ad
gO:
	*(*int32)(unsafe.Add(a, uint32(e2))) = -1
	goto aU
gP:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 40
	lC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lC + 54873
	Bk = m.G2
	lD = 8
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = base.I64_extend_i32_u(Bk+lD)<<32 | base.I64_extend_i32_u(aD)
	Fn214(m, e2, lC+3861, aD+lD)
	a = m.M
	goto aU
gQ:
	lB = l4 + 212
	goto gR
ba:
	e5 = b + 248
	Bt = m.G1
	Bu = m.G0
	aE = Bu - 16
	m.G0 = aE
	Bv = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Bw = m.G15
	if e3 == Bw {
		goto ij
	}
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Bx&255 != 0 {
		goto ik
	}
	if Bv != 0 {
		goto il
	}
	lF = 0
im:
	Fn594(m, l4+144, lF, Bt+51170, 4, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5))) = -1
bb:
	m.G0 = aE + 16
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Bz != -1 {
		goto in
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lI {
		goto a
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lJ
	if lJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto a
io:
	Z = *(*int32)(unsafe.Add(a, uint32(Bs)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = lE + 1
	goto ba
gM:
	Bs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.G0 = n + 80
	goto io
ij:
	*(*int32)(unsafe.Add(a, uint32(e5))) = -1
	goto bb
ik:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 40
	lG = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lG + 54873
	By = m.G2
	lH = 8
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = base.I64_extend_i32_u(By+lH)<<32 | base.I64_extend_i32_u(aE)
	Fn214(m, e5, lG+3861, aE+lH)
	a = m.M
	goto bb
il:
	lF = l4 + 212
	goto im
in:
	BA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = BA
	XC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XC
	lK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lK {
		goto a
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lL
	if lL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto a
gL:
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B1
	XD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XD
	B2 = m.G5
	lY = *(*int32)(unsafe.Add(a, uint32(B2)))
	if 1073741823 < lY {
		goto a
	}
	B3 = m.G5
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(B3))) = lZ
	if lZ != 0 {
		goto a
	}
	B4 = m.G5
	m.Env.X_Py_Dealloc(m, B4)
	a = m.M
	goto a
gF:
	cM = b + 248
	BQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	BR = *(*int32)(unsafe.Add(a, uint32(l3)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if BR != e7 {
		e9 = e7
		goto ip
	}
	e8 = 1
	Fn255(m, l3, e7, e8, e8, e8)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e9 = BS
ip:
	lS = 1
	cN = e9 + lS
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cN
	lT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	BT = 91
	*(*uint8)(unsafe.Add(a, uint32(lT+e9))) = uint8(BT)
	if BQ != 0 {
		lV = lS
		goto iq
	}
	BU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if BU != cN {
		fb = cN
		lU = lT
		goto ir
	}
	fa = 1
	Fn255(m, l3, cN, fa, fa, fa)
	a = m.M
	BV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	BW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fb = BW
	lU = BV
ir:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fb + 1
	BX = 93
	*(*uint8)(unsafe.Add(a, uint32(lU+fb))) = uint8(BX)
	lV = 0
iq:
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cM)+5)) = uint8(lV)
	BY = 0
	*(*uint8)(unsafe.Add(a, uint32(cM)+4)) = uint8(BY)
	*(*int32)(unsafe.Add(a, uint32(cM))) = -1
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if lW == -1 {
		goto is
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x6
	*(*int32)(unsafe.Add(a, uint32(l0))) = lW
	goto a
gH:
	*(*int32)(unsafe.Add(a, uint32(e6))) = -1
	goto aT
gI:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 40
	lO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lO + 54873
	BL = m.G2
	lP = 8
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = base.I64_extend_i32_u(BL+lP)<<32 | base.I64_extend_i32_u(aF)
	Fn214(m, e6, lO+3861, aF+lP)
	a = m.M
	goto aT
gJ:
	lN = l4 + 212
	goto gK
is:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x6
	BZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	B0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cP == 0 {
		goto z
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if lX < 1073741824 {
		goto fS
	}
	goto z
gE:
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if B7 == 2 {
		goto it
	}
	cQ = b + 248
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	B8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B8 != fc {
		fe = fc
		goto iu
	}
	fd = 1
	Fn255(m, l3, fc, fd, fd, fd)
	a = m.M
	B9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fe = B9
iu:
	l6 = 1
	cR = fe + l6
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cR
	l7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Ca = 91
	*(*uint8)(unsafe.Add(a, uint32(l7+fe))) = uint8(Ca)
	if l5 != 0 {
		l9 = l6
		goto iv
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Cb != cR {
		fg = cR
		l8 = l7
		goto iw
	}
	ff = 1
	Fn255(m, l3, cR, ff, ff, ff)
	a = m.M
	Cc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fg = Cd
	l8 = Cc
iw:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fg + 1
	Ce = 93
	*(*uint8)(unsafe.Add(a, uint32(l8+fg))) = uint8(Ce)
	l9 = 0
iv:
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cQ)+5)) = uint8(l9)
	Cf = 0
	*(*uint8)(unsafe.Add(a, uint32(cQ)+4)) = uint8(Cf)
	*(*int32)(unsafe.Add(a, uint32(cQ))) = -1
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ma != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x7
		*(*int32)(unsafe.Add(a, uint32(l0))) = ma
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x7
	Cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cT = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cT == 0 {
		goto A
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cT)))
	if mf < 1073741824 {
		goto fT
	}
	goto A
it:
	fh = b + 248
	Cg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ch = *(*int32)(unsafe.Add(a, uint32(c+12)))
	mb = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ci = m.G0
	aG = Ci - 16
	m.G0 = aG
	Cj = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ck = m.G15
	if mb == Ck {
		goto ix
	}
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Cl&255 != 0 {
		goto iy
	}
	if Cj != 0 {
		goto iz
	}
	mc = 0
iA:
	Fn594(m, l4+144, mc, Cg, Ch, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh))) = -1
bc:
	m.G0 = aG + 16
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Cn == -1 {
		goto iB
	}
	Co = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Co
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XJ
	goto a
ix:
	*(*int32)(unsafe.Add(a, uint32(fh))) = -1
	goto bc
iy:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 40
	md = m.G1
	*(*int32)(unsafe.Add(a, uint32(aG))) = md + 54873
	Cm = m.G2
	me = 8
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = base.I64_extend_i32_u(Cm+me)<<32 | base.I64_extend_i32_u(aG)
	Fn214(m, fh, md+3861, aG+me)
	a = m.M
	goto bc
iz:
	mc = l4 + 212
	goto iA
iB:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
gD:
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Dh
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XQ
	Di = m.G22
	mJ = *(*int32)(unsafe.Add(a, uint32(Di)))
	if 1073741823 < mJ {
		goto a
	}
	Dj = m.G22
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(Dj))) = mK
	if mK != 0 {
		goto a
	}
	Dk = m.G22
	m.Env.X_Py_Dealloc(m, Dk)
	a = m.M
	goto a
aR:
	cU = b + 248
	CG = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	CH = *(*int32)(unsafe.Add(a, uint32(l3)))
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if CH != fj {
		fl = fj
		goto iC
	}
	fk = 1
	Fn255(m, l3, fj, fk, fk, fk)
	a = m.M
	CI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fl = CI
iC:
	mn = 1
	cV = fl + mn
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cV
	mo = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	CJ = 91
	*(*uint8)(unsafe.Add(a, uint32(mo+fl))) = uint8(CJ)
	if CG != 0 {
		mq = mn
		goto iD
	}
	CK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if CK != cV {
		fn = cV
		mp = mo
		goto iE
	}
	fm = 1
	Fn255(m, l3, cV, fm, fm, fm)
	a = m.M
	CL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fn = CM
	mp = CL
iE:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fn + 1
	CN = 93
	*(*uint8)(unsafe.Add(a, uint32(mp+fn))) = uint8(CN)
	mq = 0
iD:
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cU)+5)) = uint8(mq)
	CO = 0
	*(*uint8)(unsafe.Add(a, uint32(cU)+4)) = uint8(CO)
	*(*int32)(unsafe.Add(a, uint32(cU))) = -1
	mr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if mr == -1 {
		goto iF
	}
	XK = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = XK
	*(*int32)(unsafe.Add(a, uint32(l0))) = mr
	goto a
gz:
	*(*int32)(unsafe.Add(a, uint32(fi))) = -1
	goto aS
gA:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 40
	mj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mj + 54873
	CB = m.G2
	mk = 8
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = base.I64_extend_i32_u(CB+mk)<<32 | base.I64_extend_i32_u(aI)
	Fn214(m, fi, mj+3861, aI+mk)
	a = m.M
	goto aS
gB:
	mi = l4 + 212
	goto gC
iF:
	A = *(*int32)(unsafe.Add(a, uint32(b)+256))
	CP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	CQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ms {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ms + 1
iG:
	aJ = Fn365(m, aH)
	a = m.M
	cj = CP
iH:
	Fn297(m, b+248, aJ)
	a = m.M
	CR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch CR {
	case 0:
		goto iI
	default:
	case 2:
		goto iJ
	}
	XL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = XM
	XN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = XO
	fo = m.G1
	CS = m.G0
	J = CS - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(J))) = fo + 206343
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = fo + 525636
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b + 432
	mt = m.G2
	x8 = 32
	mu = 8
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = base.I64_extend_i32_u(mt+28)<<(uint(x8)%64) | base.I64_extend_i32_u(J+mu)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = base.I64_extend_i32_u(mt+mu)<<(uint(x8)%64) | base.I64_extend_i32_u(J)
	CT = m.G1
	Fn217(m, CT+3518, J+16, fo+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iK:
	mH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mH {
		goto bd
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mI
	if mI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bd:
	cj = cj&-65282 | 512
	goto iH
iJ:
	mE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mE {
		goto be
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mF
	if mF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cj
	fu = b + 248
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	if Db == 1 {
		goto iL
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+1)))
	if Dc == 0 {
		goto iM
	}
	by = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	Dd = *(*int32)(unsafe.Add(a, uint32(by)))
	fv = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if Dd != fv {
		fx = fv
		goto iN
	}
	fw = 1
	Fn255(m, by, fv, fw, fw, fw)
	a = m.M
	De = *(*int32)(unsafe.Add(a, uint32(by)+8))
	fx = De
iN:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = fx + 1
	Df = *(*int32)(unsafe.Add(a, uint32(by)+4))
	Dg = 93
	*(*uint8)(unsafe.Add(a, uint32(Df+fx))) = uint8(Dg)
iM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
iI:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aK
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if CU != 1 {
		mv = CQ
		goto iO
	}
	CV = m.G1
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(CV)+uint32(_consts[18]))))
	if CW == 3 {
		goto iP
	}
	Fn406(m)
	a = m.M
iP:
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[19])))
	mv = CY
iO:
	if cj&1 != 0 {
		goto fU
	}
	if cj&65280 == 256 {
		goto bf
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(A)))
	fp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if CZ != fp {
		ft = fp
		goto bg
	}
	cW = 1
	C0 = m.G0
	aL = C0 - 16
	m.G0 = aL
	fq = cW + fp
	if uint32(cW) <= uint32(fq) {
		goto iQ
	}
	mw = 0
	Fn257(m, mw, mw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn620(m, b+248, mv+8, b+432, A, l4)
	a = m.M
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if C9 == -1 {
		goto iK
	}
	Da = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Da
	XP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XP
	mA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mA {
		goto bh
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mB
	if mB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bh:
	mC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mC {
		goto a
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mD
	if mD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ft + 1
	C7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C8 = 44
	*(*uint8)(unsafe.Add(a, uint32(C7+ft))) = uint8(C8)
	goto bf
iR:
	C6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ft = C6
	goto bg
iQ:
	mx = *(*int32)(unsafe.Add(a, uint32(A)))
	C1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	my = 8
	mz = mx << 1
	if uint32(fq) < uint32(mz) {
		goto iS
	}
	fr = fq
iT:
	if uint32(fr) < uint32(my) {
		goto iU
	}
	fs = fr
iV:
	Fn259(m, aL+4, mx, C1, fs, cW, cW)
	a = m.M
	C2 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if C2 != 1 {
		goto iW
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	C4 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn257(m, C3, C4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iS:
	fr = mz
	goto iT
iU:
	fs = my
	goto iV
iW:
	C5 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = fs
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = C5
	m.G0 = aL + 16
	goto iR
iL:
	mG = m.G1
	Fn296(m, mG+211340, 40, mG+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ec
	XX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XX
	Ed = m.G23
	nd = *(*int32)(unsafe.Add(a, uint32(Ed)))
	if 1073741823 < nd {
		goto a
	}
	Ee = m.G23
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(Ee))) = ne
	if ne != 0 {
		goto a
	}
	Ef = m.G23
	m.Env.X_Py_Dealloc(m, Ef)
	a = m.M
	goto a
aP:
	cX = b + 248
	DB = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	DC = *(*int32)(unsafe.Add(a, uint32(l3)))
	fz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if DC != fz {
		fB = fz
		goto iX
	}
	fA = 1
	Fn255(m, l3, fz, fA, fA, fA)
	a = m.M
	DD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fB = DD
iX:
	mS = 1
	cY = fB + mS
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cY
	mT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	DE = 91
	*(*uint8)(unsafe.Add(a, uint32(mT+fB))) = uint8(DE)
	if DB != 0 {
		mV = mS
		goto iY
	}
	DF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if DF != cY {
		fD = cY
		mU = mT
		goto iZ
	}
	fC = 1
	Fn255(m, l3, cY, fC, fC, fC)
	a = m.M
	DG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	DH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fD = DH
	mU = DG
iZ:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fD + 1
	DI = 93
	*(*uint8)(unsafe.Add(a, uint32(mU+fD))) = uint8(DI)
	mV = 0
iY:
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cX)+5)) = uint8(mV)
	DJ = 0
	*(*uint8)(unsafe.Add(a, uint32(cX)+4)) = uint8(DJ)
	*(*int32)(unsafe.Add(a, uint32(cX))) = -1
	mW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if mW == -1 {
		goto i0
	}
	XR = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = XR
	*(*int32)(unsafe.Add(a, uint32(l0))) = mW
	goto a
gt:
	*(*int32)(unsafe.Add(a, uint32(fy))) = -1
	goto aQ
gu:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 40
	mO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mO + 54873
	Dw = m.G2
	mP = 8
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = base.I64_extend_i32_u(Dw+mP)<<32 | base.I64_extend_i32_u(aM)
	Fn214(m, fy, mO+3861, aM+mP)
	a = m.M
	goto aQ
gv:
	mN = l4 + 212
	goto gw
i0:
	B = *(*int32)(unsafe.Add(a, uint32(b)+256))
	DK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	DL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = Fn370(m, ck)
	a = m.M
	cl = DK
i1:
	Fn297(m, b+248, aN)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch DM {
	case 0:
		goto i2
	default:
	case 2:
		goto i3
	}
	XS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = XS
	XT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = XV
	fE = m.G1
	DN = m.G0
	K = DN - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(K))) = fE + 206377
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = fE + 525636
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b + 432
	mX = m.G2
	x9 = 32
	mY = 8
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = base.I64_extend_i32_u(mX+28)<<(uint(x9)%64) | base.I64_extend_i32_u(K+mY)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = base.I64_extend_i32_u(mX+mY)<<(uint(x9)%64) | base.I64_extend_i32_u(K)
	DO = m.G1
	Fn217(m, DO+3518, K+16, fE+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i4:
	nb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nb {
		goto bi
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nc
	if nc != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bi:
	cl = cl&-65282 | 512
	goto i1
i3:
	m8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < m8 {
		goto bj
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = m9
	if m9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cl
	fK = b + 248
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if D6 == 1 {
		goto i5
	}
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+1)))
	if D7 == 0 {
		goto i6
	}
	bz = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	D8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	fL = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if D8 != fL {
		fN = fL
		goto i7
	}
	fM = 1
	Fn255(m, bz, fL, fM, fM, fM)
	a = m.M
	D9 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	fN = D9
i7:
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = fN + 1
	Ea = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Eb = 93
	*(*uint8)(unsafe.Add(a, uint32(Ea+fN))) = uint8(Eb)
i6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
i2:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aO
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if DP != 1 {
		mZ = DL
		goto i8
	}
	DQ = m.G1
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(DQ)+uint32(_consts[18]))))
	if DR == 3 {
		goto i9
	}
	Fn406(m)
	a = m.M
i9:
	DS = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[19])))
	mZ = DT
i8:
	if cl&1 != 0 {
		goto fV
	}
	if cl&65280 == 256 {
		goto bk
	}
	DU = *(*int32)(unsafe.Add(a, uint32(B)))
	fF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if DU != fF {
		fJ = fF
		goto bl
	}
	cZ = 1
	DV = m.G0
	aP = DV - 16
	m.G0 = aP
	fG = cZ + fF
	if uint32(cZ) <= uint32(fG) {
		goto ja
	}
	m0 = 0
	Fn257(m, m0, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn620(m, b+248, mZ+8, b+432, B, l4)
	a = m.M
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if D4 == -1 {
		goto i4
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D5
	XW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XW
	m4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < m4 {
		goto bm
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = m5
	if m5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bm:
	m6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < m6 {
		goto a
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = m7
	if m7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto a
bl:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fJ + 1
	D2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D3 = 44
	*(*uint8)(unsafe.Add(a, uint32(D2+fJ))) = uint8(D3)
	goto bk
jb:
	D1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fJ = D1
	goto bl
ja:
	m1 = *(*int32)(unsafe.Add(a, uint32(B)))
	DW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m2 = 8
	m3 = m1 << 1
	if uint32(fG) < uint32(m3) {
		goto jc
	}
	fH = fG
jd:
	if uint32(fH) < uint32(m2) {
		goto je
	}
	fI = fH
jf:
	Fn259(m, aP+4, m1, DW, fI, cZ, cZ)
	a = m.M
	DX = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if DX != 1 {
		goto jg
	}
	DY = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	DZ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Fn257(m, DY, DZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	fH = m3
	goto jd
je:
	fI = m2
	goto jf
jg:
	D0 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = fI
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = D0
	m.G0 = aP + 16
	goto jb
i5:
	na = m.G1
	Fn296(m, na+211340, 40, na+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	EE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = EE
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XZ
	nt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nt {
		goto a
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nu
	if nu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
gi:
	Fn372(m, b+248, C)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	no = 1
	Et = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if nn != no {
		goto jh
	}
	Fn637(m, b+248)
	a = m.M
jh:
	c0 = b + 248
	Eu = *(*int32)(unsafe.Add(a, uint32(l3)))
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Eu != fQ {
		fS = fQ
		goto ji
	}
	fR = 1
	Fn255(m, l3, fQ, fR, fR, fR)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fS = Ev
ji:
	c1 = 1
	c2 = fS + c1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c2
	np = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Ew = 91
	*(*uint8)(unsafe.Add(a, uint32(np+fS))) = uint8(Ew)
	if nn^no != c1 {
		fV = c1
		goto bn
	}
	if Et != 0 {
		fV = c1
		goto bn
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Ex != c2 {
		fU = c2
		nq = np
		goto jj
	}
	fT = 1
	Fn255(m, l3, c2, fT, fT, fT)
	a = m.M
	Ey = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Ez = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fU = Ez
	nq = Ey
jj:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fU + 1
	EA = 93
	*(*uint8)(unsafe.Add(a, uint32(nq+fU))) = uint8(EA)
	fV = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(c0)+5)) = uint8(fV)
	EB = 0
	*(*uint8)(unsafe.Add(a, uint32(c0)+4)) = uint8(EB)
	*(*int32)(unsafe.Add(a, uint32(c0))) = -1
	nr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if nr == -1 {
		goto jk
	}
	XY = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = XY
	*(*int32)(unsafe.Add(a, uint32(l0))) = nr
	goto a
gj:
	Ej = m.G1
	Fn449(m, b+248, Ej+604880, b+432)
	a = m.M
	Ek = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ek != 0 {
		goto fW
	}
	El = *(*int32)(unsafe.Add(a, uint32(b)+252))
	nf = El
	goto gk
gm:
	*(*int32)(unsafe.Add(a, uint32(fP))) = -1
	goto aO
gn:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 40
	nj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nj + 54873
	Er = m.G2
	nk = 8
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = base.I64_extend_i32_u(Er+nk)<<32 | base.I64_extend_i32_u(aQ)
	Fn214(m, fP, nj+3861, aQ+nk)
	a = m.M
	goto aO
gp:
	ni = l4 + 212
	goto gq
jk:
	D = *(*int32)(unsafe.Add(a, uint32(b)+256))
	EC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ED = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	c4 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if c4 == 0 {
		goto B
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c4)))
	if ns < 1073741824 {
		goto fX
	}
	goto B
gh:
	FY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = FY
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yd
	FZ = m.G14
	n4 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	if 1073741823 < n4 {
		goto a
	}
	F0 = m.G14
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(F0))) = n5
	if n5 != 0 {
		goto a
	}
	F1 = m.G14
	m.Env.X_Py_Dealloc(m, F1)
	a = m.M
	goto a
gb:
	c5 = b + 248
	EU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	EV = *(*int32)(unsafe.Add(a, uint32(l3)))
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if EV != fX {
		fZ = fX
		goto jl
	}
	fY = 1
	Fn255(m, l3, fX, fY, fY, fY)
	a = m.M
	EW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fZ = EW
jl:
	nB = 1
	c6 = fZ + nB
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c6
	nC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	EX = 123
	*(*uint8)(unsafe.Add(a, uint32(nC+fZ))) = uint8(EX)
	if EU != 0 {
		nE = nB
		goto jm
	}
	EY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if EY != c6 {
		f1 = c6
		nD = nC
		goto jn
	}
	f0 = 1
	Fn255(m, l3, c6, f0, f0, f0)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	E0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f1 = E0
	nD = EZ
jn:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f1 + 1
	E1 = 125
	*(*uint8)(unsafe.Add(a, uint32(nD+f1))) = uint8(E1)
	nE = 0
jm:
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(c5)+5)) = uint8(nE)
	E2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c5)+4)) = uint8(E2)
	*(*int32)(unsafe.Add(a, uint32(c5))) = -1
	ya = *(*int64)(unsafe.Add(a, uint32(b)+252))
	nF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if nF == -1 {
		goto jo
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ya
	*(*int32)(unsafe.Add(a, uint32(l0))) = nF
	goto a
gd:
	*(*int32)(unsafe.Add(a, uint32(fW))) = -1
	goto aN
ge:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 40
	nx = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR))) = nx + 54873
	EP = m.G2
	ny = 8
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = base.I64_extend_i32_u(EP+ny)<<32 | base.I64_extend_i32_u(aR)
	Fn214(m, fW, nx+3861, aR+ny)
	a = m.M
	goto aN
gf:
	nw = l4 + 212
	goto gg
jo:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ya
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nG {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = nG + 1
jp:
	f2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	E5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if f2 != E5 {
		goto bo
	}
	nH = b + 248 | 4
	c7 = b + 256
	nI = L
jq:
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E6 == -1 {
		goto fY
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f3
	E7 = m.Env.PyDict_Next(m, nI, b+68, b+432, b+248)
	a = m.M
	if E7 == f3 {
		goto jr
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E8 + -1
	R = *(*int32)(unsafe.Add(a, uint32(b)+432))
	nJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nJ {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = nJ + 1
js:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nK = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < nK {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = nK + 1
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f4
	E9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, E9, Fa, b+196, l4)
	a = m.M
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Fb == 0 {
		goto ju
	}
	X0 = *(*int64)(unsafe.Add(a, uint32(c7)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X0
	X1 = *(*int64)(unsafe.Add(a, uint32(c7)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X2
	X3 = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X3
	Fn623(m, b+392, b+432)
	a = m.M
	X4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Fc
	*(*int64)(unsafe.Add(a, uint32(l0))) = X4
jv:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nS = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < nS {
		goto bp
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = nT
	if nT != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bp:
	nU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nU {
		goto bq
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nV
	if nV != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bq:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nW = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < nW {
		goto a
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = nX
	if nX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	goto a
bo:
	n3 = m.G1
	FW = m.G0
	ab = FW - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = n3 + 50908
	FX = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+28)) = uint16(FX)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = n3 + 495620
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ab + 12
	Fn2772(m, ab+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jw:
	goto bo
br:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nY = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < nY {
		goto bs
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = nZ
	if nZ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
bs:
	n0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < n0 {
		goto bt
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = n1
	if n1 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bt:
	FU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	FV = *(*int32)(unsafe.Add(a, uint32(n2)+8))
	if FU == FV {
		nI = n2
		goto jq
	}
	goto jw
jx:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if FS < 1 {
		goto jy
	}
	FT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, FT)
	a = m.M
jy:
	Fn367(m, b+392)
	a = m.M
	goto br
ju:
	Fj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Fj != 1 {
		goto br
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	X6 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Fl
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Fk
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X6
	Fm = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = Fm + 44
	Fn546(m, b+248, E3+8, b+196, l4)
	a = m.M
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Fn != 1 {
		goto jz
	}
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X7
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X8
	X9 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X9
	Ya = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Ya
	Fn623(m, b+232, b+432)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nO
	yb = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = yb
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nO
	*(*int64)(unsafe.Add(a, uint32(l0))) = yb
bu:
	Fn367(m, b+392)
	a = m.M
	goto jv
jr:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nL = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < nL {
		goto bv
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = nM
	if nM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bv:
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X5
	f6 = b + 248
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if Fd == 1 {
		goto jA
	}
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+1)))
	if Fe == 0 {
		goto jB
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(bA)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if Ff != f7 {
		f9 = f7
		goto jC
	}
	f8 = 1
	Fn255(m, bA, f7, f8, f8, f8)
	a = m.M
	Fg = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	f9 = Fg
jC:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = f9 + 1
	Fh = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Fi = 125
	*(*uint8)(unsafe.Add(a, uint32(Fh+f9))) = uint8(Fi)
jB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
jA:
	nN = m.G1
	Fn296(m, nN+211340, 40, nN+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	Yb = *(*int64)(unsafe.Add(a, uint32(nH)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Yb
	Fo = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Fo
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Fp != 1 {
		nP = E4
		goto jD
	}
	Fq = m.G1
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(Fq)+uint32(_consts[18]))))
	if Fr == 3 {
		goto jE
	}
	Fn406(m)
	a = m.M
jE:
	Fs = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[19])))
	nP = Ft
jD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nP + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 184
	ga = b + 432
	c8 = b + 48
	nQ = b + 200
	aS = b + 248
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if Fu == 1 {
		goto jF
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(nQ)+8))
	Fw = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	if Fx == 1 {
		goto jG
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(o)))
	gb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Fy != gb {
		gd = gb
		goto jH
	}
	gc = 1
	Fn255(m, o, gb, gc, gc, gc)
	a = m.M
	Fz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gd = Fz
jH:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gd + 1
	FA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	FB = 44
	*(*uint8)(unsafe.Add(a, uint32(FA+gd))) = uint8(FB)
jG:
	FC = 2
	*(*uint8)(unsafe.Add(a, uint32(c8)+1)) = uint8(FC)
	Fn676(m, ga, o, Fw, Fv)
	a = m.M
	FD = *(*int32)(unsafe.Add(a, uint32(ga)))
	if FD != -1 {
		goto jI
	}
	FE = *(*int32)(unsafe.Add(a, uint32(o)))
	ge = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if FE != ge {
		gg = ge
		goto jJ
	}
	gf = 1
	Fn255(m, o, ge, gf, gf, gf)
	a = m.M
	FF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gg = FF
jJ:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gg + 1
	FG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	FH = 58
	*(*uint8)(unsafe.Add(a, uint32(FG+gg))) = uint8(FH)
	FI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if FI != 0 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = -1
	FJ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	FK = *(*int32)(unsafe.Add(a, uint32(aS)))
	FL = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn620(m, ga, FJ, FK, o, FL)
	a = m.M
	FM = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = FM + 1
jI:
	FO = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if FO == -1 {
		goto jx
	}
	FP = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = FP
	Yc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yc
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if FQ < 1 {
		goto bu
	}
	FR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, FR)
	a = m.M
	goto bu
jK:
	FN = m.G1
	Fn768(m, FN+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jF:
	nR = m.G1
	Fn296(m, nR+211340, 40, nR+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn644(m, b+248, c9)
	a = m.M
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gi != 0 {
		goto dQ
	}
	da = b + 248
	d = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Gj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Gk = *(*int32)(unsafe.Add(a, uint32(l3)))
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Gk != gl {
		gn = gl
		goto jL
	}
	gm = 1
	Fn255(m, l3, gl, gm, gm, gm)
	a = m.M
	Gl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gn = Gl
jL:
	oa = 1
	db = gn + oa
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = db
	ob = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Gm = 123
	*(*uint8)(unsafe.Add(a, uint32(ob+gn))) = uint8(Gm)
	if Gj != 0 {
		od = oa
		goto jM
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Gn != db {
		gq = db
		oc = ob
		goto jN
	}
	gp = 1
	Fn255(m, l3, db, gp, gp, gp)
	a = m.M
	Go = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Gp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gq = Gp
	oc = Go
jN:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gq + 1
	Gq = 125
	*(*uint8)(unsafe.Add(a, uint32(oc+gq))) = uint8(Gq)
	od = 0
jM:
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(da)+5)) = uint8(od)
	Gr = 0
	*(*uint8)(unsafe.Add(a, uint32(da)+4)) = uint8(Gr)
	*(*int32)(unsafe.Add(a, uint32(da))) = -1
	yc = *(*int64)(unsafe.Add(a, uint32(b)+252))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if oe == -1 {
		goto jO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yc
	*(*int32)(unsafe.Add(a, uint32(l0))) = oe
	of = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < of {
		goto a
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = og
	if og != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f6:
	*(*int32)(unsafe.Add(a, uint32(gk))) = -1
	goto aM
f7:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 40
	n8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aT))) = n8 + 54873
	Gf = m.G2
	n9 = 8
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = base.I64_extend_i32_u(Gf+n9)<<32 | base.I64_extend_i32_u(aT)
	Fn214(m, gk, n8+3861, aT+n9)
	a = m.M
	goto aM
f8:
	n7 = l4 + 212
	goto f9
ga:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
jO:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = yc
	Gs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Gt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		oi = gr
		goto jP
	}
	oh = gr + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = oh
	oi = oh
jP:
	gs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gs == 0 {
		jC = oi
		goto am
	}
	oj = b + 248 | 4
	ac = b + 256
	ok = 0
	gt = ok
	ol = ok
jQ:
	Gu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(Gu+gt)))
	om = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < om {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = om + 1
jR:
	Fn645(m, b+248, S)
	a = m.M
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gv == 1 {
		Yf = *(*int64)(unsafe.Add(a, uint32(ac)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = Yf
		Yg = *(*int64)(unsafe.Add(a, uint32(ac)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = Yg
		Yh = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = Yh
		Yi = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = Yi
		Fn623(m, b+392, b+432)
		a = m.M
		Yj = *(*int64)(unsafe.Add(a, uint32(b)+392))
		Gw = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Gw
		*(*int64)(unsafe.Add(a, uint32(l0))) = Yj
		goto n
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gx
	Gy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Gz = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, Gy, Gz, b+184, l4)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if GA != 1 {
		goto jS
	}
	Yk = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Yk
	Yl = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Ym
	Yn = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Yn
	Fn623(m, b+392, b+432)
	a = m.M
	Yo = *(*int64)(unsafe.Add(a, uint32(b)+392))
	GB = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = GB
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yo
jT:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	or = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < or {
		goto bw
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = os
	if os != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
bw:
	ot = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ot {
		goto n
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ou
	if ou != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto n
bx:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ov = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < ov {
		goto by
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = ow
	if ow != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
by:
	ox = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ox {
		goto bz
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = oy
	if oy != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bz:
	oz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < oz {
		goto bA
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = oA
	if oA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bA:
	oB = ol + 1
	oC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(gs) < uint32(oC) {
		goto jU
	}
	oD = oC
jV:
	if uint32(oD) <= uint32(oB) {
		goto dV
	}
	gt = gt + 4
	ol = oB
	goto jQ
jW:
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Hh < 1 {
		goto jX
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Hi)
	a = m.M
jX:
	Fn367(m, b+392)
	a = m.M
	goto bx
jS:
	GC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if GC != 1 {
		goto bx
	}
	GD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Yp = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	GE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = GE
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = GD
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Yp
	GF = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = GF + 44
	Fn546(m, b+248, Gs+8, b+184, l4)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if GG != 1 {
		goto jY
	}
	Yq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Yq
	Yr = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Yr
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Ys
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Yt
	Fn623(m, b+64, b+432)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = on
	yd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = on
	*(*int64)(unsafe.Add(a, uint32(l0))) = yd
bB:
	Fn367(m, b+392)
	a = m.M
	goto jT
jY:
	Yu = *(*int64)(unsafe.Add(a, uint32(oj)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Yu
	GH = *(*int32)(unsafe.Add(a, uint32(oj)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = GH
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if GI != 1 {
		oo = Gt
		goto jZ
	}
	GJ = m.G1
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(GJ)+uint32(_consts[18]))))
	if GK == 3 {
		goto j0
	}
	Fn406(m)
	a = m.M
j0:
	GL = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[19])))
	oo = GM
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oo + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 48
	gu = b + 432
	dc = b + 200
	op = b + 216
	aV = b + 248
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if GN == 1 {
		goto j1
	}
	GO = *(*int32)(unsafe.Add(a, uint32(op)+8))
	GP = *(*int32)(unsafe.Add(a, uint32(op)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+1)))
	if GQ == 1 {
		goto j2
	}
	GR = *(*int32)(unsafe.Add(a, uint32(p)))
	gv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if GR != gv {
		gx = gv
		goto j3
	}
	gw = 1
	Fn255(m, p, gv, gw, gw, gw)
	a = m.M
	GS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gx = GS
j3:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gx + 1
	GT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	GU = 44
	*(*uint8)(unsafe.Add(a, uint32(GT+gx))) = uint8(GU)
j2:
	GV = 2
	*(*uint8)(unsafe.Add(a, uint32(dc)+1)) = uint8(GV)
	Fn676(m, gu, p, GP, GO)
	a = m.M
	GW = *(*int32)(unsafe.Add(a, uint32(gu)))
	if GW != -1 {
		goto j4
	}
	GX = *(*int32)(unsafe.Add(a, uint32(p)))
	gy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if GX != gy {
		gA = gy
		goto j5
	}
	gz = 1
	Fn255(m, p, gy, gz, gz, gz)
	a = m.M
	GY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gA = GY
j5:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gA + 1
	GZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	G3 = 58
	*(*uint8)(unsafe.Add(a, uint32(GZ+gA))) = uint8(G3)
	G7 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if G7 != 0 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = -1
	G8 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	G9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	Ha = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn620(m, gu, G8, G9, p, Ha)
	a = m.M
	Hb = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = Hb + 1
j4:
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Hd == -1 {
		goto jW
	}
	He = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = He
	Yv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yv
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Hf < 1 {
		goto bB
	}
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Hg)
	a = m.M
	goto bB
j6:
	Hc = m.G1
	Fn768(m, Hc+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j1:
	oq = m.G1
	Fn296(m, oq+211340, 40, oq+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jU:
	oD = gs
	goto jV
f5:
	q = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if q == 0 {
		goto j7
	}
	Fn644(m, b+248, q)
	a = m.M
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Hl == 0 {
		goto j8
	}
	YB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = YB
	YC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = YC
	YD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = YD
	YE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = YE
	Fn623(m, b+392, b+432)
	a = m.M
	YF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hm
	*(*int64)(unsafe.Add(a, uint32(l0))) = YF
	oE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < oE {
		goto a
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = oF
	if oF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
j8:
	dd = b + 248
	e = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Hw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Hx = *(*int32)(unsafe.Add(a, uint32(l3)))
	gE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Hx != gE {
		gG = gE
		goto j9
	}
	gF = 1
	Fn255(m, l3, gE, gF, gF, gF)
	a = m.M
	Hy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gG = Hy
j9:
	oK = 1
	de = gG + oK
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = de
	oL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Hz = 123
	*(*uint8)(unsafe.Add(a, uint32(oL+gG))) = uint8(Hz)
	if Hw != 0 {
		oN = oK
		goto ka
	}
	HA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if HA != de {
		gI = de
		oM = oL
		goto kb
	}
	gH = 1
	Fn255(m, l3, de, gH, gH, gH)
	a = m.M
	HB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	HC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gI = HC
	oM = HB
kb:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gI + 1
	HD = 125
	*(*uint8)(unsafe.Add(a, uint32(oM+gI))) = uint8(HD)
	oN = 0
ka:
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(dd)+5)) = uint8(oN)
	HE = 0
	*(*uint8)(unsafe.Add(a, uint32(dd)+4)) = uint8(HE)
	*(*int32)(unsafe.Add(a, uint32(dd))) = -1
	ye = *(*int64)(unsafe.Add(a, uint32(b)+252))
	oO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if oO == -1 {
		goto kc
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ye
	*(*int32)(unsafe.Add(a, uint32(l0))) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oP {
		goto bC
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oQ
	if oQ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bC:
	oR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < oR {
		goto a
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = oS
	if oS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
j7:
	gD = b + 248
	Hn = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ho = *(*int32)(unsafe.Add(a, uint32(c+12)))
	oG = *(*int32)(unsafe.Add(a, uint32(l2)))
	Hp = m.G0
	aW = Hp - 16
	m.G0 = aW
	Hq = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Hr = m.G15
	if oG == Hr {
		goto kd
	}
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Hs&255 != 0 {
		goto ke
	}
	if Hq != 0 {
		goto kf
	}
	oH = 0
kg:
	Fn594(m, l4+144, oH, Hn, Ho, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gD))) = -1
bD:
	m.G0 = aW + 16
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Hu == -1 {
		goto kh
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hv
	YG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = YG
	goto a
kd:
	*(*int32)(unsafe.Add(a, uint32(gD))) = -1
	goto bD
ke:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 40
	oI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oI + 54873
	Ht = m.G2
	oJ = 8
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = base.I64_extend_i32_u(Ht+oJ)<<32 | base.I64_extend_i32_u(aW)
	Fn214(m, gD, oI+3861, aW+oJ)
	a = m.M
	goto bD
kf:
	oH = l4 + 212
	goto kg
kh:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
kc:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ye
	HF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	HG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gJ {
		oU = gJ
		goto ki
	}
	oT = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = oT
	oU = oT
ki:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gK == 0 {
		jv = oU
		goto ap
	}
	oV = b + 248 | 4
	ad = b + 256
	oW = 0
	gL = oW
	oX = oW
kj:
	HH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(HH+gL)))
	oY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oY {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = oY + 1
kk:
	Fn645(m, b+248, T)
	a = m.M
	HI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HI == 1 {
		YH = *(*int64)(unsafe.Add(a, uint32(ad)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = YH
		YI = *(*int64)(unsafe.Add(a, uint32(ad)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = YI
		YJ = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = YJ
		YK = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = YK
		Fn623(m, b+392, b+432)
		a = m.M
		YL = *(*int64)(unsafe.Add(a, uint32(b)+392))
		HJ = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HJ
		*(*int64)(unsafe.Add(a, uint32(l0))) = YL
		goto o
	}
	HK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HK
	HL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	HM = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, HL, HM, b+184, l4)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HN != 1 {
		goto kl
	}
	YM = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = YM
	YN = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = YO
	YP = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = YP
	Fn623(m, b+392, b+432)
	a = m.M
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	HO = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HO
	*(*int64)(unsafe.Add(a, uint32(l0))) = YQ
km:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o3 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < o3 {
		goto bE
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = o4
	if o4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
bE:
	o5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < o5 {
		goto o
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = o6
	if o6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto o
bF:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o7 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < o7 {
		goto bG
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = o8
	if o8 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
bG:
	o9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < o9 {
		goto bH
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pa
	if pa != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bH:
	pb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < pb {
		goto bI
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = pc
	if pc != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bI:
	pd = oX + 1
	pe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(gK) < uint32(pe) {
		goto kn
	}
	pf = pe
ko:
	if uint32(pf) <= uint32(pd) {
		goto d0
	}
	gL = gL + 4
	oX = pd
	goto kj
kp:
	Io = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Io < 1 {
		goto kq
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Ip)
	a = m.M
kq:
	Fn367(m, b+392)
	a = m.M
	goto bF
kl:
	HP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if HP != 1 {
		goto bF
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	YR = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	HR = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = HR
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = HQ
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = YR
	HS = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = HS + 44
	Fn546(m, b+248, HF+8, b+184, l4)
	a = m.M
	HT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HT != 1 {
		goto kr
	}
	YS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = YS
	YT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = YT
	YU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = YU
	YV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = YV
	Fn623(m, b+64, b+432)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oZ
	yf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = yf
bJ:
	Fn367(m, b+392)
	a = m.M
	goto km
kr:
	YW = *(*int64)(unsafe.Add(a, uint32(oV)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = YW
	HU = *(*int32)(unsafe.Add(a, uint32(oV)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = HU
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if HV != 1 {
		o0 = HG
		goto ks
	}
	HW = m.G1
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(HW)+uint32(_consts[18]))))
	if HX == 3 {
		goto kt
	}
	Fn406(m)
	a = m.M
kt:
	HY = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[19])))
	o0 = HZ
ks:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = o0 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 48
	gM = b + 432
	df = b + 200
	o1 = b + 216
	aY = b + 248
	H0 = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if H0 == 1 {
		goto ku
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(o1)+8))
	H2 = *(*int32)(unsafe.Add(a, uint32(o1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(df)+4))
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(df)+1)))
	if H3 == 1 {
		goto kv
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(r)))
	gN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H4 != gN {
		gP = gN
		goto kw
	}
	gO = 1
	Fn255(m, r, gN, gO, gO, gO)
	a = m.M
	H5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gP = H5
kw:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gP + 1
	H6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H7 = 44
	*(*uint8)(unsafe.Add(a, uint32(H6+gP))) = uint8(H7)
kv:
	H8 = 2
	*(*uint8)(unsafe.Add(a, uint32(df)+1)) = uint8(H8)
	Fn676(m, gM, r, H2, H1)
	a = m.M
	H9 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if H9 != -1 {
		goto kx
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(r)))
	gQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if Ia != gQ {
		gS = gQ
		goto ky
	}
	gR = 1
	Fn255(m, r, gQ, gR, gR, gR)
	a = m.M
	Ib = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gS = Ib
ky:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gS + 1
	Ic = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Id = 58
	*(*uint8)(unsafe.Add(a, uint32(Ic+gS))) = uint8(Id)
	Ie = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if Ie != 0 {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = -1
	If = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	Ig = *(*int32)(unsafe.Add(a, uint32(aY)))
	Ih = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn620(m, gM, If, Ig, r, Ih)
	a = m.M
	Ii = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = Ii + 1
kx:
	Ik = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Ik == -1 {
		goto kp
	}
	Il = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Il
	YX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = YX
	Im = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Im < 1 {
		goto bJ
	}
	In = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, In)
	a = m.M
	goto bJ
kz:
	Ij = m.G1
	Fn768(m, Ij+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ku:
	o2 = m.G1
	Fn296(m, o2+211340, 40, o2+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kn:
	pf = gK
	goto ko
f4:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dg == 0 {
		goto kA
	}
	dh = b + 248
	Is = *(*int32)(unsafe.Add(a, uint32(dg)))
	It = *(*int32)(unsafe.Add(a, uint32(Is)+8))
	Iu = *(*int32)(unsafe.Add(a, uint32(l3)))
	gV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Iu != gV {
		gX = gV
		goto kB
	}
	gW = 1
	Fn255(m, l3, gV, gW, gW, gW)
	a = m.M
	Iv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gX = Iv
kB:
	pg = 1
	di = gX + pg
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = di
	ph = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Iw = 123
	*(*uint8)(unsafe.Add(a, uint32(ph+gX))) = uint8(Iw)
	if It != 0 {
		pj = pg
		goto kC
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Ix != di {
		gZ = di
		pi = ph
		goto kD
	}
	gY = 1
	Fn255(m, l3, di, gY, gY, gY)
	a = m.M
	Iy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Iz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gZ = Iz
	pi = Iy
kD:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gZ + 1
	IA = 125
	*(*uint8)(unsafe.Add(a, uint32(pi+gZ))) = uint8(IA)
	pj = 0
kC:
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(dh)+5)) = uint8(pj)
	IB = 0
	*(*uint8)(unsafe.Add(a, uint32(dh)+4)) = uint8(IB)
	*(*int32)(unsafe.Add(a, uint32(dh))) = -1
	yg = *(*int64)(unsafe.Add(a, uint32(b)+252))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if pk != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yg
		*(*int32)(unsafe.Add(a, uint32(l0))) = pk
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yg
	IL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	IM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	pp = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < pp {
		cn = g1
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = pp + 1
	IN = *(*int32)(unsafe.Add(a, uint32(dg)))
	cn = IN
kE:
	g2 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	IO = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if g2 != IO {
		goto bK
	}
	pq = b + 248 | 4
	dj = b + 256
	pr = cn
kF:
	IP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if IP == -1 {
		goto fZ
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g3
	IQ = m.Env.PyDict_Next(m, pr, b+68, b+432, b+248)
	a = m.M
	if IQ == g3 {
		goto kG
	}
	IR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = IR + -1
	U = *(*int32)(unsafe.Add(a, uint32(b)+432))
	ps = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ps {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ps + 1
kH:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pt = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < pt {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = pt + 1
kI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g4
	IS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	IT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, IS, IT, b+196, l4)
	a = m.M
	IU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if IU == 0 {
		goto kJ
	}
	Y4 = *(*int64)(unsafe.Add(a, uint32(dj)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(dj)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y5
	Y6 = *(*int64)(unsafe.Add(a, uint32(dj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y6
	Y7 = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y7
	Fn623(m, b+392, b+432)
	a = m.M
	Y8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	IV = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = IV
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y8
kK:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pB = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < pB {
		goto bL
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = pC
	if pC != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bL:
	pD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pD {
		goto bM
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pE
	if pE != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bM:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pF = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pF {
		goto a
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = pG
	if pG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
	goto a
kA:
	g0 = b + 248
	IC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ID = *(*int32)(unsafe.Add(a, uint32(c+12)))
	pl = *(*int32)(unsafe.Add(a, uint32(l2)))
	IE = m.G0
	aZ = IE - 16
	m.G0 = aZ
	IF = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	IG = m.G15
	if pl == IG {
		goto kL
	}
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if IH&255 != 0 {
		goto kM
	}
	if IF != 0 {
		goto kN
	}
	pm = 0
kO:
	Fn594(m, l4+144, pm, IC, ID, pl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0))) = -1
bN:
	m.G0 = aZ + 16
	IJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if IJ == -1 {
		goto kP
	}
	IK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = IK
	Y3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y3
	goto a
kL:
	*(*int32)(unsafe.Add(a, uint32(g0))) = -1
	goto bN
kM:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 40
	pn = m.G1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pn + 54873
	II = m.G2
	po = 8
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = base.I64_extend_i32_u(II+po)<<32 | base.I64_extend_i32_u(aZ)
	Fn214(m, g0, pn+3861, aZ+po)
	a = m.M
	goto bN
kN:
	pm = l4 + 212
	goto kO
kP:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
bK:
	pM = m.G1
	JF = m.G0
	ae = JF - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = pM + 50908
	JG = 1
	*(*uint16)(unsafe.Add(a, uint32(ae)+28)) = uint16(JG)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = pM + 495620
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ae + 12
	Fn2772(m, ae+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kQ:
	goto bK
bO:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pH = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pH {
		goto bP
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = pI
	if pI != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
bP:
	pJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pJ {
		goto bQ
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pK
	if pK != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bQ:
	JD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	JE = *(*int32)(unsafe.Add(a, uint32(pL)+8))
	if JD == JE {
		pr = pL
		goto kF
	}
	goto kQ
kR:
	JB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if JB < 1 {
		goto kS
	}
	JC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, JC)
	a = m.M
kS:
	Fn367(m, b+392)
	a = m.M
	goto bO
kJ:
	I2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if I2 != 1 {
		goto bO
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Za = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	I4 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = I4
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = I3
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Za
	I5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = I5 + 44
	Fn546(m, b+248, IL+8, b+196, l4)
	a = m.M
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if I6 != 1 {
		goto kT
	}
	Zb = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Zb
	Zc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Zc
	Zd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Zd
	Ze = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Ze
	Fn623(m, b+232, b+432)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = px
	yh = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = yh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = px
	*(*int64)(unsafe.Add(a, uint32(l0))) = yh
bR:
	Fn367(m, b+392)
	a = m.M
	goto kK
kG:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pu = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < pu {
		goto bS
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = pv
	if pv != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
bS:
	Y9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y9
	g6 = b + 248
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if IW == 1 {
		goto kU
	}
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(g6)+1)))
	if IX == 0 {
		goto kV
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	IY = *(*int32)(unsafe.Add(a, uint32(bB)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if IY != g7 {
		g9 = g7
		goto kW
	}
	g8 = 1
	Fn255(m, bB, g7, g8, g8, g8)
	a = m.M
	IZ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	g9 = IZ
kW:
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = g9 + 1
	I0 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	I1 = 125
	*(*uint8)(unsafe.Add(a, uint32(I0+g9))) = uint8(I1)
kV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
kU:
	pw = m.G1
	Fn296(m, pw+211340, 40, pw+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kT:
	Zf = *(*int64)(unsafe.Add(a, uint32(pq)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Zf
	I7 = *(*int32)(unsafe.Add(a, uint32(pq)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = I7
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if I8 != 1 {
		py = IM
		goto kX
	}
	I9 = m.G1
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(I9)+uint32(_consts[18]))))
	if Ja == 3 {
		goto kY
	}
	Fn406(m)
	a = m.M
kY:
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[19])))
	py = Jc
kX:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = py + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 184
	ha = b + 432
	dk = b + 48
	pz = b + 200
	a0 = b + 248
	Jd = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if Jd == 1 {
		goto kZ
	}
	Je = *(*int32)(unsafe.Add(a, uint32(pz)+8))
	Jf = *(*int32)(unsafe.Add(a, uint32(pz)+4))
	s = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+1)))
	if Jg == 1 {
		goto k0
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(s)))
	hb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Jh != hb {
		hd = hb
		goto k1
	}
	hc = 1
	Fn255(m, s, hb, hc, hc, hc)
	a = m.M
	Ji = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hd = Ji
k1:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hd + 1
	Jj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Jk = 44
	*(*uint8)(unsafe.Add(a, uint32(Jj+hd))) = uint8(Jk)
k0:
	Jl = 2
	*(*uint8)(unsafe.Add(a, uint32(dk)+1)) = uint8(Jl)
	Fn676(m, ha, s, Jf, Je)
	a = m.M
	Jm = *(*int32)(unsafe.Add(a, uint32(ha)))
	if Jm != -1 {
		goto k2
	}
	Jn = *(*int32)(unsafe.Add(a, uint32(s)))
	he = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Jn != he {
		hg = he
		goto k3
	}
	hf = 1
	Fn255(m, s, he, hf, hf, hf)
	a = m.M
	Jo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hg = Jo
k3:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hg + 1
	Jp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Jq = 58
	*(*uint8)(unsafe.Add(a, uint32(Jp+hg))) = uint8(Jq)
	Jr = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if Jr != 0 {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = -1
	Js = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Jt = *(*int32)(unsafe.Add(a, uint32(a0)))
	Ju = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn620(m, ha, Js, Jt, s, Ju)
	a = m.M
	Jv = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = Jv + 1
k2:
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Jx == -1 {
		goto kR
	}
	Jy = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Jy
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Zg
	Jz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Jz < 1 {
		goto bR
	}
	JA = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, JA)
	a = m.M
	goto bR
k4:
	Jw = m.G1
	Fn768(m, Jw+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kZ:
	pA = m.G1
	Fn296(m, pA+211340, 40, pA+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k5:
	Ky = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Kz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+464))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+460))
	KA = *(*int32)(unsafe.Add(a, uint32(b)+456))
	KB = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	KC = m.G15
	if cp == KC {
		goto J
	}
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if KD != 0 {
		goto k6
	}
	if KB != 0 {
		goto k7
	}
	qj = 0
k8:
	Fn594(m, l4+144, qj, Kz, Ky, cp)
	a = m.M
	goto J
bT:
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+192)))
	Fn586(m, b+248, Kr, cq, qd, Ks)
	a = m.M
	Kt = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Kt == 0 {
		goto k9
	}
	ZS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ZS
	ZT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ZT
	ZU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ZU
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ZV
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
bU:
	ZK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ZK
	ZL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ZL
	ZM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ZM
	ZN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ZN
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 1
	af = b + 440
	Kk = m.G4
	bD = *(*int32)(unsafe.Add(a, uint32(Kk)))
	p5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < p5 {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = p5 + 1
la:
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(af)+28)))
	if Kl == 3 {
		goto lb
	}
	Km = Fn615(m, af)
	a = m.M
	p6 = Km
lc:
	Kp = *(*int32)(unsafe.Add(a, uint32(p6)))
	bE = *(*int32)(unsafe.Add(a, uint32(Kp)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p7 {
		goto ld
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = p7 + 1
ld:
	Kq = m.Env.PyErr_GivenExceptionMatches(m, bE, bD)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p9 {
		goto bV
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qa
	if qa != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bV:
	qb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qb {
		goto bW
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qc
	if qc != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bW:
	if Kq != 0 {
		goto k5
	}
	ZO = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ZP
	ZQ = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ZR
	Fn626(m, b+64, b+248)
	a = m.M
	goto b
le:
	Fn189(m, b+392)
	a = m.M
	goto bU
f3:
	J7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if J7 != 0 {
		goto lf
	}
	J8 = m.G15
	if hk == J8 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	pV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = pV + 54873
	J9 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(J9+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, pV+3861, b+392)
	a = m.M
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ka == -1 {
		goto bX
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kb
	ZC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ZC
	goto b
f2:
	hm = m.G1
	Zw = *(*int64)(unsafe.Add(a, uint32(hm)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Zw
	J3 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if J3 != 2 {
		goto lg
	}
	pT = hm + 501596
lh:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	J6 = *(*int32)(unsafe.Add(a, uint32(pT)))
	pU = m.Env.PyObject_GetAttr(m, cp, J6)
	a = m.M
	if pU != 0 {
		cq = cp
		qd = pU
		goto bT
	}
	Fn286(m, b+248)
	a = m.M
	Zx = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Zx != 1 {
		goto le
	}
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Zy
	Zz = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ZA
	ZB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ZB
	goto bU
f1:
	JK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(l2)))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn584(m, b+432, JK, dl, pO)
	a = m.M
	JL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if JL == 1 {
		Zl = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = Zl
		Zm = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = Zm
		Zn = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = Zn
		Zo = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = Zo
		Fn626(m, b+64, b+248)
		a = m.M
		goto b
	}
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if JM != 0 {
		goto li
	}
	JN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	JO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	JP = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	JQ = m.G15
	if dl == JQ {
		goto E
	}
	if pO&255 != 0 {
		goto lj
	}
	if JP != 0 {
		goto lk
	}
	pP = 0
ll:
	Fn594(m, l4+144, pP, JO, JN, dl)
	a = m.M
	goto E
li:
	hl = m.G1
	Zq = *(*int64)(unsafe.Add(a, uint32(hl)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Zq
	JU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if JU != 2 {
		goto lm
	}
	dm = hl + 503260
ln:
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	JX = *(*int32)(unsafe.Add(a, uint32(dm)))
	co = m.Env.PyObject_GetAttr(m, dn, JX)
	a = m.M
	if co != 0 {
		goto lo
	}
	Fn286(m, b+248)
	a = m.M
	Zr = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Zr != 1 {
		goto lp
	}
	Zs = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Zs
	Zt = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Zt
	Zu = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Zu
	Zv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Zv
lq:
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	pQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = pQ + 54873
	JR = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(JR+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, pQ+3861, b+392)
	a = m.M
	JS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if JS == -1 {
		goto E
	}
	JT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = JT
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Zp
	goto b
lk:
	pP = l4 + 212
	goto ll
lm:
	JV = m.G1
	JW = Fn272(m, JV+503256, b+248)
	a = m.M
	dm = JW
	goto ln
lo:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = co
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if JY == 0 {
		goto at
	}
	pR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(pR)+8)))
	if 1 < uint32(JZ) {
		goto lr
	}
	J0 = int32(*(*uint8)(unsafe.Add(a, uint32(pR)+48)))
	if J0 != 0 {
		goto at
	}
lr:
	pS = m.G1
	J1 = int32(*(*uint8)(unsafe.Add(a, uint32(pS)+uint32(_consts[18]))))
	if J1 == 3 {
		jt = pS + 604704
		goto F
	}
	J2 = m.G1
	Fn406(m)
	a = m.M
	jt = J2 + 604704
	goto F
lp:
	Fn189(m, b+392)
	a = m.M
	goto lq
lg:
	J4 = m.G1
	J5 = Fn272(m, J4+501592, b+248)
	a = m.M
	pT = J5
	goto lh
lf:
	hn = m.G1
	ZE = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = ZE
	Kg = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if Kg != 2 {
		goto ls
	}
	p2 = hn + 501612
lt:
	p3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Kj = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyObject_GetAttr(m, p3, Kj)
	a = m.M
	if p4 != 0 {
		cq = p3
		qd = p4
		goto bT
	}
	Fn286(m, b+248)
	a = m.M
	ZF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if ZF != 1 {
		goto lu
	}
	ZG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ZG
	ZH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ZI
	ZJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ZJ
lv:
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
bX:
	pW = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bC = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pX {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = pX + 1
lw:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bC
	Kc = Fn318(m, pW, l2, b+392)
	a = m.M
	pY = Kc & 255
	if pY != 39 {
		pZ = pY
		goto lx
	}
	Kd = Fn319(m, pW, l2)
	a = m.M
	pZ = Kd & 255
lx:
	p0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p0 {
		goto bY
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p1
	if p1 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bY:
	Fn671(m, b+248, pZ, l2, l3, l4)
	a = m.M
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ke != -1 {
		Kf = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kf
		ZD = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ZD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
ls:
	Kh = m.G1
	Ki = Fn272(m, Kh+501608, b+248)
	a = m.M
	p2 = Ki
	goto lt
lu:
	Fn189(m, b+392)
	a = m.M
	goto lv
bZ:
	p8 = m.G1
	Fn296(m, p8+211340, 40, p8+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lb:
	Kn = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if Kn != 1 {
		goto bZ
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if Ko != 0 {
		goto bZ
	}
	p6 = b + 464
	goto lc
k9:
	do = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = do
	qe = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qe {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = qe + 1
ly:
	Ku = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = cq
	Kv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn620(m, b+248, Kv+8, b+232, l3, l4)
	a = m.M
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Kw == -1 {
		goto lz
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kx
	ZW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ZW
lA:
	dp = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = Ku
	if dp == 0 {
		goto O
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < qf {
		goto O
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = qg
	if qg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
O:
	qh = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qh {
		goto b
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = qi
	if qi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto b
lz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto lA
k6:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	qk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = qk + 54873
	KE = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(KE+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, qk+3861, b+392)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if KF == -1 {
		goto J
	}
	KG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = KG
	ZX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ZX
	goto I
k7:
	qj = l4 + 212
	goto k8
f0:
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if KK != 0 {
		goto lB
	}
	KL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	KM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	KN = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	KO = m.G15
	if V == KO {
		goto K
	}
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if KP != 0 {
		goto lC
	}
	if KN != 0 {
		goto lD
	}
	ql = 0
lE:
	Fn594(m, l4+144, ql, KM, KL, V)
	a = m.M
	goto K
lB:
	qn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qn {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = qn + 1
lF:
	qo = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = V
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if KT != 2 {
		goto ej
	}
	qp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	KU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	KV = *(*int32)(unsafe.Add(a, uint32(l3)))
	hp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if KV != hp {
		ht = hp
		goto b0
	}
	dq = 1
	KW = m.G0
	a1 = KW - 16
	m.G0 = a1
	hq = dq + hp
	if uint32(dq) <= uint32(hq) {
		goto lG
	}
	qq = 0
	Fn257(m, qq, qq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	qm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qm + 54873
	KQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(KQ+8)<<32 | base.I64_extend_i32_u(b+64)
	Fn214(m, b+248, qm+3861, b+392)
	a = m.M
	KR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if KR == -1 {
		goto K
	}
	KS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = KS
	Z2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z2
	goto d
lD:
	ql = l4 + 212
	goto lE
b0:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ht + 1
	K3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	K4 = 123
	*(*uint8)(unsafe.Add(a, uint32(K3+ht))) = uint8(K4)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(l3)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	hu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hu + 55263
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hu + 55250
	K5 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 479
	if K5 != 2 {
		goto lH
	}
	K6 = m.G1
	dr = K6 + 604600
lI:
	La = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if La == 0 {
		goto b1
	}
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Lb&1 != 0 {
		goto b1
	}
	hv = k + 88
b2:
	qv = k + 16
	if qp != 0 {
		goto lJ
	}
	jo = 0
	goto aw
lK:
	K2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ht = K2
	goto b0
lG:
	qr = *(*int32)(unsafe.Add(a, uint32(l3)))
	KX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	qs = 8
	qt = qr << 1
	if uint32(hq) < uint32(qt) {
		goto lL
	}
	hr = hq
lM:
	if uint32(hr) < uint32(qs) {
		goto lN
	}
	hs = hr
lO:
	Fn259(m, a1+4, qr, KX, hs, dq, dq)
	a = m.M
	KY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if KY != 1 {
		goto lP
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	K0 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, KZ, K0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lL:
	hr = qt
	goto lM
lN:
	hs = qs
	goto lO
lP:
	K1 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = hs
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = K1
	m.G0 = a1 + 16
	goto lK
lH:
	K7 = m.G1
	Fn453(m, b+248, K7+604596, b+392)
	a = m.M
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if K8 != 0 {
		goto ei
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dr = K9
	goto lI
b1:
	qu = m.G1
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(qu)+uint32(_consts[18]))))
	if Lc == 3 {
		hv = qu + 604704
		goto b2
	}
	Ld = m.G1
	Fn406(m)
	a = m.M
	hv = Ld + 604704
	goto b2
lJ:
	ag = b + 392 | 4
	qw = k + 76
	qx = 0
	hw = KU
	W = qx
	qy = qp << 2
	a2 = qx
lQ:
	g = *(*int32)(unsafe.Add(a, uint32(hw)))
	qz = m.Env.PyObject_GetAttr(m, V, g)
	a = m.M
	if qz != 0 {
		goto lR
	}
	Fn286(m, b+248)
	a = m.M
	Z3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Z3 != 1 {
		goto lS
	}
	Z4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z4
	Z5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z6
	Z7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z7
lT:
	yi = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yk
	qD = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qD
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = yk
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = yj
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = yi
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Lk
	Fn626(m, b+48, b+248)
	a = m.M
	goto e
j:
	rx = qy + -4
	if rx == 0 {
		jo = bH
		goto aw
	}
	hw = hw + 4
	W = cs
	qy = rx
	a2 = bH
	goto lQ
b3:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cs = rv
	bH = rw
	goto j
f:
	Mv = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[26])))
	if 0 < Mw {
		goto lU
	}
	Fn224(m, x)
	a = m.M
P:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rr = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < rr {
		goto b4
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = rs
	if rs != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
b4:
	rt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rt {
		cs = E
		bH = F
		goto j
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ru
	if ru != 0 {
		cs = E
		bH = F
		goto j
	}
	rv = E
	rw = F
	goto b3
lV:
	ro = m.G1
	Fn217(m, ro+211340, 81, ro+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lW:
	Mr = m.G1
	Ms = m.G0
	rn = 32
	ah = Ms - rn
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = qH
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dt
	Mt = m.G2
	yl = base.I64_extend_i32_u(Mt+rn) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = yl | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = yl | base.I64_extend_i32_u(ah+12)
	Mu = m.G1
	Fn217(m, Mu+1375, ah+16, Mr+494544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lX:
	a3 = qI + 1
	a4 = a2 + Ls
	qT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if qT == 0 {
		goto lY
	}
	LM = *(*int32)(unsafe.Add(a, uint32(b)+260))
	LN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	qU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= qU {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = qU + 1
lZ:
	qV = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = qV
	qW = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = qW + 54
	aal = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = LM
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = LN
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = qW + 44
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aal
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+32)))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+199)))
	LP = *(*int32)(unsafe.Add(a, uint32(bG)))
	LQ = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = LQ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 196
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if LR == 1 {
		goto lV
	}
	if LP != 0 {
		goto l0
	}
	qY = 20
l1:
	if qX == 2 {
		goto l2
	}
	qZ = qX
l3:
	if qZ&1 != 0 {
		goto l4
	}
	q0 = 20
l5:
	q1 = bG + q0
	LS = *(*int32)(unsafe.Add(a, uint32(q1)+8))
	LT = *(*int32)(unsafe.Add(a, uint32(q1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if LU == 1 {
		goto b5
	}
	LV = *(*int32)(unsafe.Add(a, uint32(O)))
	hA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if LV != hA {
		hE = hA
		goto b6
	}
	dv = 1
	LW = m.G0
	a5 = LW - 16
	m.G0 = a5
	hB = dv + hA
	if uint32(dv) <= uint32(hB) {
		goto l6
	}
	q2 = 0
	Fn257(m, q2, q2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(k)+108)))
	if Ly == 2 {
		goto l8
	}
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Lz != 1 {
		x = N
		E = W
		F = a2
		goto f
	}
	LA = *(*int32)(unsafe.Add(a, uint32(l2)))
	LB = m.G0
	h = LB - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 200
	LC = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(LC+46)<<32 | base.I64_extend_i32_u(h+12)
	LD = m.G1
	Fn214(m, h+52, LD+30066, h+16)
	a = m.M
	LE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(LE)))
	qL = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < qL {
		qM = hz
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = qL + 1
	LF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	qM = LG
l9:
	LH = *(*int32)(unsafe.Add(a, uint32(LA+4)))
	Fn775(m, h+32, LH)
	a = m.M
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = qN
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = qN
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = qM
	aaj = *(*int64)(unsafe.Add(a, uint32(h)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = aaj
	LI = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = LI
	qO = h + 16
	Fn548(m, b+248, qO)
	a = m.M
	Fn422(m, qO)
	a = m.M
	m.G0 = h + 64
	Fn626(m, b+48, b+248)
	a = m.M
	goto p
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = qK
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qJ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+33)))
	Lt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Lu = *(*int32)(unsafe.Add(a, uint32(k+20)))
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Lw = *(*int32)(unsafe.Add(a, uint32(dr)))
	Fn574(m, b+248, Lt, Lu, b+192, Lv, bG, l4, Lw)
	a = m.M
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Lx == 0 {
		goto lX
	}
	aaf = *(*int64)(unsafe.Add(a, uint32(b)+256))
	aag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aag
	aah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aah
	aai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aaf
	Fn626(m, b+48, b+392)
	a = m.M
	goto p
b8:
	Ll = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(Ll)+87)))
	if Lm&16 != 0 {
		goto ma
	}
	Ln = m.G6
	qE = *(*int32)(unsafe.Add(a, uint32(Ln)))
	if 1073741823 < qE {
		goto mb
	}
	Lo = m.G6
	*(*int32)(unsafe.Add(a, uint32(Lo))) = qE + 1
mb:
	Lp = m.G6
	Fn274(m, b+256, g, Lp)
	a = m.M
mc:
	aab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	aac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aac
	aad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aad
	aae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aab
	Fn626(m, b+48, b+392)
	a = m.M
	goto ay
lS:
	Fn189(m, b+392)
	a = m.M
	goto lT
lR:
	qA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qA {
		goto md
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = qA + 1
md:
	Le = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Le
	Z8 = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z8
	Z9 = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aaa
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qz
	Lf = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if uint32(Lf) <= uint32(W) {
		goto b8
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(qw)))
	cr = Lg + W*36
	ds = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	if ds != g {
		goto b8
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741824 <= qB {
		qC = ds
		goto me
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = qB + 1
	Lh = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	qC = Lh
me:
	Li = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	Lj = *(*int32)(unsafe.Add(a, uint32(cr)+24))
	v = qC
	bG = cr
	qI = W
	qJ = Lj
	qK = Li
	goto b7
mf:
	N = *(*int32)(unsafe.Add(a, uint32(b)+252))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qG = Fn573(m, k+24, hx, hy)
	a = m.M
	if qG == 0 {
		goto l7
	}
	dt = *(*int32)(unsafe.Add(a, uint32(qG)))
	qH = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if uint32(qH) <= uint32(dt) {
		goto lW
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(qw)))
	v = N
	bG = Lr + dt*36
	qI = dt
	qJ = hx
	qK = hy
	goto b7
ma:
	qF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qF {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = qF + 1
mg:
	Fn572(m, b+248, g)
	a = m.M
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Lq == 0 {
		goto mf
	}
	goto mc
l8:
	qP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= qP {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = qP + 1
mh:
	qQ = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = qQ
	LJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = LJ + 54
	Fn675(m, b+248, qv, b+200, b+196, l4, dr, hv, b+184)
	a = m.M
	LK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LK != -1 {
		LL = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = LL
		aak = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aak
		Fn578(m, b+392)
		a = m.M
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = qQ
	if du == 0 {
		x = N
		E = W
		F = a2
		goto f
	}
	qR = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < qR {
		x = N
		E = W
		F = a2
		goto f
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = qS
	if qS != 0 {
		x = N
		E = W
		F = a2
		goto f
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	x = N
	E = W
	F = a2
	goto f
mi:
	dw = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	dx = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	aan = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = aan
	if dx == 0 {
		goto Q
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < rh {
		goto Q
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = ri
	if ri != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
Q:
	if dw == 0 {
		goto R
	}
	rj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < rj {
		goto R
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = rk
	if rk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
R:
	dy = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = qV
	if dy == 0 {
		x = v
		E = a3
		F = a4
		goto f
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < rl {
		x = v
		E = a3
		F = a4
		goto f
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = rm
	if rm != 0 {
		x = v
		E = a3
		F = a4
		goto f
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	x = v
	E = a3
	F = a4
	goto f
lY:
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[26])))
	if 0 < Mq {
		goto mj
	}
	Fn224(m, v)
	a = m.M
S:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rd = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < rd {
		goto b9
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = re
	if re != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
b9:
	rf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rf {
		cs = a3
		bH = a4
		goto j
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = rg
	if rg == 0 {
		rv = a3
		rw = a4
		goto b3
	}
	cs = a3
	bH = a4
	goto j
l0:
	qY = 0
	goto l1
l2:
	qZ = LO
	goto l3
l4:
	q0 = qY
	goto l5
b5:
	Md = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(Md)
	Fn676(m, b+232, O, LT, LS)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if q6 != -1 {
		ra = q6
		goto mk
	}
	q7 = b + 184
	a6 = b + 248
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(q7))))
	if Me == 1 {
		goto ml
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q7)+4))
	Mf = *(*int32)(unsafe.Add(a, uint32(a7)))
	hF = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if Mf != hF {
		hH = hF
		goto mm
	}
	hG = 1
	Fn255(m, a7, hF, hG, hG, hG)
	a = m.M
	Mg = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hH = Mg
mm:
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = hH + 1
	Mh = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Mi = 58
	*(*uint8)(unsafe.Add(a, uint32(Mh+hH))) = uint8(Mi)
	Mj = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if Mj != 0 {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = -1
	Mk = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	Ml = *(*int32)(unsafe.Add(a, uint32(a6)))
	Mm = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn620(m, b+232, Mk, Ml, a7, Mm)
	a = m.M
	Mn = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = Mn + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if q9 == -1 {
		goto mi
	}
	ra = q9
mk:
	aam = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aam
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ra
	Fn367(m, b+392)
	a = m.M
	Fn578(m, b+216)
	a = m.M
	goto p
b6:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = hE + 1
	Mb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Mc = 44
	*(*uint8)(unsafe.Add(a, uint32(Mb+hE))) = uint8(Mc)
	goto b5
mo:
	Ma = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hE = Ma
	goto b6
l6:
	q3 = *(*int32)(unsafe.Add(a, uint32(O)))
	LX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q4 = 8
	q5 = q3 << 1
	if uint32(hB) < uint32(q5) {
		goto mp
	}
	hC = hB
mq:
	if uint32(hC) < uint32(q4) {
		goto mr
	}
	hD = hC
ms:
	Fn259(m, a5+4, q3, LX, hD, dv, dv)
	a = m.M
	LY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if LY != 1 {
		goto mt
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	L0 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn257(m, LZ, L0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mp:
	hC = q5
	goto mq
mr:
	hD = q4
	goto ms
mt:
	L7 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = hD
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L7
	m.G0 = a5 + 16
	goto mo
mn:
	Mo = m.G1
	Fn768(m, Mo+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ml:
	q8 = m.G1
	Fn296(m, q8+211340, 40, q8+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mj:
	rb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < rb {
		goto S
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = rc
	if rc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto S
lU:
	rp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rp {
		goto P
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = rq
	if rq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto P
fK:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ak == 0 {
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ak
	dz = b + 248
	MS = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	MT = *(*int32)(unsafe.Add(a, uint32(l3)))
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if MT != hO {
		hQ = hO
		goto mv
	}
	hP = 1
	Fn255(m, l3, hO, hP, hP, hP)
	a = m.M
	MU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hQ = MU
mv:
	rH = 1
	dA = hQ + rH
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dA
	rI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	MV = 91
	*(*uint8)(unsafe.Add(a, uint32(rI+hQ))) = uint8(MV)
	if MS != 0 {
		rK = rH
		goto mw
	}
	MW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if MW != dA {
		hS = dA
		rJ = rI
		goto mx
	}
	hR = 1
	Fn255(m, l3, dA, hR, hR, hR)
	a = m.M
	MX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	MY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hS = MY
	rJ = MX
mx:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hS + 1
	MZ = 93
	*(*uint8)(unsafe.Add(a, uint32(rJ+hS))) = uint8(MZ)
	rK = 0
mw:
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(dz)+5)) = uint8(rK)
	M0 = 0
	*(*uint8)(unsafe.Add(a, uint32(dz)+4)) = uint8(M0)
	*(*int32)(unsafe.Add(a, uint32(dz))) = -1
	yn = *(*int64)(unsafe.Add(a, uint32(b)+252))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if rL != -1 {
		hY = rL
		kk = yn
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yn
	Fn682(m, b+248, c+4, b+232, l4, b+64)
	a = m.M
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if M1 != 1 {
		goto my
	}
	aax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aax
	aay = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aay
	aaz = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aaz
	aaA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aaA
	Fn623(m, b+392, b+432)
	a = m.M
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+396))
	M2 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	hY = M2
	kk = aaB
ca:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kk
	*(*int32)(unsafe.Add(a, uint32(l0))) = hY
	rT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < rT {
		goto a
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = rU
	if rU != 0 {
		goto a
	}
mz:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto a
my:
	rP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if rP == -1 {
		goto mA
	}
	aaD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	hY = rP
	kk = aaD
	goto ca
mu:
	hT = b + 248
	M3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	M4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	M5 = m.G0
	a8 = M5 - 16
	m.G0 = a8
	M6 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	M7 = m.G15
	if hN == M7 {
		goto mB
	}
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if M8&255 != 0 {
		goto mC
	}
	if M6 != 0 {
		goto mD
	}
	rM = 0
mE:
	Fn594(m, l4+144, rM, M3, M4, hN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT))) = -1
cb:
	m.G0 = a8 + 16
	Na = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Na == -1 {
		goto mF
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Nb
	aaC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaC
	goto a
mB:
	*(*int32)(unsafe.Add(a, uint32(hT))) = -1
	goto cb
mC:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 40
	rN = m.G1
	*(*int32)(unsafe.Add(a, uint32(a8))) = rN + 54873
	M9 = m.G2
	rO = 8
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = base.I64_extend_i32_u(M9+rO)<<32 | base.I64_extend_i32_u(a8)
	Fn214(m, hT, rN+3861, a8+rO)
	a = m.M
	goto cb
mD:
	rM = l4 + 212
	goto mE
mF:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
mA:
	aaE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aaE
	hU = b + 248
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	if Nc == 1 {
		goto mG
	}
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+1)))
	if Nd == 0 {
		goto mH
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	Ne = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hV = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if Ne != hV {
		hX = hV
		goto mI
	}
	hW = 1
	Fn255(m, bJ, hV, hW, hW, hW)
	a = m.M
	Nf = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	hX = Nf
mI:
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = hX + 1
	Ng = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	Nh = 93
	*(*uint8)(unsafe.Add(a, uint32(Ng+hX))) = uint8(Nh)
mH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	rR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < rR {
		goto a
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = rS
	if rS != 0 {
		goto a
	}
	goto mz
mG:
	rQ = m.G1
	Fn296(m, rQ+211340, 40, rQ+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto fJ
fG:
	ND = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ND
	aaH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaH
	NE = m.G24
	r6 = *(*int32)(unsafe.Add(a, uint32(NE)))
	if 1073741823 < r6 {
		goto a
	}
	NF = m.G24
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(NF))) = r7
	if r7 != 0 {
		goto a
	}
	NG = m.G24
	m.Env.X_Py_Dealloc(m, NG)
	a = m.M
	goto a
aJ:
	Fn394(m, b+432, dC)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	NA = *(*int32)(unsafe.Add(a, uint32(b)+440))
	Fn683(m, b+248, l3, h1, NA)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if r5 == -1 {
		goto mJ
	}
	aaG = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aaG
	*(*int32)(unsafe.Add(a, uint32(l0))) = r5
	NB = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if NB == 0 {
		goto a
	}
	m.Env.Free(m, h1)
	a = m.M
	goto a
fC:
	*(*int32)(unsafe.Add(a, uint32(h0))) = -1
	goto aK
fD:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 40
	r1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a9))) = r1 + 54873
	Nv = m.G2
	r2 = 8
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = base.I64_extend_i32_u(Nv+r2)<<32 | base.I64_extend_i32_u(a9)
	Fn214(m, h0, r1+3861, a9+r2)
	a = m.M
	goto aK
fE:
	r0 = l4 + 212
	goto fF
mJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	NC = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if NC == 0 {
		goto a
	}
	m.Env.Free(m, h1)
	a = m.M
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kl
	*(*int32)(unsafe.Add(a, uint32(l0))) = ic
	goto a
fA:
	Od = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Od
	aaP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaP
	Oe = m.G16
	sl = *(*int32)(unsafe.Add(a, uint32(Oe)))
	if 1073741823 < sl {
		goto a
	}
	Of = m.G16
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(Of))) = sm
	if sm != 0 {
		goto a
	}
	Og = m.G16
	m.Env.X_Py_Dealloc(m, Og)
	a = m.M
	goto a
fu:
	dE = b + 248
	NW = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	NX = *(*int32)(unsafe.Add(a, uint32(l3)))
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if NX != h3 {
		h5 = h3
		goto mK
	}
	h4 = 1
	Fn255(m, l3, h3, h4, h4, h4)
	a = m.M
	NY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h5 = NY
mK:
	se = 1
	dF = h5 + se
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dF
	sf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	NZ = 91
	*(*uint8)(unsafe.Add(a, uint32(sf+h5))) = uint8(NZ)
	if NW != 0 {
		sh = se
		goto mL
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N0 != dF {
		h7 = dF
		sg = sf
		goto mM
	}
	h6 = 1
	Fn255(m, l3, dF, h6, h6, h6)
	a = m.M
	N1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	N2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h7 = N2
	sg = N1
mM:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h7 + 1
	N3 = 93
	*(*uint8)(unsafe.Add(a, uint32(sg+h7))) = uint8(N3)
	sh = 0
mL:
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(dE)+5)) = uint8(sh)
	N4 = 0
	*(*uint8)(unsafe.Add(a, uint32(dE)+4)) = uint8(N4)
	*(*int32)(unsafe.Add(a, uint32(dE))) = -1
	yo = *(*int64)(unsafe.Add(a, uint32(b)+252))
	si = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if si != -1 {
		ic = si
		kl = yo
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yo
	Fn684(m, b+248, c+4, l2, l4, b+64)
	a = m.M
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if N5 != 1 {
		goto mN
	}
	aaI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aaI
	aaJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aaJ
	aaK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aaK
	aaL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aaL
	Fn623(m, b+392, b+432)
	a = m.M
	aaM = *(*int64)(unsafe.Add(a, uint32(b)+396))
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ic = N6
	kl = aaM
	goto T
fw:
	*(*int32)(unsafe.Add(a, uint32(h2))) = -1
	goto aI
fx:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 40
	sa = m.G1
	*(*int32)(unsafe.Add(a, uint32(ba))) = sa + 54873
	NR = m.G2
	sb = 8
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = base.I64_extend_i32_u(NR+sb)<<32 | base.I64_extend_i32_u(ba)
	Fn214(m, h2, sa+3861, ba+sb)
	a = m.M
	goto aI
fy:
	r9 = l4 + 212
	goto fz
mN:
	sj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if sj != -1 {
		aaN = *(*int64)(unsafe.Add(a, uint32(b)+256))
		ic = sj
		kl = aaN
		goto T
	}
	aaO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aaO
	h8 = b + 248
	N7 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if N7 == 1 {
		goto mO
	}
	N8 = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+1)))
	if N8 == 0 {
		goto mP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	N9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if N9 != h9 {
		ib = h9
		goto mQ
	}
	ia = 1
	Fn255(m, bK, h9, ia, ia, ia)
	a = m.M
	Oa = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	ib = Oa
mQ:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = ib + 1
	Ob = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	Oc = 93
	*(*uint8)(unsafe.Add(a, uint32(Ob+ib))) = uint8(Oc)
mP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
mO:
	sk = m.G1
	Fn296(m, sk+211340, 40, sk+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Ot = m.G1
	Ou = m.G1
	Fn296(m, Ou+76355, 43, Ot+494672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mR:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	Or = m.G1
	Os = m.G1
	Fn217(m, Os+69374, 41, Or+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	sn = bL + 1
	goto fk
fq:
	Op = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Fn620(m, l0, Op+8, l2, l3, l4)
	a = m.M
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	Oq = sw - base.B2i32(sw != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(Oq)
	Fn417(m, l4, so, sr)
	a = m.M
	goto ft
fn:
	ig = m.Env.Malloc(m, int32(8))
	a = m.M
	if ig == 0 {
		goto mR
	}
	Om = m.G1
	*(*int32)(unsafe.Add(a, uint32(ig))) = Om + 43110
	ih = ig
	su = 41
	goto fs
fl:
	sq = 0
	goto fm
fo:
	id = ss
	goto fp
fb:
	dI = m.G1
	OE = m.G0
	bM = OE - 16
	m.G0 = bM
	aaS = *(*int64)(unsafe.Add(a, uint32(dI)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(bM)+4)) = aaS
	OF = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bM + 15
	if OF != 2 {
		goto mS
	}
	sB = dI + 511180
mT:
	m.G0 = bM + 16
	OH = *(*int32)(unsafe.Add(a, uint32(sB)))
	Fn389(m, b+248, dH, OH)
	a = m.M
	OI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if OI != 0 {
		goto mU
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	sC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sC == 0 {
		goto mV
	}
	Fn669(m, l0, sC+8, b+64, l3, l4)
	a = m.M
mW:
	sD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < sD {
		goto a
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = sE
	if sE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	goto a
fc:
	*(*int32)(unsafe.Add(a, uint32(ii))) = -1
	goto aH
fd:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 40
	sz = m.G1
	*(*int32)(unsafe.Add(a, uint32(bb))) = sz + 54873
	OB = m.G2
	sA = 8
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = base.I64_extend_i32_u(OB+sA)<<32 | base.I64_extend_i32_u(bb)
	Fn214(m, ii, sz+3861, bb+sA)
	a = m.M
	goto aH
fe:
	sy = l4 + 212
	goto ff
fg:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
mS:
	OG = Fn272(m, dI+511176, bM)
	a = m.M
	sB = OG
	goto mT
mU:
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aaT
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aaU
	aaV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aaV
	aaW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aaW
	Fn623(m, b+392, b+432)
	a = m.M
	aaX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaX
	goto a
mV:
	Fn666(m, l0, b+64, l3, l4)
	a = m.M
	goto mW
e9:
	Fn194(m, 1, 38)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mX:
	aa5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa5
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa6
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa7
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa8
	Fn623(m, b+248, b+432)
	a = m.M
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	OX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OX
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa9
	goto a
e5:
	OQ = m.G1
	Fn453(m, b+248, OQ+604596, b+432)
	a = m.M
	OR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if OR != 0 {
		goto mX
	}
	OS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	sG = OS
	goto e6
e8:
	Fn669(m, l0, sH+8, l2, l3, l4)
	a = m.M
	goto a
e4:
	O0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	switch O0 {
	default:
	case 1:
		goto mY
	case 2:
		goto mZ
	case 3:
		goto m0
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+264))
	O1 = m.G0
	al = O1 - 48
	m.G0 = al
	yp = km >> 63
	kn = km ^ yp - yp
	if uint64(kn) < 10000 {
		im = 20
		ey = kn
		goto m1
	}
	il = 20
	ex = kn
m2:
	sJ = al + 8 + il
	sK = -4
	O2 = m.G1
	sL = O2 + 489912
	yq = 10000
	ko = base.I64_div_u_s(ex, yq)
	sM = base.I32_wrap_i64(ex - ko*yq)
	sN = 65535
	sO = 100
	sP = base.I32_div_u_s(sM&sN, sO)
	sQ = 1
	O3 = int32(*(*uint16)(unsafe.Add(a, uint32(sL+sP<<(uint(sQ)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(sJ+sK))) = uint16(O3)
	O4 = int32(*(*uint16)(unsafe.Add(a, uint32(sL+(sM-sP*sO)&sN<<(uint(sQ)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(sJ+-2))) = uint16(O4)
	sR = il + sK
	if 99999999 < uint64(ex) {
		il = sR
		ex = ko
		goto m2
	}
	im = sR
	ey = ko
m1:
	if 99 < uint64(ey) {
		goto m3
	}
	in = im
	dK = base.I32_wrap_i64(ey)
m4:
	if uint32(dK) < 10 {
		goto m5
	}
	sX = in + -2
	O7 = m.G1
	O8 = int32(*(*uint16)(unsafe.Add(a, uint32(O7+489912+dK<<1))))
	*(*uint16)(unsafe.Add(a, uint32(al+8+sX))) = uint16(O8)
	io = sX
m6:
	if -1 < km {
		dL = io
		goto m7
	}
	sZ = io + -1
	Pa = 45
	*(*uint8)(unsafe.Add(a, uint32(al+8+sZ))) = uint8(Pa)
	dL = sZ
m7:
	cv = 20 - dL
	Pb = *(*int32)(unsafe.Add(a, uint32(l3)))
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(cv) <= uint32(Pb-dM) {
		goto m8
	}
	s0 = 1
	Fn255(m, l3, dM, cv, s0, s0)
	a = m.M
	Pc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dN = Pc
m9:
	if cv == 0 {
		ip = dN
		goto cc
	}
	Pd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, Pd+dN, al+8+dL, cv)
	ip = dN
cc:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ip + cv
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = al + 48
	goto a
m0:
	iq = b + 248
	Pg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ph = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Pi = m.G0
	bd = Pi - 16
	m.G0 = bd
	Pj = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Pk = m.G15
	if ik == Pk {
		goto na
	}
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Pl&255 != 0 {
		goto nb
	}
	if Pj != 0 {
		goto nc
	}
	s4 = 0
nd:
	Fn594(m, l4+144, s4, Pg, Ph, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq))) = -1
cd:
	m.G0 = bd + 16
	Pn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Pn == -1 {
		goto ne
	}
	Po = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Po
	abg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abg
	goto a
mZ:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
mY:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn426(m, b+248, dO)
	a = m.M
	Pe = *(*int32)(unsafe.Add(a, uint32(b)+248))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Pf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn676(m, l0, l3, s1, Pf)
	a = m.M
	if Pe < 1 {
		goto nf
	}
	m.Env.Free(m, s1)
	a = m.M
nf:
	s2 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < s2 {
		goto a
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = s3
	if s3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	goto a
m3:
	sS = im + -2
	O5 = m.G1
	sT = base.I32_wrap_i64(ey)
	sU = 65535
	sV = 100
	sW = base.I32_div_u_s(sT&sU, sV)
	O6 = int32(*(*uint16)(unsafe.Add(a, uint32(O5+489912+(sT-sW*sV)&sU<<1))))
	*(*uint16)(unsafe.Add(a, uint32(al+8+sS))) = uint16(O6)
	in = sS
	dK = sW
	goto m4
m5:
	sY = in + -1
	O9 = dK | 48
	*(*uint8)(unsafe.Add(a, uint32(al+8+sY))) = uint8(O9)
	io = sY
	goto m6
m8:
	if dL == 20 {
		ip = dM
		goto cc
	}
	dN = dM
	goto m9
na:
	*(*int32)(unsafe.Add(a, uint32(iq))) = -1
	goto cd
nb:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 40
	s5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bd))) = s5 + 54873
	Pm = m.G2
	s6 = 8
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = base.I64_extend_i32_u(Pm+s6)<<32 | base.I64_extend_i32_u(bd)
	Fn214(m, iq, s5+3861, bd+s6)
	a = m.M
	goto cd
nc:
	s4 = l4 + 212
	goto nd
ne:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iL
	abQ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	Q5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Q5 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = abQ
	uk = b + 432
	Fn666(m, l0, uk, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, uk)
	a = m.M
	goto a
h:
	Q1 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if Q1 == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+456))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if iK == 0 {
		goto ng
	}
	uh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uh == 0 {
		goto nh
	}
	m.T0[uh].(func(*base.Module, int32))(m, iK)
	a = m.M
nh:
	Q2 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if Q2 == 0 {
		goto i
	}
	m.Env.Free(m, iK)
	a = m.M
i:
	if bg != 0 {
		iL = bg
		goto U
	}
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
ni:
	tY = m.G1
	dV = b + 432
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+28)))
	if Qr == 3 {
		goto nj
	}
	Qs = Fn615(m, dV)
	a = m.M
	iD = Qs
nk:
	Qv = *(*int32)(unsafe.Add(a, uint32(iD)))
	Qw = int32(*(*uint8)(unsafe.Add(a, uint32(tY)+uint32(_consts[29]))))
	if Qw != 3 {
		goto nl
	}
	t1 = tY + 514284
nm:
	t2 = *(*int32)(unsafe.Add(a, uint32(Qv)+4))
	t3 = *(*int32)(unsafe.Add(a, uint32(t1)))
	if t2 == t3 {
		goto ce
	}
	QB = m.Env.PyType_IsSubtype(m, t2, t3)
	a = m.M
	if QB != 0 {
		goto ce
	}
	t4 = m.G1
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(t4)+uint32(_consts[29]))))
	if QC != 3 {
		goto nn
	}
	t6 = t4 + 514284
no:
	dY = *(*int32)(unsafe.Add(a, uint32(t6)))
	cy = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < cy {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = cy + 1
	if cy == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967296
	QH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = QH + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 216
	QI = Fn438(m, b+432, b+232)
	a = m.M
	if QI != 0 {
		goto np
	}
	abH = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = abH
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = t7
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 0
	t8 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = t8
	if t7 == t8 {
		goto nq
	}
	t9 = 0
nr:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = t9
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+156)))
	if QJ != 0 {
		goto ns
	}
	Fn422(m, b+248)
	a = m.M
	bg = 0
	goto h
cf:
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if P8 == 0 {
		goto nt
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(cx)
	abt = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = abt
	abu = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = abu
	abv = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = abv
	abw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = abw
	if cx != 0 {
		goto cg
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Qa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iz = Qa
	iA = P9 << 2
nu:
	if iA == 0 {
		goto nv
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(iz)))
	Qc = Fn556(m, Qb+8)
	a = m.M
	if Qc == 0 {
		iz = iz + 4
		iA = iA + -4
		goto nu
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Qd = *(*int32)(unsafe.Add(a, uint32(tb)))
	Qe = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Qe)
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Qf != 0 {
		goto nw
	}
	Fn452(m, b+248, Qd+8, l2, l4)
	a = m.M
nx:
	Qj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Qj != 0 {
		goto ny
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(iB)
	Qk = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bg = Qk
	goto h
nz:
	tP = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bQ = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tQ {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = tQ + 1
nA:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bQ
	P6 = Fn318(m, tP, l2, b+232)
	a = m.M
	tR = P6 & 255
	if tR != 39 {
		tS = tR
		goto nB
	}
	P7 = Fn319(m, tP, l2)
	a = m.M
	tS = P7 & 255
nB:
	tT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tT {
		goto ch
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = tU
	if tU != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ch:
	Fn320(m, b+248, tS, l2, l4)
	a = m.M
	goto cf
nC:
	P2 = m.G1
	P3 = m.G0
	tO = 32
	an = P3 - tO
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ta
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ir
	P4 = m.G2
	yr = base.I64_extend_i32_u(P4+tO) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = yr | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = yr | base.I64_extend_i32_u(an+12)
	P5 = m.G1
	Fn217(m, P5+1375, an+16, P2+493392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if ti != 0 {
		dP = ti
		goto nD
	}
	Fn557(m, cw, l4)
	a = m.M
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	dP = Pw
nD:
	is = dP & 255
	tj = 1
	if uint32(tj) < uint32(is) {
		goto nE
	}
	tk = tj
nF:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(tk)
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = it
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = it
	tl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if tl == it {
		goto nG
	}
	Px = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = b + 400
	iu = Px
	tm = tl << 2
nH:
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Py != 0 {
		goto nI
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(iu)))
	Fn452(m, b+392, Pz+8, l2, l4)
	a = m.M
nJ:
	PC = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if PC == 0 {
		goto nK
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(dQ) < 5 {
		goto nL
	}
	tt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if tt != dQ {
		tu = tt
		goto nM
	}
	Fn558(m, b+248)
	a = m.M
	PD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tu = PD
nM:
	PE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dR = PE + tu<<5
	abl = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(dR)+24)) = abl
	abm = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(dR)+16)) = abm
	abn = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(dR)+8)) = abn
	abo = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(dR))) = abo
	PF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = PF + 1
nN:
	tx = tm + -4
	if tx != 0 {
		iu = iu + 4
		tm = tx
		goto nH
	}
nG:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(dP)
	if is == 0 {
		goto nO
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+384))
	PK = base.B2i32(4 < uint32(dT))
	if 4 < uint32(dT) {
		goto nP
	}
	ty = b + 256
nQ:
	PL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(dT) {
		goto nR
	}
	tz = dT
nS:
	Fn559(m, b+72, ty, tz)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	goto r
e2:
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if s9 == 0 {
		goto nT
	}
	ir = *(*int32)(unsafe.Add(a, uint32(s9)))
	ta = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ta) <= uint32(ir) {
		goto nC
	}
	Pt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tb = Pt + ir<<2
	tc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < tc {
		goto ci
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = td
	if td != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ci:
	Pu = *(*int32)(unsafe.Add(a, uint32(tb)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	te = 1
	if uint32(te) < uint32(cx) {
		goto nU
	}
	tf = te
nV:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(tf)
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Pv != 0 {
		goto nz
	}
	Fn452(m, b+248, Pu+8, l2, l4)
	a = m.M
	goto cf
nT:
	tg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < tg {
		goto q
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = th
	if th != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto q
nU:
	tf = cx
	goto nV
nE:
	tk = is
	goto nF
cj:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(tN)
	Fn560(m, b+248)
	a = m.M
	iL = tM
	goto U
nK:
	P1 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	tM = P1
	tN = dP
	goto cj
nI:
	tn = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bO = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	to = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < to {
		goto nW
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = to + 1
nW:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bO
	PA = Fn318(m, tn, l2, b+432)
	a = m.M
	tp = PA & 255
	if tp != 39 {
		tq = tp
		goto nX
	}
	PB = Fn319(m, tn, l2)
	a = m.M
	tq = PB & 255
nX:
	tr = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tr {
		goto ck
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ts
	if ts != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ck:
	Fn320(m, b+392, tq, l2, l4)
	a = m.M
	goto nJ
nL:
	if dQ != 4 {
		tv = dQ
		iv = b + 384
		tw = b + 256
		goto nY
	}
	Fn558(m, b+248)
	a = m.M
	PG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	PH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	tv = PG
	iv = b + 248 | 4
	tw = PH
nY:
	dS = tw + tv<<5
	abp = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(dS)+24)) = abp
	abq = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(dS)+16)) = abq
	abr = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(dS)+8)) = abr
	abs = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(dS))) = abs
	PI = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = PI + 1
	goto nN
nO:
	PM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	PN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iw = PM << 2
	ix = PN
nZ:
	if iw == 0 {
		goto cl
	}
	PO = *(*int32)(unsafe.Add(a, uint32(ix)))
	PP = Fn556(m, PO+8)
	a = m.M
	if PP == 0 {
		iw = iw + -4
		ix = ix + 4
		goto nZ
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	PQ = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(PQ)
	tB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if tB == 0 {
		goto cm
	}
	PR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iy = PR
	tC = tB << 2
n0:
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if PS != 0 {
		goto n1
	}
	PT = *(*int32)(unsafe.Add(a, uint32(iy)))
	Fn452(m, b+432, PT+8, l2, l4)
	a = m.M
n2:
	PW = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if PW != 0 {
		goto n3
	}
	PX = *(*int32)(unsafe.Add(a, uint32(b)+436))
	tM = PX
	tN = tA
	goto cj
nP:
	ty = PJ
	goto nQ
nR:
	tz = PL
	goto nS
cl:
	PY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	PZ = base.B2i32(4 < uint32(dU))
	if 4 < uint32(dU) {
		goto n4
	}
	tK = b + 256
n5:
	P0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(dU) {
		goto n6
	}
	tL = dU
n7:
	Fn562(m, l4, tK, tL)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
cm:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(tA)
	goto cl
n1:
	tD = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bP = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	tE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tE {
		goto n8
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = tE + 1
n8:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bP
	PU = Fn318(m, tD, l2, b+232)
	a = m.M
	tF = PU & 255
	if tF != 39 {
		tG = tF
		goto n9
	}
	PV = Fn319(m, tD, l2)
	a = m.M
	tG = PV & 255
n9:
	tH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tH {
		goto cn
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tI
	if tI != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cn:
	Fn320(m, b+432, tG, l2, l4)
	a = m.M
	goto n2
n3:
	Fn561(m, b+432)
	a = m.M
	tJ = tC + -4
	if tJ != 0 {
		iy = iy + 4
		tC = tJ
		goto n0
	}
	goto cm
n4:
	tK = PY
	goto n5
n6:
	tL = P0
	goto n7
cg:
	abx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = abz
	abA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = abA
	goto r
co:
	if tV&255 == 0 {
		goto ni
	}
	goto cg
nt:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(cx)
	Ql = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iL = Ql
	goto U
nw:
	Qh = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Qi = Fn334(m, Qh, l2)
	a = m.M
	Fn320(m, b+248, Qi&255, l2, l4)
	a = m.M
	goto nx
nv:
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	tV = Qg
	goto co
ny:
	Fn561(m, b+248)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(iB)
	tV = iB
	goto co
oa:
	Fn656(m, b+392, b+432)
	a = m.M
	Qq = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Qq
	abG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abG
	Fn659(m, b+248)
	a = m.M
	goto a
e3:
	Qp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(tW)+8)) = Qp
	abF = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(tW))) = abF
	m.G0 = y + 32
	goto oa
nj:
	Qt = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	if Qt != 1 {
		goto ob
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	if Qu == 0 {
		iD = b + 456
		goto nk
	}
ob:
	tZ = m.G1
	Fn296(m, tZ+211340, 40, tZ+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
np:
	iJ = m.G1
	QZ = m.G0
	Q = QZ - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(Q))) = iJ + 461977
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = iJ + 495508
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b + 479
	uf = m.G2
	ys = 32
	ug = 8
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(uf+28)<<(uint(ys)%64) | base.I64_extend_i32_u(Q+ug)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(uf+ug)<<(uint(ys)%64) | base.I64_extend_i32_u(Q)
	Q0 = m.G1
	Fn217(m, Q0+3518, Q+16, iJ+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oc:
	QY = m.G1
	Fn225(m, b+256, QY+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
od:
	QX = m.G1
	Fn225(m, b+256, QX+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nl:
	Qx = m.G0
	t0 = 16
	bR = Qx - t0
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = 0
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = dW + 514988
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = dW + 68004
	Qy = m.G2
	Fn196(m, b+248, dW+514244, Qy+20, dW+41898, 36, bR+4)
	a = m.M
	m.G0 = bR + t0
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Qz != 0 {
		goto od
	}
	QA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	t1 = QA
	goto nm
ce:
	bT = l4 + 144
	bU = *(*int32)(unsafe.Add(a, uint32(iD)))
	uc = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < uc {
		goto oe
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = uc + 1
oe:
	bf = b + 248
	Fn526(m, bf, bU+36)
	a = m.M
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+12)))
	if QT != 0 {
		goto of
	}
	Fn422(m, bf)
	a = m.M
og:
	iI = 0
	ud = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ud {
		bg = iI
		goto h
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ue
	if ue != 0 {
		bg = iI
		goto h
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	bg = iI
	goto h
nn:
	QD = m.G0
	t5 = 16
	bS = QD - t5
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = 0
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = dX + 514988
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dX + 68004
	QE = m.G2
	Fn196(m, b+248, dX+514244, QE+20, dX+41898, 36, bS+4)
	a = m.M
	m.G0 = bS + t5
	QF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if QF != 0 {
		goto oc
	}
	QG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	t6 = QG
	goto no
nq:
	t9 = 2
	goto nr
ns:
	iE = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	QK = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if iE != QK {
		goto cp
	}
	dZ = l4 + 144
	QL = m.G0
	be = QL - 16
	m.G0 = be
	iF = 4
	ua = *(*int32)(unsafe.Add(a, uint32(dZ)))
	QM = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	ub = ua << 1
	if uint32(iF) < uint32(ub) {
		goto oh
	}
	iG = iF
oi:
	Fn259(m, be+iF, ua, QM, iG, 4, 36)
	a = m.M
	QN = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if QN != 1 {
		goto oj
	}
	QO = *(*int32)(unsafe.Add(a, uint32(be)+8))
	QP = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn257(m, QO, QP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(l4)+152)) = iE + 1
	QR = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	cz = QR + iE*36
	abI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(cz))) = abI
	abJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = abJ
	abK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(cz)+16)) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(cz)+24)) = abL
	QS = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(cz)+32)) = QS
	bg = 0
	goto h
oh:
	iG = ub
	goto oi
oj:
	QQ = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = iG
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = QQ
	m.G0 = be + 16
	goto cp
of:
	iH = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	QU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if iH != QU {
		goto ok
	}
	Fn550(m, bT)
	a = m.M
ok:
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = iH + 1
	QV = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	cA = QV + iH*36
	abM = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(cA))) = abM
	abN = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = abN
	abO = *(*int64)(unsafe.Add(a, uint32(bf)+16))
	*(*int64)(unsafe.Add(a, uint32(cA)+16)) = abO
	abP = *(*int64)(unsafe.Add(a, uint32(bf)+24))
	*(*int64)(unsafe.Add(a, uint32(cA)+24)) = abP
	QW = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	*(*int32)(unsafe.Add(a, uint32(cA)+32)) = QW
	goto og
ng:
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[26])))
	if !(0 < Q4) {
		Fn224(m, bV)
		a = m.M
		goto i
	}
	ui = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ui {
		goto i
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = uj
	if uj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto i
eX:
	um = cB
	goto eY
aG:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(cB)
	if cB != 0 {
		goto ol
	}
	iT = iO
	iU = iP
om:
	if iT == 0 {
		goto cq
	}
	Re = *(*int32)(unsafe.Add(a, uint32(iU)))
	Rf = Fn556(m, Re+8)
	a = m.M
	if Rf == 0 {
		iT = iT + -4
		iU = iU + 4
		goto om
	}
	us = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Rg = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Rg)
	if iN == 0 {
		goto cr
	}
	iV = iP
	ut = iO
on:
	Rh = *(*int32)(unsafe.Add(a, uint32(iV)))
	Fn522(m, b+432, Rh+8, l2, l4)
	a = m.M
	Ri = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Ri != 0 {
		goto oo
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+436))
	uA = Rj
	uB = us
	goto e1
e0:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(d0) < 5 {
		goto op
	}
	uo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uo != d0 {
		iR = uo
		goto oq
	}
	Fn558(m, b+248)
	a = m.M
	Q9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iR = Q9
oq:
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+256))
	d1 = Ra + iR<<5
	abR = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(d1)+24)) = abR
	abS = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(d1)+16)) = abS
	abT = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(d1)+8)) = abT
	abU = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(d1))) = abU
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iR + 1
or:
	ur = un + -4
	if ur != 0 {
		iQ = iQ + 4
		un = ur
		goto eZ
	}
	goto aG
op:
	if d0 != 4 {
		up = d0
		iS = b + 384
		uq = b + 256
		goto os
	}
	Fn558(m, b+248)
	a = m.M
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Rc = *(*int32)(unsafe.Add(a, uint32(b)+256))
	up = Rb
	iS = b + 248 | 4
	uq = Rc
os:
	d2 = uq + up<<5
	abV = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(d2)+24)) = abV
	abW = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(d2)+16)) = abW
	abX = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(d2)+8)) = abX
	abY = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(d2))) = abY
	Rd = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = Rd + 1
	goto or
ol:
	Rn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Ro = base.B2i32(4 < uint32(d4))
	if 4 < uint32(d4) {
		goto ot
	}
	ux = b + 256
ou:
	Rp = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(d4) {
		goto ov
	}
	uy = d4
ow:
	Fn559(m, b+432, ux, uy)
	a = m.M
	iW = b + 248
	Fn560(m, iW)
	a = m.M
	uz = 0
	Rq = m.G0
	z = Rq - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = uz
	*(*int64)(unsafe.Add(a, uint32(z))) = 4294967296
	Rr = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = Rr + 518148
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = z
	Rs = Fn438(m, b+432, z+12)
	a = m.M
	if Rs == uz {
		goto ox
	}
	iX = m.G1
	Fn223(m, iX+461977, 55, z+31, iX+495508, iX+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Rl = base.B2i32(4 < uint32(d3))
	if 4 < uint32(d3) {
		goto oy
	}
	uv = b + 256
oz:
	Rm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(d3) {
		goto oA
	}
	uw = d3
oB:
	Fn562(m, l4, uv, uw)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
cr:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(us)
	goto cq
oo:
	Fn561(m, b+432)
	a = m.M
	uu = ut + -4
	if uu != 0 {
		iV = iV + 4
		ut = uu
		goto on
	}
	goto cr
oy:
	uv = Rk
	goto oz
oA:
	uw = Rm
	goto oB
ot:
	ux = Rn
	goto ou
ov:
	uy = Rp
	goto ow
oC:
	Fn656(m, b+392, b+248)
	a = m.M
	Ru = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ru
	ab0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab0
	Fn659(m, b+432)
	a = m.M
	goto a
ox:
	Rt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(iW)+8)) = Rt
	abZ = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(iW))) = abZ
	m.G0 = z + 32
	goto oC
eW:
	uE = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Rw = *(*int32)(unsafe.Add(a, uint32(l2)))
	bW = *(*int32)(unsafe.Add(a, uint32(Rw)+4))
	uF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < uF {
		goto oD
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = uF + 1
oD:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bW
	Rx = Fn318(m, uE, l2, b+248)
	a = m.M
	uG = Rx & 255
	if uG != 39 {
		uH = uG
		goto oE
	}
	Ry = Fn319(m, uE, l2)
	a = m.M
	uH = Ry & 255
oE:
	uI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < uI {
		goto cs
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uJ
	if uJ != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cs:
	Fn671(m, l0, uH, l2, l3, l4)
	a = m.M
	goto a
eV:
	RB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iY = 0
	Fn566(m, b+248, l2, RB+8, l4, iY, b, iY, iY)
	a = m.M
	RC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if RC == 1 {
		ab2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab2
		ab3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab3
		ab4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab4
		ab5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab5
		Fn623(m, b+392, b+432)
		a = m.M
		ab6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
		RD = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = RD
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab6
		goto a
	}
	uK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cC = b + 392
	t = *(*int32)(unsafe.Add(a, uint32(b)+256))
	w = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if w == 0 {
		goto ct
	}
	uL = w + -7
	if uint32(w) < uint32(uL) {
		goto oF
	}
	iZ = uL
oG:
	u = 0
oH:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	d6 = base.I32_extend8_s(d5)
	if d6 < 0 {
		goto oI
	}
	if ((t+3)&-4-t-u)&3 != 0 {
		goto oJ
	}
	if uint32(iZ) <= uint32(u) {
		cD = u
		goto cu
	}
	d7 = u
oK:
	uM = t + d7
	RE = *(*int32)(unsafe.Add(a, uint32(uM+4)))
	RF = *(*int32)(unsafe.Add(a, uint32(uM)))
	if (RE|RF)&-2139062144 != 0 {
		cD = d7
		goto cu
	}
	i0 = d7 + 8
	if uint32(i0) < uint32(iZ) {
		d7 = i0
		goto oK
	}
	cD = i0
cu:
	if uint32(w) <= uint32(cD) {
		cE = cD
		goto t
	}
	d9 = cD
oL:
	RM = int32(*(*int8)(unsafe.Add(a, uint32(t+d9))))
	if RM < 0 {
		cE = d9
		goto t
	}
	uQ = d9 + 1
	if w != uQ {
		d9 = uQ
		goto oL
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
oM:
	RN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if RN != 1 {
		goto oN
	}
	ab7 = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab7
	uR = b + 248
	ea = b + 64
	RO = m.G0
	j = RO - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4294967296
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+4)))
	if RP != 1 {
		goto oO
	}
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+5)))
	*(*uint8)(unsafe.Add(a, uint32(j)+23)) = uint8(RQ)
	uS = m.G2
	yt = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(uS+32)<<(uint(yt)%64) | base.I64_extend_i32_u(ea)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(uS+64)<<(uint(yt)%64) | base.I64_extend_i32_u(j+23)
	uT = m.G1
	RR = Fn306(m, j+8, uT+518148, uT+594, j+24)
	a = m.M
	if RR != 0 {
		goto cv
	}
oP:
	RU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(uR)+8)) = RU
	ab8 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(uR))) = ab8
	m.G0 = j + 48
	Fn656(m, b+432, b+248)
	a = m.M
	RV = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = RV
	ab9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab9
	if uK == 0 {
		goto a
	}
	m.Env.Free(m, t)
	a = m.M
	goto a
oF:
	iZ = 0
	goto oG
t:
	if uint32(cE) < uint32(w) {
		u = cE
		goto oH
	}
	goto ct
oJ:
	cE = u + 1
	goto t
oI:
	I = 1103806595072
	RG = m.G1
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(RG+76402+d5))))
	switch RH + -2 {
	case 0:
		goto oQ
	case 1:
		goto oR
	case 2:
		goto oS
	default:
		f = I
	}
c:
	*(*int64)(unsafe.Add(a, uint32(cC)+4)) = f | base.I64_extend_i32_u(u)
	*(*int32)(unsafe.Add(a, uint32(cC))) = 1
	goto oM
W:
	cE = i5 + 1
	goto t
u:
	i4 = u + 2
	if uint32(w) <= uint32(i4) {
		f = 0
		goto c
	}
	RL = int32(*(*int8)(unsafe.Add(a, uint32(t+i4))))
	if RL <= -65 {
		i5 = i4
		goto W
	}
	f = 2203318222848
	goto c
oT:
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(t+uO))))
	switch d5 + -240 {
	case 0:
		goto oU
	default:
	case 4:
		goto oV
	}
	if 2 < uint32((d6+15)&255) {
		f = I
		goto c
	}
	if i2 < -64 {
		goto X
	}
	f = I
	goto c
oW:
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(t+uN))))
	switch d5 + -224 {
	case 0:
		goto oX
	default:
	case 13:
		goto oY
	}
	if uint32((d6+31)&255) < 12 {
		goto oZ
	}
	if d6&-2 != -18 {
		f = I
		goto c
	}
	if d8 < -64 {
		goto u
	}
	f = I
	goto c
o0:
	RI = int32(*(*int8)(unsafe.Add(a, uint32(t+i1))))
	if -65 < RI {
		f = I
		goto c
	}
	i5 = i1
	goto W
oS:
	uO = u + 1
	if uint32(uO) < uint32(w) {
		goto oT
	}
	f = 0
	goto c
oR:
	uN = u + 1
	if uint32(uN) < uint32(w) {
		goto oW
	}
	f = 0
	goto c
oQ:
	i1 = u + 1
	if uint32(i1) < uint32(w) {
		goto o0
	}
	f = 0
	goto c
oY:
	if -97 < d8 {
		f = I
		goto c
	}
	goto u
oX:
	if d8&-32 == -96 {
		goto u
	}
	f = I
	goto c
oZ:
	if d8 < -64 {
		goto u
	}
	f = I
	goto c
X:
	uP = u + 2
	if uint32(uP) < uint32(w) {
		goto o1
	}
	f = 0
	goto c
oV:
	if -113 < i2 {
		f = I
		goto c
	}
	goto X
oU:
	if uint32((i2+112)&255) < 48 {
		goto X
	}
	f = I
	goto c
o1:
	RJ = int32(*(*int8)(unsafe.Add(a, uint32(t+uP))))
	if !(RJ <= -65) {
		f = 2203318222848
		goto c
	}
	i3 = u + 3
	if uint32(w) <= uint32(i3) {
		f = 0
		goto c
	}
	RK = int32(*(*int8)(unsafe.Add(a, uint32(t+i3))))
	if RK < -64 {
		i5 = i3
		goto W
	}
	f = 3302829850624
	goto c
oN:
	RW = *(*int32)(unsafe.Add(a, uint32(b)+396))
	RX = *(*int32)(unsafe.Add(a, uint32(b)+400))
	Fn676(m, l0, l3, RW, RX)
	a = m.M
	if uK == 0 {
		goto a
	}
	m.Env.Free(m, t)
	a = m.M
	goto a
cv:
	i6 = m.G1
	Fn223(m, i6+461977, 55, j+47, i6+495508, i6+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oO:
	RS = m.G2
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(RS+32)<<32 | base.I64_extend_i32_u(ea)
	uU = m.G1
	RT = Fn306(m, j+8, uU+518148, uU+643, j+24)
	a = m.M
	if RT == 0 {
		goto oP
	}
	goto cv
eU:
	uV = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	RY = *(*int32)(unsafe.Add(a, uint32(l2)))
	bX = *(*int32)(unsafe.Add(a, uint32(RY)+4))
	uW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uW {
		goto o2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = uW + 1
o2:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bX
	RZ = Fn318(m, uV, l2, b+248)
	a = m.M
	uX = RZ & 255
	if uX != 39 {
		uY = uX
		goto o3
	}
	R0 = Fn319(m, uV, l2)
	a = m.M
	uY = R0 & 255
o3:
	uZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uZ {
		goto cw
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = u0
	if u0 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cw:
	Fn671(m, l0, uY, l2, l3, l4)
	a = m.M
	goto a
eT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
eS:
	R7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(R7-i7) {
		jb = i7
		goto cx
	}
	u1 = 4
	u2 = 1
	R8 = m.G0
	bh = R8 - 16
	m.G0 = bh
	i8 = u1 + i7
	if uint32(u1) <= uint32(i8) {
		goto o4
	}
	u3 = 0
	Fn257(m, u3, u3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = jb + 4
	Sf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(Sf+jb))) = 1819047278
	goto a
o5:
	Se = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	jb = Se
	goto cx
o4:
	u4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	R9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u5 = 8
	u6 = u4 << 1
	if uint32(i8) < uint32(u6) {
		goto o6
	}
	i9 = i8
o7:
	if uint32(i9) < uint32(u5) {
		goto o8
	}
	ja = i9
o9:
	Fn259(m, bh+4, u4, R9, ja, u2, u2)
	a = m.M
	Sa = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if Sa != 1 {
		goto pa
	}
	Sb = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	Sc = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Fn257(m, Sb, Sc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o6:
	i9 = u6
	goto o7
o8:
	ja = u5
	goto o9
pa:
	Sd = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ja
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Sd
	m.G0 = bh + 16
	goto o5
eP:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	SC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(SC)+87)))
	if SD&16 != 0 {
		goto pb
	}
	SE = m.G6
	vd = *(*int32)(unsafe.Add(a, uint32(SE)))
	if 1073741823 < vd {
		goto pc
	}
	SF = m.G6
	*(*int32)(unsafe.Add(a, uint32(SF))) = vd + 1
pc:
	SG = m.G6
	Fn662(m, b+248, H, SG)
	a = m.M
	acd = *(*int64)(unsafe.Add(a, uint32(b)+248))
	SH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = SH
	*(*int64)(unsafe.Add(a, uint32(l0))) = acd
	SI = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[26])))
	if 0 < SJ {
		goto pd
	}
	Fn224(m, H)
	a = m.M
	goto a
eO:
	St = *(*int32)(unsafe.Add(a, uint32(l3)))
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(St-jc) {
		jg = jc
		goto cy
	}
	u7 = 4
	u8 = 1
	Su = m.G0
	bi = Su - 16
	m.G0 = bi
	jd = u7 + jc
	if uint32(u7) <= uint32(jd) {
		goto pe
	}
	u9 = 0
	Fn257(m, u9, u9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = jg + 4
	SB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(SB+jg))) = 1819047278
	goto a
pf:
	SA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	jg = SA
	goto cy
pe:
	va = *(*int32)(unsafe.Add(a, uint32(l3)))
	Sv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vb = 8
	vc = va << 1
	if uint32(jd) < uint32(vc) {
		goto pg
	}
	je = jd
ph:
	if uint32(je) < uint32(vb) {
		goto pi
	}
	jf = je
pj:
	Fn259(m, bi+4, va, Sv, jf, u8, u8)
	a = m.M
	Sw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if Sw != 1 {
		goto pk
	}
	Sx = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	Sy = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn257(m, Sx, Sy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pg:
	je = vc
	goto ph
pi:
	jf = vb
	goto pj
pk:
	Sz = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = jf
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Sz
	m.G0 = bi + 16
	goto pf
pb:
	Fn356(m, b+248, H)
	a = m.M
	SK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if SK != 1 {
		goto pl
	}
	SL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	SM = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = SM
	ace = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = ace
	acf = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = acf
	acg = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = acg
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = SL
	Fn626(m, b+392, b+432)
	a = m.M
cz:
	SR = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if SR == -1 {
		goto pm
	}
	SS = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = SS
	aci = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aci
pn:
	ST = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[26])))
	if 0 < SU {
		goto po
	}
	Fn224(m, H)
	a = m.M
	goto a
pd:
	ve = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ve {
		goto a
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = vf
	if vf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto a
pl:
	SN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	SO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn676(m, b+248, l3, SN, SO)
	a = m.M
	SP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if SP != -1 {
		SQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = SQ
		ach = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = ach
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	goto cz
pm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto pn
po:
	vg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < vg {
		goto a
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = vh
	if vh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto a
eJ:
	ji = b + 248
	S4 = m.G1
	S5 = m.G0
	bj = S5 - 16
	m.G0 = bj
	S6 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	S7 = m.G15
	if jh == S7 {
		goto pp
	}
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if S8&255 != 0 {
		goto pq
	}
	if S6 != 0 {
		goto pr
	}
	vu = 0
ps:
	Fn594(m, l4+144, vu, S4+43161, 4, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ji))) = -1
cA:
	m.G0 = bj + 16
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ta == -1 {
		goto pt
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Tb
	aco = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aco
	goto a
eK:
	S2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vt = *(*int32)(unsafe.Add(a, uint32(b)+256))
	S3 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn676(m, l0, l3, vt, S3)
	a = m.M
	if S2 == 0 {
		goto a
	}
	m.Env.Free(m, vt)
	a = m.M
	goto a
pp:
	*(*int32)(unsafe.Add(a, uint32(ji))) = -1
	goto cA
pq:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 40
	vv = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj))) = vv + 54873
	S9 = m.G2
	vw = 8
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = base.I64_extend_i32_u(S9+vw)<<32 | base.I64_extend_i32_u(bj)
	Fn214(m, ji, vv+3861, bj+vw)
	a = m.M
	goto cA
pr:
	vu = l4 + 212
	goto ps
pt:
	Fn666(m, l0, l2, l3, l4)
	a = m.M
	goto a
pu:
	Ty = m.G1
	Fn225(m, b+256, Ty+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pv:
	Tx = m.G1
	Fn225(m, b+256, Tx+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	Td = m.G0
	vy = 16
	b0 = Td - vy
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = 0
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = ec + 514228
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ec + 68004
	Te = m.G2
	Fn196(m, b+248, ec+513216, Te+2, ec+41782, 12, b0+4)
	a = m.M
	m.G0 = b0 + vy
	Tf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Tf != 0 {
		goto pv
	}
	Tg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vz = Tg
	goto ey
eG:
	Tw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Tw
	acp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acp
	vM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < vM {
		goto a
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = vN
	if vN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
aC:
	Fn568(m, b+248, eb+8)
	a = m.M
	Tu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Tv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn676(m, l0, l3, vL, Tv)
	a = m.M
	if Tu < 1 {
		goto a
	}
	m.Env.Free(m, vL)
	a = m.M
	goto a
ez:
	Tj = m.G0
	vD = 16
	b1 = Tj - vD
	m.G0 = b1
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = 0
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = ed + 514228
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = ed + 68004
	Tk = m.G2
	Fn196(m, b+248, ed+513216, Tk+2, ed+41782, 12, b1+4)
	a = m.M
	m.G0 = b1 + vD
	Tl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Tl != 0 {
		goto pu
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vE = Tm
	goto eA
eC:
	*(*int32)(unsafe.Add(a, uint32(jj))) = -1
	goto aD
eD:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 40
	vH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bk))) = vH + 54873
	Ts = m.G2
	vI = 8
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = base.I64_extend_i32_u(Ts+vI)<<32 | base.I64_extend_i32_u(bk)
	Fn214(m, jj, vH+3861, bk+vI)
	a = m.M
	goto aD
eE:
	vG = l4 + 212
	goto eF
aA:
	b4 = cF + 8
	TU = m.G0
	cG = TU - 16
	m.G0 = cG
	jl = 24
	jm = 20
	TV = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+88)))
	if TV != 1 {
		cH = jl
		cI = jm
		goto v
	}
	Fn569(m, cG+8, b4)
	a = m.M
	TW = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	if TW != 1 {
		cH = jl
		cI = jm
		goto v
	}
	TX = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(TX))))
	if TY != 47 {
		cH = jl
		cI = jm
		goto v
	}
	v6 = 80
	v7 = 76
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+84)))
	if TZ == 3 {
		cH = v6
		cI = v7
		goto v
	}
	T1 = Fn570(m, cF+80, b4)
	a = m.M
	cH = v6
	cI = v7
v:
	T2 = *(*int32)(unsafe.Add(a, uint32(b4+cH)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T2
	T3 = *(*int32)(unsafe.Add(a, uint32(b4+cI)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T3
	m.G0 = cG + 16
	T4 = *(*int32)(unsafe.Add(a, uint32(b)))
	T5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn676(m, l0, l3, T4, T5)
	a = m.M
	goto a
pw:
	TT = m.G1
	Fn225(m, b+256, TT+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
px:
	TS = m.G1
	Fn225(m, b+256, TS+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	TA = m.G0
	vP = 16
	b2 = TA - vP
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = 0
	ee = m.G1
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = ee + 512628
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = ee + 68004
	TB = m.G2
	vQ = 4
	Fn196(m, b+248, ee+511736, TB+vQ, ee+41794, 3, b2+vQ)
	a = m.M
	m.G0 = b2 + vP
	TC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if TC != 0 {
		goto px
	}
	TD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vR = TD
	goto eo
ep:
	TG = m.G0
	vV = 16
	b3 = TG - vV
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = 0
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = ef + 512628
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ef + 68004
	TH = m.G2
	vW = 4
	Fn196(m, b+248, ef+511736, TH+vW, ef+41794, 3, b3+vW)
	a = m.M
	m.G0 = b3 + vV
	TI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if TI != 0 {
		goto pw
	}
	TJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vX = TJ
	goto eq
es:
	*(*int32)(unsafe.Add(a, uint32(jk))) = -1
	goto aB
et:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 40
	v0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bl))) = v0 + 54873
	TP = m.G2
	v1 = 8
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = base.I64_extend_i32_u(TP+v1)<<32 | base.I64_extend_i32_u(bl)
	Fn214(m, jk, v0+3861, bl+v1)
	a = m.M
	goto aB
eu:
	vZ = l4 + 212
	goto ev
ew:
	TR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = TR
	acq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acq
	v4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < v4 {
		goto a
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = v5
	if v5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
ek:
	acs = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = acs
	act = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = act
	acu = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = acv
	Fn626(m, b+48, b+392)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = qo
	if eh == 0 {
		goto d
	}
	wa = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < wa {
		goto d
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = wb
	if wb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	goto d
el:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto em
ax:
	Ue = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if Ue == -1 {
		goto py
	}
	Fn687(m, b+248, k+96, l2, b+184, qv, l4, dr)
	a = m.M
	Uf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Uf != -1 {
		Ug = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ug
		acA = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = acA
		goto e
	}
py:
	acB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = acB
	jp = b + 248
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	if Uh == 1 {
		goto pz
	}
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+1)))
	if Ui == 0 {
		goto pA
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	Uj = *(*int32)(unsafe.Add(a, uint32(b5)))
	jq = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if Uj != jq {
		js = jq
		goto pB
	}
	jr = 1
	Fn255(m, b5, jq, jr, jr, jr)
	a = m.M
	Uk = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	js = Uk
pB:
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = js + 1
	Ul = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	Um = 125
	*(*uint8)(unsafe.Add(a, uint32(Ul+js))) = uint8(Um)
pA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = -1
	goto e
pz:
	wi = m.G1
	Fn296(m, wi+211340, 40, wi+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto d
ee:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto I
d9:
	Uy = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[26])))
	if !(0 < Uz) {
		Fn224(m, bF)
		a = m.M
		goto b
	}
	wy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < wy {
		goto b
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wz
	if wz != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto b
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto d8
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
d1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dX:
	wQ = m.G1
	Fn296(m, wQ+211340, 40, wQ+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	w2 = m.G1
	Fn296(m, w2+211340, 40, w2+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	xu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < xu {
		goto cC
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = xv
	if xv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cC:
	jK = jK + 1
	cb = xt
	goto dN
pC:
	xs = m.G1
	Fn217(m, xs+211340, 81, xs+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pD:
	em = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	en = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = ac5
	if en == 0 {
		goto Y
	}
	xo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < xo {
		goto Y
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = xp
	if xp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
Y:
	if em == 0 {
		goto Z
	}
	xq = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < xq {
		goto Z
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = xr
	if xr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
Z:
	xt = cb&-65282 | 512
	goto cB
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bm
	Fn520(m, b+248, b+64, jK)
	a = m.M
	Va = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Va != 1 {
		goto pE
	}
	acY = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = acY
	acZ = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = acZ
	ac0 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac1
	Fn623(m, b+232, b+432)
	a = m.M
	ac2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Vb = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Vb
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac2
pF:
	xk = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < xk {
		goto C
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = xl
	if xl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto C
dO:
	xc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < xc {
		goto cD
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = xd
	if xd != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cb
	jL = b + 248
	U4 = int32(*(*uint8)(unsafe.Add(a, uint32(jL))))
	if U4 == 1 {
		goto pG
	}
	U5 = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+1)))
	if U5 == 0 {
		goto pH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	U6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	jM = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if U6 != jM {
		jO = jM
		goto pI
	}
	jN = 1
	Fn255(m, cc, jM, jN, jN, jN)
	a = m.M
	U7 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	jO = U7
pI:
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = jO + 1
	U8 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	U9 = 93
	*(*uint8)(unsafe.Add(a, uint32(U8+jO))) = uint8(U9)
pH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn411(m, b+64)
	a = m.M
	goto a
pG:
	xe = m.G1
	Fn296(m, xe+211340, 40, xe+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pE:
	Vc = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Vc != 1 {
		xt = cb
		goto cB
	}
	Vd = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ac3 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Ve = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Ve
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Vd
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac3
	Vf = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Vf + 44
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Vg != 1 {
		xf = ED
		goto pJ
	}
	Vh = m.G1
	Vi = int32(*(*uint8)(unsafe.Add(a, uint32(Vh)+uint32(_consts[18]))))
	if Vi == 3 {
		goto pK
	}
	Fn406(m)
	a = m.M
pK:
	Vj = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[19])))
	xf = Vk
pJ:
	if cb&1 != 0 {
		goto pC
	}
	if cb&65280 == 256 {
		goto cE
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(D)))
	jP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if Vl != jP {
		jT = jP
		goto cF
	}
	el = 1
	Vm = m.G0
	bn = Vm - 16
	m.G0 = bn
	jQ = el + jP
	if uint32(el) <= uint32(jQ) {
		goto pL
	}
	xg = 0
	Fn257(m, xg, xg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	Fn620(m, b+432, xf+8, b+216, D, l4)
	a = m.M
	Vv = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Vv == -1 {
		goto pD
	}
	Vw = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Vw
	ac4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac4
	Fn367(m, b+248)
	a = m.M
	goto pF
cF:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = jT + 1
	Vt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Vu = 44
	*(*uint8)(unsafe.Add(a, uint32(Vt+jT))) = uint8(Vu)
	goto cE
pM:
	Vs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	jT = Vs
	goto cF
pL:
	xh = *(*int32)(unsafe.Add(a, uint32(D)))
	Vn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	xi = 8
	xj = xh << 1
	if uint32(jQ) < uint32(xj) {
		goto pN
	}
	jR = jQ
pO:
	if uint32(jR) < uint32(xi) {
		goto pP
	}
	jS = jR
pQ:
	Fn259(m, bn+4, xh, Vn, jS, el, el)
	a = m.M
	Vo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if Vo != 1 {
		goto pR
	}
	Vp = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	Vq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn257(m, Vp, Vq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pN:
	jR = xj
	goto pO
pP:
	jS = xi
	goto pQ
pR:
	Vr = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = jS
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Vr
	m.G0 = bn + 16
	goto pM
dL:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	as = b + 256
	jU = 0
pS:
	Fn297(m, b+248, bo)
	a = m.M
	xy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xy == 2 {
		goto pT
	}
	VA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	adb = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = adc
	add = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = add
	ade = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ade
	if xy&1 == 0 {
		goto pU
	}
	adf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = adg
	adh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = adh
	adi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = adi
	Fn623(m, b+432, b+248)
	a = m.M
	adj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	VB = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = VB
	*(*int64)(unsafe.Add(a, uint32(l0))) = adj
aa:
	xG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < xG {
		goto cG
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = xH
	if xH != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cG:
	Fn411(m, b+64)
	a = m.M
	goto a
cH:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	xI = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < xI {
		goto cI
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = xJ
	if xJ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
cI:
	jU = jU + 1
	goto pS
pV:
	Fn367(m, b+432)
	a = m.M
	goto cH
pU:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = VA
	Fn520(m, b+248, b+64, jU)
	a = m.M
	VI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if VI != 1 {
		goto pW
	}
	adl = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = adl
	adm = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = adm
	adn = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ado
	Fn623(m, b+232, b+432)
	a = m.M
	adp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	VJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = VJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = adp
pX:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	xE = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < xE {
		goto aa
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = xF
	if xF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
	goto aa
pT:
	xz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < xz {
		goto cJ
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = xA
	if xA != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cJ:
	adk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = adk
	jV = b + 248
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(jV))))
	if VC == 1 {
		goto pY
	}
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+1)))
	if VD == 0 {
		goto pZ
	}
	cd = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	VE = *(*int32)(unsafe.Add(a, uint32(cd)))
	jW = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if VE != jW {
		jY = jW
		goto p0
	}
	jX = 1
	Fn255(m, cd, jW, jX, jX, jX)
	a = m.M
	VF = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	jY = VF
p0:
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = jY + 1
	VG = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	VH = 93
	*(*uint8)(unsafe.Add(a, uint32(VG+jY))) = uint8(VH)
pZ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn411(m, b+64)
	a = m.M
	goto a
pY:
	xB = m.G1
	Fn296(m, xB+211340, 40, xB+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pW:
	VK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if VK != 1 {
		goto cH
	}
	VL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	adq = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	VM = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = VM
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = VL
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = adq
	VN = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = VN + 44
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if VO != 1 {
		xC = Cp
		goto p1
	}
	VP = m.G1
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(VP)+uint32(_consts[18]))))
	if VQ == 3 {
		goto p2
	}
	Fn406(m)
	a = m.M
p2:
	VR = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[19])))
	xC = VS
p1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = xC + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 200
	eo = b + 216
	bp = b + 248
	VT = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if VT == 1 {
		goto p3
	}
	bq = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	VU = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+1)))
	if VU == 1 {
		goto p4
	}
	VV = *(*int32)(unsafe.Add(a, uint32(bq)))
	jZ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if VV != jZ {
		j1 = jZ
		goto p5
	}
	j0 = 1
	Fn255(m, bq, jZ, j0, j0, j0)
	a = m.M
	VW = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	j1 = VW
p5:
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = j1 + 1
	VX = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	VY = 44
	*(*uint8)(unsafe.Add(a, uint32(VX+j1))) = uint8(VY)
p4:
	VZ = 2
	*(*uint8)(unsafe.Add(a, uint32(eo)+1)) = uint8(VZ)
	V0 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if V0 != 0 {
		goto p6
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = -1
	V1 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	V2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	V3 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn620(m, b+232, V1, V2, bq, V3)
	a = m.M
	V4 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = V4 + 1
	V6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if V6 == -1 {
		goto pV
	}
	V7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V7
	adr = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = adr
	Fn367(m, b+432)
	a = m.M
	goto pX
p6:
	V5 = m.G1
	Fn768(m, V5+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p3:
	xD = m.G1
	Fn296(m, xD+211340, 40, xD+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if 1073741823 < ke {
		goto cK
	}
	x0 = ke + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x0
	if x0 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cK:
	adz = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = adz
	kf = b + 248
	WA = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	if WA == 1 {
		goto p7
	}
	WB = int32(*(*uint8)(unsafe.Add(a, uint32(kf)+1)))
	if WB == 0 {
		goto p8
	}
	ce = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	WC = *(*int32)(unsafe.Add(a, uint32(ce)))
	kg = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if WC != kg {
		ki = kg
		goto p9
	}
	kh = 1
	Fn255(m, ce, kg, kh, kh, kh)
	a = m.M
	WD = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	ki = WD
p9:
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = ki + 1
	WE = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	WF = 93
	*(*uint8)(unsafe.Add(a, uint32(WE+ki))) = uint8(WF)
p8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn411(m, b+392)
	a = m.M
	goto a
qa:
	Wz = *(*int32)(unsafe.Add(a, uint32(i)))
	ke = Wz
	goto af
cL:
	kd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	xV = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < xV {
		goto cM
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = xW
	if xW != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
cM:
	xX = j7 + 1
	xY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(j5) < uint32(xY) {
		goto qb
	}
	xZ = xY
qc:
	if uint32(xX) < uint32(xZ) {
		j6 = j6 + 4
		j7 = xX
		goto dH
	}
	goto qa
qd:
	Fn367(m, b+432)
	a = m.M
	goto cL
dJ:
	Wb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Wb != 1 {
		goto cL
	}
	Wc = *(*int32)(unsafe.Add(a, uint32(b)+256))
	adx = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Wd = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Wd
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Wc
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = adx
	We = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = We + 44
	Wf = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Wf != 1 {
		xP = BZ
		goto qe
	}
	Wg = m.G1
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(Wg)+uint32(_consts[18]))))
	if Wh == 3 {
		goto qf
	}
	Fn406(m)
	a = m.M
qf:
	Wi = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[19])))
	xP = Wj
qe:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = xP + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 216
	eq = b + 232
	br = b + 248
	Wk = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if Wk == 1 {
		goto qg
	}
	bs = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	Wl = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+1)))
	if Wl == 1 {
		goto qh
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(bs)))
	j9 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if Wm != j9 {
		kb = j9
		goto qi
	}
	ka = 1
	Fn255(m, bs, j9, ka, ka, ka)
	a = m.M
	Wn = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	kb = Wn
qi:
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = kb + 1
	Wo = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	Wp = 44
	*(*uint8)(unsafe.Add(a, uint32(Wo+kb))) = uint8(Wp)
qh:
	Wq = 2
	*(*uint8)(unsafe.Add(a, uint32(eq)+1)) = uint8(Wq)
	Wr = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if Wr != 0 {
		goto qj
	}
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = -1
	Ws = *(*int32)(unsafe.Add(a, uint32(br)+4))
	Wt = *(*int32)(unsafe.Add(a, uint32(br)))
	Wu = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn620(m, b+64, Ws, Wt, bs, Wu)
	a = m.M
	Wv = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = Wv + 1
	Wx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Wx == -1 {
		goto qd
	}
	Wy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Wy
	ady = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ady
	Fn367(m, b+432)
	a = m.M
	goto dK
qj:
	Ww = m.G1
	Fn768(m, Ww+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qg:
	xQ = m.G1
	Fn296(m, xQ+211340, 40, xQ+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qb:
	xZ = j5
	goto qc
p7:
	x1 = m.G1
	Fn296(m, x1+211340, 40, x1+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	goto g
dE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dD:
	x2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < x2 {
		er = cg
		es = bu
		et = ez
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = x2 + 1
	er = cg
	es = bu
	et = ez
	goto l
dC:
	x4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < x4 {
		eu = cf
		ev = bt
		ew = cK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = x4 + 1
	eu = cf
	ev = bt
	ew = cK
	goto k
}
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var sl, sm, b, sn, jc, jd, e1, k, e2, je, so, sp, jf, d, e, e3 int32
	var jg, sq, e4, sr, ar, jh, ji, cr, cs, e5, jj, ss, e6, st, as, jk int32
	var jl, ct, cu, e7, jm, su, at, jn, jo, cv, cw, jp, jq, jr, js, bm int32
	var cx, cy, jt, S, ju, sv, sw, sx, sy, jv, jw, sz, sA, au, jx, jy int32
	var cz, cA, jz, jA, jB, jC, bn, cB, cC, jD, T, jE, sB, sC, sD, sE int32
	var jF, jG, sF, jH, cD, sG, sH, sI, sJ, sK, cE, jI, sL, jJ, l, sM int32
	var jK, cF, sN, sO, sP, sQ, sR, cG, jL, sS, jM, n, sT, jN, jO, jP int32
	var jQ, bz, cH, cI, jR, U, jS, sU, sV, sW, sX, jT, jU, sY, jV, jW int32
	var jX, jY, bA, cJ, cK, jZ, V, j0, sZ, s0, s1, s2, j1, j2, s3, e8 int32
	var s4, s5, e9, fa, fb, j3, j4, cL, cM, fc, fd, fe, ff, j5, j6, s6 int32
	var s7, s8, s9, j7, j8, ta, av, tb, j9, tc, aw, td, ka, te, ax, tf int32
	var kb, tg, ay, th, kc, ti, az, tj, kd, tk, aA, tl, ke, tm, aB, tn int32
	var kf, to, aC, tp, tq, tr, ts, tt, tu, tv, cN, tw, tx, cO, bB, kg int32
	var cP, kh, ty, tz, fg, z, ki, kj, kk, fh, kl, cQ, km, kn, fi, ko int32
	var tA, tB, cR, kp, fj, tC, cS, aK, fk, kq, fl, kr, fm, cT, fn, A int32
	var ks, fo, bC, tD, cU, kt, tE, ku, tF, tG, tH, tI, tJ, tK, tL, kv int32
	var bD, tM, cV, cW, tN, aL, fp, kw, fq, kx, tO, ky, fr, fs, tP, tQ int32
	var tR, tS, tT, tU, tV, ft, kz, kA, fu, kB, fv, kC, kD, fw, tW, aM int32
	var fx, kE, tX, kF, fy, tY, tZ, t0, t1, t2, kG, cX, kH, cY, kI, kJ int32
	var kK, kL, t3, fz, fA, fB, kM, kN, kO, kP, kQ, t4, fC, fD, cZ, c0 int32
	var c1, c2, kR, kS, c3, aN, t5, kT, t6, bE, aD, c4, kU, kV, fE, kW int32
	var kX, c5, bo, kY, kZ, t7, fF, k0, c6, aO, k1, fG, fH, k2, fI, t8 int32
	var c7, k3, t9, aP, fJ, k4, fK, k5, ua, k6, fL, fM, ub, uc, ud, ue int32
	var uf, fN, k7, k8, k9, ug, la, fO, fP, fQ, uh, ui, uj, lb, fR, lc int32
	var fS, ld, le, aE, bp, bq, aF, aQ, bF, c8, lf, uk, lg, ul, lh, c9 int32
	var um, da, aR, fT, li, fU, fV, fW, db, fX, lj, fY, dc, fZ, f0, lk int32
	var f1, bG, bH, I, ll, lm, f2, ln, lo, un, lp, uo, up, uq, lq, ur int32
	var us, ut, uu, uv, uw, ux, lr, bI, uy, dd, de, uz, aS, f3, ls, f4 int32
	var lt, uA, lu, f5, f6, uB, uC, uD, uE, uF, uG, uH, f7, lv, lw, f8 int32
	var lx, f9, ly, lz, ga, uI, aT, gb, lA, uJ, lB, gc, uK, uL, uM, uN int32
	var uO, lC, df, lD, dg, lE, lF, lG, lH, uP, uQ, uR, uS, lI, lJ, lK int32
	var lL, lM, uT, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ int32
	var l4, l5, uU, uV, uW, uX, uY, uZ, bJ, bK, bL, br, bM, bN, bO, u0 int32
	var l6, u1, u2, u3, W, X, Y, Z, l7, l8, gd, l9, u4, dh, u5, ma int32
	var mb, mc, u6, di, md, me, u7, ge, gf, gg, dj, g, gh, gi, gj, mf int32
	var mg, mh, u8, u9, va, dk, dl, dm, J, dn, do, dp, dq, vb, vc, vd int32
	var ve, dr, mi, mj, mk, ml, vf, ds, bP, mm, dt, mn, vg, vh, gk, B int32
	var mo, mp, mq, gl, mr, du, ms, mt, mu, mv, mw, vi, vj, mx, my, dv int32
	var aU, gm, mz, gn, mA, gp, bQ, gq, bs, mB, mC, vk, C, mD, vl, mE int32
	var bR, mF, vm, mG, vn, vo, vp, vq, vr, vs, vt, mH, bS, vu, dw, dx int32
	var vv, aV, gr, mI, gs, mJ, vw, mK, gt, gu, vx, vy, vz, vA, vB, vC int32
	var vD, gv, mL, mM, gw, mN, gx, mO, mP, gy, vE, aW, gz, mQ, vF, mR int32
	var gA, vG, vH, vI, vJ, vK, mS, dy, mT, dz, mU, mV, mW, mX, vL, gB int32
	var gC, gD, mY, mZ, m0, m1, m2, vM, gE, gF, gG, dA, dB, dC, dD, m3 int32
	var m4, dE, aX, vN, m5, vO, bT, aG, dF, dG, m6, m7, m8, vP, gH, m9 int32
	var na, gI, bt, nb, nc, vQ, dH, aH, nd, ne, gJ, nf, ng, vR, gK, nh int32
	var vS, dI, ni, vT, aY, gL, nj, gM, nk, vU, nl, gN, gO, vV, vW, vX int32
	var vY, vZ, gP, nm, v0, nn, no, np, nq, nr, ns, v1, v2, v3, nt, nu int32
	var gQ, gR, nv, nw, aZ, aI, bU, bV, bu, bW, dJ, nx, v4, ny, v5, nz int32
	var nA, dK, a0, gS, nB, gT, gU, gV, dL, gW, nC, gX, bX, gY, bv, nD int32
	var nE, v6, gZ, nF, nG, bY, K, nH, nI, g0, nJ, nK, v7, nL, v8, v9 int32
	var wa, nM, wb, wc, wd, we, wf, wg, wh, nN, bZ, wi, dM, dN, wj, a1 int32
	var g1, nO, g2, nP, wk, nQ, g3, g4, wl, wm, wn, wo, wp, wq, wr, g5 int32
	var nR, nS, g6, nT, g7, nU, nV, g8, ws, a2, g9, nW, wt, nX, ha, wu int32
	var wv, ww, wx, wy, nY, dO, nZ, dP, n0, n1, n2, n3, wz, wA, wB, wC int32
	var n4, n5, n6, n7, n8, wD, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var oj, ok, ol, om, on, wE, wF, wG, wH, wI, wJ, b0, b1, b2, bw, b3 int32
	var b4, b5, wK, oo, wL, wM, wN, aa, ab, ac, ad, op, oq, hb, or, wO int32
	var dQ, wP, os, ot, ou, wQ, dR, ov, ow, wR, hc, hd, he, dS, h, hf int32
	var hg, hh, ox, oy, oz, wS, wT, wU, dT, dU, dV, L, dW, dX, dY, dZ int32
	var wV, wW, wX, wY, wZ, w0, o, w1, hi, w2, b6, oA, oB, d0, oC, w3 int32
	var w4, hj, D, oD, oE, oF, hk, hl, oG, w5, oH, w6, w7, w8, d1, a3 int32
	var hm, oI, hn, oJ, ho, b7, w9, p, xa, hp, xb, E, xc, oK, xd, oL int32
	var xe, xf, xg, xh, xi, xj, xk, oM, b8, xl, d2, d3, xm, a4, hq, oN int32
	var hr, oO, xn, oP, hs, ht, xo, xp, xq, xr, xs, xt, xu, hu, oQ, oR int32
	var hv, oS, hw, oT, oU, hx, xv, a5, hy, oV, xw, oW, hz, xx, xy, xz int32
	var xA, xB, oX, d4, oY, d5, oZ, o0, o1, o2, xC, hA, hB, hC, o3, o4 int32
	var o5, o6, o7, xD, o8, d6, d7, d8, d9, o9, pa, hD, xE, xF, xG, xH int32
	var q, xI, hE, xJ, hF, b9, pb, pc, hG, a6, pd, pe, xK, xL, xM, xN int32
	var r, xO, hH, xP, hI, xQ, ea, pf, xR, a7, hJ, pg, hK, ph, xS, pi int32
	var hL, hM, xT, xU, xV, xW, xX, hN, pj, xY, pk, pl, xZ, x0, pm, ae int32
	var eb, ca, a8, ec, pn, x1, x2, x3, x4, ed, a9, hO, po, hP, ee, hQ int32
	var ef, hR, pp, hS, cb, x5, s, x6, hT, x7, hU, N, pq, pr, bx, ps int32
	var pt, x8, pu, x9, ya, yb, pv, yc, yd, ye, yf, yg, yh, yi, pw, cc int32
	var yj, eg, eh, yk, ba, hV, px, hW, py, yl, pz, hX, hY, ym, yn, yo int32
	var yp, yq, yr, ys, hZ, pA, pB, h0, pC, h1, pD, pE, h2, yt, bb, h3 int32
	var pF, yu, pG, h4, yv, yw, yx, yy, yz, pH, ei, pI, ej, pJ, pK, pL int32
	var pM, yA, yB, yC, yD, pN, pO, pP, pQ, pR, yE, pS, pT, pU, pV, pW int32
	var pX, pY, pZ, p0, p1, p2, yF, yG, yH, yI, yJ, yK, cd, ce, cf, yL int32
	var p3, yM, yN, yO, af, ag, ah, ai, p4, p5, h5, p6, yP, ek, yQ, p7 int32
	var p8, p9, yR, el, qa, qb, yS, h6, h7, h8, em, i, h9, ia, ib, qc int32
	var qd, qe, yT, yU, yV, en, eo, ep, O, eq, er, es, et, yW, yX, yY int32
	var yZ, y0, y1, t, y2, ic, y3, cg, qf, qg, eu, qh, y4, y5, id, F int32
	var qi, qj, qk, ie, ig, ql, y6, qm, y7, y8, y9, ev, bc, ih, qn, ii int32
	var qo, ij, ch, za, u, zb, ik, zc, G, zd, qp, ze, qq, zf, zg, zh int32
	var zi, zj, zk, zl, qr, ci, zm, ew, ex, zn, bd, il, qs, im, qt, zo int32
	var qu, in, io, zp, zq, zr, zs, zt, zu, zv, ip, qv, qw, iq, qx, ir int32
	var qy, qz, is, zw, be, it, qA, zx, qB, iu, zy, zz, zA, zB, zC, qC int32
	var ey, qD, ez, qE, qF, qG, qH, zD, iv, iw, ix, qI, qJ, qK, qL, qM int32
	var zE, qN, eA, eB, eC, eD, qO, qP, iy, zF, zG, zH, zI, v, zJ, iz int32
	var zK, iA, cj, qQ, qR, iB, bf, qS, qT, zL, zM, zN, zO, w, zP, iC int32
	var zQ, iD, zR, eE, qU, zS, bg, iE, qV, iF, qW, zT, qX, iG, iH, zU int32
	var zV, zW, zX, zY, iI, qY, zZ, qZ, q0, z0, z1, q1, aj, eF, ck, bh int32
	var eG, q2, z2, z3, z4, z5, eH, bi, iJ, q3, iK, eI, iL, eJ, iM, q4 int32
	var iN, cl, z6, x, z7, iO, z8, iP, P, q5, q6, by, q7, q8, z9, q9 int32
	var Aa, Ab, Ac, ra, Ad, Ae, Af, Ag, Ah, Ai, Aj, rb, cm, Ak, eK, eL int32
	var Al, bj, iQ, rc, iR, rd, Am, re, iS, iT, An, Ao, Ap, Aq, Ar, As int32
	var At, iU, rf, rg, iV, rh, iW, ri, rj, iX, Au, bk, iY, rk, Av, rl int32
	var iZ, Aw, Ax, Ay, Az, AA, rm, eM, rn, eN, ro, rp, rq, rr, AB, AC int32
	var AD, AE, rs, rt, ru, rv, rw, AF, rx, ry, rz, rA, rB, rC, rD, rE int32
	var rF, rG, rH, AG, AH, AI, AJ, AK, AL, cn, co, cp, AM, rI, AN, AO int32
	var AP, ak, al, am, an, rJ, rK, i0, rL, AQ, eO, AR, rM, rN, rO, AS int32
	var eP, rP, rQ, AT, i1, i2, i3, eQ, j, i4, i5, i6, rR, rS, rT, AU int32
	var AV, AW, eR, eS, eT, Q, eU, eV, eW, eX, f, ao, aJ, c, y, ap int32
	var H, R, AX, rU, AY, AZ, i7, rV, i8, A0, eY, A1, bl, i9, rW, A2 int32
	var rX, ja, A3, A4, A5, A6, A7, aq, rY, A8, rZ, r0, A9, r1, jb, r2 int32
	var Ba, eZ, Bb, r3, r4, r5, Bc, Bd, Be, Bf, e0, cq int32
	var Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv int64
	var Bw, Bx, By, Bz, BA, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL int64
	var BM, BN, BO, BP, BQ, BR, BS, BT, BU, r6, r7, r8, BV, BW, BX, BY int64
	var BZ, B0, B1, B2, B3, B4, B5, B6, r9, B7, B8, B9, Ca, Cb, Cc, sa int64
	var Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs int64
	var Ct, Cu, Cv, Cw, sb, Cx, Cy, Cz, CA, CB, CC, sc, CD, CE, CF, CG int64
	var CH, CI, CJ, CK, CL, CM, CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW int64
	var CX, CY, CZ, C0, C1, C2, C3, C4, sd, C5, C6, C7, C8, C9, Da, Db int64
	var Dc, Dd, De, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, se, Dn, Do, Dp, Dq int64
	var Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG int64
	var DH, DI, DJ, DK, DL, DM, DN, DO, sf, DP, DQ, DR, DS, DT, DU, DV int64
	var DW, DX, DY, DZ, D0, D1, D2, D3, D4, D5, D6, sg, D7, D8, D9, Ea int64
	var Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq int64
	var Er, Es, sh, si, sj, sk, Et, Eu, Ev, Ew int64
	sl = 0
	sm = m.G0
	b = sm - 512
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(sl)
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if jc == 2 {
		goto bX
	}
	jd = jc
bY:
	Fn1995(m, b+352, l2, jd&3)
	a = m.M
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+364)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	je = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if je == -1 {
		goto bZ
	}
	so = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = so
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+381))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+373))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+365))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = Bi
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e1)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = je
	cq = b
o:
	m.G0 = cq + 512
	return
bX:
	jd = sn
	goto bY
bZ:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch sp {
	default:
	case 1:
		goto b0
	case 2:
		jf = e1
		goto V
	}
W:
	Fn1996(m, b+8, e2, k)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	switch e2 {
	default:
	case 1:
		goto b1
	case 2:
		goto b2
	case 3:
		goto b3
	case 4:
		goto b4
	case 5:
		goto b5
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	jg = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741824 <= jg {
		e4 = e3
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = jg + 1
	sq = *(*int32)(unsafe.Add(a, uint32(k)))
	e4 = sq
b6:
	sr = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sr
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e4
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 96
	if e&1 != 0 {
		goto b7
	}
	ji = ar
b8:
	if jh != 0 {
		goto b9
	}
	cr = ar
ca:
	if 1073741823 < uint32(cr) {
		goto a
	}
	cs = cr << 2
	if 2147483645 <= uint32(cs) {
		goto a
	}
	if cs != 0 {
		goto cb
	}
	jO = 0
	jP = 4
cc:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jO
	if jh == jQ {
		goto cd
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ar) < uint32(bz) {
		goto ce
	}
	if ar == bz {
		goto cf
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2029(m, b+352, cH, cI, l2, l3, b+208, b+20, jR, bz, b+176, e, d, U)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if jS == -1 {
		goto cg
	}
	BD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = BF
	oo = jS
ch:
	wL = *(*int32)(unsafe.Add(a, uint32(b)+364))
	wM = *(*int32)(unsafe.Add(a, uint32(b)+360))
	wN = *(*int32)(unsafe.Add(a, uint32(b)+356))
	aa = wL
	ab = oo
	ac = wM
	ad = wN
h:
	op = *(*int32)(unsafe.Add(a, uint32(b)+212))
	oq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if oq == 0 {
		goto ci
	}
	hb = op
	or = oq
cj:
	wO = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hb)))
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[26])))
	if 0 < wP {
		goto ck
	}
	Fn224(m, dQ)
	a = m.M
B:
	ou = or + -1
	if ou != 0 {
		hb = hb + 4
		or = ou
		goto cj
	}
ci:
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if wQ == 0 {
		goto cl
	}
	m.Env.Free(m, op)
	a = m.M
cl:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ab == -1 {
		hc = l0
		hd = l1
		he = l2
		dS = dR
		h = b
		hf = aa
		hg = ac
		hh = ad
		goto X
	}
	CI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = CK
	ov = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ov {
		goto Y
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = ow
	if ow != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
Y:
	wR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if wR == -1 {
		dT = l0
		dU = l1
		dV = l2
		L = b
		dW = aa
		dX = ab
		dY = ac
		dZ = ad
		goto C
	}
	Fn1261(m, b+96)
	a = m.M
	dT = l0
	dU = l1
	dV = l2
	L = b
	dW = aa
	dX = ab
	dY = ac
	dZ = ad
C:
	CO = *(*int64)(unsafe.Add(a, uint32(L)+352))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(L)+360))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(L)+368))
	*(*int64)(unsafe.Add(a, uint32(L)+48)) = CQ
	f = dT
	ao = dU
	aJ = dV
	c = L
	y = dW
	ap = dX
	H = dY
	R = dZ
b:
	El = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = El
	Em = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = Em
	En = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = En
	if ap == -1 {
		goto cm
	}
	Eo = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Eq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	e0 = c
Z:
	Fn1268(m, e0+20)
	a = m.M
	cq = e0
	goto o
V:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(jf)
	goto W
b0:
	if e1&255 != 0 {
		goto W
	}
	jf = 0
	goto V
p:
	Ei = *(*int64)(unsafe.Add(a, uint32(Q)+352))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(Q)+360))
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(Q)+368))
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = Ek
	f = eR
	ao = eS
	aJ = eT
	c = Q
	y = eU
	ap = eV
	H = eW
	R = eX
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(j)+148)) = i4
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = i5
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = i6
	rR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < rR {
		goto ab
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = rS
	if rS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
ab:
	rT = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if rT == -1 {
		goto cn
	}
	Ef = *(*int64)(unsafe.Add(a, uint32(j)+112))
	*(*int64)(unsafe.Add(a, uint32(j)+352)) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(j)+120))
	*(*int64)(unsafe.Add(a, uint32(j)+360)) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(j)+128))
	*(*int64)(unsafe.Add(a, uint32(j)+368)) = Eh
	AU = *(*int32)(unsafe.Add(a, uint32(j)+108))
	AV = *(*int32)(unsafe.Add(a, uint32(j)+104))
	AW = *(*int32)(unsafe.Add(a, uint32(j)+100))
	Fn399(m, j+140)
	a = m.M
	eR = i1
	eS = i2
	eT = i3
	Q = j
	eU = AU
	eV = rT
	eW = AV
	eX = AW
	goto p
c:
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	rK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if rK == 0 {
		goto co
	}
	i0 = rJ
	rL = rK
cp:
	AQ = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(i0)))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[26])))
	if 0 < AR {
		goto cq
	}
	Fn224(m, eO)
	a = m.M
D:
	rO = rL + -1
	if rO != 0 {
		i0 = i0 + 4
		rL = rO
		goto cp
	}
co:
	AS = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if AS == 0 {
		goto cr
	}
	m.Env.Free(m, rJ)
	a = m.M
cr:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if al == -1 {
		i1 = l0
		i2 = l1
		i3 = l2
		eQ = eP
		j = b
		i4 = ak
		i5 = am
		i6 = an
		goto aa
	}
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Ed
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Ee
	rP = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rP {
		goto ac
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rQ
	if rQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ac:
	AT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if AT == -1 {
		eR = l0
		eS = l1
		eT = l2
		Q = b
		eU = ak
		eV = al
		eW = am
		eX = an
		goto p
	}
	Fn1261(m, b+96)
	a = m.M
	eR = l0
	eS = l1
	eT = l2
	Q = b
	eU = ak
	eV = al
	eW = am
	eX = an
	goto p
ad:
	AN = *(*int32)(unsafe.Add(a, uint32(b)+364))
	AO = *(*int32)(unsafe.Add(a, uint32(b)+360))
	AP = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ak = AN
	al = rI
	am = AO
	an = AP
	goto c
k:
	AM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i1 = l0
	i2 = l1
	i3 = l2
	eQ = AM
	j = b
	i4 = cn
	i5 = co
	i6 = cp
	goto aa
d:
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	AK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	AL = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cn = AJ
	co = AK
	cp = AL
	goto k
ae:
	ie = jt + bm<<2
	ig = at + (bm ^ -1)
	if ig != 0 {
		goto cs
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+152))
	y6 = *(*int32)(unsafe.Add(a, uint32(ql)))
	if y6 != -1 {
		goto d
	}
	qm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	y7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ev = b + 408
	ih = qm + 1
	ii = y8
	ij = qm
	bc = ih
	qn = ii
	qo = ij
ct:
	ch = qn + 1
	za = m.G0
	u = za - 80
	m.G0 = u
	Fn297(m, u+8, y9)
	a = m.M
	zb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	switch zb {
	case 0:
		goto cu
	default:
	case 2:
		G = 0
		goto af
	}
	DF = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = DF
	DG = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = DH
	DI = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = DI
	ik = m.G1
	Fn223(m, ik+206343, 34, u+48, ik+525636, ik+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	yW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yW + 1
	yX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	if yY != -1 {
		goto d
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = yZ + 1
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	y1 = m.G0
	t = y1 - 80
	m.G0 = t
	Fn297(m, t+8, y0)
	a = m.M
	y2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	switch y2 {
	case 0:
		goto cv
	default:
	case 2:
		cg = 0
		goto ah
	}
	DB = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+72)) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+64)) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = DD
	DE = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = DE
	ic = m.G1
	Fn223(m, ic+206343, 34, t+48, ic+525636, ic+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Dy = *(*int64)(unsafe.Add(a, uint32(O)+352))
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(O)+360))
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(O)+368))
	*(*int64)(unsafe.Add(a, uint32(O)+48)) = DA
	f = en
	ao = eo
	aJ = ep
	c = O
	y = eq
	ap = er
	H = es
	R = et
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = h9
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = ia
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = ib
	qc = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < qc {
		goto aj
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = qd
	if qd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aj:
	qe = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if qe == -1 {
		goto cw
	}
	Dv = *(*int64)(unsafe.Add(a, uint32(i)+112))
	*(*int64)(unsafe.Add(a, uint32(i)+352)) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(i)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+360)) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(i)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+368)) = Dx
	yT = *(*int32)(unsafe.Add(a, uint32(i)+108))
	yU = *(*int32)(unsafe.Add(a, uint32(i)+104))
	yV = *(*int32)(unsafe.Add(a, uint32(i)+100))
	Fn399(m, i+140)
	a = m.M
	en = h6
	eo = h7
	ep = h8
	O = i
	eq = yT
	er = qe
	es = yU
	et = yV
	goto q
e:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if p5 == 0 {
		goto cx
	}
	h5 = p4
	p6 = p5
cy:
	yP = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(h5)))
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[26])))
	if 0 < yQ {
		goto cz
	}
	Fn224(m, ek)
	a = m.M
E:
	p9 = p6 + -1
	if p9 != 0 {
		h5 = h5 + 4
		p6 = p9
		goto cy
	}
cx:
	yR = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if yR == 0 {
		goto cA
	}
	m.Env.Free(m, p4)
	a = m.M
cA:
	el = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == -1 {
		h6 = l0
		h7 = l1
		h8 = l2
		em = el
		i = b
		h9 = af
		ia = ah
		ib = ai
		goto ai
	}
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Du
	qa = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < qa {
		goto ak
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = qb
	if qb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
ak:
	yS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if yS == -1 {
		en = l0
		eo = l1
		ep = l2
		O = b
		eq = af
		er = ag
		es = ah
		et = ai
		goto q
	}
	Fn1261(m, b+96)
	a = m.M
	en = l0
	eo = l1
	ep = l2
	O = b
	eq = af
	er = ag
	es = ah
	et = ai
	goto q
al:
	yM = *(*int32)(unsafe.Add(a, uint32(b)+364))
	yN = *(*int32)(unsafe.Add(a, uint32(b)+360))
	yO = *(*int32)(unsafe.Add(a, uint32(b)+356))
	af = yM
	ag = p3
	ah = yN
	ai = yO
	goto e
l:
	yL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	h6 = l0
	h7 = l1
	h8 = l2
	em = yL
	i = b
	h9 = cd
	ia = ce
	ib = cf
	goto ai
f:
	yI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	yK = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cd = yI
	ce = yJ
	cf = yK
	goto l
am:
	hk = jD + bn<<2
	hl = au + (bn ^ -1)
	if hl != 0 {
		goto cB
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w5 = *(*int32)(unsafe.Add(a, uint32(oG)))
	if w5 != -1 {
		goto f
	}
	oH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d1 = b + 408
	hm = oH + 1
	hn = w7
	ho = oH
	a3 = hm
	oI = hn
	oJ = ho
cC:
	b7 = oI + 1
	w9 = m.G0
	p = w9 - 80
	m.G0 = p
	Fn297(m, p+8, w8)
	a = m.M
	xa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	switch xa {
	case 0:
		goto cD
	default:
	case 2:
		E = 0
		goto an
	}
	CV = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+72)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+64)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = CY
	hp = m.G1
	Fn223(m, hp+206377, 40, p+48, hp+525636, hp+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = wV + 1
	wW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	if wX != -1 {
		goto f
	}
	wY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = wY + 1
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	w0 = m.G0
	o = w0 - 80
	m.G0 = o
	Fn297(m, o+8, wZ)
	a = m.M
	w1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	switch w1 {
	case 0:
		goto cE
	default:
	case 2:
		b6 = 0
		goto ap
	}
	CR = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+64)) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = CU
	hi = m.G1
	Fn223(m, hi+206377, 40, o+48, hi+525636, hi+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(h)+148)) = hf
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = hg
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = hh
	ox = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < ox {
		goto aq
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = oy
	if oy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aq:
	oz = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if oz == -1 {
		goto cF
	}
	CL = *(*int64)(unsafe.Add(a, uint32(h)+112))
	*(*int64)(unsafe.Add(a, uint32(h)+352)) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(h)+120))
	*(*int64)(unsafe.Add(a, uint32(h)+360)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(h)+128))
	*(*int64)(unsafe.Add(a, uint32(h)+368)) = CN
	wS = *(*int32)(unsafe.Add(a, uint32(h)+108))
	wT = *(*int32)(unsafe.Add(a, uint32(h)+104))
	wU = *(*int32)(unsafe.Add(a, uint32(h)+100))
	Fn399(m, h+140)
	a = m.M
	dT = hc
	dU = hd
	dV = he
	L = h
	dW = wS
	dX = oz
	dY = wT
	dZ = wU
	goto C
m:
	wK = *(*int32)(unsafe.Add(a, uint32(bw)+180))
	hc = b0
	hd = b1
	he = b2
	dS = wK
	h = bw
	hf = b3
	hg = b4
	hh = b5
	goto X
i:
	wH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	wI = *(*int32)(unsafe.Add(a, uint32(b)+212))
	wJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b0 = l0
	b1 = l1
	b2 = l2
	bw = b
	b3 = wH
	b4 = wI
	b5 = wJ
	goto m
ar:
	gl = jR + bz<<2
	mr = bz ^ -1
	du = ar + mr
	if du != 0 {
		goto cG
	}
	ms = *(*int32)(unsafe.Add(a, uint32(b)+200))
	mt = ms + 1
	mu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	vi = *(*int32)(unsafe.Add(a, uint32(mw)))
	if vi != -1 {
		gE = mt
		gF = mv
		gG = mu
		goto as
	}
	vj = *(*int32)(unsafe.Add(a, uint32(l2)))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	my = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dv = b + 408
	gm = mt
	gn = ms
	gp = mv
	gq = mu
	aU = gm
	mz = gn
	mA = gp
	bQ = gq
cH:
	bs = mA + 1
	mB = *(*int32)(unsafe.Add(a, uint32(mx)+8))
	if uint32(my) < uint32(mB) {
		goto cI
	}
	mC = mB
cJ:
	if uint32(bQ) < uint32(mC) {
		goto cK
	}
	gE = aU
	gF = bs
	gG = bQ
as:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gG
	goto i
at:
	vb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vb + 1
	vc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	if vd != -1 {
		goto i
	}
	ve = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ve + 1
	dr = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	if uint32(mi) < uint32(mk) {
		goto cL
	}
	ml = mk
cM:
	if uint32(ml) <= uint32(dr) {
		goto i
	}
	vf = *(*int32)(unsafe.Add(a, uint32(mj)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(vf+dr<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(ds)))
	if bP < 1073741824 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dr + 1
F:
	dt = m.Env.Malloc(m, int32(5))
	a = m.M
	if dt == 0 {
		goto cO
	}
	mn = m.G1
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(dt)+4)) = uint8(vg)
	vh = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(dt))) = vh
	gk = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = m.Env.Malloc(m, int32(72))
	a = m.M
	if B == 0 {
		goto cP
	}
	mo = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mo {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = mo + 1
cQ:
	mp = -1
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = mp
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = ar
	*(*int64)(unsafe.Add(a, uint32(B)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = dt
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(B))) = mp
	mq = 1
	aa = mq
	ab = 0
	ac = B
	ad = mq
	goto h
r:
	Co = *(*int64)(unsafe.Add(a, uint32(J)+352))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(J)+360))
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(J)+368))
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = Cq
	f = dk
	ao = dl
	aJ = dm
	c = J
	y = dn
	ap = do
	H = dp
	R = dq
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = gh
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = gi
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = gj
	mf = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mf {
		goto av
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = mg
	if mg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
av:
	mh = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if mh == -1 {
		goto cR
	}
	Cl = *(*int64)(unsafe.Add(a, uint32(g)+112))
	*(*int64)(unsafe.Add(a, uint32(g)+352)) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(g)+120))
	*(*int64)(unsafe.Add(a, uint32(g)+360)) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(g)+128))
	*(*int64)(unsafe.Add(a, uint32(g)+368)) = Cn
	u8 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	u9 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	va = *(*int32)(unsafe.Add(a, uint32(g)+100))
	Fn399(m, g+140)
	a = m.M
	dk = ge
	dl = gf
	dm = gg
	J = g
	dn = u8
	do = mh
	dp = u9
	dq = va
	goto r
g:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if l8 == 0 {
		goto cS
	}
	gd = l7
	l9 = l8
cT:
	u4 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gd)))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[26])))
	if 0 < u5 {
		goto cU
	}
	Fn224(m, dh)
	a = m.M
G:
	mc = l9 + -1
	if mc != 0 {
		gd = gd + 4
		l9 = mc
		goto cT
	}
cS:
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if u6 == 0 {
		goto cV
	}
	m.Env.Free(m, l7)
	a = m.M
cV:
	di = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if X == -1 {
		ge = l0
		gf = l1
		gg = l2
		dj = di
		g = b
		gh = W
		gi = Y
		gj = Z
		goto au
	}
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Ck
	md = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < md {
		goto aw
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = me
	if me != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aw:
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u7 == -1 {
		dk = l0
		dl = l1
		dm = l2
		J = b
		dn = W
		do = X
		dp = Y
		dq = Z
		goto r
	}
	Fn1261(m, b+96)
	a = m.M
	dk = l0
	dl = l1
	dm = l2
	J = b
	dn = W
	do = X
	dp = Y
	dq = Z
	goto r
ax:
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	W = u1
	X = l6
	Y = u2
	Z = u3
	goto g
n:
	u0 = *(*int32)(unsafe.Add(a, uint32(br)+180))
	ge = bJ
	gf = bK
	gg = bL
	dj = u0
	g = br
	gh = bM
	gi = bN
	gj = bO
	goto au
j:
	uX = *(*int32)(unsafe.Add(a, uint32(b)+216))
	uY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bJ = l0
	bK = l1
	bL = l2
	br = b
	bM = uX
	bN = uY
	bO = uZ
	goto n
ay:
	fh = jZ + bA<<2
	kl = bA ^ -1
	cQ = as + kl
	if cQ != 0 {
		goto cW
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kn = km + 1
	fi = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+176))
	tA = *(*int32)(unsafe.Add(a, uint32(ko)))
	if tA != -1 {
		fC = kn
		fD = fi
		goto az
	}
	tB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(kp) < uint32(cR) {
		goto cX
	}
	fj = kp
cY:
	tC = *(*int32)(unsafe.Add(a, uint32(l2)))
	cS = b + 408
	fk = kn
	fl = km
	fm = fi
	fn = cR
	aK = fk
	kq = fl
	kr = fm
	cT = fn
cZ:
	if cT != fj {
		goto c0
	}
	fC = aK
	fD = fi + fj - cR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fC
	goto j
aA:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ts + 1
	tt = *(*int32)(unsafe.Add(a, uint32(b)+176))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	if tu != -1 {
		goto j
	}
	tv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = tv + 1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	tw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(tw) <= uint32(cN) {
		goto j
	}
	tx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cO = *(*int32)(unsafe.Add(a, uint32(tx+cN<<2+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if bB < 1073741824 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN + 1
H:
	cP = m.Env.Malloc(m, int32(5))
	a = m.M
	if cP == 0 {
		goto c2
	}
	kh = m.G1
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(cP)+4)) = uint8(ty)
	tz = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(cP))) = tz
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = m.Env.Malloc(m, int32(72))
	a = m.M
	if z == 0 {
		goto c3
	}
	ki = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < ki {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = ki + 1
c4:
	kj = -1
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = kj
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = as
	*(*int64)(unsafe.Add(a, uint32(z)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = cP
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(z))) = kj
	kk = 1
	W = kk
	X = 0
	Y = z
	Z = kk
	goto g
c5:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if tr != 0 {
		goto f
	}
	goto ao
c6:
	tq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if tq != 0 {
		goto d
	}
	goto ag
c7:
	kf = m.G1
	to = m.G0
	aC = to - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = kf + 40348
	tp = 1
	*(*uint16)(unsafe.Add(a, uint32(aC)+28)) = uint16(tp)
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = kf + 493568
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = aC + 12
	Fn2772(m, aC+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	ke = m.G1
	tm = m.G0
	aB = tm - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ke + 211082
	tn = 1
	*(*uint16)(unsafe.Add(a, uint32(aB)+28)) = uint16(tn)
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = ke + 493552
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = aB + 12
	Fn2772(m, aB+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn194(m, 4, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	kd = m.G1
	tk = m.G0
	aA = tk - 32
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = kd + 40348
	tl = 1
	*(*uint16)(unsafe.Add(a, uint32(aA)+28)) = uint16(tl)
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = kd + 493568
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = aA + 12
	Fn2772(m, aA+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	kc = m.G1
	ti = m.G0
	az = ti - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = kc + 211082
	tj = 1
	*(*uint16)(unsafe.Add(a, uint32(az)+28)) = uint16(tj)
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = kc + 493552
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = az + 12
	Fn2772(m, az+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	Fn194(m, 4, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	Fn193(m, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	Fn193(m, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	kb = m.G1
	tg = m.G0
	ay = tg - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = kb + 40348
	th = 1
	*(*uint16)(unsafe.Add(a, uint32(ay)+28)) = uint16(th)
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = kb + 493568
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = ay + 12
	Fn2772(m, ay+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	ka = m.G1
	te = m.G0
	ax = te - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ka + 211082
	tf = 1
	*(*uint16)(unsafe.Add(a, uint32(ax)+28)) = uint16(tf)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = ka + 493552
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ax + 12
	Fn2772(m, ax+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn194(m, 4, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	j9 = m.G1
	tc = m.G0
	aw = tc - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = j9 + 40348
	td = 1
	*(*uint16)(unsafe.Add(a, uint32(aw)+28)) = uint16(td)
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = j9 + 493568
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = aw + 12
	Fn2772(m, aw+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	j8 = m.G1
	ta = m.G0
	av = ta - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = j8 + 211082
	tb = 1
	*(*uint16)(unsafe.Add(a, uint32(av)+28)) = uint16(tb)
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = j8 + 493552
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = av + 12
	Fn2772(m, av+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn194(m, 4, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j7 = m.G1
	Fn217(m, j7+202154, 35, j7+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn2031(m, b+352, b+280, jH)
	a = m.M
	BY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B0
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	f = l0
	ao = l1
	aJ = l2
	c = b
	y = s9
	ap = s6
	H = s8
	R = s7
	goto b
dk:
	Fn2031(m, b+352, b+280, jK)
	a = m.M
	BV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BX
	fc = *(*int32)(unsafe.Add(a, uint32(b)+352))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+356))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+364))
	j5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j5 {
		f = l0
		ao = l1
		aJ = l2
		c = b
		y = ff
		ap = fc
		H = fe
		R = fd
		goto b
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = j6
	if j6 != 0 {
		f = l0
		ao = l1
		aJ = l2
		c = b
		y = ff
		ap = fc
		H = fe
		R = fd
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l0
	ao = l1
	aJ = l2
	c = b
	y = ff
	ap = fc
	H = fe
	R = fd
	goto b
s:
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r8
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r6
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r7
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e0 = b
	goto Z
aB:
	e9 = b + 480
	BS = *(*int64)(unsafe.Add(a, uint32(e9)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(e9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(e9)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BU
	fa = *(*int32)(unsafe.Add(a, uint32(b)+476))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+472))
	j3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j3 {
		cL = fb
		cM = fa
		goto s
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = j4
	if j4 != 0 {
		cL = fb
		cM = fa
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cL = fb
	cM = fa
	goto s
dl:
	Fn189(m, b+472)
	a = m.M
	goto aB
aC:
	e8 = b + 440
	BP = *(*int64)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = BP
	BQ = *(*int64)(unsafe.Add(a, uint32(e8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(e8)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BR
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cL = s5
	cM = s4
	goto s
dm:
	Fn189(m, b+432)
	a = m.M
	goto aC
aD:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jY
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jW
	if jk == jY {
		goto dn
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(as) < uint32(bA) {
		goto c8
	}
	if as == bA {
		goto c7
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2030(m, b+352, cJ, cK, l2, l3, b+208, b+20, jZ, bA, b+176, e, d, V)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if j0 == -1 {
		goto do
	}
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = BL
	l6 = j0
	goto ax
dp:
	jV = Fn252(m, cu, 4)
	a = m.M
	if jV == 0 {
		goto c9
	}
	jW = ct
	jX = jV
	goto aD
cb:
	jN = Fn252(m, cs, 4)
	a = m.M
	if jN == 0 {
		goto da
	}
	jO = cr
	jP = jN
	goto cc
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b + 20
	jK = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if jK != 0 {
		goto dk
	}
	cF = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cF == 0 {
		goto dl
	}
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[5])))
	if sP == 2 {
		goto dq
	}
	Fn187(m, b+511)
	a = m.M
dq:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[6])))
	if sO == sR {
		goto db
	}
	cG = b + 472
	jL = 0
	sS = m.G0
	jM = 48
	n = sS - jM
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cF
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(jL)
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(jL)
	sT = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(sT)
	Fn3039(m, n+36, n+47)
	a = m.M
	Bz = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(cG)+24)) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(cG)+16)) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(cG))) = BC
	m.G0 = n + jM
	goto aB
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b + 20
	sF = *(*int32)(unsafe.Add(a, uint32(k)))
	jH = m.Env.PyObject_GetIter(m, sF)
	a = m.M
	if jH != 0 {
		goto dj
	}
	cD = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cD == 0 {
		goto dm
	}
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	sI = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[5])))
	if sI == 2 {
		goto dr
	}
	Fn187(m, b+511)
	a = m.M
dr:
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[6])))
	if sH == sK {
		goto dc
	}
	cE = b + 432
	jI = 0
	sL = m.G0
	jJ = 48
	l = sL - jJ
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(jI)
	sM = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(sM)
	Fn3039(m, l+36, l+47)
	a = m.M
	Bv = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(cE)+24)) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(cE)+16)) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(cE))) = By
	m.G0 = l + jJ
	goto aC
b3:
	sz = *(*int32)(unsafe.Add(a, uint32(k)))
	sA = Fn370(m, sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sA
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	jx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 96
	if e&1 != 0 {
		goto ds
	}
	jy = au
dt:
	if jx != 0 {
		goto du
	}
	cz = au
dv:
	if 1073741823 < uint32(cz) {
		goto a
	}
	cA = cz << 2
	if 2147483645 <= uint32(cA) {
		goto a
	}
	if cA != 0 {
		goto dw
	}
	jA = 0
	jB = 4
dx:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jC
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jA
	if jx == jC {
		goto dy
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(au) < uint32(bn) {
		goto de
	}
	if au == bn {
		goto dd
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2028(m, b+352, cB, cC, l2, l3, b+208, b+20, jD, bn, b+152, e, d, T)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if jE == -1 {
		goto dz
	}
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Br
	p3 = jE
	goto al
b2:
	e7 = *(*int32)(unsafe.Add(a, uint32(k)))
	jm = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jm {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = jm + 1
dA:
	su = Fn365(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = su
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	jn = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 96
	if e&1 != 0 {
		goto dB
	}
	jo = at
dC:
	if jn != 0 {
		goto dD
	}
	cv = at
dE:
	if 1073741823 < uint32(cv) {
		goto a
	}
	cw = cv << 2
	if 2147483645 <= uint32(cw) {
		goto a
	}
	if cw != 0 {
		goto dF
	}
	jq = 0
	jr = 4
dG:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = js
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jq
	if jn == js {
		goto dH
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(at) < uint32(bm) {
		goto dh
	}
	if at == bm {
		goto dg
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2027(m, b+352, cx, cy, l2, l3, b+208, b+20, jt, bm, b+152, e, d, S)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ju == -1 {
		goto dI
	}
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Bk
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Bl
	rI = ju
	goto ad
b1:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	jj = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741824 <= jj {
		e6 = e5
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = jj + 1
	ss = *(*int32)(unsafe.Add(a, uint32(k)))
	e6 = ss
dJ:
	st = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = st
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e6
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	jk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 96
	if e&1 != 0 {
		goto dK
	}
	jl = as
dL:
	if jk != 0 {
		goto dM
	}
	ct = as
dN:
	if 1073741823 < uint32(ct) {
		goto a
	}
	cu = ct << 2
	if 2147483645 <= uint32(cu) {
		goto a
	}
	if cu != 0 {
		goto dp
	}
	jW = 0
	jX = 4
	goto aD
b7:
	ji = d
	goto b8
b9:
	cr = ji
	goto ca
dK:
	jl = d
	goto dL
dM:
	ct = jl
	goto dN
dB:
	jo = d
	goto dC
dD:
	cv = jo
	goto dE
dF:
	jp = Fn252(m, cw, 4)
	a = m.M
	if jp == 0 {
		goto di
	}
	jq = cv
	jr = jp
	goto dG
dH:
	sw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	sx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2027(m, b+352, sw, sx, l2, l3, b+208, b+20, sy, at, b+152, e, d, jv)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if jw == -1 {
		goto dO
	}
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Bo
	rI = jw
	goto ad
dI:
	if S == 0 {
		goto ae
	}
	sv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if sv == 0 {
		goto ae
	}
	goto d
dO:
	if jv != 0 {
		goto c6
	}
	goto ag
ds:
	jy = d
	goto dt
du:
	cz = jy
	goto dv
dw:
	jz = Fn252(m, cA, 4)
	a = m.M
	if jz == 0 {
		goto df
	}
	jA = cz
	jB = jz
	goto dx
dy:
	sC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	sD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	sE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2028(m, b+352, sC, sD, l2, l3, b+208, b+20, sE, au, b+152, e, d, jF)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if jG == -1 {
		goto dP
	}
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Bu
	p3 = jG
	goto al
dz:
	if T == 0 {
		goto am
	}
	sB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if sB == 0 {
		goto am
	}
	goto f
dP:
	if jF != 0 {
		goto c5
	}
	goto ao
cd:
	sV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	sW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	sX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2029(m, b+352, sV, sW, l2, l3, b+208, b+20, sX, ar, b+176, e, d, jT)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if jU == -1 {
		goto dQ
	}
	BG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = BI
	oo = jU
	goto ch
cg:
	if U == 0 {
		goto ar
	}
	sU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if sU == 0 {
		goto ar
	}
	goto i
dQ:
	if jT == 0 {
		goto at
	}
	sY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if sY != 0 {
		goto i
	}
	goto at
dn:
	s0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2030(m, b+352, s0, s1, l2, l3, b+208, b+20, s2, as, b+176, e, d, j1)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if j2 == -1 {
		goto dR
	}
	BM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = BO
	l6 = j2
	goto ax
do:
	if V == 0 {
		goto ay
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if sZ == 0 {
		goto ay
	}
	goto j
dR:
	if j1 == 0 {
		goto aA
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s3 != 0 {
		goto j
	}
	goto aA
c1:
	kg = 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = bB + kg
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN + kg
	if bB == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	goto H
c3:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	t5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if t5 == -1 {
		goto dS
	}
	kT = 0
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aE = kT
	bp = c3
	bq = 4
	aF = t6
	aQ = kT
	bF = aN
I:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aE
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	lf = c8 + 1
	uk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uk != -1 {
		lT = lf
		lU = c8
		lV = bp
		lW = aF
		goto dT
	}
	lg = aQ + -1
	ul = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(lh) < uint32(aF) {
		goto dU
	}
	c9 = lh
dV:
	um = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = b + 408
	fT = lf
	fU = c8
	fW = 0
	fX = c8
	fY = bp
	fZ = aF
	aR = fT
	li = fU
	fV = fW
	db = fX
	lj = fY
	dc = fZ
dW:
	if dc != c9 {
		goto dX
	}
	lT = aR
	lU = li
	lV = bp + c9 - aF + 1
	lW = c9
dT:
	lX = lT
	lY = lU
	lZ = lV
	l4 = lW
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l4
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Ce
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lY
	Fn2034(m, b+352, cJ, cK, l2, l3, b+208, b+20, fh+4, cQ, b+280, e, d, V)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if l5 == -1 {
		goto dZ
	}
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ch
	uU = *(*int32)(unsafe.Add(a, uint32(b)+364))
	uV = *(*int32)(unsafe.Add(a, uint32(b)+360))
	uW = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn2033(m, b+280)
	a = m.M
	W = uU
	X = l5
	Y = uV
	Z = uW
	goto g
aE:
	kR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kR {
		W = cZ
		X = c0
		Y = c1
		Z = c2
		goto g
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kS
	if kS != 0 {
		W = cZ
		X = c0
		Y = c1
		Z = c2
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	W = cZ
	X = c0
	Y = c1
	Z = c2
	goto g
cX:
	fj = cR
	goto cY
d0:
	fC = kQ
	fD = bC
	goto az
c0:
	A = *(*int32)(unsafe.Add(a, uint32(tB+16+cT<<2)))
	ks = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ks {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ks + 1
d1:
	fo = 1
	bC = kr + fo
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	tD = *(*int32)(unsafe.Add(a, uint32(fh)))
	Fn1891(m, b+240, tD+8, b+220, l3)
	a = m.M
	cU = cT + fo
	kt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch kt + fo {
	case 0:
		goto d2
	case 1:
		goto d3
	default:
	case 3:
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B6
	tI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cZ = tI
	c0 = kt
	c1 = tJ
	c2 = tK
	goto aE
t:
	kO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kO {
		goto aF
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kP
	if kP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	kQ = aK + 1
	t4 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if t4 == -1 {
		fk = kQ
		fl = aK
		fm = bC
		fn = cU
		aK = fk
		kq = fl
		kr = fm
		cT = fn
		goto cZ
	}
	goto d0
d5:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t3 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	fz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	kM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kM {
		bJ = l0
		bK = l1
		bL = l2
		br = b
		bM = fz
		bN = fA
		bO = fB
		goto n
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kN
	if kN != 0 {
		bJ = l0
		bK = l1
		bL = l2
		br = b
		bM = fz
		bN = fA
		bO = fB
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bJ = l0
	bK = l1
	bL = l2
	br = b
	bM = fz
	bN = fA
	bO = fB
	goto n
d6:
	if V == 0 {
		goto t
	}
	goto J
d4:
	Fn1261(m, b+240)
	a = m.M
	if V != 0 {
		goto J
	}
	goto t
d3:
	tL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bD) <= uint32(tM-cV) {
		goto d7
	}
	cW = b + 20
	tN = m.G0
	aL = tN - 16
	m.G0 = aL
	fp = bD + cV
	if uint32(bD) <= uint32(fp) {
		goto d8
	}
	kw = 0
	Fn257(m, kw, kw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2032(m, b+352, cJ, cK, tC, b+208, tE, e, d)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ku == -1 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B3
	tF = *(*int32)(unsafe.Add(a, uint32(b)+356))
	tG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	tH = *(*int32)(unsafe.Add(a, uint32(b)+364))
	cZ = tH
	c0 = ku
	c1 = tG
	c2 = tF
	goto aE
aG:
	if tL == 0 {
		goto d9
	}
	m.Env.Free(m, kv)
	a = m.M
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kL
	if V == 0 {
		goto t
	}
	goto J
aH:
	kA = 72
	r9 = base.I64_extend_i32_u(kq)
	fu = kv
	kB = ft
	fv = kz + ft*kA
	kC = bD * kA
ea:
	base.MemoryCopy(m, b+352, fu, int32(72))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if kD == -1 {
		goto eb
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if fw != kD {
		goto aI
	}
	tW = m.G0
	aM = tW - 16
	m.G0 = aM
	fx = 4
	kE = *(*int32)(unsafe.Add(a, uint32(cS)))
	tX = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	kF = kE << 1
	if uint32(fx) < uint32(kF) {
		goto ec
	}
	fy = fx
ed:
	Fn259(m, aM+fx, kE, tX, fy, 8, 16)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if tY != 1 {
		goto ee
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	t0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Fn257(m, tZ, t0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	if bD == 0 {
		kL = cV
		goto aG
	}
	tV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ft = cV
	kz = tV
	goto aH
ef:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ft = tU
	kz = tT
	goto aH
d8:
	fq = 4
	kx = *(*int32)(unsafe.Add(a, uint32(cW)))
	tO = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ky = kx << 1
	if uint32(fp) < uint32(ky) {
		goto eg
	}
	fr = fp
eh:
	if uint32(fr) < uint32(fq) {
		goto ei
	}
	fs = fr
ej:
	Fn259(m, aL+fq, kx, tO, fs, 8, 72)
	a = m.M
	tP = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if tP != 1 {
		goto ek
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	tR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn257(m, tQ, tR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	fr = ky
	goto eh
ei:
	fs = fq
	goto ej
ek:
	tS = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(cW))) = fs
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = tS
	m.G0 = aL + 16
	goto ef
el:
	kL = kJ
	goto aG
aJ:
	cY = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kH
	kI = b + 280
	base.MemoryCopy(m, kI, b+352, cY)
	base.MemoryCopy(m, fv, kI, cY)
	kJ = kB + 1
	kK = kC + -72
	if kK != 0 {
		fu = fu + cY
		kB = kJ
		fv = fv + cY
		kC = kK
		goto ea
	}
	goto el
eb:
	cX = m.Env.Malloc(m, int32(48))
	a = m.M
	if cX == 0 {
		goto d5
	}
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = r9
	*(*int32)(unsafe.Add(a, uint32(cX))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	kH = 1
	goto aJ
aI:
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	kG = t2 + fw<<4
	*(*int64)(unsafe.Add(a, uint32(kG)+8)) = r9
	*(*int32)(unsafe.Add(a, uint32(kG))) = 2
	kH = fw + 1
	goto aJ
ec:
	fy = kF
	goto ed
ee:
	t1 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(cS))) = fy
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = t1
	m.G0 = aM + 16
	goto aI
aK:
	lR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lR {
		goto aL
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lS
	if lS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	Fn2033(m, b+220)
	a = m.M
	W = lN
	X = lO
	Y = lP
	Z = lQ
	goto g
em:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	bE = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	aD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if !(uint32(aD) < uint32(c4)) {
		kU = 0
		aE = kU
		bp = bE
		bq = 4
		aF = aD
		aQ = kU
		bF = aN
		goto I
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fE = *(*int32)(unsafe.Add(a, uint32(kV+aD<<2+16)))
	kW = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < kW {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = kW + 1
en:
	kX = 1
	c5 = aD + kX
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	bo = m.Env.Malloc(m, int32(16))
	a = m.M
	if bo == 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fE
	kY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bo
	kZ = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = kZ
	if cQ == kY {
		aE = kZ
		bp = bE
		bq = bo
		aF = c5
		aQ = kX
		bF = aN
		goto I
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if t7 == -1 {
		goto eo
	}
	lb = 4
	fR = bE
	lc = bo
	fS = c5
	ld = 1
	le = aN
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fR
	aE = lb
	bp = fR
	bq = lc
	aF = fS
	aQ = ld
	bF = le
	goto I
eo:
	fF = 1
	k0 = c5
	c6 = 20
	aO = 0
	k1 = bo
	fG = fF
eq:
	if aD-c4+fF+aO != 0 {
		goto er
	}
	fO = c4 + c3 - aD + fF
	fP = c4
	fQ = fG
aM:
	uh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ui = *(*int32)(unsafe.Add(a, uint32(b)+356))
	uj = *(*int32)(unsafe.Add(a, uint32(b)+352))
	lb = uj
	fR = fO
	lc = ui
	fS = fP
	ld = fQ
	le = uh
	goto ep
es:
	la = aO + 2
	fO = bE + fI
	fP = la + aD
	fQ = la
	goto aM
et:
	fO = as + c3 + kl
	fP = k8
	fQ = k9
	goto aM
er:
	fH = *(*int32)(unsafe.Add(a, uint32(kV+aD<<2+c6)))
	k2 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < k2 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = k2 + 1
eu:
	fI = aO + 1
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if fI != t8 {
		fN = k1
		goto aN
	}
	c7 = b + 352
	k3 = 4
	t9 = m.G0
	aP = t9 - 16
	m.G0 = aP
	fJ = aO + 2
	if 1 <= uint32(fJ) {
		goto ev
	}
	k4 = 0
	Fn257(m, k4, k4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	k7 = 1
	k8 = k0 + k7
	*(*int32)(unsafe.Add(a, uint32(fN+c6+-16))) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aO + 2
	k9 = fG + k7
	if cQ+-2 == aO {
		goto et
	}
	ug = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ug != -1 {
		goto es
	}
	k0 = k8
	c6 = c6 + 4
	aO = fI
	k1 = fN
	fG = k9
	goto eq
ew:
	uf = *(*int32)(unsafe.Add(a, uint32(b)+356))
	fN = uf
	goto aN
ev:
	fK = 4
	k5 = *(*int32)(unsafe.Add(a, uint32(c7)))
	ua = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	k6 = k5 << 1
	if uint32(fJ) < uint32(k6) {
		goto ex
	}
	fL = fJ
ey:
	if uint32(fL) < uint32(fK) {
		goto ez
	}
	fM = fL
eA:
	Fn259(m, aP+fK, k5, ua, fM, k3, k3)
	a = m.M
	ub = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if ub != 1 {
		goto eB
	}
	uc = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ud = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Fn257(m, uc, ud)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	fL = k6
	goto ey
ez:
	fM = fK
	goto eA
eB:
	ue = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fM
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = ue
	m.G0 = aP + 16
	goto ew
dU:
	c9 = aF
	goto dV
dX:
	f0 = *(*int32)(unsafe.Add(a, uint32(ul+16+dc<<2)))
	lk = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < lk {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = lk + 1
eC:
	if aQ == 0 {
		goto eD
	}
	f1 = 1
	bG = lj + f1
	bH = dc + f1
	I = *(*int32)(unsafe.Add(a, uint32(bq+fV<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = I
	ll = fV + f1
	if uint32(ll) < uint32(aE) {
		goto eE
	}
	lm = aE
eF:
	f2 = ll - lm
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lg
	ln = f2 + lg
	if uint32(ln) < uint32(aE) {
		goto eG
	}
	lo = aE
eH:
	*(*int32)(unsafe.Add(a, uint32(bq+(ln-lo)<<2))) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aQ
	un = *(*int32)(unsafe.Add(a, uint32(fh)))
	Fn1891(m, b+240, un+8, b+236, l3)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch lp + 1 {
	case 0:
		goto eI
	case 1:
		goto eJ
	default:
	case 3:
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Cc
	uu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	uv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	uw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lN = uu
	lO = lp
	lP = uv
	lQ = uw
	goto aK
u:
	lK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lK {
		goto aO
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lL
	if lL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	lM = aR + 1
	uT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uT != -1 {
		lX = lM
		lY = db
		lZ = bG
		l4 = bH
		goto dY
	}
	fT = lM
	fU = db
	fW = f2
	fX = aR
	fY = bG
	fZ = bH
	aR = fT
	li = fU
	fV = fW
	db = fX
	lj = fY
	dc = fZ
	goto dW
eL:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uP == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+208))
	lI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lI {
		goto aP
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lJ
	if lJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aP:
	Fn2033(m, b+220)
	a = m.M
	bJ = l0
	bK = l1
	bL = l2
	br = b
	bM = uQ
	bN = uR
	bO = uS
	goto n
eM:
	if V == 0 {
		goto u
	}
	goto K
eK:
	Fn1261(m, b+240)
	a = m.M
	if V != 0 {
		goto K
	}
	goto u
eJ:
	ux = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	uy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bI) <= uint32(uy-dd) {
		goto eN
	}
	de = b + 20
	uz = m.G0
	aS = uz - 16
	m.G0 = aS
	f3 = bI + dd
	if uint32(bI) <= uint32(f3) {
		goto eO
	}
	ls = 0
	Fn257(m, ls, ls)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	uq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2032(m, b+352, cJ, cK, um, b+208, uq, e, d)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if lq == -1 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B9
	ur = *(*int32)(unsafe.Add(a, uint32(b)+356))
	us = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ut = *(*int32)(unsafe.Add(a, uint32(b)+364))
	lN = ut
	lO = lq
	lP = us
	lQ = ur
	goto aK
eD:
	uo = m.G1
	up = m.G1
	Fn296(m, up+76355, 43, uo+493584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	lm = 0
	goto eF
eG:
	lo = 0
	goto eH
aQ:
	if ux == 0 {
		goto eP
	}
	m.Env.Free(m, lr)
	a = m.M
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lH
	if V == 0 {
		goto u
	}
	goto K
aR:
	lw = 72
	sa = base.I64_extend_i32_u(db)
	f8 = lr
	lx = f7
	f9 = lv + f7*lw
	ly = bI * lw
eQ:
	base.MemoryCopy(m, b+352, f8, int32(72))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if lz == -1 {
		goto eR
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ga != lz {
		goto aS
	}
	uI = m.G0
	aT = uI - 16
	m.G0 = aT
	gb = 4
	lA = *(*int32)(unsafe.Add(a, uint32(da)))
	uJ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	lB = lA << 1
	if uint32(gb) < uint32(lB) {
		goto eS
	}
	gc = gb
eT:
	Fn259(m, aT+gb, lA, uJ, gc, 8, 16)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if uK != 1 {
		goto eU
	}
	uL = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	uM = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn257(m, uL, uM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	if bI == 0 {
		lH = dd
		goto aQ
	}
	uH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f7 = dd
	lv = uH
	goto aR
eV:
	uF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f7 = uG
	lv = uF
	goto aR
eO:
	f4 = 4
	lt = *(*int32)(unsafe.Add(a, uint32(de)))
	uA = *(*int32)(unsafe.Add(a, uint32(de)+4))
	lu = lt << 1
	if uint32(f3) < uint32(lu) {
		goto eW
	}
	f5 = f3
eX:
	if uint32(f5) < uint32(f4) {
		goto eY
	}
	f6 = f5
eZ:
	Fn259(m, aS+f4, lt, uA, f6, 8, 72)
	a = m.M
	uB = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if uB != 1 {
		goto e0
	}
	uC = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	uD = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn257(m, uC, uD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	f5 = lu
	goto eX
eY:
	f6 = f4
	goto eZ
e0:
	uE = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(de))) = f6
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = uE
	m.G0 = aS + 16
	goto eV
e1:
	lH = lF
	goto aQ
aT:
	dg = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lD
	lE = b + 280
	base.MemoryCopy(m, lE, b+352, dg)
	base.MemoryCopy(m, f9, lE, dg)
	lF = lx + 1
	lG = ly + -72
	if lG != 0 {
		f8 = f8 + dg
		lx = lF
		f9 = f9 + dg
		ly = lG
		goto eQ
	}
	goto e1
eR:
	df = m.Env.Malloc(m, int32(48))
	a = m.M
	if df == 0 {
		goto eL
	}
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = sa
	*(*int32)(unsafe.Add(a, uint32(df))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	lD = 1
	goto aT
aS:
	uO = *(*int32)(unsafe.Add(a, uint32(b)+412))
	lC = uO + ga<<4
	*(*int64)(unsafe.Add(a, uint32(lC)+8)) = sa
	*(*int32)(unsafe.Add(a, uint32(lC))) = 2
	lD = ga + 1
	goto aT
eS:
	gc = lB
	goto eT
eU:
	uN = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(da))) = gc
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = uN
	m.G0 = aT + 16
	goto aS
dZ:
	Fn2033(m, b+280)
	a = m.M
	goto j
cU:
	ma = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ma {
		goto G
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mb
	if mb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	goto G
cR:
	dk = ge
	dl = gf
	dm = gg
	J = g
	dn = gh
	do = -1
	dp = gi
	dq = gj
	goto r
cL:
	ml = mi
	goto cM
cN:
	mm = 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = bP + mm
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dr + mm
	if bP == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = bP
	if bP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	goto F
cP:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	vN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if vN == -1 {
		goto e2
	}
	m5 = 0
	vO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aZ = m5
	aI = m5
	bU = dE
	bV = vO
	bu = 4
	bW = aX
L:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nx = dJ + 1
	v4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if v4 != -1 {
		of = nx
		og = dJ
		oh = bU
		oi = bV
		goto e3
	}
	ny = aZ + -1
	v5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dK = b + 408
	gS = nx
	gT = dJ
	gV = 0
	gW = dJ
	gX = bU
	gY = bV
	a0 = gS
	nB = gT
	gU = gV
	dL = gW
	nC = gX
	bX = gY
e4:
	bv = nC + 1
	nD = *(*int32)(unsafe.Add(a, uint32(nz)+8))
	if uint32(nA) < uint32(nD) {
		goto e5
	}
	nE = nD
e6:
	if uint32(bX) < uint32(nE) {
		goto e7
	}
	of = a0
	og = nB
	oh = bv
	oi = bX
e3:
	oj = of
	ok = og
	ol = oh
	om = oi
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ol
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = om
	CD = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = CE
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ok
	Fn2034(m, b+352, cH, cI, l2, l3, b+208, b+20, gl+4, du, b+280, e, d, U)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if on == -1 {
		goto e9
	}
	CF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = CH
	wE = *(*int32)(unsafe.Add(a, uint32(b)+364))
	wF = *(*int32)(unsafe.Add(a, uint32(b)+360))
	wG = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn2033(m, b+280)
	a = m.M
	aa = wE
	ab = on
	ac = wF
	ad = wG
	goto h
aU:
	m3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < m3 {
		aa = dA
		ab = dB
		ac = dC
		ad = dD
		goto h
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = m4
	if m4 != 0 {
		aa = dA
		ab = dB
		ac = dC
		ad = dD
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aa = dA
	ab = dB
	ac = dC
	ad = dD
	goto h
fa:
	gE = m2
	gF = bs
	gG = bR
	goto as
cK:
	vk = *(*int32)(unsafe.Add(a, uint32(mx)+12))
	C = *(*int32)(unsafe.Add(a, uint32(vk+bQ<<2)))
	mD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mD {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = mD + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C
	vl = *(*int32)(unsafe.Add(a, uint32(gl)))
	Fn1891(m, b+240, vl+8, b+220, l3)
	a = m.M
	mE = 1
	bR = bQ + mE
	mF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch mF + mE {
	case 0:
		goto fc
	case 1:
		goto fd
	default:
	case 3:
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Cw
	vq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vs = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dA = vq
	dB = mF
	dC = vr
	dD = vs
	goto aU
cI:
	mC = my
	goto cJ
v:
	m0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < m0 {
		goto aV
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = m1
	if m1 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aV:
	m2 = aU + 1
	vM = *(*int32)(unsafe.Add(a, uint32(mw)))
	if vM == -1 {
		gm = m2
		gn = aU
		gp = bs
		gq = bR
		aU = gm
		mz = gn
		mA = gp
		bQ = gq
		goto cH
	}
	goto fa
ff:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if vL == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	gB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+212))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+208))
	mY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mY {
		b0 = l0
		b1 = l1
		b2 = l2
		bw = b
		b3 = gB
		b4 = gC
		b5 = gD
		goto m
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mZ
	if mZ != 0 {
		b0 = l0
		b1 = l1
		b2 = l2
		bw = b
		b3 = gB
		b4 = gC
		b5 = gD
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	b0 = l0
	b1 = l1
	b2 = l2
	bw = b
	b3 = gB
	b4 = gC
	b5 = gD
	goto m
fg:
	if U == 0 {
		goto v
	}
	goto M
fe:
	Fn1261(m, b+240)
	a = m.M
	if U != 0 {
		goto M
	}
	goto v
fd:
	vt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bS) <= uint32(vu-dw) {
		goto fh
	}
	dx = b + 20
	vv = m.G0
	aV = vv - 16
	m.G0 = aV
	gr = bS + dw
	if uint32(bS) <= uint32(gr) {
		goto fi
	}
	mI = 0
	Fn257(m, mI, mI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2032(m, b+352, cH, cI, vj, b+208, vm, e, d)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if mG == -1 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ct
	vn = *(*int32)(unsafe.Add(a, uint32(b)+356))
	vo = *(*int32)(unsafe.Add(a, uint32(b)+360))
	vp = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dA = vp
	dB = mG
	dC = vo
	dD = vn
	goto aU
aW:
	if vt == 0 {
		goto fj
	}
	m.Env.Free(m, mH)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mX
	if U == 0 {
		goto v
	}
	goto M
aX:
	mM = 72
	sb = base.I64_extend_i32_u(mz)
	gw = mH
	mN = gv
	gx = mL + gv*mM
	mO = bS * mM
fk:
	base.MemoryCopy(m, b+352, gw, int32(72))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if mP == -1 {
		goto fl
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if gy != mP {
		goto aY
	}
	vE = m.G0
	aW = vE - 16
	m.G0 = aW
	gz = 4
	mQ = *(*int32)(unsafe.Add(a, uint32(dv)))
	vF = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	mR = mQ << 1
	if uint32(gz) < uint32(mR) {
		goto fm
	}
	gA = gz
fn:
	Fn259(m, aW+gz, mQ, vF, gA, 8, 16)
	a = m.M
	vG = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if vG != 1 {
		goto fo
	}
	vH = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	vI = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn257(m, vH, vI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	if bS == 0 {
		mX = dw
		goto aW
	}
	vD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gv = dw
	mL = vD
	goto aX
fp:
	vB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	vC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gv = vC
	mL = vB
	goto aX
fi:
	gs = 4
	mJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	vw = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	mK = mJ << 1
	if uint32(gr) < uint32(mK) {
		goto fq
	}
	gt = gr
fr:
	if uint32(gt) < uint32(gs) {
		goto fs
	}
	gu = gt
ft:
	Fn259(m, aV+gs, mJ, vw, gu, 8, 72)
	a = m.M
	vx = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if vx != 1 {
		goto fu
	}
	vy = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	vz = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn257(m, vy, vz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	gt = mK
	goto fr
fs:
	gu = gs
	goto ft
fu:
	vA = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(dx))) = gu
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = vA
	m.G0 = aV + 16
	goto fp
fv:
	mX = mV
	goto aW
aZ:
	dz = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mT
	mU = b + 280
	base.MemoryCopy(m, mU, b+352, dz)
	base.MemoryCopy(m, gx, mU, dz)
	mV = mN + 1
	mW = mO + -72
	if mW != 0 {
		gw = gw + dz
		mN = mV
		gx = gx + dz
		mO = mW
		goto fk
	}
	goto fv
fl:
	dy = m.Env.Malloc(m, int32(48))
	a = m.M
	if dy == 0 {
		goto ff
	}
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = sb
	*(*int32)(unsafe.Add(a, uint32(dy))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	mT = 1
	goto aZ
aY:
	vK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	mS = vK + gy<<4
	*(*int64)(unsafe.Add(a, uint32(mS)+8)) = sb
	*(*int32)(unsafe.Add(a, uint32(mS))) = 2
	mT = gy + 1
	goto aZ
fm:
	gA = mR
	goto fn
fo:
	vJ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(dv))) = gA
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = vJ
	m.G0 = aW + 16
	goto aY
a0:
	od = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < od {
		goto a1
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = oe
	if oe != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a1:
	Fn2033(m, b+220)
	a = m.M
	aa = n9
	ab = oa
	ac = ob
	ad = oc
	goto h
fw:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	bT = dE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bT
	aG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	m6 = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if uint32(dF) < uint32(m6) {
		goto fx
	}
	m7 = m6
fy:
	if !(uint32(aG) < uint32(m7)) {
		m8 = 0
		aZ = m8
		aI = m8
		bU = bT
		bV = aG
		bu = 4
		bW = aX
		goto L
	}
	vP = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(vP+aG<<2)))
	m9 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < m9 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = m9 + 1
fz:
	na = 1
	gI = aG + na
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gI
	bt = m.Env.Malloc(m, int32(16))
	a = m.M
	if bt == 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gH
	nb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = nb
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bt
	nc = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = nc
	if du != nb {
		goto fA
	}
	aZ = na
	aI = nc
	bU = bT
	bV = gI
	bu = bt
	bW = aX
	goto L
fx:
	m7 = dF
	goto fy
fA:
	vQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if vQ == -1 {
		goto fB
	}
	nt = 1
	nu = 4
	gQ = bT
	gR = gI
	nv = bt
	nw = aX
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gQ
	aZ = nt
	aI = nu
	bU = gQ
	bV = gR
	bu = nv
	bW = nw
	goto L
fB:
	dH = 4
	aH = 0
	nd = bT
	ne = bt
fD:
	gJ = aH + 1
	nf = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if uint32(dF) < uint32(nf) {
		goto fE
	}
	ng = nf
fF:
	if uint32(ng) <= uint32(gJ+aG) {
		goto fG
	}
	vR = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(vR+aG<<2+dH)))
	nh = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < nh {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = nh + 1
fH:
	vS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if gJ != vS {
		gP = ne
		goto a2
	}
	dI = b + 352
	ni = 4
	vT = m.G0
	aY = vT - 16
	m.G0 = aY
	gL = aH + 2
	if 1 <= uint32(gL) {
		goto fI
	}
	nj = 0
	Fn257(m, nj, nj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	nt = nq
	nu = v3
	gQ = nr
	gR = ns
	nv = v2
	nw = v1
	goto fC
fG:
	np = aH + 1
	nq = np
	nr = dE + aH + 2
	ns = np + aG
	goto a3
a4:
	no = aH + 2
	nq = no
	nr = nn
	ns = no + aG
	goto a3
fJ:
	nn = ar + dE + mr
	goto a4
fE:
	ng = dF
	goto fF
a2:
	*(*int32)(unsafe.Add(a, uint32(gP+dH))) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aH + 2
	if du+-2 == aH {
		goto fJ
	}
	nm = nd + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if v0 != -1 {
		nn = nm
		goto a4
	}
	dH = dH + 4
	aH = gJ
	nd = nm
	ne = gP
	goto fD
fK:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	gP = vZ
	goto a2
fI:
	gM = 4
	nk = *(*int32)(unsafe.Add(a, uint32(dI)))
	vU = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	nl = nk << 1
	if uint32(gL) < uint32(nl) {
		goto fL
	}
	gN = gL
fM:
	if uint32(gN) < uint32(gM) {
		goto fN
	}
	gO = gN
fO:
	Fn259(m, aY+gM, nk, vU, gO, ni, ni)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if vV != 1 {
		goto fP
	}
	vW = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	vX = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn257(m, vW, vX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	gN = nl
	goto fM
fN:
	gO = gM
	goto fO
fP:
	vY = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(dI))) = gO
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = vY
	m.G0 = aY + 16
	goto fK
e7:
	v6 = *(*int32)(unsafe.Add(a, uint32(nz)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(v6+bX<<2)))
	nF = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < nF {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = nF + 1
fQ:
	if aZ == 0 {
		goto fR
	}
	nG = 1
	bY = bX + nG
	K = *(*int32)(unsafe.Add(a, uint32(bu+gU<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = K
	nH = gU + nG
	if uint32(nH) < uint32(aI) {
		goto fS
	}
	nI = aI
fT:
	g0 = nH - nI
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ny
	nJ = g0 + ny
	if uint32(nJ) < uint32(aI) {
		goto fU
	}
	nK = aI
fV:
	*(*int32)(unsafe.Add(a, uint32(bu+(nJ-nK)<<2))) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aZ
	v7 = *(*int32)(unsafe.Add(a, uint32(gl)))
	Fn1891(m, b+240, v7+8, b+236, l3)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch nL + 1 {
	case 0:
		goto fW
	case 1:
		goto fX
	default:
	case 3:
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bY
	CA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = CC
	we = *(*int32)(unsafe.Add(a, uint32(b)+252))
	wf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	wg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	n9 = we
	oa = nL
	ob = wf
	oc = wg
	goto a0
e5:
	nE = nA
	goto e6
w:
	n6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < n6 {
		goto a5
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = n7
	if n7 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a5:
	n8 = a0 + 1
	wD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if wD != -1 {
		oj = n8
		ok = dL
		ol = bv
		om = bY
		goto e8
	}
	gS = n8
	gT = dL
	gV = g0
	gW = a0
	gX = bv
	gY = bY
	a0 = gS
	nB = gT
	gU = gV
	dL = gW
	nC = gX
	bX = gY
	goto e4
fZ:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	wz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if wz == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bY
	wA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	wB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	wC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	n4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < n4 {
		goto a6
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = n5
	if n5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a6:
	Fn2033(m, b+220)
	a = m.M
	b0 = l0
	b1 = l1
	b2 = l2
	bw = b
	b3 = wA
	b4 = wB
	b5 = wC
	goto m
f0:
	if U == 0 {
		goto w
	}
	goto N
fY:
	Fn1261(m, b+240)
	a = m.M
	if U != 0 {
		goto N
	}
	goto w
fX:
	wh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bZ) <= uint32(wi-dM) {
		goto f1
	}
	dN = b + 20
	wj = m.G0
	a1 = wj - 16
	m.G0 = a1
	g1 = bZ + dM
	if uint32(bZ) <= uint32(g1) {
		goto f2
	}
	nO = 0
	Fn257(m, nO, nO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	wa = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2032(m, b+352, cH, cI, v5, b+208, wa, e, d)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if nM == -1 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bY
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Cz
	wb = *(*int32)(unsafe.Add(a, uint32(b)+356))
	wc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	wd = *(*int32)(unsafe.Add(a, uint32(b)+364))
	n9 = wd
	oa = nM
	ob = wc
	oc = wb
	goto a0
fR:
	v8 = m.G1
	v9 = m.G1
	Fn296(m, v9+76355, 43, v8+493584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	nI = 0
	goto fT
fU:
	nK = 0
	goto fV
a7:
	if wh == 0 {
		goto f3
	}
	m.Env.Free(m, nN)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n3
	if U == 0 {
		goto w
	}
	goto N
a8:
	nS = 72
	sc = base.I64_extend_i32_u(dL)
	g6 = nN
	nT = g5
	g7 = nR + g5*nS
	nU = bZ * nS
f4:
	base.MemoryCopy(m, b+352, g6, int32(72))
	nV = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if nV == -1 {
		goto f5
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if g8 != nV {
		goto a9
	}
	ws = m.G0
	a2 = ws - 16
	m.G0 = a2
	g9 = 4
	nW = *(*int32)(unsafe.Add(a, uint32(dK)))
	wt = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	nX = nW << 1
	if uint32(g9) < uint32(nX) {
		goto f6
	}
	ha = g9
f7:
	Fn259(m, a2+g9, nW, wt, ha, 8, 16)
	a = m.M
	wu = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if wu != 1 {
		goto f8
	}
	wv = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	ww = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn257(m, wv, ww)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	if bZ == 0 {
		n3 = dM
		goto a7
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g5 = dM
	nR = wr
	goto a8
f9:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	wq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g5 = wq
	nR = wp
	goto a8
f2:
	g2 = 4
	nP = *(*int32)(unsafe.Add(a, uint32(dN)))
	wk = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	nQ = nP << 1
	if uint32(g1) < uint32(nQ) {
		goto ga
	}
	g3 = g1
gb:
	if uint32(g3) < uint32(g2) {
		goto gc
	}
	g4 = g3
gd:
	Fn259(m, a1+g2, nP, wk, g4, 8, 72)
	a = m.M
	wl = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if wl != 1 {
		goto ge
	}
	wm = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	wn = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, wm, wn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	g3 = nQ
	goto gb
gc:
	g4 = g2
	goto gd
ge:
	wo = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(dN))) = g4
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = wo
	m.G0 = a1 + 16
	goto f9
gf:
	n3 = n1
	goto a7
ba:
	dP = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nZ
	n0 = b + 280
	base.MemoryCopy(m, n0, b+352, dP)
	base.MemoryCopy(m, g7, n0, dP)
	n1 = nT + 1
	n2 = nU + -72
	if n2 != 0 {
		g6 = g6 + dP
		nT = n1
		g7 = g7 + dP
		nU = n2
		goto f4
	}
	goto gf
f5:
	dO = m.Env.Malloc(m, int32(48))
	a = m.M
	if dO == 0 {
		goto fZ
	}
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = sc
	*(*int32)(unsafe.Add(a, uint32(dO))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	nZ = 1
	goto ba
a9:
	wy = *(*int32)(unsafe.Add(a, uint32(b)+412))
	nY = wy + g8<<4
	*(*int64)(unsafe.Add(a, uint32(nY)+8)) = sc
	*(*int32)(unsafe.Add(a, uint32(nY))) = 2
	nZ = g8 + 1
	goto ba
f6:
	ha = nX
	goto f7
f8:
	wx = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(dK))) = ha
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = wx
	m.G0 = a2 + 16
	goto a9
e9:
	Fn2033(m, b+280)
	a = m.M
	goto i
ck:
	os = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < os {
		goto B
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ot
	if ot != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	goto B
cF:
	dT = hc
	dU = hd
	dV = he
	L = h
	dW = hf
	dX = -1
	dY = hg
	dZ = hh
	goto C
gg:
	if b6 == 0 {
		goto f
	}
	oA = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < oA {
		goto bb
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = oB
	if oB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bb:
	d0 = m.Env.Malloc(m, int32(5))
	a = m.M
	if d0 == 0 {
		goto gh
	}
	oC = m.G1
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(oC)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(d0)+4)) = uint8(w3)
	w4 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d0))) = w4
	hj = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = m.Env.Malloc(m, int32(72))
	a = m.M
	if D == 0 {
		goto gi
	}
	oD = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < oD {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = oD + 1
gj:
	oE = -1
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = oE
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = au
	*(*int64)(unsafe.Add(a, uint32(D)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = d0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(D))) = oE
	oF = 1
	af = oF
	ag = 0
	ah = D
	ai = oF
	goto e
ap:
	m.G0 = o + 80
	goto gg
cE:
	w2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b6 = w2
	goto ap
gi:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	xE = *(*int32)(unsafe.Add(a, uint32(hD)))
	if xE != -1 {
		goto bc
	}
	xF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xF + 1
	xG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xH = m.G0
	q = xH - 80
	m.G0 = q
	Fn297(m, q+8, xG)
	a = m.M
	xI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch xI {
	case 0:
		goto gk
	default:
	case 2:
		hF = 0
		goto bd
	}
	C5 = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+72)) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+64)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = C8
	hE = m.G1
	Fn223(m, hE+206377, 40, q+48, hE+525636, hE+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	o9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < o9 {
		af = d6
		ag = d7
		ah = d8
		ai = d9
		goto e
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pa
	if pa != 0 {
		af = d6
		ag = d7
		ah = d8
		ai = d9
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	af = d6
	ag = d7
	ah = d8
	ai = d9
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	goto f
gl:
	o8 = o7
	goto bf
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	xc = *(*int32)(unsafe.Add(a, uint32(hk)))
	Fn1891(m, b+240, xc+8, b+220, l3)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch oK + 1 {
	case 0:
		goto gn
	case 1:
		goto gp
	default:
	case 3:
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C4
	xh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	xi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	xj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	d6 = xh
	d7 = oK
	d8 = xi
	d9 = xj
	goto be
gr:
	if E != 0 {
		goto gm
	}
	o8 = a3
	goto bf
an:
	m.G0 = p + 80
	goto gr
cD:
	xb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	E = xb
	goto an
x:
	o5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < o5 {
		goto bg
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = o6
	if o6 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bg:
	o7 = a3 + 1
	xD = *(*int32)(unsafe.Add(a, uint32(oG)))
	if xD == -1 {
		hm = o7
		hn = b7
		ho = a3
		a3 = hm
		oI = hn
		oJ = ho
		goto cC
	}
	goto gl
gs:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	xC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if xC == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	hA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	o3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < o3 {
		cd = hA
		ce = hB
		cf = hC
		goto l
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = o4
	if o4 != 0 {
		cd = hA
		ce = hB
		cf = hC
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	cd = hA
	ce = hB
	cf = hC
	goto l
gt:
	if T == 0 {
		goto x
	}
	goto O
gq:
	Fn1261(m, b+240)
	a = m.M
	if T != 0 {
		goto O
	}
	goto x
gp:
	xk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	xl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(b8) <= uint32(xl-d2) {
		goto gu
	}
	d3 = b + 20
	xm = m.G0
	a4 = xm - 16
	m.G0 = a4
	hq = b8 + d2
	if uint32(b8) <= uint32(hq) {
		goto gv
	}
	oN = 0
	Fn257(m, oN, oN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	xd = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2032(m, b+352, cB, cC, w6, b+208, xd, e, d)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if oL == -1 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C1
	xe = *(*int32)(unsafe.Add(a, uint32(b)+356))
	xf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	xg = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d6 = xg
	d7 = oL
	d8 = xf
	d9 = xe
	goto be
bh:
	if xk == 0 {
		goto gw
	}
	m.Env.Free(m, oM)
	a = m.M
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o2
	if T == 0 {
		goto x
	}
	goto O
bi:
	oR = 72
	sd = base.I64_extend_i32_u(oJ)
	hv = oM
	oS = hu
	hw = oQ + hu*oR
	oT = b8 * oR
gx:
	base.MemoryCopy(m, b+352, hv, int32(72))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if oU == -1 {
		goto gy
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if hx != oU {
		goto bj
	}
	xv = m.G0
	a5 = xv - 16
	m.G0 = a5
	hy = 4
	oV = *(*int32)(unsafe.Add(a, uint32(d1)))
	xw = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	oW = oV << 1
	if uint32(hy) < uint32(oW) {
		goto gz
	}
	hz = hy
gA:
	Fn259(m, a5+hy, oV, xw, hz, 8, 16)
	a = m.M
	xx = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if xx != 1 {
		goto gB
	}
	xy = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	xz = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn257(m, xy, xz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	if b8 == 0 {
		o2 = d2
		goto bh
	}
	xu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hu = d2
	oQ = xu
	goto bi
gC:
	xs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	xt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hu = xt
	oQ = xs
	goto bi
gv:
	hr = 4
	oO = *(*int32)(unsafe.Add(a, uint32(d3)))
	xn = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	oP = oO << 1
	if uint32(hq) < uint32(oP) {
		goto gD
	}
	hs = hq
gE:
	if uint32(hs) < uint32(hr) {
		goto gF
	}
	ht = hs
gG:
	Fn259(m, a4+hr, oO, xn, ht, 8, 72)
	a = m.M
	xo = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if xo != 1 {
		goto gH
	}
	xp = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	xq = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, xp, xq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	hs = oP
	goto gE
gF:
	ht = hr
	goto gG
gH:
	xr = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ht
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = xr
	m.G0 = a4 + 16
	goto gC
gI:
	o2 = o0
	goto bh
bk:
	d5 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = oY
	oZ = b + 280
	base.MemoryCopy(m, oZ, b+352, d5)
	base.MemoryCopy(m, hw, oZ, d5)
	o0 = oS + 1
	o1 = oT + -72
	if o1 != 0 {
		hv = hv + d5
		oS = o0
		hw = hw + d5
		oT = o1
		goto gx
	}
	goto gI
gy:
	d4 = m.Env.Malloc(m, int32(48))
	a = m.M
	if d4 == 0 {
		goto gs
	}
	*(*int64)(unsafe.Add(a, uint32(d4)+8)) = sd
	*(*int32)(unsafe.Add(a, uint32(d4))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	oY = 1
	goto bk
bj:
	xB = *(*int32)(unsafe.Add(a, uint32(b)+412))
	oX = xB + hx<<4
	*(*int64)(unsafe.Add(a, uint32(oX)+8)) = sd
	*(*int32)(unsafe.Add(a, uint32(oX))) = 2
	oY = hx + 1
	goto bk
gz:
	hz = oW
	goto gA
gB:
	xA = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(d1))) = hz
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = xA
	m.G0 = a5 + 16
	goto bj
P:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a8
	ec = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pn = ec + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pn
	x1 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if x1 == -1 {
		goto gJ
	}
	p1 = ec
gK:
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Do
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p1
	Fn2034(m, b+352, cB, cC, l2, l3, b+208, b+20, hk+4, hl, b+280, e, d, T)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if p2 == -1 {
		goto gL
	}
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Dr
	yF = *(*int32)(unsafe.Add(a, uint32(b)+364))
	yG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	yH = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn2033(m, b+280)
	a = m.M
	af = yF
	ag = p2
	ah = yG
	ai = yH
	goto e
bc:
	pm = 0
	ae = pm
	eb = hD
	ca = 4
	a8 = pm
	goto P
gM:
	if hF == 0 {
		goto bc
	}
	b9 = m.Env.Malloc(m, int32(16))
	a = m.M
	if b9 == 0 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hF
	pb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = pb
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b9
	pc = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = pc
	if hl+-1 == 0 {
		ae = pb
		eb = hD
		ca = b9
		a8 = pc
		goto P
	}
	hG = 4
	a6 = 2
	pd = b9
gO:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+152))
	xK = *(*int32)(unsafe.Add(a, uint32(pe)))
	if xK != -1 {
		goto bl
	}
	xL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xL + 1
	xM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xN = m.G0
	r = xN - 80
	m.G0 = r
	Fn297(m, r+8, xM)
	a = m.M
	xO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	switch xO {
	case 0:
		goto gP
	default:
	case 2:
		hI = 0
		goto bm
	}
	C9 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+72)) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+64)) = Da
	Db = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = Dc
	hH = m.G1
	Fn223(m, hH+206377, 40, r+48, hH+525636, hH+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.G0 = q + 80
	goto gM
gk:
	xJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hF = xJ
	goto bd
gN:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ae = pk
	eb = pl
	ca = xZ
	a8 = x0
	goto P
bl:
	pk = a6 + -1
	pl = pe
	goto bn
gQ:
	xY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	pk = a6
	pl = xY
	goto bn
gR:
	if hI == 0 {
		goto bl
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if a6+-1 != xQ {
		hN = pd
		goto bo
	}
	ea = b + 352
	pf = 4
	xR = m.G0
	a7 = xR - 16
	m.G0 = a7
	hJ = a6 + 0
	if 1 <= uint32(hJ) {
		goto gS
	}
	pg = 0
	Fn257(m, pg, pg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.G0 = r + 80
	goto gR
gP:
	xP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hI = xP
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(hN+hG))) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = a6
	pj = a6 + 1
	if au-bn != pj {
		hG = hG + 4
		a6 = pj
		pd = hN
		goto gO
	}
	goto gQ
gT:
	xX = *(*int32)(unsafe.Add(a, uint32(b)+356))
	hN = xX
	goto bo
gS:
	hK = 4
	ph = *(*int32)(unsafe.Add(a, uint32(ea)))
	xS = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	pi = ph << 1
	if uint32(hJ) < uint32(pi) {
		goto gU
	}
	hL = hJ
gV:
	if uint32(hL) < uint32(hK) {
		goto gW
	}
	hM = hL
gX:
	Fn259(m, a7+hK, ph, xS, hM, pf, pf)
	a = m.M
	xT = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if xT != 1 {
		goto gY
	}
	xU = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	xV = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, xU, xV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	hL = pi
	goto gV
gW:
	hM = hK
	goto gX
gY:
	xW = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(ea))) = hM
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = xW
	m.G0 = a7 + 16
	goto gT
gJ:
	x2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ed = b + 408
	hO = pn
	hP = x3
	hQ = ec
	hR = 0
	hS = ec
	a9 = hO
	po = hP
	ee = hQ
	ef = hR
	pp = hS
gZ:
	cb = po + 1
	x5 = m.G0
	s = x5 - 80
	m.G0 = s
	Fn297(m, s+8, x4)
	a = m.M
	x6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	switch x6 {
	case 0:
		goto g0
	default:
	case 2:
		hU = 0
		goto bp
	}
	Dd = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+72)) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+64)) = De
	Df = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = Dg
	hT = m.G1
	Fn223(m, hT+206377, 40, s+48, hT+525636, hT+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pY
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pZ
	p1 = p0
	goto gK
g1:
	pW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pW {
		goto br
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pX
	if pX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
br:
	Fn2033(m, b+220)
	a = m.M
	af = pS
	ag = pT
	ah = pU
	ai = pV
	goto e
g2:
	if ae == 0 {
		goto g3
	}
	N = *(*int32)(unsafe.Add(a, uint32(ca+ef<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = N
	pq = ef + 1
	if uint32(pq) < uint32(a8) {
		goto g4
	}
	pr = a8
g5:
	bx = pq - pr
	ps = bx + (ae + -1)
	if uint32(ps) < uint32(a8) {
		goto g6
	}
	pt = a8
g7:
	*(*int32)(unsafe.Add(a, uint32(ca+(ps-pt)<<2))) = hU
	x8 = *(*int32)(unsafe.Add(a, uint32(hk)))
	Fn1891(m, b+240, x8+8, b+236, l3)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch pu + 1 {
	case 0:
		goto g8
	case 1:
		goto g9
	default:
	case 3:
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Dm
	yf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	yg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pS = yf
	pT = pu
	pU = yg
	pV = yh
hb:
	goto g1
hc:
	if hU != 0 {
		goto g2
	}
	pY = a9
	pZ = ef
	p0 = pp
	goto bq
bp:
	m.G0 = s + 80
	goto hc
g0:
	x7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hU = x7
	goto bp
y:
	pP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pP {
		goto bs
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pQ
	if pQ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bs:
	pR = a9 + 1
	yE = *(*int32)(unsafe.Add(a, uint32(eb)))
	if yE == -1 {
		hO = pR
		hP = cb
		hQ = a9
		hR = bx
		hS = ee
		a9 = hO
		po = hP
		ee = hQ
		ef = hR
		pp = hS
		goto gZ
	}
	pY = pR
	pZ = bx
	p0 = ee
	goto bq
hd:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	yA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if yA == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	yB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	yC = *(*int32)(unsafe.Add(a, uint32(b)+212))
	yD = *(*int32)(unsafe.Add(a, uint32(b)+208))
	pN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pN {
		goto bt
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pO
	if pO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bt:
	Fn2033(m, b+220)
	a = m.M
	cd = yB
	ce = yC
	cf = yD
	goto l
he:
	if T == 0 {
		goto y
	}
	goto Q
ha:
	Fn1261(m, b+240)
	a = m.M
	if T != 0 {
		goto Q
	}
	goto y
g9:
	yi = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+252))
	yj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(cc) <= uint32(yj-eg) {
		goto hf
	}
	eh = b + 20
	yk = m.G0
	ba = yk - 16
	m.G0 = ba
	hV = cc + eg
	if uint32(cc) <= uint32(hV) {
		goto hg
	}
	px = 0
	Fn257(m, px, px)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	yb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2032(m, b+352, cB, cC, x2, b+208, yb, e, d)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if pv == -1 {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Dj
	yc = *(*int32)(unsafe.Add(a, uint32(b)+356))
	yd = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ye = *(*int32)(unsafe.Add(a, uint32(b)+364))
	pS = ye
	pT = pv
	pU = yd
	pV = yc
	goto hb
g3:
	x9 = m.G1
	ya = m.G1
	Fn296(m, ya+76355, 43, x9+493584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	pr = 0
	goto g5
g6:
	pt = 0
	goto g7
bu:
	if yi == 0 {
		goto hh
	}
	m.Env.Free(m, pw)
	a = m.M
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = pM
	if T == 0 {
		goto y
	}
	goto Q
bv:
	pB = 72
	se = base.I64_extend_i32_u(ee)
	h0 = pw
	pC = hZ
	h1 = pA + hZ*pB
	pD = cc * pB
hi:
	base.MemoryCopy(m, b+352, h0, int32(72))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if pE == -1 {
		goto hj
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if h2 != pE {
		goto bw
	}
	yt = m.G0
	bb = yt - 16
	m.G0 = bb
	h3 = 4
	pF = *(*int32)(unsafe.Add(a, uint32(ed)))
	yu = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	pG = pF << 1
	if uint32(h3) < uint32(pG) {
		goto hk
	}
	h4 = h3
hl:
	Fn259(m, bb+h3, pF, yu, h4, 8, 16)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if yv != 1 {
		goto hm
	}
	yw = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	yx = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn257(m, yw, yx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	if cc == 0 {
		pM = eg
		goto bu
	}
	ys = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hZ = eg
	pA = ys
	goto bv
hn:
	yq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	yr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hZ = yr
	pA = yq
	goto bv
hg:
	hW = 4
	py = *(*int32)(unsafe.Add(a, uint32(eh)))
	yl = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	pz = py << 1
	if uint32(hV) < uint32(pz) {
		goto ho
	}
	hX = hV
hp:
	if uint32(hX) < uint32(hW) {
		goto hq
	}
	hY = hX
hr:
	Fn259(m, ba+hW, py, yl, hY, 8, 72)
	a = m.M
	ym = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if ym != 1 {
		goto hs
	}
	yn = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	yo = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn257(m, yn, yo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	hX = pz
	goto hp
hq:
	hY = hW
	goto hr
hs:
	yp = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(eh))) = hY
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = yp
	m.G0 = ba + 16
	goto hn
ht:
	pM = pK
	goto bu
bx:
	ej = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = pI
	pJ = b + 280
	base.MemoryCopy(m, pJ, b+352, ej)
	base.MemoryCopy(m, h1, pJ, ej)
	pK = pC + 1
	pL = pD + -72
	if pL != 0 {
		h0 = h0 + ej
		pC = pK
		h1 = h1 + ej
		pD = pL
		goto hi
	}
	goto ht
hj:
	ei = m.Env.Malloc(m, int32(48))
	a = m.M
	if ei == 0 {
		goto hd
	}
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = se
	*(*int32)(unsafe.Add(a, uint32(ei))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	pI = 1
	goto bx
bw:
	yz = *(*int32)(unsafe.Add(a, uint32(b)+412))
	pH = yz + h2<<4
	*(*int64)(unsafe.Add(a, uint32(pH)+8)) = se
	*(*int32)(unsafe.Add(a, uint32(pH))) = 2
	pI = h2 + 1
	goto bx
hk:
	h4 = pG
	goto hl
hm:
	yy = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(ed))) = h4
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = yy
	m.G0 = bb + 16
	goto bw
gL:
	Fn2033(m, b+280)
	a = m.M
	goto f
cz:
	p7 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < p7 {
		goto E
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = p8
	if p8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	goto E
cw:
	en = h6
	eo = h7
	ep = h8
	O = i
	eq = h9
	er = -1
	es = ia
	et = ib
	goto q
hu:
	if cg == 0 {
		goto d
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < qf {
		goto by
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = qg
	if qg != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
by:
	eu = m.Env.Malloc(m, int32(5))
	a = m.M
	if eu == 0 {
		goto hv
	}
	qh = m.G1
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(eu)+4)) = uint8(y4)
	y5 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(eu))) = y5
	id = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = m.Env.Malloc(m, int32(72))
	a = m.M
	if F == 0 {
		goto hw
	}
	qi = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < qi {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = qi + 1
hx:
	qj = -1
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = qj
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = eu
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(F))) = qj
	qk = 1
	ak = qk
	al = 0
	am = F
	an = qk
	goto c
ah:
	m.G0 = t + 80
	goto hu
cv:
	y3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = y3
	goto ah
hw:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	zF = *(*int32)(unsafe.Add(a, uint32(iy)))
	if zF != -1 {
		goto bz
	}
	zG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zG + 1
	zH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	zI = m.G0
	v = zI - 80
	m.G0 = v
	Fn297(m, v+8, zH)
	a = m.M
	zJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	switch zJ {
	case 0:
		goto hy
	default:
	case 2:
		iA = 0
		goto bA
	}
	DP = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = DS
	iz = m.G1
	Fn223(m, iz+206343, 34, v+48, iz+525636, iz+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	qO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qO {
		ak = eA
		al = eB
		am = eC
		an = eD
		goto c
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qP
	if qP != 0 {
		ak = eA
		al = eB
		am = eC
		an = eD
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ak = eA
	al = eB
	am = eC
	an = eD
	goto c
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	goto d
hz:
	qN = qM
	goto bC
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = G
	zd = *(*int32)(unsafe.Add(a, uint32(ie)))
	Fn1891(m, b+240, zd+8, b+220, l3)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch qp + 1 {
	case 0:
		goto hB
	case 1:
		goto hC
	default:
	case 3:
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	DM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = DO
	zi = *(*int32)(unsafe.Add(a, uint32(b)+252))
	zj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	zk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eA = zi
	eB = qp
	eC = zj
	eD = zk
	goto bB
hE:
	if G != 0 {
		goto hA
	}
	qN = bc
	goto bC
af:
	m.G0 = u + 80
	goto hE
cu:
	zc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	G = zc
	goto af
z:
	qK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qK {
		goto bD
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qL
	if qL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bD:
	qM = bc + 1
	zE = *(*int32)(unsafe.Add(a, uint32(ql)))
	if zE == -1 {
		ih = qM
		ii = ch
		ij = bc
		bc = ih
		qn = ii
		qo = ij
		goto ct
	}
	goto hz
hF:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	zD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if zD == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	iv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+208))
	qI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qI {
		cn = iv
		co = iw
		cp = ix
		goto k
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qJ
	if qJ != 0 {
		cn = iv
		co = iw
		cp = ix
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	cn = iv
	co = iw
	cp = ix
	goto k
hG:
	if S == 0 {
		goto z
	}
	goto R
hD:
	Fn1261(m, b+240)
	a = m.M
	if S != 0 {
		goto R
	}
	goto z
hC:
	zl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+252))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ci) <= uint32(zm-ew) {
		goto hH
	}
	ex = b + 20
	zn = m.G0
	bd = zn - 16
	m.G0 = bd
	il = ci + ew
	if uint32(ci) <= uint32(il) {
		goto hI
	}
	qs = 0
	Fn257(m, qs, qs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	ze = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2032(m, b+352, cx, cy, y7, b+208, ze, e, d)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if qq == -1 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = DL
	zf = *(*int32)(unsafe.Add(a, uint32(b)+356))
	zg = *(*int32)(unsafe.Add(a, uint32(b)+360))
	zh = *(*int32)(unsafe.Add(a, uint32(b)+364))
	eA = zh
	eB = qq
	eC = zg
	eD = zf
	goto bB
bE:
	if zl == 0 {
		goto hJ
	}
	m.Env.Free(m, qr)
	a = m.M
hJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = qH
	if S == 0 {
		goto z
	}
	goto R
bF:
	qw = 72
	sf = base.I64_extend_i32_u(qo)
	iq = qr
	qx = ip
	ir = qv + ip*qw
	qy = ci * qw
hK:
	base.MemoryCopy(m, b+352, iq, int32(72))
	qz = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if qz == -1 {
		goto hL
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if is != qz {
		goto bG
	}
	zw = m.G0
	be = zw - 16
	m.G0 = be
	it = 4
	qA = *(*int32)(unsafe.Add(a, uint32(ev)))
	zx = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	qB = qA << 1
	if uint32(it) < uint32(qB) {
		goto hM
	}
	iu = it
hN:
	Fn259(m, be+it, qA, zx, iu, 8, 16)
	a = m.M
	zy = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if zy != 1 {
		goto hO
	}
	zz = *(*int32)(unsafe.Add(a, uint32(be)+8))
	zA = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn257(m, zz, zA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	if ci == 0 {
		qH = ew
		goto bE
	}
	zv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ip = ew
	qv = zv
	goto bF
hP:
	zt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	zu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ip = zu
	qv = zt
	goto bF
hI:
	im = 4
	qt = *(*int32)(unsafe.Add(a, uint32(ex)))
	zo = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	qu = qt << 1
	if uint32(il) < uint32(qu) {
		goto hQ
	}
	in = il
hR:
	if uint32(in) < uint32(im) {
		goto hS
	}
	io = in
hT:
	Fn259(m, bd+im, qt, zo, io, 8, 72)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if zp != 1 {
		goto hU
	}
	zq = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	zr = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn257(m, zq, zr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hQ:
	in = qu
	goto hR
hS:
	io = im
	goto hT
hU:
	zs = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = io
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = zs
	m.G0 = bd + 16
	goto hP
hV:
	qH = qF
	goto bE
bH:
	ez = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = qD
	qE = b + 280
	base.MemoryCopy(m, qE, b+352, ez)
	base.MemoryCopy(m, ir, qE, ez)
	qF = qx + 1
	qG = qy + -72
	if qG != 0 {
		iq = iq + ez
		qx = qF
		ir = ir + ez
		qy = qG
		goto hK
	}
	goto hV
hL:
	ey = m.Env.Malloc(m, int32(48))
	a = m.M
	if ey == 0 {
		goto hF
	}
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = sf
	*(*int32)(unsafe.Add(a, uint32(ey))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	qD = 1
	goto bH
bG:
	zC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	qC = zC + is<<4
	*(*int64)(unsafe.Add(a, uint32(qC)+8)) = sf
	*(*int32)(unsafe.Add(a, uint32(qC))) = 2
	qD = is + 1
	goto bH
hM:
	iu = qB
	goto hN
hO:
	zB = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(ev))) = iu
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = zB
	m.G0 = be + 16
	goto bG
S:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bh
	eG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	q2 = eG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q2
	z2 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if z2 == -1 {
		goto hW
	}
	rG = eG
hX:
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D7
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D8
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rG
	Fn2034(m, b+352, cx, cy, l2, l3, b+208, b+20, ie+4, ig, b+280, e, d, S)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if rH == -1 {
		goto hY
	}
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D9
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Eb
	AG = *(*int32)(unsafe.Add(a, uint32(b)+364))
	AH = *(*int32)(unsafe.Add(a, uint32(b)+360))
	AI = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn2033(m, b+280)
	a = m.M
	ak = AG
	al = rH
	am = AH
	an = AI
	goto c
bz:
	q1 = 0
	aj = q1
	eF = iy
	ck = 4
	bh = q1
	goto S
hZ:
	if iA == 0 {
		goto bz
	}
	cj = m.Env.Malloc(m, int32(16))
	a = m.M
	if cj == 0 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iA
	qQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = qQ
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cj
	qR = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = qR
	if ig+-1 == 0 {
		aj = qQ
		eF = iy
		ck = cj
		bh = qR
		goto S
	}
	iB = 4
	bf = 2
	qS = cj
h1:
	qT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	zL = *(*int32)(unsafe.Add(a, uint32(qT)))
	if zL != -1 {
		goto bI
	}
	zM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zM + 1
	zN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	zO = m.G0
	w = zO - 80
	m.G0 = w
	Fn297(m, w+8, zN)
	a = m.M
	zP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	switch zP {
	case 0:
		goto h2
	default:
	case 2:
		iD = 0
		goto bJ
	}
	DT = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+72)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = DU
	DV = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = DV
	DW = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = DW
	iC = m.G1
	Fn223(m, iC+206343, 34, w+48, iC+525636, iC+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.G0 = v + 80
	goto hZ
hy:
	zK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iA = zK
	goto bA
h0:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	aj = qZ
	eF = q0
	ck = z0
	bh = z1
	goto S
bI:
	qZ = bf + -1
	q0 = qT
	goto bK
h3:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	qZ = bf
	q0 = zZ
	goto bK
h4:
	if iD == 0 {
		goto bI
	}
	zR = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bf+-1 != zR {
		iI = qS
		goto bL
	}
	eE = b + 352
	qU = 4
	zS = m.G0
	bg = zS - 16
	m.G0 = bg
	iE = bf + 0
	if 1 <= uint32(iE) {
		goto h5
	}
	qV = 0
	Fn257(m, qV, qV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.G0 = w + 80
	goto h4
h2:
	zQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	iD = zQ
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(iI+iB))) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bf
	qY = bf + 1
	if at-bm != qY {
		iB = iB + 4
		bf = qY
		qS = iI
		goto h1
	}
	goto h3
h6:
	zY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	iI = zY
	goto bL
h5:
	iF = 4
	qW = *(*int32)(unsafe.Add(a, uint32(eE)))
	zT = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	qX = qW << 1
	if uint32(iE) < uint32(qX) {
		goto h7
	}
	iG = iE
h8:
	if uint32(iG) < uint32(iF) {
		goto h9
	}
	iH = iG
ia:
	Fn259(m, bg+iF, qW, zT, iH, qU, qU)
	a = m.M
	zU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if zU != 1 {
		goto ib
	}
	zV = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	zW = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn257(m, zV, zW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	iG = qX
	goto h8
h9:
	iH = iF
	goto ia
ib:
	zX = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(eE))) = iH
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = zX
	m.G0 = bg + 16
	goto h6
hW:
	z3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eH = b + 408
	iJ = q2
	iK = z4
	iL = eG
	iM = 0
	iN = eG
	bi = iJ
	q3 = iK
	eI = iL
	eJ = iM
	q4 = iN
ic:
	cl = q3 + 1
	z6 = m.G0
	x = z6 - 80
	m.G0 = x
	Fn297(m, x+8, z5)
	a = m.M
	z7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	switch z7 {
	case 0:
		goto id
	default:
	case 2:
		iP = 0
		goto bM
	}
	DX = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+72)) = DX
	DY = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+64)) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = DZ
	D0 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = D0
	iO = m.G1
	Fn223(m, iO+206343, 34, x+48, iO+525636, iO+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = rD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = rE
	rG = rF
	goto hX
ie:
	rB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rB {
		goto bO
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rC
	if rC != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bO:
	Fn2033(m, b+220)
	a = m.M
	ak = rx
	al = ry
	am = rz
	an = rA
	goto c
ig:
	if aj == 0 {
		goto ih
	}
	P = *(*int32)(unsafe.Add(a, uint32(ck+eJ<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = P
	q5 = eJ + 1
	if uint32(q5) < uint32(bh) {
		goto ii
	}
	q6 = bh
ij:
	by = q5 - q6
	q7 = by + (aj + -1)
	if uint32(q7) < uint32(bh) {
		goto ik
	}
	q8 = bh
il:
	*(*int32)(unsafe.Add(a, uint32(ck+(q7-q8)<<2))) = iP
	z9 = *(*int32)(unsafe.Add(a, uint32(ie)))
	Fn1891(m, b+240, z9+8, b+236, l3)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch q9 + 1 {
	case 0:
		goto im
	case 1:
		goto in
	default:
	case 3:
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = by
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D5
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D6
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rx = Ag
	ry = q9
	rz = Ah
	rA = Ai
ip:
	goto ie
iq:
	if iP != 0 {
		goto ig
	}
	rD = bi
	rE = eJ
	rF = q4
	goto bN
bM:
	m.G0 = x + 80
	goto iq
id:
	z8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iP = z8
	goto bM
A:
	ru = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ru {
		goto bP
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rv
	if rv != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bP:
	rw = bi + 1
	AF = *(*int32)(unsafe.Add(a, uint32(eF)))
	if AF == -1 {
		iJ = rw
		iK = cl
		iL = bi
		iM = by
		iN = eI
		bi = iJ
		q3 = iK
		eI = iL
		eJ = iM
		q4 = iN
		goto ic
	}
	rD = rw
	rE = by
	rF = eI
	goto bN
ir:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	AB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if AB == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = by
	AC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	AD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	AE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	rs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rs {
		goto bQ
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rt
	if rt != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bQ:
	Fn2033(m, b+220)
	a = m.M
	cn = AC
	co = AD
	cp = AE
	goto k
is:
	if S == 0 {
		goto A
	}
	goto T
io:
	Fn1261(m, b+240)
	a = m.M
	if S != 0 {
		goto T
	}
	goto A
in:
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(cm) <= uint32(Ak-eK) {
		goto it
	}
	eL = b + 20
	Al = m.G0
	bj = Al - 16
	m.G0 = bj
	iQ = cm + eK
	if uint32(cm) <= uint32(iQ) {
		goto iu
	}
	rc = 0
	Fn257(m, rc, rc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
im:
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2032(m, b+352, cx, cy, z3, b+208, Ac, e, d)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ra == -1 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = by
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D3
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Af = *(*int32)(unsafe.Add(a, uint32(b)+364))
	rx = Af
	ry = ra
	rz = Ae
	rA = Ad
	goto ip
ih:
	Aa = m.G1
	Ab = m.G1
	Fn296(m, Ab+76355, 43, Aa+493584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ii:
	q6 = 0
	goto ij
ik:
	q8 = 0
	goto il
bR:
	if Aj == 0 {
		goto iv
	}
	m.Env.Free(m, rb)
	a = m.M
iv:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = rr
	if S == 0 {
		goto A
	}
	goto T
bS:
	rg = 72
	sg = base.I64_extend_i32_u(eI)
	iV = rb
	rh = iU
	iW = rf + iU*rg
	ri = cm * rg
iw:
	base.MemoryCopy(m, b+352, iV, int32(72))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if rj == -1 {
		goto ix
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if iX != rj {
		goto bT
	}
	Au = m.G0
	bk = Au - 16
	m.G0 = bk
	iY = 4
	rk = *(*int32)(unsafe.Add(a, uint32(eH)))
	Av = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	rl = rk << 1
	if uint32(iY) < uint32(rl) {
		goto iy
	}
	iZ = iY
iz:
	Fn259(m, bk+iY, rk, Av, iZ, 8, 16)
	a = m.M
	Aw = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if Aw != 1 {
		goto iA
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	Ay = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Fn257(m, Ax, Ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
it:
	if cm == 0 {
		rr = eK
		goto bR
	}
	At = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iU = eK
	rf = At
	goto bS
iB:
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	As = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iU = As
	rf = Ar
	goto bS
iu:
	iR = 4
	rd = *(*int32)(unsafe.Add(a, uint32(eL)))
	Am = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	re = rd << 1
	if uint32(iQ) < uint32(re) {
		goto iC
	}
	iS = iQ
iD:
	if uint32(iS) < uint32(iR) {
		goto iE
	}
	iT = iS
iF:
	Fn259(m, bj+iR, rd, Am, iT, 8, 72)
	a = m.M
	An = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if An != 1 {
		goto iG
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	Ap = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn257(m, Ao, Ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iC:
	iS = re
	goto iD
iE:
	iT = iR
	goto iF
iG:
	Aq = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(eL))) = iT
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = Aq
	m.G0 = bj + 16
	goto iB
iH:
	rr = rp
	goto bR
bU:
	eN = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = rn
	ro = b + 280
	base.MemoryCopy(m, ro, b+352, eN)
	base.MemoryCopy(m, iW, ro, eN)
	rp = rh + 1
	rq = ri + -72
	if rq != 0 {
		iV = iV + eN
		rh = rp
		iW = iW + eN
		ri = rq
		goto iw
	}
	goto iH
ix:
	eM = m.Env.Malloc(m, int32(48))
	a = m.M
	if eM == 0 {
		goto ir
	}
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = sg
	*(*int32)(unsafe.Add(a, uint32(eM))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	rn = 1
	goto bU
bT:
	AA = *(*int32)(unsafe.Add(a, uint32(b)+412))
	rm = AA + iX<<4
	*(*int64)(unsafe.Add(a, uint32(rm)+8)) = sg
	*(*int32)(unsafe.Add(a, uint32(rm))) = 2
	rn = iX + 1
	goto bU
iy:
	iZ = rl
	goto iz
iA:
	Az = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(eH))) = iZ
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = Az
	m.G0 = bk + 16
	goto bT
hY:
	Fn2033(m, b+280)
	a = m.M
	goto d
cq:
	rM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < rM {
		goto D
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = rN
	if rN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	goto D
cn:
	eR = i1
	eS = i2
	eT = i3
	Q = j
	eU = i4
	eV = -1
	eW = i5
	eX = i6
	goto p
cm:
	AX = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if AX != 1 {
		goto iI
	}
	rU = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if uint32(y) < uint32(rU) {
		goto iJ
	}
iI:
	AY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if AY != 0 {
		goto bV
	}
iK:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = R
	Bc = m.G1
	Fn416(m, c+352, c+280, Bc+494160)
	a = m.M
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if Bd == 0 {
		goto iL
	}
	sh = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = sk
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = sk
	Et = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Et
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = sj
	Eu = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = Eu
	*(*int64)(unsafe.Add(a, uint32(c)+372)) = si
	Ev = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Ev
	*(*int64)(unsafe.Add(a, uint32(c)+380)) = sh
	Ew = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Ew
	Be = *(*int32)(unsafe.Add(a, uint32(c)+384))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Be
	e0 = c
	goto Z
bV:
	A9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A9
	Es = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Es
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = r1
	if y == r1 {
		goto iM
	}
	jb = H
	r2 = y
iN:
	Ba = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jb)))
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[26])))
	if 0 < Bb {
		goto iO
	}
	Fn224(m, eZ)
	a = m.M
U:
	r5 = r2 + -1
	if r5 != 0 {
		jb = jb + 4
		r2 = r5
		goto iN
	}
iM:
	if R == 0 {
		cq = c
		goto o
	}
	m.Env.Free(m, H)
	a = m.M
	cq = c
	goto o
iJ:
	AZ = m.G1
	Fn655(m, c+84, AZ+40343, 5)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	rV = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < rV {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = rV + 1
iP:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i8 != A0 {
		goto bW
	}
	eY = c + 20
	A1 = m.G0
	bl = A1 - 16
	m.G0 = bl
	i9 = 4
	rW = *(*int32)(unsafe.Add(a, uint32(eY)))
	A2 = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	rX = rW << 1
	if uint32(i9) < uint32(rX) {
		goto iQ
	}
	ja = i9
iR:
	Fn259(m, bl+i9, rW, A2, ja, 8, 72)
	a = m.M
	A3 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if A3 != 1 {
		goto iS
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn257(m, A4, A5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	A7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = A7 + i8*72
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = -2147483623
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = i7
	rY = -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = rY
	Er = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(aq)+20)) = Er
	A8 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = A8
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = rY
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = rU
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = rZ
	r0 = i8 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r0
	if r0 == rZ {
		goto iK
	}
	goto bV
iQ:
	ja = rX
	goto iR
iS:
	A6 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ja
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = A6
	m.G0 = bl + 16
	goto bW
iO:
	r3 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < r3 {
		goto U
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = r4
	if r4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	goto U
iL:
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Bf
	Fn1268(m, c+20)
	a = m.M
	cq = c
	goto o
}
