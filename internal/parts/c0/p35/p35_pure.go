//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p34"
	"unsafe"
)

func Fn647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fJ, mO, b, fK, c5, fL, d3, fM, d4, fN, d5, fO, d6, mP, mQ, d7 int32
	var fP, d8, fQ, d9, fR, c6, mR, mS, mT, ea, mU, mV, fS, fT, eb, ec int32
	var mW, ed, ee, aZ, a0, mX, mY, mZ, m0, fU, m1, fV, o, k, h, m2 int32
	var fW, m3, m4, O, fX, m5, fY, m6, fZ, m7, m8, al, f0, f1, bv, g int32
	var P, f2, f3, f4, f5, f6, ef, m9, na, D, f7, f8, nb, nc, nd, ne int32
	var f9, ga, G, gb, gc, gd, nf, c7, ng, ge, nh, ni, eg, nj, gf, nk int32
	var nl, s, nm, gg, nn, gh, no, np, t, gi, gj, gk, H, gl, nq, gm int32
	var gn, eh, c8, gp, u, gq, gr, bw, c, gs, ei, nr, ns, am, gt, gu int32
	var gv, gw, ej, nt, nu, a1, gx, gy, gz, gA, gB, gC, c9, gD, f, ek int32
	var gE, gF, gG, gH, nv, nw, nx, ny, gI, gJ, gK, gL, el, nz, nA, E int32
	var gM, gN, gO, nB, nC, nD, nE, gP, gQ, Q, gR, gS, gT, em, nF, nG int32
	var gU, gV, nH, en, nI, bx, gW, eo, ep, gX, nJ, nK, nL, gY, I, nM int32
	var nN, eq, er, gZ, g0, g1, g2, by, g3, a2, g4, g5, nO, nP, da, g6 int32
	var g7, g8, g9, ha, nQ, hb, nR, hc, nS, nT, a3, a4, nU, nV, es, hd int32
	var he, hf, hg, hh, db, hi, hj, hk, a5, an, nW, hl, nX, hm, nY, nZ int32
	var ao, hn, ho, a6, hp, hq, a7, hr, n0, et, n1, bz, hs, ht, n2, n3 int32
	var n4, hu, J, n5, n6, eu, ev, hv, hw, hx, hy, a8, bA, hz, hA, d int32
	var hB, hC, hD, hE, hF, hG, n7, ew, n8, bB, hH, hI, n9, oa, ob, hJ int32
	var K, oc, od, ex, ey, hK, hL, hM, hN, a9, bC, hO, hP, e, hQ, hR int32
	var hS, hT, hU, oe, hV, of, hW, og, oh, R, oi, hX, oj, hY, ok, ol int32
	var ap, hZ, h0, h1, h2, h3, h4, om, dc, on, h5, oo, op, v, oq, h6 int32
	var or, h7, os, ot, S, h8, h9, ou, ia, ov, ib, ow, ox, aq, ic, ba int32
	var id, ie, ig, ih, oy, oz, oA, bb, ii, ij, ik, il, im, in, io, ez int32
	var ip, iq, ar, ir, is, it, iu, iv, oB, iw, oC, ix, oD, oE, iy, iz int32
	var iA, iB, oF, iC, oG, oH, w, oI, iD, oJ, iE, oK, oL, T, bD, iF int32
	var eA, oM, iG, oN, iH, oO, oP, as, eB, iI, bc, dd, iJ, iK, iL, iM int32
	var oQ, oR, oS, bd, de, iN, iO, at, df, iP, iQ, iR, iS, oT, iT, oU int32
	var iU, oV, oW, iV, iW, iX, iY, iZ, oX, i0, oY, i1, oZ, o0, U, o1 int32
	var i2, o2, i3, o3, o4, au, n, i4, i5, i6, i7, i8, o5, o6, i9, ja int32
	var dg, jb, o7, jc, eC, jd, je, bE, o8, o9, pa, pb, eD, jf, jg, jh int32
	var pc, pd, pe, dh, ji, eE, jj, jk, jl, eF, bF, bG, jm, jn, q, jo int32
	var jp, pf, eG, av, bH, jq, pg, ph, jr, js, jt, ju, jv, i, j, pi int32
	var pj, L, pk, jw, pl, jx, pm, pn, be, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, di, po, pp, eP, eQ, jy, jz, jA, jB, eR, bI, jC, jD, p, jE int32
	var jF, jG, jH, eS, jI, jJ, pq, pr, jK, jL, dj, jM, ps, jN, eT, jO int32
	var jP, bJ, pt, pu, pv, pw, eU, jQ, jR, jS, px, py, pz, dk, jT, eV int32
	var jU, eW, jV, jW, bK, bL, jX, jY, r, jZ, j0, pA, eX, aw, bM, j1 int32
	var pB, pC, j2, j3, j4, j5, j6, j7, V, l, pD, pE, pF, pG, j8, j9 int32
	var pH, pI, pJ, ka, pK, kb, bN, pL, kc, pM, kd, pN, x, pO, pP, W int32
	var pQ, pR, eY, eZ, ke, kf, kg, kh, e0, ki, bO, kj, pS, pT, ax, kk int32
	var kl, dl, km, pU, pV, F, e1, pW, kn, pX, ko, pY, pZ, ay, kp, p0 int32
	var p1, kq, kr, ks, bf, p2, p3, e2, e3, kt, ku, kv, kw, kx, e4, ky int32
	var bP, e5, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int32
	var kN, dm, kO, kP, kQ, kR, p4, kS, kT, p5, p6, p7, e6, e7, e8, kU int32
	var kV, kW, p8, kX, kY, p9, qa, qb, bQ, dn, do, dp, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li int32
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var dC, dD, bg, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, lF int32
	var lG, e9, fa, fb, fc, fd, dQ, fe, ff, fg, fh, dR, fi, fj, fk, dS int32
	var lH, b5, b6, b7, b8, b9, ca, lI, lJ, qc, fl, qd, cb, lK, lL, qe int32
	var qf, qg, lM, bh, lN, qh, qi, N, lO, lP, lQ, lR, dT, lS, lT, lU int32
	var lV, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, lW, lX, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, lY, lZ, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, l4, l5, cA, cB, dU, cC, cD, cE, cF, cG, cH, cI, aN int32
	var l6, l7, l8, dV, fA, fB, y, z, A, B, C, fC, fD, fE, fF, fG int32
	var fH, l9, ma, mb, mc, md, me, mf, fI, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, mg, cJ, cK, cL, cM, aY, cN, cO, cP, cQ, cR, cS, mh int32
	var mi, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, mj, mk, ml, mm, mn int32
	var mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, ak, dW, mB int32
	var mC, dX, mD, mE, dY, mF, mG, c3, dZ, qj, qk, ql, d0, mH, mI, d1 int32
	var mJ, mK, d2, mL, mM, mN, c4 int32
	var qm, qn int64
	_, _, _, _, _, _, _, _ = mT, pb, pe, pw, pz, p7, qb, ql
	fJ = 0
	mO = m.G0
	b = mO - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	fK = m.G1
	qm = *(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qn
	if l3 == fJ {
		goto X
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c5 < 0 {
		goto h
	}
	if c5 == 0 {
		goto X
	}
	fL = l1 + l2<<2
	switch l2 {
	case 0:
		goto by
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	c6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6 + 84143
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c6 + 30796
	mR = m.G10
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, c6+124823, b+96)
	a = m.M
i:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d1 == 0 {
		goto r
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < mJ {
		goto r
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = mK
	if mK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
r:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d2 == 0 {
		goto s
	}
	mL = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mL {
		goto s
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mM
	if mM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
s:
	mN = m.G1
	Fn389(m, mN+84124, 1428, mN+2451)
	a = m.M
	c4 = 0
j:
	m.G0 = b + 192
	return c4
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d0 == 0 {
		goto i
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < mH {
		goto i
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mI
	if mI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	dZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ + 84143
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dZ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ + 30796
	qj = m.G10
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, dZ+124823, b+128)
	a = m.M
	goto h
bB:
	c3 = a0 + 2
	goto d
bC:
	c3 = a0 + 3
	goto d
bD:
	c3 = l2 + ec
	goto d
k:
	m1 = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[2])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h = *(*int32)(unsafe.Add(a, uint32(b)+160))
	m2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if fW == 0 {
		goto bE
	}
	m3 = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, h, fV)
	a = m.M
	O = m3
bF:
	if O != 0 {
		goto bG
	}
	fX = m.G1
	Fn389(m, fX+84124, 1434, fX+2451)
	a = m.M
	ak = 0
l:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dW == 0 {
		goto t
	}
	mB = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < mB {
		goto t
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = mC
	if mC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
t:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dX == 0 {
		goto u
	}
	mD = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < mD {
		goto u
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = mE
	if mE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
u:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dY == 0 {
		c4 = ak
		goto j
	}
	mF = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < mF {
		c4 = ak
		goto j
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = mG
	if mG != 0 {
		c4 = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	c4 = ak
	goto j
aa:
	fS = 3
	fT = l2 & fS
	if fT == fS {
		ee = l2
		goto bH
	}
	eb = b + 160 + l2<<2
	ec = 0
bI:
	mW = *(*int32)(unsafe.Add(a, uint32(eb)))
	if mW == 0 {
		goto bD
	}
	ed = ec + 1
	if fT^ed != 3 {
		eb = eb + 4
		ec = ed
		goto bI
	}
	ee = l2 + ed
bH:
	if uint32(l2) < 3 {
		goto k
	}
	aZ = b + 160 + ee<<2
	a0 = ee
bJ:
	mX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if mX == 0 {
		c3 = a0
		goto d
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if mY != 0 {
		goto bK
	}
	c3 = a0 + 1
	goto d
by:
	ea = 0
	mU = m.G1
	mV = Fn526(m, l3, fL, b+176, ea, b+160, l2, c5, mU+84143, ea)
	a = m.M
	if mV < ea {
		goto h
	}
	goto aa
X:
	if l2 != 3 {
		goto bA
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fP = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < fP {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = fP + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < fQ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = fQ + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < fR {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = fR + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d9
	goto k
Y:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fO = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < fO {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = fO + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = 0
	mP = m.G1
	mQ = Fn526(m, l3, fL, b+176, d6, b+160, l2, c5, mP+84143, d6)
	a = m.M
	if mQ < d6 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto aa
Z:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < fN {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = fN + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d4
	goto Y
bz:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fM {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fM + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d3
	goto Z
bK:
	mZ = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	if mZ == 0 {
		goto bB
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if m0 == 0 {
		goto bC
	}
	fU = a0 + 4
	if fU != 3 {
		aZ = aZ + 16
		a0 = fU
		goto bJ
	}
	goto k
bE:
	m4 = m.Env.PyObject_GetAttr(m, h, fV)
	a = m.M
	O = m4
	goto bF
bG:
	m5 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[2])))
	m6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if fZ == 0 {
		goto bR
	}
	m7 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, k, fY)
	a = m.M
	al = m7
bS:
	f0 = 1434
	f1 = 0
	if al != 0 {
		goto bT
	}
	bv = 0
	kZ = O
	k0 = f1
	k1 = f0
	k2 = bv
	k3 = bv
	k4 = bv
	k5 = bv
	k6 = bv
bU:
	k7 = 0
	k8 = kZ
	k9 = k0
	la = k1
	lb = k2
	lc = k3
	ld = k4
	le = k5
	lf = k6
	lg = k7
	lh = k7
bV:
	li = k8
	lj = k9
	lk = la
	ll = lb
	lm = lc
	ln = ld
	lo = le
	lp = lf
	lq = lg
	lr = lh
	ls = 0
bW:
	dq = 0
	dr = li
	ds = lj
	dt = lk
	du = ll
	dv = lm
	dw = ln
	dx = lo
	dy = lp
	dz = lq
	dA = lr
	dB = ls
v:
	lt = 0
	bR = dq
	bS = lt
	bT = dr
	bU = ds
	bV = dt
	bW = du
	bX = dv
	bY = dw
	bZ = dx
	b0 = dy
	b1 = dz
	b2 = dA
	b3 = dB
	b4 = lt
m:
	dC = bR
	dD = bS
	bg = bT
	dE = bU
	dF = bV
	dG = bW
	dH = bX
	dI = bY
	dJ = bZ
	dK = b0
	dL = b1
	dM = b2
	dN = b3
	dO = 0
	dP = b4
w:
	lF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lF {
		goto ab
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lG
	if lG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ab:
	fm = dC
	fn = dD
	fo = dE
	fp = dH
	fq = dF
	fr = dG
	fs = dI
	ft = dJ
	fu = dK
	fv = dL
	fw = dM
	fx = dN
	fy = dO
	fz = dP
bX:
	if fm == 0 {
		X = fn
		Y = fo
		Z = fp
		aa = fq
		ab = fr
		ac = fs
		ad = ft
		ae = fu
		af = fv
		ag = fw
		ah = fx
		ai = fy
		aj = fz
		goto c
	}
	az = fm
	aA = fn
	aB = fo
	aC = fp
	aD = fq
	aE = fr
	aF = fs
	aG = ft
	aH = fu
	aI = fv
	aJ = fw
	aK = fx
	aL = fy
	aM = fz
n:
	lW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lW {
		X = aA
		Y = aB
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		ag = aJ
		ah = aK
		ai = aL
		aj = aM
		goto c
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lX
	if lX != 0 {
		X = aA
		Y = aB
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		ag = aJ
		ah = aK
		ai = aL
		aj = aM
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	X = aA
	Y = aB
	Z = aC
	aa = aD
	ab = aE
	ac = aF
	ad = aG
	ae = aH
	af = aI
	ag = aJ
	ah = aK
	ai = aL
	aj = aM
c:
	if X == 0 {
		cc = Y
		cd = Z
		ce = aa
		cf = ab
		cg = ac
		ch = ad
		ci = ae
		cj = af
		ck = ag
		cl = ah
		cm = ai
		cn = aj
		goto x
	}
	bi = X
	bj = Y
	bk = Z
	bl = aa
	bm = ab
	bn = ac
	bo = ad
	bp = ae
	bq = af
	br = ag
	bs = ah
	bt = ai
	bu = aj
y:
	lY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lY {
		cc = bj
		cd = bk
		ce = bl
		cf = bm
		cg = bn
		ch = bo
		ci = bp
		cj = bq
		ck = br
		cl = bs
		cm = bt
		cn = bu
		goto x
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lZ
	if lZ != 0 {
		cc = bj
		cd = bk
		ce = bl
		cf = bm
		cg = bn
		ch = bo
		ci = bp
		cj = bq
		ck = br
		cl = bs
		cm = bt
		cn = bu
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	cc = bj
	cd = bk
	ce = bl
	cf = bm
	cg = bn
	ch = bo
	ci = bp
	cj = bq
	ck = br
	cl = bs
	cm = bt
	cn = bu
x:
	if cn == 0 {
		cA = cc
		cB = cd
		dU = ce
		cC = cf
		cD = cg
		cE = ch
		cF = ci
		cG = cj
		cH = ck
		cI = cl
		aN = cm
		goto z
	}
	co = cc
	cp = cd
	cq = ce
	cr = cf
	cs = cg
	ct = ch
	cu = ci
	cv = cj
	cw = ck
	cx = cl
	cy = cm
	cz = cn
ac:
	l4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < l4 {
		cA = co
		cB = cp
		dU = cq
		cC = cr
		cD = cs
		cE = ct
		cF = cu
		cG = cv
		cH = cw
		cI = cx
		aN = cy
		goto z
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = l5
	if l5 != 0 {
		cA = co
		cB = cp
		dU = cq
		cC = cr
		cD = cs
		cE = ct
		cF = cu
		cG = cv
		cH = cw
		cI = cx
		aN = cy
		goto z
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	cA = co
	cB = cp
	dU = cq
	cC = cr
	cD = cs
	cE = ct
	cF = cu
	cG = cv
	cH = cw
	cI = cx
	aN = cy
z:
	if aN == 0 {
		goto A
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < l6 {
		goto A
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = l7
	if l7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	l8 = m.G1
	Fn389(m, l8+84124, dU, l8+2451)
	a = m.M
	dV = 0
	if cC != 0 {
		cJ = dV
		cK = dV
		cL = cA
		cM = cB
		aY = cC
		cN = cD
		cO = cE
		cP = cF
		cQ = cG
		cR = cH
		cS = cI
		goto e
	}
	cT = dV
	cU = dV
	cV = cA
	cW = cB
	cX = cD
	cY = cE
	cZ = cF
	c0 = cG
	c1 = cH
	c2 = cI
bY:
	if cV == 0 {
		goto B
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mj {
		goto B
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mk
	if mk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
B:
	if cW == 0 {
		goto C
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ml {
		goto C
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mm
	if mm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
C:
	if cX == 0 {
		goto D
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mn {
		goto D
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mo
	if mo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
D:
	if cY == 0 {
		goto E
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < mp {
		goto E
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = mq
	if mq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
E:
	if cZ == 0 {
		goto F
	}
	mr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < mr {
		goto F
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ms
	if ms != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
F:
	if c0 == 0 {
		goto G
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mt {
		goto G
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = mu
	if mu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
G:
	if c1 == 0 {
		goto H
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mv {
		goto H
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = mw
	if mw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
H:
	if c2 == 0 {
		goto I
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mx {
		goto I
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = my
	if my != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
I:
	if cT == 0 {
		ak = cU
		goto l
	}
	mz = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mz {
		ak = cU
		goto l
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mA
	if mA != 0 {
		ak = cU
		goto l
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	ak = cU
	goto l
bR:
	m8 = m.Env.PyObject_GetAttr(m, k, fY)
	a = m.M
	al = m8
	goto bS
e:
	mh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mh {
		goto ad
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mi
	if mi != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	cT = cJ
	cU = cK
	cV = cL
	cW = cM
	cX = cN
	cY = cO
	cZ = cP
	c0 = cQ
	c1 = cR
	c2 = cS
	goto bY
b:
	mg = m.G1
	Fn389(m, mg+84124, aR, mg+2451)
	a = m.M
	cJ = aO
	cK = 0
	cL = aP
	cM = aQ
	aY = g
	cN = aS
	cO = aT
	cP = aU
	cQ = aV
	cR = aW
	cS = aX
	goto e
ae:
	fI = 0
	aO = fI
	aP = l9
	aQ = ma
	aR = mb
	aS = mc
	aT = md
	aU = me
	aV = mf
	aW = fI
	aX = fI
	goto b
J:
	l9 = fC
	ma = fD
	mb = fE
	mc = fF
	md = fG
	me = fH
	mf = 0
	goto ae
a:
	fC = y
	fD = z
	fE = A
	fF = B
	fG = C
	fH = 0
	goto J
K:
	fB = 0
	y = fB
	z = ef
	A = fA
	B = fB
	C = fB
	goto a
L:
	lV = 0
	y = c
	z = f
	A = 1442
	B = lV
	C = lV
	goto a
af:
	lI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lI {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lI + 1
bZ:
	lJ = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[3])))
	fl = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[4])))
	qd = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, qc, fl, qd)
	a = m.M
	if cb == 0 {
		goto b0
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lK {
		bh = cb
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = lK + 1
	bh = cb
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh
	lN = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = o
	N = m.Env.PyObject_VectorcallMethod(m, qi, b+176, int32(-2147483645), int32(0))
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lO {
		goto ah
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lP
	if lP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	lQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lQ {
		goto ai
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lR
	if lR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ai:
	if N != 0 {
		goto b1
	}
	aO = 0
	aP = c
	aQ = f
	aR = 1462
	aS = b5
	aT = b6
	aU = b7
	aV = b8
	aW = b9
	aX = ca
	goto b
aj:
	lH = 0
	y = c
	z = f
	A = 1445
	B = lH
	C = lH
	goto a
ak:
	y = c
	z = f
	A = 1446
	B = d
	C = hF
	goto a
M:
	dS = 0
	co = c
	cp = f
	cq = fi
	cr = g
	cs = d
	ct = e
	cu = dS
	cv = dS
	cw = dS
	cx = dS
	cy = fj
	cz = fk
	goto ac
N:
	dR = 0
	bi = fe
	bj = c
	bk = f
	bl = ff
	bm = g
	bn = d
	bo = e
	bp = fg
	bq = dR
	br = dR
	bs = dR
	bt = dR
	bu = fh
	goto y
O:
	dQ = 0
	az = e9
	aA = fa
	aB = c
	aC = f
	aD = fb
	aE = g
	aF = d
	aG = e
	aH = dQ
	aI = dQ
	aJ = dQ
	aK = dQ
	aL = fc
	aM = fd
	goto n
al:
	lE = 0
	bR = lE
	bS = lu
	bT = lv
	bU = c
	bV = lw
	bW = g
	bX = lx
	bY = ly
	bZ = lz
	b0 = lA
	b1 = lB
	b2 = lC
	b3 = lD
	b4 = lE
	goto m
bT:
	g = Fn644(m, O, al)
	a = m.M
	if g == 0 {
		P = 0
		dq = al
		dr = O
		ds = f1
		dt = f0
		du = P
		dv = P
		dw = P
		dx = P
		dy = P
		dz = P
		dA = P
		dB = P
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f2 {
		goto am
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f3
	if f3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	f4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f4 {
		goto an
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f5
	if f5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f6 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f6 + 1
b2:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ef
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	D = m.Env.PyObject_VectorcallMethod(m, na, b+176, int32(-2147483647), ef)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		goto ao
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	if D == 0 {
		fA = 1435
		goto K
	}
	nb = m.G31
	if D == nb {
		goto ap
	}
	nc = m.G30
	if D == nc {
		goto ap
	}
	nd = m.G5
	if D != nd {
		goto b3
	}
ap:
	ne = m.G31
	gb = base.B2i32(D == ne)
b4:
	gc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gc {
		goto aq
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gd
	if gd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	nf = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[8])))
	if gb == 0 {
		goto b5
	}
	ng = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if ge == 0 {
		goto b6
	}
	nh = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, h, c7)
	a = m.M
	eg = nh
b7:
	if eg != 0 {
		c = eg
		goto f
	}
	fA = 1436
	goto K
b3:
	f9 = 0
	ga = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f9 <= ga {
		gb = ga
		goto b4
	}
	G = 0
	X = D
	Y = G
	Z = G
	aa = 1435
	ab = g
	ac = G
	ad = G
	ae = G
	af = G
	ag = G
	ah = G
	ai = f9
	aj = G
	goto c
o:
	kZ = dn
	k0 = c
	k1 = do
	k2 = g
	k3 = f
	k4 = d
	k5 = e
	k6 = dp
	goto bU
ar:
	kV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kV {
		goto as
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kW
	if kW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	p8 = Fn555(m)
	a = m.M
	if p8 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kU
	kX = m.G1
	if av != 0 {
		goto b9
	}
	kY = 30796
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kX + kY
	p9 = m.G25
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_Format(m, qa, kX+60307, b+80)
	a = m.M
b8:
	bQ = 0
	X = av
	Y = c
	Z = f
	aa = 1451
	ab = g
	ac = d
	ad = e
	ae = bQ
	af = bQ
	ag = bQ
	ah = bQ
	ai = 0
	aj = bQ
	goto c
P:
	k8 = p
	k9 = c
	la = e7
	lb = g
	lc = f
	ld = d
	le = e
	lf = i
	lg = j
	lh = e8
	goto bV
at:
	kQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kQ {
		goto au
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kR
	if kR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	p4 = Fn555(m)
	a = m.M
	if p4 != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kP
	kS = m.G1
	if aw != 0 {
		goto cc
	}
	kT = 30796
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kS + kT
	p5 = m.G25
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, kS+60307, b+32)
	a = m.M
cb:
	e6 = 0
	X = aw
	Y = c
	Z = f
	aa = 1452
	ab = g
	ac = d
	ad = e
	ae = i
	af = j
	ag = e6
	ah = e6
	ai = 0
	aj = e6
	goto c
av:
	aO = kO
	aP = c
	aQ = f
	aR = 1458
	aS = d
	aT = e
	aU = i
	aV = j
	aW = l
	aX = x
	goto b
ce:
	dm = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dm != 0 {
		goto cf
	}
	bR = 0
	bS = e5
	bT = ax
	bU = c
	bV = 1458
	bW = g
	bX = f
	bY = d
	bZ = e
	b0 = i
	b1 = j
	b2 = l
	b3 = x
	b4 = kF
	goto m
aw:
	kN = 0
	bR = kN
	bS = kN
	bT = kG
	bU = c
	bV = kH
	bW = g
	bX = f
	bY = d
	bZ = e
	b0 = kI
	b1 = kJ
	b2 = kK
	b3 = kL
	b4 = kM
	goto m
cg:
	po = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pp = m.G43
	if po == pp {
		goto ch
	}
	eR = 0
	bI = L
	jC = b + 180
	jD = -2147483646
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	p = Fn400(m, bI, jC, jD)
	a = m.M
	Fn369(m, eR)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jE {
		goto ax
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jF
	if jF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ax:
	jG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jG {
		goto ay
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jH
	if jH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ay:
	eS = 0
	if p != 0 {
		goto cj
	}
	jI = 0
	aO = eS
	aP = c
	aQ = f
	aR = 1452
	aS = d
	aT = e
	aU = i
	aV = j
	aW = jI
	aX = jI
	goto b
Q:
	di = 0
	bi = eH
	bj = eI
	bk = eJ
	bl = eK
	bm = g
	bn = eL
	bo = eM
	bp = eN
	bq = eO
	br = di
	bs = di
	bt = di
	bu = di
	goto y
ck:
	gD = 0
	f = Fn395(m, am, a1, gD)
	a = m.M
	if f != 0 {
		goto cl
	}
	ek = 0
	ii = am
	ij = a1
	ik = 1440
	il = gD
	im = ek
	in = ek
	io = ek
cm:
	ez = 0
	lu = ii
	lv = ij
	lw = ik
	lx = il
	ly = im
	lz = in
	lA = io
	lB = ez
	lC = ez
	lD = ez
	goto al
az:
	c9 = 0
	eH = gz
	eI = gA
	eJ = gB
	eK = gC
	eL = c9
	eM = c9
	eN = c9
	eO = c9
	goto Q
f:
	gs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gs {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gs + 1
cn:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ei
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	am = m.Env.PyObject_VectorcallMethod(m, ns, b+176, int32(-2147483647), ei)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gt {
		goto aA
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gu
	if gu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aA:
	if am != 0 {
		goto co
	}
	gv = 0
	y = c
	z = ei
	A = 1440
	B = gv
	C = gv
	goto a
b5:
	nj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if gf == 0 {
		goto cp
	}
	nk = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, k, c7)
	a = m.M
	s = nk
cq:
	if s != 0 {
		goto cr
	}
	fA = 1438
	goto K
b6:
	ni = m.Env.PyObject_GetAttr(m, h, c7)
	a = m.M
	eg = ni
	goto b7
cp:
	nl = m.Env.PyObject_GetAttr(m, k, c7)
	a = m.M
	s = nl
	goto cq
cr:
	nm = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[8])))
	nn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if gh == 0 {
		goto cs
	}
	no = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, h, gg)
	a = m.M
	t = no
ct:
	if t != 0 {
		goto cu
	}
	gi = 0
	gz = s
	gA = gi
	gB = gi
	gC = 1438
	goto az
cs:
	np = m.Env.PyObject_GetAttr(m, h, gg)
	a = m.M
	t = np
	goto ct
cu:
	gj = 0
	gk = Fn575(m, s, t)
	a = m.M
	if !(gj <= gk) {
		H = 0
		az = t
		aA = s
		aB = H
		aC = H
		aD = 1438
		aE = g
		aF = H
		aG = H
		aH = H
		aI = H
		aJ = H
		aK = H
		aL = gj
		aM = H
		goto n
	}
	if gk == 0 {
		goto cv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gl {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = gl + 1
cw:
	nq = *(*int32)(unsafe.Add(a, uint32(t)))
	eh = nq
	c8 = s
cx:
	if 1073741823 < eh {
		u = c8
		goto R
	}
	gp = eh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gp
	if gp != 0 {
		u = c8
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = c8
R:
	gq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gq {
		goto aB
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gr
	if gr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		c = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bw + 1
	if bw == 1073741823 {
		c = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		c = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = u
	goto f
cv:
	gm = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(gm <= 1073741823) {
		u = t
		goto R
	}
	gn = gm + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = gn
	eh = gn
	c8 = t
	goto cx
co:
	gw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gw {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gw + 1
cy:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ej
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	a1 = m.Env.PyObject_VectorcallMethod(m, nu, b+176, int32(-2147483647), ej)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	if a1 != 0 {
		goto ck
	}
	gz = am
	gA = c
	gB = ej
	gC = 1440
	goto az
g:
	oX = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[10])))
	oY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if i1 == 0 {
		goto cz
	}
	oZ = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, d, i0)
	a = m.M
	U = oZ
cA:
	if U != 0 {
		goto cB
	}
	y = c
	z = f
	A = 1451
	B = d
	C = e
	goto a
aD:
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	goto g
cC:
	oF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(oF)+72))
	if iC == 0 {
		goto cD
	}
	oG = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, e, dc)
	a = m.M
	w = oG
cE:
	if w != 0 {
		goto cF
	}
	y = c
	z = f
	A = 1450
	B = d
	C = e
	goto a
cG:
	ip = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ip {
		goto aE
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iq
	if iq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aE:
	ar = Fn574(m, v, bb, 1)
	a = m.M
	if ar != 0 {
		goto cH
	}
	ir = 0
	e9 = bb
	fa = v
	fb = 1448
	fc = ir
	fd = ir
	goto O
cl:
	gE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gE {
		goto aF
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gF
	if gF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		goto aG
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gH
	if gH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aG:
	nv = m.G31
	if h == nv {
		goto aH
	}
	nw = m.G30
	if h == nw {
		goto aH
	}
	nx = m.G5
	if h != nx {
		goto cI
	}
aH:
	ny = m.G31
	gK = base.B2i32(h == ny)
cJ:
	if gK == 0 {
		goto aI
	}
	gL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gL + 1
cK:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = el
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	E = m.Env.PyObject_VectorcallMethod(m, nA, b+176, int32(-2147483647), el)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gM {
		goto aJ
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gN
	if gN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	gO = 1441
	if E == 0 {
		eo = gO
		ep = el
		goto S
	}
	nB = m.G31
	if E == nB {
		goto aK
	}
	nC = m.G30
	if E == nC {
		goto aK
	}
	nD = m.G5
	if E != nD {
		goto cL
	}
aK:
	nE = m.G31
	gR = base.B2i32(E == nE)
cM:
	gS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gS {
		goto aL
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gT
	if gT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	if gR != 0 {
		goto aI
	}
	em = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[11])))
	gU = Fn560(m, f, nG)
	a = m.M
	if gU < em {
		eo = gO
		ep = em
		goto S
	}
	if gU == 0 {
		goto cN
	}
aI:
	gV = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[3])))
	en = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[12])))
	nI = *(*int32)(unsafe.Add(a, uint32(en)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, nH, en, nI)
	a = m.M
	if bx == 0 {
		goto cO
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gW {
		I = bx
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gW + 1
	I = bx
aM:
	nM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nN = m.G43
	if nM == nN {
		goto cP
	}
	by = I
	g3 = b + 176 | 4
	a2 = 0
	g4 = -2147483645
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a2
	g5 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nP
	da = Fn400(m, by, g3, g4)
	a = m.M
	if a2 == 0 {
		goto T
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < g6 {
		goto T
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = g7
	if g7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
T:
	g8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g8 {
		goto aN
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g9
	if g9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aN:
	if da == 0 {
		goto L
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ha {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ha + 1
cR:
	nQ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[15])))
	nR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if hc == 0 {
		goto cS
	}
	nS = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, o, hb)
	a = m.M
	a3 = nS
cT:
	if a3 != 0 {
		goto cU
	}
	a4 = 0
	dq = da
	dr = h
	ds = c
	dt = 1443
	du = g
	dv = f
	dw = a4
	dx = a4
	dy = a4
	dz = a4
	dA = a4
	dB = a4
	goto v
cN:
	nW = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[16])))
	nX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if hm == 0 {
		goto cV
	}
	nY = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, o, hl)
	a = m.M
	ao = nY
cW:
	if ao != 0 {
		goto cX
	}
	y = c
	z = f
	A = 1444
	B = em
	C = 0
	goto a
cO:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto cY
	}
	nJ = m.G11
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_GivenExceptionMatches(m, gX, nK)
	a = m.M
	if nL == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gY = Fn411(m, en)
	a = m.M
	if gY == 0 {
		goto L
	}
	I = gY
	goto aM
S:
	y = c
	z = f
	A = eo
	B = ep
	C = 0
	goto a
cI:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cJ
	}
	eo = 1441
	ep = gI
	goto S
cL:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gP <= gQ {
		gR = gQ
		goto cM
	}
	Q = 0
	fm = E
	fn = Q
	fo = c
	fp = f
	fq = 1441
	fr = g
	fs = gP
	ft = Q
	fu = Q
	fv = Q
	fw = Q
	fx = Q
	fy = Q
	fz = Q
	goto bX
cP:
	eq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	er = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gZ {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = gZ + 1
cZ:
	g0 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < g0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = g0 + 1
c0:
	g1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g1 {
		goto aO
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g2
	if g2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	by = eq
	g3 = b + 176
	a2 = er
	g4 = 4
	goto cQ
cS:
	nT = m.Env.PyObject_GetAttr(m, o, hb)
	a = m.M
	a3 = nT
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	es = m.Env.PyObject_VectorcallMethod(m, nV, b+176, int32(-2147483645), int32(0))
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hd {
		goto aP
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = he
	if he != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aP:
	hf = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hf {
		goto aQ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hg
	if hg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aQ:
	if es != 0 {
		goto c1
	}
	hh = 0
	hi = hh
	hj = 1443
	hk = hh
c2:
	a5 = 0
	az = da
	aA = hi
	aB = c
	aC = f
	aD = hj
	aE = g
	aF = a5
	aG = a5
	aH = a5
	aI = a5
	aJ = a5
	aK = a5
	aL = 0
	aM = hk
	goto n
c3:
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = da
	an = 0
	cJ = an
	cK = db
	cL = c
	cM = f
	aY = g
	cN = an
	cO = an
	cP = an
	cQ = an
	cR = an
	cS = an
	goto e
c1:
	db = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if db != 0 {
		goto c3
	}
	hi = es
	hj = 1442
	hk = 0
	goto c2
cV:
	nZ = m.Env.PyObject_GetAttr(m, o, hl)
	a = m.M
	ao = nZ
	goto cW
cX:
	hn = 0
	ho = Fn648(m, f, ao)
	a = m.M
	if !(hn <= ho) {
		a6 = 0
		co = c
		cp = f
		cq = 1444
		cr = g
		cs = a6
		ct = a6
		cu = a6
		cv = a6
		cw = a6
		cx = a6
		cy = hn
		cz = ao
		goto ac
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hp {
		goto aR
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hq
	if hq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aR:
	if ho == 0 {
		a7 = 0
		b5 = a7
		b6 = a7
		b7 = a7
		b8 = a7
		b9 = a7
		ca = a7
		goto af
	}
	hr = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[3])))
	et = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[18])))
	n1 = *(*int32)(unsafe.Add(a, uint32(et)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, n0, et, n1)
	a = m.M
	if bz == 0 {
		goto c4
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hs {
		J = bz
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hs + 1
	J = bz
aS:
	n5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n6 = m.G43
	if n5 == n6 {
		goto c5
	}
	a8 = 0
	bA = J
	hz = b + 180
	hA = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a8
	d = Fn400(m, bA, hz, hA)
	a = m.M
	if a8 == 0 {
		goto U
	}
	hB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hB {
		goto U
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hC
	if hC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
U:
	hD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hD {
		goto aT
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hE
	if hE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aT:
	hF = 0
	if d != 0 {
		goto c7
	}
	y = c
	z = f
	A = 1445
	B = 0
	C = hF
	goto a
c4:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto c8
	}
	n2 = m.G11
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_GivenExceptionMatches(m, ht, n3)
	a = m.M
	if n4 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	hu = Fn411(m, et)
	a = m.M
	if hu == 0 {
		goto aj
	}
	J = hu
	goto aS
c5:
	eu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < hv {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = hv + 1
c9:
	hw = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < hw {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = hw + 1
da:
	hx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hx {
		goto aU
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hy
	if hy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	a8 = ev
	bA = eu
	hz = b + 176
	hA = 2
	goto c6
c7:
	hG = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[3])))
	ew = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[18])))
	n8 = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, n7, ew, n8)
	a = m.M
	if bB == 0 {
		goto db
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hH {
		K = bB
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hH + 1
	K = bB
aV:
	oc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	od = m.G43
	if oc == od {
		goto dc
	}
	a9 = 0
	bC = K
	hO = b + 180
	hP = -2147483647
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	e = Fn400(m, bC, hO, hP)
	a = m.M
	if a9 == 0 {
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hQ {
		goto V
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hR
	if hR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
V:
	hS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hS {
		goto aW
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hT
	if hT != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aW:
	hU = 0
	if e != 0 {
		goto de
	}
	fC = c
	fD = f
	fE = 1446
	fF = d
	fG = 0
	fH = hU
	goto J
db:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto df
	}
	n9 = m.G11
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_GivenExceptionMatches(m, hI, oa)
	a = m.M
	if ob == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	hJ = Fn411(m, ew)
	a = m.M
	if hJ == 0 {
		goto ak
	}
	K = hJ
	goto aV
dc:
	ex = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < hK {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = hK + 1
dg:
	hL = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < hL {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = hL + 1
dh:
	hM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hM {
		goto aX
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hN
	if hN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aX:
	a9 = ey
	bC = ex
	hO = b + 176
	hP = 2
	goto dd
de:
	oe = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[19])))
	of = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if hW == 0 {
		goto di
	}
	og = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, d, hV)
	a = m.M
	R = og
dj:
	if R != 0 {
		goto dk
	}
	fC = c
	fD = f
	fE = 1447
	fF = d
	fG = e
	fH = hU
	goto J
di:
	oh = m.Env.PyObject_GetAttr(m, d, hV)
	a = m.M
	R = oh
	goto dj
dk:
	oi = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[19])))
	oj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if hY == 0 {
		goto dl
	}
	ok = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, e, hX)
	a = m.M
	ap = ok
dm:
	if ap != 0 {
		goto dn
	}
	fi = 1447
	fj = 0
	fk = R
	goto M
dl:
	ol = m.Env.PyObject_GetAttr(m, e, hX)
	a = m.M
	ap = ol
	goto dm
dn:
	hZ = 0
	h0 = Fn576(m, R, ap)
	a = m.M
	if !(hZ <= h0) {
		fe = ap
		ff = 1447
		fg = hZ
		fh = R
		goto N
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h1 {
		goto aY
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	h3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h3 {
		goto aZ
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = h4
	if h4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	om = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[10])))
	if h0 == 0 {
		goto cC
	}
	on = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if h5 == 0 {
		goto do
	}
	oo = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, d, dc)
	a = m.M
	v = oo
dp:
	if v != 0 {
		goto dq
	}
	y = c
	z = f
	A = 1448
	B = d
	C = e
	goto a
do:
	op = m.Env.PyObject_GetAttr(m, d, dc)
	a = m.M
	v = op
	goto dp
dq:
	oq = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[19])))
	or = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if h7 == 0 {
		goto dr
	}
	os = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, d, h6)
	a = m.M
	S = os
ds:
	h8 = 1448
	h9 = 0
	if S != 0 {
		goto dt
	}
	eH = v
	eI = c
	eJ = f
	eK = h8
	eL = d
	eM = e
	eN = h9
	eO = 0
	goto Q
dr:
	ot = m.Env.PyObject_GetAttr(m, d, h6)
	a = m.M
	S = ot
	goto ds
dt:
	ou = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[19])))
	ov = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if ib == 0 {
		goto du
	}
	ow = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, e, ia)
	a = m.M
	aq = ow
dv:
	if aq == 0 {
		fe = v
		ff = h8
		fg = h9
		fh = S
		goto N
	}
	ic = 0
	ba = Fn395(m, S, aq, ic)
	a = m.M
	if ba != 0 {
		goto dw
	}
	e9 = aq
	fa = v
	fb = 1448
	fc = ic
	fd = S
	goto O
du:
	ox = m.Env.PyObject_GetAttr(m, e, ia)
	a = m.M
	aq = ox
	goto dv
dw:
	id = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < id {
		goto a0
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ie
	if ie != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a0:
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		goto a1
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[20])))
	oA = m.G5
	bb = m.Env.PyNumber_Power(m, oz, ba, oA)
	a = m.M
	if bb != 0 {
		goto cG
	}
	ii = v
	ij = ba
	ik = 1448
	il = f
	im = d
	in = e
	io = 0
	goto cm
cH:
	is = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < is {
		goto a2
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = it
	if it != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a2:
	iu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iu {
		goto a3
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iv
	if iv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a3:
	oB = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[10])))
	oC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(oC)+76))
	if ix == 0 {
		goto dx
	}
	oD = m.T0[ix].(func(*base.Module, int32, int32, int32) int32)(m, d, iw, ar)
	a = m.M
	iy = oD
dy:
	iz = 0
	if iz <= iy {
		goto dz
	}
	dn = ar
	do = 1448
	dp = iz
	goto o
dx:
	oE = m.Env.PyObject_SetAttr(m, d, iw, ar)
	a = m.M
	iy = oE
	goto dy
dz:
	iA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iA {
		goto g
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iB
	if iB == 0 {
		iZ = ar
		goto aD
	}
	goto g
cD:
	oH = m.Env.PyObject_GetAttr(m, e, dc)
	a = m.M
	w = oH
	goto cE
cF:
	oI = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[19])))
	oJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if iE == 0 {
		goto dA
	}
	oK = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, e, iD)
	a = m.M
	T = oK
dB:
	bD = 1450
	iF = 0
	if T != 0 {
		goto dC
	}
	eA = 0
	li = w
	lj = c
	lk = bD
	ll = g
	lm = f
	ln = d
	lo = e
	lp = iF
	lq = eA
	lr = eA
	ls = eA
	goto bW
dA:
	oL = m.Env.PyObject_GetAttr(m, e, iD)
	a = m.M
	T = oL
	goto dB
dC:
	oM = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[19])))
	oN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if iH == 0 {
		goto dD
	}
	oO = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, d, iG)
	a = m.M
	as = oO
dE:
	if as != 0 {
		goto dF
	}
	eB = 0
	dq = T
	dr = w
	ds = c
	dt = bD
	du = g
	dv = f
	dw = d
	dx = e
	dy = iF
	dz = eB
	dA = eB
	dB = eB
	goto v
dD:
	oP = m.Env.PyObject_GetAttr(m, d, iG)
	a = m.M
	as = oP
	goto dE
dF:
	iI = 0
	bc = Fn395(m, T, as, iI)
	a = m.M
	if bc == 0 {
		dd = 0
		bR = T
		bS = as
		bT = w
		bU = c
		bV = bD
		bW = g
		bX = f
		bY = d
		bZ = e
		b0 = iI
		b1 = dd
		b2 = dd
		b3 = dd
		b4 = dd
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iJ {
		goto a4
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iK
	if iK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a4:
	iL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iL {
		goto a5
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iM
	if iM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[20])))
	oS = m.G5
	bd = m.Env.PyNumber_Power(m, oR, bc, oS)
	a = m.M
	if bd == 0 {
		de = 0
		kG = w
		kH = bD
		kI = de
		kJ = de
		kK = de
		kL = de
		kM = bc
		goto aw
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iN {
		goto a6
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iO
	if iO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	at = Fn574(m, w, bd, 1)
	a = m.M
	if at == 0 {
		df = 0
		lu = bd
		lv = w
		lw = bD
		lx = f
		ly = d
		lz = e
		lA = df
		lB = df
		lC = df
		lD = df
		goto al
	}
	iP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iP {
		goto a7
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iQ
	if iQ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a7:
	iR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iR {
		goto a8
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iS
	if iS != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a8:
	oT = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[10])))
	oU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(oU)+76))
	if iU == 0 {
		goto dG
	}
	oV = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, e, iT, at)
	a = m.M
	iV = oV
dH:
	iW = 0
	if iW <= iV {
		goto dI
	}
	fi = 1450
	fj = iW
	fk = at
	goto M
dG:
	oW = m.Env.PyObject_SetAttr(m, e, iT, at)
	a = m.M
	iV = oW
	goto dH
dI:
	iX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iX {
		goto g
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iY
	if iY != 0 {
		goto g
	}
	iZ = at
	goto aD
cz:
	o0 = m.Env.PyObject_GetAttr(m, d, i0)
	a = m.M
	U = o0
	goto cA
cB:
	o1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[10])))
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if i3 == 0 {
		goto dJ
	}
	o3 = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, e, i2)
	a = m.M
	au = o3
dK:
	if au != 0 {
		goto dL
	}
	fi = 1451
	fj = 0
	fk = U
	goto M
dJ:
	o4 = m.Env.PyObject_GetAttr(m, e, i2)
	a = m.M
	au = o4
	goto dK
dL:
	n = m.Env.PyNumber_Divmod(m, U, au)
	a = m.M
	if n == 0 {
		fe = au
		ff = 1451
		fg = 0
		fh = U
		goto N
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i4 {
		goto a9
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i5
	if i5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a9:
	i6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i6 {
		goto ba
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	if i7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ba:
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o5 = m.G21
	if i8 == o5 {
		goto dM
	}
	o6 = m.G20
	if i8 != o6 {
		goto dN
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i9 != 2 {
		bE = i9
		goto bb
	}
	ja = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jb {
		jc = ja
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = jb + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jc = o7
dO:
	eC = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(eC)))
	if jd <= 1073741823 {
		jk = jd
		jl = dg
		eF = eC
		goto bc
	}
	bF = dg
	bG = eC
bd:
	jm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jm {
		i = bF
		j = bG
		goto p
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jn
	if jn == 0 {
		jt = n
		ju = bF
		jv = bG
		goto be
	}
	i = bF
	j = bG
p:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[21])))
	L = Fn383(m, pj)
	a = m.M
	if L != 0 {
		goto dP
	}
	l9 = c
	ma = f
	mb = 1452
	mc = d
	md = e
	me = i
	mf = j
	goto ae
be:
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
	i = ju
	j = jv
	goto p
dQ:
	jo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jo {
		goto bf
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jp
	if jp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bf:
	pf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(pf)+112))
	av = m.T0[eG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if av != 0 {
		goto dR
	}
	kU = 0
	goto ar
bg:
	dn = n
	do = 1451
	dp = 0
	goto o
dN:
	q = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if q != 0 {
		goto dQ
	}
	goto bg
bc:
	*(*int32)(unsafe.Add(a, uint32(eF))) = jk + 1
	bF = jl
	bG = eF
	goto bd
dS:
	dh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ji {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = ji + 1
dT:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	jj = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741824 <= jj {
		bF = dh
		bG = eE
		goto bd
	}
	jk = jj
	jl = dh
	eF = eE
	goto bc
bb:
	if bE < 3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	o8 = m.G1
	o9 = m.G25
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+124907, b+48)
	a = m.M
	goto bg
dM:
	je = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if je == 2 {
		goto dS
	}
	bE = je
	goto bb
dU:
	eD = 0
	jf = 1451
	if bE < eD {
		dn = n
		do = jf
		dp = eD
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	jg = m.G1
	if bE == 1 {
		goto dV
	}
	jh = 30796
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jg + jh
	pc = m.G25
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_Format(m, pd, jg+60307, b+64)
	a = m.M
	dn = n
	do = jf
	dp = eD
	goto o
dV:
	jh = 125401
	goto dW
dR:
	bH = m.T0[eG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bH == 0 {
		kU = 1
		goto ar
	}
	jq = 0
	pg = m.T0[eG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ph = Fn558(m, pg)
	a = m.M
	if !(jq <= ph) {
		e9 = q
		fa = av
		fb = 1451
		fc = jq
		fd = bH
		goto O
	}
	jr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jr {
		i = av
		j = bH
		goto p
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = js
	if js != 0 {
		i = av
		j = bH
		goto p
	}
	jt = q
	ju = av
	jv = bH
	goto be
dP:
	pk = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[16])))
	pl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if jx == 0 {
		goto dX
	}
	pm = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, o, jw)
	a = m.M
	be = pm
dY:
	if be != 0 {
		goto cg
	}
	eH = L
	eI = c
	eJ = f
	eK = 1452
	eL = d
	eM = e
	eN = i
	eO = j
	goto Q
dX:
	pn = m.Env.PyObject_GetAttr(m, o, jw)
	a = m.M
	be = pn
	goto dY
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jy {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jy + 1
dZ:
	jz = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jz {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jz + 1
d0:
	jA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jA {
		goto bh
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jB
	if jB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bh:
	eR = eQ
	bI = eP
	jC = b + 176
	jD = 3
	goto ci
cj:
	jJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pq = m.G21
	if jJ == pq {
		goto d1
	}
	pr = m.G20
	if jJ != pr {
		goto d2
	}
	jK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jK != 2 {
		bJ = jK
		goto bi
	}
	jL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jM {
		jN = jL
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = jM + 1
	ps = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jN = ps
d3:
	eT = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(eT)))
	if jO <= 1073741823 {
		eW = eT
		jV = dj
		jW = jO
		goto bj
	}
	bK = eT
	bL = dj
bk:
	jX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jX {
		V = bK
		l = bL
		goto q
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jY
	if jY == 0 {
		j5 = bK
		j6 = bL
		j7 = p
		goto bl
	}
	V = bK
	l = bL
q:
	pD = m.G31
	if l == pD {
		goto bm
	}
	pE = m.G30
	if l == pE {
		goto bm
	}
	pF = m.G5
	if l != pF {
		goto d4
	}
bm:
	pG = m.G31
	j9 = base.B2i32(l == pG)
d5:
	if j9 != 0 {
		goto d6
	}
	b5 = d
	b6 = e
	b7 = i
	b8 = j
	b9 = l
	ca = V
	goto af
bl:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	V = j5
	l = j6
	goto q
d7:
	jZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jZ {
		goto bn
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = j0
	if j0 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	pA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(pA)+112))
	aw = m.T0[eX].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aw != 0 {
		goto d8
	}
	kP = 0
	goto at
bo:
	e7 = 1452
	e8 = 0
	goto P
d2:
	r = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if r != 0 {
		goto d7
	}
	goto bo
bj:
	*(*int32)(unsafe.Add(a, uint32(eW))) = jW + 1
	bK = eW
	bL = jV
	goto bk
d9:
	dk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	jT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jT {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = jT + 1
ea:
	eV = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jU = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741824 <= jU {
		bK = eV
		bL = dk
		goto bk
	}
	eW = eV
	jV = dk
	jW = jU
	goto bj
bi:
	if bJ < 3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	pt = m.G1
	pu = m.G25
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_Format(m, pv, pt+124907, b)
	a = m.M
	goto bo
d1:
	jP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jP == 2 {
		goto d9
	}
	bJ = jP
	goto bi
eb:
	eU = 0
	jQ = 1452
	if bJ < eU {
		e7 = jQ
		e8 = eU
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	jR = m.G1
	if bJ == 1 {
		goto ec
	}
	jS = 30796
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jR + jS
	px = m.G25
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_Format(m, py, jR+60307, b+16)
	a = m.M
	e7 = jQ
	e8 = eU
	goto P
ec:
	jS = 125401
	goto ed
d8:
	bM = m.T0[eX].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bM == 0 {
		kP = 1
		goto at
	}
	j1 = 0
	pB = m.T0[eX].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	pC = Fn558(m, pB)
	a = m.M
	if !(j1 <= pC) {
		j2 = 0
		az = bM
		aA = aw
		aB = c
		aC = f
		aD = 1452
		aE = g
		aF = d
		aG = e
		aH = i
		aI = j
		aJ = j2
		aK = j2
		aL = j1
		aM = r
		goto n
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j3 {
		V = bM
		l = aw
		goto q
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j4
	if j4 != 0 {
		V = bM
		l = aw
		goto q
	}
	j5 = bM
	j6 = aw
	j7 = r
	goto bl
d4:
	j8 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= j8 {
		j9 = j8
		goto d5
	}
	aO = 0
	aP = c
	aQ = f
	aR = 1453
	aS = d
	aT = e
	aU = i
	aV = j
	aW = l
	aX = V
	goto b
d6:
	pH = m.G5
	if V != pH {
		x = V
		goto W
	}
	pI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pJ = m.G17
	if pI != pJ {
		goto ee
	}
	ka = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ka {
		bN = i
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ka + 1
	bN = i
bp:
	pL = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < kc {
		x = bN
		goto W
	}
	pM = m.G5
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = kd
	if kd != 0 {
		x = bN
		goto W
	}
	pN = m.G5
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
	x = bN
W:
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[12])))
	W = Fn383(m, pP)
	a = m.M
	if W == 0 {
		kO = eS
		goto av
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	pR = m.G43
	if pQ == pR {
		goto ef
	}
	e0 = 0
	ki = b + 176 | 4
	bO = W
	kj = -2147483645
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pT
	ax = Fn400(m, bO, ki, kj)
	a = m.M
	Fn369(m, e0)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kk {
		goto bq
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kl
	if kl != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bq:
	if ax != 0 {
		goto eh
	}
	kO = 0
	goto av
ee:
	pK = m.G5
	kb = m.Env.PyObject_Str(m, i)
	a = m.M
	if kb != 0 {
		bN = kb
		goto bp
	}
	aO = eS
	aP = c
	aQ = f
	aR = 1455
	aS = d
	aT = e
	aU = i
	aV = j
	aW = l
	aX = pK
	goto b
ef:
	eY = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ke {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ke + 1
ei:
	kf = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kf {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kf + 1
ej:
	kg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kg {
		goto br
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kh
	if kh != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
br:
	e0 = eZ
	ki = b + 176
	bO = eY
	kj = 4
	goto eg
eh:
	dl = 1459
	km = 0
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[12])))
	F = Fn383(m, pV)
	a = m.M
	if F == 0 {
		e1 = 0
		dC = e1
		dD = e1
		bg = ax
		dE = c
		dF = dl
		dG = g
		dH = f
		dI = d
		dJ = e
		dK = i
		dL = j
		dM = l
		dN = x
		dO = km
		dP = e1
		goto w
	}
	pW = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[2])))
	pX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(pX)+72))
	if ko == 0 {
		goto ek
	}
	pY = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, h, kn)
	a = m.M
	ay = pY
el:
	if ay != 0 {
		goto em
	}
	kp = 0
	dC = kp
	dD = kp
	bg = ax
	dE = c
	dF = dl
	dG = g
	dH = f
	dI = d
	dJ = e
	dK = i
	dL = j
	dM = l
	dN = x
	dO = km
	dP = F
	goto w
ek:
	pZ = m.Env.PyObject_GetAttr(m, h, kn)
	a = m.M
	ay = pZ
	goto el
em:
	p0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p1 = m.G17
	if p0 != p1 {
		goto en
	}
	kq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kq {
		bf = j
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kq + 1
	bf = j
bs:
	p2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p3 = m.G43
	if p2 == p3 {
		goto eo
	}
	kx = -2147483645
	e4 = 0
	ky = b + 176 | 4
	bP = F
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ay
	e5 = Fn400(m, bP, ky, kx)
	a = m.M
	Fn369(m, e4)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kz {
		goto bt
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kA
	if kA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bt:
	kB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kB {
		goto bu
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kC
	if kC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bu:
	kD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kD {
		goto bv
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kE
	if kE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bv:
	kF = 0
	if e5 != 0 {
		goto ce
	}
	kG = ax
	kH = dl
	kI = i
	kJ = j
	kK = l
	kL = x
	kM = kF
	goto aw
en:
	kr = m.Env.PyObject_Str(m, j)
	a = m.M
	if kr != 0 {
		bf = kr
		goto bs
	}
	ks = 0
	dC = ks
	dD = ks
	bg = ax
	dE = c
	dF = dl
	dG = g
	dH = f
	dI = d
	dJ = e
	dK = i
	dL = j
	dM = l
	dN = x
	dO = ay
	dP = F
	goto w
eo:
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kt {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kt + 1
eq:
	ku = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ku {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = ku + 1
er:
	kv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kv {
		goto bw
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kw
	if kw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bw:
	kx = 4
	e4 = e3
	ky = b + 176
	bP = e2
	goto ep
cf:
	*(*int32)(unsafe.Add(a, uint32(dm)+20)) = e5
	*(*int32)(unsafe.Add(a, uint32(dm)+16)) = ax
	cJ = 0
	cK = dm
	cL = c
	cM = f
	aY = g
	cN = d
	cO = e
	cP = i
	cQ = j
	cR = l
	cS = x
	goto e
cc:
	kT = 125401
	goto cd
b9:
	kY = 125401
	goto ca
bx:
	lU = 0
	bi = o
	bj = c
	bk = f
	bl = 1462
	bm = g
	bn = b5
	bo = b6
	bp = b7
	bq = b8
	br = b9
	bs = ca
	bt = lU
	bu = lU
	goto y
b0:
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL == 0 {
		goto es
	}
	qe = m.G11
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_GivenExceptionMatches(m, lL, qf)
	a = m.M
	if qg == 0 {
		goto bx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	lM = Fn411(m, fl)
	a = m.M
	if lM == 0 {
		goto bx
	}
	bh = lM
	goto ag
b1:
	dT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dT == 0 {
		aO = N
		aP = c
		aQ = f
		aR = 1464
		aS = b5
		aT = b6
		aU = b7
		aV = b8
		aW = b9
		aX = ca
		goto b
	}
	lS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lS {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = lS + 1
et:
	*(*int32)(unsafe.Add(a, uint32(dT)+16)) = N
	lT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lT {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = lT + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(dT)+20)) = N
	cJ = N
	cK = dT
	cL = c
	cM = f
	aY = g
	cN = b5
	cO = b6
	cP = b7
	cQ = b8
	cR = b9
	cS = ca
	goto e
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jr, b, b9, js, ca, cb, cT, cc, cU, cd, cV, ce, cW, cf, jt, ju int32
	var cX, jv, cY, jw, cZ, bs, c0, jx, c1, jy, c2, bt, jz, cg, jA, ch int32
	var bu, c3, c4, bv, c5, ci, cj, ck, c6, cl, c7, jB, c8, jC, c9, cm int32
	var jD, da, jE, db, aO, jF, dc, dd, jG, jH, jI, r, A, T, de, e int32
	var df, dg, dh, jJ, cn, jK, aP, di, dj, jL, jM, jN, dk, H, jO, jP int32
	var co, cp, dl, dm, dn, do, dp, ax, Z, dq, jQ, jR, aa, dr, d, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, bw, dB, dC, jS, dD, jT, cq, jU int32
	var aQ, dE, dF, jV, jW, jX, jY, jZ, dG, I, j0, j1, cr, cs, dH, dI int32
	var dJ, dK, dL, aR, ay, dM, dN, dO, dP, dQ, dR, dS, j2, j3, dT, j4 int32
	var dU, j5, c, j6, j7, dV, j8, dW, j9, ka, ct, kb, kc, dX, kd, dY int32
	var ke, f, kf, dZ, kg, d0, kh, ki, s, d1, d2, kj, kk, kl, km, d3 int32
	var d4, d5, d6, d7, kn, d8, ko, d9, kp, kq, t, kr, ks, kt, ku, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, kv, kw, ej, q, ek, el, kx, ky int32
	var kz, kA, em, en, eo, ep, eq, er, cu, kB, kC, B, es, et, eu, kD int32
	var kE, kF, kG, ev, ew, ex, ey, ez, eA, cv, kH, kI, C, eB, eC, kJ int32
	var kK, kL, kM, eD, eE, eF, eG, eH, eI, cw, kN, kO, D, eJ, eK, eL int32
	var kP, kQ, kR, kS, eM, eN, eO, eP, eQ, eR, bx, kT, kU, E, eS, eT int32
	var kV, kW, kX, kY, eU, eV, eW, eX, eY, eZ, kZ, k0, U, k1, k2, cx int32
	var cy, e0, e1, e2, e3, e4, aS, cz, e5, e6, e7, e8, e9, fa, k3, k4 int32
	var aT, cA, fb, k5, k6, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, h int32
	var fm, cB, k7, k8, V, fn, fo, k9, fp, la, fq, lb, lc, J, cC, fr int32
	var fs, ft, ld, fu, le, fv, lf, lg, ab, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, lh, li, aU, fG, fH, lj, lk, fI, fJ, fK, fL, fM, fN int32
	var ll, lm, ln, lo, fO, fP, fQ, lp, lq, F, lr, fR, ls, fS, lt, lu int32
	var ac, fT, fU, lv, fV, lw, fW, lx, ly, az, lz, lA, cD, cE, fX, fY int32
	var fZ, f0, aV, f1, cF, f2, lB, lC, G, f3, f4, f5, f6, f7, f8, f9 int32
	var lD, lE, cG, ga, gb, gc, lF, gd, cH, lG, lH, i, ge, gf, lI, gg int32
	var lJ, gh, lK, lL, ad, gi, gj, gk, gl, gm, lM, lN, aW, gn, lO, lP int32
	var gp, gq, gr, gs, gt, lQ, gu, lR, gv, lS, lT, ae, gw, aA, gx, gy int32
	var lU, lV, af, gz, gA, lW, gB, lX, gC, lY, lZ, ag, gD, gE, gF, gG int32
	var gH, gI, gJ, l4, l5, aX, gK, l6, l7, gL, gM, gN, gO, gP, gQ, l8 int32
	var gR, l9, gS, ma, mb, aB, mc, md, g, gT, gU, gV, gW, gX, gY, me int32
	var mf, ah, gZ, g0, mg, g1, mh, g2, mi, mj, ai, g3, g4, g5, g6, g7 int32
	var g8, mk, ml, aY, g9, mm, mn, ha, hb, hc, hd, he, mo, hf, mp, hg int32
	var mq, mr, aj, hh, hi, hj, ak, ms, hk, mt, hl, mu, mv, al, hm, hn int32
	var ho, hp, hq, hr, hs, mw, mx, aZ, ht, my, mz, hu, hv, hw, hx, hy int32
	var mA, mB, mC, mD, hz, hA, hB, hC, mE, mF, am, hD, hE, mG, hF, mH int32
	var hG, mI, mJ, an, hH, hI, hJ, hK, hL, hM, hN, hO, hP, mK, mL, a0 int32
	var mM, mN, by, hQ, hR, hS, hT, hU, hV, mO, hW, mP, hX, mQ, mR, W int32
	var mS, hY, mT, hZ, mU, mV, ao, h0, h1, h2, h3, h4, h5, h6, mW, mX int32
	var a1, mY, mZ, bz, h7, h8, h9, ia, ib, ic, id, m0, m1, a2, m2, m3 int32
	var bA, ie, ig, ih, ii, ij, ik, il, m4, m5, a3, im, in, io, ip, iq int32
	var ir, cI, is, it, iu, iv, iw, m6, ix, bB, bC, bD, iy, iz, u, v int32
	var w, x, y, z, iA, iB, bE, bF, bG, bH, bI, bJ, bK, iC, bL, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, cJ, iL, iM, iN, iO, cK, cL, cM, cN int32
	var cO, a4, cP, cQ, cR, cS, iP, iQ, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, iR, iS, a5, a6, a7, a8, a9, ba, bb, bc, K, L, N, O, P int32
	var Q, R, S, iT, iU, bd, be, bf, bg, bh, bi, bj, aC, aD, aE, aF int32
	var aG, aH, aI, iV, iW, iX, j, k, l, n, o, p, iY, X, ap, aq int32
	var ar, as, at, m7, bk, aJ, aK, aL, bl, aM, aN, iZ, bm, bn, bo, bp int32
	var bq, bV, bW, bX, bY, bZ, i0, i1, Y, au, av, aw, i2, i3, i4, i5 int32
	var i6, i7, b0, i8, i9, b1, ja, jb, b2, jc, jd, b3, je, jf, jg, b4 int32
	var m8, m9, na, b5, jh, ji, b6, jj, jk, b7, jl, jm, b8, jn, jo, jp int32
	var br int32
	var jq, nb, nc int64
	_, _, _ = jF, jI, na
	jr = m.G0
	b = jr - 112
	m.G0 = b
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jq
	b9 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = js
	nb = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nc
	if l3 == 0 {
		goto E
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ca < 0 {
		goto o
	}
	if ca == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto bB
	default:
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 67477
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 30796
	jF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bD
	}
	dc = aO + 6360
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	if l2 < 2 {
		goto bF
	}
	dd = 4
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	jG = m.G10
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_Format(m, jH, aO+124823, b)
	a = m.M
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b6 == 0 {
		goto p
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jj {
		goto p
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jk
	if jk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b7 == 0 {
		goto q
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jl {
		goto q
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jm
	if jm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 == 0 {
		goto r
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jn {
		goto r
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jo
	if jo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
r:
	jp = m.G1
	Fn389(m, jp+67458, 2600, jp+2451)
	a = m.M
	br = 0
i:
	m.G0 = b + 112
	return br
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b5 == 0 {
		goto h
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jh {
		goto h
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ji
	if ji != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4 + 67477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4 + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4 + 30796
	m8 = m.G10
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, b4+124823, b+32)
	a = m.M
	goto o
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = de + 1
bH:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = df + 1
bI:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dg + 1
bJ:
	dh = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[3])))
	cn = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[25])))
	jK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cn, jK)
	a = m.M
	if aP == 0 {
		goto bK
	}
	di = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < di {
		H = aP
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = di + 1
	H = aP
K:
	jO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jP = m.G43
	if jO == jP {
		goto bL
	}
	dp = b + 68
	ax = H
	Z = 0
	dq = -2147483647
bM:
	jQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	jR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[26])))
	if aa == 0 {
		dz = ax
		dA = Z
		goto bN
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr + 1
bO:
	d = m.Env.PyObject_Vectorcall(m, ax, dp, dq, aa)
	a = m.M
	if Z == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	du = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < du {
		goto L
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dv
	if dv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	if d != 0 {
		goto bP
	}
	dy = 0
	dz = dy
	dA = dy
bN:
	bw = 0
	cK = bw
	cL = r
	cM = A
	cN = dz
	cO = bw
	a4 = dA
	cP = T
	cQ = 2605
	cR = bw
	cS = bw
bQ:
	if a4 == 0 {
		goto t
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iP {
		goto t
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iQ
	if iQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	if cN == 0 {
		a5 = cK
		a6 = cL
		a7 = cM
		a8 = cO
		a9 = cP
		ba = cQ
		bb = cR
		bc = cS
		goto u
	}
	bM = cK
	bN = cL
	bO = cM
	bP = cN
	bQ = cO
	bR = cP
	bS = cQ
	bT = cR
	bU = cS
bR:
	iR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iR {
		a5 = bM
		a6 = bN
		a7 = bO
		a8 = bQ
		a9 = bR
		ba = bS
		bb = bT
		bc = bU
		goto u
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iS
	if iS != 0 {
		a5 = bM
		a6 = bN
		a7 = bO
		a8 = bQ
		a9 = bR
		ba = bS
		bb = bT
		bc = bU
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a5 = bM
	a6 = bN
	a7 = bO
	a8 = bQ
	a9 = bR
	ba = bS
	bb = bT
	bc = bU
u:
	if bb == 0 {
		bd = a5
		be = a6
		bf = a7
		bg = a8
		bh = a9
		bi = ba
		bj = bc
		goto v
	}
	K = a5
	L = a6
	N = a7
	O = a8
	P = a9
	Q = ba
	R = bb
	S = bc
d:
	iT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iT {
		bd = K
		be = L
		bf = N
		bg = O
		bh = P
		bi = Q
		bj = S
		goto v
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iU
	if iU != 0 {
		bd = K
		be = L
		bf = N
		bg = O
		bh = P
		bi = Q
		bj = S
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bd = K
	be = L
	bf = N
	bg = O
	bh = P
	bi = Q
	bj = S
v:
	if bj == 0 {
		j = bd
		k = be
		l = bf
		n = bg
		o = bh
		p = bi
		goto a
	}
	aC = bd
	aD = be
	aE = bf
	aF = bg
	aG = bh
	aH = bi
	aI = bj
w:
	iV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iV {
		j = aC
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		goto a
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iW
	if iW != 0 {
		j = aC
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	j = aC
	k = aD
	l = aE
	n = aF
	o = aG
	p = aH
a:
	iY = m.G1
	Fn389(m, iY+67458, p, iY+2451)
	a = m.M
	X = j
	ap = 0
	aq = k
	ar = l
	as = n
	at = o
f:
	if X == 0 {
		bm = ap
		bn = aq
		bo = ar
		bp = as
		bq = at
		goto x
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(X)))
	bk = X
	aJ = ap
	aK = aq
	aL = ar
	bl = m7
	aM = as
	aN = at
y:
	if 1073741823 < bl {
		bm = aJ
		bn = aK
		bo = aL
		bp = aM
		bq = aN
		goto x
	}
	iZ = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iZ
	if iZ != 0 {
		bm = aJ
		bn = aK
		bo = aL
		bp = aM
		bq = aN
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bm = aJ
	bn = aK
	bo = aL
	bp = aM
	bq = aN
x:
	if bp == 0 {
		Y = bm
		au = bn
		av = bo
		aw = bq
		goto j
	}
	bV = bm
	bW = bn
	bX = bo
	bY = bp
	bZ = bq
bS:
	i0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < i0 {
		Y = bV
		au = bW
		av = bX
		aw = bZ
		goto j
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = i1
	if i1 != 0 {
		Y = bV
		au = bW
		av = bX
		aw = bZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	Y = bV
	au = bW
	av = bX
	aw = bZ
j:
	i2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i2 {
		goto N
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i3
	if i3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	i4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i4 {
		goto O
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i5
	if i5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	i6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i6 {
		goto P
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i7
	if i7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b1 == 0 {
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ja {
		goto A
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jb
	if jb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b2 == 0 {
		goto B
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jc {
		goto B
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jd
	if jd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b3 == 0 {
		br = Y
		goto i
	}
	je = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < je {
		br = Y
		goto i
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jf
	if jf != 0 {
		br = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	br = Y
	goto i
E:
	ch = 0
	switch l2 + -2 {
	case 0:
		ci = ch
		cj = ch
		goto Q
	case 1:
		c4 = ch
		goto R
	case 2:
		goto bT
	default:
		goto bC
	}
F:
	cf = 0
	jt = m.G1
	ju = Fn526(m, l3, l1+l2<<2, b+64, cf, b+96, l2, ca, jt+67477, cf)
	a = m.M
	if ju < cf {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX != 0 {
		bs = cX
		goto bU
	}
	jv = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < cY {
		goto bV
	}
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(jw))) = cY + 1
bV:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	bs = cZ
bU:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c0 != 0 {
		bt = c0
		goto bW
	}
	jx = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < c1 {
		goto bX
	}
	jy = m.G5
	*(*int32)(unsafe.Add(a, uint32(jy))) = c1 + 1
bX:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	bt = c2
bW:
	if 1 < uint32(l2) {
		r = bs
		A = bt
		goto e
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if jz == 0 {
		jg = l2
		goto J
	}
	cg = l2 + 1
	if cg == 2 {
		r = bs
		A = bt
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b+96+cg<<2)))
	if jA == 0 {
		jg = cg
		goto J
	}
	r = bs
	A = bt
	goto e
G:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cW {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cW + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	goto F
H:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cV {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cV + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	goto G
I:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cU {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = cU + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	goto H
bB:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cT {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = cT + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	goto I
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < c6 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = c6 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < c7 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = c7 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	if ci != 0 {
		cm = ci
		goto b4
	}
	jB = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < c8 {
		goto b5
	}
	jC = m.G5
	*(*int32)(unsafe.Add(a, uint32(jC))) = c8 + 1
b5:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	cm = c9
b4:
	if cj != 0 {
		r = cm
		A = cj
		goto e
	}
	jD = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < da {
		goto b6
	}
	jE = m.G5
	*(*int32)(unsafe.Add(a, uint32(jE))) = da + 1
b6:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	r = cm
	A = db
	goto e
R:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c5 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c5 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	ci = bv
	cj = c4
	goto Q
bT:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c3 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	c4 = bu
	goto R
bD:
	dc = aO + 7330
	goto bE
bF:
	dd = 2
	goto bG
S:
	iX = 0
	j = iX
	k = r
	l = A
	n = iX
	o = T
	p = 2605
	goto a
bK:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto b9
	}
	jL = m.G11
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, dj, jM)
	a = m.M
	if jN == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dk = Fn411(m, cn)
	a = m.M
	if dk == 0 {
		goto S
	}
	H = dk
	goto K
bL:
	co = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dl {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dl + 1
ca:
	dm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dm + 1
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	dp = b + 64
	ax = co
	Z = cp
	dq = 2
	goto bM
bP:
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	jS = m.G5
	if A != jS {
		c = A
		goto cc
	}
	dD = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3])))
	cq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[27])))
	jU = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jT, cq, jU)
	a = m.M
	if aQ == 0 {
		goto cd
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dE {
		I = aQ
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dE + 1
	I = aQ
V:
	j0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j1 = m.G43
	if j0 == j1 {
		goto ce
	}
	dL = b + 68
	aR = I
	ay = 0
	dM = -2147483648
cf:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	dO = Fn400(m, aR, dL, dM)
	a = m.M
	if ay == dN {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	dR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dR {
		goto W
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dS
	if dS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
W:
	j2 = m.G5
	if dO == 0 {
		cJ = j2
		goto D
	}
	j3 = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < dT {
		goto X
	}
	j4 = m.G5
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = dU
	if dU != 0 {
		goto X
	}
	j5 = m.G5
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
X:
	c = dO
cc:
	j6 = m.G5
	if r != j6 {
		f = r
		goto Y
	}
	j7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[15])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if dW == 0 {
		goto cg
	}
	j9 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	ct = j9
ch:
	kb = m.G5
	if ct != 0 {
		goto ci
	}
	iL = kb
	iM = c
	iN = 2610
cj:
	iO = 0
	j = iO
	k = iL
	l = iM
	n = iO
	o = d
	p = iN
	goto a
D:
	iL = r
	iM = cJ
	iN = 2608
	goto cj
cd:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto ck
	}
	jV = m.G11
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.G5
	jY = m.Env.PyErr_GivenExceptionMatches(m, dF, jW)
	a = m.M
	if jY == 0 {
		cJ = jX
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	jZ = m.G5
	dG = Fn411(m, cq)
	a = m.M
	if dG == 0 {
		cJ = jZ
		goto D
	}
	I = dG
	goto V
ce:
	cr = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dH {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dH + 1
cl:
	dI = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dI {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dI + 1
cm:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dJ {
		goto Z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dK
	if dK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	dL = b + 64
	aR = cr
	ay = cs
	dM = 1
	goto cf
Y:
	kf = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[28])))
	kg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if d0 == 0 {
		goto cn
	}
	kh = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, e, dZ)
	a = m.M
	s = kh
co:
	d1 = 2612
	d2 = 0
	if s != 0 {
		goto cp
	}
	j = 0
	k = f
	l = c
	n = d2
	o = d
	p = d1
	goto a
cg:
	ka = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	ct = ka
	goto ch
ci:
	kc = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < dX {
		goto aa
	}
	kd = m.G5
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = dY
	if dY != 0 {
		goto aa
	}
	ke = m.G5
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
aa:
	f = ct
	goto Y
cn:
	ki = m.Env.PyObject_GetAttr(m, e, dZ)
	a = m.M
	s = ki
	goto co
cp:
	kj = m.G31
	if s == kj {
		goto ab
	}
	kk = m.G30
	if s == kk {
		goto ab
	}
	kl = m.G5
	if s != kl {
		goto cq
	}
ab:
	km = m.G31
	d5 = base.B2i32(s == km)
cr:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto ac
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if d5 != 0 {
		goto ad
	}
	kn = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[28])))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if d9 == 0 {
		goto cs
	}
	kp = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, d, d8)
	a = m.M
	t = kp
ct:
	if t != 0 {
		goto cu
	}
	j = 0
	k = f
	l = c
	n = d2
	o = d
	p = d1
	goto a
ae:
	iJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iJ {
		goto af
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iK
	if iK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
af:
	cK = iC
	cL = f
	cM = c
	cN = iD
	cO = iI
	a4 = iE
	cP = d
	cQ = iF
	cR = iG
	cS = iH
	goto bQ
k:
	iC = bE
	bL = bF
	iD = bG
	iE = bH
	iF = bI
	iG = bJ
	iH = 0
	iI = bK
	goto ae
ag:
	iB = 0
	bE = h
	bF = V
	bG = iB
	bH = iB
	bI = cC
	bJ = J
	bK = fs
	goto k
ah:
	j = h
	k = f
	l = c
	n = 0
	o = d
	p = 2629
	goto a
b:
	iA = 0
	bE = v
	bF = w
	bG = iA
	bH = x
	bI = y
	bJ = iA
	bK = z
	goto k
c:
	j = g
	k = f
	l = c
	n = i
	o = d
	p = u
	goto a
ai:
	aC = g
	aD = f
	aE = c
	aF = i
	aG = d
	aH = iy
	aI = iz
	goto w
l:
	K = g
	L = f
	N = c
	O = i
	P = d
	Q = bB
	R = bC
	S = bD
	goto d
aj:
	aC = g
	aD = f
	aE = c
	aF = i
	aG = d
	aH = ix
	aI = c
	goto w
ak:
	m6 = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = g
	aJ = iw
	aK = f
	aL = c
	bl = m6
	aM = i
	aN = d
	goto y
al:
	u = 2644
	goto c
am:
	bB = 2644
	bC = iv
	bD = 0
	goto l
an:
	v = g
	w = c
	x = 0
	y = iu
	z = i
	goto b
ao:
	bk = cI
	aJ = cI
	aK = f
	aL = c
	bl = is
	aM = it
	aN = d
	goto y
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
cv:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	V = m.Env.PyObject_VectorcallMethod(m, k8, b+64, int32(-2147483647), cB)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fn {
		goto aq
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fo
	if fo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if V != 0 {
		goto cw
	}
	j = h
	k = f
	l = c
	n = cB
	o = d
	p = 2624
	goto a
ad:
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ei {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ej = 0
	q = m.Env.PyObject_VectorcallMethod(m, kw, b+64, int32(-2147483645), ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ek {
		goto ar
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = el
	if el != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	if q != 0 {
		goto cy
	}
	j = 0
	k = f
	l = c
	n = ej
	o = d
	p = 2613
	goto a
as:
	eh = 0
	v = ef
	w = eg
	x = eh
	y = 2612
	z = eh
	goto b
cq:
	d3 = 0
	d4 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if d4 < d3 {
		ef = d3
		eg = s
		goto as
	}
	d5 = d4
	goto cr
cs:
	kq = m.Env.PyObject_GetAttr(m, d, d8)
	a = m.M
	t = kq
	goto ct
cu:
	kr = m.G31
	if t == kr {
		goto at
	}
	ks = m.G30
	if t == ks {
		goto at
	}
	kt = m.G5
	if t != kt {
		goto cz
	}
at:
	ku = m.G31
	ec = base.B2i32(t == ku)
cA:
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	if ec != 0 {
		goto ad
	}
	h = 0
	goto ap
cz:
	ea = 0
	eb = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eb < ea {
		ef = ea
		eg = t
		goto as
	}
	ec = eb
	goto cA
cy:
	kx = m.G31
	if q == kx {
		goto av
	}
	ky = m.G30
	if q == ky {
		goto av
	}
	kz = m.G5
	if q != kz {
		goto cB
	}
av:
	kA = m.G31
	eo = base.B2i32(q == kA)
cC:
	if eo == 0 {
		goto cD
	}
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if ep <= 1073741823 {
		goto cE
	}
	Y = q
	au = f
	av = c
	aw = d
	goto j
cB:
	em = 0
	en = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if em <= en {
		eo = en
		goto cC
	}
	j = q
	k = f
	l = c
	n = em
	o = d
	p = 2614
	goto a
cD:
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = er + 1
cF:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	B = m.Env.PyObject_VectorcallMethod(m, kC, b+64, int32(-2147483647), cu)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto aw
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	eu = 2617
	if B == 0 {
		j = q
		k = f
		l = c
		n = cu
		o = d
		p = eu
		goto a
	}
	kD = m.G31
	if B == kD {
		goto ax
	}
	kE = m.G30
	if B == kE {
		goto ax
	}
	kF = m.G5
	if B != kF {
		goto cG
	}
ax:
	kG = m.G31
	ex = base.B2i32(B == kG)
cH:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto ay
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	if ex != 0 {
		goto cI
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eA {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eA + 1
cJ:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, kI, b+64, int32(-2147483647), cv)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto az
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	if C == 0 {
		j = q
		k = f
		l = c
		n = cv
		o = d
		p = eu
		goto a
	}
	kJ = m.G31
	if C == kJ {
		goto aA
	}
	kK = m.G30
	if C == kK {
		goto aA
	}
	kL = m.G5
	if C != kL {
		goto cK
	}
aA:
	kM = m.G31
	eF = base.B2i32(C == kM)
cL:
	eG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eG {
		goto aB
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eH
	if eH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	if eF == 0 {
		h = q
		goto ap
	}
cI:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eI + 1
cM:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	D = m.Env.PyObject_VectorcallMethod(m, kO, b+64, int32(-2147483647), cw)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	eL = 2618
	if D == 0 {
		j = q
		k = f
		l = c
		n = cw
		o = d
		p = eL
		goto a
	}
	kP = m.G31
	if D == kP {
		goto aD
	}
	kQ = m.G30
	if D == kQ {
		goto aD
	}
	kR = m.G5
	if D != kR {
		goto cN
	}
aD:
	kS = m.G31
	eO = base.B2i32(D == kS)
cO:
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	if eO == 0 {
		goto aF
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eR {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eR + 1
cP:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	E = m.Env.PyObject_VectorcallMethod(m, kU, b+64, int32(-2147483647), bx)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eS {
		goto aG
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eT
	if eT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	if E == 0 {
		j = q
		k = f
		l = c
		n = bx
		o = d
		p = eL
		goto a
	}
	kV = m.G31
	if E == kV {
		goto aH
	}
	kW = m.G30
	if E == kW {
		goto aH
	}
	kX = m.G5
	if E != kX {
		goto cQ
	}
aH:
	kY = m.G31
	eW = base.B2i32(E == kY)
cR:
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto aI
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	if eW == 0 {
		goto aF
	}
	eZ = 2619
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[31])))
	U = Fn383(m, k0)
	a = m.M
	if U == 0 {
		j = q
		k = f
		l = c
		n = bx
		o = d
		p = eZ
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	k2 = m.G43
	if k1 == k2 {
		goto cS
	}
	e4 = b + 68
	aS = U
	cz = 0
	e5 = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	e6 = Fn400(m, aS, e4, e5)
	a = m.M
	Fn369(m, cz)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e7 {
		goto aJ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e8
	if e8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	e9 = 0
	if e6 != 0 {
		X = q
		ap = e6
		aq = f
		ar = c
		as = e9
		at = d
		goto f
	}
	j = q
	k = f
	l = c
	n = e9
	o = d
	p = eZ
	goto a
cE:
	eq = ep + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	cI = q
	is = eq
	it = 0
	goto ao
aK:
	v = q
	w = fk
	x = 0
	y = 2617
	z = fl
	goto b
cG:
	ev = 0
	ew = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if ew < ev {
		fk = B
		fl = ev
		goto aK
	}
	ex = ew
	goto cH
cK:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if eE < eD {
		fk = C
		fl = eD
		goto aK
	}
	eF = eE
	goto cL
aL:
	v = q
	w = fi
	x = 0
	y = 2618
	z = fj
	goto b
cN:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eN < eM {
		fi = D
		fj = eM
		goto aL
	}
	eO = eN
	goto cO
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
cU:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[32])))
	aT = Fn383(m, k4)
	a = m.M
	if aT != 0 {
		goto cV
	}
	cA = 0
	bM = q
	bN = f
	bO = c
	bP = c
	bQ = cA
	bR = d
	bS = 2620
	bT = cA
	bU = cA
	goto bR
cQ:
	eU = 0
	eV = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if eV < eU {
		fi = E
		fj = eU
		goto aL
	}
	eW = eV
	goto cR
cS:
	cx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < e0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = e0 + 1
cW:
	e1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e1 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e1 + 1
cX:
	e2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e2 {
		goto aM
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e3
	if e3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	e4 = b + 64
	aS = cx
	cz = cy
	e5 = 2
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	fb = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fc = m.Env.PyObject_VectorcallMethod(m, k6, b+64, int32(-2147483645), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto aN
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fe
	if fe != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	ff = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ff {
		goto aO
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fg
	if fg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aO:
	fh = 0
	if fc != 0 {
		X = q
		ap = fc
		aq = f
		ar = c
		as = fh
		at = d
		goto f
	}
	j = q
	k = f
	l = c
	n = fh
	o = d
	p = 2620
	goto a
cw:
	k9 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[8])))
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if fq == 0 {
		goto cY
	}
	lb = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, d, fp)
	a = m.M
	J = lb
cZ:
	cC = 2624
	if J != 0 {
		goto c0
	}
	fr = 0
	v = h
	w = V
	x = fr
	y = cC
	z = fr
	goto b
cY:
	lc = m.Env.PyObject_GetAttr(m, d, fp)
	a = m.M
	J = lc
	goto cZ
c0:
	fs = 0
	ft = Fn648(m, V, J)
	a = m.M
	if ft < fs {
		goto ag
	}
	if ft != 0 {
		goto c1
	}
	fA = 1
c2:
	fB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fB {
		goto aP
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fC
	if fC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		goto aQ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	if fA == 0 {
		goto c3
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fF + 1
c4:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[32])))
	aU = Fn383(m, li)
	a = m.M
	if aU != 0 {
		goto c5
	}
	fG = 0
	v = h
	w = c
	x = fG
	y = 2625
	z = fG
	goto b
c1:
	ld = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[34])))
	le = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fv == 0 {
		goto c6
	}
	lf = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, c, fu)
	a = m.M
	ab = lf
c7:
	if ab == 0 {
		goto ag
	}
	fw = 0
	fx = Fn648(m, J, ab)
	a = m.M
	if fw <= fx {
		goto c8
	}
	bE = h
	bF = V
	bG = ab
	bH = 0
	bI = cC
	bJ = J
	bK = fw
	goto k
c6:
	lg = m.Env.PyObject_GetAttr(m, c, fu)
	a = m.M
	ab = lg
	goto c7
c8:
	fy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fy {
		goto aR
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fz
	if fz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	fA = base.B2i32(fx == 0)
	goto c2
c3:
	ll = m.G31
	if e == ll {
		goto aS
	}
	lm = m.G30
	if e == lm {
		goto aS
	}
	ln = m.G5
	if e != ln {
		goto c9
	}
aS:
	lo = m.G31
	fQ = base.B2i32(e == lo)
da:
	if fQ != 0 {
		goto db
	}
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[12])))
	F = Fn383(m, lq)
	a = m.M
	if F == 0 {
		goto ah
	}
	lr = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[2])))
	ls = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fS == 0 {
		goto dc
	}
	lt = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, e, fR)
	a = m.M
	ac = lt
dd:
	fT = 2629
	fU = 0
	if ac != 0 {
		goto de
	}
	v = h
	w = F
	x = 0
	y = fT
	z = fU
	goto b
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	fH = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fI = m.Env.PyObject_VectorcallMethod(m, lk, b+64, int32(-2147483645), int32(0))
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto aT
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fK
	if fK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fL {
		goto aU
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fM
	if fM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aU:
	fN = 0
	if fI != 0 {
		X = h
		ap = fI
		aq = f
		ar = c
		as = fN
		at = d
		goto f
	}
	j = h
	k = f
	l = c
	n = fN
	o = d
	p = 2625
	goto a
c9:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto da
	}
	j = h
	k = f
	l = c
	n = fO
	o = d
	p = 2628
	goto a
db:
	gd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gd {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gd + 1
df:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	i = m.Env.PyObject_VectorcallMethod(m, lH, b+64, int32(-2147483647), cH)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ge {
		goto aV
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	if i != 0 {
		goto dg
	}
	j = h
	k = f
	l = c
	n = cH
	o = d
	p = 2632
	goto a
dc:
	lu = m.Env.PyObject_GetAttr(m, e, fR)
	a = m.M
	ac = lu
	goto dd
de:
	lv = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[8])))
	lw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fW == 0 {
		goto dh
	}
	lx = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, d, fV)
	a = m.M
	az = lx
di:
	if az == 0 {
		v = h
		w = F
		x = ac
		y = fT
		z = fU
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lA = m.G43
	if lz == lA {
		goto dj
	}
	aV = F
	f1 = b + 64 | 4
	cF = 0
	f2 = -2147483645
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	G = Fn400(m, aV, f1, f2)
	a = m.M
	Fn369(m, cF)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f3 {
		goto aW
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f4
	if f4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	f5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f5 {
		goto aX
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f6
	if f6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	f7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f7 {
		goto aY
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f8
	if f8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aY:
	if G == 0 {
		goto ah
	}
	Fn369(m, h)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f9 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f9 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	cG = 0
	ga = m.Env.PyObject_VectorcallMethod(m, lE, b+64, int32(-2147483646), cG)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gb {
		goto aZ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gc
	if gc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	if ga == 0 {
		goto dm
	}
	lF = *(*int32)(unsafe.Add(a, uint32(G)))
	bk = G
	aJ = ga
	aK = f
	aL = c
	bl = lF
	aM = cG
	aN = d
	goto y
dh:
	ly = m.Env.PyObject_GetAttr(m, d, fV)
	a = m.M
	az = ly
	goto di
dj:
	cD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fX + 1
dn:
	fY = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fY + 1
do:
	fZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fZ {
		goto a0
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f0
	if f0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	aV = cD
	f1 = b + 64
	cF = cE
	f2 = 4
	goto dk
dm:
	j = G
	k = f
	l = c
	n = cG
	o = d
	p = 2630
	goto a
dg:
	lI = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[34])))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if gh == 0 {
		goto dp
	}
	lK = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, c, gg)
	a = m.M
	ad = lK
dq:
	if ad != 0 {
		goto dr
	}
	j = h
	k = f
	l = c
	n = i
	o = d
	p = 2633
	goto a
dp:
	lL = m.Env.PyObject_GetAttr(m, c, gg)
	a = m.M
	ad = lL
	goto dq
dr:
	gi = 0
	gj = Fn561(m, i, ad)
	a = m.M
	if !(gi <= gj) {
		K = h
		L = f
		N = c
		O = i
		P = d
		Q = 2633
		R = ad
		S = gi
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a1:
	if gj == 0 {
		goto ds
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gm {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gm + 1
dt:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[32])))
	aW = Fn383(m, lN)
	a = m.M
	if aW != 0 {
		goto du
	}
	v = h
	w = c
	x = 0
	y = 2634
	z = i
	goto b
ds:
	lQ = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[8])))
	lR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if gv == 0 {
		goto dv
	}
	lS = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, d, gu)
	a = m.M
	ae = lS
dw:
	if ae != 0 {
		goto dx
	}
	j = h
	k = f
	l = c
	n = i
	o = d
	p = 2636
	goto a
du:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	gn = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gp = m.Env.PyObject_VectorcallMethod(m, lP, b+64, int32(-2147483645), int32(0))
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	gs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gs {
		goto a3
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gt
	if gt != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a3:
	if gp != 0 {
		X = h
		ap = gp
		aq = f
		ar = c
		as = i
		at = d
		goto f
	}
	j = h
	k = f
	l = c
	n = i
	o = d
	p = 2634
	goto a
dv:
	lT = m.Env.PyObject_GetAttr(m, d, gu)
	a = m.M
	ae = lT
	goto dw
dx:
	gw = 0
	aA = Fn395(m, i, ae, gw)
	a = m.M
	if aA == 0 {
		K = h
		L = f
		N = c
		O = i
		P = d
		Q = 2636
		R = ae
		S = gw
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto a4
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[38])))
	af = Fn549(m, aA, lV, 1, 0)
	a = m.M
	if af == 0 {
		aC = h
		aD = f
		aE = c
		aF = i
		aG = d
		aH = 2636
		aI = aA
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	lW = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[16])))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if gC == 0 {
		goto dy
	}
	lY = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	ag = lY
dz:
	gD = 2636
	if ag != 0 {
		goto dA
	}
	K = h
	L = f
	N = c
	O = i
	P = d
	Q = gD
	R = af
	S = 0
	goto d
dy:
	lZ = m.Env.PyObject_GetAttr(m, c, gB)
	a = m.M
	ag = lZ
	goto dz
dA:
	gE = Fn561(m, af, ag)
	a = m.M
	if !(0 <= gE) {
		K = h
		L = f
		N = c
		O = i
		P = d
		Q = gD
		R = af
		S = ag
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto a6
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a6:
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	if gE == 0 {
		goto dB
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gJ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gJ + 1
dC:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[32])))
	aX = Fn383(m, l5)
	a = m.M
	if aX != 0 {
		goto dD
	}
	K = h
	L = f
	N = c
	O = i
	P = d
	Q = 2637
	R = c
	S = 0
	goto d
dB:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gQ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gQ + 1
dE:
	l8 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[8])))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if gS == 0 {
		goto dF
	}
	ma = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, d, gR)
	a = m.M
	aB = ma
dG:
	if aB != 0 {
		goto dH
	}
	v = h
	w = e
	x = 0
	y = 2640
	z = i
	goto b
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	gK = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gL = m.Env.PyObject_VectorcallMethod(m, l7, b+64, int32(-2147483645), int32(0))
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gM {
		goto a8
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gN
	if gN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	gO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gO {
		goto a9
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gP
	if gP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a9:
	if gL != 0 {
		X = h
		ap = gL
		aq = f
		ar = c
		as = i
		at = d
		goto f
	}
	j = h
	k = f
	l = c
	n = i
	o = d
	p = 2637
	goto a
dF:
	mb = m.Env.PyObject_GetAttr(m, d, gR)
	a = m.M
	aB = mb
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, md, b+64, int32(-2147483645), int32(0))
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gT {
		goto ba
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gU
	if gU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ba:
	gV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gV {
		goto bb
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gW
	if gW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bb:
	if g == 0 {
		j = h
		k = f
		l = c
		n = i
		o = d
		p = 2640
		goto a
	}
	Fn369(m, h)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gX {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gX + 1
dI:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gY
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ah = m.Env.PyObject_VectorcallMethod(m, mf, b+64, int32(-2147483647), gY)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gZ {
		goto bc
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g0
	if g0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bc:
	if ah == 0 {
		u = 2641
		goto c
	}
	mg = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[34])))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if g2 == 0 {
		goto dJ
	}
	mi = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	ai = mi
dK:
	if ai != 0 {
		goto dL
	}
	iy = 2641
	iz = ah
	goto ai
dJ:
	mj = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	ai = mj
	goto dK
dL:
	g3 = Fn561(m, ah, ai)
	a = m.M
	if !(0 <= g3) {
		bB = 2641
		bC = ai
		bD = ah
		goto l
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g4 {
		goto bd
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g5
	if g5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	g6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g6 {
		goto be
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g7
	if g7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
be:
	if g3 == 0 {
		goto dM
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g8 + 1
dN:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[32])))
	aY = Fn383(m, ml)
	a = m.M
	if aY != 0 {
		goto dO
	}
	ix = 2642
	goto aj
dM:
	mo = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[40])))
	mp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if hg == 0 {
		goto dP
	}
	mq = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, g, hf)
	a = m.M
	aj = mq
dQ:
	if aj == 0 {
		goto al
	}
	hh = m.Env.PyObject_Size(m, aj)
	a = m.M
	if hh == -1 {
		iv = aj
		goto am
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bf:
	ak = m.Env.PyLong_FromSsize_t(m, hh)
	a = m.M
	if ak == 0 {
		goto al
	}
	ms = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[16])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if hl == 0 {
		goto dR
	}
	mu = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, c, hk)
	a = m.M
	al = mu
dS:
	if al == 0 {
		iv = ak
		goto am
	}
	hm = 0
	hn = Fn677(m, ak, al)
	a = m.M
	if hm <= hn {
		goto dT
	}
	bE = g
	bF = al
	bG = 0
	bH = hm
	bI = 2644
	bJ = ak
	bK = i
	goto k
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	g9 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ha = m.Env.PyObject_VectorcallMethod(m, mn, b+64, int32(-2147483645), int32(0))
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto bg
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	hd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hd {
		goto bh
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = he
	if he != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bh:
	if ha != 0 {
		iw = ha
		goto ak
	}
	u = 2642
	goto c
dP:
	mr = m.Env.PyObject_GetAttr(m, g, hf)
	a = m.M
	aj = mr
	goto dQ
dR:
	mv = m.Env.PyObject_GetAttr(m, c, hk)
	a = m.M
	al = mv
	goto dS
dT:
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ho {
		goto bi
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hp
	if hp != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bi:
	hq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hq {
		goto bj
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hr
	if hr != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bj:
	if hn == 0 {
		goto dU
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hs {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hs + 1
dV:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[32])))
	aZ = Fn383(m, mx)
	a = m.M
	if aZ != 0 {
		goto dW
	}
	bB = 2645
	bC = c
	bD = 0
	goto l
dU:
	mA = m.G31
	if g == mA {
		goto bk
	}
	mB = m.G30
	if g == mB {
		goto bk
	}
	mC = m.G5
	if g != mC {
		goto dX
	}
bk:
	mD = m.G31
	hA = base.B2i32(g == mD)
dY:
	if hA == 0 {
		goto g
	}
	hB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hB {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hB + 1
dZ:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hC
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	am = m.Env.PyObject_VectorcallMethod(m, mF, b+64, int32(-2147483647), hC)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hD {
		goto bl
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hE
	if hE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bl:
	if am == 0 {
		goto bm
	}
	mG = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[41])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if hG == 0 {
		goto d0
	}
	mI = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, c, hF)
	a = m.M
	an = mI
d1:
	hH = 2649
	hI = 0
	if an != 0 {
		goto d2
	}
	v = g
	w = am
	x = hI
	y = hH
	z = i
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	ht = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hu = m.Env.PyObject_VectorcallMethod(m, mz, b+64, int32(-2147483645), int32(0))
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hv {
		goto bn
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hw
	if hw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	hx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hx {
		goto bo
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy
	if hy != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bo:
	if hu != 0 {
		iw = hu
		goto ak
	}
	u = 2645
	goto c
g:
	mO = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[8])))
	mP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if hX == 0 {
		goto d3
	}
	mQ = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, g, hW)
	a = m.M
	W = mQ
d4:
	if W != 0 {
		goto d5
	}
	u = 2651
	goto c
d0:
	mJ = m.Env.PyObject_GetAttr(m, c, hF)
	a = m.M
	an = mJ
	goto d1
bm:
	u = 2649
	goto c
dX:
	hz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if hz < 0 {
		goto bm
	}
	hA = hz
	goto dY
d2:
	hJ = Fn575(m, am, an)
	a = m.M
	if !(0 <= hJ) {
		hK = 0
		iC = g
		bL = am
		iD = hK
		iE = hI
		iF = hH
		iG = hK
		iH = an
		iI = i
		goto ae
	}
	hL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hL {
		goto bp
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hM
	if hM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bp:
	hN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hN {
		goto bq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hO
	if hO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bq:
	if hJ == 0 {
		goto g
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hP {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hP + 1
d6:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[42])))
	a0 = Fn383(m, mL)
	a = m.M
	if a0 == 0 {
		iu = 2650
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	by = m.Env.PyObject_VectorcallMethod(m, mN, b+64, int32(-2147483646), int32(0))
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hQ {
		goto br
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hR
	if hR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
br:
	hS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hS {
		goto bs
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hT
	if hT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bs:
	if by == 0 {
		u = 2650
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hU {
		goto g
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hV
	if hV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
d3:
	mR = m.Env.PyObject_GetAttr(m, g, hW)
	a = m.M
	W = mR
	goto d4
d5:
	mS = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[8])))
	mT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if hZ == 0 {
		goto d7
	}
	mU = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, e, hY)
	a = m.M
	ao = mU
d8:
	if ao != 0 {
		goto d9
	}
	iy = 2651
	iz = W
	goto ai
d7:
	mV = m.Env.PyObject_GetAttr(m, e, hY)
	a = m.M
	ao = mV
	goto d8
d9:
	h0 = Fn561(m, W, ao)
	a = m.M
	if !(0 <= h0) {
		bB = 2651
		bC = ao
		bD = W
		goto l
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h1 {
		goto bt
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h2
	if h2 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bt:
	h3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h3 {
		goto bu
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h4
	if h4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bu:
	if h0 == 0 {
		goto m
	}
	h5 = Fn632(m, g, e)
	a = m.M
	if 0 <= h5 {
		goto ea
	}
	u = 2652
	goto c
m:
	il = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < il {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = il + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a3 = m.Env.PyObject_VectorcallMethod(m, m5, b+64, int32(-2147483646), int32(0))
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < im {
		goto bv
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = in
	if in != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bv:
	if a3 != 0 {
		goto ec
	}
	u = 2658
	goto c
ea:
	if h5 == 0 {
		goto n
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h6 + 1
ed:
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[43])))
	a1 = Fn383(m, mX)
	a = m.M
	if a1 != 0 {
		goto ee
	}
	ix = 2653
	goto aj
n:
	id = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < id {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = id + 1
ef:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[44])))
	a2 = Fn383(m, m1)
	a = m.M
	if a2 != 0 {
		goto eg
	}
	iu = 2654
	goto an
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, mZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h7 {
		goto bw
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h8
	if h8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	h9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h9 {
		goto bx
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ia
	if ia != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bx:
	if bz == 0 {
		u = 2653
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ib {
		goto n
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ic
	if ic != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto n
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bA = m.Env.PyObject_VectorcallMethod(m, m3, b+64, int32(-2147483646), int32(0))
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ie {
		goto by
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ig
	if ig != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
by:
	ih = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ih {
		goto bz
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ii
	if ii != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bz:
	if bA == 0 {
		u = 2654
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ij {
		goto m
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik
	if ik != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto m
ec:
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < io {
		goto bA
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ip
	if ip != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bA:
	iq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if !(iq <= 1073741823) {
		bV = a3
		bW = f
		bX = c
		bY = i
		bZ = d
		goto bS
	}
	ir = iq + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ir
	cI = a3
	is = ir
	it = i
	goto ao
}
func Fn11015(m *base.Module) int32 {
	a := m.M
	var ck, b, aQ, c, e, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, aR, x, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var aS, y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aT, z, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, aU, n, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, aV, o, dc, dd, de, df, dg, dh, di, dj, dk, dl, aW, p int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, aX, A, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, aY, aa, dF, dG, dH, dI, dJ, dK, aZ, B, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, a0, K, dU, dV, dW, dX, dY, dZ int32
	var d0, a1, ai, d1, d2, d3, d4, d5, a2, q, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, a3, f, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, a4, C, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, a5, au, eF, eG, eH, eI, a6, av, eJ, eK, eL, eM, a7, aw, eN int32
	var eO, eP, eQ, a8, aj, eR, eS, eT, eU, eV, a9, ak, eW, eX, eY, eZ int32
	var e0, ba, al, e1, e2, e3, e4, e5, bb, i, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, bc, d, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, bd, L, fB, fC, fD int32
	var fE, fF, fG, fH, be, g, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, bf, D, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bg, h int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bh, E, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, bi, N, gr, gs, gt, gu, gv, gw int32
	var gx, bj, am, gy, gz, gA, gB, gC, bk, O, gD, gE, gF, gG, gH, gI int32
	var gJ, bl, an, gK, gL, gM, gN, gO, bm, P, gP, gQ, gR, gS, gT, gU int32
	var gV, bn, F, gW, gX, gY, gZ, g0, g1, g2, g3, g4, bo, G, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, bp, H, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, bq, r, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, br, j int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, bs, s, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, bt, t, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, bu, Q, h2, h3, h4, h5, h6, h7, h8, bv, I, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, bw, k, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, it, bx, u, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var by, ao, iE, iF, iG, iH, iI, bz, v, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, bA, J, iT, iU, iV, iW, iX, iY, iZ, i0, bB, ax, i1 int32
	var i2, i3, i4, bC, ap, i5, i6, i7, i8, i9, bD, ay, ja, jb, jc, jd int32
	var bE, az, je, jf, jg, jh, bF, aA, ji, jj, jk, jl, bG, aB, jm, jn int32
	var jo, jp, bH, aC, jq, jr, js, jt, bI, aD, ju, jv, jw, jx, bJ, aq int32
	var jy, jz, jA, jB, jC, bK, ab, jD, jE, jF, jG, jH, jI, bL, ar, jJ int32
	var jK, jL, jM, jN, bM, ac, jO, jP, jQ, jR, jS, jT, bN, aE, jU, jV int32
	var jW, jX, bO, R, jY, jZ, j0, j1, j2, j3, j4, bP, S, j5, j6, j7 int32
	var j8, j9, ka, kb, bQ, ad, kc, kd, ke, kf, kg, kh, bR, l, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, ks, bS, as, kt, ku, kv, kw, kx int32
	var bT, aF, ky, kz, kA, kB, bU, T, kC, kD, kE, kF, kG, kH, kI, bV int32
	var ae, kJ, kK, kL, kM, kN, kO, bW, af, kP, kQ, kR, kS, kT, kU, bX int32
	var U, kV, kW, kX, kY, kZ, k0, k1, bY, aG, k2, k3, k4, k5, bZ, ag int32
	var k6, k7, k8, k9, la, lb, b0, V, lc, ld, le, lf, lg, lh, b1, W int32
	var li, lj, lk, ll, lm, ln, lo, b2, aH, lp, lq, lr, ls, b3, ah, lt int32
	var lu, lv, lw, lx, ly, b4, aI, lz, lA, lB, lC, b5, at, lD, lE, lF int32
	var lG, lH, b6, aJ, lI, lJ, lK, lL, b7, aK, lM, lN, lO, lP, b8, aL int32
	var lQ, lR, lS, lT, b9, w, lU, lV, lW, lX, lY, lZ, l0, l1, l2, l3 int32
	var ca, aM, l4, l5, l6, l7, cb, X, l8, l9, ma, mb, mc, md, me, cc int32
	var Y, mf, mg, mh, mi, mj, mk, ml, cd, Z, mm, mn, mo, mp, mq, mr int32
	var ms, ce, cf, cg, aO, ch, aP, ci, cj, aN int32
	var mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI int64
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY int64
	var mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne int64
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ, nR int64
	ck = m.G0
	b = ck - 752
	m.G0 = b
	aQ = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aN = aQ
		goto b
	}
	e = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = cx
	mt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mt
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	aR = Fn11049(m, b+680, b+688, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cG
	mu = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mu
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	aS = Fn11049(m, b+672, b+688, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71]))) = aS
	if aS == 0 {
		goto a
	}
	y = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cP
	mv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mv
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	aT = Fn11049(m, b+664, b+688, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75]))) = aT
	if aT == 0 {
		goto a
	}
	z = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cY
	mw = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mw
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	aU = Fn11049(m, b+656, b+688, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79]))) = aU
	if aU == 0 {
		goto a
	}
	n = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	mx = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mx
	aV = Fn11049(m, b+648, b+688, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = aV
	if aV == 0 {
		goto a
	}
	o = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = de
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	my = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = my
	aW = Fn11049(m, b+640, b+688, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88]))) = aW
	if aW == 0 {
		goto a
	}
	p = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	du = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	mz = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mz
	aX = Fn11049(m, b+632, b+688, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92]))) = aX
	if aX == 0 {
		goto a
	}
	A = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dB
	mA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mA
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	aY = Fn11049(m, b+624, b+688, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dH
	mB = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mB
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[59])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	aZ = Fn11049(m, b+616, b+688, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[100]))) = aZ
	if aZ == 0 {
		goto a
	}
	B = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dQ
	mC = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mC
	dR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[107])))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	a0 = Fn11049(m, b+608, b+688, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[108]))) = a0
	if a0 == 0 {
		goto a
	}
	K = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dX
	mD = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mD
	dY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59])))
	dZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	d0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	a1 = Fn11049(m, b+600, b+688, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[115]))) = a1
	if a1 == 0 {
		goto a
	}
	ai = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = d2
	mE = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mE
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[59])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[117])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[118])))
	a2 = Fn11049(m, b+592, b+688, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[119]))) = a2
	if a2 == 0 {
		goto a
	}
	q = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	mF = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mF
	a3 = Fn11049(m, b+584, b+688, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123]))) = a3
	if a3 == 0 {
		goto a
	}
	f = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = el
	em = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = em
	en = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = es
	mG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mG
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	a4 = Fn11049(m, b+576, b+688, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = a4
	if a4 == 0 {
		goto a
	}
	C = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = eB
	mH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mH
	eC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	eD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	eE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	a5 = Fn11049(m, b+568, b+688, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135]))) = a5
	if a5 == 0 {
		goto a
	}
	au = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eF
	mI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mI
	eG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[59])))
	eH = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[137])))
	eI = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[138])))
	a6 = Fn11049(m, b+560, b+688, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[139]))) = a6
	if a6 == 0 {
		goto a
	}
	av = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eJ
	mJ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mJ
	eK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[59])))
	eL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[141])))
	eM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[142])))
	a7 = Fn11049(m, b+552, b+688, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[143]))) = a7
	if a7 == 0 {
		goto a
	}
	aw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eN
	mK = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mK
	eO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[59])))
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[145])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[146])))
	a8 = Fn11049(m, b+544, b+688, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[147]))) = a8
	if a8 == 0 {
		goto a
	}
	aj = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eS
	mL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mL
	eT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[59])))
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[149])))
	eV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[150])))
	a9 = Fn11049(m, b+536, b+688, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[151]))) = a9
	if a9 == 0 {
		goto a
	}
	ak = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eX
	mM = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mM
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[59])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[154])))
	ba = Fn11049(m, b+528, b+688, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[155]))) = ba
	if ba == 0 {
		goto a
	}
	al = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = e2
	mN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mN
	e3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[59])))
	e4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	e5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[159])))
	bb = Fn11049(m, b+520, b+688, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[160]))) = bb
	if bb == 0 {
		goto a
	}
	i = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = fe
	mO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mO
	ff = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	fg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	fh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	bc = Fn11049(m, b+512, b+688, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165]))) = bc
	if bc == 0 {
		goto a
	}
	d = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = fx
	mP = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mP
	fy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	fA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	bd = Fn11049(m, b+504, b+688, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172]))) = bd
	if bd == 0 {
		goto a
	}
	L = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fE
	mQ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mQ
	fF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[59])))
	fG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[175])))
	fH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[176])))
	be = Fn11049(m, b+496, b+688, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[177]))) = be
	if be == 0 {
		goto a
	}
	g = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = fR
	mR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mR
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	bf = Fn11049(m, b+488, b+688, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))) = bf
	if bf == 0 {
		goto a
	}
	D = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = f0
	mS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mS
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[188])))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189])))
	bg = Fn11049(m, b+480, b+688, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[190]))) = bg
	if bg == 0 {
		goto a
	}
	h = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = gd
	mT = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mT
	ge = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	gf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	gg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	bh = Fn11049(m, b+472, b+688, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194]))) = bh
	if bh == 0 {
		goto a
	}
	E = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = gm
	mU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mU
	gn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	gp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[196])))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	bi = Fn11049(m, b+464, b+688, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[198]))) = bi
	if bi == 0 {
		goto a
	}
	N = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gu
	mV = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mV
	gv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[59])))
	gw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[200])))
	gx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[201])))
	bj = Fn11049(m, b+456, b+688, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[202]))) = bj
	if bj == 0 {
		goto a
	}
	am = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gz
	mW = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mW
	gA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[59])))
	gB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[204])))
	gC = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[205])))
	bk = Fn11049(m, b+448, b+688, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[206]))) = bk
	if bk == 0 {
		goto a
	}
	O = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gG
	mX = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mX
	gH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[59])))
	gI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[208])))
	gJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[201])))
	bl = Fn11049(m, b+440, b+688, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[209]))) = bl
	if bl == 0 {
		goto a
	}
	an = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gL
	mY = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mY
	gM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
	gN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[211])))
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[205])))
	bm = Fn11049(m, b+432, b+688, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[212]))) = bm
	if bm == 0 {
		goto a
	}
	P = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gS
	mZ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mZ
	gT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[59])))
	gU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214])))
	gV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[215])))
	bn = Fn11049(m, b+424, b+688, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[216]))) = bn
	if bn == 0 {
		goto a
	}
	F = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = g1
	m0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = m0
	g2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	g3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[218])))
	g4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[219])))
	bo = Fn11049(m, b+416, b+688, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[220]))) = bo
	if bo == 0 {
		goto a
	}
	G = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = ha
	m1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = m1
	hb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	hc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[222])))
	hd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[223])))
	bp = Fn11049(m, b+408, b+688, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[224]))) = bp
	if bp == 0 {
		goto a
	}
	H = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hj
	m2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = m2
	hk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	hl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[227])))
	hm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[228])))
	bq = Fn11049(m, b+400, b+688, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[229]))) = bq
	if bq == 0 {
		goto a
	}
	r = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	hv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[230])))
	hw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[231])))
	m3 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = m3
	br = Fn11049(m, b+392, b+688, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[233]))) = br
	if br == 0 {
		goto a
	}
	j = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	hG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	hH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	m4 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = m4
	bs = Fn11049(m, b+384, b+688, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240]))) = bs
	if bs == 0 {
		goto a
	}
	s = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	hQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[241])))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	m5 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = m5
	bt = Fn11049(m, b+376, b+688, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[244]))) = bt
	if bt == 0 {
		goto a
	}
	t = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245])))
	h1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	m6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = m6
	bu = Fn11049(m, b+368, b+688, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248]))) = bu
	if bu == 0 {
		goto a
	}
	Q = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = h5
	m7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = m7
	h6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
	h7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[250])))
	h8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[251])))
	bv = Fn11049(m, b+360, b+688, h6, h7, h8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[252]))) = bv
	if bv == 0 {
		goto a
	}
	I = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = ie
	m8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = m8
	ig = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	ih = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[255])))
	ii = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[256])))
	bw = Fn11049(m, b+352, b+688, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[257]))) = bw
	if bw == 0 {
		goto a
	}
	k = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = il
	im = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = im
	in = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = in
	io = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	is = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258])))
	it = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[259])))
	m9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = m9
	bx = Fn11049(m, b+344, b+688, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261]))) = bx
	if bx == 0 {
		goto a
	}
	u = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	iC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	iD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265])))
	na = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = na
	by = Fn11049(m, b+336, b+688, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[267]))) = by
	if by == 0 {
		goto a
	}
	ao = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iF
	nb = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nb
	iG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[59])))
	iH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[269])))
	iI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[270])))
	bz = Fn11049(m, b+328, b+688, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[271]))) = bz
	if bz == 0 {
		goto a
	}
	v = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	iR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	iS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[273])))
	nc = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nc
	bA = Fn11049(m, b+320, b+688, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[275]))) = bA
	if bA == 0 {
		goto a
	}
	J = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iX
	nd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nd
	iY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[59])))
	iZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[280])))
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[281])))
	bB = Fn11049(m, b+312, b+688, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[282]))) = bB
	if bB == 0 {
		goto a
	}
	ax = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i1
	ne = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ne
	i2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[284])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[285])))
	bC = Fn11049(m, b+304, b+688, i2, i3, i4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[286]))) = bC
	if bC == 0 {
		goto a
	}
	ap = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = i6
	nf = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nf
	i7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[59])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[288])))
	i9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[289])))
	bD = Fn11049(m, b+296, b+688, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[290]))) = bD
	if bD == 0 {
		goto a
	}
	ay = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ja
	ng = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ng
	jb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[292])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[293])))
	bE = Fn11049(m, b+288, b+688, jb, jc, jd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[294]))) = bE
	if bE == 0 {
		goto a
	}
	az = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = je
	nh = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nh
	jf = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[59])))
	jg = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[296])))
	jh = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[293])))
	bF = Fn11049(m, b+280, b+688, jf, jg, jh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[297]))) = bF
	if bF == 0 {
		goto a
	}
	aA = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ji
	ni = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ni
	jj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	jk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[299])))
	jl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[300])))
	bG = Fn11049(m, b+272, b+688, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[301]))) = bG
	if bG == 0 {
		goto a
	}
	aB = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jm
	nj = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nj
	jn = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[59])))
	jo = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[303])))
	jp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[304])))
	bH = Fn11049(m, b+264, b+688, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[305]))) = bH
	if bH == 0 {
		goto a
	}
	aC = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jq
	nk = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nk
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	js = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[105])))
	jt = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[307])))
	bI = Fn11049(m, b+256, b+688, jr, js, jt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[308]))) = bI
	if bI == 0 {
		goto a
	}
	aD = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ju
	nl = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nl
	jv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[59])))
	jw = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[137])))
	jx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[310])))
	bJ = Fn11049(m, b+248, b+688, jv, jw, jx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[311]))) = bJ
	if bJ == 0 {
		goto a
	}
	aq = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jz
	nm = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nm
	jA = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[59])))
	jB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[314])))
	jC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[315])))
	bK = Fn11049(m, b+240, b+688, jA, jB, jC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[316]))) = bK
	if bK == 0 {
		goto a
	}
	ab = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = jF
	nn = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nn
	jG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
	jH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[319])))
	jI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[320])))
	bL = Fn11049(m, b+232, b+688, jG, jH, jI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[321]))) = bL
	if bL == 0 {
		goto a
	}
	ar = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jK
	no = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = no
	jL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[59])))
	jM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[323])))
	jN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[324])))
	bM = Fn11049(m, b+224, b+688, jL, jM, jN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[325]))) = bM
	if bM == 0 {
		goto a
	}
	ac = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = jQ
	np = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = np
	jR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[59])))
	jS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[327])))
	jT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[328])))
	bN = Fn11049(m, b+216, b+688, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[329]))) = bN
	if bN == 0 {
		goto a
	}
	aE = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jU
	nq = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nq
	jV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[59])))
	jW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[331])))
	jX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[293])))
	bO = Fn11049(m, b+208, b+688, jV, jW, jX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[332]))) = bO
	if bO == 0 {
		goto a
	}
	R = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = j1
	nr = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nr
	j2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	j3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184])))
	j4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[334])))
	bP = Fn11049(m, b+200, b+688, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[335]))) = bP
	if bP == 0 {
		goto a
	}
	S = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = j8
	ns = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ns
	j9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[59])))
	ka = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	kb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[337])))
	bQ = Fn11049(m, b+192, b+688, j9, ka, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[338]))) = bQ
	if bQ == 0 {
		goto a
	}
	ad = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ke
	nt = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nt
	kf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[59])))
	kg = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[340])))
	kh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[341])))
	bR = Fn11049(m, b+184, b+688, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[342]))) = bR
	if bR == 0 {
		goto a
	}
	l = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	kr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	ks = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[343])))
	nu = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nu
	bS = Fn11049(m, b+176, b+688, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[345]))) = bS
	if bS == 0 {
		goto a
	}
	as = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ku
	nv = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nv
	kv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	kw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[288])))
	kx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[347])))
	bT = Fn11049(m, b+168, b+688, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[348]))) = bT
	if bT == 0 {
		goto a
	}
	aF = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ky
	nw = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nw
	kz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
	kA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[350])))
	kB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[351])))
	bU = Fn11049(m, b+160, b+688, kz, kA, kB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[352]))) = bU
	if bU == 0 {
		goto a
	}
	T = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = kF
	nx = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nx
	kG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
	kH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[354])))
	kI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[355])))
	bV = Fn11049(m, b+152, b+688, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[356]))) = bV
	if bV == 0 {
		goto a
	}
	ae = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kL
	ny = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ny
	kM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	kN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[358])))
	kO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[359])))
	bW = Fn11049(m, b+144, b+688, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[360]))) = bW
	if bW == 0 {
		goto a
	}
	af = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kR
	nz = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nz
	kS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	kT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[363])))
	kU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[364])))
	bX = Fn11049(m, b+136, b+688, kS, kT, kU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[365]))) = bX
	if bX == 0 {
		goto a
	}
	U = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = kY
	nA = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nA
	kZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[59])))
	k0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[367])))
	k1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[368])))
	bY = Fn11049(m, b+128, b+688, kZ, k0, k1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[369]))) = bY
	if bY == 0 {
		goto a
	}
	aG = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k2
	nB = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nB
	k3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[59])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[371])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[372])))
	bZ = Fn11049(m, b+120, b+688, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[373]))) = bZ
	if bZ == 0 {
		goto a
	}
	ag = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = k8
	nC = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nC
	k9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	la = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[375])))
	lb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[376])))
	b0 = Fn11049(m, b+112, b+688, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[377]))) = b0
	if b0 == 0 {
		goto a
	}
	V = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = le
	nD = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nE
	lf = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
	lg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[381])))
	lh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[382])))
	b1 = Fn11049(m, b+104, b+688, lf, lg, lh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[383]))) = b1
	if b1 == 0 {
		goto a
	}
	W = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ll
	nF = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nF
	lm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[59])))
	ln = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[385])))
	lo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[386])))
	b2 = Fn11049(m, b+96, b+688, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[387]))) = b2
	if b2 == 0 {
		goto a
	}
	aH = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lp
	nG = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nG
	lq = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[59])))
	lr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[389])))
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[390])))
	b3 = Fn11049(m, b+88, b+688, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[391]))) = b3
	if b3 == 0 {
		goto a
	}
	ah = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lv
	nH = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nH
	lw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59])))
	lx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[394])))
	ly = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[395])))
	b4 = Fn11049(m, b+80, b+688, lw, lx, ly, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[396]))) = b4
	if b4 == 0 {
		goto a
	}
	aI = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lz
	nI = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nI
	lA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[59])))
	lB = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[398])))
	lC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[399])))
	b5 = Fn11049(m, b+72, b+688, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[400]))) = b5
	if b5 == 0 {
		goto a
	}
	at = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lE
	nJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nJ
	lF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[59])))
	lG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[327])))
	lH = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[402])))
	b6 = Fn11049(m, b+64, b+688, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[403]))) = b6
	if b6 == 0 {
		goto a
	}
	aJ = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lI
	nK = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nK
	lJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[59])))
	lK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[405])))
	lL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[406])))
	b7 = Fn11049(m, b+56, b+688, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[407]))) = b7
	if b7 == 0 {
		goto a
	}
	aK = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lM
	nL = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nL
	lN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[59])))
	lO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[409])))
	lP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[410])))
	b8 = Fn11049(m, b+48, b+688, lN, lO, lP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[411]))) = b8
	if b8 == 0 {
		goto a
	}
	aL = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lQ
	nM = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nM
	lR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59])))
	lS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[137])))
	lT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[413])))
	b9 = Fn11049(m, b+40, b+688, lR, lS, lT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[414]))) = b9
	if b9 == 0 {
		goto a
	}
	w = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	l2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	l3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[415])))
	nN = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nN
	ca = Fn11049(m, b+32, b+688, l1, l2, l3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[417]))) = ca
	if ca == 0 {
		goto a
	}
	aM = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = l4
	nO = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nO
	l5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[59])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[331])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[293])))
	cb = Fn11049(m, b+24, b+688, l5, l6, l7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[419]))) = cb
	if cb == 0 {
		goto a
	}
	X = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = mb
	nP = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nP
	mc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[59])))
	md = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[350])))
	me = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[421])))
	cc = Fn11049(m, b+16, b+688, mc, md, me, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[422]))) = cc
	if cc == 0 {
		goto a
	}
	Y = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = mi
	nQ = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nQ
	mj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[59])))
	mk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[424])))
	ml = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[425])))
	cd = Fn11049(m, b+8, b+688, mj, mk, ml, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[426]))) = cd
	if cd == 0 {
		goto a
	}
	Z = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = mp
	nR = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b))) = nR
	mq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	mr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[428])))
	ms = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[429])))
	ce = Fn11049(m, b, b+688, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[430]))) = ce
	if ce == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		aN = 0
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	aO = 0
	if cg == aO {
		cj = aO
		goto c
	}
	aN = aO
