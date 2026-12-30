//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p33"
	"unsafe"
)

func Fn645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6 + 82625
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c6 + 30144
	mR = m.G10
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, c6+122397, b+96)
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
	Fn388(m, mN+82606, 1428, mN+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ + 82625
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dZ + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ + 30144
	qj = m.G10
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, dZ+122397, b+128)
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
	Fn388(m, fX+82606, 1434, fX+2351)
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
	mV = Fn524(m, l3, fL, b+176, ea, b+160, l2, c5, mU+82625, ea)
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
	mQ = Fn524(m, l3, fL, b+176, d6, b+160, l2, c5, mP+82625, d6)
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
	Fn388(m, l8+82606, dU, l8+2351)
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
	Fn388(m, mg+82606, aR, mg+2351)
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
	g = Fn642(m, O, al)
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
	p8 = Fn553(m)
	a = m.M
	if p8 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kU
	kX = m.G1
	if av != 0 {
		goto b9
	}
	kY = 30144
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kX + kY
	p9 = m.G25
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_Format(m, qa, kX+59132, b+80)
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
	p4 = Fn553(m)
	a = m.M
	if p4 != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kP
	kS = m.G1
	if aw != 0 {
		goto cc
	}
	kT = 30144
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kS + kT
	p5 = m.G25
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, kS+59132, b+32)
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
	p = Fn399(m, bI, jC, jD)
	a = m.M
	Fn368(m, eR)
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
	f = Fn394(m, am, a1, gD)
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
	gk = Fn573(m, s, t)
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
	ar = Fn572(m, v, bb, 1)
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
	gU = Fn558(m, f, nG)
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
	da = Fn399(m, by, g3, g4)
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
	gY = Fn410(m, en)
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
	ho = Fn646(m, f, ao)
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
	d = Fn399(m, bA, hz, hA)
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
	hu = Fn410(m, et)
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
	e = Fn399(m, bC, hO, hP)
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
	hJ = Fn410(m, ew)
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
	h0 = Fn574(m, R, ap)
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
	ba = Fn394(m, S, aq, ic)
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
	bc = Fn394(m, T, as, iI)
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
	at = Fn572(m, w, bd, 1)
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
	L = Fn382(m, pj)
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
	pb = m.Env.PyErr_Format(m, pa, o8+122481, b+48)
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
	jh = 30144
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jg + jh
	pc = m.G25
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_Format(m, pd, jg+59132, b+64)
	a = m.M
	dn = n
	do = jf
	dp = eD
	goto o
dV:
	jh = 122975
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
	ph = Fn556(m, pg)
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
	pw = m.Env.PyErr_Format(m, pv, pt+122481, b)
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
	jS = 30144
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jR + jS
	px = m.G25
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_Format(m, py, jR+59132, b+16)
	a = m.M
	e7 = jQ
	e8 = eU
	goto P
ec:
	jS = 122975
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
	pC = Fn556(m, pB)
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
	W = Fn382(m, pP)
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
	ax = Fn399(m, bO, ki, kj)
	a = m.M
	Fn368(m, e0)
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
	F = Fn382(m, pV)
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
	e5 = Fn399(m, bP, ky, kx)
	a = m.M
	Fn368(m, e4)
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
	kT = 122975
	goto cd
b9:
	kY = 122975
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
	lM = Fn410(m, fl)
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
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 66289
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 30144
	jF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bD
	}
	dc = aO + 6181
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
	jI = m.Env.PyErr_Format(m, jH, aO+122397, b)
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
	Fn388(m, jp+66270, 2600, jp+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4 + 66289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4 + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4 + 30144
	m8 = m.G10
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, b4+122397, b+32)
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
	Fn388(m, iY+66270, p, iY+2351)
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
	ju = Fn524(m, l3, l1+l2<<2, b+64, cf, b+96, l2, ca, jt+66289, cf)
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
	dc = aO + 7131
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
	dk = Fn410(m, cn)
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
	dO = Fn399(m, aR, dL, dM)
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
	dG = Fn410(m, cq)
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
	U = Fn382(m, k0)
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
	e6 = Fn399(m, aS, e4, e5)
	a = m.M
	Fn368(m, cz)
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
	aT = Fn382(m, k4)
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
	ft = Fn646(m, V, J)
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
	aU = Fn382(m, li)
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
	fx = Fn646(m, J, ab)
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
	F = Fn382(m, lq)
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
	G = Fn399(m, aV, f1, f2)
	a = m.M
	Fn368(m, cF)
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
	Fn368(m, h)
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
	gj = Fn559(m, i, ad)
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
	aW = Fn382(m, lN)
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
	aA = Fn394(m, i, ae, gw)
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
	af = Fn547(m, aA, lV, 1, 0)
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
	gE = Fn559(m, af, ag)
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
	aX = Fn382(m, l5)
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
	Fn368(m, h)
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
	g3 = Fn559(m, ah, ai)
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
	aY = Fn382(m, ml)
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
	hn = Fn675(m, ak, al)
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
	aZ = Fn382(m, mx)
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
	hJ = Fn573(m, am, an)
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
	a0 = Fn382(m, mL)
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
	h0 = Fn559(m, W, ao)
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
	h5 = Fn630(m, g, e)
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
	a1 = Fn382(m, mX)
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
	a2 = Fn382(m, m1)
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
func Fn9260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, j2, b, bu, cw, cx, dO, cy, dP, cz, dQ, cA, dR, cB, dS, cC int32
	var dT, cD, dU, cE, j3, j4, dV, j5, bv, dW, Y, dX, j6, bw, dY, Z int32
	var j7, cF, j8, cG, j9, cH, ka, cI, kb, bx, dZ, d0, by, d1, cJ, cK int32
	var cL, d2, cM, d3, cN, d4, cO, d5, cP, d6, kc, bz, d7, cQ, kd, bA int32
	var d8, aO, ke, d9, ea, kf, kg, kh, z, A, c, e, eb, d, ec, ed int32
	var U, bB, ee, ki, cR, kj, aP, ef, eg, kk, kl, km, eh, aa, bC, kn int32
	var ko, ei, ej, ek, el, em, en, eo, kp, ep, eq, kq, kr, ks, er, kt int32
	var es, cS, et, ku, cT, kv, aQ, eu, ev, kw, kx, ky, ew, E, kz, ex int32
	var kA, ey, kB, kC, ab, cU, ez, eA, eB, eC, eD, eE, eF, kD, cV, kE int32
	var aR, eG, eH, kF, kG, kH, eI, F, kI, eJ, kJ, eK, kK, kL, ac, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, kM, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, kN, e2, kO, cW, kP, aS, e3, e4, e5, e6, e7, kQ, kR, kS, e8 int32
	var G, kT, e9, kU, fa, kV, kW, ad, fb, fc, cX, fd, fe, ff, fg, kX int32
	var bD, kY, B, fh, fi, kZ, k0, k1, fj, H, k2, fk, k3, fl, k4, k5 int32
	var aT, fm, fn, fo, fp, fq, fr, k6, k7, k8, fs, I, k9, ft, la, fu int32
	var lb, lc, ae, fv, fw, fx, cY, fy, fz, fA, fB, ld, cZ, le, aU, fC int32
	var fD, lf, lg, lh, fE, J, li, fF, lj, fG, lk, ll, aV, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, f, lm, ln, c0, fP, lo, lp, bE, lq, fQ, fR int32
	var fS, aW, aX, lr, ls, af, lt, lu, lv, lw, c1, lx, ly, lz, lA, lB int32
	var fT, lC, fU, K, lD, lE, lF, lG, lH, c2, fV, fW, fX, lI, ag, aY int32
	var lJ, lK, aZ, lL, lM, lN, lO, fY, L, lP, lQ, lR, lS, lT, c3, fZ int32
	var f0, f1, lU, c4, f2, lV, lW, bF, f3, f4, aA, lX, c5, ah, lY, f5 int32
	var c6, f6, c7, f7, lZ, ai, aj, ak, l4, l5, f8, f9, l6, ga, gb, c8 int32
	var bG, gc, al, gd, ge, gf, gg, gh, gi, l7, gj, l8, l9, ma, mb, mc int32
	var bH, gk, gl, gm, md, gn, me, mf, mg, c9, gp, mh, mi, bI, gq, gr int32
	var bJ, bK, g, gs, mj, da, mk, a0, gt, gu, ml, mm, mn, gv, N, mo int32
	var gw, mp, gx, mq, mr, am, gy, gz, gA, gB, gC, gD, gE, ms, db, mt int32
	var a1, gF, gG, mu, mv, mw, gH, O, mx, gI, my, gJ, mz, mA, bL, gK int32
	var gL, j, mB, gM, mC, dc, mD, a2, gN, gO, mE, mF, mG, gP, dd, gQ int32
	var mH, v, mI, mJ, mK, mL, gR, gS, gT, gU, gV, gW, mM, de, mN, a3 int32
	var gX, gY, mO, mP, mQ, gZ, P, mR, g0, mS, g1, mT, mU, C, g2, g3 int32
	var g4, g5, bM, g6, mV, mW, g7, g8, h, mX, mY, g9, ha, mZ, m0, bN int32
	var hb, hc, hd, he, l, m1, m2, hf, hg, hh, hi, hj, df, hk, hl, m3 int32
	var hm, a4, dg, m4, k, hn, ho, hp, hq, V, m5, dh, an, m6, hr, di int32
	var hs, dj, ht, m7, bO, o, p, hu, m8, dk, m9, a5, hv, hw, na, nb int32
	var nc, hx, D, nd, hy, ne, hz, nf, ng, Q, bP, hA, nh, ni, dl, dm int32
	var hB, hC, hD, hE, a6, aB, hF, hG, hH, bQ, hI, hJ, hK, hL, hM, hN int32
	var hO, nj, dn, nk, a7, hP, hQ, nl, nm, nn, hR, hS, hT, w, no, np int32
	var nq, nr, hU, hV, hW, hX, hY, ns, do, nt, a8, hZ, h0, nu, nv, nw int32
	var h1, R, nx, h2, ny, h3, nz, nA, ao, h4, h5, h6, h7, h8, ap, h9 int32
	var ia, ib, ic, S, id, ie, ig, nB, dp, ih, nC, nD, ii, ij, ik, bR int32
	var bS, il, im, in, a9, io, ip, T, iq, ir, is, nE, dq, it, nF, nG int32
	var iu, iv, iw, ix, W, iy, bT, iz, iA, iB, iC, iD, iE, bU, bV, iF int32
	var iG, dr, ds, n, ba, nH, aq, X, nI, iH, nJ, nK, nL, nM, nN, dt int32
	var iI, du, iJ, nO, iK, dv, iL, nP, nQ, dw, nR, bW, iM, bX, iN, iO int32
	var iP, bY, iQ, iR, iS, iT, iU, iV, nS, nT, dx, dy, iW, iX, iY, iZ int32
	var i0, bZ, i1, i2, i3, i4, i5, i6, i7, aC, aD, bb, bc, bd, i8, i9 int32
	var ja, jb, jc, jd, je, b0, b1, b2, jf, dz, dA, dB, dC, dD, be, bf int32
	var bg, bh, bi, bj, jg, b3, b4, b5, aE, b6, b7, b8, b9, ca, jh, ji int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, jj, jk, bk, bl, bm, cb, bn, bo, ar, bp, jl, jm, jn, dM, as int32
	var at, au, av, aw, ax, ay, jo, jp, cc, cd, ce, cf, az, cg, jq, jr int32
	var q, r, s, js, t, u, i, x, y, jt, ju, jv, jw, jx, jy, ch int32
	var jz, jA, ci, jB, jC, cj, jD, jE, ck, jF, jG, cl, jH, jI, cm, jJ int32
	var jK, cn, jL, jM, bq, co, nU, nV, nW, cp, jN, jO, cq, jP, jQ, cr int32
	var jR, jS, cs, jT, jU, ct, jV, jW, cu, jX, jY, cv, jZ, j0, j1, br int32
	var bs int32
	var dN, nX, nY, nZ, n0 int64
	var n1 float64
	_, _, _ = ke, kh, nW
	bt = 0
	j2 = m.G0
	b = j2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
	bu = m.G1
	nX = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n0
	if l3 == bt {
		goto an
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cw < 0 {
		goto u
	}
	if cw == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto bN
	default:
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 47702
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 30144
	ke = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto bP
	}
	d9 = aO + 6181
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	if l2 < 5 {
		goto bR
	}
	ea = 7
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ea
	kf = m.G10
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, aO+122397, b)
	a = m.M
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cq == 0 {
		goto v
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jP {
		goto v
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jQ
	if jQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cr == 0 {
		goto w
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jR {
		goto w
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jS
	if jS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs == 0 {
		goto x
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jT {
		goto x
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jU
	if jU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ct == 0 {
		goto y
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jV {
		goto y
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jW
	if jW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jX {
		goto z
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jY
	if jY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cv == 0 {
		goto A
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jZ {
		goto A
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = j0
	if j0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	j1 = m.G1
	Fn8947(m, j1+47682, 102, j1+918)
	a = m.M
	br = 0
	bs = b
n:
	m.G0 = bs + 128
	return br
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto m
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jN {
		goto m
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jO
	if jO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 47702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 30144
	nU = m.G10
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, co+122397, b+32)
	a = m.M
	goto u
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eb + 1
bT:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ec {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ec + 1
bU:
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ed + 1
bV:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[49])))
	cR = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[50])))
	kj = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cR, kj)
	a = m.M
	if aP == 0 {
		goto bW
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ef {
		aa = aP
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef + 1
	aa = aP
av:
	bC = 0
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[51])))
	ei = m.Env.PyObject_HasAttrWithError(m, aa, ko)
	a = m.M
	if ei != -1 {
		goto bX
	}
	dz = d
	dA = c
	dB = aa
	dC = bC
	dD = 105
aw:
	be = dz
	bf = dA
	bg = dB
	bh = dC
	bi = dD
	bj = 0
o:
	jg = 0
	b3 = jg
	b4 = be
	b5 = bf
	aE = bg
	b6 = e
	b7 = bh
	b8 = bi
	b9 = bj
	ca = jg
B:
	jh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jh {
		goto ax
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ji
	if ji != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ax:
	dE = b3
	dF = b6
	dG = b7
	dH = b8
	dI = b4
	dJ = b9
	dK = ca
	dL = b5
bY:
	if dE == 0 {
		bk = b
		bl = dF
		bm = dG
		cb = dH
		bn = dI
		bo = dJ
		ar = dK
		bp = dL
		goto C
	}
	aF = dE
	aG = b
	aH = dF
	aI = dG
	aJ = dH
	aK = dI
	aL = dJ
	aM = dK
	aN = dL
D:
	jj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jj {
		bk = aG
		bl = aH
		bm = aI
		cb = aJ
		bn = aK
		bo = aL
		ar = aM
		bp = aN
		goto C
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jk
	if jk != 0 {
		bk = aG
		bl = aH
		bm = aI
		cb = aJ
		bn = aK
		bo = aL
		ar = aM
		bp = aN
		goto C
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	bk = aG
	bl = aH
	bm = aI
	cb = aJ
	bn = aK
	bo = aL
	ar = aM
	bp = aN
C:
	if ar == 0 {
		goto E
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jl {
		goto E
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jm
	if jm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	jn = m.G1
	Fn8947(m, jn+47682, cb, jn+918)
	a = m.M
	dM = 0
	if bm == dM {
		cc = dM
		cd = bk
		ce = bl
		cf = bn
		az = bo
		cg = bp
		goto F
	}
	as = dM
	at = bk
	au = bl
	av = bm
	aw = bn
	ax = bo
	ay = bp
p:
	jo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jo {
		cc = as
		cd = at
		ce = au
		cf = aw
		az = ax
		cg = ay
		goto F
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jp
	if jp != 0 {
		cc = as
		cd = at
		ce = au
		cf = aw
		az = ax
		cg = ay
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	cc = as
	cd = at
	ce = au
	cf = aw
	az = ax
	cg = ay
F:
	if az == 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jq {
		goto G
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jr
	if jr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	t = cc
	u = cg
	i = cd
	x = ce
	y = cf
e:
	jt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jt {
		goto ay
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ju
	if ju != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	if u == 0 {
		goto H
	}
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jv {
		goto H
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jw
	if jw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	jx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jx {
		goto az
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jy
	if jy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if ch == 0 {
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jz {
		goto I
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jA
	if jA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
I:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if ci == 0 {
		goto J
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		goto J
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if cj == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jD {
		goto K
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jE
	if jE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
K:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if ck == 0 {
		goto L
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jF {
		goto L
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jG
	if jG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
L:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if cl == 0 {
		goto M
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jH {
		goto M
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jI
	if jI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
M:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if cm == 0 {
		goto N
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jJ {
		goto N
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jK
	if jK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+120))
	if cn == 0 {
		br = t
		bs = i
		goto n
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jL {
		br = t
		bs = i
		goto n
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jM
	if jM != 0 {
		br = t
		bs = i
		goto n
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	br = t
	bs = i
	goto n
an:
	switch l2 + -5 {
	case 0:
		cJ = bt
		cK = 0
		goto aA
	case 1:
		d0 = bt
		goto aB
	case 2:
		goto bZ
	default:
		goto bO
	}
ao:
	cE = 0
	j3 = m.G1
	j4 = Fn9245(m, l3, l1+l2<<2, b+64, cE, b+96, l2, cw, j3+47702, cE)
	a = m.M
	if j4 < cE {
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dV != 0 {
		Y = dV
		goto b0
	}
	j5 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[52])))
	dW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dW + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	Y = bv
b0:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		Z = dX
		goto b2
	}
	j6 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[52])))
	dY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dY + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	Z = bw
b2:
	if 4 < uint32(l2) {
		z = Z
		A = Y
		goto d
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if j7 != 0 {
		goto b4
	}
	bq = l2
	goto g
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dU {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dU + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	goto ao
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dT {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dT + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	goto ap
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dS {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dS + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cB
	goto aq
as:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dR + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	goto ar
at:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dQ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dQ + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	goto as
au:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dP + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	goto at
bN:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dO {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dO + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	goto au
b4:
	cF = l2 + 1
	if cF == 5 {
		z = Z
		A = Y
		goto d
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b+96+cF<<2)))
	if j8 == 0 {
		bq = cF
		goto g
	}
	cG = l2 + 2
	if cG == 5 {
		z = Z
		A = Y
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b+96+cG<<2)))
	if j9 == 0 {
		bq = cG
		goto g
	}
	cH = l2 + 3
	if cH == 5 {
		z = Z
		A = Y
		goto d
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b+96+cH<<2)))
	if ka == 0 {
		bq = cH
		goto g
	}
	cI = l2 + 4
	if cI == 5 {
		z = Z
		A = Y
		goto d
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b+96+cI<<2)))
	if kb == 0 {
		bq = cI
		goto g
	}
	z = Z
	A = Y
	goto d
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d2 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d3 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d4 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d5 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d5 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d6 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	if cK != 0 {
		cQ = cK
		goto ch
	}
	kc = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[52])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d7 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d7 + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	cQ = bz
ch:
	if cJ != 0 {
		z = cJ
		A = cQ
		goto d
	}
	kd = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[52])))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d8 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d8 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	z = bA
	A = cQ
	goto d
aB:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d1 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	cJ = d0
	cK = by
	goto aA
bZ:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dZ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dZ + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	d0 = bx
	goto aB
bP:
	d9 = aO + 7131
	goto bQ
bR:
	ea = 5
	goto bS
b:
	js = m.G1
	Fn8947(m, js+47682, r, js+918)
	a = m.M
	t = 0
	u = q
	i = b
	x = e
	y = s
	goto e
aC:
	q = c
	r = 105
	s = d
	goto b
bW:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto cm
	}
	kk = m.G11
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, eg, kl)
	a = m.M
	if km == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eh = Fn8967(m, cR)
	a = m.M
	if eh == 0 {
		goto aC
	}
	aa = eh
	goto av
bX:
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	if ei != 0 {
		goto cn
	}
	el = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em <= 1073741823 {
		goto co
	}
	t = el
	u = c
	i = b
	x = e
	y = d
	goto e
cn:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
cp:
	kp = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[52])))
	if d == ep {
		goto O
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kq = m.G36
	if eq != kq {
		goto cq
	}
	kr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = (kr ^ -1) & 1
aE:
	if cS == 0 {
		goto O
	}
	et = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[49])))
	cT = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[50])))
	kv = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cT, kv)
	a = m.M
	if aQ == 0 {
		goto cr
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		E = aQ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu + 1
	E = aQ
aF:
	kz = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[53])))
	kA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if ey == 0 {
		goto cs
	}
	kB = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, E, ex)
	a = m.M
	ab = kB
