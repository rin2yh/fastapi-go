//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p25"
	"unsafe"
)

func Fn3942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3834(m, bX)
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
	Fn3951(m)
	a = m.M
	Fn3821(m, nU+23602, bW, nU+1858)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = l6 + 21179
	rB = m.G27
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, l6+11197, d)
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
	Fn3852(m, rn, ro, rp, rq)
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
	Fn3821(m, k2+23576, bM, k2+1858)
	a = m.M
	Fn3949(m, ao, l+168, l+164, l+160)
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
	k9 = Fn3948(m, ad, bN, l+172)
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
	kN = Fn3948(m, l0, bG, b+172)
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
	Fn3852(m, qL, qM, qN, qO)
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
	Fn3821(m, j0+23576, u, j0+1858)
	a = m.M
	Fn3949(m, l1, b+160, b+164, b+168)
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
	j7 = Fn3948(m, l0, bF, b+172)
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
	jF = Fn3948(m, l0, ce, b+172)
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
	ju = Fn3948(m, l0, cd, b+172)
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
	Fn3844(m, l0+16)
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
	bo = Fn3851(m, bn, de, df, eI)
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
	bZ = Fn3851(m, cB, hf, hg, ez)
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
	hm = Fn3948(m, l0, bZ, b+172)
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
	Fn3844(m, l0+16)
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
	gS = Fn3948(m, l0, cz, b+172)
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
	ew = Fn3815(m, oE)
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
	m.Env.PyErr_SetString(m, n2, n0+79133)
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
	d7 = Fn3818(m, cs+724372, oc, c, od, oe, of)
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
	cu = Fn3851(m, on, b+100, -2147483647, d8)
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
	Fn3857(m, cu, cv, cv)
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
	ea = Fn3824(m, d9)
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
	eE = Fn3824(m, eD)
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
	b3 = Fn3851(m, cE, h6, h7, eK)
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
	id = Fn3948(m, l0, b3, b+172)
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
	Fn3802(m, av)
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
	jg = Fn3948(m, l0, b4, b+172)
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
	qx = m.Env.Py_EnterRecursiveCall(m, qw+19531)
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
	m.Env.PyErr_SetString(m, qB, qz+56327)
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
	qT = m.Env.Py_EnterRecursiveCall(m, qS+19531)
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
	m.Env.PyErr_SetString(m, qX, qV+56327)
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
	q9 = m.Env.Py_EnterRecursiveCall(m, q8+19531)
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
	m.Env.PyErr_SetString(m, rd, rb+56327)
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
	rv = m.Env.Py_EnterRecursiveCall(m, ru+19531)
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
	m.Env.PyErr_SetString(m, rz, rx+56327)
	a = m.M
bH:
	bO = 0
	goto ay
cg:
	lW = Fn3948(m, S, bO, T+172)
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
	rH = m.Env.PyErr_Format(m, rG, rE+124907, d+64)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = mi + 23807
	rQ = m.G27
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_Format(m, rR, mi+11197, d+32)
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
	l9 = 30796
ei:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l8 + l9
	rI = m.G25
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, l8+60307, d+80)
	a = m.M
	f = v
	g = F
	e = d
	h = fh
	i = l7
	j = 0
	goto a
