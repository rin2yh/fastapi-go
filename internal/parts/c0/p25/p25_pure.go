//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p24"
	"unsafe"
)

func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cr, nX, b, c, nY, nZ, fG, fH, n0, n1, n2, U, fI, fJ, c5, fK int32
	var n3, n4, n5, fL, n6, n7, n8, fM, n9, oa, ob, cs, oc, od, oe, of int32
	var d7, ct, og, oh, oi, oj, d8, ok, ol, c6, om, on, cu, cv, fN, fO int32
	var fP, oo, d9, op, cw, fQ, fR, oq, or, os, fS, ea, fT, fU, fV, fW int32
	var fX, eb, ec, ed, ee, ef, eg, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var ot, ou, eh, ov, ei, ej, gn, ek, el, em, en, eo, gp, ep, eq, er int32
	var es, gq, gr, ow, ox, gs, oy, et, eu, ev, gt, gu, gv, aR, cx, oz int32
	var oA, oB, oC, gw, gx, gy, oD, oE, ew, gz, ex, gA, oF, bg, oG, oH int32
	var c7, ey, gB, gC, gD, gE, aS, cy, gF, gG, oI, oJ, oK, oL, oM, oN int32
	var oO, oP, oQ, oR, oS, oT, oU, oV, aT, gH, cz, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, oW, V, oX, gW, gX, bh, oY int32
	var gY, gZ, oZ, o0, g0, g1, bi, cA, g2, g3, aU, g4, o1, g5, g6, bj int32
	var g7, g8, g9, c8, o2, bk, ha, o3, c9, da, hb, hc, hd, he, cB, bY int32
	var hf, hg, ez, bZ, hh, hi, hj, hk, hl, hm, hn, ho, o4, db, hp, hq int32
	var dc, hr, W, hs, ht, hu, o5, eA, bl, o6, hv, eB, hw, eC, hx, o7 int32
	var X, Y, Z, o8, dd, o9, hy, pa, hz, hA, hB, pb, pc, hC, hD, pd int32
	var eD, pe, cC, hE, hF, pf, pg, ph, eE, pi, pj, b0, bm, hG, hH, eF int32
	var hI, aV, pk, pl, b1, cD, hJ, hK, eG, eH, hL, hM, de, aW, bn, df int32
	var eI, bo, hN, hO, hP, hQ, pm, hR, hS, bp, pn, hT, hU, hV, aX, po int32
	var hW, hX, bq, hY, hZ, h0, dg, pp, br, h1, pq, dh, eJ, h2, h3, h4 int32
	var h5, cE, b2, h6, h7, eK, b3, h8, h9, ia, ib, ic, id, ie, ig, pr int32
	var ps, di, ih, ii, eL, cF, w, x, y, z, A, ij, ik, pt, eM, bs int32
	var pu, il, eN, im, eO, in, pv, B, C, D, pw, io, eP, px, ip, py int32
	var pz, ah, iq, pA, pB, pC, pD, ir, is, it, iu, iv, bt, iw, pE, ix int32
	var eQ, pF, iy, pG, pH, bu, iz, pI, iA, pJ, pK, cG, iB, iC, iD, iE int32
	var iF, iG, iH, pL, iI, eR, pM, iJ, pN, pO, ai, iK, pP, pQ, pR, pS int32
	var iL, iM, iN, iO, iP, au, iQ, pT, iR, eS, pU, iS, pV, pW, bv, pX int32
	var iT, pY, pZ, cH, iU, iV, iW, iX, iY, iZ, p0, i0, eT, p1, i1, p2 int32
	var p3, aj, eU, p4, p5, p6, p7, i2, i3, i4, i5, i6, cI, p8, p9, qa int32
	var qb, i7, i8, qc, i9, eV, qd, ja, qe, qf, av, eW, jb, qg, qh, qi int32
	var jc, b4, jd, je, jf, jg, jh, ji, eX, jj, jk, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, qj, jl, eY, qk, jm, ql, qm, ac, eZ, jn, jo, qn, qo int32
	var cd, jp, e0, jq, jr, js, jt, ju, jv, jw, e1, jx, jy, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, jz, jA, qp, qq, ce, jB, jC, jD, jE, jF int32
	var jG, jH, e2, jI, jJ, cJ, cK, cL, cM, cN, cO, cP, cQ, jK, jL, jM int32
	var jN, jO, jP, dj, jQ, jR, dk, jS, jT, e3, jU, jV, n, o, p, q int32
	var r, k, s, t, u, dl, jW, jX, dm, jY, jZ, j0, qr, qs, qt, cf int32
	var qu, j1, qv, qw, qx, j2, qy, qz, qA, qB, bF, j3, j4, j5, j6, j7 int32
	var j8, j9, qC, ka, qD, qE, kb, qF, aw, aY, cR, aZ, a0, a1, cg, a2 int32
	var a3, qG, qH, qI, qJ, qK, e4, kc, kd, qL, qM, qN, qO, e5, aE, ch int32
	var aF, aG, aH, aI, aJ, ke, dn, kf, kg, kh, ki, do, kj, kk, dp, kl int32
	var km, kn, dq, ko, kp, kq, dr, kr, ks, kt, ds, ku, kv, kw, kx, ky int32
	var kz, kA, kB, kC, kD, kE, kF, kG, ak, al, am, aa, an, qP, kH, qQ int32
	var kI, qR, qS, qT, kJ, qU, qV, qW, qX, bG, kK, kL, kM, kN, kO, kP int32
	var kQ, qY, dt, kR, kS, du, dv, e6, cS, dw, e7, dx, dy, dz, dA, kT int32
	var qZ, q0, bH, bI, bJ, bK, bL, e8, kU, kV, q1, q2, e9, fa, fb, fc int32
	var J, K, H, L, N, O, P, Q, R, dB, kW, kX, ad, ao, l, I int32
	var bM, ap, ae, aq, ar, dC, kY, kZ, dD, k0, k1, k2, q3, q4, q5, ci int32
	var q6, k3, q7, q8, q9, k4, ra, rb, rc, rd, bN, k5, k6, k7, k8, k9 int32
	var la, lb, re, lc, rf, rg, ld, rh, a4, aK, ax, E, cj, cT, ck, a5 int32
	var a6, ri, rj, rk, rl, rm, fd, le, lf, rn, ro, rp, rq, fe, aL, ay int32
	var aM, cl, aN, aO, lg, dE, lh, li, lj, lk, dF, dG, dH, ll, lm, ln int32
	var dI, lo, lp, lq, dJ, lr, ls, lt, dK, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, a7, a8, a9, ba, bb, bc, bd, be, lD, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, lM, lN, lO, S, az, T, aP, ab, rr, lP, rs, lQ, rt int32
	var ru, rv, lR, rw, rx, ry, rz, bO, lS, lT, lU, lV, lW, lX, lY, lZ int32
	var rA, dL, l3, l4, dM, dN, ff, cU, dO, fg, l5, v, F, d, G, dP int32
	var l6, rB, rC, rD, cV, rE, rF, rG, rH, fh, l7, l8, l9, rI, rJ, rK int32
	var ma, fi, mb, rL, mc, fj, md, me, cW, rM, rN, rO, rP, mf, mg, mh int32
	var dQ, mi, rQ, rR, rS, mj, rT, mk, rU, ml, rV, rW, as, mm, rX, mn int32
	var mo, rY, rZ, r0, fk, r1, mp, dR, mq, mr, fl, ms, r2, r3, aQ, fm int32
	var dS, r4, r5, aA, dT, mt, r6, r7, r8, r9, mu, sa, mv, sb, sc, cm int32
	var sd, se, fn, fo, mw, mx, my, mz, mA, cX, fp, mB, sf, cY, mC, mD int32
	var mE, mF, sg, sh, dU, dV, mG, mH, mI, mJ, fq, mK, cZ, mL, si, sj int32
	var sk, mM, cn, mN, mO, mP, mQ, fr, fs, mR, mS, mT, mU, mV, sl, ft int32
	var sm, c0, mW, mX, sn, so, sp, mY, af, mZ, sq, fu, sr, c1, m0, m1 int32
	var ss, st, su, m2, at, dW, m3, sv, sw, sx, sy, m4, sz, m5, sA, sB int32
	var co, m6, sC, sD, fv, fw, m7, m8, m9, na, c2, cp, nb, nc, sE, nd int32
	var sF, ne, nf, ng, nh, ni, nj, nk, sG, sH, sI, dX, fx, nl, nm, nn int32
	var no, c3, np, nq, nr, sJ, sK, sL, ns, sM, dY, nt, nu, fy, nv, nw int32
	var nx, ny, nz, nA, dZ, nB, nC, nD, bP, bQ, bR, bS, bT, bU, fz, nE int32
	var nF, nG, nH, fA, fB, fC, fD, nI, nJ, f, g, e, h, i, j, d0 int32
	var nK, nL, bf, bV, aB, aC, bW, aD, d1, nM, nN, d2, nO, nP, nQ, nR int32
	var nS, nT, sN, nU, bX, cq, ag, sO, nV, nW int32
	var fE, d3, d4, d5, c4, fF, d6 int64
	var sP float64
	_, _, _, _, _, _ = rD, rH, rK, rS, r8, sx
	cr = 0
	nX = m.G0
	b = nX - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cr
	nY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch nY {
	case 0:
		goto b2
	case 1:
		goto b3
	case 2:
		goto b4
	case 3:
		goto b5
	case 4:
		goto b6
	case 5:
		goto b7
	case 6:
		goto b8
	case 7:
		goto b9
	case 8:
		goto ca
	case 9:
		goto cb
	case 10:
		goto cc
	default:
		nV = b
		nW = cr
	}
cd:
	m.G0 = nV + 176
	return nW
c:
	sO = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	nV = ag
	nW = sO
	goto cd