ct:
	cU = 108
	if ab != 0 {
		goto cu
	}
	eV = E
	eW = bC
	eX = 0
cv:
	b3 = eV
	b4 = d
	b5 = c
	aE = d
	b6 = e
	b7 = eW
	b8 = cU
	b9 = eX
	ca = 0
	goto B
co:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = em + 1
	t = en
	u = c
	i = b
	x = e
	y = d
	goto e
aG:
	q = c
	r = 112
	s = d
	goto b
P:
	kT = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[54])))
	kU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if fa == 0 {
		goto cw
	}
	kV = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, G, e9)
	a = m.M
	ad = kV
cx:
	if ad != 0 {
		goto cy
	}
	dz = d
	dA = c
	dB = G
	dC = bC
	dD = 112
	goto aw
cz:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cA
	}
	kQ = m.G11
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_GivenExceptionMatches(m, e7, kR)
	a = m.M
	if kS == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	e8 = Fn8967(m, cW)
	a = m.M
	if e8 == 0 {
		goto aG
	}
	G = e8
	goto P
Q:
	e4 = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if e5 <= 1073741823 {
		goto cB
	}
	t = e4
	u = c
	i = b
	x = e
	y = d
	goto e
aH:
	e2 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[49])))
	cW = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[50])))
	kP = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kO, cW, kP)
	a = m.M
	if aS == 0 {
		goto cz
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e3 {
		G = aS
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e3 + 1
	G = aS
	goto P
O:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aI
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aI:
	kN = m.G5
	if e == kN {
		goto Q
	}
	goto aH
cq:
	ks = m.G35
	if eq == ks {
		n1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cS = base.F64_ne(n1, float64(0))
		goto aE
	}
	er = 0
	kt = m.Env.PyObject_RichCompare(m, d, ep, int32(3))
	a = m.M
	es = Fn9258(m, kt)
	a = m.M
	if er <= es {
		cS = es
		goto aE
	}
	be = d
	bf = c
	bg = d
	bh = 0
	bi = 108
	bj = er
	goto o
aJ:
	be = d
	bf = c
	bg = d
	bh = eY
	bi = eZ
	bj = 0
	goto o
aK:
	eY = bC
	eZ = 108
	goto aJ
cr:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cC
	}
	kw = m.G11
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, ev, kx)
	a = m.M
	if ky == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	ew = Fn8967(m, cT)
	a = m.M
	if ew == 0 {
		goto aK
	}
	E = ew
	goto aF
cs:
	kC = m.Env.PyObject_GetAttr(m, E, ex)
	a = m.M
	ab = kC
	goto ct
cu:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		goto aL
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	eB = 0
	eC = Fn9261(m, d, ab)
	a = m.M
	if eC < eB {
		eT = ab
		goto aM
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	if eC == 0 {
		goto O
	}
	eF = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[49])))
	cV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[50])))
	kE = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cV, kE)
	a = m.M
	if aR == 0 {
		goto cD
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		F = aR
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG + 1
	F = aR
aO:
	kI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[55])))
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eK == 0 {
		goto cE
	}
	kK = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, F, eJ)
	a = m.M
	ac = kK
cF:
	if ac == 0 {
		eT = F
		goto aM
	}
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		goto aP
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eM
	if eM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	eN = 0
	eO = Fn9261(m, d, ac)
	a = m.M
	if eN <= eO {
		goto cG
	}
	eV = ac
	eW = 0
	eX = eN
	goto cv
aM:
	eU = 0
	b3 = eU
	b4 = d
	b5 = c
	aE = d
	b6 = e
	b7 = eU
	b8 = cU
	b9 = eB
	ca = eT
	goto B
aQ:
	eY = 0
	eZ = cU
	goto aJ
cD:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cH
	}
	kF = m.G11
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, eH, kG)
	a = m.M
	if kH == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	eI = Fn8967(m, cV)
	a = m.M
	if eI == 0 {
		goto aQ
	}
	F = eI
	goto aO
cE:
	kL = m.Env.PyObject_GetAttr(m, F, eJ)
	a = m.M
	ac = kL
	goto cF
cG:
	eP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eP {
		goto aR
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eQ
	if eQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto aS
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	kM = m.G5
	if e == kM {
		goto Q
	}
	if eO == 0 {
		goto aH
	}
	goto Q
cB:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e6))) = e5 + 1
	t = e6
	u = c
	i = b
	x = e
	y = d
	goto e
cw:
	kW = m.Env.PyObject_GetAttr(m, G, e9)
	a = m.M
	ad = kW
	goto cx
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto aT
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	cX = 0
	fd = Fn9253(m, U, ad)
	a = m.M
	if cX <= fd {
		goto cI
	}
	b0 = ad
	b1 = 112
	b2 = cX
R:
	jf = 0
	aF = b0
	aG = b
	aH = e
	aI = jf
	aJ = b1
	aK = d
	aL = jf
	aM = b2
	aN = c
	goto D
cI:
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fe {
		goto aU
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff
	if ff != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aU:
	fg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[49])))
	bD = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[50])))
	kY = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, kX, bD, kY)
	a = m.M
	if fd == 0 {
		goto cJ
	}
	if B == 0 {
		goto cK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fh {
		H = B
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fh + 1
	H = B
aV:
	k2 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[53])))
	k3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fl == 0 {
		goto cL
	}
	k4 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, H, fk)
	a = m.M
	aT = k4
cM:
	if aT != 0 {
		goto cN
	}
	b0 = H
	b1 = 113
	b2 = cX
	goto R
aW:
	q = c
	r = 113
	s = d
	goto b
h:
	lm = m.G5
	if c != lm {
		goto cO
	}
	ln = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[52])))
	fP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fP {
		bE = c0
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fP + 1
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[52])))
	bE = lp
cP:
	lq = m.G5
	fQ = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < fQ {
		g = bE
		goto c
	}
	fR = m.G5
	fS = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	if fS == 0 {
		bJ = fR
		bK = bE
		goto q
	}
	g = bE
c:
	gs = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[49])))
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[50])))
	mk = *(*int32)(unsafe.Add(a, uint32(da)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, mj, da, mk)
	a = m.M
	if a0 == 0 {
		goto cQ
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gt {
		N = a0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gt + 1
	N = a0
aX:
	mo = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[56])))
	mp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if gx == 0 {
		goto cR
	}
	mq = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, N, gw)
	a = m.M
	am = mq
cS:
	if am != 0 {
		goto cT
	}
	jd = N
	je = 132
cU:
	dz = f
	dA = g
	dB = jd
	dC = 0
	dD = je
	goto aw
aY:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = fO
	goto h
cJ:
	if B == 0 {
		goto cV
	}
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fq {
		I = B
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fq + 1
	I = B
aZ:
	k9 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[57])))
	la = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if fu == 0 {
		goto cW
	}
	lb = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, I, ft)
	a = m.M
	ae = lb