eh:
	l9 = 125401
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = m3 + 23807
	sv = m.G27
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, m3+11197, d+16)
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
	aQ = Fn3815(m, r3)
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
	aA = Fn3815(m, r5)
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
	mp = Fn3950(m, r1)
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
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = mt + 23807
		r6 = m.G27
		r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
		r8 = m.Env.PyErr_Format(m, r7, mt+11197, d+48)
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
	cY = Fn3851(m, cX, mA, mB, 0)
	a = m.M
	Fn3802(m, fp)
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
	cn = Fn3851(m, cZ, mK, mL, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = cn
	Fn3802(m, fq)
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
	Fn3857(m, cn, fs, fs)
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
	mY = Fn3824(m, ft)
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
	m2 = Fn3824(m, fu)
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
	sF = Fn3851(m, c2, nb, nc, nd)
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
	sM = Fn3851(m, c3, np, nr, ns)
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
func Fn9654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, l4, b, c, l5, l6, eW, dl, l7, l8, l9, bK, ac, ad, ma, mb int32
	var eX, bL, eY, mc, eZ, md, me, mf, dm, bM, e0, e1, s, e2, mg, mh int32
	var e3, e4, bN, e5, mi, dn, be, e6, mj, do, bO, e7, mk, dp, bP, e8 int32
	var ml, e9, bQ, fa, fb, bf, mm, mn, mo, mp, dq, fc, fd, fe, mq, mr int32
	var ms, bR, ff, bg, fg, bS, fh, bT, fi, bU, fj, q, bh, mt, mu, aG int32
	var aH, dr, mv, ds, dt, mw, bi, mx, bV, my, du, mz, mA, fk, fl, bj int32
	var bk, bl, bm, bn, fm, mB, fn, mC, mD, fo, dv, ae, mE, fp, dw, fq int32
	var dx, fr, mF, mG, fs, ft, dy, af, mH, fu, dz, fv, dA, fw, mI, d int32
	var e, f, fx, mJ, dB, mK, bo, fy, fz, mL, mM, mN, mO, mP, fA, mQ int32
	var mR, fB, mS, fC, fD, mT, fE, J, mU, fF, mV, fG, mW, mX, A, mY int32
	var fH, fI, fJ, fK, mZ, m0, bW, dC, fL, fM, fN, fO, fP, fQ, fR, ag int32
	var m1, m2, m3, m4, ah, fS, dD, fT, fU, fV, fW, dE, fX, fY, fZ, f0 int32
	var m5, f1, dF, f2, f3, ai, f4, m6, m7, m8, bX, bp, f5, f6, m9, f7 int32
	var f8, aI, na, f9, nb, nc, ga, gb, gc, dG, nd, gd, ne, nf, ge, dH int32
	var bY, gf, gg, v, bq, br, w, ng, nh, gh, ni, dI, gi, dJ, gj, dK int32
	var gk, bZ, dL, gl, nj, nk, nl, nm, gm, gn, dM, aJ, nn, gp, no, gq int32
	var np, nq, nr, ns, aj, nt, gr, b0, gs, gt, nu, gu, nv, nw, bs, nx int32
	var ny, nz, nA, dN, nB, ak, dO, nC, nD, nE, gv, aK, dP, gw, gx, aL int32
	var nF, nG, aM, gy, gz, nH, b1, gA, gB, nI, aN, p, gC, nJ, nK, gD int32
	var gE, dQ, gF, nL, dR, dS, gG, nM, dT, dU, gH, nN, dV, dW, gI, nO int32
	var gJ, dX, gK, gL, bt, gM, nP, nQ, nR, nS, dY, gN, dZ, gO, nT, nU int32
	var nV, b2, gP, b3, gQ, b4, gR, d0, gS, d1, gT, d2, d3, d4, gU, gV int32
	var nW, bu, r, d5, gW, gX, gY, nX, nY, aO, P, gZ, nZ, g0, Q, n0 int32
	var al, n1, g1, n2, g2, n3, n4, g3, g4, b5, b6, b7, b8, g5, g6, d6 int32
	var g7, g8, d7, g9, ha, d8, n5, hb, hc, b9, n6, hd, he, hf, R, n7 int32
	var n8, n9, hg, oa, d9, S, ob, hh, bv, hi, ca, hj, oc, am, aP, aQ int32
	var an, hk, od, oe, of, aR, hl, hm, hn, og, ho, hp, hq, hr, ea, oh int32
	var hs, oi, ht, T, U, ao, V, oj, hu, ok, ol, om, on, oo, eb, op int32
	var hv, ec, hw, oq, hx, ed, hy, or, os, ee, ot, aS, hz, ou, bw, ov int32
	var cb, ow, ox, oy, hA, B, aT, oz, oA, hB, oB, oC, ef, hC, oD, W int32
	var eg, oE, hD, hE, oF, oG, ap, hF, hG, C, hH, hI, hJ, oH, hK, oI int32
	var oJ, oK, oL, hL, oM, oN, hM, oO, oP, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, cc, hX, hY, oQ, hZ, eh, oR, h0, oS, oT, aU, h1, cd int32
	var oU, oV, oW, oX, ce, ei, oY, oZ, h2, h3, o0, o1, ej, h4, h5, ek int32
	var h6, h7, cf, bx, h8, cg, h9, o2, o3, el, ia, ib, ic, ch, id, ie int32
	var ig, ih, ii, ci, ij, ik, il, cj, o4, im, ck, cl, in, io, ip, iq int32
	var ir, is, em, en, cm, cn, it, co, cp, cq, cr, aV, aW, eo, iu, iv int32
	var aq, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, cs, iw, pf, pg, ep int32
	var ix, ph, aX, iy, iz, iA, iB, iC, pi, pj, pk, pl, eq, iD, iE, ct int32
	var ar, as, er, iF, pm, iG, iH, cu, iI, iJ, iK, iL, iM, iN, iO, cv int32
	var pn, cw, cx, iP, iQ, iR, iS, iT, iU, po, pp, iV, pq, es, pr, iW int32
	var iX, ps, iY, pt, et, pu, iZ, i0, by, bz, aY, aZ, i1, i2, pv, pw int32
	var px, py, pz, pA, eu, cy, cz, cA, pB, i3, i4, pC, pD, at, au, av int32
	var aw, ax, g, h, i, j, k, l, n, i5, u, ay, D, E, F, x int32
	var G, H, y, cB, i6, i7, i8, i9, ja, cC, jb, jc, jd, je, jf, jg int32
	var jh, cD, ji, jj, jk, cE, jl, jm, jn, jo, pE, az, X, pF, jp, pG int32
	var pH, pI, pJ, pK, ev, jq, ew, jr, pL, js, ex, jt, pM, pN, ey, pO int32
	var a0, ju, cF, jv, jw, cG, bA, jx, cH, jy, pP, pQ, jz, cI, pR, a1 int32
	var pS, cJ, jA, jB, jC, jD, jE, jF, ez, jG, a2, cK, cL, jH, jI, jJ int32
	var K, eA, pT, jK, jL, jM, eB, jN, bB, jO, eC, jP, a3, a4, eD, eE int32
	var jQ, jR, jS, jT, cM, jU, jV, jW, jX, jY, jZ, a5, cN, cO, pU, pV int32
	var cP, j0, j1, j2, j3, j4, j5, a6, pW, t, bC, bD, j6, cQ, j7, j8 int32
	var j9, ka, kb, kc, cR, kd, ke, kf, cS, kg, kh, ki, cT, kj, kk, kl int32
	var cU, km, kn, pX, ko, pY, pZ, eF, aA, p0, kp, eG, kq, eH, kr, p1 int32
	var p2, aB, aC, aD, aE, ks, kt, p3, p4, cV, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, eI, p5, Y, I, p6, kG, p7, p8, p9, qa int32
	var qb, kH, eJ, kI, eK, eL, kJ, kK, eM, kL, qc, bE, kM, qd, eN, kN int32
	var kO, cW, kP, kQ, kR, a7, cX, cY, qe, qf, cZ, kS, kT, kU, kV, kW int32
	var kX, eO, kY, kZ, c0, qg, c1, c2, k0, k1, k2, k3, k4, k5, a8, c3 int32
	var c4, k6, k7, k8, c5, k9, la, lb, c6, lc, ld, le, c7, lf, lg, lh int32
	var L, c8, qh, li, lj, eP, lk, bF, ll, eQ, lm, bG, bH, ln, qi, lo int32
	var qj, eR, qk, lp, lq, ql, lr, qm, eS, qn, ls, lt, lu, c9, lv, lw int32
	var lx, ly, lz, lA, a9, da, db, qo, qp, dc, lB, lC, lD, lE, lF, lG int32
	var dd, Z, aa, ab, bI, bJ, ba, bb, lH, lI, qq, qr, qs, qt, qu, de int32
	var df, lJ, lK, lL, aF, bc, z, bd, N, O, dg, lM, lN, lO, lP, lQ int32
	var lR, dh, lS, lT, di, lU, lV, dj, lW, lX, qv, lY, dk, eT, eU, qw int32
	var lZ, l3 int32
	var eV int64
	_, _, _, _, _, _, _, _, _, _, _ = mp, ms, nR, nV, oL, pz, pS, pV, qf, qp, qu
	o = 0
	l4 = m.G0
	b = l4 - 224
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l5 {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
		lZ = b
		l3 = o
	}
bV:
	m.G0 = lZ + 224
	return l3
aP:
	qw = *(*int32)(unsafe.Add(a, uint32(eU)+220))
	lZ = eU
	l3 = qw
	goto bV
w:
	*(*int32)(unsafe.Add(a, uint32(dk)+56)) = -1
	Fn9221(m, dk)
	a = m.M
	eU = eT
	goto aP
e:
	dg = *(*int32)(unsafe.Add(a, uint32(z)+216))
	if dg == 0 {
		goto x
	}
	lM = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < lM {
		goto x
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lN
	if lN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	lO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lO {
		goto y
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lP
	if lP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lQ {
		goto z
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lR
	if lR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	dh = *(*int32)(unsafe.Add(a, uint32(z)+212))
	if dh == 0 {
		goto A
	}
	lS = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lS {
		goto A
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lT
	if lT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
A:
	di = *(*int32)(unsafe.Add(a, uint32(z)+208))
	if di == 0 {
		goto B
	}
	lU = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lU {
		goto B
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lV
	if lV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
B:
	dj = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if dj == 0 {
		goto C
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lW {
		goto C
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lX
	if lX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
C:
	qv = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if qv == 0 {
		dk = aF
		eT = z
		goto w
	}
	lY = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, lY+59798, bd, lY+967)
	a = m.M
	dk = aF
	eT = z
	goto w
aQ:
	aF = l0
	bc = l1
	z = b
	bd = 1020
	N = 0
	O = lL
	goto e
aR:
	lJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lJ {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = de
		O = df
		goto e
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lK
	if lK != 0 {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = de
		O = df
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aF = l0
	bc = l1
	z = b
	bd = bh
	N = de
	O = df
	goto e
f:
	lH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lH {
		goto aS
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lI
	if lI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	qq = Fn9576(m)
	a = m.M
	if qq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	qr = m.G1
	qs = m.G25
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_Format(m, qt, qr+60307, b+96)
	a = m.M
bW:
	if aH == 0 {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = ba
		O = bb
		goto e
	}
	de = ba
	df = bb
	goto aR
b:
	aF = l0
	bc = Z
	z = b
	bd = aa
	N = ab
	O = 0
	goto e
c:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cB == 0 {
		goto D
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i6 {
		goto D
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i7
	if i7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
D:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i8
	if F == i8 {
		goto E
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto E
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cC == 0 {
		goto F
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jb {
		goto F
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jc
	if jc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
F:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jd
	if D == jd {
		goto G
	}
	je = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < je {
		goto G
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jf
	if jf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	jg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jg {
		goto H
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jh
	if jh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cD == 0 {
		goto I
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ji {
		goto I
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jj
	if jj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
I:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jk
	cE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cE == jk {
		goto J
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jl {
		goto J
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jm
	if jm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
J:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(u)+88))
	pE = m.G67
	if jo == jn {
		t = u
		bC = x
		bD = y
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	X = *(*int32)(unsafe.Add(a, uint32(pE)))
	if az == X {
		goto K
	}
	pF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(pF)+84))
	if jp&67108864 == 0 {
		goto bX
	}
	pG = Fn9211(m, az, X)
	a = m.M
	ey = pG
aT:
	if ey == 0 {
		t = u
		bC = x
		bD = y
		goto k
	}
K:
	pO = m.G1
	Fn9193(m, pO+59764, x, y)
	a = m.M
	Fn9194(m, u, b+212, b+216, b+208)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ju = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ju {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ju + 1
bY:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0
	if cF == 0 {
		goto L
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jv {
		goto L
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jw
	if jw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
L:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jx = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if jx <= cH {
		goto aU
	}
	if cH <= jx>>1 {
		goto aU
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jy {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jy + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = cH + 1
	pP = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(pP+cH<<2))) = cG
b0:
	jz = m.Env.PyThreadState_Get(m)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+212))
	pR = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if pR == a1 {
		goto b1
	}
	pS = m.Env.PyException_SetTraceback(m, a0, a1)
	a = m.M
b1:
	cJ = *(*int32)(unsafe.Add(a, uint32(jz)+88))
	*(*int32)(unsafe.Add(a, uint32(jz)+88)) = a0
	if cJ == 0 {
		goto M
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jA {
		goto M
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jB
	if jB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
M:
	if cI == 0 {
		goto N
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jC {
		goto N
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jD
	if jD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
N:
	if a1 == 0 {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jE {
		goto O
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jF
	if jF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ez
	jG = 1051
b2:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cL == cK {
		goto P
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jH {
		goto P
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jI
	if jI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
P:
	jJ = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	K = *(*int32)(unsafe.Add(a, uint32(jJ)))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eA
	if K == eA {
		goto b3
	}
	pT = m.G5
	if K != pT {
		goto b4
	}
b3:
	jK = 0
	if K == jK {
		goto Q
	}
	jL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jL {
		goto Q
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jM
	if jM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	jP = 0
	a3 = jP
	a4 = jP
	eD = jK
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn9194(m, a2, b+180, b+184, b+188)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jQ {
		goto aV
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jR
	if jR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aV:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = eD
	if cM == jS {
		goto R
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jU {
		goto R
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jV
	if jV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
R:
	if a3 == 0 {
		goto S
	}
	jW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jW {
		goto S
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jX
	if jX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	if a4 == 0 {
		goto T
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jY {
		goto T
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jZ
	if jZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cO == 0 {
		goto aW
	}
	pU = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	if pU == a5 {
		goto aW
	}
	pV = m.Env.PyException_SetTraceback(m, cO, a5)
	a = m.M
aW:
	cP = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	*(*int32)(unsafe.Add(a, uint32(a2)+88)) = cO
	if cP == 0 {
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j0 {
		goto U
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = j1
	if j1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
U:
	if cN == 0 {
		goto V
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j2 {
		goto V
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j3
	if j3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
V:
	if a5 == 0 {
		goto W
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < j4 {
		goto W
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = j5
	if j5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	pW = m.G1
	t = a2
	bC = jG
	bD = pW + 967
k:
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = ay
	if cQ == 0 {
		goto X
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j7 {
		goto X
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j8
	if j8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
X:
	if G == 0 {
		goto Y
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j9 {
		goto Y
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ka
	if ka != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	if H == 0 {
		goto Z
	}
	kb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kb {
		goto Z
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kc
	if kc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR == 0 {
		goto aa
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kd {
		goto aa
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ke
	if ke != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aa:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kf
	cS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cS == kf {
		goto ab
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kg {
		goto ab
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kh
	if kh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
ab:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ki
	cT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cT == ki {
		goto ac
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kj {
		goto ac
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kk
	if kk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
ac:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kl
	cU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cU == kl {
		goto ad
	}
	km = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < km {
		goto ad
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kn
	if kn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	pX = m.G1
	Fn9193(m, pX+59764, bC, bD)
	a = m.M
	Fn9194(m, t, b+208, b+216, b+212)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(c)+60))
	pY = m.G5
	if ko == pY {
		goto g
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(t)+92))
	eF = pZ
b6:
	aA = *(*int32)(unsafe.Add(a, uint32(eF)))
	if aA == 0 {
		goto b7
	}
	p0 = m.G5
	if aA != p0 {
		goto b8
	}
b7:
	kp = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if kp != 0 {
		eF = kp
		goto b6
	}
	eG = 0
	aB = ko
	aC = eG
	aD = eG
	aE = eG
b9:
	ks = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ks {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ks + 1
ca:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kt
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	cV = m.Env.PyObject_VectorcallMethod(m, p4, b+112, int32(-2147483647), kt)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ku {
		goto aX
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kv
	if kv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aX:
	if cV == 0 {
		goto cb
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kw {
		goto aY
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kx
	if kx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aY:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ky
	if aE == ky {
		goto ae
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kz {
		goto ae
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kA
	if kA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ae:
	if aC == 0 {
		goto af
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kB {
		goto af
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kC
	if kC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
af:
	if aD == 0 {
		goto g
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kD {
		goto g
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kE
	if kE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
g:
	kR = m.Env.PyThreadState_Get(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cY == 0 {
		goto aZ
	}
	qe = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if qe == a7 {
		goto aZ
	}
	qf = m.Env.PyException_SetTraceback(m, cY, a7)
	a = m.M
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(kR)+88))
	*(*int32)(unsafe.Add(a, uint32(kR)+88)) = cY
	if cZ == 0 {
		goto ag
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kS {
		goto ag
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kT
	if kT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ag:
	if cX == 0 {
		goto ah
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kU {
		goto ah
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kV
	if kV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ah:
	if a7 == 0 {
		goto ai
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kW {
		goto ai
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kX
	if kX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ai:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eO
	kY = 1061
cc:
	kZ = *(*int32)(unsafe.Add(a, uint32(t)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = qg
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c0 == 0 {
		goto aj
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < k0 {
		goto aj
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = k1
	if k1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aj:
	if c2 == 0 {
		goto ak
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < k2 {
		goto ak
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = k3
	if k3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ak:
	if c1 == 0 {
		goto al
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k4 {
		goto al
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = k5
	if k5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
al:
	a8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c4 == c3 {
		goto am
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < k6 {
		goto am
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = k7
	if k7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
am:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k8
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c5 == k8 {
		goto an
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < k9 {
		goto an
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = la
	if la != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
an:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lb
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c6 == lb {
		goto ao
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lc {
		goto ao
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ld
	if ld != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ao:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = le
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 == le {
		goto ap
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lf {
		goto ap
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lg
	if lg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ap:
	lh = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	L = *(*int32)(unsafe.Add(a, uint32(lh)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(lh))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c8
	if L == c8 {
		goto cd
	}
	qh = m.G5
	if L != qh {
		goto ce
	}
cd:
	if L == 0 {
		goto aq
	}
	li = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < li {
		goto aq
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lj
	if lj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	lm = 0
	bG = lm
	bH = lm
	ln = c8
cf:
	Fn9194(m, a8, b+196, b+200, b+204)
	a = m.M
	qi = m.G5
	lo = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < lo {
		goto cg
	}
	qj = m.G5
	*(*int32)(unsafe.Add(a, uint32(qj))) = lo + 1
cg:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qk = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = qk
	lp = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < lp {
		goto a0
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = lq
	if lq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
a0:
	ql = m.G5
	lr = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < lr {
		goto ch
	}
	qm = m.G5
	*(*int32)(unsafe.Add(a, uint32(qm))) = lr + 1
ch:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qn = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qn
	ls = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ls {
		goto a1
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = lt
	if lt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
a1:
	lu = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	c9 = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = ln
	if c9 == 0 {
		goto ar
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lv {
		goto ar
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = lw
	if lw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ar:
	if bG == 0 {
		goto as
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lx {
		goto as
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ly
	if ly != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
as:
	if bH == 0 {
		goto at
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lz {
		goto at
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lA
	if lA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	da = *(*int32)(unsafe.Add(a, uint32(b)+196))
	db = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if db == 0 {
		goto a2
	}
	qo = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if qo == a9 {
		goto a2
	}
	qp = m.Env.PyException_SetTraceback(m, db, a9)
	a = m.M
a2:
	dc = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	*(*int32)(unsafe.Add(a, uint32(a8)+88)) = db
	if dc == 0 {
		goto au
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lB {
		goto au
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lC
	if lC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
au:
	if da == 0 {
		goto av
	}
	lD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lD {
		goto av
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lE
	if lE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
av:
	if a9 == 0 {
		goto aw
	}
	lF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lF {
		goto aw
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lG
	if lG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aw:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
	Z = a8
	aa = kY
	ab = dd
	goto b
a:
	i5 = 0
	u = g
	ay = h
	D = i5
	E = i5
	F = i
	x = j
	G = k
	H = l
	y = n
	goto c
d:
	g = l1
	h = at
	i = 0
	j = au
	k = av
	l = aw
	n = ax
	goto a
ci:
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i4
	pC = m.G1
	if i4 == 0 {
		goto cj
	}
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pC + 967
	goto c
ck:
	u = l1
	ay = d
	D = P
	E = aY
	F = eu
	x = bu
	G = e
	H = f
	y = pA + 967
	goto c
a3:
	pB = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if i3 <= 1073741823 {
		goto ci
	}
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pB + 967
	goto c
h:
	i1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i1 {
		goto a4
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i2
	if i2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a4:
	pv = Fn9576(m)
	a = m.M
	if pv != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	pw = m.G1
	px = m.G25
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_Format(m, py, pw+60307, b+48)
	a = m.M
cl:
	pA = m.G1
	eu = 0
	if aZ == eu {
		goto ck
	}
	cy = aZ
	cz = aY
	cA = eu
	goto a3
l:
	er = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iF = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < iF {
		iG = er
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = iF + 1
	pm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iG = pm
cm:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iG
	if cu == 0 {
		goto ax
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iI {
		goto ax
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iJ
	if iJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ax:
	if ar == 0 {
		goto ay
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iK {
		goto ay
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iL
	if iL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ay:
	if as == 0 {
		goto az
	}
	iM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iM {
		goto az
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iN
	if iN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(iO)))
	pn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(iO))) = pn
	cw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cv == 0 {
		goto aA
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iP {
		goto aA
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iQ
	if iQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aA:
	if cx == 0 {
		goto aB
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iR {
		goto aB
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iS
	if iS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aB:
	if cw == 0 {
		goto aC
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iT {
		goto aC
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iU
	if iU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aC:
	po = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	pp = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < iV {
		goto cn
	}
	pq = m.G5
	*(*int32)(unsafe.Add(a, uint32(pq))) = iV + 1
cn:
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pr = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = pr
	iW = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < iW {
		goto a5
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = iX
	if iX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
a5:
	ps = m.G5
	iY = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < iY {
		goto co
	}
	pt = m.G5
	*(*int32)(unsafe.Add(a, uint32(pt))) = iY + 1
co:
	et = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pu = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pu
	iZ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iZ {
		goto a6
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = i0
	if i0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = po
	dk = l0
	eT = b
	goto w
aD:
	mU = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[32])))
	mV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if fG == 0 {
		goto cp
	}
	mW = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, J, fF)
	a = m.M
	A = mW
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = A
	mY = m.G1
	fH = 1025
	if A != 0 {
		goto cr
	}
	fI = 0
	u = l1
	ay = d
	D = J
	E = fI
	F = fI
	x = fH
	G = e
	H = f
	y = mY + 967
	goto c
a7:
	at = d
	au = 1025
	av = e
	aw = f
	ax = fE
	goto d
bU:
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = eV
	fB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = eV
	fC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mQ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mS
	mT = m.G1
	if l2 != 0 {
		ct = fD
		ar = fB
		as = fC
		goto l
	}
	at = fD
	au = 1047
	av = fB
	aw = fC
	ax = mT + 967
	goto d
bT:
	l6 = m.G5
	if l2 == l6 {
		goto cs
	}
	eW = 1017
	dl = 0
	if l2 == dl {
		Z = l1
		aa = eW
		ab = dl
		goto b
	}
	l7 = m.G1
	l8 = m.G10
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+79133)
	a = m.M
	Z = l1
	aa = eW
	ab = dl
	goto b
cs:
	bK = 0
	ac = m.Env.PyList_New(m, bK)
	a = m.M
	if ac == 0 {
		Z = l1
		aa = 1019
		ab = bK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ma = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mb = m.G20
	if ma != mb {
		goto ct
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if eX <= bL {
		goto a8
	}
	if bL <= eX>>1 {
		goto a8
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eY {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eY + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bL + 1
	mc = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(mc+bL<<2))) = ac
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mg = m.G21
	if e2 == mg {
		goto cv
	}
	mh = m.G20
	if e2 != mh {
		goto cw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e3 != 5 {
		bf = e3
		goto a9
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e5 {
		dn = e4
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = e5 + 1
	mi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dn = mi
cx:
	be = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		do = dn
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = e6 + 1
	mj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	do = mj
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = be
	bO = *(*int32)(unsafe.Add(a, uint32(do)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e7 {
		dp = do
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = e7 + 1
	mk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dp = mk
cz:
	bP = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e8 {
		e9 = dp
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = e8 + 1
	ml = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e9 = ml
cA:
	bQ = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fa {
		bj = be
		bk = bQ
		bl = bO
		bm = bN
		bn = bP
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fa + 1
	bj = be
	bk = bQ
	bl = bO
	bm = bN
	bn = bP
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fm
	mB = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < fn {
		goto cB
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = fn + 1
cB:
	mD = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dv = fo
cC:
	ae = *(*int32)(unsafe.Add(a, uint32(dv)))
	if ae == 0 {
		goto cD
	}
	mE = m.G5
	if ae != mE {
		goto cE
	}
cD:
	fp = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if fp != 0 {
		dv = fp
		goto cC
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	fs = fo
	ft = dw
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ft
	dy = fs
cG:
	af = *(*int32)(unsafe.Add(a, uint32(dy)))
	if af == 0 {
		goto cH
	}
	mH = m.G5
	if af != mH {
		goto cI
	}
cH:
	fu = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if fu != 0 {
		dy = fu
		goto cG
	}
	dz = 0
	d = dz
	e = dz
	f = dz
cJ:
	fx = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[33])))
	dB = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[32])))
	mK = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, dB, mK)
	a = m.M
	if bo == 0 {
		goto cK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fy {
		J = bo
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fy + 1
	J = bo
	goto aD
ct:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ad
	dm = 0
	bM = m.Env.PyObject_VectorcallMethod(m, mf, b+160, int32(-2147483646), dm)
	a = m.M
	if bM == dm {
		lL = dm
		goto aQ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e0 {
		goto m
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e1
	if e1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto m
a8:
	eZ = 0
	md = m.Env.PyList_Append(m, ad, ac)
	a = m.M
	if eZ <= md {
		goto m
	}
	lL = eZ
	goto aQ
cw:
	q = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = q
	bh = 1021
	if q == 0 {
		Z = l1
		aa = bh
		ab = bK
		goto b
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+112))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aH != 0 {
		goto cL
	}
	dr = 0
	bI = dr
	bJ = mt + 30796
	ba = dr
	bb = dr
	goto f
cM:
	bR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ff {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ff + 1
cN:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bg
	fg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fg {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fg + 1
cO:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fh {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fh + 1
cP:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fi = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fi {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fi + 1
cQ:
	bU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		bj = bg
		bk = bU
		bl = bS
		bm = bR
		bn = bT
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
	bj = bg
	bk = bU
	bl = bS
	bm = bR
	bn = bT
	goto n
a9:
	if bf < 6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	mm = m.G1
	mn = m.G25
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_Format(m, mo, mm+124907, b+64)
	a = m.M
	Z = l1
	aa = 1021
	ab = bK
	goto b
cv:
	fb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fb == 5 {
		goto cM
	}
	bf = fb
	goto a9
cR:
	dq = 0
	fc = 1021
	if bf < dq {
		Z = l1
		aa = fc
		ab = dq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	fd = m.G1
	if bf == 1 {
		goto cS
	}
	fe = 30796
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd + fe
	mq = m.G25
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_Format(m, mr, fd+60307, b+80)
	a = m.M
	Z = l1
	aa = fc
	ab = dq
	goto b
cS:
	fe = 125401
	goto cT
cL:
	mv = m.G1
	ds = 0
	dt = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dt == 0 {
		bI = 1
		bJ = mv + 125401
		ba = 0
		bb = ds
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dt
	mw = m.G1
	bi = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bi == 0 {
		bI = 2
		bJ = mw + 30796
		ba = 0
		bb = ds
		goto f
	}
	mx = m.G1
	bV = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bV == 0 {
		bI = 3
		bJ = mx + 30796
		ba = bi
		bb = ds
		goto f
	}
	my = m.G1
	du = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if du == 0 {
		bI = 4
		bJ = my + 30796
		ba = bi
		bb = bV
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = du
	mz = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	mA = Fn9579(m, mz, 5)
	a = m.M
	if !(0 <= mA) {
		de = bi
		df = bV
		goto aR
	}
	fk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fk {
		goto ba
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fl
	if fl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	bj = dt
	bk = du
	bl = bi
	bm = aH
	bn = bV
	goto n
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ae
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fq + 1
cU:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dx
	fr = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < fr {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = fr + 1
cV:
	mF = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fs = mG
	ft = mF
	goto cF
cI:
	fv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fv {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fv + 1
cW:
	dA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fw {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fw + 1
cX:
	mI = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	d = af
	e = dA
	f = mI
	goto cJ
cK:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto bb
	}
	mL = m.G1
	mM = m.G11
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, fz, mN)
	a = m.M
	if mO != 0 {
		goto cY
	}
	fE = mL + 967
	goto a7
bb:
	mP = m.G1
	fA = Fn9213(m, dB)
	a = m.M
	if fA != 0 {
		J = fA
		goto aD
	}
	fE = mP + 967
	goto a7
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cp:
	mX = m.Env.PyObject_GetAttr(m, J, fF)
	a = m.M
	A = mX
	goto cq
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fJ {
		goto bc
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fK
	if fK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m0 = m.G43
	if mZ == m0 {
		goto cZ
	}
	fP = -2147483648
	fQ = b + 160 | 4
	fR = A
	ag = 0
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m3
	m4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[35])))
	if ah == 0 {
		f0 = ag
		goto c1
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fS + 1
c2:
	dD = m.Env.PyObject_Vectorcall(m, fR, fQ, fP, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dD
	if ag == 0 {
		goto aE
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		goto aE
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fU
	if fU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	fV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fV {
		goto bd
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fW
	if fW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fX {
		goto be
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = fY
	if fY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
be:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fZ
	if dD != 0 {
		goto c3
	}
	f0 = fZ
c1:
	m5 = m.G1
	f1 = 0
	u = l1
	ay = d
	D = f1
	E = f0
	F = f1
	x = fH
	G = e
	H = f
	y = m5 + 967
	goto c
cZ:
	bW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fL {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fL + 1
c4:
	fM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fM {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fM + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
	fN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fN {
		goto bf
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fO
	if fO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	fP = 1
	fQ = b + 160
	fR = bW
	ag = dC
	goto c0
c3:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dD
	f2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < f2 {
		goto bg
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = f3
	if f3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bg:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ai
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f4 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f4 + 1
c6:
	m6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m6
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	bX = 0
	bp = m.Env.PyObject_VectorcallMethod(m, m8, b+160, int32(-2147483646), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bp
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f5 {
		goto bh
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f6
	if f6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	m9 = m.G1
	if bp == 0 {
		g = l1
		h = d
		i = bX
		j = 1026
		k = e
		l = f
		n = m9 + 967
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f7 {
		goto bi
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f8
	if f8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bi:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	na = m.G5
	if aI == na {
		goto o
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	nb = m.G20
	if f9 == nb {
		goto c7
	}
	nc = m.G21
	if f9 != nc {
		goto c8
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aI
	ga = 0
	gb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gb {
		dH = ga
		bY = ga
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gb + 1
	gc = 0
	dH = gc
	bY = gc
bj:
	gf = b + 124
	gg = 0
	v = dH
	bq = gg
	br = gg
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bY != 0 {
		goto c9
	}
	ng = *(*int32)(unsafe.Add(a, uint32(w)+4))
	nh = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ng != nh {
		goto da
	}
	if gh <= v {
		goto p
	}
	ni = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ni+v<<2)))
	gi = *(*int32)(unsafe.Add(a, uint32(dI)))
	if gi < 1073741824 {
		dK = dI
		gk = gi
		goto bk
	}
	bZ = dI
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	aN = v + 1
	p = bZ
db:
	gC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nJ = m.G21
	if gC == nJ {
		goto dc
	}
	nK = m.G20
	if gC != nK {
		goto dd
	}
	gD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gD != 5 {
		bt = gD
		goto bm
	}
	gE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gF {
		dR = gE
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gF + 1
	nL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dR = nL
de:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gG {
		dT = dR
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = gG + 1
	nM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dT = nM
df:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gH {
		dV = dT
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gH + 1
	nN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dV = nN
dg:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gI {
		gJ = dV
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = gI + 1
	nO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gJ = nO
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(gJ)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gK {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gK + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dX
	d2 = dU
	d3 = dQ
	d4 = dS
bn:
	gU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gU {
		goto bo
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gV
	if gV != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	b5 = d2
	b6 = d3
	b7 = d4
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b6
	if b8 == 0 {
		goto aG
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g5 {
		goto aG
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = g6
	if g6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aG:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b7
	g7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < g7 {
		goto bp
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = g8
	if g8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bp:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	g9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g9 {
		goto bq
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = ha
	if ha != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bq:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n5
	hb = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hb {
		goto br
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = hc
	if hc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
br:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n6
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hd
	if b9 == hd {
		goto aH
	}
	he = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < he {
		goto aH
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hf
	if hf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aH:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = R
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hg = Fn9508(m, n8, n9)
	a = m.M
	if R <= hg {
		goto dj
	}
	g = l1
	h = d
	i = R
	j = 1030
	k = e
	l = f
	n = n7 + 967
	goto a
o:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iw {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = iw + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	pf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pg
	ep = 0
	ix = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[37])))
	aX = m.Env.PyObject_VectorcallMethod(m, ph, b+120, int32(-2147483645), ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aX
	Fn9145(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ep
	iy = 1047
	if aX != 0 {
		goto dl
	}
	g = l1
	h = d
	i = ep
	j = iy
	k = e
	l = f
	n = ix + 967
	goto a
c8:
	dG = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dG
	nd = m.G1
	gd = 1028
	if dG == 0 {
		g = l1
		h = d
		i = bX
		j = gd
		k = e
		l = f
		n = nd + 967
		goto a
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	if ge != 0 {
		dH = -1
		bY = ge
		goto bj
	}
	g = l1
	h = d
	i = bX
	j = gd
	k = e
	l = f
	n = ne + 967
	goto a
q:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	Fn9145(m, cp)
	a = m.M
	Fn9145(m, cq)
	a = m.M
	Fn9145(m, co)
	a = m.M
	Fn9563(m, aV, b+144, b+140, b+136)
	a = m.M
	Fn9194(m, aV, b+156, b+152, b+148)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < iu {
		goto bs
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = iv
	if iv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bs:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9195(m, aV, o5, o6, o7)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	pa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn9238(m, aV, o8, o9, pa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn9195(m, aV, pc, pd, pe)
	a = m.M
	g = aV
	h = d
	i = R
	j = cr
	k = e
	l = f
	n = pb + 967
	goto a
r:
	it = 0
	co = it
	cp = it
	cq = cm
	cr = cn
	goto q
bt:
	cm = 0
	cn = bw
	goto r
dm:
	co = em
	cp = B
	cq = 0
	cr = en
	goto q
p:
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto bu
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gn
	if gn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bu:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dM
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nn = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if nn == dM {
		goto dn
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	no = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if gp <= no>>1 {
		goto do
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = gq
	np = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(np+gq<<2)))
	aj = nq
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	nt = m.G1
	gr = 1044
	if aj != 0 {
		goto dq
	}
	g = l1
	h = d
	i = dM
	j = gr
	k = e
	l = f
	n = nt + 967
	goto a
c9:
	dL = m.T0[bY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dL
	if dL != 0 {
		aN = v
		p = dL
		goto db
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto p
	}
	nj = m.G1
	nk = m.G22
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn9243(m, gl, nl)
	a = m.M
	if nm != 0 {
		goto dr
	}
	at = d
	au = 1028
	av = e
	aw = f
	ax = nj + 967
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(dK))) = gk + 1
	bZ = dK
	goto bl
da:
	if gh <= v {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w+v<<2+16)))
	gj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gj {
		bZ = dJ
		goto bl
	}
	dK = dJ
	gk = gj
	goto bk
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dn:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gu
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bs = m.Env.PyObject_Repr(m, nw)
	a = m.M
	if bs != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	nx = m.G1
	g = l1
	h = d
	i = gu
	j = 1046
	k = e
	l = f
	n = nx + 967
	goto a
do:
	nr = m.G1
	ns = Fn9656(m, nr+981816, aJ)
	a = m.M
	aj = ns
	goto dp
dq:
	b0 = 0
	Fn9242(m, aj, b0, b0, b0)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gs {
		goto bv
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gt
	if gt != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	nu = m.G1
	g = l1
	h = d
	i = b0
	j = gr
	k = e
	l = f
	n = nu + 967
	goto a
ds:
	ny = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[38])))
	nz = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	nA = m.G17
	if nz != nA {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bs
	ak = bs
du:
	dO = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	nE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	aK = Fn9547(m, b+120, 3, nE+44, gv<<25>>31+int32(uint32(gv)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aK
	dP = 1046
	if aK != 0 {
		goto dv
	}
	at = d
	au = dP
	av = e
	aw = f
	ax = dO + 967
	goto d
dt:
	dN = Fn9546(m, bs, ny)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dN
	nB = m.G1
	if dN != 0 {
		ak = dN
		goto du
	}
	at = d
	au = 1046
	av = e
	aw = f
	ax = nB + 967
	goto d
dv:
	gw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gw {
		goto bw
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gx
	if gx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bw:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	nF = m.G67
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	aM = Fn9203(m, nG, b+116, -2147483647, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aM
	Fn9145(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aL
	gy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gy {
		goto bx
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gz
	if gz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	nH = m.G1
	if aM == 0 {
		g = l1
		h = d
		i = aL
		j = dP
		k = e
		l = f
		n = nH + 967
		goto a
	}
	b1 = 0
	Fn9242(m, aM, b1, b1, b1)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gA {
		goto by
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gB
	if gB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	nI = m.G1
	g = l1
	h = d
	i = b1
	j = dP
	k = e
	l = f
	n = nI + 967
	goto a
dd:
	nW = m.G1
	bu = 1028
	r = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if r != 0 {
		goto dw
	}
	at = d
	au = bu
	av = e
	aw = f
	ax = nW + 967
	goto d
dx:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gP {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gP + 1
dy:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gQ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gQ + 1
dz:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	gR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gR {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gR + 1
dA:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	gS = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gS {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gS + 1
dB:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d1
	gT = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < gT {
		d2 = b4
		d3 = b2
		d4 = b3
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = gT + 1
	d2 = b4
	d3 = b2
	d4 = b3
	goto bn
bm:
	if bt < 6 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	gM = m.G1
	nP = m.G25
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, gM+124907, b+16)
	a = m.M
	at = d
	au = 1028
	av = e
	aw = f
	ax = gM + 967
	goto d
dc:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gL == 5 {
		goto dx
	}
	bt = gL
	goto bm
dC:
	nS = m.G1
	dY = 0
	gN = 1028
	if !(dY <= bt) {
		g = l1
		h = d
		i = dY
		j = gN
		k = e
		l = f
		n = nS + 967
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	dZ = m.G1
	if bt == 1 {
		goto dD
	}
	gO = 30796
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + gO
	nT = m.G25
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, dZ+60307, b+32)
	a = m.M
	g = l1
	h = d
	i = dY
	j = gN
	k = e
	l = f
	n = dZ + 967
	goto a
dD:
	gO = 125401
	goto dE
dw:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	gW = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gW {
		goto bz
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = gX
	if gX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bz:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gY
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(nY)+112))
	P = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if P == 0 {
		gZ = 0
		by = gZ
		bz = nX + 30796
		aY = gY
		aZ = gZ
		goto h
	}
	nZ = m.G1
	g0 = 0
	Q = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if Q == 0 {
		by = 1
		bz = nZ + 125401
		aY = 0
		aZ = g0
		goto h
	}
	n0 = m.G1
	al = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if al == 0 {
		by = 2
		bz = n0 + 30796
		aY = Q
		aZ = g0
		goto h
	}
	n1 = m.G1
	g1 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if g1 == 0 {
		by = 3
		bz = n1 + 30796
		aY = Q
		aZ = al
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g1
	n2 = m.G1
	g2 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if g2 == 0 {
		by = 4
		bz = n2 + 30796
		aY = Q
		aZ = al
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g2
	n3 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	n4 = Fn9579(m, n3, 5)
	a = m.M
	if n4 < 0 {
		cy = al
		cz = Q
		cA = r
		goto a3
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		b5 = al
		b6 = P
		b7 = Q
		goto aF
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		b5 = al
		b6 = P
		b7 = Q
		goto aF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b5 = al
	b6 = P
	b7 = Q
	goto aF
dj:
	if hg != 0 {
		v = aN
		goto i
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	d9 = oa
dF:
	S = *(*int32)(unsafe.Add(a, uint32(d9)))
	if S == 0 {
		goto dG
	}
	ob = m.G5
	if S != ob {
		goto dH
	}
dG:
	hh = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if hh != 0 {
		d9 = hh
		goto dF
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	am = bv
	aP = bv
	aQ = bv
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	hk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hk {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = hk + 1
dJ:
	od = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = od
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	aR = m.Env.PyObject_VectorcallMethod(m, of, b+120, int32(-2147483646), int32(0))
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hl {
		goto bA
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hm
	if hm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bA:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hn
	og = m.G1
	if aR == hn {
		goto dK
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ho {
		goto bB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hp
	if hp != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn9195(m, l1, aQ, aP, am)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		goto o
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto o
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = S
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hi {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hi + 1
dL:
	ca = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	hj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hj {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = hj + 1
dM:
	oc = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	am = oc
	aP = S
	aQ = ca
	goto dI
dK:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	oh = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oi = m.G67
	ht = 1033
	if hs == 0 {
		Fn9195(m, l1, aQ, aP, am)
		a = m.M
		g = l1
		h = d
		i = R
		j = ht
		k = e
		l = f
		n = oh + 967
		goto a
	}
	if aR != 0 {
		goto dN
	}
	T = 1033
dO:
	if aR != 0 {
		goto dP
	}
	U = og + 967
dQ:
	ao = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	V = *(*int32)(unsafe.Add(a, uint32(oi)))
	if ao == V {
		goto s
	}
	oj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	if hu&67108864 == 0 {
		goto dR
	}
	ok = Fn9211(m, ao, V)
	a = m.M
	ee = ok
bC:
	if ee != 0 {
		goto s
	}
	Fn9195(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = T
	k = e
	l = f
	n = U
	goto a
dN:
	T = br
	goto dO
dP:
	U = bq
	goto dQ
s:
	ot = m.G1
	Fn9193(m, ot+59764, T, U)
	a = m.M
	Fn9194(m, l1, b+216, b+192, b+208)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hz + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	ou = m.G1
	bw = 1038
	ov = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cb = m.Env.PyObject_Repr(m, ov)
	a = m.M
	if cb == 0 {
		goto bt
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[38])))
	ox = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	oy = m.G17
	if ox == oy {
		B = cb
		goto dT
	}
	hA = Fn9546(m, cb, ow)
	a = m.M
	if hA == 0 {
		goto bt
	}
	B = hA
dT:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oz = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	oA = m.G17
	if oz != oA {
		goto dU
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aT)))
	oB = m.G17
	if 1073741823 < hB {
		W = aT
		eg = oB
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hB + 1
	oC = m.G17
	W = aT
	eg = oC
bD:
	oE = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[42])))
	hE = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if hE == 0 {
		goto dV
	}
	oF = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, W, hD)
	a = m.M
	ap = oF
dW:
	if ap == 0 {
		em = W
		en = bw
		goto aI
	}
	hF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hF {
		goto bE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hG
	if hG != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	C = Fn9203(m, ap, b+120|4, -2147483648, 0)
	a = m.M
	if C != 0 {
		goto dX
	}
	co = 0
	cp = B
	cq = ap
	cr = bw
	goto q
dR:
	ol = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+84))
	if -1 < om {
		goto t
	}
	if -1 < hu {
		goto t
	}
	on = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	if on&1073741824 == 0 {
		goto t
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if oo&64 == 0 {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+172))
	if eb == 0 {
		goto dY
	}
	op = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if 1 <= hv {
		goto dZ
	}
	Fn9195(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = ht
	k = e
	l = f
	n = op + 967
	goto a
t:
	os = m.Env.PyErr_GivenExceptionMatches(m, ao, V)
	a = m.M
	ee = os
	goto bC
dY:
	ed = ao
d0:
	if ed == 0 {
		goto d1
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ed)+128))
	if hy == V {
		goto s
	}
	ed = hy
	goto d0
dZ:
	ec = eb + 16
	hw = hv
d2:
	oq = *(*int32)(unsafe.Add(a, uint32(ec)))
	if oq == V {
		goto s
	}
	hx = hw + -1
	if hx != 0 {
		ec = ec + 4
		hw = hx
		goto d2
	}
	Fn9195(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = T
	k = e
	l = f
	n = U
	goto a
d1:
	or = m.G14
	ee = base.B2i32(V == or)
	goto bC
dU:
	ef = m.Env.PyObject_Str(m, aT)
	a = m.M
	if ef == 0 {
		hC = 0
		co = hC
		cp = B
		cq = hC
		cr = bw
		goto q
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	W = ef
	eg = oD
	goto bD
dV:
	oG = m.Env.PyObject_GetAttr(m, W, hD)
	a = m.M
	ap = oG
	goto dW
aI:
	goto dm
dX:
	hH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hH {
		goto bF
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hI
	if hI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bF:
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oH = m.G17
	if hJ != oH {
		hK = m.G1
		oI = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hK + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = oI
		oJ = m.G10
		oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
		oL = m.Env.PyErr_Format(m, oK, hK+30561, b)
		a = m.M
		em = C
		en = bw
		goto aI
	}
	hL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	hM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	oO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	hO = 25
	hP = 31
	hQ = 2
	hR = 7
	hS = Fn9547(m, b+160, 4, oO+oP+44, hN<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hN)>>(uint(hQ)%32))&hR|(hM<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hM)>>(uint(hQ)%32))&hR))
	a = m.M
	if hS == 0 {
		em = C
		en = 1037
		goto aI
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hT {
		goto bG
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hU
	if hU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bG:
	hV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hV {
		goto bH
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hW
	if hW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bH:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hS
	if cc == 0 {
		goto aJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hX {
		goto aJ
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hY
	if hY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aJ:
	oQ = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[45])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oR = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if h0 == 0 {
		goto d3
	}
	oS = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, eh, hZ)
	a = m.M
	aU = oS
d4:
	h1 = 1040
	cd = 0
	if aU == cd {
		cm = cd
		cn = h1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oU
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[46])))
	oX = m.G67
	ce = *(*int32)(unsafe.Add(a, uint32(oX)))
	ei = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if oW != ei {
		goto d5
	}
	h2 = 24
d6:
	h3 = *(*int32)(unsafe.Add(a, uint32(ce+h2)))
	if h3 == 0 {
		goto bI
	}
	o0 = m.T0[h3].(func(*base.Module, int32, int32, int32, int32) int32)(m, ce, gf, -2147483646, 0)
	a = m.M
	ej = o0
d7:
	h4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h4 {
		goto bJ
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = h5
	if h5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bJ:
	if ej == 0 {
		cm = cd
		cn = h1
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ej
	h6 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < h6 {
		goto bK
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = h7
	if h7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bK:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h8 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if h8 <= cg {
		goto bL
	}
	if cg <= h8>>1 {
		goto bL
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h9 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = h9 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cg + 1
	o2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(o2+cg<<2))) = cf
d9:
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ia {
		goto bM
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ib
	if ib != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bM:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ic
	ch = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ch == ic {
		goto aK
	}
	id = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < id {
		goto aK
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ie
	if ie != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ig {
		goto bN
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ih
	if ih != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bN:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ii
	ci = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ci == ii {
		goto aL
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ij {
		goto aL
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ik
	if ik != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aL:
	il = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cj = *(*int32)(unsafe.Add(a, uint32(il)))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(il))) = o4
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = im
	ck = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cj == im {
		goto aM
	}
	in = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < in {
		goto aM
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = io
	if io != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aM:
	if cl == 0 {
		goto aN
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ip {
		goto aN
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iq
	if iq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aN:
	if ck == 0 {
		v = aN
		bq = U
		br = T
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ir {
		v = aN
		bq = U
		br = T
		goto i
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = is
	if is != 0 {
		v = aN
		bq = U
		br = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	v = aN
	bq = U
	br = T
	goto i
d3:
	oT = m.Env.PyObject_GetAttr(m, eh, hZ)
	a = m.M
	aU = oT
	goto d4
bI:
	o1 = m.Env.PyObject_VectorcallDict(m, ce, gf, int32(-2147483646), int32(0))
	a = m.M
	ej = o1
	goto d7
d5:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+85)))
	if oY&8 == 0 {
		goto bI
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ei)+28))
	h2 = oZ
	goto d6
bL:
	o3 = m.Env.PyList_Append(m, bx, cf)
	a = m.M
	if o3 != -1 {
		goto d9
	}
	cm = cd
	cn = 1041
	goto r
dl:
	iz = Fn9534(m, l0, aX, b+220)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iA {
		goto bO
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iB
	if iB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bO:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iC
	pi = m.G1
	if iz == 1 {
		goto ea
	}
	if iz != 0 {
		g = l1
		h = d
		i = iC
		j = iy
		k = e
		l = f
		n = pi + 967
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	iD = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < iD {
		ct = d
		ar = e
		as = f
		goto l
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = iE
	if iE != 0 {
		ct = d
		ar = e
		as = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	ct = d
	ar = e
	as = f
	goto l
ea:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	pl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = pl
	Fn9231(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	eU = b
	goto aP
cj:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	pD = m.G1
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pD + 967
	goto c
bX:
	pH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+84))
	if -1 < pI {
		goto u
	}
	if -1 < jp {
		goto u
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if pJ&1073741824 == 0 {
		goto u
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if pK&64 == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(az)+172))
	if ev == 0 {
		goto eb
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if jq < 1 {
		t = u
		bC = x
		bD = y
		goto k
	}
	ew = ev + 16
	jr = jq
ec:
	pL = *(*int32)(unsafe.Add(a, uint32(ew)))
	if pL == X {
		goto K
	}
	js = jr + -1
	if js == 0 {
		t = u
		bC = x
		bD = y
		goto k
	}
	ew = ew + 4
	jr = js
	goto ec
u:
	pN = m.Env.PyErr_GivenExceptionMatches(m, az, X)
	a = m.M
	ey = pN
	goto aT
eb:
	ex = az
ed:
	if ex == 0 {
		goto ee
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if jt != X {
		ex = jt
		goto ed
	}
	goto K
ee:
	pM = m.G14
	ey = base.B2i32(X == pM)
	goto aT
aU:
	pQ = m.Env.PyList_Append(m, bA, cG)
	a = m.M
	if pQ != -1 {
		goto b0
	}
	jG = 1050
	goto b2
b4:
	eB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = jN + 1
ef:
	bB = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bB != 0 {
		goto eg
	}
	eC = 0
bP:
	a3 = eB
	a4 = eC
	eD = K
	goto b5
eg:
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jO {
		eC = bB
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jO + 1
	eC = bB
	goto bP
bQ:
	Fn9195(m, t, aE, aC, aD)
	a = m.M
	kY = 1055
	goto cc
b8:
	kq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kq {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kq + 1
eh:
	eH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kr {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kr + 1
ei:
	p1 = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aB = p2
	aC = aA
	aD = p1
	aE = eH
	goto b9
cb:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kF
	eI = *(*int32)(unsafe.Add(a, uint32(t)+88))
	p5 = m.G67
	if eI == kF {
		goto bQ
	}
	Y = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p5)))
	if Y != I {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	cW = eI
ek:
	kP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kP {
		goto aO
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kQ
	if kQ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aO:
	Fn9195(m, t, aE, aC, aD)
	a = m.M
	goto g
ej:
	p6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(p6)+84))
	if kG&67108864 == 0 {
		goto el
	}
	p7 = Fn9211(m, Y, I)
	a = m.M
	eN = p7
bR:
	if eN == 0 {
		goto bQ
	}
	kN = *(*int32)(unsafe.Add(a, uint32(t)+88))
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = kO
	if kN == kO {
		goto aO
	}
	cW = kN
	goto ek
el:
	p8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+84))
	if -1 < p9 {
		goto v
	}
	if -1 < kG {
		goto v
	}
	qa = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if qa&1073741824 == 0 {
		goto v
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if qb&64 == 0 {
		goto v
	}
	kH = 1
	if Y == I {
		bE = kH
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if eJ == 0 {
		goto em
	}
	kI = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	if 1 <= kI {
		goto en
	}
	kM = 0
eo:
	eN = kM
	goto bR
v:
	qd = m.Env.PyErr_GivenExceptionMatches(m, Y, I)
	a = m.M
	eN = qd
	goto bR
j:
	kM = bE
	goto eo
em:
	eM = Y
ep:
	if eM == 0 {
		goto eq
	}
	kL = *(*int32)(unsafe.Add(a, uint32(eM)+128))
	if kL != I {
		eM = kL
		goto ep
	}
	bE = kH
	goto j
en:
	eK = eJ + 16
	eL = kI + -1
er:
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	kK = base.B2i32(kJ == I)
	if kJ == I {
		bE = kK
		goto j
	}
	if eL != 0 {
		eK = eK + 4
		eL = eL + -1
		goto er
	}
	bE = kK
	goto j
eq:
	qc = m.G14
	bE = base.B2i32(I == qc)
	goto j
ce:
	eP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < lk {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = lk + 1
es:
	bF = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bF != 0 {
		goto et
	}
	eQ = 0
bS:
	bG = eP
	bH = eQ
	ln = L
	goto cf
et:
	ll = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ll {
		eQ = bF
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ll + 1
	eQ = bF
	goto bS
}
func Fn9713(m *base.Module, l0 int32) int32 {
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
	eL = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[47])))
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
	nK = Fn9714(m, b+44)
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
	nM = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[33])))
	cN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[48])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[49])))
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
	n5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[33])))
	cY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[50])))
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
	fm = Fn9716(m, aw, fk)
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
	Fn9193(m, nh+84669, j, nh+967)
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
	hT = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[51])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[52])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[53])))
	h8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < h8 {
		cj = dt
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = h8 + 1
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[53])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[54])))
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
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[55])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[47])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[47])))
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
	am = Fn9519(m, aA, da, da)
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
	ft = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[47])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[56])))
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
	cZ = Fn9213(m, cY)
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
	cO = Fn9213(m, cN)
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
	nY = Fn9505(m, nX)
	a = m.M
	cW = nY
	goto aO
ca:
	nV = m.G35
	if eW != nV {
		goto aj
	}
	nW = Fn9715(m, c, G)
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
	oo = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[33])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[57])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[58])))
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
	on = Fn9243(m, fH, om)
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
	fP = Fn9213(m, c5)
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
	cd = Fn9203(m, ay, cc, cb, fZ)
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
	f7 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[47])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[53])))
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[49])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[47])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[56])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[49])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[59])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[49])))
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
	pB = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[33])))
	de = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[57])))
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
	hs = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[60])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[47])))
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
	df = Fn9213(m, de)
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
	aS = Fn9203(m, bk, hD, hC, hE)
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
	hN = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[47])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[47])))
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
	ik = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[47])))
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
	ao = Fn9519(m, aB, cl, cl)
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
	io = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[61])))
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
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[62])))
	aV = m.Env.PyObject_VectorcallMethod(m, qM, b, int32(-2147483647), aU)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9145(m, qN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	qO = m.G5
	if aV == aU {
		mZ = ap
		m0 = aU
		m1 = qO
		goto as
	}
	it = Fn9625(m, ap, aV)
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
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[63])))
	du = Fn9197(m, qU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = du
	iA = 2027
	dv = 0
	if du == dv {
		cJ = dv
		cK = iA
		goto m
	}
	iB = Fn9716(m, W, du)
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
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[63])))
	dy = Fn9197(m, qW)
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
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[53])))
	iH = Fn9652(m, W, qY)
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
	dz = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[53])))
	iI = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iI {
		cm = dz
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = iI + 1
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[53])))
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
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[64])))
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
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[62])))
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
	ri = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[33])))
	dE = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[65])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[66])))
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
	jb = Fn9213(m, dE)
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
	rw = Fn9203(m, bm, jl, jm, jn)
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
	jt = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[67])))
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
	jw = Fn9716(m, rE, P)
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
	jE = Fn9614(m, u, aq, dK)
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
	jJ = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[47])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[47])))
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
	ah = Fn9519(m, cq, bn, bn)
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
	jZ = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[61])))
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
	Fn9145(m, mu)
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
	km = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[47])))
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
	r9 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[33])))
	dN = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[57])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[60])))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[51])))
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
	j4 = Fn9628(m, aD, X)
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
	kd = Fn9213(m, dN)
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
	v = Fn9203(m, aE, cs, cr, kt)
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
	kC = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[47])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[51])))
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
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[34])))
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
	Fn9145(m, t0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	Fn9145(m, aj)
	a = m.M
	Fn9145(m, mE)
	a = m.M
	Fn9145(m, mG)
	a = m.M
	Fn9145(m, mD)
	a = m.M
	Fn9563(m, cI, b+28, b+24, b+20)
	a = m.M
	Fn9194(m, cI, b+40, b+36, b+32)
	a = m.M
	t1 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[68])))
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
	Fn9195(m, cI, t7, t8, t9)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if -1 < mL {
		goto e6
	}
	Fn9145(m, mM)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9145(m, ua)
	a = m.M
	ub = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9145(m, ub)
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
	kY = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[51])))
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
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[69])))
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
	k8 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[56])))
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
	lg = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[70])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[68])))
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
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[71])))
	cD = m.Env.PyObject_VectorcallMethod(m, tV, b, int32(-2147483647), cC)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9145(m, tW)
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
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[62])))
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
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[71])))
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
	lN = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[72])))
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
	lR = Fn9628(m, aG, aH)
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
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[62])))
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
	aG = Fn9625(m, a0, br)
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
	mk = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[68])))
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
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	tL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cB = Fn9203(m, tL, cA, cz, 0)
	a = m.M
	Fn9145(m, bv)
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
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[74])))
	ar = Fn9197(m, ty)
	a = m.M
	if ar == cy {
		mB = cy
		goto bM
	}
	tz = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[75])))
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
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[76])))
	as = Fn9197(m, tE)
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
	bt = Fn9203(m, bs, l5, l4, 0)
	a = m.M
	Fn9145(m, d4)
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
	Fn9238(m, cI, mM, uc, ud)
	a = m.M
	mN = mF
	goto e7
}
func Fn10152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aW, b, aX, B, C, K, aY, aZ, g, v, a0, a1, a2, w, L int32
	var l, N, a3, D, a4, n, O, x, a5, a6, a7, P, Q, R, a8, a9 int32
	var ba, S, T, h, bb, U, V, W, X, Y, Z, aa, bc, E, bd, o int32
	var ab, ac, be, bf, bg, ad, i, ae, af, ag, ah, bh, F, bi, p, ai int32
	var aj, bj, bk, bl, ak, al, am, an, j, ao, ap, aq, ar, bm, G, bn int32
	var q, as, at, bo, bp, bq, au, d, br, av, bs, aw, bt, bu, f, y int32
	var ax, bv, bw, H, I, ay, az, aA, aB, r, k, aC, aD, bx, z, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, s, t, aP, aQ, aR, aS int32
	var c, aT, e, A, aU, aV, u int32
	var by int64
	_, _ = a2, a7
	J = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aX = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == J {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 78969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, x+124823, b)
	a = m.M