i:
	*(*int32)(unsafe.Add(a, uint32(bX)+56)) = -1
	Fn3821(m, bX)
	a = m.M
	ag = cq
	goto c
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+164))
	if d1 == 0 {
		goto t
	}
	nM = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < nM {
		goto t
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = nN
	if nN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
t:
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+160))
	if d2 == 0 {
		goto u
	}
	nO = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nO {
		goto u
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = nP
	if nP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
u:
	if aD == 0 {
		goto v
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nQ {
		goto v
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nR
	if nR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	if aC == 0 {
		goto w
	}
	nS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nS {
		goto w
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nT
	if nT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
w:
	sN = *(*int32)(unsafe.Add(a, uint32(bV)+88))
	if sN == 0 {
		bX = bf
		cq = aB
		goto i
	}
	nU = m.G1
	Fn3937(m)
	a = m.M
	Fn3808(m, nU+23270, bW, nU+1829)
	a = m.M
	bX = bf
	cq = aB
	goto i
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if d0 == 0 {
		bf = f
		bV = g
		aB = e
		aC = h
		bW = i
		aD = j
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nK {
		bf = f
		bV = g
		aB = e
		aC = h
		bW = i
		aD = j
		goto e
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nL
	if nL != 0 {
		bf = f
		bV = g
		aB = e
		aC = h
		bW = i
		aD = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	bf = f
	bV = g
	aB = e
	aC = h
	bW = i
	aD = j
	goto e
at:
	nJ = 0
	f = v
	g = F
	e = d
	h = nJ
	i = 115
	j = nJ
	goto a
x:
	nI = 0
	f = fA
	g = fB
	e = fC
	h = nI
	i = fD
	j = nI
	goto a
au:
	bf = v
	bV = F
	aB = d
	aC = 0
	bW = 117
	aD = nH
	goto e
av:
	f = v
	g = F
	e = d
	h = nG
	i = 119
	j = 0
	goto a
aw:
	nG = 0
	goto av
l:
	fz = 0
	nE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nE {
		f = bP
		g = bQ
		e = bS
		h = bT
		i = bU
		j = fz
		goto a
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nF
	if nF != 0 {
		f = bP
		g = bQ
		e = bS
		h = bT
		i = bU
		j = fz
		goto a
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	f = bP
	g = bQ
	e = bS
	h = bT
	i = bU
	j = fz
	goto a
m:
	dP = *(*int32)(unsafe.Add(a, uint32(G)+80))
	if dP != 0 {
		goto ce
	}
	l6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = l6 + 20881
	rB = m.G27
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, l6+11168, d)
	a = m.M
	goto at
ax:
	*(*int32)(unsafe.Add(a, uint32(cU)+160)) = 0
	if 1073741823 < fg {
		v = dM
		F = dN
		d = cU
		G = dO
		goto m
	}
	l5 = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = l5
	if l5 != 0 {
		v = dM
		F = dN
		d = cU
		G = dO
		goto m
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
	v = dM
	F = dN
	d = cU
	G = dO
	goto m
f:
	if ab == 0 {
		v = S
		F = az
		d = T
		G = aP
		goto m
	}
	rr = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[0])))
	rs = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(rs)+64))
	if lQ != 0 {
		goto cf
	}
	rt = m.Env.PyObject_Call(m, ab, lP, int32(0))
	a = m.M
	bO = rt
ay:
	lS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lS {
		goto az
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lT
	if lT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	lU = 0
	lV = 85
	if bO != 0 {
		goto cg
	}
	f = S
	g = az
	e = T
	h = lU
	i = lV
	j = 0
	goto a
aA:
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
	S = lJ
	az = lK
	T = lL
	aP = lM
	ab = lN
	goto f
n:
	if bd == 0 {
		goto y
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lD {
		goto y
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lE
	if lE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
y:
	if bb == 0 {
		goto z
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lF {
		goto z
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lG
	if lG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	if be == 0 {
		S = a7
		az = a8
		T = a9
		aP = ba
		ab = bc
		goto f
	}
	lH = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lH {
		S = a7
		az = a8
		T = a9
		aP = ba
		ab = bc
		goto f
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lI
	if lI != 0 {
		S = a7
		az = a8
		T = a9
		aP = ba
		ab = bc
		goto f
	}
	lJ = a7
	lK = a8
	lL = a9
	lM = ba
	lN = bc
	lO = be
	goto aA
ch:
	lB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if lB <= 1073741823 {
		goto ci
	}
	f = aL
	g = ay
	e = aM
	h = dF
	i = dG
	j = 0
	goto a
cj:
	dH = *(*int32)(unsafe.Add(a, uint32(E)+168))
	if dH == 0 {
		goto A
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ll {
		goto A
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = lm
	if lm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
A:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(E)+168)) = ln
	dI = *(*int32)(unsafe.Add(a, uint32(E)+164))
	if dI == ln {
		goto B
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < lo {
		goto B
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = lp
	if lp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
B:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(E)+164)) = lq
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+160))
	if dJ == lq {
		goto C
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < lr {
		goto C
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ls
	if ls != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
C:
	lt = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	dK = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = cT
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(E)+160)) = lu
	if dK == lu {
		goto D
	}
	lv = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < lv {
		goto D
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = lw
	if lw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
D:
	if a5 == 0 {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lx {
		goto E
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ly
	if ly != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	if a6 == 0 {
		S = a4
		az = aK
		T = E
		aP = cj
		ab = ck
		goto f
	}
	lz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lz {
		S = a4
		az = aK
		T = E
		aP = cj
		ab = ck
		goto f
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lA
	if lA == 0 {
		lJ = a4
		lK = aK
		lL = E
		lM = cj
		lN = ck
		lO = a6
		goto aA
	}
	S = a4
	az = aK
	T = E
	aP = cj
	ab = ck
	goto f
j:
	lg = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	dE = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = cl
	if dE == 0 {
		goto F
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < lh {
		goto F
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = li
	if li != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
F:
	if aN == 0 {
		goto G
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lj {
		goto G
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lk
	if lk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
G:
	dF = 0
	dG = 85
	if aO != 0 {
		goto ch
	}
	f = aL
	g = ay
	e = aM
	h = dF
	i = dG
	j = 0
	goto a
H:
	ri = m.G31
	if ax == ri {
		goto aB
	}
	rj = m.G30
	if ax == rj {
		goto aB
	}
	rk = m.G5
	if ax != rk {
		goto ck
	}
aB:
	rl = m.G31
	fd = base.B2i32(ax == rl)
cl:
	le = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < le {
		goto aC
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lf
	if lf != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aC:
	if fd < 0 {
		aL = a4
		ay = aK
		aM = E
		cl = cT
		aN = a5
		aO = a6
		goto j
	}
	if fd != 0 {
		goto cj
	}
	rn = m.Env.PyThreadState_Get(m)
	a = m.M
	ro = *(*int32)(unsafe.Add(a, uint32(E)+168))
	rp = *(*int32)(unsafe.Add(a, uint32(E)+164))
	rq = *(*int32)(unsafe.Add(a, uint32(E)+160))
	Fn3839(m, rn, ro, rp, rq)
	a = m.M
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(E)+164)) = fe
	*(*int32)(unsafe.Add(a, uint32(E)+168)) = fe
	*(*int32)(unsafe.Add(a, uint32(E)+160)) = fe
	aL = a4
	ay = aK
	aM = E
	cl = cT
	aN = a5
	aO = a6
	goto j
g:
	dC = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if dC == 0 {
		goto I
	}
	kY = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < kY {
		goto I
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = kZ
	if kZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
I:
	dD = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if dD == 0 {
		goto J
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < k0 {
		goto J
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = k1
	if k1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
J:
	k2 = m.G1
	Fn3808(m, k2+23244, bM, k2+1829)
	a = m.M
	Fn3935(m, ao, l+168, l+164, l+160)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(l)+168))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(l)+164))
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = q4
	q5 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = q5
	ci = m.Env.PyTuple_FromArray(m, l+96, int32(3))
	a = m.M
	if ci == 0 {
		aL = ad
		ay = ao
		aM = l
		cl = ap
		aN = aq
		aO = ar
		goto j
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(q6)+64))
	if k3 != 0 {
		goto cm
	}
	q7 = m.Env.PyObject_Call(m, ae, ci, int32(0))
	a = m.M
	bN = q7
aD:
	k5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < k5 {
		goto aE
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = k6
	if k6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	k7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < k7 {
		goto aF
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = k8
	if k8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aF:
	if bN == 0 {
		aL = ad
		ay = ao
		aM = l
		cl = ap
		aN = aq
		aO = ar
		goto j
	}
	k9 = Fn3934(m, ad, bN, l+172)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < la {
		goto aG
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lb
	if lb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aG:
	if k9 == 1 {
		goto cn
	}
	if k9 != 0 {
		aL = ad
		ay = ao
		aM = l
		cl = ap
		aN = aq
		aO = ar
		goto j
	}
	re = *(*int32)(unsafe.Add(a, uint32(l)+172))
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(l)+172)) = lc
	a4 = ad
	aK = ao
	ax = re
	E = l
	cj = I
	cT = ap
	ck = lc
	a5 = aq
	a6 = ar
	goto H
d:
	dB = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if dB == 0 {
		ad = J
		ao = K
		l = H
		I = L
		bM = N
		ap = O
		ae = P
		aq = Q
		ar = R
		goto g
	}
	kW = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < kW {
		ad = J
		ao = K
		l = H
		I = L
		bM = N
		ap = O
		ae = P
		aq = Q
		ar = R
		goto g
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = kX
	if kX != 0 {
		ad = J
		ao = K
		l = H
		I = L
		bM = N
		ap = O
		ae = P
		aq = Q
		ar = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	ad = J
	ao = K
	l = H
	I = L
	bM = N
	ap = O
	ae = P
	aq = Q
	ar = R
	goto g
K:
	J = l0
	K = l1
	H = b
	L = c
	N = 102
	O = e9
	P = fa
	Q = fb
	R = fc
	goto d
co:
	q1 = m.G4
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	m.Env.PyErr_SetObject(m, q2, hS)
	a = m.M
	e9 = X
	fa = W
	fb = Y
	fc = Z
	goto K
o:
	e8 = 102
	kU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kU {
		J = l0
		K = l1
		H = b
		L = c
		N = e8
		O = bH
		P = bI
		Q = bJ
		R = bL
		goto d
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = kV
	if kV != 0 {
		J = l0
		K = l1
		H = b
		L = c
		N = e8
		O = bH
		P = bI
		Q = bJ
		R = bL
		goto d
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	J = l0
	K = l1
	H = b
	L = c
	N = e8
	O = bH
	P = bI
	Q = bJ
	R = bL
	goto d
cp:
	qZ = m.G4
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	m.Env.PyErr_SetObject(m, q0, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	bH = X
	bI = W
	bJ = Y
	bK = aX
	bL = Z
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(cS)+168)) = 0
	if 1073741823 < e7 {
		a7 = du
		a8 = dv
		a9 = cS
		ba = dw
		bb = dx
		bc = dy
		bd = dz
		be = dA
		goto n
	}
	kT = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = kT
	if kT != 0 {
		a7 = du
		a8 = dv
		a9 = cS
		ba = dw
		bb = dx
		bc = dy
		bd = dz
		be = dA
		goto n
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	a7 = du
	a8 = dv
	a9 = cS
	ba = dw
	bb = dx
	bc = dy
	bd = dz
	be = dA
	goto n
h:
	if aa == 0 {
		a7 = l0
		a8 = l1
		a9 = b
		ba = c
		bb = ak
		bc = al
		bd = am
		be = an
		goto n
	}
	qP = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[0])))
	qQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(qQ)+64))
	if kI != 0 {
		goto cq
	}
	qR = m.Env.PyObject_Call(m, aa, kH, int32(0))
	a = m.M
	bG = qR
aI:
	kK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kK {
		goto aJ
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kL
	if kL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	kM = 102
	if bG == 0 {
		J = l0
		K = l1
		H = b
		L = c
		N = kM
		O = ak
		P = al
		Q = am
		R = an
		goto d
	}
	kN = Fn3934(m, l0, bG, b+172)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kO {
		goto aK
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kP
	if kP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aK:
	if kN == 1 {
		goto cr
	}
	if kN != 0 {
		J = l0
		K = l1
		H = b
		L = c
		N = kM
		O = ak
		P = al
		Q = am
		R = an
		goto d
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	qY = *(*int32)(unsafe.Add(a, uint32(kQ)))
	du = l0
	dv = l1
	e6 = kQ
	cS = b
	dw = c
	e7 = qY
	dx = ak
	dy = al
	dz = am
	dA = an
	goto aH
aL:
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
	ak = kB
	al = kC
	am = kD
	aa = kE
	an = kF
	goto h
cs:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dp == 0 {
		goto L
	}
	kl = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kl {
		goto L
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = km
	if km != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
L:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kn
	dq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dq == kn {
		goto M
	}
	ko = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ko {
		goto M
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kp
	if kp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
M:
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kq
	dr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dr == kq {
		goto N
	}
	kr = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kr {
		goto N
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = ks
	if ks != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
N:
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ds = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = cR
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ku
	if ds == ku {
		goto O
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kv {
		goto O
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kw
	if kw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
O:
	if aY == 0 {
		goto P
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kx {
		goto P
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ky
	if ky != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if a3 == 0 {
		ak = aZ
		al = a0
		am = a1
		aa = cg
		an = a2
		goto h
	}
	kz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kz {
		ak = aZ
		al = a0
		am = a1
		aa = cg
		an = a2
		goto h
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kA
	if kA != 0 {
		ak = aZ
		al = a0
		am = a1
		aa = cg
		an = a2
		goto h
	}
	kB = aZ
	kC = a0
	kD = a1
	kE = cg
	kF = a2
	kG = a3
	goto aL
k:
	ke = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dn = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = ch
	if dn == 0 {
		goto Q
	}
	kf = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kf {
		goto Q
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kg
	if kg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
Q:
	if aE == 0 {
		goto R
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kh {
		goto R
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ki
	if ki != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	do = 102
	if aJ == 0 {
		J = l0
		K = l1
		H = b
		L = c
		N = do
		O = aF
		P = aG
		Q = aH
		R = aI
		goto d
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kj {
		J = l0
		K = l1
		H = b
		L = c
		N = do
		O = aF
		P = aG
		Q = aH
		R = aI
		goto d
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kk
	if kk != 0 {
		J = l0
		K = l1
		H = b
		L = c
		N = do
		O = aF
		P = aG
		Q = aH
		R = aI
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	J = l0
	K = l1
	H = b
	L = c
	N = do
	O = aF
	P = aG
	Q = aH
	R = aI
	goto d
S:
	qG = m.G31
	if aw == qG {
		goto aM
	}
	qH = m.G30
	if aw == qH {
		goto aM
	}
	qI = m.G5
	if aw != qI {
		goto ct
	}
aM:
	qJ = m.G31
	e4 = base.B2i32(aw == qJ)
cu:
	kc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kc {
		goto aN
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kd
	if kd != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aN:
	if e4 < 0 {
		aE = aY
		ch = cR
		aF = aZ
		aG = a0
		aH = a1
		aI = a2
		aJ = a3
		goto k
	}
	if e4 != 0 {
		goto cs
	}
	qL = m.Env.PyThreadState_Get(m)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	qN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3839(m, qL, qM, qN, qO)
	a = m.M
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e5
	aE = aY
	ch = cR
	aF = aZ
	aG = a0
	aH = a1
	aI = a2
	aJ = a3
	goto k
b:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dl == 0 {
		goto T
	}
	jW = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jW {
		goto T
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = jX
	if jX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
T:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dm == 0 {
		goto U
	}
	jY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jY {
		goto U
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = jZ
	if jZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
U:
	j0 = m.G1
	Fn3808(m, j0+23244, u, j0+1829)
	a = m.M
	Fn3935(m, l1, b+160, b+164, b+168)
	a = m.M
	qr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qr
	qs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = qs
	qt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qt
	cf = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if cf == 0 {
		aE = n
		ch = o
		aF = p
		aG = q
		aH = r
		aI = s
		aJ = t
		goto k
	}
	qu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(qu)+64))
	if j1 != 0 {
		goto cv
	}
	qv = m.Env.PyObject_Call(m, k, cf, int32(0))
	a = m.M
	bF = qv
aO:
	j3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j3 {
		goto aP
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = j4
	if j4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	j5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j5 {
		goto aQ
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = j6
	if j6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aQ:
	if bF == 0 {
		aE = n
		ch = o
		aF = p
		aG = q
		aH = r
		aI = s
		aJ = t
		goto k
	}
	j7 = Fn3934(m, l0, bF, b+172)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j8 {
		goto aR
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = j9
	if j9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aR:
	if j7 == 1 {
		goto cw
	}
	if j7 != 0 {
		aE = n
		ch = o
		aF = p
		aG = q
		aH = r
		aI = s
		aJ = t
		goto k
	}
	qC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ka
	aw = qC
	aY = n
	cR = o
	aZ = p
	a0 = q
	a1 = r
	cg = ka
	a2 = s
	a3 = t
	goto S
cx:
	e3 = 107
	jU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jU {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = e3
		goto b
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jV
	if jV != 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = e3
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	n = B
	o = C
	p = w
	q = x
	r = y
	k = z
	s = A
	t = D
	u = e3
	goto b
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bz
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dk == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jS {
		goto V
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jT
	if jT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ag = b
	goto c
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b8
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dj == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jQ {
		goto W
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jR
	if jR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ag = b
	goto c
aS:
	if cJ == 0 {
		goto X
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jK {
		goto X
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jL
	if jL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
X:
	if cK == 0 {
		goto Y
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jM {
		goto Y
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jN
	if jN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
Y:
	if cQ == 0 {
		ak = cL
		al = cM
		am = cN
		aa = cO
		an = cP
		goto h
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jO {
		ak = cL
		al = cM
		am = cN
		aa = cO
		an = cP
		goto h
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jP
	if jP == 0 {
		kB = cL
		kC = cM
		kD = cN
		kE = cO
		kF = cP
		kG = cQ
		goto aL
	}
	ak = cL
	al = cM
	am = cN
	aa = cO
	an = cP
	goto h
r:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	jz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jz {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = jz + 1
cA:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jA
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	ce = m.Env.PyObject_VectorcallMethod(m, qq, b+96, int32(-2147483647), jA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	jB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jB {
		goto aT
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jC
	if jC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aT:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jD
	jE = 113
	if ce == jD {
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		k = bB
		s = bC
		t = bD
		u = jE
		goto b
	}
	jF = Fn3934(m, l0, ce, b+172)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jG {
		goto aU
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jH
	if jH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if jF == 1 {
		goto cy
	}
	if jF != 0 {
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		k = bB
		s = bC
		t = bD
		u = jE
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jI = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < jI {
		goto aV
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = jJ
	if jJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cJ = bw
	cK = bx
	cL = by
	cM = bz
	cN = bA
	cO = bB
	cP = bC
	cQ = bD
	goto aS
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	eZ = 111
	if ac == 0 {
		n = b5
		o = b6
		p = b7
		q = b8
		r = b9
		k = ca
		s = cb
		t = cc
		u = eZ
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jn {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = jn + 1
cB:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jo
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	cd = m.Env.PyObject_VectorcallMethod(m, qo, b+96, int32(-2147483647), jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	jp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if jp < 1073741824 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
Z:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jt
	if cd == jt {
		n = b5
		o = b6
		p = b7
		q = b8
		r = b9
		k = ca
		s = cb
		t = cc
		u = eZ
		goto b
	}
	ju = Fn3934(m, l0, cd, b+172)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jv {
		goto aX
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jw
	if jw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if ju == 1 {
		goto cz
	}
	if ju != 0 {
		n = b5
		o = b6
		p = b7
		q = b8
		r = b9
		k = ca
		s = cb
		t = cc
		u = eZ
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jx = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < jx {
		goto aY
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = jy
	if jy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bw = b5
	bx = b6
	by = b7
	bz = b8
	bA = b9
	bB = ca
	bC = cb
	bD = cc
	goto r
cD:
	qm = m.Env.PyObject_GetAttr(m, eY, jl)
	a = m.M
	ac = qm
	goto aW
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = x
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ag = b
	goto c
aZ:
	qj = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[3])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	qk = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(qk)+72))
	if jm == 0 {
		goto cD
	}
	ql = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, eY, jl)
	a = m.M
	ac = ql
	goto aW
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ij = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ij {
		goto a0
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ik
	if ik != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eM = pt
cF:
	bs = *(*int32)(unsafe.Add(a, uint32(eM)))
	if bs == 0 {
		goto cG
	}
	pu = m.G5
	if bs != pu {
		goto cH
	}
cG:
	il = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	if il != 0 {
		eM = il
		goto cF
	}
	eN = 0
	B = eN
	C = eN
	D = eN
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eL
	pw = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[4])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	px = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(px)+72))
	if ip == 0 {
		goto cJ
	}
	py = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, eP, io)
	a = m.M
	ah = py
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ah
	iq = 103
	if ah == 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = iq
		goto b
	}
	pA = m.G31
	if ah == pA {
		goto a1
	}
	pB = m.G30
	if ah == pB {
		goto a1
	}
	pC = m.G5
	if ah != pC {
		goto cL
	}
a1:
	pD = m.G31
	is = base.B2i32(ah == pD)
cM:
	it = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < it {
		goto a2
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iu
	if iu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iv
	if is == iv {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
	iw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iw {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = iw + 1
cN:
	pE = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[4])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pF = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(pF)+72))
	if iy == 0 {
		goto cO
	}
	pG = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, eQ, ix)
	a = m.M
	bu = pG
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	iz = 104
	if bu == 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = iz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	pI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pI
	iA = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	cG = m.Env.PyObject_VectorcallMethod(m, pK, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	iB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iB {
		goto a3
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iC
	if iC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	iD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iD {
		goto a4
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iE
	if iE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	if cG == iF {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = iz
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iG {
		goto ab
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iH
	if iH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ab:
	pL = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[7])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pM = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if iJ == 0 {
		goto cQ
	}
	pN = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, eR, iI)
	a = m.M
	ai = pN
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	iK = 106
	if ai == 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = iK
		goto b
	}
	pP = m.G31
	if ai == pP {
		goto a5
	}
	pQ = m.G30
	if ai == pQ {
		goto a5
	}
	pR = m.G5
	if ai != pR {
		goto cS
	}
a5:
	pS = m.G31
	iM = base.B2i32(ai == pS)
cT:
	iN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iN {
		goto a6
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iO
	if iO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iP
	if iM == iP {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	iQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iQ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = iQ + 1
cU:
	pT = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[7])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pU = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(pU)+72))
	if iS == 0 {
		goto cV
	}
	pV = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, eS, iR)
	a = m.M
	bv = pV
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	if bv == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	pX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pX
	iT = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	cH = m.Env.PyObject_VectorcallMethod(m, pZ, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	iU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iU {
		goto a7
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iV
	if iV != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iW {
		goto a8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iX
	if iX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if cH != 0 {
		goto cX
	}
	n = B
	o = C
	p = w
	q = x
	r = y
	k = z
	s = A
	t = D
	u = 107
	goto b
a9:
	pk = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	pl = m.G43
	if pk == pl {
		goto cY
	}
	de = hu
	aW = 0
	bn = aV
	df = -2147483648
ac:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	bo = Fn3838(m, bn, de, df, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	if aW == eI {
		goto ad
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hN {
		goto ad
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hO
	if hO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ad:
	hP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bo != 0 {
		goto cZ
	}
	ad = l0
	ao = l1
	l = b
	I = c
	bM = 102
	ap = X
	ae = W
	aq = Y
	ar = Z
	goto g
p:
	hG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hG {
		goto bb
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hH
	if hH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bb:
	eF = 0
	hI = 85
	if b0 != 0 {
		bP = l0
		bQ = l1
		bR = b0
		bS = b
		bT = eF
		bU = hI
		goto l
	}
	f = l0
	g = l1
	e = b
	h = eF
	i = hI
	j = eF
	goto a
c0:
	pi = m.G4
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	m.Env.PyErr_SetObject(m, pj, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	b0 = V
	bm = aU
	goto p
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hs {
		goto bd
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ht
	if ht != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bd:
	hu = b + 100
	o5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eA = o5
c1:
	bl = *(*int32)(unsafe.Add(a, uint32(eA)))
	if bl == 0 {
		goto c2
	}
	o6 = m.G5
	if bl != o6 {
		goto c3
	}
c2:
	hv = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if hv != 0 {
		eA = hv
		goto c1
	}
	eB = 0
	X = eB
	Y = eB
	Z = eB
c4:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o8
	dd = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dd
	if dd != 0 {
		goto c5
	}
	J = l0
	K = l1
	H = b
	L = c
	N = 101
	O = X
	P = W
	Q = Y
	R = Z
	goto d
ae:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g4
	o1 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[9])))
	bj = m.Env.X_PyType_Lookup(m, g5, g6)
	a = m.M
	if bj == g4 {
		goto c0
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+136))
	if g8 != 0 {
		goto c6
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g9 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = g9 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = bj
	ha = g7
c8:
	o3 = m.G43
	if ha == o3 {
		goto c9
	}
	cB = bk
	bY = 0
	hf = b + 100
	hg = -2147483648
da:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = Fn3838(m, cB, hf, hg, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bZ
	if bY == ez {
		goto af
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hh {
		goto af
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hi
	if hi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hj {
		goto be
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hk
	if hk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
be:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hl
	if bZ == hl {
		b0 = V
		bm = aU
		goto p
	}
	hm = Fn3934(m, l0, bZ, b+172)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hn {
		goto bf
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ho
	if ho != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if hm == 1 {
		goto db
	}
	if hm != 0 {
		b0 = V
		bm = aU
		goto p
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dc = V
	hr = o4
	W = aU
	goto bc
q:
	g2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g2 {
		goto bg
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = g3
	if g3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bg:
	f = l0
	g = l1
	e = b
	h = 0
	i = cA
	j = fJ
	goto a
dc:
	g1 = 85
	if aS == 0 {
		fA = l0
		fB = l1
		fC = b
		fD = g1
		goto x
	}
	bi = aS
	cA = g1
	goto q
ag:
	oX = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[10])))
	bh = m.Env.X_PyType_Lookup(m, gW, gX)
	a = m.M
	if bh == 0 {
		goto dd
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(oY)+136))
	if gY != 0 {
		goto de
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gZ {
		aU = bh
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gZ + 1
	aU = bh
	goto ae
df:
	oW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	V = oW
	goto ag
dg:
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ag = b
	goto c
ah:
	gV = 0
	f = l0
	g = l1
	e = b
	h = gV
	i = 85
	j = gV
	goto a
dh:
	gS = Fn3934(m, l0, cz, b+172)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gT {
		goto bh
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gU
	if gU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bh:
	if gS == 1 {
		goto dg
	}
	if gS == 0 {
		goto df
	}
	goto ah
bi:
	bf = l0
	bV = l1
	aB = b
	aC = 0
	bW = 85
	aD = gR
	goto e
bj:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oz = m.G31
	if cx == oz {
		goto bk
	}
	oA = m.G30
	if cx == oA {
		goto bk
	}
	oB = m.G5
	if cx != oB {
		goto di
	}
bk:
	oC = m.G31
	gy = base.B2i32(cx == oC)
dj:
	if gy == 0 {
		goto dk
	}
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[11])))
	ew = Fn3802(m, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ew
	if ew != 0 {
		bg = ew
		goto ai
	}
	gz = 0
dl:
	f = l0
	g = l1
	e = b
	h = gz
	i = 87
	j = 0
	goto a
cc:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	if l2 == 0 {
		goto ah
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gu {
		v = l0
		F = l1
		d = b
		G = c
		goto m
	}
	gv = gu + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gv
	dM = l0
	dN = l1
	ff = l2
	cU = b
	dO = c
	fg = gv
	goto ax
cb:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ox = *(*int32)(unsafe.Add(a, uint32(c)+96))
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = d6
	gs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = d6
	et = *(*int32)(unsafe.Add(a, uint32(c)+116))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = d6
	ev = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ox
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oy
	if l2 == 0 {
		aL = l0
		ay = l1
		aM = b
		cl = et
		aN = eu
		aO = ev
		goto j
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gt {
		a4 = l0
		aK = l1
		ax = l2
		E = b
		cj = c
		cT = et
		ck = gs
		a5 = eu
		a6 = ev
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gt + 1
	a4 = l0
	aK = l1
	ax = l2
	E = b
	cj = c
	cT = et
	ck = gs
	a5 = eu
	a6 = ev
	goto H
ca:
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fF
	ep = *(*int32)(unsafe.Add(a, uint32(c)+100))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fF
	er = *(*int32)(unsafe.Add(a, uint32(c)+108))
	es = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fF
	if l2 == 0 {
		e9 = es
		fa = eq
		fb = ep
		fc = er
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gq < 1073741824 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	a7 = l0
	a8 = l1
	a9 = b
	ba = c
	bb = es
	bc = eq
	bd = ep
	be = er
	goto n
b9:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ou = *(*int32)(unsafe.Add(a, uint32(c)+96))
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = c4
	eh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ov = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = c4
	ei = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = c4
	gn = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ou
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ot
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ov
	el = *(*int32)(unsafe.Add(a, uint32(c)+128))
	em = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = em
	en = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = em
	eo = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = c4
	if l2 == em {
		aE = el
		ch = en
		aF = ei
		aG = eh
		aH = ej
		aI = ek
		aJ = eo
		goto k
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gp {
		aw = l2
		aY = el
		cR = en
		aZ = ei
		a0 = eh
		a1 = ej
		cg = gn
		a2 = ek
		a3 = eo
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gp + 1
	aw = l2
	aY = el
	cR = en
	aZ = ei
	a0 = eh
	a1 = ej
	cg = gn
	a2 = ek
	a3 = eo
	goto S
b8:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+100))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+96))
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = d5
	gh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = d5
	gj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = d5
	gl = *(*int32)(unsafe.Add(a, uint32(c)+124))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = d5
	if l2 != 0 {
		cJ = gj
		cK = gm
		cL = gi
		cM = gg
		cN = gf
		cO = gk
		cP = gh
		cQ = gl
		goto aS
	}
	n = gj
	o = gm
	p = gi
	q = gg
	r = gf
	k = gk
	s = gh
	t = gl
	u = 113
	goto b
b7:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = d4
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = d4
	gb = *(*int32)(unsafe.Add(a, uint32(c)+116))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = d4
	gd = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = d4
	if l2 != 0 {
		bw = gb
		bx = ge
		by = ga
		bz = f8
		bA = f7
		bB = gc
		bC = f9
		bD = gd
		goto r
	}
	n = gb
	o = ge
	p = ga
	q = f8
	r = f7
	k = gc
	s = f9
	t = gd
	u = 111
	goto b
b6:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = d3
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = d3
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = d3
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = d3
	if l2 != 0 {
		b5 = f3
		b6 = f6
		b7 = f2
		b8 = f0
		b9 = fZ
		ca = f4
		cb = f1
		cc = f5
		goto aZ
	}
	n = f3
	o = f6
	p = f2
	q = f0
	r = fZ
	k = f4
	s = f1
	t = f5
	u = 110
	goto b
b5:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fE
	ed = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fE
	ef = *(*int32)(unsafe.Add(a, uint32(c)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ec
	if l2 == 0 {
		bH = ed
		bI = eb
		bJ = ee
		bK = ef
		bL = eg
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fY {
		eL = l2
		cF = ec
		w = ed
		x = eb
		y = ee
		z = ef
		A = eg
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fY + 1
	eL = l2
	cF = ec
	w = ed
	x = eb
	y = ee
	z = ef
	A = eg
	goto aa
b4:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	if l2 != 0 {
		goto dn
	}
	b0 = fW
	bm = fV
	goto p
b3:
	if l2 == 0 {
		goto ah
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fU {
		V = l2
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fU + 1
	V = l2
	goto ag
b2:
	nZ = m.G5
	if l2 == nZ {
		goto do
	}
	fG = 0
	fH = 16
	if l2 != 0 {
		goto dp
	}
	f = l0
	g = l1
	e = b
	h = fG
	i = fH
	j = 0
	goto a
do:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U != 0 {
		goto dq
	}
	fI = 0
	f = l0
	g = l1
	e = b
	h = fI
	i = 75
	j = fI
	goto a
dp:
	n0 = m.G1
	n1 = m.G10
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	m.Env.PyErr_SetString(m, n2, n0+78268)
	a = m.M
	f = l0
	g = l1
	e = b
	h = fG
	i = fH
	j = 0
	goto a
dq:
	fJ = 0
	c5 = 75
	fK = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[12])))
	n4 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[13])))
	n5 = m.Env.PyDict_SetItem(m, U, n3, n4)
	a = m.M
	if n5 < fJ {
		bi = U
		cA = c5
		goto q
	}
	fL = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[14])))
	n7 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[15])))
	n8 = m.Env.PyDict_SetItem(m, U, n6, n7)
	a = m.M
	if n8 < 0 {
		bi = U
		cA = c5
		goto q
	}
	fM = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[16])))
	oa = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[17])))
	ob = m.Env.PyDict_SetItem(m, U, n9, oa)
	a = m.M
	if ob < 0 {
		bi = U
		cA = c5
		goto q
	}
	cs = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[18])))
	od = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[19])))
	oe = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[20])))
	of = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[21])))
	d7 = Fn3805(m, cs+712852, oc, c, od, oe, of)
	a = m.M
	if d7 == 0 {
		bi = U
		cA = c5
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d7)+76)) = U
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ct + 1
	if ct == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d7
	og = *(*int32)(unsafe.Add(a, uint32(c)+72))
	oh = m.G5
	if og == oh {
		goto bl
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oj = m.G5
	if oi == oj {
		goto bl
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ol
	c6 = 83
	om = m.G25
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	cu = Fn3838(m, on, b+100, -2147483647, d8)
	a = m.M
	if cu != 0 {
		goto dr
	}
	f = l0
	g = l1
	e = b
	h = d8
	i = c6
	j = 0
	goto a
bl:
	fP = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[20])))
	d9 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[23])))
	op = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, oo, d9, op)
	a = m.M
	if cw == 0 {
		goto ds
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fQ + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	aR = cw
	goto bj
dr:
	cv = 0
	Fn3844(m, cu, cv, cv)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(cu)))
	if !(fN <= 1073741823) {
		f = l0
		g = l1
		e = b
		h = cv
		i = c6
		j = 0
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fO
	if fO != 0 {
		f = l0
		g = l1
		e = b
		h = cv
		i = c6
		j = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	f = l0
	g = l1
	e = b
	h = cv
	i = c6
	j = 0
	goto a
ds:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto bm
	}
	oq = m.G11
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_GivenExceptionMatches(m, fR, or)
	a = m.M
	if os != 0 {
		goto du
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fS
	gR = fS
	goto bi
bm:
	ea = Fn3811(m, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	if ea != 0 {
		aR = ea
		goto bj
	}
	fT = 0
	bf = l0
	bV = l1
	aB = b
	aC = fT
	bW = 85
	aD = fT
	goto e
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dn:
	fX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fX {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fX + 1
dv:
	dc = fW
	hr = l2
	W = fV
	goto bc
dm:
	gr = gq + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gr
	du = l0
	dv = l1
	e6 = l2
	cS = b
	dw = c
	e7 = gr
	dx = es
	dy = eq
	dz = ep
	dA = er
	goto aH
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bg
	oG = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	oH = m.G43
	if oG == oH {
		goto dw
	}
	aS = 0
	cy = aR
	gF = -2147483647
	gG = b + 96 | 4
dx:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	oL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = oL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oK
	oM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oM
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	oN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oI
	oO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oU
	oV = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT
	if aT == 0 {
		goto dc
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gH {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gH + 1
dy:
	cz = m.Env.PyObject_Vectorcall(m, cy, gG, gF, aT)
	a = m.M
	if aS == 0 {
		goto ak
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gI {
		goto ak
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gJ
	if gJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ak:
	gK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gK {
		goto bn
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gL
	if gL != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gM {
		goto bo
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gN
	if gN != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gO {
		goto bp
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gP
	if gP != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bp:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gQ
	if cz != 0 {
		goto dh
	}
	gR = gQ
	goto bi
dk:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gA = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < gA {
		bg = ex
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = gA + 1
	oF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bg = oF
	goto ai
di:
	gw = 0
	gx = m.Env.PyObject_IsTrue(m, cx)
	a = m.M
	if gx < gw {
		gz = gw
		goto dl
	}
	gy = gx
	goto dj
dw:
	c7 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < gB {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = gB + 1
dz:
	gC = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gC {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gC + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	gD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gD {
		goto bq
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gE
	if gE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bq:
	aS = ey
	cy = c7
	gF = 2
	gG = b + 96
	goto dx
br:
	bP = l0
	bQ = l1
	bR = V
	bS = b
	bT = 0
	bU = 85
	goto l
de:
	g0 = m.T0[gY].(func(*base.Module, int32, int32, int32) int32)(m, bh, V, gW)
	a = m.M
	if g0 != 0 {
		aU = g0
		goto ae
	}
	goto br
dd:
	oZ = m.G4
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	m.Env.PyErr_SetObject(m, o0, gX)
	a = m.M
	goto br
c6:
	c8 = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, bj, V, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c8
	if c8 == 0 {
		b0 = V
		bm = aU
		goto p
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bk = c8
	ha = o2
	goto c8
c9:
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < hb {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = hb + 1
dB:
	hc = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hc {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hc + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
	hd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hd {
		goto bs
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = he
	if he != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bs:
	cB = da
	bY = c9
	hf = b + 96
	hg = 1
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = V
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if db == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hp {
		goto al
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = hq
	if hq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ag = b
	goto c
c3:
	hw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hw {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = hw + 1
dD:
	eC = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < hx {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = hx + 1
dE:
	o7 = m.Env.PyException_GetTraceback(m, bl)
	a = m.M
	X = bl
	Y = eC
	Z = o7
	goto c4
c5:
	o9 = m.G5
	hy = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < hy {
		goto dF
	}
	pa = m.G5
	*(*int32)(unsafe.Add(a, uint32(pa))) = hy + 1
dF:
	hz = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	hA = m.G5
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < hB {
		goto dG
	}
	pb = m.G5
	*(*int32)(unsafe.Add(a, uint32(pb))) = hB + 1
dG:
	pc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = pc
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dd
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hC
	hD = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[20])))
	eD = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[25])))
	pe = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, pd, eD, pe)
	a = m.M
	if cC == hC {
		goto dH
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hE {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = hE + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	aV = cC
	goto a9
dH:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto bt
	}
	pf = m.G11
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_GivenExceptionMatches(m, hF, pg)
	a = m.M
	if ph != 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ad = l0
	ao = l1
	l = b
	I = c
	bM = 102
	ap = X
	ae = W
	aq = Y
	ar = Z
	goto g
bt:
	eE = Fn3811(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	if eE != 0 {
		aV = eE
		goto a9
	}
	ad = l0
	ao = l1
	l = b
	I = c
	bM = 102
	ap = X
	ae = W
	aq = Y
	ar = Z
	goto g
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
cY:
	b1 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hJ {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = hJ + 1
dK:
	hK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hK + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b1
	eG = 1
	eH = b + 96
	hL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hL {
		de = eH
		aW = cD
		bn = b1
		df = eG
		goto ac
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hM
	if hM != 0 {
		de = eH
		aW = cD
		bn = b1
		df = eG
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	de = eH
	aW = cD
	bn = b1
	df = eG
	goto ac
cZ:
	pm = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[10])))
	bp = m.Env.X_PyType_Lookup(m, hR, hS)
	a = m.M
	if bp == 0 {
		goto co
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(pn)+136))
	if hT != 0 {
		goto dM
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hU {
		aX = bp
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hU + 1
	aX = bp
bu:
	po = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[9])))
	bq = m.Env.X_PyType_Lookup(m, hW, hX)
	a = m.M
	if bq == 0 {
		goto cp
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+136))
	if hZ != 0 {
		goto dN
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = h0 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = bq
	h1 = hY
dP:
	pq = m.G43
	if h1 == pq {
		goto dQ
	}
	cE = br
	b2 = 0
	h6 = hu
	h7 = -2147483648
dR:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = Fn3838(m, cE, h6, h7, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	if b2 == eK {
		goto am
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h8 {
		goto am
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h9
	if h9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
am:
	ia = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ia {
		goto bv
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ib
	if ib != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bv:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ic
	if b3 == ic {
		bH = X
		bI = W
		bJ = Y
		bK = aX
		bL = Z
		goto o
	}
	id = Fn3934(m, l0, b3, b+172)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ie {
		goto bw
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ig
	if ig != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if id == 1 {
		goto dS
	}
	if id != 0 {
		bH = X
		bI = W
		bJ = Y
		bK = aX
		bL = Z
		goto o
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ps = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eL = pr
	cF = ps
	w = X
	x = W
	y = Y
	z = aX
	A = Z
	goto aa
dM:
	hV = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, bp, bo, hR)
	a = m.M
	if hV == 0 {
		e9 = X
		fa = W
		fb = Y
		fc = Z
		goto K
	}
	aX = hV
	goto bu
dN:
	dg = m.T0[hZ].(func(*base.Module, int32, int32, int32) int32)(m, bq, bo, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dg
	if dg == 0 {
		bH = X
		bI = W
		bJ = Y
		bK = aX
		bL = Z
		goto o
	}
	pp = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	br = dg
	h1 = pp
	goto dP
dQ:
	dh = *(*int32)(unsafe.Add(a, uint32(br)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < h2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h2 + 1
dT:
	h3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < h3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = h3 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dh
	h4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h4 {
		goto bx
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h5
	if h5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bx:
	cE = dh
	b2 = eJ
	h6 = b + 96
	h7 = 1
	goto dR
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bo
	di = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if di == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ih {
		goto an
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ii
	if ii != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ag = b
	goto c
cH:
	im = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < im {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = im + 1
dV:
	eO = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	in = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < in {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = in + 1
dW:
	pv = m.Env.PyException_GetTraceback(m, bs)
	a = m.M
	B = eO
	C = bs
	D = pv
	goto cI
cJ:
	pz = m.Env.PyObject_GetAttr(m, eP, io)
	a = m.M
	ah = pz
	goto cK
cL:
	ir = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if ir < 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = iq
		goto b
	}
	is = ir
	goto cM
cO:
	pH = m.Env.PyObject_GetAttr(m, eQ, ix)
	a = m.M
	bu = pH
	goto cP
cQ:
	pO = m.Env.PyObject_GetAttr(m, eR, iI)
	a = m.M
	ai = pO
	goto cR
cS:
	iL = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if iL < 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = iK
		goto b
	}
	iM = iL
	goto cT
s:
	p0 = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[3])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	p1 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if i1 == 0 {
		goto dX
	}
	p2 = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, eT, i0)
	a = m.M
	aj = p2
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	eU = 109
	if aj == 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = eU
		goto b
	}
	p4 = m.G31
	if aj == p4 {
		goto by
	}
	p5 = m.G30
	if aj == p5 {
		goto by
	}
	p6 = m.G5
	if aj != p6 {
		goto dZ
	}
by:
	p7 = m.G31
	i3 = base.B2i32(aj == p7)
d0:
	i4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i4 {
		goto bz
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i5
	if i5 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bz:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i6
	if i3 == i6 {
		bw = B
		bx = C
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = D
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p8 = m.G31
	if cI == p8 {
		goto bA
	}
	p9 = m.G30
	if cI == p9 {
		goto bA
	}
	qa = m.G5
	if cI != qa {
		goto d1
	}
bA:
	qb = m.G31
	i8 = base.B2i32(cI == qb)
d2:
	if i8 == 0 {
		bw = B
		bx = C
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = D
		goto r
	}
	qc = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[3])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	qd = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(qd)+72))
	if ja == 0 {
		goto d3
	}
	qe = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, eV, i9)
	a = m.M
	av = qe
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	eW = 110
	if av == 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = eW
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jb {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = jb + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	qg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = qg
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[26])))
	jc = 0
	b4 = m.Env.PyObject_VectorcallMethod(m, qi, b+96, int32(-2147483646), jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	Fn3789(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jd {
		goto bB
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = je
	if je != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bB:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jf
	if b4 == jf {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = eW
		goto b
	}
	jg = Fn3934(m, l0, b4, b+172)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jh {
		goto bC
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ji
	if ji != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if jg == 1 {
		goto cE
	}
	if jg != 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = eW
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jj = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < jj {
		goto bD
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = jk
	if jk != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	b5 = B
	b6 = C
	b7 = w
	b8 = x
	b9 = y
	ca = z
	cb = A
	cc = D
	goto aZ
cV:
	pW = m.Env.PyObject_GetAttr(m, eS, iR)
	a = m.M
	bv = pW
	goto cW
cX:
	iY = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < iY {
		goto s
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = iZ
	if iZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	goto s
dX:
	p3 = m.Env.PyObject_GetAttr(m, eT, i0)
	a = m.M
	aj = p3
	goto dY
dZ:
	i2 = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if i2 < 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = eU
		goto b
	}
	i3 = i2
	goto d0
d1:
	i7 = m.Env.PyObject_IsTrue(m, cI)
	a = m.M
	if i7 < 0 {
		n = B
		o = C
		p = w
		q = x
		r = y
		k = z
		s = A
		t = D
		u = eU
		goto b
	}
	i8 = i7
	goto d2
d3:
	qf = m.Env.PyObject_GetAttr(m, eV, i9)
	a = m.M
	av = qf
	goto d4
cC:
	e0 = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e0
	if e0 == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jr = e0
d7:
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = js
	if js != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto Z
d6:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jq {
		goto Z
	}
	jr = jq
	goto d7
cv:
	qw = m.G1
	qx = m.Env.Py_EnterRecursiveCall(m, qw+19374)
	a = m.M
	if qx != 0 {
		goto bE
	}
	j2 = m.T0[j1].(func(*base.Module, int32, int32, int32) int32)(m, k, cf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if j2 != 0 {
		bF = j2
		goto aO
	}
	qy = m.Env.PyErr_Occurred(m)
	a = m.M
	if qy != 0 {
		goto bE
	}
	qz = m.G1
	qA = m.G12
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	m.Env.PyErr_SetString(m, qB, qz+55649)
	a = m.M
bE:
	bF = 0
	goto aO
cw:
	qD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = qE
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = kb
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = kb
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = q
	qF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = qF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	ag = b
	goto c
ct:
	qK = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	e4 = qK
	goto cu
cq:
	qS = m.G1
	qT = m.Env.Py_EnterRecursiveCall(m, qS+19374)
	a = m.M
	if qT != 0 {
		goto bF
	}
	kJ = m.T0[kI].(func(*base.Module, int32, int32, int32) int32)(m, aa, kH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kJ != 0 {
		bG = kJ
		goto aI
	}
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU != 0 {
		goto bF
	}
	qV = m.G1
	qW = m.G12
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	m.Env.PyErr_SetString(m, qX, qV+55649)
	a = m.M
bF:
	bG = 0
	goto aI
cr:
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = al
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dt == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < kR {
		goto ao
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kS
	if kS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	ag = b
	goto c
cm:
	q8 = m.G1
	q9 = m.Env.Py_EnterRecursiveCall(m, q8+19374)
	a = m.M
	if q9 != 0 {
		goto bG
	}
	k4 = m.T0[k3].(func(*base.Module, int32, int32, int32) int32)(m, ae, ci, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if k4 != 0 {
		bN = k4
		goto aD
	}
	ra = m.Env.PyErr_Occurred(m)
	a = m.M
	if ra != 0 {
		goto bG
	}
	rb = m.G1
	rc = m.G12
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	m.Env.PyErr_SetString(m, rd, rb+55649)
	a = m.M
bG:
	bN = 0
	goto aD
cn:
	rf = *(*int32)(unsafe.Add(a, uint32(l)+168))
	*(*int32)(unsafe.Add(a, uint32(I)+96)) = rf
	rg = *(*int32)(unsafe.Add(a, uint32(l)+164))
	*(*int32)(unsafe.Add(a, uint32(I)+100)) = rg
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(I)+124)) = ld
	*(*int32)(unsafe.Add(a, uint32(I)+120)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+116)) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = ld
	rh = *(*int32)(unsafe.Add(a, uint32(l)+160))
	*(*int32)(unsafe.Add(a, uint32(I)+104)) = rh
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = 9
	ag = l
	goto c
ck:
	rm = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	fd = rm
	goto cl
ci:
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lC
	if lC != 0 {
		f = aL
		g = ay
		e = aM
		h = dF
		i = dG
		j = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	f = aL
	g = ay
	e = aM
	h = dF
	i = dG
	j = 0
	goto a
cf:
	ru = m.G1
	rv = m.Env.Py_EnterRecursiveCall(m, ru+19374)
	a = m.M
	if rv != 0 {
		goto bH
	}
	lR = m.T0[lQ].(func(*base.Module, int32, int32, int32) int32)(m, ab, lP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lR != 0 {
		bO = lR
		goto ay
	}
	rw = m.Env.PyErr_Occurred(m)
	a = m.M
	if rw != 0 {
		goto bH
	}
	rx = m.G1
	ry = m.G12
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	m.Env.PyErr_SetString(m, rz, rx+55649)
	a = m.M
bH:
	bO = 0
	goto ay
cg:
	lW = Fn3934(m, S, bO, T+172)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lX {
		goto bI
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = lY
	if lY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bI:
	if lW == 1 {
		goto d8
	}
	if lW != 0 {
		f = S
		g = az
		e = T
		h = lU
		i = lV
		j = 0
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(T)+172))
	*(*int32)(unsafe.Add(a, uint32(T)+172)) = 0
	rA = *(*int32)(unsafe.Add(a, uint32(lZ)))
	dM = S
	dN = az
	ff = lZ
	cU = T
	dO = aP
	fg = rA
	goto ax
d8:
	*(*int64)(unsafe.Add(a, uint32(aP)+96)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if dL == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < l3 {
		goto ap
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = l4
	if l4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = 10
	ag = T
	goto c
ce:
	cV = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if cV == 2 {
		goto d9
	}
	if cV < 3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 2
	rE = m.G1
	rF = m.G25
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, rE+123429, d+64)
	a = m.M
	goto at
d9:
	ma = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mb {
		mc = ma
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = mb + 1
	rL = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	mc = rL
eb:
	fj = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	md = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < md {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = md + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = fi
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = fj
	me = 0
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = me
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = me
	cW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	rM = m.G31
	if cW == rM {
		goto bJ
	}
	rN = m.G30
	if cW == rN {
		goto bJ
	}
	rO = m.G5
	if cW != rO {
		goto ed
	}
bJ:
	rP = m.G31
	mh = base.B2i32(cW == rP)
ee:
	if mh == 0 {
		goto bK
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+56))
	if dQ != 0 {
		goto ef
	}
	mi = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = mi + 23475
	rQ = m.G27
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_Format(m, rR, mi+11168, d+32)
	a = m.M
	mj = 0
eg:
	f = v
	g = F
	e = d
	h = mj
	i = 116
	j = 0
	goto a
ea:
	fh = 0
	l7 = 115
	if !(fh <= cV) {
		f = v
		g = F
		e = d
		h = fh
		i = l7
		j = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cV
	l8 = m.G1
	if cV == 1 {
		goto eh
	}
	l9 = 30434
ei:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l8 + l9
	rI = m.G25
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, l8+59554, d+80)
	a = m.M
	f = v
	g = F
	e = d
	h = fh
	i = l7
	j = 0
	goto a
eh:
	l9 = 123923
	goto ei
bK:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = mU
	mV = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[20])))
	ft = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[27])))
	sm = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, sl, ft, sm)
	a = m.M
	if c0 == mU {
		goto ej
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mW {
		af = c0
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = mW + 1
	af = c0
bL:
	mZ = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[20])))
	fu = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[28])))
	sr = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	c1 = m.Env.X_PyDict_GetItem_KnownHash(m, sq, fu, sr)
	a = m.M
	if c1 == 0 {
		goto ek
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < m0 {
		at = c1
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = m0 + 1
	at = c1
bM:
	dW = *(*int32)(unsafe.Add(a, uint32(G)+56))
	if dW != 0 {
		goto el
	}
	m3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = m3 + 23475
	sv = m.G27
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, m3+11168, d+16)
	a = m.M
	nD = at
em:
	bP = v
	bQ = F
	bR = af
	bS = d
	bT = nD
	bU = 119
	goto l
ef:
	rT = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[29])))
	rU = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(rU)+72))
	if ml == 0 {
		goto en
	}
	rV = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, dQ, mk)
	a = m.M
	as = rV
eo:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = as
	mm = 116
	if as == 0 {
		fA = v
		fB = F
		fC = d
		fD = mm
		goto x
	}
	rX = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[5])))
	if as != mn {
		goto ep
	}
	dR = 0
aq:
	mq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < mq {
		goto bN
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mr
	if mr != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bN:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = fl
	if dR == fl {
		goto bK
	}
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ms
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[30])))
	aQ = Fn3802(m, r3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aQ
	if aQ == ms {
		nH = fl
		goto au
	}
	fm = 0
	dS = 117
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[28])))
	aA = Fn3802(m, r5)
	a = m.M
	if aA != 0 {
		goto eq
	}
	f = v
	g = F
	e = d
	h = fm
	i = dS
	j = 0
	goto a
ed:
	mf = 0
	mg = m.Env.PyObject_IsTrue(m, cW)
	a = m.M
	if mg < mf {
		mj = mf
		goto eg
	}
	mh = mg
	goto ee
en:
	rW = m.Env.PyObject_GetAttr(m, dQ, mk)
	a = m.M
	as = rW
	goto eo
ep:
	mo = *(*int32)(unsafe.Add(a, uint32(as)+4))
	rY = m.G36
	if mo == rY {
		rZ = *(*int32)(unsafe.Add(a, uint32(as)+8))
		dR = (rZ ^ -1) & 1
		goto aq
	}
	r0 = m.G35
	if mo == r0 {
		sP = *(*float64)(unsafe.Add(a, uint32(as)+8))
		dR = base.F64_ne(sP, float64(0))
		goto aq
	}
	fk = 0
	r1 = m.Env.PyObject_RichCompare(m, as, mn, int32(3))
	a = m.M
	mp = Fn3936(m, r1)
	a = m.M
	if mp < fk {
		f = v
		g = F
		e = d
		h = fk
		i = mm
		j = fk
		goto a
	}
	dR = mp
	goto aq
eq:
	dT = *(*int32)(unsafe.Add(a, uint32(G)+56))
	if dT == 0 {
		mt = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = mt + 23475
		r6 = m.G27
		r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
		r8 = m.Env.PyErr_Format(m, r7, mt+11168, d+48)
		a = m.M
		f = v
		g = F
		e = d
		h = fm
		i = dS
		j = aA
		goto a
	}
	r9 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[29])))
	sa = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(sa)+72))
	if mv == 0 {
		goto er
	}
	sb = m.T0[mv].(func(*base.Module, int32, int32) int32)(m, dT, mu)
	a = m.M
	cm = sb
es:
	if cm == 0 {
		f = v
		g = F
		e = d
		h = fm
		i = dS
		j = aA
		goto a
	}
	sd = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	se = m.G43
	if sd == se {
		goto et
	}
	mA = d + 100
	cX = aA
	fp = 0
	mB = -2147483646
eu:
	sf = m.G36
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = sf
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fp
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = cm
	cY = Fn3838(m, cX, mA, mB, 0)
	a = m.M
	Fn3789(m, fp)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mC {
		goto bO
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mD
	if mD != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bO:
	mE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mE {
		goto bP
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mF
	if mF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bP:
	if cY == 0 {
		fA = v
		fB = F
		fC = d
		fD = dS
		goto x
	}
	sg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	sh = m.G43
	if sg == sh {
		goto ev
	}
	fq = 0
	mK = d + 96 | 4
	cZ = aQ
	mL = -2147483644
ew:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fq
	si = *(*int32)(unsafe.Add(a, uint32(G)+12))
	sj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(G)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = sk
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = si
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = cY
	mM = 0
	cn = Fn3838(m, cZ, mK, mL, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = cn
	Fn3789(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < mN {
		goto bQ
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = mO
	if mO != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bQ:
	mP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < mP {
		goto bR
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mQ
	if mQ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bR:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = fr
	if cn == fr {
		nH = fr
		goto au
	}
	fs = 0
	Fn3844(m, cn, fs, fs)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mR {
		goto bS
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mS
	if mS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bS:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = mT
	f = v
	g = F
	e = d
	h = fs
	i = 117
	j = mT
	goto a
er:
	sc = m.Env.PyObject_GetAttr(m, dT, mu)
	a = m.M
	cm = sc
	goto es
et:
	fn = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mw {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mw + 1
ex:
	mx = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mx {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = mx + 1
ey:
	my = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < my {
		goto bT
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mz
	if mz != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bT:
	mA = d + 96
	cX = fn
	fp = fo
	mB = 3
	goto eu
ev:
	dU = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	mG = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mG {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = mG + 1
ez:
	mH = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < mH {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = mH + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = dV
	mI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mI {
		goto bU
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mJ
	if mJ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bU:
	fq = dU
	mK = d + 96
	cZ = dV
	mL = 5
	goto ew
ej:
	mX = m.Env.PyErr_Occurred(m)
	a = m.M
	if mX == 0 {
		goto eB
	}
	sn = m.G11
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = m.Env.PyErr_GivenExceptionMatches(m, mX, so)
	a = m.M
	if sp == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	mY = Fn3811(m, ft)
	a = m.M
	if mY == 0 {
		goto aw
	}
	af = mY
	goto bL
bV:
	nD = 0
	goto em
ek:
	m1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m1 == 0 {
		goto eC
	}
	ss = m.G11
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_GivenExceptionMatches(m, m1, st)
	a = m.M
	if su == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	m2 = Fn3811(m, fu)
	a = m.M
	if m2 == 0 {
		goto bV
	}
	at = m2
	goto bM
el:
	sy = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[29])))
	sz = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(sz)+72))
	if m5 == 0 {
		goto eD
	}
	sA = m.T0[m5].(func(*base.Module, int32, int32) int32)(m, dW, m4)
	a = m.M
	co = sA
eE:
	m6 = 119
	if co == 0 {
		bP = v
		bQ = F
		bR = af
		bS = d
		bT = at
		bU = m6
		goto l
	}
	sC = *(*int32)(unsafe.Add(a, uint32(at)+4))
	sD = m.G43
	if sC == sD {
		goto eF
	}
	c2 = at
	cp = 0
	nb = d + 100
	nc = -2147483646
eG:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = co
	sE = m.G36
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = sE
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = cp
	nd = 0
	sF = Fn3838(m, c2, nb, nc, nd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = sF
	if cp == nd {
		goto ar
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ne {
		goto ar
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nf
	if nf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ar:
	ng = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ng {
		goto bW
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = nh
	if nh != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bW:
	ni = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ni {
		goto bX
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nj
	if nj != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bX:
	nk = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if nk != 0 {
		goto eH
	}
	bP = v
	bQ = F
	bR = af
	bS = d
	bT = 0
	bU = m6
	goto l
eD:
	sB = m.Env.PyObject_GetAttr(m, dW, m4)
	a = m.M
	co = sB
	goto eE
eF:
	fv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < m7 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = m7 + 1
eI:
	m8 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < m8 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = m8 + 1
eJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < m9 {
		goto bY
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = na
	if na != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bY:
	c2 = fv
	cp = fw
	nb = d + 96
	nc = 3
	goto eG
eH:
	sG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	sH = m.G43
	if sG == sH {
		goto eK
	}
	sI = *(*int32)(unsafe.Add(a, uint32(d)+168))
	c3 = af
	np = d + 96 | 4
	nq = sI
	nr = -2147483644
eL:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = nq
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = nk
	sJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	sK = *(*int32)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = sK
	sL = *(*int32)(unsafe.Add(a, uint32(G)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = sL
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = sJ
	ns = 0
	sM = Fn3838(m, c3, np, nr, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = sM
	dY = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if dY == ns {
		goto as
	}
	nt = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < nt {
		goto as
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = nu
	if nu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(d)+160))
	nv = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < nv {
		goto bZ
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = nw
	if nw != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bZ:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ny {
		goto b0
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = nz
	if nz != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
b0:
	nA = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if nA == 0 {
		nG = nx
		goto av
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = nA
	if dZ == 0 {
		bX = v
		cq = d
		goto i
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < nB {
		bX = v
		cq = d
		goto i
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = nC
	if nC != 0 {
		bX = v
		cq = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	bX = v
	cq = d
	goto i
eK:
	dX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = dX
	fx = *(*int32)(unsafe.Add(a, uint32(af)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < nl {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = nl + 1
eM:
	nm = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nm {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = nm + 1
eN:
	nn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nn {
		goto b1
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = no
	if no != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b1:
	c3 = fx
	np = d + 96
	nq = dX
	nr = 5
	goto eL
}
func Fn7713(m *base.Module, l0 int32) int32 {
	a := m.M
	var pF, b, pG, gm, pH, pI, pJ, gn, gp, dp, dq, gq, gr, gs, gt, gu int32
	var gv, ex, pK, pL, pM, pN, ey, gw, ez, gx, pO, gy, eA, pP, eB, pQ int32
	var gz, eC, gA, gB, eD, gC, gD, eE, s, bT, gE, gF, eF, pR, pS, be int32
	var dr, aK, pT, pU, gG, gH, pV, gI, gJ, eG, bU, pW, pX, eH, ds, eI int32
	var eJ, dt, du, eK, eL, dv, eM, pY, pZ, gK, gL, dw, p0, dx, gM, gN int32
	var p1, gO, gP, eN, dy, gQ, p2, gR, gS, eO, eP, gT, gU, gV, gW, gX int32
	var eQ, eR, p3, p4, p5, gY, eS, p6, gZ, p7, g0, p8, g1, bV, g2, g3 int32
	var g4, g5, p9, qa, eT, qb, qc, qd, g6, g7, g8, g9, ha, hb, hc, qe int32
	var qf, qg, qh, qi, qj, eU, qk, ql, qm, qn, eV, qo, qp, hd, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, ac, qF, eW int32
	var qG, qH, qI, qJ, dz, qK, qL, qM, qN, he, t, eX, hf, hg, bf, hh int32
	var bg, hi, qO, qP, qQ, hj, hk, bh, hl, qR, qS, qT, hm, hn, bi, ho int32
	var qU, qV, qW, hp, hq, hr, hs, ht, qX, eY, qY, aL, hu, qZ, hv, bj int32
	var hw, q0, q1, q2, hx, hy, hz, hA, dA, q3, q4, q5, eZ, q6, u, e0 int32
	var hB, hC, bk, hD, bl, hE, q7, q8, q9, hF, hG, bm, hH, ra, rb, rc int32
	var hI, hJ, bn, hK, rd, re, rf, hL, hM, hN, hO, aC, rg, rh, ri, rj int32
	var rk, rl, bo, bp, rm, rn, ro, rp, e1, hP, bq, rq, rr, rs, hQ, hR int32
	var hS, hT, hU, hV, rt, ru, bW, rv, rw, br, hW, hX, hY, hZ, rx, ry int32
	var rz, h0, h1, h2, rA, rB, bX, rC, rD, bs, h3, h4, dB, h5, rE, rF int32
	var rG, h6, h7, rH, rI, bt, h8, p, h9, ia, ib, i, aM, ic, id, n int32
	var e2, ie, rJ, rK, d, bu, ig, rL, rM, ih, ii, U, ij, ik, rN, rO int32
	var rP, il, im, rQ, rR, rS, rT, rU, rV, in, rW, rX, io, ip, iq, ir int32
	var bY, V, is, it, rY, rZ, r0, e3, iu, r1, r2, r3, bZ, r4, r5, r6 int32
	var r7, ad, r8, r9, e4, iv, b0, sa, sb, sc, iw, sd, se, ix, iy, iz int32
	var iA, b1, W, iB, iC, sf, sg, sh, e5, iD, si, sj, sk, b2, sl, sm int32
	var sn, so, ag, sp, b3, sq, sr, ss, iE, st, su, iF, iG, iH, iI, dC int32
	var ah, e6, iJ, sv, sw, sx, b4, sy, sz, sA, sB, ai, sC, b5, sD, sE int32
	var sF, iK, sG, sH, iL, iM, iN, iO, dD, aj, e7, iP, sI, sJ, sK, b6 int32
	var sL, sM, sN, sO, ak, sP, b7, sQ, sR, sS, iQ, sT, sU, iR, iS, iT int32
	var iU, dE, aD, iV, iW, sV, sW, sX, e8, b8, sY, sZ, s0, s1, aN, s2 int32
	var b9, iX, s3, s4, aO, iY, iZ, s5, s6, s7, i0, s8, s9, i1, i2, i3 int32
	var i4, i5, ta, tb, X, i6, tc, dF, td, te, bv, i7, tf, dG, tg, aP int32
	var i8, ca, i9, ja, jb, jc, jd, bw, je, jf, cb, jg, jh, th, ti, tj int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, tk, tl, aQ, tm, tn int32
	var bx, aR, al, aE, jt, ju, jv, jw, to, tp, aS, jx, jy, tq, tr, by int32
	var jz, bz, jA, jB, jC, jD, jE, q, jF, jG, jH, jI, jJ, f, jK, jL int32
	var h, bA, e9, jM, ts, tt, c, jN, tu, tv, jO, jP, am, jQ, jR, tw int32
	var tx, ty, jS, jT, tz, tA, tB, tC, tD, tE, jU, tF, tG, jV, jW, jX int32
	var jY, dH, an, fa, jZ, tH, tI, tJ, cc, tK, tL, tM, tN, ao, tO, cd int32
	var tP, tQ, tR, j0, tS, tT, j1, j2, j3, j4, ce, Y, j5, j6, tU, tV int32
	var tW, fb, j7, tX, tY, tZ, cf, t0, t1, t2, t3, ap, t4, cg, t5, t6 int32
	var t7, j8, t8, t9, j9, ka, kb, kc, ch, Z, kd, ke, ua, ub, uc, kf int32
	var kg, ud, ue, uf, fc, ci, ug, uh, ui, uj, aq, uk, cj, ul, um, un int32
	var kh, uo, up, ki, kj, kk, kl, dI, ar, fd, km, uq, ur, us, ck, ut int32
	var uu, uv, uw, as, ux, cl, uy, uz, uA, kn, uB, uC, ko, kp, kq, kr int32
	var dJ, at, fe, ks, uD, uE, uF, cm, uG, uH, uI, uJ, au, uK, cn, uL int32
	var uM, uN, kt, uO, uP, ku, kv, kw, kx, dK, aF, ky, kz, uQ, uR, uS int32
	var ff, co, uT, uU, uV, uW, aT, uX, cp, kA, uY, uZ, aU, kB, kC, u0 int32
	var u1, u2, kD, u3, u4, kE, kF, kG, kH, kI, u5, u6, aa, u7, dL, u8 int32
	var u9, bB, va, fg, vb, aV, kJ, cq, kK, kL, kM, kN, bC, bD, bE, kO int32
	var kP, bF, kQ, kR, kS, kT, vc, vd, ve, dM, kU, kV, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, vf, vg, aW, vh, vi, bG, av, k4, k5, k6, k7, dN int32
	var dO, vj, vk, aX, k8, vl, vm, bH, k9, bI, la, lb, lc, ld, r, le int32
	var lf, lg, lh, li, lj, l, lk, ll, lm, ln, o, lo, fh, lp, vn, vo int32
	var e, lq, lr, vp, vq, ls, lt, aw, lu, lv, vr, vs, vt, vu, vv, vw int32
	var lw, vx, vy, lx, ly, lz, lA, dP, ax, lB, lC, vz, vA, vB, fi, cr int32
	var vC, vD, vE, vF, ay, vG, cs, vH, vI, vJ, lD, vK, vL, lE, lF, lG int32
	var lH, bJ, v, lI, lJ, vM, vN, vO, lK, lL, vP, vQ, vR, fj, lM, vS int32
	var vT, vU, ct, vV, vW, vX, vY, ae, vZ, v0, fk, lN, cu, v1, v2, v3 int32
	var lO, v4, v5, lP, lQ, lR, lS, dQ, az, fl, lT, v6, v7, v8, cv, v9 int32
	var wa, wb, wc, aA, wd, cw, we, wf, wg, lU, wh, wi, lV, lW, lX, lY int32
	var dR, aG, lZ, l1, wj, wk, wl, fm, cx, wm, wn, wo, wp, aY, wq, cy int32
	var l2, wr, ws, aZ, l3, l4, l5, wt, wu, wv, l6, ww, wx, l7, l8, l9 int32
	var ma, mb, wy, wz, ab, fn, wA, dS, wB, wC, bK, fo, wD, dT, wE, a0 int32
	var mc, cz, md, me, mf, mg, mh, bL, mi, mj, mk, ml, wF, wG, wH, fp int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, bM, mw, mx, wI, wJ, wK int32
	var my, mz, mA, mB, mC, aH, aI, aJ, fq, fr, fs, ft, mD, a1, a2, a3 int32
	var a4, mE, mF, mG, mH, mI, mJ, fu, fv, x, y, z, A, B, C, mK int32
	var fw, fx, fy, fz, fA, mL, mM, fB, bN, mN, mO, mP, mQ, mR, mS, mT int32
	var mU, mV, mW, dU, dV, dW, dX, dY, dZ, d0, d1, mX, mY, mZ, m0, m1 int32
	var m2, m3, m4, m5, m6, fC, m7, m8, m9, d2, d3, d4, d5, bO, na, nb int32
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, fD, nq int32
	var nr, ns, nt, nu, fE, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF int32
	var nG, fF, cA, cB, cC, cD, cE, cF, fG, cG, cH, cI, fH, nH, nI, nJ int32
	var fI, nK, nL, nM, nN, nO, nP, nQ, D, E, F, G, H, I, cJ, nR int32
	var nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7 int32
	var n8, n9, oa, ob, oc, od, oe, of, og, d6, d7, cK, cL, cM, cN, cO int32
	var cP, cQ, oh, oi, oj, ok, ol, om, on, oo, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB int32
	var oC, d8, d9, ea, eb, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, oO, cR, cS, oP, bP, bQ, bR, bS int32
	var oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, gg, o1, o2, o3, o4 int32
	var o5, o6, o7, o8, o9, pa, J, K, L, w, N, O, P, Q, R, S int32
	var T, pb, pc, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, pd, pe, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, pf, pg, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, em, en, eo, ep, eq, er, es, et, eu, ev, ph, pi, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, pj, pk, pl, pm, pn, po, pp, pq, pr, ps int32
	var pt, pu, pv, wL, wM, wN, gh, gi, pw, px, py, pz, af, j, g, k int32
	var wO, pA, wP, wQ, gj, pB, ew, wR, pC, pD, wS, wT, wU, wV, aB, wW int32
	var wX, pE, gk, gl int32
	var wY, wZ, w0, w1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pO, r8, sp, sC, sP, s2, tc, tO, t4, uk, ux, uK, uX, u7, vG, vZ
	_, _, _ = wd, wq, wA
	pF = m.G0
	b = pF - 256
	m.G0 = b
	pG = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[31])))
	if gm == 0 {
		goto b6
	}
	if gm != l0 {
		goto b7
	}
	gk = 0
	gl = b
ab:
	m.G0 = gl + 256
	return gk
b6:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gn {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gn + 1
b8:
	gp = m.G1
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[31]))) = l0
	dp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[32]))) = dp
	dq = 0
	if dp == dq {
		af = dq
		goto f
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gq {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gq + 1
b9:
	gr = m.G1
	gs = m.Env.PyImport_AddModuleRef(m, gr+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[33]))) = gs
	if gs == 0 {
		af = dq
		goto f
	}
	gt = m.G1
	gu = m.Env.PyImport_AddModuleRef(m, gt+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[34]))) = gu
	if gu == 0 {
		af = dq
		goto f
	}
	gv = 0
	ex = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[31])))
	pL = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33])))
	pM = m.Env.PyObject_SetAttrString(m, pK, ex+104650, pL)
	a = m.M
	if pM < gv {
		af = gv
		goto f
	}
	pN = m.G7
	ey = *(*int32)(unsafe.Add(a, uint32(pN)))
	if ey&-65536 == 51314688 {
		goto ca
	}
	gw = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ey) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ey)>>(uint(gw)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ez + 89180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ez + 61061
	gx = b + 48
	pO = m.Env.PyOS_snprintf(m, gx, int32(200), ez+91543, b+gw)
	a = m.M
	gy = 1
	eA = 0
	pP = m.Env.PyErr_WarnEx(m, eA, gx, gy)
	a = m.M
	if pP < eA {
		j = gy
		g = b
		k = eA
		goto a
	}
ca:
	eB = 0
	pQ = m.G1
	gz = m.Env.PyTuple_New(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[35]))) = gz
	if gz == eB {
		af = eB
		goto f
	}
	eC = 0
	gA = m.G1
	gB = m.Env.PyBytes_FromStringAndSize(m, gA+123923, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[36]))) = gB
	if gB == eC {
		af = eC
		goto f
	}
	eD = 0
	gC = m.G1
	gD = m.Env.PyUnicode_FromStringAndSize(m, gC+123923, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[37]))) = gD
	if gD == eD {
		af = eD
		goto f
	}
	eE = 0
	s = m.Env.PyBytes_FromStringAndSize(m, eE, int32(2861))
	a = m.M
	if s == eE {
		j = 1
		g = b
		k = eE
		goto a
	}
	bT = s + 16
	gE = 0
	gF = gE
	eF = gE
cb:
	pR = m.G1
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(pR+411920+eF))))
	be = gF
	dr = pS | 65280
	aK = eF + 1
cc:
	if dr&1 == 0 {
		goto cd
	}
	pT = m.G1
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(pT+411920+aK))))
	*(*uint8)(unsafe.Add(a, uint32(bT+be))) = uint8(pU)
	gG = 1
	dt = be + gG
	du = aK + gG
ce:
	if 2861 <= uint32(dt) {
		goto cf
	}
	if dr&512 == 0 {
		gF = dt
		eF = du
		goto cb
	}
	be = dt
	dr = int32(uint32(dr) >> 1)
	aK = du
	goto cc
b7:
	pH = m.G1
	pI = m.G6
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	m.Env.PyErr_SetString(m, pJ, pH+122548)
	a = m.M
	gk = -1
	gl = b
	goto ab
g:
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[31])))
	if wX != 0 {
		goto cg
	}
	pE = -1
ch:
	gk = pE
	gl = aB
	goto ab
a:
	wO = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[31])))
	if pA == 0 {
		goto ci
	}
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[32])))
	if k^1|base.B2i32(wQ == 0) != 0 {
		ew = pA
		goto cj
	}
	gj = m.G1
	Fn7739(m, gj+89175, j, gj+2712)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[31])))
	if pB == 0 {
		aB = g
		goto g
	}
	ew = pB
cj:
	wR = m.G1
	*(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[31]))) = 0
	pC = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < pC {
		aB = g
		goto g
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = pD
	if pD != 0 {
		aB = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	aB = g
	goto g
f:
	j = 1
	g = b
	k = af
	goto a
cf:
	if du != 1520 {
		goto ck
	}
	eK = 0
	eL = eK
	dv = eK
	eM = eK
cl:
	pY = m.G1
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(pY+411392+dv))))
	gK = pZ & 511
	gL = 0
	dw = m.Env.PyUnicode_DecodeUTF8(m, bT+eL, gK, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	if dw == gL {
		dx = dw
		goto ac
	}
	if uint32(eM) < 20 {
		dx = dw
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dx = p0
ac:
	if dx != 0 {
		goto cm
	}
	gM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gM {
		goto ad
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gN
	if gN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	af = 0
	goto f
cd:
	gH = aK + 2
	pV = m.G1
	gI = pV + 411920 + aK
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(gI))))
	eG = gJ & 255
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(gI+1))))
	if gJ <= -1 {
		goto cn
	}
	eH = gH
	ds = bU
	eI = eG
ae:
	eJ = ds + 3
	if eJ == 0 {
		goto co
	}
	base.MemoryCopy(m, bT+be, bT+(be-(eI+ds))+-3, eJ)
co:
	dt = eJ + be
	du = eH
	goto ce
cn:
	if !(base.I32_extend8_s(bU) < 0) {
		eH = gH
		ds = bU & 31
		eI = bU<<2&384 + eG
		goto ae
	}
	pW = m.G1
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(pW+411920+aK+2))))
	eH = aK + 3
	ds = pX
	eI = bU<<7&16256 + eG
	goto ae
af:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = py
	g = b
	k = pz
	goto a
ck:
	wL = m.G1
	wM = m.G6
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	m.Env.PyErr_SetString(m, wN, wL+89834)
	a = m.M
	gh = 0
	gi = 1
	pw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pw {
		j = gi
		g = b
		k = gh
		goto a
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = px
	if px != 0 {
		j = gi
		g = b
		k = gh
		goto a
	}
	py = gi
	pz = gh
	goto af
cp:
	eN = gO
	dy = -44
cq:
	gQ = m.G1
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+411872+dy+44))))
	gR = p2 & 127
	gS = m.Env.PyBytes_FromStringAndSize(m, bT+eN, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ+955492+dy+788))) = gS
	if gS != 0 {
		goto cr
	}
	eO = 0
	eP = 1
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gT {
		j = eP
		g = b
		k = eO
		goto a
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	if gU == 0 {
		py = eP
		pz = eO
		goto af
	}
	j = eP
	g = b
	k = eO
	goto a
cm:
	p1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(p1+955492+dv+268))) = dx
	gO = eL + gK
	gP = eM + 1
	if gP != 119 {
		eL = gO
		dv = dv + 4
		eM = gP
		goto cl
	}
	goto cp