b:
	m.G0 = b + 752
	return aN
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aN = cj
	goto b
a:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		aN = aQ
		goto b
	}
	aP = -1
	ci = ch + aP
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		aN = aP
		goto b
	}
	cj = aP
	goto c
}
func Fn11221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aQ, j9, b, dC, ka, kb, aR, cm, dD, dE, dF, kc, kd, ke, kf, kg int32
	var kh, ki, kj, dG, dH, kk, aS, dI, aT, cn, kl, aU, dJ, dK, j, km int32
	var co, dL, dM, cp, aV, aW, u, cq, c, cr, d, cs, e, ct, v, cu int32
	var w, cv, bc, cw, dN, dO, r, kn, cx, aB, ko, dP, cy, dQ, cz, dR int32
	var kp, W, f, i, dS, dT, kq, kr, k, dU, dV, bE, aX, dW, ks, kt int32
	var dX, dY, cA, dZ, ku, d0, cB, d1, d2, bd, kv, kw, kx, ky, cC, d3 int32
	var d4, kz, kA, kB, bF, d5, cD, d6, be, d7, s, d8, d9, cE, kC, cF int32
	var aY, ea, eb, ec, ed, kD, ee, ef, kE, kF, kG, kH, kI, eg, eh, ei int32
	var ej, ek, el, em, en, bf, l, eo, ep, eq, at, er, es, et, kJ, eu int32
	var kK, ev, kL, kM, x, kN, kO, kP, kQ, ew, ex, ey, ez, eA, eB, eC int32
	var eD, kR, cG, kS, bg, eE, eF, kT, kU, kV, eG, X, kW, eH, kX, eI int32
	var kY, kZ, z, eJ, eK, eL, k0, k1, bG, bH, eM, eN, eO, eP, bh, aZ int32
	var eQ, eR, k2, k3, bi, eS, eT, eU, eV, cH, eW, eX, eY, k4, a0, k5 int32
	var k6, k7, eZ, bj, e0, e1, e2, e3, e4, Y, e5, k8, k9, la, e6, e7 int32
	var lb, e8, e9, lc, ld, cI, fa, fb, le, fc, lf, lg, au, fd, fe, ff int32
	var lh, av, fg, li, lj, aC, fh, fi, fj, fk, fl, fm, fn, lk, aw, fo int32
	var ll, lm, bk, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, bI, bJ, bK, bL, bl, bm, A, B, C, D, bM, fE, fF, ax int32
	var E, g, h, fG, bN, fH, fI, fJ, fK, fL, bO, fM, fN, cJ, fO, ln int32
	var aD, ay, lo, fP, lp, lq, lr, ls, lt, cK, fQ, fR, cL, lu, fS, cM int32
	var fT, lv, lw, cN, fU, cO, fV, fW, cP, fX, fY, fZ, bP, f0, f1, f2 int32
	var bQ, f3, f4, f5, f6, f7, f8, f9, ga, cQ, lx, n, bn, ly, aE, lz int32
	var y, lA, lB, lC, bo, cR, cS, gb, gc, cT, cU, gd, cV, lD, cW, ge int32
	var lE, gf, cX, gg, cY, cZ, gh, gi, c0, gj, lF, t, bR, lG, lH, lI int32
	var lJ, gk, bS, aF, gl, gm, gn, lK, gp, lL, gq, gr, gs, bT, gt, gu int32
	var gv, gw, lM, gx, lN, gy, lO, lP, lQ, aG, az, lR, gz, lS, lT, lU int32
	var lV, lW, c1, gA, gB, c2, lX, gC, c3, gD, lY, lZ, c4, gE, p, gF int32
	var l9, gG, ma, gH, mb, mc, o, aA, gI, md, c5, me, bp, gJ, gK, mf int32
	var mg, mh, gL, Z, mi, gM, mj, gN, mk, ml, aH, gO, gP, c6, gQ, gR int32
	var gS, gT, mm, c7, mn, bq, gU, gV, mo, mp, mq, gW, aa, mr, gX, ms int32
	var gY, mt, mu, aI, gZ, g0, c8, g1, g2, g3, g4, g5, g6, g7, mv, c9 int32
	var mw, br, g8, g9, mx, my, mz, ha, ab, mA, hb, mB, hc, mC, mD, aJ int32
	var hd, he, hf, da, hg, hh, hi, hj, mE, db, mF, bs, hk, hl, mG, mH int32
	var mI, hm, ac, mJ, hn, mK, ho, mL, mM, aK, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, mN, mO, mP, bU, hy, hz, hA, hB, hC, dc, q, dd, hD int32
	var hE, mQ, mR, mS, bV, mT, mU, mV, hF, hG, mW, de, mX, bt, hH, hI int32
	var mY, mZ, m0, hJ, ad, m1, hK, m2, hL, m3, m4, ae, hM, hN, m5, m6 int32
	var df, dg, hO, hP, hQ, hR, hS, bu, a1, hT, a2, hU, hV, hW, hX, hY int32
	var hZ, m7, m8, m9, h0, h1, na, nb, bW, h2, h3, h4, h5, aL, h6, h7 int32
	var h8, h9, ia, nc, nd, bv, ib, ic, id, ne, nf, bX, ie, ig, ih, ii int32
	var ij, ik, il, im, ng, dh, nh, bw, in, io, ni, nj, nk, ip, af, nl int32
	var iq, nm, ir, nn, no, aM, is, it, iu, np, iv, nq, iw, nr, ns, a3 int32
	var nt, nu, bY, ix, iy, iz, iA, iB, iC, bx, iD, iE, iF, iG, bZ, iH int32
	var iI, iJ, b0, iK, iL, iM, b1, iN, iO, iP, b2, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, ag, ah, ai, aj, di, dj, dk, iY, iZ, i0, i1, i2, dl int32
	var by, dm, dn, do, b3, b4, b5, b6, F, G, aN, H, I, J, bz, b7 int32
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, ak, dp, nv, je, jf int32
	var dq, jg, bA, jh, dr, ji, jj, bB, bC, jk, jl, jm, b8, jn, jo, jp int32
	var jq, jr, js, a4, b9, ca, nw, nx, cb, jt, ju, jv, jw, jx, jy, ds int32
	var al, am, an, ao, ap, aq, jz, cc, jA, jB, jC, jD, jE, jF, dt, du int32
	var dv, dw, dx, K, L, N, O, P, dy, cd, ce, cf, cg, ch, ci, jG int32
	var ny, nz, nA, jH, jI, jJ, jK, jL, dz, dA, dB, bD, ar, as, a5, a6 int32
	var a7, a8, a9, ba, bb, cj, jM, jN, jO, jP, ck, jQ, jR, cl, jS, jT int32
	var jU, aO, aP, Q, R, S, T, U, V, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6 int32
	var nB, nC, j7, j8 int64
	var nD float64
	_, _, _, _ = ky, kB, kG, nx
	aQ = 0
	j9 = m.G0
	b = j9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	dC = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ka = m.G36
	kb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[431])))
	if dC != ka {
		goto bN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cm&1 == 0 {
		goto bO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dD {
		aT = aR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dD + 1
	aT = aR
ay:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	kl = m.G53
	aU = Fn11037(m, kl, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	dJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
az:
	if aU == 0 {
		goto aA
	}
	j = m.Env.PyObject_GetIter(m, aU)
	a = m.M
	if j == 0 {
		goto aA
	}
	km = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(km)+112))
	if co != 0 {
		goto bP
	}
	dz = j
	dA = 177
	dB = cn
aB:
	bD = 0
	ar = b
	as = dz
	a5 = dA
	a6 = dB
	a7 = bD
	a8 = bD
	a9 = bD
	ba = bD
	bb = bD
h:
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+124))
	if cj == 0 {
		goto r
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jM {
		goto r
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jN
	if jN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
r:
	if as == 0 {
		goto s
	}
	jO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jO {
		goto s
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jP
	if jP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+120))
	if ck == 0 {
		goto t
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
t:
	cl = *(*int32)(unsafe.Add(a, uint32(ar)+116))
	if cl == 0 {
		goto u
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jS {
		goto u
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jT
	if jT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
u:
	jU = m.G1
	Fn11032(m, jU+51101, a5, jU+933)
	a = m.M
	aO = ar
	aP = 0
	Q = a6
	R = a7
	S = a8
	T = a9
	U = ba
	V = bb
e:
	if V == 0 {
		goto v
	}
	jV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jV {
		goto v
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jW
	if jW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	jX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jX {
		goto w
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jY
	if jY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	if T == 0 {
		goto x
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jZ {
		goto x
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j0
	if j0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j1 {
		goto y
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j2
	if j2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j3 {
		goto z
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = j4
	if j4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if Q == 0 {
		goto A
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j5 {
		goto A
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j6
	if j6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	m.G0 = aO + 128
	return aP
i:
	if aS != 0 {
		aT = aS
		goto ay
	}
	dI = 0
	dz = dI
	dA = 177
	dB = dI
	goto aB
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if dE != 0 {
		goto bR
	}
	dH = dG
bS:
	kk = m.Env.PyLong_FromLong(m, dH+1)
	a = m.M
	aS = kk
	goto i
bN:
	kh = m.G35
	if dC != kh {
		goto bT
	}
	nD = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	ki = m.Env.PyFloat_FromDouble(m, base.F64_add(nD, float64(1)))
	a = m.M
	aS = ki
	goto i
bO:
	dE = cm & 2
	dF = int32(uint32(cm) >> 3)
	if dF == 1 {
		goto bQ
	}
	if dF != 2 {
		goto bU
	}
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+16)))
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+12)))
	j7 = nB<<30 | nC
	if dE != 0 {
		goto bV
	}
	j8 = j7
bW:
	kc = m.Env.PyLong_FromLongLong(m, j8+1)
	a = m.M
	aS = kc
	goto i
bU:
	kd = m.G36
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+48))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l5, aR)
	a = m.M
	aS = kg
	goto i
bV:
	j8 = 0 - j7
	goto bW
bT:
	kj = m.Env.PyNumber_Add(m, l5, aR)
	a = m.M
	aS = kj
	goto i
bR:
	dH = 0 - dG
	goto bS
aA:
	dz = 0
	dA = 177
	dB = cn
	goto aB
bP:
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto aC
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM
	if dM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aC:
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	if cp != 0 {
		goto bX
	}
	aV = 0
	cd = aV
	ce = aV
	cf = aV
	cg = aV
	ch = aV
	ci = aV
bY:
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG == 0 {
		goto aD
	}
	ny = m.G22
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = Fn11083(m, jG, nz)
	a = m.M
	if nA != 0 {
		goto bZ
	}
	ar = b
	as = j
	a5 = 177
	a6 = cd
	a7 = ce
	a8 = cf
	a9 = cg
	ba = ch
	bb = ci
	goto h
bX:
	aW = 0
	cq = cp
	cr = aW
	cs = aW
	ct = aW
	cu = aW
	cv = aW
	cw = aW
	u = cq
	c = cr
	d = cs
	e = ct
	v = cu
	w = cv
	bc = cw
b0:
	if bc == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
B:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(r)+92))
	cx = kn
b1:
	aB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if aB == 0 {
		goto b2
	}
	ko = m.G5
	if aB != ko {
		goto b3
	}
b2:
	dP = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if dP != 0 {
		cx = dP
		goto b1
	}
	cy = 0
	W = cy
	f = cy
	i = cy
b4:
	dS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dS {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dS + 1
b5:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	k = m.Env.PyObject_VectorcallMethod(m, kr, b+48, int32(-2147483647), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dU {
		goto aE
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dV
	if dV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aE:
	bE = 0
	aX = 179
	if k == bE {
		A = bE
		B = aX
		C = v
		D = w
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ks = m.G21
	if dW == ks {
		goto b6
	}
	kt = m.G20
	if dW != kt {
		goto b7
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dX != 2 {
		bd = dX
		goto aF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dZ {
		d0 = dY
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dZ + 1
	ku = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d0 = ku
b8:
	cB = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d1 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d1 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	be = cA
aG:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if d7 <= 1073741823 {
		goto ca
	}
	bf = b + 124
	l = be
k:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = eo
	if w == eo {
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
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if v == 0 {
		goto D
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto D
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = et
	kJ = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[432])))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if ev == et {
		goto cb
	}
	kL = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l0, eu)
	a = m.M
	x = kL
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	if x != 0 {
		goto cd
	}
	ax = 0
	E = 180
	g = at
	h = l
l:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == fG {
		goto E
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fH {
		goto E
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fI
	if fI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
E:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fJ
	if ax == fJ {
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fK {
		goto F
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fL
	if fL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO == 0 {
		goto G
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fM {
		goto G
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fN
	if fN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
G:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	fO = *(*int32)(unsafe.Add(a, uint32(r)+88))
	ln = m.G81
	if fO != 0 {
		goto ce
	}
	n = 0
	bn = cJ
aH:
	ly = m.G80
	aE = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = m.G79
	if n == aE {
		aF = bn
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(lz)))
	if n == y {
		aF = bn
		goto H
	}
	lA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+84))
	if -1 < lB {
		goto aI
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if lC&64 == 0 {
		goto aI
	}
	if aE == 0 {
		goto cf
	}
	bo = 1
	if n == aE {
		t = bo
		goto a
	}
	if n == y {
		t = bo
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cR != 0 {
		goto cg
	}
	cS = n
ch:
	if cS == 0 {
		goto ci
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cS)+128))
	if gb != aE {
		cS = gb
		goto ch
	}
	t = bo
a:
	bR = t
I:
	gk = bR
	bS = bn
cj:
	if gk == 0 {
		goto ck
	}
	aF = bS
H:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = gl
	if aF == gl {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
J:
	lK = m.G5
	gp = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < gp {
		goto cl
	}
	lL = m.G5
	*(*int32)(unsafe.Add(a, uint32(lL))) = gp + 1
cl:
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gq {
		goto aJ
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gr
	if gr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aJ:
	gs = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = W
	if bT == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gt {
		goto K
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gu
	if gu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
K:
	if f == 0 {
		goto L
	}
	gv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gv {
		goto L
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gw
	if gw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	lM = m.G5
	if i == 0 {
		aO = b
		aP = lM
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	lN = m.G5
	if 1073741823 < gx {
		aO = b
		aP = lN
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gy
	lO = m.G5
	if gy != 0 {
		aO = b
		aP = lO
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	lP = m.G5
	aO = b
	aP = lP
	Q = c
	R = d
	S = e
	T = g
	U = h
	V = u
	goto e
cm:
	cd = K
	ce = L
	cf = N
	cg = O
	ch = P
	ci = u
	goto bY
b3:
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dQ + 1
cn:
	cz = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
co:
	kp = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	W = aB
	f = cz
	i = kp
	goto b4
b:
	dy = m.T0[co].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dy
	if dy != 0 {
		cq = dy
		cr = K
		cs = L
		ct = N
		cu = O
		cv = P
		cw = u
		u = cq
		c = cr
		d = cs
		e = ct
		v = cu
		w = cv
		bc = cw
		goto b0
	}
	goto cm
M:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	K = dt
	L = du
	N = dv
	O = dw
	P = dx
	goto b
f:
	jz = *(*int32)(unsafe.Add(a, uint32(r)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = W
	if cc == 0 {
		goto N
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jA {
		goto N
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jB
	if jB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
N:
	if f == 0 {
		goto O
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jC {
		goto O
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jD
	if jD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if i == 0 {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jE {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jF
	if jF != 0 {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ar = b
	as = j
	a5 = al
	a6 = am
	a7 = an
	a8 = ao
	a9 = ap
	ba = aq
	bb = u
	goto h
d:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bM == 0 {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fE {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fF
	if fF != 0 {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	ax = A
	E = B
	g = C
	h = D
	goto l
P:
	A = aY
	B = aX
	C = v
	D = w
	goto d
aK:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	bf = em
	l = en
	goto k
ca:
	ej = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	ek = b + 124
	if ej != 0 {
		bf = ek
		l = be
		goto k
	}
	el = k
	em = ek
	en = be
	goto aK
b7:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	if s == 0 {
		A = bE
		B = aX
		C = v
		D = w
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto aL
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	kC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kC)+112))
	aY = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aY == cE {
		eb = cE
		goto cp
	}
	ea = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	if ea != 0 {
		goto cq
	}
	eb = 1
cp:
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kD = Fn11214(m)
	a = m.M
	if kD != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	ee = m.G1
	if aY != 0 {
		goto cr
	}
	ef = 30796
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ee + ef
	kE = m.G25
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, ee+60307, b+32)
	a = m.M
	goto P
ct:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d5 + 1
cu:
	cD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD
	d6 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < d6 {
		be = bF
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = d6 + 1
	be = bF
	goto aG
aF:
	if bd < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kv = m.G1
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, kv+124907, b)
	a = m.M
	A = bE
	B = aX
	C = v
	D = w
	goto d
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d2 == 2 {
		goto ct
	}
	bd = d2
	goto aF
cv:
	cC = 0
	if bd < cC {
		A = cC
		B = aX
		C = v
		D = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	d3 = m.G1
	if bd == 1 {
		goto cw
	}
	d4 = 30796
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d3 + d4
	kz = m.G25
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, d3+60307, b+16)
	a = m.M
	A = cC
	B = aX
	C = v
	D = w
	goto d
cw:
	d4 = 125401
	goto cx
cq:
	kH = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	kI = Fn11213(m, kH, 2)
	a = m.M
	if kI < 0 {
		goto P
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if eg <= 1073741823 {
		goto cy
	}
	bf = b + 116
	l = aY
	goto k
cr:
	ef = 125401
	goto cs
cy:
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	ei = b + 116
	if eh == 0 {
		el = s
		em = ei
		en = aY
		goto aK
	}
	bf = ei
	l = aY
	goto k
cb:
	kM = m.Env.PyObject_GetAttr(m, l0, eu)
	a = m.M
	x = kM
	goto cc
cd:
	kN = m.G31
	if x == kN {
		goto aN
	}
	kO = m.G30
	if x == kO {
		goto aN
	}
	kP = m.G5
	if x != kP {
		goto cz
	}
aN:
	kQ = m.G31
	ey = base.B2i32(x == kQ)
cA:
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ez {
		goto aO
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eA
	if eA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eB
	if ey == eB {
		goto cB
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eC
	eD = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[433])))
	cG = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[434])))
	kS = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cG, kS)
	a = m.M
	if bg == eC {
		goto cC
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eE {
		X = bg
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eE + 1
	X = bg
aP:
	kW = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[435])))
	kX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if eI == 0 {
		goto cD
	}
	kY = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, X, eH)
	a = m.M
	z = kY
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	eJ = 181
	if z == 0 {
		bl = X
		bm = eJ
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aQ
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k1 = m.G43
	if k0 == k1 {
		goto cF
	}
	bh = z
	aZ = 0
	eQ = -2147483644
	eR = b + 48 | 4
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k3
	bi = Fn11037(m, bh, eR, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	if aZ == 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eU {
		goto aR
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eV
	if eV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aR:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	if bi == cH {
		bl = cH
		bm = eJ
		goto m
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eW {
		goto aS
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eX
	if eX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		a0 = l
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a0 = k4
cH:
	k5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[437])))
	eZ = 0
	bj = m.Env.PyObject_VectorcallMethod(m, k7, b+48, int32(-2147483646), eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	if a0 == eZ {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
R:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e2
	if bj != 0 {
		goto cI
	}
	bl = e2
	bm = 183
m:
	A = bl
	B = bm
	C = at
	D = l
	goto d
cz:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if ew <= ex {
		ey = ex
		goto cA
	}
	bl = ew
	bm = 180
	goto m
aT:
	bl = 0
	bm = 181
	goto m
cC:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto cJ
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, eF, kU)
	a = m.M
	if kV == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	eG = Fn11053(m, cG)
	a = m.M
	if eG == 0 {
		goto aT
	}
	X = eG
	goto aP
cD:
	kZ = m.Env.PyObject_GetAttr(m, X, eH)
	a = m.M
	z = kZ
	goto cE
cF:
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eM {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eM + 1
cK:
	eN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eN {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eN + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		goto aU
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	bh = bH
	aZ = bG
	eQ = 5
	eR = b + 48
	goto cG
cI:
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e3 {
		goto aV
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e4
	if e4 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aV:
	Y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	e5 = 212
	if Y == 0 {
		bI = e5
		bJ = c
		bK = d
		bL = e
		goto S
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[438])))
	la = m.Env.PyDict_SetItem(m, Y, k9, at)
	a = m.M
	if la < 0 {
		bI = e5
		bJ = c
		bK = d
		bL = e
		goto S
	}
	if e == 0 {
		goto T
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	lb = m.G5
	if l8 == lb {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l8
	e8 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < e8 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = e8 + 1
cN:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l8
	cI = m.Env.PyObject_VectorcallMethod(m, ld, b+48, int32(-2147483647), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	fa = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < fa {
		goto aW
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = fb
	if fb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if cI != 0 {
		goto cO
	}
	bI = 213
	bJ = c
	bK = d
	bL = Y
S:
	al = bI
	am = bJ
	an = bK
	ao = bL
	ap = at
	aq = l
	goto f
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	if d == 0 {
		goto U
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fd {
		goto U
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fe
	if fe != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ff {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lh = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	if av == 0 {
		goto cQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fg {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fg + 1
cR:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[60])))
	aC = m.Env.PyObject_VectorcallMethod(m, lj, b+48, int32(-2147483640), av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	fh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fh {
		goto aY
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fi
	if fi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fj {
		goto aZ
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fk
	if fk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if aC != 0 {
		goto cS
	}
cQ:
	fC = 214
	fD = c
cT:
	bI = fC
	bJ = fD
	bK = au
	bL = Y
	goto S
cM:
	le = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fc {
		goto cU
	}
	lf = m.G5
	*(*int32)(unsafe.Add(a, uint32(lf))) = fc + 1
cU:
	lg = m.G5
	au = lg
	goto aX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	au = cI
	goto aX
cS:
	if c == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fn {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fn + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lk = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	if aw == 0 {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fo {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fo + 1
cX:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[441])))
	bk = m.Env.PyObject_VectorcallMethod(m, lm, b+48, int32(-2147483646), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fp {
		goto a0
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq
	if fq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fr {
		goto a1
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fs
	if fs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bk != 0 {
		goto cY
	}
cW:
	fC = 217
	fD = aC
	goto cT
cY:
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		goto a2
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a2:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fv
	if f == fv {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if W == 0 {
		goto X
	}
	fy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fy {
		goto X
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fz
	if fz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	if i == 0 {
		goto a3
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		K = aC
		L = au
		N = Y
		O = at
		P = l
		goto b
	}
	dt = aC
	du = au
	dv = Y
	dw = at
	dx = l
	goto M
a3:
	K = aC
	L = au
	N = Y
	O = at
	P = l
	goto b
ce:
	aD = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ln)))
	if aD == ay {
		goto Y
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lo)+84))
	if fP&67108864 == 0 {
		goto cZ
	}
	lp = Fn11051(m, aD, ay)
	a = m.M
	cN = lp
a4:
	if cN == 0 {
		goto Z
	}
Y:
	fU = m.G1
	Fn11032(m, fU+51101, E, fU+933)
	a = m.M
	Fn11033(m, r, b+124, b+116, b+120)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a6:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fZ
	bP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bP == fZ {
		goto aa
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f0 {
		goto aa
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f1
	if f1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aa:
	f2 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = W
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f3
	if bQ == f3 {
		goto ab
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f4 {
		goto ab
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f5
	if f5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ab:
	if f == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if i == 0 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f8 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f9
	if f9 == 0 {
		dt = c
		du = d
		dv = e
		dw = g
		dx = h
		goto M
	}
	K = c
	L = d
	N = e
	O = g
	P = h
	goto b
Z:
	ga = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if cQ == ga {
		n = ga
		bn = cJ
		goto aH
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	n = lx
	bn = cQ
	goto aH
cZ:
	lq = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+84))
	if -1 < lr {
		goto n
	}
	if -1 < fP {
		goto n
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if ls&1073741824 == 0 {
		goto n
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if lt&64 == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aD)+172))
	if cK == 0 {
		goto c0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if fQ < 1 {
		goto Z
	}
	fR = fQ
	cL = cK + 16
c1:
	lu = *(*int32)(unsafe.Add(a, uint32(cL)))
	if lu == ay {
		goto Y
	}
	fS = fR + -1
	if fS == 0 {
		goto Z
	}
	fR = fS
	cL = cL + 4
	goto c1
n:
	lw = m.Env.PyErr_GivenExceptionMatches(m, aD, ay)
	a = m.M
	cN = lw
	goto a4
c0:
	cM = aD
c2:
	if cM == 0 {
		goto c3
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	if fT != ay {
		cM = fT
		goto c2
	}
	goto Y
c3:
	lv = m.G14
	cN = base.B2i32(ay == lv)
	goto a4
ck:
	lQ = m.G67
	if bS == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	az = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if aG == az {
		goto ad
	}
	lR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(lR)+84))
	if gz&67108864 == 0 {
		goto c4
	}
	lS = Fn11051(m, aG, az)
	a = m.M
	c4 = lS
a7:
	if c4 == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
ad:
	gE = m.G1
	Fn11032(m, gE+51101, E, gE+933)
	a = m.M
	Fn11033(m, r, b+120, b+116, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gF {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gF + 1
c5:
	l9 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[442])))
	ma = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if gH == 0 {
		goto c6
	}
	mb = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, p, gG)
	a = m.M
	o = mb
c7:
	aA = 193
	if o != 0 {
		goto c8
	}
	hy = 0
	hz = aA
c9:
	di = hy
	dj = hz
	dk = 0
a8:
	iY = di
	iZ = 0
	i0 = dj
	i1 = dk
da:
	i2 = 0
	F = iY
	G = iZ
	aN = i0
	H = i2
	I = i1
	J = i2
g:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	if H == b7 {
		goto ae
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i3 {
		goto ae
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i4
	if i4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	if G == 0 {
		goto af
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i5 {
		goto af
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i6
	if i6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if F == 0 {
		goto ag
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i7 {
		goto ag
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i8
	if i8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	if I == 0 {
		goto ah
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i9 {
		goto ah
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ja
	if ja != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	if J == 0 {
		goto ai
	}
	jb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jb {
		goto ai
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jc
	if jc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	jd = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(jd)))
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(jd))) = dp
	if ak == dp {
		goto db
	}
	nv = m.G5
	if ak != nv {
		goto dc
	}
db:
	if ak == 0 {
		goto aj
	}
	je = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < je {
		goto aj
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jf
	if jf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	ji = 0
	jj = dp
	bB = ji
	bC = ji
dd:
	Fn11033(m, bz, b+112, b+108, b+104)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jk {
		goto a9
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jl
	if jl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a9:
	jm = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jj
	if b8 == 0 {
		goto ak
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jn {
		goto ak
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jo
	if jo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ak:
	if bC == 0 {
		goto al
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jp {
		goto al
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jq
	if jq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
al:
	if bB == 0 {
		goto am
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jr {
		goto am
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = js
	if js != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto ba
	}
	nw = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if nw == a4 {
		goto ba
	}
	nx = m.Env.PyException_SetTraceback(m, ca, a4)
	a = m.M
ba:
	cb = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	*(*int32)(unsafe.Add(a, uint32(bz)+88)) = ca
	if cb == 0 {
		goto an
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jt {
		goto an
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ju
	if ju != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
an:
	if b9 == 0 {
		goto ao
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jv {
		goto ao
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jw
	if jw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ao:
	if a4 == 0 {
		goto ap
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jx {
		goto ap
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jy
	if jy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ap:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ds
	al = aN
	am = c
	an = d
	ao = e
	ap = g
	aq = h
	goto f
aI:
	lG = m.Env.PyErr_GivenExceptionMatches(m, n, aE)
	a = m.M
	if lG == 0 {
		goto de
	}
	lH = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aF = lH
	goto H
cf:
	gf = 1
	if n == y {
		t = gf
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cX == 0 {
		goto df
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if 1 <= gg {
		goto dg
	}
	bR = 0
	goto I
ci:
	lD = m.G14
	if aE == lD {
		t = bo
		goto a
	}
	cW = n
dh:
	if cW == 0 {
		goto di
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if ge != y {
		cW = ge
		goto dh
	}
	t = bo
	goto a
cg:
	gc = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if !(1 <= gc) {
		bR = 0
		goto I
	}
	cT = cR + 16
	cU = gc + -1
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = base.B2i32(gd == aE) | base.B2i32(gd == y)
	if cV != 0 {
		t = cV
		goto a
	}
	if cU != 0 {
		cT = cT + 4
		cU = cU + -1
		goto dj
	}
	t = cV
	goto a
di:
	lE = m.G14
	bR = base.B2i32(y == lE)
	goto I
df:
	c0 = n
dk:
	if c0 == 0 {
		goto dl
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	if gj != y {
		c0 = gj
		goto dk
	}
	t = gf
	goto a
dg:
	cY = cX + 16
	cZ = gg + -1
dm:
	gh = *(*int32)(unsafe.Add(a, uint32(cY)))
	gi = base.B2i32(gh == y)
	if gh == y {
		t = gi
		goto a
	}
	if cZ != 0 {
		cY = cY + 4
		cZ = cZ + -1
		goto dm
	}
	t = gi
	goto a
dl:
	lF = m.G14
	t = base.B2i32(y == lF)
	goto a
de:
	lI = m.Env.PyErr_GivenExceptionMatches(m, n, y)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	gk = lI
	bS = lJ
	goto cj
c4:
	lT = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+84))
	if -1 < lU {
		goto o
	}
	if -1 < gz {
		goto o
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if lV&1073741824 == 0 {
		goto o
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if lW&64 == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if c1 == 0 {
		goto dn
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if gA < 1 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	gB = gA
	c2 = c1 + 16
do:
	lX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if lX == az {
		goto ad
	}
	gC = gB + -1
	if gC == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	gB = gC
	c2 = c2 + 4
	goto do
o:
	lZ = m.Env.PyErr_GivenExceptionMatches(m, aG, az)
	a = m.M
	c4 = lZ
	goto a7
dn:
	c3 = aG
dp:
	if c3 == 0 {
		goto dq
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if gD != az {
		c3 = gD
		goto dp
	}
	goto ad
dq:
	lY = m.G14
	c4 = base.B2i32(az == lY)
	goto a7
c6:
	mc = m.Env.PyObject_GetAttr(m, p, gG)
	a = m.M
	o = mc
	goto c7
p:
	F = b3
	G = b4
	aN = b5
	H = 0
	I = b6
	J = o
	goto g
aq:
	b3 = dn
	b4 = do
	b5 = aA
	b6 = 0
	goto p
j:
	dm = 0
	b3 = dm
	b4 = dm
	b5 = by
	b6 = dm
	goto p
bb:
	by = 194
	goto j
bc:
	dl = 0
	b3 = dl
	b4 = dl
	b5 = 194
	b6 = dl
	goto p
q:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hC {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hC + 1
dr:
	dc = 199
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto ds
	}
	dd = 0
	ag = dd
	ah = dd
	ai = dc
	aj = dd
c:
	F = ag
	G = ah
	aN = ai
	H = l0
	I = aj
	J = 0
	goto g
ar:
	hA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hA {
		goto q
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hB
	if hB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto q
c8:
	gI = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[433])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[442])))
	me = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, md, c5, me)
	a = m.M
	if bp == 0 {
		goto dt
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gJ {
		Z = bp
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gJ + 1
	Z = bp
bd:
	mi = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[443])))
	mj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if gN == 0 {
		goto du
	}
	mk = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, Z, gM)
	a = m.M
	aH = mk
dv:
	if aH != 0 {
		goto dw
	}
	g2 = 0
	g3 = Z
dx:
	g4 = 0
	F = g2
	G = g4
	aN = aA
	H = g3
	I = g4
	J = o
	goto g
dt:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto dy
	}
	mf = m.G11
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_GivenExceptionMatches(m, gK, mg)
	a = m.M
	if mh == 0 {
		by = aA
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	gL = Fn11053(m, c5)
	a = m.M
	if gL == 0 {
		by = aA
		goto j
	}
	Z = gL
	goto bd
du:
	ml = m.Env.PyObject_GetAttr(m, Z, gM)
	a = m.M
	aH = ml
	goto dv
dz:
	g5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g5 {
		goto be
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g6
	if g6 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	if g1 != 0 {
		goto ar
	}
	g7 = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[433])))
	c9 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[442])))
	mw = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mv, c9, mw)
	a = m.M
	if br == 0 {
		goto dA
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g8 {
		ab = br
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = g8 + 1
	ab = br
bf:
	mA = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[444])))
	mB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if hc == 0 {
		goto dB
	}
	mC = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, ab, hb)
	a = m.M
	aJ = mC
dC:
	if aJ != 0 {
		goto dD
	}
	hd = 0
	F = c8
	G = hd
	aN = 194
	H = ab
	I = hd
	J = o
	goto g
dw:
	gO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gO {
		goto bg
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gP
	if gP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bg:
	c6 = 0
	gQ = Fn11222(m, o, aH)
	a = m.M
	if gQ < c6 {
		dn = c6
		do = aH
		goto aq
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gR {
		goto bh
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gS
	if gS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bh:
	if gQ != 0 {
		goto ar
	}
	gT = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[433])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[442])))
	mn = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, mm, c7, mn)
	a = m.M
	if bq == 0 {
		goto dE
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gU {
		aa = bq
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gU + 1
	aa = bq
bi:
	mr = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[445])))
	ms = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gY == 0 {
		goto dF
	}
	mt = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, aa, gX)
	a = m.M
	aI = mt
dG:
	if aI == 0 {
		dn = c6
		do = aa
		goto aq
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gZ {
		goto bj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g0
	if g0 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bj:
	c8 = 0
	g1 = Fn11222(m, o, aI)
	a = m.M
	if c8 <= g1 {
		goto dz
	}
	g2 = c8
	g3 = aI
	goto dx
dE:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto dH
	}
	mo = m.G11
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, gV, mp)
	a = m.M
	if mq == 0 {
		by = aA
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	gW = Fn11053(m, c7)
	a = m.M
	if gW == 0 {
		by = aA
		goto j
	}
	aa = gW
	goto bi
dF:
	mu = m.Env.PyObject_GetAttr(m, aa, gX)
	a = m.M
	aI = mu
	goto dG
dA:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dI
	}
	mx = m.G11
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_GivenExceptionMatches(m, g9, my)
	a = m.M
	if mz == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	ha = Fn11053(m, c9)
	a = m.M
	if ha == 0 {
		goto bb
	}
	ab = ha
	goto bf
dB:
	mD = m.Env.PyObject_GetAttr(m, ab, hb)
	a = m.M
	aJ = mD
	goto dC
dD:
	he = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < he {
		goto bk
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hf
	if hf != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	da = 0
	hg = Fn11222(m, o, aJ)
	a = m.M
	if hg < da {
		dn = da
		do = aJ
		goto aq
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hh {
		goto bl
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hi
	if hi != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bl:
	if hg != 0 {
		goto ar
	}
	hj = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[433])))
	db = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[442])))
	mF = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, mE, db, mF)
	a = m.M
	if bs == 0 {
		goto dJ
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hk {
		ac = bs
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk + 1
	ac = bs
bm:
	mJ = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[446])))
	mK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if ho == 0 {
		goto dK
	}
	mL = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ac, hn)
	a = m.M
	aK = mL
dL:
	if aK != 0 {
		goto dM
	}
	b3 = da
	b4 = ac
	b5 = 194
	b6 = 0
	goto p
dJ:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto dN
	}
	mG = m.G11
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hl, mH)
	a = m.M
	if mI == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	hm = Fn11053(m, db)
	a = m.M
	if hm == 0 {
		goto bc
	}
	ac = hm
	goto bm
dK:
	mM = m.Env.PyObject_GetAttr(m, ac, hn)
	a = m.M
	aK = mM
	goto dL
dM:
	hp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hp {
		goto bn
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hq
	if hq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bn:
	hr = 0
	hs = Fn11222(m, o, aK)
	a = m.M
	if !(hr <= hs) {
		ht = 0
		F = ht
		G = hr
		aN = aA
		H = aK
		I = ht
		J = o
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bo:
	hw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bp:
	if hs != 0 {
		goto q
	}
	mN = m.Env.PyThreadState_Get(m)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11078(m, mN, mO, p, mP)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	hy = bU
	hz = 210
	goto c9
ds:
	hD = 0
	hE = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[317])))
	mR = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[447])))
	mS = m.Env.PyDict_SetItem(m, q, mQ, mR)
	a = m.M
	if mS < hD {
		hF = hD
		goto dO
	}
	bV = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[448])))
	mV = m.Env.PyDict_SetItem(m, q, mU, p)
	a = m.M
	if bV <= mV {
		goto dP
	}
	hF = bV
dO:
	ag = hF
	ah = q
	ai = dc
	aj = 0
	goto c
dP:
	hG = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[433])))
	de = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[449])))
	mX = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mW, de, mX)
	a = m.M
	if bt == 0 {
		goto dQ
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hH {
		ad = bt
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hH + 1
	ad = bt
bq:
	m1 = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[450])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if hL == 0 {
		goto dR
	}
	m3 = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, ad, hK)
	a = m.M
	ae = m3
dS:
	if ae != 0 {
		goto dT
	}
	ag = bV
	ah = q
	ai = 201
	aj = ad
	goto c
br:
	ag = bV
	ah = q
	ai = 201
	aj = 0
	goto c
dQ:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto dU
	}
	mY = m.G11
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, hI, mZ)
	a = m.M
	if m0 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	hJ = Fn11053(m, de)
	a = m.M
	if hJ == 0 {
		goto br
	}
	ad = hJ
	goto bq
dR:
	m4 = m.Env.PyObject_GetAttr(m, ad, hK)
	a = m.M
	ae = m4
	goto dS
dT:
	hM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bs:
	m5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m6 = m.G43
	if m5 == m6 {
		goto dV
	}
	hS = -2147483647
	bu = ae
	a1 = 0
	hT = b + 52
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = Fn11037(m, bu, hT, hS)
	a = m.M
	if a1 == 0 {
		goto as
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hU {
		goto as
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hV
	if hV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
as:
	hW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hW {
		goto bt
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hX
	if hX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	if a2 != 0 {
		goto dX
	}
	hY = 0
	ag = hY
	ah = q
	ai = 201
	aj = hY
	goto c
dV:
	df = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hO {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hO + 1
dY:
	hP = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hP {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hP + 1
dZ:
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hQ {
		goto bu
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hR
	if hR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bu:
	hS = 2
	bu = df
	a1 = dg
	hT = b + 48
	goto dW
dX:
	hZ = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[451])))
	m9 = m.Env.PyDict_SetItem(m, q, m8, a2)
	a = m.M
	if m9 < hZ {
		ag = a2
		ah = q
		ai = dc
		aj = hZ
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h0 {
		goto bv
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h1
	if h1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bW = m.Env.PyObject_VectorcallMethod(m, nb, b+48, int32(-2147483646), int32(0))
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h2 {
		goto bw
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3
	if h3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bw:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h4 {
		goto bx
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h5
	if h5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bx:
	aL = 0
	if bW == 0 {
		di = 0
		dj = 198
		dk = aL
		goto a8
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h6 {
		goto by
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h7
	if h7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
by:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h8 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h8 + 1
d0:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h9 + 1
d1:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ia
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bv = m.Env.PyObject_VectorcallMethod(m, nd, b+48, int32(-2147483647), ia)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ib {
		goto bz
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ic
	if ic != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bz:
	id = 203
	if bv == 0 {
		iY = 0
		iZ = l0
		i0 = id
		i1 = aL
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bX = m.Env.PyObject_VectorcallMethod(m, nf, b+48, int32(-2147483646), int32(0))
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ie {
		goto bA
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ig
	if ig != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bA:
	ih = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ih {
		goto bB
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ii
	if ii != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bB:
	if bX == 0 {
		di = 0
		dj = id
		dk = aL
		goto a8
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ij {
		goto bC
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ik
	if ik != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bC:
	il = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < il {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = il + 1
d2:
	im = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[433])))
	dh = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[453])))
	nh = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ng, dh, nh)
	a = m.M
	if bw == 0 {
		goto d3
	}
	in = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < in {
		af = bw
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = in + 1
	af = bw
bD:
	nl = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[454])))
	nm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if ir == 0 {
		goto d4
	}
	nn = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, af, iq)
	a = m.M
	aM = nn
d5:
	is = 204
	if aM != 0 {
		goto d6
	}
	ag = 0
	ah = af
	ai = is
	aj = aL
	goto c
bE:
	iX = 0
	ag = iX
	ah = iX
	ai = 204
	aj = aL
	goto c
d3:
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto d7
	}
	ni = m.G11
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, io, nj)
	a = m.M
	if nk == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	ip = Fn11053(m, dh)
	a = m.M
	if ip == 0 {
		goto bE
	}
	af = ip
	goto bD
d4:
	no = m.Env.PyObject_GetAttr(m, af, iq)
	a = m.M
	aM = no
	goto d5
d6:
	it = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < it {
		goto bF
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iu
	if iu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	np = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[163])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if iw == 0 {
		goto d8
	}
	nr = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, l0, iv)
	a = m.M
	a3 = nr
d9:
	if a3 != 0 {
		goto ea
	}
	ag = aM
	ah = 0
	ai = 205
	aj = aL
	goto c
d8:
	ns = m.Env.PyObject_GetAttr(m, l0, iv)
	a = m.M
	a3 = ns
	goto d9
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bY = m.Env.PyObject_VectorcallMethod(m, nu, b+48, int32(-2147483637), int32(0))
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ix {
		goto bG
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iy
	if iy != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bG:
	iz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iz {
		goto bH
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iA
	if iA != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bH:
	iB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iB {
		goto bI
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iC
	if iC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bI:
	bx = 0
	if bY == bx {
		F = bx
		G = bx
		aN = is
		H = bx
		I = aL
		J = bx
		goto g
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iD {
		goto bJ
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iE
	if iE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bJ:
	iF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iF {
		goto bK
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iG
	if iG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bK:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bZ == 0 {
		goto at
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iH {
		goto at
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iI
	if iI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
at:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iJ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b0 == iJ {
		goto au
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iK {
		goto au
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iL
	if iL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
au:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iM
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b1 == iM {
		goto av
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iN {
		goto av
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iO
	if iO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
av:
	iP = *(*int32)(unsafe.Add(a, uint32(r)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = W
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iQ
	if b2 == iQ {
		goto aw
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iR {
		goto aw
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iS
	if iS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aw:
	if f == 0 {
		goto ax
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		goto ax
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if i == 0 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iV {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iW
	if iW == 0 {
		dt = c
		du = d
		dv = e
		dw = g
		dx = h
		goto M
	}
	K = c
	L = d
	N = e
	O = g
	P = h
	goto b
dc:
	dq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jg {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jg + 1
eb:
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bA != 0 {
		goto ec
	}
	dr = 0
bL:
	jj = ak
	bB = dr
	bC = dq
	goto dd
ec:
	jh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jh {
		dr = bA
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jh + 1
	dr = bA
	goto bL
aD:
	jH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jH {
		goto bM
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jI
	if jI != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bM:
	jJ = m.G5
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < jK {
		aO = b
		aP = jJ
		Q = cd
		R = ce
		S = cf
		T = cg
		U = ch
		V = ci
		goto e
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = jK + 1
	aO = b
	aP = jL
	Q = cd
	R = ce
	S = cf
	T = cg
	U = ch
	V = ci
	goto e
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
}
func Fn11253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c6, b, d, c7, c8, aK, c9, da, db, aL, dc, al, dd, G, aM int32
	var aN, de, df, dg, aO, aP, n, dh, aQ, di, aR, dj, dk, o, aS, aT int32
	var aU, dl, dm, am, an, aV, aW, aX, aY, H, z, aZ, a0, dn, Q, a1 int32
	var a2, a3, a4, a5, a6, do, a7, ao, dp, a8, dq, dr, i, I, ds, dt int32
	var du, dv, a9, ba, bb, bc, A, bd, be, dw, dx, k, bf, bg, dy, bh int32
	var bi, dz, dA, dB, dC, bj, R, bk, bl, bm, dD, dE, S, dF, dG, J int32
	var ap, bn, bo, dH, aq, r, dI, bp, ar, bq, as, br, dJ, T, f, g int32
	var B, bs, dK, dL, dM, bt, bu, bv, U, bw, bx, by, V, bz, bA, bB int32
	var bC, bD, bE, bF, dN, e, dO, s, dP, j, dQ, dR, dS, K, at, au int32
	var bG, bH, av, aw, bI, ax, dT, ay, bJ, dU, bK, az, bL, aA, aB, bM int32
	var bN, aC, bO, dV, h, W, dW, dX, bP, X, bQ, bR, bS, bT, Y, bU int32
	var bV, bW, bX, bY, bZ, C, b0, b1, dY, dZ, b2, b3, b4, b5, Z, b6 int32
	var b7, b8, b9, aa, ca, cb, D, cc, cd, d0, d1, aD, ce, cf, ab, cg int32
	var d2, ch, d3, d4, ac, ci, cj, p, ck, d5, ad, d6, cl, d7, cm, d8 int32
	var d9, E, ea, eb, ec, ed, ee, ef, cn, co, cp, t, cq, cr, eg, eh int32
	var q, ei, cs, ej, ct, ek, el, l, cu, cv, em, cw, aE, en, cx, eo int32
	var ep, u, eq, er, aF, aG, cy, cz, cA, cB, ae, F, cC, cD, es, et int32
	var eu, v, cE, L, cF, cG, cH, cI, cJ, cK, aH, ev, ew, af, cL, cM int32
	var cN, cO, ex, cP, ag, cQ, cR, aI, cS, cT, cU, N, O, P, cV, cW int32
	var cX, ah, ai, aj, ak, cY, cZ, w, x, y, c0, c1, c2, c3, c, ey int32
	var c4, ez, c5 int32
	var eA float64
	aJ = 0
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		c5 = aJ
	}
X:
	m.G0 = b + 32
	return c5
u:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c5 = ez
	goto X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11061(m, l0)
	a = m.M
	goto u
a:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ey == 0 {
		goto c
	}
	c4 = m.G1
	Fn11234(m)
	a = m.M
	Fn11032(m, c4+46449, c, c4+933)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[456])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aR == 0 {
		goto Y
	}
	dj = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, n, aQ)
	a = m.M
	o = dj
Z:
	if o != 0 {
		goto aa
	}
	aS = 0
	ah = aS
	ai = n
	aj = 419
	ak = aS
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		w = ah
		x = aj
		y = ak
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		w = ah
		x = aj
		y = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = ah
	x = aj
	y = ak
f:
	if w == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		c = x
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		c = x
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
W:
	if l2 != 0 {
		goto ac
	}
	c = 432
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 413
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+79133)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[433])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[457])))
	dd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dc, al, dd)
	a = m.M
	if G == 0 {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		n = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	n = G
	goto e
ae:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto v
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, aN, df)
	a = m.M
	if dg != 0 {
		goto af
	}
	c = 419
	goto a
v:
	aO = Fn11053(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 419
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
Y:
	dk = m.Env.PyObject_GetAttr(m, n, aQ)
	a = m.M
	o = dk
	goto Z
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto ah
	}
	H = o
	z = 0
	aZ = b + 4
	a0 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	Q = Fn11037(m, H, aZ, a0)
	a = m.M
	if z == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if Q != 0 {
		goto aj
	}
	c = 419
	goto a
ah:
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	H = am
	z = an
	aZ = b
	a0 = 2
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	do = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[432])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a8 == 0 {
		goto am
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ao, a7)
	a = m.M
	i = dq
an:
	I = 420
	if i == 0 {
		c = I
		goto a
	}
	ds = m.G31
	if i == ds {
		goto A
	}
	dt = m.G30
	if i == dt {
		goto A
	}
	du = m.G5
	if i != du {
		goto ao
	}
A:
	dv = m.G31
	ba = base.B2i32(i == dv)
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
aq:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyObject_VectorcallMethod(m, dx, b, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if k == 0 {
		c = I
		goto a
	}
	dy = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[459])))
	if k != bh {
		goto ar
	}
	R = 0
i:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R == 0 {
		goto C
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 421
	dF = m.G25
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	J = Fn11037(m, dG, b+4, -2147483647)
	a = m.M
	if J == bm {
		c = S
		goto a
	}
	ap = 0
	Fn11082(m, J, ap, ap, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		c = S
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
am:
	dr = m.Env.PyObject_GetAttr(m, ao, a7)
	a = m.M
	i = dr
	goto an
d:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto F
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = 431
	if O == 0 {
		w = N
		x = cX
		y = P
		goto f
	}
	ah = N
	ai = O
	aj = cX
	ak = P
	goto ab
G:
	N = cU
	O = cr
	P = 0
	goto d
as:
	aI = 429
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		c = aI
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		c = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = aI
	goto a
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		c = I
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	c = I
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a9 < 0 {
		ag = i
		goto H
	}
	ba = a9
	goto ap
C:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = dH
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	dI = m.G5
	if r != dI {
		goto av
	}
au:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bp != 0 {
		aq = bp
		goto at
	}
	ar = 0
	T = ar
	f = ar
	g = ar
aw:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bt = m.Env.PyObject_VectorcallMethod(m, dM, b, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if bt == 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if U == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = T
	if V == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dz = m.G36
	if bi == dz {
		dA = *(*int32)(unsafe.Add(a, uint32(k)+8))
		R = (dA ^ -1) & 1
		goto i
	}
	dB = m.G35
	if bi == dB {
		eA = *(*float64)(unsafe.Add(a, uint32(k)+8))
		R = base.F64_ne(eA, float64(0))
		goto i
	}
	dC = m.Env.PyObject_RichCompare(m, k, bh, int32(3))
	a = m.M
	bj = Fn11229(m, dC)
	a = m.M
	if bj < 0 {
		ag = k
		goto H
	}
	R = bj
	goto i
av:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = br + 1
aA:
	dJ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	T = r
	f = as
	g = dJ
	goto aw
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF != 0 {
		goto aB
	}
	e = 0
aC:
	dO = m.G80
	s = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = m.G79
	if e == s {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(dP)))
	if e == j {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+84))
	if -1 < dR {
		goto J
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dS&64 == 0 {
		goto J
	}
	if s == 0 {
		goto aD
	}
	K = 1
	if e == s {
		h = K
		goto b
	}
	if e == j {
		h = K
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if at != 0 {
		goto aE
	}
	au = e
aF:
	if au == 0 {
		goto aG
	}
	bG = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bG != s {
		au = bG
		goto aF
	}
	h = K
b:
	W = h
n:
	bP = W
aH:
	if bP == 0 {
		goto aI
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bQ
	if X == bQ {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = T
	if Y == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	b2 = m.Env.PyObject_VectorcallMethod(m, dZ, b, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto K
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if b2 != 0 {
		goto aK
	}
	c = 426
	goto a
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dN
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cc + 1
aL:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aD = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483647), cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if aD != 0 {
		goto aM
	}
	c = 427
	goto a
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	if Z == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aa = 423
	if g == 0 {
		c = aa
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		c = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aa
	goto a
J:
	dW = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dW != 0 {
		goto m
	}
	dX = m.Env.PyErr_GivenExceptionMatches(m, e, j)
	a = m.M
	bP = dX
	goto aH
aD:
	bK = 1
	if e == j {
		h = bK
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if az == 0 {
		goto aN
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= bL {
		goto aO
	}
	W = 0
	goto n
aG:
	dT = m.G14
	if s == dT {
		h = K
		goto b
	}
	ay = e
aP:
	if ay == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bJ != j {
		ay = bJ
		goto aP
	}
	h = K
	goto b
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if !(1 <= bH) {
		W = 0
		goto n
	}
	av = at + 16
	aw = bH + -1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = base.B2i32(bI == s) | base.B2i32(bI == j)
	if ax != 0 {
		h = ax
		goto b
	}
	if aw != 0 {
		av = av + 4
		aw = aw + -1
		goto aR
	}
	h = ax
	goto b
aQ:
	dU = m.G14
	W = base.B2i32(j == dU)
	goto n
aN:
	aC = e
aS:
	if aC == 0 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bO != j {
		aC = bO
		goto aS
	}
	h = bK
	goto b
aO:
	aA = az + 16
	aB = bL + -1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	bN = base.B2i32(bM == j)
	if bM == j {
		h = bN
		goto b
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto aU
	}
	h = bN
	goto b
aT:
	dV = m.G14
	h = base.B2i32(j == dV)
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = d2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[175])))
	ac = m.Env.PyObject_VectorcallMethod(m, d4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn11010(m, ab)
	a = m.M
	if ac == 0 {
		c = 428
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		ad = p
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ck + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = d5
aW:
	d6 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[222])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cm == 0 {
		goto aX
	}
	d8 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ad, cl)
	a = m.M
	E = d8
aY:
	if E == 0 {
		goto as
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[184])))
	cn = m.Env.PyObject_VectorcallMethod(m, ef, b, int32(-2147483642), int32(0))
	a = m.M
	Fn11010(m, p)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if cn != 0 {
		goto aZ
	}
	c = 429
	goto a
aX:
	d9 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d9
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[463])))
	q = Fn11036(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[464])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ct == 0 {
		goto a1
	}
	ek = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, q, cs)
	a = m.M
	l = ek
a2:
	if l == 0 {
		cU = q
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto O
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	em = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[214])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	en = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cx == 0 {
		goto a3
	}
	eo = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, aE, cw)
	a = m.M
	u = eo
a4:
	if u != 0 {
		goto a5
	}
	N = 0
	O = cr
	P = l
	goto d
a1:
	el = m.Env.PyObject_GetAttr(m, q, cs)
	a = m.M
	l = el
	goto a2
a3:
	ep = m.Env.PyObject_GetAttr(m, aE, cw)
	a = m.M
	u = ep
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G43
	if eq == er {
		goto a6
	}
	ae = 0
	F = l
	cC = -2147483646
	cD = b | 4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[465])))
	if v == 0 {
		N = u
		O = ae
		P = F
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cE + 1
a8:
	L = m.Env.PyObject_Vectorcall(m, F, cD, cC, v)
	a = m.M
	Fn11010(m, ae)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto P
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if L != 0 {
		goto a9
	}
	aH = 0
	N = aH
	O = aH
	P = aH
	goto d
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cz + 1
bb:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	ae = aG
	F = aF
	cC = 3
	cD = b
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	af = m.Env.PyObject_VectorcallMethod(m, ew, b, int32(-2147483646), int32(0))
	a = m.M
	Fn11010(m, t)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	if af == 0 {
		c = 430
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		goto U
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cO
	if cO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = Fn11233(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 432
	goto a
bc:
	Fn11071(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn11335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, i6, b, cI, bH, bI, cJ, bJ, cK, bK, cL, i7, i8, cM, i9, cN int32
	var ja, cO, aZ, jb, bL, jc, a0, cP, bM, bN, cQ, bO, cR, jd, cS, je int32
	var cT, aw, jf, cU, cV, jg, jh, ji, e, aj, c, L, cW, bP, jj, jk int32
	var jl, jm, a1, jn, jo, cX, jp, cY, jq, jr, Y, bQ, a2, js, ax, cZ int32
	var jt, ju, jv, bR, ay, c0, c1, jw, jx, ak, c2, c3, c4, bS, jy, jz int32
	var al, c5, c6, c7, a3, c8, c9, jA, da, jB, db, jC, jD, x, dc, jE int32
	var jF, jG, jH, dd, de, df, dg, dh, di, dj, jI, dk, dl, jJ, dm, jK int32
	var dn, jL, jM, Z, do, dp, dq, dr, ds, dt, du, dv, dw, jN, dx, jO int32
	var dy, jP, jQ, j, bT, a4, bU, jR, bV, dz, dA, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, az, j3, aA, bW, dB, j4, j5, aB, dC, dD int32
	var bX, dE, j6, j7, am, dF, dG, a5, dH, dI, dJ, dK, j8, dL, j9, dM int32
	var ka, kb, a6, dN, dO, d, kc, dP, kd, dQ, ke, kf, y, dR, kg, kh int32
	var ki, kj, dS, dT, dU, dV, dW, dX, kk, dY, kl, dZ, km, kn, z, ko int32
	var kp, kq, kr, d0, d1, d2, d3, d4, d5, ks, d6, kt, d7, ku, kv, aa int32
	var d8, kw, bY, kx, aC, d9, ea, ky, kz, kA, eb, N, kB, ec, kC, ed int32
	var kD, kE, ab, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, kF int32
	var bZ, kG, aD, eq, er, kH, kI, kJ, es, O, kK, et, kL, eu, kM, kN int32
	var F, ev, ew, ex, kO, kP, a7, a8, ey, ez, eA, eB, an, aE, eC, eD int32
	var kQ, kR, aF, eE, eF, eG, eH, eI, eJ, eK, eL, kS, eM, kT, eN, kU int32
	var kV, k, b0, b1, eO, kW, kX, ao, b2, eP, eQ, eR, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, eS, eT, k6, ac, ap, eU, eV, eW, k7, eX, k8, eY int32
	var k9, la, eZ, e0, e1, e2, e3, e4, e5, lb, e6, lc, e7, ld, le, A int32
	var e8, lf, lg, lh, li, e9, fa, fb, fc, fd, o, lj, b3, ad, lk, fe int32
	var b4, ff, b5, fg, ll, aG, l, n, lm, fh, ln, fi, lo, lp, r, fj int32
	var lq, lr, fk, ls, lt, lu, p, fl, fm, lv, lw, lx, ly, fn, fo, fp int32
	var fq, lz, a9, lA, ba, lB, lC, B, fr, fs, lD, lE, aH, ft, b6, fu int32
	var fv, fw, fx, fy, fz, lF, lG, s, fA, fB, lH, lI, aI, fC, b7, fD int32
	var fE, fF, fG, fH, fI, fJ, lJ, fK, lK, fL, bb, fM, fN, fO, fP, lL int32
	var fQ, lM, fR, lN, lO, fS, fT, fU, b8, fV, fW, aJ, fX, P, b9, fY int32
	var lP, i, lQ, ae, lR, C, lS, lT, lU, aK, ca, cb, fZ, f0, cc, cd int32
	var f1, ce, lV, cf, f2, lW, f3, cg, f4, ch, ci, f5, f6, cj, f7, lX int32
	var t, bc, lY, lZ, f8, f9, ga, l4, gb, l5, gc, l6, l7, af, ck, l8 int32
	var gd, l9, ge, ma, mb, aq, mc, md, bd, gf, gg, gh, gi, gj, gk, gl int32
	var gm, be, gn, gp, gq, bf, gr, gs, gt, bg, gu, gv, gw, bh, gx, gy int32
	var gz, gA, gB, gC, gD, me, gE, mf, gF, mg, gG, mh, cl, V, G, mi int32
	var gH, mj, mk, ml, mm, mn, gI, cm, gJ, cn, co, gK, gL, cp, gM, mo int32
	var aL, gN, mp, cq, gO, u, gP, mq, gQ, mr, gR, ms, mt, D, gS, mu int32
	var mv, bi, gT, cr, gU, gV, gW, gX, gY, mw, gZ, mx, cs, g0, g1, ct int32
	var g2, g3, g4, cu, g5, bj, g6, g7, my, mz, mA, mB, mC, mD, cv, g8 int32
	var mE, cw, mF, mG, mH, mI, mJ, g9, ha, hb, hc, mK, mL, mM, mN, mO int32
	var mP, mQ, hd, v, he, hf, hg, mR, mS, bk, hh, hi, hj, hk, mT, hl int32
	var mU, cx, hm, hn, cy, ho, hp, hq, cz, hr, bl, hs, ht, mV, mW, mX int32
	var mY, mZ, m0, cA, cB, cC, cD, cE, bm, m1, bn, aM, m2, cF, hu, bo int32
	var hv, m3, m4, E, H, hw, m5, m6, hx, bp, hy, m7, hz, m8, m9, na int32
	var hA, bq, hB, hC, hD, hE, hF, hG, nb, hH, nc, hI, nd, ne, W, hJ int32
	var cG, ar, aN, br, nf, hK, ng, hL, nh, ni, ag, as, hM, hN, hO, hP int32
	var hQ, ah, hR, hS, hT, hU, nj, hV, nk, hW, nl, nm, hX, hY, hZ, h0 int32
	var h1, cH, nn, no, aO, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, X, np, ih, ii, ij, at, au, av, ik, bs, il, im, in int32
	var io, aP, ip, iq, ir, is, it, iu, iv, iw, I, J, K, f, g, h int32
	var ix, Q, R, S, T, U, iy, aQ, aR, aS, aT, aU, aV, iz, iA, ai int32
	var bt, bu, bv, bw, iB, iC, aW, aX, iD, iE, bx, iF, iG, by, iH, iI int32
	var iJ, iK, iL, iM, iN, q, w, iO, iP, bz, iQ, iR, bA, iS, iT, bB int32
	var iU, iV, iW, bC, nq, nr, ns, bD, iX, iY, bE, iZ, i0, bF, i1, i2 int32
	var i3, aY int32
	var nt, nu, nv, nw, i4, i5 int64
	var nx float64
	_, _, _ = jf, ji, ns
	bG = 0
	i6 = m.G0
	b = i6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cI = m.G1
	nt = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nu
	if l3 == bG {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH < 0 {
		goto t
	}
	if bH == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 47209
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 30796
	jf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bt
	}
	cU = aw + 6360
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	if l2 < 2 {
		goto bv
	}
	cV = 3
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, aw+124823, b)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == 0 {
		goto u
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iZ {
		goto u
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = i0
	if i0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bF == 0 {
		goto v
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < i1 {
		goto v
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = i2
	if i2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
v:
	i3 = m.G1
	Fn11032(m, i3+47033, 1282, i3+933)
	a = m.M
	aY = 0
l:
	m.G0 = b + 128
	return aY
t:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bD == 0 {
		goto k
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iX {
		goto k
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iY
	if iY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 47209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC + 30796
	nq = m.G10
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, bC+124823, b+32)
	a = m.M
	goto t
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cW + 1
bx:
	bP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(bP)+84))
	jk = m.G38
	if bP == jk {
		goto m
	}
	if jj&134217728 != 0 {
		goto m
	}
	jl = m.G38
	jm = m.Env.PyType_IsSubtype(m, bP, jl)
	a = m.M
	if jm != 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jn = m.G82
	if a1 == jn {
		goto m
	}
	jo = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[469])))
	jp = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if cY == 0 {
		goto by
	}
	jq = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, a1, cX)
	a = m.M
	Y = jq
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	bQ = 1285
	a2 = 0
	if Y == a2 {
		f = e
		g = a2
		h = bQ
		goto a
	}
	js = m.G1
	ax = m.Env.PyObject_Repr(m, Y)
	a = m.M
	if ax != 0 {
		goto bA
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	f = e
	g = cZ
	h = bQ
a:
	ix = 0
	Q = ix
	R = ix
	S = f
	T = g
	U = h
f:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if iy == 0 {
		ai = Q
		bt = R
		bu = S
		bv = T
		bw = U
		goto w
	}
	aQ = Q
	aR = R
	aS = iy
	aT = S
	aU = T
	aV = U
ab:
	iz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iz {
		ai = aQ
		bt = aR
		bu = aT
		bv = aU
		bw = aV
		goto w
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iA
	if iA != 0 {
		ai = aQ
		bt = aR
		bu = aT
		bv = aU
		bw = aV
		goto w
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ai = aQ
	bt = aR
	bu = aT
	bv = aU
	bw = aV
w:
	if ai == 0 {
		goto x
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iB {
		goto x
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iC
	if iC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	aW = bt
	aX = bv
	iD = bu
	iE = bw
bB:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bx == 0 {
		goto y
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iF {
		goto y
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iG
	if iG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
y:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by == 0 {
		goto z
	}
	iH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iH {
		goto z
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iI
	if iI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iJ {
		goto A
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iK
	if iK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if aX == 0 {
		goto B
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iL {
		goto B
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iM
	if iM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
B:
	iN = m.G1
	Fn11032(m, iN+47033, iE, iN+933)
	a = m.M
	q = 0
	w = iD
d:
	iO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iO {
		goto ac
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iP
	if iP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bz == 0 {
		goto C
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iQ {
		goto C
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iR
	if iR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bA == 0 {
		goto D
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iS {
		goto D
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iT
	if iT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bB == 0 {
		aY = q
		goto l
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iU {
		aY = q
		goto l
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iV
	if iV != 0 {
		aY = q
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	aY = q
	goto l
W:
	switch l2 + -2 {
	case 0:
		bM = bG
		goto ad
	case 1:
		goto bC
	default:
		goto bs
	}
X:
	i7 = m.G1
	i8 = Fn11199(m, l3, l1+l2<<2, b+64, b+80, l2, bH, i7+47209)
	a = m.M
	if i8 < 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cM != 0 {
		aZ = cM
		goto bD
	}
	i9 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < cN {
		goto bE
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = cN + 1
bE:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	aZ = cO
bD:
	if 1 < uint32(l2) {
		e = aZ
		goto g
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if jb == 0 {
		iW = l2
		goto aa
	}
	bL = l2 + 1
	if bL == 2 {
		e = aZ
		goto g
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b+80+bL<<2)))
	if jc == 0 {
		iW = bL
		goto aa
	}
	e = aZ
	goto g
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cL {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cL + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	goto X
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cK {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cK + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	goto Y
br:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cJ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cJ + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	goto Z
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cR + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	if bM != 0 {
		e = bM
		goto g
	}
	jd = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < cS {
		goto bK
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = cS + 1
bK:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
	e = cT
	goto g
bC:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cP {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cP + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	bM = a0
	goto ad
bt:
	cU = aw + 7330
	goto bu
bv:
	cV = 2
	goto bw
c:
	aW = 0
	aX = I
	iD = J
	iE = K
	goto bB
m:
	jA = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[470])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if db == 0 {
		goto bM
	}
	jC = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	x = jC
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	dc = 0
	if x != 0 {
		goto bO
	}
	I = dc
	J = e
	K = 1287
	goto c
by:
	jr = m.Env.PyObject_GetAttr(m, a1, cX)
	a = m.M
	Y = jr
	goto bz
bA:
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[471])))
	ju = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	jv = m.G17
	if ju != jv {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	ay = ax
bQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[472])))
	ak = m.Env.PyUnicode_Concat(m, jx, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	c2 = 1284
	if ak == 0 {
		f = e
		g = a2
		h = c2
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
af:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	jy = m.G10
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	al = Fn11037(m, jz, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	if al == c7 {
		f = e
		g = bS
		h = c2
		goto a
	}
	a3 = 0
	Fn11082(m, al, a3, a3, a3)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto ah
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	I = a3
	J = e
	K = 1284
	goto c
bP:
	bR = Fn11237(m, ax, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	if bR == 0 {
		f = e
		g = a2
		h = bQ
		goto a
	}
	ay = bR
	goto bQ
bM:
	jD = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	x = jD
	goto bN
bO:
	jE = m.G31
	if x == jE {
		goto ai
	}
	jF = m.G30
	if x == jF {
		goto ai
	}
	jG = m.G5
	if x != jG {
		goto bR
	}
ai:
	jH = m.G31
	df = base.B2i32(x == jH)
bS:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if df == 0 {
		d = e
		goto ak
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = di + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	dj = 0
	jI = m.G5
	dk = Fn11336(m, e, jI)
	a = m.M
	if dj <= dk {
		goto bU
	}
	dl = 0
	aQ = dj
	aR = dl
	aS = e
	aT = e
	aU = dl
	aV = 1288
	goto ab
bR:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dd <= de {
		df = de
		goto bS
	}
	f = e
	g = dd
	h = 1287
	goto a
al:
	f = iv
	g = 0
	h = iw
	goto a
ak:
	kc = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[473])))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if dQ == 0 {
		goto bV
	}
	ke = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	y = ke
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	dR = 1293
	if y == 0 {
		I = dc
		J = d
		K = dR
		goto c
	}
	kg = m.G31
	if y == kg {
		goto am
	}
	kh = m.G30
	if y == kh {
		goto am
	}
	ki = m.G5
	if y != ki {
		goto bX
	}
am:
	kj = m.G31
	dU = base.B2i32(y == kj)
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	if dU == dX {
		goto ao
	}
	kk = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[470])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if dZ == 0 {
		goto bZ
	}
	km = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	z = km
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	if z != 0 {
		goto b1
	}
	I = 0
	J = d
	K = dR
	goto c
bU:
	if dk == 0 {
		goto b2
	}
	jJ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[470])))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if dn == 0 {
		goto b3
	}
	jL = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	Z = jL
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	do = 1288
	if Z == 0 {
		iv = e
		iw = do
		goto al
	}
	dp = 0
	dq = Fn11336(m, e, Z)
	a = m.M
	if dq < dp {
		f = e
		g = dp
		h = do
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		goto aq
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dv
	if dq == dv {
		goto n
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	jN = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[470])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if dy == dw {
		goto b5
	}
	jP = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	j = jP
b6:
	bT = 1290
	a4 = 0
	if j == a4 {
		f = e
		g = a4
		h = bT
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jR = m.G17
	if bU != jR {
		goto b7
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		dA = bV
		goto b8
	}
	dz = bV + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	dA = dz
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	aA = j
	bW = dA
b9:
	if 1073741823 < bW {
		goto ar
	}
	dB = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[474])))
	aB = m.Env.PyUnicode_Concat(m, j5, aA)
	a = m.M
	if aB == 0 {
		f = e
		g = a4
		h = bT
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		goto as
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD
	if dD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	dE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	j6 = m.G25
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	am = Fn11037(m, j7, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	Fn11010(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	if am != 0 {
		goto ca
	}
	f = e
	g = bX
	h = 1289
	goto a
n:
	j8 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[470])))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if dM == 0 {
		goto cb
	}
	ka = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	a6 = ka
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if a6 != 0 {
		goto cd
	}
	I = 0
	J = e
	K = 1291
	goto c
b2:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto n
b3:
	jM = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	Z = jM
	goto b4
b5:
	jQ = m.Env.PyObject_GetAttr(m, c, dx)
	a = m.M
	j = jQ
	goto b6
b7:
	jS = m.G36
	if bU != jS {
		goto ce
	}
	jT = m.G36
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+44))
	jV = m.T0[jU].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	az = jV
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	if az != 0 {
		goto cf
	}
	Q = j
	R = 0
	S = e
	T = a4
	U = bT
	goto f
ce:
	jW = m.G35
	if bU == jW {
		jX = m.G35
		jY = *(*int32)(unsafe.Add(a, uint32(jX)+44))
		jZ = m.T0[jY].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		az = jZ
		goto au
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[471])))
	j2 = m.Env.PyObject_Format(m, j, j1)
	a = m.M
	az = j2
	goto au
cf:
	j3 = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = az
	bW = j3
	goto b9
ca:
	a5 = 0
	Fn11082(m, am, a5, a5, a5)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	I = a5
	J = e
	K = 1289
	goto c
cb:
	kb = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	a6 = kb
	goto cc
cd:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	d = a6
	goto ak
bV:
	kf = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	y = kf
	goto bW
ax:
	f = d
	g = iu
	h = 1293
	goto a
bX:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dT < dS {
		iu = dS
		goto ax
	}
	dU = dT
	goto bY
ay:
	f = d
	g = 0
	h = 1294
	goto a
az:
	it = 0
	Q = ir
	R = it
	S = d
	T = it
	U = is
	goto f
aA:
	f = d
	g = 0
	h = 1295
	goto a
ao:
	lb = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[475])))
	lc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(lc)+72))
	if e7 == 0 {
		goto cg
	}
	ld = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	A = ld
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	e8 = 1299
	if A == 0 {
		iv = d
		iw = e8
		goto al
	}
	lf = m.G31
	if A == lf {
		goto aB
	}
	lg = m.G30
	if A == lg {
		goto aB
	}
	lh = m.G5
	if A != lh {
		goto ci
	}
aB:
	li = m.G31
	fb = base.B2i32(A == li)
cj:
	fc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if fb != 0 {
		goto h
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	b3 = lj
ck:
	ad = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ad == 0 {
		goto cl
	}
	lk = m.G5
	if ad != lk {
		goto cm
	}
cl:
	fe = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if fe != 0 {
		b3 = fe
		goto ck
	}
	b4 = 0
	aG = b4
	l = b4
	n = b4
cn:
	lm = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[476])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if fi == 0 {
		goto co
	}
	lo = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, c, fh)
	a = m.M
	r = lo
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	if r != 0 {
		goto cq
	}
	aJ = 1302
o:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fX
	P = aJ
p:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	fY = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if fY == b9 {
		i = b9
		goto cr
	}
	lP = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	i = lP
cr:
	lQ = m.G80
	ae = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = m.G79
	if i == ae {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(lR)))
	if i == C {
		goto E
	}
	lS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < lT {
		goto aD
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lU&64 == 0 {
		goto aD
	}
	if ae == 0 {
		goto cs
	}
	aK = 1
	if i == ae {
		t = aK
		goto b
	}
	if i == C {
		t = aK
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ca != 0 {
		goto ct
	}
	cb = i
cu:
	if cb == 0 {
		goto cv
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if fZ != ae {
		cb = fZ
		goto cu
	}
	t = aK
b:
	bc = t
F:
	f8 = bc
cw:
	if f8 == 0 {
		goto cx
	}
E:
	f9 = m.G1
	Fn11032(m, f9+47033, P, f9+933)
	a = m.M
	Fn11033(m, o, b+120, b+116, b+124)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ga + 1
cy:
	l4 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[477])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gc == 0 {
		goto cz
	}
	l6 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, c, gb)
	a = m.M
	af = l6
cA:
	ck = 1308
	if af != 0 {
		goto cB
	}
	at = c
	au = 0
	av = ck
aE:
	ik = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = aG
	if bs == 0 {
		goto G
	}
	il = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < il {
		goto G
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = im
	if im != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < in {
		goto H
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = io
	if io != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	aP = 0
	if n == aP {
		Q = aP
		R = at
		S = d
		T = au
		U = av
		goto f
	}
	ip = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ip {
		Q = aP
		R = at
		S = d
		T = au
		U = av
		goto f
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iq
	if iq != 0 {
		Q = aP
		R = at
		S = d
		T = au
		U = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	Q = aP
	R = at
	S = d
	T = au
	U = av
	goto f
bZ:
	kn = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	z = kn
	goto b0
b1:
	ko = m.G31
	if z == ko {
		goto aF
	}
	kp = m.G30
	if z == kp {
		goto aF
	}
	kq = m.G5
	if z != kq {
		goto cC
	}
aF:
	kr = m.G31
	d2 = base.B2i32(z == kr)
cD:
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto aG
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d4
	if d4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d5
	if d2 == d5 {
		goto ao
	}
	ks = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[473])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if d7 == 0 {
		goto cE
	}
	ku = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	aa = ku
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	if aa != 0 {
		goto cG
	}
	I = 0
	J = d
	K = 1294
	goto c
cC:
	d0 = 0
	d1 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d1 < d0 {
		iu = d0
		goto ax
	}
	d2 = d1
	goto cD
cE:
	kv = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	aa = kv
	goto cF
cG:
	d8 = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[433])))
	bY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[453])))
	kx = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, kw, bY, kx)
	a = m.M
	if aC == 0 {
		goto cH
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		N = aC
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d9 + 1
	N = aC
aH:
	kB = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[478])))
	kC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if ed == 0 {
		goto cI
	}
	kD = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, N, ec)
	a = m.M
	ab = kD
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	ee = 1294
	if ab == 0 {
		ir = N
		is = ee
		goto az
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	eh = 0
	ei = Fn11310(m, aa, ab)
	a = m.M
	if ei < eh {
		f = d
		g = eh
		h = ee
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < el {
		goto aK
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = em
	if em != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = en
	if ei == en {
		goto I
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eo
	ep = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[433])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[434])))
	kG = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kF, bZ, kG)
	a = m.M
	if aD == eo {
		goto cK
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		O = aD
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eq + 1
	O = aD
aL:
	kK = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[479])))
	kL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if eu == 0 {
		goto cL
	}
	kM = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, O, et)
	a = m.M
	F = kM
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	ev = 1295
	if F == 0 {
		ir = O
		is = ev
		goto az
	}
	ew = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ew {
		goto aM
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ex
	if ex != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	kO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kP = m.G43
	if kO == kP {
		goto cN
	}
	an = 0
	aE = F
	eC = b + 68
	eD = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kR
	aF = Fn11037(m, aE, eC, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	if an == 0 {
		goto J
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eE {
		goto J
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eF
	if eF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eH {
		goto aN
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eI
	if eI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eJ
	if aF == eJ {
		f = d
		g = eG
		h = ev
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eK {
		goto I
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eL
	if eL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	kS = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[473])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if eN == 0 {
		goto cP
	}
	kU = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	k = kU
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	b0 = 1296
	b1 = 0
	if k == b1 {
		f = d
		g = b1
		h = b0
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kW = m.G36
	kX = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[431])))
	if eO != kW {
		goto cR
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b2&1 == 0 {
		goto cS
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eP {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eP + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = ao
cU:
	eU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eU {
		goto aO
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eV
	if eV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eW
	k7 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[473])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(k8)+76))
	if eY == eW {
		goto cV
	}
	k9 = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, c, eX, ap)
	a = m.M
	eZ = k9
cW:
	e0 = 0
	if eZ < e0 {
		f = d
		g = e0
		h = b0
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e1 {
		goto aP
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e2
	if e2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e3 = m.G5
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		q = e3
		w = d
		goto d
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	q = e5
	w = d
	goto d
cH:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cX
	}
	ky = m.G11
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, ea, kz)
	a = m.M
	if kA == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	eb = Fn11053(m, bY)
	a = m.M
	if eb == 0 {
		goto ay
	}
	N = eb
	goto aH
cI:
	kE = m.Env.PyObject_GetAttr(m, N, ec)
	a = m.M
	ab = kE
	goto cJ
cK:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto cY
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, er, kI)
	a = m.M
	if kJ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	es = Fn11053(m, bZ)
	a = m.M
	if es == 0 {
		goto aA
	}
	O = es
	goto aL
cL:
	kN = m.Env.PyObject_GetAttr(m, O, et)
	a = m.M
	F = kN
	goto cM
cN:
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ey {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ey + 1
cZ:
	ez = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ez {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ez + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		goto aQ
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eB
	if eB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	an = a7
	aE = a8
	eC = b + 64
	eD = 2
	goto cO
cP:
	kV = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	k = kV
	goto cQ
i:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	if ac == 0 {
		f = d
		g = b1
		h = b0
		goto a
	}
	ap = ac
	goto cU
c1:
	eS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eQ != 0 {
		goto c2
	}
	eT = eS
c3:
	k6 = m.Env.PyLong_FromLong(m, eT+1)
	a = m.M
	ac = k6
	goto i
cR:
	k3 = m.G35
	if eO != k3 {
		goto c4
	}
	nx = *(*float64)(unsafe.Add(a, uint32(k)+8))
	k4 = m.Env.PyFloat_FromDouble(m, base.F64_add(nx, float64(1)))
	a = m.M
	ac = k4
	goto i
cS:
	eQ = b2 & 2
	eR = int32(uint32(b2) >> 3)
	if eR == 1 {
		goto c1
	}
	if eR != 2 {
		goto c5
	}
	nv = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	i4 = nv<<30 | nw
	if eQ != 0 {
		goto c6
	}
	i5 = i4
c7:
	kY = m.Env.PyLong_FromLongLong(m, i5+1)
	a = m.M
	ac = kY
	goto i
c5:
	kZ = m.G36
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	ac = k2
	goto i
c6:
	i5 = 0 - i4
	goto c7
c4:
	k5 = m.Env.PyNumber_InPlaceAdd(m, k, ao)
	a = m.M
	ac = k5
	goto i
c2:
	eT = 0 - eS
	goto c3
cV:
	la = m.Env.PyObject_SetAttr(m, c, eX, ap)
	a = m.M
	eZ = la
	goto cW
cg:
	le = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	A = le
	goto ch
ci:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if fa < e9 {
		f = d
		g = e9
		h = e8
		goto a
	}
	fb = fa
	goto cj
aR:
	at = 0
	au = ii
	av = ij
	goto aE
aS:
	ii = 0
	ij = ih
	goto aR
e:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Fn11034(m, o, l, aG, n)
	a = m.M
	np = m.G5
	q = np
	w = d
	goto d
aT:
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ie
	ig = b + 92
	if ie != 0 {
		X = ig
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	X = ig
	goto e
aU:
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ib
	ic = b + 112
	if ib != 0 {
		X = ic
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	X = ic
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	if bn != 0 {
		goto c8
	}
	f = d
	g = 0
	h = 1320
	goto a
c9:
	m1 = m.Env.PyObject_GetAttr(m, c, gE)
	a = m.M
	bn = m1
	goto aV
cx:
	gG = *(*int32)(unsafe.Add(a, uint32(o)+88))
	mh = m.G67
	cl = 0
	if gG == cl {
		cw = cl
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	G = *(*int32)(unsafe.Add(a, uint32(mh)))
	if V == G {
		goto da
	}
	mi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(mi)+84))
	if gH&67108864 == 0 {
		goto db
	}
	mj = Fn11051(m, V, G)
	a = m.M
	cq = mj
aW:
	if cq == 0 {
		goto dc
	}
da:
	gO = m.G1
	Fn11032(m, gO+47033, P, gO+933)
	a = m.M
	Fn11033(m, o, b+124, b+116, b+120)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gP {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gP + 1
dd:
	mq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[481])))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if gR == 0 {
		goto de
	}
	ms = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, c, gQ)
	a = m.M
	D = ms
df:
	if D == 0 {
		goto aX
	}
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gS {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gS + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bi = m.Env.PyObject_VectorcallMethod(m, mv, b+64, int32(-2147483646), int32(0))
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gT {
		goto L
	}
	cr = gT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		gV = cr
		goto dh
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gU {
		goto L
	}
	gV = gU
dh:
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if bi == 0 {
		goto aX
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gX {
		goto aY
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gY
	if gY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aY:
	mw = m.G5
	gZ = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < gZ {
		goto di
	}
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(mx))) = gZ + 1
di:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g0 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < g0 {
		goto aZ
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = g1
	if g1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < g2 {
		goto a0
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = g3
	if g3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if g4 < 1073741824 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	X = b + 92
	goto e
h:
	me = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[475])))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if gF == 0 {
		goto c9
	}
	mg = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, c, gE)
	a = m.M
	bn = mg
	goto aV
cm:
	ff = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ff {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff + 1
dk:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fg {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fg + 1
dl:
	ll = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	aG = ad
	l = b5
	n = ll
	goto cn
co:
	lp = m.Env.PyObject_GetAttr(m, c, fh)
	a = m.M
	r = lp
	goto cp
cq:
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lq = m.G9
	lr = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[438])))
	if fj == lq {
		goto dm
	}
	ls = m.G28
	if fj != ls {
		goto dn
	}
dm:
	lt = Fn11337(m, r, fk)
	a = m.M
	p = lt
do:
	if p == 0 {
		goto dp
	}
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto a1
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fm
	if fm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a1:
	lv = m.G31
	if p == lv {
		goto a2
	}
	lw = m.G30
	if p == lw {
		goto a2
	}
	lx = m.G5
	if p != lx {
		goto dq
	}
a2:
	ly = m.G31
	fo = base.B2i32(p == ly)
dr:
	fp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fp {
		goto a3
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fq
	if fq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a3:
	lz = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[483])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fo == 0 {
		goto ds
	}
	if ba == 0 {
		goto dt
	}
	lB = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	B = lB
du:
	fr = 1303
	if B == 0 {
		aJ = fr
		goto o
	}
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fs {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fs + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aH = m.Env.PyObject_VectorcallMethod(m, lE, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	ft = *(*int32)(unsafe.Add(a, uint32(B)))
	if ft < 1073741824 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
M:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fx
	if aH == fx {
		aJ = fr
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fy {
		goto q
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fz
	if fz == 0 {
		fJ = aH
		goto a4
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	lJ = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < fK {
		goto dx
	}
	lK = m.G5
	*(*int32)(unsafe.Add(a, uint32(lK))) = fK + 1
dx:
	fL = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = aG
	if bb == 0 {
		goto N
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		goto N
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fP
	if fP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	lL = m.G5
	if n == 0 {
		q = lL
		w = d
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(n)))
	lM = m.G5
	if 1073741823 < fQ {
		q = lM
		w = d
		goto d
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fR
	lN = m.G5
	if fR != 0 {
		q = lN
		w = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	lO = m.G5
	q = lO
	w = d
	goto d
dn:
	lu = m.Env.PyObject_GetItem(m, r, fk)
	a = m.M
	p = lu
	goto do
dp:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fU
	b8 = 1302
	fV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fV {
		P = b8
		goto p
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fW
	if fW != 0 {
		P = b8
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	P = b8
	goto p
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fS {
		goto a5
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fT
	if fT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	P = 1302
	goto p
dq:
	fn = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fn < 0 {
		goto dy
	}
	fo = fn
	goto dr
a4:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	goto q
ds:
	if ba == 0 {
		goto dz
	}
	lF = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	s = lF
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	fA = 1305
	if s == 0 {
		aJ = fA
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fB {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fB + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aI = m.Env.PyObject_VectorcallMethod(m, lI, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	fC = *(*int32)(unsafe.Add(a, uint32(s)))
	if fC < 1073741824 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
P:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fG
	if aI == fG {
		aJ = fA
		goto o
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fH {
		goto q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fI
	if fI != 0 {
		goto q
	}
	fJ = aI
	goto a4
dt:
	lC = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	B = lC
	goto du
dw:
	b6 = ft + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fv = b6
dE:
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fw
	if fw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto M
dD:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu
	goto dE
dz:
	lG = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	s = lG
	goto dA
dC:
	b7 = fC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fE = b7
dG:
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fF
	if fF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto P
dF:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fD {
		goto P
	}
	fE = fD
	goto dG
aD:
	lY = m.Env.PyErr_GivenExceptionMatches(m, i, ae)
	a = m.M
	if lY != 0 {
		goto E
	}
	lZ = m.Env.PyErr_GivenExceptionMatches(m, i, C)
	a = m.M
	f8 = lZ
	goto cw
cs:
	f3 = 1
	if i == C {
		t = f3
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cg == 0 {
		goto dH
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if 1 <= f4 {
		goto dI
	}
	bc = 0
	goto F
cv:
	lV = m.G14
	if ae == lV {
		t = aK
		goto b
	}
	cf = i
dJ:
	if cf == 0 {
		goto dK
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if f2 != C {
		cf = f2
		goto dJ
	}
	t = aK
	goto b
ct:
	f0 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if !(1 <= f0) {
		bc = 0
		goto F
	}
	cc = ca + 16
	cd = f0 + -1
dL:
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = base.B2i32(f1 == ae) | base.B2i32(f1 == C)
	if ce != 0 {
		t = ce
		goto b
	}
	if cd != 0 {
		cc = cc + 4
		cd = cd + -1
		goto dL
	}
	t = ce
	goto b
dK:
	lW = m.G14
	bc = base.B2i32(C == lW)
	goto F
dH:
	cj = i
dM:
	if cj == 0 {
		goto dN
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cj)+128))
	if f7 != C {
		cj = f7
		goto dM
	}
	t = f3
	goto b
dI:
	ch = cg + 16
	ci = f4 + -1
dO:
	f5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	f6 = base.B2i32(f5 == C)
	if f5 == C {
		t = f6
		goto b
	}
	if ci != 0 {
		ch = ch + 4
		ci = ci + -1
		goto dO
	}
	t = f6
	goto b
dN:
	lX = m.G14
	t = base.B2i32(C == lX)
	goto b
cz:
	l7 = m.Env.PyObject_GetAttr(m, c, gb)
	a = m.M
	af = l7
	goto cA
cB:
	l8 = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[428])))
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if ge == 0 {
		goto dP
	}
	ma = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, c, gd)
	a = m.M
	aq = ma
dQ:
	if aq == 0 {
		at = c
		au = af
		av = ck
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bd = m.Env.PyObject_VectorcallMethod(m, md, b+64, int32(-2147483645), int32(0))
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	gh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gh {
		goto a7
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gi
	if gi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	gj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gj {
		goto a8
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gk
	if gk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a8:
	if bd == 0 {
		ih = ck
		goto aS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gl {
		goto a9
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gm
	if gm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a9:
	be = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if be == 0 {
		goto Q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gn {
		goto Q
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gp
	if gp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
Q:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gq
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == gq {
		goto R
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gr {
		goto R
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gs
	if gs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gt
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bg == gt {
		goto S
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gu {
		goto S
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gv
	if gv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	gw = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = aG
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	if bh == gx {
		goto T
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gy {
		goto T
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gz
	if gz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gA {
		goto U
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gB
	if gB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		goto h
	}
	gC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gC {
		goto h
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gD
	if gD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto h
dP:
	mb = m.Env.PyObject_GetAttr(m, c, gd)
	a = m.M
	aq = mb
	goto dQ
V:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(cB))) = bm
	*(*int32)(unsafe.Add(a, uint32(cE))) = bm
	*(*int32)(unsafe.Add(a, uint32(cC))) = bm
	ii = bm
	ij = cD
	goto aR
K:
	mF = m.G76
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.G75
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = Fn11086(m, cw, mI, mG)
	a = m.M
	if mJ == 0 {
		goto dR
	}
	g9 = m.G1
	Fn11032(m, g9+47033, P, g9+933)
	a = m.M
	ha = b + 120
	hb = b + 116
	hc = b + 124
	Fn11033(m, o, ha, hb, hc)
	a = m.M
	mK = m.Env.PyThreadState_Get(m)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11078(m, mK, mL, mM, mN)
	a = m.M
	cB = hb
	cC = hc
	cD = 1313
	cE = ha
	goto V
dc:
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if g8 == 0 {
		cw = cl
		goto K
	}
	mE = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	cw = mE
	goto K
db:
	mk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if -1 < ml {
		goto r
	}
	if -1 < gH {
		goto r
	}
	mm = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if mm&1073741824 == 0 {
		goto r
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if mn&64 == 0 {
		goto r
	}
	gI = 1
	if V == G {
		aL = gI
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if cm == 0 {
		goto dS
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if 1 <= gJ {
		goto dT
	}
	gN = 0
dU:
	cq = gN
	goto aW
r:
	mp = m.Env.PyErr_GivenExceptionMatches(m, V, G)
	a = m.M
	cq = mp
	goto aW
j:
	gN = aL
	goto dU
dS:
	cp = V
dV:
	if cp == 0 {
		goto dW
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if gM != G {
		cp = gM
		goto dV
	}
	aL = gI
	goto j
dT:
	cn = cm + 16
	co = gJ + -1
dX:
	gK = *(*int32)(unsafe.Add(a, uint32(cn)))
	gL = base.B2i32(gK == G)
	if gK == G {
		aL = gL
		goto j
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto dX
	}
	aL = gL
	goto j
dW:
	mo = m.G14
	aL = base.B2i32(G == mo)
	goto j
de:
	mt = m.Env.PyObject_GetAttr(m, c, gQ)
	a = m.M
	D = mt
	goto df
aX:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn11228(m, bj, b+100, b+96, b+92)
	a = m.M
	Fn11033(m, bj, b+112, b+108, b+104)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g6 {
		goto ba
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g7
	if g7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ba:
	my = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11034(m, bj, my, mz, mA)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11078(m, bj, mB, mC, mD)
	a = m.M
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cB = b + 96
	cC = b + 92
	cD = 1310
	cE = b + 100
	goto V
dj:
	cu = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
		id = cu
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if g5 <= 1073741823 {
		id = g5
		goto aT
	}
	X = b + 92
	goto e
dR:
	mO = m.G70
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn11031(m, o, mP)
	a = m.M
	if mQ == 0 {
		ih = P
		goto aS
	}
	hd = m.G1
	Fn11032(m, hd+47033, P, hd+933)
	a = m.M
	Fn11033(m, o, b+124, b+116, b+120)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	he = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < he {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = he + 1
dY:
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hf + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	hg = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, mS, b+64, int32(-2147483645), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto bb
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	if bk == 0 {
		goto d0
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hj {
		goto bc
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hk
	if hk != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bc:
	mT = m.G5
	hl = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < hl {
		goto d1
	}
	mU = m.G5
	*(*int32)(unsafe.Add(a, uint32(mU))) = hl + 1
d1:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hm {
		goto bd
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hn
	if hn != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ho = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ho {
		goto be
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = hp
	if hp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(v)))
	if hq < 1073741824 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	X = b + 112
	goto e
d0:
	bl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Fn11228(m, bl, b+104, b+108, b+112)
	a = m.M
	Fn11033(m, bl, b+92, b+96, b+100)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hs {
		goto bf
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ht
	if ht != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bf:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11034(m, bl, mV, mW, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11078(m, bl, mY, mZ, m0)
	a = m.M
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = b + 108
	cC = b + 112
	cD = 1315
	cE = b + 104
	goto V
d2:
	cz = hq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
		ia = cz
		goto aU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(v)))
	if hr <= 1073741823 {
		ia = hr
		goto aU
	}
	X = b + 112
	goto e
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	m2 = m.G37
	cF = Fn11037(m, m2, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	hu = 1320
	if cF == aM {
		I = aM
		J = d
		K = hu
		goto c
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	if bo == 0 {
		I = aM
		J = d
		K = hu
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = cF
	hv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hv {
		E = bn
		H = bo
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hv + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	E = m3
	H = m4
d3:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = d
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hw
	m5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m6 = m.G20
	if m5 != m6 {
		goto d4
	}
	hx = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if hx <= bp {
		goto bg
	}
	if bp <= hx>>1 {
		goto bg
	}
	hy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hy {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hy + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bp + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(m7+bp<<2))) = H
s:
	hD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hD {
		goto bh
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hE
	if hE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hF {
		goto bi
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hG
	if hG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bi:
	nb = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[486])))
	nc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if hI == 0 {
		goto d6
	}
	nd = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, c, hH)
	a = m.M
	W = nd
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	if W != 0 {
		goto d8
	}
	I = 0
	J = d
	K = 1321
	goto c
bj:
	f = d
	g = h9
	h = 1320
	goto a
d4:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	hA = 0
	bq = m.Env.PyObject_VectorcallMethod(m, na, b+64, int32(-2147483646), hA)
	a = m.M
	if bq == hA {
		h9 = hw
		goto bj
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hB {
		goto s
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hC
	if hC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto s
bg:
	hz = 0
	m8 = m.Env.PyList_Append(m, E, H)
	a = m.M
	if hz <= m8 {
		goto s
	}
	h9 = hz
	goto bj
d6:
	ne = m.Env.PyObject_GetAttr(m, c, hH)
	a = m.M
	W = ne
	goto d7
d8:
	hJ = m.Env.PyObject_Size(m, aj)
	a = m.M
	if hJ == -1 {
		cG = 0
		aQ = cG
		aR = cG
		aS = W
		aT = d
		aU = cG
		aV = 1321
		goto ab
	}
	ar = m.Env.PyLong_FromSsize_t(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	aN = 1321
	br = 0
	if ar == br {
		f = d
		g = br
		h = aN
		goto a
	}
	nf = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[488])))
	ng = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if hL == 0 {
		goto d9
	}
	nh = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, c, hK)
	a = m.M
	ag = nh
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if ag == 0 {
		f = d
		g = br
		h = aN
		goto a
	}
	as = Fn11338(m, ar, ag)
	a = m.M
	if as == 0 {
		f = d
		g = br
		h = aN
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hM {
		goto bk
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hN
	if hN != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bk:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hP {
		goto bl
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hQ
	if hQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bl:
	ah = Fn11265(m, W, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	if ah != 0 {
		goto eb
	}
	Q = as
	R = 0
	S = d
	T = hO
	U = aN
	goto f
d9:
	ni = m.Env.PyObject_GetAttr(m, c, hK)
	a = m.M
	ag = ni
	goto ea
eb:
	hR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hR {
		goto bm
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hS
	if hS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hT {
		goto bn
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hU
	if hU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bn:
	nj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[486])))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nk)+76))
	if hW == 0 {
		goto ec
	}
	nl = m.T0[hW].(func(*base.Module, int32, int32, int32) int32)(m, c, hV, ah)
	a = m.M
	hX = nl
ed:
	hY = 0
	if hX < hY {
		f = d
		g = hY
		h = aN
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hZ {
		goto bo
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h0
	if h0 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h1 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h1 + 1
ee:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, no, b+64, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	h2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h2 {
		goto bp
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h3
	if h3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	if aO != 0 {
		goto ef
	}
	f = d
	g = cH
	h = 1322
	goto a
ec:
	nm = m.Env.PyObject_SetAttr(m, c, hV, ah)
	a = m.M
	hX = nm
	goto ed
ef:
	h4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < h4 {
		goto bq
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = h5
	if h5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	h6 = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < h7 {
		q = h6
		w = d
		goto d
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7 + 1
	q = h8
	w = d
	goto d
}