c:
	T = m.G1
	Fn10104(m, T+78950, 41, T+1990)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		u = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		u = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		u = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = e
	goto d
a:
	aT = m.G1
	Fn10104(m, aT+78950, c, aT+1990)
	a = m.M
	e = 0
	goto b
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = m.Env.PySequence_Contains(m, h, bb)
	a = m.M
	if 0 <= U {
		goto A
	}
	s = 43
	t = h
k:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		c = s
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		c = s
		goto a
	}
	aR = s
	aS = t
B:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = aR
	goto a
C:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto l
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, R, a9)
	a = m.M
	if ba != 0 {
		goto D
	}
	c = 43
	goto a
E:
	if g == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
g:
	N = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a3, D, a4)
	a = m.M
	if n == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		h = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	h = n
	goto f
i:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	l = w
	goto g
j:
	aY = m.G1
	aZ = Fn10145(m, l3, l1+l2<<2, b+56, b+52, l2, B, aY+78969)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < 0 {
		goto E
	}
	if l2 != 0 {
		l = g
		goto g
	}
	if g != 0 {
		l = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 78969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125401
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+124823, b+32)
	a = m.M
	goto c
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto j
l:
	S = Fn10110(m, D)
	a = m.M
	if S != 0 {
		h = S
		goto f
	}
	c = 43
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
A:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if U != 1 {
		goto H
	}
	X = m.G31
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto b
	}
	Z = m.G31
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto b
H:
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[78])))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[80])))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bc, E, bd)
	a = m.M
	if o == 0 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		i = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	i = o