cs:
	gW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gW {
		goto ag
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gX
	if gX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	eQ = 268
ct:
	eR = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3+955492+eQ)))
	p5 = m.Env.PyObject_Hash(m, p4)
	a = m.M
	if p5 == -1 {
		af = eR
		goto f
	}
	gY = eQ + 4
	if gY != 788 {
		eQ = gY
		goto ct
	}
	eS = 1
	p6 = m.G1
	gZ = m.Env.PyLong_FromLong(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[38]))) = gZ
	if gZ == 0 {
		j = eS
		g = b
		k = eR
		goto a
	}
	p7 = m.G1
	g0 = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[39]))) = g0
	if g0 == 0 {
		j = eS
		g = b
		k = eR
		goto a
	}
	p8 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = p8
	g1 = 1
	bV = m.Env.PyTuple_Pack(m, g1, b)
	a = m.M
	if bV == 0 {
		goto cu
	}
	g2 = m.G1
	g3 = Fn7714(m, 0, g2+785856, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[40]))) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < g4 {
		eT = g3
		goto cv
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g5
	if g5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cw:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[40])))
	eT = qa
cv:
	if eT != 0 {
		g6 = eT
		goto ah
	}
cu:
	qb = m.Env.PyErr_Occurred(m)
	a = m.M
	if qb == 0 {
		goto cx
	}
	j = g1
	g = b
	k = 1
	goto a
cr:
	gV = dy + 4
	if gV != 0 {
		eN = eN + gR
		dy = gV
		goto cq
	}
	goto cs
ah:
	g7 = m.G1
	g8 = 0
	g9 = Fn7714(m, g6, g7+785944, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[41]))) = g9
	if g9 == g8 {
		goto cy
	}
	ha = m.G1
	hb = 0
	hc = Fn7714(m, hb, ha+785964, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[42]))) = hc
	if hc != 0 {
		goto cz
	}
cy:
	qe = m.Env.PyErr_Occurred(m)
	a = m.M
	if qe != 0 {
		goto b
	}
cz:
	qf = m.Env.PyErr_Occurred(m)
	a = m.M
	if qf != 0 {
		goto b
	}
	qg = m.Env.PyErr_Occurred(m)
	a = m.M
	if qg != 0 {
		goto b
	}
	qh = m.Env.PyErr_Occurred(m)
	a = m.M
	if qh != 0 {
		goto b
	}
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[43])))
	if qj == 0 {
		goto cA
	}
	eU = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[31])))
	ql = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[44])))
	qm = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[45])))
	qn = m.Env.PyObject_SetAttr(m, qk, ql, qm)
	a = m.M
	if qn < 0 {
		goto b
	}
cA:
	eV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eV == 0 {
		goto b
	}
	qo = m.G1
	qp = m.Env.PyDict_GetItemString(m, eV, qo+89180)
	a = m.M
	if qp != 0 {
		goto cB
	}
	hd = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[31])))
	qr = m.Env.PyDict_SetItemString(m, eV, hd+89180, qq)
	a = m.M
	if qr < 0 {
		goto b
	}
cB:
	qs = Fn7715(m)
	a = m.M
	if qs < 0 {
		goto b
	}
	qt = Fn7716(m)
	a = m.M
	if qt < 0 {
		goto b
	}
	qu = Fn7717(m)
	a = m.M
	if qu < 0 {
		goto b
	}
	qv = Fn7718(m)
	a = m.M
	if qv < 0 {
		goto b
	}
	qw = Fn7719(m)
	a = m.M
	if qw < 0 {
		goto b
	}
	qx = Fn7720(m)
	a = m.M
	if qx < 0 {
		goto b
	}
	qy = Fn7721(m)
	a = m.M
	if qy < 0 {
		goto b
	}
	qz = Fn7722(m)
	a = m.M
	if qz < 0 {
		goto b
	}
	qA = Fn7723(m)
	a = m.M
	if qA < 0 {
		goto b
	}
	qB = Fn7724(m)
	a = m.M
	if qB < 0 {
		goto b
	}
	qC = Fn7725(m)
	a = m.M
	if qC < 0 {
		goto b
	}
	qD = Fn7726(m)
	a = m.M
	if qD < 0 {
		goto b
	}
	qE = Fn7727(m)
	a = m.M
	if qE < 0 {
		goto b
	}
	ac = 1
	qF = Fn7728(m)
	a = m.M
	if qF < 0 {
		af = ac
		goto f
	}
	eW = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[32])))
	qH = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[46])))
	qI = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[47])))
	qJ = m.Env.PyDict_SetItem(m, qG, qH, qI)
	a = m.M
	if 0 <= qJ {
		goto cC
	}
	j = 3
	g = b
	k = ac
	goto a
cx:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[40])))
	g6 = qd
	goto ah
b:
	pv = 1
	j = pv
	g = b
	k = pv
	goto a
cC:
	dz = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[51])))
	he = 0
	t = Fn7729(m, qN, b+48, 3, he, he)
	a = m.M
	if t == 0 {
		j = 9
		g = b
		k = ac
		goto a
	}
	eX = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[50])))
	hg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[49])))
	bf = 9
	hh = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[48])))
	bg = Fn7730(m, t, hh)
	a = m.M
	if bg == 0 {
		cR = bf
		cS = t
		goto m
	}
	hi = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[32])))
	qQ = m.Env.PyDict_SetItem(m, qP, hh, bg)
	a = m.M
	if qQ < hi {
		d8 = bf
		d9 = bg
		ea = t
		eb = hi
		goto r
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hj {
		goto ai
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hk
	if hk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ai:
	bh = Fn7730(m, t, hg)
	a = m.M
	if bh == 0 {
		cR = bf
		cS = t
		goto m
	}
	hl = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[32])))
	qT = m.Env.PyDict_SetItem(m, qS, hg, bh)
	a = m.M
	if qT < hl {
		d8 = bf
		d9 = bh
		ea = t
		eb = hl
		goto r
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hm {
		goto aj
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hn
	if hn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aj:
	bi = Fn7730(m, t, hf)
	a = m.M
	if bi == 0 {
		cR = bf
		cS = t
		goto m
	}
	ho = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[32])))
	qW = m.Env.PyDict_SetItem(m, qV, hf, bi)
	a = m.M
	if qW < ho {
		a1 = bf
		a2 = bi
		a3 = t
		a4 = ho
		goto i
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hp {
		goto ak
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hq
	if hq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ak:
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		goto al
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hs
	if hs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	ht = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qX
	eY = 0
	qY = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[53])))
	aL = Fn7729(m, qY, b+48, 1, eY, eY)
	a = m.M
	if aL != 0 {
		goto cD
	}
	j = 10
	g = b
	k = 1
	goto a