cX:
	if ae != 0 {
		goto cY
	}
	fv = 0
	be = d
	bf = c
	bg = I
	bh = fv
	bi = 114
	bj = fv
	goto o
cK:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cZ
	}
	kZ = m.G11
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, fi, k0)
	a = m.M
	if k1 == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fj = Fn8967(m, bD)
	a = m.M
	if fj == 0 {
		goto aW
	}
	H = fj
	goto aV
cL:
	k5 = m.Env.PyObject_GetAttr(m, H, fk)
	a = m.M
	aT = k5
	goto cM
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto a0
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		f = aT
		goto h
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fp
	if fp != 0 {
		f = aT
		goto h
	}
	fO = aT
	goto aY
a1:
	q = c
	r = 114
	s = d
	goto b
cV:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto c0
	}
	k6 = m.G11
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, fr, k7)
	a = m.M
	if k8 == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fs = Fn8967(m, bD)
	a = m.M
	if fs == 0 {
		goto a1
	}
	I = fs
	goto aZ
cW:
	lc = m.Env.PyObject_GetAttr(m, I, ft)
	a = m.M
	ae = lc
	goto cX
cY:
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fw {
		goto a2
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fx
	if fx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a2:
	cY = 0
	fy = Fn9253(m, U, ae)
	a = m.M
	if !(cY <= fy) {
		b0 = ae
		b1 = 114
		b2 = cY
		goto R
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto a3
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	if fy == 0 {
		goto c1
	}
	fB = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[49])))
	cZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[50])))
	le = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ld, cZ, le)
	a = m.M
	if aU == 0 {
		goto c2
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fC {
		J = aU
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fC + 1
	J = aU
a4:
	li = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[55])))
	lj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if fG == 0 {
		goto c3
	}
	lk = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, J, fF)
	a = m.M
	aV = lk
c4:
	if aV != 0 {
		goto c5
	}
	b0 = J
	b1 = 115
	b2 = cY
	goto R
a5:
	q = c
	r = 115
	s = d
	goto b
c1:
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM <= 1073741823 {
		goto c6
	}
	t = fL
	u = c
	i = b
	x = e
	y = d
	goto e
c2:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c7
	}
	lf = m.G11
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_GivenExceptionMatches(m, fD, lg)
	a = m.M
	if lh == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	fE = Fn8967(m, cZ)
	a = m.M
	if fE == 0 {
		goto a5
	}
	J = fE
	goto a4
c3:
	ll = m.Env.PyObject_GetAttr(m, J, fF)
	a = m.M
	aV = ll
	goto c4
c5:
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fH {
		goto a6
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fI
	if fI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a6:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		f = aV
		goto h
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	if fK == 0 {
		fO = aV
		goto aY
	}
	f = aV
	goto h
c6:
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	t = fN
	u = c
	i = b
	x = e
	y = d
	goto e
q:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	g = bK
	goto c
cO:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if aX&134217728 == 0 {
		ag = aW
		aY = aX
		goto r
	}
	lr = m.G35
	ls = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[58])))
	if aW == lr {
		goto S
	}
	lt = m.G5
	if af == lt {
		goto S
	}
	lu = m.G36
	if aW != lu {
		goto c8
	}
	if c == af {
		goto i
	}
S:
	fU = 121
	K = m.Env.PyObject_RichCompare(m, c, af, int32(2))
	a = m.M
	if K == 0 {
		q = c
		r = fU
		s = f
		goto b
	}
	lD = m.G31
	if K == lD {
		goto a7
	}
	lE = m.G30
	if K == lE {
		goto a7
	}
	lF = m.G5
	if K != lF {
		goto c9
	}
a7:
	lG = m.G31
	c2 = base.B2i32(K == lG)
da:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto a8
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a8:
	if c2 < 0 {
		q = c
		r = fU
		s = f
		goto b
	}
	if c2 != 0 {
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	ag = fX
	aY = lI
r:
	if aY&268435456 == 0 {
		goto a9
	}
	lJ = m.G35
	lK = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[59])))
	if ag == lJ {
		goto T
	}
	lL = m.G5
	if aZ == lL {
		goto T
	}
	lM = m.G36
	if ag != lM {
		goto db
	}
	if c == aZ {
		goto ba
	}
T:
	fY = 123
	L = m.Env.PyObject_RichCompare(m, c, aZ, int32(2))
	a = m.M
	if L == 0 {
		q = c
		r = fY
		s = f
		goto b
	}
	lP = m.G31
	if L == lP {
		goto bb
	}
	lQ = m.G30
	if L == lQ {
		goto bb
	}
	lR = m.G5
	if L != lR {
		goto dc
	}
bb:
	lS = m.G31
	c3 = base.B2i32(L == lS)
dd:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto bc
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bc:
	if c3 < 0 {
		q = c
		r = fY
		s = f
		goto b
	}
	f1 = c3
de:
	if f1 == 0 {
		goto a9
	}
ba:
	lU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[52])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f2 {
		bF = c4
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f2 + 1
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[52])))
	bF = lW
df:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		g = bF
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f4
	if f4 == 0 {
		bJ = c
		bK = bF
		goto q
	}
	g = bF
	goto c
i:
	mg = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[52])))
	gp = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gp {
		bI = c9
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gp + 1
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[52])))
	bI = mi
dg:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		g = bI
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	if gr != 0 {
		g = bI
		goto c
	}
	bJ = c
	bK = bI
	goto q
c8:
	lv = m.G37
	if aW != lv {
		goto S
	}
	if c == af {
		goto i
	}
	lw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lx = m.G37
	if c1 != lw {
		ag = lx
		aY = aX
		goto r
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	lA = m.G37
	if lz != ly {
		ag = lA
		aY = aX
		goto r
	}
	if c1 == 1 {
		goto i
	}
	lB = m.G37
	fT = 16
	lC = m.Env.Memcmp(m, c+fT, af+fT, c1)
	a = m.M
	if lC != 0 {
		ag = lB
		aY = aX
		goto r
	}
	goto i
c9:
	lH = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	c2 = lH
	goto da
a9:
	aA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	c5 = lX
dh:
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	if ah == 0 {
		goto di
	}
	lY = m.G5
	if ah != lY {
		goto dj
	}
di:
	f5 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if f5 != 0 {
		c5 = f5
		goto dh
	}
	c6 = 0
	ai = c6
	aj = c6
	ak = c6
dk:
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l5 = m.G36
	if l4 != l5 {
		goto dl
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if f8 <= 1073741823 {
		goto dm
	}
	al = c
U:
	if ai == 0 {
		goto V
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ge
	if ge != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	if ak == 0 {
		goto W
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gf {
		goto W
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gg
	if gg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	if aj == 0 {
		g = al
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gh {
		g = al
		goto c
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gi
	if gi == 0 {
		bJ = aj
		bK = al
		goto q
	}
	g = al
	goto c
db:
	lN = m.G17
	if ag != lN {
		goto T
	}
	if c == aZ {
		goto ba
	}
	lO = m.Env.PyUnicode_Equal(m, c, aZ)
	a = m.M
	f1 = base.B2i32(lO != 0)
	goto de
dc:
	lT = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	c3 = lT
	goto dd
dj:
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f6 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = f6 + 1
dn:
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < f7 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = f7 + 1
do:
	lZ = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = c7
	aj = lZ
	ak = ah
	goto dk
bd:
	l8 = m.G25
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.G10
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = Fn9001(m, gj, mb, l9)
	a = m.M
	if mc == 0 {
		goto dp
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+88)) = gk
	if bH == gk {
		goto X
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gl {
		goto X
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gm
	if gm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	md = m.G5
	gn = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < gn {
		goto dq
	}
	me = m.G5
	*(*int32)(unsafe.Add(a, uint32(me))) = gn + 1
dq:
	Fn8949(m, aA, ai, ak, aj)
	a = m.M
	mf = m.G5
	t = mf
	u = c
	i = b
	x = e
	y = f
	goto e
dr:
	l7 = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	gj = l7
	goto bd
be:
	if 1073741823 < c8 {
		al = bG
		goto U
	}
	gc = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		al = bG
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = bG
	goto U
dm:
	gb = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gb
	c8 = gb
	bG = c
	goto be
dl:
	f9 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if f9 != 0 {
		l6 = *(*int32)(unsafe.Add(a, uint32(c)))
		c8 = l6
		bG = f9
		goto be
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	if ga != 0 {
		goto dr
	}
	gj = 0
	goto bd
dp:
	Fn8949(m, aA, ai, ak, aj)
	a = m.M
	q = c
	r = 128
	s = f
	goto b
bf:
	q = g
	r = 132
	s = f
	goto b
cQ:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto ds
	}
	ml = m.G11
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gu, mm)
	a = m.M
	if mn == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	gv = Fn8967(m, da)
	a = m.M
	if gv == 0 {
		goto bf
	}
	N = gv
	goto aX
cR:
	mr = m.Env.PyObject_GetAttr(m, N, gw)
	a = m.M
	am = mr
	goto cS
cT:
	gy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gy {
		goto bg
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gz
	if gz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bg:
	gA = 0
	gB = Fn9253(m, bB, am)
	a = m.M
	if gA <= gB {
		goto dt
	}
	ja = am
	jb = 132
du:
	jc = 0
	aF = ja
	aG = b
	aH = e
	aI = jc
	aJ = jb
	aK = f
	aL = jc
	aM = gA
	aN = g
	goto D
dt:
	gC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gC {
		goto bh
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gD
	if gD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bh:
	if gB == 0 {
		goto dv
	}
	gE = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[49])))
	db = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[50])))
	mt = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, ms, db, mt)
	a = m.M
	if a1 == 0 {
		goto dw
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gF {
		O = a1
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gF + 1
	O = a1
bi:
	mx = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[60])))
	my = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gJ == 0 {
		goto dx
	}
	mz = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, O, gI)
	a = m.M
	bL = mz
dy:
	if bL != 0 {
		goto dz
	}
	ja = O
	jb = 133
	goto du
bj:
	q = g
	r = 133
	s = f
	goto b
j:
	i8 = m.G1
	Fn8947(m, i8+47682, bb, i8+918)
	a = m.M
	i9 = 0
	as = i9
	at = b
	au = bc
	av = bd
	aw = f
	ax = i9
	ay = g
	goto p
k:
	mX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+87)))
	if mY&8 != 0 {
		goto dA
	}
	l = e
Y:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[61])))
	hf = m.Env.PySequence_Contains(m, l, m2)
	a = m.M
	if 0 <= hf {
		goto dB
	}
	bb = 141
	bc = l
	bd = h
	goto j
Z:
	mI = m.G31
	if v == mI {
		goto bk
	}
	mJ = m.G30
	if v == mJ {
		goto bk
	}
	mK = m.G5
	if v != mK {
		goto dC
	}
bk:
	mL = m.G31
	gT = base.B2i32(v == mL)
dD:
	gU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gU {
		goto bl
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gV
	if gV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bl:
	if gT == 0 {
		h = j
		goto k
	}
	gW = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[49])))
	de = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[50])))
	mN = *(*int32)(unsafe.Add(a, uint32(de)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, mM, de, mN)
	a = m.M
	if a3 == 0 {
		goto dE
	}
	gX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gX {
		P = a3
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gX + 1
	P = a3
bm:
	mR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[62])))
	mS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if g1 == 0 {
		goto dF
	}
	mT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, P, g0)
	a = m.M
	C = mT
dG:
	if C != 0 {
		goto dH
	}
	g2 = 0
	aF = P
	aG = b
	aH = e
	aI = j
	aJ = 135
	aK = f
	aL = g2
	aM = g2
	aN = g
	goto D
bn:
	bb = 134
	bc = e
	bd = j
	goto j
dv:
	dd = m.Env.PyList_New(m, int32(1))
	a = m.M
	if dd != 0 {
		goto dI
	}
	q = g
	r = 137
	s = f
	goto b
dw:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto dJ
	}
	mu = m.G11
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_GivenExceptionMatches(m, gG, mv)
	a = m.M
	if mw == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	gH = Fn8967(m, db)
	a = m.M
	if gH == 0 {
		goto bj
	}
	O = gH
	goto bi
dx:
	mA = m.Env.PyObject_GetAttr(m, O, gI)
	a = m.M
	bL = mA
	goto dy
dz:
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bo:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		jd = bL
		je = 133
		goto cU
	}
	mB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mB))) = bL
	gM = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[49])))
	dc = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[63])))
	mD = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dc, mD)
	a = m.M
	if a2 == 0 {
		goto dK
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gN {
		v = a2
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gN + 1
	v = a2
	goto Z
dK:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto dL
	}
	mE = m.G11
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, gO, mF)
	a = m.M
	if mG == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gP = Fn8967(m, dc)
	a = m.M
	if gP != 0 {
		v = gP
		goto Z
	}
	goto bn
dI:
	gQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gQ {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = gQ + 1
dM:
	mH = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(mH))) = bB
	h = dd
	goto k
dC:
	gR = 0
	gS = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gR <= gS {
		gT = gS
		goto dD
	}
	dE = v
	dF = e
	dG = j
	dH = 134
	dI = f
	dJ = gR
	dK = 0
	dL = g
	goto bY
dE:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto bp
	}
	mO = m.G11
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_GivenExceptionMatches(m, gY, mP)
	a = m.M
	if mQ != 0 {
		goto dN
	}
	bb = 135
	bc = e
	bd = j
	goto j
bp:
	gZ = Fn8967(m, de)
	a = m.M
	if gZ != 0 {
		P = gZ
		goto bm
	}
	bb = 135
	bc = e
	bd = j
	goto j
dN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dF:
	mU = m.Env.PyObject_GetAttr(m, P, g0)
	a = m.M
	C = mU
	goto dG
