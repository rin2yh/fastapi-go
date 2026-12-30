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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6 + 83157
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c6 + 30434
	mR = m.G10
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, c6+123345, b+96)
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
	Fn388(m, mN+83138, 1428, mN+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ + 83157
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dZ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ + 30434
	qj = m.G10
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, dZ+123345, b+128)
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
	Fn388(m, fX+83138, 1434, fX+2422)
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
	mV = Fn524(m, l3, fL, b+176, ea, b+160, l2, c5, mU+83157, ea)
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
	mQ = Fn524(m, l3, fL, b+176, d6, b+160, l2, c5, mP+83157, d6)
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
	Fn388(m, l8+83138, dU, l8+2422)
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
	Fn388(m, mg+83138, aR, mg+2422)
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
	kY = 30434
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kX + kY
	p9 = m.G25
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_Format(m, qa, kX+59554, b+80)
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
	kT = 30434
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kS + kT
	p5 = m.G25
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, kS+59554, b+32)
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
	pb = m.Env.PyErr_Format(m, pa, o8+123429, b+48)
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
	jh = 30434
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jg + jh
	pc = m.G25
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_Format(m, pd, jg+59554, b+64)
	a = m.M
	dn = n
	do = jf
	dp = eD
	goto o
dV:
	jh = 123923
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
	pw = m.Env.PyErr_Format(m, pv, pt+123429, b)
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
	jS = 30434
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jR + jS
	px = m.G25
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_Format(m, py, jR+59554, b+16)
	a = m.M
	e7 = jQ
	e8 = eU
	goto P
ec:
	jS = 123923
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
	kT = 123923
	goto cd
b9:
	kY = 123923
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
func Fn1609(m *base.Module, l0 int32) int32 {
	a := m.M
	var hI, b, hJ, ck, hK, hL, hM, cl, cm, bp, bG, cn, co, cp, cq, cr int32
	var cs, bH, hN, hO, hP, hQ, bI, ct, bJ, cu, hR, cv, bK, hS, cw, hT int32
	var cx, cy, cz, cA, cB, cC, cD, bL, y, aU, cE, cF, bM, hU, hV, am int32
	var bq, X, hW, hX, cG, cH, hY, cI, cJ, bN, aV, hZ, h0, bO, br, bP int32
	var bQ, bs, bt, bR, bS, bu, bT, h1, h2, cK, cL, bv, h3, bw, cM, cN int32
	var h4, cO, cP, bU, bx, cQ, h5, cR, cS, bV, bW, cT, cU, cV, cW, cX int32
	var bX, cY, h6, h7, h8, cZ, by, h9, c0, c1, ia, c2, ib, c3, aW, c4 int32
	var c5, c6, c7, ic, id, bY, ie, ig, ih, c8, c9, da, db, dc, dd, de int32
	var ii, ij, ik, il, bZ, im, df, in, b0, io, dg, dh, di, b1, dj, dk int32
	var b2, dl, dm, dn, do, ip, iq, ir, b3, is, it, iu, iv, b4, iw, ix int32
	var dp, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, iP, iQ, dq, iR, P, iS, dr, Y, ds, iT, dt, an, iU, iV int32
	var iW, du, dv, dw, dx, b5, iX, iY, iZ, i0, bz, i1, i2, dy, l, aX int32
	var dz, dA, dB, dC, J, dD, ao, i3, i4, i5, dE, dF, ap, i6, i7, i8 int32
	var dG, dH, aq, i9, ja, jb, dI, dJ, ar, jc, jd, je, dK, dL, as, jf int32
	var jg, jh, dM, dN, dO, dP, dQ, ji, b6, jj, Z, dR, jk, dS, at, jl int32
	var jm, jn, dT, dU, dV, dW, aY, jo, jp, jq, jr, b7, js, s, bA, dX int32
	var dY, dZ, T, d0, au, jt, ju, jv, d1, d2, av, jw, jx, jy, d3, d4 int32
	var aw, jz, jA, jB, d5, d6, ax, jC, jD, jE, d7, d8, d9, ea, b8, jF int32
	var jG, jH, aa, eb, jI, ec, ay, jJ, jK, jL, ed, ee, ef, eg, b9, jM int32
	var jN, eh, jO, ab, ei, jP, ej, az, jQ, jR, jS, ek, el, em, en, ca int32
	var jT, jU, eo, jV, ac, ep, jW, eq, aA, jX, jY, jZ, er, es, et, eu int32
	var bB, j0, j1, j2, j3, K, ev, ew, bC, ex, aB, j4, j5, j6, ey, ez int32
	var aC, j7, j8, j9, eA, eB, eC, eD, ka, kb, L, kc, kd, ke, kf, eE int32
	var eF, eG, eH, eI, eJ, cb, kg, N, eK, eL, bD, eM, aD, kh, ki, kj int32
	var eN, eO, aE, kk, kl, km, eP, eQ, eR, eS, eT, kn, ko, aZ, kp, kq int32
	var aF, eU, eV, eW, eX, kr, ks, kt, eY, eZ, e0, ku, kv, a0, kw, kx int32
	var aG, e1, e2, e3, e4, ky, kz, kA, e5, e6, e7, kB, kC, a1, kD, kE int32
	var aH, e8, e9, fa, fb, kF, kG, kH, fc, fd, fe, kI, kJ, a2, kK, kL int32
	var aI, ff, fg, fh, fi, kM, kN, kO, fj, fk, fl, kP, kQ, a3, kR, kS int32
	var aJ, fm, fn, fo, fp, kT, kU, kV, fq, fr, fs, kW, kX, a4, kY, kZ int32
	var aK, ft, fu, fv, fw, k0, k1, k2, fx, fy, k3, k4, O, a5, z, fz int32
	var k5, k6, k7, fA, k8, k9, la, fB, lb, lc, ld, a6, le, fC, lf, lg int32
	var lh, ad, li, a7, aL, fD, fE, fF, fG, fH, fI, lj, lk, ll, fJ, fK int32
	var lm, ln, D, u, a8, fL, lo, lp, lq, fM, lr, ls, lt, fN, lu, lv int32
	var lw, fO, lx, ly, lz, a9, lA, fP, lB, lC, lD, ae, lE, ba, aM, fQ int32
	var fR, fS, fT, fU, fV, lF, lG, lH, fW, fX, lI, lJ, C, p, aN, fY int32
	var lK, lL, lM, fZ, lN, lO, lP, f0, lQ, lR, lS, f1, lT, lU, lV, f2 int32
	var lW, lX, lY, bb, lZ, f3, l1, l2, l3, af, l4, bc, aO, f4, f5, f6 int32
	var f7, f8, f9, l5, l6, l7, ga, gb, l8, l9, A, U, n, gc, ma, mb int32
	var mc, gd, md, me, mf, ge, mg, mh, mi, gf, mj, mk, ml, gg, mm, mn int32
	var mo, gh, mp, mq, mr, bd, ms, gi, mt, mu, mv, ag, mw, be, aP, gj int32
	var gk, gl, gm, gn, gp, mx, my, mz, gq, gr, mA, mB, x, Q, k, gs int32
	var mC, mD, mE, gt, mF, mG, mH, gu, mI, mJ, mK, gv, mL, mM, mN, gw int32
	var mO, mP, mQ, gx, mR, mS, mT, gy, mU, mV, mW, bf, mX, gz, mY, mZ int32
	var m0, ah, m1, bg, aQ, gA, gB, gC, gD, gE, gF, m2, m3, m4, gG, gH int32
	var m5, m6, R, E, cc, gI, m7, m8, m9, gJ, na, nb, nc, bh, nd, gK int32
	var ne, nf, ng, ai, nh, bi, aR, gL, gM, gN, gO, gP, gQ, ni, nj, nk int32
	var gR, gS, F, gT, cd, gU, nl, nm, nn, gV, gW, no, np, nq, ce, bj int32
	var nr, ns, nt, nu, V, nv, bk, gX, nw, nx, ny, gY, gZ, nz, nA, S int32
	var G, cf, g0, nB, nC, nD, g1, nE, nF, nG, bl, nH, g2, nI, nJ, nK int32
	var aj, nL, bm, aS, g3, g4, g5, g6, g7, nM, nN, nO, g8, g9, B, bE int32
	var ha, nP, nQ, nR, hb, nS, nT, nU, hc, nV, nW, nX, bn, nY, hd, nZ int32
	var n0, n1, W, n2, bo, he, n3, n4, n5, hf, hg, aT, hh, n6, n7, n8 int32
	var hi, hj, hk, hl, i, j, h, hm, hn, ak, al, ho, hp, t, v, w int32
	var f, g, e, hq, hr, hs, ht, q, o, r, hu, hv, H, I, hw, hx int32
	var hy, n9, oa, ob, cg, ch, hz, hA, hB, hC, c, d, oc, hD, od, oe int32
	var ci, hE, bF, of, hF, hG, og, oh, oi, oj, ok, ol, hH, cj int32
	var om, on, oo int64
	_, _, _, _, _, _, _, _, _, _ = hR, li, lE, l4, mw, m1, nh, nv, nL, n2
	hI = m.G0
	b = hI - 256
	m.G0 = b
	hJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[22])))
	if ck == 0 {
		goto a0
	}
	if ck != l0 {
		goto a1
	}
	cj = 0
v:
	m.G0 = b + 256
	return cj
a0:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cl + 1
a2:
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[22]))) = l0
	bp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[23]))) = bp
	bG = 0
	if bp != 0 {
		goto a3
	}
	c = bG
	d = 1
a:
	oc = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[22])))
	if hD == 0 {
		goto a4
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[23])))
	if c^1|base.B2i32(oe == 0) != 0 {
		bF = hD
		goto a5
	}
	ci = m.G1
	Fn1633(m, ci+25928, d, ci+1586)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[22])))
	if hE == 0 {
		goto i
	}
	bF = hE
a5:
	of = m.G1
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[22]))) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
i:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[22])))
	if ol != 0 {
		goto a6
	}
	hH = -1
a7:
	cj = hH
	goto v
a1:
	hK = m.G1
	hL = m.G6
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+119600)
	a = m.M
	cj = -1
	goto v
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cn + 1
a8:
	co = m.G1
	cp = m.Env.PyImport_AddModuleRef(m, co+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24]))) = cp
	if cp == 0 {
		c = bG
		d = 1
		goto a
	}
	cq = m.G1
	cr = m.Env.PyImport_AddModuleRef(m, cq+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[25]))) = cr
	if cr == 0 {
		c = bG
		d = 1
		goto a
	}
	cs = 0
	bH = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[22])))
	hO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[24])))
	hP = m.Env.PyObject_SetAttrString(m, hN, bH+104650, hO)
	a = m.M
	if !(cs <= hP) {
		c = cs
		d = 1
		goto a
	}
	hQ = m.G7
	bI = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if bI&-65536 == 51314688 {
		goto a9
	}
	ct = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bI)>>(uint(ct)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ + 25933
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ + 61061
	cu = b + 48
	hR = m.Env.PyOS_snprintf(m, cu, int32(200), bJ+91543, b+ct)
	a = m.M
	cv = 1
	bK = 0
	hS = m.Env.PyErr_WarnEx(m, bK, cu, cv)
	a = m.M
	if hS < bK {
		c = bK
		d = cv
		goto a
	}
a9:
	cw = 0
	hT = m.G1
	cx = m.Env.PyTuple_New(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[26]))) = cx
	if cx == 0 {
		c = cw
		d = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyBytes_FromStringAndSize(m, cz+123923, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[27]))) = cA
	if cA == 0 {
		c = cy
		d = 1
		goto a
	}
	cB = 0
	cC = m.G1
	cD = m.Env.PyUnicode_FromStringAndSize(m, cC+123923, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[28]))) = cD
	if cD == 0 {
		c = cB
		d = 1
		goto a
	}
	bL = 0
	y = m.Env.PyBytes_FromStringAndSize(m, bL, int32(1653))
	a = m.M
	if y == bL {
		c = bL
		d = 1
		goto a
	}
	aU = y + 16
	cE = 0
	cF = cE
	bM = cE
