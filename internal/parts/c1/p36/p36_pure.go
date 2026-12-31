//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p35"
	"unsafe"
)

func Fn1106(m *base.Module, l0 int32) int32 {
	a := m.M
	var fU, oS, b, fV, fW, fX, oT, dG, oU, a4, fY, fZ, oV, oW, oX, f0 int32
	var dH, f1, f2, f3, am, oY, oZ, aA, dI, f4, f5, dJ, dK, f6, f7, cc int32
	var cd, W, f8, o0, c, f9, ga, ce, dL, gb, gc, gd, o1, ge, o2, o3 int32
	var o4, o5, o6, gf, gg, o7, gh, o8, cf, o9, X, gi, pa, dM, pb, a5 int32
	var gj, gk, gl, gm, pc, pd, pe, pf, dN, pg, gn, gp, gq, ph, gr, gs int32
	var dO, gt, gu, pi, gv, pj, dP, pk, a6, gw, gx, pl, pm, pn, gy, po int32
	var dQ, pp, Y, pq, pr, cg, dR, gz, gA, gB, gC, gD, aB, a7, gE, ps int32
	var gF, gG, gH, gI, a8, L, an, pt, gJ, pu, pv, gK, gL, a9, gM, pw int32
	var gN, dS, gO, gP, ba, px, py, pz, pA, pB, dT, pC, gQ, gR, pD, pE int32
	var pF, pG, bb, gS, dU, gT, gU, gV, dV, bc, bd, dW, gW, C, pH, dX int32
	var gX, gY, dY, pI, dZ, aC, be, gZ, g0, g1, ch, pJ, pK, g2, pL, pM int32
	var pN, g3, g4, g5, g6, g7, pO, pP, pQ, pR, g8, g9, ha, hb, hc, hd int32
	var bf, bg, bh, pS, he, pT, hf, pU, hg, hh, d, e, pV, pW, pX, pY int32
	var hi, hj, hk, pZ, p0, Z, ci, p1, hl, p2, hm, p3, p4, I, hn, ho int32
	var p5, cj, hp, d0, p6, p7, aa, hq, p8, p9, hr, qa, qb, qc, qd, qe int32
	var qf, ck, d1, hs, ht, hu, hv, d2, bi, hw, hx, qg, hy, hz, hA, hB int32
	var hC, hD, hE, d3, d4, hF, hG, cl, t, hH, qh, hI, hJ, qi, qj, d5 int32
	var qk, bj, d6, hK, hL, ql, hM, qm, qn, qo, qp, qq, hN, qr, hO, qs int32
	var bk, hP, qt, hQ, qu, aD, ab, hR, hS, hT, hU, qv, d7, qw, bl, hV int32
	var hW, qx, qy, qz, hX, d8, bm, ac, qA, d9, ao, qB, hY, ea, hZ, eb int32
	var h0, qC, ap, J, K, h1, h2, qD, ec, qE, bn, h3, h4, qF, qG, qH int32
	var ed, ad, qI, qJ, cm, cn, h5, h6, h7, h8, bo, h9, aE, ia, qK, ib int32
	var ic, id, ie, N, ig, qL, qM, ih, ii, co, ij, qN, ik, cp, il, im int32
	var bp, qO, qP, qQ, qR, in, io, qS, qT, qU, bq, ip, br, iq, ee, ef int32
	var eg, ir, is, A, eh, it, iu, ei, qV, ej, O, bs, iv, iw, ix, qW int32
	var iy, iz, qX, qY, qZ, q0, q1, cq, iA, aq, ar, iB, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, cr, iN, iO, cs, ct, iP, iQ, ae, cu int32
	var ek, iR, bt, iS, af, iT, q2, el, q3, bu, iU, iV, q4, q5, q6, iW int32
	var P, q7, iX, q8, iY, q9, ra, v, em, iZ, i0, G, rb, rc, rd, re int32
	var i1, rf, i2, en, i3, eo, ep, i4, i5, eq, i6, rg, bv, i7, er, es int32
	var i8, rh, i9, et, aF, ri, rj, rk, cv, eu, ja, ev, jb, rl, jc, ew int32
	var jd, rm, je, bw, ex, rn, cw, jf, jg, cx, ro, rp, cy, jh, ji, jj int32
	var jk, jl, jm, bx, cz, rq, ey, rr, by, jn, jo, rs, rt, ru, jp, Q int32
	var rv, rw, ez, eA, jq, jr, js, jt, bz, aG, ju, jv, w, jw, jx, jy int32
	var jz, eB, bA, jA, rx, ry, jB, jC, cA, jD, rz, jE, eC, jF, jG, bB int32
	var rA, rB, rC, rD, eD, jH, jI, rE, rF, rG, cB, jJ, eE, jK, jL, eF int32
	var jM, bC, bD, jN, jO, D, cC, jP, jQ, jR, rH, eG, ag, bE, jS, rI int32
	var rJ, jT, jU, jV, jW, jX, bF, bG, jY, jZ, rK, eH, rL, rM, j0, j1 int32
	var j2, j3, rN, j4, j5, rO, rP, rQ, j6, aH, aI, aJ, j7, cD, cE, cF int32
	var cG, cH, j8, cI, j9, ka, kb, kc, kd, ke, k, f, rR, rS, rT, kf int32
	var rU, kg, kh, ki, cJ, x, kj, rV, kk, kl, rW, rX, rY, bH, eI, km int32
	var kn, rZ, ko, r0, r1, r2, r3, r4, kp, r5, kq, r6, bI, kr, ks, r7 int32
	var kt, r8, aK, cK, ku, kv, cL, kw, r9, sa, ah, cM, sb, kx, sc, ky int32
	var sd, se, R, kz, kA, sf, sg, aL, bJ, kB, kC, eJ, eK, kD, kE, as int32
	var cN, cO, cP, sh, si, sj, sk, kF, kG, kH, eL, eM, kI, kJ, sl, eN int32
	var eO, eP, kK, sm, kL, sn, kM, kN, kO, kP, so, sp, sq, sr, kQ, ss int32
	var kR, st, su, sv, eQ, kS, kT, sw, sx, kU, cQ, kV, sy, kW, sz, sA int32
	var sB, eR, cR, kX, kY, sC, kZ, k0, k1, cS, y, k2, sD, k3, k4, sE int32
	var sF, sG, bK, eS, k5, k6, sH, k7, sI, sJ, sK, sL, sM, k8, sN, k9 int32
	var sO, bL, la, lb, sP, lc, sQ, aM, cT, ld, le, lf, sR, lg, sS, lh int32
	var sT, sU, eT, bM, cU, sV, sW, ai, sX, li, sY, lj, sZ, s0, S, lk int32
	var ll, s1, s2, aN, bN, lm, ln, eU, eV, lo, lp, at, cV, cW, cX, s3 int32
	var s4, aO, s5, lq, lr, eW, s6, s7, eX, ls, lt, eY, lu, lv, eZ, e0 int32
	var aj, s8, lw, s9, lx, ta, tb, e1, ly, lz, tc, lA, td, te, lB, e2 int32
	var lC, lD, cY, e3, e4, e5, lE, lF, lG, tf, tg, th, ti, tj, lH, tk int32
	var tl, tm, e6, lI, lJ, n, l, tn, to, tp, tq, lK, lL, lM, cZ, u int32
	var lN, tr, lO, e7, lP, ts, tt, tu, bO, e8, lQ, lR, tv, lS, tw, tx int32
	var ty, tz, tA, lT, tB, lU, tC, bP, lV, tD, lW, tE, ak, aP, lX, lY int32
	var lZ, tF, e9, tG, bQ, l1, l2, tH, tI, tJ, l3, fa, aQ, tK, tL, l4 int32
	var c0, l5, tM, l6, tN, tO, tP, fb, c1, l7, l8, fc, l9, ma, mb, mc int32
	var tQ, fd, tR, bR, md, me, tS, tT, tU, mf, H, mg, mh, mi, tV, tW int32
	var tX, tY, tZ, t0, t1, fe, t2, t3, ff, fg, mj, mk, ml, mm, aR, mn int32
	var bS, mo, t4, mp, mq, fh, mr, ms, mt, mu, bT, c2, T, mv, t5, t6 int32
	var mw, mx, fi, my, t7, mz, fj, mA, mB, bU, t8, t9, ua, ub, fk, mC int32
	var mD, uc, ud, ue, c3, mE, fl, mF, fm, fn, mG, mH, E, fo, mI, mJ int32
	var fp, uf, fq, au, mK, mL, mM, mN, mO, ug, mP, uh, ui, mQ, mR, B int32
	var mS, mT, bV, mU, mV, uj, uk, mW, c4, mX, ul, mY, um, un, uo, mZ int32
	var c5, m0, m1, m2, m3, up, uq, ur, m4, m5, aS, av, fr, m6, us, fs int32
	var m7, m8, ft, fu, fv, fw, fx, fy, fz, m9, na, nb, nc, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, al, ut, uu, c6, c7, no, np, nq int32
	var nr, aT, ns, bW, nt, uv, nu, nv, c8, nw, nx, ny, aw, U, nz, uw int32
	var ux, nA, nB, c9, nC, uy, nD, da, nE, nF, bX, uz, uA, uB, uC, fA int32
	var nG, nH, uD, uE, uF, bY, nI, bZ, nJ, fB, fC, fD, nK, nL, F, fE int32
	var nM, nN, fF, uG, fG, db, fH, nO, nP, nQ, nR, uH, nS, nT, uI, uJ int32
	var uK, nU, uL, uM, nV, nW, nX, nY, nZ, n0, n1, z, V, n2, n3, uN int32
	var fI, fJ, fK, n4, uO, n5, uP, n6, n7, n8, n9, uQ, uR, uS, uT, oa int32
	var uU, ob, uV, uW, uX, fL, oc, od, uY, uZ, oe, dc, of, u0, og, u1 int32
	var u2, u3, fM, dd, oh, oi, fN, oj, u4, fO, ok, ol, om, fP, u5, fQ int32
	var de, df, on, g, h, i, j, fR, o, p, q, r, s, oo, b0, b1 int32
	var b2, b3, op, aU, aV, aW, aX, aY, aZ, a0, oq, or, os, ot, dg, dh int32
	var di, dj, dk, dl, ou, b4, b5, b6, b7, b8, b9, ca, cb, ov, ow, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, fS, dw, a1, a2, a3, dx, ox int32
	var oy, dy, oz, oA, dz, oB, oC, oD, oE, oF, oG, oH, oI, oJ, fT, dA int32
	var dB, dC, dD, dE, oK, oL, ax, ay, az, dF, oM, oN, oO, oP, oQ, oR int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pA, pF, pQ, qd, qR, qU, qZ, rp, rD, rG, rQ, ss, tj, tZ, ub, ue
	_, _, _, _, _ = ur, uC, uF, uK, uU
	fU = 0
	oS = m.G0
	b = oS - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fV {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fV + 1
ck:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fW
	fX = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[0])))
	dG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	oU = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, oT, dG, oU)
	a = m.M
	if a4 == fW {
		goto cl
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fY {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a4
	am = a4
cn:
	oY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oZ = m.G32
	if oY == oZ {
		goto co
	}
	cc = b + 332
	cd = -2147483648
	W = 0
C:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = W
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	c = Fn772(m, o0, cc, cd)
	a = m.M
	if W == f8 {
		goto D
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f9 {
		goto D
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ga
	if ga != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ce
	dL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gb {
		goto ao
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = gc
	if gc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if c != 0 {
		goto cp
	}
	gd = 0
	o = l0
	p = ce
	q = gd
	r = 1653
	s = gd
b:
	oo = 0
	aU = o
	aV = p
	aW = q
	aX = r
	aY = s
	aZ = oo
	a0 = oo
e:
	dt = aU
	du = aV
	dv = aW
	fS = aX
	dw = aY
	a1 = aZ
	a2 = 0
	a3 = a0
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dx == 0 {
		goto E
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ox {
		goto E
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = oy
	if oy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
E:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dy == 0 {
		goto F
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < oz {
		goto F
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = oA
	if oA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
F:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dz == 0 {
		goto G
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < oB {
		goto G
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = oC
	if oC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
G:
	if a1 == 0 {
		goto H
	}
	oD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oD {
		goto H
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oE
	if oE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	if a3 == 0 {
		goto I
	}
	oF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oF {
		goto I
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oG
	if oG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
I:
	if a2 == 0 {
		goto J
	}
	oH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oH {
		goto J
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oI
	if oI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
J:
	oJ = m.G1
	Fn780(m, oJ+50297, fS, oJ+2244)
	a = m.M
	fT = 0
	if dv == fT {
		ax = dt
		ay = du
		az = dw
		dF = fT
		goto K
	}
	dA = dt
	dB = du
	dC = dv
	dD = dw
	dE = fT
cq:
	oK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < oK {
		ax = dA
		ay = dB
		az = dD
		dF = dE
		goto K
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = oL
	if oL != 0 {
		ax = dA
		ay = dB
		az = dD
		dF = dE
		goto K
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	ax = dA
	ay = dB
	az = dD
	dF = dE
K:
	if az == 0 {
		goto L
	}
	oM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oM {
		goto L
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = oN
	if oN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	if ay == 0 {
		goto M
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oO {
		goto M
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oP
	if oP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	if ax == 0 {
		goto N
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < oQ {
		goto N
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = oR
	if oR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	m.G0 = b + 336
	return dF
m:
	dt = dp
	du = dm
	dv = c
	fS = dn
	dw = do
	a1 = dq
	a2 = dr
	a3 = ds
	goto ap
O:
	ov = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ov {
		dm = b4
		dn = b5
		do = b6
		dp = b7
		dq = b9
		dr = ca
		ds = cb
		goto m
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ow
	if ow != 0 {
		dm = b4
		dn = b5
		do = b6
		dp = b7
		dq = b9
		dr = ca
		ds = cb
		goto m
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	dm = b4
	dn = b5
	do = b6
	dp = b7
	dq = b9
	dr = ca
	ds = cb
	goto m
n:
	ou = 0
	b4 = dg
	b5 = dh
	b6 = di
	b7 = dj
	b8 = dk
	b9 = dl
	ca = ou
	cb = ou
	goto O
aq:
	dg = 0
	dh = oq
	di = or
	dj = l0
	dk = os
	dl = ot
	goto n
f:
	op = 0
	aU = b0
	aV = op
	aW = c
	aX = b1
	aY = b2
	aZ = b3
	a0 = op
	goto e
cl:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto ar
	}
	oV = m.G20
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.Env.PyErr_GivenExceptionMatches(m, fZ, oW)
	a = m.M
	if oX != 0 {
		goto cr
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f0
	f1 = f0
	f2 = 1653
cs:
	f3 = 0
	o = l0
	p = f3
	q = f1
	r = f2
	s = f3
	goto b
ar:
	dH = Fn783(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dH
	if dH != 0 {
		am = dH
		goto cn
	}
	f1 = 0
	f2 = 1653
	goto cs
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
co:
	aA = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aA
	dI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f4 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = f4 + 1
ct:
	f5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < f5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = f5 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dI
	dJ = 1
	dK = b + 328
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		cc = dK
		cd = dJ
		W = aA
		goto C
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		cc = dK
		cd = dJ
		W = aA
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cc = dK
	cd = dJ
	W = aA
	goto C
cp:
	o1 = m.G5
	ge = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < ge {
		goto cv
	}
	o2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o2))) = ge + 1
cv:
	o3 = m.G26
	if l0 == o3 {
		goto as
	}
	o4 = m.G14
	if l0 == o4 {
		goto as
	}
	o5 = m.G5
	if l0 != o5 {
		goto cw
	}
as:
	o6 = m.G26
	gh = base.B2i32(l0 == o6)
cx:
	o8 = m.G5
	if gh == 0 {
		d = l0
		e = o8
		goto P
	}
	cf = 0
	o9 = m.G5
	X = Fn948(m, l0, cf, cf)
	a = m.M
	if X == cf {
		gk = o9
		gl = cf
		goto at
	}
	gi = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[0])))
	dM = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[2])))
	pb = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, pa, dM, pb)
	a = m.M
	if a5 == 0 {
		goto cy
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gj {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a5
	gn = a5
cA:
	gp = 0
	gq = m.Env.PySequence_Contains(m, gn, X)
	a = m.M
	ph = m.G5
	if gp <= gq {
		goto cB
	}
	oq = 1655
	or = ph
	os = X
	ot = gp
	goto aq
au:
	fR = 0
	dt = d
	du = d0
	dv = c
	fS = 1659
	dw = e
	a1 = fR
	a2 = fR
	a3 = fR
	goto ap
a:
	aU = i
	aV = g
	aW = c
	aX = h
	aY = e
	aZ = j
	a0 = 0
	goto e
av:
	g = z
	h = 1664
	i = V
	j = on
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(df)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	dA = de
	dB = fQ
	dC = c
	dD = e
	dE = df
	goto cq
aw:
	*(*int32)(unsafe.Add(a, uint32(fP))) = ol + 1
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fQ = om
	de = fP
	df = u5
	goto Q
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n2 {
		goto ay
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n3
	if n3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	uN = m.G5
	if e == uN {
		goto az
	}
	fI = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fI
	fJ = 1663
	fK = 0
	if fI == fK {
		g = z
		h = fJ
		i = V
		j = fK
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n4 {
		n5 = fI
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n4 + 1
	uO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	n5 = uO
cC:
	uP = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	*(*int32)(unsafe.Add(a, uint32(uP))) = e
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	n7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+56))
	if n8 == 0 {
		goto cD
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+8))
	if n9 != 0 {
		goto cE
	}
cD:
	uQ = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uQ
	uR = m.G1
	uS = m.G16
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	if n6 != 0 {
		goto cF
	}
	oa = 48597
cG:
	uU = m.Env.PyErr_Format(m, uT, uR+oa, b+208)
	a = m.M
	g = z
	h = fJ
	i = V
	j = fK
	goto a
cH:
	n0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < n0 {
		goto aA
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = n1
	if n1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	z = db
	V = fH
	goto ax
aB:
	dg = nW
	dh = nX
	di = nY
	dj = nV
	dk = nZ
	dl = 0
	goto n
aC:
	ut = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uu = m.G32
	if ut == uu {
		goto cI
	}
	aT = 0
	ns = b + 332
	bW = al
	nt = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aT
	uv = Fn772(m, bW, ns, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = uv
	if aT == 0 {
		goto R
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nu {
		goto R
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nv
	if nv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c8
	nw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nw {
		goto aD
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = nx
	if nx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aD:
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ny
	aw = 1661
	U = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if U == ny {
		o = d
		p = c8
		q = c
		r = aw
		s = e
		goto b
	}
	nz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	uw = m.G13
	if nz == uw {
		goto cK
	}
	ux = m.G11
	if nz != ux {
		goto cL
	}
	nA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if nA != 2 {
		bX = nA
		goto aE
	}
	nB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nC {
		nD = nB
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = nC + 1
	uy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	nD = uy
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nE {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = nE + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = da
	fB = c9
	fC = da
aF:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	nK = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nK {
		goto aG
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = nL
	if nL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	z = fB
	V = fC
	goto ax
aH:
	g = k
	h = nn
	i = f
	j = 0
	goto a
aI:
	g = k
	h = 1674
	i = f
	j = nm
	goto a
aJ:
	aU = f
	aV = k
	aW = c
	aX = nk
	aY = e
	aZ = 0
	a0 = nl
	goto e
aK:
	aU = f
	aV = k
	aW = c
	aX = nh
	aY = e
	aZ = ni
	a0 = nj
	goto e
aL:
	g = n
	h = 1681
	i = l
	j = ng
	goto a
aM:
	g = n
	h = 1682
	i = l
	j = 0
	goto a
aN:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf
	dg = m9
	dh = na
	di = nb
	dj = nc
	dk = ne
	dl = nf
	goto n
P:
	pV = m.G26
	if d == pV {
		goto aO
	}
	pW = m.G14
	if d == pW {
		goto aO
	}
	pX = m.G5
	if d != pX {
		goto cO
	}
aO:
	pY = m.G26
	hk = base.B2i32(d == pY)
cP:
	if hk != 0 {
		goto cQ
	}
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[3])))
	Z = Fn769(m, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Z
	ci = 1658
	if Z == 0 {
		o = d
		p = ce
		q = c
		r = ci
		s = e
		goto b
	}
	p1 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[4])))
	p2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if hm == 0 {
		goto cR
	}
	p3 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, Z, hl)
	a = m.M
	I = p3
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = I
	if I == 0 {
		o = d
		p = ce
		q = c
		r = ci
		s = e
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hn {
		goto aP
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ho
	if ho != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	p5 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[5])))
	hp = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hp {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hp + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cj
	d0 = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[6])))
	aa = m.Env.PyObject_VectorcallMethod(m, p7, b+328, int32(-2147483646), d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aa
	Fn746(m, cj)
	a = m.M
	if aa == d0 {
		goto au
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p8 = m.G33
	if hq == p8 {
		goto aQ
	}
	p9 = m.G5
	if aa == p9 {
		goto aQ
	}
	hr = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hr + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qa
	qb = m.G16
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_Format(m, qc, hr+29047, b)
	a = m.M
	goto au
cy:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto aR
	}
	pc = m.G20
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.G5
	pf = m.Env.PyErr_GivenExceptionMatches(m, gm, pd)
	a = m.M
	if pf != 0 {
		goto cU
	}
	m9 = 0
	na = 1655
	nb = pe
	nc = l0
	nd = b + 320
	ne = X
	goto aN
at:
	b0 = l0
	b1 = 1655
	b2 = gk
	b3 = gl
	goto f
cw:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	o7 = m.G5
	if gg < gf {
		gk = o7
		gl = gf
		goto at
	}
	gh = gg
	goto cx
aR:
	dN = Fn783(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dN
	pg = m.G5
	if dN != 0 {
		gn = dN
		goto cA
	}
	nV = l0
	nW = 0
	nX = 1655
	nY = pg
	nZ = X
	goto aB
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cB:
	gr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gr {
		goto aS
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	if gs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < gt {
		goto aT
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = gu
	if gu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	pi = m.G5
	if gq != 1 {
		d = l0
		e = pi
		goto P
	}
	gv = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[0])))
	dP = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[7])))
	pk = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, pj, dP, pk)
	a = m.M
	if a6 == 0 {
		goto cV
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a6
	Y = a6
cX:
	pq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pr = m.G32
	if pq == pr {
		goto cY
	}
	gD = b + 332
	aB = 0
	a7 = Y
	gE = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aB
	ps = Fn772(m, a7, gD, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ps
	if aB == 0 {
		goto S
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gF {
		goto S
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gG
	if gG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	gH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gH {
		goto aU
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gI
	if gI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aU:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a8
	L = *(*int32)(unsafe.Add(a, uint32(b)+320))
	an = 1656
	pt = m.G5
	if L == a8 {
		b0 = l0
		b1 = an
		b2 = pt
		b3 = a8
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pu = m.G13
	if gJ == pu {
		goto c0
	}
	pv = m.G11
	if gJ != pv {
		goto c1
	}
	gK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if gK != 2 {
		ba = gK
		goto aV
	}
	gL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gM {
		gN = gL
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gM + 1
	pw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gN = pw
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a9
	dS = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if gO <= 1073741823 {
		gU = gO
		gV = a9
		dV = dS
		goto aW
	}
	bc = a9
	bd = dS
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gW = *(*int32)(unsafe.Add(a, uint32(dW)))
	if gW <= 1073741823 {
		goto c3
	}
	bf = b + 320
	bg = bc
	bh = bd
o:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	pS = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < he {
		goto aY
	}
	pT = m.G5
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = hf
	if hf != 0 {
		goto aY
	}
	pU = m.G5
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hg {
		goto aZ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hh
	if hh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	d = bh
	e = bg
	goto P
cV:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto a0
	}
	pl = m.G20
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	pn = m.Env.PyErr_GivenExceptionMatches(m, gx, pm)
	a = m.M
	if pn != 0 {
		goto c4
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gy
	po = m.G5
	o = l0
	p = gy
	q = c
	r = 1656
	s = po
	goto b
a0:
	dQ = Fn783(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dQ
	pp = m.G5
	if dQ != 0 {
		Y = dQ
		goto cX
	}
	o = l0
	p = 0
	q = c
	r = 1656
	s = pp
	goto b
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cY:
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gz {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gz + 1
c5:
	gA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gA {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gA + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cg
	gB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gB {
		goto a1
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gC
	if gC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a1:
	gD = b + 328
	aB = dR
	a7 = cg
	gE = 2
	goto cZ
a2:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	bf = ha
	bg = hb
	bh = hc
	goto o
c3:
	g8 = gW + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = g8
	g9 = b + 320
	if g8 != 0 {
		bf = g9
		bg = bc
		bh = bd
		goto o
	}
	ha = g9
	hb = bc
	hc = bd
	hd = dW
	goto a2
c1:
	C = m.Env.PyObject_GetIter(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = C
	pH = m.G5
	if C == 0 {
		b0 = l0
		b1 = an
		b2 = pH
		b3 = a8
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gX = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gX {
		goto a3
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = gY
	if gY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
a3:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dY
	pI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(pI)+112))
	aC = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aC
	if aC == dY {
		gZ = dY
		goto c7
	}
	be = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if be != 0 {
		goto c8
	}
	gZ = 1
c7:
	g0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g0 {
		goto a4
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g1
	if g1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ch
	pJ = m.G5
	pK = Fn1035(m)
	a = m.M
	if pK == ch {
		goto c9
	}
	o = l0
	p = ch
	q = c
	r = an
	s = pJ
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(dV))) = gU + 1
	bc = gV
	bd = dV
	goto aX
da:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bb
	gS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gS {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gS + 1
db:
	dU = *(*int32)(unsafe.Add(a, uint32(L)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741824 <= gT {
		bc = bb
		bd = dU
		goto aX
	}
	gU = gT
	gV = bb
	dV = dU
	goto aW
aV:
	if ba < 3 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 2
	px = m.G1
	py = m.G34
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_Format(m, pz, px+107293, b+272)
	a = m.M
	pB = m.G5
	b0 = l0
	b1 = an
	b2 = pB
	b3 = a8
	goto f
c0:
	gP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if gP == 2 {
		goto da
	}
	ba = gP
	goto aV
dc:
	dT = 0
	pC = m.G5
	if ba < dT {
		o = l0
		p = dT
		q = c
		r = an
		s = pC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ba
	gQ = m.G1
	if ba == 1 {
		goto dd
	}
	gR = 29282
de:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gQ + gR
	pD = m.G34
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, gQ+56032, b+288)
	a = m.M
	pG = m.G5
	o = l0
	p = dT
	q = c
	r = an
	s = pG
	goto b
dd:
	gR = 107829
	goto de
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gZ
	g6 = m.G1
	if aC != 0 {
		goto df
	}
	g7 = 29282
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g6 + g7
	pO = m.G34
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = m.Env.PyErr_Format(m, pP, g6+56032, b+304)
	a = m.M
	pR = m.G5
	o = l0
	p = ch
	q = c
	r = an
	s = pR
	goto b
c8:
	g2 = 0
	pL = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	pM = Fn1038(m, pL, 2)
	a = m.M
	pN = m.G5
	if !(g2 <= pM) {
		oq = 1656
		or = pN
		os = be
		ot = g2
		goto aq
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(g3 <= 1073741823) {
		bf = b + 316
		bg = aC
		bh = be
		goto o
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g4
	g5 = b + 316
	if g4 == 0 {
		ha = g5
		hb = aC
		hc = be
		hd = C
		goto a2
	}
	bf = g5
	bg = aC
	bh = be
	goto o
df:
	g7 = 107829
	goto dg
cO:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if hi <= hj {
		hk = hj
		goto cP
	}
	b0 = d
	b1 = 1657
	b2 = e
	b3 = hi
	goto f
cQ:
	cl = 0
	t = Fn948(m, d, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t
	hH = 1660
	if t == cl {
		o = d
		p = cl
		q = c
		r = hH
		s = e
		goto b
	}
	qh = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[8])))
	if t != hI {
		goto dh
	}
	aD = 0
	ab = t
g:
	hR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hR {
		goto a5
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hS
	if hS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if aD != 0 {
		goto di
	}
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hT
	hU = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[0])))
	d7 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[9])))
	qw = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, qv, d7, qw)
	a = m.M
	if bl == hT {
		goto dj
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hV {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = hV + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bl
	al = bl
	goto aC
cR:
	p4 = m.Env.PyObject_GetAttr(m, Z, hl)
	a = m.M
	I = p4
	goto cS
aQ:
	qe = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qf = m.G32
	if qe == qf {
		goto dl
	}
	d2 = 0
	bi = I
	hw = b + 332
	hx = -2147483647
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aa
	qg = Fn772(m, bi, hw, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = qg
	Fn746(m, d2)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hy {
		goto a6
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hz
	if hz != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hB {
		goto a7
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hC
	if hC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a7:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if hE == hD {
		o = d
		p = hA
		q = c
		r = ci
		s = e
		goto b
	}
	d3 = 0
	Fn815(m, hE, d3, d3)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	hF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hF {
		goto a8
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = hG
	if hG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	o = d
	p = d3
	q = c
	r = ci
	s = e
	goto b
dl:
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hs {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hs + 1
dn:
	ht = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ht {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ht + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ck
	hu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hu {
		goto a9
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hv
	if hv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	d2 = d1
	bi = ck
	hw = b + 328
	hx = 2
	goto dm
dh:
	hJ = m.G5
	if t == hJ {
		aD = 1
		ab = hJ
		goto g
	}
	qi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qj = m.G33
	if qi != qj {
		goto dp
	}
	d5 = 1
	qk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if qk != d5 {
		aD = d5
		ab = t
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d6 = bj & 32
	hK = int32(uint32(bj)>>2) & 7
	if hK == 1 {
		goto dq
	}
	if hK != 2 {
		goto dr
	}
	if d6 == 0 {
		goto ds
	}
	if bj&64 != 0 {
		goto dt
	}
	hL = 28
du:
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(t+hL))))
	bk = ql
p:
	if bk != 91 {
		aD = d5
		ab = t
		goto g
	}
	aD = 0
	ab = t
	goto g
dp:
	hP = 0
	qt = m.Env.PyObject_RichCompare(m, t, hI, int32(2))
	a = m.M
	hQ = Fn963(m, qt)
	a = m.M
	if hQ < hP {
		o = d
		p = hP
		q = c
		r = hH
		s = e
		goto b
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aD = base.B2i32(hQ == 0)
	ab = qu
	goto g
dr:
	if d6 == 0 {
		goto dv
	}
	if bj&64 != 0 {
		goto dw
	}
	hN = 28
dx:
	hO = t + hN
dy:
	qs = *(*int32)(unsafe.Add(a, uint32(hO)))
	bk = qs
	goto p
ds:
	qp = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(qp))))
	bk = qq
	goto p
dq:
	if d6 == 0 {
		goto dz
	}
	if bj&64 != 0 {
		goto dA
	}
	hM = 28
dB:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(t+hM))))
	bk = qm
	goto p
dt:
	hL = 20
	goto du
dz:
	qn = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(qn))))
	bk = qo
	goto p
dA:
	hM = 20
	goto dB
dv:
	qr = *(*int32)(unsafe.Add(a, uint32(t)+28))
	hO = qr
	goto dy
dw:
	hN = 20
	goto dx
di:
	bm = b + 332
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	d9 = qA
dC:
	ao = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ao == 0 {
		goto dD
	}
	qB = m.G5
	if ao != qB {
		goto dE
	}
dD:
	hY = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if hY != 0 {
		d9 = hY
		goto dC
	}
	ea = 0
	ap = ea
	J = ea
	K = ea
dF:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h1
	h2 = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[0])))
	ec = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[10])))
	qE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, qD, ec, qE)
	a = m.M
	if bn == h1 {
		goto dG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h3 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = h3 + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bn
	ad = bn
dI:
	qI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qJ = m.G32
	if qI == qJ {
		goto dJ
	}
	bo = ad
	h9 = -2147483647
	aE = 0
	ia = bm
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aE
	qK = Fn772(m, bo, ia, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = qK
	if aE == 0 {
		goto T
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ib {
		goto T
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ic
	if ic != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < id {
		goto ba
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ie
	if ie != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ba:
	N = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if N == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(N)+4))
	qL = m.G13
	if ig == qL {
		goto dL
	}
	qM = m.G11
	if ig != qM {
		goto dM
	}
	ih = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ih != 2 {
		bp = ih
		goto bb
	}
	ii = *(*int32)(unsafe.Add(a, uint32(N)+12))
	co = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ij {
		ik = ii
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ij + 1
	qN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ik = qN
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	il = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < il {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = il + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cp
	ee = co
	ef = cp
bc:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ir = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ir {
		goto bd
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = is
	if is != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	aq = ee
	ar = ef
U:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iB {
		goto be
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iC
	if iC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
be:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = iD
	if J == iD {
		goto V
	}
	iE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iE {
		goto V
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iF
	if iF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if ap == 0 {
		goto W
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iG {
		goto W
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iH
	if iH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	if K == 0 {
		k = aq
		f = ar
		goto q
	}
	iI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iI {
		k = aq
		f = ar
		goto q
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iJ
	if iJ != 0 {
		k = aq
		f = ar
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = aq
	f = ar
q:
	rR = m.G5
	rS = m.G14
	rT = m.G26
	kf = base.B2i32(f == rT) | (base.B2i32(f == rS) | base.B2i32(f == rR))
	if kf != 1 {
		goto dP
	}
	rU = m.G26
	ki = base.B2i32(f == rU)
dQ:
	if ki == 0 {
		goto bf
	}
	cJ = 0
	x = Fn948(m, f, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = x
	kj = 1670
	if x == cJ {
		g = k
		h = kj
		i = f
		j = cJ
		goto a
	}
	rV = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[11])))
	if x != kk {
		goto dR
	}
	aK = x
	cK = 1
X:
	ku = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ku {
		goto bg
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kv
	if kv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bg:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cL
	if cK == cL {
		goto bf
	}
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kw
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[3])))
	ah = Fn769(m, sa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ah
	cM = 1671
	if ah == kw {
		g = k
		h = cM
		i = f
		j = cL
		goto a
	}
	sb = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[4])))
	sc = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if ky == 0 {
		goto dS
	}
	sd = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, ah, kx)
	a = m.M
	R = sd
dT:
	if R == 0 {
		g = k
		h = cM
		i = f
		j = cL
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kz {
		goto bh
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kA
	if kA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	sf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	sg = m.G32
	if sf == sg {
		goto dU
	}
	as = R
	cN = 0
	cO = -2147483647
	cP = bm
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cN
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = si
	sj = Fn772(m, as, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn746(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kF {
		goto bi
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kG
	if kG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bi:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if kH == 0 {
		nn = cM
		goto aH
	}
	eL = 0
	Fn815(m, kH, eL, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kI = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kI {
		goto bj
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kJ
	if kJ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	g = k
	h = cM
	i = f
	j = eL
	goto a
dj:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto bk
	}
	qx = m.G20
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_GivenExceptionMatches(m, hW, qy)
	a = m.M
	if qz != 0 {
		goto dV
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hX
	o = d
	p = hX
	q = c
	r = 1661
	s = e
	goto b
bk:
	d8 = Fn783(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d8
	if d8 != 0 {
		al = d8
		goto aC
	}
	o = d
	p = 0
	q = c
	r = 1661
	s = e
	goto b
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dE:
	hZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hZ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = hZ + 1
dW:
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < h0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = h0 + 1
dX:
	qC = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	J = eb
	K = qC
	goto dF
bl:
	if fw == 0 {
		dm = ft
		dn = fu
		do = e
		dp = fv
		dq = fx
		dr = fy
		ds = fz
		goto m
	}
	b4 = ft
	b5 = fu
	b6 = e
	b7 = fv
	b8 = fw
	b9 = fx
	ca = fy
	cb = fz
	goto O
h:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ct == cs {
		goto Z
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iP {
		goto Z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iQ
	if iQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ae
	if ae == cu {
		af = cs
		goto bm
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ek
	iR = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < iR {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = iR + 1
dY:
	bt = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bt
	if bt == 0 {
		af = cs
		goto bm
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iS {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = iS + 1
dZ:
	af = bt
bm:
	iT = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[0])))
	el = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[3])))
	q3 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, q2, el, q3)
	a = m.M
	if bu == 0 {
		goto d0
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iU {
		P = bu
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = iU + 1
	P = bu
bn:
	q7 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[4])))
	q8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if iY == 0 {
		goto d1
	}
	q9 = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, P, iX)
	a = m.M
	v = q9
d2:
	if v != 0 {
		goto d3
	}
	em = 0
	cD = em
	cE = 1668
	cF = P
	cG = em
	cH = em
aa:
	j8 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ap
	if cI == 0 {
		goto ab
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < j9 {
		goto ab
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ka
	if ka != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ab:
	if J == 0 {
		goto ac
	}
	kb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kb {
		goto ac
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kc
	if kc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	if K == 0 {
		goto ad
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kd {
		goto ad
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ke
	if ke != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	ft = 0
	fu = cE
	fv = d
	fw = cF
	fx = cG
	fy = cH
	fz = cD
	goto bl
c:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cr == 0 {
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iN {
		goto h
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iO
	if iO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto h
dG:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto bo
	}
	qF = m.G20
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_GivenExceptionMatches(m, h4, qG)
	a = m.M
	if qH != 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	goto c
bo:
	ed = Fn783(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ed
	if ed == 0 {
		goto c
	}
	ad = ed
	goto dI
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dJ:
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h5 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h5 + 1
d5:
	h6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h6 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h6 + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cn
	h7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h7 {
		goto bp
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h8
	if h8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bp:
	bo = cn
	h9 = 2
	aE = cm
	ia = b + 328
	goto dK
r:
	iL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iL {
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iM
	if iM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
d7:
	if 1073741823 < cq {
		goto r
	}
	iK = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iK
	if iK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto r
dM:
	A = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if A == 0 {
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+320))
	it = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < it {
		goto bq
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = iu
	if iu != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bq:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ei
	qV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	O = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if O == ei {
		iv = ei
		goto d8
	}
	bs = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bs
	if bs != 0 {
		goto d9
	}
	iv = 1
d8:
	iw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iw {
		goto br
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ix
	if ix != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	qW = Fn1035(m)
	a = m.M
	if qW != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iv
	iy = m.G1
	if O != 0 {
		goto eb
	}
	iz = 29282
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy + iz
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, iy+56032, b+192)
	a = m.M
ea:
	if O != 0 {
		goto r
	}
	goto c
ed:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bq
	ip = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ip {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ip + 1
ee:
	br = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = br
	iq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iq {
		ee = bq
		ef = br
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iq + 1
	ee = bq
	ef = br
	goto bc
bb:
	if bp < 3 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	qO = m.G1
	qP = m.G34
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_Format(m, qQ, qO+107293, b+160)
	a = m.M
	goto c
dL:
	im = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if im == 2 {
		goto ed
	}
	bp = im
	goto bb
ef:
	if bp < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bp
	in = m.G1
	if bp == 1 {
		goto eg
	}
	io = 29282
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = in + io
	qS = m.G34
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, in+56032, b+176)
	a = m.M
	goto c
eg:
	io = 107829
	goto eh
d9:
	q0 = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	q1 = Fn1038(m, q0, 2)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	if q1 < 0 {
		goto d7
	}
	if 1073741823 < cq {
		aq = O
		ar = bs
		goto U
	}
	iA = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iA
	if iA != 0 {
		aq = O
		ar = bs
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aq = O
	ar = bs
	goto U
eb:
	iz = 107829
	goto ec
d:
	j7 = 0
	cD = aH
	cE = aI
	cF = j7
	cG = j7
	cH = aJ
	goto aa
bs:
	j6 = 0
	aH = j6
	aI = 1668
	aJ = j6
	goto d
d0:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto ei
	}
	q4 = m.G20
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_GivenExceptionMatches(m, iV, q5)
	a = m.M
	if q6 == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iW = Fn783(m, el)
	a = m.M
	if iW == 0 {
		goto bs
	}
	P = iW
	goto bn
d1:
	ra = m.Env.PyObject_GetAttr(m, P, iX)
	a = m.M
	v = ra
	goto d2
d3:
	iZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iZ {
		goto bt
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i0
	if i0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	G = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if G == v {
		cw = 1
		goto ae
	}
	rb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+84))
	if -1 < rc {
		goto af
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if rd&64 == 0 {
		goto af
	}
	re = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(re)+84))
	if -1 < i1 {
		goto bu
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if rf&64 == 0 {
		goto bu
	}
	i2 = 1
	if G == v {
		bv = i2
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if en == 0 {
		goto ej
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if 1 <= i3 {
		goto ek
	}
	i7 = 0
el:
	cw = i7
ae:
	jf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jf {
		goto bv
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jg
	if jg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bv:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ae == 0 {
		goto bw
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if ro == af {
		goto bw
	}
	rp = m.Env.PyException_SetTraceback(m, ae, af)
	a = m.M
bw:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ae
	if cy == 0 {
		goto ag
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jh {
		goto ag
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ji
	if ji != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ag:
	if cx == 0 {
		goto ah
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jj {
		goto ah
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jk
	if jk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ah:
	if af == 0 {
		goto ai
	}
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto ai
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bx
	if cw != 0 {
		goto em
	}
	aH = 0
	aI = 1667
	aJ = bx
	goto d
af:
	rn = m.Env.PyErr_GivenExceptionMatches(m, G, v)
	a = m.M
	cw = rn
	goto ae
bu:
	if i1&67108864 == 0 {
		goto af
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= er {
		goto en
	}
	ex = 0
bx:
	cw = ex
	goto ae
i:
	i7 = bv
	goto el
ej:
	eq = G
eo:
	if eq == 0 {
		goto ep
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(eq)+128))
	if i6 != v {
		eq = i6
		goto eo
	}
	bv = i2
	goto i
ek:
	eo = en + 16
	ep = i3 + -1
eq:
	i4 = *(*int32)(unsafe.Add(a, uint32(eo)))
	i5 = base.B2i32(i4 == v)
	if i4 == v {
		bv = i5
		goto i
	}
	if ep != 0 {
		eo = eo + 4
		ep = ep + -1
		goto eq
	}
	bv = i5
	goto i
ep:
	rg = m.G23
	bv = base.B2i32(v == rg)
	goto i
en:
	es = v + 16
	i8 = er
er:
	rh = *(*int32)(unsafe.Add(a, uint32(es)))
	if G == rh {
		goto es
	}
	i9 = i8 + -1
	if i9 != 0 {
		es = es + 4
		i8 = i9
		goto er
	}
	et = 0
et:
	aF = *(*int32)(unsafe.Add(a, uint32(v+16+et<<2)))
	ri = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+84))
	if -1 < rj {
		goto j
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if rk&64 == 0 {
		goto j
	}
	cv = 1
	if G == aF {
		bw = cv
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if eu == 0 {
		goto eu
	}
	ja = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if ja < 1 {
		goto j
	}
	ev = eu + 16
	jb = ja
ev:
	rl = *(*int32)(unsafe.Add(a, uint32(ev)))
	if rl == aF {
		bw = cv
		goto k
	}
	jc = jb + -1
	if jc == 0 {
		goto j
	}
	ev = ev + 4
	jb = jc
	goto ev
es:
	ex = 1
	goto bx
k:
	ex = bw
	goto bx
ew:
	bw = 0
	goto k
j:
	je = et + 1
	if je != er {
		et = je
		goto et
	}
	goto ew
eu:
	ew = G
ex:
	if ew == 0 {
		goto ey
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ew)+128))
	if jd != aF {
		ew = jd
		goto ex
	}
	bw = cv
	goto k
ey:
	rm = m.G23
	if aF == rm {
		bw = cv
		goto k
	}
	goto j
em:
	cz = m.G1
	Fn780(m, cz+50297, 1667, cz+2244)
	a = m.M
	Fn941(m, ac, b+324, b+316, b+320)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[0])))
	ey = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[13])))
	rr = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, rq, ey, rr)
	a = m.M
	if by == 0 {
		goto ez
	}
	jn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jn {
		Q = by
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = jn + 1
	Q = by
by:
	rv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rw = m.G32
	if rv == rw {
		goto eA
	}
	bz = Q
	aG = 0
	ju = -2147483647
	jv = bm
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aG
	w = Fn772(m, bz, jv, ju)
	a = m.M
	if aG == 0 {
		goto aj
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jw {
		goto aj
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jx
	if jx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	jy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jy {
		goto bz
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jz
	if jz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bz:
	eB = 0
	bA = 1669
	if w != 0 {
		goto eC
	}
	aH = 0
	aI = bA
	aJ = eB
	goto d
bA:
	aH = 0
	aI = 1669
	aJ = bx
	goto d
ez:
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo == 0 {
		goto eD
	}
	rs = m.G20
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, jo, rt)
	a = m.M
	if ru == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	jp = Fn783(m, ey)
	a = m.M
	if jp == 0 {
		goto bA
	}
	Q = jp
	goto by
eA:
	ez = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jq {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jq + 1
eE:
	jr = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jr {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = jr + 1
eF:
	js = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < js {
		goto bB
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jt
	if jt != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bB:
	bz = ez
	aG = eA
	ju = 2
	jv = b + 328
	goto eB
eC:
	jA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rx = m.G13
	if jA == rx {
		goto eG
	}
	ry = m.G11
	if jA != ry {
		goto eH
	}
	jB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jB != 2 {
		bB = jB
		goto bC
	}
	jC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jD {
		jE = jC
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jD + 1
	rz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	jE = rz
eI:
	eC = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(eC)))
	if jF <= 1073741823 {
		jL = cA
		eF = eC
		jM = jF
		goto bD
	}
	bC = cA
	bD = eC
bE:
	jN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jN {
		bF = bC
		bG = bD
		goto s
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jO
	if jO == 0 {
		jV = bC
		jW = bD
		jX = w
		goto bF
	}
	bF = bC
	bG = bD
s:
	jY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jY {
		goto bG
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jZ
	if jZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bG:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn746(m, rK)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eH
	rL = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn746(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eH
	rM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn746(m, rM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eH
	Fn1040(m, ac, J, ap, K)
	a = m.M
	k = bF
	f = bG
	goto q
bH:
	j1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j1 {
		goto bI
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j2
	if j2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bI:
	j3 = 0
	rN = Fn1035(m)
	a = m.M
	if rN != 0 {
		aH = ag
		aI = bA
		aJ = j3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j0
	j4 = m.G1
	if ag != 0 {
		goto eJ
	}
	j5 = 29282
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j4 + j5
	rO = m.G34
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, j4+56032, b+144)
	a = m.M
	aH = ag
	aI = bA
	aJ = j3
	goto d
bF:
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
	bF = jV
	bG = jW
	goto s
eL:
	jQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jQ {
		goto bJ
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jR
	if jR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bJ:
	rH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(rH)+112))
	ag = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag != 0 {
		goto eM
	}
	j0 = 0
	goto bH
t:
	jP = 0
	cD = jP
	cE = bA
	cF = jP
	cG = w
	cH = cC
	goto aa
eH:
	D = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if D != 0 {
		goto eL
	}
	cC = eB
	goto t
bD:
	*(*int32)(unsafe.Add(a, uint32(eF))) = jM + 1
	bC = jL
	bD = eF
	goto bE
eN:
	cB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	jJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jJ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = jJ + 1
eO:
	eE = *(*int32)(unsafe.Add(a, uint32(w)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741824 <= jK {
		bC = cB
		bD = eE
		goto bE
	}
	jL = cB
	eF = eE
	jM = jK
	goto bD
bC:
	if bB < 3 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rA = m.G1
	rB = m.G34
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+107293, b+112)
	a = m.M
	cC = eB
	goto t
eG:
	jG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jG == 2 {
		goto eN
	}
	bB = jG
	goto bC
eP:
	eD = 0
	if bB < eD {
		cC = eD
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bB
	jH = m.G1
	if bB == 1 {
		goto eQ
	}
	jI = 29282
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jH + jI
	rE = m.G34
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, jH+56032, b+128)
	a = m.M
	cC = eD
	goto t
eQ:
	jI = 107829
	goto eR
eM:
	bE = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bE == 0 {
		j0 = 1
		goto bH
	}
	jS = 0
	rI = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	rJ = Fn1038(m, rI, 2)
	a = m.M
	if !(jS <= rJ) {
		cD = ag
		cE = bA
		cF = bE
		cG = jS
		cH = D
		goto aa
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		bF = ag
		bG = bE
		goto s
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jU
	if jU != 0 {
		bF = ag
		bG = bE
		goto s
	}
	jV = ag
	jW = bE
	jX = D
	goto bF
eJ:
	j5 = 107829
	goto eK
dP:
	kg = 0
	kh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kg <= kh {
		ki = kh
		goto dQ
	}
	g = k
	h = 1670
	i = f
	j = kg
	goto a
bf:
	sl = m.G5
	if e == sl {
		goto bK
	}
	eN = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eN
	eO = 1673
	eP = 0
	if eN == eP {
		g = k
		h = eO
		i = f
		j = eP
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kK {
		kL = eN
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kK + 1
	sm = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kL = sm
eS:
	sn = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	*(*int32)(unsafe.Add(a, uint32(sn))) = e
	kM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+56))
	if kO == 0 {
		goto eT
	}
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+8))
	if kP != 0 {
		goto eU
	}
eT:
	so = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = so
	sp = m.G1
	sq = m.G16
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	if kM != 0 {
		goto eV
	}
	kQ = 48597
eW:
	ss = m.Env.PyErr_Format(m, sr, sp+kQ, b+96)
	a = m.M
	g = k
	h = eO
	i = f
	j = eP
	goto a
dR:
	kl = m.G5
	if x == kl {
		aK = kl
		cK = 0
		goto X
	}
	rW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rX = m.G33
	if rW != rX {
		goto eX
	}
	rY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if rY != 1 {
		goto eY
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eI = bH & 32
	km = int32(uint32(bH)>>2) & 7
	if km == 1 {
		goto eZ
	}
	if km != 2 {
		goto e0
	}
	if eI == 0 {
		goto e1
	}
	if bH&64 != 0 {
		goto e2
	}
	kn = 28
e3:
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(x+kn))))
	bI = rZ
u:
	if bI == 64 {
		kr = 2
		goto e4
	}
eY:
	kr = 3
e4:
	aK = x
	cK = base.B2i32(2 == kr)
	goto X
eX:
	ks = 0
	r7 = m.Env.PyObject_RichCompare(m, x, kk, int32(2))
	a = m.M
	kt = Fn963(m, r7)
	a = m.M
	if kt < ks {
		g = k
		h = kj
		i = f
		j = ks
		goto a
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aK = r8
	cK = kt
	goto X
e0:
	if eI == 0 {
		goto e5
	}
	if bH&64 != 0 {
		goto e6
	}
	kp = 28
e7:
	kq = x + kp
e8:
	r6 = *(*int32)(unsafe.Add(a, uint32(kq)))
	bI = r6
	goto u
e1:
	r3 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(r3))))
	bI = r4
	goto u
eZ:
	if eI == 0 {
		goto e9
	}
	if bH&64 != 0 {
		goto fa
	}
	ko = 28
fb:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(x+ko))))
	bI = r0
	goto u
e2:
	kn = 20
	goto e3
e9:
	r1 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(r1))))
	bI = r2
	goto u
fa:
	ko = 20
	goto fb
e5:
	r5 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	kq = r5
	goto e8
e6:
	kp = 20
	goto e7
dS:
	se = m.Env.PyObject_GetAttr(m, ah, kx)
	a = m.M
	R = se
	goto dT
dU:
	aL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aL
	bJ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kB {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kB + 1
fc:
	kC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kC {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kC + 1
fd:
	eJ = 2
	eK = b + 328
	kD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kD {
		as = bJ
		cN = aL
		cO = eJ
		cP = eK
		goto Y
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kE
	if kE != 0 {
		as = bJ
		cN = aL
		cO = eJ
		cP = eK
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	as = bJ
	cN = aL
	cO = eJ
	cP = eK
	goto Y
bK:
	sw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sx = m.G11
	if sw != sx {
		goto fe
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kU <= cQ {
		goto bL
	}
	if cQ <= kU>>1 {
		goto bL
	}
	kV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kV {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kV + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cQ + 1
	sy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sy+cQ<<2))) = k
v:
	if kf == 0 {
		goto fg
	}
	sC = m.G26
	k1 = base.B2i32(f == sC)
fh:
	if k1 == 0 {
		aS = k
		av = f
		goto w
	}
	cS = 0
	y = Fn948(m, f, cS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = y
	k2 = 1675
	if y == cS {
		g = k
		h = k2
		i = f
		j = cS
		goto a
	}
	sD = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[14])))
	if y != k3 {
		goto fi
	}
	aM = y
	cT = 1
ak:
	ld = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ld {
		goto bM
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = le
	if le != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bM:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lf
	if cT == lf {
		aS = k
		av = f
		goto w
	}
	sR = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[15])))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if lh == 0 {
		goto fj
	}
	sT = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, c, lg)
	a = m.M
	eT = sT
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eT
	bM = 1676
	if eT == 0 {
		nn = bM
		goto aH
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cU
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[3])))
	ai = Fn769(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ai
	if ai == cU {
		g = k
		h = bM
		i = f
		j = cU
		goto a
	}
	sX = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[16])))
	sY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(sY)+72))
	if lj == 0 {
		goto fl
	}
	sZ = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, ai, li)
	a = m.M
	S = sZ
fm:
	if S == 0 {
		g = k
		h = bM
		i = f
		j = cU
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lk {
		goto bN
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ll
	if ll != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s2 = m.G32
	if s1 == s2 {
		goto fn
	}
	at = S
	cV = 0
	cW = -2147483647
	cX = bm
al:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cV
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = s4
	aO = Fn772(m, at, cX, cW)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn746(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	lq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lq {
		goto bO
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lr
	if lr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bO:
	eW = 0
	if aO == eW {
		nk = bM
		nl = eW
		goto aJ
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	s7 = Fn1026(m, s6, aO)
	a = m.M
	if s7 == -1 {
		nh = bM
		ni = aO
		nj = eW
		goto aK
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ls = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ls {
		goto bP
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lt
	if lt != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bP:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eY
	lu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lu {
		goto bQ
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lv
	if lv != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	eZ = 1678
	e0 = 0
	aj = Fn948(m, c, e0, e0)
	a = m.M
	if aj == e0 {
		nk = eZ
		nl = eY
		goto aJ
	}
	s8 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[18])))
	s9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if lx == 0 {
		goto fo
	}
	ta = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, aj, lw)
	a = m.M
	e1 = ta
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e1
	if e1 == 0 {
		nh = eZ
		ni = aj
		nj = eY
		goto aK
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ly {
		goto bR
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lz
	if lz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bR:
	tc = m.G1
	lA = 0
	td = *(*int32)(unsafe.Add(a, uint32(b)+320))
	te = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[19])))
	lB = Fn962(m, td, te)
	a = m.M
	if lB < lA {
		g = k
		h = eZ
		i = f
		j = lA
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	lC = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lC {
		goto bS
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lD
	if lD != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bS:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cY
	if lB == cY {
		goto bT
	}
	e3 = 0
	e4 = Fn948(m, c, e3, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e4
	e5 = 1679
	if e4 == e3 {
		g = k
		h = e5
		i = f
		j = cY
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+56))
	if lF == 0 {
		goto fq
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+8))
	if lG != 0 {
		goto fr
	}
fq:
	tf = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tf
	tg = m.G1
	th = m.G16
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_Format(m, ti, tg+10760, b+80)
	a = m.M
	g = k
	h = e5
	i = f
	j = cY
	goto a
eU:
	kR = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[20])))
	sv = m.T0[kP].(func(*base.Module, int32, int32, int32) int32)(m, k, su, kM)
	a = m.M
	if sv < kR {
		g = k
		h = eO
		i = f
		j = kR
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kS {
		goto bU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kT
	if kT != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto bK
eV:
	kQ = 10760
	goto eW
fe:
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	eR = 0
	cR = m.Env.PyObject_VectorcallMethod(m, sB, b+328, int32(-2147483646), eR)
	a = m.M
	if cR == eR {
		nm = eR
		goto aI
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kX {
		goto v
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kY
	if kY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto v
bL:
	kW = 0
	sz = m.Env.PyList_Append(m, c, k)
	a = m.M
	if kW <= sz {
		goto v
	}
	nm = kW
	goto aI
fg:
	kZ = 0
	k0 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kZ <= k0 {
		k1 = k0
		goto fh
	}
	g = k
	h = 1675
	i = f
	j = kZ
	goto a
bV:
	m8 = 0
	ft = n
	fu = 1682
	fv = l
	fw = au
	fx = m8
	fy = mO
	fz = m8
	goto bl
w:
	fr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fr
	if fr != 0 {
		goto fs
	}
	g = aS
	h = 1684
	i = av
	j = 0
	goto a
fi:
	k4 = m.G5
	if y == k4 {
		aM = k4
		cT = 0
		goto ak
	}
	sE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sF = m.G33
	if sE != sF {
		goto ft
	}
	sG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if sG != 1 {
		goto fu
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eS = bK & 32
	k5 = int32(uint32(bK)>>2) & 7
	if k5 == 1 {
		goto fv
	}
	if k5 != 2 {
		goto fw
	}
	if eS == 0 {
		goto fx
	}
	if bK&64 != 0 {
		goto fy
	}
	k6 = 28
fz:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(y+k6))))
	bL = sH
x:
	if bL == 46 {
		la = 2
		goto fA
	}
fu:
	la = 3
fA:
	aM = y
	cT = base.B2i32(2 == la)
	goto ak
ft:
	lb = 0
	sP = m.Env.PyObject_RichCompare(m, y, k3, int32(2))
	a = m.M
	lc = Fn963(m, sP)
	a = m.M
	if lc < lb {
		g = k
		h = k2
		i = f
		j = lb
		goto a
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aM = sQ
	cT = lc
	goto ak
fw:
	if eS == 0 {
		goto fB
	}
	if bK&64 != 0 {
		goto fC
	}
	k8 = 28
fD:
	k9 = y + k8
fE:
	sO = *(*int32)(unsafe.Add(a, uint32(k9)))
	bL = sO
	goto x
fx:
	sL = *(*int32)(unsafe.Add(a, uint32(y)+28))
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(sL))))
	bL = sM
	goto x
fv:
	if eS == 0 {
		goto fF
	}
	if bK&64 != 0 {
		goto fG
	}
	k7 = 28
fH:
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(y+k7))))
	bL = sI
	goto x
fy:
	k6 = 20
	goto fz
fF:
	sJ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(sJ))))
	bL = sK
	goto x
fG:
	k7 = 20
	goto fH
fB:
	sN = *(*int32)(unsafe.Add(a, uint32(y)+28))
	k9 = sN
	goto fE
fC:
	k8 = 20
	goto fD
fj:
	sU = m.Env.PyObject_GetAttr(m, c, lg)
	a = m.M
	eT = sU
	goto fk
fl:
	s0 = m.Env.PyObject_GetAttr(m, ai, li)
	a = m.M
	S = s0
	goto fm
fn:
	aN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aN
	bN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lm {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = lm + 1
fI:
	ln = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ln {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = ln + 1
fJ:
	eU = 2
	eV = b + 328
	lo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lo {
		at = bN
		cV = aN
		cW = eU
		cX = eV
		goto al
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lp
	if lp != 0 {
		at = bN
		cV = aN
		cW = eU
		cX = eV
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	at = bN
	cV = aN
	cW = eU
	cX = eV
	goto al
fo:
	tb = m.Env.PyObject_GetAttr(m, aj, lw)
	a = m.M
	e1 = tb
	goto fp
bT:
	n = k
	l = f
y:
	tn = m.G26
	if l == tn {
		goto bW
	}
	to = m.G14
	if l == to {
		goto bW
	}
	tp = m.G5
	if l != tp {
		goto fK
	}
bW:
	tq = m.G26
	lM = base.B2i32(l == tq)
fL:
	if lM == 0 {
		aS = n
		av = l
		goto w
	}
	cZ = 0
	u = Fn948(m, l, cZ, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = u
	lN = 1680
	if u == cZ {
		g = n
		h = lN
		i = l
		j = cZ
		goto a
	}
	tr = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[14])))
	if u != lO {
		goto fM
	}
	ak = u
	aP = 0
l:
	lX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lX {
		goto bX
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lY
	if lY != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if aP != 0 {
		aS = n
		av = l
		goto w
	}
	lZ = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[0])))
	e9 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[22])))
	tG = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, tF, e9, tG)
	a = m.M
	if bQ == 0 {
		goto fN
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < l1 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = l1 + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bQ
	aQ = bQ
fP:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tL = m.G11
	if tK != tL {
		goto fQ
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l4 <= c0 {
		goto bY
	}
	if c0 <= l4>>1 {
		goto bY
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l5 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l5 + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c0 + 1
	tM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tM+c0<<2))) = aQ
z:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+320))
	l9 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < l9 {
		goto bZ
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ma
	if ma != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bZ:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mb
	mc = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[0])))
	fd = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[13])))
	tR = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fd, tR)
	a = m.M
	if bR == mb {
		goto fS
	}
	md = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < md {
		H = bR
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = md + 1
	H = bR
b0:
	mg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+56))
	if mh == 0 {
		goto fT
	}
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	if mi != 0 {
		goto fU
	}
fT:
	tV = *(*int32)(unsafe.Add(a, uint32(mg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tV
	tW = m.G1
	tX = m.G16
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_Format(m, tY, tW+72129, b+16)
	a = m.M
	m9 = n
	na = 1682
	nb = e
	nc = l
	nd = b + 316
	ne = H
	goto aN
fr:
	lH = 0
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[23])))
	tm = m.T0[lG].(func(*base.Module, int32, int32, int32) int32)(m, c, tl, e4)
	a = m.M
	if tm < lH {
		g = k
		h = e5
		i = f
		j = lH
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	lI = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lI {
		goto b1
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lJ
	if lJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto bT
fK:
	lK = 0
	lL = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if lK <= lL {
		lM = lL
		goto fL
	}
	g = n
	h = 1680
	i = l
	j = lK
	goto a
fM:
	e7 = 1
	lP = m.G5
	if u == lP {
		ak = lP
		aP = e7
		goto l
	}
	ts = *(*int32)(unsafe.Add(a, uint32(u)+4))
	tt = m.G33
	if ts != tt {
		goto fV
	}
	tu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if tu != 1 {
		ak = u
		aP = e7
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e8 = bO & 32
	lQ = int32(uint32(bO)>>2) & 7
	if lQ == 1 {
		goto fW
	}
	if lQ != 2 {
		goto fX
	}
	if e8 == 0 {
		goto fY
	}
	if bO&64 != 0 {
		goto fZ
	}
	lR = 28
f0:
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(u+lR))))
	bP = tv
A:
	if bP != 46 {
		ak = u
		aP = e7
		goto l
	}
	ak = u
	aP = 0
	goto l
fV:
	lV = 0
	tD = m.Env.PyObject_RichCompare(m, u, lO, int32(2))
	a = m.M
	lW = Fn963(m, tD)
	a = m.M
	if lW < lV {
		g = n
		h = lN
		i = l
		j = lV
		goto a
	}
	tE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ak = tE
	aP = base.B2i32(lW == 0)
	goto l
fX:
	if e8 == 0 {
		goto f1
	}
	if bO&64 != 0 {
		goto f2
	}
	lT = 28
f3:
	lU = u + lT
f4:
	tC = *(*int32)(unsafe.Add(a, uint32(lU)))
	bP = tC
	goto A
fY:
	tz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(tz))))
	bP = tA
	goto A
fW:
	if e8 == 0 {
		goto f5
	}
	if bO&64 != 0 {
		goto f6
	}
	lS = 28
f7:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(u+lS))))
	bP = tw
	goto A
fZ:
	lR = 20
	goto f0
f5:
	tx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(tx))))
	bP = ty
	goto A
f6:
	lS = 20
	goto f7
f1:
	tB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	lU = tB
	goto f4
f2:
	lT = 20
	goto f3
fN:
	l2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l2 == 0 {
		goto b2
	}
	tH = m.G20
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_GivenExceptionMatches(m, l2, tI)
	a = m.M
	if tJ != 0 {
		goto f8
	}
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l3
	g = n
	h = 1681
	i = l
	j = l3
	goto a
b2:
	fa = Fn783(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fa
	if fa != 0 {
		aQ = fa
		goto fP
	}
	g = n
	h = 1681
	i = l
	j = 0
	goto a
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
fQ:
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	fb = 0
	c1 = m.Env.PyObject_VectorcallMethod(m, tP, b+328, int32(-2147483646), fb)
	a = m.M
	if c1 == fb {
		ng = fb
		goto aL
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < l7 {
		goto z
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = l8
	if l8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto z
bY:
	l6 = 0
	tN = m.Env.PyList_Append(m, c, aQ)
	a = m.M
	if l6 <= tN {
		goto z
	}
	ng = l6
	goto aL
fS:
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto f9
	}
	tS = m.G20
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.Env.PyErr_GivenExceptionMatches(m, me, tT)
	a = m.M
	if tU == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f9:
	mf = Fn783(m, fd)
	a = m.M
	if mf == 0 {
		goto aM
	}
	H = mf
	goto b0
fU:
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[24])))
	fe = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, l, t1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fe
	if fe == 0 {
		dg = n
		dh = 1682
		di = e
		dj = l
		dk = H
		dl = 0
		goto n
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t3 = m.G32
	if t2 == t3 {
		goto ga
	}
	aR = 0
	mn = -2147483647
	bS = H
	mo = bm
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR
	t4 = Fn772(m, bS, mo, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t4
	if aR == 0 {
		goto am
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mp {
		goto am
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mq
	if mq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mr = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < mr {
		goto b3
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ms
	if ms != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	mt = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mt {
		goto b4
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mu
	if mu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
b4:
	bT = 1682
	c2 = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if T == c2 {
		g = n
		h = bT
		i = l
		j = c2
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	t5 = m.G13
	if mv == t5 {
		goto gc
	}
	t6 = m.G11
	if mv != t6 {
		goto gd
	}
	mw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if mw != 2 {
		bU = mw
		goto b5
	}
	mx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < my {
		mz = mx
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = my + 1
	t7 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	mz = t7
ge:
	fj = *(*int32)(unsafe.Add(a, uint32(mz)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < mA {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = mA + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fj
	fm = fi
b6:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mG = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mG {
		goto b7
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mH
	if mH != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	B = fm
an:
	mS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mS {
		goto b8
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mT
	if mT != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b8:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mU {
		goto b9
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mV
	if mV != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	uj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uk = m.G11
	if uj != uk {
		goto gg
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mW <= c4 {
		goto ca
	}
	if c4 <= mW>>1 {
		goto ca
	}
	mX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mX {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = mX + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c4 + 1
	ul = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ul+c4<<2))) = B
gi:
	n = B
	l = bV
	goto y
ga:
	ff = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(H)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mj {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = mj + 1
gj:
	mk = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < mk {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = mk + 1
gk:
	ml = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ml {
		goto cb
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mm
	if mm != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cb:
	aR = fg
	mn = 2
	bS = ff
	mo = b + 328
	goto gb
cc:
	aU = bV
	aV = B
	aW = c
	aX = m4
	aY = e
	aZ = m5
	a0 = 0
	goto e
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mL
	m2 = m.G1
	if au != 0 {
		goto gm
	}
	m3 = 29282
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m2 + m3
	up = m.G34
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = m.Env.PyErr_Format(m, uq, m2+56032, b+64)
	a = m.M
	goto bV
gd:
	E = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if E == 0 {
		g = n
		h = bT
		i = l
		j = c2
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mI = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mI {
		goto cd
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mJ
	if mJ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cd:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fp
	uf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(uf)+112))
	au = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if au == fp {
		mL = fp
		goto gp
	}
	mK = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mK
	if mK != 0 {
		goto gq
	}
	mL = 1
gp:
	mM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mM {
		goto ce
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mN
	if mN != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ce:
	mO = 0
	ug = Fn1035(m)
	a = m.M
	if ug == mO {
		goto gl
	}
	goto bV
gr:
	c3 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mE {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = mE + 1
gs:
	fl = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fl
	mF = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mF {
		fm = c3
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = mF + 1
	fm = c3
	goto b6
b5:
	if bU < 3 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	t8 = m.G1
	t9 = m.G34
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, t8+107293, b+32)
	a = m.M
	g = n
	h = bT
	i = l
	j = c2
	goto a
gc:
	mB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if mB == 2 {
		goto gr
	}
	bU = mB
	goto b5
gt:
	fk = 0
	if bU < fk {
		g = n
		h = bT
		i = l
		j = fk
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU
	mC = m.G1
	if bU == 1 {
		goto gu
	}
	mD = 29282
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC + mD
	uc = m.G34
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_Format(m, ud, mC+56032, b+48)
	a = m.M
	g = n
	h = bT
	i = l
	j = fk
	goto a
gu:
	mD = 107829
	goto gv
gq:
	mP = 0
	uh = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	ui = Fn1038(m, uh, 2)
	a = m.M
	if !(mP <= ui) {
		b4 = n
		b5 = 1682
		b6 = e
		b7 = l
		b8 = au
		b9 = E
		ca = 0
		cb = mP
		goto O
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mQ {
		B = au
		goto an
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mR
	if mR != 0 {
		B = au
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	B = au
	goto an
gg:
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	mZ = 0
	c5 = m.Env.PyObject_VectorcallMethod(m, uo, b+328, int32(-2147483646), mZ)
	a = m.M
	if c5 != 0 {
		goto gw
	}
	m4 = 1683
	m5 = mZ
	goto cc
ca:
	mY = 0
	um = m.Env.PyList_Append(m, c, B)
	a = m.M
	if mY <= um {
		n = B
		l = bV
		goto y
	}
	m4 = 1683
	m5 = mY
	goto cc
gw:
	m0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < m0 {
		n = B
		l = bV
		goto y
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = m1
	if m1 != 0 {
		n = B
		l = bV
		goto y
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	goto gi
gm:
	m3 = 107829
	goto gn
fs:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m6 {
		fs = fr
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m6 + 1
	us = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fs = us
gx:
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = c
	m7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= m7 {
		fQ = aS
		de = av
		df = fs
		goto Q
	}
	ol = m7
	om = aS
	fP = av
	goto aw
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	no = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < no {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = no + 1
gy:
	np = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < np {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = np + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c7
	nq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nq {
		goto cf
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nr
	if nr != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cf:
	aT = c6
	ns = b + 328
	bW = c7
	nt = 2
	goto cJ
cL:
	F = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if F == 0 {
		o = d
		p = c8
		q = c
		r = aw
		s = e
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	nM = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nM {
		goto cg
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nN
	if nN != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
cg:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fF
	uG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(uG)+112))
	db = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = db
	if db == fF {
		nO = fF
		goto gA
	}
	fH = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fH
	if fH != 0 {
		goto gB
	}
	nO = 1
gA:
	nP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nP {
		goto ch
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nQ
	if nQ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ch:
	nR = 0
	uH = Fn1035(m)
	a = m.M
	if uH != 0 {
		o = d
		p = nR
		q = c
		r = aw
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = nO
	nS = m.G1
	if db != 0 {
		goto gC
	}
	nT = 29282
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nS + nT
	uI = m.G34
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, nS+56032, b+256)
	a = m.M
	o = d
	p = nR
	q = c
	r = aw
	s = e
	goto b
gE:
	bY = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bY
	nI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nI {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = nI + 1
gF:
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bZ
	nJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nJ {
		fB = bY
		fC = bZ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nJ + 1
	fB = bY
	fC = bZ
	goto aF
aE:
	if bX < 3 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	uz = m.G1
	uA = m.G34
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_Format(m, uB, uz+107293, b+224)
	a = m.M
	o = d
	p = c8
	q = c
	r = aw
	s = e
	goto b
cK:
	nF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if nF == 2 {
		goto gE
	}
	bX = nF
	goto aE
gG:
	fA = 0
	if bX < fA {
		o = d
		p = fA
		q = c
		r = aw
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bX
	nG = m.G1
	if bX == 1 {
		goto gH
	}
	nH = 29282
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nG + nH
	uD = m.G34
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = m.Env.PyErr_Format(m, uE, nG+56032, b+240)
	a = m.M
	o = d
	p = fA
	q = c
	r = aw
	s = e
	goto b
gH:
	nH = 107829
	goto gI
gB:
	nU = 0
	uL = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	uM = Fn1038(m, uL, 2)
	a = m.M
	if nU <= uM {
		goto cH
	}
	nV = d
	nW = nU
	nX = 1661
	nY = e
	nZ = F
	goto aB
gC:
	nT = 107829
	goto gD
az:
	uY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uZ = m.G11
	if uY != uZ {
		goto gJ
	}
	oe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oe <= dc {
		goto ci
	}
	if dc <= oe>>1 {
		goto ci
	}
	of = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < of {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = of + 1
gK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc + 1
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(u0+dc<<2))) = z
B:
	fN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fN
	if fN != 0 {
		goto gL
	}
	g = z
	h = 1665
	i = V
	j = 0
	goto a
cE:
	ob = 0
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[20])))
	uX = m.T0[n9].(func(*base.Module, int32, int32, int32) int32)(m, z, uW, n6)
	a = m.M
	if uX < ob {
		g = z
		h = fJ
		i = V
		j = ob
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	oc = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < oc {
		goto cj
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = od
	if od != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto az
cF:
	oa = 10760
	goto cG
gJ:
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	fM = 0
	dd = m.Env.PyObject_VectorcallMethod(m, u3, b+328, int32(-2147483646), fM)
	a = m.M
	if dd == fM {
		on = fM
		goto av
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < oh {
		goto B
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = oi
	if oi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	goto B
ci:
	og = 0
	u1 = m.Env.PyList_Append(m, c, z)
	a = m.M
	if og <= u1 {
		goto B
	}
	on = og
	goto av
gL:
	oj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oj {
		fO = fN
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oj + 1
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fO = u4
gM:
	*(*int32)(unsafe.Add(a, uint32(fO)+16)) = c
	ok = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= ok {
		fQ = z
		de = V
		df = fO
		goto Q
	}
	ol = ok
	om = z
	fP = V
	goto aw
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n4, b, d4, n5, d5, d6, gb, d7, gc, d8, gd, d9, ge, n6, n7, gf int32
	var n8, cF, gg, ea, gh, n9, gi, oa, gj, eb, gk, ob, cG, gl, ec, oc int32
	var cH, od, oe, of, cI, gm, gn, ba, cJ, gp, gq, cK, gr, gs, gt, cL int32
	var gu, ed, ee, ef, eg, gv, og, cM, gw, eh, oh, gx, oi, gy, ei, oj int32
	var cN, gz, cO, al, cP, g, gA, gB, gC, ok, ol, cQ, gD, gE, bb, om int32
	var gF, gG, gH, on, oo, op, cR, gI, gJ, cS, gK, gL, cT, gM, gN, gO int32
	var gP, gQ, oq, or, gR, os, gS, ot, ou, ej, ov, ow, gT, ox, gU, oy int32
	var G, oz, gV, gW, oA, oB, oC, oD, gX, ek, oE, el, gY, oF, oG, cU int32
	var gZ, g0, D, g1, oH, em, oI, bG, g2, g3, oJ, oK, oL, g4, H, oM int32
	var g5, oN, g6, oO, oP, ao, g7, K, oQ, g8, oR, g9, oS, oT, bc, L int32
	var oU, oV, en, eo, ha, hb, hc, hd, bd, he, hf, bH, c, hg, hh, hi int32
	var hj, hk, hl, hm, hn, oW, be, oX, oY, oZ, o0, ho, o1, hp, o2, o3 int32
	var C, ep, ap, hq, o4, o5, hr, hs, ht, hu, hv, eq, cV, bf, o6, hw int32
	var er, bI, o7, es, cW, cX, cY, hx, n, cZ, bJ, hy, bg, et, p, bK int32
	var f, r, i, j, k, h, o, s, N, o8, o9, hz, pa, eu, hA, ev int32
	var hB, hC, ew, ex, hD, hE, pb, pc, pd, hF, hG, pe, hH, pf, hI, pg int32
	var ph, I, pi, pj, pk, pl, hJ, hK, ey, hL, hM, hN, hO, ez, pm, pn int32
	var c0, hP, hQ, hR, hS, hT, po, pp, hU, A, hV, hW, pq, pr, am, ps int32
	var hX, pt, hY, pu, pv, R, hZ, h0, pw, px, eA, eB, h1, h2, h3, h4 int32
	var bL, eC, h5, h6, O, h7, h8, py, pz, pA, pB, h9, ia, ib, ic, id int32
	var ie, pC, pD, P, pE, bh, ig, pF, pG, ih, an, ii, ij, ik, pH, pI int32
	var il, pJ, pK, pL, pM, pN, pO, eD, eE, im, in, io, ip, eF, iq, ir int32
	var bM, bN, is, it, iu, iv, iw, ix, iy, iz, c1, c2, iA, v, bO, iB int32
	var pP, pQ, iC, iD, c3, iE, pR, iF, eG, iG, iH, bP, pS, pT, pU, pV int32
	var iI, iJ, iK, pW, pX, pY, c4, iL, eH, iM, iN, eI, iO, bQ, bR, iP int32
	var iQ, E, iR, iS, pZ, eJ, aq, bS, iT, p0, p1, iU, iV, iW, iX, iY int32
	var d, e, iZ, i0, i1, i2, p2, p3, p4, p5, p6, i3, i4, i5, i6, i7 int32
	var i8, eK, bT, i9, p7, p8, S, ja, jb, jc, jd, bU, l, je, jf, jg int32
	var eL, p9, jh, qa, bV, qb, qc, eM, qd, qe, qf, T, qg, qh, qi, qj int32
	var qk, eN, ji, jj, jk, ql, bW, jl, jm, qm, qn, qo, qp, jn, jo, jp int32
	var jq, jr, eO, eP, qq, js, qr, bX, qs, qt, eQ, qu, qv, qw, U, qx int32
	var qy, qz, qA, qB, eR, jt, ju, jv, qC, bY, jw, jx, qD, qE, qF, qG int32
	var jy, jz, jA, jB, jC, jD, jE, qH, qI, c5, jF, jG, jH, jI, jJ, jK int32
	var eS, eT, qJ, jL, qK, bZ, qL, qM, eU, qN, qO, qP, V, qQ, qR, qS int32
	var qT, qU, eV, jM, jN, jO, qV, b0, jP, jQ, jR, jS, qW, qX, c6, jT int32
	var jU, jV, jW, jX, jY, c7, u, qY, qZ, q0, q1, jZ, j0, j1, j2, j3 int32
	var b1, eW, q2, q3, W, j4, j5, j6, j7, b2, w, j8, j9, ka, kb, kc int32
	var q4, kd, q5, ke, kf, kg, kh, q6, q7, t, ki, kj, c8, q8, kk, kl int32
	var q9, ra, rb, rc, km, kn, rd, ko, c9, kp, eX, re, b3, kq, kr, rf int32
	var rg, da, ks, kt, ku, kv, rh, kw, kx, ky, kz, ri, db, kA, kB, rj int32
	var kC, kD, kE, kF, kG, kH, rk, rl, rm, rn, ro, rp, rq, rr, rs, F int32
	var kI, rt, ru, kJ, kK, kL, kM, kN, rv, dc, rw, kO, rx, ry, eY, dd int32
	var de, df, kP, dg, b4, y, J, B, z, x, rz, rA, kQ, rB, eZ, kR int32
	var e0, kS, kT, e1, e2, kU, kV, rC, rD, rE, rF, kW, kX, kY, rG, rH int32
	var kZ, k0, rI, rJ, dh, k1, k2, rK, k3, rL, e3, k4, rM, rN, k5, k6 int32
	var k7, k8, k9, la, lb, lc, q, bi, ld, le, lf, lg, rO, rP, di, lh int32
	var li, rQ, b5, lj, lk, rR, ll, rS, lm, rT, rU, bj, rV, ln, lo, rW int32
	var lp, rX, lq, rY, lr, rZ, r0, ar, r1, ls, lt, r2, r3, bk, lu, lv int32
	var r4, r5, r6, r7, b6, lw, lx, ly, lz, r8, r9, dj, lA, lB, lC, lD int32
	var lE, lF, sa, lG, lH, lI, lJ, sb, sc, as, lK, lL, sd, lM, lN, lO int32
	var se, lP, sf, lQ, e4, sg, sh, b7, lR, b8, lS, lT, si, sj, bl, lU int32
	var lV, sk, lW, lX, lY, sl, sm, dk, lZ, l4, sn, l5, l6, l7, l8, l9 int32
	var ma, so, sp, sq, sr, ss, st, mb, mc, md, me, mf, mg, mh, mi, mj int32
	var mk, ml, mm, mn, bm, mo, mp, mq, mr, ms, mt, dl, dm, dn, mu, mv int32
	var mw, mx, e5, e6, e7, e8, e9, fa, fb, fc, fd, do, dp, dq, fe, ff int32
	var bn, bo, fg, bp, bq, br, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, mK, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, fI, mL, mM, mN int32
	var mO, mP, su, mQ, mR, sv, sw, sx, mS, mT, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, X, Q, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, m6, m7, m8, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, m9, na, cn, co, cp, aY, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, nb, nc, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, nd, ne, dH, aZ, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, nf, ng, fY, fZ, f0, f1, f2 int32
	var nh, f3, f4, f5, f6, f7, f8, f9, ga, ni, nj, nk, nl, nm, nn, no int32
	var np, nq, nr, ns, nt, nu, nv, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, nw, nx, a0, a1, dV, dW, dX, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var nK, nL, nM, nN, nO, nP, nQ, nR, dY, dZ, nS, ak, cB, cC, nT, nU int32
	var d0, nV, nW, d1, nX, nY, d2, nZ, n0, d3, n1, n2, cD, cE int32
	var n3, sy, sz int64
	var sA float64
	_, _, _, _, _, _, _, _, _ = of, om, op, pM, pV, pY, ro, ss, sx
	n4 = m.G0
	b = n4 - 208
	m.G0 = b
	n3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n3
	d4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n5
	sy = *(*int64)(unsafe.Add(a, uint32(d4)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(d4)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sz
	if l3 == 0 {
		goto at
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d5 < 0 {
		goto F
	}
	if d5 == 0 {
		goto at
	}
	switch l2 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ca
	default:
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 73836
	om = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto cc
	}
	gF = bb + 7868
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gF
	if l2 < 1 {
		goto ce
	}
	gG = 4
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	if l2 < 1 {
		goto cg
	}
	gH = bb + 29282
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gH
	on = m.G16
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, bb+107209, b)
	a = m.M
k:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cR == 0 {
		goto G
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gI {
		goto G
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gJ
	if gJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
G:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cS == 0 {
		goto H
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gK {
		goto H
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = gL
	if gL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
H:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cT == 0 {
		goto I
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gM {
		goto I
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = gN
	if gN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
I:
	gO = m.G1
	Fn2071(m, gO+73816, 318, gO+2406)
	a = m.M
	cD = b
	cE = 0
l:
	m.G0 = cD + 208
	return cE
ay:
	if cB == 0 {
		goto J
	}
	nT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nT {
		goto J
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nU
	if nU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
J:
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)+160))
	if d0 == 0 {
		goto K
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nV {
		goto K
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nW
	if nW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)+164))
	if d1 == 0 {
		goto L
	}
	nX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < nX {
		goto L
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = nY
	if nY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(ak)+168))
	if d2 == 0 {
		goto M
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nZ {
		goto M
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = n0
	if n0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if d3 == 0 {
		cD = ak
		cE = cC
		goto l
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < n1 {
		cD = ak
		cE = cC
		goto l
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = n2
	if n2 != 0 {
		cD = ak
		cE = cC
		goto l
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	cD = ak
	cE = cC
	goto l
m:
	nS = m.G1
	Fn2071(m, nS+73816, dY, nS+2406)
	a = m.M
	ak = b
	cB = dZ
	cC = 0
	goto ay
ci:
	gP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gP {
		goto az
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gQ
	if gQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
az:
	oq = m.G5
	if al != oq {
		G = al
		goto aA
	}
	or = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[28])))
	os = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if gS == 0 {
		goto cj
	}
	ot = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, g, gR)
	a = m.M
	ej = ot
ck:
	ov = m.G5
	if ej != 0 {
		goto cl
	}
	dY = 353
	dZ = ov
	goto m
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gA {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gA + 1
cm:
	gB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gB {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gB + 1
cn:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gC
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	cQ = m.Env.PyObject_VectorcallMethod(m, ol, b+176, int32(-2147483647), gC)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto aB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gE
	if gE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	if cQ != 0 {
		goto ci
	}
	dY = 351
	dZ = al
	goto m
at:
	ba = 0
	switch l2 + -1 {
	case 0:
		ed = ba
		ee = ba
		ef = ba
		goto aC
	case 1:
		gs = ba
		gt = ba
		goto aD
	case 2:
		gq = ba
		goto aE
	case 3:
		goto co
	default:
		goto cb
	}
F:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cI == 0 {
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gm {
		goto k
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gn
	if gn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto k
au:
	n6 = m.G1
	n7 = Fn2161(m, l3, l1+l2<<2, b+176, b+160, l2, d5, n6+73836)
	a = m.M
	if n7 < 0 {
		goto F
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gf != 0 {
		ea = gf
		goto cp
	}
	n8 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[30])))
	gg = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gg {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gg + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	ea = cF
cp:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gh != 0 {
		eb = gh
		goto cr
	}
	n9 = m.G5
	gi = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < gi {
		goto cs
	}
	oa = m.G5
	*(*int32)(unsafe.Add(a, uint32(oa))) = gi + 1
cs:
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gj
	eb = gj
cr:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gk != 0 {
		ec = gk
		goto ct
	}
	ob = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[31])))
	gl = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gl {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gl + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	ec = cG
ct:
	if l2 != 0 {
		cO = ea
		al = eb
		cP = ec
		goto n
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if oc != 0 {
		cO = ea
		al = eb
		cP = ec
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH + 73836
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH + 107829
	od = m.G16
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, cH+107209, b+128)
	a = m.M
	goto F
av:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ge = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ge {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = ge + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d9
	goto au
aw:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gd {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = gd + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	goto av
ax:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < gc {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = gc + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	goto aw
ca:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gb {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gb + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	goto ax
aC:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	gv = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < gv {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = gv + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eg
	if ed != 0 {
		eh = ed
		goto cA
	}
	og = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[30])))
	gw = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gw {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gw + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	eh = cM
cA:
	if ee != 0 {
		ei = ee
		goto cC
	}
	oh = m.G5
	gx = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < gx {
		goto cD
	}
	oi = m.G5
	*(*int32)(unsafe.Add(a, uint32(oi))) = gx + 1
cD:
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gy
	ei = gy
cC:
	if ef != 0 {
		cO = eh
		al = ei
		cP = ef
		goto n
	}
	oj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[31])))
	gz = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gz {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gz + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cN
	cO = eh
	al = ei
	cP = cN
	goto n
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gu {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gu + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	ed = cL
	ee = gs
	ef = gt
	goto aC
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gr {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gr + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	gs = cK
	gt = gq
	goto aD
co:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gp {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gp + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cJ
	gq = cJ
	goto aE
cc:
	gF = bb + 8549
	goto cd
ce:
	gG = 1
	goto cf
cg:
	gH = bb + 107829
	goto ch
aA:
	oz = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[32])))
	if G == gV {
		goto aF
	}
	gW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oA = m.G27
	if gW != oA {
		goto cI
	}
	oB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ek = oB & 1
aG:
	if ek != 0 {
		goto aF
	}
	D = G
N:
	g1 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[33])))
	em = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[34])))
	oI = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, oH, em, oI)
	a = m.M
	if bG == 0 {
		goto cJ
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g2 {
		H = bG
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = g2 + 1
	H = bG
aH:
	oM = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[35])))
	oN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if g6 == 0 {
		goto cK
	}
	oO = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, g, g5)
	a = m.M
	ao = oO
cL:
	g7 = 0
	if ao != 0 {
		goto cM
	}
	K = 0
	fh = K
	fi = g7
	fj = H
	fk = 359
	fl = K
	fm = K
	fn = K
	fo = K
	fp = K
	fq = K
	fr = K
	fs = K
	ft = K
aI:
	fu = fh
	fv = fi
	fw = fj
	fx = 0
	fy = fk
	fz = fl
	fA = fm
	fB = fn
	fC = fo
	fD = fp
	fE = fq
	fF = fr
	fG = fs
	fH = ft
aJ:
	mK = 0
	aI = fu
	aJ = mK
	aK = fv
	aL = fw
	aM = fx
	aN = fy
	aO = fz
	aP = fA
	aQ = fB
	aR = fC
	aS = fD
	aT = fE
	aU = fF
	aV = fG
	aW = fH
	aX = mK
o:
	m9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m9 {
		cn = aI
		co = aJ
		cp = aK
		aY = aM
		cq = aN
		cr = aO
		cs = aP
		ct = aQ
		cu = aR
		cv = aS
		cw = aT
		cx = aU
		cy = aV
		cz = aW
		cA = aX
		goto O
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = na
	if na != 0 {
		cn = aI
		co = aJ
		cp = aK
		aY = aM
		cq = aN
		cr = aO
		cs = aP
		ct = aQ
		cu = aR
		cv = aS
		cw = aT
		cx = aU
		cy = aV
		cz = aW
		cA = aX
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	cn = aI
	co = aJ
	cp = aK
	aY = aM
	cq = aN
	cr = aO
	cs = aP
	ct = aQ
	cu = aR
	cv = aS
	cw = aT
	cx = aU
	cy = aV
	cz = aW
	cA = aX
O:
	if aY == 0 {
		goto P
	}
	nb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nb {
		goto P
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nc
	if nc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if cA == 0 {
		dH = cn
		aZ = co
		dI = b
		dJ = cp
		dK = D
		dL = cq
		dM = cr
		dN = cs
		dO = ct
		dP = cu
		dQ = cv
		dR = cw
		dS = cx
		dT = cy
		dU = cz
		goto Q
	}
	dr = cn
	ds = co
	dt = b
	du = cp
	dv = D
	dw = cq
	dx = cr
	dy = cs
	dz = ct
	dA = cu
	dB = cv
	dC = cw
	dD = cx
	dE = cy
	dF = cz
	dG = cA
cN:
	nd = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nd {
		dH = dr
		aZ = ds
		dI = dt
		dJ = du
		dK = dv
		dL = dw
		dM = dx
		dN = dy
		dO = dz
		dP = dA
		dQ = dB
		dR = dC
		dS = dD
		dT = dE
		dU = dF
		goto Q
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ne
	if ne != 0 {
		dH = dr
		aZ = ds
		dI = dt
		dJ = du
		dK = dv
		dL = dw
		dM = dx
		dN = dy
		dO = dz
		dP = dA
		dQ = dB
		dR = dC
		dS = dD
		dT = dE
		dU = dF
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	dH = dr
	aZ = ds
	dI = dt
	dJ = du
	dK = dv
	dL = dw
	dM = dx
	dN = dy
	dO = dz
	dP = dA
	dQ = dB
	dR = dC
	dS = dD
	dT = dE
	dU = dF
Q:
	if aZ == 0 {
		goto R
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nf {
		goto R
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ng
	if ng != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	fY = dH
	fZ = dU
	f0 = dI
	f1 = dJ
	f2 = dK
	nh = dL
	f3 = dM
	f4 = dO
	f5 = dR
	f6 = dS
	f7 = dT
	f8 = dN
	f9 = dQ
	ga = dP
cO:
	ni = m.G1
	Fn2071(m, ni+73816, nh, ni+2406)
	a = m.M
	nj = 0
	if f1 != 0 {
		bs = fY
		bt = fZ
		bu = f0
		bv = f1
		bw = nj
		bx = f2
		by = f3
		bz = f4
		bA = f5
		bB = f6
		bC = f7
		bD = f8
		bE = f9
		bF = ga
		goto p
	}
	a0 = fY
	a1 = fZ
	dV = f0
	dW = nj
	dX = f2
	a2 = f3
	a3 = f4
	a4 = f5
	a5 = f6
	a6 = f7
	a7 = f8
	a8 = f9
	a9 = ga
S:
	if a2 == 0 {
		goto T
	}
	ny = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ny {
		goto T
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nz
	if nz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
T:
	if a0 == 0 {
		goto U
	}
	nA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nA {
		goto U
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nB
	if nB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	if a7 == 0 {
		goto V
	}
	nC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nC {
		goto V
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nD
	if nD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
V:
	if a3 == 0 {
		goto W
	}
	nE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nE {
		goto W
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nF
	if nF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
W:
	if a9 == 0 {
		goto X
	}
	nG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nG {
		goto X
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nH
	if nH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
X:
	if a8 == 0 {
		goto Y
	}
	nI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nI {
		goto Y
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nJ
	if nJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	if a4 == 0 {
		goto Z
	}
	nK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nK {
		goto Z
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = nL
	if nL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	if a5 == 0 {
		goto aa
	}
	nM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < nM {
		goto aa
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nN
	if nN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if a6 == 0 {
		goto ab
	}
	nO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nO {
		goto ab
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nP
	if nP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ab:
	if a1 == 0 {
		goto ac
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nQ {
		goto ac
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nR
	if nR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ac:
	ak = dV
	cB = dX
	cC = dW
	goto ay
cj:
	ou = m.Env.PyObject_GetAttr(m, g, gR)
	a = m.M
	ej = ou
	goto ck
cl:
	ow = m.G5
	gT = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < gT {
		goto aK
	}
	ox = m.G5
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = gU
	if gU != 0 {
		goto aK
	}
	oy = m.G5
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
aK:
	G = ej
	goto aA
aF:
	oE = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[36])))
	gY = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gY {
		cU = el
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gY + 1
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[36])))
	cU = oG
cP:
	gZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gZ {
		D = cU
		goto N
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g0
	if g0 != 0 {
		D = cU
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	D = cU
	goto N
cI:
	oC = m.G25
	if gW == oC {
		sA = *(*float64)(unsafe.Add(a, uint32(G)+8))
		ek = base.F64_eq(sA, float64(0))
		goto aG
	}
	oD = m.Env.PyObject_RichCompare(m, G, gV, int32(2))
	a = m.M
	gX = Fn2173(m, oD)
	a = m.M
	if 0 <= gX {
		ek = gX
		goto aG
	}
	dY = 357
	dZ = G
	goto m
ad:
	dY = 359
	dZ = D
	goto m
cJ:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cQ
	}
	oJ = m.G20
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, g3, oK)
	a = m.M
	if oL == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	g4 = Fn2074(m, em)
	a = m.M
	if g4 == 0 {
		goto ad
	}
	H = g4
	goto aH
cK:
	oP = m.Env.PyObject_GetAttr(m, g, g5)
	a = m.M
	ao = oP
	goto cL
p:
	nw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nw {
		a0 = bs
		a1 = bt
		dV = bu
		dW = bw
		dX = bx
		a2 = by
		a3 = bz
		a4 = bA
		a5 = bB
		a6 = bC
		a7 = bD
		a8 = bE
		a9 = bF
		goto S
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nx
	if nx != 0 {
		a0 = bs
		a1 = bt
		dV = bu
		dW = bw
		dX = bx
		a2 = by
		a3 = bz
		a4 = bA
		a5 = bB
		a6 = bC
		a7 = bD
		a8 = bE
		a9 = bF
		goto S
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	a0 = bs
	a1 = bt
	dV = bu
	dW = bw
	dX = bx
	a2 = by
	a3 = bz
	a4 = bA
	a5 = bB
	a6 = bC
	a7 = bD
	a8 = bE
	a9 = bF
	goto S
aL:
	nv = m.G1
	Fn2071(m, nv+73816, nl, nv+2406)
	a = m.M
	bs = nk
	bt = nm
	bu = b
	bv = c
	bw = 0
	bx = D
	by = nn
	bz = no
	bA = np
	bB = nq
	bC = nr
	bD = ns
	bE = nt
	bF = nu
	goto p
aM:
	if fL == 0 {
		cn = fJ
		co = fK
		cp = c
		aY = fM
		cq = fN
		cr = fO
		cs = fP
		ct = fQ
		cu = fR
		cv = fS
		cw = fT
		cx = fU
		cy = fV
		cz = fW
		cA = fX
		goto O
	}
	aI = fJ
	aJ = fK
	aK = c
	aL = fL
	aM = fM
	aN = fN
	aO = fO
	aP = fP
	aQ = fQ
	aR = fR
	aS = fS
	aT = fT
	aU = fU
	aV = fV
	aW = fW
	aX = fX
	goto o
c:
	fJ = at
	fK = au
	fL = av
	fM = aw
	fN = ax
	fO = ay
	fP = aE
	fQ = az
	fR = aG
	fS = aF
	fT = aA
	fU = aB
	fV = aC
	fW = aD
	fX = aH
	goto aM
b:
	m6 = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < m7 {
		goto aN
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = m8
	if m8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	at = X
	au = m6
	av = Y
	aw = 0
	ax = Z
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	goto c
aO:
	m5 = 0
	X = mT
	Q = mU
	Y = mV
	Z = mW
	aa = mX
	ab = mY
	ac = mZ
	ad = m0
	ae = m1
	af = m5
	ag = m2
	ah = m3
	ai = m4
	aj = m5
	goto b
aP:
	mO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mO {
		goto aQ
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mP
	if mP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	su = Fn2165(m)
	a = m.M
	if su != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mN
	mQ = m.G1
	if aq != 0 {
		goto cS
	}
	mR = 29282
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mQ + mR
	sv = m.G34
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, mQ+56032, b+96)
	a = m.M
cR:
	mS = 0
	aI = p
	aJ = mS
	aK = c
	aL = n
	aM = mS
	aN = 363
	aO = f
	aP = h
	aQ = r
	aR = s
	aS = o
	aT = i
	aU = j
	aV = k
	aW = 0
	aX = aq
	goto o
ae:
	fI = 0
	mL = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mL {
		at = b9
		au = ca
		av = n
		aw = cc
		ax = cd
		ay = ce
		az = cf
		aA = cg
		aB = ch
		aC = ci
		aD = fI
		aE = cj
		aF = ck
		aG = cl
		aH = cm
		goto c
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mM
	if mM != 0 {
		at = b9
		au = ca
		av = n
		aw = cc
		ax = cd
		ay = ce
		az = cf
		aA = cg
		aB = ch
		aC = ci
		aD = fI
		aE = cj
		aF = ck
		aG = cl
		aH = cm
		goto c
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	at = b9
	au = ca
	av = n
	aw = cc
	ax = cd
	ay = ce
	az = cf
	aA = cg
	aB = ch
	aC = ci
	aD = fI
	aE = cj
	aF = ck
	aG = cl
	aH = cm
	goto c
cM:
	oQ = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[37])))
	oR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if g9 == 0 {
		goto cU
	}
	oS = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, g, g8)
	a = m.M
	bc = oS
cV:
	if bc != 0 {
		goto cW
	}
	L = 0
	fu = L
	fv = g7
	fw = H
	fx = ao
	fy = 360
	fz = L
	fA = L
	fB = L
	fC = L
	fD = L
	fE = L
	fF = L
	fG = L
	fH = L
	goto aJ
cU:
	oT = m.Env.PyObject_GetAttr(m, g, g8)
	a = m.M
	bc = oT
	goto cV
cW:
	oU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oV = m.G32
	if oU == oV {
		goto cX
	}
	bd = 0
	he = b + 176 | 4
	hf = -2147483644
	bH = H
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bd
	c = Fn2063(m, bH, he, hf)
	a = m.M
	if bd == 0 {
		goto af
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hg {
		goto af
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hh
	if hh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	hi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hi {
		goto aR
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hj
	if hj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aR:
	hk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hk {
		goto aS
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hl
	if hl != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aS:
	hm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hm {
		goto aT
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hn
	if hn != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aT:
	if c == 0 {
		goto ad
	}
	oW = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < be {
		goto ag
	}
	oX = m.G5
	*(*int32)(unsafe.Add(a, uint32(oX))) = be + 1
	if be == 1073741823 {
		goto ag
	}
	oY = m.G5
	*(*int32)(unsafe.Add(a, uint32(oY))) = be + 2
	if 1073741821 < be {
		goto ag
	}
	oZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(oZ))) = be + 3
ag:
	o0 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[38])))
	o1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if hp == 0 {
		goto cZ
	}
	o2 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, g, ho)
	a = m.M
	C = o2
c0:
	ep = m.G5
	if C != 0 {
		goto c1
	}
	ap = 0
	nk = ep
	nl = 363
	nm = ap
	nn = ep
	no = ap
	np = ap
	nq = ap
	nr = ap
	ns = ep
	nt = ap
	nu = ap
	goto aL
cX:
	en = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ha {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = ha + 1
c2:
	hb = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hb {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hb + 1
c3:
	hc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hc {
		goto aU
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hd
	if hd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aU:
	bd = eo
	he = b + 176
	hf = 5
	bH = en
	goto cY
cZ:
	o3 = m.Env.PyObject_GetAttr(m, g, ho)
	a = m.M
	C = o3
	goto c0
c1:
	hq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o4 = m.G11
	if hq == o4 {
		goto c4
	}
	o5 = m.G13
	if hq != o5 {
		goto c5
	}
c4:
	hr = *(*int32)(unsafe.Add(a, uint32(C)))
	if hr <= 1073741823 {
		goto c6
	}
	n = C
	cZ = 0
	bJ = 0
ah:
	hy = b + 180
	bg = 0
	et = m.G5
	p = et
	bK = 1
	f = et
	r = bg
	i = bg
	j = bg
	k = bg
	h = et
	o = bg
	s = bg
	N = cZ
q:
	if bJ != 0 {
		goto c7
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o9 = m.G11
	hz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o8 != o9 {
		goto c8
	}
	if hz <= N {
		goto r
	}
	pa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(pa+N<<2)))
	hA = *(*int32)(unsafe.Add(a, uint32(eu)))
	if hA < 1073741824 {
		hC = hA
		ew = eu
		goto aV
	}
	ex = eu
aW:
	v = ex
	bO = N + 1
c9:
	iB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pP = m.G13
	if iB == pP {
		goto da
	}
	pQ = m.G11
	if iB != pQ {
		goto db
	}
	iC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iC != 2 {
		bP = iC
		goto aX
	}
	iD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < iE {
		iF = iD
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = iE + 1
	pR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iF = pR
dc:
	eG = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(eG)))
	if iG <= 1073741823 {
		iN = iG
		eI = eG
		iO = c3
		goto aY
	}
	bQ = eG
	bR = c3
aZ:
	iP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iP {
		d = bQ
		e = bR
		goto s
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iQ
	if iQ == 0 {
		iW = v
		iX = bQ
		iY = bR
		goto a0
	}
	d = bQ
	e = bR
s:
	if r == 0 {
		goto ai
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iZ {
		goto ai
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i0
	if i0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if s == 0 {
		goto aj
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i1 {
		goto aj
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i2
	if i2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	p2 = m.G5
	if bK&1 != 0 {
		u = p2
		goto a
	}
	p3 = m.G26
	if e == p3 {
		goto a1
	}
	p4 = m.G14
	if e == p4 {
		goto a1
	}
	p5 = m.G5
	if e != p5 {
		goto dd
	}
a1:
	p6 = m.G26
	i5 = base.B2i32(e == p6)
de:
	if i5 != 0 {
		goto df
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i6 {
		l = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i6 + 1
	l = e
f:
	je = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < je {
		goto a2
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jf
	if jf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	jg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jg {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jg + 1
dg:
	eL = 0
	p9 = m.G5
	jh = Fn2181(m, f, p9)
	a = m.M
	if jh < eL {
		fg = eL
		goto ak
	}
	if jh == 0 {
		goto dh
	}
	qa = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[39])))
	qb = m.G5
	if bV != qb {
		goto di
	}
	qc = m.G5
	if f != qc {
		goto t
	}
	bW = 0
u:
	jl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jl {
		goto a3
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jm
	if jm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	if bW == 0 {
		goto v
	}
	qm = m.G26
	if l == qm {
		goto a4
	}
	qn = m.G14
	if l == qn {
		goto a4
	}
	qo = m.G5
	if l != qo {
		goto dj
	}
a4:
	qp = m.G26
	jJ = base.B2i32(l == qp)
dk:
	if jJ == 0 {
		goto dl
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jK {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jK + 1
dm:
	eS = 0
	eT = 367
	qJ = m.G5
	jL = Fn2181(m, d, qJ)
	a = m.M
	if jL < eS {
		bn = eT
		bo = eS
		goto d
	}
	if jL == 0 {
		goto dn
	}
	qK = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[39])))
	qL = m.G5
	if bZ != qL {
		goto do
	}
	qM = m.G5
	if d != qM {
		goto w
	}
	b0 = 0
x:
	jP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jP {
		goto a5
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jQ
	if jQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	if b0 == 0 {
		u = l
		goto a
	}
dl:
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jR + 1
dp:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jS
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	c6 = m.Env.PyObject_VectorcallMethod(m, qX, b+176, int32(-2147483647), jS)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jT {
		goto a6
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jU
	if jU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	if c6 != 0 {
		goto dq
	}
	fe = l
	ff = 368
a7:
	bp = fe
	bq = ff
	br = 0
g:
	my = bp
	mz = bq
	mA = f
	mB = h
	mC = br
dr:
	mD = my
	mE = mz
	mF = mA
	mG = mB
	mH = e
	mI = d
	mJ = mC
ds:
	fh = mD
	fi = c
	fj = n
	fk = mE
	fl = mF
	fm = mG
	fn = mH
	fo = mI
	fp = o
	fq = i
	fr = j
	fs = k
	ft = mJ
	goto aI
ak:
	X = l
	Q = f
	Y = n
	Z = 366
	aa = f
	ab = e
	ac = i
	ad = j
	ae = k
	af = fg
	ag = h
	ah = o
	ai = d
	aj = 0
	goto b
d:
	X = l
	Q = d
	Y = n
	Z = bn
	aa = f
	ab = e
	ac = i
	ad = j
	ae = k
	af = bo
	ag = h
	ah = o
	ai = d
	aj = 0
	goto b
y:
	fh = do
	fi = c
	fj = n
	fk = dp
	fl = d
	fm = w
	fn = e
	fo = d
	fp = t
	fq = i
	fr = j
	fs = k
	ft = dq
	goto aI
al:
	fJ = e5
	fK = e6
	fL = n
	fM = e7
	fN = e8
	fO = d
	fP = w
	fQ = e
	fR = d
	fS = t
	fT = e9
	fU = fa
	fV = fb
	fW = fc
	fX = fd
	goto aM
a8:
	e5 = mu
	e6 = mv
	e7 = mw
	e8 = mx
	e9 = q
	fa = z
	fb = x
	fc = 0
	fd = y
	goto al
z:
	mu = dl
	mv = dm
	mw = 0
	mx = dn
	goto a8
a9:
	e5 = mp
	e6 = b5
	e7 = mq
	e8 = mr
	e9 = q
	fa = as
	fb = ms
	fc = mt
	fd = y
	goto al
e:
	mo = 0
	mp = bm
	mq = mo
	mr = 386
	ms = x
	mt = mo
	goto a9
ba:
	mn = 0
	X = mb
	Q = mc
	Y = mn
	Z = md
	aa = me
	ab = mf
	ac = mg
	ad = mh
	ae = mi
	af = mj
	ag = mk
	ah = ml
	ai = mm
	aj = mn
	goto b
bb:
	if 1073741823 < es {
		n = cW
		cZ = cX
		bJ = cY
		goto ah
	}
	hx = es + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hx
	if hx != 0 {
		n = cW
		cZ = cX
		bJ = cY
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = cW
	cZ = cX
	bJ = cY
	goto ah
c5:
	hu = 363
	hv = 0
	eq = m.G5
	cV = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if cV != 0 {
		goto dt
	}
	bf = 0
	mb = eq
	mc = C
	md = hu
	me = eq
	mf = hv
	mg = bf
	mh = bf
	mi = bf
	mj = bf
	mk = eq
	ml = bf
	mm = bf
	goto ba
c6:
	hs = hr + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = hs
	ht = 0
	es = hs
	cW = C
	cX = ht
	cY = ht
	goto bb
dt:
	o6 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(o6)+112))
	er = m.G5
	if hw == 0 {
		bI = 0
		mT = er
		mU = C
		mV = cV
		mW = hu
		mX = er
		mY = hv
		mZ = bI
		m0 = bI
		m1 = bI
		m2 = er
		m3 = bI
		m4 = bI
		goto aO
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(C)))
	es = o7
	cW = cV
	cX = -1
	cY = hw
	goto bb
du:
	so = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = so
	sp = m.G1
	sq = m.G16
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_Format(m, sr, sp+72129, b+48)
	a = m.M
	st = m.G14
	bm = st
	goto e
r:
	hF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hF {
		goto bc
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hG
	if hG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	pe = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[38])))
	pf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if hI == 0 {
		goto dv
	}
	pg = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, g, hH)
	a = m.M
	I = pg
dw:
	if I != 0 {
		goto dx
	}
	fY = p
	fZ = 0
	f0 = b
	f1 = c
	f2 = D
	nh = 390
	f3 = f
	f4 = r
	f5 = i
	f6 = j
	f7 = k
	f8 = h
	f9 = o
	ga = s
	goto cO
c7:
	hD = m.T0[bJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if hD != 0 {
		v = hD
		bO = N
		goto c9
	}
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto r
	}
	pb = m.G15
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = Fn2093(m, hE, pc)
	a = m.M
	if pd != 0 {
		goto dy
	}
	mD = p
	mE = 363
	mF = f
	mG = h
	mH = r
	mI = s
	mJ = 0
	goto ds
aV:
	*(*int32)(unsafe.Add(a, uint32(ew))) = hC + 1
	ex = ew
	goto aW
c8:
	if hz <= N {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n+16+N<<2)))
	hB = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < hB {
		ex = ev
		goto aW
	}
	hC = hB
	ew = ev
	goto aV
dy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
dv:
	ph = m.Env.PyObject_GetAttr(m, g, hH)
	a = m.M
	I = ph
	goto dw
dx:
	pi = m.G26
	if I == pi {
		goto bd
	}
	pj = m.G14
	if I == pj {
		goto bd
	}
	pk = m.G5
	if I != pk {
		goto dz
	}
bd:
	pl = m.G26
	hL = base.B2i32(I == pl)
dA:
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		goto be
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hN
	if hN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	if hL == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hO + 1
dB:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	c0 = m.Env.PyObject_VectorcallMethod(m, pn, b+176, int32(-2147483647), ez)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hP {
		goto bf
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hQ
	if hQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bf:
	if c0 != 0 {
		goto dC
	}
	c1 = 391
	c2 = ez
am:
	iA = m.G1
	Fn2071(m, iA+73816, c1, iA+2406)
	a = m.M
	bs = p
	bt = c2
	bu = b
	bv = c
	bw = 0
	bx = D
	by = f
	bz = r
	bA = i
	bB = j
	bC = k
	bD = h
	bE = o
	bF = s
	goto p
dz:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if hJ <= hK {
		hL = hK
		goto dA
	}
	ey = 0
	at = p
	au = hJ
	av = I
	aw = ey
	ax = 390
	ay = f
	az = r
	aA = i
	aB = j
	aC = k
	aD = ey
	aE = h
	aF = o
	aG = s
	aH = ey
	goto c
A:
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hT + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	hU = 0
	A = m.Env.PyObject_VectorcallMethod(m, pp, b+176, int32(-2147483646), hU)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hV {
		goto bg
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hW
	if hW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	if A != 0 {
		goto dE
	}
	c1 = 392
	c2 = hU
	goto am
dC:
	hR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hR {
		goto A
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hS
	if hS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto A
dE:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[42])))
	am = Fn2062(m, pr)
	a = m.M
	if am == 0 {
		goto bh
	}
	ps = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[43])))
	pt = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if hY == 0 {
		goto dF
	}
	pu = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, am, hX)
	a = m.M
	R = pu
dG:
	if R != 0 {
		goto dH
	}
	mb = p
	mc = am
	md = 393
	me = f
	mf = r
	mg = i
	mh = j
	mi = k
	mj = A
	mk = h
	ml = o
	mm = s
	goto ba
bh:
	c1 = 393
	c2 = A
	goto am
dF:
	pv = m.Env.PyObject_GetAttr(m, am, hX)
	a = m.M
	R = pv
	goto dG
dH:
	hZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hZ {
		goto bi
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h0
	if h0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bi:
	pw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	px = m.G32
	if pw == px {
		goto dI
	}
	bL = R
	eC = 0
	h5 = -2147483647
	h6 = hy
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eC
	O = Fn2063(m, bL, h6, h5)
	a = m.M
	Fn2049(m, eC)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h7 {
		goto bj
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h8
	if h8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bj:
	if O == 0 {
		goto bh
	}
	py = m.G26
	if O == py {
		goto bk
	}
	pz = m.G14
	if O == pz {
		goto bk
	}
	pA = m.G5
	if O != pA {
		goto dK
	}
bk:
	pB = m.G26
	ic = base.B2i32(O == pB)
dL:
	id = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < id {
		goto bl
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ie
	if ie != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bl:
	if ic == 0 {
		goto dM
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[44])))
	P = Fn2062(m, pD)
	a = m.M
	if P != 0 {
		goto dN
	}
	c1 = 394
	c2 = A
	goto am
dI:
	eA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < h1 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = h1 + 1
dO:
	h2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < h2 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = h2 + 1
dP:
	h3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h3 {
		goto bm
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h4
	if h4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bm:
	bL = eA
	eC = eB
	h5 = 2
	h6 = b + 176
	goto dJ
dK:
	h9 = 0
	ia = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if h9 <= ia {
		ic = ia
		goto dL
	}
	ib = 0
	at = p
	au = h9
	av = O
	aw = ib
	ax = 393
	ay = f
	az = r
	aA = i
	aB = j
	aC = k
	aD = A
	aE = h
	aF = o
	aG = s
	aH = ib
	goto c
dM:
	iz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iz {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = iz + 1
dQ:
	bs = p
	bt = A
	bu = b
	bv = c
	bw = A
	bx = D
	by = f
	bz = r
	bA = i
	bB = j
	bC = k
	bD = h
	bE = o
	bF = s
	goto p
dN:
	pE = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[45])))
	ig = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ig {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ig + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh
	ih = 0
	an = m.Env.PyObject_VectorcallMethod(m, pG, b+176, int32(-2147483646), ih)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ii {
		goto bn
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ij
	if ij != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bn:
	if an == 0 {
		dr = p
		ds = ih
		dt = b
		du = c
		dv = D
		dw = 395
		dx = f
		dy = h
		dz = r
		dA = s
		dB = o
		dC = i
		dD = j
		dE = k
		dF = A
		dG = P
		goto cN
	}
	ik = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pH = m.G33
	if ik == pH {
		goto dS
	}
	pI = m.G5
	if an != pI {
		il = m.G1
		pJ = *(*int32)(unsafe.Add(a, uint32(ik)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = il + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = pJ
		pK = m.G16
		pL = *(*int32)(unsafe.Add(a, uint32(pK)))
		pM = m.Env.PyErr_Format(m, pL, il+29047, b+112)
		a = m.M
		X = p
		Q = an
		Y = 0
		Z = 395
		aa = f
		ab = r
		ac = i
		ad = j
		ae = k
		af = A
		ag = h
		ah = o
		ai = s
		aj = P
		goto b
	}
dS:
	pN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pO = m.G32
	if pN == pO {
		goto dT
	}
	eF = 0
	iq = -2147483647
	ir = hy
	bM = P
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	bN = Fn2063(m, bM, ir, iq)
	a = m.M
	Fn2049(m, eF)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < is {
		goto bo
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = it
	if it != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bo:
	iu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iu {
		goto bp
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iv
	if iv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bp:
	if bN == 0 {
		goto an
	}
	iw = 0
	Fn2104(m, bN, iw, iw)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ix {
		goto an
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iy
	if iy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
an:
	nk = p
	nl = 394
	nm = A
	nn = f
	no = r
	np = i
	nq = j
	nr = k
	ns = h
	nt = o
	nu = s
	goto aL
dT:
	eD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	im = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < im {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = im + 1
dV:
	in = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < in {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = in + 1
dW:
	io = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < io {
		goto bq
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ip
	if ip != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bq:
	eF = eE
	iq = 2
	ir = b + 176
	bM = eD
	goto dU
a0:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	d = iX
	e = iY
	goto s
dX:
	iR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iR {
		goto br
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iS
	if iS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
br:
	pZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(pZ)+112))
	aq = m.T0[eJ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aq != 0 {
		goto dY
	}
	mN = 0
	goto aP
bs:
	mT = p
	mU = v
	mV = n
	mW = 363
	mX = f
	mY = r
	mZ = i
	m0 = j
	m1 = k
	m2 = h
	m3 = o
	m4 = s
	goto aO
db:
	E = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if E != 0 {
		goto dX
	}
	goto bs
aY:
	*(*int32)(unsafe.Add(a, uint32(eI))) = iN + 1
	bQ = eI
	bR = iO
	goto aZ
dZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < iL {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = iL + 1
d0:
	eH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741824 <= iM {
		bQ = eH
		bR = c4
		goto aZ
	}
	iN = iM
	eI = eH
	iO = c4
	goto aY
aX:
	if bP < 3 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	pS = m.G1
	pT = m.G34
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, pS+107293, b+64)
	a = m.M
	goto bs
da:
	iH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iH == 2 {
		goto dZ
	}
	bP = iH
	goto aX
d1:
	iI = 0
	if bP < iI {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	iJ = m.G1
	if bP == 1 {
		goto d3
	}
	iK = 29282
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iJ + iK
	pW = m.G34
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, iJ+56032, b+80)
	a = m.M
d2:
	X = p
	Q = v
	Y = n
	Z = 363
	aa = f
	ab = r
	ac = i
	ad = j
	ae = k
	af = iI
	ag = h
	ah = o
	ai = s
	aj = 0
	goto b
d3:
	iK = 107829
	goto d4
dY:
	bS = m.T0[eJ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bS == 0 {
		mN = 1
		goto aP
	}
	iT = 0
	p0 = m.T0[eJ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	p1 = Fn2166(m, p0, 2)
	a = m.M
	if !(iT <= p1) {
		b9 = p
		ca = iT
		cb = E
		cc = bS
		cd = 363
		ce = f
		cf = r
		cg = i
		ch = j
		ci = k
		cj = h
		ck = o
		cl = s
		cm = aq
		goto ae
	}
	iU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iU {
		d = bS
		e = aq
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iV
	if iV != 0 {
		d = bS
		e = aq
		goto s
	}
	iW = E
	iX = bS
	iY = aq
	goto a0
a:
	qY = m.G26
	if e == qY {
		goto bt
	}
	qZ = m.G14
	if e == qZ {
		goto bt
	}
	q0 = m.G5
	if e != q0 {
		goto d5
	}
bt:
	q1 = m.G26
	j1 = base.B2i32(e == q1)
d6:
	if j1 != 0 {
		goto d7
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j2 {
		w = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j2 + 1
	w = e
h:
	j8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j8 {
		goto bu
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j9
	if j9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	ka = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ka {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ka + 1
d8:
	kb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kb {
		goto bv
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kc
	if kc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bv:
	q4 = m.G14
	kd = *(*int32)(unsafe.Add(a, uint32(q4)))
	if 1073741823 < kd {
		goto d9
	}
	q5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(q5))) = kd + 1
d9:
	ke = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ke {
		goto bw
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kf
	if kf != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bw:
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kg {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kg + 1
ea:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kh
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	t = m.Env.PyObject_VectorcallMethod(m, q7, b+176, int32(-2147483647), kh)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ki {
		goto bx
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kj
	if kj != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bx:
	c8 = 0
	q8 = m.G14
	if t != 0 {
		goto eb
	}
	my = q8
	mz = 374
	mA = d
	mB = w
	mC = c8
	goto dr
dd:
	i3 = 0
	i4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if i3 <= i4 {
		i5 = i4
		goto de
	}
	bp = p
	bq = 365
	br = i3
	goto g
df:
	i7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i7 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i7 + 1
ec:
	i8 = 365
	eK = 0
	bT = Fn2168(m, e, eK, eK)
	a = m.M
	if bT == 0 {
		i9 = 0
		aI = p
		aJ = i9
		aK = c
		aL = n
		aM = i9
		aN = i8
		aO = f
		aP = h
		aQ = e
		aR = d
		aS = o
		aT = i
		aU = j
		aV = k
		aW = eK
		aX = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bT
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	S = m.Env.PyObject_VectorcallMethod(m, p8, b+176, int32(-2147483646), int32(0))
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ja {
		goto by
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jb
	if jb != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
by:
	jc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jc {
		goto bz
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jd
	if jd != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bz:
	if S == 0 {
		bp = p
		bq = i8
		br = 0
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		l = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bU + 1
	if bU == 1073741823 {
		l = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		l = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	l = S
	goto f
B:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	u = l
	goto a
v:
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jr {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jr + 1
ed:
	eO = 0
	eP = 369
	qq = m.G5
	js = Fn2181(m, d, qq)
	a = m.M
	if js < eO {
		bn = eP
		bo = eO
		goto d
	}
	if js == 0 {
		goto ee
	}
	qr = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[39])))
	qs = m.G5
	if bX != qs {
		goto ef
	}
	qt = m.G5
	if d != qt {
		goto C
	}
	bY = 0
D:
	jw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jw {
		goto bA
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jx
	if jx != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bA:
	if bY == 0 {
		u = l
		goto a
	}
	qD = m.G26
	if h == qD {
		goto bB
	}
	qE = m.G14
	if h == qE {
		goto bB
	}
	qF = m.G5
	if h != qF {
		goto eg
	}
bB:
	qG = m.G26
	jC = base.B2i32(h == qG)
eh:
	if jC != 0 {
		u = l
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jD {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jD + 1
ei:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jE
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	c5 = m.Env.PyObject_VectorcallMethod(m, qI, b+176, int32(-2147483647), jE)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jF {
		goto bC
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jG
	if jG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bC:
	if c5 != 0 {
		goto ej
	}
	fe = l
	ff = 370
	goto a7
dh:
	jp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jp {
		goto v
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jq
	if jq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto v
ek:
	ql = m.Env.PyUnicode_Equal(m, f, bV)
	a = m.M
	bW = base.B2i32(ql == 0)
	goto u
t:
	T = m.Env.PyObject_RichCompare(m, f, bV, int32(3))
	a = m.M
	if T == 0 {
		fg = eL
		goto ak
	}
	qg = m.G26
	if T == qg {
		goto bD
	}
	qh = m.G14
	if T == qh {
		goto bD
	}
	qi = m.G5
	if T != qi {
		goto el
	}
bD:
	qj = m.G26
	eN = base.B2i32(T == qj)
em:
	ji = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ji {
		goto bE
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jj
	if jj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bE:
	jk = 0
	if eN < jk {
		fg = jk
		goto ak
	}
	bW = eN
	goto u
di:
	eM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qd = m.G25
	if eM == qd {
		goto t
	}
	qe = m.G27
	if eM != qe {
		goto en
	}
	if f != bV {
		goto t
	}
	bW = 0
	goto u
en:
	qf = m.G33
	if eM != qf {
		goto t
	}
	if f != bV {
		goto ek
	}
	bW = 0
	goto u
el:
	qk = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	eN = qk
	goto em
dj:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if jn <= jo {
		jJ = jo
		goto dk
	}
	bp = l
	bq = 367
	br = jn
	goto g
eg:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jA <= jB {
		jC = jB
		goto eh
	}
	bp = l
	bq = 369
	br = jA
	goto g
ee:
	jy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jy {
		u = l
		goto a
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jz
	if jz == 0 {
		c7 = d
		goto B
	}
	u = l
	goto a
eo:
	qC = m.Env.PyUnicode_Equal(m, d, bX)
	a = m.M
	bY = base.B2i32(qC == 0)
	goto D
C:
	U = m.Env.PyObject_RichCompare(m, d, bX, int32(3))
	a = m.M
	if U == 0 {
		bn = eP
		bo = eO
		goto d
	}
	qx = m.G26
	if U == qx {
		goto bF
	}
	qy = m.G14
	if U == qy {
		goto bF
	}
	qz = m.G5
	if U != qz {
		goto ep
	}
bF:
	qA = m.G26
	eR = base.B2i32(U == qA)
eq:
	jt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jt {
		goto bG
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ju
	if ju != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bG:
	jv = 0
	if eR < jv {
		bn = eP
		bo = jv
		goto d
	}
	bY = eR
	goto D
ef:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qu = m.G25
	if eQ == qu {
		goto C
	}
	qv = m.G27
	if eQ != qv {
		goto er
	}
	if d != bX {
		goto C
	}
	bY = 0
	goto D
er:
	qw = m.G33
	if eQ != qw {
		goto C
	}
	if d != bX {
		goto eo
	}
	bY = 0
	goto D
ep:
	qB = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	eR = qB
	goto eq
ej:
	jH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jH {
		u = l
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jI
	if jI == 0 {
		c7 = c5
		goto B
	}
	u = l
	goto a
dn:
	jX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jX {
		u = l
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jY
	if jY != 0 {
		u = l
		goto a
	}
	c7 = d
	goto B
es:
	qV = m.Env.PyUnicode_Equal(m, d, bZ)
	a = m.M
	b0 = base.B2i32(qV == 0)
	goto x
w:
	V = m.Env.PyObject_RichCompare(m, d, bZ, int32(3))
	a = m.M
	if V == 0 {
		bn = eT
		bo = eS
		goto d
	}
	qQ = m.G26
	if V == qQ {
		goto bH
	}
	qR = m.G14
	if V == qR {
		goto bH
	}
	qS = m.G5
	if V != qS {
		goto et
	}
bH:
	qT = m.G26
	eV = base.B2i32(V == qT)
eu:
	jM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jM {
		goto bI
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jN
	if jN != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bI:
	jO = 0
	if eV < jO {
		bn = eT
		bo = jO
		goto d
	}
	b0 = eV
	goto x
do:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G25
	if eU == qN {
		goto w
	}
	qO = m.G27
	if eU != qO {
		goto ev
	}
	if d != bZ {
		goto w
	}
	b0 = 0
	goto x
ev:
	qP = m.G33
	if eU != qP {
		goto w
	}
	if d != bZ {
		goto es
	}
	b0 = 0
	goto x
et:
	qU = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	eV = qU
	goto eu
dq:
	jV = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jV {
		u = l
		goto a
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = jW
	if jW == 0 {
		c7 = c6
		goto B
	}
	u = l
	goto a
d5:
	jZ = 0
	j0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jZ <= j0 {
		j1 = j0
		goto d6
	}
	bp = u
	bq = 371
	br = jZ
	goto g
d7:
	j3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j3 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j3 + 1
ew:
	b1 = Fn2168(m, e, -1, 1)
	a = m.M
	if b1 == 0 {
		eW = 0
		b9 = u
		ca = eW
		cb = g
		cc = eW
		cd = 371
		ce = f
		cf = e
		cg = i
		ch = j
		ci = k
		cj = h
		ck = o
		cl = d
		cm = eW
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b1
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	W = m.Env.PyObject_VectorcallMethod(m, q3, b+176, int32(-2147483646), int32(0))
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j4 {
		goto bJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j5
	if j5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bJ:
	j6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j6 {
		goto bK
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j7
	if j7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bK:
	if W == 0 {
		fe = u
		ff = 371
		goto a7
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b2 {
		w = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b2 + 1
	if b2 == 1073741823 {
		w = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		w = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	w = W
	goto h
eb:
	if o == 0 {
		goto ao
	}
	kk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kk {
		goto ao
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kl
	if kl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	q9 = m.G26
	if t == q9 {
		goto bL
	}
	ra = m.G14
	if t == ra {
		goto bL
	}
	rb = m.G5
	if t != rb {
		goto ex
	}
bL:
	rc = m.G26
	ko = base.B2i32(t == rc)
ey:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ko == 0 {
		goto ez
	}
	if 1073741823 < c9 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
eA:
	kp = 376
	eX = 0
	re = m.G14
	b3 = Fn2168(m, t, eX, eX)
	a = m.M
	if b3 != 0 {
		goto eB
	}
	kq = 0
	aI = re
	aJ = kq
	aK = c
	aL = n
	aM = c
	aN = kp
	aO = d
	aP = w
	aQ = e
	aR = d
	aS = t
	aT = i
	aU = j
	aV = k
	aW = kq
	aX = eX
	goto o
ex:
	km = 0
	kn = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	rd = m.G14
	if km <= kn {
		ko = kn
		goto ey
	}
	fu = rd
	fv = c
	fw = n
	fx = km
	fy = 375
	fz = d
	fA = w
	fB = e
	fC = d
	fD = t
	fE = i
	fF = j
	fG = k
	fH = 0
	goto aJ
i:
	kF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+56))
	if kG == 0 {
		goto eC
	}
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	if kH != 0 {
		goto eD
	}
eC:
	rk = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rk
	rl = m.G1
	rm = m.G16
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+72129, b+32)
	a = m.M
	rp = m.G14
	do = rp
	dp = 379
	dq = c8
	goto y
bM:
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	goto i
ez:
	if 1073741823 < c9 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kz
	ri = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	db = m.Env.PyObject_VectorcallMethod(m, ri, b+176, int32(-2147483644), int32(0))
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kA {
		goto bN
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kB
	if kB != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bN:
	rj = m.G14
	if db != 0 {
		goto eF
	}
	do = rj
	dp = 378
	dq = c8
	goto y
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	kr = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rf
	rg = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	da = m.Env.PyObject_VectorcallMethod(m, rg, b+176, int32(-2147483644), int32(0))
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ks {
		goto bO
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kt
	if kt != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	ku = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ku {
		goto bP
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kv
	if kv != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bP:
	rh = m.G14
	if da == 0 {
		do = rh
		dp = kp
		dq = 0
		goto y
	}
	kw = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kw {
		goto i
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kx
	if kx == 0 {
		kE = da
		goto bM
	}
	goto i
eF:
	kC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kC {
		goto i
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kD
	if kD != 0 {
		goto i
	}
	kE = db
	goto bM
eD:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[51])))
	rs = m.G14
	F = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, t, rr)
	a = m.M
	if F == 0 {
		do = rs
		dp = 379
		dq = c8
		goto y
	}
	kI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	rt = m.G11
	if kI == rt {
		goto eG
	}
	ru = m.G13
	if kI != ru {
		goto eH
	}
eG:
	kJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if kJ <= 1073741823 {
		goto eI
	}
	dg = 0
	b4 = 0
	y = F
ap:
	J = dg
	B = i
	z = j
	x = k
j:
	if b4 != 0 {
		goto eJ
	}
	rz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rA = m.G11
	kQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if rz != rA {
		goto eK
	}
	if kQ <= J {
		goto E
	}
	rB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(rB+J<<2)))
	kR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if kR < 1073741824 {
		kT = kR
		e1 = eZ
		goto bQ
	}
	e2 = eZ
bR:
	q = e2
	bi = J + 1
eL:
	if B == 0 {
		goto aq
	}
	ld = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ld {
		goto aq
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = le
	if le != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	lf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lf {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lf + 1
eM:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lg
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	di = m.Env.PyObject_VectorcallMethod(m, rP, b+176, int32(-2147483647), lg)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lh {
		goto bS
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = li
	if li != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bS:
	rQ = m.G14
	b5 = 0
	if di != 0 {
		goto eN
	}
	dl = rQ
	dm = b5
	dn = 380
	goto z
bT:
	if 1073741823 < eY {
		dg = dd
		b4 = de
		y = df
		goto ap
	}
	kP = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kP
	if kP != 0 {
		dg = dd
		b4 = de
		y = df
		goto ap
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	dg = dd
	b4 = de
	y = df
	goto ap
eH:
	kM = 379
	kN = 0
	rv = m.G14
	dc = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if dc != 0 {
		goto eO
	}
	X = rv
	Q = F
	Y = n
	Z = kM
	aa = d
	ab = e
	ac = i
	ad = j
	ae = k
	af = kN
	ag = w
	ah = t
	ai = d
	aj = 0
	goto b
eI:
	kK = kJ + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = kK
	kL = 0
	eY = kK
	dd = kL
	de = kL
	df = F
	goto bT
eO:
	rw = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(rw)+112))
	rx = m.G14
	if kO == 0 {
		X = rx
		Q = F
		Y = n
		Z = kM
		aa = d
		ab = e
		ac = i
		ad = j
		ae = k
		af = kN
		ag = w
		ah = t
		ai = d
		aj = dc
		goto b
	}
	ry = *(*int32)(unsafe.Add(a, uint32(F)))
	eY = ry
	dd = -1
	de = kO
	df = dc
	goto bT
bU:
	lc = 0
	e5 = k8
	e6 = k9
	e7 = lc
	e8 = la
	e9 = B
	fa = z
	fb = x
	fc = lc
	fd = lb
	goto al
E:
	kW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kW {
		goto bV
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kX
	if kX != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bV:
	kY = m.Env.PyObject_Size(m, t)
	a = m.M
	rG = m.G14
	if kY != -1 {
		goto eP
	}
	k5 = rG
	k6 = 388
eQ:
	k7 = 0
	k8 = k5
	k9 = k7
	la = k6
	lb = k7
	goto bU
eJ:
	kU = m.T0[b4].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if kU != 0 {
		q = kU
		bi = J
		goto eL
	}
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto E
	}
	rC = m.G15
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.G14
	rF = Fn2093(m, kV, rD)
	a = m.M
	if rF != 0 {
		goto eR
	}
	k8 = rE
	k9 = 0
	la = 379
	lb = y
	goto bU
bQ:
	*(*int32)(unsafe.Add(a, uint32(e1))) = kT + 1
	e2 = e1
	goto bR
eK:
	if kQ <= J {
		goto E
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y+16+J<<2)))
	kS = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < kS {
		e2 = e0
		goto bR
	}
	kT = kS
	e1 = e0
	goto bQ
eR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
eP:
	rH = m.G14
	if kY < 2 {
		p = rH
		bK = 0
		f = d
		r = e
		i = B
		j = z
		k = x
		h = w
		o = t
		s = d
		N = bO
		goto q
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kZ {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kZ + 1
eS:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dh = m.Env.PyObject_VectorcallMethod(m, rJ, b+176, int32(-2147483647), k0)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k1 {
		goto bW
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k2
	if k2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bW:
	rK = m.G14
	if dh == 0 {
		k5 = rK
		k6 = 389
		goto eQ
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	rL = m.G14
	e3 = 0
	if 1073741823 < k3 {
		p = rL
		bK = e3
		f = d
		r = e
		i = B
		j = z
		k = x
		h = w
		o = t
		s = d
		N = bO
		goto q
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k4
	rM = m.G14
	if k4 != 0 {
		p = rM
		bK = e3
		f = d
		r = e
		i = B
		j = z
		k = x
		h = w
		o = t
		s = d
		N = bO
		goto q
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	rN = m.G14
	p = rN
	bK = e3
	f = d
	r = e
	i = B
	j = z
	k = x
	h = w
	o = t
	s = d
	N = bO
	goto q
eN:
	lj = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lj {
		goto bX
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lk
	if lk != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bX:
	rR = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[53])))
	rS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if lm == 0 {
		goto eT
	}
	rT = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, d, ll)
	a = m.M
	bj = rT
eU:
	rV = m.G14
	if bj != 0 {
		goto eV
	}
	dl = rV
	dm = b5
	dn = 381
	goto z
eT:
	rU = m.Env.PyObject_GetAttr(m, d, ll)
	a = m.M
	bj = rU
	goto eU
eV:
	ln = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ln {
		goto bY
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lo
	if lo != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bY:
	rW = m.G5
	if bj == rW {
		goto eW
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lp {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lp + 1
eX:
	rX = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[37])))
	rY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	if lr == 0 {
		goto eY
	}
	rZ = m.T0[lr].(func(*base.Module, int32, int32) int32)(m, g, lq)
	a = m.M
	ar = rZ
eZ:
	r1 = m.G14
	if ar != 0 {
		goto e0
	}
	mu = r1
	mv = b5
	mw = c
	mx = 382
	goto a8
bZ:
	goto du
b0:
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
	J = bi
	B = q
	z = l8
	x = ma
	goto j
eW:
	lI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lI {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = lI + 1
e1:
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lJ
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	as = m.Env.PyObject_VectorcallMethod(m, sc, b+176, int32(-2147483647), lJ)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lK {
		goto b1
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lL
	if lL != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b1:
	sd = m.G14
	if as != 0 {
		goto e2
	}
	dl = sd
	dm = b5
	dn = 385
	goto z
eY:
	r0 = m.Env.PyObject_GetAttr(m, g, lq)
	a = m.M
	ar = r0
	goto eZ
e0:
	ls = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ls {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ls + 1
e3:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lt
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	bk = m.Env.PyObject_VectorcallMethod(m, r3, b+176, int32(-2147483647), lt)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lu {
		goto b2
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lv
	if lv != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b2:
	r4 = m.G14
	if bk != 0 {
		goto e4
	}
	lw = r4
	lx = 0
e5:
	b9 = lw
	ca = lx
	cb = ar
	cc = c
	cd = 382
	ce = d
	cf = e
	cg = q
	ch = z
	ci = x
	cj = w
	ck = t
	cl = d
	cm = y
	goto ae
e6:
	ly = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ly {
		goto b3
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lz
	if lz != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ar
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dj = m.Env.PyObject_VectorcallMethod(m, r9, b+176, int32(-2147483644), int32(0))
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lA {
		goto b4
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lB
	if lB != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b4:
	lC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lC {
		goto b5
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lD
	if lD != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
b5:
	lE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lE {
		goto b6
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lF
	if lF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
b6:
	sa = m.G14
	if dj != 0 {
		goto e7
	}
	dl = sa
	dm = 0
	dn = 382
	goto z
e4:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[55])))
	r7 = m.G14
	b6 = m.Env.PyNumber_Add(m, r6, bk)
	a = m.M
	if b6 != 0 {
		goto e6
	}
	lw = r7
	lx = bk
	goto e5
e7:
	lG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lG {
		J = bi
		B = q
		goto j
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lH
	if lH != 0 {
		J = bi
		B = q
		goto j
	}
	l8 = z
	l9 = dj
	ma = x
	goto b0
e2:
	if z == 0 {
		goto ar
	}
	lM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lM {
		goto ar
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lN
	if lN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	lO = m.Env.PyObject_Size(m, q)
	a = m.M
	se = m.G14
	if lO == -1 {
		bm = se
		goto e
	}
	lP = m.Env.PyObject_Size(m, as)
	a = m.M
	sf = m.G14
	if lP == -1 {
		bm = sf
		goto e
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(lQ)+56))
	if e4 == 0 {
		goto bZ
	}
	sg = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	if sg == 0 {
		goto bZ
	}
	sh = m.G14
	b7 = m.Env.PyLong_FromSsize_t(m, lO-lP)
	a = m.M
	if b7 == 0 {
		bm = sh
		goto e
	}
	lR = m.G5
	b8 = m.Env.PySlice_New(m, lR, b7, lR)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lS {
		goto b7
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lT
	if lT != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
b7:
	si = m.G14
	if b8 == 0 {
		bm = si
		goto e
	}
	sj = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	bl = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, q, b8)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lU {
		goto b8
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lV
	if lV != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
b8:
	sk = m.G14
	if bl == 0 {
		bm = sk
		goto e
	}
	if x == 0 {
		goto as
	}
	lW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lW {
		goto as
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lX
	if lX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	lY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lY {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lY + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dk = m.Env.PyObject_VectorcallMethod(m, sm, b+176, int32(-2147483644), int32(0))
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lZ {
		goto b9
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	if l4 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b9:
	sn = m.G14
	if dk == 0 {
		l5 = 0
		mp = sn
		mq = l5
		mr = 387
		ms = bl
		mt = l5
		goto a9
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < l6 {
		J = bi
		B = q
		z = as
		x = bl
		goto j
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = l7
	if l7 != 0 {
		J = bi
		B = q
		z = as
		x = bl
		goto j
	}
	l8 = as
	l9 = dk
	ma = bl
	goto b0
cS:
	mR = 107829
	goto cT
aN:
	at = X
	au = m6
	av = Y
	aw = 0
	ax = Z
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	goto c
}
func Fn3200(m *base.Module, l0 int32) int32 {
	a := m.M
	var gh, sE, b, gi, it, e, iu, sF, c, iv, iw, ix, sG, sH, sI, sJ int32
	var sK, sL, sM, ab, iy, sN, sO, iz, iA, dI, C, sP, iB, iC, iD, iE int32
	var iF, iG, cy, o, gj, iH, iI, bQ, cz, n, f, q, s, t, sQ, sR int32
	var iJ, dJ, sS, gk, iK, gl, iL, iM, gm, gn, sT, iN, iO, sU, sV, sW int32
	var iP, iQ, iR, sX, cA, iS, iT, iU, sY, dK, cB, ac, bp, i, j, bq int32
	var bR, ad, bS, ae, sZ, gp, iV, s0, g, gq, iW, s1, p, iX, iY, iZ int32
	var i0, cC, h, i1, i2, i3, dL, i4, s2, i5, i6, cD, s3, s4, i7, i8 int32
	var i9, ja, jb, jc, br, jd, s5, cE, s6, s7, s8, s9, ta, az, je, jf int32
	var tb, tc, jg, td, te, tf, cF, gr, jh, ji, jj, tg, th, cG, k, jk int32
	var jl, jm, jn, jo, ti, tj, tk, tl, jp, jq, jr, js, d, jt, ju, tm int32
	var tn, jv, jw, jx, dM, to, jy, jz, jA, tp, tq, jB, jC, jD, dN, tr int32
	var jE, D, dO, gs, bs, aj, ts, tt, tu, tv, gt, jF, tw, gu, jG, jH int32
	var gv, gw, jI, jJ, tx, ty, tz, dP, jK, jL, jM, jN, jO, jP, jQ, aA int32
	var jR, jS, dQ, B, tA, tB, tC, tD, jT, jU, jV, bt, jW, jX, jY, aL int32
	var jZ, dR, j0, j1, gx, ak, tE, gy, tF, gz, j2, j3, dS, gA, j4, j5 int32
	var j6, j7, j8, cH, bT, bU, bV, bW, bX, bY, gB, dT, J, aB, O, tG int32
	var tH, tI, tJ, gC, j9, tK, gD, ka, gE, kb, gF, kc, kd, tL, tM, tN int32
	var ke, kf, kg, kh, ki, kj, al, dU, kk, kl, gG, cI, km, kn, tO, tP int32
	var gH, ko, tQ, tR, kp, gI, cJ, tS, tT, tU, tV, bZ, tW, bu, kq, tX int32
	var tY, dV, kr, ks, kt, ku, kv, kw, kx, ky, kz, gJ, kA, kB, kC, tZ int32
	var gK, kD, gL, aM, kE, aN, aO, t0, u, kF, kG, t1, t2, kH, kI, dW int32
	var kJ, t3, gM, dX, kK, t4, kL, gN, kM, kN, cK, t5, t6, t7, t8, gO int32
	var kO, kP, kQ, t9, ua, ub, dY, kR, dZ, kS, gP, kT, kU, kV, kW, gQ int32
	var cL, cM, cN, kX, kY, gR, K, kZ, k0, uc, ud, d0, b0, k1, ue, b1 int32
	var uf, cO, k2, ug, uh, k3, k4, k5, k6, k7, k8, P, am, H, k9, la int32
	var lb, lc, ld, le, ui, uj, uk, ul, lf, lg, lh, li, um, gS, un, cP int32
	var lj, lk, uo, up, uq, ll, aC, ur, lm, us, ln, ut, uu, Q, lo, lp int32
	var lq, lr, ls, uv, bv, lt, uw, ux, d1, lu, lv, lw, lx, ly, lz, gT int32
	var gU, gV, lA, lB, af, cQ, uy, uz, lC, d2, lD, uA, lE, uB, uC, uD int32
	var gW, d3, lF, lG, lH, uE, uF, gX, E, lI, F, G, lJ, lK, uG, gY int32
	var uH, cR, lL, lM, uI, uJ, uK, lN, ag, lO, uL, gZ, uM, cS, lP, lQ int32
	var uN, uO, uP, lR, aD, uQ, lS, uR, lT, uS, uT, aE, g0, lU, lV, lW int32
	var uU, uV, g1, g2, lX, lY, lZ, l1, l2, cT, l3, b2, cU, l4, l5, l6 int32
	var l7, uW, uX, g3, g4, l8, l9, ma, mb, b3, mc, md, cV, z, me, mf int32
	var mg, mh, mi, mj, cW, mk, ml, mm, uY, g5, uZ, cX, mn, mo, u0, u1 int32
	var u2, mp, aF, u3, u4, g6, g7, mq, mr, ms, mt, cY, b4, mu, mv, A int32
	var mw, mx, my, mz, g8, cZ, mA, mB, u5, u6, mC, mD, d4, mE, u7, g9 int32
	var d5, mF, u8, mG, ha, mH, mI, c0, u9, va, vb, vc, hb, mJ, mK, vd int32
	var ve, vf, d6, mL, d7, mM, hc, mN, mO, mP, mQ, hd, c1, c2, c3, mR int32
	var mS, L, d8, mT, mU, mV, mW, mX, vg, vh, d9, b5, mY, vi, b6, vj int32
	var c4, mZ, vk, vl, m0, m1, m2, m3, m4, m5, m6, R, S, T, m7, m8 int32
	var m9, na, nb, nc, vm, he, vn, nd, vo, vp, vq, vr, ea, ne, nf, b7 int32
	var ng, nh, ah, eb, ni, nj, ec, nk, vs, vt, vu, hf, vv, nl, vw, vx int32
	var vy, vz, ed, hg, aP, nm, vA, ee, nn, no, np, nq, nr, ns, nt, nu int32
	var nv, nw, nx, c5, c6, c7, vB, ny, nz, nA, nB, nC, nD, nE, nF, nG int32
	var vC, vD, vE, nH, hh, hi, hj, hk, hl, hm, hn, ho, hp, nI, nJ, hq int32
	var hr, hs, ht, hu, nK, nL, vF, vG, vH, vI, vJ, nM, nN, nO, nP, nQ int32
	var nR, hv, hw, hx, nS, nT, vK, vL, vM, vN, vO, nU, ef, eg, hy, eh int32
	var ei, ej, ek, el, em, en, eo, nV, nW, nX, nY, nZ, n0, n1, n2, n3 int32
	var n4, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, n5, ep, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var v, n6, vP, vQ, n7, n8, eH, n9, vR, oa, hz, ob, oc, c8, vS, vT int32
	var vU, vV, hA, od, oe, of, vW, vX, vY, eI, og, hB, oh, hC, oi, oj int32
	var c9, da, ok, ol, hD, U, om, on, vZ, hE, bw, db, oo, v0, v1, dc int32
	var op, oq, or, os, ot, an, l, ou, ov, ow, ox, oy, oz, v2, v3, w int32
	var oA, oB, hF, oC, oD, oE, v4, hG, v5, dd, oF, oG, v6, v7, v8, oH int32
	var aG, v9, wa, hH, hI, oI, oJ, oK, oL, b8, de, oM, oN, x, oO, oP int32
	var oQ, oR, eJ, oS, oT, oU, wb, hJ, wc, df, oV, oW, wd, we, wf, oX int32
	var aH, wg, oY, wh, oZ, wi, wj, aI, o0, bx, o1, o2, wk, wl, hK, hL int32
	var o3, o4, o5, o6, o7, b9, o8, dg, r, o9, pa, pb, pc, aJ, pd, pe int32
	var pf, wm, wn, wo, wp, pg, ph, pi, wq, pj, wr, pk, ws, wt, V, W int32
	var wu, pl, wv, pm, ww, wx, pn, wy, wz, wA, wB, po, pp, pq, y, pr int32
	var ps, pt, wC, wD, pu, pv, eK, pw, wE, px, hM, py, pz, dh, wF, wG int32
	var wH, wI, hN, pA, pB, wJ, wK, wL, eL, pC, hO, pD, pE, pF, hP, di int32
	var dj, pG, pH, X, pI, pJ, wM, hQ, a2, dk, pK, wN, wO, dl, pL, pM int32
	var pN, pO, pP, Y, I, pQ, pR, pS, pT, pU, wP, wQ, pV, wR, ca, pW int32
	var pX, pY, Z, hR, eM, cb, pZ, wS, aa, p0, p1, N, p2, p3, p4, p5 int32
	var wT, wU, p6, eN, p7, wV, p8, wW, wX, wY, p9, eO, qa, qb, qc, qd int32
	var qe, qf, qg, qh, qi, qj, qk, wZ, hS, w0, dm, ql, qm, w1, w2, w3 int32
	var qn, aK, w4, w5, hT, hU, qo, qp, qq, qr, cc, dn, qs, qt, a3, qu int32
	var qv, qw, qx, eP, do, w6, hV, w7, qy, w8, w9, xa, xb, eQ, qz, qA int32
	var ai, qB, qC, eR, qD, xc, xd, qE, qF, qG, qH, qI, qJ, qK, qL, hW int32
	var xe, qM, qN, xf, xg, xh, hX, hY, hZ, dp, dq, dr, qO, qP, cd, ce int32
	var cf, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, qQ, qR, qS, xi int32
	var qT, qU, xj, xk, xl, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var eS, ao, ap, aq, ar, as, at, au, av, aw, ax, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, q6, q7, q8, q9, ra, rb, rc, rd, re, rf int32
	var rg, rh, ib, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru int32
	var rv, rw, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, rx, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, fn, fo, fp int32
	var ds, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, ry, rz, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, rA, rB, by, dt, du, f3 int32
	var bz, dv, bA, dw, bB, bC, bD, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, ay int32
	var rR, ic, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, xm, id, r3 int32
	var r4, ie, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, sh, si, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, sj, sk, sl, sm, sn, so, sp, sq, sr, ss int32
	var st, su, sv, sw, sx, sy, sz, sA, sB, sC, dG, dH int32
	var sD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sK, s3, th, t8, ub, vc, vf, vJ, vO, vV, vY, wI, wL, wS, xh, xl
	gh = 0
	sE = m.G0
	b = sE - 224
	m.G0 = b
	gi = Fn3182(m, l0, gh, gh)
	a = m.M
	if gi != 0 {
		goto cI
	}
	it = m.G1
	Fn3061(m, it+21551, 403, it+1860)
	a = m.M
	dG = b
	dH = 0
m:
	m.G0 = dG + 224
	return dH
cI:
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto cJ
	}
	iu = 0
	iC = gh
	iD = gi
	iE = 403
	iF = iu
	iG = iu
cK:
	cy = 0
	ao = iC
	ap = iD
	aq = iE
	ar = iF
	as = iG
	at = cy
	au = cy
	av = cy
	aw = cy
	ax = cy
a:
	eT = ao
	eU = ap
	eV = aq
	eW = ar
	eX = as
	eY = 0
	eZ = at
	e0 = au
	e1 = av
	e2 = aw
	e3 = ax
C:
	q6 = eT
	q7 = eU
	q8 = eV
	q9 = eW
	ra = eX
	rb = 0
	rc = eY
	rd = eZ
	re = e0
	rf = e1
	rg = e2
	rh = e3
cL:
	ib = 0
	ri = q6
	rj = q7
	rk = q8
	rl = q9
	rm = ra
	rn = ib
	ro = ib
	rp = ib
	rq = rb
	rr = rc
	rs = rd
	rt = re
	ru = rf
	rv = rg
	rw = rh
cM:
	cg = b
	ch = ri
	ci = rj
	cj = e
	ck = rk
	cl = rl
	cm = rm
	cn = 0
	co = rn
	cp = ro
	cq = rp
	cr = rq
	cs = rr
	ct = rs
	cu = rt
	cv = ru
	cw = rv
	cx = rw
e:
	e4 = 0
	e5 = cg
	e6 = ch
	e7 = ci
	e8 = cj
	e9 = ck
	fa = cl
	fb = cm
	fc = cn
	fd = co
	fe = cp
	ff = cq
	fg = cr
	fh = cs
	fi = ct
	fj = cu
	fk = cv
	fl = cw
	fm = cx
D:
	rx = 0
	a4 = e4
	a5 = e5
	a6 = e6
	a7 = e7
	a8 = e8
	a9 = e9
	ba = fa
	bb = fb
	bc = fc
	bd = fd
	be = rx
	bf = rx
	bg = fe
	bh = ff
	bi = fg
	bj = fh
	bk = fi
	bl = fj
	bm = fk
	bn = fl
	bo = fm
c:
	fn = a4
	fo = a5
	fp = a6
	ds = a7
	fq = a8
	fr = a9
	fs = ba
	ft = bb
	fu = bc
	fv = bd
	fw = 0
	fx = be
	fy = bf
	fz = bg
	fA = bh
	fB = bi
	fC = bj
	fD = bk
	fE = bl
	fF = bm
	fG = bn
	fH = bo
aE:
	ry = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ry {
		goto aF
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = rz
	if rz != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aF:
	if fp == 0 {
		by = fn
		dt = fo
		du = fq
		f3 = fr
		bz = fs
		dv = ft
		bA = fu
		dw = fv
		bB = fw
		bC = fx
		bD = fy
		dx = fz
		dy = fA
		dz = fB
		dA = fC
		dB = fD
		dC = fE
		dD = fF
		dE = fG
		dF = fH
		goto E
	}
	fI = fn
	fJ = fo
	fK = fp
	fL = fq
	fM = fr
	fN = fs
	fO = ft
	fP = fu
	fQ = fv
	fR = fw
	fS = fx
	fT = fy
	fU = fz
	fV = fA
	fW = fB
	fX = fC
	fY = fD
	fZ = fE
	f0 = fF
	f1 = fG
	f2 = fH
cN:
	rA = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < rA {
		by = fI
		dt = fJ
		du = fL
		f3 = fM
		bz = fN
		dv = fO
		bA = fP
		dw = fQ
		bB = fR
		bC = fS
		bD = fT
		dx = fU
		dy = fV
		dz = fW
		dA = fX
		dB = fY
		dC = fZ
		dD = f0
		dE = f1
		dF = f2
		goto E
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = rB
	if rB != 0 {
		by = fI
		dt = fJ
		du = fL
		f3 = fM
		bz = fN
		dv = fO
		bA = fP
		dw = fQ
		bB = fR
		bC = fS
		bD = fT
		dx = fU
		dy = fV
		dz = fW
		dA = fX
		dB = fY
		dC = fZ
		dD = f0
		dE = f1
		dF = f2
		goto E
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
	by = fI
	dt = fJ
	du = fL
	f3 = fM
	bz = fN
	dv = fO
	bA = fP
	dw = fQ
	bB = fR
	bC = fS
	bD = fT
	dx = fU
	dy = fV
	dz = fW
	dA = fX
	dB = fY
	dC = fZ
	dD = f0
	dE = f1
	dF = f2
E:
	if bA == 0 {
		goto F
	}
	rC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rC {
		goto F
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rD
	if rD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
F:
	if by == 0 {
		goto G
	}
	rE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rE {
		goto G
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rF
	if rF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
G:
	if bz == 0 {
		goto H
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rG {
		goto H
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rH
	if rH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
H:
	if bD == 0 {
		goto I
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < rI {
		goto I
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = rJ
	if rJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
I:
	if bC == 0 {
		goto J
	}
	rK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < rK {
		goto J
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = rL
	if rL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
J:
	if bB == 0 {
		goto K
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rM {
		goto K
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = rN
	if rN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
K:
	rO = m.G1
	Fn3061(m, rO+21551, f3, rO+1860)
	a = m.M
	if du == 0 {
		goto cO
	}
	rR = dt
	ic = du
	rS = dv
	rT = dz
	rU = dw
	rV = dx
	rW = dy
	rX = dB
	rY = dC
	rZ = dD
	r0 = dE
	r1 = dF
	r2 = dA
cP:
	xm = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = xm
	r3 = rR
	r4 = 0
	ie = ic
	r5 = rS
	r6 = rT
	r7 = rU
	r8 = rV
	r9 = rW
	sa = rX
	sb = rY
	sc = rZ
	sd = r0
	se = r1
	sf = r2
cQ:
	if 1073741823 < id {
		goto aG
	}
	sg = id + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = sg
	if sg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
aG:
	ig = r3
	ih = r4
	ii = r5
	ij = r7
	ik = r8
	il = r9
	im = r6
	in = sf
	io = sa
	ip = sb
	iq = sc
	ir = sd
	is = se
cR:
	if ii == 0 {
		bE = ig
		bF = ih
		bG = ij
		bH = ik
		bI = il
		bJ = im
		bK = in
		bL = io
		bM = ip
		bN = iq
		bO = ir
		bP = is
		goto L
	}
	f4 = ig
	f5 = ih
	f6 = ii
	f7 = ij
	f8 = ik
	f9 = il
	ga = im
	gb = in
	gc = io
	gd = ip
	ge = iq
	gf = ir
	gg = is
cS:
	sh = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < sh {
		bE = f4
		bF = f5
		bG = f7
		bH = f8
		bI = f9
		bJ = ga
		bK = gb
		bL = gc
		bM = gd
		bN = ge
		bO = gf
		bP = gg
		goto L
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = si
	if si != 0 {
		bE = f4
		bF = f5
		bG = f7
		bH = f8
		bI = f9
		bJ = ga
		bK = gb
		bL = gc
		bM = gd
		bN = ge
		bO = gf
		bP = gg
		goto L
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	bE = f4
	bF = f5
	bG = f7
	bH = f8
	bI = f9
	bJ = ga
	bK = gb
	bL = gc
	bM = gd
	bN = ge
	bO = gf
	bP = gg
L:
	if bP == 0 {
		goto M
	}
	sj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sj {
		goto M
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = sk
	if sk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	if bO == 0 {
		goto N
	}
	sl = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < sl {
		goto N
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = sm
	if sm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
N:
	if bN == 0 {
		goto O
	}
	sn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < sn {
		goto O
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = so
	if so != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
O:
	if bM == 0 {
		goto P
	}
	sp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < sp {
		goto P
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = sq
	if sq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
P:
	if bL == 0 {
		goto Q
	}
	sr = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sr {
		goto Q
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ss
	if ss != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
Q:
	if bK == 0 {
		goto R
	}
	st = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < st {
		goto R
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = su
	if su != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
R:
	if bJ == 0 {
		goto S
	}
	sv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sv {
		goto S
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sw
	if sw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
S:
	if bG == 0 {
		goto T
	}
	sx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < sx {
		goto T
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = sy
	if sy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
T:
	if bI == 0 {
		goto U
	}
	sz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < sz {
		goto U
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = sA
	if sA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
U:
	if bH == 0 {
		dG = bE
		dH = bF
		goto m
	}
	sB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < sB {
		dG = bE
		dH = bF
		goto m
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = sC
	if sC != 0 {
		dG = bE
		dH = bF
		goto m
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	dG = bE
	dH = bF
	goto m
aH:
	rQ = m.G1
	Fn3061(m, rQ+21551, rP, rQ+1860)
	a = m.M
	ay = 0
	rR = b
	ic = e
	rS = c
	rT = ay
	rU = ay
	rV = ay
	rW = ay
	rX = ay
	rY = ay
	rZ = ay
	r0 = ay
	r1 = ay
	r2 = ay
	goto cP
aI:
	rP = 408
	goto aH
aJ:
	iH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iH {
		goto aK
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iI
	if iI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	bQ = b + 208
	cz = 0
	n = cz
	f = cz
	q = cz
	s = cz
	t = cz
f:
	if gj != 0 {
		goto cT
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sR = m.G11
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if sQ != sR {
		goto cU
	}
	if iJ <= dJ {
		goto n
	}
	sS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(sS+dJ<<2)))
	iK = *(*int32)(unsafe.Add(a, uint32(gk)))
	if iK < 1073741824 {
		iM = iK
		gm = gk
		goto aL
	}
	gn = gk
aM:
	sT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sT + 1
	v = gn
cV:
	n6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	vP = m.G13
	if n6 == vP {
		goto cW
	}
	vQ = m.G11
	if n6 != vQ {
		goto cX
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if n7 != 2 {
		c8 = n7
		goto aN
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < n9 {
		oa = n8
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = n9 + 1
	vR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	oa = vR
cY:
	hz = *(*int32)(unsafe.Add(a, uint32(oa)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(hz)))
	if ob <= 1073741823 {
		hC = hz
		oi = eH
		oj = ob
		goto aO
	}
	c9 = hz
	da = eH
aP:
	ok = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ok {
		an = c9
		l = da
		goto o
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ol
	if ol == 0 {
		or = c9
		os = v
		ot = da
		goto aQ
	}
	an = c9
	l = da
o:
	if t == 0 {
		goto V
	}
	ou = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ou {
		goto V
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ov
	if ov != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if s == 0 {
		goto W
	}
	ow = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ow {
		goto W
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ox
	if ox != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	oy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < oy {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = oy + 1
cZ:
	oz = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v2
	v3 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	w = m.Env.PyObject_VectorcallMethod(m, v3, b+204, int32(-2147483646), int32(0))
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < oA {
		goto aR
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oB
	if oB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	hF = 0
	if w != 0 {
		goto c0
	}
	ao = hF
	ap = o
	aq = 409
	ar = 0
	as = c
	at = n
	au = f
	av = q
	aw = an
	ax = l
	goto a
cJ:
	sF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(sF))) = gi
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		rP = 407
		goto aH
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+56))
	if iw == 0 {
		goto c1
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	if ix != 0 {
		goto c2
	}
c1:
	sG = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = sG
	sH = m.G1
	sI = m.G16
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, sH+72129, b)
	a = m.M
	goto aI
c2:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[58])))
	ab = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l0, sM)
	a = m.M
	if ab == 0 {
		goto aI
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	sN = m.G11
	if iy == sN {
		goto c3
	}
	sO = m.G13
	if iy != sO {
		goto c4
	}
c3:
	iz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iz {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iz + 1
c5:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iA
	o = ab
	gj = iA
	goto aJ
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -1
	dI = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if dI == 0 {
		C = 0
		fI = C
		fJ = b
		fK = ab
		fL = e
		fM = 408
		fN = C
		fO = c
		fP = C
		fQ = C
		fR = C
		fS = C
		fT = C
		fU = C
		fV = C
		fW = C
		fX = C
		fY = C
		fZ = C
		f0 = C
		f1 = C
		f2 = C
		goto cN
	}
	sP = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(sP)+112))
	if iB != 0 {
		o = dI
		gj = iB
		goto aJ
	}
	iC = ab
	iD = dI
	iE = 408
	iF = 0
	iG = c
	goto cK
aS:
	eS = 0
	cg = b
	ch = qW
	ci = o
	cj = e
	ck = qX
	cl = qY
	cm = c
	cn = qZ
	co = eS
	cp = eS
	cq = eS
	cr = eS
	cs = q0
	ct = q1
	cu = q2
	cv = q3
	cw = q4
	cx = q5
	goto e
aT:
	qR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < qR {
		goto aU
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = qS
	if qS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	xi = Fn3163(m)
	a = m.M
	if xi != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qQ
	qT = m.G1
	if bw != 0 {
		goto c7
	}
	qU = 29282
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = qT + qU
	xj = m.G34
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_Format(m, xk, qT+56032, b+96)
	a = m.M
c6:
	qV = 0
	qW = 0
	qX = hD
	qY = qV
	qZ = bw
	q0 = qV
	q1 = n
	q2 = f
	q3 = q
	q4 = s
	q5 = t
	goto aS
X:
	ao = ia
	ap = o
	aq = 410
	ar = 0
	as = c
	at = n
	au = f
	av = w
	aw = an
	ax = l
	goto a
aV:
	ao = eJ
	ap = o
	aq = 411
	ar = 0
	as = c
	at = n
	au = f
	av = w
	aw = x
	ax = l
	goto a
Y:
	eT = h4
	eU = o
	eV = h5
	eW = h6
	eX = c
	eY = h7
	eZ = h8
	e0 = r
	e1 = w
	e2 = x
	e3 = h9
	goto C
Z:
	h4 = h0
	h5 = h1
	h6 = h2
	h7 = h3
	h8 = n
	h9 = l
	goto Y
d:
	h0 = cd
	h1 = ce
	h2 = 0
	h3 = cf
	goto Z
aW:
	cd = 0
	ce = qO
	cf = qP
	goto d
g:
	ao = dp
	ap = o
	aq = dq
	ar = dr
	as = c
	at = n
	au = r
	av = w
	aw = x
	ax = l
	goto a
aa:
	h0 = 0
	h1 = hX
	h2 = hY
	h3 = hZ
	goto Z
aX:
	qK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qK {
		goto aY
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qL
	if qL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aY:
	hW = 0
	xe = Fn3163(m)
	a = m.M
	if xe == hW {
		goto c9
	}
	dp = a2
	dq = W
	dr = hW
	goto g
da:
	cd = 0
	ce = 418
	cf = aJ
	goto d
n:
	iQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iQ {
		goto aZ
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iR
	if iR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aZ:
	sX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sX != 0 {
		goto db
	}
	cA = 0
	hh = cA
	hi = cA
	hj = cA
	hk = cA
	hl = n
	hm = q
	hn = s
	ho = t
	hp = cA
dc:
	nI = *(*int32)(unsafe.Add(a, uint32(e)))
	if nI <= 1073741823 {
		goto dd
	}
	f4 = b
	f5 = e
	f6 = c
	f7 = hi
	f8 = hj
	f9 = hk
	ga = hh
	gb = hp
	gc = hl
	gd = f
	ge = hm
	gf = hn
	gg = ho
	goto cS
cT:
	iN = m.T0[gj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if iN != 0 {
		v = iN
		goto cV
	}
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto n
	}
	sU = m.G15
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = Fn3083(m, iO, sV)
	a = m.M
	if sW != 0 {
		goto de
	}
	iP = 0
	ao = iP
	ap = o
	aq = 408
	ar = iP
	as = c
	at = n
	au = f
	av = q
	aw = s
	ax = t
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(gm))) = iM + 1
	gn = gm
	goto aM
cU:
	if iJ <= dJ {
		goto n
	}
	gl = *(*int32)(unsafe.Add(a, uint32(o+16+dJ<<2)))
	iL = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < iL {
		gn = gl
		goto aM
	}
	iM = iL
	gm = gl
	goto aL
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
p:
	ri = ev
	rj = c
	rk = ew
	rl = ex
	rm = c
	rn = ey
	ro = ez
	rp = eA
	rq = eB
	rr = eC
	rs = eD
	rt = f
	ru = eE
	rv = eF
	rw = eG
	goto cM
q:
	ev = er
	ew = es
	ex = et
	ey = ac
	ez = i
	eA = j
	eB = bq
	eC = p
	eD = ad
	eE = ae
	eF = eu
	eG = g
	goto p
a0:
	er = 0
	es = gr
	et = cC
	eu = h
	goto q
r:
	Fn3045(m, eq)
	a = m.M
	cg = b
	ch = ep
	ci = c
	cj = e
	ck = 427
	cl = d
	cm = c
	cn = jt
	co = ac
	cp = i
	cq = j
	cr = k
	cs = p
	ct = ad
	cu = f
	cv = ae
	cw = h
	cx = g
	goto e
a1:
	n5 = 0
	ep = n5
	eq = n5
	goto r
a2:
	ep = J
	eq = al
	goto r
b:
	ev = aQ
	ew = aR
	ex = aS
	ey = aT
	ez = aU
	eA = aV
	eB = aW
	eC = a0
	eD = aZ
	eE = a1
	eF = aX
	eG = aY
	goto p
a3:
	n4 = 0
	a4 = n4
	a5 = b
	a6 = nV
	a7 = c
	a8 = e
	a9 = nW
	ba = nX
	bb = c
	bc = nY
	bd = nZ
	be = n0
	bf = n4
	bg = i
	bh = j
	bi = k
	bj = d
	bk = n1
	bl = f
	bm = n2
	bn = n3
	bo = g
	goto c
s:
	nV = eh
	nW = ei
	nX = ej
	nY = 0
	nZ = ek
	n0 = el
	n1 = en
	n2 = eo
	n3 = em
	goto a3
t:
	hy = 0
	a4 = hy
	a5 = b
	a6 = ef
	a7 = c
	a8 = e
	a9 = eg
	ba = d
	bb = c
	bc = hy
	bd = aM
	be = hy
	bf = u
	bg = i
	bh = j
	bi = k
	bj = d
	bk = aN
	bl = f
	bm = aO
	bn = h
	bo = g
	goto c
ab:
	nS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nS {
		goto a4
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nT
	if nT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a4:
	vK = Fn3163(m)
	a = m.M
	if vK != 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hv
	vL = m.G1
	vM = m.G34
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	vO = m.Env.PyErr_Format(m, vN, vL+56032, b+192)
	a = m.M
df:
	nU = 0
	a4 = nU
	a5 = b
	a6 = hw
	a7 = c
	a8 = e
	a9 = gR
	ba = d
	bb = c
	bc = 0
	bd = aM
	be = b0
	bf = nU
	bg = i
	bh = j
	bi = k
	bj = d
	bk = aN
	bl = f
	bm = aO
	bn = h
	bo = g
	goto c
a5:
	ev = nQ
	ew = nR
	ex = d
	ey = P
	ez = i
	eA = j
	eB = k
	eC = d
	eD = am
	eE = H
	eF = h
	eG = g
	goto p
a6:
	nQ = 0
	nR = 441
	goto a5
a7:
	aQ = nP
	aR = 443
	aS = d
	aT = af
	aU = i
	aV = j
	aW = k
	aX = h
	aY = g
	aZ = am
	a0 = d
	a1 = H
	goto b
a8:
	nO = 0
	aQ = nO
	aR = 444
	aS = nO
	aT = E
	aU = i
	aV = j
	aW = k
	aX = h
	aY = g
	aZ = F
	a0 = d
	a1 = G
	goto b
a9:
	nN = 0
	eh = nN
	ei = nM
	ej = nN
	ek = E
	el = ag
	em = h
	en = F
	eo = G
	goto s
ba:
	nM = 444
	goto a9
bb:
	aQ = cW
	aR = 446
	aS = 0
	aT = E
	aU = i
	aV = j
	aW = k
	aX = z
	aY = g
	aZ = F
	a0 = d
	a1 = G
	goto b
ac:
	nK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nK {
		goto bc
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nL
	if nL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bc:
	vF = Fn3163(m)
	a = m.M
	if vF != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hs
	vG = m.G1
	vH = m.G34
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_Format(m, vI, vG+56032, b+144)
	a = m.M
dg:
	eh = b5
	ei = g8
	ej = 0
	ek = E
	el = ht
	em = z
	en = F
	eo = G
	goto s
ad:
	cg = b
	ch = hq
	ci = c
	cj = e
	ck = ne
	cl = hr
	cm = c
	cn = cZ
	co = E
	cp = S
	cq = R
	cr = k
	cs = d
	ct = F
	cu = f
	cv = G
	cw = T
	cx = g
	goto e
db:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iS
	iT = m.Env.PyDict_Size(m, c)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iU {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iU + 1
dh:
	sY = m.Env.PyDict_Size(m, c)
	a = m.M
	if iT == sY {
		goto di
	}
	dK = 0
	ny = dK
	nz = s
	nA = iS
	nB = dK
	nC = dK
	nD = t
	nE = n
	nF = dK
	nG = q
dj:
	vC = m.G1
	vD = m.G6
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	m.Env.PyErr_SetString(m, vE, vC+49440)
	a = m.M
	nH = 0
	aQ = nH
	aR = 420
	aS = nH
	aT = ny
	aU = nA
	aV = nB
	aW = nC
	aX = nz
	aY = nD
	aZ = nE
	a0 = nF
	a1 = nG
	goto b
di:
	cB = 0
	ac = cB
	bp = s
	i = cB
	j = cB
	bq = cB
	bR = t
	ad = n
	bS = cB
	ae = q
dk:
	sZ = m.Env.PyDict_Next(m, c, b+216, b+204, b+220)
	a = m.M
	if sZ == 0 {
		goto dl
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iV = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < iV {
		g = gp
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = iV + 1
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	g = s0
dm:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	iW = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < iW {
		p = gq
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = iW + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	p = s1
dn:
	if bR == 0 {
		goto ae
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iX {
		goto ae
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iY
	if iY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ae:
	if bS == 0 {
		goto af
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iZ {
		goto af
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = i0
	if i0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
af:
	cC = 0
	h = m.Env.PyList_New(m, cC)
	a = m.M
	if h != 0 {
		goto do
	}
	er = 0
	es = 421
	et = cC
	eu = bp
	goto q
dp:
	ny = E
	nz = c5
	nA = c6
	nB = c7
	nC = k
	nD = g
	nE = F
	nF = d
	nG = G
	goto dj
dq:
	jl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jl {
		goto bd
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jm
	if jm != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bd:
	if bq == 0 {
		goto ag
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jn {
		goto ag
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jo
	if jo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ag:
	ti = m.G26
	if k == ti {
		goto be
	}
	tj = m.G14
	if k == tj {
		goto be
	}
	tk = m.G5
	if k != tk {
		goto dr
	}
be:
	tl = m.G26
	jr = base.B2i32(k == tl)
ds:
	js = 0
	d = m.Env.PyList_New(m, js)
	a = m.M
	if jr == js {
		goto dt
	}
	jt = 0
	if d == jt {
		goto a1
	}
	ju = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tm = m.G11
	if ju == tm {
		goto du
	}
	tn = m.G13
	if ju != tn {
		goto dv
	}
du:
	jv = 0
	jw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jw {
		gB = jv
		dT = jv
		J = p
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jw + 1
	jx = 0
	gB = jx
	dT = jx
	J = p
bf:
	aB = gB
	O = 0
ah:
	if dT != 0 {
		goto dw
	}
	tG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	tH = m.G11
	if tG != tH {
		goto dx
	}
	tI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if tI <= aB {
		goto u
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(tJ+aB<<2)))
	j9 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if j9 < 1073741824 {
		gE = gC
		kb = j9
		goto bg
	}
	gF = gC
bh:
	al = gF
	dU = aB + 1
dy:
	if O == 0 {
		goto ai
	}
	kk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kk {
		goto ai
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kl
	if kl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	gG = 0
	cI = Fn3182(m, al, gG, gG)
	a = m.M
	if cI == gG {
		goto a2
	}
	km = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < km {
		goto bi
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kn
	if kn != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bi:
	tO = m.G5
	if cI == tO {
		aB = dU
		O = al
		goto ah
	}
	tP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tP <= gH {
		goto dz
	}
	ko = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ko {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ko + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gH + 1
	tQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(tQ+gH<<2))) = al
	aB = dU
	O = al
	goto ah
bj:
	er = az
	es = 425
	et = jk
	eu = h
	goto q
dB:
	tg = m.G5
	th = Fn3077(m, az, tg, b+204)
	a = m.M
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+60)) = uint8(cG)
	k = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if k != 0 {
		goto dq
	}
	jk = cG
	goto bj
aj:
	gr = 425
	jh = m.G1
	Fn3061(m, jh+34476, gr, jh+1860)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ji {
		goto a0
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jj
	if jj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	er = 0
	es = gr
	et = cC
	eu = h
	goto q
bk:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = p
	jd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jd {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jd + 1
dC:
	s5 = m.G2
	cE = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[59])))
	s7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[60])))
	s8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[61])))
	s9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[62])))
	ta = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[63])))
	az = Fn3166(m, s6, s5+1568, s7, br, s8, s9, ta)
	a = m.M
	if az == 0 {
		cF = br
		goto aj
	}
	je = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < je {
		goto bl
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jf
	if jf != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bl:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(az)+60)))
	tc = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+60)) = uint8(tc)
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jg
	if tb == jg {
		goto dB
	}
	td = m.G1
	te = m.G34
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	m.Env.PyErr_SetString(m, tf, td+58629)
	a = m.M
	jk = cC
	goto bj
dl:
	jb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jb {
		goto bm
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jc
	if jc != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	hh = bq
	hi = ac
	hj = i
	hk = j
	hl = ad
	hm = ae
	hn = bp
	ho = bR
	hp = bS
	goto dc
do:
	if bp == 0 {
		goto ak
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i1 {
		goto ak
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i2
	if i2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ak:
	i3 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[64])))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[65])))
	if i4 < 1 {
		goto dD
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	if s2 == 16 {
		i5 = m.G1
		i6 = i4 + -1
		*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[65]))) = i6
		cD = *(*int32)(unsafe.Add(a, uint32(i5+935364+i6<<2)+1428))
		sD = 0
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = sD
		*(*int64)(unsafe.Add(a, uint32(cD))) = sD
		s3 = m.Env.PyObject_Init(m, cD, dL)
		a = m.M
		m.Env.PyObject_GC_Track(m, cD)
		a = m.M
		br = cD
		goto bk
	}
dD:
	s4 = *(*int32)(unsafe.Add(a, uint32(dL)+152))
	i7 = m.T0[s4].(func(*base.Module, int32, int32) int32)(m, dL, 0)
	a = m.M
	if i7 != 0 {
		br = i7
		goto bk
	}
	i8 = m.G5
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < i9 {
		cF = i8
		goto aj
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = i9 + 1
	cF = ja
	goto aj
dr:
	jp = 0
	jq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if jp <= jq {
		jr = jq
		goto ds
	}
	ev = jp
	ew = 426
	ex = 0
	ey = ac
	ez = i
	eA = j
	eB = k
	eC = p
	eD = ad
	eE = ae
	eF = h
	eG = g
	goto p
h:
	kp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kp {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kp + 1
dE:
	gI = 430
	cJ = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[66])))
	tT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[63])))
	tU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[67])))
	tV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[68])))
	bZ = Fn3060(m, cJ+750968, tS, tT, tU, tV)
	a = m.M
	if bZ != 0 {
		goto dF
	}
	aQ = d
	aR = gI
	aS = cG
	aT = ac
	aU = i
	aV = j
	aW = k
	aX = h
	aY = g
	aZ = ad
	a0 = d
	a1 = ae
	goto b
bn:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto h
dt:
	jz = 0
	if d == jz {
		goto bo
	}
	jA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tp = m.G11
	if jA == tp {
		goto dG
	}
	tq = m.G13
	if jA != tq {
		goto dH
	}
dG:
	jB = 0
	jC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jC {
		D = p
		dO = jB
		gs = jB
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jC + 1
	jD = 0
	D = p
	dO = jD
	gs = jD
bp:
	bs = gs
	aj = 0
dI:
	if dO != 0 {
		goto dJ
	}
	ts = *(*int32)(unsafe.Add(a, uint32(D)+4))
	tt = m.G11
	if ts != tt {
		goto dK
	}
	tu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if tu <= bs {
		goto v
	}
	tv = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(tv+bs<<2)))
	jF = *(*int32)(unsafe.Add(a, uint32(gt)))
	if jF < 1073741824 {
		jH = jF
		gv = gt
		goto bq
	}
	gw = gt
br:
	jQ = bs + 1
	aA = gw
dL:
	if aj == 0 {
		goto al
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jR {
		goto al
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jS
	if jS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	dQ = 0
	B = Fn3182(m, aA, dQ, dQ)
	a = m.M
	if B == dQ {
		gA = dQ
		goto bs
	}
	tA = m.G26
	if B == tA {
		goto bt
	}
	tB = m.G14
	if B == tB {
		goto bt
	}
	tC = m.G5
	if B != tC {
		goto dM
	}
bt:
	tD = m.G26
	jV = base.B2i32(B == tD)
dN:
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if jV != 0 {
		goto dO
	}
	if 1073741823 < bt {
		goto bu
	}
	jW = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jW
	if jW != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bu:
	jX = 0
	jY = m.Env.PyLong_FromLong(m, jX)
	a = m.M
	if jY != 0 {
		aL = jY
		goto i
	}
	gA = jX
bs:
	j4 = 0
	j5 = j4
	j6 = gA
	j7 = j4
dP:
	bT = j5
	bU = D
	bV = aA
	bW = 0
	bX = j6
	bY = j7
j:
	Fn3045(m, bV)
	a = m.M
	fn = bT
	fo = b
	fp = bU
	ds = c
	fq = e
	fr = 429
	fs = d
	ft = c
	fu = bW
	fv = ac
	fw = jz
	fx = bX
	fy = bY
	fz = i
	fA = j
	fB = k
	fC = p
	fD = ad
	fE = f
	fF = ae
	fG = h
	fH = g
	goto aE
dv:
	dM = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if dM == 0 {
		goto a1
	}
	to = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(to)+112))
	if jy != 0 {
		gB = -1
		dT = jy
		J = dM
		goto bf
	}
	ep = dM
	eq = 0
	goto r
bv:
	cH = 0
	bT = cH
	bU = j8
	bV = cH
	bW = cH
	bX = cH
	bY = cH
	goto j
bo:
	j8 = 0
	goto bv
dH:
	dN = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if dN == 0 {
		goto bo
	}
	tr = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(tr)+112))
	if jE == 0 {
		j8 = dN
		goto bv
	}
	D = dN
	dO = jE
	gs = -1
	goto bp
v:
	jK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jK {
		goto bw
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jL
	if jL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bw:
	if aj == 0 {
		goto am
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jM {
		goto am
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jN
	if jN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	jO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jO {
		goto h
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jP
	if jP != 0 {
		goto h
	}
	goto bn
dJ:
	jI = m.T0[dO].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if jI != 0 {
		jQ = bs
		aA = jI
		goto dL
	}
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto v
	}
	tx = m.G15
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = Fn3083(m, jJ, ty)
	a = m.M
	if tz != 0 {
		goto dQ
	}
	dP = 0
	bT = dP
	bU = D
	bV = aj
	bW = dP
	bX = dP
	bY = dP
	goto j
bq:
	*(*int32)(unsafe.Add(a, uint32(gv))) = jH + 1
	gw = gv
	goto br
dK:
	tw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if tw <= bs {
		goto v
	}
	gu = *(*int32)(unsafe.Add(a, uint32(D+16+bs<<2)))
	jG = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < jG {
		gw = gu
		goto br
	}
	jH = jG
	gv = gu
	goto bq
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
dM:
	jT = 0
	jU = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if jT <= jU {
		jV = jU
		goto dN
	}
	j5 = B
	j6 = jT
	j7 = 0
	goto dP
i:
	jZ = 0
	dR = Fn3182(m, aA, 1, jZ)
	a = m.M
	if dR != 0 {
		goto dR
	}
	j0 = 0
	bT = j0
	bU = D
	bV = aA
	bW = aL
	bX = jZ
	bY = j0
	goto j
dO:
	if 1073741823 < bt {
		aL = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bt + 1
	if bt == 1073741823 {
		aL = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		aL = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aL = B
	goto i
dR:
	j1 = 0
	gx = Fn3182(m, aA, 2, j1)
	a = m.M
	if gx == 0 {
		bT = dR
		bU = D
		bV = aA
		bW = aL
		bX = 0
		bY = j1
		goto j
	}
	ak = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ak == 0 {
		bT = dR
		bU = D
		bV = aA
		bW = aL
		bX = 0
		bY = gx
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = gx
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = dR
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = aL
	tE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tE <= gy {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gy + 1
	tF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(tF+gy<<2))) = ak
	dS = 0
an:
	if dS == 0 {
		bs = jQ
		aj = aA
		goto dI
	}
	gA = ak
	goto bs
dS:
	gz = m.Env.PyList_Append(m, d, ak)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j2 {
		dS = gz
		goto an
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j3
	if j3 != 0 {
		dS = gz
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	dS = gz
	goto an
u:
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto bx
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bx:
	if O == 0 {
		goto ao
	}
	kg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kg {
		goto ao
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kh
	if kh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	ki = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ki {
		goto h
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kj
	if kj == 0 {
		goto bn
	}
	goto h
dw:
	kc = m.T0[dT].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if kc != 0 {
		al = kc
		dU = aB
		goto dy
	}
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto u
	}
	tL = m.G15
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = Fn3083(m, kd, tM)
	a = m.M
	if tN != 0 {
		goto dT
	}
	ep = J
	eq = O
	goto r
bg:
	*(*int32)(unsafe.Add(a, uint32(gE))) = kb + 1
	gF = gE
	goto bh
dx:
	tK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if tK <= aB {
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(J+16+aB<<2)))
	ka = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ka {
		gF = gD
		goto bh
	}
	gE = gD
	kb = ka
	goto bg
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
dz:
	tR = m.Env.PyList_Append(m, d, al)
	a = m.M
	if tR == 0 {
		aB = dU
		O = al
		goto ah
	}
	goto a2
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	tW = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[69])))
	if bu == 0 {
		eh = d
		ei = gI
		ej = cG
		ek = ac
		el = bZ
		em = h
		en = ad
		eo = ae
		goto s
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kq {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = kq + 1
dU:
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[70])))
	dV = m.Env.PyObject_VectorcallMethod(m, tY, b+204, int32(-2147483647), bu)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kr {
		goto by
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ks
	if ks != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
by:
	kt = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kt {
		goto bz
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ku
	if ku != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bz:
	kv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kv {
		goto bA
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kw
	if kw != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bA:
	if dV == 0 {
		kx = 0
		eh = kx
		ei = gI
		ej = cG
		ek = ac
		el = kx
		em = h
		en = ad
		eo = ae
		goto s
	}
	ky = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ky {
		goto bB
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = kz
	if kz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bB:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gJ {
		kB = gJ
		goto dV
	}
	kA = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kA
	kB = kA
dV:
	kC = 1
	tZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tZ < kC {
		gX = kB
		E = ac
		lI = kC
		F = ad
		G = ae
		goto dW
	}
	gK = 0
	kD = gK
	gL = gK
	aM = ac
	kE = gK
	aN = ad
	aO = ae
dX:
	t0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t0+gL)))
	kF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kF {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = kF + 1
dY:
	kG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	t1 = m.G13
	if kG == t1 {
		goto dZ
	}
	t2 = m.G11
	if kG != t2 {
		goto d0
	}
	kH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kH != 3 {
		cK = kH
		goto bC
	}
	kI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(kI)))
	kJ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < kJ {
		gM = kI
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = kJ + 1
	t3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gM = t3
d1:
	dX = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < kK {
		kL = gM
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = kK + 1
	t4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kL = t4
d2:
	gN = *(*int32)(unsafe.Add(a, uint32(kL)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(gN)))
	if kM <= 1073741823 {
		kU = kM
		kV = dX
		kW = dW
		gQ = gN
		goto bD
	}
	cL = dX
	cM = dW
	cN = gN
bE:
	kX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kX {
		P = cL
		am = cM
		H = cN
		goto w
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kY
	if kY == 0 {
		k5 = cL
		k6 = u
		k7 = cM
		k8 = cN
		goto bF
	}
	P = cL
	am = cM
	H = cN
w:
	if aN == 0 {
		goto ap
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k9 {
		goto ap
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = la
	if la != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ap:
	if aM == 0 {
		goto aq
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lb {
		goto aq
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lc
	if lc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aq:
	if aO == 0 {
		goto ar
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ld {
		goto ar
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = le
	if le != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ar:
	ui = m.G26
	if H == ui {
		goto bG
	}
	uj = m.G14
	if H == uj {
		goto bG
	}
	uk = m.G5
	if H != uk {
		goto d3
	}
bG:
	ul = m.G26
	lh = base.B2i32(H == ul)
d4:
	if lh != 0 {
		goto d5
	}
	af = P
	cQ = kE
as:
	uy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uz = m.G11
	if uy != uz {
		goto d6
	}
	lC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if lC <= d2 {
		goto bH
	}
	if d2 <= lC>>1 {
		goto bH
	}
	lD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lD {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = lD + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d2 + 1
	uA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(uA+d2<<2))) = af
x:
	lH = kD + 1
	uE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lH < uE {
		kD = lH
		gL = gL + 4
		aM = af
		kE = cQ
		aN = am
		aO = H
		goto dX
	}
	uF = *(*int32)(unsafe.Add(a, uint32(d)))
	gX = uF
	E = af
	lI = base.B2i32(cQ == 0)
	F = am
	G = H
dW:
	if 1073741823 < gX {
		goto bI
	}
	lJ = gX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lJ
	if lJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bI:
	lK = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[67])))
	gY = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[71])))
	uH = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, uG, gY, uH)
	a = m.M
	if cR == 0 {
		goto d8
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lL {
		ag = cR
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = lL + 1
	ag = cR
bJ:
	lO = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[67])))
	gZ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[72])))
	uM = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, uL, gZ, uM)
	a = m.M
	if cS == 0 {
		goto d9
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lP {
		aD = cS
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = lP + 1
	aD = cS
bK:
	uQ = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[73])))
	uR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(uR)+72))
	if lT == 0 {
		goto ea
	}
	uS = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, aD, lS)
	a = m.M
	aE = uS
eb:
	g0 = 444
	if aE != 0 {
		goto ec
	}
	lU = 0
	nV = lU
	nW = g0
	nX = lU
	nY = aD
	nZ = E
	n0 = ag
	n1 = F
	n2 = G
	n3 = h
	goto a3
bF:
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
	P = k5
	am = k7
	H = k8
	goto w
d0:
	gR = 436
	K = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if K != 0 {
		goto ed
	}
	ef = 0
	eg = gR
	goto t
bD:
	*(*int32)(unsafe.Add(a, uint32(gQ))) = kU + 1
	cL = kV
	cM = kW
	cN = gQ
	goto bE
ee:
	dY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	kR = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < kR {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = kR + 1
ef:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < kS {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = kS + 1
eg:
	gP = *(*int32)(unsafe.Add(a, uint32(u)+24))
	kT = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741824 <= kT {
		cL = dZ
		cM = dY
		cN = gP
		goto bE
	}
	kU = kT
	kV = dZ
	kW = dY
	gQ = gP
	goto bD
bC:
	if cK < 4 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3
	t5 = m.G1
	t6 = m.G34
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	t8 = m.Env.PyErr_Format(m, t7, t5+107293, b+160)
	a = m.M
	ef = 0
	eg = 436
	goto t
dZ:
	kN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kN == 3 {
		goto ee
	}
	cK = kN
	goto bC
eh:
	gO = 0
	kO = 436
	if cK < gO {
		ef = gO
		eg = kO
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cK
	kP = m.G1
	if cK == 1 {
		goto ei
	}
	kQ = 29282
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kP + kQ
	t9 = m.G34
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, kP+56032, b+176)
	a = m.M
	ef = gO
	eg = kO
	goto t
ei:
	kQ = 107829
	goto ej
ed:
	kZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kZ {
		goto bL
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = k0
	if k0 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bL:
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(ud)+112))
	b0 = m.T0[d0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if b0 == 0 {
		k1 = 0
		hv = uc + 29282
		hw = k1
		hx = k1
		goto ab
	}
	ue = m.G1
	b1 = m.T0[d0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if b1 == 0 {
		hv = ue + 107829
		hw = 0
		hx = 1
		goto ab
	}
	uf = m.G1
	cO = m.T0[d0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if cO == 0 {
		hv = uf + 29282
		hw = b1
		hx = 2
		goto ab
	}
	k2 = 0
	ug = m.T0[d0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	uh = Fn3159(m, ug, 3)
	a = m.M
	if !(k2 <= uh) {
		a4 = cO
		a5 = b
		a6 = b1
		a7 = c
		a8 = e
		a9 = gR
		ba = d
		bb = c
		bc = K
		bd = aM
		be = b0
		bf = k2
		bg = i
		bh = j
		bi = k
		bj = d
		bk = aN
		bl = f
		bm = aO
		bn = h
		bo = g
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < k3 {
		P = b1
		am = b0
		H = cO
		goto w
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = k4
	if k4 != 0 {
		P = b1
		am = b0
		H = cO
		goto w
	}
	k5 = b1
	k6 = K
	k7 = b0
	k8 = cO
	goto bF
d3:
	lf = 0
	lg = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if lf <= lg {
		lh = lg
		goto d4
	}
	nQ = lf
	nR = 437
	goto a5
d5:
	li = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[67])))
	gS = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[74])))
	un = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, um, gS, un)
	a = m.M
	if cP == 0 {
		goto ek
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lj {
		aC = cP
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = lj + 1
	aC = cP
bM:
	ur = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[75])))
	us = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(us)+72))
	if ln == 0 {
		goto el
	}
	ut = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, aC, lm)
	a = m.M
	Q = ut
em:
	lo = 441
	if Q != 0 {
		goto en
	}
	cg = b
	ch = aC
	ci = c
	cj = e
	ck = lo
	cl = d
	cm = c
	cn = 0
	co = P
	cp = i
	cq = j
	cr = k
	cs = d
	ct = am
	cu = f
	cv = H
	cw = h
	cx = g
	goto e
ek:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk == 0 {
		goto eo
	}
	uo = m.G20
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = m.Env.PyErr_GivenExceptionMatches(m, lk, up)
	a = m.M
	if uq == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eo:
	ll = Fn3064(m, gS)
	a = m.M
	if ll == 0 {
		goto a6
	}
	aC = ll
	goto bM
el:
	uu = m.Env.PyObject_GetAttr(m, aC, lm)
	a = m.M
	Q = uu
	goto em
en:
	lp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lp {
		goto bN
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lq
	if lq != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bN:
	lr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lr {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = lr + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Q
	ls = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = uv
	bv = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[77])))
	if bv == 0 {
		gT = Q
		goto eq
	}
	lt = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lt {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = lt + 1
er:
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[78])))
	d1 = m.Env.PyObject_VectorcallMethod(m, ux, b+204, int32(-2147483646), bv)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lu {
		goto bO
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lv
	if lv != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bO:
	lw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lw {
		goto bP
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lx
	if lx != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bP:
	ly = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ly {
		goto bQ
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lz
	if lz != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bQ:
	if d1 != 0 {
		goto es
	}
	gT = 0
eq:
	gU = 0
	a4 = gT
	a5 = b
	a6 = gU
	a7 = c
	a8 = e
	a9 = lo
	ba = d
	bb = c
	bc = gU
	bd = P
	be = gT
	bf = gU
	bg = i
	bh = j
	bi = k
	bj = d
	bk = am
	bl = f
	bm = H
	bn = h
	bo = g
	goto c
es:
	gV = 1
	lA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lA {
		af = d1
		cQ = gV
		goto as
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lB
	if lB != 0 {
		af = d1
		cQ = gV
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	af = d1
	cQ = gV
	goto as
d6:
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	gW = 0
	d3 = m.Env.PyObject_VectorcallMethod(m, uD, b+204, int32(-2147483646), gW)
	a = m.M
	if d3 == gW {
		nP = gW
		goto a7
	}
	lF = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < lF {
		goto x
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = lG
	if lG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	goto x
bH:
	lE = 0
	uB = m.Env.PyList_Append(m, h, af)
	a = m.M
	if lE <= uB {
		goto x
	}
	nP = lE
	goto a7
d8:
	lM = m.Env.PyErr_Occurred(m)
	a = m.M
	if lM == 0 {
		goto et
	}
	uI = m.G20
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_GivenExceptionMatches(m, lM, uJ)
	a = m.M
	if uK == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	lN = Fn3064(m, gY)
	a = m.M
	if lN == 0 {
		goto a8
	}
	ag = lN
	goto bJ
d9:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto eu
	}
	uN = m.G20
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_GivenExceptionMatches(m, lQ, uO)
	a = m.M
	if uP == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eu:
	lR = Fn3064(m, gZ)
	a = m.M
	if lR == 0 {
		goto ba
	}
	aD = lR
	goto bK
ea:
	uT = m.Env.PyObject_GetAttr(m, aD, lS)
	a = m.M
	aE = uT
	goto eb
ec:
	lV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lV {
		goto bR
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lW
	if lW != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bR:
	uU = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	uV = m.G32
	if uU == uV {
		goto ev
	}
	l2 = -2147483647
	cT = aE
	l3 = bQ
	b2 = 0
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b2
	cU = Fn3059(m, cT, l3, l2)
	a = m.M
	if b2 == 0 {
		goto at
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < l4 {
		goto at
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = l5
	if l5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
at:
	l6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < l6 {
		goto bS
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = l7
	if l7 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bS:
	if cU == 0 {
		nM = g0
		goto a9
	}
	uW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	uX = m.G32
	if uW == uX {
		goto ex
	}
	b3 = 0
	mc = bQ
	md = -2147483647
	cV = ag
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b3
	z = Fn3059(m, cV, mc, md)
	a = m.M
	if b3 == 0 {
		goto au
	}
	me = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < me {
		goto au
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = mf
	if mf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
au:
	mg = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mg {
		goto bT
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mh
	if mh != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bT:
	mi = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mi {
		goto bU
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mj
	if mj != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bU:
	cW = 0
	if z != 0 {
		goto ez
	}
	aQ = cW
	aR = g0
	aS = 0
	aT = E
	aU = i
	aV = j
	aW = k
	aX = h
	aY = g
	aZ = F
	a0 = d
	a1 = G
	goto b
ev:
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < lX {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = lX + 1
eA:
	lY = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < lY {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = lY + 1
eB:
	lZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lZ {
		goto bV
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = l1
	if l1 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bV:
	l2 = 2
	cT = g1
	l3 = b + 204
	b2 = g2
	goto ew
ex:
	g3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < l8 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = l8 + 1
eC:
	l9 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < l9 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = l9 + 1
eD:
	ma = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ma {
		goto bW
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mb
	if mb != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bW:
	b3 = g4
	mc = b + 204
	md = 2
	cV = g3
	goto ey
ez:
	mk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mk {
		goto bX
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ml
	if ml != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bX:
	if lI != 0 {
		goto eE
	}
	mm = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[67])))
	g5 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[80])))
	uZ = *(*int32)(unsafe.Add(a, uint32(g5)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, uY, g5, uZ)
	a = m.M
	if cX == 0 {
		goto eF
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mn {
		aF = cX
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = mn + 1
	aF = cX
bY:
	u3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	u4 = m.G32
	if u3 == u4 {
		goto eG
	}
	cY = aF
	b4 = 0
	mu = -2147483647
	mv = bQ
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b4
	A = Fn3059(m, cY, mv, mu)
	a = m.M
	if b4 == 0 {
		goto av
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < mw {
		goto av
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = mx
	if mx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
av:
	my = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < my {
		goto bZ
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = mz
	if mz != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bZ:
	g8 = 446
	cZ = 0
	if A != 0 {
		goto eI
	}
	mA = 0
	mT = mA
	mU = mA
	mV = cZ
eJ:
	cg = b
	ch = mT
	ci = c
	cj = e
	ck = g8
	cl = mU
	cm = c
	cn = mV
	co = E
	cp = i
	cq = j
	cr = k
	cs = d
	ct = F
	cu = f
	cv = G
	cw = z
	cx = g
	goto e
y:
	vB = m.Env.PyDict_Size(m, c)
	a = m.M
	if iT == vB {
		ac = E
		bp = c5
		i = c6
		j = c7
		bq = k
		bR = g
		ad = F
		bS = d
		ae = G
		goto dk
	}
	goto dp
b0:
	c5 = nx
	c6 = nw
	c7 = nv
	goto y
b1:
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
	nv = nr
	nw = nt
	nx = nu
	goto b0
b2:
	np = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < np {
		nv = R
		nw = S
		nx = T
		goto b0
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nq
	if nq != 0 {
		c5 = T
		c6 = S
		c7 = R
		goto y
	}
	nr = R
	ns = ah
	nt = S
	nu = T
	goto b1
eE:
	vu = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[81])))
	vv = m.G5
	if hf == vv {
		goto eK
	}
	nl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	vw = *(*int32)(unsafe.Add(a, uint32(nl)+84))
	vx = m.G33
	if nl == vx {
		goto b3
	}
	if vw&268435456 == 0 {
		goto b3
	}
eK:
	vy = m.Env.PyNumber_Remainder(m, hf, z)
	a = m.M
	ed = vy
eL:
	hg = 449
	if ed != 0 {
		goto eM
	}
	aQ = cW
	aR = hg
	aS = 0
	aT = E
	aU = i
	aV = j
	aW = k
	aX = z
	aY = g
	aZ = F
	a0 = d
	a1 = G
	goto b
eF:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto eN
	}
	u0 = m.G20
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_GivenExceptionMatches(m, mo, u1)
	a = m.M
	if u2 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eN:
	mp = Fn3064(m, g5)
	a = m.M
	if mp == 0 {
		goto bb
	}
	aF = mp
	goto bY
eG:
	g6 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < mq {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = mq + 1
eO:
	mr = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < mr {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = mr + 1
eP:
	ms = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ms {
		goto b4
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mt
	if mt != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b4:
	cY = g6
	b4 = g7
	mu = 2
	mv = b + 204
	goto eH
k:
	if j == 0 {
		goto aw
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < m7 {
		goto aw
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = m8
	if m8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	if i == 0 {
		goto ax
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < m9 {
		goto ax
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = na
	if na != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	nb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nb {
		goto b5
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nc
	if nc != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
b5:
	vm = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[81])))
	vn = m.G5
	if he == vn {
		goto eQ
	}
	nd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(nd)+84))
	vp = m.G33
	if nd == vp {
		goto b6
	}
	if vo&268435456 == 0 {
		goto b6
	}
eQ:
	vq = m.Env.PyNumber_Remainder(m, he, T)
	a = m.M
	ea = vq
eR:
	ne = 447
	if ea != 0 {
		goto eS
	}
	nf = 0
	hq = nf
	hr = nf
	goto ad
b7:
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
	R = m3
	S = m5
	T = m6
	goto k
eT:
	mW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mW {
		goto b8
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mX
	if mX != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
b8:
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(vh)+112))
	b5 = m.T0[d9].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if b5 != 0 {
		goto eU
	}
	mY = 0
	hs = vg + 29282
	ht = mY
	hu = mY
	goto ac
eI:
	mB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	u5 = m.G13
	if mB == u5 {
		goto eV
	}
	u6 = m.G11
	if mB != u6 {
		goto eW
	}
	mC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if mC != 3 {
		c0 = mC
		goto b9
	}
	mD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < mE {
		g9 = mD
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = mE + 1
	u7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g9 = u7
eX:
	d5 = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < mF {
		mG = g9
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = mF + 1
	u8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	mG = u8
eY:
	ha = *(*int32)(unsafe.Add(a, uint32(mG)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(ha)))
	if mH <= 1073741823 {
		mO = d4
		mP = mH
		mQ = d5
		hd = ha
		goto ca
	}
	c1 = d4
	c2 = d5
	c3 = ha
cb:
	mR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mR {
		R = c1
		S = c2
		T = c3
		goto k
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mS
	if mS == 0 {
		m3 = c1
		m4 = A
		m5 = c2
		m6 = c3
		goto b7
	}
	R = c1
	S = c2
	T = c3
	goto k
z:
	mT = 0
	mU = A
	mV = d8
	goto eJ
eW:
	L = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if L != 0 {
		goto eT
	}
	d8 = cZ
	goto z
ca:
	*(*int32)(unsafe.Add(a, uint32(hd))) = mP + 1
	c1 = mO
	c2 = mQ
	c3 = hd
	goto cb
eZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mL {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = mL + 1
e0:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < mM {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = mM + 1
e1:
	hc = *(*int32)(unsafe.Add(a, uint32(A)+24))
	mN = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741824 <= mN {
		c1 = d6
		c2 = d7
		c3 = hc
		goto cb
	}
	mO = d6
	mP = mN
	mQ = d7
	hd = hc
	goto ca
b9:
	if c0 < 4 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	u9 = m.G1
	va = m.G34
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	vc = m.Env.PyErr_Format(m, vb, u9+107293, b+112)
	a = m.M
	d8 = cZ
	goto z
eV:
	mI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if mI == 3 {
		goto eZ
	}
	c0 = mI
	goto b9
e2:
	hb = 0
	if c0 < hb {
		d8 = hb
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	mJ = m.G1
	if c0 == 1 {
		goto e3
	}
	mK = 29282
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mJ + mK
	vd = m.G34
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = m.Env.PyErr_Format(m, ve, mJ+56032, b+128)
	a = m.M
	d8 = hb
	goto z
e3:
	mK = 107829
	goto e4
eU:
	vi = m.G1
	b6 = m.T0[d9].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if b6 == 0 {
		hs = vi + 107829
		ht = 0
		hu = 1
		goto ac
	}
	vj = m.G1
	c4 = m.T0[d9].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if c4 == 0 {
		hs = vj + 29282
		ht = b6
		hu = 2
		goto ac
	}
	mZ = 0
	vk = m.T0[d9].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	vl = Fn3159(m, vk, 3)
	a = m.M
	if !(mZ <= vl) {
		m0 = 0
		fn = m0
		fo = b
		fp = b5
		ds = c
		fq = e
		fr = g8
		fs = mZ
		ft = c
		fu = m0
		fv = E
		fw = L
		fx = b6
		fy = c4
		fz = i
		fA = j
		fB = k
		fC = d
		fD = F
		fE = f
		fF = G
		fG = z
		fH = g
		goto aE
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m1 {
		R = b5
		S = b6
		T = c4
		goto k
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = m2
	if m2 != 0 {
		R = b5
		S = b6
		T = c4
		goto k
	}
	m3 = b5
	m4 = L
	m5 = b6
	m6 = c4
	goto b7
b6:
	vr = m.Env.PyUnicode_Format(m, he, T)
	a = m.M
	ea = vr
	goto eR
eS:
	b7 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b7 == 0 {
		hq = 0
		hr = ea
		goto ad
	}
	ng = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ng {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ng + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = R
	nh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nh {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = nh + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = ea
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = S
	ah = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ah == 0 {
		eb = 0
		a4 = eb
		a5 = b
		a6 = eb
		a7 = c
		a8 = e
		a9 = ne
		ba = eb
		bb = c
		bc = cZ
		bd = E
		be = eb
		bf = b7
		bg = S
		bh = R
		bi = k
		bj = d
		bk = F
		bl = f
		bm = G
		bn = T
		bo = g
		goto c
	}
	ni = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ni {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ni + 1
e7:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = g
	nj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if nj <= ec {
		goto cc
	}
	if ec <= nj>>1 {
		goto cc
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nk {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = nk + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ec + 1
	vs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vs+ec<<2))) = ah
	goto b2
cc:
	vt = m.Env.PyList_Append(m, e, ah)
	a = m.M
	if vt != -1 {
		goto b2
	}
	hq = 0
	hr = ah
	goto ad
b3:
	vz = m.Env.PyUnicode_Format(m, hf, z)
	a = m.M
	ed = vz
	goto eL
eM:
	aP = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aP == 0 {
		aQ = cW
		aR = hg
		aS = ed
		aT = E
		aU = i
		aV = j
		aW = k
		aX = z
		aY = g
		aZ = F
		a0 = d
		a1 = G
		goto b
	}
	nm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nm {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = nm + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = ed
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = g
	vA = Fn3176(m, e, aP)
	a = m.M
	if vA == -1 {
		ee = 0
		a4 = ee
		a5 = b
		a6 = cW
		a7 = c
		a8 = e
		a9 = hg
		ba = ee
		bb = c
		bc = ee
		bd = E
		be = ee
		bf = aP
		bg = i
		bh = j
		bi = k
		bj = d
		bk = F
		bl = f
		bm = G
		bn = z
		bo = g
		goto c
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if !(nn <= 1073741823) {
		c5 = z
		c6 = i
		c7 = j
		goto y
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = no
	if no != 0 {
		c5 = z
		c6 = i
		c7 = j
		goto y
	}
	nr = j
	ns = aP
	nt = i
	nu = z
	goto b1
dd:
	nJ = nI + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = nJ
	id = nJ
	r3 = b
	r4 = e
	ie = e
	r5 = c
	r6 = hh
	r7 = hi
	r8 = hj
	r9 = hk
	sa = hl
	sb = f
	sc = hm
	sd = hn
	se = ho
	sf = hp
	goto cQ
aQ:
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
	an = or
	l = ot
	goto o
cX:
	hD = 408
	U = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if U != 0 {
		goto fa
	}
	ao = v
	ap = o
	aq = hD
	ar = 0
	as = c
	at = n
	au = f
	av = q
	aw = s
	ax = t
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(hC))) = oj + 1
	c9 = hC
	da = oi
	goto aP
fb:
	eI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	og = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < og {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = og + 1
fc:
	hB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	oh = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741824 <= oh {
		c9 = hB
		da = eI
		goto aP
	}
	hC = hB
	oi = eI
	oj = oh
	goto aO
aN:
	if c8 < 3 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	vS = m.G1
	vT = m.G34
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = m.Env.PyErr_Format(m, vU, vS+107293, b+64)
	a = m.M
	ao = v
	ap = o
	aq = 408
	ar = 0
	as = c
	at = n
	au = f
	av = q
	aw = s
	ax = t
	goto a
cW:
	oc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if oc == 2 {
		goto fb
	}
	c8 = oc
	goto aN
fd:
	hA = 0
	od = 408
	if c8 < hA {
		ao = v
		ap = o
		aq = od
		ar = hA
		as = c
		at = n
		au = f
		av = q
		aw = s
		ax = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	oe = m.G1
	if c8 == 1 {
		goto fe
	}
	of = 29282
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oe + of
	vW = m.G34
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = m.Env.PyErr_Format(m, vX, oe+56032, b+80)
	a = m.M
	ao = v
	ap = o
	aq = od
	ar = hA
	as = c
	at = n
	au = f
	av = q
	aw = s
	ax = t
	goto a
fe:
	of = 107829
	goto ff
fa:
	om = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < om {
		goto cd
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = on
	if on != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cd:
	vZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(vZ)+112))
	bw = m.T0[hE].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if bw == 0 {
		qQ = 0
		goto aT
	}
	db = m.T0[hE].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if db == 0 {
		qQ = 1
		goto aT
	}
	oo = 0
	v0 = m.T0[hE].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	v1 = Fn3159(m, v0, 2)
	a = m.M
	if !(oo <= v1) {
		dc = 0
		e4 = db
		e5 = b
		e6 = dc
		e7 = o
		e8 = e
		e9 = hD
		fa = U
		fb = c
		fc = bw
		fd = dc
		fe = dc
		ff = dc
		fg = dc
		fh = oo
		fi = n
		fj = f
		fk = q
		fl = s
		fm = t
		goto D
	}
	op = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < op {
		an = db
		l = bw
		goto o
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oq
	if oq != 0 {
		an = db
		l = bw
		goto o
	}
	or = db
	os = U
	ot = bw
	goto aQ
c0:
	if q == 0 {
		goto ay
	}
	oC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < oC {
		goto ay
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = oD
	if oD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	oE = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[67])))
	hG = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[78])))
	v5 = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	dd = m.Env.X_PyDict_GetItem_KnownHash(m, v4, hG, v5)
	a = m.M
	if dd == 0 {
		goto fg
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < oF {
		aG = dd
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = oF + 1
	aG = dd
ce:
	v9 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	wa = m.G32
	if v9 == wa {
		goto fh
	}
	b8 = 0
	de = aG
	oM = bQ
	oN = -2147483647
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	x = Fn3059(m, de, oM, oN)
	a = m.M
	if b8 == 0 {
		goto az
	}
	oO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < oO {
		goto az
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = oP
	if oP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
az:
	oQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < oQ {
		goto cf
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = oR
	if oR != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cf:
	eJ = 0
	if x == eJ {
		ia = eJ
		goto X
	}
	oS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oS {
		goto cg
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oT
	if oT != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cg:
	oU = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[67])))
	hJ = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[82])))
	wc = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	df = m.Env.X_PyDict_GetItem_KnownHash(m, wb, hJ, wc)
	a = m.M
	if df == 0 {
		goto fj
	}
	oV = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oV {
		aH = df
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = oV + 1
	aH = df
ch:
	wg = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[83])))
	wh = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(wh)+72))
	if oZ == 0 {
		goto fk
	}
	wi = m.T0[oZ].(func(*base.Module, int32, int32) int32)(m, aH, oY)
	a = m.M
	aI = wi
fl:
	o0 = 411
	if aI != 0 {
		goto fm
	}
	bx = 0
	e4 = aH
	e5 = b
	e6 = eJ
	e7 = o
	e8 = e
	e9 = o0
	fa = bx
	fb = c
	fc = bx
	fd = bx
	fe = bx
	ff = bx
	fg = bx
	fh = bx
	fi = n
	fj = f
	fk = w
	fl = x
	fm = l
	goto D
fg:
	oG = m.Env.PyErr_Occurred(m)
	a = m.M
	if oG == 0 {
		goto fn
	}
	v6 = m.G20
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_GivenExceptionMatches(m, oG, v7)
	a = m.M
	if v8 == 0 {
		ia = hF
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	oH = Fn3064(m, hG)
	a = m.M
	if oH == 0 {
		ia = hF
		goto X
	}
	aG = oH
	goto ce
fh:
	hH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	oI = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < oI {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = oI + 1
fo:
	oJ = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < oJ {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = oJ + 1
fp:
	oK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oK {
		goto ci
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oL
	if oL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ci:
	b8 = hI
	de = hH
	oM = b + 204
	oN = 2
	goto fi
fj:
	oW = m.Env.PyErr_Occurred(m)
	a = m.M
	if oW == 0 {
		goto fq
	}
	wd = m.G20
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = m.Env.PyErr_GivenExceptionMatches(m, oW, we)
	a = m.M
	if wf == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fq:
	oX = Fn3064(m, hJ)
	a = m.M
	if oX == 0 {
		goto aV
	}
	aH = oX
	goto ch
fk:
	wj = m.Env.PyObject_GetAttr(m, aH, oY)
	a = m.M
	aI = wj
	goto fl
fm:
	o1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < o1 {
		goto cj
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = o2
	if o2 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cj:
	wk = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	wl = m.G32
	if wk == wl {
		goto fr
	}
	o7 = -2147483647
	b9 = 0
	o8 = bQ
	dg = aI
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b9
	r = Fn3059(m, dg, o8, o7)
	a = m.M
	if b9 == 0 {
		goto aA
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < o9 {
		goto aA
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = pa
	if pa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aA:
	pb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pb {
		goto ck
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = pc
	if pc != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ck:
	aJ = 0
	if r != 0 {
		goto ft
	}
	pd = 0
	eT = pd
	eU = o
	eV = o0
	eW = pd
	eX = c
	eY = aJ
	eZ = n
	e0 = f
	e1 = w
	e2 = x
	e3 = l
	goto C
fr:
	hK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	o3 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < o3 {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = o3 + 1
fu:
	o4 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < o4 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = o4 + 1
fv:
	o5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < o5 {
		goto cl
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = o6
	if o6 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cl:
	o7 = 2
	b9 = hL
	o8 = b + 204
	dg = hK
	goto fs
ft:
	if f == 0 {
		goto aB
	}
	pe = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pe {
		goto aB
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = pf
	if pf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	wm = m.G26
	if r == wm {
		goto cm
	}
	wn = m.G14
	if r == wn {
		goto cm
	}
	wo = m.G5
	if r != wo {
		goto fw
	}
cm:
	wp = m.G26
	pi = base.B2i32(r == wp)
fx:
	if pi == 0 {
		goto fy
	}
	wq = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[84])))
	wr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if pk == 0 {
		goto fz
	}
	ws = m.T0[pk].(func(*base.Module, int32, int32) int32)(m, r, pj)
	a = m.M
	V = ws
fA:
	W = 413
	if V == 0 {
		qO = W
		qP = aJ
		goto aW
	}
	wu = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[85])))
	wv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(wv)+64))
	if pm == 0 {
		goto fB
	}
	ww = m.G1
	wx = m.Env.Py_EnterRecursiveCall(m, ww+14230)
	a = m.M
	if wx != 0 {
		cd = V
		ce = W
		cf = aJ
		goto d
	}
	pn = m.T0[pm].(func(*base.Module, int32, int32, int32) int32)(m, V, pl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if pn != 0 {
		y = pn
		goto cn
	}
	wy = m.Env.PyErr_Occurred(m)
	a = m.M
	if wy != 0 {
		cd = V
		ce = W
		cf = aJ
		goto d
	}
	wz = m.G1
	wA = m.G24
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	m.Env.PyErr_SetString(m, wB, wz+53462)
	a = m.M
	cd = V
	ce = W
	cf = aJ
	goto d
fw:
	pg = 0
	ph = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if pg <= ph {
		pi = ph
		goto fx
	}
	dp = pg
	dq = 412
	dr = 0
	goto g
co:
	goto da
cp:
	m.Env.X_Py_Dealloc(m, qG)
	a = m.M
	n = qH
	f = r
	q = w
	s = x
	t = qI
	goto f
fy:
	qk = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[67])))
	hS = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[71])))
	w0 = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	dm = m.Env.X_PyDict_GetItem_KnownHash(m, wZ, hS, w0)
	a = m.M
	if dm == 0 {
		goto fC
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ql {
		aK = dm
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = ql + 1
	aK = dm
cq:
	w4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	w5 = m.G32
	if w4 == w5 {
		goto fD
	}
	cc = 0
	dn = aK
	qs = bQ
	qt = -2147483647
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cc
	a3 = Fn3059(m, dn, qs, qt)
	a = m.M
	if cc == 0 {
		goto aC
	}
	qu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < qu {
		goto aC
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = qv
	if qv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aC:
	qw = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < qw {
		goto cr
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = qx
	if qx != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cr:
	eP = 418
	do = 0
	if a3 == do {
		qO = eP
		qP = do
		goto aW
	}
	w6 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[81])))
	w7 = m.G5
	if hV == w7 {
		goto fF
	}
	qy = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	w8 = *(*int32)(unsafe.Add(a, uint32(qy)+84))
	w9 = m.G33
	if qy == w9 {
		goto cs
	}
	if w8&268435456 == 0 {
		goto cs
	}
fF:
	xa = m.Env.PyNumber_Remainder(m, hV, a3)
	a = m.M
	eQ = xa
fG:
	if eQ == 0 {
		hX = eP
		hY = a3
		hZ = do
		goto aa
	}
	qz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < qz {
		goto ct
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = qA
	if qA != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ct:
	ai = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ai != 0 {
		goto fH
	}
	cd = eQ
	ce = eP
	cf = do
	goto d
fz:
	wt = m.Env.PyObject_GetAttr(m, r, pj)
	a = m.M
	V = wt
	goto fA
cn:
	pr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pr {
		goto cu
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ps
	if ps != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cu:
	pt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	wC = m.G13
	if pt == wC {
		goto fI
	}
	wD = m.G11
	if pt != wD {
		goto fJ
	}
	pu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if pu != 2 {
		dh = pu
		goto cv
	}
	pv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(pv)))
	pw = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < pw {
		px = pv
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = pw + 1
	wE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	px = wE
fK:
	hM = *(*int32)(unsafe.Add(a, uint32(px)+4))
	py = *(*int32)(unsafe.Add(a, uint32(hM)))
	if py <= 1073741823 {
		pE = py
		pF = eK
		hP = hM
		goto cw
	}
	di = eK
	dj = hM
cx:
	pG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pG {
		Y = di
		I = dj
		goto A
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = pH
	if pH == 0 {
		pN = y
		pO = di
		pP = dj
		goto cy
	}
	Y = di
	I = dj
A:
	pQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pQ {
		goto cz
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pR
	if pR != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cz:
	if n == 0 {
		goto aD
	}
	pS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pS {
		goto aD
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pT
	if pT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aD:
	pU = m.G5
	if I == pU {
		Z = pU
		goto B
	}
	wP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	wQ = m.G27
	if wP != wQ {
		goto fL
	}
	pV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pV {
		ca = I
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = pV + 1
	ca = I
cA:
	if ca != 0 {
		goto fM
	}
	pW = 0
	eT = pW
	eU = o
	eV = 415
	eW = pW
	eX = c
	eY = aJ
	eZ = I
	e0 = r
	e1 = w
	e2 = x
	e3 = Y
	goto C
fB:
	po = 0
	pp = m.Env.PyObject_Call(m, V, pl, po)
	a = m.M
	if pp != 0 {
		y = pp
		goto cn
	}
	pq = 0
	q6 = V
	q7 = o
	q8 = W
	q9 = pq
	ra = c
	rb = po
	rc = pq
	rd = n
	re = r
	rf = w
	rg = x
	rh = l
	goto cL
cy:
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
	Y = pO
	I = pP
	goto A
fJ:
	X = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if X == 0 {
		hX = W
		hY = y
		hZ = aJ
		goto aa
	}
	pI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pI {
		goto cB
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = pJ
	if pJ != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cB:
	wM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(wM)+112))
	a2 = m.T0[hQ].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if a2 != 0 {
		goto fN
	}
	qJ = 0
	goto aX
cw:
	*(*int32)(unsafe.Add(a, uint32(hP))) = pE + 1
	di = pF
	dj = hP
	goto cx
fO:
	eL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	pC = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < pC {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = pC + 1
fP:
	hO = *(*int32)(unsafe.Add(a, uint32(y)+20))
	pD = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741824 <= pD {
		di = eL
		dj = hO
		goto cx
	}
	pE = pD
	pF = eL
	hP = hO
	goto cw
cv:
	if dh < 3 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	wF = m.G1
	wG = m.G34
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_Format(m, wH, wF+107293, b+16)
	a = m.M
	h0 = 0
	h1 = W
	h2 = y
	h3 = aJ
	goto Z
fI:
	pz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if pz == 2 {
		goto fO
	}
	dh = pz
	goto cv
fQ:
	hN = 0
	if dh < hN {
		dp = hN
		dq = W
		dr = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dh
	pA = m.G1
	if dh == 1 {
		goto fR
	}
	pB = 29282
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pA + pB
	wJ = m.G34
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, pA+56032, b+32)
	a = m.M
	dp = hN
	dq = W
	dr = y
	goto g
fR:
	pB = 107829
	goto fS
fN:
	dk = m.T0[hQ].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if dk == 0 {
		qJ = 1
		goto aX
	}
	pK = 0
	wN = m.T0[hQ].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	wO = Fn3159(m, wN, 2)
	a = m.M
	if !(pK <= wO) {
		dl = 0
		e4 = X
		e5 = b
		e6 = a2
		e7 = o
		e8 = e
		e9 = W
		fa = pK
		fb = c
		fc = dk
		fd = dl
		fe = dl
		ff = dl
		fg = dl
		fh = dl
		fi = n
		fj = r
		fk = w
		fl = x
		fm = l
		goto D
	}
	pL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < pL {
		Y = a2
		I = dk
		goto A
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = pM
	if pM != 0 {
		Y = a2
		I = dk
		goto A
	}
	pN = X
	pO = a2
	pP = dk
	goto cy
B:
	hR = 416
	eM = 0
	cb = m.Env.PyList_New(m, eM)
	a = m.M
	if cb != 0 {
		goto fT
	}
	pZ = 0
	h4 = pZ
	h5 = hR
	h6 = pZ
	h7 = eM
	h8 = Z
	h9 = Y
	goto Y
fL:
	wR = m.Env.PyNumber_Long(m, I)
	a = m.M
	ca = wR
	goto cA
fM:
	pX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pX {
		Z = ca
		goto B
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pY
	if pY != 0 {
		Z = ca
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	Z = ca
	goto B
fT:
	wS = m.Env.PyDict_SetDefaultRef(m, c, Y, cb, b+204)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aa == 0 {
		h4 = 0
		h5 = hR
		h6 = cb
		h7 = eM
		h8 = Z
		h9 = Y
		goto Y
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < p0 {
		goto cC
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = p1
	if p1 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cC:
	N = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if N != 0 {
		goto fU
	}
	p2 = 0
	qb = p2
	qc = p2
	qd = eM
fV:
	qW = qb
	qX = hR
	qY = qc
	qZ = aa
	q0 = qd
	q1 = Z
	q2 = r
	q3 = w
	q4 = x
	q5 = Y
	goto aS
l:
	qg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < qg {
		goto cD
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = qh
	if qh != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cD:
	qi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < qi {
		n = Z
		f = r
		q = w
		s = x
		t = Y
		goto f
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = qj
	if qj != 0 {
		n = Z
		f = r
		q = w
		s = x
		t = Y
		goto f
	}
	qG = N
	qH = Z
	qI = Y
	goto cp
fW:
	qe = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < qe {
		goto l
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = qf
	if qf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	goto l
fU:
	p3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < p3 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = p3 + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = Z
	p4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < p4 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = p4 + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = x
	p5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < p5 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = p5 + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = w
	wT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	wU = m.G11
	if wT != wU {
		goto f0
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if p6 <= eN {
		goto cE
	}
	if eN <= p6>>1 {
		goto cE
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p7 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = p7 + 1
f1:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = eN + 1
	wV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(wV+eN<<2))) = N
	goto l
cF:
	qb = 0
	qc = N
	qd = qa
	goto fV
f0:
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aa
	p9 = 0
	eO = m.Env.PyObject_VectorcallMethod(m, wY, b+204, int32(-2147483646), p9)
	a = m.M
	if eO != 0 {
		goto fW
	}
	qa = p9
	goto cF
cE:
	p8 = 0
	wW = m.Env.PyList_Append(m, aa, N)
	a = m.M
	if wW < p8 {
		qa = p8
		goto cF
	}
	goto l
fC:
	qm = m.Env.PyErr_Occurred(m)
	a = m.M
	if qm == 0 {
		goto f2
	}
	w1 = m.G20
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.Env.PyErr_GivenExceptionMatches(m, qm, w2)
	a = m.M
	if w3 == 0 {
		goto co
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f2:
	qn = Fn3064(m, hS)
	a = m.M
	if qn == 0 {
		goto co
	}
	aK = qn
	goto cq
fD:
	hT = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	qo = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < qo {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = qo + 1
f3:
	qp = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < qp {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = qp + 1
f4:
	qq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qq {
		goto cG
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qr
	if qr != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cG:
	cc = hU
	dn = hT
	qs = b + 204
	qt = 2
	goto fE
cs:
	xb = m.Env.PyUnicode_Format(m, hV, a3)
	a = m.M
	eQ = xb
	goto fG
fH:
	qB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qB {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = qB + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = eQ
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = l
	qC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if qC <= eR {
		goto cH
	}
	if eR <= qC>>1 {
		goto cH
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qD {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = qD + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eR + 1
	xc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(xc+eR<<2))) = ai
f7:
	qE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qE {
		f = r
		q = w
		s = x
		t = l
		goto f
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = qF
	if qF != 0 {
		f = r
		q = w
		s = x
		t = l
		goto f
	}
	qG = ai
	qH = n
	qI = l
	goto cp
cH:
	xd = m.Env.PyList_Append(m, e, ai)
	a = m.M
	if xd == -1 {
		hX = eP
		hY = ai
		hZ = do
		goto aa
	}
	goto f7
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qJ
	qM = m.G1
	if a2 != 0 {
		goto f8
	}
	qN = 29282
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qM + qN
	xf = m.G34
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = m.Env.PyErr_Format(m, xg, qM+56032, b+48)
	a = m.M
	dp = a2
	dq = W
	dr = hW
	goto g
f8:
	qN = 107829
	goto f9
c7:
	qU = 107829
	goto c8
cO:
	ig = dt
	ih = 0
	ii = dv
	ij = dw
	ik = dx
	il = dy
	im = dz
	in = dA
	io = dB
	ip = dC
	iq = dD
	ir = dE
	is = dF
	goto cR
}
func Fn5010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var uQ, b, ku, ev, kv, uR, kw, kx, cM, uS, hk, uT, ky, kz, kA, kB int32
	var kC, h, kD, kE, uU, hl, uV, cN, kF, kG, uW, uX, uY, kH, aJ, uZ int32
	var u0, hm, hn, kI, kJ, kK, kL, cO, kM, cs, kN, kO, n, kP, kQ, kR int32
	var kS, ew, u1, kT, u2, kU, u3, u4, bD, N, u5, u6, u7, u8, kV, u9 int32
	var va, kW, C, i, kX, kY, c, P, k, R, kZ, o, U, ho, t, as int32
	var k0, vb, vc, k1, k2, k3, ex, at, vd, k4, aK, u, ey, hp, k5, k6 int32
	var aR, d, e, r, f, g, j, p, s, aA, ve, vf, k7, vg, hq, k8 int32
	var hr, k9, la, hs, ht, lb, lc, vh, vi, vj, ld, le, lf, vk, hu, vl int32
	var cP, lg, lh, vm, vn, vo, li, aL, vp, vq, cQ, cR, lj, lk, hv, hw int32
	var ll, lm, bE, aS, ez, eA, vr, ln, ct, lo, lp, lq, lr, vs, eB, ls int32
	var lt, lu, lv, vt, lw, vu, lx, vv, vw, v, hx, vx, vy, vz, vA, aT int32
	var vB, ly, vC, lz, vD, vE, bF, lA, lB, lC, lD, lE, vF, vG, hy, vH int32
	var vI, vJ, lF, vK, lG, vL, vM, aM, vN, lH, vO, lI, vP, vQ, eC, lJ int32
	var lK, A, lL, lM, lN, vR, lO, vS, lP, vT, vU, cu, eD, lQ, lR, vV int32
	var vW, bG, lS, vX, lT, vY, vZ, v0, v1, v2, lU, lV, v3, lW, v4, lX int32
	var v5, v6, aB, lY, lZ, l3, v7, v8, l4, aC, l5, hz, l6, l7, l8, l9 int32
	var ma, v9, wa, mb, mc, wb, wc, md, me, mf, mg, mh, wd, we, wf, wg int32
	var mi, mj, mk, wh, wi, eE, ml, mm, z, mn, wj, hA, wk, cS, mo, mp int32
	var wl, wm, wn, mq, aF, cv, wo, wp, hB, hC, mr, ms, mt, mu, cw, bH int32
	var mv, mw, wq, bI, mx, S, my, mz, mA, mB, mC, mD, mE, mF, hD, mG int32
	var mH, mI, mJ, wr, ws, mK, mL, eF, mM, wt, mN, hE, mO, mP, cT, wu int32
	var wv, ww, wx, hF, mQ, mR, mS, wy, wz, wA, eG, mT, hG, mU, mV, hH int32
	var mW, cU, cV, mX, mY, aw, mZ, m0, wB, hI, bJ, cW, m1, wC, wD, cX int32
	var m2, m3, m4, m5, m6, y, B, wE, wF, m7, wG, m8, wH, wI, aN, m9 int32
	var wJ, na, wK, nb, wL, wM, bK, nc, nd, ne, wN, wO, aG, cY, nf, ng int32
	var wP, wQ, wR, wS, nh, ni, eH, nj, nk, nl, nm, wT, wU, nn, no, np int32
	var eI, nq, wV, nr, hJ, H, eJ, ns, au, av, aD, wW, wX, nt, wY, hK int32
	var nu, hL, nv, nw, hM, hN, nx, ny, wZ, w0, w1, nz, nA, cx, I, nB int32
	var nC, nD, w2, w3, nE, w4, w5, w6, D, nF, nG, nH, nI, nJ, nK, nL int32
	var nM, hO, cy, nN, nO, nP, nQ, hP, cZ, nR, hQ, cz, hR, nS, nT, aH int32
	var nU, nV, nW, nX, w7, w8, w9, xa, xb, nY, xc, xd, cA, nZ, xe, n0 int32
	var n1, cB, n2, n3, hS, n4, xf, xg, xh, n5, n6, n7, n8, n9, oa, ob int32
	var oc, od, oe, hT, hU, hV, of, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, hW, hX, og, oh, oi, da, db, eK, oj, ok, ol, om, on, xi, oo int32
	var op, xj, xk, xl, eL, hY, hZ, h0, h1, h2, h3, eM, eN, h4, h5, h6 int32
	var oq, or, os, ot, ou, ov, ow, ox, oy, dc, oz, oA, oB, eO, oC, oD int32
	var dd, oE, oF, q, cC, oG, oH, bL, oI, oJ, xm, h7, xn, de, oK, oL int32
	var xo, xp, xq, oM, bM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, xr, oW int32
	var xs, oX, xt, xu, bN, oY, oZ, o0, o1, o2, xv, xw, xx, o3, o4, aO int32
	var o5, o6, df, w, o7, o8, o9, xy, h8, xz, dg, pa, pb, xA, xB, xC int32
	var pc, aP, xD, xE, h9, ia, pd, pe, pf, pg, cD, ph, bO, pi, xF, bP int32
	var pj, l, pk, pl, pm, pn, po, pp, pq, pr, ps, aU, pt, pu, pv, eP int32
	var pw, xG, px, py, aV, xH, xI, pz, pA, pB, pC, aW, pD, pE, xJ, dh int32
	var xK, xL, xM, xN, xO, cE, pF, pG, xP, eQ, di, eR, pH, ib, pI, pJ int32
	var pK, pL, pM, pN, pO, eS, pP, xQ, pQ, pR, bQ, xR, xS, pS, pT, pU int32
	var pV, aX, pW, pX, xT, dj, xU, xV, xW, xX, xY, aY, pY, pZ, ic, cF int32
	var dk, eT, p0, id, p1, p2, p3, p4, p5, p6, T, p7, p8, p9, qa, qb int32
	var xZ, x0, qc, qd, eU, qe, x1, qf, ie, qg, qh, dl, x2, x3, x4, x5 int32
	var ig, qi, qj, qk, x6, x7, x8, eV, ql, ih, qm, qn, ii, qo, dm, dn int32
	var qp, qq, ax, qr, qs, x9, ij, bR, do, qt, ya, yb, dp, qu, qv, qw int32
	var qx, qy, x, E, qz, qA, qB, qC, qD, yc, ik, yd, dq, qE, qF, ye int32
	var yf, yg, qG, aQ, yh, yi, il, im, qH, qI, qJ, qK, bS, cG, qL, qM int32
	var yj, yk, bT, qN, O, qO, qP, qQ, qR, qS, qT, qU, qV, qW, in, qX int32
	var qY, qZ, yl, io, ym, dr, q0, q1, q2, yn, yo, yp, ip, yq, ds, iq int32
	var q3, q4, yr, ys, yt, yu, yv, yw, aZ, q5, q6, yx, ir, yy, dt, q7 int32
	var q8, yz, yA, yB, q9, bU, ra, rb, rc, rd, re, rf, rg, yC, yD, cH int32
	var rh, ri, eW, yE, rj, rk, rl, yF, yG, rm, rn, ro, eX, yH, rp, yI int32
	var J, is, eY, F, G, aI, yJ, yK, rq, yL, it, rr, iu, rs, rt, iv int32
	var iw, ru, rv, yM, yN, yO, rw, rx, ry, rz, yP, rA, yQ, rB, yR, yS int32
	var bV, rC, yT, rD, rE, rF, a0, K, du, rG, yU, yV, rH, rI, eZ, rJ int32
	var yW, rK, ix, rL, rM, dv, yX, yY, yZ, y0, iy, rN, rO, rP, y1, y2 int32
	var y3, e0, rQ, iz, rR, iA, rS, rT, dw, dx, rU, rV, iB, ay, rW, rX int32
	var y4, iC, bW, dy, rY, y5, y6, cI, rZ, r0, r1, r2, r3, aE, Q, r4 int32
	var r5, r6, r7, iD, r8, r9, sa, y7, y8, cJ, sb, sc, sd, se, y9, sf int32
	var sg, sh, si, sj, za, sk, sl, zb, zc, zd, dz, dA, dB, dC, dD, dE int32
	var dF, sm, sn, so, sp, sq, sr, ss, dG, st, su, sv, sw, sx, sy, sz int32
	var sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, e1, e2, e3 int32
	var e4, e5, e6, sN, sO, sP, sQ, sR, ze, sS, sT, zf, zg, zh, iE, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, az, iF, iG, sU int32
	var sV, sW, sX, sY, sZ, bX, bY, fk, fl, s0, s1, s2, s3, s4, s5, s6 int32
	var s7, s8, s9, ta, tb, tc, td, te, tf, tg, dH, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, th, fm, fn, cK, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, ti, tj, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int32
	var tk, tl, tm, tn, to, dI, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, tB, tC, tD, tE, tF, tG int32
	var tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, tS, j4, tT, tU int32
	var tV, tW, cL, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, tX int32
	var tY, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, tZ, t0, cq, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, t1, t2, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, t3, t4, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, cr, hc int32
	var hd, t5, t6, he, hf, hg, L, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, t7, t8 int32
	var t9, eb, ec, hh, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj int32
	var uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP int32
	var hi, hj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uS, v1, wx, wA, xb, xl, xH, xR, x5, x8, yw, y0, y3, zd, zh
	uQ = m.G0
	b = uQ - 224
	m.G0 = b
	ku = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[86])))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[87])))
	if kv < 1 {
		goto aF
	}
	uR = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	if uR != 12 {
		goto aF
	}
	kw = m.G1
	kx = kv + -1
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[87]))) = kx
	cM = *(*int32)(unsafe.Add(a, uint32(kw+948100+kx<<2)+3752))
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cM))) = 0
	uS = m.Env.PyObject_Init(m, cM, ev)
	a = m.M
	m.Env.PyObject_GC_Track(m, cM)
	a = m.M
	h = cM
cG:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	kD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kD {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kD + 1
cH:
	kE = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[88])))
	hl = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[89])))
	uV = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, uU, hl, uV)
	a = m.M
	if cN == 0 {
		goto cI
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kF {
		aJ = cN
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kF + 1
	aJ = cN
aG:
	uZ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u0 = m.G32
	if uZ == u0 {
		goto cJ
	}
	cO = aJ
	kM = b + 196
	cs = 0
	kN = -2147483647
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	kO = 0
	n = Fn4655(m, cO, kM, kN, kO)
	a = m.M
	if cs == kO {
		goto B
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kP {
		goto B
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kQ
	if kQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
B:
	kR = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kR {
		goto aH
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kS
	if kS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aH:
	ew = 0
	if n != 0 {
		goto cL
	}
	he = ew
	hf = h
	hg = 1009
C:
	L = 0
	V = b
	W = L
	X = he
	Y = hf
	Z = hg
	aa = L
	ab = L
	ac = L
	ad = L
	ae = L
	af = L
	ag = L
	ah = L
	ai = L
	aj = L
	ak = L
	al = L
	am = L
	an = L
	ao = L
	ap = L
	aq = L
	ar = L
a:
	t7 = m.G1
	Fn4659(m, t7+23388, Z, t7+1823)
	a = m.M
	t8 = 0
	t9 = V
	eb = W
	ec = X
	hh = Y
	ed = aa
	ee = ab
	ef = ac
	eg = ad
	eh = ae
	ei = af
	ej = ag
	ek = ah
	el = ai
	em = aj
	en = ak
	eo = al
	ep = am
	eq = an
	er = ao
	es = ap
	et = aq
	eu = ar
cM:
	if ed == 0 {
		goto D
	}
	ua = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ua {
		goto D
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ub
	if ub != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
D:
	if eu == 0 {
		goto E
	}
	uc = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < uc {
		goto E
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ud
	if ud != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
E:
	if et == 0 {
		goto F
	}
	ue = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ue {
		goto F
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = uf
	if uf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
F:
	if es == 0 {
		goto G
	}
	ug = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ug {
		goto G
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uh
	if uh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
G:
	if er == 0 {
		goto H
	}
	ui = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ui {
		goto H
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = uj
	if uj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
H:
	if eq == 0 {
		goto I
	}
	uk = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < uk {
		goto I
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = ul
	if ul != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
I:
	if ep == 0 {
		goto J
	}
	um = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < um {
		goto J
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = un
	if un != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
J:
	if eo == 0 {
		goto K
	}
	uo = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < uo {
		goto K
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = up
	if up != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
K:
	if en == 0 {
		goto L
	}
	uq = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < uq {
		goto L
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ur
	if ur != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
L:
	if em == 0 {
		goto M
	}
	us = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < us {
		goto M
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ut
	if ut != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
M:
	if el == 0 {
		goto N
	}
	uu = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < uu {
		goto N
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = uv
	if uv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
N:
	if ek == 0 {
		goto O
	}
	uw = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < uw {
		goto O
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ux
	if ux != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
O:
	if ej == 0 {
		goto P
	}
	uy = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < uy {
		goto P
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = uz
	if uz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
P:
	if ei == 0 {
		goto Q
	}
	uA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < uA {
		goto Q
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = uB
	if uB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
Q:
	if eh == 0 {
		goto R
	}
	uC = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < uC {
		goto R
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = uD
	if uD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
R:
	if eg == 0 {
		goto S
	}
	uE = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < uE {
		goto S
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = uF
	if uF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
S:
	if ef == 0 {
		goto T
	}
	uG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < uG {
		goto T
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = uH
	if uH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
T:
	if ee == 0 {
		goto U
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < uI {
		goto U
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = uJ
	if uJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
U:
	if eb == 0 {
		goto V
	}
	uK = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < uK {
		goto V
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = uL
	if uL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
V:
	if ec == 0 {
		goto W
	}
	uM = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < uM {
		goto W
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = uN
	if uN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
W:
	uO = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < uO {
		goto aI
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = uP
	if uP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
aI:
	m.G0 = t9 + 224
	return t8
aF:
	hk = 0
	uT = *(*int32)(unsafe.Add(a, uint32(ev)+152))
	ky = m.T0[uT].(func(*base.Module, int32, int32) int32)(m, ev, hk)
	a = m.M
	if ky != 0 {
		h = ky
		goto cG
	}
	kz = 1004
	kA = m.G5
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < kB {
		he = hk
		hf = kA
		hg = kz
		goto C
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = kB + 1
	he = hk
	hf = kC
	hg = kz
	goto C
aJ:
	he = 0
	hf = h
	hg = 1009
	goto C
cI:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto cN
	}
	uW = m.G20
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, kG, uX)
	a = m.M
	if uY == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	kH = Fn4666(m, hl)
	a = m.M
	if kH == 0 {
		goto aJ
	}
	aJ = kH
	goto aG
cJ:
	hm = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < kI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = kI + 1
cO:
	kJ = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < kJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(hm))) = kJ + 1
cP:
	kK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kK {
		goto aK
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kL
	if kL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aK:
	cO = hm
	kM = b + 192
	cs = hn
	kN = 2
	goto cK
cL:
	u1 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[90])))
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if kU == 0 {
		goto cQ
	}
	u3 = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, l0, kT)
	a = m.M
	bD = u3
cR:
	if bD != 0 {
		goto cS
	}
	N = 0
	V = b
	W = N
	X = ew
	Y = h
	Z = 1011
	aa = n
	ab = N
	ac = N
	ad = N
	ae = N
	af = N
	ag = N
	ah = N
	ai = N
	aj = N
	ak = N
	al = N
	am = N
	an = N
	ao = N
	ap = N
	aq = N
	ar = N
	goto a
cQ:
	u4 = m.Env.PyObject_GetAttr(m, l0, kT)
	a = m.M
	bD = u4
	goto cR
cS:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[91])))
	u7 = m.Env.PyObject_GetOptionalAttr(m, bD, u6, b+192)
	a = m.M
	if u7 != 0 {
		goto cT
	}
	u8 = m.G26
	kV = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < kV {
		goto cU
	}
	u9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(u9))) = kV + 1
cU:
	va = m.G26
	i = va
cV:
	kX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kX {
		goto aL
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kY
	if kY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aL:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto cW
	}
	P = 0
	V = b
	W = P
	X = ew
	Y = h
	Z = 1013
	aa = n
	ab = P
	ac = P
	ad = P
	ae = P
	af = P
	ag = P
	ah = P
	ai = P
	aj = P
	ak = P
	al = P
	am = P
	an = P
	ao = P
	ap = P
	aq = P
	ar = i
	goto a
k:
	if cr == 0 {
		goto X
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < t5 {
		goto X
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = t6
	if t6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
X:
	V = gR
	W = hc
	X = hd
	Y = gS
	Z = gT
	aa = gU
	ab = gV
	ac = gW
	ad = gX
	ae = gY
	af = gZ
	ag = g0
	ah = g1
	ai = g2
	aj = g3
	ak = g4
	al = g5
	am = g6
	an = g7
	ao = g8
	ap = g9
	aq = ha
	ar = hb
	goto a
aM:
	t3 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < t3 {
		gR = gs
		gS = gu
		gT = gv
		gU = gw
		gV = gx
		gW = gy
		gX = gz
		gY = gA
		gZ = gB
		g0 = gC
		g1 = gD
		g2 = gE
		g3 = gF
		g4 = gG
		g5 = gH
		g6 = gI
		g7 = gJ
		g8 = gK
		g9 = gL
		ha = gM
		hb = gN
		cr = gO
		hc = gP
		hd = gQ
		goto k
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = t4
	if t4 != 0 {
		gR = gs
		gS = gu
		gT = gv
		gU = gw
		gV = gx
		gW = gy
		gX = gz
		gY = gA
		gZ = gB
		g0 = gC
		g1 = gD
		g2 = gE
		g3 = gF
		g4 = gG
		g5 = gH
		g6 = gI
		g7 = gJ
		g8 = gK
		g9 = gL
		ha = gM
		hb = gN
		cr = gO
		hc = gP
		hd = gQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	gR = gs
	gS = gu
	gT = gv
	gU = gw
	gV = gx
	gW = gy
	gX = gz
	gY = gA
	gZ = gB
	g0 = gC
	g1 = gD
	g2 = gE
	g3 = gF
	g4 = gG
	g5 = gH
	g6 = gI
	g7 = gJ
	g8 = gK
	g9 = gL
	ha = gM
	hb = gN
	cr = gO
	hc = gP
	hd = gQ
	goto k
aN:
	if j6 == 0 {
		gR = j5
		gS = j7
		gT = j8
		gU = j9
		gV = ka
		gW = kb
		gX = kc
		gY = kd
		gZ = ke
		g0 = kf
		g1 = kg
		g2 = kh
		g3 = ki
		g4 = kj
		g5 = kk
		g6 = kl
		g7 = km
		g8 = kn
		g9 = ko
		ha = kp
		hb = kq
		cr = kr
		hc = ks
		hd = kt
		goto k
	}
	gs = j5
	gt = j6
	gu = j7
	gv = j8
	gw = j9
	gx = ka
	gy = kb
	gz = kc
	gA = kd
	gB = ke
	gC = kf
	gD = kg
	gE = kh
	gF = ki
	gG = kj
	gH = kk
	gI = kl
	gJ = km
	gK = kn
	gL = ko
	gM = kp
	gN = kq
	gO = kr
	gP = ks
	gQ = kt
	goto aM
l:
	if cq == 0 {
		goto Y
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < t1 {
		goto Y
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = t2
	if t2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
Y:
	j5 = f2
	j6 = f3
	j7 = f4
	j8 = f5
	j9 = f7
	ka = f8
	kb = f9
	kc = ga
	kd = gb
	ke = gc
	kf = gd
	kg = ge
	kh = gf
	ki = gg
	kj = gh
	kk = gn
	kl = f6
	km = gi
	kn = gj
	ko = gk
	kp = gl
	kq = gm
	kr = gp
	ks = gq
	kt = gr
	goto aN
f:
	tZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < tZ {
		cq = bZ
		f2 = b0
		f3 = b1
		f4 = b2
		f5 = b3
		f6 = b4
		f7 = b5
		f8 = b6
		f9 = b7
		ga = b8
		gb = b9
		gc = ca
		gd = cb
		ge = cc
		gf = cd
		gg = ce
		gh = cf
		gi = cg
		gj = ch
		gk = ci
		gl = cj
		gm = ck
		gn = cl
		gp = cm
		gq = co
		gr = cp
		goto l
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = t0
	if t0 != 0 {
		cq = bZ
		f2 = b0
		f3 = b1
		f4 = b2
		f5 = b3
		f6 = b4
		f7 = b5
		f8 = b6
		f9 = b7
		ga = b8
		gb = b9
		gc = ca
		gd = cb
		ge = cc
		gf = cd
		gg = ce
		gh = cf
		gi = cg
		gj = ch
		gk = ci
		gl = cj
		gm = ck
		gn = cl
		gp = cm
		gq = co
		gr = cp
		goto l
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	cq = bZ
	f2 = b0
	f3 = b1
	f4 = b2
	f5 = b3
	f6 = b4
	f7 = b5
	f8 = b6
	f9 = b7
	ga = b8
	gb = b9
	gc = ca
	gd = cb
	ge = cc
	gf = cd
	gg = ce
	gh = cf
	gi = cg
	gj = ch
	gk = ci
	gl = cj
	gm = ck
	gn = cl
	gp = cm
	gq = co
	gr = cp
	goto l
c:
	if bA == 0 {
		cq = bc
		f2 = bd
		f3 = be
		f4 = bf
		f5 = bg
		f6 = bh
		f7 = bi
		f8 = bj
		f9 = bk
		ga = bl
		gb = bm
		gc = bn
		gd = bo
		ge = bp
		gf = bq
		gg = br
		gh = bs
		gi = bt
		gj = bu
		gk = bv
		gl = bw
		gm = bx
		gn = by
		gp = bz
		gq = bB
		gr = bC
		goto l
	}
	bZ = bc
	b0 = bd
	b1 = be
	b2 = bf
	b3 = bg
	b4 = bh
	b5 = bi
	b6 = bj
	b7 = bk
	b8 = bl
	b9 = bm
	ca = bn
	cb = bo
	cc = bp
	cd = bq
	ce = br
	cf = bs
	cg = bt
	ch = bu
	ci = bv
	cj = bw
	ck = bx
	cl = by
	cm = bz
	cn = bA
	co = bB
	cp = bC
	goto f
Z:
	tX = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < tX {
		bc = dJ
		bd = dK
		be = dL
		bf = dN
		bg = dO
		bh = dP
		bi = dQ
		bj = dR
		bk = dS
		bl = dT
		bm = dU
		bn = dV
		bo = dW
		bp = dX
		bq = dY
		br = dZ
		bs = d0
		bt = d1
		bu = d2
		bv = d3
		bw = d4
		bx = d5
		by = d6
		bz = d7
		bA = d8
		bB = d9
		bC = ea
		goto c
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = tY
	if tY != 0 {
		bc = dJ
		bd = dK
		be = dL
		bf = dN
		bg = dO
		bh = dP
		bi = dQ
		bj = dR
		bk = dS
		bl = dT
		bm = dU
		bn = dV
		bo = dW
		bp = dX
		bq = dY
		br = dZ
		bs = d0
		bt = d1
		bu = d2
		bv = d3
		bw = d4
		bx = d5
		by = d6
		bz = d7
		bA = d8
		bB = d9
		bC = ea
		goto c
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	bc = dJ
	bd = dK
	be = dL
	bf = dN
	bg = dO
	bh = dP
	bi = dQ
	bj = dR
	bk = dS
	bl = dT
	bm = dU
	bn = dV
	bo = dW
	bp = dX
	bq = dY
	br = dZ
	bs = d0
	bt = d1
	bu = d2
	bv = d3
	bw = d4
	bx = d5
	by = d6
	bz = d7
	bA = d8
	bB = d9
	bC = ea
	goto c
aO:
	cL = 0
	dJ = tT
	dK = b
	dL = tU
	dM = bL
	dN = h
	dO = tV
	dP = q
	dQ = n
	dR = cL
	dS = cL
	dT = cL
	dU = cL
	dV = d
	dW = e
	dX = r
	dY = f
	dZ = g
	d0 = j
	d1 = t
	d2 = o
	d3 = k
	d4 = c
	d5 = i
	d6 = p
	d7 = tW
	d8 = u
	d9 = cL
	ea = cL
	goto Z
aP:
	j4 = 0
	tT = j4
	tU = j4
	tV = 1020
	tW = j4
	goto aO
m:
	tS = 0
	bZ = fL
	b0 = b
	b1 = tS
	b2 = h
	b3 = fM
	b4 = fN
	b5 = n
	b6 = fO
	b7 = fP
	b8 = fQ
	b9 = fR
	ca = fS
	cb = fT
	cc = fU
	cd = fV
	ce = fW
	cf = fX
	cg = t
	ch = o
	ci = k
	cj = c
	ck = i
	cl = fY
	cm = tS
	cn = fZ
	co = f0
	cp = f1
	goto f
aQ:
	tR = 0
	fL = tR
	fM = tC
	fN = tD
	fO = tE
	fP = tF
	fQ = tG
	fR = tH
	fS = tI
	fT = tJ
	fU = tK
	fV = tL
	fW = tM
	fX = tN
	fY = tO
	fZ = tP
	f0 = tQ
	f1 = tR
	goto m
aa:
	tB = 0
	tC = jR
	tD = jS
	tE = tB
	tF = jT
	tG = jU
	tH = jV
	tI = jW
	tJ = jX
	tK = jY
	tL = jZ
	tM = j0
	tN = j1
	tO = j2
	tP = j3
	tQ = tB
	goto aQ
aR:
	jR = tp
	jS = tq
	jT = 0
	jU = tr
	jV = ts
	jW = tt
	jX = tu
	jY = tv
	jZ = tw
	j0 = tx
	j1 = ty
	j2 = tz
	j3 = tA
	goto aa
b:
	tp = a1
	tq = a2
	tr = 0
	ts = a3
	tt = a4
	tu = a5
	tv = a6
	tw = a7
	tx = a8
	ty = a9
	tz = ba
	tA = bb
	goto aR
aS:
	dI = 0
	fL = tk
	fM = tl
	fN = q
	fO = dI
	fP = dI
	fQ = dI
	fR = tm
	fS = d
	fT = e
	fU = r
	fV = f
	fW = g
	fX = tn
	fY = to
	fZ = u
	f0 = dI
	f1 = dI
	goto m
aT:
	a1 = 1023
	a2 = q
	a3 = 0
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = j
	ba = w
	bb = u
	goto b
aU:
	if ju == 0 {
		bc = js
		bd = b
		be = jt
		bf = h
		bg = jv
		bh = jw
		bi = n
		bj = jx
		bk = jy
		bl = jz
		bm = jA
		bn = jB
		bo = jC
		bp = jD
		bq = jE
		br = jF
		bs = jG
		bt = jH
		bu = jI
		bv = jJ
		bw = jK
		bx = jL
		by = jM
		bz = jN
		bA = jO
		bB = jP
		bC = jQ
		goto c
	}
	dJ = js
	dK = b
	dL = jt
	dM = ju
	dN = h
	dO = jv
	dP = jw
	dQ = n
	dR = jx
	dS = jy
	dT = jz
	dU = jA
	dV = jB
	dW = jC
	dX = jD
	dY = jE
	dZ = jF
	d0 = jG
	d1 = jH
	d2 = jI
	d3 = jJ
	d4 = jK
	d5 = jL
	d6 = jM
	d7 = jN
	d8 = jO
	d9 = jP
	ea = jQ
	goto Z
n:
	ti = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ti {
		goto aV
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = tj
	if tj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aV:
	js = fm
	jt = fn
	ju = fo
	jv = fp
	jw = fr
	jx = fq
	jy = fI
	jz = fs
	jA = ft
	jB = fu
	jC = fv
	jD = fw
	jE = fx
	jF = fy
	jG = fz
	jH = fC
	jI = fD
	jJ = fE
	jK = fF
	jL = fG
	jM = fH
	jN = fB
	jO = fK
	jP = fJ
	jQ = fA
	goto aU
ab:
	th = 0
	fm = i4
	fn = th
	cK = i5
	fo = i6
	fp = i7
	fq = i8
	fr = i9
	fs = ja
	ft = jb
	fu = jc
	fv = jd
	fw = je
	fx = jf
	fy = jg
	fz = jh
	fA = ji
	fB = th
	fC = jj
	fD = jk
	fE = jl
	fF = jm
	fG = jn
	fH = jo
	fI = jp
	fJ = jq
	fK = jr
	goto n
ac:
	i4 = 0
	i5 = iH
	i6 = iI
	i7 = iJ
	i8 = iK
	i9 = iL
	ja = iM
	jb = iN
	jc = iO
	jd = iP
	je = iQ
	jf = iR
	jg = iS
	jh = iT
	ji = iU
	jj = iV
	jk = iW
	jl = iX
	jm = iY
	jn = iZ
	jo = i0
	jp = i1
	jq = i2
	jr = i3
	goto ab
cT:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if kW != 0 {
		i = kW
		goto cV
	}
	C = 0
	iH = bD
	iI = C
	iJ = 1010
	iK = C
	iL = C
	iM = C
	iN = C
	iO = C
	iP = C
	iQ = C
	iR = C
	iS = C
	iT = C
	iU = C
	iV = C
	iW = C
	iX = C
	iY = C
	iZ = C
	i0 = C
	i1 = C
	i2 = C
	i3 = C
	goto ac
cW:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		R = 0
		V = b
		W = R
		X = ew
		Y = h
		Z = 1014
		aa = n
		ab = R
		ac = R
		ad = R
		ae = R
		af = R
		ag = R
		ah = R
		ai = R
		aj = R
		ak = R
		al = R
		am = R
		an = R
		ao = R
		ap = R
		aq = c
		ar = i
		goto a
	}
	kZ = 0
	o = m.Env.PySet_New(m, kZ)
	a = m.M
	if o == 0 {
		U = 0
		V = b
		W = U
		X = kZ
		Y = h
		Z = 1016
		aa = n
		ab = U
		ac = U
		ad = U
		ae = U
		af = U
		ag = U
		ah = U
		ai = U
		aj = U
		ak = U
		al = U
		am = U
		an = U
		ao = U
		ap = k
		aq = c
		ar = i
		goto a
	}
	ho = 0
	t = m.Env.PySet_New(m, ho)
	a = m.M
	if t == 0 {
		as = 0
		V = b
		W = as
		X = ho
		Y = h
		Z = 1017
		aa = n
		ab = as
		ac = as
		ad = as
		ae = as
		af = as
		ag = as
		ah = as
		ai = as
		aj = as
		ak = as
		al = as
		am = as
		an = as
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vb = m.G11
	if k0 == vb {
		goto cX
	}
	vc = m.G13
	if k0 != vc {
		goto cY
	}
cX:
	k1 = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < k2 {
		u = n
		ey = k1
		hp = k1
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = k2 + 1
	k3 = 0
	u = n
	ey = k3
	hp = k3
aW:
	k5 = b + 196
	k6 = b + 192 | 4
	aR = 0
	d = aR
	e = aR
	r = aR
	f = aR
	g = aR
	j = aR
	p = aR
	s = aR
	aA = hp
g:
	if ey != 0 {
		goto cZ
	}
	ve = *(*int32)(unsafe.Add(a, uint32(u)+4))
	vf = m.G11
	k7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ve != vf {
		goto c0
	}
	if k7 <= aA {
		goto o
	}
	vg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(vg+aA<<2)))
	k8 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if k8 < 1073741824 {
		la = k8
		hs = hq
		goto aX
	}
	ht = hq
aY:
	q = ht
	cC = aA + 1
c1:
	if s == 0 {
		goto ad
	}
	oG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oG {
		goto ad
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = oH
	if oH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oI {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = oI + 1
c2:
	oJ = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[88])))
	h7 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[92])))
	xn = *(*int32)(unsafe.Add(a, uint32(h7)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, xm, h7, xn)
	a = m.M
	if de == 0 {
		goto c3
	}
	oK = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < oK {
		bM = de
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = oK + 1
	bM = de
aZ:
	oN = m.Env.PyObject_IsInstance(m, bL, bM)
	a = m.M
	if oN != -1 {
		goto c4
	}
	oO = 0
	tT = bM
	tU = oO
	tV = 1020
	tW = oO
	goto aO
cY:
	ex = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if ex == 0 {
		at = 0
		V = b
		W = at
		X = ho
		Y = h
		Z = 1019
		aa = n
		ab = at
		ac = at
		ad = at
		ae = at
		af = at
		ag = at
		ah = at
		ai = at
		aj = at
		ak = at
		al = at
		am = at
		an = t
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(vd)+112))
	if k4 != 0 {
		u = ex
		ey = k4
		hp = -1
		goto aW
	}
	aK = 0
	a1 = 1019
	a2 = aK
	a3 = aK
	a4 = aK
	a5 = aK
	a6 = aK
	a7 = aK
	a8 = aK
	a9 = aK
	ba = aK
	bb = ex
	goto b
a0:
	dH = 0
	iH = s8
	iI = dH
	iJ = s9
	iK = dH
	iL = q
	iM = ta
	iN = tb
	iO = tc
	iP = td
	iQ = te
	iR = tf
	iS = tg
	iT = l
	iU = dH
	iV = t
	iW = o
	iX = k
	iY = c
	iZ = i
	i0 = w
	i1 = dH
	i2 = dH
	i3 = u
	goto ac
a1:
	s8 = s0
	s9 = s1
	ta = 0
	tb = s2
	tc = s3
	td = s4
	te = s5
	tf = s6
	tg = s7
	goto a0
p:
	a1 = fk
	a2 = q
	a3 = fl
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
a2:
	bY = 0
	i4 = aY
	i5 = cF
	i6 = bY
	i7 = 1028
	i8 = bY
	i9 = q
	ja = bY
	jb = bY
	jc = d
	jd = e
	je = r
	jf = f
	jg = g
	jh = l
	ji = bY
	jj = t
	jk = o
	jl = k
	jm = c
	jn = i
	jo = w
	jp = bY
	jq = bY
	jr = u
	goto ab
a3:
	bX = 0
	bZ = bX
	b0 = b
	b1 = sU
	b2 = h
	b3 = sV
	b4 = q
	b5 = n
	b6 = bX
	b7 = bX
	b8 = bX
	b9 = sW
	ca = d
	cb = e
	cc = sX
	cd = sY
	ce = sZ
	cf = l
	cg = t
	ch = o
	ci = k
	cj = c
	ck = i
	cl = w
	cm = bX
	cn = u
	co = bX
	cp = bX
	goto f
ae:
	sU = T
	sV = iF
	sW = iG
	sX = r
	sY = f
	sZ = g
	goto a3
af:
	az = 0
	if e9 == az {
		bc = e7
		bd = b
		be = e8
		bf = h
		bg = fa
		bh = fb
		bi = n
		bj = az
		bk = az
		bl = fc
		bm = fd
		bn = d
		bo = e
		bp = fe
		bq = ff
		br = fg
		bs = fh
		bt = t
		bu = o
		bv = k
		bw = c
		bx = i
		by = fi
		bz = az
		bA = fj
		bB = az
		bC = az
		goto c
	}
	fm = e7
	fn = e8
	cK = e9
	fo = az
	fp = fa
	fq = az
	fr = fb
	fs = fc
	ft = fd
	fu = d
	fv = e
	fw = fe
	fx = ff
	fy = fg
	fz = fh
	fA = az
	fB = az
	fC = t
	fD = o
	fE = k
	fF = c
	fG = i
	fH = fi
	fI = az
	fJ = az
	fK = fj
	goto n
a4:
	sQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < sQ {
		goto a5
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = sR
	if sR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a5:
	ze = Fn4931(m)
	a = m.M
	if ze != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sP
	sS = m.G1
	if bR != 0 {
		goto c6
	}
	sT = 29282
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = sS + sT
	zf = m.G34
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.Env.PyErr_Format(m, zg, sS+56032, b+96)
	a = m.M
c5:
	iE = 0
	e7 = iE
	e8 = 0
	e9 = bR
	fa = 1028
	fb = q
	fc = iE
	fd = iE
	fe = r
	ff = f
	fg = g
	fh = l
	fi = w
	fj = u
	goto af
a6:
	a1 = 1033
	a2 = q
	a3 = 0
	a4 = d
	a5 = e
	a6 = r
	a7 = x
	a8 = E
	a9 = l
	ba = w
	bb = u
	goto b
a7:
	a1 = sN
	a2 = q
	a3 = sO
	a4 = d
	a5 = e
	a6 = O
	a7 = x
	a8 = E
	a9 = l
	ba = w
	bb = u
	goto b
q:
	sN = e6
	sO = 0
	goto a7
a8:
	sU = aZ
	sV = 1036
	sW = 0
	sX = O
	sY = x
	sZ = E
	goto a3
r:
	s0 = e1
	s1 = e2
	s2 = e3
	s3 = e4
	s4 = e5
	s5 = O
	s6 = x
	s7 = E
	goto a1
a9:
	sM = 0
	fm = sM
	fn = st
	cK = su
	fo = sv
	fp = sw
	fq = sx
	fr = sy
	fs = sz
	ft = sA
	fu = sB
	fv = sC
	fw = sD
	fx = sE
	fy = sF
	fz = sG
	fA = sH
	fB = sM
	fC = t
	fD = o
	fE = k
	fF = c
	fG = i
	fH = sI
	fI = sJ
	fJ = sK
	fK = sL
	goto n
ba:
	dG = 0
	st = sm
	su = sn
	sv = dG
	sw = so
	sx = dG
	sy = q
	sz = sp
	sA = sq
	sB = sr
	sC = ss
	sD = O
	sE = x
	sF = E
	sG = l
	sH = dG
	sI = w
	sJ = dG
	sK = dG
	sL = u
	goto a9
h:
	sm = dA
	sn = dB
	so = dC
	sp = 0
	sq = dD
	sr = dE
	ss = dF
	goto ba
c8:
	si = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < si {
		goto bb
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = sj
	if sj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bb:
	za = Fn4931(m)
	a = m.M
	if za != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sh
	sk = m.G1
	if bW != 0 {
		goto da
	}
	sl = 29282
db:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sk + sl
	zb = m.G34
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	zd = m.Env.PyErr_Format(m, zc, sk+56032, b+48)
	a = m.M
c9:
	dz = 0
	iH = J
	iI = bW
	iJ = iB
	iK = dz
	iL = q
	iM = dz
	iN = 0
	iO = F
	iP = G
	iQ = O
	iR = x
	iS = E
	iT = l
	iU = dz
	iV = t
	iW = o
	iX = k
	iY = c
	iZ = i
	i0 = w
	i1 = dz
	i2 = dz
	i3 = u
	goto ac
d:
	if p == 0 {
		goto ag
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < o7 {
		goto ag
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = o8
	if o8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	o9 = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[88])))
	h8 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[93])))
	xz = *(*int32)(unsafe.Add(a, uint32(h8)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, xy, h8, xz)
	a = m.M
	if dg == 0 {
		goto dc
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pa {
		aP = dg
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pa + 1
	aP = dg
bc:
	xD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	xE = m.G32
	if xD == xE {
		goto dd
	}
	cD = aP
	ph = -2147483647
	bO = 0
	pi = k5
de:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	xF = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[94])))
	if bP == 0 {
		pr = cD
		ps = bO
		goto df
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pj {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = pj + 1
dg:
	l = m.Env.PyObject_Vectorcall(m, cD, pi, ph, bP)
	a = m.M
	if bO == 0 {
		goto ah
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pk {
		goto ah
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pl
	if pl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ah:
	pm = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pm {
		goto bd
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pn
	if pn != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bd:
	po = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < po {
		goto be
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pp
	if pp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
be:
	if l != 0 {
		goto dh
	}
	pq = 0
	pr = pq
	ps = pq
df:
	aU = 0
	js = pr
	jt = aU
	ju = ps
	jv = 1023
	jw = q
	jx = aU
	jy = aU
	jz = aU
	jA = aU
	jB = d
	jC = e
	jD = r
	jE = f
	jF = g
	jG = j
	jH = t
	jI = o
	jJ = k
	jK = c
	jL = i
	jM = w
	jN = aU
	jO = u
	jP = aU
	jQ = aU
	goto aU
di:
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[91])))
	xx = m.Env.PyObject_GetOptionalAttr(m, bN, xw, b+192)
	a = m.M
	if xx != 0 {
		goto dj
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o3 + 1
dk:
	aO = i
dl:
	o5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < o5 {
		goto bf
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = o6
	if o6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bf:
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		w = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df + 1
	if df == 1073741823 {
		w = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df
	if df != 0 {
		w = aO
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	w = aO
	goto d
bg:
	a1 = oZ
	a2 = o0
	a3 = o1
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = j
	ba = p
	bb = o2
	goto b
bh:
	oZ = oE
	o0 = s
	o1 = 0
	o2 = oF
	goto bg
o:
	ld = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ld {
		goto bi
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = le
	if le != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bi:
	lf = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[88])))
	hu = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[95])))
	vl = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, vk, hu, vl)
	a = m.M
	if cP == 0 {
		goto dm
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lg {
		aL = cP
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = lg + 1
	aL = cP
bj:
	vp = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	vq = m.G32
	if vp == vq {
		goto dn
	}
	bE = aL
	aS = 0
	ez = -2147483646
	eA = k5
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	vr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vr
	ln = 0
	ct = Fn4655(m, bE, eA, ez, ln)
	a = m.M
	if aS == ln {
		goto aj
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lo {
		goto aj
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lp
	if lp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	lq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lq {
		goto bk
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = lr
	if lr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bk:
	if ct == 0 {
		goto ak
	}
	vs = m.G1
	eB = Fn5000(m, vs+948448, c, ct)
	a = m.M
	if eB != 0 {
		goto do
	}
	oE = 1048
	oF = ct
	goto bh
cZ:
	lb = m.T0[ey].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if lb != 0 {
		q = lb
		cC = aA
		goto c1
	}
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto o
	}
	vh = m.G15
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	vj = Fn4694(m, lc, vi)
	a = m.M
	if vj != 0 {
		goto dp
	}
	oE = 1019
	oF = u
	goto bh
aX:
	*(*int32)(unsafe.Add(a, uint32(hs))) = la + 1
	ht = hs
	goto aY
c0:
	if k7 <= aA {
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(u+16+aA<<2)))
	k9 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < k9 {
		ht = hr
		goto aY
	}
	la = k9
	hs = hr
	goto aX
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bl:
	dd = 0
	V = b
	W = dd
	X = oC
	Y = h
	Z = oD
	aa = n
	ab = dd
	ac = dd
	ad = dd
	ae = dd
	af = d
	ag = e
	ah = r
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
ak:
	oC = 0
	oD = 1048
	goto bl
dm:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh == 0 {
		goto dq
	}
	vm = m.G20
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, lh, vn)
	a = m.M
	if vo == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	li = Fn4666(m, hu)
	a = m.M
	if li == 0 {
		goto ak
	}
	aL = li
	goto bj
dn:
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lj {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = lj + 1
dr:
	lk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lk {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lk + 1
ds:
	hv = 3
	hw = b + 192
	ll = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ll {
		bE = cQ
		aS = cR
		ez = hv
		eA = hw
		goto ai
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lm
	if lm != 0 {
		bE = cQ
		aS = cR
		ez = hv
		eA = hw
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bE = cQ
	aS = cR
	ez = hv
	eA = hw
	goto ai
do:
	ls = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ls {
		goto bm
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lt
	if lt != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bm:
	lu = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lu {
		goto bn
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lv
	if lv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bn:
	vt = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[90])))
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if lx == 0 {
		goto dt
	}
	vv = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, l0, lw)
	a = m.M
	v = vv
du:
	hx = 0
	if v != 0 {
		goto dv
	}
	oC = hx
	oD = 1050
	goto bl
dt:
	vw = m.Env.PyObject_GetAttr(m, l0, lw)
	a = m.M
	v = vw
	goto du
dv:
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[96])))
	if vy == 0 {
		goto bo
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[97])))
	aT = Fn4654(m, vA)
	a = m.M
	if aT == 0 {
		oz = hx
		goto bp
	}
	vB = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[98])))
	vC = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(vC)+72))
	if lz == 0 {
		goto dw
	}
	vD = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, aT, ly)
	a = m.M
	bF = vD
dx:
	if bF != 0 {
		goto dy
	}
	ot = aT
	ou = 1051
dz:
	ov = ot
	ow = ou
	ox = 0
	oy = r
dA:
	dc = 0
	gs = b
	gt = ov
	gu = h
	gv = ow
	gw = n
	gx = dc
	gy = dc
	gz = ox
	gA = v
	gB = d
	gC = e
	gD = oy
	gE = f
	gF = g
	gG = j
	gH = p
	gI = s
	gJ = t
	gK = o
	gL = k
	gM = c
	gN = i
	gO = dc
	gP = dc
	gQ = dc
	goto aM
bq:
	eO = 0
	V = b
	W = eO
	X = oA
	Y = h
	Z = oB
	aa = n
	ab = eO
	ac = eO
	ad = eO
	ae = v
	af = d
	ag = e
	ah = r
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
bp:
	oA = oz
	oB = 1051
	goto bq
br:
	tp = or
	tq = s
	tr = 0
	ts = v
	tt = d
	tu = e
	tv = r
	tw = f
	tx = g
	ty = j
	tz = p
	tA = os
	goto aR
bo:
	vJ = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[99])))
	vK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(vK)+72))
	if lG == 0 {
		goto dB
	}
	vL = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, v, lF)
	a = m.M
	aM = vL
dC:
	if aM != 0 {
		goto dD
	}
	oA = hx
	oB = 1052
	goto bq
dw:
	vE = m.Env.PyObject_GetAttr(m, aT, ly)
	a = m.M
	bF = vE
	goto dx
dy:
	lA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lA {
		goto bs
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lB
	if lB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	lC = m.Env.PyObject_IsInstance(m, v, bF)
	a = m.M
	if lC == -1 {
		or = 1051
		os = bF
		goto br
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lD {
		goto bt
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = lE
	if lE != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	if lC != 0 {
		goto bo
	}
	vF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[100])))
	hy = 0
	vH = m.G12
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	Fn4693(m, vI, vG, hy, hy)
	a = m.M
	oz = hy
	goto bp
dB:
	vM = m.Env.PyObject_GetAttr(m, v, lF)
	a = m.M
	aM = vM
	goto dC
dD:
	vN = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[101])))
	vO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if lI == 0 {
		goto dE
	}
	vP = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, aM, lH)
	a = m.M
	eC = vP
dF:
	if eC != 0 {
		goto dG
	}
	or = 1052
	os = aM
	goto br
dE:
	vQ = m.Env.PyObject_GetAttr(m, aM, lH)
	a = m.M
	eC = vQ
	goto dF
dG:
	lJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lJ {
		goto bu
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lK
	if lK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bu:
	A = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if A == 0 {
		ot = eC
		ou = 1052
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eC
	lL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lL {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lL + 1
dH:
	if r == 0 {
		goto al
	}
	lM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lM {
		goto al
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lN
	if lN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	vR = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[102])))
	vS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(vS)+72))
	if lP == 0 {
		goto dI
	}
	vT = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, v, lO)
	a = m.M
	cu = vT
dJ:
	eD = 0
	if cu != 0 {
		goto dK
	}
	eM = eD
	eN = 1054
am:
	h4 = 0
	h5 = eM
	h6 = eN
bv:
	oq = 0
	V = b
	W = h4
	X = h5
	Y = h
	Z = h6
	aa = n
	ab = oq
	ac = oq
	ad = A
	ae = v
	af = d
	ag = e
	ah = c
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
dI:
	vU = m.Env.PyObject_GetAttr(m, v, lO)
	a = m.M
	cu = vU
	goto dJ
dK:
	lQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lQ {
		goto bw
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lR
	if lR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bw:
	if cu == l1 {
		z = c
		goto e
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = Fn5000(m, vV+948468, t, vW)
	a = m.M
	if bG != 0 {
		goto dL
	}
	eM = eD
	eN = 1055
	goto am
an:
	jR = h1
	jS = s
	jT = h2
	jU = A
	jV = v
	jW = d
	jX = e
	jY = c
	jZ = f
	j0 = g
	j1 = j
	j2 = p
	j3 = h3
	goto aa
e:
	mn = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[88])))
	hA = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[103])))
	wk = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, wj, hA, wk)
	a = m.M
	if cS == 0 {
		goto dM
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mo {
		aF = cS
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = mo + 1
	aF = cS
bx:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv != 0 {
		goto dN
	}
	ov = aF
	ow = 1060
	ox = A
	oy = z
	goto dA
dL:
	lS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	vX = m.G44
	if lS != vX {
		lT = m.G1
		vY = *(*int32)(unsafe.Add(a, uint32(lS)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = lT + 13096
		*(*int32)(unsafe.Add(a, uint32(b)+180)) = vY
		vZ = m.G16
		v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
		v1 = m.Env.PyErr_Format(m, v0, lT+29047, b+176)
		a = m.M
		h1 = 1055
		h2 = 0
		h3 = bG
		goto an
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lU {
		goto by
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lV
	if lV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
by:
	if v2 != 0 {
		z = c
		goto e
	}
	v3 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[104])))
	v4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(v4)+72))
	if lX == 0 {
		goto dO
	}
	v5 = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, l1, lW)
	a = m.M
	aB = v5
dP:
	lY = 1056
	if aB == 0 {
		eM = eD
		eN = lY
		goto am
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lZ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = lZ + 1
dQ:
	l3 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	l4 = 0
	aC = m.Env.PyObject_VectorcallMethod(m, v8, b+192, int32(-2147483646), l4)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < l5 {
		goto ao
	}
	hz = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hz
	if hz != 0 {
		l7 = hz
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < l6 {
		goto ao
	}
	l7 = l6
dR:
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = l8
	if l8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	if aC != 0 {
		goto dS
	}
	h4 = l4
	h5 = 0
	h6 = lY
	goto bv
dO:
	v6 = m.Env.PyObject_GetAttr(m, l1, lW)
	a = m.M
	aB = v6
	goto dP
dS:
	l9 = 0
	ma = 1056
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[107])))
	mb = Fn4981(m, aC, wa)
	a = m.M
	if mb < l9 {
		h1 = ma
		h2 = l9
		h3 = aC
		goto an
	}
	if mb != 0 {
		goto dT
	}
	mc = 0
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[108])))
	md = Fn4981(m, aC, wc)
	a = m.M
	if md < mc {
		h1 = ma
		h2 = mc
		h3 = aC
		goto an
	}
	me = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < me {
		goto bz
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mf
	if mf != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	if md != 0 {
		goto s
	}
dU:
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[109])))
	eE = Fn4654(m, wi)
	a = m.M
	if eE != 0 {
		goto dV
	}
	eM = 0
	eN = 1058
	goto am
s:
	wd = m.G26
	if c == wd {
		goto bA
	}
	we = m.G14
	if c == we {
		goto bA
	}
	wf = m.G5
	if c != wf {
		goto dW
	}
bA:
	wg = m.G26
	mk = base.B2i32(c == wg)
dX:
	if mk != 0 {
		z = c
		goto e
	}
	goto dU
dT:
	mg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mg {
		goto s
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mh
	if mh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto s
dW:
	mi = 0
	mj = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if mi <= mj {
		mk = mj
		goto dX
	}
	h4 = mi
	h5 = 0
	h6 = 1056
	goto bv
dV:
	ml = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ml {
		z = eE
		goto e
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mm
	if mm != 0 {
		z = eE
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = eE
	goto e
bB:
	h0 = 0
	V = b
	W = h0
	X = eD
	Y = h
	Z = 1059
	aa = n
	ab = h0
	ac = h0
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
dM:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp == 0 {
		goto dY
	}
	wl = m.G20
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	wn = m.Env.PyErr_GivenExceptionMatches(m, mp, wm)
	a = m.M
	if wn == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	mq = Fn4666(m, hA)
	a = m.M
	if mq == 0 {
		goto bB
	}
	aF = mq
	goto bx
dN:
	wo = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	wp = m.G32
	if wo == wp {
		goto dZ
	}
	cw = aF
	bH = 0
	mv = -2147483648
	mw = k6
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bH
	wq = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[110])))
	if bI == 0 {
		mG = cv
		mH = cw
		mI = bH
		goto d1
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mx {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = mx + 1
d2:
	S = m.Env.PyObject_Vectorcall(m, cw, mw, mv, bI)
	a = m.M
	if bH == 0 {
		goto ap
	}
	my = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < my {
		goto ap
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mz
	if mz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	mA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mA {
		goto bC
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = mB
	if mB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bC:
	mC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mC {
		goto bD
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mD
	if mD != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bD:
	mE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mE {
		goto bE
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = mF
	if mF != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bE:
	if S != 0 {
		goto d3
	}
	hD = 0
	mG = hD
	mH = hD
	mI = hD
d1:
	e7 = mG
	e8 = mH
	e9 = mI
	fa = 1059
	fb = s
	fc = A
	fd = v
	fe = z
	ff = f
	fg = g
	fh = j
	fi = p
	fj = 0
	goto af
dZ:
	hB = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < mr {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = mr + 1
d4:
	ms = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < ms {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = ms + 1
d5:
	mt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mt {
		goto bF
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mu
	if mu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bF:
	cw = hB
	bH = hC
	mv = 1
	mw = b + 192
	goto d0
d3:
	mJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	wr = m.G13
	if mJ == wr {
		goto d6
	}
	ws = m.G11
	if mJ != ws {
		goto d7
	}
	mK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if mK != 2 {
		cT = mK
		goto bG
	}
	mL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mM {
		mN = mL
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = mM + 1
	wt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	mN = wt
d8:
	hE = *(*int32)(unsafe.Add(a, uint32(mN)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(hE)))
	if mO <= 1073741823 {
		mV = mO
		hH = hE
		mW = eF
		goto bH
	}
	cU = hE
	cV = eF
bI:
	mX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mX {
		y = cU
		B = cV
		goto t
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mY
	if mY == 0 {
		m4 = cU
		m5 = cV
		m6 = S
		goto bJ
	}
	y = cU
	B = cV
t:
	wE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if wE == 0 {
		goto bK
	}
	wF = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[104])))
	wG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if m8 == 0 {
		goto d9
	}
	wH = m.T0[m8].(func(*base.Module, int32, int32) int32)(m, l1, m7)
	a = m.M
	aN = wH
ea:
	if aN != 0 {
		goto eb
	}
	m9 = 0
	V = b
	W = m9
	X = m9
	Y = h
	Z = 1062
	aa = n
	ab = y
	ac = B
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
aq:
	jR = hY
	jS = s
	jT = hZ
	jU = A
	jV = v
	jW = d
	jX = e
	jY = z
	jZ = f
	j0 = g
	j1 = j
	j2 = p
	j3 = S
	goto aa
bL:
	om = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < om {
		goto bM
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = on
	if on != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bM:
	xi = Fn4931(m)
	a = m.M
	if xi != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ol
	oo = m.G1
	if bJ != 0 {
		goto ed
	}
	op = 29282
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oo + op
	xj = m.G34
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_Format(m, xk, oo+56032, b+160)
	a = m.M
ec:
	eL = 0
	j5 = b
	j6 = bJ
	j7 = h
	j8 = 1059
	j9 = n
	ka = eL
	kb = eL
	kc = A
	kd = v
	ke = d
	kf = e
	kg = z
	kh = f
	ki = g
	kj = j
	kk = p
	kl = s
	km = t
	kn = o
	ko = k
	kp = c
	kq = i
	kr = 0
	ks = eL
	kt = eL
	goto aN
u:
	eK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if eK != 0 {
		goto ef
	}
	V = b
	W = da
	X = db
	Y = h
	Z = 1072
	aa = n
	ab = y
	ac = B
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
bK:
	oi = 0
	da = oi
	db = oi
	goto u
bN:
	tC = og
	tD = s
	tE = y
	tF = B
	tG = A
	tH = v
	tI = d
	tJ = e
	tK = z
	tL = f
	tM = g
	tN = j
	tO = p
	tP = oh
	tQ = 0
	goto aQ
ar:
	fL = hW
	fM = hX
	fN = s
	fO = y
	fP = B
	fQ = A
	fR = v
	fS = d
	fT = e
	fU = z
	fV = f
	fW = g
	fX = j
	fY = p
	fZ = H
	f0 = I
	f1 = D
	goto m
i:
	dJ = c0
	dK = b
	dL = c1
	dM = c2
	dN = h
	dO = c3
	dP = s
	dQ = n
	dR = c4
	dS = c5
	dT = A
	dU = v
	dV = d
	dW = e
	dX = z
	dY = f
	dZ = g
	d0 = j
	d1 = t
	d2 = o
	d3 = k
	d4 = c
	d5 = i
	d6 = p
	d7 = c6
	d8 = c7
	d9 = c8
	ea = c9
	goto Z
bJ:
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
	y = m4
	B = m5
	goto t
eg:
	mZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mZ {
		goto bO
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = m0
	if m0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bO:
	wB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(wB)+112))
	bJ = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	if bJ != 0 {
		goto eh
	}
	ol = 0
	goto bL
bP:
	hY = 1059
	hZ = 0
	goto aq
d7:
	aw = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if aw != 0 {
		goto eg
	}
	goto bP
bH:
	*(*int32)(unsafe.Add(a, uint32(hH))) = mV + 1
	cU = hH
	cV = mW
	goto bI
ei:
	eG = *(*int32)(unsafe.Add(a, uint32(S)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < mT {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = mT + 1
ej:
	hG = *(*int32)(unsafe.Add(a, uint32(S)+20))
	mU = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741824 <= mU {
		cU = hG
		cV = eG
		goto bI
	}
	mV = mU
	hH = hG
	mW = eG
	goto bH
bG:
	if cT < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	wu = m.G1
	wv = m.G34
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_Format(m, ww, wu+107293, b+128)
	a = m.M
	goto bP
d6:
	mP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if mP == 2 {
		goto ei
	}
	cT = mP
	goto bG
ek:
	hF = 0
	mQ = 1059
	if cT < hF {
		hY = mQ
		hZ = hF
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	mR = m.G1
	if cT == 1 {
		goto el
	}
	mS = 29282
em:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mR + mS
	wy = m.G34
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_Format(m, wz, mR+56032, b+144)
	a = m.M
	hY = mQ
	hZ = hF
	goto aq
el:
	mS = 107829
	goto em
eh:
	cW = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	if cW == 0 {
		ol = 1
		goto bL
	}
	m1 = 0
	wC = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	wD = Fn4934(m, wC, 2)
	a = m.M
	if !(m1 <= wD) {
		cX = 0
		c0 = aw
		c1 = bJ
		c2 = cW
		c3 = 1059
		c4 = cX
		c5 = cX
		c6 = m1
		c7 = cX
		c8 = cX
		c9 = cX
		goto i
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < m2 {
		y = cW
		B = bJ
		goto t
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = m3
	if m3 != 0 {
		y = cW
		B = bJ
		goto t
	}
	m4 = cW
	m5 = bJ
	m6 = aw
	goto bJ
d9:
	wI = m.Env.PyObject_GetAttr(m, l1, m7)
	a = m.M
	aN = wI
	goto ea
eb:
	wJ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[106])))
	wK = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if nb == 0 {
		goto en
	}
	wL = m.T0[nb].(func(*base.Module, int32, int32) int32)(m, aN, na)
	a = m.M
	bK = wL
eo:
	if bK != 0 {
		goto ep
	}
	og = 1062
	oh = aN
	goto bN
en:
	wM = m.Env.PyObject_GetAttr(m, aN, na)
	a = m.M
	bK = wM
	goto eo
ep:
	nc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nc {
		goto bQ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nd
	if nd != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bQ:
	ne = 0
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[111])))
	aG = Fn4697(m, bK, wO, ne)
	a = m.M
	if aG == 0 {
		cY = 0
		c0 = cY
		c1 = cY
		c2 = bK
		c3 = 1062
		c4 = y
		c5 = B
		c6 = ne
		c7 = cY
		c8 = cY
		c9 = cY
		goto i
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nf {
		goto bR
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ng
	if ng != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bR:
	wP = m.G26
	if aG == wP {
		goto bS
	}
	wQ = m.G14
	if aG == wQ {
		goto bS
	}
	wR = m.G5
	if aG != wR {
		goto eq
	}
bS:
	wS = m.G26
	nj = base.B2i32(aG == wS)
er:
	nk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nk {
		goto bT
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nl
	if nl != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bT:
	if nj == 0 {
		goto bK
	}
	nm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	wT = m.G11
	if nm == wT {
		goto es
	}
	wU = m.G13
	if nm != wU {
		goto et
	}
es:
	nn = 0
	no = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < no {
		hJ = nn
		H = y
		eJ = nn
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = no + 1
	np = 0
	hJ = np
	H = y
	eJ = np
bU:
	ns = 0
	au = ns
	av = ns
	aD = hJ
j:
	if eJ != 0 {
		goto eu
	}
	wW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	wX = m.G11
	nt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if wW != wX {
		goto ev
	}
	if nt <= aD {
		goto v
	}
	wY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(wY+aD<<2)))
	nu = *(*int32)(unsafe.Add(a, uint32(hK)))
	if nu < 1073741824 {
		nw = nu
		hM = hK
		goto bV
	}
	hN = hK
bW:
	cx = aD + 1
	I = hN
ew:
	if au == 0 {
		goto as
	}
	nB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nB {
		goto as
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nC
	if nC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	nD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	w2 = m.G9
	w3 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[112])))
	if nD == w2 {
		goto ex
	}
	w4 = m.G10
	if nD != w4 {
		goto ey
	}
ex:
	w5 = Fn4993(m, I, nE)
	a = m.M
	D = w5
ez:
	nF = 0
	if D != 0 {
		goto eA
	}
	nG = nF
	nH = 1065
	nI = I
eB:
	fL = nG
	fM = nH
	fN = s
	fO = y
	fP = B
	fQ = A
	fR = v
	fS = d
	fT = e
	fU = z
	fV = f
	fW = g
	fX = j
	fY = p
	fZ = H
	f0 = nI
	f1 = av
	goto m
at:
	of = 0
	c0 = of
	c1 = of
	c2 = hT
	c3 = hU
	c4 = y
	c5 = B
	c6 = hV
	c7 = H
	c8 = I
	c9 = D
	goto i
bX:
	bc = n8
	bd = b
	be = n9
	bf = h
	bg = oa
	bh = s
	bi = n
	bj = y
	bk = B
	bl = A
	bm = v
	bn = d
	bo = e
	bp = z
	bq = f
	br = g
	bs = j
	bt = t
	bu = o
	bv = k
	bw = c
	bx = i
	by = p
	bz = ob
	bA = oc
	bB = od
	bC = oe
	goto c
eq:
	nh = 0
	ni = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if nh <= ni {
		nj = ni
		goto er
	}
	eH = 0
	n8 = eH
	n9 = eH
	oa = 1062
	ob = nh
	oc = aG
	od = eH
	oe = eH
	goto bX
et:
	eI = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if eI == 0 {
		nq = 0
		V = b
		W = nq
		X = nq
		Y = h
		Z = 1064
		aa = n
		ab = y
		ac = B
		ad = A
		ae = v
		af = d
		ag = e
		ah = z
		ai = f
		aj = g
		ak = j
		al = p
		am = s
		an = t
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	wV = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(wV)+112))
	if nr != 0 {
		hJ = -1
		H = eI
		eJ = nr
		goto bU
	}
	og = 1064
	oh = eI
	goto bN
eA:
	if av == 0 {
		goto au
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nJ {
		goto au
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nK
	if nK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	nL = 1066
	nM = m.Env.PyObject_Size(m, D)
	a = m.M
	if nM == -1 {
		hW = nF
		hX = nL
		goto ar
	}
	if nM < 2 {
		au = I
		av = D
		aD = cx
		goto j
	}
	hO = 0
	cy = Fn4965(m, D, 1, hO)
	a = m.M
	if cy == hO {
		hW = hO
		hX = nL
		goto ar
	}
	nN = 0
	nO = m.Env.PyDict_Contains(m, k, cy)
	a = m.M
	if nN <= nO {
		goto eC
	}
	hT = cy
	hU = 1066
	hV = nN
	goto at
v:
	nz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nz {
		da = au
		db = av
		goto u
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nA
	if nA != 0 {
		da = au
		db = av
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	da = au
	db = av
	goto u
eu:
	nx = m.T0[eJ].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if nx != 0 {
		cx = aD
		I = nx
		goto ew
	}
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny == 0 {
		goto v
	}
	wZ = m.G15
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = Fn4694(m, ny, w0)
	a = m.M
	if w1 != 0 {
		goto eD
	}
	nG = 0
	nH = 1064
	nI = au
	goto eB
bV:
	*(*int32)(unsafe.Add(a, uint32(hM))) = nw + 1
	hN = hM
	goto bW
ev:
	if nt <= aD {
		goto v
	}
	hL = *(*int32)(unsafe.Add(a, uint32(H+16+aD<<2)))
	nv = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < nv {
		hN = hL
		goto bW
	}
	nw = nv
	hM = hL
	goto bV
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ey:
	w6 = m.Env.PyObject_GetItem(m, I, nE)
	a = m.M
	D = w6
	goto ez
eC:
	nP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < nP {
		goto bY
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = nQ
	if nQ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bY:
	if nO != 1 {
		au = I
		av = D
		aD = cx
		goto j
	}
	hP = 0
	cZ = Fn4965(m, D, hP, hP)
	a = m.M
	if cZ == 0 {
		hW = hP
		hX = 1068
		goto ar
	}
	nR = 1069
	hQ = 0
	cz = Fn4965(m, D, 1, hQ)
	a = m.M
	if cz == 0 {
		bZ = 0
		b0 = b
		b1 = cZ
		b2 = h
		b3 = nR
		b4 = s
		b5 = n
		b6 = y
		b7 = B
		b8 = A
		b9 = v
		ca = d
		cb = e
		cc = z
		cd = f
		ce = g
		cf = j
		cg = t
		ch = o
		ci = k
		cj = c
		ck = i
		cl = p
		cm = hQ
		cn = H
		co = I
		cp = D
		goto f
	}
	hR = Fn4993(m, k, cz)
	a = m.M
	if hR == 0 {
		bZ = cz
		b0 = b
		b1 = cZ
		b2 = h
		b3 = nR
		b4 = s
		b5 = n
		b6 = y
		b7 = B
		b8 = A
		b9 = v
		ca = d
		cb = e
		cc = z
		cd = f
		ce = g
		cf = j
		cg = t
		ch = o
		ci = k
		cj = c
		ck = i
		cl = p
		cm = hQ
		cn = H
		co = I
		cp = D
		goto f
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nS {
		goto bZ
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nT
	if nT != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bZ:
	aH = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aH == 0 {
		st = cZ
		su = hR
		sv = 0
		sw = 1068
		sx = y
		sy = s
		sz = A
		sA = v
		sB = d
		sC = e
		sD = z
		sE = f
		sF = g
		sG = j
		sH = D
		sI = p
		sJ = B
		sK = I
		sL = H
		goto a9
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(nU)+4)) = hR
	*(*int32)(unsafe.Add(a, uint32(nU))) = cZ
	nV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+56))
	if nW == 0 {
		goto eE
	}
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	if nX != 0 {
		goto eF
	}
eE:
	w7 = *(*int32)(unsafe.Add(a, uint32(nV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w7
	w8 = m.G1
	w9 = m.G16
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_Format(m, xa, w8+72129, b+112)
	a = m.M
	hT = aH
	hU = 1070
	hV = 0
	goto at
eF:
	nY = 1070
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[113])))
	cA = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, D, xd)
	a = m.M
	if cA == 0 {
		hT = aH
		hU = nY
		hV = 0
		goto at
	}
	nZ = 0
	xe = m.Env.PyList_Extend(m, aH, cA)
	a = m.M
	if !(nZ <= xe) {
		c0 = cA
		c1 = 0
		c2 = aH
		c3 = nY
		c4 = y
		c5 = B
		c6 = nZ
		c7 = H
		c8 = I
		c9 = D
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < n0 {
		goto b0
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = n1
	if n1 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
b0:
	cB = m.Env.PyList_AsTuple(m, aH)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < n2 {
		goto b1
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = n3
	if n3 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b1:
	if cB == 0 {
		hS = 0
		n8 = hS
		n9 = hS
		oa = 1068
		ob = hS
		oc = H
		od = I
		oe = D
		goto bX
	}
	n4 = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[112])))
	xh = m.Env.PyObject_SetItem(m, I, xg, cB)
	a = m.M
	if !(n4 <= xh) {
		n5 = 0
		c0 = n5
		c1 = n5
		c2 = cB
		c3 = 1067
		c4 = y
		c5 = B
		c6 = n4
		c7 = H
		c8 = I
		c9 = D
		goto i
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < n6 {
		au = I
		av = D
		aD = cx
		goto j
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = n7
	if n7 != 0 {
		au = I
		av = D
		aD = cx
		goto j
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	au = I
	av = D
	aD = cx
	goto j
ef:
	oj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oj {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = oj + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(eK)+16)) = B
	ok = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ok {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ok + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(eK)+20)) = y
	t8 = eK
	t9 = b
	eb = da
	ec = db
	hh = h
	ed = n
	ee = y
	ef = B
	eg = A
	eh = v
	ei = d
	ej = e
	ek = z
	el = f
	em = g
	en = j
	eo = p
	ep = s
	eq = t
	er = o
	es = k
	et = c
	eu = i
	goto cM
ed:
	op = 107829
	goto ee
c3:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto eI
	}
	xo = m.G20
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_GivenExceptionMatches(m, oL, xp)
	a = m.M
	if xq == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	oM = Fn4666(m, h7)
	a = m.M
	if oM == 0 {
		goto aP
	}
	bM = oM
	goto aZ
c4:
	oP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oP {
		goto b2
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oQ
	if oQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b2:
	oR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oR {
		goto b3
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oS
	if oS != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b3:
	if oN != 0 {
		goto eJ
	}
	oT = m.G14
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < oU {
		w = oT
		goto d
	}
	oV = m.G14
	*(*int32)(unsafe.Add(a, uint32(oV))) = oU + 1
	w = oV
	goto d
eJ:
	xr = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[90])))
	xs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(xs)+72))
	if oX == 0 {
		goto eK
	}
	xt = m.T0[oX].(func(*base.Module, int32, int32) int32)(m, q, oW)
	a = m.M
	bN = xt
eL:
	oY = 0
	if bN != 0 {
		goto di
	}
	oZ = 1021
	o0 = q
	o1 = oY
	o2 = u
	goto bg
eK:
	xu = m.Env.PyObject_GetAttr(m, q, oW)
	a = m.M
	bN = xu
	goto eL
dj:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if o4 != 0 {
		aO = o4
		goto dl
	}
	tk = bN
	tl = 1020
	tm = oY
	tn = j
	to = p
	goto aS
dc:
	pb = m.Env.PyErr_Occurred(m)
	a = m.M
	if pb == 0 {
		goto eM
	}
	xA = m.G20
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = m.Env.PyErr_GivenExceptionMatches(m, pb, xB)
	a = m.M
	if xC == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	pc = Fn4666(m, h8)
	a = m.M
	if pc == 0 {
		goto aT
	}
	aP = pc
	goto bc
dd:
	h9 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < pd {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = pd + 1
eN:
	pe = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < pe {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = pe + 1
eO:
	pf = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < pf {
		goto b4
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = pg
	if pg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b4:
	cD = h9
	ph = 2
	bO = ia
	pi = b + 192
	goto de
dh:
	if j == 0 {
		goto av
	}
	pt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pt {
		goto av
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = pu
	if pu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	pv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[114])))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[115])))
	if pw < 1 {
		goto b5
	}
	xG = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	if xG != 36 {
		goto b5
	}
	px = m.G1
	py = pw + -1
	*(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[115]))) = py
	aV = *(*int32)(unsafe.Add(a, uint32(px+948100+py<<2)+3788))
	*(*int32)(unsafe.Add(a, uint32(aV)+32)) = 0
	hi = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV))) = hi
	xH = m.Env.PyObject_Init(m, aV, eP)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	aW = aV
eP:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = h
	pD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pD {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pD + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = l
	pE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pE {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = pE + 1
eR:
	xJ = m.G2
	dh = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[116])))
	xL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[117])))
	xM = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[118])))
	xN = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[119])))
	xO = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[120])))
	cE = Fn4943(m, xK, xJ+2557, xL, aW, xM, xN, xO)
	a = m.M
	if cE == 0 {
		di = aW
		goto aw
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pF {
		goto b6
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pG
	if pG != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b6:
	xP = m.G1
	eQ = Fn5000(m, xP+948488, t, cE)
	a = m.M
	if eQ == 0 {
		s0 = cE
		s1 = 1024
		s2 = 0
		s3 = d
		s4 = e
		s5 = r
		s6 = f
		s7 = g
		goto a1
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < pK {
		goto b7
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = pL
	if pL != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
b7:
	pM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < pM {
		goto b8
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = pN
	if pN != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
b8:
	pO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[121])))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[122])))
	if pP < 1 {
		goto b9
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	if xQ != 32 {
		goto b9
	}
	pQ = m.G1
	pR = pP + -1
	*(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[122]))) = pR
	bQ = *(*int32)(unsafe.Add(a, uint32(pQ+948100+pR<<2)+3824))
	hj = 0
	*(*int64)(unsafe.Add(a, uint32(bQ)+24)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ)+16)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ))) = hj
	xR = m.Env.PyObject_Init(m, bQ, eS)
	a = m.M
	m.Env.PyObject_GC_Track(m, bQ)
	a = m.M
	aX = bQ
eS:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = h
	pW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pW {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pW + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = l
	pX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pX {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = pX + 1
eU:
	xT = m.G2
	dj = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[116])))
	xV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[123])))
	xW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[118])))
	xX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[119])))
	xY = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[120])))
	aY = Fn4943(m, xU, xT+2558, xV, aX, xW, xX, xY)
	a = m.M
	if aY == 0 {
		dk = aX
		goto ax
	}
	pY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pY {
		goto ca
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pZ
	if pZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ca:
	ic = 0
	cF = Fn4965(m, l, ic, ic)
	a = m.M
	if cF != 0 {
		goto eV
	}
	tk = aY
	tl = 1029
	tm = ic
	tn = l
	to = w
	goto aS
aw:
	eR = 1025
	pH = m.G1
	Fn4659(m, pH+34628, eR, pH+1823)
	a = m.M
	ib = 0
	pI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < pI {
		fk = eR
		fl = ib
		goto p
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = pJ
	if pJ != 0 {
		fk = eR
		fl = ib
		goto p
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	a1 = eR
	a2 = q
	a3 = ib
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
b5:
	xI = *(*int32)(unsafe.Add(a, uint32(eP)+152))
	pz = m.T0[xI].(func(*base.Module, int32, int32) int32)(m, eP, 0)
	a = m.M
	if pz != 0 {
		aW = pz
		goto eP
	}
	pA = m.G5
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < pB {
		di = pA
		goto aw
	}
	pC = m.G5
	*(*int32)(unsafe.Add(a, uint32(pC))) = pB + 1
	di = pC
	goto aw
eV:
	p3 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+112))
	if p4 == 0 {
		goto eW
	}
	p5 = m.T0[p4].(func(*base.Module, int32) int32)(m, aY)
	a = m.M
	if p5 != 0 {
		T = p5
		goto eX
	}
	p6 = Fn4944(m, cF)
	a = m.M
	if p6 == 0 {
		goto a2
	}
	T = p6
eX:
	p7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < p7 {
		goto cb
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = p8
	if p8 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cb:
	p9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cc:
	qb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	xZ = m.G13
	if qb == xZ {
		goto eY
	}
	x0 = m.G11
	if qb != x0 {
		goto eZ
	}
	qc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if qc != 2 {
		dl = qc
		goto cd
	}
	qd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < qe {
		qf = qd
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = qe + 1
	x1 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	qf = x1
e0:
	ie = *(*int32)(unsafe.Add(a, uint32(qf)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(ie)))
	if qg <= 1073741823 {
		qn = qg
		ii = ie
		qo = eU
		goto ce
	}
	dm = ie
	dn = eU
cf:
	qp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qp {
		x = dm
		E = dn
		goto w
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qq
	if qq == 0 {
		qw = T
		qx = dm
		qy = dn
		goto cg
	}
	x = dm
	E = dn
w:
	if g == 0 {
		goto ay
	}
	qz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qz {
		goto ay
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = qA
	if qA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	if f == 0 {
		goto az
	}
	qB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qB {
		goto az
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qC
	if qC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	qD = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[88])))
	ik = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[124])))
	yd = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	dq = m.Env.X_PyDict_GetItem_KnownHash(m, yc, ik, yd)
	a = m.M
	if dq == 0 {
		goto e1
	}
	qE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qE {
		aQ = dq
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = qE + 1
	aQ = dq
ch:
	yh = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	yi = m.G32
	if yh == yi {
		goto e2
	}
	bS = 0
	cG = aQ
	qL = -2147483646
	qM = k6
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bS
	yj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = yj
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	yk = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[125])))
	if bT == 0 {
		qV = bS
		qW = cG
		goto e4
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qN {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = qN + 1
e5:
	O = m.Env.PyObject_Vectorcall(m, cG, qM, qL, bT)
	a = m.M
	if bS == 0 {
		goto aA
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qO {
		goto aA
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qP
	if qP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aA:
	qQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qQ {
		goto ci
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qR
	if qR != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ci:
	qS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qS {
		goto cj
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = qT
	if qT != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cj:
	if O != 0 {
		goto e6
	}
	qU = 0
	qV = qU
	qW = qU
e4:
	in = 0
	e7 = qV
	e8 = in
	e9 = qW
	fa = 1033
	fb = q
	fc = in
	fd = in
	fe = r
	ff = x
	fg = E
	fh = l
	fi = w
	fj = u
	goto af
ax:
	eT = 1029
	p0 = m.G1
	Fn4659(m, p0+34628, eT, p0+1823)
	a = m.M
	id = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < p1 {
		fk = eT
		fl = id
		goto p
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = p2
	if p2 != 0 {
		fk = eT
		fl = id
		goto p
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	a1 = eT
	a2 = q
	a3 = id
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
b9:
	xS = *(*int32)(unsafe.Add(a, uint32(eS)+152))
	pS = m.T0[xS].(func(*base.Module, int32, int32) int32)(m, eS, 0)
	a = m.M
	if pS != 0 {
		aX = pS
		goto eS
	}
	pT = m.G5
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < pU {
		dk = pT
		goto ax
	}
	pV = m.G5
	*(*int32)(unsafe.Add(a, uint32(pV))) = pU + 1
	dk = pV
	goto ax
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < q5 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = q5 + 1
e7:
	q6 = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[88])))
	ir = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[92])))
	yy = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, yx, ir, yy)
	a = m.M
	if dt == 0 {
		goto e8
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < q7 {
		bU = dt
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = q7 + 1
	bU = dt
ck:
	ra = m.Env.PyObject_IsInstance(m, aZ, bU)
	a = m.M
	if ra != -1 {
		goto e9
	}
	dA = aZ
	dB = bU
	dC = 1036
	dD = 0
	dE = d
	dF = e
	goto h
cl:
	e6 = 1034
	goto q
eW:
	ys = *(*int32)(unsafe.Add(a, uint32(p3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ys
	yt = m.G1
	yu = m.G16
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = m.Env.PyErr_Format(m, yv, yt+38654, b)
	a = m.M
	goto a2
cg:
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
	x = qx
	E = qy
	goto w
fa:
	qr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qr {
		goto cm
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qs
	if qs != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cm:
	x9 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(x9)+112))
	bR = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	if bR != 0 {
		goto fb
	}
	sP = 0
	goto a4
cn:
	iF = 1028
	iG = 0
	goto ae
eZ:
	ax = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if ax != 0 {
		goto fa
	}
	goto cn
ce:
	*(*int32)(unsafe.Add(a, uint32(ii))) = qn + 1
	dm = ii
	dn = qo
	goto cf
fc:
	eV = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ql {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = ql + 1
fd:
	ih = *(*int32)(unsafe.Add(a, uint32(T)+20))
	qm = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741824 <= qm {
		dm = ih
		dn = eV
		goto cf
	}
	qn = qm
	ii = ih
	qo = eV
	goto ce
cd:
	if dl < 3 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	x2 = m.G1
	x3 = m.G34
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = m.Env.PyErr_Format(m, x4, x2+107293, b+64)
	a = m.M
	goto cn
eY:
	qh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if qh == 2 {
		goto fc
	}
	dl = qh
	goto cd
fe:
	ig = 0
	qi = 1028
	if dl < ig {
		iF = qi
		iG = ig
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	qj = m.G1
	if dl == 1 {
		goto ff
	}
	qk = 29282
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qj + qk
	x6 = m.G34
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = m.Env.PyErr_Format(m, x7, qj+56032, b+80)
	a = m.M
	iF = qi
	iG = ig
	goto ae
ff:
	qk = 107829
	goto fg
fb:
	do = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	if do == 0 {
		sP = 1
		goto a4
	}
	qt = 0
	ya = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	yb = Fn4934(m, ya, 2)
	a = m.M
	if !(qt <= yb) {
		dp = 0
		i4 = do
		i5 = bR
		i6 = ax
		i7 = 1028
		i8 = dp
		i9 = q
		ja = dp
		jb = qt
		jc = d
		jd = e
		je = r
		jf = f
		jg = g
		jh = l
		ji = dp
		jj = t
		jk = o
		jl = k
		jm = c
		jn = i
		jo = w
		jp = dp
		jq = dp
		jr = u
		goto ab
	}
	qu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qu {
		x = do
		E = bR
		goto w
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qv
	if qv != 0 {
		x = do
		E = bR
		goto w
	}
	qw = ax
	qx = do
	qy = bR
	goto cg
e1:
	qF = m.Env.PyErr_Occurred(m)
	a = m.M
	if qF == 0 {
		goto fh
	}
	ye = m.G20
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, qF, yf)
	a = m.M
	if yg == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	qG = Fn4666(m, ik)
	a = m.M
	if qG == 0 {
		goto a6
	}
	aQ = qG
	goto ch
e2:
	il = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	im = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	qH = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qH {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = qH + 1
fi:
	qI = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < qI {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = qI + 1
fj:
	qJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qJ {
		goto co
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qK
	if qK != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
co:
	bS = im
	cG = il
	qL = 3
	qM = b + 192
	goto e3
e6:
	if r == 0 {
		goto aB
	}
	qX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qX {
		goto aB
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qY
	if qY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	qZ = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[88])))
	io = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[109])))
	ym = *(*int32)(unsafe.Add(a, uint32(io)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, yl, io, ym)
	a = m.M
	if dr == 0 {
		goto fk
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if q0 < 1073741824 {
		goto fl
	}
	if O == dr {
		goto x
	}
cp:
	q4 = 0
	yr = m.Env.PyDict_SetItem(m, c, E, O)
	a = m.M
	if q4 <= yr {
		goto x
	}
	sN = 1035
	sO = q4
	goto a7
cq:
	if 1073741823 < iq {
		goto cr
	}
	q3 = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = q3
	if q3 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	if O == ds {
		goto x
	}
	goto cp
fk:
	q2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q2 == 0 {
		goto fm
	}
	yn = m.G20
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = m.Env.PyErr_GivenExceptionMatches(m, q2, yo)
	a = m.M
	if yp == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	ip = Fn4666(m, io)
	a = m.M
	if ip == 0 {
		goto cl
	}
	yq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ds = ip
	iq = yq
	goto cq
fl:
	q1 = q0 + 1
	*(*int32)(unsafe.Add(a, uint32(dr))) = q1
	ds = dr
	iq = q1
	goto cq
cr:
	if O == ds {
		goto x
	}
	goto cp
e8:
	q8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q8 == 0 {
		goto fn
	}
	yz = m.G20
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_GivenExceptionMatches(m, q8, yA)
	a = m.M
	if yB == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	q9 = Fn4666(m, ir)
	a = m.M
	if q9 == 0 {
		goto a8
	}
	bU = q9
	goto ck
e9:
	rb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < rb {
		goto cs
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = rc
	if rc != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cs:
	rd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < rd {
		goto ct
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = re
	if re != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ct:
	if ra == 0 {
		goto fo
	}
	rf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rf {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = rf + 1
fp:
	rg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rg
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x
	cH = m.Env.PyObject_VectorcallMethod(m, yD, b+192, int32(-2147483647), rg)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rh {
		goto cu
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ri
	if ri != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cu:
	if cH != 0 {
		goto fq
	}
	e6 = 1037
	goto q
aC:
	F = d
	G = e
	aI = is
y:
	if eY != 0 {
		goto fr
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	yK = m.G11
	rq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if yJ != yK {
		goto fs
	}
	if rq <= aI {
		goto z
	}
	yL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	it = *(*int32)(unsafe.Add(a, uint32(yL+aI<<2)))
	rr = *(*int32)(unsafe.Add(a, uint32(it)))
	if rr < 1073741824 {
		rt = rr
		iv = it
		goto cv
	}
	iw = it
cw:
	K = iw
	du = aI + 1
ft:
	rG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	yU = m.G13
	if rG == yU {
		goto fu
	}
	yV = m.G11
	if rG != yV {
		goto fv
	}
	rH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if rH != 2 {
		dv = rH
		goto cx
	}
	rI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < rJ {
		rK = rI
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = rJ + 1
	yW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	rK = yW
fw:
	ix = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(ix)))
	if rL <= 1073741823 {
		iA = ix
		rS = eZ
		rT = rL
		goto cy
	}
	dw = ix
	dx = eZ
cz:
	rU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rU {
		aE = dw
		Q = dx
		goto A
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rV
	if rV == 0 {
		r1 = dw
		r2 = K
		r3 = dx
		goto cA
	}
	aE = dw
	Q = dx
A:
	if G == 0 {
		goto aD
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < r4 {
		goto aD
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = r5
	if r5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	if F == 0 {
		goto aE
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < r6 {
		goto aE
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = r7
	if r7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	iD = 0
	r8 = Fn5013(m, Q, aE)
	a = m.M
	if iD <= r8 {
		goto fx
	}
	se = 1039
fy:
	s8 = J
	s9 = se
	ta = iD
	tb = 0
	tc = aE
	td = Q
	te = O
	tf = x
	tg = E
	goto a0
fo:
	yI = m.Env.PySet_Add(m, o, x)
	a = m.M
	if yI != -1 {
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	e6 = 1045
	goto q
fq:
	eW = 0
	yE = m.Env.PySet_Add(m, o, cH)
	a = m.M
	if yE == -1 {
		e1 = cH
		e2 = 1037
		e3 = eW
		e4 = d
		e5 = e
		goto r
	}
	rj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rj {
		goto cB
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rk
	if rk != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cB:
	rl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yF = m.G11
	if rl == yF {
		goto fz
	}
	yG = m.G13
	if rl != yG {
		goto fA
	}
fz:
	rm = 0
	rn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rn {
		J = l
		is = rm
		eY = rm
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = rn + 1
	ro = 0
	J = l
	is = ro
	eY = ro
	goto aC
fA:
	eX = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if eX == 0 {
		e6 = 1038
		goto q
	}
	yH = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(yH)+112))
	if rp != 0 {
		J = eX
		is = -1
		eY = rp
		goto aC
	}
	e1 = eX
	e2 = 1038
	e3 = 0
	e4 = d
	e5 = e
	goto r
z:
	rw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rw {
		goto cC
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rx
	if rx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cC:
	ry = 0
	rz = Fn5013(m, E, x)
	a = m.M
	if ry <= rz {
		goto fB
	}
	rF = 1042
fC:
	a0 = 0
	bc = a0
	bd = b
	be = a0
	bf = h
	bg = rF
	bh = q
	bi = n
	bj = a0
	bk = a0
	bl = a0
	bm = a0
	bn = F
	bo = G
	bp = O
	bq = x
	br = E
	bs = l
	bt = t
	bu = o
	bv = k
	bw = c
	bx = i
	by = w
	bz = ry
	bA = u
	bB = a0
	bC = a0
	goto c
fr:
	ru = m.T0[eY].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ru != 0 {
		K = ru
		du = aI
		goto ft
	}
	rv = m.Env.PyErr_Occurred(m)
	a = m.M
	if rv == 0 {
		goto z
	}
	yM = m.G15
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = Fn4694(m, rv, yN)
	a = m.M
	if yO != 0 {
		goto fD
	}
	e1 = J
	e2 = 1038
	e3 = eW
	e4 = F
	e5 = G
	goto r
cv:
	*(*int32)(unsafe.Add(a, uint32(iv))) = rt + 1
	iw = iv
	goto cw
fs:
	if rq <= aI {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(J+16+aI<<2)))
	rs = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < rs {
		iw = iu
		goto cw
	}
	rt = rs
	iv = iu
	goto cv
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
fB:
	if rz == 0 {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	yP = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[127])))
	yQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(yQ)+72))
	if rB == 0 {
		goto fE
	}
	yR = m.T0[rB].(func(*base.Module, int32, int32) int32)(m, q, rA)
	a = m.M
	bV = yR
fF:
	if bV != 0 {
		goto fG
	}
	rF = 1043
	goto fC
fE:
	yS = m.Env.PyObject_GetAttr(m, q, rA)
	a = m.M
	bV = yS
	goto fF
fG:
	rC = 0
	yT = m.Env.PyDict_SetItem(m, k, bV, x)
	a = m.M
	if !(rC <= yT) {
		e1 = bV
		e2 = 1043
		e3 = rC
		e4 = F
		e5 = G
		goto r
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < rD {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = rE
	if rE != 0 {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	d = F
	e = G
	r = O
	f = x
	g = E
	j = l
	p = w
	s = q
	aA = cC
	goto g
cD:
	goto c8
cA:
	m.Env.X_Py_Dealloc(m, r2)
	a = m.M
	aE = r1
	Q = r3
	goto A
fv:
	iB = 1038
	ay = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if ay == 0 {
		dA = K
		dB = J
		dC = iB
		dD = eW
		dE = F
		dF = G
		goto h
	}
	rW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rW {
		goto cE
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rX
	if rX != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cE:
	y4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(y4)+112))
	bW = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	if bW != 0 {
		goto fH
	}
	sh = 0
	goto cD
cy:
	*(*int32)(unsafe.Add(a, uint32(iA))) = rT + 1
	dw = iA
	dx = rS
	goto cz
fI:
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	rQ = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < rQ {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = rQ + 1
fJ:
	iz = *(*int32)(unsafe.Add(a, uint32(K)+20))
	rR = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741824 <= rR {
		dw = iz
		dx = e0
		goto cz
	}
	iA = iz
	rS = e0
	rT = rR
	goto cy
cx:
	if dv < 3 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	yX = m.G1
	yY = m.G34
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	y0 = m.Env.PyErr_Format(m, yZ, yX+107293, b+16)
	a = m.M
	dA = K
	dB = J
	dC = 1038
	dD = eW
	dE = F
	dF = G
	goto h
fu:
	rM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if rM == 2 {
		goto fI
	}
	dv = rM
	goto cx
fK:
	iy = 0
	rN = 1038
	if dv < iy {
		dA = K
		dB = J
		dC = rN
		dD = iy
		dE = F
		dF = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv
	rO = m.G1
	if dv == 1 {
		goto fL
	}
	rP = 29282
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rO + rP
	y1 = m.G34
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	y3 = m.Env.PyErr_Format(m, y2, rO+56032, b+32)
	a = m.M
	dA = K
	dB = J
	dC = rN
	dD = iy
	dE = F
	dF = G
	goto h
fL:
	rP = 107829
	goto fM
fH:
	dy = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	if dy == 0 {
		sh = 1
		goto cD
	}
	rY = 0
	y5 = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	y6 = Fn4934(m, y5, 2)
	a = m.M
	if !(rY <= y6) {
		cI = 0
		fm = dy
		fn = cI
		cK = J
		fo = bW
		fp = iB
		fq = cI
		fr = q
		fs = rY
		ft = cI
		fu = F
		fv = G
		fw = O
		fx = x
		fy = E
		fz = l
		fA = cI
		fB = ay
		fC = t
		fD = o
		fE = k
		fF = c
		fG = i
		fH = w
		fI = cI
		fJ = cI
		fK = u
		goto n
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rZ {
		aE = dy
		Q = bW
		goto A
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = r0
	if r0 != 0 {
		aE = dy
		Q = bW
		goto A
	}
	r1 = dy
	r2 = ay
	r3 = bW
	goto cA
fN:
	y9 = m.Env.PySet_Add(m, o, cJ)
	a = m.M
	if y9 != -1 {
		goto fO
	}
	sm = cJ
	sn = J
	so = sd
	sp = iD
	sq = 0
	sr = aE
	ss = Q
	goto ba
fx:
	if r8 == 0 {
		F = aE
		G = Q
		aI = du
		goto y
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < r9 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = r9 + 1
fP:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sa
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Q
	cJ = m.Env.PyObject_VectorcallMethod(m, y8, b+192, int32(-2147483647), sa)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < sb {
		goto cF
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sc
	if sc != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cF:
	sd = 1041
	if cJ != 0 {
		goto fN
	}
	se = sd
	goto fy
fO:
	sf = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < sf {
		F = aE
		G = Q
		aI = du
		goto y
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = sg
	if sg != 0 {
		F = aE
		G = Q
		aI = du
		goto y
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	F = aE
	G = Q
	aI = du
	goto y
da:
	sl = 107829
	goto db
c6:
	sT = 107829
	goto c7
}
func Fn7445(m *base.Module) int32 {
	a := m.M
	var h, b, d, i, j, e, c, k, l, n, f, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))) = e
	if e == 0 {
		goto a
	}
	c = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = f
	if f != 0 {
		g = 0
		goto b
	}
a:
	g = -1
b:
	m.G0 = b + 16
	return g
}