n:
	ae = m.Env.PyObject_IsInstance(m, l, i)
	a = m.M
	if ae != -1 {
		goto J
	}
	s = 46
	t = i
	goto k
I:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto o
	}
	be = m.G11
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ac, bf)
	a = m.M
	if bg != 0 {
		goto K
	}
	c = 46
	goto a
o:
	ad = Fn10110(m, E)
	a = m.M
	if ad != 0 {
		i = ad
		goto n
	}
	c = 46
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if ae == 0 {
		goto L
	}
	ah = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[78])))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bh, F, bi)
	a = m.M
	if p == 0 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		j = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
	j = p
q:
	ao = m.Env.PyObject_Size(m, j)
	a = m.M
	if ao != -1 {
		goto N
	}
	s = 50
	t = j
	goto k
L:
	al = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		e = al
		goto b
	}
	an = m.G30
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	e = an
	goto b
M:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto r
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aj, bk)
	a = m.M
	if bl != 0 {
		goto O
	}
	c = 50
	goto a
r:
	ak = Fn10110(m, F)
	a = m.M
	if ak != 0 {
		j = ak
		goto q
	}
	c = 50
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
N:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if 99 < ao {
		goto e
	}
	ar = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[79])))
	bn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bm, G, bn)
	a = m.M
	if q == 0 {
		goto P
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		d = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	d = q
t:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[81])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto Q
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	f = bt
R:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto S
	}
	if 1073741823 < y {
		goto u
	}
	ax = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G43
	if bv == bw {
		goto T
	}
	r = f
	k = 0
	aC = b + 60
	aD = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	z = Fn10102(m, r, aC, aD)
	a = m.M
	if k == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if z != 0 {
		goto V
	}
	c = 51
	goto a