ba:
	hU = m.G1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU+277168+bM))))
	am = cF
	bq = hV | 65280
	X = bM + 1
bb:
	if bq&1 == 0 {
		goto bc
	}
	hW = m.G1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+277168+X))))
	*(*uint8)(unsafe.Add(a, uint32(aU+am))) = uint8(hX)
	cG = 1
	bs = am + cG
	bt = X + cG
bd:
	if 1653 <= uint32(bs) {
		goto be
	}
	if bq&512 == 0 {
		cF = bs
		bM = bt
		goto ba
	}
	am = bs
	bq = int32(uint32(bq) >> 1)
	X = bt
	goto bb
be:
	if bt != 1011 {
		goto bf
	}
	bR = 0
	bS = bR
	bu = bR
	bT = bR
bg:
	h1 = m.G1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+276576+bu))))
	cK = h2 & 63
	cL = 0
	bv = m.Env.PyUnicode_DecodeUTF8(m, aU+bS, cK, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	if bv == cL {
		bw = bv
		goto w
	}
	if uint32(bT) < 32 {
		bw = bv
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bw = h3
w:
	if bw != 0 {
		goto bh
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	c = 0
	d = 1
	goto a
bc:
	cH = X + 2
	hY = m.G1
	cI = hY + 277168 + X
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	bN = cJ & 255
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cI+1))))
	if cJ <= -1 {
		goto bi
	}
	bO = cH
	br = aV
	bP = bN
y:
	bQ = br + 3
	if bQ == 0 {
		goto bj
	}
	base.MemoryCopy(m, aU+am, aU+(am-(bP+br))+-3, bQ)
bj:
	bs = bQ + am
	bt = bO
	goto bd
bi:
	if !(base.I32_extend8_s(aV) < 0) {
		bO = cH
		br = aV & 31
		bP = aV<<2&384 + bN
		goto y
	}
	hZ = m.G1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+277168+X+2))))
	bO = X + 3
	br = h0
	bP = aV<<7&16256 + bN
	goto y
z:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = hB
	d = hC
	goto a
bf:
	n9 = m.G1
	oa = m.G6
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	m.Env.PyErr_SetString(m, ob, n9+89834)
	a = m.M
	cg = 1
	ch = 0
	hz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hz {
		c = ch
		d = cg
		goto a
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hA
	if hA != 0 {
		c = ch
		d = cg
		goto a
	}
	hB = ch
	hC = cg
	goto z
bk:
	bU = cO
	bx = -52
bl:
	cQ = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+277104+bx+52))))
	cR = h5 & 31
	cS = m.Env.PyBytes_FromStringAndSize(m, aU+bU, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ+913364+bx+828))) = cS
	if cS != 0 {
		goto bm
	}
	bV = 1
	bW = 0
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		c = bW
		d = bV
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU == 0 {
		hB = bW
		hC = bV
		goto z
	}
	c = bW
	d = bV
	goto a
bh:
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h4+913364+bu+252))) = bw
	cO = bS + cK
	cP = bT + 1
	if cP != 131 {
		bS = cO
		bu = bu + 4
		bT = cP
		goto bg
	}
	goto bk
bn:
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bX = 252
bo:
	cY = 1
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+913364+bX)))
	h8 = m.Env.PyObject_Hash(m, h7)
	a = m.M
	if h8 == -1 {
		goto bp
	}
	cZ = bX + 4
	if cZ != 828 {
		bX = cZ
		goto bo
	}
	by = 0
	h9 = m.G1
	c0 = m.Env.PyLong_FromLong(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[29]))) = c0
	if c0 == by {
		c = by
		d = cY
		goto a
	}
	c1 = 1
	ia = m.G1
	c2 = m.Env.PyLong_FromLong(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[30]))) = c2
	if c2 == 0 {
		c = by
		d = c1
		goto a
	}
	ib = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ib
	c3 = 1
	aW = m.Env.PyTuple_Pack(m, c3, b)
	a = m.M
	if aW == 0 {
		goto bq
	}
	c4 = m.G1
	c5 = Fn1610(m, 0, c4+664528, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[31]))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c6 {
		bY = c5
		goto br
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7
	if c7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bs:
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[31])))
	bY = id
br:
	if bY != 0 {
		c8 = bY
		goto B
	}
bq:
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie == 0 {
		goto bt
	}
	c = c3
	d = 1
	goto a
bm:
	cV = bx + 4
	if cV != 0 {
		bU = bU + cR
		bx = cV
		goto bl
	}
	goto bn
c:
	hy = 1
	c = hy
	d = hy
	goto a
h:
	hw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hw {
		c = P
		d = H
		goto a
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hx
	if hx != 0 {
		c = P
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = P
	d = H
	goto a
e:
	hu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hu {
		goto C
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hv
	if hv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if r == 0 {
		c = P
		d = q
		goto a
	}
	H = q
	I = r
	goto h
D:
	q = hs
	o = ht
	r = 0
	goto e
b:
	hq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hq {
		goto E
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hr
	if hr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if g == 0 {
		c = P
		d = f
		goto a
	}
	hs = f
	ht = g
	goto D
g:
	f = v
	g = 0
	e = w
	goto b
F:
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if eG == 0 {
		goto k
	}
	eJ = m.G1
	oo = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oo
	cb = 0
	kg = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[33])))
	N = Fn1628(m, kg, b+48, 2, cb, cb)
	a = m.M
	if N != 0 {
		goto bu
	}
	c = 1
	d = 17
	goto a
bp:
	c = 0
	d = cY
	goto a
B:
	c9 = m.G1
	da = 0
	db = Fn1610(m, c8, c9+664616, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[34]))) = db
	if db == da {
		goto bv
	}
	dc = m.G1
	dd = 0
	de = Fn1610(m, dd, dc+664636, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[35]))) = de
	if de != 0 {
		goto bw
	}
bv:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto c
	}
bw:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij != 0 {
		goto c
	}
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik != 0 {
		goto c
	}
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto c
	}
	bZ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31])))
	df = Fn1610(m, im, bZ+665200, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[36]))) = df
	if df != 0 {
		goto bx
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto c
	}
bx:
	b0 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[31])))
	dg = 0
	dh = Fn1610(m, io, b0+665604, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[37]))) = dh
	if dh == dg {
		goto l
	}
	di = m.G1
	b1 = 0
	dj = Fn1610(m, b1, di+665624, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[38]))) = dj
	if dj == b1 {
		goto l
	}
	dk = m.G1
	b2 = 0
	dl = Fn1610(m, b2, dk+665644, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[39]))) = dl
	if dl == b2 {
		goto l
	}
	dm = m.G1
	dn = 0
	do = Fn1610(m, dn, dm+665664, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[40]))) = do
	if do != 0 {
		goto by
	}
l:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip != 0 {
		goto c
	}
by:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[41])))
	if ir == 0 {
		goto bz
	}
	b3 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[22])))
	it = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[42])))
	iu = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[43])))
	iv = m.Env.PyObject_SetAttr(m, is, it, iu)
	a = m.M
	if iv < 0 {
		goto c
	}
bz:
	b4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b4 == 0 {
		goto c
	}
	iw = m.G1
	ix = m.Env.PyDict_GetItemString(m, b4, iw+25933)
	a = m.M
	if ix != 0 {
		goto bA
	}
	dp = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[22])))
	iz = m.Env.PyDict_SetItemString(m, b4, dp+25933, iy)
	a = m.M
	if iz < 0 {
		goto c
	}
bA:
	iA = Fn1611(m)
	a = m.M
	if iA < 0 {
		goto c
	}
	iB = Fn1612(m)
	a = m.M
	if iB < 0 {
		goto c
	}
	iC = Fn1613(m)
	a = m.M
	if iC < 0 {
		goto c
	}
	iD = Fn1614(m)
	a = m.M
	if iD < 0 {
		goto c
	}
	iE = Fn1615(m)
	a = m.M
	if iE < 0 {
		goto c
	}
	iF = Fn1616(m)
	a = m.M
	if iF < 0 {
		goto c
	}
	iG = Fn1617(m)
	a = m.M
	if iG < 0 {
		goto c
	}
	iH = Fn1618(m)
	a = m.M
	if iH < 0 {
		goto c
	}
	iI = Fn1619(m)
	a = m.M
	if iI < 0 {
		goto c
	}
	iJ = Fn1620(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn1621(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn1622(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn1623(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	iN = Fn1624(m)
	a = m.M
	if iN < 0 {
		goto c
	}
	iO = Fn1625(m)
	a = m.M
	if iO < 0 {
		goto c
	}
	iP = Fn1626(m)
	a = m.M
	if iP < 0 {
		goto c
	}
	iQ = Fn1627(m)
	a = m.M
	if iQ < 0 {
		goto c
	}
	dq = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iR
	P = 1
	iS = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[45])))
	dr = 0
	Y = Fn1628(m, iS, b+48, P, dr, dr)
	a = m.M
	if Y != 0 {
		goto bB
	}
	c = P
	d = 3
	goto a
bt:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[31])))
	c8 = ih
	goto B
