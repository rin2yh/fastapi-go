//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p36"
	"unsafe"
)

func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6 + 69020
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c6 + 24710
	mR = m.G10
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, c6+98279, b+96)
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
	Fn393(m, mN+69001, 1428, mN+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ + 69020
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ + 24710
	qj = m.G10
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, dZ+98279, b+128)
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
	Fn393(m, fX+69001, 1434, fX+1936)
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
	mV = Fn529(m, l3, fL, b+176, ea, b+160, l2, c5, mU+69020, ea)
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
	mQ = Fn529(m, l3, fL, b+176, d6, b+160, l2, c5, mP+69020, d6)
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
	Fn393(m, l8+69001, dU, l8+1936)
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
	Fn393(m, mg+69001, aR, mg+1936)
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
	g = Fn647(m, O, al)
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
	p8 = Fn558(m)
	a = m.M
	if p8 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kU
	kX = m.G1
	if av != 0 {
		goto b9
	}
	kY = 24710
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kX + kY
	p9 = m.G25
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_Format(m, qa, kX+49421, b+80)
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
	p4 = Fn558(m)
	a = m.M
	if p4 != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kP
	kS = m.G1
	if aw != 0 {
		goto cc
	}
	kT = 24710
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kS + kT
	p5 = m.G25
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, kS+49421, b+32)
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
	p = Fn404(m, bI, jC, jD)
	a = m.M
	Fn373(m, eR)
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
	f = Fn399(m, am, a1, gD)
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
	gk = Fn578(m, s, t)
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
	ar = Fn577(m, v, bb, 1)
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
	gU = Fn563(m, f, nG)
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
	da = Fn404(m, by, g3, g4)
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
	gY = Fn415(m, en)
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
	ho = Fn651(m, f, ao)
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
	d = Fn404(m, bA, hz, hA)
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
	hu = Fn415(m, et)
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
	e = Fn404(m, bC, hO, hP)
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
	hJ = Fn415(m, ew)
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
	h0 = Fn579(m, R, ap)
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
	ba = Fn399(m, S, aq, ic)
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
	bc = Fn399(m, T, as, iI)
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
	at = Fn577(m, w, bd, 1)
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
	L = Fn387(m, pj)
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
	pb = m.Env.PyErr_Format(m, pa, o8+98363, b+48)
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
	jh = 24710
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jg + jh
	pc = m.G25
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_Format(m, pd, jg+49421, b+64)
	a = m.M
	dn = n
	do = jf
	dp = eD
	goto o
dV:
	jh = 98896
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
	ph = Fn561(m, pg)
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
	pw = m.Env.PyErr_Format(m, pv, pt+98363, b)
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
	jS = 24710
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jR + jS
	px = m.G25
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_Format(m, py, jR+49421, b+16)
	a = m.M
	e7 = jQ
	e8 = eU
	goto P
ec:
	jS = 98896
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
	pC = Fn561(m, pB)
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
	W = Fn387(m, pP)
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
	ax = Fn404(m, bO, ki, kj)
	a = m.M
	Fn373(m, e0)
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
	F = Fn387(m, pV)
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
	e5 = Fn404(m, bP, ky, kx)
	a = m.M
	Fn373(m, e4)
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
	kT = 98896
	goto cd
b9:
	kY = 98896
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
	lM = Fn415(m, fl)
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
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 55563
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 24710
	jF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bD
	}
	dc = aO + 5792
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
	jI = m.Env.PyErr_Format(m, jH, aO+98279, b)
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
	Fn393(m, jp+55544, 2600, jp+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4 + 55563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4 + 24710
	m8 = m.G10
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, b4+98279, b+32)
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
	Fn393(m, iY+55544, p, iY+1936)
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
	ju = Fn529(m, l3, l1+l2<<2, b+64, cf, b+96, l2, ca, jt+55563, cf)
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
	dc = aO + 6863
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
	dk = Fn415(m, cn)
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
	dO = Fn404(m, aR, dL, dM)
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
	dG = Fn415(m, cq)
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
	U = Fn387(m, k0)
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
	e6 = Fn404(m, aS, e4, e5)
	a = m.M
	Fn373(m, cz)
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
	aT = Fn387(m, k4)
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
	ft = Fn651(m, V, J)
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
	aU = Fn387(m, li)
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
	fx = Fn651(m, J, ab)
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
	F = Fn387(m, lq)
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
	G = Fn404(m, aV, f1, f2)
	a = m.M
	Fn373(m, cF)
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
	Fn373(m, h)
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
	gj = Fn564(m, i, ad)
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
	aW = Fn387(m, lN)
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
	aA = Fn399(m, i, ae, gw)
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
	af = Fn552(m, aA, lV, 1, 0)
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
	gE = Fn564(m, af, ag)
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
	aX = Fn387(m, l5)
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
	Fn373(m, h)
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
	g3 = Fn564(m, ah, ai)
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
	aY = Fn387(m, ml)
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
	hn = Fn680(m, ak, al)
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
	aZ = Fn387(m, mx)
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
	hJ = Fn578(m, am, an)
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
	a0 = Fn387(m, mL)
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
	h0 = Fn564(m, W, ao)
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
	h5 = Fn635(m, g, e)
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
	a1 = Fn387(m, mX)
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
	a2 = Fn387(m, m1)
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
func Fn4094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	nt = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 39144
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 24710
	jf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bt
	}
	cU = aw + 5792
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
	ji = m.Env.PyErr_Format(m, jh, aw+98279, b)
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
	Fn3792(m, i3+39049, 1282, i3+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 39144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC + 24710
	nq = m.G10
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, bC+98279, b+32)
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
	jn = m.G79
	if a1 == jn {
		goto m
	}
	jo = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[47])))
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
	Fn3792(m, iN+39049, iE, iN+969)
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
	i8 = Fn3958(m, l3, l1+l2<<2, b+64, b+80, l2, bH, i7+39144)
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
	cU = aw + 6863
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
	da = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[48])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[49])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[50])))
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
	al = Fn3797(m, jz, b+68, -2147483647)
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
	Fn3842(m, al, a3, a3, a3)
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
	bR = Fn3996(m, ax, jt)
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
	dk = Fn4095(m, e, jI)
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
	dP = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[51])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[48])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[48])))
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
	dq = Fn4095(m, e, Z)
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
	dx = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[48])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[52])))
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
	am = Fn3797(m, j7, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	Fn3770(m, dE)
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
	dL = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[48])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[49])))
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
	Fn3842(m, am, a5, a5, a5)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[53])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[54])))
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
	lQ = m.G77
	ae = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = m.G76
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
	Fn3792(m, f9+39049, P, f9+969)
	a = m.M
	Fn3793(m, o, b+120, b+116, b+124)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ga + 1
cy:
	l4 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[55])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[51])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[56])))
	bY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[57])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[58])))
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
	ei = Fn4069(m, aa, ab)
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
	kF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[56])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[59])))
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
	et = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[60])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kR
	aF = Fn3797(m, aE, eC, eD)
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
	eM = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[51])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[62])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[51])))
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
	eb = Fn3813(m, bY)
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
	es = Fn3813(m, bZ)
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
	Fn3794(m, o, l, aG, n)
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
	mh = m.G63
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
	mj = Fn3811(m, V, G)
	a = m.M
	cq = mj
aW:
	if cq == 0 {
		goto dc
	}
da:
	gO = m.G1
	Fn3792(m, gO+39049, P, gO+969)
	a = m.M
	Fn3793(m, o, b+124, b+116, b+120)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gP {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gP + 1
dd:
	mq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[63])))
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[64])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[53])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[65])))
	if fj == lq {
		goto dm
	}
	ls = m.G28
	if fj != ls {
		goto dn
	}