s:
	if bd == 0 {
		goto y
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pj {
		goto y
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pk
	if pk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
y:
	if bc == 0 {
		goto z
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pl {
		goto z
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pm
	if pm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	if a9 == 0 {
		goto A
	}
	pn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pn {
		goto A
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = po
	if po != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if bb == 0 {
		goto B
	}
	pp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pp {
		goto B
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pq
	if pq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	if a8 == 0 {
		goto C
	}
	pr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pr {
		goto C
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ps
	if ps != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	if ba == 0 {
		j = a5
		g = a6
		k = a7
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pt {
		j = a5
		g = a6
		k = a7
		goto a
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pu
	if pu != 0 {
		j = a5
		g = a6
		k = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	j = a5
	g = a6
	k = a7
	goto a
am:
	ph = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ph {
		a5 = em
		a6 = en
		a7 = eo
		a8 = eq
		a9 = er
		ba = es
		bb = et
		bc = eu
		bd = ev
		goto s
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = pi
	if pi != 0 {
		a5 = em
		a6 = en
		a7 = eo
		a8 = eq
		a9 = er
		ba = es
		bb = et
		bc = eu
		bd = ev
		goto s
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	a5 = em
	a6 = en
	a7 = eo
	a8 = eq
	a9 = er
	ba = es
	bb = et
	bc = eu
	bd = ev
	goto s
t:
	if di == 0 {
		a5 = df
		a6 = dg
		a7 = dh
		a8 = dj
		a9 = dk
		ba = dl
		bb = dm
		bc = dn
		bd = do
		goto s
	}
	em = df
	en = dg
	eo = dh
	ep = di
	eq = dj
	er = dk
	es = dl
	et = dm
	eu = dn
	ev = do
	goto am
D:
	pf = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < pf {
		df = c4
		dg = c5
		dh = c6
		di = c7
		dj = c9
		dk = da
		dl = db
		dm = dc
		dn = dd
		do = de
		goto t
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = pg
	if pg != 0 {
		df = c4
		dg = c5
		dh = c6
		di = c7
		dj = c9
		dk = da
		dl = db
		dm = dc
		dn = dd
		do = de
		goto t
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	df = c4
	dg = c5
	dh = c6
	di = c7
	dj = c9
	dk = da
	dl = db
	dm = dc
	dn = dd
	do = de
	goto t
u:
	if cX == 0 {
		df = cT
		dg = cU
		dh = cV
		di = cW
		dj = cY
		dk = cZ
		dl = c0
		dm = c1
		dn = c2
		do = c3
		goto t
	}
	c4 = cT
	c5 = cU
	c6 = cV
	c7 = cW
	c8 = cX
	c9 = cY
	da = cZ
	db = c0
	dc = c1
	dd = c2
	de = c3
	goto D
an:
	pd = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < pd {
		cT = ec
		cU = b
		cV = ac
		cW = ee
		cX = ef
		cY = eg
		cZ = eh
		c0 = ei
		c1 = ej
		c2 = ek
		c3 = el
		goto u
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = pe
	if pe != 0 {
		cT = ec
		cU = b
		cV = ac
		cW = ee
		cX = ef
		cY = eg
		cZ = eh
		c0 = ei
		c1 = ej
		c2 = ek
		c3 = el
		goto u
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	cT = ec
	cU = b
	cV = ac
	cW = ee
	cX = ef
	cY = eg
	cZ = eh
	c0 = ei
	c1 = ej
	c2 = ek
	c3 = el
	goto u
e:
	pb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pb {
		goto ao
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pc
	if pc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	if K == 0 {
		cT = J
		cU = b
		cV = ac
		cW = L
		cX = N
		cY = O
		cZ = P
		c0 = Q
		c1 = R
		c2 = S
		c3 = T
		goto u
	}
	ec = J
	ed = K
	ee = L
	ef = N
	eg = O
	eh = P
	ei = Q
	ej = R
	ek = S
	el = T
	goto an
ap:
	pa = 0
	J = o1
	K = pa
	L = o2
	w = o3
	N = pa
	O = o4
	P = o5
	Q = o6
	R = o7
	S = o8
	T = o9
	goto e
aq:
	gg = 0
	o1 = oV
	o2 = gg
	o3 = oW
	o4 = oX
	o5 = oY
	o6 = oZ
	o7 = o0
	o8 = gg
	o9 = gg
	goto ap
ar:
	oV = oQ
	oW = oR
	oX = oS
	oY = 0
	oZ = oT
	o0 = oU
	goto aq
j:
	oQ = bP
	oR = bQ
	oS = bR
	oT = bS
	oU = 0
	goto ar
m:
	oP = 0
	bP = cR
	bQ = cS
	bR = oP
	bS = oP
	goto j
E:
	oO = 0
	J = f7
	K = f8
	L = oO
	w = f9
	N = oO
	O = ga
	P = gb
	Q = gc
	R = gd
	S = ge
	T = gf
	goto e
F:
	f7 = fZ
	f8 = f0
	f9 = f1
	ga = f2
	gb = f3
	gc = f4
	gd = f5
	ge = f6
	gf = 0
	goto E
G:
	fZ = fS
	f0 = fT
	f1 = fU
	f2 = fV
	f3 = fW
	f4 = fX
	f5 = fY
	f6 = 0
	goto F
as:
	fS = oI
	fT = oJ
	fU = oK
	fV = oL
	fW = 0
	fX = oM
	fY = oN
	goto G
at:
	oI = oD
	oJ = oE
	oK = oF
	oL = oG
	oM = oH
	oN = 0
	goto as
r:
	oD = d8
	oE = d9
	oF = ea
	oG = eb
	oH = 0
	goto at
au:
	bP = oA
	bQ = oB
	bR = oC
	bS = 0
	goto j
av:
	J = oq
	K = or
	L = 0
	w = os
	N = ot
	O = ou
	P = ov
	Q = ow
	R = ox
	S = oy
	T = oz
	goto e
H:
	op = 0
	J = fJ
	K = fK
	L = fL
	w = fM
	N = fN
	O = fO
	P = fP
	Q = fQ
	R = fR
	S = op
	T = op
	goto e
aw:
	fJ = oh
	fK = oi
	fL = oj
	fM = ok
	fN = ol
	fO = om
	fP = 0
	fQ = on
	fR = oo
	goto H
n:
	oh = cK
	oi = cL
	oj = cM
	ok = cN
	ol = cO
	om = cP
	on = cQ
	oo = 0
	goto aw
v:
	cK = 29
	cL = d6
	cM = d
	cN = n
	cO = i
	cP = d7
	cQ = 0
	goto n
ax:
	og = 0
	J = n7
	K = og
	L = n8
	w = n9
	N = oa
	O = ob
	P = oc
	Q = od
	R = oe
	S = of
	T = og
	goto e
ay:
	n6 = 0
	n7 = nZ
	n8 = n0
	n9 = n1
	oa = n2
	ob = n3
	oc = n6
	od = n4
	oe = n5
	of = n6
	goto ax
az:
	nZ = nT
	n0 = nU
	n1 = nV
	n2 = nW
	n3 = nX
	n4 = nY
	n5 = 0
	goto ay
aA:
	nT = nR
	nU = d
	nV = n
	nW = i
	nX = 0
	nY = nS
	goto az
o:
	nR = cJ
	nS = 0
	goto aA
c:
	cK = D
	cL = E
	cM = F
	cN = G
	cO = H
	cP = I
	cQ = 0
	goto n
aB:
	nQ = 0
	J = nK
	K = nQ
	L = d
	w = n
	N = i
	O = nL
	P = nM
	Q = nN
	R = nO
	S = nQ
	T = nP
	goto e
aC:
	fI = 0
	nK = nH
	nL = fI
	nM = nI
	nN = fI
	nO = fI
	nP = nJ
	goto aB
p:
	fH = 0
	nK = cG
	nL = cH
	nM = fH
	nN = fH
	nO = fH
	nP = cI
	goto aB
q:
	fG = 0
	fJ = cA
	fK = cB
	fL = cC
	fM = cD
	fN = cE
	fO = fG
	fP = cF
	fQ = fG
	fR = fG
	goto H
aD:
	fF = 0
	n7 = dE
	n8 = d
	n9 = n
	oa = i
	ob = nG
	oc = fF
	od = fF
	oe = fF
	of = aD
	goto ax
aE:
	nT = nB
	nU = nC
	nV = nD
	nW = nE
	nX = nF
	nY = 0
	goto az
aF:
	cK = nv
	cL = nw
	cM = nx
	cN = ny
	cO = nz
	cP = 0
	cQ = nA
	goto n
aG:
	fE = 0
	em = nq
	en = b
	eo = ac
	ep = nr
	eq = fE
	er = ns
	es = fE
	et = fE
	eu = nt
	ev = nu
	goto am
aH:
	fD = 0
	nq = no
	nr = np
	ns = fD
	nt = fD
	nu = fD
	goto aG
aI:
	nn = 0
	o1 = ng
	o2 = nh
	o3 = ni
	o4 = nj
	o5 = nk
	o6 = nl
	o7 = nm
	o8 = nn
	o9 = nn
	goto ap
aJ:
	ng = na
	nh = nb
	ni = nc
	nj = nd
	nk = 0
	nl = ne
	nm = nf
	goto aI
w:
	bO = 0
	ec = d2
	ed = d3
	ee = d4
	ef = d5
	eg = bO
	eh = bO
	ei = bO
	ej = bO
	ek = bO
	el = bO
	goto an
aK:
	d2 = m7
	d3 = m8
	d4 = m9
	d5 = 0
	goto w
I:
	cK = 68
	cL = h
	cM = f
	cN = c
	cO = am
	cP = fC
	cQ = 0
	goto n
aL:
	m6 = 0
	J = mX
	K = mY
	L = mZ
	w = m0
	N = m6
	O = m1
	P = m2
	Q = m3
	R = m4
	S = m5
	T = m6
	goto e
x:
	mX = dU
	mY = dV
	mZ = dW
	m0 = dX
	m1 = dY
	m2 = dZ
	m3 = d0
	m4 = d1
	m5 = 0
	goto aL
aM:
	dU = mQ
	dV = mR
	dW = mS
	dX = mT
	dY = mU
	dZ = 0
	d0 = mV
	d1 = mW
	goto x
aN:
	mP = 0
	mQ = mN
	mR = h
	mS = f
	mT = c
	mU = mP
	mV = mO
	mW = mP
	goto aM
k:
	mN = bN
	mO = 0
	goto aN
aO:
	fB = 0
	mX = dK
	mY = h
	mZ = f
	m0 = c
	m1 = fB
	m2 = fB
	m3 = fB
	m4 = mM
	m5 = aF
	goto aL
J:
	mL = 0
	mQ = fw
	mR = fx
	mS = fy
	mT = fz
	mU = mL
	mV = mL
	mW = fA
	goto aM
d:
	mK = 0
	dU = x
	dV = y
	dW = z
	dX = A
	dY = mK
	dZ = B
	d0 = mK
	d1 = C
	goto x
K:
	x = 114
	y = e
	z = fu
	A = l
	B = o
	C = fv
	goto d
aP:
	mJ = 0
	fS = mE
	fT = mF
	fU = mG
	fV = mJ
	fW = mH
	fX = mI
	fY = mJ
	goto G
i:
	mE = a1
	mF = a2
	mG = a3
	mH = a4
	mI = 0
	goto aP
cD:
	hu = 10
	qZ = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[52])))
	bj = Fn7730(m, aL, hv)
	a = m.M
	if bj == 0 {
		oA = hu
		oB = aL
		oC = eY
		goto au
	}
	hw = 0
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[32])))
	q2 = m.Env.PyDict_SetItem(m, q1, hv, bj)
	a = m.M
	if q2 < hw {
		a1 = hu
		a2 = bj
		a3 = aL
		a4 = hw
		goto i
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hx {
		goto aQ
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hy
	if hy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aQ:
	hz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hz {
		goto aR
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hA
	if hA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aR:
	dA = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q4
	q5 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q5
	eZ = 0
	q6 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[57])))
	u = Fn7729(m, q6, b+48, 3, eZ, eZ)
	a = m.M
	if u == 0 {
		j = 11
		g = b
		k = 1
		goto a
	}
	e0 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[56])))
	hC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[55])))
	bk = 11
	hD = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[54])))
	bl = Fn7730(m, u, hD)
	a = m.M
	if bl == 0 {
		oA = bk
		oB = u
		oC = eZ
		goto au
	}
	hE = 0
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[32])))
	q9 = m.Env.PyDict_SetItem(m, q8, hD, bl)
	a = m.M
	if q9 < hE {
		d8 = bk
		d9 = bl
		ea = u
		eb = hE
		goto r
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hF {
		goto aS
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hG
	if hG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aS:
	bm = Fn7730(m, u, hC)
	a = m.M
	if bm == 0 {
		cR = bk
		cS = u
		goto m
	}
	hH = 0
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[32])))
	rc = m.Env.PyDict_SetItem(m, rb, hC, bm)
	a = m.M
	if rc < hH {
		d8 = bk
		d9 = bm
		ea = u
		eb = hH
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hI {
		goto aT
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hJ
	if hJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aT:
	bn = Fn7730(m, u, hB)
	a = m.M
	if bn == 0 {
		cR = bk
		cS = u
		goto m
	}
	hK = 0
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[32])))
	rf = m.Env.PyDict_SetItem(m, re, hB, bn)
	a = m.M
	if rf < hK {
		a1 = bk
		a2 = bn
		a3 = u
		a4 = hK
		goto i
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hL {
		goto aU
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hM
	if hM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aU:
	hN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hN {
		goto aV
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hO
	if hO != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	aC = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rg
	wY = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wY
	rh = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ri
	wZ = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = wZ
	rj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[64])))
	rl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[65])))
	bo = Fn7729(m, rk, b+48, 8, rl, 2)
	a = m.M
	if bo == 0 {
		j = 13
		g = b
		k = 1
		goto a
	}
	bp = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rm
	w0 = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = w0
	rn = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ro
	w1 = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = w1
	rp = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rp
	e1 = 0
cE:
	hP = *(*int32)(unsafe.Add(a, uint32(b+48+e1)))
	bq = Fn7730(m, bo, hP)
	a = m.M
	if bq == 0 {
		goto aW
	}
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[32])))
	rs = m.Env.PyDict_SetItem(m, rr, hP, bq)
	a = m.M
	if rs < 0 {
		goto aW
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hQ {
		goto aX
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hR
	if hR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aX:
	hS = e1 + 4
	if hS != 32 {
		e1 = hS
		goto cE
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hT {
		goto aY
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hU
	if hU != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aY:
	hV = 24
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[56])))
	bW = Fn7731(m, ru)
	a = m.M
	if bW != 0 {
		goto cF
	}
	j = hV
	g = b
	k = 1
	goto a
L:
	mD = 0
	f7 = fq
	f8 = e
	f9 = l
	ga = mD
	gb = o
	gc = fr
	gd = fs
	ge = mD
	gf = ft
	goto E
h:
	fq = aH
	fr = 0
	fs = aI
	ft = aJ
	goto L
aZ:
	mC = 0
	fZ = dR
	f0 = e
	f1 = l
	f2 = mC
	f3 = o
	f4 = mC
	f5 = mB
	f6 = aG
	goto F
aW:
	mA = 0
	oD = 13
	oE = bq
	oF = bo
	oG = mA
	oH = mA
	goto at
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rw
	br = Fn7732(m, bW, b+52, -2147483647)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hW {
		goto a0
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hX
	if hX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a0:
	if br == 0 {
		j = hV
		g = b
		k = 1
		goto a
	}
	hY = 0
	hZ = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[32])))
	ry = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[66])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, br)
	a = m.M
	if !(hY <= rz) {
		bP = 24
		bQ = br
		bR = 0
		bS = hY
		goto j
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h0 {
		goto a1
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h1
	if h1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a1:
	h2 = 25
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[56])))
	bX = Fn7731(m, rB)
	a = m.M
	if bX == 0 {
		j = h2
		g = b
		k = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rD
	bs = Fn7732(m, bX, b+52, -2147483647)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h3 {
		goto a2
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h4
	if h4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
a2:
	if bs == 0 {
		j = h2
		g = b
		k = 1
		goto a
	}
	dB = 0
	h5 = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[32])))
	rF = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[67])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, bs)
	a = m.M
	if !(dB <= rG) {
		bP = 25
		bQ = bs
		bR = 0
		bS = dB
		goto j
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h6 {
		goto a3
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = h7
	if h7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a3:
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[68])))
	bt = Fn7731(m, rI)
	a = m.M
	if bt == 0 {
		j = 29
		g = b
		k = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	h8 = 29
	p = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if p == 0 {
		bP = h8
		bQ = bt
		bR = 0
		bS = dB
		goto j
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h9 {
		goto a4
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ia
	if ia != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a4:
	ib = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ib {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ib + 1
cG:
	i = Fn7733(m, p)
	a = m.M
	if i == 0 {
		aM = 0
		J = h8
		K = p
		L = aM
		w = p
		N = aM
		O = aM
		P = aM
		Q = dB
		R = aM
		S = aM
		T = aM
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ic {
		goto a5
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = id
	if id != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a5:
	n = Fn7734(m, i)
	a = m.M
	if n == 0 {
		d2 = 29
		d3 = p
		d4 = 0
		d5 = i
		goto w
	}
	e2 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[69])))
	rJ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[70])))
	rK = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[71])))
	d = Fn7735(m, n, i, ie, ie, rJ, rK)
	a = m.M
	if d == 0 {
		bu = 0
		oq = 29
		or = p
		os = n
		ot = i
		ou = bu
		ov = bu
		ow = bu
		ox = bu
		oy = bu
		oz = bu
		goto av
	}
	if i == p {
		goto cH
	}
	ig = 0
	rL = m.G1
	rM = m.Env.PyDict_SetItemString(m, d, rL+104743, p)
	a = m.M
	if rM < ig {
		d6 = p
		d7 = ig
		goto v
	}
cH:
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ih {
		goto a6
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ii
	if ii != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		nR = 29
		nS = 0
		goto aA
	}
	ij = 0
	ik = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[72])))
	rO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[59])))
	rP = m.Env.PyDict_SetItem(m, U, rN, rO)
	a = m.M
	if rP < ij {
		d6 = U
		d7 = ij
		goto v
	}
	il = 0
	im = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[73])))
	rR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[58])))
	rS = m.Env.PyDict_SetItem(m, U, rQ, rR)
	a = m.M
	if rS < il {
		d6 = U
		d7 = il
		goto v
	}
	rT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rU = m.G9
	rV = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[74])))
	if rT != rU {
		goto cI
	}
	rW = m.Env.PyDict_SetItem(m, d, in, U)
	a = m.M
	io = rW
cJ:
	ip = 0
	if io < ip {
		d6 = U
		d7 = ip
		goto v
	}
	iq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iq {
		goto a7
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ir
	if ir != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a7:
	bY = 43
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		cJ = bY
		goto o
	}
	is = 0
	it = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[75])))
	rZ = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[76])))
	r0 = m.Env.PyDict_SetItem(m, V, rY, rZ)
	a = m.M
	if r0 < is {
		D = bY
		E = V
		F = d
		G = n
		H = i
		I = is
		goto c
	}
	e3 = 0
	iu = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[77])))
	r2 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[78])))
	r3 = m.Env.PyDict_SetItem(m, V, r1, r2)
	a = m.M
	if r3 < e3 {
		D = bY
		E = V
		F = d
		G = n
		H = i
		I = e3
		goto c
	}
	bZ = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[79])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[70])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32])))
	r7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[80])))
	ad = Fn7736(m, bZ+785616, 8, r4, r5, r6, r7)
	a = m.M
	if ad == 0 {
		D = bY
		E = V
		F = d
		G = n
		H = i
		I = e3
		goto c
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	r9 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = e4
	iv = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < iv {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = iv + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = V
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b0 + 1
	if b0 == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	sa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sb = m.G9
	sc = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[82])))
	if sa != sb {
		goto cL
	}
	sd = m.Env.PyDict_SetItem(m, d, iw, ad)
	a = m.M
	ix = sd
cM:
	iy = 0
	if ix < iy {
		nH = bY
		nI = iy
		nJ = ad
		goto aC
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iz {
		goto a8
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iA
	if iA != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a8:
	b1 = 49
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		cJ = b1
		goto o
	}
	iB = 0
	iC = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[83])))
	sg = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[78])))
	sh = m.Env.PyDict_SetItem(m, W, sf, sg)
	a = m.M
	if sh < iB {
		cG = b1
		cH = iB
		cI = W
		goto p
	}
	e5 = 0
	iD = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[77])))
	sj = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[84])))
	sk = m.Env.PyDict_SetItem(m, W, si, sj)
	a = m.M
	if sk < e5 {
		cG = b1
		cH = e5
		cI = W
		goto p
	}
	b2 = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[85])))
	sm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[70])))
	sn = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[32])))
	so = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[86])))
	ag = Fn7736(m, b2+785632, 8, sl, sm, sn, so)
	a = m.M
	if ag == 0 {
		cG = b1
		cH = e5
		cI = W
		goto p
	}
	sp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = W
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b3 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b3 + 1
	if b3 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	sq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sr = m.G9
	ss = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[87])))
	if sq != sr {
		goto cN
	}
	st = m.Env.PyDict_SetItem(m, d, iE, ag)
	a = m.M
	iF = st
cO:
	iG = 0
	if iF < iG {
		cA = b1
		cB = ag
		cC = d
		cD = n
		cE = i
		cF = iG
		goto q
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iH {
		goto a9
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iI
	if iI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	dC = 52
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cJ = dC
		goto o
	}
	e6 = 0
	iJ = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[77])))
	sw = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[84])))
	sx = m.Env.PyDict_SetItem(m, ah, sv, sw)
	a = m.M
	if sx < e6 {
		D = dC
		E = ah
		F = d
		G = n
		H = i
		I = e6
		goto c
	}
	b4 = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[88])))
	sz = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[70])))
	sA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[32])))
	sB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
	ai = Fn7736(m, b4+785648, 8, sy, sz, sA, sB)
	a = m.M
	if ai == 0 {
		D = dC
		E = ah
		F = d
		G = n
		H = i
		I = e6
		goto c
	}
	sC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5 + 1
	if b5 == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5
	if b5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	sD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sE = m.G9
	sF = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[90])))
	if sD != sE {
		goto cP
	}
	sG = m.Env.PyDict_SetItem(m, d, iK, ai)
	a = m.M
	iL = sG
cQ:
	iM = 0
	if iL < iM {
		nH = dC
		nI = iM
		nJ = ai
		goto aC
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iN {
		goto ba
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iO
	if iO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ba:
	dD = 55
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		cJ = dD
		goto o
	}
	e7 = 0
	iP = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[77])))
	sJ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[84])))
	sK = m.Env.PyDict_SetItem(m, aj, sI, sJ)
	a = m.M
	if sK < e7 {
		cG = dD
		cH = e7
		cI = aj
		goto p
	}
	b6 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[91])))
	sM = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[70])))
	sN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[32])))
	sO = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[92])))
	ak = Fn7736(m, b6+785664, 8, sL, sM, sN, sO)
	a = m.M
	if ak == 0 {
		cG = dD
		cH = e7
		cI = aj
		goto p
	}
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = aj
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b7 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7 + 1
	if b7 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
P:
	sQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sR = m.G9
	sS = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[93])))
	if sQ != sR {
		goto cR
	}
	sT = m.Env.PyDict_SetItem(m, d, iQ, ak)
	a = m.M
	iR = sT
cS:
	iS = 0
	if iR < iS {
		cA = dD
		cB = ak
		cC = d
		cD = n
		cE = i
		cF = iS
		goto q
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iT {
		goto bb
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iU
	if iU != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bb:
	dE = 59
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		cJ = dE
		goto o
	}
	iV = 0
	iW = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[77])))
	sW = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[94])))
	sX = m.Env.PyDict_SetItem(m, aD, sV, sW)
	a = m.M
	if sX < iV {
		nG = iV
		goto aD
	}
	e8 = 0
	b8 = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[95])))
	sZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[70])))
	s0 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[32])))
	s1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[96])))
	aN = Fn7736(m, b8+785680, e8, sY, sZ, s0, s1)
	a = m.M
	if aN == e8 {
		nG = e8
		goto aD
	}
	s2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = aD
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b9 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b9 + 1
	if b9 == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iX
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = Fn7732(m, s4, b+52, -2147483647)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iY {
		goto bc
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iZ
	if iZ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bc:
	if aO == 0 {
		nB = dE
		nC = d
		nD = n
		nE = i
		nF = iX
		goto aE
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s6 = m.G9
	s7 = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[98])))
	if s5 != s6 {
		goto cT
	}
	s8 = m.Env.PyDict_SetItem(m, d, i0, aO)
	a = m.M
	i1 = s8
cU:
	i2 = 0
	if i1 < i2 {
		cA = dE
		cB = aO
		cC = d
		cD = n
		cE = i
		cF = i2
		goto q
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i3 {
		goto bd
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = i4
	if i4 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bd:
	i5 = 0
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[69])))
	X = Fn7737(m, n, tb, i, d)
	a = m.M
	if X != 0 {
		goto cV
	}
	i6 = 0
	nZ = 29
	n0 = d
	n1 = n
	n2 = i
	n3 = i6
	n4 = i6
	n5 = i5
	goto ay
cI:
	rX = m.Env.PyObject_SetItem(m, d, in, U)
	a = m.M
	io = rX
	goto cJ
cL:
	se = m.Env.PyObject_SetItem(m, d, iw, ad)
	a = m.M
	ix = se
	goto cM
cN:
	su = m.Env.PyObject_SetItem(m, d, iE, ag)
	a = m.M
	iF = su
	goto cO
cP:
	sH = m.Env.PyObject_SetItem(m, d, iK, ai)
	a = m.M
	iL = sH
	goto cQ
cR:
	sU = m.Env.PyObject_SetItem(m, d, iQ, ak)
	a = m.M
	iR = sU
	goto cS
cT:
	s9 = m.Env.PyObject_SetItem(m, d, i0, aO)
	a = m.M
	i1 = s9
	goto cU
cV:
	tc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	dF = 28
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[52])))
	bv = Fn7731(m, te)
	a = m.M
	if bv == 0 {
		i7 = 0
		oh = dF
		oi = X
		oj = d
		ok = n
		ol = i
		om = i7
		on = i7
		oo = i5
		goto aw
	}
	tf = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tf
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG
	tg = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[99])))
	if aP == dG {
		cK = dF
		cL = X
		cM = d
		cN = n
		cO = i
		cP = bv
		cQ = dG
		goto n
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < i8 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = i8 + 1
cW:
	ca = m.Env.PyObject_Vectorcall(m, bv, b+52, int32(-2147483648), aP)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < i9 {
		goto be
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ja
	if ja != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
be:
	jb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jb {
		goto bf
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jc
	if jc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bf:
	if ca == 0 {
		nv = dF
		nw = X
		nx = d
		ny = n
		nz = i
		nA = dG
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jd
	bw = Fn7732(m, ca, b+52, -2147483647)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < je {
		goto bg
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jf
	if jf != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bg:
	if bw == 0 {
		cb = 0
		J = dF
		K = X
		L = d
		w = n
		N = i
		O = cb
		P = cb
		Q = cb
		R = cb
		S = jd
		T = cb
		goto e
	}
	jg = 0
	jh = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[32])))
	ti = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[69])))
	tj = m.Env.PyDict_SetItem(m, th, ti, bw)
	a = m.M
	if !(jg <= tj) {
		ji = 0
		fJ = 29
		fK = X
		fL = d
		fM = n
		fN = i
		fO = ji
		fP = bw
		fQ = ji
		fR = jg
		goto H
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jj {
		goto bh
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jk
	if jk != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bh:
	jl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jl {
		goto bi
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jm
	if jm != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	jn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jn {
		goto bj
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jo
	if jo != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bj:
	jp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jp {
		goto bk
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jq
	if jq != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bk:
	jr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jr {
		goto bl
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = js
	if js != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bl:
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[100])))
	aQ = Fn7731(m, tl)
	a = m.M
	if aQ == 0 {
		j = 68
		g = b
		k = 1
		goto a
	}
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[66])))
	bx = Fn7731(m, tn)
	a = m.M
	if bx == 0 {
		aR = 0
		c4 = 68
		c5 = b
		c6 = ac
		c7 = aR
		c8 = aQ
		c9 = aR
		da = aR
		db = aR
		dc = aR
		dd = aR
		de = aR
		goto D
	}
	al = Fn7738(m, aQ, bx)
	a = m.M
	if al == 0 {
		aE = 0
		J = 68
		K = aE
		L = aE
		w = bx
		N = aQ
		O = aE
		P = aE
		Q = aE
		R = aE
		S = aE
		T = aE
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jt {
		goto bm
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ju
	if ju != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bm:
	jv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jv {
		goto bn
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jw
	if jw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bn:
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[55])))
	aS = Fn7731(m, tp)
	a = m.M
	if aS == 0 {
		no = 68
		np = al
		goto aH
	}
	jx = 0
	jy = 68
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[66])))
	by = Fn7731(m, tr)
	a = m.M
	if by == 0 {
		jz = 0
		na = jy
		nb = al
		nc = aS
		nd = jx
		ne = jz
		nf = jz
		goto aJ
	}
	bz = Fn7738(m, aS, by)
	a = m.M
	if bz == 0 {
		nB = jy
		nC = al
		nD = aS
		nE = by
		nF = jx
		goto aE
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jA {
		goto bo
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jB
	if jB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bo:
	jC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jC {
		goto bp
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jD
	if jD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	jE = 68
	q = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if q == 0 {
		m7 = jE
		m8 = bz
		m9 = al
		goto aK
	}
	jF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jF {
		goto bq
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jG
	if jG != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bq:
	jH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jH {
		goto br
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jI
	if jI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
br:
	jJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jJ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = jJ + 1
cX:
	f = Fn7733(m, q)
	a = m.M
	if f == 0 {
		d2 = jE
		d3 = q
		d4 = 0
		d5 = q
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jK {
		goto bs
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jL
	if jL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bs:
	h = Fn7734(m, f)
	a = m.M
	if h == 0 {
		bA = 0
		c4 = 68
		c5 = b
		c6 = ac
		c7 = f
		c8 = q
		c9 = bA
		da = bA
		db = bA
		dc = bA
		dd = bA
		de = bA
		goto D
	}
	e9 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[101])))
	ts = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[70])))
	tt = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[102])))
	c = Fn7735(m, h, f, jM, jM, ts, tt)
	a = m.M
	if c == 0 {
		d2 = 68
		d3 = h
		d4 = f
		d5 = q
		goto w
	}
	if f == q {
		goto cY
	}
	jN = 0
	tu = m.G1
	tv = m.Env.PyDict_SetItemString(m, c, tu+104743, q)
	a = m.M
	if !(jN <= tv) {
		nv = 68
		nw = h
		nx = f
		ny = c
		nz = q
		nA = jN
		goto aF
	}
cY:
	jO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jO {
		goto bt
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jP
	if jP != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		mN = 68
		mO = 0
		goto aN
	}
	jQ = 0
	jR = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[72])))
	tx = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[103])))
	ty = m.Env.PyDict_SetItem(m, am, tw, tx)
	a = m.M
	if ty < jQ {
		fC = jQ
		goto I
	}
	jS = 0
	jT = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[73])))
	tA = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[104])))
	tB = m.Env.PyDict_SetItem(m, am, tz, tA)
	a = m.M
	if tB < jS {
		fC = jS
		goto I
	}
	tC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tD = m.G9
	tE = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[74])))
	if tC != tD {
		goto cZ
	}
	tF = m.Env.PyDict_SetItem(m, c, jU, am)
	a = m.M
	jV = tF
c0:
	jW = 0
	if jV < jW {
		fC = jW
		goto I
	}
	jX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jX {
		goto bu
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jY
	if jY != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bu:
	dH = 82
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		bN = dH
		goto k
	}
	fa = 0
	jZ = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[77])))
	tI = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[66])))
	tJ = m.Env.PyDict_SetItem(m, an, tH, tI)
	a = m.M
	if tJ < fa {
		D = dH
		E = h
		F = f
		G = c
		H = an
		I = fa
		goto c
	}
	cc = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[105])))
	tL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[70])))
	tM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[32])))
	tN = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[106])))
	ao = Fn7736(m, cc+785696, 8, tK, tL, tM, tN)
	a = m.M
	if ao == 0 {
		D = dH
		E = h
		F = f
		G = c
		H = an
		I = fa
		goto c
	}
	tO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = an
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cd {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cd + 1
	if cd == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	tP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tQ = m.G9
	tR = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[82])))
	if tP != tQ {
		goto c1
	}
	tS = m.Env.PyDict_SetItem(m, c, j0, ao)
	a = m.M
	j1 = tS