dH:
	g3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g3 {
		goto bq
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g4
	if g4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bq:
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g5 <= bM {
		goto br
	}
	if bM <= g5>>1 {
		goto br
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g6 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = g6 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bM + 1
	mV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mV+bM<<2))) = C
dP:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g7 {
		h = j
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g8
	if g8 != 0 {
		h = j
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h = j
	goto k
br:
	mW = m.Env.PyList_Append(m, j, C)
	a = m.M
	if mW != -1 {
		goto dP
	}
	be = f
	bf = g
	bg = C
	bh = j
	bi = 135
	bj = 0
	goto o
dA:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g9 + 1
dQ:
	ha = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bN = m.Env.PyObject_VectorcallMethod(m, m0, b+64, int32(-2147483646), int32(0))
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hb {
		goto bs
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hc
	if hc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bs:
	if bN == 0 {
		bb = 140
		bc = e
		bd = h
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hd {
		l = bN
		goto Y
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = he
	if he != 0 {
		l = bN
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = bN
	goto Y
dB:
	if hf != 1 {
		goto dR
	}
	hg = 0
	hh = m.G5
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		aC = hh
		aD = hg
		goto f
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = hi + 1
	as = hj
	at = b
	au = l
	av = h
	aw = f
	ax = hg
	ay = g
	goto p
f:
	as = aC
	at = b
	au = l
	av = h
	aw = f
	ax = aD
	ay = g
	goto p
dR:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		hl = df
		goto dS
	}
	hk = df + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = hk
	hl = hk
dS:
	m3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= m3 {
		goto dT
	}
	dx = hl
	dy = 0
dU:
	if 1073741823 < dx {
		goto bt
	}
	iW = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iW
	if iW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bt:
	iX = m.G5
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < iY {
		aC = iX
		aD = dy
		goto f
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = iY + 1
	as = iZ
	at = b
	au = l
	av = h
	aw = f
	ax = dy
	ay = g
	goto p
s:
	i0 = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = bO
	if bZ == 0 {
		goto aa
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < i1 {
		goto aa
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i2
	if i2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i3 {
		goto ab
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i4
	if i4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	i5 = 0
	if p == i5 {
		goto ac
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i6 {
		goto ac
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i7
	if i7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	b3 = i5
	b4 = f
	b5 = g
	aE = h
	b6 = l
	b7 = h
	b8 = n
	b9 = k
	ca = 0
	goto B
dT:
	hm = 0
	a4 = hm
	dg = hm
dV:
	m4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(m4+dg<<2)))
	hn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hn {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hn + 1
dW:
	if a4 == 0 {
		goto ad
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ho {
		goto ad
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hp
	if hp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ad:
	hq = dg + 1
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(V)+92))
	dh = m5
dX:
	an = *(*int32)(unsafe.Add(a, uint32(dh)))
	if an == 0 {
		goto dY
	}
	m6 = m.G5
	if an != m6 {
		goto dZ
	}
dY:
	hr = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if hr != 0 {
		dh = hr
		goto dX
	}
	di = 0
	bO = di
	o = di
	p = di
d0:
	hu = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[49])))
	dk = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[50])))
	m9 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, m8, dk, m9)
	a = m.M
	if a5 == 0 {
		goto d1
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hv {
		D = a5
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hv + 1
	D = a5
bu:
	nd = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[51])))
	ne = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hz == 0 {
		goto d2
	}
	nf = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, D, hy)
	a = m.M
	Q = nf
d3:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if Q == 0 {
		goto d4
	}
	if 1073741823 < bP {
		goto bv
	}
	hA = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hA
	if hA != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	nh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ni = m.G43
	if nh == ni {
		goto d5
	}
	a6 = Q
	aB = 0
	hF = -2147483646
	hG = b + 68
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	hH = 0
	bQ = Fn8957(m, a6, hG, hF, hH)
	a = m.M
	if aB == hH {
		goto ae
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hI {
		goto ae
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hJ
	if hJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ae:
	hK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hK {
		goto bw
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hL
	if hL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bw:
	if bQ != 0 {
		goto d7
	}
	n = 148
a:
	ba = *(*int32)(unsafe.Add(a, uint32(V)+88))
	nH = m.G67
	if ba == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	X = *(*int32)(unsafe.Add(a, uint32(nH)))
	if aq != X {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = 0
	bX = ba
d9:
	iN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iN {
		goto af
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iO
	if iO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
af:
	iP = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = bO
	if bY == 0 {
		goto ag
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iQ {
		goto ag
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iR
	if iR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	iS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iS {
		goto ah
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iT
	if iT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if p == 0 {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iU {
		goto ai
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iV
	if iV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	nS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hq < nS {
		a4 = k
		dg = hq
		goto dV
	}
	nT = *(*int32)(unsafe.Add(a, uint32(h)))
	dx = nT
	dy = k
	goto dU
dZ:
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = hs + 1
ea:
	dj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ht {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ht + 1
eb:
	m7 = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	bO = an
	o = dj
	p = m7
	goto d0
d1:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto bx
	}
	na = m.G11
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_GivenExceptionMatches(m, hw, nb)
	a = m.M
	if nc != 0 {
		goto ec
	}
	n = 148
	goto a
bx:
	hx = Fn8967(m, dk)
	a = m.M
	if hx != 0 {
		D = hx
		goto bu
	}
	n = 148
	goto a
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
d2:
	ng = m.Env.PyObject_GetAttr(m, D, hy)
	a = m.M
	Q = ng
	goto d3
aj:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	n = ds
	goto a
ak:
	no = m.G31
	if w == no {
		goto by
	}
	np = m.G30
	if w == np {
		goto by
	}
	nq = m.G5
	if w != nq {
		goto ed
	}
by:
	nr = m.G31
	hV = base.B2i32(w == nr)
ee:
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto bz
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hX
	if hX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bz:
	if hV == 0 {
		goto bA
	}
	hY = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[49])))
	do = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[50])))
	nt = *(*int32)(unsafe.Add(a, uint32(do)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ns, do, nt)
	a = m.M
	if a8 == 0 {
		goto ef
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hZ {
		R = a8
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hZ + 1
	R = a8
bB:
	nx = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[62])))
	ny = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if h3 == 0 {
		goto eg
	}
	nz = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, R, h2)
	a = m.M
	ao = nz
eh:
	if ao == 0 {
		in = R
		goto bC
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h4 {
		goto bD
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h5
	if h5 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	h6 = Fn9253(m, k, ao)
	a = m.M
	if 0 <= h6 {
		goto ei
	}
	bR = ao
	bS = 150
ej:
	il = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < il {
		n = bS
		goto a
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = im
	if im == 0 {
		dr = bR
		ds = bS
		goto aj
	}
	n = bS
	goto a
d4:
	if bP <= 1073741823 {
		goto ek
	}
	n = 148
	goto a
d5:
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hB {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hB + 1
el:
	hC = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hC {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hC + 1
em:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto bE
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bE:
	a6 = dl
	aB = dm
	hF = 3
	hG = b + 64
	goto d6
d7:
	hM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hM {
		goto bF
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hN
	if hN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bF:
	hO = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[49])))
	dn = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[63])))
	nk = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dn, nk)
	a = m.M
	if a7 == 0 {
		goto en
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hP {
		w = a7
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hP + 1
	w = a7
	goto ak
en:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto bG
	}
	nl = m.G11
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, hQ, nm)
	a = m.M
	if nn != 0 {
		goto eo
	}
	n = 150
	goto a
bG:
	hR = Fn8967(m, dn)
	a = m.M
	if hR != 0 {
		w = hR
		goto ak
	}
	n = 150
	goto a
eo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
ek:
	hS = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hS
	hT = 148
	if hS != 0 {
		n = hT
		goto a
	}
	dr = D
	ds = hT
	goto aj
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iF {
		n = bV
		goto a
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iG
	if iG != 0 {
		n = bV
		goto a
	}
	dr = bU
	ds = bV
	goto aj
l:
	iy = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bO
	if bT == 0 {
		goto al
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iz {
		goto al
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iA
	if iA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
al:
	if o == 0 {
		goto am
	}
	iB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iB {
		goto am
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iC
	if iC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	if p == 0 {
		aC = W
		aD = k
		goto f
	}
	iD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iD {
		aC = W
		aD = k
		goto f
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iE
	if iE != 0 {
		aC = W
		aD = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aC = W
	aD = k
	goto f
bI:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	W = ix
	goto l
bA:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a9 != 0 {
		goto ep
	}
	n = 153
	goto a
bC:
	bU = in
	bV = 150
	goto bH
ed:
	hU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if hU < 0 {
		in = w
		goto bC
	}
	hV = hU
	goto ee
ef:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto bJ
	}
	nu = m.G11
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_GivenExceptionMatches(m, h0, nv)
	a = m.M
	if nw != 0 {
		goto eq
	}
	n = 150
	goto a
bJ:
	h1 = Fn8967(m, do)
	a = m.M
	if h1 != 0 {
		R = h1
		goto bB
	}
	n = 150
	goto a
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eg:
	nA = m.Env.PyObject_GetAttr(m, R, h2)
	a = m.M
	ao = nA
	goto eh
ei:
	h7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h7 {
		goto bK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h8
	if h8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bK:
	if h6 == 0 {
		goto bA
	}
	ap = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ap == 0 {
		n = 151
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h9 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h9 + 1
er:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = l
	ia = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ia {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ia + 1
es:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = g
	ib = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ib {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ib + 1
et:
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = A
	ic = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ic {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ic + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = z
	S = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if S == 0 {
		bR = ap
		bS = 151
		goto ej
	}
	id = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < id {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = id + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = k
	ie = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ie {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ie + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = U
	ig = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ig {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ig + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = f
	nB = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[59])))
	ih = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ih {
		ii = dp
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ih + 1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[59])))
	ii = nD
ey:
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ij {
		W = S
		goto l
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ik
	if ik != 0 {
		W = S
		goto l
	}
	ix = S
	goto bI
ep:
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = io + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = l
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ip {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ip + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = g
	T = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if T == 0 {
		bU = a9
		bV = 153
		goto bH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iq {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iq + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	ir = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ir {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ir + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = U
	is = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < is {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = is + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = f
	nE = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[59])))
	it = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < it {
		iu = dq
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = it + 1
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[59])))
	iu = nG
eE:
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iv {
		W = T
		goto l
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iw
	if iw != 0 {
		W = T
		goto l
	}
	ix = T
	goto bI
d8:
	nI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(nI)+84))
	if iH&67108864 == 0 {
		goto eF
	}
	nJ = Fn8965(m, aq, X)
	a = m.M
	dw = nJ
bL:
	if dw == 0 {
		goto s
	}
	nR = *(*int32)(unsafe.Add(a, uint32(V)+88))
	bW = nR
bM:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = iM
	if bW == iM {
		goto af
	}
	bX = bW
	goto d9
eF:
	nK = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+84))
	if -1 < nL {
		goto t
	}
	if -1 < iH {
		goto t
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if nM&1073741824 == 0 {
		goto t
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if nN&64 == 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dt == 0 {
		goto eG
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if iI < 1 {
		goto s
	}
	du = dt + 16
	iJ = iI
eH:
	nO = *(*int32)(unsafe.Add(a, uint32(du)))
	if nO == X {
		bW = ba
		goto bM
	}
	iK = iJ + -1
	if iK == 0 {
		goto s
	}
	du = du + 4
	iJ = iK
	goto eH
t:
	nQ = m.Env.PyErr_GivenExceptionMatches(m, aq, X)
	a = m.M
	dw = nQ
	goto bL
eG:
	dv = aq
eI:
	if dv == 0 {
		goto eJ
	}
	iL = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if iL != X {
		dv = iL
		goto eI
	}
	bW = ba
	goto bM
eJ:
	nP = m.G14
	dw = base.B2i32(X == nP)
	goto bL
}
func Fn11083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	nt = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 46342
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 30144
	jf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bt
	}
	cU = aw + 6181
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
	ji = m.Env.PyErr_Format(m, jh, aw+122397, b)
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
	Fn10781(m, i3+46166, 1282, i3+884)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 46342
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC + 30144
	nq = m.G10
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, bC+122397, b+32)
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
	cX = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[68])))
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
	Fn10781(m, iN+46166, iE, iN+884)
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
	i8 = Fn10947(m, l3, l1+l2<<2, b+64, b+80, l2, bH, i7+46342)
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
	cU = aw + 7131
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
	da = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[69])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[70])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[71])))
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
	al = Fn10786(m, jz, b+68, -2147483647)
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
	Fn10831(m, al, a3, a3, a3)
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
	bR = Fn10985(m, ax, jt)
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
	dk = Fn11084(m, e, jI)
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
	dP = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[72])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[69])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[69])))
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
	dq = Fn11084(m, e, Z)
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
	dx = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[69])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[73])))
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
	am = Fn10786(m, j7, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	Fn10759(m, dE)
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
	dL = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[69])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[70])))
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
	Fn10831(m, am, a5, a5, a5)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[74])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[75])))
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
	Fn10781(m, f9+46166, P, f9+884)
	a = m.M
	Fn10782(m, o, b+120, b+116, b+124)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ga + 1
cy:
	l4 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[76])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[72])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[77])))
	bY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[78])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[79])))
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
	ei = Fn11058(m, aa, ab)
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
	kF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[77])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[80])))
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
	et = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[81])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kR
	aF = Fn10786(m, aE, eC, eD)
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
	eM = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[72])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[83])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[72])))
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
	eb = Fn10802(m, bY)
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
	es = Fn10802(m, bZ)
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
	Fn10783(m, o, l, aG, n)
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
	mj = Fn10800(m, V, G)
	a = m.M
	cq = mj
aW:
	if cq == 0 {
		goto dc
	}