bB:
	ds = 3
	iT = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[44])))
	an = Fn1629(m, Y, dt)
	a = m.M
	if an == 0 {
		v = ds
		w = Y
		goto g
	}
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[23])))
	iW = m.Env.PyDict_SetItem(m, iV, dt, an)
	a = m.M
	if iW < 0 {
		f = ds
		g = an
		e = Y
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	dw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	b5 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[23])))
	iY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[46])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	i0 = m.Env.PyDict_SetItem(m, iX, iY, iZ)
	a = m.M
	if !(0 <= i0) {
		c = P
		d = 5
		goto a
	}
	bz = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = om
	i1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i1
	on = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = on
	i2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[51])))
	dy = 0
	l = Fn1628(m, i2, b+48, 5, dy, dy)
	a = m.M
	if l == 0 {
		c = P
		d = 7
		goto a
	}
	aX = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
	dA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[50])))
	dB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[49])))
	dC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[53])))
	J = 7
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[48])))
	ao = Fn1629(m, l, dD)
	a = m.M
	if ao == 0 {
		v = J
		w = l
		goto g
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[23])))
	i5 = m.Env.PyDict_SetItem(m, i4, dD, ao)
	a = m.M
	if i5 < 0 {
		f = J
		g = ao
		e = l
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	ap = Fn1629(m, l, dC)
	a = m.M
	if ap == 0 {
		v = J
		w = l
		goto g
	}
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[23])))
	i8 = m.Env.PyDict_SetItem(m, i7, dC, ap)
	a = m.M
	if i8 < 0 {
		f = J
		g = ap
		e = l
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dG {
		goto K
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dH
	if dH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	aq = Fn1629(m, l, dB)
	a = m.M
	if aq == 0 {
		v = J
		w = l
		goto g
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[23])))
	jb = m.Env.PyDict_SetItem(m, ja, dB, aq)
	a = m.M
	if jb < 0 {
		f = J
		g = aq
		e = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	ar = Fn1629(m, l, dA)
	a = m.M
	if ar == 0 {
		v = J
		w = l
		goto g
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[23])))
	je = m.Env.PyDict_SetItem(m, jd, dA, ar)
	a = m.M
	if je < 0 {
		f = J
		g = ar
		e = l
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dK {
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	if dL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	as = Fn1629(m, l, dz)
	a = m.M
	if as == 0 {
		v = J
		w = l
		goto g
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[23])))
	jh = m.Env.PyDict_SetItem(m, jg, dz, as)
	a = m.M
	if jh < 0 {
		f = J
		g = as
		e = l
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dM {
		goto N
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dN
	if dN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	dQ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ji
	b6 = 0
	jj = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[55])))
	Z = Fn1628(m, jj, b+48, 1, b6, b6)
	a = m.M
	if Z == 0 {
		c = 1
		d = 8
		goto a
	}
	dR = 8
	jk = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[54])))
	at = Fn1629(m, Z, dS)
	a = m.M
	if at == 0 {
		f = dR
		g = b6
		e = Z
		goto b
	}
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[23])))
	jn = m.Env.PyDict_SetItem(m, jm, dS, at)
	a = m.M
	if !(0 <= jn) {
		f = dR
		g = at
		e = Z
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dT {
		goto P
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dU
	if dU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	dV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dV {
		goto Q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dW
	if dW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	aY = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jr
	b7 = 0
	js = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[60])))
	s = Fn1628(m, js, b+48, 4, b7, b7)
	a = m.M
	if s == 0 {
		c = 1
		d = 9
		goto a
	}
	bA = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	dY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[58])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[57])))
	T = 9
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	au = Fn1629(m, s, d0)
	a = m.M
	if au == 0 {
		f = T
		g = b7
		e = s
		goto b
	}
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[23])))
	jv = m.Env.PyDict_SetItem(m, ju, d0, au)
	a = m.M
	if !(0 <= jv) {
		f = T
		g = au
		e = s
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d1 {
		goto R
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d2
	if d2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	av = Fn1629(m, s, dZ)
	a = m.M
	if av == 0 {
		v = T
		w = s
		goto g
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[23])))
	jy = m.Env.PyDict_SetItem(m, jx, dZ, av)
	a = m.M
	if jy < 0 {
		f = T
		g = av
		e = s
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto S
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	aw = Fn1629(m, s, dY)
	a = m.M
	if aw == 0 {
		v = T
		w = s
		goto g
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[23])))
	jB = m.Env.PyDict_SetItem(m, jA, dY, aw)
	a = m.M
	if jB < 0 {
		f = T
		g = aw
		e = s
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d5 {
		goto T
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6
	if d6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	ax = Fn1629(m, s, dX)
	a = m.M
	if ax == 0 {
		v = T
		w = s
		goto g
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[23])))
	jE = m.Env.PyDict_SetItem(m, jD, dX, ax)
	a = m.M
	if jE < 0 {
		f = T
		g = ax
		e = s
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d7 {
		goto U
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d8
	if d8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	b8 = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[62])))
	jH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[63])))
	aa = Fn1628(m, jG, b+48, 1, jH, 2)
	a = m.M
	if aa == 0 {
		c = 1
		d = 11
		goto a
	}
	eb = 11
	jI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[61])))
	ay = Fn1629(m, aa, ec)
	a = m.M
	if ay == 0 {
		v = eb
		w = aa
		goto g
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[23])))
	jL = m.Env.PyDict_SetItem(m, jK, ec, ay)
	a = m.M
	if jL < 0 {
		f = eb
		g = ay
		e = aa
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto W
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ee
	if ee != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto X
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	b9 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[65])))
	eh = 1
	jO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[66])))
	ab = Fn1628(m, jN, b+48, eh, jO, eh)
	a = m.M
	if ab == 0 {
		c = 1
		d = 12
		goto a
	}
	ei = 12
	jP = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[64])))
	az = Fn1629(m, ab, ej)
	a = m.M
	if az == 0 {
		v = ei
		w = ab
		goto g
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[23])))
	jS = m.Env.PyDict_SetItem(m, jR, ej, az)
	a = m.M
	if jS < 0 {
		f = ei
		g = az
		e = ab
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ek {
		goto Y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = el
	if el != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Y:
	em = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	ca = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[68])))
	eo = 1
	jV = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[69])))
	ac = Fn1628(m, jU, b+48, eo, jV, eo)
	a = m.M
	if ac == 0 {
		c = 1
		d = 13
		goto a
	}
	ep = 13
	jW = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[67])))
	aA = Fn1629(m, ac, eq)
	a = m.M
	if aA == 0 {
		v = ep
		w = ac
		goto g
	}
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[23])))
	jZ = m.Env.PyDict_SetItem(m, jY, eq, aA)
	a = m.M
	if jZ < 0 {
		f = ep
		g = aA
		e = ac
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto ab
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	bB = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[72])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[73])))
	K = Fn1628(m, j2, b+48, 2, j3, 1)
	a = m.M
	if K == 0 {
		c = 1
		d = 14
		goto a
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[71])))
	bC = 14
	ex = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[70])))
	aB = Fn1629(m, K, ex)
	a = m.M
	if aB == 0 {
		v = bC
		w = K
		goto g
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[23])))
	j6 = m.Env.PyDict_SetItem(m, j5, ex, aB)
	a = m.M
	if j6 < 0 {
		f = bC
		g = aB
		e = K
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto ac
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	aC = Fn1629(m, K, ew)
	a = m.M
	if aC == 0 {
		v = bC
		w = K
		goto g
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[23])))
	j9 = m.Env.PyDict_SetItem(m, j8, ew, aC)
	a = m.M
	if j9 < 0 {
		f = bC
		g = aC
		e = K
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	eC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eC {
		goto ae
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eD
	if eD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[56])))
	L = Fn1630(m, kb)
	a = m.M
	if L == 0 {
		c = 1
		d = 16
		goto a
	}
	kc = m.G31
	if L == kc {
		goto af
	}
	kd = m.G30
	if L == kd {
		goto af
	}
	ke = m.G5
	if L != ke {
		goto bC
	}
af:
	kf = m.G31
	eG = base.B2i32(L == kf)
	goto F
bC:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if eE <= eF {
		eG = eF
		goto F
	}
	f = 16
	g = eE
	e = L
	goto b
k:
	eT = 19
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[58])))
	aZ = Fn1630(m, ko)
	a = m.M
	if aZ == 0 {
		t = eT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kq
	aF = Fn1631(m, aZ, b+52, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eU {
		goto ag
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	if aF == 0 {
		t = eT
		goto f
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[23])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[74])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, aF)
	a = m.M
	if eW <= kt {
		goto bD
	}
	f = 19
	g = eW
	e = aF
	goto b
bu:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[75])))
	bD = 17
	eM = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[32])))
	aD = Fn1629(m, N, eM)
	a = m.M
	if aD == 0 {
		f = bD
		g = cb
		e = N
		goto b
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[23])))
	kj = m.Env.PyDict_SetItem(m, ki, eM, aD)
	a = m.M
	if !(0 <= kj) {
		f = bD
		g = aD
		e = N
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eN {
		goto ah
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eO
	if eO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ah:
	aE = Fn1629(m, N, eL)
	a = m.M
	if aE == 0 {
		v = bD
		w = N
		goto g
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[23])))
	km = m.Env.PyDict_SetItem(m, kl, eL, aE)
	a = m.M
	if km < 0 {
		f = bD
		g = aE
		e = N
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eP {
		goto ai
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eQ
	if eQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto k
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto k
aj:
	c = 1
	d = 27
	goto a
f:
	c = 1
	d = t
	goto a
bD:
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		goto ak
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ak:
	e0 = 20
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[58])))
	a0 = Fn1630(m, kv)
	a = m.M
	if a0 == 0 {
		t = e0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kx
	aG = Fn1631(m, a0, b+52, -2147483647)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e1 {
		goto al
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e2
	if e2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	if aG == 0 {
		t = e0
		goto f
	}
	e3 = 0
	e4 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[23])))
	kz = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[76])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, aG)
	a = m.M
	if !(e3 <= kA) {
		f = 20
		g = e3
		e = aG
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	e7 = 21
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[58])))
	a1 = Fn1630(m, kC)
	a = m.M
	if a1 == 0 {
		t = e7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kE
	aH = Fn1631(m, a1, b+52, -2147483647)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto an
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e9
	if e9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if aH == 0 {
		t = e7
		goto f
	}
	fa = 0
	fb = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[23])))
	kG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[77])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aH)
	a = m.M
	if !(fa <= kH) {
		f = 21
		g = fa
		e = aH
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fc {
		goto ao
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fd
	if fd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ao:
	fe = 22
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[58])))
	a2 = Fn1630(m, kJ)
	a = m.M
	if a2 == 0 {
		t = fe
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kL
	aI = Fn1631(m, a2, b+52, -2147483647)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	if aI == 0 {
		t = fe
		goto f
	}
	fh = 0
	fi = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[23])))
	kN = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[78])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, aI)
	a = m.M
	if !(fh <= kO) {
		f = 22
		g = fh
		e = aI
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fj {
		goto aq
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk
	if fk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	fl = 23
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[58])))
	a3 = Fn1630(m, kQ)
	a = m.M
	if a3 == 0 {
		t = fl
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kS
	aJ = Fn1631(m, a3, b+52, -2147483647)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fm {
		goto ar
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fn
	if fn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ar:
	if aJ == 0 {
		t = fl
		goto f
	}
	fo = 0
	fp = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[23])))
	kU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[79])))
	kV = m.Env.PyDict_SetItem(m, kT, kU, aJ)
	a = m.M
	if !(fo <= kV) {
		f = 23
		g = fo
		e = aJ
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fq {
		goto as
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fr
	if fr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	fs = 24
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[58])))
	a4 = Fn1630(m, kX)
	a = m.M
	if a4 == 0 {
		t = fs
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kZ
	aK = Fn1631(m, a4, b+52, -2147483647)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
at:
	if aK == 0 {
		t = fs
		goto f
	}
	fv = 0
	fw = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[23])))
	k1 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[80])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, aK)
	a = m.M
	if !(fv <= k2) {
		f = 24
		g = fv
		e = aK
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fx {
		goto au
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fy
	if fy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[59])))
	O = Fn1630(m, k4)
	a = m.M
	if O == 0 {
		goto aj
	}
	a5 = 27
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		hk = a5
		hl = O
		goto av
	}
	fz = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[81])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[82])))
	k7 = m.Env.PyDict_SetItem(m, z, k5, k6)
	a = m.M
	if k7 < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	fA = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[83])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[84])))
	la = m.Env.PyDict_SetItem(m, z, k8, k9)
	a = m.M
	if la < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	fB = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[85])))
	lc = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[86])))
	ld = m.Env.PyDict_SetItem(m, z, lb, lc)
	a = m.M
	if ld < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	a6 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[87])))
	fC = 0
	lf = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[88])))
	lg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[23])))
	lh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[89])))
	ad = Fn1632(m, a6+664384, le, fC, lf, lg, lh)
	a = m.M
	if ad == fC {
		i = a5
		j = z
		h = O
		goto d
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = z
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
	if a7 == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	aL = Fn1631(m, O, b+52, -2147483647)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fD {
		goto aw
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fE
	if fE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aw:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fF {
		goto ax
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fG
	if fG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ax:
	if aL == 0 {
		goto aj
	}
	fH = 0
	fI = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[23])))
	lk = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[87])))
	ll = m.Env.PyDict_SetItem(m, lj, lk, aL)
	a = m.M
	if fH <= ll {
		goto bE
	}
	f = 27
	g = fH
	e = aL
	goto b
j:
	ho = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ho {
		t = ak
		goto f
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hp
	if hp != 0 {
		t = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	t = ak
	goto f
d:
	hm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hm {
		goto ay
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hn
	if hn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	if j == 0 {
		t = i
		goto f
	}
	ak = i
	al = j
	goto j
av:
	i = hk
	j = 0
	h = hl
	goto d
bE:
	fJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[59])))
	D = Fn1630(m, ln)
	a = m.M
	if D == 0 {
		goto aA
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto bF
	}
	H = 33
	I = D
	goto h
aA:
	c = 1
	d = 33
	goto a
bF:
	a8 = 33
	fL = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[81])))
	lp = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[82])))
	lq = m.Env.PyDict_SetItem(m, u, lo, lp)
	a = m.M
	if lq < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fM = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[83])))
	ls = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[84])))
	lt = m.Env.PyDict_SetItem(m, u, lr, ls)
	a = m.M
	if lt < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fN = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[90])))
	lv = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[91])))
	lw = m.Env.PyDict_SetItem(m, u, lu, lv)
	a = m.M
	if lw < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fO = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[85])))
	ly = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[92])))
	lz = m.Env.PyDict_SetItem(m, u, lx, ly)
	a = m.M
	if lz < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	a9 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[87])))
	fP = 0
	lB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[88])))
	lC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[23])))
	lD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[93])))
	ae = Fn1632(m, a9+664400, lA, fP, lB, lC, lD)
	a = m.M
	if ae == fP {
		q = a8
		o = u
		r = D
		goto e
	}
	lE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ba + 1
	if ba == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	aM = Fn1631(m, D, b+52, -2147483647)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fQ {
		goto aB
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fR
	if fR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	fS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	if aM == 0 {
		goto aA
	}
	fU = 0
	fV = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[23])))
	lG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[87])))
	lH = m.Env.PyDict_SetItem(m, lF, lG, aM)
	a = m.M
	if !(fU <= lH) {
		f = 33
		g = fU
		e = aM
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fW {
		goto aD
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fX
	if fX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[59])))
	C = Fn1630(m, lJ)
	a = m.M
	if C == 0 {
		goto aE
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto bG
	}
	ak = 42
	al = C
	goto j