c2:
	j2 = 0
	if j1 < j2 {
		x = dH
		y = h
		z = f
		A = c
		B = ao
		C = j2
		goto d
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < j3 {
		goto bv
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = j4
	if j4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bv:
	ce = 85
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		bN = ce
		goto k
	}
	j5 = 0
	j6 = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[83])))
	tV = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[66])))
	tW = m.Env.PyDict_SetItem(m, Y, tU, tV)
	a = m.M
	if tW < j5 {
		bC = ce
		bD = j5
		bE = Y
		goto l
	}
	fb = 0
	j7 = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[77])))
	tY = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[84])))
	tZ = m.Env.PyDict_SetItem(m, Y, tX, tY)
	a = m.M
	if tZ < fb {
		bC = ce
		bD = fb
		bE = Y
		goto l
	}
	cf = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[107])))
	t1 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[70])))
	t2 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[32])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[108])))
	ap = Fn7736(m, cf+785712, 8, t0, t1, t2, t3)
	a = m.M
	if ap == 0 {
		bC = ce
		bD = fb
		bE = Y
		goto l
	}
	t4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = Y
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg + 1
	if cg == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t6 = m.G9
	t7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[87])))
	if t5 != t6 {
		goto c3
	}
	t8 = m.Env.PyDict_SetItem(m, c, j8, ap)
	a = m.M
	j9 = t8
c4:
	ka = 0
	if j9 < ka {
		cA = ce
		cB = h
		cC = f
		cD = c
		cE = ap
		cF = ka
		goto q
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kb {
		goto bw
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kc
	if kc != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bw:
	ch = 88
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		bN = ch
		goto k
	}
	kd = 0
	ke = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[83])))
	ub = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[66])))
	uc = m.Env.PyDict_SetItem(m, Z, ua, ub)
	a = m.M
	if uc < kd {
		D = ch
		E = h
		F = f
		G = c
		H = Z
		I = kd
		goto c
	}
	kf = 0
	kg = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[77])))
	ue = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[84])))
	uf = m.Env.PyDict_SetItem(m, Z, ud, ue)
	a = m.M
	if uf < kf {
		D = ch
		E = h
		F = f
		G = c
		H = Z
		I = kf
		goto c
	}
	fc = 0
	ci = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[109])))
	uh = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[70])))
	ui = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[32])))
	uj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[110])))
	aq = Fn7736(m, ci+785728, fc, ug, uh, ui, uj)
	a = m.M
	if aq == fc {
		D = ch
		E = h
		F = f
		G = c
		H = Z
		I = fc
		goto c
	}
	uk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = Z
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj + 1
	if cj == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	ul = *(*int32)(unsafe.Add(a, uint32(c)+4))
	um = m.G9
	un = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[111])))
	if ul != um {
		goto c5
	}
	uo = m.Env.PyDict_SetItem(m, c, kh, aq)
	a = m.M
	ki = uo
c6:
	kj = 0
	if ki < kj {
		x = ch
		y = h
		z = f
		A = c
		B = aq
		C = kj
		goto d
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kk {
		goto bx
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kl
	if kl != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bx:
	dI = 98
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		bN = dI
		goto k
	}
	fd = 0
	km = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[77])))
	ur = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[84])))
	us = m.Env.PyDict_SetItem(m, ar, uq, ur)
	a = m.M
	if us < fd {
		bC = dI
		bD = fd
		bE = ar
		goto l
	}
	ck = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[112])))
	uu = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[70])))
	uv = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[32])))
	uw = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[113])))
	as = Fn7736(m, ck+785744, 8, ut, uu, uv, uw)
	a = m.M
	if as == 0 {
		bC = dI
		bD = fd
		bE = ar
		goto l
	}
	ux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ar
	cl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cl {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cl + 1
	if cl == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
U:
	uy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uz = m.G9
	uA = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[90])))
	if uy != uz {
		goto c7
	}
	uB = m.Env.PyDict_SetItem(m, c, kn, as)
	a = m.M
	ko = uB
c8:
	kp = 0
	if ko < kp {
		cA = dI
		cB = h
		cC = f
		cD = c
		cE = as
		cF = kp
		goto q
	}
	kq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kq {
		goto by
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kr
	if kr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
by:
	dJ = 101
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		bN = dJ
		goto k
	}
	fe = 0
	ks = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[77])))
	uE = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[84])))
	uF = m.Env.PyDict_SetItem(m, at, uD, uE)
	a = m.M
	if uF < fe {
		D = dJ
		E = h
		F = f
		G = c
		H = at
		I = fe
		goto c
	}
	cm = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[114])))
	uH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[70])))
	uI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[32])))
	uJ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[115])))
	au = Fn7736(m, cm+785760, 8, uG, uH, uI, uJ)
	a = m.M
	if au == 0 {
		D = dJ
		E = h
		F = f
		G = c
		H = at
		I = fe
		goto c
	}
	uK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = at
	cn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cn {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn + 1
	if cn == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
V:
	uL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uM = m.G9
	uN = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[93])))
	if uL != uM {
		goto c9
	}
	uO = m.Env.PyDict_SetItem(m, c, kt, au)
	a = m.M
	ku = uO
da:
	kv = 0
	if ku < kv {
		x = dJ
		y = h
		z = f
		A = c
		B = au
		C = kv
		goto d
	}
	kw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kw {
		goto bz
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kx
	if kx != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bz:
	dK = 105
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		bN = dK
		goto k
	}
	ky = 0
	kz = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[77])))
	uR = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[94])))
	uS = m.Env.PyDict_SetItem(m, aF, uQ, uR)
	a = m.M
	if uS < ky {
		mM = ky
		goto aO
	}
	ff = 0
	co = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[116])))
	uU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[70])))
	uV = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[32])))
	uW = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[117])))
	aT = Fn7736(m, co+785776, ff, uT, uU, uV, uW)
	a = m.M
	if aT == ff {
		mM = ff
		goto aO
	}
	uX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aF
	cp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cp {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cp + 1
	if cp == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kA
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aU = Fn7732(m, uZ, b+52, -2147483647)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kB {
		goto bA
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kC
	if kC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bA:
	if aU == 0 {
		fw = dK
		fx = h
		fy = f
		fz = c
		fA = kA
		goto J
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u1 = m.G9
	u2 = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[98])))
	if u0 != u1 {
		goto db
	}
	u3 = m.Env.PyDict_SetItem(m, c, kD, aU)
	a = m.M
	kE = u3
dc:
	kF = 0
	if kE < kF {
		x = dK
		y = h
		z = f
		A = c
		B = aU
		C = kF
		goto d
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kG {
		goto bB
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kH
	if kH != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bB:
	kI = 0
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[101])))
	aa = Fn7737(m, h, u6, f, c)
	a = m.M
	if aa != 0 {
		goto dd
	}
	fw = 68
	fx = h
	fy = f
	fz = c
	fA = kI
	goto J
cZ:
	tG = m.Env.PyObject_SetItem(m, c, jU, am)
	a = m.M
	jV = tG
	goto c0
c1:
	tT = m.Env.PyObject_SetItem(m, c, j0, ao)
	a = m.M
	j1 = tT
	goto c2
de:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kP
	bF = Fn7732(m, cq, b+52, -2147483647)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kQ {
		goto bC
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kR
	if kR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bC:
	if bF == 0 {
		x = dL
		y = h
		z = f
		A = c
		B = aa
		C = kP
		goto d
	}
	kS = 0
	kT = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[32])))
	vd = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[101])))
	ve = m.Env.PyDict_SetItem(m, vc, vd, bF)
	a = m.M
	if kS <= ve {
		goto df
	}
	dM = 0
	J = 68
	K = h
	L = f
	w = c
	N = dM
	O = dM
	P = aa
	Q = dM
	R = kS
	S = dM
	T = bF
	goto e
l:
	kO = 0
	dU = bC
	dV = h
	dW = f
	dX = c
	dY = bD
	dZ = bE
	d0 = kO
	d1 = kO
	goto x
c3:
	t9 = m.Env.PyObject_SetItem(m, c, j8, ap)
	a = m.M
	j9 = t9
	goto c4
c5:
	up = m.Env.PyObject_SetItem(m, c, kh, aq)
	a = m.M
	ki = up
	goto c6
c7:
	uC = m.Env.PyObject_SetItem(m, c, kn, as)
	a = m.M
	ko = uC
	goto c8
c9:
	uP = m.Env.PyObject_SetItem(m, c, kt, au)
	a = m.M
	ku = uP
	goto da
db:
	u4 = m.Env.PyObject_SetItem(m, c, kD, aU)
	a = m.M
	kE = u4
	goto dc
dd:
	u7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	dL = 67
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[52])))
	bB = Fn7731(m, u9)
	a = m.M
	if bB == 0 {
		x = dL
		y = h
		z = f
		A = c
		B = aa
		C = kI
		goto d
	}
	va = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = va
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fg
	vb = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[99])))
	if aV == 0 {
		dU = dL
		dV = h
		dW = f
		dX = c
		dY = fg
		dZ = aa
		d0 = bB
		d1 = 0
		goto x
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kJ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = kJ + 1
dg:
	cq = m.Env.PyObject_Vectorcall(m, bB, b+52, int32(-2147483648), aV)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kK {
		goto bD
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kL
	if kL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bD:
	kM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kM {
		goto bE
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kN
	if kN != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bE:
	if cq != 0 {
		goto de
	}
	bC = dL
	bD = fg
	bE = aa
	goto l
df:
	kU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kU {
		goto bF
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kV
	if kV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bF:
	kW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kW {
		goto bG
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kX
	if kX != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bG:
	kY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kY {
		goto bH
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kZ
	if kZ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bH:
	k0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k0 {
		goto bI
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = k1
	if k1 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bI:
	k2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k2 {
		goto bJ
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = k3
	if k3 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bJ:
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[60])))
	aW = Fn7731(m, vg)
	a = m.M
	if aW == 0 {
		j = 114
		g = b
		k = 1
		goto a
	}
	vh = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[67])))
	bG = Fn7731(m, vi)
	a = m.M
	if bG == 0 {
		no = 114
		np = aW
		goto aH
	}
	av = Fn7738(m, aW, bG)
	a = m.M
	if av == 0 {
		m7 = 114
		m8 = bG
		m9 = aW
		goto aK
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k4 {
		goto bK
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = k5
	if k5 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bK:
	k6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < k6 {
		goto bL
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = k7
	if k7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bL:
	dN = 0
	dO = 114
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[55])))
	aX = Fn7731(m, vk)
	a = m.M
	if aX == 0 {
		k8 = 0
		oQ = dO
		oR = av
		oS = k8
		oT = k8
		oU = dN
		goto ar
	}
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[67])))
	bH = Fn7731(m, vm)
	a = m.M
	if bH == 0 {
		k9 = 0
		oI = dO
		oJ = aX
		oK = av
		oL = k9
		oM = k9
		oN = dN
		goto as
	}
	bI = Fn7738(m, aX, bH)
	a = m.M
	if bI == 0 {
		fw = dO
		fx = aX
		fy = bH
		fz = av
		fA = dN
		goto J
	}
	la = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < la {
		goto bM
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lb
	if lb != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bM:
	lc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lc {
		goto bN
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ld
	if ld != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	r = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if r == 0 {
		le = 0
		oV = dO
		oW = av
		oX = le
		oY = bI
		oZ = le
		o0 = dN
		goto aq
	}
	lf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lf {
		goto bO
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lg
	if lg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bO:
	lh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lh {
		goto bP
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = li
	if li != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bP:
	lj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = lj + 1
dh:
	l = Fn7733(m, r)
	a = m.M
	if l == 0 {
		lk = 0
		nq = 114
		nr = r
		ns = r
		nt = lk
		nu = lk
		goto aG
	}
	ll = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ll {
		goto bQ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lm
	if lm != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bQ:
	ln = 0
	o = Fn7734(m, l)
	a = m.M
	if o == 0 {
		lo = 0
		na = 114
		nb = r
		nc = l
		nd = lo
		ne = lo
		nf = ln
		goto aJ
	}
	fh = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[118])))
	vn = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[70])))
	vo = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[119])))
	e = Fn7735(m, o, l, lp, lp, vn, vo)
	a = m.M
	if e == 0 {
		lq = 0
		ng = 114
		nh = r
		ni = l
		nj = lq
		nk = o
		nl = lq
		nm = ln
		goto aI
	}
	if l == r {
		goto di
	}
	lr = 0
	vp = m.G1
	vq = m.Env.PyDict_SetItemString(m, e, vp+104743, r)
	a = m.M
	if vq < lr {
		fu = r
		fv = lr
		goto K
	}
di:
	ls = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ls {
		goto bR
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lt
	if lt != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bR:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		mE = 114
		mF = e
		mG = l
		mH = o
		mI = 0
		goto aP
	}
	lu = 0
	lv = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[120])))
	vs = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[121])))
	vt = m.Env.PyDict_SetItem(m, aw, vr, vs)
	a = m.M
	if vt < lu {
		fu = aw
		fv = lu
		goto K
	}
	vu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vv = m.G9
	vw = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[74])))
	if vu != vv {
		goto dj
	}
	vx = m.Env.PyDict_SetItem(m, e, lw, aw)
	a = m.M
	lx = vx
dk:
	ly = 0
	if lx < ly {
		fu = aw
		fv = ly
		goto K
	}
	lz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lz {
		goto bS
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lA
	if lA != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bS:
	dP = 130
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		a1 = dP
		a2 = e
		a3 = l
		a4 = o
		goto i
	}
	lB = 0
	lC = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[77])))
	vA = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[84])))
	vB = m.Env.PyDict_SetItem(m, ax, vz, vA)
	a = m.M
	if vB < lB {
		x = dP
		y = e
		z = ax
		A = l
		B = o
		C = lB
		goto d
	}
	fi = 0
	cr = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[122])))
	vD = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[70])))
	vE = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[32])))
	vF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[123])))
	ay = Fn7736(m, cr+785792, fi, vC, vD, vE, vF)
	a = m.M
	if ay == fi {
		x = dP
		y = e
		z = ax
		A = l
		B = o
		C = fi
		goto d
	}
	vG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ax
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cs {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cs + 1
	if cs == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	vH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vI = m.G9
	vJ = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[124])))
	if vH != vI {
		goto dl
	}
	vK = m.Env.PyDict_SetItem(m, e, lD, ay)
	a = m.M
	lE = vK
dm:
	lF = 0
	if lE < lF {
		aH = dP
		aI = lF
		aJ = ay
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lG {
		goto bT
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lH
	if lH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bT:
	bJ = 141
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		a1 = bJ
		a2 = e
		a3 = l
		a4 = o
		goto i
	}
	lI = 0
	lJ = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[125])))
	vN = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[126])))
	vO = m.Env.PyDict_SetItem(m, v, vM, vN)
	a = m.M
	if vO < lI {
		aH = bJ
		aI = lI
		aJ = v
		goto h
	}
	lK = 0
	lL = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[127])))
	vQ = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[128])))
	vR = m.Env.PyDict_SetItem(m, v, vP, vQ)
	a = m.M
	if vR < lK {
		aH = bJ
		aI = lK
		aJ = v
		goto h
	}
	fj = 0
	lM = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[77])))
	vT = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[84])))
	vU = m.Env.PyDict_SetItem(m, v, vS, vT)
	a = m.M
	if vU < fj {
		aH = bJ
		aI = fj
		aJ = v
		goto h
	}
	ct = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[129])))
	vW = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[70])))
	vX = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[32])))
	vY = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[130])))
	ae = Fn7736(m, ct+785808, 8, vV, vW, vX, vY)
	a = m.M
	if ae == 0 {
		aH = bJ
		aI = fj
		aJ = v
		goto h
	}
	vZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	v0 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = fk
	lN = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = lN + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = v
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	if cu == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	v1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v2 = m.G9
	v3 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[132])))
	if v1 != v2 {
		goto do
	}
	v4 = m.Env.PyDict_SetItem(m, e, lO, ae)
	a = m.M
	lP = v4
dp:
	lQ = 0
	if lP < lQ {
		x = bJ
		y = e
		z = ae
		A = l
		B = o
		C = lQ
		goto d
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lR {
		goto bU
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lS
	if lS != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bU:
	dQ = 150
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		a1 = dQ
		a2 = e
		a3 = l
		a4 = o
		goto i
	}
	fl = 0
	lT = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[77])))
	v7 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[84])))
	v8 = m.Env.PyDict_SetItem(m, az, v6, v7)
	a = m.M
	if v8 < fl {
		x = dQ
		y = e
		z = az
		A = l
		B = o
		C = fl
		goto d
	}
	cv = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[133])))
	wa = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[70])))
	wb = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[32])))
	wc = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[134])))
	aA = Fn7736(m, cv+785824, 8, v9, wa, wb, wc)
	a = m.M
	if aA == 0 {
		x = dQ
		y = e
		z = az
		A = l
		B = o
		C = fl
		goto d
	}
	wd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = az
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cw + 1
	if cw == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	we = *(*int32)(unsafe.Add(a, uint32(e)+4))
	wf = m.G9
	wg = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[93])))
	if we != wf {
		goto dq
	}
	wh = m.Env.PyDict_SetItem(m, e, lU, aA)
	a = m.M
	lV = wh
dr:
	lW = 0
	if lV < lW {
		aH = dQ
		aI = lW
		aJ = aA
		goto h
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lX {
		goto bV
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lY
	if lY != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bV:
	dR = 154
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		a1 = dR
		a2 = e
		a3 = l
		a4 = o
		goto i
	}
	lZ = 0
	l1 = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77])))
	wk = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[94])))
	wl = m.Env.PyDict_SetItem(m, aG, wj, wk)
	a = m.M
	if wl < lZ {
		mB = lZ
		goto aZ
	}
	fm = 0
	cx = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[135])))
	wn = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[70])))
	wo = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[32])))
	wp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[136])))
	aY = Fn7736(m, cx+785840, fm, wm, wn, wo, wp)
	a = m.M
	if aY == fm {
		mB = fm
		goto aZ
	}
	wq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = aG
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
	if cy == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	aZ = Fn7732(m, ws, b+52, -2147483647)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < l3 {
		goto bW
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = l4
	if l4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bW:
	if aZ != 0 {
		goto ds
	}
	l5 = 0
	fS = dR
	fT = e
	fU = l
	fV = l5
	fW = o
	fX = l5
	fY = l2
	goto G
dj:
	vy = m.Env.PyObject_SetItem(m, e, lw, aw)
	a = m.M
	lx = vy
	goto dk
dl:
	vL = m.Env.PyObject_SetItem(m, e, lD, ay)
	a = m.M
	lE = vL
	goto dm
do:
	v5 = m.Env.PyObject_SetItem(m, e, lO, ae)
	a = m.M
	lP = v5
	goto dp
dq:
	wi = m.Env.PyObject_SetItem(m, e, lU, aA)
	a = m.M
	lV = wi
	goto dr
ds:
	wt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	wu = m.G9
	wv = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[98])))
	if wt != wu {
		goto dt
	}
	ww = m.Env.PyDict_SetItem(m, e, l6, aZ)
	a = m.M
	l7 = ww
du:
	l8 = 0
	if l7 < l8 {
		aH = dR
		aI = l8
		aJ = aZ
		goto h
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < l9 {
		goto bX
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ma
	if ma != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bX:
	mb = 0
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[118])))
	ab = Fn7737(m, o, wz, l, e)
	a = m.M
	if ab != 0 {
		goto dv
	}
	fn = 0
	fZ = 114
	f0 = e
	f1 = l
	f2 = fn
	f3 = o
	f4 = fn
	f5 = fn
	f6 = mb
	goto F
dt:
	wx = m.Env.PyObject_SetItem(m, e, l6, aZ)
	a = m.M
	l7 = wx
	goto du