da:
	gO = m.G1
	Fn10781(m, gO+46166, P, gO+884)
	a = m.M
	Fn10782(m, o, b+124, b+116, b+120)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gP {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gP + 1
dd:
	mq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[84])))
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[85])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[74])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[86])))
	if fj == lq {
		goto dm
	}
	ls = m.G28
	if fj != ls {
		goto dn
	}
dm:
	lt = Fn11085(m, r, fk)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[87])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[88])))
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
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[89])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[90])))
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
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[91])))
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
	mF = m.G75
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.G74
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = Fn10835(m, cw, mI, mG)
	a = m.M
	if mJ == 0 {
		goto dR
	}
	g9 = m.G1
	Fn10781(m, g9+46166, P, g9+884)
	a = m.M
	ha = b + 120
	hb = b + 116
	hc = b + 124
	Fn10782(m, o, ha, hb, hc)
	a = m.M
	mK = m.Env.PyThreadState_Get(m)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10827(m, mK, mL, mM, mN)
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
	Fn10976(m, bj, b+100, b+96, b+92)
	a = m.M
	Fn10782(m, bj, b+112, b+108, b+104)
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
	Fn10783(m, bj, my, mz, mA)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10827(m, bj, mB, mC, mD)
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
	mQ = Fn10780(m, o, mP)
	a = m.M
	if mQ == 0 {
		ih = P
		goto aS
	}
	hd = m.G1
	Fn10781(m, hd+46166, P, hd+884)
	a = m.M
	Fn10782(m, o, b+124, b+116, b+120)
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
	mR = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[93])))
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
	Fn10976(m, bl, b+104, b+108, b+112)
	a = m.M
	Fn10782(m, bl, b+92, b+96, b+100)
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
	Fn10783(m, bl, mV, mW, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10827(m, bl, mY, mZ, m0)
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
	cF = Fn10786(m, m2, b+68, -2147483647)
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
	hH = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[94])))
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
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[95])))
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
	hK = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[96])))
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
	as = Fn11086(m, ar, ag)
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
	ah = Fn11013(m, W, as)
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
	hV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[94])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[97])))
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
func Fn11238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, b, aB, b6, P, aC, ac, aD, ad, aE, b7, b8, ae, aF, af, aG int32
	var Q, b9, ca, cb, cc, cd, aH, ag, ah, aI, ce, aJ, aK, ai, z, A int32
	var cf, cg, ch, ci, aL, c, aM, f, h, aN, cj, ck, aO, cl, aP, cm int32
	var aQ, cn, co, d, C, cp, aR, cq, cr, cs, ct, aS, cu, D, aj, aT int32
	var ak, aU, aV, aW, aX, E, al, aY, am, an, ao, cv, cw, ap, aZ, cx int32
	var aq, a0, cy, a1, a2, o, cz, cA, cB, cC, cD, R, a3, a4, cE, cF int32
	var cG, a5, cH, cI, a6, cJ, cK, cL, cM, cN, a7, cO, cP, cQ, cR, p int32
	var cS, cT, cU, cV, cW, S, a8, a9, q, cX, cY, F, ba, T, g, bb int32
	var bc, cZ, bd, c0, be, c1, c2, ar, bf, bg, e, c3, bh, c4, bi, c5 int32
	var c6, s, bj, bk, bl, n, c7, as, bm, c8, G, at, bn, au, bo, bp int32
	var bq, br, H, bs, av, aw, ax, c9, da, ay, bt, db, dc, dd, de, az int32
	var df, dg, I, bu, U, J, bv, bw, dh, t, di, bx, dj, by, dk, dl int32
	var bz, bA, bB, dm, bC, dn, bD, do, dp, u, r, bE, bF, dq, bG, dr int32
	var bH, ds, dt, bI, V, bJ, du, bK, dv, bL, dw, dx, aA, bM, bN, v int32
	var w, x, bO, bP, bQ, bR, bS, i, j, k, l, bT, y, W, K, bU int32
	var bV, X, bW, bX, Y, bY, bZ, L, Z, dy, dz, dA, aa, b0, b1, ab int32
	var b2, b3, b4, N, O int32
	var dB int64
	var dC, dD, B float64
	_, _ = cb, dA
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aB = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	dB = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto h
	}
	if P == 0 {
		goto t
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto u
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 40795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30144
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, Q+122397, b)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	b4 = m.G1
	Fn11106(m, b4+40766, 429, b4+2201)
	a = m.M
	N = b
	O = 0
j:
	m.G0 = N + 80
	return O
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 40795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30144
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, Z+122397, b+32)
	a = m.M
	goto h
N:
	L = z + 2
	goto f
O:
	L = z + 3
	goto f
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
P:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = 0
	aN = 431
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[100])))
	aO = Fn11220(m, c, ck)
	a = m.M
	if aO < h {
		i = aN
		j = b
		k = c
		l = h
		goto b
	}
	if aO != 0 {
		goto Q
	}
	cl = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[101])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aQ == 0 {
		goto R
	}
	cn = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, f, aP)
	a = m.M
	d = cn
S:
	if d == 0 {
		i = aN
		j = b
		k = c
		l = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G35
	if C != cp {
		goto T
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G35
	if aR != cq {
		goto U
	}
	dC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(dC, dD) == 0 {
		goto c
	}
	g = 1
a:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		e = c
		goto w
	}
Q:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[101])))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto V
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, f, bd)
	a = m.M
	ar = c1
W:
	if ar != 0 {
		goto X
	}
	i = 432
	j = b
	k = c
	l = h
b:
	bT = m.G1
	Fn11106(m, bT+40766, i, bT+2201)
	a = m.M
	y = j
	W = k
	K = l
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	X = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if X == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+76))
	if Y == 0 {
		N = y
		O = K
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		N = y
		O = K
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		N = y
		O = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = y
	O = K
	goto j
y:
	aH = (2 - l2) & 3
	if aH == 0 {
		ai = l2
		goto Z
	}
	ag = l2
	ah = b + 72 + l2<<2
	aI = aH
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ce == 0 {
		L = ag
		goto f
	}
	aJ = ag + 1
	aK = aI + -1
	if aK != 0 {
		ag = aJ
		ah = ah + 4
		aI = aK
		goto aa
	}
	ai = aJ
Z:
	if uint32(l2+1) < 3 {
		goto k
	}
	z = ai
	A = b + 72 + ai<<2
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if cf == 0 {
		L = z
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cg != 0 {
		goto ac
	}
	L = z + 1
	goto f
K:
	cc = m.G1
	cd = Fn11177(m, l3, aC, b+56, b+72, l2, P, cc+40795)
	a = m.M
	if cd < 0 {
		goto h
	}
	goto y
t:
	if l2 != 2 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto k
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	b7 = m.G1
	b8 = Fn11177(m, l3, aC, b+56, b+72, l2, P, b7+40795)
	a = m.M
	if b8 < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto y
L:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto u
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ch == 0 {
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if ci == 0 {
		goto O
	}
	aL = z + 4
	if aL != 2 {
		z = aL
		A = A + 16
		goto ab
	}
	goto k
z:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	i = bQ
	j = b
	k = bS
	l = h
	goto b
g:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		i = v
		j = b
		k = x
		l = h
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		i = v
		j = b
		k = x
		l = h
		goto b
	}
	bQ = v
	bR = w
	bS = x
	goto z
w:
	c3 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[102])))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bi == 0 {
		goto ah
	}
	c5 = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, f, bh)
	a = m.M
	s = c5
ai:
	if s != 0 {
		goto aj
	}
	i = 433
	j = b
	k = e
	l = h
	goto b
R:
	co = m.Env.PyObject_GetAttr(m, f, aP)
	a = m.M
	d = co
	goto S
l:
	g = base.B2i32(0 < T)
	goto a
r:
	if F == 0 {
		g = al
		goto a
	}
	if D&2 != 0 {
		goto ak
	}
	ba = F
al:
	T = ba
	goto l
c:
	g = 0
	goto a
m:
	v = 431
	w = d
	x = c
	goto g
am:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = cX - cY
	goto r
d:
	if q < 0 {
		goto m
	}
	g = q
	goto a
e:
	p = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if p == 0 {
		goto m
	}
	cS = m.G31
	if p == cS {
		goto A
	}
	cT = m.G30
	if p == cT {
		goto A
	}
	cU = m.G5
	if p != cU {
		goto an
	}
A:
	cV = m.G31
	S = base.B2i32(p == cV)
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		q = S
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		q = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = S
	goto d
T:
	ct = m.G36
	if C != ct {
		goto ap
	}
	if c == d {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = m.G36
	if aS != cu {
		goto aq
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D != aj {
		goto ar
	}
	E = int32(uint32(D) >> 3)
as:
	al = 0
	if E == al {
		g = al
		goto a
	}
	if E == 1 {
		goto am
	}
	aY = E<<2 + 8
	am = E
	an = c + aY
	ao = d + aY
at:
	cv = *(*int32)(unsafe.Add(a, uint32(an)))
	cw = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = cv - cw
	if uint32(am) < 2 {
		F = ap
		goto r
	}
	aZ = -4
	if ap == 0 {
		am = am + -1
		an = an + aZ
		ao = ao + aZ
		goto at
	}
	F = ap
	goto r
U:
	cr = m.G36
	if aR != cr {
		goto e
	}
	cs = Fn11239(m, c, d)
	a = m.M
	q = cs
	goto d
ap:
	cE = m.G17
	if C != cE {
		goto au
	}
	if c == d {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = m.G17
	if cF != cG {
		goto e
	}
	a5 = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if a5 != -1 {
		goto av
	}
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH != 0 {
		goto m
	}
av:
	g = base.B2i32(0 < a5)
	goto a
aq:
	cx = m.G35
	if aS != cx {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aq) {
		goto aw
	}
	a0 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(B, base.F64_convert_i32_s(cy*(a0-aq&3))) != 0 {
		g = a0
		goto a
	}
	goto c
ar:
	aT = 3
	ak = D & aT
	aU = aj & aT
	if !(uint32(ak) <= uint32(aU)) {
		T = -1
		goto l
	}
	if !(uint32(aU) <= uint32(ak)) {
		T = 1
		goto l
	}
	aV = 3
	aW = int32(uint32(D) >> (uint(aV) % 32))
	aX = (aW - int32(uint32(aj)>>(uint(aV)%32))) * (1 - ak)
	if aX != 0 {
		T = aX
		goto l
	}
	E = aW
	goto as
aw:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto ax
	}
	if base.F64_lt(B, float64(0)) == 0 {
		goto c
	}
	g = 1
	goto a
ax:
	a1 = aq & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto ay
	}
	a2 = 1
	if uint32(a2) < uint32(a1) {
		goto c
	}
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		g = a2
		goto a
	}
az:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if o == 0 {
		goto m
	}
	cz = m.G31
	if o == cz {
		goto B
	}
	cA = m.G30
	if o == cA {
		goto B
	}
	cB = m.G5
	if o != cB {
		goto aA
	}
B:
	cC = m.G31
	R = base.B2i32(o == cC)
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		q = R
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		q = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = R
	goto d
ay:
	if a1 == 0 {
		g = 1
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto az
aA:
	cD = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	R = cD
	goto aB
au:
	cI = m.G37
	if C != cI {
		goto aC
	}
	if c == d {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G37
	if a6 != cJ {
		goto aD
	}
	cK = Fn11240(m, c, d)
	a = m.M
	g = cK
	goto a
aC:
	cN = m.G38
	if C != cN {
		goto e
	}
	if c == d {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G38
	if a7 != cO {
		goto aE
	}
	cP = Fn11242(m, c, d)
	a = m.M
	g = cP
	goto a
aD:
	cL = m.G38
	if a6 != cL {
		goto e
	}
	cM = Fn11241(m, c, d)
	a = m.M
	g = cM
	goto a
aE:
	cQ = m.G37
	if a7 != cQ {
		goto e
	}
	cR = Fn11243(m, c, d)
	a = m.M
	g = cR
	goto a
an:
	cW = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	S = cW
	goto ao
ak:
	ba = 0 - F
	goto al
V:
	c2 = m.Env.PyObject_GetAttr(m, f, bd)
	a = m.M
	ar = c2
	goto W
X:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	e = ar
	goto w
ah:
	c6 = m.Env.PyObject_GetAttr(m, f, bh)
	a = m.M
	s = c6
	goto ai
aj:
	bj = m.Env.PyObject_Size(m, s)
	a = m.M
	if bj == -1 {
		v = 433
		w = s
		x = e
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto D
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	n = m.Env.PyLong_FromSsize_t(m, bj)
	a = m.M
	if n == 0 {
		i = 433
		j = b
		k = e
		l = h
		goto b
	}
	c7 = m.G5
	if n == c7 {
		goto E
	}
	as = 0
	if n == e {
		J = as
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = m.G36
	if bm != c8 {
		goto aF
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != at {
		goto aG
	}
	H = int32(uint32(G) >> 3)
aH:
	if H == 0 {
		J = as
		goto n
	}
	if H == 1 {
		goto aI
	}
	bs = H<<2 + 8
	av = H
	aw = n + bs
	ax = e + bs
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	da = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = c9 - da
	if uint32(av) < 2 {
		I = ay
		goto F
	}
	bt = -4
	if ay == 0 {
		av = av + -1
		aw = aw + bt
		ax = ax + bt
		goto aJ
	}
	I = ay
F:
	if I == 0 {
		J = as
		goto n
	}
	if G&2 != 0 {
		goto aK
	}
	bu = I
aL:
	U = bu
s:
	J = int32(uint32(U) >> 31)
n:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dh = m.G38
	t = Fn11117(m, dh, b+60, -2147483647)
	a = m.M
	if t != 0 {
		goto aM
	}
	i = 434
	j = b
	k = e
	l = h
	goto b
aI:
	df = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = df - dg
	goto F
H:
	if 0 <= az {
		J = az
		goto n
	}
	v = 433
	w = n
	x = e
	goto g
E:
	dd = m.Env.PyObject_RichCompare(m, n, e, int32(0))
	a = m.M
	de = Fn11186(m, dd)
	a = m.M
	az = de
	goto H
aF:
	db = m.G35
	if bm != db {
		goto E
	}
	dc = Fn11244(m, n, e)
	a = m.M
	az = dc
	goto H
aG:
	bn = 3
	au = G & bn
	bo = at & bn
	if !(uint32(au) <= uint32(bo)) {
		U = -1
		goto s
	}
	if !(uint32(bo) <= uint32(au)) {
		U = 1
		goto s
	}
	bp = 3
	bq = int32(uint32(G) >> (uint(bp) % 32))
	br = (bq - int32(uint32(at)>>(uint(bp)%32))) * (1 - au)
	if br != 0 {
		U = br
		goto s
	}
	H = bq
	goto aH
aK:
	bu = 0 - I
	goto aL
aN:
	if V <= 1073741823 {
		goto aO
	}
	i = 435
	j = b
	k = e
	l = h
	goto b
o:
	du = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[103])))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bL == 0 {
		goto aP
	}
	dw = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	aA = dw
aQ:
	if aA == 0 {
		goto aR
	}
	y = b
	W = e
	K = aA
	goto Y
aM:
	di = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[102])))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if by == 0 {
		goto aS
	}
	dk = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, f, bx, t)
	a = m.M
	bz = dk