dm:
	lt = Fn4096(m, r, fk)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[66])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[67])))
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
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[68])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[69])))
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
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[70])))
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
	mF = m.G65
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.G64
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = Fn3846(m, cw, mI, mG)
	a = m.M
	if mJ == 0 {
		goto dR
	}
	g9 = m.G1
	Fn3792(m, g9+39049, P, g9+969)
	a = m.M
	ha = b + 120
	hb = b + 116
	hc = b + 124
	Fn3793(m, o, ha, hb, hc)
	a = m.M
	mK = m.Env.PyThreadState_Get(m)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3838(m, mK, mL, mM, mN)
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
	Fn3987(m, bj, b+100, b+96, b+92)
	a = m.M
	Fn3793(m, bj, b+112, b+108, b+104)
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
	Fn3794(m, bj, my, mz, mA)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3838(m, bj, mB, mC, mD)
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
	mO = m.G71
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn3791(m, o, mP)
	a = m.M
	if mQ == 0 {
		ih = P
		goto aS
	}
	hd = m.G1
	Fn3792(m, hd+39049, P, hd+969)
	a = m.M
	Fn3793(m, o, b+124, b+116, b+120)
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
	mR = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[72])))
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
	Fn3987(m, bl, b+104, b+108, b+112)
	a = m.M
	Fn3793(m, bl, b+92, b+96, b+100)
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
	Fn3794(m, bl, mV, mW, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3838(m, bl, mY, mZ, m0)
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
	cF = Fn3797(m, m2, b+68, -2147483647)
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
	hH = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[73])))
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
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[74])))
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
	hK = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[75])))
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
	as = Fn4097(m, ar, ag)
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
	ah = Fn4024(m, W, as)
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
	hV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[73])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[76])))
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
func Fn6897(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6896(m, l0, l1, 0)
	return a
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dx, jU, b, jV, ci, cj, dy, ck, jW, jX, ai, bn, jY, jZ, j0, bo int32
	var dz, s, dA, dB, dC, j1, cl, j2, aI, dD, bp, j3, j4, j5, dE, dF int32
	var dG, j6, j7, j8, dH, cm, dI, W, j9, ka, bq, br, dJ, dK, dL, dM int32
	var dN, aJ, aq, dO, dP, d, dQ, dR, dS, dT, dU, cn, aK, aL, ar, bs int32
	var dV, kb, co, kc, aM, dW, dX, kd, ke, kf, dY, cp, aN, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, kg, cq, kh, aO, d8, d9, ki, kj, kk, ea int32
	var cr, X, kl, km, bt, bu, eb, ec, ed, ee, aP, as, ef, eg, i, eh int32
	var ei, bv, ej, ek, el, Y, em, kn, ko, en, eo, bw, ep, kp, eq, bx int32
	var er, es, aQ, kq, kr, ks, kt, cs, et, eu, ku, kv, kw, aR, ev, aS int32
	var ew, ct, cu, ex, ey, v, ez, eA, cv, kx, cw, at, aT, eB, eC, eD int32
	var eE, ky, eF, eG, kz, kA, kB, eH, kC, kD, cx, eI, eJ, r, O, eK int32
	var eL, kE, kF, eM, by, eN, kG, eO, kH, kI, kJ, cy, bz, eP, eQ, e int32
	var c, eR, eS, kK, kL, eT, K, eU, eV, eW, eX, kM, kN, kO, kP, eY int32
	var eZ, e0, e1, e2, e3, e4, Z, kQ, cz, aj, kR, e5, cA, e6, cB, e7 int32
	var kS, ak, L, N, e8, e9, kT, cC, kU, aU, fa, fb, kV, kW, kX, cD int32
	var cE, cF, aa, kY, kZ, bA, bB, fc, fd, fe, ff, aV, fg, au, fh, j int32
	var fi, fj, bC, fk, fl, fm, k0, k1, fn, fo, bD, fp, k2, fq, cG, fr int32
	var fs, aW, k3, k4, k5, k6, cH, ft, fu, k7, k8, k9, cI, aX, fv, cJ int32
	var fw, cK, fx, fy, fz, w, fA, fB, cL, la, cM, P, fC, fD, fE, fF int32
	var fG, lb, fH, fI, lc, ld, le, lf, lg, fJ, fK, al, fL, fM, bE, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, lh, cN, li, aY, fY, fZ int32
	var lj, lk, ll, f0, cO, ab, lm, ln, bF, bG, f1, f2, f3, f4, f5, aZ int32
	var av, f6, k, f7, f8, bH, f9, ga, gb, ac, gc, lo, lp, gd, ge, bI int32
	var gf, lq, gg, cP, gh, gi, a0, lr, ls, lt, lu, cQ, gj, gk, lv, lw int32
	var lx, a1, gl, cR, gm, cS, gn, gp, x, gq, gr, cT, ly, cU, aw, gs int32
	var gt, gu, gv, gw, lz, gx, gy, lA, lB, lC, gz, lD, lE, gA, gB, bJ int32
	var gC, gD, lF, gE, gF, E, F, bK, gG, gH, gI, gJ, bL, gK, gL, gM int32
	var gN, ad, cV, gO, ax, gP, ay, gQ, Q, f, gR, lG, cW, lH, a2, gS int32
	var gT, lI, lJ, lK, gU, R, lL, gV, lM, gW, lN, lO, h, cX, gX, gY int32
	var lP, lQ, lR, lS, gZ, lT, g0, cY, g1, cZ, c0, g2, g3, c1, g4, lU int32
	var a3, g5, c2, c3, g6, lV, g7, c4, az, lW, lX, lY, bM, c5, g8, c6 int32
	var g9, lZ, ha, c7, hb, l4, hc, a4, c8, l5, bN, hd, he, l6, l7, bO int32
	var hf, hg, hh, hi, hj, hk, a5, bP, l8, c9, l9, a6, hl, hm, ma, mb int32
	var mc, hn, S, md, me, da, db, ho, hp, hq, hr, a7, aA, hs, ht, l int32
	var hu, hv, hw, hx, dc, a8, hy, mf, mg, hz, hA, bQ, hB, mh, hC, dd int32
	var hD, hE, a9, mi, mj, mk, ml, de, hF, hG, mm, mn, mo, bR, hH, df int32
	var hI, dg, hJ, hK, ba, bb, hL, hM, y, bS, hN, hO, hP, mp, dh, ae int32
	var bc, hQ, mq, mr, hR, hS, hT, hU, hV, bd, be, hW, hX, ms, di, mt int32
	var mu, g, n, mv, mw, hY, bT, hZ, mx, h0, my, mz, mA, dj, bU, h1 int32
	var h2, mB, mC, mD, mE, h3, h4, h5, bf, aB, bV, h6, mF, dk, mG, bg int32
	var h7, h8, mH, mI, mJ, h9, dl, bh, ia, ib, ic, id, ie, ig, ih, ii int32
	var mK, dm, mL, bi, ij, ik, mM, mN, mO, il, dn, af, mP, mQ, bW, bX int32
	var im, in, io, ip, bj, aC, iq, ir, o, is, it, bY, iu, iv, iw, ag int32
	var ix, mR, mS, iy, iz, bZ, iA, mT, iB, do, iC, iD, bk, mU, mV, mW int32
	var mX, dp, iE, iF, mY, mZ, m0, bl, iG, dq, iH, dr, iI, iJ, z, iK int32
	var iL, ds, m1, dt, aD, iM, iN, iO, iP, iQ, m2, iR, iS, m3, m4, m5 int32
	var iT, m6, m7, iU, iV, aE, iW, iX, iY, iZ, i0, i1, m8, am, b0, b1 int32
	var b2, i2, i3, m9, du, dv, i4, p, q, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, na, je, jf, nb, nc, nd, jg, aF, aG, aH, jh, b3, b4, b5 int32
	var b6, b7, ji, b8, jj, jk, jl, jm, jn, jo, jp, A, B, C, D, jq int32
	var jr, js, jt, ju, jv, jw, t, u, b9, T, G, U, H, V, ah, I int32
	var J, ca, jx, jy, cb, jz, jA, cc, jB, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, dw, cd, ce, cf, cg, jM, jN, an, ao, ap, jO, jP, jQ int32
	var jR, ch, jS, jT, bm int32
	var ne int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j0, j5, kt, kw, kB, k6, k9, le, lu, lx, lC, l7, ml, mo, mX, m0
	_, _ = m5, nd
	dx = 0
	jU = m.G0
	b = jU - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	jV = m.G1
	ne = *(*int64)(unsafe.Add(a, uint32(jV)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ne
	if l3 == dx {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ci < 0 {
		goto f
	}
	if ci == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bx
	default:
	}
by:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bp + 43995
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bp + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp + 98896
	j3 = m.G10
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, bp+98279, b+240)
	a = m.M
f:
	dI = m.G1
	Fn7966(m, dI+43968, 1388, dI+1698)
	a = m.M
	bm = 0
m:
	m.G0 = b + 320
	return bm
n:
	if ap == 0 {
		goto s
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jO {
		goto s
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jP
	if jP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if ao == 0 {
		goto t
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ch == 0 {
		bm = an
		goto m
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jS {
		bm = an
		goto m
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jT
	if jT != 0 {
		bm = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bm = an
	goto m
ah:
	jM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jM {
		an = ce
		ao = cf
		ap = cg
		goto n
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jN
	if jN != 0 {
		an = ce
		ao = cf
		ap = cg
		goto n
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	an = ce
	ao = cf
	ap = cg
	goto n
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ca == 0 {
		goto u
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jx {
		goto u
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jy
	if jy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cb == 0 {
		goto v
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jz {
		goto v
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jA
	if jA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cc == 0 {
		goto w
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jB {
		goto w
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jC
	if jC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	if J == 0 {
		goto x
	}
	jD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jD {
		goto x
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jE
	if jE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	if I == 0 {
		goto y
	}
	jF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jF {
		goto y
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jG
	if jG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	jH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jH {
		goto z
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jI
	if jI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jJ {
		goto A
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jK
	if jK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	jL = m.G1
	Fn7966(m, jL+43968, ah, jL+1698)
	a = m.M
	dw = 0
	if T == dw {
		an = dw
		ao = U
		ap = V
		goto n
	}
	cd = T
	ce = dw
	cf = U
	cg = V
	goto ah
bz:
	aL = 0
	ar = Fn8133(m, s, aL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ar
	bs = 1395
	if ar == aL {
		t = aL
		u = bs
		goto b
	}
	dV = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[78])))
	co = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[79])))
	kc = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, kb, co, kc)
	a = m.M
	if aM == 0 {
		goto bA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aM
	aN = aM
bC:
	dZ = 0
	d0 = m.Env.PySequence_Contains(m, aN, ar)
	a = m.M
	if d0 < dZ {
		t = dZ
		u = bs
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d1 {
		goto ai
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d2
	if d2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto aj
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aj:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d5
	if d0 == 1 {
		goto bD
	}
	e = d5
	c = s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eR + 1
bE:
	eS = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c
	eT = 0
	K = m.Env.PyObject_VectorcallMethod(m, kL, b+312, int32(-2147483646), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto ak
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eW
	eX = 1398
	if K == eW {
		A = eT
		B = e
		C = c
		D = eX
		goto c
	}
	kM = m.G31
	if K == kM {
		goto al
	}
	kN = m.G30
	if K == kN {
		goto al
	}
	kO = m.G5
	if K != kO {
		goto bF
	}
al:
	kP = m.G31
	e0 = base.B2i32(K == kP)
bG:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto am
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e3
	if e0 == e3 {
		goto bH
	}
	e4 = b + 316
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	cz = kQ
bI:
	aj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if aj == 0 {
		goto bJ
	}
	kR = m.G5
	if aj != kR {
		goto bK
	}
bJ:
	e5 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if e5 != 0 {
		cz = e5
		goto bI
	}
	cA = 0
	ak = cA
	L = cA
	N = cA
bL:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e8
	e9 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[78])))
	cC = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[82])))
	kU = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cC, kU)
	a = m.M
	if aU == e8 {
		goto bM
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fa {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fa + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	aa = aU
bO:
	kY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kZ = m.G43
	if kY == kZ {
		goto bP
	}
	aV = aa
	fg = -2147483647
	au = 0
	fh = e4
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	j = Fn7958(m, aV, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	if au == 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fi {
		goto B
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fj
	if fj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bC
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
an:
	if j == 0 {
		cI = bC
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k0 = m.G21
	if fm == k0 {
		goto bR
	}
	k1 = m.G20
	if fm != k1 {
		goto bS
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fn != 2 {
		aW = fn
		goto ao
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fp {
		fq = fo
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fp + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fq = k2
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bD
	cG = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fr + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cG
	cK = bD
ap:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	al = cK
D:
	if e == 0 {
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fL {
		goto E
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fM
	if fM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto ar
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fP
	if L == fP {
		goto F
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fQ {
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fR
	if fR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if ak == 0 {
		goto G
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto G
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if N == 0 {
		g = bE
		n = al
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fU {
		g = bE
		n = al
		goto i
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fV
	if fV != 0 {
		g = bE
		n = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = bE
	n = al
i:
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G20
	if mv != mw {
		goto bV
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hY <= bT {
		goto as
	}
	if bT <= hY>>1 {
		goto as
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hZ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT + 1
	mx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mx+bT<<2))) = n
o:
	mB = m.G31
	if g == mB {
		goto at
	}
	mC = m.G30
	if g == mC {
		goto at
	}
	mD = m.G5
	if g != mD {
		goto bX
	}
at:
	mE = m.G31
	h5 = base.B2i32(g == mE)
bY:
	if h5 != 0 {
		goto bZ
	}
	am = g
	b0 = n
au:
	b1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b1
	if b1 != 0 {
		goto b0
	}
	b2 = 0
	T = d
	G = b2
	U = am
	H = b2
	V = b0
	ah = 1411
	I = b2
	J = b2
	goto d
H:
	aK = 0
	T = aK
	G = aK
	U = s
	H = cn
	V = aK
	ah = 1394
	I = aK
	J = aK
	goto d
av:
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ka = m.G43
	if j9 == ka {
		goto b1
	}
	dN = b + 316
	aJ = W
	aq = 0
	dO = -2147483648
b2:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aq
	d = Fn7958(m, aJ, dN, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	if aq == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	if d != 0 {
		goto bz
	}
	cn = dS
	goto H
b3:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ax
	}
	j6 = m.G11
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, dG, j7)
	a = m.M
	if j8 != 0 {
		goto b4
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dH
	cn = dH
	goto H
b5:
	if ai == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dA + 1
b6:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dB
	dC = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[78])))
	cl = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[83])))
	j2 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, j1, cl, j2)
	a = m.M
	if aI == dB {
		goto b3
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dD {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aI
	W = aI
	goto av
af:
	if l2 != 1 {
		goto by
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dz + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	s = bo
	goto J
ag:
	ck = 0
	jW = m.G1
	jX = Fn8112(m, l3, l1+l2<<2, b+312, ck, b+296, l2, ci, jW+43995, ck)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if jX < ck {
		goto b5
	}
	if l2 != 0 {
		s = ai
		goto J
	}
	if ai != 0 {
		s = ai
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn + 43995
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bn + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn + 98896
	jY = m.G10
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, bn+98279, b+272)
	a = m.M
	goto f
bx:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dy {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dy + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cj
	goto ag
ax:
	cm = Fn7969(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cm
	if cm != 0 {
		W = cm
		goto av
	}
	cn = 0
	goto H
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
b1:
	bq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dJ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dJ + 1
ca:
	dK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dK {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dK + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = br
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto ay
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	dN = b + 312
	aJ = br
	aq = bq
	dO = 1
	goto b2
b:
	b9 = 0
	T = d
	G = b9
	U = s
	H = t
	V = b9
	ah = u
	I = b9
	J = b9
	goto d
bA:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto az
	}
	kd = m.G11
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, dX, ke)
	a = m.M
	if kf != 0 {
		goto cc
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dY
	t = dY
	u = bs
	goto b
az:
	cp = Fn7969(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cp
	if cp == 0 {
		t = aL
		u = bs
		goto b
	}
	aN = cp
	goto bC
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
aA:
	T = d
	G = jr
	U = ju
	H = js
	V = jt
	ah = jv
	I = jw
	J = 0
	goto d
c:
	jq = 0
	jr = jq
	js = A
	jt = B
	ju = C
	jv = D
	jw = jq
	goto aA
aB:
	A = jp
	B = r
	C = O
	D = 1397
	goto c
bD:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d6
	d7 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[78])))
	cq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[84])))
	kh = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kg, cq, kh)
	a = m.M
	if aO == d6 {
		goto cd
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d8 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aO
	X = aO
cf:
	kl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	km = m.G43
	if kl == km {
		goto cg
	}
	aP = X
	as = 0
	ef = b + 316
	eg = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = as
	i = Fn7958(m, aP, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i
	if as == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ei
	if ei != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bv
	ej = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aC:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = el
	Y = 1396
	if i == el {
		t = bv
		u = Y
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = m.G21
	if em == kn {
		goto ci
	}
	ko = m.G20
	if em != ko {
		goto cj
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en != 2 {
		aQ = en
		goto aD
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ep {
		eq = eo
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ep + 1
	kp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = kp
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < er {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = er + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bx
	ct = bw
	cu = bx
aE:
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aF
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	r = ct
	O = cu
L:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kF = m.G20
	if kE != kF {
		goto cm
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM <= by {
		goto aH
	}
	if by <= eM>>1 {
		goto aH
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eN + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by + 1
	kG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kG+by<<2))) = r
	e = r
	c = O
	goto h
cd:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto aI
	}
	ki = m.G11
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, d9, kj)
	a = m.M
	if kk != 0 {
		goto co
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ea
	t = ea
	u = 1396
	goto b
aI:
	cr = Fn7969(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cr
	if cr != 0 {
		X = cr
		goto cf
	}
	t = 0
	u = 1396
	goto b
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cg:
	bt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eb {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eb + 1
cp:
	ec = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ec {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ec + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bu
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto aJ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	aP = bu
	as = bt
	ef = b + 312
	eg = 2
	goto ch
cj:
	v = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if v == 0 {
		t = bv
		u = Y
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cv
	kx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(kx)+112))
	at = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = at
	if at == cv {
		eB = cv
		goto cr
	}
	aT = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aT
	if aT != 0 {
		goto cs
	}
	eB = 1
cr:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	eE = 0
	ky = Fn8220(m)
	a = m.M
	if ky != 0 {
		t = eE
		u = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eB
	eF = m.G1
	if at != 0 {
		goto ct
	}
	eG = 24710
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eF + eG
	kz = m.G25
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, eF+49421, b+224)
	a = m.M
	t = eE
	u = Y
	goto b
cv:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aR
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
cw:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aS
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		ct = aR
		cu = aS
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew + 1
	ct = aR
	cu = aS
	goto aE
aD:
	if aQ < 3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	kq = m.G1
	kr = m.G25
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, kq+98363, b+192)
	a = m.M
	t = bv
	u = Y
	goto b
ci:
	es = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if es == 2 {
		goto cv
	}
	aQ = es
	goto aD
cx:
	cs = 0
	if aQ < cs {
		t = cs
		u = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aQ
	et = m.G1
	if aQ == 1 {
		goto cy
	}
	eu = 24710
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et + eu
	ku = m.G25
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, et+49421, b+208)
	a = m.M
	t = cs
	u = Y
	goto b
cy:
	eu = 98896
	goto cz
cs:
	eH = 0
	kC = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	kD = Fn8223(m, kC, 2)
	a = m.M
	if eH <= kD {
		goto cA
	}
	cx = 0
	T = d
	G = cx
	U = s
	H = eH
	V = cx
	ah = Y
	I = cx
	J = v
	goto d
ct:
	eG = 98896
	goto cu
cA:
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		r = at
		O = aT
		goto L
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ
	if eJ != 0 {
		r = at
		O = aT
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = at
	O = aT
	goto L
cm:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	cy = 0
	bz = m.Env.PyObject_VectorcallMethod(m, kJ, b+312, int32(-2147483646), cy)
	a = m.M
	if bz == cy {
		jp = cy
		goto aB
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eP {
		e = r
		c = O
		goto h
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eQ
	if eQ != 0 {
		e = r
		c = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	e = r
	c = O
	goto h
aH:
	eO = 0
	kH = m.Env.PyList_Append(m, d, r)
	a = m.M
	if eO <= kH {
		e = r
		c = O
		goto h
	}
	jp = eO
	goto aB
bF:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eZ < eY {
		A = eY
		B = e
		C = c
		D = eX
		goto c
	}
	e0 = eZ
	goto bG
p:
	ji = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = ak
	if b8 == 0 {
		goto M
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jj {
		goto M
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jk
	if jk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	jl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jl {
		goto N
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jm
	if jm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if N == 0 {
		goto O
	}
	jn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jn {
		goto O
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jo
	if jo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	T = d
	G = b7
	U = c
	H = b3
	V = e
	ah = b4
	I = b5
	J = b6
	goto d
g:
	jh = 0
	b3 = aF
	b4 = aG
	b5 = jh
	b6 = jh
	b7 = aH
	goto p
aM:
	jg = 0
	aF = jg
	aG = 1401
	aH = jg
	goto g
aN:
	aF = a5
	aG = 1404
	aH = 0
	goto g
aO:
	jb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jb {
		goto aP
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jc
	if jc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	jd = 0
	na = Fn8220(m)
	a = m.M
	if na != 0 {
		aF = jd
		aG = a8
		aH = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ja
	je = m.G1
	if ae != 0 {
		goto cB
	}
	jf = 24710
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = je + jf
	nb = m.G25
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, je+49421, b+128)
	a = m.M
	aF = jd
	aG = a8
	aH = ae
	goto g
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bK == 0 {
		goto P
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
P:
	if F == 0 {
		goto Q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gI {
		goto Q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gJ
	if gJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bL == 0 {
		goto R
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gK {
		goto R
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gL
	if gL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
R:
	if E == 0 {
		goto S
	}
	gM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gM {
		goto S
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ad
	if ad != 0 {
		goto cD
	}
	gO = 0
	Q = gO
	f = gO
T:
	gR = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[78])))
	cW = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[86])))
	lH = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cW, lH)
	a = m.M
	if a2 == 0 {
		goto cE
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gS {
		R = a2
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gS + 1
	R = a2
aQ:
	lL = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[87])))
	lM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gW == 0 {
		goto cF
	}
	lN = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, R, gV)
	a = m.M
	h = lN
cG:
	if h != 0 {
		goto cH
	}
	cX = 0
	b3 = cX
	b4 = 1401
	b5 = cX
	b6 = R
	b7 = cX
	goto p
bH:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fW
	fX = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[78])))
	cN = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[88])))
	li = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cN, li)
	a = m.M
	if aY == fW {
		goto cI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fY {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fY + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aY
	ab = aY
cK:
	lm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ln = m.G43
	if lm == ln {
		goto cL
	}
	f5 = b + 316
	aZ = ab
	av = 0
	f6 = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = av
	k = Fn7958(m, aZ, f5, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = k
	if av == 0 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
U:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bH
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gb
	ac = 1406
	if k == gb {
		A = bH
		B = e
		C = c
		D = ac
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lo = m.G21
	if gc == lo {
		goto cN
	}
	lp = m.G20
	if gc != lp {
		goto cO
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gd != 2 {
		a0 = gd
		goto aS
	}
	ge = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gf {
		gg = ge
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gf + 1
	lq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gg = lq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bI
	cP = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gh {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gh + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cP
	cS = bI
aT:
	gn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gn {
		goto aU
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gp
	if gp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	bJ = cS
V:
	if e == 0 {
		goto W
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto W
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto aV
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	g = lF
	n = bJ
	goto i
bK:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e6 + 1
cR:
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e7 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e7 + 1
cS:
	kS = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	ak = aj
	L = cB
	N = kS
	goto bL
bM:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto aW
	}
	kV = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, fb, kW)
	a = m.M
	if kX != 0 {
		goto cT
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cD
	E = cD
	F = cD
	goto e
aW:
	cE = Fn7969(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = 0
	if cE == cF {
		E = cF
		F = cF
		goto e
	}
	aa = cE
	goto bO
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
bP:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fc {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fc + 1
cU:
	fd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fd {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fd + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bB
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto aX
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ff
	if ff != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aX:
	aV = bB
	fg = 2
	au = bA
	fh = b + 312
	goto bQ
bS:
	fz = 0
	w = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if w == fz {
		E = fz
		F = bC
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto aY
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cL
	la = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(la)+112))
	P = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = P
	if P == cL {
		fD = cL
		goto cW
	}
	fC = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fC
	if fC != 0 {
		goto cX
	}
	fD = 1
cW:
	fE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fE {
		goto aZ
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fF
	if fF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	fG = 0
	lb = Fn8220(m)
	a = m.M
	if lb != 0 {
		E = fG
		F = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fD
	fH = m.G1
	if P != 0 {
		goto cY
	}
	fI = 24710
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH + fI
	lc = m.G25
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, fH+49421, b+176)
	a = m.M
	E = fG
	F = P
	goto e
c0:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aX
	fv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fv {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fv + 1
c1:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cJ
	fw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fw {
		cK = aX
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fw + 1
	cK = aX
	goto ap
C:
	E = 0
	F = cI
	goto e
ao:
	if aW < 3 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	k3 = m.G1
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+98363, b+144)
	a = m.M
	E = 0
	F = bC
	goto e
bR:
	fs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fs == 2 {
		goto c0
	}
	aW = fs
	goto ao
c2:
	cH = 0
	if aW < cH {
		cI = cH
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	ft = m.G1
	if aW == 1 {
		goto c3
	}
	fu = 24710
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft + fu
	k7 = m.G25
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ft+49421, b+160)
	a = m.M
	cI = cH
	goto C
c3:
	fu = 98896
	goto c4
cX:
	lf = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	lg = Fn8223(m, lf, 2)
	a = m.M
	if 0 <= lg {
		goto c5
	}
	E = w
	F = P
	goto e
cY:
	fI = 98896
	goto cZ
c5:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		al = P
		goto D
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fK
	if fK != 0 {
		al = P
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	al = P
	goto D
cI:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto a0
	}
	lj = m.G11
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, fZ, lk)
	a = m.M
	if ll != 0 {
		goto c6
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f0
	A = f0
	B = e
	C = c
	D = 1406
	goto c
a0:
	cO = Fn7969(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cO
	if cO != 0 {
		ab = cO
		goto cK
	}
	A = 0
	B = e
	C = c
	D = 1406
	goto c
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cL:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f1 + 1
c7:
	f2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f2 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f2 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bG
	f3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f3 {
		goto a1
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f4
	if f4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a1:
	f5 = b + 312
	aZ = bG
	av = bF
	f6 = 2
	goto cM
cO:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x == 0 {
		A = bH
		B = e
		C = c
		D = ac
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	ly = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ly)+112))
	aw = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aw
	if aw == cT {
		gt = cT
		goto c9
	}
	gs = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gs
	if gs != 0 {
		goto da
	}
	gt = 1
c9:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto a3
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	gw = 0
	lz = Fn8220(m)
	a = m.M
	if lz != 0 {
		A = gw
		B = e
		C = c
		D = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gt
	gx = m.G1
	if aw != 0 {
		goto db
	}
	gy = 24710
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx + gy
	lA = m.G25
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, gx+49421, b+80)
	a = m.M
	A = gw
	B = e
	C = c
	D = ac
	goto c
dd:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a1
	gl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gl {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gl + 1
de:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cR
	gm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gm {
		cS = a1
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gm + 1
	cS = a1
	goto aT
aS:
	if a0 < 3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lr = m.G1
	ls = m.G25
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_Format(m, lt, lr+98363, b+48)
	a = m.M
	A = bH
	B = e
	C = c
	D = ac
	goto c
cN:
	gi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gi == 2 {
		goto dd
	}
	a0 = gi
	goto aS
df:
	cQ = 0
	if a0 < cQ {
		A = cQ
		B = e
		C = c
		D = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	gj = m.G1
	if a0 == 1 {
		goto dg
	}
	gk = 24710
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj + gk
	lv = m.G25
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, gj+49421, b+64)
	a = m.M
	A = cQ
	B = e
	C = c
	D = ac
	goto c
dg:
	gk = 98896
	goto dh
da:
	gz = 0
	lD = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	lE = Fn8223(m, lD, 2)
	a = m.M
	if gz <= lE {
		goto di
	}
	jr = 0
	js = gz
	jt = e
	ju = c
	jv = ac
	jw = x
	goto aA
db:
	gy = 98896
	goto dc
di:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		bJ = aw
		goto V
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gB
	if gB != 0 {
		bJ = aw
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bJ = aw
	goto V
cD:
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ax
	gP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gP {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gP + 1
dj:
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay
	if ay == 0 {
		Q = 0
		f = ax
		goto T
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		Q = ay
		f = ax
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gQ + 1
	Q = ay
	f = ax
	goto T
cE:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto dk
	}
	lI = m.G11
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gT, lJ)
	a = m.M
	if lK == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gU = Fn7969(m, cW)
	a = m.M
	if gU == 0 {
		goto aM
	}
	R = gU
	goto aQ
cF:
	lO = m.Env.PyObject_GetAttr(m, R, gV)
	a = m.M
	h = lO
	goto cG
cH:
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gX {
		goto a4
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gY
	if gY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a4:
	if f == h {
		bN = 1
		goto X
	}
	lP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if -1 < lQ {
		goto Y
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if lR&64 == 0 {
		goto Y
	}
	lS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < gZ {
		goto a5
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lT&64 == 0 {
		goto a5
	}
	g0 = 1
	if f == h {
		a3 = g0
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cY == 0 {
		goto dl
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if 1 <= g1 {
		goto dm
	}
	g5 = 0
dn:
	bN = g5
X:
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hd {
		goto a6
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = he
	if he != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a6:
	if ad == 0 {
		goto a7
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if l6 == Q {
		goto a7
	}
	l7 = m.Env.PyException_SetTraceback(m, ad, Q)
	a = m.M
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = ad
	if bO == 0 {
		goto Z
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hf {
		goto Z
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg
	if hg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Z:
	if f == 0 {
		goto aa
	}
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto aa
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hi
	if hi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if Q == 0 {
		goto ab
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a5
	if bN != 0 {
		goto do
	}
	aF = a5
	aG = 1400
	aH = 0
	goto g
Y:
	l5 = m.Env.PyErr_GivenExceptionMatches(m, f, h)
	a = m.M
	bN = l5
	goto X
a5:
	if gZ&67108864 == 0 {
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= c2 {
		goto dp
	}
	c8 = 0
a8:
	bN = c8
	goto X
j:
	g5 = a3
	goto dn
dl:
	c1 = f
dq:
	if c1 == 0 {
		goto dr
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c1)+128))
	if g4 != h {
		c1 = g4
		goto dq
	}
	a3 = g0
	goto j
dm:
	cZ = cY + 16
	c0 = g1 + -1
ds:
	g2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g3 = base.B2i32(g2 == h)
	if g2 == h {
		a3 = g3
		goto j
	}
	if c0 != 0 {
		cZ = cZ + 4
		c0 = c0 + -1
		goto ds
	}
	a3 = g3
	goto j
dr:
	lU = m.G14
	a3 = base.B2i32(h == lU)
	goto j
dp:
	c3 = h + 16
	g6 = c2
dt:
	lV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if f == lV {
		goto du
	}
	g7 = g6 + -1
	if g7 != 0 {
		c3 = c3 + 4
		g6 = g7
		goto dt
	}
	c4 = 0
dv:
	az = *(*int32)(unsafe.Add(a, uint32(h+16+c4<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+84))
	if -1 < lX {
		goto k
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if lY&64 == 0 {
		goto k
	}
	bM = 1
	if f == az {
		a4 = bM
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if c5 == 0 {
		goto dw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if g8 < 1 {
		goto k
	}
	c6 = c5 + 16
	g9 = g8
dx:
	lZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if lZ == az {
		a4 = bM
		goto l
	}
	ha = g9 + -1
	if ha == 0 {
		goto k
	}
	c6 = c6 + 4
	g9 = ha
	goto dx
du:
	c8 = 1
	goto a8
l:
	c8 = a4
	goto a8
dy:
	a4 = 0
	goto l
k:
	hc = c4 + 1
	if hc != c2 {
		c4 = hc
		goto dv
	}
	goto dy
dw:
	c7 = f
dz:
	if c7 == 0 {
		goto dA
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	if hb != az {
		c7 = hb
		goto dz
	}
	a4 = bM
	goto l
dA:
	l4 = m.G14
	if az == l4 {
		a4 = bM
		goto l
	}
	goto k
do:
	bP = m.G1
	Fn7966(m, bP+43968, 1400, bP+1698)
	a = m.M
	Fn8126(m, Z, b+304, b+308, b+300)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[78])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[88])))
	l9 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, c9, l9)
	a = m.M
	if a6 == 0 {
		goto dB
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hl {
		S = a6
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hl + 1
	S = a6
a9:
	md = *(*int32)(unsafe.Add(a, uint32(S)+4))
	me = m.G43
	if md == me {
		goto dC
	}
	a7 = S
	aA = 0
	hs = -2147483647
	ht = e4
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aA
	l = Fn7958(m, a7, ht, hs)
	a = m.M
	if aA == 0 {
		goto ac
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hu {
		goto ac
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hv
	if hv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	hw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hw {
		goto ba
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hx
	if hx != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ba:
	dc = 0
	a8 = 1404
	if l != 0 {
		goto dE
	}
	aF = dc
	aG = a8
	aH = 0
	goto g
dB:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto dF
	}
	ma = m.G11
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hm, mb)
	a = m.M
	if mc == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	hn = Fn7969(m, c9)
	a = m.M
	if hn == 0 {
		goto aN
	}
	S = hn
	goto a9
dC:
	da = *(*int32)(unsafe.Add(a, uint32(S)+8))
	db = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ho {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ho + 1
dG:
	hp = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hp {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hp + 1
dH:
	hq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hq {
		goto bb
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hr
	if hr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bb:
	a7 = da
	aA = db
	hs = 2
	ht = b + 312
	goto dD
dE:
	hy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mf = m.G21
	if hy == mf {
		goto dI
	}
	mg = m.G20
	if hy != mg {
		goto dJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hz != 2 {
		a9 = hz
		goto bc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hB {
		hC = hA
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hB + 1
	mh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hC = mh
dK:
	dd = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hD <= 1073741823 {
		dg = dd
		hJ = hD
		hK = bQ
		goto bd
	}
	ba = dd
	bb = bQ
be:
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		bd = ba
		be = bb
		goto q
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM == 0 {
		hT = ba
		hU = l
		hV = bb
		goto bf
	}
	bd = ba
	be = bb
q:
	Fn7932(m, e)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bg
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn7932(m, ms)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = di
	mt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn7932(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = di
	mu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn7932(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = di
	Fn8225(m, Z, L, ak, N)
	a = m.M
	g = bd
	n = be
	goto i
bf:
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	bd = hT
	be = hV
	goto q
dL:
	hO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hO {
		goto bh
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hP
	if hP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bh:
	mp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(mp)+112))
	ae = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ae != 0 {
		goto dM
	}
	ja = 0
	goto aO
r:
	hN = 0
	b3 = bS
	b4 = a8
	b5 = l
	b6 = hN
	b7 = hN
	goto p
dJ:
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto dL
	}
	bS = dc
	goto r
bd:
	*(*int32)(unsafe.Add(a, uint32(dg))) = hJ + 1
	ba = dg
	bb = hK
	goto be
dN:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hH + 1
dO:
	df = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741824 <= hI {
		ba = df
		bb = bR
		goto be
	}
	dg = df
	hJ = hI
	hK = bR
	goto bd
bc:
	if a9 < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mi = m.G1
	mj = m.G25
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+98363, b+96)
	a = m.M
	bS = dc
	goto r
dI:
	hE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hE == 2 {
		goto dN
	}
	a9 = hE
	goto bc
dP:
	de = 0
	if a9 < de {
		bS = de
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	hF = m.G1
	if a9 == 1 {
		goto dQ
	}
	hG = 24710
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hF + hG
	mm = m.G25
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, hF+49421, b+112)
	a = m.M
	bS = de
	goto r
dQ:
	hG = 98896
	goto dR
dM:
	bc = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bc == 0 {
		ja = 1
		goto aO
	}
	hQ = 0
	mq = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mr = Fn8223(m, mq, 2)
	a = m.M
	if !(hQ <= mr) {
		b3 = y
		b4 = a8
		b5 = hQ
		b6 = bc
		b7 = ae
		goto p
	}
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		bd = bc
		be = ae
		goto q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	if hS != 0 {
		bd = bc
		be = ae
		goto q
	}
	hT = bc
	hU = y
	hV = ae
	goto bf
bi:
	T = d
	G = i6
	U = g
	H = i7
	V = n
	ah = i8
	I = i9
	J = 0
	goto d
a:
	i5 = 0
	i6 = i5
	i7 = p
	i8 = q
	i9 = i5
	goto bi
bj:
	p = i4
	q = 1407
	goto a
bV:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	dj = 0
	bU = m.Env.PyObject_VectorcallMethod(m, mA, b+312, int32(-2147483646), dj)
	a = m.M
	if bU == dj {
		i4 = dj
		goto bj
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h1 {
		goto o
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h2
	if h2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto o
as:
	h0 = 0
	my = m.Env.PyList_Append(m, d, n)
	a = m.M
	if h0 <= my {
		goto o
	}
	i4 = h0
	goto bj
bX:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if h3 <= h4 {
		h5 = h4
		goto bY
	}
	p = h3
	q = 1408
	goto a
dS:
	dv = 0
	T = d
	G = dv
	U = iZ
	H = iY
	V = aE
	ah = 1410
	I = dv
	J = dv
	goto d
bZ:
	bf = 0
	aB = Fn8133(m, g, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	bV = 1408
	if aB == bf {
		p = bf
		q = bV
		goto a
	}
	h6 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[78])))
	dk = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[79])))
	mG = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mF, dk, mG)
	a = m.M
	if bg == 0 {
		goto dT
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h7 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = h7 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bg
	bh = bg
dV:
	ia = 0
	ib = m.Env.PySequence_Contains(m, bh, aB)
	a = m.M
	if ib < ia {
		p = ia
		q = bV
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto bk
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ie {
		goto bl
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ig
	if ig != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	if ib == 1 {
		goto dW
	}
	am = g
	b0 = n
	goto au
dT:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto bm
	}
	mH = m.G11
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_GivenExceptionMatches(m, h8, mI)
	a = m.M
	if mJ != 0 {
		goto dX
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9
	p = h9
	q = bV
	goto a
bm:
	dl = Fn7969(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	if dl == 0 {
		p = bf
		q = bV
		goto a
	}
	bh = dl
	goto dV
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dW:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ih
	ii = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[78])))
	dm = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[84])))
	mL = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dm, mL)
	a = m.M
	if bi == ih {
		goto dY
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ij {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ij + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bi
	af = bi
d0:
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G43
	if mP == mQ {
		goto d1
	}
	bj = af
	aC = 0
	iq = b + 316
	ir = -2147483647
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	o = Fn7958(m, bj, iq, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	if aC == 0 {
		goto ad
	}
	is = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < is {
		goto ad
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = it
	if it != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bY
	iu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iu {
		goto bn
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iv
	if iv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bn:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iw
	ag = 1409
	if o == iw {
		p = bY
		q = ag
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mR = m.G21
	if ix == mR {
		goto d3
	}
	mS = m.G20
	if ix != mS {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iy != 2 {
		bk = iy
		goto bo
	}
	iz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iA {
		iB = iz
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iA + 1
	mT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	iB = mT
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bZ
	do = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iC {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = iC + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = do
	dr = bZ
bp:
	iI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iI {
		goto bq
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iJ
	if iJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	aE = dr
ae:
	iW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iW {
		goto br
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iX
	if iX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
br:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto bs
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	m8 = Fn8211(m, d, aE)
	a = m.M
	if m8 == -1 {
		goto dS
	}
	am = iZ
	b0 = aE
	goto au
dY:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto bt
	}
	mM = m.G11
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, ik, mN)
	a = m.M
	if mO != 0 {
		goto d7
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = il
	p = il
	q = 1409
	goto a
bt:
	dn = Fn7969(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dn
	if dn != 0 {
		af = dn
		goto d0
	}
	p = 0
	q = 1409
	goto a
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
d1:
	bW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < in {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = in + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bX
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < io {
		goto bu
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ip
	if ip != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bu:
	bj = bX
	aC = bW
	iq = b + 312
	ir = 2
	goto d2
d4:
	z = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if z == 0 {
		p = bY
		q = ag
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iK {
		goto bv
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iL
	if iL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bv:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ds
	m1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aD = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
	if aD == ds {
		iN = ds
		goto ea
	}
	iM = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	if iM != 0 {
		goto eb
	}
	iN = 1
ea:
	iO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iO {
		goto bw
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iP
	if iP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bw:
	iQ = 0
	m2 = Fn8220(m)
	a = m.M
	if m2 != 0 {
		p = iQ
		q = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iN
	iR = m.G1
	if aD != 0 {
		goto ec
	}
	iS = 24710
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iR + iS
	m3 = m.G25
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, iR+49421, b+32)
	a = m.M
	p = iQ
	q = ag
	goto a
ee:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bl
	iG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iG {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iG + 1
ef:
	dq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dq
	iH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iH {
		dr = bl
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iH + 1
	dr = bl
	goto bp
bo:
	if bk < 3 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mU = m.G1
	mV = m.G25
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+98363, b)
	a = m.M
	p = bY
	q = ag
	goto a
d3:
	iD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iD == 2 {
		goto ee
	}
	bk = iD
	goto bo
eg:
	dp = 0
	if bk < dp {
		p = dp
		q = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bk
	iE = m.G1
	if bk == 1 {
		goto eh
	}
	iF = 24710
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iE + iF
	mY = m.G25
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, iE+49421, b+16)
	a = m.M
	p = dp
	q = ag
	goto a
eh:
	iF = 98896
	goto ei
eb:
	iT = 0
	m6 = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	m7 = Fn8223(m, m6, 2)
	a = m.M
	if iT <= m7 {
		goto ej
	}
	i6 = 0
	i7 = iT
	i8 = ag
	i9 = z
	goto bi
ec:
	iS = 98896
	goto ed
ej:
	iU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iU {
		aE = aD
		goto ae
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iV
	if iV != 0 {
		aE = aD
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aE = aD
	goto ae
b0:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i2 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i2 + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	i3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i3 {
		du = b1
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i3 + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	du = m9
el:
	*(*int32)(unsafe.Add(a, uint32(du)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	cd = d
	ce = du
	cf = am
	cg = b0
	goto ah
cB:
	jf = 98896
	goto cC
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, j4, b, j5, ct, cu, dr, cv, j6, j7, ak, bJ, j8, j9, ka, bK int32
	var ds, d, dt, du, kb, cw, kc, a2, dv, bL, kd, ke, kf, dw, dx, dy int32
	var kg, kh, ki, dz, L, kj, kk, cx, cy, dA, dB, dC, dD, aB, a3, dE int32
	var dF, dG, l, dH, dI, dJ, dK, kl, dL, km, kn, ko, kp, kq, dM, dN int32
	var kr, dO, dP, ks, kt, ku, U, kv, dQ, kw, dR, kx, ky, C, kz, dS int32
	var dT, kA, aC, dU, kB, kC, dV, V, dW, dX, kD, dY, kE, kF, dZ, kG int32
	var kH, kI, kJ, d0, kK, kL, kM, cz, cA, d1, d2, d3, d4, cB, a4, d5 int32
	var d6, a5, d7, d8, d9, ea, eb, kN, cC, ec, ed, kO, ee, ef, cD, eg int32
	var cE, kP, al, eh, kQ, cF, kR, a6, ei, ej, kS, kT, kU, kV, kW, ek int32
	var am, el, em, kX, en, eo, ep, eq, kY, er, kZ, cG, k0, a7, es, et int32
	var k1, k2, k3, k4, k5, eu, N, k6, k7, cH, cI, ev, ew, ex, ey, a8 int32
	var ez, aD, eA, p, eB, eC, eD, eE, eF, k8, eG, k9, la, eH, eI, bM int32
	var eJ, lb, eK, cJ, eL, eM, a9, lc, ld, le, lf, lg, cK, lh, eN, eO int32
	var eP, li, lj, lk, ll, bN, eQ, cL, eR, cM, eS, eT, ba, bb, eU, eV int32
	var lm, y, eW, eX, eY, ln, cN, W, bc, eZ, lo, lp, lq, e0, e1, e2 int32
	var e3, e4, r, x, lr, e5, ls, e6, lt, e7, e8, lu, lv, lw, lx, e9 int32
	var fa, g, c, cO, s, ly, lz, X, lA, fb, lB, fc, lC, lD, D, cP int32
	var fd, fe, lE, aE, ff, lF, lG, fg, Y, fh, fi, fj, lH, lI, fk, lJ int32
	var lK, lL, lM, fl, lN, lO, cQ, cR, fm, fn, fo, fp, fq, cS, fr, bd int32
	var be, fs, ft, fu, fv, fw, cT, fx, fy, cU, cV, fz, lP, fA, lQ, lR int32
	var lS, lT, bf, cW, fB, fC, lU, fD, lV, lW, lX, lY, lZ, fE, l4, fF int32
	var l5, bg, fG, l6, fH, bh, fI, fJ, cX, an, fK, l7, cY, l8, bi, fL int32
	var fM, l9, ma, mb, fN, ao, fO, fP, fQ, fR, fS, fT, mc, md, Z, me int32
	var fU, mf, fV, mg, mh, E, fW, fX, mi, aF, fY, mj, mk, cZ, aa, fZ int32
	var f0, f1, f2, ml, mm, f3, mn, mo, mp, mq, mr, ms, c0, c1, f4, f5 int32
	var f6, f7, bj, c2, f8, f9, bk, ga, gb, gc, gd, ge, c3, gf, gg, gh int32
	var gi, c4, gj, mt, c5, mu, bl, gk, gl, mv, mw, mx, gm, O, my, mz int32
	var c6, c7, gn, gp, gq, gr, aG, bm, gs, gt, q, gu, gv, gw, gx, gy int32
	var mA, mB, gz, gA, bO, gB, mC, gC, c8, gD, gE, bn, mD, mE, mF, mG int32
	var c9, gF, gG, gH, mH, mI, mJ, bP, gI, da, gJ, db, gK, gL, bo, bp int32
	var gM, gN, z, gO, gP, mK, dc, ab, bq, gQ, mL, mM, gR, gS, gT, gU int32
	var gV, f, e, gW, gX, mN, mO, mP, mQ, gY, gZ, g0, g1, g2, mR, mS int32
	var ac, mT, g3, mU, g4, mV, mW, F, g5, g6, g7, mX, aH, g8, mY, mZ int32
	var ad, g9, ha, hb, m0, m1, hc, m2, m3, m4, m5, m6, m7, dd, de, hd int32
	var he, hf, hg, df, br, hh, hi, bs, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, m8, hs, ap, ht, m9, dg, na, bt, hu, hv, nb, nc, nd, hw, aq int32
	var hx, hy, hz, hA, hB, t, hC, ne, hD, ae, hE, hF, hG, nf, ng, nh int32
	var ni, nj, nk, nl, nm, hH, hI, hJ, hK, hL, nn, hM, hN, hO, no, np int32
	var nq, nr, ns, nt, nu, nv, hP, hQ, nw, hR, nx, hS, hT, ny, nz, hU int32
	var bQ, hV, nA, nB, hW, nC, nD, hX, bR, nE, hY, nF, hZ, nG, nH, v int32
	var n, w, h0, nI, dh, nJ, bu, h1, h2, nK, nL, nM, h3, P, nN, nO int32
	var di, dj, h4, h5, h6, h7, bv, h8, aI, h9, o, ia, ib, ic, id, ie int32
	var nP, nQ, ig, ih, bS, ii, nR, ij, dk, ik, il, bw, nS, nT, nU, nV int32
	var im, in, io, nW, nX, nY, bT, ip, dl, iq, dm, ir, is, bx, by, it int32
	var iu, A, iv, iw, nZ, dn, ar, bz, ix, n0, n1, iy, iz, iA, iB, iC int32
	var B, u, iD, iE, iF, iG, n2, as, iH, n3, iI, iJ, iK, n4, n5, n6 int32
	var n7, n8, n9, oa, ob, iL, iM, oc, od, iN, bU, iO, oe, of, og, oh int32
	var iP, bV, iQ, iR, bW, iS, iT, bX, bY, bZ, b0, b1, iU, iV, iW, oi int32
	var iX, iY, oj, ok, ol, af, ag, ah, ai, aj, iZ, b2, b3, b4, Q, R int32
	var S, T, i0, i1, i2, i3, i4, om, i5, i6, on, oo, op, b5, b6, b7 int32
	var b8, b9, i7, i8, i9, ja, jb, oq, or, jc, jd, os, ot, ou, ov, ca int32
	var cb, cc, cd, ce, je, jf, h, i, j, k, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, aJ int32
	var cf, cg, ch, ci, cj, ck, cl, jB, jC, at, au, av, aw, ax, ay, az int32
	var jD, jE, jF, jG, jH, jI, aK, aL, aM, aN, aO, aP, aQ, jJ, jK, bA int32
	var bB, bC, bD, bE, bF, aR, aS, aT, aU, aV, aW, jL, jM, aX, aY, aZ int32
	var a0, a1, G, H, I, J, K, jN, jO, cm, cn, co, cp, jP, jQ, jR int32
	var jS, do, dp, bG, bH, jT, jU, jV, jW, jX, jY, cq, cr, jZ, j0, aA int32
	var cs, j1, j2, j3, bI int32
	var ow int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ka, kf, kJ, lf, lk, lM, mq, mG, mJ, m5, nj, ns, nV, nY, n8, ol
	_, _ = op, ou
	dq = 0
	j4 = m.G0
	b = j4 - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dq
	j5 = m.G1
	ow = *(*int64)(unsafe.Add(a, uint32(j5)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ow
	if l3 == dq {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct < 0 {
		goto e
	}
	if ct == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL + 36198
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bL + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL + 98896
	kd = m.G10
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, bL+98279, b+256)
	a = m.M
e:
	j3 = m.G1
	Fn7966(m, j3+36171, 1806, j3+1698)
	a = m.M
	bI = 0
j:
	m.G0 = b + 320
	return bI
k:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cs == 0 {
		bI = aA
		goto j
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j1 {
		bI = aA
		goto j
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j2
	if j2 != 0 {
		bI = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bI = aA
	goto j
Q:
	jZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jZ {
		aA = cr
		goto k
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j0
	if j0 != 0 {
		aA = cr
		goto k
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aA = cr
	goto k
R:
	jT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jT {
		goto S
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jU
	if jU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bG == 0 {
		goto C
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jV {
		goto C
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jW
	if jW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	if bH == 0 {
		goto D
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jX {
		goto D
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jY
	if jY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if do == 0 {
		aA = dp
		goto k
	}
	cq = do
	cr = dp
	goto Q
T:
	do = jQ
	dp = 0
	bG = jR
	bH = jS
	goto R
l:
	jP = m.G1
	Fn7966(m, jP+36171, cp, jP+1698)
	a = m.M
	jQ = cm
	jR = cn
	jS = co
	goto T
c:
	jN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jN {
		cm = G
		cn = I
		co = J
		cp = K
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jO
	if jO != 0 {
		cm = G
		cn = I
		co = J
		cp = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cm = G
	cn = I
	co = J
	cp = K
	goto l
g:
	if aY == 0 {
		cm = aX
		cn = aZ
		co = a0
		cp = a1
		goto l
	}
	G = aX
	H = aY
	I = aZ
	J = a0
	K = a1
	goto c
m:
	jL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jL {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		goto g
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jM
	if jM != 0 {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aX = aR
	aY = aS
	aZ = aT
	a0 = aV
	a1 = aW
	goto g
n:
	if bD == 0 {
		aX = bA
		aY = bB
		aZ = bC
		a0 = bE
		a1 = bF
		goto g
	}
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	aW = bF
	goto m
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jJ {
		bA = aK
		bB = aL
		bC = aM
		bD = aN
		bE = aO
		bF = aQ
		goto n
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jK
	if jK != 0 {
		bA = aK
		bB = aL
		bC = aM
		bD = aN
		bE = aO
		bF = aQ
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bA = aK
	bB = aL
	bC = aM
	bD = aN
	bE = aO
	bF = aQ
	goto n
U:
	jI = 0
	aK = jD
	aL = jE
	aM = jF
	aN = jI
	aO = jI
	aP = jG
	aQ = jH
	goto o
f:
	if ay == 0 {
		bA = at
		bB = au
		bC = av
		bD = aw
		bE = ax
		bF = az
		goto n
	}
	aK = at
	aL = au
	aM = av
	aN = aw
	aO = ax
	aP = ay
	aQ = az
	goto o
p:
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jB {
		goto V
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jC
	if jC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	at = ci
	au = cf
	av = cg
	aw = ch
	ax = cl
	ay = ck
	az = cj
	goto f
W:
	jA = 0
	aJ = ju
	cf = jA
	cg = jv
	ch = jA
	ci = jw
	cj = jx
	ck = jy
	cl = jz
	goto p
X:
	ju = jq
	jv = jr
	jw = jp
	jx = js
	jy = 0
	jz = jt
	goto W
Y:
	jp = d
	jq = al
	jr = jo
	js = 1816
	jt = 0
	goto X
Z:
	aJ = jh
	cf = ji
	cg = jj
	ch = 0
	ci = jk
	cj = jl
	ck = jm
	cl = jn
	goto p
a:
	jg = m.G1
	Fn7966(m, jg+36171, i, jg+1698)
	a = m.M
	jQ = h
	jR = j
	jS = k
	goto T
aa:
	if dP != 0 {
		goto by
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[86])))
	ku = m.G5
	U = Fn7955(m, kt)
	a = m.M
	if U != 0 {
		goto bz
	}
	h = d
	i = 1814
	j = ku
	k = 0
	goto a
E:
	dO = m.G1
	Fn7966(m, dO+36171, 1810, dO+1698)
	a = m.M
	cq = d
	cr = 0
	goto Q
F:
	kj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kk = m.G43
	if kj == kk {
		goto bA
	}
	aB = 0
	a3 = L
	dE = b + 316
	dF = -2147483648
bB:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aB
	l = Fn7958(m, a3, dE, dF)
	a = m.M
	if aB == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto ab
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	if l == 0 {
		goto E
	}
	kl = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < dL {
		goto bC
	}
	km = m.G5
	*(*int32)(unsafe.Add(a, uint32(km))) = dL + 1
bC:
	kn = m.G31
	if d == kn {
		goto ac
	}
	ko = m.G30
	if d == ko {
		goto ac
	}
	kp = m.G5
	if d != kp {
		goto bD
	}
ac:
	kq = m.G31
	dP = base.B2i32(d == kq)
	goto aa
bE:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bF
	}
	kg = m.G11
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, dy, kh)
	a = m.M
	if ki == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dz = Fn7969(m, cw)
	a = m.M
	if dz == 0 {
		goto E
	}
	L = dz
	goto F
bG:
	if ak == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
H:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bH:
	du = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[78])))
	cw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[89])))
	kc = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kb, cw, kc)
	a = m.M
	if a2 == 0 {
		goto bE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dv {
		L = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dv + 1
	L = a2
	goto F
O:
	if l2 != 1 {
		goto bx
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ds {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ds + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bK
	d = bK
	goto H
P:
	cv = 0
	j6 = m.G1
	j7 = Fn8112(m, l3, l1+l2<<2, b+312, cv, b+308, l2, ct, j6+36198, cv)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if j7 < cv {
		goto bG
	}
	if l2 != 0 {
		d = ak
		goto H
	}
	if ak != 0 {
		d = ak
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+304))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bJ + 36198
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bJ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bJ + 98896
	j8 = m.G10
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, bJ+98279, b+288)
	a = m.M
	goto e
bw:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dr {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dr + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cu
	goto P
bA:
	cx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dA + 1
bK:
	dB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	aB = cy
	a3 = cx
	dE = b + 312
	dF = 1
	goto bB
bD:
	dM = 0
	dN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	kr = m.G5
	if dM <= dN {
		dP = dN
		goto aa
	}
	h = d
	i = 1813
	j = kr
	k = dM
	goto a
ae:
	h = d
	i = 1817
	j = jf
	k = 0
	goto a
q:
	je = 0
	at = ca
	au = je
	av = cb
	aw = je
	ax = cc
	ay = ce
	az = cd
	goto f
af:
	i8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i8 {
		goto ag
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i9
	if i9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	ja = 1817
	jb = 0
	oq = m.G5
	or = Fn8220(m)
	a = m.M
	if or != 0 {
		ca = d
		cb = oq
		cc = jb
		cd = ja
		ce = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = i7
	jc = m.G1
	if W != 0 {
		goto bM
	}
	jd = 24710
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jc + jd
	os = m.G25
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, jc+49421, b+240)
	a = m.M
	ov = m.G5
	ca = d
	cb = ov
	cc = jb
	cd = ja
	ce = W
	goto q
ah:
	G = g
	H = an
	I = c
	J = 0
	K = 1822
	goto c
I:
	h = g
	i = 1825
	j = c
	k = 0
	goto a
r:
	aR = b5
	aS = 0
	aT = b6
	aU = b7
	aV = b8
	aW = b9
	goto m
ai:
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i1 {
		goto aj
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i2
	if i2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	i3 = 1825
	i4 = 0
	om = Fn8220(m)
	a = m.M
	if om != 0 {
		ca = g
		cb = c
		cc = i4
		cd = i3
		ce = ab
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i0
	i5 = m.G1
	if ab != 0 {
		goto bO
	}
	i6 = 24710
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i5 + i6
	on = m.G25
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, i5+49421, b+192)
	a = m.M
	ca = g
	cb = c
	cc = i4
	cd = i3
	ce = ab
	goto q
b:
	h = Q
	i = R
	j = S
	k = T
	goto a
s:
	aR = f
	aS = b2
	aT = c
	aU = b3
	aV = e
	aW = b4
	goto m
ak:
	b2 = 0
	b3 = ap
	b4 = 1830
	goto s
al:
	Q = f
	R = 1835
	S = iZ
	T = e
	goto b
J:
	Q = v
	R = 1836
	S = n
	T = w
	goto b
d:
	G = af
	H = ag
	I = ah
	J = aj
	K = ai
	goto c
am:
	iV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iV {
		goto an
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iW
	if iW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	oi = Fn8220(m)
	a = m.M
	if oi != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iU
	iX = m.G1
	if ar != 0 {
		goto bR
	}
	iY = 24710
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iX + iY
	oj = m.G25
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, iX+49421, b+80)
	a = m.M
bQ:
	at = v
	au = 0
	av = n
	aw = 0
	ax = w
	ay = ar
	az = 1836
	goto f
ao:
	h = B
	i = 1839
	j = n
	k = u
	goto a
t:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	h = bX
	i = bY
	j = bZ
	k = b0
	goto a
by:
	cE = 0
	kP = m.G5
	al = Fn8133(m, d, cE, cE)
	a = m.M
	if al != 0 {
		goto bT
	}
	h = d
	i = 1816
	j = kP
	k = cE
	goto a
bz:
	kv = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[87])))
	kw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if dR == 0 {
		goto bU
	}
	kx = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, U, dQ)
	a = m.M
	C = kx
bV:
	kz = m.G5
	if C != 0 {
		goto bW
	}
	jD = d
	jE = 0
	jF = kz
	jG = U
	jH = 1814
	goto U
bU:
	ky = m.Env.PyObject_GetAttr(m, U, dQ)
	a = m.M
	C = ky
	goto bV
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	kA = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[90])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dU {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	dV = 0
	V = m.Env.PyObject_VectorcallMethod(m, kC, b+312, int32(-2147483646), dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	kD = m.G5
	if V == 0 {
		G = d
		H = C
		I = kD
		J = dV
		K = 1815
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kE = m.G17
	if dY == kE {
		goto bY
	}
	kF = m.G5
	if V != kF {
		dZ = m.G1
		kG = *(*int32)(unsafe.Add(a, uint32(dY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = dZ + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kG
		kH = m.G10
		kI = *(*int32)(unsafe.Add(a, uint32(kH)))
		kJ = m.Env.PyErr_Format(m, kI, dZ+24481, b)
		a = m.M
		d0 = 0
		kK = m.G5
		at = d
		au = C
		av = kK
		aw = d0
		ax = d0
		ay = V
		az = 1815
		goto f
	}
bY:
	kL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kM = m.G43
	if kL == kM {
		goto bZ
	}
	cB = 0
	a4 = C
	d5 = b + 316
	d6 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = V
	a5 = Fn7958(m, a4, d5, d6)
	a = m.M
	Fn7932(m, cB)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto ar
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	d9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
as:
	eb = 1814
	kN = m.G5
	cC = 0
	if a5 == cC {
		h = d
		i = eb
		j = kN
		k = cC
		goto a
	}
	ec = 0
	Fn8001(m, a5, ec, ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(a5)))
	kO = m.G5
	if 1073741823 < ed {
		h = d
		i = eb
		j = kO
		k = cC
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ee
	ef = 1814
	cD = 0
	eg = m.G5
	if ee == cD {
		bX = d
		bY = ef
		bZ = eg
		b0 = cD
		b1 = a5
		goto t
	}
	h = d
	i = ef
	j = eg
	k = cD
	goto a
bZ:
	cz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < d1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = d1 + 1
b1:
	d2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < d2 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d2 + 1
b2:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	cB = cA
	a4 = cz
	d5 = b + 312
	d6 = 2
	goto b0
bT:
	eh = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[78])))
	cF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[79])))
	kR = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cF, kR)
	a = m.M
	if a6 == 0 {
		goto b3
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ei {
		am = a6
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ei + 1
	am = a6
au:
	el = 0
	em = m.Env.PySequence_Contains(m, am, al)
	a = m.M
	kX = m.G5
	if el <= em {
		goto b4
	}
	jh = al
	ji = am
	jj = kX
	jk = d
	jl = 1816
	jm = 0
	jn = el
	goto Z
b3:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto b5
	}
	kS = m.G11
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.G5
	kV = m.Env.PyErr_GivenExceptionMatches(m, ej, kT)
	a = m.M
	if kV == 0 {
		jo = kU
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	kW = m.G5
	ek = Fn7969(m, cF)
	a = m.M
	if ek == 0 {
		jo = kW
		goto Y
	}
	am = ek
	goto au
b4:
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	ep = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aw:
	kY = m.G5
	if em != 1 {
		g = d
		c = kY
		goto ax
	}
	er = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[78])))
	cG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[84])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cG, k0)
	a = m.M
	if a7 == 0 {
		goto b6
	}
	es = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < es {
		N = a7
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = es + 1
	N = a7
ay:
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k7 = m.G43
	if k6 == k7 {
		goto b7
	}
	a8 = N
	ez = b + 316
	aD = 0
	eA = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aD
	p = Fn7958(m, a8, ez, eA)
	a = m.M
	if aD == 0 {
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	eD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
az:
	eF = 0
	k8 = m.G5
	if p != 0 {
		goto b9
	}
	h = d
	i = 1817
	j = k8
	k = eF
	goto a
h:
	h0 = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[78])))
	dh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[92])))
	nJ = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, nI, dh, nJ)
	a = m.M
	if bu == 0 {
		goto ca
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h1 {
		P = bu
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = h1 + 1
	P = bu
aA:
	nN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nO = m.G43
	if nN == nO {
		goto cb
	}
	bv = P
	h8 = b + 316
	aI = 0
	h9 = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aI
	o = Fn7958(m, bv, h8, h9)
	a = m.M
	if aI == 0 {
		goto L
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ia {
		goto L
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ib
	if ib != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	ic = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ic {
		goto aB
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = id
	if id != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	if o == 0 {
		goto J
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nP = m.G21
	if ie == nP {
		goto cd
	}
	nQ = m.G20
	if ie != nQ {
		goto ce
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ig != 2 {
		bw = ig
		goto aC
	}
	ih = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ii {
		ij = ih
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ii + 1
	nR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ij = nR
cf:
	dk = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ik <= 1073741823 {
		dm = dk
		ir = ik
		is = bS
		goto aD
	}
	bx = dk
	by = bS
aE:
	it = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < it {
		B = bx
		u = by
		goto u
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iu
	if iu == 0 {
		iA = bx
		iB = o
		iC = by
		goto aF
	}
	B = bx
	u = by
u:
	if w == 0 {
		goto M
	}
	iD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iD {
		goto M
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iE
	if iE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	iF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iF {
		goto aG
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iG
	if iG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	n2 = m.G5
	if n == n2 {
		goto v
	}
	as = m.Env.PyList_New(m, int32(1))
	a = m.M
	if as != 0 {
		goto cg
	}
	h = B
	i = 1838
	j = n
	k = u
	goto a
aH:
	if g2 != 0 {
		goto ch
	}
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[86])))
	ac = Fn7955(m, mS)
	a = m.M
	if ac != 0 {
		goto ci
	}
	Q = f
	R = 1827
	S = c
	T = e
	goto b
cj:
	gZ = fy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gZ
	g0 = 1819
	g1 = 0
	if gZ != 0 {
		h = r
		i = g0
		j = x
		k = g1
		goto a
	}
	bX = r
	bY = g0
	bZ = x
	b0 = g1
	b1 = be
	goto t
ck:
	fz = 0
	lP = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[93])))
	if s == fA {
		bh = fz
		goto w
	}
	lQ = m.G5
	if s != lQ {
		goto cl
	}
	bh = 1
w:
	fI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fI {
		goto aI
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ
	if fJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	if bh != 0 {
		goto cm
	}
	v = g
	n = c
	w = 0
	goto h
cn:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[86])))
	X = Fn7955(m, lz)
	a = m.M
	if X != 0 {
		goto co
	}
	cU = 1819
	cV = eF
aJ:
	h = r
	i = cU
	j = x
	k = cV
	goto a
ax:
	cO = 0
	s = Fn8133(m, g, cO, cO)
	a = m.M
	if s != 0 {
		goto ck
	}
	h = g
	i = 1821
	j = c
	k = cO
	goto a
b6:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cp
	}
	k1 = m.G11
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.G5
	k4 = m.Env.PyErr_GivenExceptionMatches(m, et, k2)
	a = m.M
	if k4 == 0 {
		jf = k3
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	k5 = m.G5
	eu = Fn7969(m, cG)
	a = m.M
	if eu == 0 {
		jf = k5
		goto ae
	}
	N = eu
	goto ay
b7:
	cH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ev {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ev + 1
cq:
	ew = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ew {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ew + 1
cr:
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto aK
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	a8 = cH
	ez = b + 312
	aD = cI
	eA = 2
	goto b8
b9:
	eG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k9 = m.G21
	if eG == k9 {
		goto cs
	}
	la = m.G20
	if eG != la {
		goto ct
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eH != 2 {
		a9 = eH
		goto aL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eJ {
		eK = eI
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eJ + 1
	lb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eK = lb
cu:
	cJ = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if eL <= 1073741823 {
		cM = cJ
		eS = eL
		eT = bM
		goto aM
	}
	ba = cJ
	bb = bM
aN:
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eU {
		r = ba
		x = bb
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eV
	if eV == 0 {
		e2 = ba
		e3 = p
		e4 = bb
		goto aO
	}
	r = ba
	x = bb
x:
	lr = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < e5 {
		goto aP
	}
	ls = m.G5
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = e6
	if e6 != 0 {
		goto aP
	}
	lt = m.G5
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
aP:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e7 {
		goto aQ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e8
	if e8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	lu = m.G31
	if r == lu {
		goto aR
	}
	lv = m.G30
	if r == lv {
		goto aR
	}
	lw = m.G5
	if r != lw {
		goto cv
	}
aR:
	lx = m.G31
	fa = base.B2i32(r == lx)
cw:
	if fa == 0 {
		goto cn
	}
	g = r
	c = x
	goto ax
aO:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	r = e2
	x = e4
	goto x
cx:
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto aS
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	ln = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ln)+112))
	W = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if W != 0 {
		goto cy
	}
	i7 = 0
	goto af
aT:
	G = d
	H = p
	I = eW
	J = 0
	K = 1817
	goto c
ct:
	lm = m.G5
	y = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if y != 0 {
		goto cx
	}
	eW = lm
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eS + 1
	ba = cM
	bb = eT
	goto aN
cz:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eQ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eQ + 1
cA:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741824 <= eR {
		ba = cL
		bb = bN
		goto aN
	}
	cM = cL
	eS = eR
	eT = bN
	goto aM
aL:
	if a9 < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	lc = m.G1
	ld = m.G25
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, lc+98363, b+208)
	a = m.M
	lg = m.G5
	eW = lg
	goto aT
cs:
	eM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eM == 2 {
		goto cz
	}
	a9 = eM
	goto aL
cB:
	cK = 0
	lh = m.G5
	eN = 1817
	if a9 < cK {
		G = d
		H = p
		I = lh
		J = cK
		K = eN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a9
	eO = m.G1
	if a9 == 1 {
		goto cC
	}
	eP = 24710
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eO + eP
	li = m.G25
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, eO+49421, b+224)
	a = m.M
	ll = m.G5
	G = d
	H = p
	I = ll
	J = cK
	K = eN
	goto c
cC:
	eP = 98896
	goto cD
cy:
	bc = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bc == 0 {
		i7 = 1
		goto af
	}
	eZ = 0
	lo = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	lp = Fn8223(m, lo, 2)
	a = m.M
	lq = m.G5
	if !(eZ <= lp) {
		aJ = bc
		cf = 0
		cg = lq
		ch = y
		ci = d
		cj = 1817
		ck = W
		cl = eZ
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		r = bc
		x = W
		goto x
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		r = bc
		x = W
		goto x
	}
	e2 = bc
	e3 = y
	e4 = W
	goto aO
cv:
	e9 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= e9 {
		fa = e9
		goto cw
	}
	h = r
	i = 1818
	j = x
	k = 0
	goto a
co:
	lA = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[87])))
	lB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fc == 0 {
		goto cE
	}
	lC = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, X, fb)
	a = m.M
	D = lC
cF:
	if D != 0 {
		goto cG
	}
	cP = 0
	aK = r
	aL = cP
	aM = x
	aN = cP
	aO = cP
	aP = X
	aQ = 1819
	goto o
cE:
	lD = m.Env.PyObject_GetAttr(m, X, fb)
	a = m.M
	D = lD
	goto cF
cG:
	fd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fd {
		goto aU
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fe
	if fe != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	lE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[90])))
	ff = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ff {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ff + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = x
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aE
	fg = 0
	Y = m.Env.PyObject_VectorcallMethod(m, lG, b+312, int32(-2147483646), fg)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fh {
		goto aV
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fi
	if fi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	if Y == 0 {
		b5 = r
		b6 = x
		b7 = D
		b8 = fg
		b9 = 1820
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lH = m.G17
	if fj == lH {
		goto cI
	}
	lI = m.G5
	if Y != lI {
		fk = m.G1
		lJ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = lJ
		lK = m.G10
		lL = *(*int32)(unsafe.Add(a, uint32(lK)))
		lM = m.Env.PyErr_Format(m, lL, fk+24481, b+16)
		a = m.M
		fl = 0
		at = r
		au = fl
		av = x
		aw = D
		ax = fl
		ay = Y
		az = 1820
		goto f
	}
cI:
	lN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lO = m.G43
	if lN == lO {
		goto cJ
	}
	fq = b + 316
	cS = 0
	fr = -2147483647
	bd = D
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Y
	be = Fn7958(m, bd, fq, fr)
	a = m.M
	Fn7932(m, cS)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto aW
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fu {
		goto aX
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fv
	if fv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	fw = 1819
	cT = 0
	if be == cT {
		cU = fw
		cV = cT
		goto aJ
	}
	fx = 0
	Fn8001(m, be, fx, fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	if fy <= 1073741823 {
		goto cj
	}
	cU = fw
	cV = cT
	goto aJ
cJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fm + 1
cL:
	fn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fn {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fn + 1
cM:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto aY
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aY:
	fq = b + 312
	cS = cR
	fr = 2
	bd = cQ
	goto cK
cl:
	lR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lS = m.G17
	if lR != lS {
		goto cN
	}
	lT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lT != 1 {
		goto cO
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cW = bf & 32
	fB = int32(uint32(bf)>>2) & 7
	if fB == 1 {
		goto cP
	}
	if fB != 2 {
		goto cQ
	}
	if cW == 0 {
		goto cR
	}
	if bf&64 != 0 {
		goto cS
	}
	fC = 28
cT:
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(s+fC))))
	bg = lU
y:
	if bg == 60 {
		bh = fz
		goto w
	}
cO:
	bh = 1
	goto w
cN:
	fG = 0
	l6 = m.Env.PyObject_RichCompare(m, s, fA, int32(3))
	a = m.M
	fH = Fn8148(m, l6)
	a = m.M
	if fH < fG {
		aX = g
		aY = s
		aZ = c
		a0 = fG
		a1 = 1821
		goto g
	}
	bh = fH
	goto w
cQ:
	if cW == 0 {
		goto cU
	}
	if bf&64 != 0 {
		goto cV
	}
	fE = 28
cW:
	fF = s + fE
cX:
	l5 = *(*int32)(unsafe.Add(a, uint32(fF)))
	bg = l5
	goto y
cR:
	lY = *(*int32)(unsafe.Add(a, uint32(s)+28))
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(lY))))
	bg = lZ
	goto y
cP:
	if cW == 0 {
		goto cY
	}
	if bf&64 != 0 {
		goto cZ
	}
	fD = 28
c0:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(s+fD))))
	bg = lV
	goto y
cS:
	fC = 20
	goto cT
cY:
	lW = *(*int32)(unsafe.Add(a, uint32(s)+28))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	bg = lX
	goto y
cZ:
	fD = 20
	goto c0
cU:
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fF = l4
	goto cX
cV:
	fE = 20
	goto cW
cm:
	cX = 0
	an = Fn8133(m, g, cX, cX)
	a = m.M
	if an == 0 {
		h = g
		i = 1822
		j = c
		k = cX
		goto a
	}
	fK = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[78])))
	cY = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[94])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, l7, cY, l8)
	a = m.M
	if bi == 0 {
		goto c1
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fL {
		ao = bi
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fL + 1
	ao = bi
aZ:
	fO = 0
	fP = m.Env.PySequence_Contains(m, ao, an)
	a = m.M
	if fO <= fP {
		goto c2
	}
	aR = g
	aS = an
	aT = c
	aU = ao
	aV = fO
	aW = 1822
	goto m
c1:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto c3
	}
	l9 = m.G11
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, fM, ma)
	a = m.M
	if mb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fN = Fn7969(m, cY)
	a = m.M
	if fN == 0 {
		goto ah
	}
	ao = fN
	goto aZ
c2:
	fQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fQ {
		goto a0
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fR
	if fR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	if fP != 1 {
		goto c4
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[86])))
	Z = Fn7955(m, md)
	a = m.M
	if Z != 0 {
		goto c5
	}
	h = g
	i = 1823
	j = c
	k = 0
	goto a
c4:
	gj = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[78])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[95])))
	mu = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mt, c5, mu)
	a = m.M
	if bl == 0 {
		goto c6
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gk {
		O = bl
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gk + 1
	O = bl
a2:
	my = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mz = m.G43
	if my == mz {
		goto c7
	}
	aG = 0
	bm = O
	gs = b + 316
	gt = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aG
	q = Fn7958(m, bm, gs, gt)
	a = m.M
	if aG == 0 {
		goto N
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gu {
		goto N
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gv
	if gv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gw {
		goto a3
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gx
	if gx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a3:
	if q == 0 {
		goto I
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mA = m.G21
	if gy == mA {
		goto c9
	}
	mB = m.G20
	if gy != mB {
		goto da
	}
	gz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gz != 2 {
		bn = gz
		goto a4
	}
	gA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gB {
		gC = gA
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gB + 1
	mC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gC = mC
db:
	c8 = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if gD <= 1073741823 {
		db = c8
		gK = gD
		gL = bO
		goto a5
	}
	bo = c8
	bp = bO
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gM {
		f = bo
		e = bp
		goto z
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gN
	if gN == 0 {
		gT = bo
		gU = q
		gV = bp
		goto a7
	}
	f = bo
	e = bp
z:
	gW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a8:
	mN = m.G31
	if f == mN {
		goto a9
	}
	mO = m.G30
	if f == mO {
		goto a9
	}
	mP = m.G5
	if f != mP {
		goto dc
	}
a9:
	mQ = m.G31
	g2 = base.B2i32(f == mQ)
	goto aH
c5:
	me = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[87])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if fV == 0 {
		goto dd
	}
	mg = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Z, fU)
	a = m.M
	E = mg
de:
	if E != 0 {
		goto df
	}
	jD = g
	jE = 0
	jF = c
	jG = Z
	jH = 1823
	goto U
dd:
	mh = m.Env.PyObject_GetAttr(m, Z, fU)
	a = m.M
	E = mh
	goto de
df:
	fW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fW {
		goto ba
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fX
	if fX != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	mi = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[90])))
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fY + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aF
	cZ = 0
	aa = m.Env.PyObject_VectorcallMethod(m, mk, b+312, int32(-2147483646), cZ)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fZ {
		goto bb
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f0
	if f0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bb:
	f1 = 1824
	if aa == 0 {
		jp = g
		jq = E
		jr = c
		js = f1
		jt = cZ
		goto X
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ml = m.G17
	if f2 == ml {
		goto dh
	}
	mm = m.G5
	if aa != mm {
		f3 = m.G1
		mn = *(*int32)(unsafe.Add(a, uint32(f2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f3 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
		mo = m.G10
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, f3+24481, b+96)
		a = m.M
		ju = E
		jv = c
		jw = g
		jx = f1
		jy = aa
		jz = cZ
		goto W
	}
dh:
	mr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ms = m.G43
	if mr == ms {
		goto di
	}
	bj = E
	c2 = 0
	f8 = b + 316
	f9 = -2147483647
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aa
	bk = Fn7958(m, bj, f8, f9)
	a = m.M
	Fn7932(m, c2)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ga {
		goto bc
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gb
	if gb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	gc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gc {
		goto bd
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gd
	if gd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bd:
	ge = 1823
	c3 = 0
	if bk == c3 {
		h = g
		i = ge
		j = c
		k = c3
		goto a
	}
	gf = 0
	Fn8001(m, bk, gf, gf)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gg {
		h = g
		i = ge
		j = c
		k = c3
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gh
	gi = 1823
	c4 = 0
	if gh == c4 {
		bX = g
		bY = gi
		bZ = c
		b0 = c4
		b1 = bk
		goto t
	}
	h = g
	i = gi
	j = c
	k = c4
	goto a
di:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f4 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = f4 + 1
dk:
	f5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f5 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f5 + 1
dl:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f6 {
		goto be
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f7
	if f7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	bj = c0
	c2 = c1
	f8 = b + 312
	f9 = 2
	goto dj
c6:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto dm
	}
	mv = m.G11
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, gl, mw)
	a = m.M
	if mx == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gm = Fn7969(m, c5)
	a = m.M
	if gm == 0 {
		goto I
	}
	O = gm
	goto a2
c7:
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gn {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gn + 1
dn:
	gp = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gp {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gp + 1
do:
	gq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gq {
		goto bf
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bf:
	aG = c7
	bm = c6
	gs = b + 312
	gt = 2
	goto c8
a7:
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	f = gT
	e = gV
	goto z
dp:
	gO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gO {
		goto bg
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gP
	if gP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	mK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(mK)+112))
	ab = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ab != 0 {
		goto dq
	}
	i0 = 0
	goto ai
bh:
	b5 = g
	b6 = c
	b7 = q
	b8 = 0
	b9 = 1825
	goto r
da:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z != 0 {
		goto dp
	}
	goto bh
a5:
	*(*int32)(unsafe.Add(a, uint32(db))) = gK + 1
	bo = db
	bp = gL
	goto a6
dr:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gI {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gI + 1
ds:
	da = *(*int32)(unsafe.Add(a, uint32(q)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741824 <= gJ {
		bo = da
		bp = bP
		goto a6
	}
	db = da
	gK = gJ
	gL = bP
	goto a5
a4:
	if bn < 3 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	mD = m.G1
	mE = m.G25
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_Format(m, mF, mD+98363, b+160)
	a = m.M
	goto bh
c9:
	gE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gE == 2 {
		goto dr
	}
	bn = gE
	goto a4
dt:
	c9 = 0
	gF = 1825
	if bn < c9 {
		b5 = g
		b6 = c
		b7 = q
		b8 = c9
		b9 = gF
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bn
	gG = m.G1
	if bn == 1 {
		goto du
	}
	gH = 24710
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gG + gH
	mH = m.G25
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gG+49421, b+176)
	a = m.M
	b5 = g
	b6 = c
	b7 = q
	b8 = c9
	b9 = gF
	goto r
du:
	gH = 98896
	goto dv
dq:
	bq = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bq == 0 {
		i0 = 1
		goto ai
	}
	gQ = 0
	mL = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	mM = Fn8223(m, mL, 2)
	a = m.M
	if !(gQ <= mM) {
		jh = bq
		ji = z
		jj = c
		jk = g
		jl = 1825
		jm = ab
		jn = gQ
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		f = bq
		e = ab
		goto z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		f = bq
		e = ab
		goto z
	}
	gT = bq
	gU = z
	gV = ab
	goto a7
dc:
	gY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gY {
		g2 = gY
		goto aH
	}
	Q = f
	R = 1826
	S = c
	T = e
	goto b
ch:
	m8 = m.G5
	if c == m8 {
		goto A
	}
	hs = 0
	ap = Fn8133(m, e, hs, hs)
	a = m.M
	if ap != 0 {
		goto dw
	}
	Q = f
	R = 1830
	S = c
	T = e
	goto b
ci:
	mT = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[87])))
	mU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if g4 == 0 {
		goto dx
	}
	mV = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, ac, g3)
	a = m.M
	F = mV
dy:
	if F != 0 {
		goto dz
	}
	g5 = 0
	aK = f
	aL = g5
	aM = c
	aN = g5
	aO = e
	aP = ac
	aQ = 1827
	goto o
dx:
	mW = m.Env.PyObject_GetAttr(m, ac, g3)
	a = m.M
	F = mW
	goto dy
dz:
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto bi
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	mX = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[90])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g8 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = g8 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
	ad = m.Env.PyObject_VectorcallMethod(m, mZ, b+312, int32(-2147483646), int32(0))
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bj:
	if ad == 0 {
		af = f
		ag = F
		ah = c
		ai = 1828
		aj = e
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m0 = m.G17
	if hb == m0 {
		goto dB
	}
	m1 = m.G5
	if ad != m1 {
		hc = m.G1
		m2 = *(*int32)(unsafe.Add(a, uint32(hb)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = hc + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = m2
		m3 = m.G10
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, hc+24481, b+112)
		a = m.M
		at = f
		au = F
		av = c
		aw = 0
		ax = e
		ay = ad
		az = 1828
		goto f
	}
dB:
	m6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m7 = m.G43
	if m6 == m7 {
		goto dC
	}
	df = 0
	br = F
	hh = b + 316
	hi = -2147483647
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ad
	bs = Fn7958(m, br, hh, hi)
	a = m.M
	Fn7932(m, df)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hj {
		goto bk
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hk
	if hk != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bk:
	hl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hl {
		goto bl
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hm
	if hm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bl:
	hn = 1827
	if bs == 0 {
		Q = f
		R = hn
		S = c
		T = e
		goto b
	}
	ho = 0
	Fn8001(m, bs, ho, ho)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hp {
		Q = f
		R = hn
		S = c
		T = e
		goto b
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hq
	hr = 1827
	if hq == 0 {
		bX = f
		bY = hr
		bZ = c
		b0 = e
		b1 = bs
		goto t
	}
	h = f
	i = hr
	j = c
	k = e
	goto a
dC:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hd {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hd + 1
dE:
	he = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < he {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = he + 1
dF:
	hf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hf {
		goto bm
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hg
	if hg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	df = de
	br = dd
	hh = b + 312
	hi = 2
	goto dD
A:
	ny = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nz = m.G20
	if ny != nz {
		goto dG
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hU <= bQ {
		goto bn
	}
	if bQ <= hU>>1 {
		goto bn
	}
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hV + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bQ + 1
	nA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(nA+bQ<<2))) = e
dI:
	nH = m.G5
	v = f
	n = nH
	w = e
	goto h
dw:
	ht = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[78])))
	dg = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[96])))
	na = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, m9, dg, na)
	a = m.M
	if bt == 0 {
		goto dJ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hu {
		aq = bt
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hu + 1
	aq = bt
bo:
	hx = m.Env.PyObject_IsInstance(m, ap, aq)
	a = m.M
	if hx != -1 {
		goto dK
	}
	b2 = aq
	b3 = ap
	b4 = 1830
	goto s
dJ:
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto dL
	}
	nb = m.G11
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, hv, nc)
	a = m.M
	if nd == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	hw = Fn7969(m, dg)
	a = m.M
	if hw == 0 {
		goto ak
	}
	aq = hw
	goto bo
dK:
	hy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hy {
		goto bp
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hz
	if hz != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bp:
	hA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hA {
		goto bq
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hB
	if hB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if hx == 0 {
		goto dM
	}
	if t != 0 {
		goto dN
	}
	Q = f
	R = 1831
	S = c
	T = e
	goto b
i:
	nw = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < hR {
		goto dO
	}
	nx = m.G5
	*(*int32)(unsafe.Add(a, uint32(nx))) = hR + 1
dO:
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hS {
		goto A
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hT
	if hT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto A
br:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto i
dM:
	if t != 0 {
		goto dP
	}
	Q = f
	R = 1833
	S = c
	T = e
	goto b
dN:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hC {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hC + 1
dQ:
	ne = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(ne))) = c
	hD = 0
	ae = Fn8133(m, e, hD, hD)
	a = m.M
	if ae == 0 {
		af = f
		ag = t
		ah = c
		ai = 1831
		aj = e
		goto d
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+56))
	if hF == 0 {
		goto dR
	}
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	if hG != 0 {
		goto dS
	}
dR:
	nf = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nf
	ng = m.G1
	nh = m.G10
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ng+11081, b+144)
	a = m.M
	b2 = t
	b3 = ae
	b4 = 1831
	goto s
dS:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[97])))
	nm = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, ae, nl, t)
	a = m.M
	if !(0 <= nm) {
		b2 = t
		b3 = ae
		b4 = 1831
		goto s
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hH {
		goto bs
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hI
	if hI != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bs:
	hJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hJ {
		goto i
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hK
	if hK == 0 {
		goto br
	}
	goto i
dP:
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hL {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hL + 1
dT:
	nn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(nn))) = c
	hM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+56))
	if hN == 0 {
		goto dU
	}
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	if hO != 0 {
		goto dV
	}
dU:
	no = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = no
	np = m.G1
	nq = m.G10
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+11081, b+128)
	a = m.M
	af = f
	ag = t
	ah = c
	ai = 1833
	aj = e
	goto d
dV:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[97])))
	nv = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, e, nu, t)
	a = m.M
	if !(0 <= nv) {
		af = f
		ag = t
		ah = c
		ai = 1833
		aj = e
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hP {
		goto i
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hQ
	if hQ != 0 {
		goto i
	}
	goto br
dG:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	hX = 0
	bR = m.Env.PyObject_VectorcallMethod(m, nD, b+312, int32(-2147483646), hX)
	a = m.M
	nE = m.G5
	if bR == hX {
		iZ = nE
		goto al
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bR)))
	nF = m.G5
	if 1073741823 < hY {
		v = f
		n = nF
		w = e
		goto h
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hZ
	nG = m.G5
	if hZ != 0 {
		v = f
		n = nG
		w = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto dI
bn:
	nB = m.Env.PyList_Append(m, l, e)
	a = m.M
	hW = m.G5
	if 0 <= nB {
		v = f
		n = hW
		w = e
		goto h
	}
	iZ = hW
	goto al
ca:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto dW
	}
	nK = m.G11
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, h2, nL)
	a = m.M
	if nM == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	h3 = Fn7969(m, dh)
	a = m.M
	if h3 == 0 {
		goto J
	}
	P = h3
	goto aA
cb:
	di = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h4 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = h4 + 1
dX:
	h5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h5 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h5 + 1
dY:
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto bt
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	bv = di
	h8 = b + 312
	aI = dj
	h9 = 2
	goto cc
aF:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	B = iA
	u = iC
	goto u
ce:
	A = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if A != 0 {
		goto dZ
	}
	af = v
	ag = o
	ah = n
	ai = 1836
	aj = w
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(dm))) = ir + 1
	bx = dm
	by = is
	goto aE
d0:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ip {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ip + 1
d1:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= iq {
		bx = dl
		by = bT
		goto aE
	}
	dm = dl
	ir = iq
	is = bT
	goto aD
aC:
	if bw < 3 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	nS = m.G1
	nT = m.G25
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+98363, b+48)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = 1836
	aj = w
	goto d
cd:
	il = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if il == 2 {
		goto d0
	}
	bw = il
	goto aC
d2:
	im = 1836
	if bw < 0 {
		af = v
		ag = o
		ah = n
		ai = im
		aj = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	in = m.G1
	if bw == 1 {
		goto d3
	}
	io = 24710
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = in + io
	nW = m.G25
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, in+49421, b+64)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = im
	aj = w
	goto d
d3:
	io = 98896
	goto d4
dZ:
	iv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iv {
		goto bu
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iw
	if iw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bu:
	nZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	ar = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ar == 0 {
		iU = 0
		goto am
	}
	bz = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bz == 0 {
		iU = 1
		goto am
	}
	ix = 0
	n0 = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	n1 = Fn8223(m, n0, 2)
	a = m.M
	if !(ix <= n1) {
		aJ = A
		cf = ix
		cg = n
		ch = bz
		ci = v
		cj = 1836
		ck = ar
		cl = w
		goto p
	}
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		B = bz
		u = ar
		goto u
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		B = bz
		u = ar
		goto u
	}
	iA = bz
	iB = A
	iC = ar
	goto aF
v:
	oc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	od = m.G20
	if oc != od {
		goto d5
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iN <= bU {
		goto bv
	}
	if bU <= iN>>1 {
		goto bv
	}
	iO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iO {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iO + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bU + 1
	oe = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(oe+bU<<2))) = u
B:
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bW != 0 {
		goto d7
	}
	h = B
	i = 1840
	j = n
	k = u
	goto a
cg:
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iH + 1
d8:
	n3 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n
	iI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iJ == 0 {
		goto d9
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	if iK != 0 {
		goto ea
	}
d9:
	n4 = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n4
	n5 = m.G1
	n6 = m.G10
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, n5+11081, b+32)
	a = m.M
eb:
	G = B
	H = as
	I = n
	J = u
	K = 1838
	goto c
ec:
	iL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iL {
		goto v
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iM
	if iM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto v
ea:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[97])))
	ob = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, u, oa, as)
	a = m.M
	if 0 <= ob {
		goto ec
	}
	goto eb
d5:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	iP = 0
	bV = m.Env.PyObject_VectorcallMethod(m, oh, b+312, int32(-2147483646), iP)
	a = m.M
	if bV == iP {
		goto ao
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iQ {
		goto B
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iR
	if iR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto B
bv:
	of = m.Env.PyList_Append(m, l, u)
	a = m.M
	if 0 <= of {
		goto B
	}
	goto ao
d7:
	iS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iS {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = iS + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = l
	iT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iT {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iT + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = B
	do = B
	dp = bW
	bG = n
	bH = u
	goto R
bR:
	iY = 98896
	goto bS
bO:
	i6 = 98896
	goto bP
bM:
	jd = 98896
	goto bN
}
func Fn9237(m *base.Module) int32 {
	a := m.M
	var ax, b, K, c, B, ay, az, aA, aB, aC, L, r, aD, aE, aF, aG int32
	var aH, aI, N, s, aJ, aK, aL, aM, aN, aO, O, d, aP, aQ, aR, aS int32
	var aT, aU, P, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, Q, h, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, R, i, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, S int32
	var j, bz, bA, bB, bC, bD, bE, bF, bG, bH, T, t, bI, bJ, bK, bL int32
	var bM, bN, U, k, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, V, u int32
	var bY, bZ, b0, b1, b2, b3, W, e, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, X, n, cn, co, cp int32
	var cq, cr, cs, ct, cu, Y, o, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var Z, v, cE, cF, cG, cH, cI, cJ, aa, C, cK, cL, cM, cN, cO, ab int32
	var w, cP, cQ, cR, cS, cT, cU, ac, D, cV, cW, cX, cY, cZ, ad, f int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, ae, l, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, af, g, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, ag, x, dy, dz, dA, dB, dC, dD, ah, p int32
	var dE, dF, dG, dH, dI, dJ, dK, ai, q, dL, dM, dN, dO, dP, dQ, dR int32
	var aj, E, dS, dT, dU, dV, dW, ak, y, dX, al, dY, dZ, d0, d1, am int32
	var z, d2, an, d3, d4, d5, d6, ao, A, d7, d8, d9, ea, eb, ec, ap int32
	var F, ed, ee, ef, eg, eh, aq, G, ei, ej, ek, el, em, ar, as, at int32
	var I, au, J, av, aw, H int32
	var en, eo, ep int64
	ax = m.G0
	b = ax - 224
	m.G0 = b
	K = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		H = K
		goto b
	}
	B = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100])))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	L = Fn9255(m, b+124, b+128, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	N = Fn9255(m, b+120, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	O = Fn9255(m, b+116, b+128, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	Q = Fn9255(m, b+112, b+128, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))) = Q
	if Q == 0 {
		goto a
	}
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	R = Fn9255(m, b+108, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))) = R
	if R == 0 {
		goto a
	}
	i = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	S = Fn9255(m, b+104, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	en = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = en
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	eo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	T = Fn9255(m, b+100, b+128, bG, bF, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[163])))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	U = Fn9255(m, b+96, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[165]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	V = Fn9255(m, b+92, b+128, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171]))) = V
	if V == 0 {
		goto a
	}
	u = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	W = Fn9255(m, b+88, b+128, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[175]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	X = Fn9255(m, b+84, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	ep = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ep
	cp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	Y = Fn9255(m, b+80, b+128, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	Z = Fn9255(m, b+76, b+128, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[100])))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	aa = Fn9255(m, b+72, b+128, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[100])))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158])))
	cO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	ab = Fn9255(m, b+68, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = ab
	if ab == 0 {
		goto a
	}
	w = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207])))
	ac = Fn9255(m, b+64, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[208]))) = ac
	if ac == 0 {
		goto a
	}
	D = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[100])))
	cY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[210])))
	cZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[211])))
	ad = Fn9255(m, b+60, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[212]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	ae = Fn9255(m, b+56, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219]))) = ae
	if ae == 0 {
		goto a
	}
	l = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222])))
	af = Fn9255(m, b+52, b+128, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[223]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx
	ag = Fn9255(m, b+48, b+128, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231]))) = ag
	if ag == 0 {
		goto a
	}
	x = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149])))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[234])))
	ah = Fn9255(m, b+44, b+128, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[235]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	ai = Fn9255(m, b+40, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[239]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	aj = Fn9255(m, b+36, b+128, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
	dV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[246])))
	dW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[247])))
	ak = Fn9255(m, b+32, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[248]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250])))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[251])))
	am = Fn9255(m, b+28, b+128, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[252]))) = am
	if am == 0 {
		goto a
	}
	z = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d2
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[254])))
	ao = Fn9255(m, b+24, b+128, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[258])))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[259])))
	ap = Fn9255(m, b+20, b+128, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[260]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	eg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[262])))
	eh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	aq = Fn9255(m, b+16, b+128, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[264]))) = aq
	if aq == 0 {
		goto a
	}
	G = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
	el = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[266])))
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[267])))
	ar = Fn9255(m, b+12, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[268]))) = ar
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		H = 0
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	I = 0
	if at == I {
		aw = I
		goto c
	}
	H = I
b:
	m.G0 = b + 224
	return H
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = aw
	goto b
a:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		H = K
		goto b
	}
	J = -1
	av = au + J
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		H = J
		goto b
	}
	aw = J
	goto c
}