dv:
	wA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	dS = 113
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[52])))
	bK = Fn7731(m, wC)
	a = m.M
	if bK == 0 {
		fo = 0
		f7 = dS
		f8 = e
		f9 = l
		ga = fo
		gb = o
		gc = fo
		gd = fo
		ge = mb
		gf = ab
		goto E
	}
	wD = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wD
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dT
	wE = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[99])))
	if a0 == dT {
		fq = dS
		fr = dT
		fs = bK
		ft = ab
		goto L
	}
	mc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mc {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = mc + 1
dw:
	cz = m.Env.PyObject_Vectorcall(m, bK, b+52, int32(-2147483648), a0)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < md {
		goto bY
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = me
	if me != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bY:
	mf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mf {
		goto bZ
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mg
	if mg != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bZ:
	if cz == 0 {
		fq = dS
		fr = dT
		fs = 0
		ft = ab
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mh
	bL = Fn7732(m, cz, b+52, -2147483647)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mi {
		goto b0
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mj
	if mj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
b0:
	if bL == 0 {
		aH = dS
		aI = mh
		aJ = ab
		goto h
	}
	mk = 0
	ml = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[32])))
	wG = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[118])))
	wH = m.Env.PyDict_SetItem(m, wF, wG, bL)
	a = m.M
	if !(mk <= wH) {
		fp = 0
		oq = 114
		or = e
		os = l
		ot = bL
		ou = fp
		ov = o
		ow = fp
		ox = mk
		oy = fp
		oz = ab
		goto av
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mm {
		goto b1
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mn
	if mn != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b1:
	mo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mo {
		goto b2
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mp
	if mp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b2:
	mq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mq {
		goto b3
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mr
	if mr != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b3:
	ms = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ms {
		goto b4
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mt
	if mt != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b4:
	mu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mu {
		goto b5
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mv
	if mv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b5:
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		goto b
	}
	mw = 0
	mx = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[32])))
	wJ = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[137])))
	wK = m.Env.PyDict_SetItem(m, wI, wJ, bM)
	a = m.M
	if !(mw <= wK) {
		bP = 1
		bQ = bM
		bR = 0
		bS = mw
		goto j
	}
	my = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < my {
		aB = b
		goto g
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mz
	if mz != 0 {
		aB = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	aB = b
	goto g
ci:
	wS = m.Env.PyErr_Occurred(m)
	a = m.M
	if wS != 0 {
		aB = g
		goto g
	}
	wT = m.G1
	wU = m.G3
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	m.Env.PyErr_SetString(m, wV, wT+89175)
	a = m.M
	aB = g
	goto g
cg:
	pE = 0
	goto ch
}
func Fn8904(m *base.Module) int32 {
	a := m.M
	var dp, b, bl, c, aG, dq, dr, ds, dt, bm, ac, du, dv, dw, dx, dy int32
	var bn, aH, dz, dA, dB, dC, bo, aI, dD, dE, dF, dG, bp, aJ, dH, dI int32
	var dJ, dK, bq, aK, dL, dM, dN, dO, br, ad, dP, dQ, dR, dS, dT, bs int32
	var r, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bt, T, d5, d6 int32
	var d7, d8, d9, bu, U, ea, eb, ec, ed, ee, ef, eg, bv, u, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, bw, X, es, et, eu, ev, ew int32
	var ex, bx, A, ey, ez, eA, eB, eC, eD, eE, eF, eG, by, I, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, bz, s, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, bA, h, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, bB, aL, fi, fj, fk, fl, bC, aM, fm int32
	var fn, fo, fp, bD, aN, fq, fr, fs, ft, bE, aO, fu, fv, fw, fx, bF int32
	var f, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, bi, fV, fW, fX, fY, fZ, bG, l int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bH, z int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, bI, J, gp, gq, gr, gs int32
	var gt, gu, gv, gw, bJ, p, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, bK, i, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, bL, ae, g1, g2, g3, g4, g5, bM, d, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, bN, ht, hu, hv, hw, hx, hy, hz, bO, hA int32
	var hB, hC, hD, bP, q, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, bQ, B, hR, hS, hT, hU, hV, hW, hX, hY, hZ, bR, e, h0 int32
	var h1, bS, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, bT, v int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, bU, C, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, bV, D, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, bW, j, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, bX, g, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, bY, af, jy, jz, jA, jB, jC int32
	var bZ, aP, jD, jE, jF, jG, b0, aQ, jH, jI, jJ, jK, b1, w, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, b2, x, jV, jW, jX, jY, jZ, j0 int32
	var j1, b3, j2, j3, j4, b4, ag, j5, j6, j7, j8, j9, b5, aR, ka, kb int32
	var kc, kd, b6, aS, ke, kf, kg, kh, b7, aT, ki, kj, kk, kl, b8, ah int32
	var km, kn, ko, kp, kq, b9, ai, kr, ks, kt, ku, kv, ca, aj, kw, kx int32
	var ky, kz, kA, cb, aU, kB, kC, kD, kE, cc, aV, kF, kG, kH, kI, cd int32
	var ak, kJ, kK, kL, kM, kN, ce, aW, kO, kP, kQ, kR, cf, y, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, cg, aX, k3, k4, k5, k6, ch int32
	var al, k7, k8, k9, la, lb, ci, am, lc, ld, le, lf, lg, cj, an, lh int32
	var li, lj, lk, ck, ao, ll, lm, ln, lo, lp, cl, aY, lq, lr, ls, lt int32
	var cm, aZ, lu, lv, lw, lx, cn, ap, ly, co, lz, lA, lB, cp, Y, lC int32
	var lD, lE, lF, lG, lH, cq, aq, lI, lJ, lK, lL, lM, cr, ar, lN, lO int32
	var lP, lQ, lR, cs, a0, lS, lT, lU, lV, ct, a1, lW, lX, lY, lZ, cu int32
	var a2, l0, l1, l2, l3, cv, V, l4, l5, l6, l7, l8, l9, ma, cw, as int32
	var mb, mc, md, me, mf, cx, a3, mg, mh, mi, mj, cy, E, mk, ml, mm int32
	var mn, mo, mp, mq, mr, ms, cz, k, mt, mu, mv, mw, mx, my, mz, mA int32
	var mB, mC, mD, mE, mF, mG, mH, mI, cA, F, mJ, mK, mL, mM, mN, mO int32
	var mP, mQ, mR, cB, K, mS, mT, mU, mV, mW, mX, mY, mZ, cC, L, m0 int32
	var m1, m2, m3, m4, m5, m6, m7, cD, a4, m8, m9, na, nb, cE, at, nc int32
	var nd, ne, nf, ng, cF, a5, nh, ni, nj, nk, cG, a6, nl, nm, nn, no int32
	var cH, au, np, nq, nr, ns, nt, cI, av, nu, nv, nw, nx, ny, cJ, Z int32
	var nz, nA, nB, nC, nD, nE, cK, a7, nF, nG, nH, nI, cL, a8, nJ, nK int32
	var nL, nM, cM, a9, nN, nO, nP, nQ, cN, ba, nR, nS, nT, nU, cO, aa int32
	var nV, nW, nX, nY, nZ, n0, cP, bb, n1, n2, n3, n4, cQ, aw, n5, n6 int32
	var n7, n8, n9, cR, bc, oa, ob, oc, od, cS, ax, oe, of, og, oh, oi int32
	var cT, bd, oj, ok, ol, om, cU, be, on, oo, op, oq, cV, G, or, os int32
	var ot, ou, ov, ow, ox, oy, oz, cW, H, oA, oB, oC, oD, oE, oF, oG int32
	var oH, oI, cX, N, oJ, oK, oL, oM, oN, oO, oP, oQ, cY, ab, oR, oS int32
	var oT, oU, oV, oW, cZ, O, oX, oY, oZ, o0, o1, o2, o3, o4, c0, ay int32
	var o5, o6, o7, o8, o9, c1, P, pa, pb, pc, pd, pe, pf, pg, ph, c2 int32
	var W, pi, pj, pk, pl, pm, pn, po, c3, az, pp, pq, pr, ps, pt, c4 int32
	var o, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, c5 int32
	var Q, pI, pJ, pK, pL, pM, pN, pO, pP, c6, R, pQ, pR, pS, pT, pU int32
	var pV, pW, c7, bf, pX, pY, pZ, p0, c8, aA, p1, p2, p3, p4, p5, c9 int32
	var t, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, da, S, qi int32
	var qj, qk, ql, qm, qn, qo, qp, db, aB, qq, qr, qs, qt, qu, dc, aC int32
	var qv, qw, qx, qy, qz, dd, aD, qA, qB, qC, qD, qE, de, n, qF, qG int32
	var qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, df, aE, qU int32
	var qV, qW, qX, qY, dg, bg, qZ, q0, q1, q2, dh, aF, q3, q4, q5, q6 int32
	var q7, di, dj, dk, bj, dl, bk, dm, dn, bh int32
	var q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, do, rj, rk, rl, rm int64
	var rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC int64
	var rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int64
	var r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so int64
	var sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE int64
	var sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU int64
	var sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta int64
	var tb int64
	dp = m.G0
	b = dp - 1072
	m.G0 = b
	bl = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bh = bl
		goto b
	}
	aG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dq
	q8 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q8
	dr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[140])))
	ds = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[141])))
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[142])))
	bm = Fn8963(m, b+920, b+928, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[143]))) = bm
	if bm == 0 {
		goto a
	}
	ac = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = dv
	q9 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = q9
	dw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[140])))
	dx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[147])))
	dy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[148])))
	bn = Fn8963(m, b+912, b+928, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[149]))) = bn
	if bn == 0 {
		goto a
	}
	aH = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dz
	ra = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ra
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[140])))
	dB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[151])))
	dC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[148])))
	bo = Fn8963(m, b+904, b+928, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[152]))) = bo
	if bo == 0 {
		goto a
	}
	aI = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dD
	rb = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = rb
	dE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[140])))
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[141])))
	dG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[155])))
	bp = Fn8963(m, b+896, b+928, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[156]))) = bp
	if bp == 0 {
		goto a
	}
	aJ = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dH
	rc = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = rc
	dI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[158])))
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[148])))
	bq = Fn8963(m, b+888, b+928, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159]))) = bq
	if bq == 0 {
		goto a
	}
	aK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dL
	rd = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = rd
	dM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[140])))
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[161])))
	dO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[148])))
	br = Fn8963(m, b+880, b+928, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[162]))) = br
	if br == 0 {
		goto a
	}
	ad = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = dQ
	re = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = re
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[140])))
	dS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[165])))
	dT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[148])))
	bs = Fn8963(m, b+872, b+928, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[166]))) = bs
	if bs == 0 {
		goto a
	}
	r = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = dX
	rf = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = rf
	dY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = d1
	rg = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = rg
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	bt = Fn8963(m, b+864, b+928, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178]))) = bt
	if bt == 0 {
		goto a
	}
	T = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = d6
	rh = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[181])))
	do = 32
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = base.I64_rotl(ri, do)
	rj = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = base.I64_rotl(rj, do)
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[183])))
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[148])))
	bu = Fn8963(m, b+856, b+928, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[184]))) = bu
	if bu == 0 {
		goto a
	}
	U = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = ed
	rk = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = rk
	ee = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	ef = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[189])))
	eg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[190])))
	bv = Fn8963(m, b+848, b+928, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191]))) = bv
	if bv == 0 {
		goto a
	}
	u = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = el
	em = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = em
	en = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	eq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	er = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	rl = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = rl
	bw = Fn8963(m, b+840, b+928, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[202]))) = bw
	if bw == 0 {
		goto a
	}
	X = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = es
	et = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = eu
	rm = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rm
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[140])))
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[205])))
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[206])))
	bx = Fn8963(m, b+832, b+928, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[207]))) = bx
	if bx == 0 {
		goto a
	}
	A = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = eD
	rn = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = rn
	eE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	eG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	by = Fn8963(m, b+824, b+928, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216]))) = by
	if by == 0 {
		goto a
	}
	I = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = eL
	ro = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ro
	eM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140])))
	eN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[218])))
	eO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[148])))
	bz = Fn8963(m, b+816, b+928, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[219]))) = bz
	if bz == 0 {
		goto a
	}
	s = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = eT
	rp = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+948)) = rp
	eU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = eW
	rq = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = rq
	eX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	eY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[225])))
	eZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	bA = Fn8963(m, b+808, b+928, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[226]))) = bA
	if bA == 0 {
		goto a
	}
	h = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = fe
	rr = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = rr
	ff = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	fg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	fh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	bB = Fn8963(m, b+800, b+928, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241]))) = bB
	if bB == 0 {
		goto a
	}
	aL = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fi
	rs = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rs
	fj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[140])))
	fk = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[141])))
	fl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
	bC = Fn8963(m, b+792, b+928, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[245]))) = bC
	if bC == 0 {
		goto a
	}
	aM = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fm
	rt = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rt
	fn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[140])))
	fo = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[247])))
	fp = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[248])))
	bD = Fn8963(m, b+784, b+928, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[249]))) = bD
	if bD == 0 {
		goto a
	}
	aN = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fq
	ru = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ru
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[140])))
	fs = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[141])))
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[251])))
	bE = Fn8963(m, b+776, b+928, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[252]))) = bE
	if bE == 0 {
		goto a
	}
	aO = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fu
	rv = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rv
	fv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[140])))
	fw = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[141])))
	fx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[254])))
	bF = Fn8963(m, b+768, b+928, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[255]))) = bF
	if bF == 0 {
		goto a
	}
	f = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = fU
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = bi
	fV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = bi
	fW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	rw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = rw
	bG = Fn8963(m, b+760, b+928, fZ, fY, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273]))) = bG
	if bG == 0 {
		goto a
	}
	l = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = f3
	rx = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = rx
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = ga
	ry = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ry
	gb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	gc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	gd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	bH = Fn8963(m, b+752, b+928, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279]))) = bH
	if bH == 0 {
		goto a
	}
	z = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	gm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	gn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
	rz = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rz
	bI = Fn8963(m, b+744, b+928, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[284]))) = bI
	if bI == 0 {
		goto a
	}
	J = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gt
	rA = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rA
	gu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[140])))
	gv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287])))
	gw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	bJ = Fn8963(m, b+736, b+928, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[288]))) = bJ
	if bJ == 0 {
		goto a
	}
	p = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gB
	rB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+948)) = rB
	gC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = gF
	rC = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rC
	gG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	gH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	gI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	bK = Fn8963(m, b+728, b+928, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291]))) = bK
	if bK == 0 {
		goto a
	}
	i = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = gX
	rD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rD
	gY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	gZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	bL = Fn8963(m, b+720, b+928, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302]))) = bL
	if bL == 0 {
		goto a
	}
	ae = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = g2
	rE = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rE
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[140])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[141])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[306])))
	bM = Fn8963(m, b+712, b+928, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[307]))) = bM
	if bM == 0 {
		goto a
	}
	d = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = hs
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = bN
	ht = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = hz
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = bO
	hA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	hC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	hD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	rF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rF
	bP = Fn8963(m, b+704, b+928, hD, hC, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328]))) = bP
	if bP == 0 {
		goto a
	}
	q = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = hN
	rG = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rG
	hO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	hP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[332])))
	hQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[333])))
	bQ = Fn8963(m, b+696, b+928, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[334]))) = bQ
	if bQ == 0 {
		goto a
	}
	B = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = hW
	rH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rH
	hX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	hY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[336])))
	hZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	bR = Fn8963(m, b+688, b+928, hX, hY, hZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[337]))) = bR
	if bR == 0 {
		goto a
	}
	e = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = h1
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = bS
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = h7
	rI = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+964)) = rI
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = il
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	rJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rJ
	bT = Fn8963(m, b+680, b+928, iu, it, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354]))) = bT
	if bT == 0 {
		goto a
	}
	v = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	iE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[355])))
	iF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[356])))
	rK = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rK
	bU = Fn8963(m, b+672, b+928, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[358]))) = bU
	if bU == 0 {
		goto a
	}
	C = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = iL
	rL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rL
	iM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	iN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[361])))
	iO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	bV = Fn8963(m, b+664, b+928, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[362]))) = bV
	if bV == 0 {
		goto a
	}
	D = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = iU
	rM = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rM
	iV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	iW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[364])))
	iX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148])))
	bW = Fn8963(m, b+656, b+928, iV, iW, iX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[365]))) = bW
	if bW == 0 {
		goto a
	}
	j = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = i0
	rN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+940)) = rN
	i1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = jb
	rO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rO
	jc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	jd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[373])))
	je = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[374])))
	bX = Fn8963(m, b+648, b+928, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[375]))) = bX
	if bX == 0 {
		goto a
	}
	g = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = jh
	rP = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+940)) = rP
	ji = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	jw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[379])))
	rQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rQ
	bY = Fn8963(m, b+640, b+928, jv, jw, jx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381]))) = bY
	if bY == 0 {
		goto a
	}
	af = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = jz
	rR = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rR
	jA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[140])))
	jB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[385])))
	jC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[386])))
	bZ = Fn8963(m, b+632, b+928, jA, jB, jC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[387]))) = bZ
	if bZ == 0 {
		goto a
	}
	aP = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jD
	rS = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rS
	jE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[140])))
	jF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[390])))
	jG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[391])))
	b0 = Fn8963(m, b+624, b+928, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[392]))) = b0
	if b0 == 0 {
		goto a
	}
	aQ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jH
	rT = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rT
	jI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[140])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[394])))
	jK = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[395])))
	b1 = Fn8963(m, b+616, b+928, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[396]))) = b1
	if b1 == 0 {
		goto a
	}
	w = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = jR
	rU = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+956)) = base.I64_rotl(rU, int64(32))
	jS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[399])))
	jT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[400])))
	jU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	rV = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rV
	b2 = Fn8963(m, b+608, b+928, jU, jT, jS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[402]))) = b2
	if b2 == 0 {
		goto a
	}
	x = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = j1
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = b3
	j2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	j3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[408])))
	j4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[409])))
	rW = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rW
	b4 = Fn8963(m, b+600, b+928, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[411]))) = b4
	if b4 == 0 {
		goto a
	}
	ag = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = j6
	rX = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rX
	j7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[140])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[413])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[414])))
	b5 = Fn8963(m, b+592, b+928, j7, j8, j9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[415]))) = b5
	if b5 == 0 {
		goto a
	}
	aR = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ka
	rY = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rY
	kb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[140])))
	kc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[417])))
	kd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[418])))
	b6 = Fn8963(m, b+584, b+928, kb, kc, kd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[419]))) = b6
	if b6 == 0 {
		goto a
	}
	aS = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ke
	rZ = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rZ
	kf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[140])))
	kg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[417])))
	kh = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[421])))
	b7 = Fn8963(m, b+576, b+928, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[422]))) = b7
	if b7 == 0 {
		goto a
	}
	aT = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ki
	r0 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r0
	kj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[140])))
	kk = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[424])))
	kl = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[425])))
	b8 = Fn8963(m, b+568, b+928, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[426]))) = b8
	if b8 == 0 {
		goto a
	}
	ah = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = kn
	r1 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r1
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[140])))
	kp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[428])))
	kq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[429])))
	b9 = Fn8963(m, b+560, b+928, ko, kp, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[430]))) = b9
	if b9 == 0 {
		goto a
	}
	ai = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ks
	r2 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r2
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[140])))
	ku = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[432])))
	kv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[433])))
	ca = Fn8963(m, b+552, b+928, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[434]))) = ca
	if ca == 0 {
		goto a
	}
	aj = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = kx
	r3 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r3
	ky = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
	kz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[436])))
	kA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[437])))
	cb = Fn8963(m, b+544, b+928, ky, kz, kA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[438]))) = cb
	if cb == 0 {
		goto a
	}
	aU = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kB
	r4 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r4
	kC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[140])))
	kD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[440])))
	kE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[441])))
	cc = Fn8963(m, b+536, b+928, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[442]))) = cc
	if cc == 0 {
		goto a
	}
	aV = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kF
	r5 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r5
	kG = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[140])))
	kH = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[444])))
	kI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[445])))
	cd = Fn8963(m, b+528, b+928, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[446]))) = cd
	if cd == 0 {
		goto a
	}
	ak = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = kK
	r6 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r6
	kL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[140])))
	kM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[449])))
	kN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[433])))
	ce = Fn8963(m, b+520, b+928, kL, kM, kN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[450]))) = ce
	if ce == 0 {
		goto a
	}
	aW = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kO
	r7 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r7
	kP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[140])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[452])))
	kR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[433])))
	cf = Fn8963(m, b+512, b+928, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[453]))) = cf
	if cf == 0 {
		goto a
	}
	y = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	k1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[428])))
	k2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[455])))
	r8 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r8
	cg = Fn8963(m, b+504, b+928, k0, k1, k2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[457]))) = cg
	if cg == 0 {
		goto a
	}
	aX = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = k3
	r9 = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r9
	k4 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[140])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[459])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[460])))
	ch = Fn8963(m, b+496, b+928, k4, k5, k6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[461]))) = ch
	if ch == 0 {
		goto a
	}
	al = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = k8
	sa = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sa
	k9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[140])))
	la = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[463])))
	lb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[464])))
	ci = Fn8963(m, b+488, b+928, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[465]))) = ci
	if ci == 0 {
		goto a
	}
	am = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ld
	sb = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = sb
	le = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[140])))
	lf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[467])))
	lg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[468])))
	cj = Fn8963(m, b+480, b+928, le, lf, lg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[469]))) = cj
	if cj == 0 {
		goto a
	}
	an = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lh
	sc = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+932)) = base.I64_rotl(sd, int64(32))
	li = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[140])))
	lj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[471])))
	lk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[472])))
	ck = Fn8963(m, b+472, b+928, li, lj, lk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[473]))) = ck
	if ck == 0 {
		goto a
	}
	ao = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = lm
	se = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = se
	ln = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[140])))
	lo = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[475])))
	lp = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[476])))
	cl = Fn8963(m, b+464, b+928, ln, lo, lp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[477]))) = cl
	if cl == 0 {
		goto a
	}
	aY = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lq
	sf = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = sf
	lr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[140])))
	ls = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[479])))
	lt = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[480])))
	cm = Fn8963(m, b+456, b+928, lr, ls, lt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[481]))) = cm
	if cm == 0 {
		goto a
	}
	aZ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lu
	sg = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = sg
	lv = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[140])))
	lw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[483])))
	lx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[480])))
	cn = Fn8963(m, b+448, b+928, lv, lw, lx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[484]))) = cn
	if cn == 0 {
		goto a
	}
	ap = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ly
	co = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = co
	sh = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = sh
	lz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[140])))
	lA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[341])))
	lB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[486])))
	cp = Fn8963(m, b+440, b+928, lz, lA, lB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[487]))) = cp
	if cp == 0 {
		goto a
	}
	Y = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = lE
	si = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = si
	lF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[140])))
	lG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[489])))
	lH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[490])))
	cq = Fn8963(m, b+432, b+928, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[491]))) = cq
	if cq == 0 {
		goto a
	}
	aq = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = lJ
	sj = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sj
	lK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[140])))
	lL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[493])))
	lM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[494])))
	cr = Fn8963(m, b+424, b+928, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[495]))) = cr
	if cr == 0 {
		goto a
	}
	ar = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = lO
	sk = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sk
	lP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[140])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[497])))
	lR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[494])))
	cs = Fn8963(m, b+416, b+928, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[498]))) = cs
	if cs == 0 {
		goto a
	}
	a0 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lS
	sl = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sl
	lT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[140])))
	lU = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[428])))
	lV = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[500])))
	ct = Fn8963(m, b+408, b+928, lT, lU, lV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[501]))) = ct
	if ct == 0 {
		goto a
	}
	a1 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lW
	sm = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = sm
	lX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[140])))
	lY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[459])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[503])))
	cu = Fn8963(m, b+400, b+928, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[504]))) = cu
	if cu == 0 {
		goto a
	}
	a2 = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = l0
	sn = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sn
	l1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[140])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[506])))
	l3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[507])))
	cv = Fn8963(m, b+392, b+928, l1, l2, l3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[508]))) = cv
	if cv == 0 {
		goto a
	}
	V = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = l7
	so = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = so
	l8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	l9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[512])))
	ma = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[513])))
	cw = Fn8963(m, b+384, b+928, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[514]))) = cw
	if cw == 0 {
		goto a
	}
	as = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mc
	sp = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sp
	md = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[140])))
	me = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[517])))
	mf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[518])))
	cx = Fn8963(m, b+376, b+928, md, me, mf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[519]))) = cx
	if cx == 0 {
		goto a
	}
	a3 = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mg
	sq = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sq
	mh = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[140])))
	mi = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[521])))
	mj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[522])))
	cy = Fn8963(m, b+368, b+928, mh, mi, mj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[523]))) = cy
	if cy == 0 {
		goto a
	}
	E = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = mp
	sr = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sr
	mq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	mr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[525])))
	ms = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[526])))
	cz = Fn8963(m, b+360, b+928, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[527]))) = cz
	if cz == 0 {
		goto a
	}
	k = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = mF
	ss = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[530])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ss
	mG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	mH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[531])))
	mI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[532])))
	cA = Fn8963(m, b+352, b+928, mG, mH, mI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[533]))) = cA
	if cA == 0 {
		goto a
	}
	F = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = mO
	st = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = st
	mP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	mQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[535])))
	mR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[536])))
	cB = Fn8963(m, b+344, b+928, mP, mQ, mR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[537]))) = cB
	if cB == 0 {
		goto a
	}
	K = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = mW
	su = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = su
	mX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[140])))
	mY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[539])))
	mZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[540])))
	cC = Fn8963(m, b+336, b+928, mX, mY, mZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[541]))) = cC
	if cC == 0 {
		goto a
	}
	L = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = m4
	sv = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sv
	m5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	m6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[543])))
	m7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[544])))
	cD = Fn8963(m, b+328, b+928, m5, m6, m7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[545]))) = cD
	if cD == 0 {
		goto a
	}
	a4 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = m8
	sw = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sw
	m9 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[140])))
	na = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[547])))
	nb = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[548])))
	cE = Fn8963(m, b+320, b+928, m9, na, nb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[549]))) = cE
	if cE == 0 {
		goto a
	}
	at = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nd
	sx = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sx
	ne = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[140])))
	nf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[552])))
	ng = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[553])))
	cF = Fn8963(m, b+312, b+928, ne, nf, ng, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[554]))) = cF
	if cF == 0 {
		goto a
	}
	a5 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nh
	sy = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sy
	ni = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[140])))
	nj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[556])))
	nk = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[557])))
	cG = Fn8963(m, b+304, b+928, ni, nj, nk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[558]))) = cG
	if cG == 0 {
		goto a
	}
	a6 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nl
	sz = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sz
	nm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[140])))
	nn = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[560])))
	no = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[557])))
	cH = Fn8963(m, b+296, b+928, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[561]))) = cH
	if cH == 0 {
		goto a
	}
	au = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nq
	sA = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sA
	nr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[140])))
	ns = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[564])))
	nt = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[565])))
	cI = Fn8963(m, b+288, b+928, nr, ns, nt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[566]))) = cI
	if cI == 0 {
		goto a
	}
	av = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nv
	sB = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sB
	nw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	nx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[568])))
	ny = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[569])))
	cJ = Fn8963(m, b+280, b+928, nw, nx, ny, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[570]))) = cJ
	if cJ == 0 {
		goto a
	}
	Z = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = nB
	sC = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sC
	nC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[140])))
	nD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[573])))
	nE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[574])))
	cK = Fn8963(m, b+272, b+928, nC, nD, nE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[575]))) = cK
	if cK == 0 {
		goto a
	}
	a7 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nF
	sD = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sD
	nG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[140])))
	nH = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[577])))
	nI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[578])))
	cL = Fn8963(m, b+264, b+928, nG, nH, nI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[579]))) = cL
	if cL == 0 {
		goto a
	}
	a8 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nJ
	sE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sE
	nK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[140])))
	nL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[581])))
	nM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[582])))
	cM = Fn8963(m, b+256, b+928, nK, nL, nM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[583]))) = cM
	if cM == 0 {
		goto a
	}
	a9 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nN
	sF = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sF
	nO = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[140])))
	nP = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[585])))
	nQ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[586])))
	cN = Fn8963(m, b+248, b+928, nO, nP, nQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[587]))) = cN
	if cN == 0 {
		goto a
	}
	ba = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nR
	sG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[588])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sG
	nS = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[140])))
	nT = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[589])))
	nU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[590])))
	cO = Fn8963(m, b+240, b+928, nS, nT, nU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[591]))) = cO
	if cO == 0 {
		goto a
	}
	aa = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[592])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = nX
	sH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[593])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sH
	nY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[140])))
	nZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[594])))
	n0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[595])))
	cP = Fn8963(m, b+232, b+928, nY, nZ, n0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[596]))) = cP
	if cP == 0 {
		goto a
	}
	bb = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = n1
	sI = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[597])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sI
	n2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[140])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[598])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[599])))
	cQ = Fn8963(m, b+224, b+928, n2, n3, n4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[600]))) = cQ
	if cQ == 0 {
		goto a
	}
	aw = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = n6
	sJ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[602])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sJ
	n7 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[140])))
	n8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[489])))
	n9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[603])))
	cR = Fn8963(m, b+216, b+928, n7, n8, n9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[604]))) = cR
	if cR == 0 {
		goto a
	}
	bc = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oa
	sK = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sK
	ob = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[140])))
	oc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[606])))
	od = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[522])))
	cS = Fn8963(m, b+208, b+928, ob, oc, od, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[607]))) = cS
	if cS == 0 {
		goto a
	}
	ax = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = of
	sL = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[609])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sL
	og = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[140])))
	oh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[610])))
	oi = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[611])))
	cT = Fn8963(m, b+200, b+928, og, oh, oi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[612]))) = cT
	if cT == 0 {
		goto a
	}
	bd = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oj
	sM = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sM
	ok = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[140])))
	ol = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[614])))
	om = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[615])))
	cU = Fn8963(m, b+192, b+928, ok, ol, om, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[616]))) = cU
	if cU == 0 {
		goto a
	}
	be = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = on
	sN = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[617])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sN
	oo = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[140])))
	op = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[618])))
	oq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[619])))
	cV = Fn8963(m, b+184, b+928, oo, op, oq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[620]))) = cV
	if cV == 0 {
		goto a
	}
	G = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = or
	os = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ow
	sO = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sO
	ox = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	oy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[625])))
	oz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[626])))
	cW = Fn8963(m, b+176, b+928, ox, oy, oz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[627]))) = cW
	if cW == 0 {
		goto a
	}
	H = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = oF
	sP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[629])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sP
	oG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[140])))
	oH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[630])))
	oI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[631])))
	cX = Fn8963(m, b+168, b+928, oG, oH, oI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[632]))) = cX
	if cX == 0 {
		goto a
	}
	N = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = oN
	sQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sQ
	oO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[140])))
	oP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[634])))
	oQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[635])))
	cY = Fn8963(m, b+160, b+928, oO, oP, oQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[636]))) = cY
	if cY == 0 {
		goto a
	}
	ab = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[637])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = oT
	sR = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sR
	oU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[140])))
	oV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[639])))
	oW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[640])))
	cZ = Fn8963(m, b+152, b+928, oU, oV, oW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[641]))) = cZ
	if cZ == 0 {
		goto a
	}
	O = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = o1
	sS = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sS
	o2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[140])))
	o3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[643])))
	o4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[644])))
	c0 = Fn8963(m, b+144, b+928, o2, o3, o4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[645]))) = c0
	if c0 == 0 {
		goto a
	}
	ay = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = o6
	sT = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sT
	o7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
	o8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[648])))
	o9 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[649])))
	c1 = Fn8963(m, b+136, b+928, o7, o8, o9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[650]))) = c1
	if c1 == 0 {
		goto a
	}
	P = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = pe
	sU = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sU
	pf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	pg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[652])))
	ph = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[653])))
	c2 = Fn8963(m, b+128, b+928, pf, pg, ph, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[654]))) = c2
	if c2 == 0 {
		goto a
	}
	W = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = pl
	sV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[656])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sV
	pm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	pn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[657])))
	po = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[658])))
	c3 = Fn8963(m, b+120, b+928, pm, pn, po, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[659]))) = c3
	if c3 == 0 {
		goto a
	}
	az = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pq
	sW = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[660])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sW
	pr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[140])))
	ps = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[661])))
	pt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[662])))
	c4 = Fn8963(m, b+112, b+928, pr, ps, pt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[663]))) = c4
	if c4 == 0 {
		goto a
	}
	o = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = px
	py = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = pE
	sX = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sX
	pF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	pG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[667])))
	pH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[668])))
	c5 = Fn8963(m, b+104, b+928, pF, pG, pH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[669]))) = c5
	if c5 == 0 {
		goto a
	}
	Q = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = pM
	sY = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sY
	pN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	pO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[671])))
	pP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[672])))
	c6 = Fn8963(m, b+96, b+928, pN, pO, pP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[673]))) = c6
	if c6 == 0 {
		goto a
	}
	R = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pR
	sZ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = sZ
	pS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = pT
	s0 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[674])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s0
	pU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	pV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[675])))
	pW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[676])))
	c7 = Fn8963(m, b+88, b+928, pU, pV, pW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[677]))) = c7
	if c7 == 0 {
		goto a
	}
	bf = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pX
	s1 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s1
	pY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[140])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[679])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[680])))
	c8 = Fn8963(m, b+80, b+928, pY, pZ, p0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[681]))) = c8
	if c8 == 0 {
		goto a
	}
	aA = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = p2
	s2 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[683])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s2
	p3 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[140])))
	p4 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[684])))
	p5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[685])))
	c9 = Fn8963(m, b+72, b+928, p3, p4, p5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[686]))) = c9
	if c9 == 0 {
		goto a
	}
	t = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[690])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = qc
	qd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[691])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = qe
	s3 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[693])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s3
	qf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	qg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[694])))
	qh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[695])))
	da = Fn8963(m, b+64, b+928, qf, qg, qh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[696]))) = da
	if da == 0 {
		goto a
	}
	S = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qj
	qk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = qk
	ql = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = ql
	qm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = qm
	s4 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[699])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s4
	qn = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	qo = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[700])))
	qp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[701])))
	db = Fn8963(m, b+56, b+928, qn, qo, qp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[702]))) = db
	if db == 0 {
		goto a
	}
	aB = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qr
	s5 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[703])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s5
	qs = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[140])))
	qt = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[704])))
	qu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[705])))
	dc = Fn8963(m, b+48, b+928, qs, qt, qu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[706]))) = dc
	if dc == 0 {
		goto a
	}
	aC = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qw
	s6 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[707])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s6
	qx = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[140])))
	qy = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[708])))
	qz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[709])))
	dd = Fn8963(m, b+40, b+928, qx, qy, qz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[710]))) = dd
	if dd == 0 {
		goto a
	}
	aD = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qB
	s7 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[711])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s7
	qC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[140])))
	qD = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[712])))
	qE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[713])))
	de = Fn8963(m, b+32, b+928, qC, qD, qE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[714]))) = de
	if de == 0 {
		goto a
	}
	n = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[716])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = qI
	qJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[717])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[718])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[719])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[720])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = qO
	qP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = qQ
	s8 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[721])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s8
	qR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	qS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[722])))
	qT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[723])))
	df = Fn8963(m, b+24, b+928, qR, qS, qT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[724]))) = df
	if df == 0 {
		goto a
	}
	aE = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[725])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qV
	s9 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[726])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s9
	qW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[140])))
	qX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[727])))
	qY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[728])))
	dg = Fn8963(m, b+16, b+928, qW, qX, qY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[729]))) = dg
	if dg == 0 {
		goto a
	}
	bg = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qZ
	ta = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[730])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ta
	q0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[140])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[731])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[480])))
	dh = Fn8963(m, b+8, b+928, q0, q1, q2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[732]))) = dh
	if dh == 0 {
		goto a
	}
	aF = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[725])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = q4
	tb = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[733])))
	*(*int64)(unsafe.Add(a, uint32(b))) = tb
	q5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[140])))
	q6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[734])))
	q7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[735])))
	di = Fn8963(m, b, b+928, q5, q6, q7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[736]))) = di
	if di == 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		bh = 0
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	bj = 0
	if dk == bj {
		dn = bj
		goto c
	}
	bh = bj
b:
	m.G0 = b + 1072
	return bh
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bh = dn
	goto b