aE:
	c = 1
	d = 42
	goto a
bG:
	aN = 42
	fY = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[81])))
	lL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[82])))
	lM = m.Env.PyDict_SetItem(m, p, lK, lL)
	a = m.M
	if lM < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	fZ = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[83])))
	lO = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[84])))
	lP = m.Env.PyDict_SetItem(m, p, lN, lO)
	a = m.M
	if lP < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f0 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[90])))
	lR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[91])))
	lS = m.Env.PyDict_SetItem(m, p, lQ, lR)
	a = m.M
	if lS < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f1 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[94])))
	lU = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[95])))
	lV = m.Env.PyDict_SetItem(m, p, lT, lU)
	a = m.M
	if lV < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f2 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[85])))
	lX = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[96])))
	lY = m.Env.PyDict_SetItem(m, p, lW, lX)
	a = m.M
	if lY < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	bb = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[87])))
	f3 = 0
	l1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[88])))
	l2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
	l3 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[97])))
	af = Fn1632(m, bb+664416, lZ, f3, l1, l2, l3)
	a = m.M
	if af == f3 {
		i = aN
		j = C
		h = p
		goto d
	}
	l4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = p
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc + 1
	if bc == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	aO = Fn1631(m, C, b+52, -2147483647)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f4 {
		goto aF
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f5
	if f5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto aG
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aG:
	if aO == 0 {
		goto aE
	}
	f8 = 0
	f9 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[23])))
	l6 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[87])))
	l7 = m.Env.PyDict_SetItem(m, l5, l6, aO)
	a = m.M
	if !(f8 <= l7) {
		f = 42
		g = f8
		e = aO
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ga {
		goto aH
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gb
	if gb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aH:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[59])))
	A = Fn1630(m, l9)
	a = m.M
	if A == 0 {
		goto aI
	}
	U = 52
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		hs = U
		ht = A
		goto D
	}
	gc = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[81])))
	mb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[82])))
	mc = m.Env.PyDict_SetItem(m, n, ma, mb)
	a = m.M
	if mc < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gd = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[83])))
	me = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[84])))
	mf = m.Env.PyDict_SetItem(m, n, md, me)
	a = m.M
	if mf < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	ge = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[90])))
	mh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[91])))
	mi = m.Env.PyDict_SetItem(m, n, mg, mh)
	a = m.M
	if mi < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gf = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[94])))
	mk = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[95])))
	ml = m.Env.PyDict_SetItem(m, n, mj, mk)
	a = m.M
	if ml < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gg = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[98])))
	mn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[99])))
	mo = m.Env.PyDict_SetItem(m, n, mm, mn)
	a = m.M
	if mo < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gh = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[85])))
	mq = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[100])))
	mr = m.Env.PyDict_SetItem(m, n, mp, mq)
	a = m.M
	if mr < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	bd = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[87])))
	gi = 0
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[88])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	mv = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[101])))
	ag = Fn1632(m, bd+664432, ms, gi, mt, mu, mv)
	a = m.M
	if ag == gi {
		q = U
		o = A
		r = n
		goto e
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = n
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = be + 1
	if be == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	aP = Fn1631(m, A, b+52, -2147483647)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aJ:
	gl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gl {
		goto aK
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gm
	if gm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	if aP == 0 {
		goto aI
	}
	gn = 0
	gp = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[23])))
	my = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[87])))
	mz = m.Env.PyDict_SetItem(m, mx, my, aP)
	a = m.M
	if gn <= mz {
		goto bH
	}
	f = 52
	g = gn
	e = aP
	goto b
aI:
	c = 1
	d = 52
	goto a
bH:
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto aL
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gr
	if gr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aL:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[59])))
	x = Fn1630(m, mB)
	a = m.M
	if x == 0 {
		goto aM
	}
	Q = 63
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		hk = Q
		hl = x
		goto av
	}
	gs = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[81])))
	mD = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[82])))
	mE = m.Env.PyDict_SetItem(m, k, mC, mD)
	a = m.M
	if mE < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gt = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[83])))
	mG = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[84])))
	mH = m.Env.PyDict_SetItem(m, k, mF, mG)
	a = m.M
	if mH < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gu = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[90])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[91])))
	mK = m.Env.PyDict_SetItem(m, k, mI, mJ)
	a = m.M
	if mK < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gv = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[94])))
	mM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[95])))
	mN = m.Env.PyDict_SetItem(m, k, mL, mM)
	a = m.M
	if mN < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gw = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[98])))
	mP = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[99])))
	mQ = m.Env.PyDict_SetItem(m, k, mO, mP)
	a = m.M
	if mQ < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gx = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[102])))
	mS = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[103])))
	mT = m.Env.PyDict_SetItem(m, k, mR, mS)
	a = m.M
	if mT < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gy = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[85])))
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[104])))
	mW = m.Env.PyDict_SetItem(m, k, mU, mV)
	a = m.M
	if mW < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	bf = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	gz = 0
	mY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[88])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[23])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[105])))
	ah = Fn1632(m, bf+664448, mX, gz, mY, mZ, m0)
	a = m.M
	if ah == gz {
		i = Q
		j = k
		h = x
		goto d
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = k
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
	if bg == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	aQ = Fn1631(m, x, b+52, -2147483647)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gA {
		goto aN
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gB
	if gB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	gC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gC {
		goto aO
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gD
	if gD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	if aQ == 0 {
		goto aM
	}
	gE = 0
	gF = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[23])))
	m3 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[87])))
	m4 = m.Env.PyDict_SetItem(m, m2, m3, aQ)
	a = m.M
	if gE <= m4 {
		goto bI
	}
	f = 63
	g = gE
	e = aQ
	goto b
aM:
	c = 1
	d = 63
	goto a
bI:
	gG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gG {
		goto aP
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gH
	if gH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[59])))
	R = Fn1630(m, m6)
	a = m.M
	if R == 0 {
		goto aQ
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bJ
	}
	H = 76
	I = R
	goto h
aQ:
	c = 1
	d = 76
	goto a
bJ:
	cc = 76
	gI = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[106])))
	m8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[82])))
	m9 = m.Env.PyDict_SetItem(m, E, m7, m8)
	a = m.M
	if m9 < 0 {
		q = cc
		o = E
		r = R
		goto e
	}
	gJ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[85])))
	nb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[107])))
	nc = m.Env.PyDict_SetItem(m, E, na, nb)
	a = m.M
	if nc < 0 {
		q = cc
		o = E
		r = R
		goto e
	}
	bh = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[87])))
	gK = 0
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[88])))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
	ng = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[108])))
	ai = Fn1632(m, bh+664464, nd, gK, ne, nf, ng)
	a = m.M
	if ai == gK {
		q = cc
		o = E
		r = R
		goto e
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = E
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bi + 1
	if bi == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aR = Fn1631(m, R, b+52, -2147483647)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	gN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	if aR == 0 {
		goto aQ
	}
	gP = 0
	gQ = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[23])))
	nj = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[87])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, aR)
	a = m.M
	if !(gP <= nk) {
		f = 76
		g = gP
		e = aR
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gR {
		goto aT
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS
	if gS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aT:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = 1
		d = 80
		goto a
	}
	gT = 0
	cd = 80
	gU = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[106])))
	nm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[109])))
	nn = m.Env.PyDict_SetItem(m, F, nl, nm)
	a = m.M
	if nn < gT {
		f = cd
		g = gT
		e = F
		goto b
	}
	gV = 0
	gW = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[85])))
	np = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[110])))
	nq = m.Env.PyDict_SetItem(m, F, no, np)
	a = m.M
	if nq < gV {
		f = cd
		g = gV
		e = F
		goto b
	}
	ce = 0
	bj = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[87])))
	ns = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[88])))
	nt = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
	nu = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[111])))
	V = Fn1632(m, bj+664480, nr, ce, ns, nt, nu)
	a = m.M
	if V == ce {
		f = cd
		g = ce
		e = F
		goto b
	}
	nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = F
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bk + 1
	if bk == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	gX = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[23])))
	nx = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[87])))
	ny = m.Env.PyDict_SetItem(m, nw, nx, V)
	a = m.M
	if !(0 <= ny) {
		H = 80
		I = V
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto aU
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aU:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[54])))
	S = Fn1630(m, nA)
	a = m.M
	if S == 0 {
		goto aV
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto bK
	}
	ak = 96
	al = S
	goto j
aV:
	c = 1
	d = 96
	goto a