aT:
	if 0 <= bz {
		goto aU
	}
	v = 434
	w = t
	x = e
	goto g
aS:
	dl = m.Env.PyObject_SetAttr(m, f, bx, t)
	a = m.M
	bz = dl
	goto aT
aU:
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	dm = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[102])))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bD == 0 {
		goto aV
	}
	do = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, f, bC)
	a = m.M
	u = do
aW:
	if u != 0 {
		goto aX
	}
	i = 435
	j = b
	k = e
	l = h
	goto b
aV:
	dp = m.Env.PyObject_GetAttr(m, f, bC)
	a = m.M
	u = dp
	goto aW
aX:
	r = m.Env.PyMemoryView_FromObject(m, u)
	a = m.M
	if r == 0 {
		v = 435
		w = u
		x = e
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto J
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dq = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[103])))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bH == 0 {
		goto aY
	}
	ds = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, f, bG, r)
	a = m.M
	bI = ds
aZ:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if bI < 0 {
		goto aN
	}
	if 1073741823 < V {
		goto o
	}
	bJ = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto o
aY:
	dt = m.Env.PyObject_SetAttr(m, f, bG, r)
	a = m.M
	bI = dt
	goto aZ
aP:
	dx = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	aA = dx
	goto aQ
aR:
	i = 436
	j = b
	k = e
	l = h
	goto b