a:
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		bh = bl
		goto b
	}
	bk = -1
	dm = dl + bk
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		bh = bk
		goto b
	}
	dn = bk
	goto c
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[737])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 36506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn8947(m, I+36479, 371, I+967)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn8947(m, N+36479, 371, N+967)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[740])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[741])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[742])))
	p = Fn9271(m, aj, ai+5609, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[738])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[739])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[739]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+963908+B<<2)+uint32(_consts[743])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn9245(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+36506, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 36506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn9466(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, nD, b, nE, eL, nF, eM, nG, nH, au, eN, eO, eP, eQ, eR, b0 int32
	var nI, nJ, B, nK, nL, c, eS, nM, cN, nN, a5, eT, eU, nO, nP, nQ int32
	var eV, cO, G, nR, cP, eW, nS, a6, cQ, eX, cR, eY, eZ, e0, e1, a7 int32
	var e2, cS, cT, cU, nT, nU, cV, e3, nV, nW, nX, nY, cW, e4, nZ, n0 int32
	var a8, e5, b1, a9, e6, e7, e8, n1, e9, n2, fa, n3, n4, av, b2, cX int32
	var aw, fb, fc, fd, n5, cY, n6, ba, fe, ff, n7, n8, n9, fg, fh, fi int32
	var fj, ax, cZ, fk, fl, fm, fn, fo, c0, fp, fq, b3, x, fr, fs, oa int32
	var ft, ob, fu, oc, od, U, fv, fw, oe, of, fx, b4, og, fy, fz, oh int32
	var b5, b6, b7, b8, fA, fB, C, bb, b9, fC, Z, aa, oi, oj, fD, ok int32
	var c1, fE, c2, fF, fG, c3, ca, c4, fH, ol, om, on, fI, fJ, fK, fL int32
	var fM, oo, c5, op, bc, fN, fO, oq, or, os, fP, ab, ot, fQ, ou, fR int32
	var ov, ow, ac, fS, fT, fU, ox, oy, c6, bd, fV, fW, c7, fX, fY, ay int32
	var cb, cc, oz, fZ, cd, ce, f0, f1, f2, f3, f4, f5, f6, oA, f7, oB int32
	var f8, oC, oD, f9, ga, gb, gc, gd, oE, ge, oF, oG, gf, gg, gh, be int32
	var bf, bg, gi, gj, gk, gl, aO, t, cf, gm, gn, oH, gp, oI, gq, oJ int32
	var oK, H, gr, oL, oM, oN, oO, gs, gt, gu, gv, gw, gx, oP, gy, oQ int32
	var gz, oR, oS, oT, oU, gA, gB, gC, cg, gD, oV, oW, c8, c9, gE, gF int32
	var gG, aP, gH, gI, gJ, az, bh, bi, gK, gL, gM, gN, gO, ak, al, oX int32
	var gP, oY, gQ, oZ, o0, I, aQ, o1, o2, o3, o4, gR, gS, gT, gU, gV int32
	var o5, gW, o6, gX, o7, o8, aA, da, am, gY, gZ, o9, g0, pa, g1, pb int32
	var pc, J, g2, g3, pd, pe, pf, pg, g4, g5, g6, g7, g8, ph, g9, pi int32
	var ha, pj, pk, y, db, dc, hb, pl, pm, hc, dd, pn, hd, he, po, pp int32
	var pq, pr, ps, pt, pu, pv, hf, hg, pw, E, hh, hi, px, hj, py, hk int32
	var pz, pA, hl, hm, hn, ho, hp, pB, de, pC, bj, hq, hr, pD, pE, pF int32
	var an, df, dg, ch, pG, hs, pH, ht, pI, pJ, V, dh, di, dj, hu, hv int32
	var pK, hw, pL, hx, pM, pN, dk, pO, pP, dl, dm, hy, hz, hA, hB, aR int32
	var hC, hD, bk, pQ, hE, aS, hF, hG, dn, hH, hI, hJ, hK, hL, hM, pR int32
	var hN, pS, hO, pT, pU, pV, pW, hP, hQ, ad, do, dp, hR, dq, dr, ds int32
	var aT, z, pX, hS, pY, pZ, hT, p0, hU, p1, p2, K, p3, hV, ci, p4 int32
	var p5, p6, p7, hW, hX, p8, hY, hZ, h0, p9, h1, qa, h2, qb, qc, L int32
	var qd, qe, qf, qg, qh, h3, h4, qi, h5, h6, h7, qj, dt, h8, qk, ql int32
	var cj, qm, h9, qn, ia, qo, qp, ib, qq, ic, qr, qs, N, qt, id, qu int32
	var qv, qw, qx, ie, ig, qy, ih, ii, ij, qz, qA, ik, qB, il, qC, qD int32
	var aB, qE, ck, qF, cl, ao, im, in, qG, io, qH, ip, qI, qJ, ap, qK int32
	var iq, ir, is, aU, qL, qM, aV, qN, qO, it, qP, iu, iv, iw, ix, qQ int32
	var W, iy, qR, iz, qS, qT, qU, du, iA, dv, iB, dw, iC, iD, dx, qV int32
	var qW, dy, iE, iF, iG, qX, qY, iH, qZ, dz, iI, q0, q1, cm, iJ, iK int32
	var h, q2, iL, q3, iM, q4, q5, O, iN, iO, q6, q7, iP, iQ, iR, dA int32
	var iS, iT, iU, q8, aC, iV, q9, ra, iW, dB, iX, iY, rb, aW, iZ, i0 int32
	var rc, i1, rd, i2, i3, i4, dC, re, rf, dD, i5, i6, rg, u, rh, i7 int32
	var i8, ri, dE, rj, bl, i9, ja, rk, rl, rm, rn, ro, jb, ae, rp, jc int32
	var rq, jd, rr, rs, af, rt, cn, je, jf, jg, ru, rv, dF, dG, jh, ji int32
	var jj, jk, bm, aX, jl, jm, jn, rw, jo, jp, jq, jr, rx, ry, js, rz int32
	var jt, rA, ju, rB, rC, P, rD, jv, rE, jw, rF, dH, jx, rG, jy, rH int32
	var jz, jA, co, dI, jB, aq, dJ, jC, jD, dK, jE, rI, jF, jG, jH, jI int32
	var X, F, rJ, jJ, rK, jK, rL, rM, ag, rN, dL, jL, rO, rP, rQ, rR int32
	var jM, jN, rS, rT, cp, jO, jP, jQ, rU, jR, rV, jS, rW, rX, cq, rY int32
	var jT, rZ, bn, ah, dM, jU, jV, jW, jX, jY, r0, jZ, r1, j0, r2, r3 int32
	var aD, r4, j1, j2, j3, j4, r5, j5, j6, bo, r6, j7, r7, j8, r8, j9 int32
	var ka, r9, dN, sa, bp, kb, kc, sb, sc, sd, se, sf, kd, ai, sg, ke int32
	var sh, kf, si, sj, Y, sk, dO, kg, kh, ki, kj, kk, kl, sl, km, sm int32
	var kn, sn, so, aY, sp, ko, sq, sr, dP, bq, kp, kq, dQ, kr, ks, cr int32
	var aE, cs, ss, kt, v, ct, ku, kv, kw, kx, ky, kz, st, dR, kA, kB int32
	var su, kC, sv, kD, sw, sx, sy, sz, kE, dS, sA, sB, kF, sC, kG, sD int32
	var sE, D, sF, kH, dT, dU, dV, dW, sG, sH, kI, cu, kJ, sI, kK, sJ int32
	var sK, sL, sM, kL, cv, sN, kM, kN, kO, kP, kQ, kR, sO, aF, sP, kS int32
	var dX, sQ, kT, kU, kV, kW, aZ, w, A, kX, sR, kY, sS, kZ, sT, sU int32
	var Q, sV, cw, k0, k1, sW, sX, d, k2, dY, k3, k4, k5, sY, k6, k7 int32
	var sZ, k8, s0, k9, s1, s2, R, s3, la, s4, s5, s6, s7, lb, lc, s8 int32
	var ld, le, lf, s9, lg, ta, lh, tb, tc, S, td, li, te, tf, tg, th int32
	var lj, lk, ti, ll, lm, ln, tj, lo, tk, lp, tl, tm, lq, lr, ls, tn int32
	var to, br, lt, lu, lv, lw, lx, ly, tp, tq, cx, lz, lA, lB, lC, lD int32
	var lE, tr, ts, a0, lF, lG, lH, aG, dZ, d0, lI, lJ, lK, lL, lM, tt int32
	var lN, tu, lO, tv, tw, aH, lP, lQ, lR, lS, lT, cy, tx, ty, ar, tz int32
	var lU, tA, lV, tB, tC, d1, lW, lX, lY, tD, tE, as, tF, tG, d2, d3 int32
	var lZ, l1, l2, l3, l4, bs, d4, l5, bt, l6, l7, l8, l9, d5, tH, tI int32
	var d6, bu, ma, mb, d7, d8, mc, md, cz, bv, cA, tJ, tK, tL, cB, me int32
	var mf, d9, mg, mh, ea, mi, mj, tM, mk, tN, ml, tO, tP, tQ, tR, mm int32
	var mn, tS, mo, mp, tT, mq, cC, tU, tV, cD, tW, tX, mr, ms, a1, a2 int32
	var mt, mu, mv, mw, tY, mx, tZ, my, mz, mA, cE, mB, cF, cG, cH, eb int32
	var ec, ed, ee, ef, mC, eg, mD, mE, mF, mG, mH, mI, cI, aj, t0, t1 int32
	var mJ, t2, mK, t3, t4, t5, t6, mL, t7, t8, t9, mM, ua, ub, uc, ud int32
	var mN, a3, ue, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, mO, mP, mQ, mR, ew, bw, bx, by, bz, bA, mS, ex, ey, ez int32
	var bB, bC, bD, bE, bF, eA, mT, mU, mV, eB, bG, bH, bI, bJ, bK, eC int32
	var mW, mX, mY, a4, cJ, cK, aI, mZ, m0, m1, m2, bL, bM, bN, bO, bP int32
	var bQ, m3, m4, m5, m6, m7, m8, eD, eE, eF, eG, eH, eI, cL, eJ, eK int32
	var aJ, aK, aL, aM, aN, T, e, i, f, j, k, g, l, n, o, p int32
	var q, r, s, cM, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var uf, ug, nB, nC int64
	var uh float64
	at = 0
	nD = m.G0
	b = nD - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	nE = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[744])))
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if eM == at {
		goto b4
	}
	nG = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, l0, eL)
	a = m.M
	au = nG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	eN = 0
	eO = 1998
	if au == eN {
		goto s
	}
	eP = m.Env.PyObject_Size(m, au)
	a = m.M
	if eP == -1 {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		goto ai
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eR
	if eR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ai:
	b0 = m.Env.PyLong_FromSsize_t(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	if b0 == 0 {
		goto s
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	nJ = m.G36
	if nI == nJ {
		c = b0
		goto b6
	}
	B = 0
	nK = Fn9467(m, b+44)
	a = m.M
	if nK < B {
		e = B
		i = B
		f = B
		j = eO
		k = B
		g = B
		l = B
		n = B
		o = B
		p = B
		q = B
		r = B
		s = B
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = nL
b6:
	eS = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[745])))
	cN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[746])))
	nN = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, nM, cN, nN)
	a = m.M
	if a5 == 0 {
		goto b7
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eT {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	G = a5
b9:
	nR = m.G5
	if c == nR {
		goto aj
	}
	cP = 0
	if c == G {
		a9 = cP
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nS = m.G36
	if eW != nS {
		goto ca
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if a6 != cQ {
		goto cb
	}
	a7 = int32(uint32(a6) >> 3)
cc:
	if a7 == 0 {
		a9 = cP
		goto k
	}
	if a7 == 1 {
		goto cd
	}
	e2 = a7<<2 + 8
	cS = a7
	cT = c + e2
	cU = G + e2
ce:
	nT = *(*int32)(unsafe.Add(a, uint32(cT)))
	nU = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = nT - nU
	if uint32(cS) < 2 {
		a8 = cV
		goto ak
	}
	e3 = -4
	if cV == 0 {
		cS = cS + -1
		cT = cT + e3
		cU = cU + e3
		goto ce
	}
	a8 = cV
ak:
	if a8 == 0 {
		a9 = cP
		goto k
	}
	if a6&2 != 0 {
		goto cf
	}
	e5 = a8
cg:
	b1 = e5
t:
	a9 = base.B2i32(0 < b1)
k:
	e6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e6 {
		goto al
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e7
	if e7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e8
	if a9 == e8 {
		goto am
	}
	n1 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[747])))
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if fa == 0 {
		goto ch
	}
	n3 = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, l0, e9)
	a = m.M
	av = n3
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	b2 = 0
	cX = 2000
	if av == b2 {
		bh = b2
		bi = cX
		goto l
	}
	aw = m.Env.PyNumber_TrueDivide(m, av, c)
	a = m.M
	if aw == 0 {
		bh = b2
		bi = cX
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fb {
		goto an
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fc
	if fc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	fd = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[745])))
	cY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[748])))
	n6 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, n5, cY, n6)
	a = m.M
	if ba == 0 {
		goto cj
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fe + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	fk = ba
cl:
	fl = 0
	fm = Fn9469(m, aw, fk)
	a = m.M
	if fm < fl {
		fr = fl
		fs = cX
		goto ao
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fo
	if fo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fp {
		goto aq
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = fq
	if fq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aq:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	if fm == b3 {
		goto am
	}
	x = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if x != 0 {
		goto cm
	}
	bh = b3
	bi = 2004
l:
	gK = 0
	gL = gK
	gM = bh
	gN = bi
	gO = gK
cn:
	ak = 0
	e = gL
	i = ak
	f = gM
	j = gN
	k = c
	g = gO
	l = ak
	n = ak
	o = ak
	p = ak
	q = ak
	r = ak
	s = ak
a:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cM == 0 {
		goto u
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < m9 {
		goto u
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = na
	if na != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	nb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nb {
		goto v
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nc
	if nc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	nd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nd {
		goto w
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ne
	if ne != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	nf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nf {
		goto x
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ng
	if ng != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	nh = m.G1
	Fn8947(m, nh+83683, j, nh+967)
	a = m.M
	ni = 0
	bR = i
	bS = k
	bT = l
	bU = n
	bV = o
	bW = p
	bX = q
	bY = r
	bZ = s
co:
	if bS == 0 {
		goto y
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nj {
		goto y
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nk
	if nk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
y:
	if bZ == 0 {
		goto z
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nl {
		goto z
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nm
	if nm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
z:
	if bR == 0 {
		goto A
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nn {
		goto A
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = no
	if no != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
A:
	if bY == 0 {
		goto B
	}
	np = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < np {
		goto B
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nq
	if nq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
B:
	if bX == 0 {
		goto C
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < nr {
		goto C
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ns
	if ns != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nt {
		goto D
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = nu
	if nu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if bV == 0 {
		goto E
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < nv {
		goto E
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nw
	if nw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
E:
	if bU == 0 {
		goto F
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nx {
		goto F
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ny
	if ny != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
F:
	if bT == 0 {
		goto G
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nz {
		goto G
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nA
	if nA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
G:
	m.G0 = b + 48
	return ni
b4:
	nH = m.Env.PyObject_GetAttr(m, l0, eL)
	a = m.M
	au = nH
	goto b5
s:
	T = 0
	e = T
	i = T
	f = eN
	j = eO
	k = T
	g = T
	l = T
	n = T
	o = T
	p = T
	q = T
	r = T
	s = T
	goto a
c:
	aN = 0
	e = aJ
	i = al
	f = aK
	j = aL
	k = c
	g = aM
	l = aN
	n = aN
	o = aN
	p = aN
	q = aN
	r = aN
	s = aN
	goto a
H:
	eK = 0
	aJ = eK
	aK = eK
	aL = eJ
	aM = eK
	goto c
I:
	cL = 0
	e = eD
	i = aT
	f = eE
	j = eF
	k = c
	g = eG
	l = eH
	n = cL
	o = cL
	p = cL
	q = cL
	r = eI
	s = z
	goto a
ar:
	eD = m4
	eE = m5
	eF = m6
	eG = m7
	eH = 0
	eI = m8
	goto I
d:
	m3 = 0
	m4 = hV
	m5 = m3
	m6 = bP
	m7 = m3
	m8 = bQ
	goto ar
e:
	m4 = 0
	m5 = bL
	m6 = bM
	m7 = bN
	m8 = bO
	goto ar
as:
	m2 = 0
	eD = m2
	eE = mZ
	eF = ck
	eG = m2
	eH = m0
	eI = m1
	goto I
m:
	aI = 0
	e = aI
	i = aT
	f = cJ
	j = cK
	k = c
	g = aI
	l = aI
	n = aI
	o = aI
	p = aI
	q = aI
	r = W
	s = z
	goto a
at:
	a4 = 0
	e = a4
	i = aT
	f = mW
	j = mX
	k = c
	g = a4
	l = a4
	n = a4
	o = a4
	p = a4
	q = mY
	r = h
	s = z
	goto a
f:
	eC = 0
	e = bG
	i = aT
	f = bH
	j = bI
	k = c
	g = bJ
	l = eC
	n = eC
	o = eC
	p = u
	q = bK
	r = h
	s = z
	goto a
au:
	eB = 0
	bG = eB
	bH = eB
	bI = 2041
	bJ = eB
	bK = mV
	goto f
av:
	mU = 0
	bG = mU
	bH = js
	bI = cn
	bJ = mU
	bK = mT
	goto f
g:
	eA = 0
	e = eA
	i = bB
	f = bC
	j = bD
	k = c
	g = bE
	l = eA
	n = eA
	o = X
	p = u
	q = bF
	r = h
	s = z
	goto a
J:
	bB = ex
	bC = 0
	bD = ey
	bE = dL
	bF = ez
	goto g
h:
	mS = 0
	e = bw
	i = ah
	f = bx
	j = by
	k = c
	g = bz
	l = mS
	n = mS
	o = X
	p = u
	q = bA
	r = h
	s = z
	goto a
aw:
	ew = 0
	bw = ew
	bx = ew
	by = 2046
	bz = ew
	bA = mR
	goto h
ax:
	mQ = 0
	e = mQ
	i = aZ
	f = cw
	j = 2058
	k = c
	g = mQ
	l = w
	n = A
	o = X
	p = u
	q = mP
	r = h
	s = z
	goto a
K:
	mO = 0
	e = mO
	i = d
	f = et
	j = eu
	k = c
	g = mO
	l = w
	n = A
	o = X
	p = u
	q = ev
	r = h
	s = z
	goto a
L:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(ek))) = es
	e = eh
	i = ei
	f = es
	j = ej
	k = c
	g = es
	l = el
	n = em
	o = en
	p = eo
	q = ep
	r = eq
	s = er
	goto a
ay:
	pX = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < hS {
		goto cp
	}
	pY = m.G5
	*(*int32)(unsafe.Add(a, uint32(pY))) = hS + 1
cp:
	pZ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[749])))
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if hU == 0 {
		goto cq
	}
	p1 = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, l0, hT)
	a = m.M
	K = p1
cr:
	p3 = m.G5
	hV = 0
	ci = 2022
	if K == hV {
		bP = ci
		bQ = p3
		goto d
	}
	p4 = m.G31
	if K == p4 {
		goto az
	}
	p5 = m.G30
	if K == p5 {
		goto az
	}
	p6 = m.G5
	if K != p6 {
		goto cs
	}
az:
	p7 = m.G31
	hY = base.B2i32(K == p7)
ct:
	hZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hZ {
		goto aA
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = h0
	if h0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	if hY != 0 {
		goto cu
	}
	p9 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[750])))
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if h2 == 0 {
		goto cv
	}
	qb = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, l0, h1)
	a = m.M
	L = qb
cw:
	qd = m.G5
	if L == 0 {
		bP = ci
		bQ = qd
		goto d
	}
	qe = m.G31
	if L == qe {
		goto aB
	}
	qf = m.G30
	if L == qf {
		goto aB
	}
	qg = m.G5
	if L != qg {
		goto cx
	}
aB:
	qh = m.G31
	h5 = base.B2i32(L == qh)
cy:
	h6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h6 {
		goto aC
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h7
	if h7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aC:
	if h5 == 0 {
		goto cz
	}
cu:
	qj = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[751])))
	h8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < h8 {
		cj = dt
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = h8 + 1
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[751])))
	cj = ql
cA:
	qm = m.G5
	h9 = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < h9 {
		h = cj
		goto b
	}
	qn = m.G5
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(qn))) = ia
	if ia != 0 {
		h = cj
		goto b
	}
	qo = m.G5
	m.Env.X_Py_Dealloc(m, qo)
	a = m.M
	h = cj
b:
	q2 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[752])))
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if iM == 0 {
		goto cB
	}
	q4 = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, l0, iL)
	a = m.M
	O = q4
cC:
	iN = 2032
	if O == 0 {
		bP = iN
		bQ = h
		goto d
	}
	iO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iO {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iO + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[753])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	iP = 0
	iQ = m.Env.PyObject_VectorcallMethod(m, q7, b, int32(-2147483646), iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iR {
		aC = iQ
		goto cE
	}
	dA = iR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dA
	if dA != 0 {
		iT = dA
		goto cF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iS {
		goto aD
	}
	iT = iS
cF:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iU
	if iU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aD:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = q8
cE:
	if aC != 0 {
		goto cG
	}
	bL = iP
	bM = iN
	bN = 0
	bO = h
	goto e
am:
	al = 0
cH:
	oX = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[744])))
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if gQ == 0 {
		goto cI
	}
	oZ = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, l0, gP)
	a = m.M
	I = oZ
cJ:
	aQ = 2016
	if I == 0 {
		eJ = aQ
		goto H
	}
	o1 = m.G31
	if I == o1 {
		goto aE
	}
	o2 = m.G30
	if I == o2 {
		goto aE
	}
	o3 = m.G5
	if I != o3 {
		goto cK
	}
aE:
	o4 = m.G31
	gT = base.B2i32(I == o4)
cL:
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto aF
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	if gT == 0 {
		goto aG
	}
	o5 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[744])))
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if gX == 0 {
		goto cM
	}
	o7 = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l0, gW)
	a = m.M
	aA = o7
cN:
	if aA == 0 {
		eJ = aQ
		goto H
	}
	da = 0
	am = Fn9272(m, aA, da, da)
	a = m.M
	if am != 0 {
		goto cO
	}
	aJ = aA
	aK = 0
	aL = aQ
	aM = da
	goto c
cm:
	oa = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[744])))
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if fu == 0 {
		goto cP
	}
	oc = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, l0, ft)
	a = m.M
	U = oc
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	fv = 2005
	if U == 0 {
		goto aH
	}
	fw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	oe = m.G20
	if fw == oe {
		goto cR
	}
	of = m.G21
	if fw != of {
		goto cS
	}
cR:
	fx = *(*int32)(unsafe.Add(a, uint32(U)))
	if fx <= 1073741823 {
		goto cT
	}
	C = U
	bb = 0
	b9 = 0
M:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fC
	Z = fC
	aa = b9
N:
	if bb != 0 {
		goto cU
	}
	oi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oj = m.G20
	fD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if oi != oj {
		goto cV
	}
	if fD <= aa {
		goto n
	}
	ok = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(ok+aa<<2)))
	fE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fE < 1073741824 {
		fG = fE
		c3 = c1
		goto aI
	}
	ca = c1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	t = ca
	cf = aa + 1
cW:
	if Z == 0 {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	oH = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[754])))
	oI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(oI)+72))
	if gq == 0 {
		goto cX
	}
	oJ = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, t, gp)
	a = m.M
	H = oJ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	gr = 0
	if H != 0 {
		goto cZ
	}
	c8 = gr
	c9 = 2006
aK:
	gE = c8
	gF = c9
	gG = 0
c0:
	aP = 0
	e = C
	i = t
	f = gE
	j = gF
	k = c
	g = gG
	l = aP
	n = aP
	o = aP
	p = aP
	q = aP
	r = aP
	s = x
	goto a
ao:
	gL = aw
	gM = fr
	gN = fs
	gO = 0
	goto cn
aL:
	cZ = Fn8967(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cZ
	if cZ != 0 {
		fk = cZ
		goto cl
	}
	fr = b2
	fs = 2001
	goto ao
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
aM:
	ax = 0
	eh = fg
	ei = ax
	ej = fh
	ek = fi
	el = fj
	em = ax
	en = ax
	eo = ax
	ep = ax
	eq = ax
	er = ax
	goto L
b7:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aN
	}
	nO = m.G11
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.Env.PyErr_GivenExceptionMatches(m, eU, nP)
	a = m.M
	if nQ != 0 {
		goto c2
	}
	eV = 0
	fg = eV
	fh = 1999
	fi = b + 44
	fj = eV
	goto aM
aN:
	cO = Fn8967(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO
	if cO != 0 {
		G = cO
		goto b9
	}
	bh = 0
	bi = 1999
	goto l
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cd:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	a8 = nZ - n0
	goto ak
aO:
	e4 = 0
	if e4 <= cW {
		a9 = cW
		goto k
	}
	bh = e4
	bi = 1999
	goto l
aj:
	nX = m.Env.PyObject_RichCompare(m, c, G, int32(4))
	a = m.M
	nY = Fn9258(m, nX)
	a = m.M
	cW = nY
	goto aO
ca:
	nV = m.G35
	if eW != nV {
		goto aj
	}
	nW = Fn9468(m, c, G)
	a = m.M
	cW = nW
	goto aO
cb:
	eX = 3
	cR = a6 & eX
	eY = cQ & eX
	if !(uint32(cR) <= uint32(eY)) {
		b1 = -1
		goto t
	}
	if !(uint32(eY) <= uint32(cR)) {
		b1 = 1
		goto t
	}
	eZ = 3
	e0 = int32(uint32(a6) >> (uint(eZ) % 32))
	e1 = (e0 - int32(uint32(cQ)>>(uint(eZ)%32))) * (1 - cR)
	if e1 != 0 {
		b1 = e1
		goto t
	}
	a7 = e0
	goto cc
cf:
	e5 = 0 - a8
	goto cg
ch:
	n4 = m.Env.PyObject_GetAttr(m, l0, e9)
	a = m.M
	av = n4
	goto ci
cj:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto aL
	}
	n7 = m.G11
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_GivenExceptionMatches(m, ff, n8)
	a = m.M
	if n9 != 0 {
		goto c1
	}
	fg = aw
	fh = 2001
	fi = b + 44
	fj = 0
	goto aM
cP:
	od = m.Env.PyObject_GetAttr(m, l0, ft)
	a = m.M
	U = od
	goto cQ
aP:
	az = 0
	e = gI
	i = az
	f = b3
	j = fv
	k = c
	g = gJ
	l = az
	n = az
	o = az
	p = az
	q = az
	r = az
	s = x
	goto a
aH:
	gH = 0
	gI = gH
	gJ = gH
	goto aP
aQ:
	fA = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fA {
		C = b5
		bb = b7
		b9 = b8
		goto M
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fB
	if fB != 0 {
		C = b5
		bb = b7
		b9 = b8
		goto M
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	C = b5
	bb = b7
	b9 = b8
	goto M
cT:
	*(*int32)(unsafe.Add(a, uint32(U))) = fx + 1
	fz = 0
	oh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b5 = U
	b6 = oh
	b7 = fz
	b8 = fz
	goto aQ
cS:
	b4 = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if b4 == 0 {
		goto aH
	}
	og = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(og)+112))
	if fy != 0 {
		b5 = b4
		b6 = U
		b7 = fy
		b8 = -1
		goto aQ
	}
	gI = b4
	gJ = 0
	goto aP
c3:
	c8 = gr
	c9 = 2009
	goto aK
aR:
	aO = 0
	e = gi
	i = Z
	f = gj
	j = gk
	k = c
	g = gl
	l = aO
	n = aO
	o = aO
	p = aO
	q = aO
	r = aO
	s = x
	goto a
n:
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto aS
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fK
	if fK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aS:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fL
	fM = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[745])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[755])))
	op = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, oo, c5, op)
	a = m.M
	if bc == fL {
		goto c4
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fN {
		ab = bc
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN + 1
	ab = bc
aT:
	ot = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[756])))
	ou = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if fR == 0 {
		goto c5
	}
	ov = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, ab, fQ)
	a = m.M
	ac = ov
c6:
	fS = 2011
	if ac != 0 {
		goto c7
	}
	be = 0
	bf = fS
	bg = ab
o:
	gi = 0
	gj = be
	gk = bf
	gl = bg
	goto aR
cU:
	c4 = m.T0[bb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c4
	if c4 != 0 {
		t = c4
		cf = aa
		goto cW
	}
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto n
	}
	ol = m.G22
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = Fn8997(m, fH, om)
	a = m.M
	if on != 0 {
		goto c8
	}
	fI = 0
	gi = C
	gj = fI
	gk = fv
	gl = fI
	goto aR
aI:
	*(*int32)(unsafe.Add(a, uint32(c3))) = fG + 1
	ca = c3
	goto aJ
cV:
	if fD <= aa {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C+16+aa<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fF {
		ca = c2
		goto aJ
	}
	fG = fF
	c3 = c2
	goto aI
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aU:
	gh = 0
	be = gh
	bf = 2011
	bg = gh
	goto o
c4:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto c9
	}
	oq = m.G11
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_GivenExceptionMatches(m, fO, or)
	a = m.M
	if os == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fP = Fn8967(m, c5)
	a = m.M
	if fP == 0 {
		goto aU
	}
	ab = fP
	goto aT
c5:
	ow = m.Env.PyObject_GetAttr(m, ab, fQ)
	a = m.M
	ac = ow
	goto c6
c7:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fT {
		goto aV
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU
	if fU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aV:
	ox = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oy = m.G43
	if ox == oy {
		goto da
	}
	ay = ac
	cb = -2147483647
	cc = b + 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	oz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = oz
	fZ = 0
	cd = Fn8957(m, ay, cc, cb, fZ)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ce == fZ {
		goto Q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f0 {
		goto Q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = f1
	if f1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f2 {
		goto aW
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f3
	if f3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aW:
	if cd != 0 {
		goto db
	}
	f4 = 0
	be = f4
	bf = fS
	bg = f4
	goto o
da:
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c6
	bd = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fV {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fV + 1
dc:
	fW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fW {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fW + 1
dd:
	c7 = 2
	fX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fX {
		ay = bd
		cb = c7
		cc = b
		goto P
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fY
	if fY != 0 {
		ay = bd
		cb = c7
		cc = b
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ay = bd
	cb = c7
	cc = b
	goto P
db:
	f5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < f5 {
		goto aX
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = f6
	if f6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aX:
	oA = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[744])))
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(oB)+76))
	if f8 == 0 {
		goto de
	}
	oC = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, l0, f7, x)
	a = m.M
	f9 = oC
df:
	ga = 0
	if ga <= f9 {
		goto dg
	}
	be = ga
	bf = 2012
	bg = 0
	goto o
de:
	oD = m.Env.PyObject_SetAttr(m, l0, f7, x)
	a = m.M
	f9 = oD
	goto df
dg:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[751])))
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[747])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(oE)+76))
	if ge == 0 {
		goto dh
	}
	oF = m.T0[ge].(func(*base.Module, int32, int32, int32) int32)(m, l0, gd, gc)
	a = m.M
	gf = oF
di:
	gg = 0
	if gg <= gf {
		aT = Z
		z = x
		goto ay
	}
	be = gg
	bf = 2013
	bg = 0
	goto o
dh:
	oG = m.Env.PyObject_SetAttr(m, l0, gd, gc)
	a = m.M
	gf = oG
	goto di
cX:
	oK = m.Env.PyObject_GetAttr(m, t, gp)
	a = m.M
	H = oK
	goto cY
cZ:
	oL = m.G31
	if H == oL {
		goto aY
	}
	oM = m.G30
	if H == oM {
		goto aY
	}
	oN = m.G5
	if H != oN {
		goto dj
	}
aY:
	oO = m.G31
	gu = base.B2i32(H == oO)
dk:
	gv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gx
	if gu == gx {
		goto dl
	}
	oP = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[744])))
	oQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(oQ)+76))
	if gz == 0 {
		goto dm
	}
	oR = m.G30
	oS = m.T0[gz].(func(*base.Module, int32, int32, int32) int32)(m, t, gy, oR)
	a = m.M
	gA = oS
dn:
	gB = 0
	if gB <= gA {
		Z = t
		aa = cf
		goto N
	}
	c8 = gB
	c9 = 2007
	goto aK
dj:
	gs = 0
	gt = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if gs <= gt {
		gu = gt
		goto dk
	}
	gE = 0
	gF = 2006
	gG = gs
	goto c0
dl:
	gC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if gC <= cg {
		goto a0
	}
	if cg <= gC>>1 {
		goto a0
	}
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gD + 1
do:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cg + 1
	oV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(oV+cg<<2))) = t
	Z = t
	aa = cf
	goto N
dm:
	oT = m.G30
	oU = m.Env.PyObject_SetAttr(m, t, gy, oT)
	a = m.M
	gA = oU
	goto dn
a0:
	oW = m.Env.PyList_Append(m, x, t)
	a = m.M
	if oW != -1 {
		Z = t
		aa = cf
		goto N
	}
	goto c3
aG:
	aT = al
	z = 0
	goto ay
R:
	aJ = dq
	aK = dr
	aL = ds
	aM = 0
	goto c
S:
	hR = 0
	aJ = hR
	aK = do
	aL = dp
	aM = hR
	goto c
dp:
	ad = 0
	e = ad
	i = aS
	f = hQ
	j = 2019
	k = c
	g = ad
	l = ad
	n = ad
	o = ad
	p = ad
	q = ad
	r = ad
	s = ad
	goto a
cI:
	o0 = m.Env.PyObject_GetAttr(m, l0, gP)
	a = m.M
	I = o0
	goto cJ
cK:
	gR = 0
	gS = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if gS < gR {
		dq = I
		dr = gR
		ds = aQ
		goto R
	}
	gT = gS
	goto cL
cM:
	o8 = m.Env.PyObject_GetAttr(m, l0, gW)
	a = m.M
	aA = o8
	goto cN
cO:
	gY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gY {
		goto a1
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gZ
	if gZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a1:
	o9 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[754])))
	pa = *(*int32)(unsafe.Add(a, uint32(am)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if g1 == 0 {
		goto dq
	}
	pb = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, am, g0)
	a = m.M
	J = pb
dr:
	if J == 0 {
		do = am
		dp = aQ
		goto S
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g2 {
		goto a2
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g3
	if g3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	pd = m.G31
	if J == pd {
		goto a3
	}
	pe = m.G30
	if J == pe {
		goto a3
	}
	pf = m.G5
	if J != pf {
		goto ds
	}
a3:
	pg = m.G31
	g6 = base.B2i32(J == pg)
dt:
	g7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g7 {
		goto a4
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g8
	if g8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a4:
	if g6 == 0 {
		goto aG
	}
	ph = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[747])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if ha == 0 {
		goto du
	}
	pj = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, l0, g9)
	a = m.M
	y = pj
dv:
	db = 0
	dc = 2017
	if y == db {
		do = db
		dp = dc
		goto S
	}
	hb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pl = m.G36
	pm = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[757])))
	if hb != pl {
		goto dw
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dd&1 == 0 {
		goto dx
	}
	pn = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	E = pn
i:
	if E == 0 {
		dq = y
		dr = db
		ds = dc
		goto R
	}
	hh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hh {
		goto a5
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hi
	if hi != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a5:
	px = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[747])))
	py = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(py)+76))
	if hk == 0 {
		goto dy
	}
	pz = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, l0, hj, E)
	a = m.M
	hl = pz
dz:
	hm = 0
	if hm <= hl {
		goto dA
	}
	aJ = 0
	aK = E
	aL = dc
	aM = hm
	goto c
dq:
	pc = m.Env.PyObject_GetAttr(m, am, g0)
	a = m.M
	J = pc
	goto dr
ds:
	g4 = 0
	g5 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if g5 < g4 {
		dq = J
		dr = g4
		ds = aQ
		goto R
	}
	g6 = g5
	goto dt
du:
	pk = m.Env.PyObject_GetAttr(m, l0, g9)
	a = m.M
	y = pk
	goto dv
dB:
	hf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if hd != 0 {
		goto dC
	}
	hg = hf
dD:
	pw = m.Env.PyLong_FromLong(m, hg+-1)
	a = m.M
	E = pw
	goto i
dw:
	pt = m.G35
	if hb != pt {
		goto dE
	}
	uh = *(*float64)(unsafe.Add(a, uint32(y)+8))
	pu = m.Env.PyFloat_FromDouble(m, base.F64_add(uh, float64(-1)))
	a = m.M
	E = pu
	goto i
dx:
	hd = dd & 2
	he = int32(uint32(dd) >> 3)
	if he == 1 {
		goto dB
	}
	if he != 2 {
		goto dF
	}
	uf = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	ug = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	nB = uf<<30 | ug
	if hd != 0 {
		goto dG
	}
	nC = nB
dH:
	po = m.Env.PyLong_FromLongLong(m, nC+-1)
	a = m.M
	E = po
	goto i
dF:
	pp = m.G36
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+48))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	ps = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, y, hc)
	a = m.M
	E = ps
	goto i
dG:
	nC = 0 - nB
	goto dH
dE:
	pv = m.Env.PyNumber_InPlaceSubtract(m, y, hc)
	a = m.M
	E = pv
	goto i
dC:
	hg = 0 - hf
	goto dD
dy:
	pA = m.Env.PyObject_SetAttr(m, l0, hj, E)
	a = m.M
	hl = pA
	goto dz
dA:
	hn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	hp = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[745])))
	de = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[755])))
	pC = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, pB, de, pC)
	a = m.M
	if bj == 0 {
		goto dI
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hq {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hq + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	ch = bj
dK:
	pG = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[758])))
	pH = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if ht == 0 {
		goto dL
	}
	pI = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, ch, hs)
	a = m.M
	V = pI
dM:
	dh = 0
	di = 2018
	if V == dh {
		do = dh
		dp = di
		goto S
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hu {
		goto a7
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = hv
	if hv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
a7:
	pK = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[744])))
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(pL)+72))
	if hx == 0 {
		goto dN
	}
	pM = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, l0, hw)
	a = m.M
	dk = pM
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk
	if dk != 0 {
		goto dP
	}
	aJ = 0
	aK = dh
	aL = di
	aM = V
	goto c
dI:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto a8
	}
	pD = m.G11
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_GivenExceptionMatches(m, hr, pE)
	a = m.M
	if pF != 0 {
		goto dQ
	}
	an = 0
	eh = an
	ei = al
	ej = 2018
	ek = b + 44
	el = an
	em = an
	en = an
	eo = an
	ep = an
	eq = an
	er = an
	goto L
a8:
	df = Fn8967(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = df
	if df != 0 {
		ch = df
		goto dK
	}
	dg = 0
	aJ = dg
	aK = dg
	aL = 2018
	aM = dg
	goto c
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dL:
	pJ = m.Env.PyObject_GetAttr(m, ch, hs)
	a = m.M
	V = pJ
	goto dM
dN:
	pN = m.Env.PyObject_GetAttr(m, l0, hw)
	a = m.M
	dk = pN
	goto dO
dP:
	pO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pP = m.G43
	if pO == pP {
		goto dR
	}
	aR = 0
	hC = -2147483647
	hD = b + 4
	bk = V
dS:
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pQ
	hE = 0
	aS = Fn8957(m, bk, hD, hC, hE)
	a = m.M
	if aR == hE {
		goto T
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hF {
		goto T
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hG
	if hG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hH {
		goto a9
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = hI
	if hI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hJ {
		goto ba
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hK
	if hK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ba:
	if aS == 0 {
		eJ = di
		goto H
	}
	if al == 0 {
		goto U
	}
	hL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hL {
		goto U
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hM
	if hM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
U:
	pR = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[744])))
	pS = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pS)+76))
	if hO == 0 {
		goto dT
	}
	pT = m.G30
	pU = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, aS, hN, pT)
	a = m.M
	hP = pU