bK:
	cf = 96
	g0 = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[112])))
	nC = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[113])))
	nD = m.Env.PyDict_SetItem(m, G, nB, nC)
	a = m.M
	if nD < 0 {
		i = cf
		j = S
		h = G
		goto d
	}
	g1 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[85])))
	nF = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[114])))
	nG = m.Env.PyDict_SetItem(m, G, nE, nF)
	a = m.M
	if nG < 0 {
		i = cf
		j = S
		h = G
		goto d
	}
	bl = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[115])))
	g2 = 0
	nI = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	nK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[116])))
	aj = Fn1632(m, bl+664496, nH, g2, nI, nJ, nK)
	a = m.M
	if aj == g2 {
		i = cf
		j = S
		h = G
		goto d
	}
	nL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = G
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm + 1
	if bm == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	aS = Fn1631(m, S, b+52, -2147483647)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g3 {
		goto aW
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g4
	if g4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	g5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g5 {
		goto aX
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g6
	if g6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aX:
	if aS == 0 {
		goto aV
	}
	g7 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[23])))
	nN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[115])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, aS)
	a = m.M
	if !(0 <= nO) {
		H = 96
		I = aS
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g8 {
		goto aY
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g9
	if g9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aY:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = 1
		d = 141
		goto a
	}
	bE = 141
	ha = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[117])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[118])))
	nR = m.Env.PyDict_SetItem(m, B, nP, nQ)
	a = m.M
	if nR < 0 {
		H = bE
		I = B
		goto h
	}
	hb = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[119])))
	nT = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[120])))
	nU = m.Env.PyDict_SetItem(m, B, nS, nT)
	a = m.M
	if nU < 0 {
		H = bE
		I = B
		goto h
	}
	hc = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[85])))
	nW = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[121])))
	nX = m.Env.PyDict_SetItem(m, B, nV, nW)
	a = m.M
	if nX < 0 {
		H = bE
		I = B
		goto h
	}
	bn = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[122])))
	hd = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[88])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[123])))
	W = Fn1632(m, bn+664512, nY, hd, nZ, n0, n1)
	a = m.M
	if W == hd {
		H = bE
		I = B
		goto h
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = B
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo + 1
	if bo == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	he = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[23])))
	n4 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[122])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, W)
	a = m.M
	if !(0 <= n5) {
		ak = 141
		al = W
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hf {
		goto aZ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hg
	if hg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aZ:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	hh = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[23])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[124])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, aT)
	a = m.M
	if !(0 <= n8) {
		ak = 1
		al = aT
		goto j
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hi {
		goto i
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hj
	if hj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
a4:
	og = m.Env.PyErr_Occurred(m)
	a = m.M
	if og != 0 {
		goto i
	}
	oh = m.G1
	oi = m.G3
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	m.Env.PyErr_SetString(m, oj, oh+25928)
	a = m.M
	goto i
a6:
	hH = 0
	goto a7
}
func Fn8144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, jc, b, c, jd, je, db, jf, jg, jh, ji, dc, b5, jj, dd, jk int32
	var jl, w, jm, jn, jo, jp, de, df, dg, dh, jq, b6, di, dj, dk, jr int32
	var js, jt, ju, jv, jw, b7, dl, dm, dn, jx, jy, jz, jA, jB, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, bd, jC, jD, aH int32
	var b8, dC, dD, aI, aJ, aK, aL, aM, aN, aO, aP, dE, an, D, r, E int32
	var s, dF, dG, dH, jE, b9, Y, jF, dI, ca, dJ, cb, dK, jG, e, f int32
	var g, dL, cc, jH, dM, jI, jJ, dN, cd, jK, jL, jM, jN, dO, be, aQ int32
	var dP, ao, dQ, ap, dR, aR, bf, jO, jP, P, dS, jQ, dT, jR, dU, jS int32
	var jT, Z, dV, dW, jU, dX, dY, bg, dZ, aS, d0, ce, jV, jW, aT, cf int32
	var d1, d2, d3, cg, d4, d5, jX, d6, ch, jY, d7, jZ, j0, j1, j2, j3 int32
	var j4, j5, bh, d8, d9, j6, t, ea, eb, ec, j7, j8, aq, ed, ci, ee int32
	var ef, eg, Q, R, cj, eh, ei, ej, ek, el, j9, ka, kb, kc, kd, ke int32
	var kf, kg, em, kh, en, ck, ki, eo, kj, kk, u, cl, ep, kl, km, kn int32
	var aU, eq, cm, er, es, et, eu, ev, ew, ex, bi, ey, ez, eA, bj, eB int32
	var eC, eD, bk, eE, eF, ar, eG, as, eH, J, n, eI, ko, cn, kp, aV int32
	var eJ, eK, kq, kr, ks, eL, o, kt, ku, kv, kw, eM, kx, eN, co, eO int32
	var cp, cq, eP, eQ, cr, eR, ky, aW, eS, cs, ct, eT, kz, eU, cu, at int32
	var kA, kB, kC, bl, cv, eV, cw, eW, kD, eX, cx, eY, kE, eZ, aX, cy int32
	var kF, bm, e0, e1, kG, kH, bn, e2, e3, e4, e5, e6, e7, bo, cz, e8 int32
	var cA, kI, e9, kJ, kK, x, au, fa, fb, kL, kM, bp, fc, cB, fd, fe int32
	var ff, fg, fh, bq, fi, fj, fk, br, fl, fm, fn, bs, fo, fp, fq, bt int32
	var kN, fr, bu, bv, fs, ft, fu, fv, fw, fx, S, bw, fy, fz, fA, bx int32
	var fB, fC, fD, by, fE, fF, kO, kP, kQ, fG, cC, fH, kR, fI, cD, kS int32
	var fJ, kT, kU, y, fK, fL, fM, kV, kW, bz, fN, cE, fO, fP, fQ, fR int32
	var fS, kX, fT, cF, kY, fU, kZ, k0, z, fV, fW, fX, k1, k2, bA, fY int32
	var cG, fZ, f0, f1, f2, f3, bB, k3, k4, aY, f4, k5, f5, f6, T, aZ int32
	var bC, cH, f7, f8, aa, k6, k7, k8, k9, la, lb, v, A, f9, bD, lc int32
	var bE, bF, ga, gb, gc, gd, ge, gf, a0, gg, gh, av, gi, aw, gj, a1 int32
	var bG, ld, le, U, gk, lf, gl, lg, gm, lh, li, ab, gn, gp, lj, gq int32
	var gr, cI, gs, bH, gt, bI, lk, ll, ax, cJ, gu, gv, gw, cK, gx, gy int32
	var lm, ln, lo, gz, a2, gA, bJ, gB, gC, gD, gE, gF, gG, gH, lp, lq int32
	var lr, a3, gI, gJ, ay, gK, az, gL, bK, a4, ls, lt, V, gM, lu, gN int32
	var lv, gO, lw, lx, ac, gP, gQ, ly, gR, gS, bL, gT, cL, gU, lz, gV int32
	var cM, lA, gW, lB, lC, F, gX, gY, cN, lD, lE, a5, gZ, g0, g1, g2 int32
	var g3, g4, lF, g5, cO, lG, g6, lH, lI, K, g7, g8, cP, lJ, lK, a6 int32
	var g9, ha, hb, hc, lL, lM, aA, hd, he, lN, hf, hg, aB, a7, a8, lO int32
	var lP, cQ, hh, hi, ad, lQ, lR, lS, lT, lU, lV, a9, hj, hk, aC, hl int32
	var aD, hm, bM, ba, lW, lX, W, hn, lY, ho, lZ, hp, l3, l4, ae, hq int32
	var hr, l5, hs, ht, bN, hu, bO, hv, l6, hw, cR, l7, hx, l8, l9, L int32
	var hy, hz, bP, ma, mb, bQ, hA, hB, hC, hD, hE, mc, hF, cS, md, hG int32
	var me, mf, G, hH, hI, bR, mg, mh, bS, hJ, hK, hL, hM, hN, cT, mi int32
	var mj, X, mk, hO, ml, hP, mm, mn, af, hQ, hR, mo, hS, hT, hU, mp int32
	var hV, cU, mq, hW, mr, ms, B, bT, mt, mu, mv, mw, hX, hY, hZ, h0 int32
	var h1, h2, mx, h3, cV, my, h4, mz, mA, ag, h5, mB, mC, h6, h7, h8 int32
	var mD, h9, cW, mE, ia, mF, mG, C, ib, mH, mI, mJ, mK, ic, id, ie int32
	var ig, ih, mL, mM, aE, ii, mN, cX, cY, ij, ik, mO, mP, aF, il, mQ int32
	var cZ, c0, im, in, mR, mS, mT, io, ah, ai, ip, p, q, bb, bc, mU int32
	var c1, iq, ir, aj, mV, mW, mX, mY, mZ, m0, c2, c3, c4, c5, is, bU int32
	var it, iu, ak, iv, iw, m1, m2, aG, ix, iy, iz, iA, iB, iC, iD, c6 int32
	var iE, iF, al, bV, am, c7, iG, m3, iH, iI, bW, iJ, iK, iL, iM, iN int32
	var iO, bX, iP, iQ, h, i, j, l, k, iR, bY, iS, iT, iU, iV, iW int32
	var iX, H, I, bZ, iY, iZ, N, O, b0, i0, i1, b1, i2, i3, b2, i4 int32
	var i5, b3, i6, i7, b4, i8, i9, m4, ja, m5, jb int32
	var c8, c9, da int64
	_ = kH
	d = 0
	jc = m.G0
	b = jc - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jd {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	case 3:
		goto bd
	case 4:
		goto be
	default:
		jb = d
	}
bf:
	m.G0 = b + 80
	return jb
j:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jb = m5
	goto bf
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto j
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b0 == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i2 {
		goto w
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i3
	if i3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b3 == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	m4 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if m4 == 0 {
		goto h
	}
	ja = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, ja+84824, O, ja+1478)
	a = m.M
	goto h
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bZ == 0 {
		N = H
		O = I
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iY {
		N = H
		O = I
		goto c
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iZ
	if iZ != 0 {
		N = H
		O = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	N = H
	O = I
	goto c
a:
	iR = *(*int32)(unsafe.Add(a, uint32(h)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = l
	if bY == 0 {
		goto A
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iS {
		goto A
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iT
	if iT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iU {
		goto B
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iV
	if iV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if k == 0 {
		H = h
		I = i
		goto e
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iW {
		H = h
		I = i
		goto e
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iX
	if iX != 0 {
		H = h
		I = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = h
	I = i
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bX == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iP {
		goto C
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iQ
	if iQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
r:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iG {
		iH = c7
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iG + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iH = m3
bh:
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iH
	if bW == 0 {
		goto D
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iJ {
		goto D
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iK
	if iK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto E
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if am == 0 {
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto h
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto h
k:
	dE = l2
	an = aI
	D = aJ
	r = aK
	E = aL
	s = aM
	dF = aN
	dG = aO
	dH = aP
l:
	switch an {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	default:
	}
	Fn7923(m, dG)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gz
	Fn7923(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gz
	Fn7923(m, dF)
	a = m.M
	a2 = D
s:
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = E
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	if bJ == gB {
		goto F
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gC {
		goto F
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gD
	if gD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto G
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gF
	if gF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	gG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gG {
		goto H
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gH
	if gH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	an = 0
	D = a2
	goto l
ak:
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto al
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if dz == 0 {
		goto bm
	}
	bd = 199
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[125])))
	aH = Fn7947(m, jD)
	a = m.M
	if aH == 0 {
		N = l1
		O = bd
		goto c
	}
	b8 = 0
	Fn7992(m, aH, b8, b8, b8)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dC {
		N = l1
		O = bd
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dD
	if dD != 0 {
		N = l1
		O = bd
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	N = l1
	O = bd
	goto c
am:
	aI = 2
	aJ = dv
	aK = dw
	aL = dx
	aM = dy
	aN = d
	aO = d
	aP = d
	goto k
bn:
	aI = 4
	aJ = d
	aK = dp
	aL = ds
	aM = dr
	aN = dq
	aO = dt
	aP = du
	goto k
bo:
	aI = 1
	aJ = d
	aK = dj
	aL = di
	aM = dk
	aN = d
	aO = d
	aP = d
	goto k
be:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	da = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = da
	dr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = da
	dt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	du = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dt
	if l2 != 0 {
		goto bn
	}
	h = l1
	i = 219
	j = dp
	l = ds
	k = dr
	goto a
bd:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b7
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = c9
	dn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c9
	jy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jB
	if l2 != 0 {
		goto bp
	}
	dv = 209
	dw = dm
	dx = dl
	dy = dn
	goto am
bc:
	jq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b6
	di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = c8
	dk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c8
	js = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = js
	ju = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jv
	if l2 != 0 {
		goto bo
	}
	dv = 207
	dw = dj
	dx = di
	dy = dk
	goto am
bb:
	df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		al = dg
		bV = df
		am = dh
		goto r
	}
	h = l1
	i = 238
	j = dg
	l = df
	k = dh
	goto a
ba:
	je = m.G5
	if l2 == je {
		goto bq
	}
	db = 195
	if l2 == 0 {
		H = l1
		I = db
		goto e
	}
	jf = m.G1
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	m.Env.PyErr_SetString(m, jh, jf+78268)
	a = m.M
	H = l1
	I = db
	goto e
bq:
	ji = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[126])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if dd == 0 {
		goto br
	}
	jk = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, b5, dc)
	a = m.M
	w = jk
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if w != 0 {
		goto bt
	}
	N = l1
	O = 198
	goto c
br:
	jl = m.Env.PyObject_GetAttr(m, b5, dc)
	a = m.M
	w = jl
	goto bs
bt:
	jm = m.G31
	if w == jm {
		goto an
	}
	jn = m.G30
	if w == jn {
		goto an
	}
	jo = m.G5
	if w != jo {
		goto bu
	}
an:
	jp = m.G31
	dz = base.B2i32(w == jp)
	goto ak
bu:
	de = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= de {
		dz = de
		goto ak
	}
	H = l1
	I = 198
	goto e
bp:
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = do + 1
bv:
	aI = 3
	aJ = d
	aK = dm
	aL = dl
	aM = dn
	aN = d
	aO = d
	aP = d
	goto k
bm:
	aI = 0
	aJ = d
	aK = d
	aL = d
	aM = d
	aN = d
	aO = d
	aP = d
	goto k
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = is
	if bU == 0 {
		goto I
	}
	it = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < it {
		goto I
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iu
	if iu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	iv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iv {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = iv + 1
bw:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iw
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	aG = m.Env.PyObject_VectorcallMethod(m, m2, b+8, int32(-2147483647), iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	ix = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ix {
		goto ap
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iy
	if iy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iz
	iA = 238
	if aG == iz {
		h = l1
		i = iA
		j = e
		l = f
		k = g
		goto a
	}
	iB = Fn8133(m, l0, aG, b+76)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iC {
		goto aq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iD
	if iD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if iB == 1 {
		goto bg
	}
	if iB != 0 {
		h = l1
		i = iA
		j = e
		l = f
		k = g
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < iE {
		al = e
		bV = f
		am = g
		goto r
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = iF
	if iF != 0 {
		al = e
		bV = f
		am = g
		goto r
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	al = e
	bV = f
	am = g
	goto r
bx:
	dE = j9
	an = 3
	D = el
	goto l
J:
	an = 2
	D = c2
	r = c3
	E = c4
	s = c5
	goto l
by:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if a3 != 0 {
		goto bz
	}
	gJ = 0
	bK = gJ
	a4 = gJ
K:
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[128])))
	V = Fn7947(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	gM = 220
	if V == 0 {
		h = l1
		i = gM
		j = e
		l = f
		k = g
		goto a
	}
	lu = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[129])))
	lv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gO == 0 {
		goto bA
	}
	lw = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, V, gN)
	a = m.M
	ac = lw
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	if ac == 0 {
		h = l1
		i = gM
		j = e
		l = f
		k = g
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gP {
		goto ar
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gQ
	if gQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ly = Fn7993(m, a4, ac)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gR {
		goto as
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gS
	if gS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn7987(m, l1, a4, a3, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if ly == bL {
		goto bC
	}
	gT = m.G1
	Fn7957(m, gT+84796, 203, gT+1478)
	a = m.M
	Fn8136(m, l1, b+64, b+68, b+72)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gU + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cL
	lz = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[130])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lA = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if gW == 0 {
		goto bE
	}
	lB = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, cM, gV)
	a = m.M
	F = lB
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	gX = 221
	if F == 0 {
		aB = gX
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gY {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gY + 1
bG:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[131])))
	a5 = m.Env.PyObject_VectorcallMethod(m, lE, b+8, int32(-2147483647), cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn7923(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	gZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gZ {
		goto at
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g0
	if g0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g1
	if a5 == g1 {
		aB = gX
		goto m
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g2 {
		goto au
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g3
	if g3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g4
	lF = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[132])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lG = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if g6 == g4 {
		goto bH
	}
	lH = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, cO, g5)
	a = m.M
	K = lH
bI:
	g7 = 222
	if K == 0 {
		aB = g7
		goto m
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g8 + 1
bJ:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[131])))
	a6 = m.Env.PyObject_VectorcallMethod(m, lK, b+8, int32(-2147483647), cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn7923(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	g9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	if a6 == 0 {
		aB = g7
		goto m
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hb {
		goto aw
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hc
	if hc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aw:
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[125])))
	aA = Fn7947(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	hd = 223
	if aA == 0 {
		aB = hd
		goto m
	}
	he = 0
	lN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn7992(m, aA, he, he, lN)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hf {
		goto ax
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hg
	if hg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aB = hd
m:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	Fn7923(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	lO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7923(m, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	lP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7923(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn8145(m, a7, b+16, b+20, b+24)
	a = m.M
	Fn8136(m, a7, b+44, b+48, b+52)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hh {
		goto ay
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hi
	if hi != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ay:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8142(m, a7, lQ, lR, lS)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7987(m, a7, lT, lU, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	h = a7
	i = aB
	j = e
	l = f
	k = g
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	lp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lr
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto j
bL:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if a0 != 0 {
		goto bM
	}
	gh = 0
	a1 = gh
	bG = gh
L:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[128])))
	U = Fn7947(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	gk = 218
	if U == 0 {
		h = l1
		i = gk
		j = e
		l = f
		k = g
		goto a
	}
	lf = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[133])))
	lg = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if gm == 0 {
		goto bN
	}
	lh = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, U, gl)
	a = m.M
	ab = lh
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if ab == 0 {
		h = l1
		i = gk
		j = e
		l = f
		k = g
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lj = Fn7993(m, a1, ab)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gq {
		goto aA
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gr
	if gr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	Fn7987(m, l1, a1, a0, bG)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	if lj == cI {
		goto by
	}
	gs = m.G1
	Fn7957(m, gs+84796, 203, gs+1478)
	a = m.M
	Fn8136(m, l1, b+64, b+68, b+72)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gt {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gt + 1
bP:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[127])))
	ax = m.Env.PyObject_VectorcallMethod(m, ll, b+8, int32(-2147483647), bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	Fn7923(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	cJ = 219
	if ax == bI {
		h = l1
		i = cJ
		j = e
		l = f
		k = g
		goto a
	}
	gu = Fn8133(m, l0, ax, b+76)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gv {
		goto aB
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gw
	if gw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if gu == 1 {
		goto bK
	}
	if gu != 0 {
		h = l1
		i = cJ
		j = e
		l = f
		k = g
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = 4
	D = cJ
	r = e
	E = f
	s = g
	dF = lm
	dG = lo
	dH = ln
	goto l
d:
	f9 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(f9)))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f9))) = lc
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bD == 0 {
		goto M
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ga {
		goto M
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gb
	if gb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	if bF == 0 {
		goto N
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gc {
		goto N
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gd
	if gd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
N:
	if bE == 0 {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h = v
	i = A
	j = r
	l = E
	k = s
	goto a
bQ:
	kO = m.G67
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = Fn8141(m, l1, kP)
	a = m.M
	if kQ == 0 {
		v = l1
		A = Q
		goto d
	}
	fG = m.G1
	Fn7957(m, fG+84796, Q, fG+1478)
	a = m.M
	Fn8136(m, l1, b+56, b+60, b+40)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fH + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cC
	kR = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[130])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if fJ == 0 {
		goto bS
	}
	kT = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, cD, fI)
	a = m.M
	y = kT
bT:
	fK = 213
	if y == 0 {
		T = fK
		goto f
	}
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fL {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fL + 1
bU:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fM
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	bz = m.Env.PyObject_VectorcallMethod(m, kW, b+8, int32(-2147483647), fM)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		goto O
	}
	cE = fN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		fP = cE
		goto bV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO
bV:
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if bz == 0 {
		T = fK
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fR {
		goto aD
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fS
	if fS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aD:
	kX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[132])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fU == 0 {
		goto bW
	}
	kZ = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, cF, fT)
	a = m.M
	z = kZ
bX:
	fV = 214
	if z == 0 {
		T = fV
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fW {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fW + 1
bY:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fX
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	bA = m.Env.PyObject_VectorcallMethod(m, k2, b+8, int32(-2147483647), fX)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto P
	}
	cG = fY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		f0 = cG
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ
bZ:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if bA == 0 {
		T = fV
		goto f
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f2 {
		goto aE
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f3
	if f3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aE:
	bB = 215
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[125])))
	aY = Fn7947(m, k4)
	a = m.M
	if aY == 0 {
		T = bB
		goto f
	}
	f4 = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn7992(m, aY, f4, f4, k5)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f5 {
		T = bB
		goto f
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f6
	if f6 != 0 {
		T = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	T = bB
f:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	Fn7923(m, bC)
	a = m.M
	Fn7923(m, bC)
	a = m.M
	Fn7923(m, bC)
	a = m.M
	Fn8145(m, aZ, b+24, b+20, b+16)
	a = m.M
	Fn8136(m, aZ, b+36, b+32, b+28)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aF:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn8142(m, aZ, k6, k7, k8)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	la = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7987(m, aZ, k9, la, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	v = aZ
	A = T
	goto d
n:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto Q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fy {
		goto Q
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz
	if fz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
Q:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == fA {
		goto R
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto R
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	if fC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
R:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == fD {
		a2 = S
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fE {
		a2 = S
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fF
	if fF != 0 {
		a2 = S
		goto s
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a2 = S
	goto s
t:
	eI = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[134])))
	cn = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[135])))
	kp = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cn, kp)
	a = m.M
	if aV == 0 {
		goto b0
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eJ {
		o = aV
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eJ + 1
	o = aV
aG:
	if n == o {
		bm = 1
		goto S
	}
	kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+84))
	if -1 < ku {
		goto T
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if kv&64 == 0 {
		goto T
	}
	kw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kw)+84))
	if -1 < eM {
		goto aH
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if kx&64 == 0 {
		goto aH
	}
	eN = 1
	if n == o {
		aW = eN
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if co == 0 {
		goto b1
	}
	eO = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if 1 <= eO {
		goto b2
	}
	eS = 0
b3:
	bm = eS
S:
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto aI
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	if R == 0 {
		goto aJ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if kG == J {
		goto aJ
	}
	kH = m.Env.PyException_SetTraceback(m, R, J)
	a = m.M
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = R
	if bn == 0 {
		goto U
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e2 {
		goto U
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e3
	if e3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if J == 0 {
		goto W
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e6 {
		goto W
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e7
	if e7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	if bm == bo {
		goto bQ
	}
	cz = m.G1
	Fn7957(m, cz+84796, Q, cz+1478)
	a = m.M
	Fn8136(m, l1, b+40, b+60, b+56)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[130])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kI = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if e9 == 0 {
		goto b4
	}
	kJ = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, cA, e8)
	a = m.M
	x = kJ
b5:
	au = 211
	if x == 0 {
		v = l1
		A = au
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fa + 1
b6:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	bp = m.Env.PyObject_VectorcallMethod(m, kM, b+8, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fc {
		goto X
	}
	cB = fc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	if cB != 0 {
		fe = cB
		goto b7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fd {
		goto X
	}
	fe = fd
b7:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ff
	if ff != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if bp == 0 {
		v = l1
		A = au
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fg {
		goto aK
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fh
	if fh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == 0 {
		goto Y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
Y:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fk
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if br == fk {
		goto Z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fl {
		goto Z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fm
	if fm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
Z:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bs == fn {
		goto aa
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aa:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(fq)))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fq))) = kN
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bt == fr {
		goto ab
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fs {
		goto ab
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ft
	if ft != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ab:
	if bv == 0 {
		goto ac
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fu {
		goto ac
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fv
	if fv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	if bu == 0 {
		S = au
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fw {
		S = au
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fx
	if fx != 0 {
		S = au
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	S = au
	goto n
b8:
	ar = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	eG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eG {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eG + 1
b9:
	as = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	if as != 0 {
		goto ca
	}
	J = 0
	n = ar
	goto t
bl:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dE
	Fn7923(m, kg)
	a = m.M
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	kh = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[130])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if eo == em {
		goto cb
	}
	kj = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, ck, en)
	a = m.M
	u = kj
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	cl = 217
	if u == 0 {
		v = l1
		A = cl
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ep + 1
cd:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kl
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	aU = m.Env.PyObject_VectorcallMethod(m, kn, b+8, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if eq < 1073741824 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
ad:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eu
	if aU == eu {
		v = l1
		A = cl
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ev {
		goto aL
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ew
	if ew != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi == ex {
		goto ae
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ae:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	bj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bj == eA {
		goto af
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
af:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bk == eD {
		goto ag
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	S = cl
	goto n
cf:
	ei = Fn8133(m, l0, aq, b+76)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ej {
		goto aM
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ek
	if ek != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	if ei == 1 {
		goto cg
	}
	el = 209
	if ei != 0 {
		c2 = el
		c3 = r
		c4 = E
		c5 = s
		goto J
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bx
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	if R != 0 {
		goto b8
	}
	eh = 0
	J = eh
	n = eh
	goto t
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	ea = 209
	if t == 0 {
		Q = ea
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eb + 1
ch:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ec
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	aq = m.Env.PyObject_VectorcallMethod(m, j8, b+8, int32(-2147483647), ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if ed < 1073741824 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aq != 0 {
		goto cf
	}
	Q = ea
	goto i
cj:
	j6 = m.Env.PyObject_GetAttr(m, ch, d6)
	a = m.M
	t = j6
	goto aN
bk:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bh == 0 {
		Q = D
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d8 {
		Q = D
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d9
	if d9 != 0 {
		Q = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	Q = D
	goto i
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
bj:
	jX = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[138])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jY = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if d7 == 0 {
		goto cj
	}
	jZ = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, ch, d6)
	a = m.M
	t = jZ
	goto aN
bi:
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = jE
cl:
	Y = *(*int32)(unsafe.Add(a, uint32(b9)))
	if Y == 0 {
		goto cm
	}
	jF = m.G5
	if Y != jF {
		goto cn
	}
cm:
	dI = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dI != 0 {
		b9 = dI
		goto cl
	}
	ca = 0
	e = ca
	f = ca
	g = ca
co:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(jH)+64))
	if dM == 0 {
		goto cp
	}
	jI = m.G1
	jJ = m.Env.Py_EnterRecursiveCall(m, jI+19374)
	a = m.M
	if jJ != 0 {
		goto u
	}
	dN = 0
	cd = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, cc, dL, dN)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cd == dN {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	is = cd
	goto ao
cn:
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dJ {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ + 1
cr:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dK {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dK + 1
cs:
	jG = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	e = cb
	f = Y
	g = jG
	goto co
u:
	be = 0
	Fn7923(m, be)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	if aQ != 0 {
		goto ct
	}
	dP = 0
	aR = dP
	bf = dP
ai:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[128])))
	P = Fn7947(m, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	dS = 204
	if P == 0 {
		h = l1
		i = dS
		j = e
		l = f
		k = g
		goto a
	}
	jQ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[139])))
	jR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if dU == 0 {
		goto cu
	}
	jS = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, P, dT)
	a = m.M
	Z = jS
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	if Z == 0 {
		h = l1
		i = dS
		j = e
		l = f
		k = g
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dV {
		goto aO
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dW
	if dW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jU = Fn7993(m, aR, Z)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn7987(m, l1, aR, aQ, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	if jU == bg {
		goto bL
	}
	dZ = m.G1
	Fn7957(m, dZ+84796, 203, dZ+1478)
	a = m.M
	Fn8136(m, l1, b+64, b+68, b+72)
	a = m.M
	Fn8140(m, l1, b+52, b+48, b+44)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	d0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d0 + 1
cw:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[127])))
	aT = m.Env.PyObject_VectorcallMethod(m, jW, b+8, int32(-2147483647), ce)
	a = m.M
	Fn7923(m, aS)
	a = m.M
	cf = 207
	if aT == ce {
		c2 = cf
		c3 = e
		c4 = f
		c5 = g
		goto J
	}
	d1 = Fn8133(m, l0, aT, b+76)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d2 {
		goto aQ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d3
	if d3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aQ:
	if d1 == 1 {
		goto ck
	}
	if d1 != 0 {
		c2 = cf
		c3 = e
		c4 = f
		c5 = g
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < d4 {
		goto aR
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = d5
	if d5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	an = 1
	D = cf
	r = e
	E = f
	s = g
	goto l
cp:
	dO = m.Env.PyObject_Call(m, cc, dL, int32(0))
	a = m.M
	if dO != 0 {
		is = dO
		goto ao
	}
	goto u
cq:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK != 0 {
		goto u
	}
	jL = m.G1
	jM = m.G12
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	m.Env.PyErr_SetString(m, jN, jL+55649)
	a = m.M
	goto u
ct:
	ao = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ + 1
cx:
	ap = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	if ap == 0 {
		aR = ao
		bf = 0
		goto ai
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		aR = ao
		bf = ap
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR + 1
	aR = ao
	bf = ap
	goto ai
cu:
	jT = m.Env.PyObject_GetAttr(m, P, dT)
	a = m.M
	Z = jT
	goto cv
ci:
	ci = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ef = ci
cz:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto ah
cy:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto ah
	}
	ef = ee
	goto cz
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	ka = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kf
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto j
cb:
	kk = m.Env.PyObject_GetAttr(m, ck, en)
	a = m.M
	u = kk
	goto cc
ce:
	cm = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	es = cm
cB:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = et
	if et != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto ad
cA:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < er {
		goto ad
	}
	es = er
	goto cB
ca:
	eH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eH {
		J = as
		n = ar
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eH + 1
	J = as
	n = ar
	goto t
T:
	kF = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	bm = kF
	goto S
aH:
	if eM&67108864 == 0 {
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= cs {
		goto cC
	}
	cy = 0
aS:
	bm = cy
	goto S
cD:
	v = l1
	A = 210
	goto d
b0:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto aT
	}
	kq = m.G11
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, eK, kr)
	a = m.M
	if ks != 0 {
		goto cE
	}
	v = l1
	A = 210
	goto d
aT:
	eL = Fn7960(m, cn)
	a = m.M
	if eL == 0 {
		goto cD
	}
	o = eL
	goto aG
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
o:
	eS = aW
	goto b3
b1:
	cr = n
cF:
	if cr == 0 {
		goto cG
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eR != o {
		cr = eR
		goto cF
	}
	aW = eN
	goto o
b2:
	cp = co + 16
	cq = eO + -1
cH:
	eP = *(*int32)(unsafe.Add(a, uint32(cp)))
	eQ = base.B2i32(eP == o)
	if eP == o {
		aW = eQ
		goto o
	}
	if cq != 0 {
		cp = cp + 4
		cq = cq + -1
		goto cH
	}
	aW = eQ
	goto o
cG:
	ky = m.G14
	aW = base.B2i32(o == ky)
	goto o
cC:
	ct = o + 16
	eT = cs
cI:
	kz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if n == kz {
		goto cJ
	}
	eU = eT + -1
	if eU != 0 {
		ct = ct + 4
		eT = eU
		goto cI
	}
	cu = 0
cK:
	at = *(*int32)(unsafe.Add(a, uint32(o+16+cu<<2)))
	kA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < kB {
		goto p
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if kC&64 == 0 {
		goto p
	}
	bl = 1
	if n == at {
		aX = bl
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cv == 0 {
		goto cL
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if eV < 1 {
		goto p
	}
	cw = cv + 16
	eW = eV
cM:
	kD = *(*int32)(unsafe.Add(a, uint32(cw)))
	if kD == at {
		aX = bl
		goto q
	}
	eX = eW + -1
	if eX == 0 {
		goto p
	}
	cw = cw + 4
	eW = eX
	goto cM
cJ:
	cy = 1
	goto aS
q:
	cy = aX
	goto aS
cN:
	aX = 0
	goto q
p:
	eZ = cu + 1
	if eZ != cs {
		cu = eZ
		goto cK
	}
	goto cN
cL:
	cx = n
cO:
	if cx == 0 {
		goto cP
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if eY != at {
		cx = eY
		goto cO
	}
	aX = bl
	goto q
cP:
	kE = m.G14
	if at == kE {
		aX = bl
		goto q
	}
	goto p
b4:
	kK = m.Env.PyObject_GetAttr(m, cA, e8)
	a = m.M
	x = kK
	goto b5
bS:
	kU = m.Env.PyObject_GetAttr(m, cD, fI)
	a = m.M
	y = kU
	goto bT
bW:
	k0 = m.Env.PyObject_GetAttr(m, cF, fT)
	a = m.M
	z = k0
	goto bX
bM:
	av = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	gi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gi {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gi + 1
cQ:
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	if aw == 0 {
		a1 = av
		bG = 0
		goto L
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gj {
		a1 = av
		bG = aw
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gj + 1
	a1 = av
	bG = aw
	goto L
bN:
	li = m.Env.PyObject_GetAttr(m, U, gl)
	a = m.M
	ab = li
	goto bO
bz:
	ay = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	gK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gK {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gK + 1
cR:
	az = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	if az == 0 {
		bK = 0
		a4 = ay
		goto K
	}
	gL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gL {
		bK = az
		a4 = ay
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gL + 1
	bK = az
	a4 = ay
	goto K
bA:
	lx = m.Env.PyObject_GetAttr(m, V, gN)
	a = m.M
	ac = lx
	goto bB
bC:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	if a9 != 0 {
		goto cS
	}
	hk = 0
	bM = hk
	ba = hk
aj:
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[128])))
	W = Fn7947(m, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	hn = 224
	if W == 0 {
		h = l1
		i = hn
		j = e
		l = f
		k = g
		goto a
	}
	lY = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[140])))
	lZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if hp == 0 {
		goto cT
	}
	l3 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, W, ho)
	a = m.M
	ae = l3
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	if ae == 0 {
		h = l1
		i = hn
		j = e
		l = f
		k = g
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hq {
		goto aU
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hr
	if hr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l5 = Fn7993(m, ba, ae)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto aV
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	Fn7987(m, l1, ba, a9, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	if l5 != 0 {
		goto cV
	}
	h = l1
	i = 203
	j = e
	l = f
	k = g
	goto a
bE:
	lC = m.Env.PyObject_GetAttr(m, cM, gV)
	a = m.M
	F = lC
	goto bF
bH:
	lI = m.Env.PyObject_GetAttr(m, cO, g5)
	a = m.M
	K = lI
	goto bI
cS:
	aC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	hl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hl {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hl + 1
cW:
	aD = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	if aD == 0 {
		bM = 0
		ba = aC
		goto aj
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		bM = aD
		ba = aC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hm + 1
	bM = aD
	ba = aC
	goto aj
cT:
	l4 = m.Env.PyObject_GetAttr(m, W, ho)
	a = m.M
	ae = l4
	goto cU
cV:
	hu = m.G1
	Fn7957(m, hu+84796, 203, hu+1478)
	a = m.M
	Fn8136(m, l1, b+64, b+68, b+72)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hv {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hv + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	l6 = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[130])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l7 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if hx == 0 {
		goto cY
	}
	l8 = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, cR, hw)
	a = m.M
	L = l8
cZ:
	hy = 225
	if L != 0 {
		goto c0
	}
	p = 0
	q = hy
b:
	bb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn7923(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	Fn7923(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	mU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7923(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn8145(m, bb, b+52, b+48, b+44)
	a = m.M
	Fn8136(m, bb, b+24, b+20, b+16)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iq {
		goto aW
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ir
	if ir != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aW:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	mV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8142(m, bb, mV, mW, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn7987(m, bb, mY, mZ, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	h = bb
	i = q
	j = e
	l = f
	k = g
	goto a
cY:
	l9 = m.Env.PyObject_GetAttr(m, cR, hw)
	a = m.M
	L = l9
	goto cZ
c0:
	hz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hz {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hz + 1
c1:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[131])))
	bQ = m.Env.PyObject_VectorcallMethod(m, mb, b+8, int32(-2147483647), bP)
	a = m.M
	Fn7923(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bP
	hA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hA {
		goto aX
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hB
	if hB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	if bQ == 0 {
		p = bP
		q = hy
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hC {
		goto aY
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hD
	if hD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aY:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hE
	mc = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[132])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	md = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if hG == hE {
		goto c2
	}
	me = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, cS, hF)
	a = m.M
	G = me
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	hH = 226
	if G != 0 {
		goto c4
	}
	p = 0
	q = hH
	goto b
c2:
	mf = m.Env.PyObject_GetAttr(m, cS, hF)
	a = m.M
	G = mf
	goto c3
c4:
	hI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hI {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hI + 1
c5:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[131])))
	bS = m.Env.PyObject_VectorcallMethod(m, mh, b+8, int32(-2147483647), bR)
	a = m.M
	Fn7923(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR
	hJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hJ {
		goto aZ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hK
	if hK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hL
	if bS == hL {
		p = bR
		q = hH
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hM {
		goto a0
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hN
	if hN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cT = 227
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[128])))
	X = Fn7947(m, mj)
	a = m.M
	if X == 0 {
		p = 0
		q = cT
		goto b
	}
	mk = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[141])))
	ml = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if hP == 0 {
		goto c6
	}
	mm = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, X, hO)
	a = m.M
	af = mm
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if af == 0 {
		p = X
		q = cT
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hQ {
		goto a1
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hR
	if hR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hS = m.Env.PyObject_IsInstance(m, mo, af)
	a = m.M
	if hS != -1 {
		goto c8
	}
	p = 0
	q = cT
	goto b
c6:
	mn = m.Env.PyObject_GetAttr(m, X, hO)
	a = m.M
	af = mn
	goto c7
c8:
	hT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a2:
	if hS != 0 {
		goto a3
	}
	mp = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[142])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if hW == 0 {
		goto c9
	}
	mr = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, cU, hV)
	a = m.M
	B = mr
da:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	bT = 228
	if B != 0 {
		goto db
	}
	p = 0
	q = bT
	goto b
g:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = ip
	p = ip
	q = ah
	goto b
a4:
	mR = m.Env.PyThreadState_Get(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7987(m, mR, mS, bO, mT)
	a = m.M
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = io
	ah = 235
	ai = b + 72
	goto g
a3:
	mD = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[143])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if ia == 0 {
		goto dc
	}
	mF = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, cW, h9)
	a = m.M
	C = mF
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	ib = 230
	if C != 0 {
		goto de
	}
	p = 0
	q = ib
	goto b
c9:
	ms = m.Env.PyObject_GetAttr(m, cU, hV)
	a = m.M
	B = ms
	goto da
db:
	mt = m.G31
	if B == mt {
		goto a5
	}
	mu = m.G30
	if B == mu {
		goto a5
	}
	mv = m.G5
	if B != mv {
		goto df
	}
a5:
	mw = m.G31
	hZ = base.B2i32(B == mw)
dg:
	h0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h0 {
		goto a6
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h1
	if h1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a6:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h2
	if hZ == h2 {
		goto a4
	}
	mx = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[142])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	my = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if h4 == 0 {
		goto dh
	}
	mz = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, cV, h3)
	a = m.M
	ag = mz
di:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	if ag != 0 {
		goto dj
	}
	p = 0
	q = bT
	goto b
df:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hY < hX {
		p = hX
		q = bT
		goto b
	}
	hZ = hY
	goto dg
dh:
	mA = m.Env.PyObject_GetAttr(m, cV, h3)
	a = m.M
	ag = mA
	goto di
dj:
	h5 = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[144])))
	h6 = m.Env.PySequence_Contains(m, ag, mC)
	a = m.M
	if h6 < h5 {
		p = h5
		q = bT
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h7 {
		goto a7
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h8
	if h8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if h6 != 1 {
		goto a4
	}
	goto a3
dc:
	mG = m.Env.PyObject_GetAttr(m, cW, h9)
	a = m.M
	C = mG
	goto dd
de:
	mH = m.G31
	if C == mH {
		goto a8
	}
	mI = m.G30
	if C == mI {
		goto a8
	}
	mJ = m.G5
	if C != mJ {
		goto dk
	}
a8:
	mK = m.G31
	ie = base.B2i32(C == mK)
dl:
	ig = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ig {
		goto a9
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ih
	if ih != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	if ie == 0 {
		goto dm
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[125])))
	aE = Fn7947(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	if aE != 0 {
		goto dn
	}
	p = 0
	q = 231
	goto b
dk:
	ic = 0
	id = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if id < ic {
		p = ic
		q = ib
		goto b
	}
	ie = id
	goto dl
dm:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[135])))
	aF = Fn7947(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF != 0 {
		goto do
	}
	p = 0
	q = 233
	goto b
dn:
	ii = 0
	mN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn7992(m, aE, ii, ii, mN)
	a = m.M
	cX = 231
	cY = b + 40
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ij {
		ah = cX
		ai = cY
		goto g
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ik
	if ik != 0 {
		ah = cX
		ai = cY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ah = cX
	ai = cY
	goto g
do:
	il = 0
	mQ = m.G5
	Fn7992(m, aF, il, il, mQ)
	a = m.M
	cZ = 233
	c0 = b + 40
	im = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < im {
		ah = cZ
		ai = c0
		goto g
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = in
	if in != 0 {
		ah = cZ
		ai = c0
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ah = cZ
	ai = c0
	goto g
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
	nX = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[148])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 48056
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 30434
	ke = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto bP
	}
	d9 = aO + 6331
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
	kh = m.Env.PyErr_Format(m, kg, aO+123345, b)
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
	Fn8947(m, j1+48036, 102, j1+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 48056
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 30434
	nU = m.G10
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, co+123345, b+32)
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
	ki = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[149])))
	cR = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[150])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[151])))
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
	Fn8947(m, jn+48036, cb, jn+967)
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
	j4 = Fn9245(m, l3, l1+l2<<2, b+64, cE, b+96, l2, cw, j3+48056, cE)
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
	bv = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[152])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[152])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[152])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[152])))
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
	d9 = aO + 7301
	goto bQ
bR:
	ea = 5
	goto bS
b:
	js = m.G1
	Fn8947(m, js+48036, r, js+967)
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
	ep = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[152])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[149])))
	cT = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[150])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[153])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[154])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[149])))
	cW = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[150])))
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
	kD = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[149])))
	cV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[150])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[155])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[149])))
	bD = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[150])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[153])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[152])))
	fP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fP {
		bE = c0
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fP + 1
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[152])))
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
	mj = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[149])))
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[150])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[156])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[157])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[149])))
	cZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[150])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[155])))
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
	af = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[158])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[159])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[152])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f2 {
		bF = c4
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f2 + 1
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[152])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[152])))
	gp = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gp {
		bI = c9
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gp + 1
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[152])))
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
	ms = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[149])))
	db = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[150])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[160])))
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
	Fn8947(m, i8+48036, bb, i8+967)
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
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[161])))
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
	mM = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[149])))
	de = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[150])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[162])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[149])))
	dc = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[163])))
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
	mZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[165])))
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
	m8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[149])))
	dk = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[150])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[151])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[149])))
	do = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[150])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[162])))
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
	nj = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[149])))
	dn = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[163])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[159])))
	ih = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ih {
		ii = dp
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ih + 1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[159])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[159])))
	it = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < it {
		iu = dq
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = it + 1
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[159])))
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
func Fn12227(m *base.Module) int32 {
	a := m.M
	var aA, b, O, c, l, aB, aC, aD, aE, aF, aG, P, d, aH, aI, aJ int32
	var aK, aL, aM, aN, Q, s, aO, aP, aQ, aR, aS, R, t, aT, aU, aV int32
	var aW, aX, S, n, aY, aZ, a0, a1, a2, a3, T, u, a4, a5, a6, a7 int32
	var a8, U, v, a9, ba, bb, bc, bd, V, w, be, bf, bg, bh, bi, W int32
	var x, bj, bk, bl, bm, bn, X, e, bo, bp, bq, br, bs, bt, bu, Y int32
	var y, bv, bw, bx, by, bz, Z, z, bA, bB, bC, bD, bE, aa, o, bF int32
	var bG, bH, bI, bJ, bK, ab, f, bL, bM, bN, bO, bP, bQ, bR, ac, A int32
	var bS, bT, bU, bV, bW, ad, B, bX, bY, bZ, b0, b1, ae, C, b2, b3 int32
	var b4, b5, b6, af, g, b7, b8, b9, ca, cb, cc, cd, ag, D, ce, cf int32
	var cg, ch, ci, ah, E, cj, ck, cl, cm, cn, ai, F, co, cp, cq, cr int32
	var cs, aj, p, ct, cu, cv, cw, cx, cy, ak, q, cz, cA, cB, cC, cD int32
	var cE, al, G, cF, cG, cH, cI, cJ, am, H, cK, cL, cM, cN, cO, an int32
	var h, cP, cQ, cR, cS, cT, cU, cV, ao, i, cW, cX, cY, cZ, c0, c1 int32
	var c2, ap, r, c3, c4, c5, c6, c7, c8, aq, I, c9, da, db, dc, dd int32
	var ar, j, de, df, dg, dh, di, dj, dk, as, k, dl, dm, dn, do, dp int32
	var dq, dr, at, J, ds, dt, du, dv, dw, au, av, aw, L, ax, N, ay int32
	var az, K int32
	aA = m.G0
	b = aA - 144
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = O
		goto b
	}
	l = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	P = Fn12237(m, b+128, b+132, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	Q = Fn12237(m, b+124, b+132, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178]))) = Q
	if Q == 0 {
		goto a
	}
	s = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	R = Fn12237(m, b+120, b+132, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182]))) = R
	if R == 0 {
		goto a
	}
	t = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[169])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	S = Fn12237(m, b+116, b+132, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	T = Fn12237(m, b+112, b+132, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190]))) = T
	if T == 0 {
		goto a
	}
	u = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	U = Fn12237(m, b+108, b+132, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193]))) = U
	if U == 0 {
		goto a
	}
	v = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195])))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	V = Fn12237(m, b+104, b+132, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[196]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[169])))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[199])))
	W = Fn12237(m, b+100, b+132, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	X = Fn12237(m, b+96, b+132, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	Y = Fn12237(m, b+92, b+132, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	by = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[211])))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	Z = Fn12237(m, b+88, b+132, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[212]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214])))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	aa = Fn12237(m, b+84, b+132, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[216]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	ab = Fn12237(m, b+80, b+132, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220]))) = ab
	if ab == 0 {
		goto a
	}
	f = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	ac = Fn12237(m, b+76, b+132, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225]))) = ac
	if ac == 0 {
		goto a
	}
	A = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[169])))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[227])))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[228])))
	ad = Fn12237(m, b+72, b+132, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[229]))) = ad
	if ad == 0 {
		goto a
	}
	B = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[231])))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	ae = Fn12237(m, b+68, b+132, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[232]))) = ae
	if ae == 0 {
		goto a
	}
	C = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[169])))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[234])))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[228])))
	af = Fn12237(m, b+64, b+132, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[235]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	ag = Fn12237(m, b+60, b+132, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240]))) = ag
	if ag == 0 {
		goto a
	}
	D = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[169])))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228])))
	ah = Fn12237(m, b+56, b+132, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[242]))) = ah
	if ah == 0 {
		goto a
	}
	E = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[169])))
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[244])))
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	ai = Fn12237(m, b+52, b+132, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[245]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[247])))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[199])))
	aj = Fn12237(m, b+48, b+132, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[248]))) = aj
	if aj == 0 {
		goto a
	}
	p = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	ak = Fn12237(m, b+44, b+132, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[252]))) = ak
	if ak == 0 {
		goto a
	}
	q = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[169])))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[255])))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	al = Fn12237(m, b+40, b+132, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[256]))) = al
	if al == 0 {
		goto a
	}
	G = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[169])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[258])))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[259])))
	am = Fn12237(m, b+36, b+132, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260]))) = am
	if am == 0 {
		goto a
	}
	H = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[169])))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262])))
	cO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	an = Fn12237(m, b+32, b+132, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264]))) = an
	if an == 0 {
		goto a
	}
	h = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	ao = Fn12237(m, b+28, b+132, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268]))) = ao
	if ao == 0 {
		goto a
	}
	i = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	ap = Fn12237(m, b+24, b+132, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169])))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	aq = Fn12237(m, b+20, b+132, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278]))) = aq
	if aq == 0 {
		goto a
	}
	I = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[169])))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[214])))
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[280])))
	ar = Fn12237(m, b+16, b+132, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[281]))) = ar
	if ar == 0 {
		goto a
	}
	j = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de
	df = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[283])))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[284])))
	as = Fn12237(m, b+12, b+132, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285]))) = as
	if as == 0 {
		goto a
	}
	k = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	at = Fn12237(m, b+8, b+132, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288]))) = at
	if at == 0 {
		goto a
	}
	J = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[169])))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[211])))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[290])))
	au = Fn12237(m, b+4, b+132, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[291]))) = au
	if au == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		K = 0
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	L = 0
	if aw == L {
		az = L
		goto c
	}
	K = L