aO:
	bM = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	bN = 435
	if bM != 0 {
		i = bN
		j = b
		k = e
		l = h
		goto b
	}
	bQ = bN
	bR = r
	bS = e
	goto z
}
func Fn12581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, jl, b, df, jm, ca, jn, aN, dg, dh, jo, jp, jq, di, cb, Q int32
	var jr, dj, js, dk, jt, ju, n, cc, dl, dm, jv, jw, bn, bo, dn, do int32
	var dp, dq, dr, aO, aj, ds, dt, o, du, dv, dw, dx, dy, dz, jx, jy int32
	var jz, jA, dA, dB, dC, dD, dE, dF, dG, dH, jB, cd, jC, aP, dI, dJ int32
	var jD, jE, jF, dK, ce, R, jG, dL, jH, dM, jI, jJ, p, cf, dN, dO int32
	var jK, jL, bp, bq, dP, dQ, dR, dS, dT, aQ, ak, dU, dV, q, dW, dX int32
	var dY, dZ, d0, d1, jM, jN, jO, jP, d2, d3, d4, d5, d6, aR, jQ, jR int32
	var jS, jT, al, d7, br, d8, d9, ea, jU, jV, eb, aS, ec, ed, ee, ef int32
	var eg, cg, jW, jX, aT, eh, ei, ej, ek, aU, bs, jY, ch, S, jZ, el int32
	var ci, em, cj, en, j0, am, B, C, eo, ep, j1, ck, j2, aV, eq, er int32
	var j3, j4, j5, cl, T, j6, es, j7, et, j8, j9, r, eu, ev, ew, ka int32
	var ex, kb, ey, kc, kd, j, ez, eA, ke, kf, an, eB, cm, eC, eD, eE int32
	var kg, kh, ao, ap, eF, eG, cn, co, eH, eI, G, U, bt, bu, eJ, aW int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, ki, cp, kj, aX, e2, e3, kk, kl, km, e4, cq, V, kn, e5 int32
	var ko, e6, kp, kq, s, e7, e8, e9, kr, ks, aq, ar, fa, fb, cr, cs int32
	var fc, fd, H, bv, W, bw, kt, fe, as, ff, fg, fh, fi, fj, fk, ku int32
	var fl, kv, fm, kw, kx, X, fn, ky, fo, fp, bx, kz, ct, Y, kA, fq int32
	var cu, fr, cv, fs, kB, at, cw, au, ft, fu, kC, cx, kD, aY, fv, fw int32
	var kE, kF, kG, cy, Z, kH, fx, kI, fy, kJ, kK, t, cz, fz, fA, fB int32
	var kL, cA, kM, aZ, fC, fD, kN, kO, kP, cB, a0, kQ, kR, av, aw, fE int32
	var fF, cC, cD, fG, fH, I, aa, by, bz, fI, a1, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, cE, fS, kS, cF, kT, a2, fT, fU, kU, kV, kW, cG int32
	var ab, kX, fV, kY, fW, kZ, k0, u, fX, fY, fZ, k1, k2, ax, ay, f0 int32
	var f1, cH, cI, f2, f3, ac, J, bA, bB, k3, f4, a3, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, v, bC, gg, gh, gi, bD, gj, gk, gl int32
	var bE, gm, gn, gp, bF, gq, gr, gs, bG, gt, gu, gv, gw, k4, K, w int32
	var k5, gx, k6, k7, k8, k9, la, gy, cJ, gz, cK, cL, gA, gB, cM, gC int32
	var lb, a4, gD, lc, cN, gE, L, gF, ld, gG, le, gH, lf, lg, ad, gI int32
	var cO, lh, gJ, gK, li, gL, lj, gM, lk, ll, k, gN, lm, ln, lo, lp int32
	var gO, gP, gQ, gR, gS, a5, lq, lr, N, ls, lt, gT, lu, gU, lv, lw int32
	var x, gV, gW, gX, lx, ly, az, aA, gY, gZ, cP, cQ, g0, g1, ae, a6 int32
	var bH, bI, lz, lA, g2, a7, g3, g4, g5, lB, g6, g7, g8, g9, ha, aB int32
	var lC, hb, lD, hc, lE, lF, lG, lH, lI, hd, he, bJ, lJ, lK, lL, hf int32
	var D, hg, hh, lM, lN, O, lO, hi, lP, hj, lQ, lR, E, hk, hl, lS int32
	var lT, a8, a9, hm, hn, cR, cS, ho, hp, af, ba, bK, bL, lU, lV, bM int32
	var hq, hr, cT, bN, cU, hs, ht, lW, lX, lY, lZ, l4, l5, aC, l6, hu int32
	var hv, l7, l8, l9, hw, hx, hy, hz, ma, hA, mb, mc, md, me, mf, mg int32
	var hB, mh, hC, mi, mj, y, bO, mk, ml, P, mm, hD, mn, hE, mo, mp int32
	var ag, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cV, mq, hO, mr, ms, mt int32
	var mu, mv, mw, mx, my, mz, mA, mB, bb, mC, mD, mE, mF, bP, ah, hP int32
	var mG, mH, cW, mI, hQ, bc, hR, hS, aD, mJ, mK, aE, hT, hU, bQ, hV int32
	var hW, g, h, bR, z, mL, mM, hX, hY, mN, mO, mP, mQ, mR, mS, aF int32
	var aG, hZ, bS, h0, h1, h2, h3, h4, h5, aH, bT, h6, h7, h8, bU, h9 int32
	var ia, ib, bV, ic, id, ie, bW, ig, ih, ii, bX, ij, ik, cX, il, mT int32
	var f, mU, ai, mV, l, mW, mX, mY, bd, cY, cZ, im, in, c0, c1, io int32
	var c2, mZ, c3, ip, m0, iq, c4, ir, c5, c6, is, it, c7, iu, m1, i int32
	var bY, m2, m3, iv, iw, A, c8, ix, c9, m4, m5, iy, be, iz, m6, m7 int32
	var bf, iA, iB, da, iC, iD, bg, iE, F, bh, m8, iF, iG, db, iH, bi int32
	var iI, dc, iJ, dd, aI, aJ, iK, iL, iM, bZ, iN, iO, iP, iQ, iR, iS int32
	var aK, b0, b1, m9, na, b2, iT, iU, iV, iW, iX, iY, aL, bj, iZ, b3 int32
	var i0, i1, i2, i3, bk, i4, i5, c, d, b4, i6, i7, bl, bm, b5, i8 int32
	var i9, b6, ja, jb, b7, jc, jd, b8, je, jf, b9, jg, jh, ji, de, aM int32
	var jj, jk int32
	_ = na
	e = 0
	jl = m.G0
	b = jl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	df = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[104])))
	ca = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[105])))
	jn = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jm, ca, jn)
	a = m.M
	if aN == e {
		goto bi
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	Q = aN
bk:
	jr = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[106])))
	js = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if dk == 0 {
		goto bl
	}
	jt = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, Q, dj)
	a = m.M
	n = jt
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	cc = 97
	if n != 0 {
		goto bn
	}
	c = 0
	d = cc
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b4 == 0 {
		goto l
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto l
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i7
	if i7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
l:
	bl = d
	bm = c
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b5 == 0 {
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i8 {
		goto m
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = i9
	if i9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
m:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b6 == 0 {
		goto n
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ja {
		goto n
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jb
	if jb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 == 0 {
		goto o
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jc {
		goto o
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jd
	if jd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b8 == 0 {
		goto p
	}
	je = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < je {
		goto p
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jf
	if jf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b9 == 0 {
		goto q
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jg {
		goto q
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jh
	if jh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
q:
	ji = m.G1
	Fn12445(m, ji+39565, bl, ji+854)
	a = m.M
	de = 0
	aM = bm
af:
	if aM == 0 {
		goto r
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jj {
		goto r
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jk
	if jk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	m.G0 = b + 96
	return de
bi:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto ag
	}
	jo = m.G11
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dh, jp)
	a = m.M
	if jq != 0 {
		goto bo
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	c = di
	d = 97
	goto a
ag:
	cb = Fn12448(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	if cb != 0 {
		Q = cb
		goto bk
	}
	c = 0
	d = 97
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bl:
	ju = m.Env.PyObject_GetAttr(m, Q, dj)
	a = m.M
	n = ju
	goto bm
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jw = m.G43
	if jv == jw {
		goto bp
	}
	dr = b + 20
	aO = n
	aj = 0
	ds = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	dt = 0
	o = Fn12434(m, aO, dr, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if aj == dt {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < du {
		goto s
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dv
	if dv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz
	if o == dz {
		c = dw
		d = cc
		goto a
	}
	jx = m.G31
	if o == jx {
		goto aj
	}
	jy = m.G30
	if o == jy {
		goto aj
	}
	jz = m.G5
	if o != jz {
		goto br
	}
aj:
	jA = m.G31
	dC = base.B2i32(o == jA)
bs:
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dF
	if dC != 0 {
		goto al
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	dH = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[104])))
	cd = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[105])))
	jC = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cd, jC)
	a = m.M
	if aP == dG {
		goto bt
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dI + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	R = aP
bv:
	jG = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[107])))
	jH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if dM == 0 {
		goto bw
	}
	jI = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, R, dL)
	a = m.M
	p = jI
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	cf = 98
	if p != 0 {
		goto by
	}
	c = 0
	d = cf
	goto a
bp:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dn {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dn + 1
bz:
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < do {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = do + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	dr = b + 16
	aO = bo
	aj = bn
	ds = 2
	goto bq
br:
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dB < dA {
		c = dA
		d = cc
		goto a
	}
	dC = dB
	goto bs
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ea {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ea + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	eb = 0
	aS = m.Env.PyObject_VectorcallMethod(m, jV, b+16, int32(-2147483646), eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ec {
		goto an
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ed
	if ed != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if aS != 0 {
		goto bD
	}
	c = eb
	d = 101
	goto a
al:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jR
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	al = Fn12434(m, jT, b+20, -2147483647, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	Fn12417(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	d7 = 99
	if al == aR {
		bl = d7
		bm = dF
		goto h
	}
	br = 0
	Fn12435(m, al, br, br, br)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = d7
	bm = br
	goto h
bt:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto ap
	}
	jD = m.G11
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, dJ, jE)
	a = m.M
	if jF != 0 {
		goto bE
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dK
	c = dK
	d = 98
	goto a
ap:
	ce = Fn12448(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	if ce != 0 {
		R = ce
		goto bv
	}
	c = 0
	d = 98
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bw:
	jJ = m.Env.PyObject_GetAttr(m, R, dL)
	a = m.M
	p = jJ
	goto bx
by:
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jL = m.G43
	if jK == jL {
		goto bF
	}
	dT = b + 20
	aQ = p
	ak = 0
	dU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	dV = 0
	q = Fn12434(m, aQ, dT, dU, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if ak == dV {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		goto ar
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d0
	if d0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d1
	if q == d1 {
		c = dY
		d = cf
		goto a
	}
	jM = m.G31
	if q == jM {
		goto as
	}
	jN = m.G30
	if q == jN {
		goto as
	}
	jO = m.G5
	if q != jO {
		goto bH
	}
as:
	jP = m.G31
	d4 = base.B2i32(q == jP)
bI:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	if d4 == 0 {
		goto bB
	}
	goto al
bF:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dP {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dP + 1
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dQ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dQ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	dT = b + 16
	aQ = bq
	ak = bp
	dU = 2
	goto bG
bH:
	d2 = 0
	d3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if d3 < d2 {
		c = d2
		d = cf
		goto a
	}
	d4 = d3
	goto bI
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
bL:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aT = m.Env.PyObject_VectorcallMethod(m, jX, b+16, int32(-2147483647), cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if aT == 0 {
		c = cg
		d = 102
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ej {
		goto ax
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ek
	if ek != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ax:
	aU = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	ch = jY
bM:
	S = *(*int32)(unsafe.Add(a, uint32(ch)))
	if S == 0 {
		goto bN
	}
	jZ = m.G5
	if S != jZ {
		goto bO
	}
bN:
	el = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if el != 0 {
		ch = el
		goto bM
	}
	ci = 0
	am = ci
	B = ci
	C = ci
bP:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	ep = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[104])))
	ck = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[111])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, j1, ck, j2)
	a = m.M
	if aV == eo {
		goto bQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	T = aV
bS:
	j6 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[112])))
	j7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	et = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if et == 0 {
		goto bT
	}
	j8 = m.T0[et].(func(*base.Module, int32, int32) int32)(m, T, es)
	a = m.M
	r = j8
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	if r == 0 {
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto ay
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ew
	ka = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[113])))
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if ey == ew {
		goto bV
	}
	kc = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, l0, ex)
	a = m.M
	j = kc
bW:
	if j == 0 {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ez + 1
bX:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eA
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	an = m.Env.PyObject_VectorcallMethod(m, kf, b+16, int32(-2147483647), eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if eB < 1073741824 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
u:
	if an == 0 {
		goto e
	}
	kg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kh = m.G43
	if kg == kh {
		goto bZ
	}
	G = 0
	U = r
	bt = aU
	bu = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	eJ = 0
	aW = Fn12434(m, U, bt, bu, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	if G == eJ {
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto w
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eM {
		goto az
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eN
	if eN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eO {
		goto aA
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eP
	if eP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eQ
	if aW == eQ {
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eR {
		goto aB
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eS
	if eS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	if B == eT {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eU {
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	if eV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto y
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eY {
		goto z
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[104])))
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[115])))
	kj = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cp, kj)
	a = m.M
	if aX == e0 {
		goto b0
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	V = aX
b2:
	kn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[116])))
	ko = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if e6 == 0 {
		goto b3
	}
	kp = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, V, e5)
	a = m.M
	s = kp
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	e7 = 112
	if s != 0 {
		goto b5
	}
	c = 0
	d = e7
	goto a
bO:
	em = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < em {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = em + 1
b6:
	cj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < en {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = en + 1
b7:
	j0 = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	am = S
	B = cj
	C = j0
	goto bP
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bT == 0 {
		goto A
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h6 {
		goto A
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h7
	if h7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h8
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bU == h8 {
		goto B
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h9 {
		goto B
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ia
	if ia != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
B:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ib
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bV == ib {
		goto C
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ic {
		goto C
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = id
	if id != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
C:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ie
	bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bW == ie {
		goto D
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ig {
		goto D
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ih
	if ih != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ii
	bX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bX == ii {
		goto E
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ij {
		goto E
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ik
	if ik != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
E:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	il = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	if il == cX {
		f = cX
		goto b8
	}
	mT = *(*int32)(unsafe.Add(a, uint32(il)+4))
	f = mT
b8:
	mU = m.G25
	ai = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = m.G67
	if f == ai {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(mV)))
	if f == l {
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+84))
	if -1 < mX {
		goto aC
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if mY&64 == 0 {
		goto aC
	}
	if ai == 0 {
		goto b9
	}
	bd = 1
	if f == ai {
		i = bd
		goto c
	}
	if f == l {
		i = bd
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cY != 0 {
		goto ca
	}
	cZ = f
cb:
	if cZ == 0 {
		goto cc
	}
	im = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if im != ai {
		cZ = im
		goto cb
	}
	i = bd
c:
	bY = i
F:
	iv = bY
cd:
	if iv != 0 {
		goto i
	}
	bj = 108
ce:
	iZ = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = am
	if b3 == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
G:
	if B == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	bk = 0
	if C == bk {
		c = bk
		d = bj
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		c = bk
		d = bj
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		c = bk
		d = bj
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = bk
	d = bj
	goto a
bQ:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aD
	}
	j3 = m.G11
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, er, j4)
	a = m.M
	if j5 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto e
aD:
	cl = Fn12448(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	if cl == 0 {
		goto e
	}
	T = cl
	goto bS
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bT:
	j9 = m.Env.PyObject_GetAttr(m, T, es)
	a = m.M
	r = j9
	goto bU
bV:
	kd = m.Env.PyObject_GetAttr(m, l0, ex)
	a = m.M
	j = kd
	goto bW
bY:
	cm = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eD = cm
ch:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto u
cg:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC
	goto ch
bZ:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eF + 1
ci:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eG {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	cn = 2
	co = b + 16
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eH {
		G = ao
		U = ap
		bt = co
		bu = cn
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	if eI != 0 {
		G = ao
		U = ap
		bt = co
		bu = cn
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = ao
	U = ap
	bt = co
	bu = cn
	goto v
b0:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aE
	}
	kk = m.G11
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e3, kl)
	a = m.M
	if km != 0 {
		goto ck
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e4
	bl = 112
	bm = e4
	goto h
aE:
	cq = Fn12448(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if cq != 0 {
		V = cq
		goto b2
	}
	bl = 112
	bm = 0
	goto h
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b3:
	kq = m.Env.PyObject_GetAttr(m, V, e5)
	a = m.M
	s = kq
	goto b4
b5:
	e8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ks = m.G43
	if kr == ks {
		goto cl
	}
	H = 0
	bv = -2147483644
	W = s
	bw = b + 16 | 4
I:
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	fe = 0
	as = Fn12434(m, W, bw, bv, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if H == fe {
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ff {
		goto J
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fg
	if fg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fi {
		goto aG
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fj
	if fj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fk
	if as == fk {
		c = fh
		d = e7
		goto a
	}
	ku = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[117])))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if fm == 0 {
		goto cm
	}
	kw = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, l0, fl)
	a = m.M
	X = kw
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	fn = 113
	if X == 0 {
		aH = fn
		goto f
	}
	ky = m.Env.PyObject_SetItem(m, X, l1, as)
	a = m.M
	if ky < 0 {
		aH = fn
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto aH
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	ct = kz
co:
	Y = *(*int32)(unsafe.Add(a, uint32(ct)))
	if Y == 0 {
		goto cp
	}
	kA = m.G5
	if Y != kA {
		goto cq
	}
cp:
	fq = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if fq != 0 {
		ct = fq
		goto co
	}
	cu = 0
	at = cu
	cw = cu
	au = cu
cr:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ft
	fu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[104])))
	cx = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[111])))
	kD = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cx, kD)
	a = m.M
	if aY == ft {
		goto cs
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fv + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	Z = aY
cu:
	kH = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[111])))
	kI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if fy == 0 {
		goto cv
	}
	kJ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, Z, fx)
	a = m.M
	t = kJ
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	cz = 119
	if t == 0 {
		v = cz
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fz {
		goto aI
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fA
	if fA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aI:
	fB = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[104])))
	cA = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[118])))
	kM = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cA, kM)
	a = m.M
	if aZ == 0 {
		goto cx
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = aZ
cz:
	kQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kR = m.G43
	if kQ == kR {
		goto cA
	}
	I = 0
	aa = t
	by = -2147483646
	bz = aU
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	fI = 0
	a1 = Fn12434(m, aa, bz, by, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	if I == fI {
		goto L
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fJ {
		goto L
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fK
	if fK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fL {
		goto aJ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fM
	if fM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	if a1 == fP {
		v = cz
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fQ {
		goto aL
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fR
	if fR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	fS = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[104])))
	cF = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[111])))
	kT = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cF, kT)
	a = m.M
	if a2 == cE {
		goto cB
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fT + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	ab = a2
cD:
	kX = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[119])))
	kY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fW == 0 {
		goto cE
	}
	kZ = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, ab, fV)
	a = m.M
	u = kZ
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	fX = 122
	if u == 0 {
		v = fX
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fY {
		goto aM
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fZ
	if fZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k2 = m.G43
	if k1 == k2 {
		goto cG
	}
	ac = u
	J = 0
	bA = -2147483646
	bB = aU
M:
	k3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	f4 = 0
	a3 = Fn12434(m, ac, bB, bA, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	if J == f4 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto aN
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f9
	if a3 == f9 {
		v = fX
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ga {
		goto aO
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gb
	if gb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn12417(m, at)
	a = m.M
	Fn12417(m, cw)
	a = m.M
	Fn12417(m, au)
	a = m.M
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		de = gc
		aM = as
		goto af
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	de = ge
	aM = as
	goto af
cl:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa + 1
cH:
	fb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fb {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fb + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	cr = 5
	cs = b + 16
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		H = aq
		bv = cr
		W = ar
		bw = cs
		goto I
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		H = aq
		bv = cr
		W = ar
		bw = cs
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	H = aq
	bv = cr
	W = ar
	bw = cs
	goto I
cm:
	kx = m.Env.PyObject_GetAttr(m, l0, fl)
	a = m.M
	X = kx
	goto cn
f:
	c = as
	d = aH
	goto a
cq:
	fr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fr + 1
cJ:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fs + 1
cK:
	kB = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	at = cv
	cw = Y
	au = kB
	goto cr
d:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bC == 0 {
		goto O
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gg {
		goto O
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gh
	if gh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
O:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gi
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bD == gi {
		goto P
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gj {
		goto P
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gk
	if gk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
P:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gl
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE == gl {
		goto Q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gm {
		goto Q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gn
	if gn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Q:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gp
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF == gp {
		goto R
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gq {
		goto R
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gr
	if gr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
R:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bG == gs {
		goto S
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gt {
		goto S
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gu
	if gu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
S:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	k4 = m.G67
	if gw == gv {
		aG = v
		goto aP
	}
	K = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k4)))
	if K == w {
		goto cL
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(k5)+84))
	if gx&67108864 == 0 {
		goto cM
	}
	k6 = Fn12571(m, K, w)
	a = m.M
	cN = k6
aQ:
	if cN == 0 {
		aG = v
		goto aP
	}
cL:
	gE = m.G1
	Fn12445(m, gE+39565, v, gE+854)
	a = m.M
	Fn12582(m, bx, b+80, b+84, b+92)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gF {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gF + 1
cN:
	ld = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[117])))
	le = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if gH == 0 {
		goto cO
	}
	lf = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, l0, gG)
	a = m.M
	ad = lf
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	gI = 124
	if ad != 0 {
		goto cQ
	}
	g = 0
	h = gI
b:
	bR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	Fn12417(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	Fn12417(m, z)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12417(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	mM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12417(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	Fn12583(m, bR, b+36, b+40, b+44)
	a = m.M
	Fn12582(m, bR, b+60, b+56, b+52)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hX {
		goto aR
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hY
	if hY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aR:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12574(m, bR, mN, mO, mP)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12473(m, bR, mQ, mR, mS)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	aG = h
aP:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = cw
	if bS == 0 {
		goto T
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h0 {
		goto T
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h1
	if h1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
T:
	if at == 0 {
		goto U
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h2 {
		goto U
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h3
	if h3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if au == 0 {
		aH = aG
		goto f
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h4 {
		aH = aG
		goto f
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h5
	if h5 != 0 {
		aH = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aH = aG
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	v = gf
	goto d
aT:
	gf = 119
	goto aS
cs:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cR
	}
	kE = m.G11
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fw, kF)
	a = m.M
	if kG == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	cy = Fn12448(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	if cy != 0 {
		Z = cy
		goto cu
	}
	v = 119
	goto d
cv:
	kK = m.Env.PyObject_GetAttr(m, Z, fx)
	a = m.M
	t = kK
	goto cw
cx:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cS
	}
	kN = m.G11
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fD, kO)
	a = m.M
	if kP == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	cB = Fn12448(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cB == 0 {
		v = cz
		goto d
	}
	a0 = cB
	goto cz
cA:
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fE {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fE + 1
cT:
	fF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fF {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fF + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	cC = 3
	cD = b + 16
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fG {
		I = av
		aa = aw
		by = cC
		bz = cD
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fH
	if fH != 0 {
		I = av
		aa = aw
		by = cC
		bz = cD
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = av
	aa = aw
	by = cC
	bz = cD
	goto K
cB:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto aU
	}
	kU = m.G11
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, fU, kV)
	a = m.M
	if kW != 0 {
		goto cV
	}
	gf = 122
	goto aS
aU:
	cG = Fn12448(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	if cG != 0 {
		ab = cG
		goto cD
	}
	v = 122
	goto d
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cE:
	k0 = m.Env.PyObject_GetAttr(m, ab, fV)
	a = m.M
	u = k0
	goto cF
cG:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f0 + 1
cW:
	f1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f1 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f1 + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	cH = 3
	cI = b + 16
	f2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f2 {
		ac = ay
		J = ax
		bA = cH
		bB = cI
		goto M
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f3
	if f3 != 0 {
		ac = ay
		J = ax
		bA = cH
		bB = cI
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ac = ay
	J = ax
	bA = cH
	bB = cI
	goto M
cM:
	k7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+84))
	if -1 < k8 {
		goto j
	}
	if -1 < gx {
		goto j
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if k9&1073741824 == 0 {
		goto j
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if la&64 == 0 {
		goto j
	}
	gy = 1
	if K == w {
		a4 = gy
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if cJ == 0 {
		goto cY
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= gz {
		goto cZ
	}
	gD = 0
c0:
	cN = gD
	goto aQ
j:
	lc = m.Env.PyErr_GivenExceptionMatches(m, K, w)
	a = m.M
	cN = lc
	goto aQ
g:
	gD = a4
	goto c0
cY:
	cM = K
c1:
	if cM == 0 {
		goto c2
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	if gC != w {
		cM = gC
		goto c1
	}
	a4 = gy
	goto g
cZ:
	cK = cJ + 16
	cL = gz + -1
c3:
	gA = *(*int32)(unsafe.Add(a, uint32(cK)))
	gB = base.B2i32(gA == w)
	if gA == w {
		a4 = gB
		goto g
	}
	if cL != 0 {
		cK = cK + 4
		cL = cL + -1
		goto c3
	}
	a4 = gB
	goto g
c2:
	lb = m.G14
	a4 = base.B2i32(w == lb)
	goto g
cO:
	lg = m.Env.PyObject_GetAttr(m, l0, gG)
	a = m.M
	ad = lg
	goto cP
cQ:
	cO = 0
	lh = m.Env.PyObject_DelItem(m, ad, l1)
	a = m.M
	if lh < cO {
		g = cO
		h = gI
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gJ {
		goto aV
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gK
	if gK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aV:
	li = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[117])))
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gM == 0 {
		goto c4
	}
	lk = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, l0, gL)
	a = m.M
	k = lk
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	gN = 125
	if k == 0 {
		g = cO
		h = gN
		goto b
	}
	lm = m.G31
	if k == lm {
		goto aW
	}
	ln = m.G30
	if k == ln {
		goto aW
	}
	lo = m.G5
	if k != lo {
		goto c6
	}
aW:
	lp = m.G31
	gQ = base.B2i32(k == lp)
c7:
	gR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gR {
		goto aX
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gS
	if gS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if gQ != 0 {
		goto V
	}
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12572(m, a5, b+52, b+56, b+60)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[111])))
	N = Fn12432(m, lr)
	a = m.M
	if N != 0 {
		goto c8
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g6 = 0
	g7 = ls
c9:
	g8 = 0
	g9 = g6
	ha = g7
da:
	Fn12417(m, g9)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	Fn12417(m, g8)
	a = m.M
	Fn12417(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	lC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12417(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	hb = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	if hb == aB {
		hc = aB
		goto db
	}
	lD = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	hc = lD
db:
	lE = m.G67
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.G25
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = Fn12481(m, hc, lH, lF)
	a = m.M
	if lI != 0 {
		goto dc
	}
	hu = aB
	hv = 127
dd:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12574(m, a5, l7, l8, l9)
	a = m.M
	g = hu
	h = hv
	goto b
c4:
	ll = m.Env.PyObject_GetAttr(m, l0, gL)
	a = m.M
	k = ll
	goto c5
c6:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gP < gO {
		g = gO
		h = gN
		goto b
	}
	gQ = gP
	goto c7
V:
	mg = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[120])))
	mh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if hC == 0 {
		goto de
	}
	mi = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, L, hB)
	a = m.M
	y = mi
df:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	bO = 131
	if y != 0 {
		goto dg
	}
	g = 0
	h = bO
	goto b
dh:
	hw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hw {
		goto aY
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hx
	if hx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aY:
	hy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hy {
		goto aZ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hz
	if hz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12417(m, ma)
	a = m.M
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hA
	mb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12417(m, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hA
	mc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12417(m, mc)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+52))
	me = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12574(m, a5, md, me, mf)
	a = m.M
	goto V
dc:
	hf = m.G1
	Fn12445(m, hf+39565, 127, hf+854)
	a = m.M
	Fn12582(m, a5, b+88, b+48, b+76)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hg + 1
di:
	hh = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[121])))
	O = Fn12432(m, lN)
	a = m.M
	if O == hh {
		cT = hh
		goto a0
	}
	lO = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[122])))
	lP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if hj == 0 {
		goto dj
	}
	lQ = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, O, hi)
	a = m.M
	E = lQ
dk:
	if E != 0 {
		goto dl
	}
	cT = O
a0:
	bN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn12417(m, cU)
	a = m.M
	Fn12417(m, cT)
	a = m.M
	Fn12417(m, cU)
	a = m.M
	Fn12583(m, bN, b+44, b+40, b+36)
	a = m.M
	Fn12582(m, bN, b+64, b+68, b+72)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hs {
		goto a1
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ht
	if ht != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn12574(m, bN, lW, lX, lY)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn12473(m, bN, lZ, l4, l5)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hu = l6
	hv = 129
	goto dd
dm:
	hd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hd {
		goto a2
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = he
	if he != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a2:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12417(m, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12417(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	lL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12417(m, lL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	goto V
c8:
	lt = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[112])))
	lu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gU == 0 {
		goto dn
	}
	lv = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, N, gT)
	a = m.M
	x = lv
do:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	if x != 0 {
		goto dp
	}
	gV = 0
	g8 = N
	g9 = gV
	ha = gV
	goto da
dn:
	lw = m.Env.PyObject_GetAttr(m, N, gT)
	a = m.M
	x = lw
	goto do
dp:
	gW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a3:
	lx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ly = m.G43
	if lx == ly {
		goto dq
	}
	ae = x
	a6 = 0
	bH = -2147483647
	bI = aU
W:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lA
	g2 = 0
	a7 = Fn12434(m, ae, bI, bH, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn12417(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g3 {
		goto a4
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g4
	if g4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g5
	if a7 != 0 {
		goto dm
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g6 = lB
	g7 = g5
	goto c9
dq:
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gY {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gY + 1
dr:
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gZ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gZ + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	cP = 2
	cQ = b + 16
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g0 {
		ae = aA
		a6 = az
		bH = cP
		bI = cQ
		goto W
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g1
	if g1 != 0 {
		ae = aA
		a6 = az
		bH = cP
		bI = cQ
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ae = aA
	a6 = az
	bH = cP
	bI = cQ
	goto W
dj:
	lR = m.Env.PyObject_GetAttr(m, O, hi)
	a = m.M
	E = lR
	goto dk
dl:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto a5
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	if hl != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	lS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lT = m.G43
	if lS == lT {
		goto dt
	}
	af = E
	ba = 0
	bK = -2147483646
	bL = aU
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lV
	bM = Fn12434(m, af, bL, bK, 0)
	a = m.M
	Fn12417(m, ba)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hq {
		goto a6
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hr
	if hr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a6:
	if bM != 0 {
		goto dh
	}
	cT = 0
	goto a0
dt:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hm {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hm + 1
du:
	hn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hn {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hn + 1
dv:
	cR = 3
	cS = b + 16
	ho = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ho {
		af = a8
		ba = a9
		bK = cR
		bL = cS
		goto X
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hp
	if hp != 0 {
		af = a8
		ba = a9
		bK = cR
		bL = cS
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	af = a8
	ba = a9
	bK = cR
	bL = cS
	goto X
de:
	mj = m.Env.PyObject_GetAttr(m, L, hB)
	a = m.M
	y = mj
	goto df
dg:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[120])))
	P = Fn12432(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	if P == 0 {
		g = y
		h = bO
		goto b
	}
	mm = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[125])))
	mn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if hE == 0 {
		goto dw
	}
	mo = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, P, hD)
	a = m.M
	ag = mo
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	if ag == 0 {
		g = y
		h = bO
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hF {
		goto a7
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hG
	if hG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a7:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hH
	hI = Fn12584(m, y, ag)
	a = m.M
	if hI < hH {
		g = y
		h = bO
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hJ {
		goto a8
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hL {
		goto a9
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hM
	if hM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hN
	if hI == hN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mq = m.G17
	if cV != mq {
		goto dz
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hO {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hO + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	ah = l1
dB:
	hP = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	cW = 132
	mI = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bc = Fn12578(m, b+16, mI+21, hQ<<25>>31+int32(uint32(hQ)>>2)&7)
	a = m.M
	if bc != 0 {
		goto dC
	}
	g = 0
	h = cW
	goto b
dw:
	mp = m.Env.PyObject_GetAttr(m, P, hD)
	a = m.M
	ag = mp
	goto dx
dy:
	mC = m.Env.PyThreadState_Get(m)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12473(m, mC, mD, mE, mF)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	g = bP
	h = 134
	goto b
dz:
	mr = m.G36
	if cV != mr {
		goto dD
	}
	ms = m.G36
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+44))
	mu = m.T0[mt].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bb = mu
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	if bb != 0 {
		ah = bb
		goto dB
	}
	g = 0
	h = 132
	goto b
dD:
	mv = m.G35
	if cV == mv {
		mw = m.G35
		mx = *(*int32)(unsafe.Add(a, uint32(mw)+44))
		my = m.T0[mx].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		bb = my
		goto ba
	}
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[128])))
	mB = m.Env.PyObject_Format(m, l1, mA)
	a = m.M
	bb = mB
	goto ba
dC:
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hR {
		goto bb
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hS
	if hS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bb:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	mJ = m.G6
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	aE = Fn12434(m, mK, b+12, -2147483647, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn12417(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	hT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hT {
		goto bc
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hU
	if hU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	if aE == 0 {
		g = aD
		h = cW
		goto b
	}
	bQ = 0
	Fn12435(m, aE, bQ, bQ, bQ)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hV {
		goto bd
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hW
	if hW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = bQ
	h = cW
	goto b
i:
	iw = m.G1
	Fn12445(m, iw+39565, 108, iw+854)
	a = m.M
	Fn12582(m, bs, b+92, b+88, b+80)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		c9 = c8
		goto dE
	}
	ix = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ix
	c9 = ix
dE:
	m4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m5 = m.G17
	if m4 != m5 {
		goto dF
	}
	if 1073741823 < c9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c9 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	be = A
dH:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	m6 = m.G6
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	bf = Fn12434(m, m7, b+20, -2147483647, iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iA {
		goto be
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iB
	if iB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
be:
	if bf == 0 {
		goto k
	}
	da = 0
	Fn12435(m, bf, da, da, da)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iC {
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iD
	if iD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	F = *(*int32)(unsafe.Add(a, uint32(iE)))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(iE))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	if F == bh {
		goto dI
	}
	m8 = m.G5
	if F != m8 {
		goto dJ
	}
dI:
	if F == 0 {
		goto Y
	}
	iF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iF {
		goto Y
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iG
	if iG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	iJ = 0
	dd = bh
	aI = iJ
	aJ = iJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	Fn12582(m, bg, b+72, b+68, b+64)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iK {
		goto bf
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iL
	if iL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	iM = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = dd
	if bZ == 0 {
		goto Z
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iN {
		goto Z
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iO
	if iO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Z:
	if aI == 0 {
		goto aa
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iP {
		goto aa
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iQ
	if iQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aa:
	if aJ == 0 {
		goto ab
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iR {
		goto ab
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iS
	if iS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b1 == 0 {
		goto bg
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if m9 == aK {
		goto bg
	}
	na = m.Env.PyException_SetTraceback(m, b1, aK)
	a = m.M
bg:
	b2 = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = b1
	if b2 == 0 {
		goto ac
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iT {
		goto ac
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iU
	if iU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ac:
	if b0 == 0 {
		goto ad
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iV {
		goto ad
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iW
	if iW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ad:
	if aK == 0 {
		goto ae
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iX {
		goto ae
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iY
	if iY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	bj = 110
	goto ce
aC:
	m2 = m.Env.PyErr_GivenExceptionMatches(m, f, ai)
	a = m.M
	if m2 != 0 {
		goto i
	}
	m3 = m.Env.PyErr_GivenExceptionMatches(m, f, l)
	a = m.M
	iv = m3
	goto cd
b9:
	iq = 1
	if f == l {
		i = iq
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if c4 == 0 {
		goto dL
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if 1 <= ir {
		goto dM
	}
	bY = 0
	goto F
cc:
	mZ = m.G14
	if ai == mZ {
		i = bd
		goto c
	}
	c3 = f
dN:
	if c3 == 0 {
		goto dO
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if ip != l {
		c3 = ip
		goto dN
	}
	i = bd
	goto c
ca:
	in = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if !(1 <= in) {
		bY = 0
		goto F
	}
	c0 = cY + 16
	c1 = in + -1
dP:
	io = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = base.B2i32(io == ai) | base.B2i32(io == l)
	if c2 != 0 {
		i = c2
		goto c
	}
	if c1 != 0 {
		c0 = c0 + 4
		c1 = c1 + -1
		goto dP
	}
	i = c2
	goto c
dO:
	m0 = m.G14
	bY = base.B2i32(l == m0)
	goto F
dL:
	c7 = f
dQ:
	if c7 == 0 {
		goto dR
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	if iu != l {
		c7 = iu
		goto dQ
	}
	i = iq
	goto c
dM:
	c5 = c4 + 16
	c6 = ir + -1
dS:
	is = *(*int32)(unsafe.Add(a, uint32(c5)))
	it = base.B2i32(is == l)
	if is == l {
		i = it
		goto c
	}
	if c6 != 0 {
		c5 = c5 + 4
		c6 = c6 + -1
		goto dS
	}
	i = it
	goto c
dR:
	m1 = m.G14
	i = base.B2i32(l == m1)
	goto c
dF:
	iy = m.Env.PyObject_Str(m, A)
	a = m.M
	if iy == 0 {
		goto k
	}
	be = iy
	goto dH
dJ:
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iH {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iH + 1
dT:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bi != 0 {
		goto dU
	}
	dc = 0
bh:
	dd = F
	aI = db
	aJ = dc
	goto dK
dU:
	iI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iI {
		dc = bi
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = iI + 1
	dc = bi
	goto bh
}