dU:
	hQ = 0
	if hQ <= hP {
		al = aS
		goto cH
	}
	goto dp
dR:
	dl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hy {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hy + 1
dV:
	hz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hz {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hz + 1
dW:
	hA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hA {
		goto bb
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hB
	if hB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	aR = dm
	hC = 2
	hD = b
	bk = dl
	goto dS
dT:
	pV = m.G30
	pW = m.Env.PyObject_SetAttr(m, aS, hN, pV)
	a = m.M
	hP = pW
	goto dU
cq:
	p2 = m.Env.PyObject_GetAttr(m, l0, hT)
	a = m.M
	K = p2
	goto cr
cs:
	hW = 0
	hX = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	p8 = m.G5
	if hX < hW {
		bL = K
		bM = ci
		bN = hW
		bO = p8
		goto e
	}
	hY = hX
	goto ct
cz:
	qp = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[744])))
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(qq)+72))
	if ic == 0 {
		goto dX
	}
	qr = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l0, ib)
	a = m.M
	N = qr
dY:
	qt = m.G5
	id = 2024
	if N == 0 {
		bP = id
		bQ = qt
		goto d
	}
	qu = m.G31
	if N == qu {
		goto bc
	}
	qv = m.G30
	if N == qv {
		goto bc
	}
	qw = m.G5
	if N != qw {
		goto dZ
	}
bc:
	qx = m.G31
	ih = base.B2i32(N == qx)
d0:
	ii = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ii {
		goto bd
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ij
	if ij != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bd:
	qz = m.G5
	if ih == 0 {
		h = qz
		goto b
	}
	qA = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[744])))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qB)+72))
	if il == 0 {
		goto d1
	}
	qC = m.T0[il].(func(*base.Module, int32, int32) int32)(m, l0, ik)
	a = m.M
	aB = qC
d2:
	qE = m.G5
	ck = 2026
	if aB == 0 {
		bP = ck
		bQ = qE
		goto d
	}
	qF = m.G5
	cl = 0
	ao = Fn9272(m, aB, cl, cl)
	a = m.M
	if ao == cl {
		mZ = aB
		m0 = cl
		m1 = qF
		goto as
	}
	im = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < im {
		goto be
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = in
	if in != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
be:
	qG = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[759])))
	qH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if ip == 0 {
		goto d3
	}
	qI = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, ao, io)
	a = m.M
	ap = qI
d4:
	qK = m.G5
	if ap != 0 {
		goto d5
	}
	bL = 0
	bM = ck
	bN = ao
	bO = qK
	goto e
cv:
	qc = m.Env.PyObject_GetAttr(m, l0, h1)
	a = m.M
	L = qc
	goto cw
cx:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	qi = m.G5
	if h4 < h3 {
		bL = L
		bM = ci
		bN = h3
		bO = qi
		goto e
	}
	h5 = h4
	goto cy
dX:
	qs = m.Env.PyObject_GetAttr(m, l0, ib)
	a = m.M
	N = qs
	goto dY
dZ:
	ie = 0
	ig = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	qy = m.G5
	if ig < ie {
		bL = N
		bM = id
		bN = ie
		bO = qy
		goto e
	}
	ih = ig
	goto d0
d1:
	qD = m.Env.PyObject_GetAttr(m, l0, ik)
	a = m.M
	aB = qD
	goto d2
d3:
	qJ = m.Env.PyObject_GetAttr(m, ao, io)
	a = m.M
	ap = qJ
	goto d4
d5:
	iq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iq {
		goto bf
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ir
	if ir != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	is = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < is {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = is + 1
d6:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[618])))
	aV = m.Env.PyObject_VectorcallMethod(m, qM, b, int32(-2147483647), aU)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8899(m, qN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	qO = m.G5
	if aV == aU {
		mZ = ap
		m0 = aU
		m1 = qO
		goto as
	}
	it = Fn9378(m, ap, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = it
	qP = m.G5
	if it == 0 {
		eD = 0
		eE = ap
		eF = ck
		eG = aV
		eH = aU
		eI = qP
		goto I
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iu {
		goto bg
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iv
	if iv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bg:
	iw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iw {
		goto bh
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ix
	if ix != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bh:
	qQ = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iy = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < iy {
		goto bi
	}
	qR = m.G5
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = iz
	if iz != 0 {
		goto bi
	}
	qS = m.G5
	m.Env.X_Py_Dealloc(m, qS)
	a = m.M
bi:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[760])))
	du = Fn8951(m, qU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = du
	iA = 2027
	dv = 0
	if du == dv {
		cJ = dv
		cK = iA
		goto m
	}
	iB = Fn9469(m, W, du)
	a = m.M
	if iB < 0 {
		cJ = dv
		cK = iA
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iC = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iC {
		goto bj
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iD
	if iD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bj:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dx
	if iB == dx {
		goto d7
	}
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[760])))
	dy = Fn8951(m, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dy
	if dy != 0 {
		goto d8
	}
	cJ = dx
	cK = 2028
	goto m
d7:
	iG = 0
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[751])))
	iH = Fn9405(m, W, qY)
	a = m.M
	if iG <= iH {
		goto d9
	}
	cJ = iG
	cK = 2029
	goto m
d8:
	iE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iE {
		goto bk
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iF
	if iF != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h = dy
	goto b
d9:
	if iH == 0 {
		h = W
		goto b
	}
	qZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[751])))
	iI = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iI {
		cm = dz
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = iI + 1
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[751])))
	cm = q1
ea:
	iJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iJ {
		h = cm
		goto b
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iK
	if iK != 0 {
		h = cm
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	h = cm
	goto b
cB:
	q5 = m.Env.PyObject_GetAttr(m, l0, iL)
	a = m.M
	O = q5
	goto cC
cG:
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iV {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	iW = 0
	dB = m.Env.PyObject_VectorcallMethod(m, ra, b, int32(-2147483646), iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dB
	iX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iX {
		aW = dB
		goto bl
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iY
	if iY != 0 {
		aW = dB
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = rb
bl:
	if aW == 0 {
		mW = iW
		mX = 2033
		mY = aC
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iZ {
		goto bm
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i0
	if i0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bm:
	rc = m.G5
	i1 = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < i1 {
		goto ec
	}
	rd = m.G5
	*(*int32)(unsafe.Add(a, uint32(rd))) = i1 + 1
ec:
	i2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i2 {
		goto bn
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i3
	if i3 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bn:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i4 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i4 + 1
ed:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	dD = m.Env.PyObject_VectorcallMethod(m, rf, b, int32(-2147483647), dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i5 {
		u = dD
		goto bo
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i6
	if i6 != 0 {
		u = dD
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = rg
bo:
	rh = m.G5
	if u == 0 {
		mW = dC
		mX = 2038
		mY = rh
		goto at
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i7
	i8 = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[745])))
	dE = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[761])))
	rj = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, ri, dE, rj)
	a = m.M
	if bl == i7 {
		goto ee
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < i9 {
		ae = bl
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = i9 + 1
	ae = bl
bp:
	rp = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[762])))
	rq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if jd == 0 {
		goto ef
	}
	rr = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, ae, jc)
	a = m.M
	af = rr
eg:
	rt = m.G5
	cn = 2041
	if af != 0 {
		goto eh
	}
	je = 0
	bG = je
	bH = je
	bI = cn
	bJ = ae
	bK = rt
	goto f
ee:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto ei
	}
	rk = m.G11
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	rm = m.G5
	rn = m.Env.PyErr_GivenExceptionMatches(m, ja, rl)
	a = m.M
	if rn == 0 {
		mV = rm
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	ro = m.G5
	jb = Fn8967(m, dE)
	a = m.M
	if jb == 0 {
		mV = ro
		goto au
	}
	ae = jb
	goto bp
ef:
	rs = m.Env.PyObject_GetAttr(m, ae, jc)
	a = m.M
	af = rs
	goto eg
eh:
	jf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jf {
		goto bq
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jg
	if jg != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bq:
	ru = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rv = m.G43
	if ru == rv {
		goto ej
	}
	bm = af
	aX = 0
	jl = b + 4
	jm = -2147483647
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	jn = 0
	rw = Fn8957(m, bm, jl, jm, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rw
	if aX == jn {
		goto V
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jo {
		goto V
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jp
	if jp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
V:
	jq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jq {
		goto br
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jr
	if jr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
br:
	rx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ry = m.G5
	js = 0
	if rx == js {
		mT = ry
		goto av
	}
	rz = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[763])))
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if ju == 0 {
		goto el
	}
	rB = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, l0, jt)
	a = m.M
	P = rB
em:
	rD = m.G5
	if P == 0 {
		mT = rD
		goto av
	}
	jv = 0
	rE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jw = Fn9469(m, rE, P)
	a = m.M
	rF = m.G5
	if jv <= jw {
		goto en
	}
	bG = P
	bH = jv
	bI = cn
	bJ = 0
	bK = rF
	goto f
ej:
	dF = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < jh {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = jh + 1
eo:
	ji = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ji {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ji + 1
ep:
	jj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jj {
		goto bs
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jk
	if jk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bs:
	bm = dF
	aX = dG
	jl = b
	jm = 2
	goto ek
el:
	rC = m.Env.PyObject_GetAttr(m, l0, jt)
	a = m.M
	P = rC
	goto em
en:
	if jw == 0 {
		goto eq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jx = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < jx {
		jy = dH
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = jx + 1
	rG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jy = rG
er:
	rH = *(*int32)(unsafe.Add(a, uint32(P)))
	co = jy
	dI = rH
es:
	if 1073741823 < dI {
		aq = co
		goto W
	}
	jB = dI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jB
	if jB != 0 {
		aq = co
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aq = co
W:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jC = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jC {
		goto bt
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jD
	if jD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bt:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	jE = Fn9367(m, u, aq, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jE
	rI = m.G5
	if jE != 0 {
		goto et
	}
	bG = 0
	bH = aq
	bI = cn
	bJ = dK
	bK = rI
	goto f
eq:
	jz = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(jz <= 1073741823) {
		aq = P
		goto W
	}
	jA = jz + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = jA
	co = P
	dI = jA
	goto es
et:
	jF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jF {
		goto bu
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jG
	if jG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bu:
	jH = 4
	jI = b + jH
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = aT
X:
	rJ = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[744])))
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(rK)+72))
	if jK == 0 {
		goto eu
	}
	rL = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, l0, jJ)
	a = m.M
	ag = rL
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	rN = m.G5
	dL = 0
	jL = 2042
	if ag == dL {
		ex = F
		ey = jL
		ez = rN
		goto J
	}
	rO = m.G31
	if ag == rO {
		goto bv
	}
	rP = m.G30
	if ag == rP {
		goto bv
	}
	rQ = m.G5
	if ag != rQ {
		goto ew
	}
bv:
	rR = m.G31
	cp = ag
	jO = base.B2i32(ag != rR)
ex:
	jP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jP {
		goto bw
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jQ
	if jQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if jO != 0 {
		bo = F
		goto bx
	}
	rU = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[744])))
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(rV)+72))
	if jS == 0 {
		goto ey
	}
	rW = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	cq = rW
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	rY = m.G5
	jT = 2043
	if cq == 0 {
		ex = F
		ey = jT
		ez = rY
		goto J
	}
	rZ = m.G5
	bn = 0
	ah = Fn9272(m, cq, bn, bn)
	a = m.M
	if ah == bn {
		dT = F
		dU = bn
		dV = jT
		dW = rZ
		goto Y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jU = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jU {
		goto by
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jV
	if jV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
by:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jW
	if F == jW {
		goto Z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jX {
		goto Z
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jY
	if jY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	r0 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[759])))
	r1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if j0 == 0 {
		goto eA
	}
	r2 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, ah, jZ)
	a = m.M
	aD = r2
eB:
	r4 = m.G5
	j1 = 2044
	if aD != 0 {
		goto eC
	}
	j2 = 0
	bw = j2
	bx = bn
	by = j1
	bz = j2
	bA = r4
	goto h
bz:
	sP = m.G5
	kS = 2056
	if aF == 0 {
		ex = bo
		ey = kS
		ez = sP
		goto J
	}
	dX = m.Env.PyObject_Size(m, aF)
	a = m.M
	sQ = m.G5
	if dX == -1 {
		bB = bo
		bC = aF
		bD = kS
		bE = dL
		bF = sQ
		goto g
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kT {
		goto bA
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kU
	if kU != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bA:
	if 1 <= dX {
		goto eD
	}
	kV = 0
	mu = bo
	mv = kV
	mw = kV
eE:
	tY = m.G5
	mx = *(*int32)(unsafe.Add(a, uint32(tY)))
	if 1073741823 < mx {
		goto eF
	}
	tZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(tZ))) = mx + 1
eF:
	Fn8899(m, mu)
	a = m.M
	my = m.G5
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < mz {
		cE = my
		goto eG
	}
	mA = m.G5
	*(*int32)(unsafe.Add(a, uint32(mA))) = mz + 1
	cE = mA
eG:
	ni = cE
	bR = cE
	bS = c
	bT = mv
	bU = mw
	bV = X
	bW = u
	bX = cE
	bY = h
	bZ = z
	goto co
eH:
	sO = m.Env.PyObject_GetAttr(m, l0, j7)
	a = m.M
	aF = sO
	goto bz
eu:
	rM = m.Env.PyObject_GetAttr(m, l0, jJ)
	a = m.M
	ag = rM
	goto ev
eI:
	sG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	sH = m.G20
	if sG != sH {
		goto eJ
	}
	kI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if kI <= cu {
		goto bB
	}
	if cu <= kI>>1 {
		goto bB
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = kJ + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cu + 1
	sI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(sI+cu<<2))) = v
p:
	kQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kQ {
		F = v
		goto X
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kR
	if kR != 0 {
		F = v
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	F = v
	goto X
Y:
	bB = dT
	bC = dU
	bD = dV
	bE = 0
	bF = dW
	goto g
ew:
	jM = 0
	jN = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	rS = m.G5
	if jN < jM {
		dT = F
		dU = jM
		dV = jL
		dW = rS
		goto Y
	}
	rT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cp = rT
	jO = base.B2i32(jN == 0)
	goto ex
eL:
	kk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kk {
		goto bC
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kl
	if kl != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	sl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[744])))
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(sm)+72))
	if kn == 0 {
		goto eM
	}
	sn = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, l0, km)
	a = m.M
	aY = sn
eN:
	sp = m.G5
	if aY != 0 {
		goto eO
	}
	ko = 0
	bw = ko
	bx = ko
	by = dO
	bz = Y
	bA = sp
	goto h
bD:
	bw = kg
	bx = kh
	by = ki
	bz = 0
	bA = kj
	goto h
eP:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j9
	ka = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[745])))
	dN = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[755])))
	sa = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, r9, dN, sa)
	a = m.M
	if bp == j9 {
		goto eQ
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kb {
		ai = bp
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = kb + 1
	ai = bp
bE:
	sg = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[758])))
	sh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if kf == 0 {
		goto eR
	}
	si = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, ai, ke)
	a = m.M
	Y = si
eS:
	sk = m.G5
	dO = 2046
	if Y != 0 {
		goto eL
	}
	kg = ai
	kh = 0
	ki = dO
	kj = sk
	goto bD
bx:
	r6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[749])))
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if j8 == 0 {
		goto eH
	}
	r8 = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, l0, j7)
	a = m.M
	aF = r8
	goto bz
ey:
	rX = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	cq = rX
	goto ez
eA:
	r3 = m.Env.PyObject_GetAttr(m, ah, jZ)
	a = m.M
	aD = r3
	goto eB
eC:
	j3 = 0
	j4 = Fn9381(m, aD, X)
	a = m.M
	r5 = m.G5
	if !(j3 <= j4) {
		kg = j3
		kh = aD
		ki = j1
		kj = r5
		goto bD
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j5 {
		goto bF
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j6
	if j6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bF:
	if j4 == 0 {
		goto eP
	}
	bo = ah
	goto bx
eQ:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto eT
	}
	sb = m.G11
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = m.G5
	se = m.Env.PyErr_GivenExceptionMatches(m, kc, sc)
	a = m.M
	if se == 0 {
		mR = sd
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	sf = m.G5
	kd = Fn8967(m, dN)
	a = m.M
	if kd == 0 {
		mR = sf
		goto aw
	}
	ai = kd
	goto bE
eR:
	sj = m.Env.PyObject_GetAttr(m, ai, ke)
	a = m.M
	Y = sj
	goto eS
eM:
	so = m.Env.PyObject_GetAttr(m, l0, km)
	a = m.M
	aY = so
	goto eN
eO:
	sq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	sr = m.G43
	if sq == sr {
		goto eU
	}
	cr = -2147483647
	aE = Y
	cs = jI
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	ss = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = ss
	kt = 0
	v = Fn8957(m, aE, cs, cr, kt)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ct == kt {
		goto ab
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ku {
		goto ab
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kv
	if kv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	kw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kw {
		goto bG
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kx
	if kx != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bG:
	ky = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ky {
		goto bH
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kz
	if kz != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bH:
	st = m.G5
	if v != 0 {
		goto eV
	}
	dR = 0
	bw = dR
	bx = dR
	by = dO
	bz = dR
	bA = st
	goto h
eU:
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dP
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kp {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kp + 1
eW:
	kq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kq {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kq + 1
eX:
	dQ = 2
	kr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kr {
		cr = dQ
		aE = bq
		cs = b
		goto aa
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ks
	if ks != 0 {
		cr = dQ
		aE = bq
		cs = b
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	cr = dQ
	aE = bq
	cs = b
	goto aa
eV:
	kA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kA {
		goto bI
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kB
	if kB != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bI:
	su = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[744])))
	sv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(sv)+76))
	if kD == 0 {
		goto eY
	}
	sw = m.G30
	sx = m.T0[kD].(func(*base.Module, int32, int32, int32) int32)(m, v, kC, sw)
	a = m.M
	kE = sx
eZ:
	dS = 0
	sA = m.G5
	if dS <= kE {
		goto e0
	}
	bB = v
	bC = dS
	bD = 2047
	bE = 0
	bF = sA
	goto g
eY:
	sy = m.G30
	sz = m.Env.PyObject_SetAttr(m, v, kC, sy)
	a = m.M
	kE = sz
	goto eZ
e0:
	sB = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[749])))
	sC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(sC)+72))
	if kG == 0 {
		goto e1
	}
	sD = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, l0, kF)
	a = m.M
	D = sD
e2:
	sF = m.G5
	kH = 2048
	if D != 0 {
		goto eI
	}
	dT = v
	dU = dS
	dV = kH
	dW = sF
	goto Y
e1:
	sE = m.Env.PyObject_GetAttr(m, l0, kF)
	a = m.M
	D = sE
	goto e2
e3:
	kO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kO {
		goto p
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kP
	if kP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto p
bJ:
	bB = v
	bC = D
	bD = kH
	bE = kM
	bF = kN
	goto g
eJ:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[764])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	kL = 0
	cv = m.Env.PyObject_VectorcallMethod(m, sM, b, int32(-2147483646), kL)
	a = m.M
	sN = m.G5
	if cv != 0 {
		goto e3
	}
	kM = kL
	kN = sN
	goto bJ
bB:
	kK = 0
	sJ = m.Env.PyList_Append(m, D, v)
	a = m.M
	sK = m.G5
	if sJ < kK {
		kM = kK
		kN = sK
		goto bJ
	}
	goto p
bK:
	cI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8899(m, t0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	Fn8899(m, aj)
	a = m.M
	Fn8899(m, mE)
	a = m.M
	Fn8899(m, mG)
	a = m.M
	Fn8899(m, mD)
	a = m.M
	Fn9316(m, cI, b+28, b+24, b+20)
	a = m.M
	Fn8948(m, cI, b+40, b+36, b+32)
	a = m.M
	t1 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[765])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(t2)+76))
	if mK == aj {
		goto e4
	}
	t3 = m.G5
	t4 = m.T0[mK].(func(*base.Module, int32, int32, int32) int32)(m, l0, mJ, t3)
	a = m.M
	mL = t4
e5:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn8949(m, cI, t7, t8, t9)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if -1 < mL {
		goto e6
	}
	Fn8899(m, mM)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8899(m, ua)
	a = m.M
	ub = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8899(m, ub)
	a = m.M
	mN = 2071
e7:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	ue = m.G5
	eh = a3
	ei = d
	ej = mN
	ek = b + 20
	el = mH
	em = mI
	en = X
	eo = u
	ep = ue
	eq = h
	er = z
	goto L
bL:
	eg = 0
	mD = eg
	mE = eg
	mF = mC
	mG = eg
	mH = w
	mI = A
	goto bK
ac:
	mD = eb
	mE = ec
	mF = ed
	mG = ee
	mH = ef
	mI = br
	goto bK
q:
	eb = cF
	ec = 0
	ed = cG
	ee = cH
	ef = aG
	goto ac
bM:
	cF = mB
	cG = 2068
	cH = 0
	goto q
eD:
	kW = 0
	aZ = bo
	w = kW
	A = kW
	kX = dX
e8:
	sR = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[749])))
	sS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if kZ == 0 {
		goto e9
	}
	sT = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, l0, kY)
	a = m.M
	Q = sT
fa:
	sV = m.G5
	cw = 0
	if Q == cw {
		mP = sV
		goto ax
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k0 + 1
fb:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k1
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[766])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	d = m.Env.PyObject_VectorcallMethod(m, sX, b, int32(-2147483647), k1)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k2 {
		goto ad
	}
	dY = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dY
	if dY != 0 {
		k4 = dY
		goto fc
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k3 {
		goto ad
	}
	k4 = k3
fc:
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k5
	if k5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	sY = m.G5
	if d == 0 {
		mP = sY
		goto ax
	}
	if aZ == 0 {
		goto ae
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k6 {
		goto ae
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k7
	if k7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ae:
	sZ = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[754])))
	s0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(s0)+72))
	if k9 == 0 {
		goto fd
	}
	s1 = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, d, k8)
	a = m.M
	R = s1
fe:
	s3 = m.G5
	la = 2059
	if R == 0 {
		et = cw
		eu = la
		ev = s3
		goto K
	}
	s4 = m.G31
	if R == s4 {
		goto bN
	}
	s5 = m.G30
	if R == s5 {
		goto bN
	}
	s6 = m.G5
	if R != s6 {
		goto ff
	}
bN:
	s7 = m.G31
	ld = base.B2i32(R == s7)
fg:
	le = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < le {
		goto bO
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lf
	if lf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bO:
	if ld != 0 {
		a1 = w
		a2 = A
		goto j
	}
	s9 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[767])))
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if lh == 0 {
		goto fh
	}
	tb = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, l0, lg)
	a = m.M
	S = tb
fi:
	td = m.G5
	li = 2061
	if S == 0 {
		et = cw
		eu = li
		ev = td
		goto K
	}
	te = m.G31
	if S == te {
		goto bP
	}
	tf = m.G30
	if S == tf {
		goto bP
	}
	tg = m.G5
	if S != tg {
		goto fj
	}
bP:
	th = m.G31
	ll = base.B2i32(S == th)
fk:
	lm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lm {
		goto bQ
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ln
	if ln != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bQ:
	if ll == 0 {
		goto fl
	}
	tj = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[765])))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(tk)+76))
	if lp == 0 {
		goto fm
	}
	tl = m.T0[lp].(func(*base.Module, int32, int32, int32) int32)(m, l0, lo, d)
	a = m.M
	lq = tl
fn:
	if 0 <= lq {
		goto fo
	}
	mC = 2063
	goto bL
fp:
	mu = d
	mv = a1
	mw = a2
	goto eE
e9:
	sU = m.Env.PyObject_GetAttr(m, l0, kY)
	a = m.M
	Q = sU
	goto fa
fd:
	s2 = m.Env.PyObject_GetAttr(m, d, k8)
	a = m.M
	R = s2
	goto fe
ff:
	lb = 0
	lc = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	s8 = m.G5
	if lb <= lc {
		ld = lc
		goto fg
	}
	e = 0
	i = d
	f = R
	j = la
	k = c
	g = lb
	l = w
	n = A
	o = X
	p = u
	q = s8
	r = h
	s = z
	goto a
j:
	mt = kX + -1
	if mt != 0 {
		aZ = d
		w = a1
		A = a2
		kX = mt
		goto e8
	}
	goto fp
fh:
	tc = m.Env.PyObject_GetAttr(m, l0, lg)
	a = m.M
	S = tc
	goto fi
fj:
	lj = 0
	lk = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	ti = m.G5
	if lj <= lk {
		ll = lk
		goto fk
	}
	e = 0
	i = d
	f = S
	j = li
	k = c
	g = lj
	l = w
	n = A
	o = X
	p = u
	q = ti
	r = h
	s = z
	goto a
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	mp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mp {
		mq = d
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mp + 1
	tT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mq = tT
fq:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(b))) = mq
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[768])))
	cD = m.Env.PyObject_VectorcallMethod(m, tV, b, int32(-2147483647), cC)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8899(m, tW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cC
	tX = m.G5
	if cD != 0 {
		goto fr
	}
	et = cC
	eu = 2073
	ev = tX
	goto K
fm:
	tm = m.Env.PyObject_SetAttr(m, l0, lo, d)
	a = m.M
	lq = tm
	goto fn
fo:
	lr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lr {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lr + 1
fs:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ls
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	br = m.Env.PyObject_VectorcallMethod(m, to, b, int32(-2147483647), ls)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lt {
		goto bR
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lu
	if lu != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bR:
	if br == 0 {
		mC = 2064
		goto bL
	}
	if A == 0 {
		goto af
	}
	lv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lv {
		goto af
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lw
	if lw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	lx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lx {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lx + 1
ft:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ly
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[768])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	cx = m.Env.PyObject_VectorcallMethod(m, tq, b, int32(-2147483647), ly)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lz {
		goto bS
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lA
	if lA != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bS:
	if cx != 0 {
		goto fu
	}
	dZ = 0
	d0 = 2065
bT:
	lI = 0
	eb = dZ
	ec = lI
	ed = d0
	ee = lI
	ef = w
	goto ac
fv:
	lJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lJ {
		goto bU
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lK
	if lK != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bU:
	if w == 0 {
		goto ag
	}
	lL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lL {
		goto ag
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lM
	if lM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	tt = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[769])))
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if lO == 0 {
		goto fw
	}
	tv = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, l0, lN)
	a = m.M
	aH = tv
fx:
	lP = 2067
	if aH == 0 {
		l8 = lP
		goto bV
	}
	lQ = 0
	lR = Fn9381(m, aG, aH)
	a = m.M
	if lQ <= lR {
		goto fy
	}
	eb = lQ
	ec = aH
	ed = lP
	ee = 0
	ef = aG
	goto ac
fu:
	lB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lB {
		goto bW
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lC
	if lC != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bW:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lD {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lD + 1
fz:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lE
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	a0 = m.Env.PyObject_VectorcallMethod(m, ts, b, int32(-2147483647), lE)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lF {
		goto bX
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lG
	if lG != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bX:
	lH = 2066
	if a0 == 0 {
		dZ = 0
		d0 = lH
		goto bT
	}
	aG = Fn9378(m, a0, br)
	a = m.M
	if aG != 0 {
		goto fv
	}
	dZ = a0
	d0 = lH
	goto bT
fw:
	tw = m.Env.PyObject_GetAttr(m, l0, lN)
	a = m.M
	aH = tw
	goto fx
r:
	tM = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[765])))
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(tN)+76))
	if ml == 0 {
		goto fA
	}
	tO = m.G5
	tP = m.T0[ml].(func(*base.Module, int32, int32, int32) int32)(m, l0, mk, tO)
	a = m.M
	mm = tP
fB:
	mn = 0
	tS = m.G5
	if mm < mn {
		goto fC
	}
	a1 = aG
	a2 = br
	goto j
fD:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tH = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	tI = m.G43
	if tH == tI {
		goto fE
	}
	cz = -2147483645
	bv = 0
	cA = b | jH
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[770])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	tL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cB = Fn8957(m, tL, cA, cz, 0)
	a = m.M
	Fn8899(m, bv)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < me {
		goto bY
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mf
	if mf != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bY:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mg = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mg {
		goto bZ
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mh
	if mh != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bZ:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ea
	if cB == ea {
		mB = ea
		goto bM
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mi {
		goto r
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mj
	if mj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto r
bV:
	l9 = 0
	cF = l9
	cG = l8
	cH = l9
	goto q
fy:
	lS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lS {
		goto b0
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lT
	if lT != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b0:
	if lR == 0 {
		goto r
	}
	cy = 0
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[771])))
	ar = Fn8951(m, ty)
	a = m.M
	if ar == cy {
		mB = cy
		goto bM
	}
	tz = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[772])))
	tA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if lV == 0 {
		goto fF
	}
	tB = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, ar, lU)
	a = m.M
	d1 = tB
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d1
	if d1 != 0 {
		goto fH
	}
	cF = cy
	cG = 2068
	cH = ar
	goto q
fF:
	tC = m.Env.PyObject_GetAttr(m, ar, lU)
	a = m.M
	d1 = tC
	goto fG
fH:
	lW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lW {
		goto b1
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lX
	if lX != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
b1:
	lY = 2069
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[385])))
	as = Fn8951(m, tE)
	a = m.M
	if as == 0 {
		cF = cy
		cG = lY
		cH = 0
		goto q
	}
	tF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	tG = m.G43
	if tF == tG {
		goto fI
	}
	l4 = -2147483647
	bs = as
	d4 = 0
	l5 = jI
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d4
	bt = Fn8957(m, bs, l5, l4, 0)
	a = m.M
	Fn8899(m, d4)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < l6 {
		goto b2
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = l7
	if l7 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
b2:
	if bt != 0 {
		goto fD
	}
	l8 = lY
	goto bV
fI:
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < lZ {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = lZ + 1
fK:
	l1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < l1 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = l1 + 1
fL:
	l2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < l2 {
		goto b3
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = l3
	if l3 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b3:
	l4 = 2
	bs = d2
	d4 = d3
	l5 = b
	goto fJ
fE:
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ma {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ma + 1
fM:
	mb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mb {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = mb + 1
fN:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d6
	d8 = 4
	mc = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < mc {
		cz = d8
		bv = bu
		cA = b
		goto ah
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = md
	if md != 0 {
		cz = d8
		bv = bu
		cA = b
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	cz = d8
	bv = bu
	cA = b
	goto ah
fA:
	tQ = m.G5
	tR = m.Env.PyObject_SetAttr(m, l0, mk, tQ)
	a = m.M
	mm = tR
	goto fB
fC:
	mo = 0
	e = mo
	i = d
	f = mn
	j = 2071
	k = c
	g = mo
	l = aG
	n = br
	o = X
	p = u
	q = tS
	r = h
	s = z
	goto a
fr:
	mr = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mr {
		a1 = w
		a2 = A
		goto j
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ms
	if ms != 0 {
		a1 = w
		a2 = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	a1 = w
	a2 = A
	goto j
e4:
	t5 = m.G5
	t6 = m.Env.PyObject_SetAttr(m, l0, mJ, t5)
	a = m.M
	mL = t6
	goto e5
e6:
	uc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ud = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8992(m, cI, mM, uc, ud)
	a = m.M
	mN = mF
	goto e7
}