S:
	if y <= 1073741823 {
		goto W
	}
	c = 51
	goto a
e:
	aK = m.G31
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		e = aK
		goto b
	}
	aM = m.G31
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	e = aM
	goto b
P:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bo = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, at, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	c = 51
	goto a
w:
	au = Fn10110(m, G)
	a = m.M
	if au != 0 {
		d = au
		goto t
	}
	c = 51
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
Q:
	bu = m.Env.PyObject_GetAttr(m, d, av)
	a = m.M
	f = bu
	goto R
T:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	r = H
	k = I
	aC = b + 56
	aD = 2
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
W:
	aN = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	aO = 51
	if aN != 0 {
		c = aO
		goto a
	}
	aR = aO
	aS = d
	goto B
}
func Fn13067(m *base.Module) int32 {
	a := m.M
	var H, l4, b, l5, l6, c, b4, l7, l8, e, l9, eq, ma, er, mb, mc int32
	var aC, F, es, et, cU, md, cV, eu, ev, me, mf, mg, mh, mi, mj, mk int32
	var ml, mm, mn, mo, a3, mp, aD, cW, ew, ex, mq, mr, ms, ey, i, ez int32
	var eA, cX, ag, mt, cY, ah, mu, eB, a4, eC, b5, eD, mv, a5, a6, I int32
	var eE, mw, eF, mx, eG, my, mz, ai, eH, eI, eJ, mA, mB, mC, mD, mE int32
	var mF, mG, aM, eK, eL, eM, eN, mH, mI, B, eO, eP, eQ, eR, eS, mJ int32
	var mK, eT, eU, b6, eV, mL, eW, b7, eX, eY, a7, mM, mN, mO, mP, eZ int32
	var e0, mQ, mR, mS, a8, e1, a9, e2, ba, bb, e3, J, e4, e5, cZ, mT int32
	var c0, aN, bc, e6, e7, e8, mU, e9, fa, mV, mW, mX, mY, mZ, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, bd, aj, ak, b8, fk, fl, fm, fn, fo int32
	var fp, fq, fr, aO, fs, ft, fu, b9, fv, fw, ca, fx, fy, cb, fz, fA int32
	var al, c1, fB, aP, fC, aQ, fD, T, x, m0, fE, m1, fF, m2, m3, z int32
	var m4, m5, m6, m7, fG, m8, fH, c2, fI, fJ, c3, fK, m9, fL, c4, fM int32
	var na, be, fN, c5, c6, fO, nb, fP, c7, aR, nc, nd, ne, cc, c8, fQ int32
	var c9, fR, nf, fS, da, fT, ng, fU, bf, db, nh, cd, fV, fW, fX, ni int32
	var nj, ce, fY, fZ, f0, f1, f2, f3, dc, f4, K, f5, nk, f6, nl, f7 int32
	var nm, nn, U, f8, no, f9, np, ga, nq, nr, gb, gc, gd, dd, ns, nt int32
	var bg, ge, gf, de, nu, nv, bh, gg, gh, gi, gj, nw, nx, gk, bi, gl int32
	var gm, gn, gp, gq, gr, cf, gs, gt, gu, gv, gw, cg, gx, gy, gz, ch int32
	var ny, gA, ci, gB, gC, gD, gE, gF, gG, gH, bj, bk, am, bl, bm, cj int32
	var gI, gJ, gK, gL, gM, gN, V, df, nz, gO, gP, gQ, dg, gR, bn, gS int32
	var dh, gT, gU, aS, bo, gV, gW, gX, ck, gY, gZ, g0, g1, g2, g3, aT int32
	var cl, cm, nA, nB, cn, g4, g5, g6, g7, g8, g9, co, di, ha, cp, nC int32
	var cq, hb, hc, hd, he, hf, hg, hh, an, hi, hj, g, h, hk, nD, dj int32
	var nE, bp, hl, hm, nF, nG, nH, hn, dk, ho, aU, bq, hp, hq, nI, nJ int32
	var nK, aV, hr, nL, nM, hs, ht, hu, dl, hv, nN, hw, dm, cr, hx, d int32
	var D, aE, E, ao, nO, nP, hy, nQ, dn, hz, do, hA, dp, hB, cs, dq int32
	var hC, nR, nS, nT, hD, hE, hF, hG, nU, nV, nW, ct, nX, nY, nZ, n0 int32
	var hH, hI, hJ, A, hK, hL, n1, hM, n2, n3, n4, n5, br, dr, hN, hO int32
	var n6, hP, n7, n8, n9, oa, ob, hQ, oc, hR, od, bs, hS, oe, hT, bt int32
	var hU, hV, ds, hW, aW, ap, dt, of, hX, cu, du, og, oh, oi, hY, hZ int32
	var oj, ok, P, cv, h0, h1, h2, ol, h3, h4, aF, om, h5, h6, on, oo int32
	var h7, G, h8, op, h9, ia, aG, ib, ic, id, cw, oq, aH, ie, or, cx int32
	var cy, ig, ih, ii, ij, aX, bu, ik, il, im, bv, in, io, ip, iq, ir int32
	var is, it, cz, iu, iv, os, iw, ot, ix, ou, ov, Q, iy, ow, iz, ox int32
	var iA, oy, oz, aI, iB, iC, oA, oB, dv, dw, iD, iE, dx, dy, iF, iG int32
	var cA, cB, iH, cC, bw, iI, iJ, iK, iL, oC, dz, iM, oD, oE, oF, oG int32
	var iN, dA, dB, dC, aY, W, iO, iP, iQ, iR, iS, oH, oI, oJ, oK, iT int32
	var iU, cD, oL, oM, oN, oO, oP, bx, iV, iW, iX, iY, iZ, oQ, dD, i0 int32
	var i1, oR, dE, oS, oT, oU, i2, i3, oV, oW, dF, i4, i5, oX, i6, oY int32
	var i7, oZ, o0, L, dG, i8, i9, o1, o2, R, ja, dH, jb, jc, jd, dI int32
	var o3, o4, o5, o6, je, jf, jg, jh, ji, by, o7, o8, aq, jj, o9, jk int32
	var pa, jl, pb, pc, X, dJ, pd, jm, pe, jn, pf, pg, N, jo, jp, jq int32
	var jr, ph, pi, bz, js, dK, jt, ju, jv, dL, jw, dM, pj, pk, dN, pl int32
	var jx, pm, jy, pn, po, Y, jz, pp, jA, pq, jB, pr, ps, cE, jC, jD int32
	var dO, aZ, bA, bB, jE, pt, jF, pu, jG, pv, pw, Z, jH, dP, px, jI int32
	var py, jJ, pz, pA, aJ, jK, jL, pB, pC, dQ, dR, jM, jN, dS, dT, jO int32
	var jP, cF, cG, bC, cH, bD, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var cI, pD, pE, pF, dU, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int32
	var C, kb, kc, pG, pH, kd, ke, dV, kf, pI, kg, dW, kh, ki, bE, pJ int32
	var pK, pL, pM, dX, kj, kk, kl, pN, pO, pP, dY, km, dZ, kn, ko, kp int32
	var pQ, O, cJ, d0, kq, kr, d1, pR, d2, cK, ks, kt, ku, kv, d3, pS int32
	var kw, kx, pT, pU, pV, ky, pW, pX, kz, kA, f, kB, kC, kD, aK, kE int32
	var kF, pY, bF, pZ, p0, d4, p1, p2, p3, p4, kG, aa, p5, p6, p7, p8 int32
	var p9, d5, kH, kI, kJ, kK, kL, qa, d6, qb, bG, kM, kN, qc, qd, qe int32
	var kO, d7, kP, kQ, kR, a0, qf, bH, qg, qh, d8, qi, qj, qk, ql, kS int32
	var ab, qm, qn, qo, qp, qq, d9, kT, kU, kV, kW, kX, qr, ea, qs, bI int32
	var kY, kZ, qt, qu, qv, k0, eb, cL, cM, ec, k1, k2, k3, a1, qw, bJ int32
	var qx, qy, ed, qz, qA, qB, qC, k4, ac, qD, qE, qF, qG, qH, ee, k5 int32
	var k6, k7, k8, k9, qI, ef, qJ, bK, la, lb, qK, qL, qM, lc, eg, cN int32
	var cO, eh, ld, le, lf, aL, qN, bL, qO, lg, ei, qP, qQ, qR, qS, lh int32
	var ad, qT, qU, qV, qW, li, lj, qX, ej, lk, ll, lm, ln, a2, ek, qY int32
	var qZ, bM, el, lo, lp, q0, lq, q1, em, lr, ls, ae, lt, bN, bO, bP int32
	var en, j, k, eo, bQ, af, lu, S, l, y, n, o, p, q, r, s int32
	var t, u, v, w, cP, lv, lw, cQ, lx, ly, cR, lz, lA, cS, lB, lC int32
	var cT, lD, lE, lF, ep, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, lG, lH, ar, as, b3, at, au, av, aw, ax, ay, az, aA, aB, lI int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l0, l1, l2, l3 int32
	_, _, _, _, _, _, _, _, _, _, _ = mE, mP, mS, mX, nj, nB, nK, nW, pM, pP, pV
	H = 0
	l4 = m.G0
	b = l4 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[82])))
	c = Fn12962(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	if c == H {
		lu = H
		goto aD
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b4
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[83])))
	e = Fn12962(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	if e == b4 {
		lu = b4
		goto aD
	}
	l9 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[84])))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if er == 0 {
		goto cb
	}
	mb = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	aC = mb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aC
	if aC == 0 {
		goto i
	}
	F = Fn13068(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	if F == 0 {
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	md = m.G17
	if cU != md {
		goto cd
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		ev = cV
		goto ce
	}
	eu = cV + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	ev = eu
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = F
	aD = F
	cW = ev
cf:
	if 1073741823 < cW {
		goto aF
	}
	ew = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ew
	if ew != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	ex = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mr
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	ms = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	i = Fn13038(m, b+184, 3, ms+127, ey<<25>>31+int32(uint32(ey)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i
	if i == 0 {
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ez {
		goto aG
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA
	if eA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aG:
	cX = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cY = mt
cg:
	ah = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ah == 0 {
		goto ch
	}
	mu = m.G5
	if ah != mu {
		goto ci
	}
ch:
	eB = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if eB != 0 {
		cY = eB
		goto cg
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	a5 = a4
	a6 = a4
	I = a4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eE + 1
ck:
	mw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[84])))
	mx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eG == 0 {
		goto cl
	}
	my = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, c, eF)
	a = m.M
	ai = my
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	if ai == 0 {
		aO = e
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+56))
	if eI == 0 {
		goto cn
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if eJ != 0 {
		goto co
	}
cn:
	mA = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mA
	mB = m.G1
	mC = m.G10
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_Format(m, mD, mB+82676, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aO = e
w:
	fs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fs {
		goto c
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ft
	if ft != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
c:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fu
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b9 == fu {
		goto j
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fv {
		goto j
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fw
	if fw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
j:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ca == 0 {
		goto x
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fx {
		goto x
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = fy
	if fy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cb == 0 {
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fz {
		goto y
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = fA
	if fA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	al = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = al
	if al != 0 {
		goto cp
	}
	fB = 0
	T = fB
	x = fB
z:
	m0 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[87])))
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if fF == 0 {
		goto cq
	}
	m2 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, e, fE)
	a = m.M
	z = m2
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	if z != 0 {
		goto cs
	}
	di = 472
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(ha)))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(ha))) = nC
	cq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cp == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hb {
		goto A
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hc
	if hc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
A:
	if cq == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
B:
	hf = 0
	if I == hf {
		goto C
	}
	hg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hg {
		goto C
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hh
	if hh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	an = 0
	l = hf
	y = di
	n = e
	o = an
	p = i
	q = an
	r = an
	s = an
	t = an
	u = an
	v = an
	w = an
b:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cP == 0 {
		goto D
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lv {
		goto D
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lw
	if lw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cQ == 0 {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lx {
		goto E
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ly
	if ly != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cR == 0 {
		goto F
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lz {
		goto F
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lA
	if lA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
F:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cS == 0 {
		goto G
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lB {
		goto G
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lC
	if lC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
G:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cT == 0 {
		goto H
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lD {
		goto H
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lE
	if lE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
H:
	lF = m.G1
	Fn12972(m, lF+52156, y, lF+3058)
	a = m.M
	ep = 0
	if c == ep {
		ar = l
		as = n
		b3 = ep
		at = o
		au = p
		av = q
		aw = r
		ax = s
		ay = t
		az = u
		aA = v
		aB = w
		goto k
	}
	bR = l
	bS = n
	bT = ep
	bU = o
	bV = p
	bW = q
	bX = r
	bY = s
	bZ = t
	b0 = u
	b1 = v
	b2 = w
aI:
	lG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lG {
		ar = bR
		as = bS
		b3 = bT
		at = bU
		au = bV
		av = bW
		aw = bX
		ax = bY
		ay = bZ
		az = b0
		aA = b1
		aB = b2
		goto k
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lH
	if lH != 0 {
		ar = bR
		as = bS
		b3 = bT
		at = bU
		au = bV
		av = bW
		aw = bX
		ax = bY
		ay = bZ
		az = b0
		aA = b1
		aB = b2
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bR
	as = bS
	b3 = bT
	at = bU
	au = bV
	av = bW
	aw = bX
	ax = bY
	ay = bZ
	az = b0
	aA = b1
	aB = b2
k:
	if as == 0 {
		goto I
	}
	lI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lI {
		goto I
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lJ
	if lJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	if au == 0 {
		goto J
	}
	lK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lK {
		goto J
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lL
	if lL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	if aA == 0 {
		goto K
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lM {
		goto K
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lN
	if lN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	if ay == 0 {
		goto L
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lO {
		goto L
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lP
	if lP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	if at == 0 {
		goto M
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lQ {
		goto M
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lR
	if lR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	if az == 0 {
		goto N
	}
	lS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lS {
		goto N
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lT
	if lT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	if aw == 0 {
		goto O
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lU {
		goto O
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lV
	if lV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	if ax == 0 {
		goto P
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lW {
		goto P
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lX
	if lX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lY {
		goto Q
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lZ
	if lZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	if av == 0 {
		goto R
	}
	l0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < l0 {
		goto R
	}
	l1 = l0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = l1
	if l1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	if ar == 0 {
		goto S
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < l2 {
		goto S
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = l3
	if l3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	m.G0 = b + 208
	return b3
aD:
	S = 0
	l = lu
	y = 465
	n = S
	o = S
	p = S
	q = S
	r = S
	s = S
	t = S
	u = S
	v = S
	w = S
	goto b
cb:
	mc = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	aC = mc
	goto cc
i:
	af = 0
	l = b4
	y = 466
	n = e
	o = af
	p = af
	q = af
	r = af
	s = af
	t = af
	u = af
	v = af
	w = af
	goto b
cd:
	me = m.G36
	if cU != me {
		goto ct
	}
	mf = m.G36
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+44))
	mh = m.T0[mg].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	a3 = mh
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a3
	if a3 == 0 {
		goto i
	}
	mp = *(*int32)(unsafe.Add(a, uint32(F)))
	aD = a3
	cW = mp
	goto cf
ct:
	mi = m.G35
	if cU == mi {
		mj = m.G35
		mk = *(*int32)(unsafe.Add(a, uint32(mj)+44))
		ml = m.T0[mk].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		a3 = ml
		goto aJ
	}
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[88])))
	mo = m.Env.PyObject_Format(m, F, mn)
	a = m.M
	a3 = mo
	goto aJ
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	eC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eC + 1
cu:
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	eD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eD + 1
cv:
	mv = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	a5 = ah
	a6 = b5
	I = mv
	goto cj
cl:
	mz = m.Env.PyObject_GetAttr(m, c, eF)
	a = m.M
	ai = mz
	goto cm
d:
	hk = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[89])))
	dj = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[90])))
	nE = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, nD, dj, nE)
	a = m.M
	if bp == 0 {
		goto cw
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hl {
		bq = bp
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hl + 1
	bq = bp
aK:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hp
	if h != 0 {
		goto cx
	}
	hq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hq + 20983
	nI = m.G27
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hq+11197, b)
	a = m.M
	aV = 0
	l = hp
	y = 478
	n = e
	o = bq
	p = i
	q = aV
	r = aV
	s = aV
	t = g
	u = aV
	v = aV
	w = aV
	goto b
aL:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	g = hi
	h = hj
	goto d
co:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[91])))
	aM = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, ai, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	if aM == 0 {
		aO = e
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eK {
		goto aM
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eL
	if eL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aM:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	eN = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	B = m.Env.PyObject_VectorcallMethod(m, mI, b+140, int32(-2147483645), eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
	eO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eO {
		goto aN
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eP
	if eP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eQ {
		goto aO
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eR
	if eR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mJ = m.G21
	if eS == mJ {
		goto cy
	}
	mK = m.G20
	if eS != mK {
		goto cz
	}
	eT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eT != 2 {
		a7 = eT
		goto aP
	}
	eU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eV {
		eW = eU
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eV + 1
	mL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eW = mL
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eX {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eX + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b7
	ba = b7
	bb = b6
aQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e3 <= 1073741823 {
		goto cC
	}
	bd = b + 196
	aj = ba
	ak = bb
l:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	if a6 == b8 {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fm
	if a5 == fm {
		goto U
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fp
	if I == fp {
		g = aj
		h = ak
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fq {
		g = aj
		h = ak
		goto d
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fr
	if fr != 0 {
		g = aj
		h = ak
		goto d
	}
	hi = aj
	hj = ak
	goto aL
aR:
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	bd = fh
	aj = fi
	ak = fj
	goto l
cC:
	fe = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fe
	ff = b + 196
	if fe != 0 {
		bd = ff
		aj = ba
		ak = bb
		goto l
	}
	fg = B
	fh = ff
	fi = ba
	fj = bb
	goto aR
cz:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	if J == 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cZ
	mT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(mT)+112))
	aN = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	if aN == cZ {
		e6 = cZ
		goto cD
	}
	bc = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bc != 0 {
		goto cE
	}
	e6 = 1
cD:
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto aT
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e8
	if e8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	mU = Fn13069(m)
	a = m.M
	if mU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e6
	e9 = m.G1
	if aN != 0 {
		goto cF
	}
	fa = 30796
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e9 + fa
	mV = m.G25
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, e9+60307, b+128)
	a = m.M
	goto c
cH:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1 + 1
cI:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a9
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e2 {
		ba = a9
		bb = a8
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e2 + 1
	ba = a9
	bb = a8
	goto aQ
aP:
	if a7 < 3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mM = m.G1
	mN = m.G25
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, mM+124907, b+96)
	a = m.M
	goto c
cy:
	eY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eY == 2 {
		goto cH
	}
	a7 = eY
	goto aP
cJ:
	if a7 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	eZ = m.G1
	if a7 != 0 {
		goto cK
	}
	e0 = 30796
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eZ + e0
	mQ = m.G25
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, eZ+60307, b+112)
	a = m.M
	goto c
cK:
	e0 = 125401
	goto cL
cE:
	mY = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	mZ = Fn13070(m, mY)
	a = m.M
	if mZ < 0 {
		aO = bc
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	if fb <= 1073741823 {
		goto cM
	}
	bd = b + 176
	aj = bc
	ak = aN
	goto l
cF:
	fa = 125401
	goto cG
cM:
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fc
	fd = b + 176
	if fc == 0 {
		fg = J
		fh = fd
		fi = bc
		fj = aN
		goto aR
	}
	bd = fd
	aj = bc
	ak = aN
	goto l
cp:
	aP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aP
	fC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fC {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC + 1
cN:
	aQ = *(*int32)(unsafe.Add(a, uint32(al)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	if aQ == 0 {
		T = 0
		x = aP
		goto z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		T = aQ
		x = aP
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD + 1
	T = aQ
	x = aP
	goto z
cq:
	m3 = m.Env.PyObject_GetAttr(m, e, fE)
	a = m.M
	z = m3
	goto cr
cs:
	if x == z {
		cd = 1
		goto m
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+84))
	if -1 < m5 {
		goto V
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if m6&64 == 0 {
		goto V
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(m7)+84))
	if -1 < fG {
		goto aU
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if m8&64 == 0 {
		goto aU
	}
	fH = 1
	if x == z {
		be = fH
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if c2 == 0 {
		goto cO
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if fJ < 1 {
		be = fI
		goto e
	}
	c3 = c2 + 16
	fK = fJ
cP:
	m9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if m9 == z {
		goto cQ
	}
	fL = fK + -1
	if fL == 0 {
		be = fI
		goto e
	}
	c3 = c3 + 4
	fK = fL
	goto cP
m:
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fV {
		goto aV
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fW
	if fW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fX
	if al == fX {
		goto aW
	}
	ni = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if ni == T {
		goto aW
	}
	nj = m.Env.PyException_SetTraceback(m, al, T)
	a = m.M
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = al
	if ce == 0 {
		goto W
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
W:
	if x == 0 {
		goto X
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f0 {
		goto X
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f1
	if f1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if T == 0 {
		goto Y
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f2 {
		goto Y
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f3
	if f3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dc
	if cd != 0 {
		goto cR
	}
	di = 471
	goto aH
V:
	nh = m.Env.PyErr_GivenExceptionMatches(m, x, z)
	a = m.M
	cd = nh
	goto m
aU:
	if fG&67108864 == 0 {
		goto V
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= c5 {
		goto cS
	}
	db = 0
aX:
	cd = db
	goto m
aY:
	cd = fN
	goto m
e:
	fN = be
	goto aY
cO:
	c4 = x
cT:
	if c4 == 0 {
		goto cU
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c4)+128))
	if fM != z {
		c4 = fM
		goto cT
	}
	be = fH
	goto e
cQ:
	fN = 1
	goto aY
cU:
	na = m.G14
	be = base.B2i32(z == na)
	goto e
cS:
	c6 = z + 16
	fO = c5
cV:
	nb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if x == nb {
		goto cW
	}
	fP = fO + -1
	if fP != 0 {
		c6 = c6 + 4
		fO = fP
		goto cV
	}
	c7 = 0
cX:
	aR = *(*int32)(unsafe.Add(a, uint32(z+16+c7<<2)))
	nc = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+84))
	if -1 < nd {
		goto f
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	if ne&64 == 0 {
		goto f
	}
	cc = 1
	if x == aR {
		bf = cc
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if c8 == 0 {
		goto cY
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if fQ < 1 {
		goto f
	}
	c9 = c8 + 16
	fR = fQ
cZ:
	nf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if nf == aR {
		bf = cc
		goto g
	}
	fS = fR + -1
	if fS == 0 {
		goto f
	}
	c9 = c9 + 4
	fR = fS
	goto cZ
cW:
	db = 1
	goto aX
g:
	db = bf
	goto aX
c0:
	bf = 0
	goto g
f:
	fU = c7 + 1
	if fU != c5 {
		c7 = fU
		goto cX
	}
	goto c0
cY:
	da = x
c1:
	if da == 0 {
		goto c2
	}
	fT = *(*int32)(unsafe.Add(a, uint32(da)+128))
	if fT != aR {
		da = fT
		goto c1
	}
	bf = cc
	goto g
c2:
	ng = m.G14
	if aR == ng {
		bf = cc
		goto g
	}
	goto f
cR:
	f4 = m.G1
	Fn12972(m, f4+52156, 471, f4+3058)
	a = m.M
	Fn13020(m, ag, b+172, b+204, b+196)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+204))
	f5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f5 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = f5 + 1
c3:
	nk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[93])))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if f7 == 0 {
		goto c4
	}
	nm = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, c, f6)
	a = m.M
	U = nm
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	f8 = 473
	if U != 0 {
		goto c6
	}
	bk = f8
	am = 0
n:
	bl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	cj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cj == bm {
		goto Z
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gI {
		goto Z
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gJ
	if gJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Z:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gK
	if am == gK {
		goto aa
	}
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aa
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	gN = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	V = *(*int32)(unsafe.Add(a, uint32(gN)))
	df = 0
	*(*int32)(unsafe.Add(a, uint32(gN))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = df
	if V == df {
		goto c7
	}
	nz = m.G5
	if V != nz {
		goto c8
	}
c7:
	gO = 0
	if V == gO {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gP {
		goto ab
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gQ
	if gQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	gT = 0
	gU = gO
	aS = gT
	bo = gT
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn13020(m, bl, b+164, b+160, b+156)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gV {
		goto aZ
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gW
	if gW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gU
	if ck == 0 {
		goto ac
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gY {
		goto ac
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gZ
	if gZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ac:
	if bo == 0 {
		goto ad
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g0 {
		goto ad
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g1
	if g1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ad:
	if aS == 0 {
		goto ae
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g2 {
		goto ae
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g3
	if g3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cm == 0 {
		goto a0
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if nA == aT {
		goto a0
	}
	nB = m.Env.PyException_SetTraceback(m, cm, aT)
	a = m.M
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(bl)+88))
	*(*int32)(unsafe.Add(a, uint32(bl)+88)) = cm
	if cn == 0 {
		goto af
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g4 {
		goto af
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = g5
	if g5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
af:
	if cl == 0 {
		goto ag
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g6 {
		goto ag
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = g7
	if g7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ag:
	if aT == 0 {
		goto ah
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g8 {
		goto ah
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g9
	if g9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	di = bk
	goto aH
c4:
	nn = m.Env.PyObject_GetAttr(m, c, f6)
	a = m.M
	U = nn
	goto c5
c6:
	no = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[94])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(np)+76))
	if ga == 0 {
		goto da
	}
	nq = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, c, f9, U)
	a = m.M
	gb = nq
db:
	if gb < 0 {
		bk = f8
		am = U
		goto n
	}
	gc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gc {
		goto a1
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gd
	if gd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[95])))
	bg = Fn12971(m, nt, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	if bg != 0 {
		goto dc
	}
	bk = 474
	am = dd
	goto n
da:
	nr = m.Env.PyObject_SetAttr(m, c, f9, U)
	a = m.M
	gb = nr
	goto db
dc:
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ge {
		goto a2
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gf
	if gf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = de
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[95])))
	bh = Fn12971(m, nv, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh
	if bh == 0 {
		bk = 475
		am = de
		goto n
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gg {
		goto a3
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gh
	if gh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gi {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gi + 1
dd:
	gj = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	gk = 0
	bi = m.Env.PyObject_VectorcallMethod(m, nx, b+140, int32(-2147483646), gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bi
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gl {
		goto a4
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gm
	if gm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bi == 0 {
		bk = 476
		am = gk
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gn {
		goto a5
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp
	if gp != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gq {
		goto a6
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gr
	if gr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cf == 0 {
		goto ai
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gs {
		goto ai
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gt
	if gt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gu {
		goto a7
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gv
	if gv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a7:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gw
	cg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cg == gw {
		goto aj
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gx {
		goto aj
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gy
	if gy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aj:
	gz = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	ch = *(*int32)(unsafe.Add(a, uint32(gz)))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(gz))) = ny
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gA
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ch == gA {
		goto ak
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gB {
		goto ak
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gC
	if gC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ak:
	if ci == 0 {
		goto al
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gD {
		goto al
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = gE
	if gE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
al:
	gF = 0
	if I == 0 {
		g = gF
		h = 0
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gG {
		g = gF
		h = 0
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gH
	bj = 0
	if gH == bj {
		hi = bj
		hj = bj
		goto aL
	}
	g = bj
	h = bj
	goto d
c8:
	dg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gR + 1
de:
	bn = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if bn != 0 {
		goto df
	}
	dh = 0
a8:
	gU = V
	aS = dh
	bo = dg
	goto c9
df:
	gS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gS {
		dh = bn
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gS + 1
	dh = bn
	goto a8
cw:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto a9
	}
	nF = m.G11
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, hm, nG)
	a = m.M
	if nH != 0 {
		goto dg
	}
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hn
	ho = hn
dh:
	aU = 0
	l = ho
	y = 477
	n = e
	o = aU
	p = i
	q = aU
	r = aU
	s = aU
	t = g
	u = aU
	v = h
	w = aU
	goto b
a9:
	dk = Fn12978(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dk
	if dk != 0 {
		bq = dk
		goto aK
	}
	ho = 0
	goto dh
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
cx:
	hr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nL = m.G20
	if hr == nL {
		goto di
	}
	nM = m.G21
	if hr != nM {
		goto dj
	}
di:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	hs = 0
	ht = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ht {
		dm = hs
		cr = hs
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ht + 1
	hu = 0
	dm = hu
	cr = hu
ba:
	hx = 0
	d = bq
	D = hx
	aE = dm
	E = hx
dk:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cr != 0 {
		goto dl
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	nP = m.G20
	hy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if nO != nP {
		goto dm
	}
	if hy <= aE {
		goto o
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(nQ+aE<<2)))
	hz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if hz < 1073741824 {
		dp = dn
		hB = hz
		goto bb
	}
	cs = dn
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	C = cs
	kb = aE + 1
dn:
	kc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pG = m.G21
	if kc == pG {
		goto do
	}
	pH = m.G20
	if kc != pH {
		goto dp
	}
	kd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if kd != 2 {
		bE = kd
		goto bd
	}
	ke = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < kf {
		kg = ke
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = kf + 1
	pI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kg = pI
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < kh {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = kh + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dW
be:
	ko = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ko {
		goto bf
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kp
	if kp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f = pQ
ds:
	if E == 0 {
		goto am
	}
	kB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kB {
		goto am
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kC
	if kC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kD
	aK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if D == kD {
		goto an
	}
	kE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kE {
		goto an
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kF
	if kF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	pY = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[98])))
	pZ = m.G5
	if bF != pZ {
		goto dt
	}
	p0 = m.G5
	if f != p0 {
		goto p
	}
ao:
	kL = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[89])))
	d6 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[90])))
	qb = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, qa, d6, qb)
	a = m.M
	if bG == 0 {
		goto du
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kM {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = kM + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bG
	kP = bG
dw:
	kQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kQ {
		goto bg
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kR
	if kR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a0 = kP
dx:
	qf = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[99])))
	qg = m.G5
	if bH != qg {
		goto dy
	}
	qh = m.G5
	if f != qh {
		goto q
	}
ap:
	kX = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[89])))
	ea = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[100])))
	qs = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, qr, ea, qs)
	a = m.M
	if bI == 0 {
		goto dz
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kY {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kY + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bI
	k1 = bI
dB:
	k2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k2 {
		goto bh
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = k3
	if k3 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a1 = k1
dC:
	qw = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[101])))
	qx = m.G5
	if bJ != qx {
		goto dD
	}
	qy = m.G5
	if f != qy {
		goto r
	}
aq:
	k9 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[89])))
	ef = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[100])))
	qJ = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, qI, ef, qJ)
	a = m.M
	if bK == 0 {
		goto dE
	}
	la = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < la {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = la + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bK
	ld = bK
dG:
	le = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < le {
		goto bi
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lf
	if lf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	aL = ld
dH:
	qN = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[102])))
	qO = m.G5
	if bL != qO {
		goto dI
	}
	lg = m.G5
	if f == lg {
		a2 = lg
		goto ar
	}
as:
	lh = 482
	ad = m.Env.PyObject_RichCompare(m, f, bL, int32(2))
	a = m.M
	if ad == 0 {
		li = lh
		lj = aL
		goto bj
	}
	qT = m.G31
	if ad == qT {
		goto bk
	}
	qU = m.G30
	if ad == qU {
		goto bk
	}
	qV = m.G5
	if ad != qV {
		goto dJ
	}
bk:
	qW = m.G31
	ej = base.B2i32(ad == qW)
dK:
	lk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lk {
		goto bl
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ll
	if ll != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bl:
	lm = 0
	if ej < lm {
		bN = lm
		bO = lh
		bP = aL
		goto h
	}
	ln = ej
dL:
	if ln == 0 {
		d = aL
		D = aK
		aE = kb
		E = f
		goto dk
	}
	a2 = f
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ek
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[95])))
	bM = Fn12971(m, qZ, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
	if bM != 0 {
		goto dM
	}
	el = 0
	l = ek
	y = 482
	n = e
	o = aL
	p = i
	q = el
	r = aK
	s = el
	t = g
	u = a2
	v = h
	w = el
	goto b
bm:
	bQ = 0
	l = hv
	y = 478
	n = e
	o = bq
	p = i
	q = bQ
	r = bQ
	s = bQ
	t = g
	u = bQ
	v = h
	w = bQ
	goto b
dj:
	dl = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dl
	hv = 0
	if dl == hv {
		goto bm
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nN)+112))
	if hw == 0 {
		goto bm
	}
	dm = -1
	cr = hw
	goto ba
a:
	eo = 0
	l = j
	y = k
	n = e
	o = d
	p = i
	q = eo
	r = D
	s = eo
	t = g
	u = E
	v = h
	w = eo
	goto b
bn:
	j = 0
	k = 478
	goto a
h:
	en = 0
	l = bN
	y = bO
	n = e
	o = bP
	p = i
	q = en
	r = aK
	s = en
	t = g
	u = f
	v = h
	w = en
	goto b
dN:
	kq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kq {
		goto bo
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kr
	if kr != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bo:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d1
	pR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	cK = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cK
	if cK == d1 {
		kt = d1
		goto dO
	}
	ks = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ks
	if ks != 0 {
		goto dP
	}
	kt = 1
dO:
	ku = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ku {
		goto bp
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kv
	if kv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bp:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d3
	pS = Fn13069(m)
	a = m.M
	if pS != 0 {
		j = d3
		k = cJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kt
	kw = m.G1
	if cK != 0 {
		goto dQ
	}
	kx = 30796
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kw + kx
	pT = m.G25
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, kw+60307, b+48)
	a = m.M
	j = d3
	k = cJ
	goto a
at:
	j = 0
	k = d0
	goto a
o:
	hD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hD {
		goto bq
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hE
	if hE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bq:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hF
	if g != 0 {
		goto dS
	}
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hG + 26727
	nU = m.G27
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, hG+11197, b+64)
	a = m.M
	ct = 0
	l = hF
	y = 483
	n = e
	o = d
	p = i
	q = ct
	r = D
	s = ct
	t = ct
	u = E
	v = h
	w = ct
	goto b
dl:
	dq = m.T0[cr].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dq
	if dq != 0 {
		C = dq
		kb = aE
		goto dn
	}
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto o
	}
	nR = m.G22
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = Fn13031(m, hC, nS)
	a = m.M
	if nT == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bb:
	*(*int32)(unsafe.Add(a, uint32(dp))) = hB + 1
	cs = dp
	goto bc
dm:
	if hy <= aE {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(ao+aE<<2+16)))
	hA = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hA {
		cs = do
		goto bc
	}
	dp = do
	hB = hA
	goto bb
dS:
	nX = m.G31
	if g == nX {
		goto br
	}
	nY = m.G30
	if g == nY {
		goto br
	}
	nZ = m.G5
	if g != nZ {
		goto dT
	}
br:
	n0 = m.G31
	hJ = base.B2i32(g == n0)
dU:
	if hJ == 0 {
		goto bs
	}
	A = Fn13068(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = A
	hK = 483
	if A == 0 {
		d0 = hK
		goto at
	}
	hL = 0
	n1 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[103])))
	if A == hM {
		bt = hL
		goto s
	}
	n2 = m.G5
	if A != n2 {
		goto dV
	}
	bt = 1
s:
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto bt
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bt:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ds
	if bt == ds {
		goto bs
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hW
	aW = Fn13068(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	ap = 484
	if aW == hW {
		j = ds
		k = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dt = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = of
	hX = b + 144
	cu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[105])))
	du = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	og = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[106])))
	if du != og {
		goto dW
	}
	hY = 24
dX:
	hZ = *(*int32)(unsafe.Add(a, uint32(cu+hY)))
	if hZ == 0 {
		goto bu
	}
	oj = m.T0[hZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, cu, hX, -2147483646, 0)
	a = m.M
	P = oj
dY:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	h0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h0 {
		goto bv
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h1
	if h1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bv:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h2
	if P == h2 {
		j = cv
		k = ap
		goto a
	}
	ol = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[107])))
	aF = m.Env.X_PyType_Lookup(m, h3, h4)
	a = m.M
	if aF == 0 {
		goto dZ
	}
	om = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(om)+136))
	if h5 != 0 {
		goto d0
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h6 {
		G = aF
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = h6 + 1
	G = aF
bw:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h8
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[108])))
	aG = m.Env.X_PyType_Lookup(m, h9, ia)
	a = m.M
	if aG == h8 {
		goto d1
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+136))
	if ic != 0 {
		goto d2
	}
	id = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = id + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	aH = aG
	ie = ib
d4:
	or = m.G43
	if ie == or {
		goto d5
	}
	aX = 0
	bu = aH
	ik = cX
	il = -2147483648
d6:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	bv = Fn12971(m, bu, ik, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	if aX == im {
		goto au
	}
	in = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < in {
		goto au
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = io
	if io != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ip {
		goto bx
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iq
	if iq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ir
	if bv == ir {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < is {
		goto by
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = it
	if it != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
by:
	cz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn13026(m, cz, b+180, b+200, b+152)
	a = m.M
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iv {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iv + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	os = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[94])))
	ot = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if ix == 0 {
		goto d8
	}
	ou = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, c, iw)
	a = m.M
	Q = ou
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Q
	iy = 0
	if Q == iy {
		dz = iy
		goto bz
	}
	ow = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[109])))
	ox = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if iA == 0 {
		goto ea
	}
	oy = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, Q, iz)
	a = m.M
	aI = oy
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aI
	if aI != 0 {
		goto ec
	}
	dz = Q
bz:
	Fn12954(m, dz)
	a = m.M
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iM
	oD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn12954(m, oD)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn12954(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn12954(m, oF)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn12954(m, oG)
	a = m.M
	iN = m.G1
	Fn12972(m, iN+52156, 485, iN+3058)
	a = m.M
	Fn13020(m, cz, b+172, b+176, b+168)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	aY = m.Env.PyTuple_FromArray(m, b+140, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	if aY == iM {
		goto aw
	}
	W = Fn12967(m, G, aY)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iO {
		goto bA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iP
	if iP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bA:
	iQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iQ {
		goto bB
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iR
	if iR != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bB:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iS
	if W == iS {
		goto aw
	}
	oH = m.G31
	if W == oH {
		goto bC
	}
	oI = m.G30
	if W == oI {
		goto bC
	}
	oJ = m.G5
	if W != oJ {
		goto ed
	}
bC:
	oK = m.G31
	dD = base.B2i32(W == oK)
ee:
	i0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i0 {
		goto bD
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i1
	if i1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bD:
	if dD < 0 {
		goto aw
	}
	if dD != 0 {
		goto ef
	}
	oR = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13063(m, oR, dA, dB, dC)
	a = m.M
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
aw:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn13029(m, cz, oS, oT, oU)
	a = m.M
	i2 = 0
eg:
	i3 = 0
	l = i2
	y = ap
	n = e
	o = d
	p = i
	q = i3
	r = D
	s = bv
	t = g
	u = E
	v = h
	w = i3
	goto b
dT:
	hH = 0
	hI = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if hH <= hI {
		hJ = hI
		goto dU
	}
	j = hH
	k = 483
	goto a
bE:
	j7 = m.G5
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < j8 {
		ka = j7
		goto eh
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = j8 + 1
	ka = j9
eh:
	bR = j3
	bS = e
	bT = ka
	bU = d
	bV = i
	bW = j4
	bX = D
	bY = j5
	bZ = g
	b0 = E
	b1 = h
	b2 = j6
	goto aI
bF:
	j2 = 0
	j3 = j1
	j4 = j2
	j5 = bv
	j6 = j2
	goto bE
ax:
	j0 = 0
	l = dU
	y = 490
	n = e
	o = d
	p = i
	q = j0
	r = D
	s = j0
	t = g
	u = E
	v = h
	w = aq
	goto b
ef:
	Fn12954(m, dA)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
	Fn12954(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	Fn12954(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cI
	pD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn13029(m, cz, pD, pE, pF)
	a = m.M
	j1 = cI
	goto bF
bs:
	oX = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[110])))
	oY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if i7 == 0 {
		goto ei
	}
	oZ = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, c, i6)
	a = m.M
	L = oZ
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = L
	dG = 487
	if L == 0 {
		d0 = dG
		goto at
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i8 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = i8 + 1
ek:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i9
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	R = m.Env.PyObject_VectorcallMethod(m, o2, b+140, int32(-2147483647), i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	ja = *(*int32)(unsafe.Add(a, uint32(L)))
	if ja < 1073741824 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
ay:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	if R == dI {
		j = dI
		k = dG
		goto a
	}
	o3 = m.G31
	if R == o3 {
		goto bG
	}
	o4 = m.G30
	if R == o4 {
		goto bG
	}
	o5 = m.G5
	if R != o5 {
		goto em
	}
bG:
	o6 = m.G31
	jg = base.B2i32(R == o6)
en:
	jh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jh {
		goto bH
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ji
	if ji != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	if jg == by {
		goto eo
	}
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[112])))
	aq = Fn12962(m, o8)
	a = m.M
	if aq != 0 {
		goto ep
	}
	j = by
	k = 489
	goto a
dV:
	n3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n4 = m.G17
	if n3 != n4 {
		goto eq
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if n5 != 1 {
		goto er
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dr = br & 32
	hN = int32(uint32(br)>>2) & 7
	if hN == 1 {
		goto es
	}
	if hN != 2 {
		goto et
	}
	if dr == 0 {
		goto eu
	}
	if br&64 != 0 {
		goto ev
	}
	hO = 28
ew:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(A+hO))))
	bs = n6
t:
	if bs == 45 {
		bt = hL
		goto s
	}
er:
	bt = 1
	goto s
eq:
	hS = 0
	oe = m.Env.PyObject_RichCompare(m, A, hM, int32(3))
	a = m.M
	hT = Fn13050(m, oe)
	a = m.M
	if hT < hS {
		j = hS
		k = hK
		goto a
	}
	bt = hT
	goto s
et:
	if dr == 0 {
		goto ex
	}
	if br&64 != 0 {
		goto ey
	}
	hQ = 28
ez:
	hR = A + hQ
eA:
	od = *(*int32)(unsafe.Add(a, uint32(hR)))
	bs = od
	goto t
eu:
	oa = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(oa))))
	bs = ob
	goto t
es:
	if dr == 0 {
		goto eB
	}
	if br&64 != 0 {
		goto eC
	}
	hP = 28
eD:
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(A+hP))))
	bs = n7
	goto t
ev:
	hO = 20
	goto ew
eB:
	n8 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n8))))
	bs = n9
	goto t
eC:
	hP = 20
	goto eD
ex:
	oc = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hR = oc
	goto eA
ey:
	hQ = 20
	goto ez
bu:
	ok = m.Env.PyObject_VectorcallDict(m, cu, hX, int32(-2147483646), int32(0))
	a = m.M
	P = ok
	goto dY
dW:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(du)+85)))
	if oh&8 == 0 {
		goto bu
	}
	oi = *(*int32)(unsafe.Add(a, uint32(du)+28))
	hY = oi
	goto dX
d0:
	h7 = m.T0[h5].(func(*base.Module, int32, int32, int32) int32)(m, aF, P, h3)
	a = m.M
	if h7 == 0 {
		j = cv
		k = ap
		goto a
	}
	G = h7
	goto bw
dZ:
	on = m.G4
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetObject(m, oo, h4)
	a = m.M
	j = cv
	k = ap
	goto a
av:
	dF = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i4 {
		j = dF
		k = ap
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i5
	if i5 != 0 {
		j = dF
		k = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	j = dF
	k = ap
	goto a
d1:
	oV = m.G4
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	m.Env.PyErr_SetObject(m, oW, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto av
d2:
	cw = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, aG, P, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	if cw == 0 {
		goto av
	}
	oq = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aH = cw
	ie = oq
	goto d4
d5:
	cx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ig {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ig + 1
eE:
	ih = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ih {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ih + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cy
	ii = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ii {
		goto bI
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ij
	if ij != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bI:
	aX = cx
	bu = cy
	ik = b + 140
	il = 1
	goto d6
d8:
	ov = m.Env.PyObject_GetAttr(m, c, iw)
	a = m.M
	Q = ov
	goto d9
ed:
	oQ = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	dD = oQ
	goto ee
eG:
	iT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iT {
		goto bJ
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iU
	if iU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bJ:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	oL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn12954(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	oM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn12954(m, oM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
	oN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn12954(m, oN)
	a = m.M
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[113])))
	bx = Fn12967(m, G, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	iV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iV {
		goto bK
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iW
	if iW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bK:
	if bx == 0 {
		i2 = cD
		goto eg
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iX {
		goto bL
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iY
	if iY != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bL:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iZ
	j1 = iZ
	goto bF
ea:
	oz = m.Env.PyObject_GetAttr(m, Q, iz)
	a = m.M
	aI = oz
	goto eb
ec:
	iB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iB {
		goto bM
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iC
	if iC != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oB = m.G43
	if oA != oB {
		cA = -2147483646
		cB = cX
		goto az
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iD {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = iD + 1
eH:
	iE = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iE {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = iE + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	dx = 3
	dy = b + 140
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iF {
		cA = dx
		cB = dy
		goto az
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iG
	if iG != 0 {
		cA = dx
		cB = dy
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cA = dx
	cB = dy
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	iH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	cC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bw = Fn12971(m, cC, cB, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	Fn12954(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iI {
		goto bN
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iJ
	if iJ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iK {
		goto bO
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iL
	if iL != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if bw != 0 {
		goto eG
	}
	oC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dz = oC
	goto bz
ei:
	o0 = m.Env.PyObject_GetAttr(m, c, i6)
	a = m.M
	L = o0
	goto ej
el:
	dH = ja + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH == 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jc = dH
eK:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jd
	if jd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto ay
eJ:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jb {
		goto ay
	}
	jc = jb
	goto eK
em:
	je = 0
	jf = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if jf < je {
		j = je
		k = dG
		goto a
	}
	jg = jf
	goto en
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jE {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jE + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	pt = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[94])))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if jG == 0 {
		goto eM
	}
	pv = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, c, jF)
	a = m.M
	Z = pv
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Z
	jH = 0
	dP = 494
	if Z != 0 {
		goto eO
	}
	l = aZ
	y = dP
	n = e
	o = d
	p = i
	q = bA
	r = D
	s = jH
	t = g
	u = E
	v = h
	w = bB
	goto b
eo:
	pl = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[110])))
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if jy == 0 {
		goto eP
	}
	pn = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, c, jx)
	a = m.M
	Y = pn
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	jz = 493
	if Y == 0 {
		j = by
		k = jz
		goto a
	}
	pp = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[109])))
	pq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if jB == 0 {
		goto eR
	}
	pr = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, Y, jA)
	a = m.M
	cE = pr
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cE
	if cE == 0 {
		j = by
		k = jz
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jC {
		goto bQ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jD
	if jD != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bQ:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dO
	aZ = cE
	bA = dO
	bB = dO
	goto bP
ep:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jj
	o9 = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[110])))
	pa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if jl == jj {
		goto eT
	}
	pb = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, c, jk)
	a = m.M
	X = pb
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	dJ = 0
	if X == dJ {
		dU = dJ
		goto ax
	}
	pd = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[109])))
	pe = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if jn == 0 {
		goto eV
	}
	pf = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, X, jm)
	a = m.M
	N = pf
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = N
	if N == 0 {
		dU = dJ
		goto ax
	}
	jo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jo {
		goto bR
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jp
	if jp != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jq {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jq + 1
eX:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jr
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	bz = m.Env.PyObject_VectorcallMethod(m, pi, b+140, int32(-2147483647), jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	js = *(*int32)(unsafe.Add(a, uint32(N)))
	if js < 1073741824 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
aA:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dL
	if bz == dL {
		dU = dL
		goto ax
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jw {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jw + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	dM = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[115])))
	dN = m.Env.PyObject_VectorcallMethod(m, pk, b+140, int32(-2147483646), dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	Fn12954(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dM
	if dN != 0 {
		aZ = dN
		bA = bz
		bB = aq
		goto bP
	}
	l = dM
	y = 491
	n = e
	o = d
	p = i
	q = bz
	r = D
	s = 0
	t = g
	u = E
	v = h
	w = aq
	goto b
eT:
	pc = m.Env.PyObject_GetAttr(m, c, jk)
	a = m.M
	X = pc
	goto eU
eV:
	pg = m.Env.PyObject_GetAttr(m, X, jm)
	a = m.M
	N = pg
	goto eW
eY:
	dK = js + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dK
	if dK == 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ju = dK
e1:
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jv
	if jv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto aA
e0:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jt {
		goto aA
	}
	ju = jt
	goto e1
eP:
	po = m.Env.PyObject_GetAttr(m, c, jx)
	a = m.M
	Y = po
	goto eQ
eR:
	ps = m.Env.PyObject_GetAttr(m, Y, jA)
	a = m.M
	cE = ps
	goto eS
eM:
	pw = m.Env.PyObject_GetAttr(m, c, jF)
	a = m.M
	Z = pw
	goto eN
eO:
	px = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[109])))
	py = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(py)+72))
	if jJ == 0 {
		goto e2
	}
	pz = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, Z, jI)
	a = m.M
	aJ = pz
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aJ
	if aJ != 0 {
		goto e4
	}
	l = aZ
	y = dP
	n = e
	o = d
	p = i
	q = bA
	r = D
	s = jH
	t = g
	u = E
	v = h
	w = bB
	goto b
e2:
	pA = m.Env.PyObject_GetAttr(m, Z, jI)
	a = m.M
	aJ = pA
	goto e3
e4:
	jK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jK {
		goto bS
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jL
	if jL != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	pB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pC = m.G43
	if pB != pC {
		cF = -2147483646
		cG = cX
		goto aB
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jM {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jM + 1
e5:
	jN = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jN {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jN + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = 3
	dT = b + 140
	jO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jO {
		cF = dS
		cG = dT
		goto aB
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jP
	if jP != 0 {
		cF = dS
		cG = dT
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cF = dS
	cG = dT
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	cH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bD = Fn12971(m, cH, cG, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bD
	if bC == 0 {
		goto aC
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jQ {
		goto aC
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jR
	if jR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jS {
		goto bT
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jT
	if jT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jU {
		goto bU
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jV
	if jV != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bU:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jW
	if bD == 0 {
		l = aZ
		y = dP
		n = e
		o = d
		p = i
		q = bA
		r = D
		s = jW
		t = g
		u = E
		v = h
		w = bB
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jX {
		goto bV
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jY
	if jY != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bV:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jZ
	j3 = aZ
	j4 = bA
	j5 = jZ
	j6 = bB
	goto bE
dp:
	O = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	cJ = 478
	if O != 0 {
		goto dN
	}
	d0 = cJ
	goto at
e7:
	dY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dY
	km = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < km {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = km + 1
e8:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dZ
	kn = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < kn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = kn + 1
	goto be
bd:
	if bE < 3 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	pJ = m.G1
	pK = m.G25
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_Format(m, pL, pJ+124907, b+16)
	a = m.M
	goto bn
do:
	ki = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ki == 2 {
		goto e7
	}
	bE = ki
	goto bd
e9:
	dX = 0
	kj = 478
	if bE < dX {
		j = dX
		k = kj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	kk = m.G1
	if bE != 0 {
		goto fa
	}
	kl = 30796
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kk + kl
	pN = m.G25
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_Format(m, pO, kk+60307, b+32)
	a = m.M
	j = dX
	k = kj
	goto a
fa:
	kl = 125401
	goto fb
dP:
	ky = 0
	pW = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	pX = Fn13070(m, pW)
	a = m.M
	if pX < ky {
		j = ky
		k = cJ
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kz {
		goto bW
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kA
	if kA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f = cK
	goto ds
dQ:
	kx = 125401
	goto dR
dJ:
	qX = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	ej = qX
	goto dK
bj:
	bN = 0
	bO = li
	bP = lj
	goto h
bX:
	if kK != 0 {
		goto ao
	}
	a0 = d
	goto dx
p:
	kG = 479
	aa = m.Env.PyObject_RichCompare(m, f, bF, int32(2))
	a = m.M
	if aa == 0 {
		li = kG
		lj = d
		goto bj
	}
	p5 = m.G31
	if aa == p5 {
		goto bY
	}
	p6 = m.G30
	if aa == p6 {
		goto bY
	}
	p7 = m.G5
	if aa != p7 {
		goto fc
	}
bY:
	p8 = m.G31
	d5 = base.B2i32(aa == p8)
fd:
	kH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kH {
		goto bZ
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kI
	if kI != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bZ:
	kJ = 0
	if d5 < kJ {
		bN = kJ
		bO = kG
		bP = d
		goto h
	}
	kK = d5
	goto bX
dt:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p1 = m.G35
	if d4 == p1 {
		goto p
	}
	p2 = m.G36
	if d4 != p2 {
		goto fe
	}
	if f == bF {
		goto ao
	}
	goto p
fe:
	p3 = m.G17
	if d4 != p3 {
		goto p
	}
	if f == bF {
		goto ao
	}
	p4 = m.Env.PyUnicode_Equal(m, f, bF)
	a = m.M
	kK = base.B2i32(p4 != 0)
	goto bX
fc:
	p9 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	d5 = p9
	goto fd
du:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN == 0 {
		goto b0
	}
	qc = m.G11
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_GivenExceptionMatches(m, kN, qd)
	a = m.M
	if qe != 0 {
		goto ff
	}
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kO
	bN = kO
	bO = 479
	bP = d
	goto h
b0:
	d7 = Fn12978(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d7
	if d7 != 0 {
		kP = d7
		goto dw
	}
	bN = 0
	bO = 479
	bP = d
	goto h
ff:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
u:
	ec = 0
	l = cL
	y = cM
	n = e
	o = a0
	p = i
	q = ec
	r = aK
	s = ec
	t = g
	u = f
	v = h
	w = ec
	goto b
b1:
	if kW != 0 {
		goto ap
	}
	a1 = a0
	goto dC
q:
	kS = 480
	ab = m.Env.PyObject_RichCompare(m, f, bH, int32(2))
	a = m.M
	if ab != 0 {
		goto fg
	}
	cL = 0
	cM = kS
	goto u
dy:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qi = m.G35
	if d8 == qi {
		goto q
	}
	qj = m.G36
	if d8 != qj {
		goto fh
	}
	if f == bH {
		goto ap
	}
	goto q
fh:
	qk = m.G17
	if d8 != qk {
		goto q
	}
	if f == bH {
		goto ap
	}
	ql = m.Env.PyUnicode_Equal(m, f, bH)
	a = m.M
	kW = base.B2i32(ql != 0)
	goto b1
fg:
	qm = m.G31
	if ab == qm {
		goto b2
	}
	qn = m.G30
	if ab == qn {
		goto b2
	}
	qo = m.G5
	if ab != qo {
		goto fi
	}
b2:
	qp = m.G31
	d9 = base.B2i32(ab == qp)
fj:
	kT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kT {
		goto b3
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kU
	if kU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b3:
	kV = 0
	if d9 < kV {
		cL = kV
		cM = kS
		goto u
	}
	kW = d9
	goto b1
fi:
	qq = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	d9 = qq
	goto fj
dz:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ == 0 {
		goto b4
	}
	qt = m.G11
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_GivenExceptionMatches(m, kZ, qu)
	a = m.M
	if qv != 0 {
		goto fk
	}
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k0
	cL = k0
	cM = 480
	goto u
b4:
	eb = Fn12978(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	if eb != 0 {
		k1 = eb
		goto dB
	}
	cL = 0
	cM = 480
	goto u
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
v:
	eh = 0
	l = cN
	y = cO
	n = e
	o = a1
	p = i
	q = eh
	r = aK
	s = eh
	t = g
	u = f
	v = h
	w = eh
	goto b
b5:
	if k8 != 0 {
		goto aq
	}
	aL = a1
	goto dH
r:
	k4 = 481
	ac = m.Env.PyObject_RichCompare(m, f, bJ, int32(2))
	a = m.M
	if ac != 0 {
		goto fl
	}
	cN = 0
	cO = k4
	goto v
dD:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qz = m.G35
	if ed == qz {
		goto r
	}
	qA = m.G36
	if ed != qA {
		goto fm
	}
	if f == bJ {
		goto aq
	}
	goto r
fm:
	qB = m.G17
	if ed != qB {
		goto r
	}
	if f == bJ {
		goto aq
	}
	qC = m.Env.PyUnicode_Equal(m, f, bJ)
	a = m.M
	k8 = base.B2i32(qC != 0)
	goto b5
fl:
	qD = m.G31
	if ac == qD {
		goto b6
	}
	qE = m.G30
	if ac == qE {
		goto b6
	}
	qF = m.G5
	if ac != qF {
		goto fn
	}
b6:
	qG = m.G31
	ee = base.B2i32(ac == qG)
fo:
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto b7
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k6
	if k6 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b7:
	k7 = 0
	if ee < k7 {
		cN = k7
		cO = k4
		goto v
	}
	k8 = ee
	goto b5
fn:
	qH = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	ee = qH
	goto fo
dE:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto b8
	}
	qK = m.G11
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_GivenExceptionMatches(m, lb, qL)
	a = m.M
	if qM != 0 {
		goto fp
	}
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lc
	cN = lc
	cO = 481
	goto v
b8:
	eg = Fn12978(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eg
	if eg != 0 {
		ld = eg
		goto dG
	}
	cN = 0
	cO = 481
	goto v
fp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
dI:
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qP = m.G35
	if ei == qP {
		goto as
	}
	qQ = m.G36
	if ei != qQ {
		goto fq
	}
	if f != bL {
		goto as
	}
	a2 = f
	goto ar
fq:
	qR = m.G17
	if ei != qR {
		goto as
	}
	if f == bL {
		a2 = f
		goto ar
	}
	qS = m.Env.PyUnicode_Equal(m, f, bL)
	a = m.M
	ln = base.B2i32(qS != 0)
	goto dL
dM:
	lo = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lo {
		goto b9
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lp
	if lp != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	q0 = m.G5
	lq = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < lq {
		goto fr
	}
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(q1))) = lq + 1
fr:
	em = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lr = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < lr {
		goto ca
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ls
	if ls != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ca:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
	lt = m.G5
	if c != 0 {
		bR = ae
		bS = e
		bT = lt
		bU = aL
		bV = i
		bW = ae
		bX = aK
		bY = ae
		bZ = g
		b0 = a2
		b1 = h
		b2 = ae
		goto aI
	}
	ar = ae
	as = e
	b3 = lt
	at = aL
	au = i
	av = ae
	aw = aK
	ax = ae
	ay = g
	az = a2
	aA = h
	aB = ae
	goto k
}