b:
	m.G0 = b + 144
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = az
	goto b
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		K = O
		goto b
	}
	N = -1
	ay = ax + N
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		K = N
		goto b
	}
	az = N
	goto c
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
	jm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[292])))
	ca = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[293])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[294])))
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
	Fn12445(m, ji+39919, bl, ji+903)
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
	jB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[292])))
	cd = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[293])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[295])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[296])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[297])))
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
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[298])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[292])))
	ck = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[299])))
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
	es = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[300])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[301])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[302])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[292])))
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[303])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[304])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[305])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[292])))
	cx = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[299])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[299])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[292])))
	cA = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[306])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[292])))
	cF = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[299])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[307])))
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
	Fn12445(m, gE+39919, v, gE+903)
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
	gG = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[305])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[305])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[299])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[308])))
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
	Fn12445(m, hf+39919, 127, hf+903)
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
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[309])))
	O = Fn12432(m, lN)
	a = m.M
	if O == hh {
		cT = hh
		goto a0
	}
	lO = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[310])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[300])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[311])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[312])))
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
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[308])))
	P = Fn12432(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	if P == 0 {
		g = y
		h = bO
		goto b
	}
	mm = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[313])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[315])))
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[316])))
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
	Fn12445(m, iw+39919, 108, iw+903)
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
