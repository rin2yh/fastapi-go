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
	Fn780(m, oJ+49903, fS, oJ+2244)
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
	oa = 48231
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
	*(*int32)(unsafe.Add(a, uint32(b))) = hr + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qa
	qb = m.G16
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_Format(m, qc, hr+28825, b)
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
	pA = m.Env.PyErr_Format(m, pz, px+106600, b+272)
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
	gR = 29060
de:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gQ + gR
	pD = m.G34
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, gQ+55638, b+288)
	a = m.M
	pG = m.G5
	o = l0
	p = dT
	q = c
	r = an
	s = pG
	goto b
dd:
	gR = 107136
	goto de
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gZ
	g6 = m.G1
	if aC != 0 {
		goto df
	}
	g7 = 29060
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g6 + g7
	pO = m.G34
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = m.Env.PyErr_Format(m, pP, g6+55638, b+304)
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
	g7 = 107136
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
	iz = 29060
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy + iz
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, iy+55638, b+192)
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
	qR = m.Env.PyErr_Format(m, qQ, qO+106600, b+160)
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
	io = 29060
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = in + io
	qS = m.G34
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, in+55638, b+176)
	a = m.M
	goto c
eg:
	io = 107136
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
	iz = 107136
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
	Fn780(m, cz+49903, 1667, cz+2244)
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
	j5 = 29060
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j4 + j5
	rO = m.G34
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, j4+55638, b+144)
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
	rD = m.Env.PyErr_Format(m, rC, rA+106600, b+112)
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
	jI = 29060
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jH + jI
	rE = m.G34
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, jH+55638, b+128)
	a = m.M
	cC = eD
	goto t
eQ:
	jI = 107136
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
	j5 = 107136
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
	kQ = 48231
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
	tj = m.Env.PyErr_Format(m, ti, tg+10588, b+80)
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
	kQ = 10588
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
	tZ = m.Env.PyErr_Format(m, tY, tW+71579, b+16)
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
	m3 = 29060
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m2 + m3
	up = m.G34
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = m.Env.PyErr_Format(m, uq, m2+55638, b+64)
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
	ub = m.Env.PyErr_Format(m, ua, t8+106600, b+32)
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
	mD = 29060
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC + mD
	uc = m.G34
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_Format(m, ud, mC+55638, b+48)
	a = m.M
	g = n
	h = bT
	i = l
	j = fk
	goto a
gu:
	mD = 107136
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
	m3 = 107136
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
	nT = 29060
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nS + nT
	uI = m.G34
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, nS+55638, b+256)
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
	uC = m.Env.PyErr_Format(m, uB, uz+106600, b+224)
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
	nH = 29060
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nG + nH
	uD = m.G34
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = m.Env.PyErr_Format(m, uE, nG+55638, b+240)
	a = m.M
	o = d
	p = fA
	q = c
	r = aw
	s = e
	goto b
gH:
	nH = 107136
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
	nT = 107136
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
	oa = 10588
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 73185
	om = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto cc
	}
	gF = bb + 7696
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
	gH = bb + 29060
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gH
	on = m.G16
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, bb+106516, b)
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
	Fn2071(m, gO+73165, 318, gO+2406)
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
	Fn2071(m, nS+73165, dY, nS+2406)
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
	n7 = Fn2161(m, l3, l1+l2<<2, b+176, b+160, l2, d5, n6+73185)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH + 73185
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH + 107136
	od = m.G16
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, cH+106516, b+128)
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
	gF = bb + 8377
	goto cd
ce:
	gG = 1
	goto cf
cg:
	gH = bb + 107136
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
	Fn2071(m, ni+73165, nh, ni+2406)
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
	Fn2071(m, nv+73165, nl, nv+2406)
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
	mR = 29060
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mQ + mR
	sv = m.G34
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, mQ+55638, b+96)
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
	ss = m.Env.PyErr_Format(m, sr, sp+71579, b+48)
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
	Fn2071(m, iA+73165, c1, iA+2406)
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
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = il + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = pJ
		pK = m.G16
		pL = *(*int32)(unsafe.Add(a, uint32(pK)))
		pM = m.Env.PyErr_Format(m, pL, il+28825, b+112)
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
	pV = m.Env.PyErr_Format(m, pU, pS+106600, b+64)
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
	iK = 29060
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iJ + iK
	pW = m.G34
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, iJ+55638, b+80)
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
	iK = 107136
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
	ro = m.Env.PyErr_Format(m, rn, rl+71579, b+32)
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
	mR = 107136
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
	Fn3061(m, it+21355, 403, it+1860)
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
	Fn3061(m, rO+21355, f3, rO+1860)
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
	Fn3061(m, rQ+21355, rP, rQ+1860)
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
	sK = m.Env.PyErr_Format(m, sJ, sH+71579, b)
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
	qU = 29060
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = qT + qU
	xj = m.G34
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_Format(m, xk, qT+55638, b+96)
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
	vO = m.Env.PyErr_Format(m, vN, vL+55638, b+192)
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
	vJ = m.Env.PyErr_Format(m, vI, vG+55638, b+144)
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
	m.Env.PyErr_SetString(m, vE, vC+49074)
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
	Fn3061(m, jh+34300, gr, jh+1860)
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
	m.Env.PyErr_SetString(m, tf, td+58079)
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
		cD = *(*int32)(unsafe.Add(a, uint32(i5+931892+i6<<2)+1428))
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
	bZ = Fn3060(m, cJ+748936, tS, tT, tU, tV)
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
	t8 = m.Env.PyErr_Format(m, t7, t5+106600, b+160)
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
	kQ = 29060
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kP + kQ
	t9 = m.G34
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, kP+55638, b+176)
	a = m.M
	ef = gO
	eg = kO
	goto t
ei:
	kQ = 107136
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
		hv = uc + 29060
		hw = k1
		hx = k1
		goto ab
	}
	ue = m.G1
	b1 = m.T0[d0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if b1 == 0 {
		hv = ue + 107136
		hw = 0
		hx = 1
		goto ab
	}
	uf = m.G1
	cO = m.T0[d0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if cO == 0 {
		hv = uf + 29060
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
	hs = vg + 29060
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
	vc = m.Env.PyErr_Format(m, vb, u9+106600, b+112)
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
	mK = 29060
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mJ + mK
	vd = m.G34
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = m.Env.PyErr_Format(m, ve, mJ+55638, b+128)
	a = m.M
	d8 = hb
	goto z
e3:
	mK = 107136
	goto e4
eU:
	vi = m.G1
	b6 = m.T0[d9].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if b6 == 0 {
		hs = vi + 107136
		ht = 0
		hu = 1
		goto ac
	}
	vj = m.G1
	c4 = m.T0[d9].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if c4 == 0 {
		hs = vj + 29060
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
	vV = m.Env.PyErr_Format(m, vU, vS+106600, b+64)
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
	of = 29060
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oe + of
	vW = m.G34
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = m.Env.PyErr_Format(m, vX, oe+55638, b+80)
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
	of = 107136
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
	wx = m.Env.Py_EnterRecursiveCall(m, ww+14034)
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
	m.Env.PyErr_SetString(m, wB, wz+53068)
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
	wI = m.Env.PyErr_Format(m, wH, wF+106600, b+16)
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
	pB = 29060
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pA + pB
	wJ = m.G34
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, pA+55638, b+32)
	a = m.M
	dp = hN
	dq = W
	dr = y
	goto g
fR:
	pB = 107136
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
	qN = 29060
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qM + qN
	xf = m.G34
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = m.Env.PyErr_Format(m, xg, qM+55638, b+48)
	a = m.M
	dp = a2
	dq = W
	dr = hW
	goto g
f8:
	qN = 107136
	goto f9
c7:
	qU = 107136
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
func Fn3919(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, w, h, i, c, j, k, x, l, n, d, o, p, y int32
	var q, r, e, s, t, z, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
	} else {
		w = m.G5
		*(*int32)(unsafe.Add(a, uint32(w))) = g + 1
	}
	if b == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		x = m.G5
		*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		y = m.G5
		*(*int32)(unsafe.Add(a, uint32(y))) = p + 1
	}
	if d == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		z = m.G5
		*(*int32)(unsafe.Add(a, uint32(z))) = t + 1
	}
	if e == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7807(m *base.Module, l0 int32) int32 {
	a := m.M
	var lq, b, lr, dO, ls, lt, lu, dP, dQ, cm, cR, dR, dS, dT, dU, dV int32
	var dW, cS, lv, lw, lx, ly, cT, dX, cU, dY, lz, dZ, cV, lA, d0, lB int32
	var d1, d2, d3, d4, d5, d6, d7, cW, O, bG, d8, d9, cX, lC, lD, a0 int32
	var cn, aM, lE, lF, ea, eb, lG, ec, ed, cY, bH, lH, lI, cZ, co, c0 int32
	var c1, cp, cq, c2, c3, cr, c4, lJ, lK, ee, ef, cs, lL, ct, eg, eh int32
	var lM, ei, ej, c5, cu, ek, lN, el, em, c6, c7, en, eo, ep, eq, er int32
	var c8, K, x, lO, lP, lQ, es, lR, et, lS, eu, lT, ev, lU, ew, lV int32
	var ex, lW, ey, lX, ez, lY, eA, lZ, eB, l1, eC, l2, eD, l3, eE, l4 int32
	var eF, l5, eG, l6, eH, bI, l7, eI, l8, eJ, l9, eK, ma, eL, mb, mc int32
	var eM, bJ, eN, eO, eP, eQ, md, me, c9, mf, mg, mh, eR, eS, eT, eU int32
	var eV, eW, eX, mi, mj, eY, mk, bK, bL, eZ, e0, e1, e2, e3, ml, e4 int32
	var mm, mn, mo, da, mp, e5, mq, mr, ms, db, mt, mu, mv, mw, dc, mx int32
	var my, e6, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, dd, a1, de, e7, mO, mP, mQ, e8, e9, fa, mR, bM, mS, aN, fb int32
	var mT, fc, a2, fd, mU, mV, mW, fe, ff, fg, fh, df, mX, mY, mZ, ag int32
	var fi, fj, cv, fk, a3, fl, m0, m1, m2, fm, fn, a4, fo, m3, m4, m5 int32
	var fp, fq, fr, fs, dg, m6, m7, m8, ah, ft, fu, cw, fv, a5, fw, m9 int32
	var na, nb, fx, fy, a6, fz, nc, nd, ne, fA, fB, fC, fD, cx, nf, ng int32
	var nh, ni, T, dh, fE, fF, a7, fG, a8, fH, nj, nk, nl, fI, fJ, a9 int32
	var fK, nm, nn, no, fL, fM, ba, fN, np, nq, nr, fO, fP, fQ, fR, fS int32
	var ns, di, nt, aO, fT, nu, fU, bb, fV, nv, nw, nx, fW, fX, fY, fZ int32
	var au, ny, nz, nA, nB, nC, nD, nE, nF, f0, nG, bc, aH, nH, nI, nJ int32
	var nK, nL, nM, nN, nO, dj, f1, bd, nP, nQ, nR, f2, f3, f4, f5, f6 int32
	var f7, nS, cy, nT, aP, f8, nU, nV, be, f9, ga, nW, nX, nY, gb, gc int32
	var gd, ge, cz, nZ, n0, n1, n2, U, dk, gf, gg, bf, gh, bg, gi, n3 int32
	var n4, n5, gj, gk, bh, gl, n6, n7, n8, gm, gn, bi, gp, n9, oa, ob int32
	var gq, gr, gs, gt, dl, oc, od, oe, ai, gu, gv, cA, gw, bj, gx, of int32
	var og, oh, gy, gz, bk, gA, oi, oj, ok, gB, gC, gD, gE, gF, ol, dm int32
	var om, aQ, gG, on, gH, bl, gI, oo, op, oq, gJ, gK, gL, gM, gN, or int32
	var aj, gO, gP, cB, gQ, bm, gR, os, ot, ou, gS, gT, bn, gU, ov, ow int32
	var ox, gV, gW, gX, gY, gZ, oy, Z, oz, aR, g0, oA, g1, bo, g2, oB int32
	var oC, oD, g3, g4, g5, g6, bN, oE, oF, oG, oH, z, bO, g7, g8, g9 int32
	var ha, ak, hb, bp, hc, oI, oJ, oK, hd, he, bq, hf, oL, oM, oN, hg int32
	var hh, br, hi, oO, oP, oQ, hj, hk, bs, hl, oR, oS, oT, hm, hn, bt int32
	var ho, oU, oV, oW, hp, hq, hr, hs, ht, oX, oY, al, oZ, o0, o1, o2 int32
	var hu, hv, hw, hx, hy, o3, o4, am, o5, o6, o7, o8, hz, hA, hB, hC int32
	var hD, cC, o9, pa, pb, pc, V, dn, hE, hF, bu, hG, bv, hH, pd, pe int32
	var pf, hI, hJ, bw, hK, pg, ph, pi, hL, hM, bx, hN, pj, pk, pl, hO int32
	var hP, hQ, hR, cD, pm, pn, po, pp, W, do, hS, hT, by, hU, bz, hV int32
	var pq, pr, ps, hW, hX, bA, hY, pt, pu, pv, hZ, h0, bB, h1, pw, px int32
	var py, h2, h3, h4, h5, h6, dp, pz, pA, pB, pC, dq, pD, pE, pF, pG int32
	var h7, v, bP, pH, pI, pJ, h8, pK, pL, pM, h9, pN, pO, pP, ia, pQ int32
	var pR, pS, dr, pT, pU, pV, pW, pX, ib, ic, id, pY, ds, cE, ie, aI int32
	var dt, ig, pZ, p0, p1, ih, ii, p2, p3, aS, p4, p5, bC, bD, ij, ik int32
	var il, im, E, in, io, ip, iq, cF, u, ir, is, it, w, iu, iv, p6 int32
	var s, p7, p8, iw, ix, X, cG, iy, p9, qa, qb, iz, qc, qd, qe, iA int32
	var qf, qg, qh, bQ, du, qi, qj, qk, ql, av, qm, bR, qn, qo, qp, iB int32
	var qq, qr, iC, iD, iE, cH, aa, iF, qs, qt, qu, iG, qv, qw, qx, bS int32
	var dv, qy, qz, qA, qB, aw, qC, bT, qD, qE, qF, iH, qG, qH, iI, iJ int32
	var iK, qI, qJ, aT, qK, iL, qL, qM, qN, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, aU, qO, qP, bU, bE, iV, iW, iX, iY, qQ, qR, qS, iZ, i0 int32
	var ab, i1, dw, i2, qT, qU, qV, i3, i4, qW, qX, qY, cI, bV, qZ, q0 int32
	var q1, q2, aJ, q3, bW, i5, i6, q4, q5, q6, i7, i8, Y, i9, cJ, ja int32
	var q7, q8, q9, jb, jc, ra, rb, rc, jd, je, rd, re, rf, cK, bX, rg int32
	var rh, ri, rj, aK, rk, bY, jf, jg, rl, rm, rn, jh, ji, ac, jj, dx int32
	var jk, ro, rp, rq, jl, jm, rr, rs, rt, cL, bZ, ru, rv, rw, rx, aL int32
	var ry, b0, jn, jo, rz, rA, rB, jp, jq, jr, cM, rC, js, rD, rE, t int32
	var ad, jt, dy, ju, rF, rG, rH, jv, jw, rI, rJ, rK, dz, b1, rL, rM int32
	var rN, rO, ax, rP, b2, rQ, rR, rS, jx, rT, rU, jy, jz, jA, jB, L int32
	var jC, b3, jD, rV, rW, rX, jE, jF, rY, rZ, r0, jG, jH, r1, r2, r3 int32
	var jI, jJ, r4, r5, r6, dA, b4, r7, r8, r9, sa, ay, sb, b5, sc, sd int32
	var se, jK, sf, sg, jL, jM, jN, jO, jP, sh, si, sj, aV, sk, jQ, jR int32
	var sl, sm, sn, jS, jT, jU, jV, dB, dC, so, jW, sp, f, ae, jX, dD int32
	var jY, sq, sr, ss, jZ, j0, st, su, sv, dE, b6, sw, sx, sy, sz, az int32
	var sA, b7, sB, sC, sD, j1, sE, sF, j2, j3, j4, j5, aA, j6, j7, j8 int32
	var sG, sH, sI, cN, b8, sJ, sK, sL, sM, aB, sN, b9, sO, sP, sQ, j9 int32
	var sR, sS, ka, kb, kc, kd, aC, ke, kf, kg, sT, sU, sV, dF, ca, sW int32
	var sX, sY, sZ, aD, s0, cb, s1, s2, s3, kh, s4, s5, ki, kj, kk, kl int32
	var af, km, dG, kn, s6, s7, s8, ko, kp, s9, ta, tb, cO, cc, tc, td int32
	var te, tf, aE, tg, cd, th, ti, tj, kq, tk, tl, kr, ks, kt, ku, F int32
	var dH, aF, tm, tn, to, tp, y, kv, kw, tq, tr, ts, kx, ky, tt, tu int32
	var tv, kz, kA, tw, tx, ty, kB, kC, tz, tA, tB, kD, kE, tC, tD, tE int32
	var kF, kG, tF, tG, tH, kH, ce, tI, tJ, tK, tL, an, tM, kI, kJ, kK int32
	var kL, kM, kN, tN, tO, tP, kO, tQ, tR, kP, kQ, kR, kS, kT, tS, tT int32
	var tU, aW, tV, kU, kV, tW, tX, tY, kW, kX, kY, kZ, bF, k0, k1, tZ int32
	var t0, t1, k2, k3, g, h, i, j, ao, ap, aq, k4, k5, k6, q, r int32
	var ar, as, at, k7, N, P, Q, R, S, k8, k9, dI, k, l, n, o int32
	var p, la, lb, cf, cg, ch, ci, G, H, I, J, lc, ld, cj, ck, cl int32
	var A, B, C, D, le, lf, aX, aY, aZ, cP, lg, lh, li, t2, t3, t4 int32
	var dJ, dK, lj, lk, c, d, e, t5, ll, t6, t7, dL, lm, cQ, t8, ln int32
	var lo, t9, ua, ub, uc, aG, ud, ue, lp, dM, dN int32
	var uf, ug int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lz, qm, qC, qK, q3, rk, ry, rP, sb, sk, sA, sN, s0, tg, tM, tV
	lq = m.G0
	b = lq - 256
	m.G0 = b
	lr = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[86])))
	if dO == 0 {
		goto bh
	}
	if dO != l0 {
		goto bi
	}
	dM = 0
	dN = b
C:
	m.G0 = dN + 256
	return dM
bh:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dP + 1
bj:
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[86]))) = l0
	cm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[87]))) = cm
	cR = 0
	if cm != 0 {
		goto bk
	}
	c = b
	d = cR
	e = 1
a:
	t5 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[86])))
	if ll == 0 {
		goto bl
	}
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[87])))
	if d^1|base.B2i32(t7 == 0) != 0 {
		cQ = ll
		goto bm
	}
	dL = m.G1
	Fn7830(m, dL+56191, e, dL+2662)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[86])))
	if lm == 0 {
		aG = c
		goto k
	}
	cQ = lm
bm:
	t8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[86]))) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ln {
		aG = c
		goto k
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lo
	if lo != 0 {
		aG = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aG = c
k:
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[86])))
	if ue != 0 {
		goto bn
	}
	lp = -1
bo:
	dM = lp
	dN = aG
	goto C
bi:
	ls = m.G1
	lt = m.G6
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	m.Env.PyErr_SetString(m, lu, ls+104603)
	a = m.M
	dM = -1
	dN = b
	goto C
bk:
	dR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dR + 1
bp:
	dS = m.G1
	dT = m.Env.PyImport_AddModuleRef(m, dS+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[88]))) = dT
	if dT == 0 {
		c = b
		d = cR
		e = 1
		goto a
	}
	dU = m.G1
	dV = m.Env.PyImport_AddModuleRef(m, dU+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[89]))) = dV
	if dV == 0 {
		c = b
		d = cR
		e = 1
		goto a
	}
	dW = 0
	cS = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[86])))
	lw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[88])))
	lx = m.Env.PyObject_SetAttrString(m, lv, cS+88284, lw)
	a = m.M
	if !(dW <= lx) {
		c = b
		d = dW
		e = 1
		goto a
	}
	ly = m.G7
	cT = *(*int32)(unsafe.Add(a, uint32(ly)))
	if cT&-65536 == 51314688 {
		goto bq
	}
	dX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cT) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cT)>>(uint(dX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU + 56196
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cU + 57881
	dY = b + 48
	lz = m.Env.PyOS_snprintf(m, dY, int32(200), cU+79303, b+dX)
	a = m.M
	dZ = 1
	cV = 0
	lA = m.Env.PyErr_WarnEx(m, cV, dY, dZ)
	a = m.M
	if lA < cV {
		c = b
		d = cV
		e = dZ
		goto a
	}
bq:
	d0 = 0
	lB = m.G1
	d1 = m.Env.PyTuple_New(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[90]))) = d1
	if d1 == 0 {
		c = b
		d = d0
		e = 1
		goto a
	}
	d2 = 0
	d3 = m.G1
	d4 = m.Env.PyBytes_FromStringAndSize(m, d3+107136, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[91]))) = d4
	if d4 == 0 {
		c = b
		d = d2
		e = 1
		goto a
	}
	d5 = 0
	d6 = m.G1
	d7 = m.Env.PyUnicode_FromStringAndSize(m, d6+107136, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[92]))) = d7
	if d7 == 0 {
		c = b
		d = d5
		e = 1
		goto a
	}
	cW = 0
	O = m.Env.PyBytes_FromStringAndSize(m, cW, int32(5345))
	a = m.M
	if O == cW {
		c = b
		d = cW
		e = 1
		goto a
	}
	bG = O + 16
	d8 = 0
	d9 = d8
	cX = d8
br:
	lC = m.G1
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC+443088+cX))))
	a0 = d9
	cn = lD | 65280
	aM = cX + 1
bs:
	if cn&1 == 0 {
		goto bt
	}
	lE = m.G1
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(lE+443088+aM))))
	*(*uint8)(unsafe.Add(a, uint32(bG+a0))) = uint8(lF)
	ea = 1
	cp = a0 + ea
	cq = aM + ea
bu:
	if 5345 <= uint32(cp) {
		goto bv
	}
	if cn&512 == 0 {
		d9 = cp
		cX = cq
		goto br
	}
	a0 = cp
	cn = int32(uint32(cn) >> 1)
	aM = cq
	goto bs
bv:
	if cq != 3621 {
		goto bw
	}
	c2 = 0
	c3 = c2
	cr = c2
	c4 = c2
bx:
	lJ = m.G1
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ+441728+cr))))
	ee = lK & 127
	ef = 0
	cs = m.Env.PyUnicode_DecodeUTF8(m, bG+c3, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	if cs == ef {
		ct = cs
		goto D
	}
	if uint32(c4) < 55 {
		ct = cs
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ct = lL
D:
	if ct != 0 {
		goto by
	}
	eg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eg {
		goto E
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eh
	if eh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	c = b
	d = 0
	e = 1
	goto a
bt:
	eb = aM + 2
	lG = m.G1
	ec = lG + 443088 + aM
	ed = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	cY = ed & 255
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ec+1))))
	if ed <= -1 {
		goto bz
	}
	cZ = eb
	co = bH
	c0 = cY
F:
	c1 = co + 3
	if c1 == 0 {
		goto bA
	}
	base.MemoryCopy(m, bG+a0, bG+(a0-(c0+co))+-3, c1)
bA:
	cp = c1 + a0
	cq = cZ
	goto bu
bz:
	if !(base.I32_extend8_s(bH) < 0) {
		cZ = eb
		co = bH & 31
		c0 = bH<<2&384 + cY
		goto F
	}
	lH = m.G1
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH+443088+aM+2))))
	cZ = aM + 3
	co = lI
	c0 = bH<<7&16256 + cY
	goto F
bw:
	t2 = m.G1
	t3 = m.G6
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	m.Env.PyErr_SetString(m, t4, t2+77807)
	a = m.M
	dJ = 1
	dK = 0
	lj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lj {
		c = b
		d = dK
		e = dJ
		goto a
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lk
	if lk != 0 {
		c = b
		d = dK
		e = dJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = b
	d = dK
	e = dJ
	goto a
bB:
	c5 = ei
	cu = -64
bC:
	ek = m.G1
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(ek+443024+cu+64))))
	el = lN & 511
	em = m.Env.PyBytes_FromStringAndSize(m, bG+c5, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek+975380+cu+1676))) = em
	if em != 0 {
		goto bD
	}
	c6 = 1
	c7 = 0
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < en {
		c = b
		d = c7
		e = c6
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eo
	if eo != 0 {
		c = b
		d = c7
		e = c6
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = b
	d = c7
	e = c6
	goto a
by:
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(lM+975380+cr+328))) = ct
	ei = c3 + ee
	ej = c4 + 1
	if ej != 321 {
		c3 = ei
		cr = cr + 4
		c4 = ej
		goto bx
	}
	goto bB
bE:
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eq {
		goto G
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = er
	if er != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	c8 = 328
bF:
	K = 1
	x = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO+975380+c8)))
	lQ = m.Env.PyObject_Hash(m, lP)
	a = m.M
	if lQ == -1 {
		c = b
		d = x
		e = K
		goto a
	}
	es = c8 + 4
	if es != 1676 {
		c8 = es
		goto bF
	}
	lR = m.G1
	et = m.Env.PyFloat_FromDouble(m, float64(0.1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[93]))) = et
	if et == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lS = m.G1
	eu = m.Env.PyFloat_FromDouble(m, float64(0.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[94]))) = eu
	if eu == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lT = m.G1
	ev = m.Env.PyFloat_FromDouble(m, float64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[95]))) = ev
	if ev == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lU = m.G1
	ew = m.Env.PyFloat_FromDouble(m, float64(2.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[96]))) = ew
	if ew == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lV = m.G1
	ex = m.Env.PyFloat_FromDouble(m, float64(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[97]))) = ex
	if ex == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lW = m.G1
	ey = m.Env.PyFloat_FromDouble(m, float64(7.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[98]))) = ey
	if ey == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lX = m.G1
	ez = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[99]))) = ez
	if ez == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lY = m.G1
	eA = m.Env.PyFloat_FromDouble(m, float64(0.05))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[100]))) = eA
	if eA == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lZ = m.G1
	eB = m.Env.PyFloat_FromDouble(m, float64(0.25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[101]))) = eB
	if eB == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l1 = m.G1
	eC = m.Env.PyFloat_FromDouble(m, float64(0.75))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[102]))) = eC
	if eC == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l2 = m.G1
	eD = m.Env.PyFloat_FromDouble(m, float64(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[103]))) = eD
	if eD == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l3 = m.G1
	eE = m.Env.PyFloat_FromDouble(m, float64(0.005))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[104]))) = eE
	if eE == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l4 = m.G1
	eF = m.Env.PyFloat_FromDouble(m, float64(0.025))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[105]))) = eF
	if eF == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l5 = m.G1
	eG = m.Env.PyFloat_FromDouble(m, float64(0.075))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[106]))) = eG
	if eG == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l6 = m.G1
	eH = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[107]))) = eH
	if eH == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	bI = 1
	l7 = m.G1
	eI = m.Env.PyLong_FromLong(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[108]))) = eI
	if eI == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	l8 = m.G1
	eJ = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[109]))) = eJ
	if eJ == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	l9 = m.G1
	eK = m.Env.PyLong_FromLong(m, int32(443))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[110]))) = eK
	if eK == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	ma = m.G1
	eL = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[111]))) = eL
	if eL == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb != 0 {
		goto e
	}
	mc = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = mc
	eM = 1
	bJ = m.Env.PyTuple_Pack(m, eM, b)
	a = m.M
	if bJ == 0 {
		goto bG
	}
	eN = m.G1
	eO = Fn7808(m, 0, eN+832624, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[112]))) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eP {
		c9 = eO
		goto bH
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eQ
	if eQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bI:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[112])))
	c9 = me
bH:
	if c9 != 0 {
		eR = c9
		goto H
	}
bG:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto bJ
	}
	c = b
	d = eM
	e = 1
	goto a
bD:
	ep = cu + 4
	if ep != 0 {
		c5 = c5 + el
		cu = ep
		goto bC
	}
	goto bE
e:
	li = 1
	c = b
	d = li
	e = li
	goto a
H:
	eS = m.G1
	eT = 0
	eU = Fn7808(m, eR, eS+832712, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[113]))) = eU
	if eU == eT {
		goto bK
	}
	eV = m.G1
	eW = 0
	eX = Fn7808(m, eW, eV+832732, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[114]))) = eX
	if eX != 0 {
		goto bL
	}
bK:
	mi = m.Env.PyErr_Occurred(m)
	a = m.M
	if mi != 0 {
		goto e
	}
bL:
	mj = m.Env.PyErr_Occurred(m)
	a = m.M
	if mj != 0 {
		goto e
	}
	eY = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eY == 0 {
		goto m
	}
	mk = m.G1
	bK = m.Env.PyUnicode_FromStringAndSize(m, mk+95085, int32(9))
	a = m.M
	if bK == 0 {
		goto m
	}
	bL = m.Env.PyObject_GetItem(m, eY, bK)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	if bL == 0 {
		goto m
	}
	e1 = m.Env.PyObject_IsTrue(m, bL)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e2 {
		goto J
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e3
	if e3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	if e1 == -1 {
		goto m
	}
	ml = m.G1
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[115]))) = e1
bM:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo != 0 {
		goto e
	}
	da = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[112])))
	e5 = Fn7808(m, mp, da+833312, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[116]))) = e5
	if e5 != 0 {
		goto bN
	}
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq != 0 {
		goto e
	}
bN:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[117])))
	if ms == 0 {
		goto bO
	}
	db = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[86])))
	mu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[118])))
	mv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[119])))
	mw = m.Env.PyObject_SetAttr(m, mt, mu, mv)
	a = m.M
	if mw < 0 {
		goto e
	}
bO:
	dc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dc == 0 {
		goto e
	}
	mx = m.G1
	my = m.Env.PyDict_GetItemString(m, dc, mx+56196)
	a = m.M
	if my != 0 {
		goto bP
	}
	e6 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[86])))
	mA = m.Env.PyDict_SetItemString(m, dc, e6+56196, mz)
	a = m.M
	if mA < 0 {
		goto e
	}
bP:
	mB = Fn7809(m)
	a = m.M
	if mB < 0 {
		goto e
	}
	mC = Fn7810(m)
	a = m.M
	if mC < 0 {
		goto e
	}
	mD = Fn7811(m)
	a = m.M
	if mD < 0 {
		goto e
	}
	mE = Fn7812(m)
	a = m.M
	if mE < 0 {
		goto e
	}
	mF = Fn7813(m)
	a = m.M
	if mF < 0 {
		goto e
	}
	mG = Fn7814(m)
	a = m.M
	if mG < 0 {
		goto e
	}
	mH = Fn7815(m)
	a = m.M
	if mH < 0 {
		goto e
	}
	mI = Fn7816(m)
	a = m.M
	if mI < 0 {
		goto e
	}
	mJ = Fn7817(m)
	a = m.M
	if mJ < 0 {
		goto e
	}
	mK = Fn7818(m)
	a = m.M
	if mK < 0 {
		goto e
	}
	mL = Fn7819(m)
	a = m.M
	if mL < 0 {
		goto e
	}
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[120])))
	dd = 0
	a1 = Fn7820(m, mN, dd, dd)
	a = m.M
	if a1 == dd {
		goto e
	}
	de = 0
	e7 = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[87])))
	mP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[120])))
	mQ = m.Env.PyDict_SetItem(m, mO, mP, a1)
	a = m.M
	if de <= mQ {
		goto bQ
	}
	ar = a1
	as = 1
	at = de
j:
	k7 = 0
	N = ar
	P = as
	Q = k7
	R = at
	S = k7
h:
	k8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k8 {
		goto K
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k9
	if k9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	dI = 0
	if Q == dI {
		cf = P
		cg = R
		ch = S
		ci = dI
		goto n
	}
	k = P
	l = Q
	n = R
	o = S
	p = dI
c:
	la = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < la {
		cf = k
		cg = n
		ch = o
		ci = p
		goto n
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lb
	if lb != 0 {
		cf = k
		cg = n
		ch = o
		ci = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cf = k
	cg = n
	ch = o
	ci = p
n:
	if ch == 0 {
		cj = cf
		ck = cg
		cl = ci
		goto o
	}
	G = cf
	H = cg
	I = ch
	J = ci
g:
	lc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lc {
		cj = G
		ck = H
		cl = J
		goto o
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ld
	if ld != 0 {
		cj = G
		ck = H
		cl = J
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cj = G
	ck = H
	cl = J
o:
	if ck == 0 {
		aX = b
		aY = cj
		aZ = cl
		goto p
	}
	A = b
	B = cj
	C = ck
	D = cl
f:
	le = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < le {
		aX = A
		aY = B
		aZ = D
		goto p
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lf
	if lf != 0 {
		aX = A
		aY = B
		aZ = D
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aX = A
	aY = B
	aZ = D
p:
	cP = 1
	if aZ == 0 {
		c = aX
		d = cP
		e = aY
		goto a
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lg {
		c = aX
		d = cP
		e = aY
		goto a
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lh
	if lh != 0 {
		c = aX
		d = cP
		e = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	c = aX
	d = cP
	e = aY
	goto a
bJ:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[112])))
	eR = mh
	goto H
m:
	e4 = 1
	mm = m.G1
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[115]))) = e4
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto bM
	}
	c = b
	d = e4
	e = 1
	goto a
bQ:
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto L
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e9
	if e9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	fa = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mR
	bM = 1
	mS = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[122])))
	aN = Fn7820(m, mS, b+48, bM)
	a = m.M
	if aN == 0 {
		c = b
		d = bM
		e = 2
		goto a
	}
	fb = 2
	mT = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[121])))
	a2 = Fn7821(m, aN, fc)
	a = m.M
	if a2 == 0 {
		ar = aN
		as = fb
		at = de
		goto j
	}
	fd = 0
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[87])))
	mW = m.Env.PyDict_SetItem(m, mV, fc, a2)
	a = m.M
	if mW < fd {
		g = aN
		h = fb
		i = a2
		j = fd
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fe {
		goto M
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ff
	if ff != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto N
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fh
	if fh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	df = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[125])))
	ag = Fn7820(m, mZ, b+48, 2)
	a = m.M
	if ag != 0 {
		goto bR
	}
	c = b
	d = bM
	e = 3
	goto a
d:
	ar = q
	as = r
	at = 0
	goto j
O:
	ar = k5
	as = 26
	at = k6
	goto j
i:
	k4 = 0
	k = ao
	l = ap
	n = k4
	o = aq
	p = k4
	goto c
b:
	N = g
	P = h
	Q = i
	R = j
	S = 0
	goto h
bR:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[124])))
	cv = 3
	fk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[123])))
	a3 = Fn7821(m, ag, fk)
	a = m.M
	if a3 == 0 {
		q = ag
		r = cv
		goto d
	}
	fl = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[87])))
	m2 = m.Env.PyDict_SetItem(m, m1, fk, a3)
	a = m.M
	if m2 < fl {
		g = ag
		h = cv
		i = a3
		j = fl
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fm {
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fn
	if fn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = Fn7821(m, ag, fj)
	a = m.M
	if a4 == 0 {
		q = ag
		r = cv
		goto d
	}
	fo = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[87])))
	m5 = m.Env.PyDict_SetItem(m, m4, fj, a4)
	a = m.M
	if m5 < fo {
		g = ag
		h = cv
		i = a4
		j = fo
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fp {
		goto Q
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fq
	if fq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	fr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fr {
		goto R
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fs
	if fs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	dg = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[128])))
	ah = Fn7820(m, m8, b+48, 2)
	a = m.M
	if ah == 0 {
		c = b
		d = bM
		e = 4
		goto a
	}
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[127])))
	cw = 4
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[126])))
	a5 = Fn7821(m, ah, fv)
	a = m.M
	if a5 == 0 {
		q = ah
		r = cw
		goto d
	}
	fw = 0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[87])))
	nb = m.Env.PyDict_SetItem(m, na, fv, a5)
	a = m.M
	if nb < fw {
		g = ah
		h = cw
		i = a5
		j = fw
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fx {
		goto S
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fy
	if fy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	a6 = Fn7821(m, ah, fu)
	a = m.M
	if a6 == 0 {
		q = ah
		r = cw
		goto d
	}
	fz = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[87])))
	ne = m.Env.PyDict_SetItem(m, nd, fu, a6)
	a = m.M
	if ne < fz {
		g = ah
		h = cw
		i = a6
		j = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fA {
		goto T
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fB
	if fB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	fC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	cx = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[132])))
	T = Fn7820(m, ni, b+48, 3)
	a = m.M
	if T == 0 {
		c = b
		d = bM
		e = 5
		goto a
	}
	dh = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[131])))
	fF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[130])))
	a7 = 5
	fG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[129])))
	a8 = Fn7821(m, T, fG)
	a = m.M
	if a8 == 0 {
		q = T
		r = a7
		goto d
	}
	fH = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[87])))
	nl = m.Env.PyDict_SetItem(m, nk, fG, a8)
	a = m.M
	if nl < fH {
		g = T
		h = a7
		i = a8
		j = fH
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fI {
		goto V
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fJ
	if fJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
V:
	a9 = Fn7821(m, T, fF)
	a = m.M
	if a9 == 0 {
		q = T
		r = a7
		goto d
	}
	fK = 0
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[87])))
	no = m.Env.PyDict_SetItem(m, nn, fF, a9)
	a = m.M
	if no < fK {
		g = T
		h = a7
		i = a9
		j = fK
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto W
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
W:
	ba = Fn7821(m, T, fE)
	a = m.M
	if ba == 0 {
		q = T
		r = a7
		goto d
	}
	fN = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[87])))
	nr = m.Env.PyDict_SetItem(m, nq, fE, ba)
	a = m.M
	if nr < fN {
		g = T
		h = a7
		i = ba
		j = fN
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fO {
		goto X
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fP
	if fP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
X:
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fQ {
		goto Y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fR
	if fR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	fS = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ns
	di = 1
	nt = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[134])))
	aO = Fn7820(m, nt, b+48, di)
	a = m.M
	if aO == 0 {
		c = b
		d = di
		e = 7
		goto a
	}
	fT = 7
	nu = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[133])))
	bb = Fn7821(m, aO, fU)
	a = m.M
	if bb == 0 {
		q = aO
		r = fT
		goto d
	}
	fV = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[87])))
	nx = m.Env.PyDict_SetItem(m, nw, fU, bb)
	a = m.M
	if nx < fV {
		g = aO
		h = fT
		i = bb
		j = fV
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fW {
		goto Z
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fX
	if fX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Z:
	fY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aa:
	au = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nF
	f0 = 8
	nG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[143])))
	bc = Fn7820(m, nG, b+48, f0)
	a = m.M
	if bc == 0 {
		c = b
		d = di
		e = f0
		goto a
	}
	aH = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nO
	dj = 0
bS:
	f1 = *(*int32)(unsafe.Add(a, uint32(b+48+dj)))
	bd = Fn7821(m, bc, f1)
	a = m.M
	if bd == 0 {
		goto ab
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[87])))
	nR = m.Env.PyDict_SetItem(m, nQ, f1, bd)
	a = m.M
	if nR < 0 {
		goto ab
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f2 {
		goto ac
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f3
	if f3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	f4 = dj + 4
	if f4 != 32 {
		dj = f4
		goto bS
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f5 {
		goto ad
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f6
	if f6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	f7 = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	cy = 1
	nT = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[145])))
	aP = Fn7820(m, nT, b+48, cy)
	a = m.M
	if aP != 0 {
		goto bT
	}
	c = b
	d = cy
	e = 18
	goto a
ae:
	hx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hx {
		goto af
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hy
	if hy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	if hw != 0 {
		goto bU
	}
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[137])))
	am = Fn7822(m, o4)
	a = m.M
	if am == 0 {
		c = b
		d = Z
		e = ht
		goto a
	}
	o5 = m.G26
	if am == o5 {
		goto ag
	}
	o6 = m.G14
	if am == o6 {
		goto ag
	}
	o7 = m.G5
	if am != o7 {
		goto bV
	}
ag:
	o8 = m.G26
	hB = base.B2i32(am == o8)
bW:
	hC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hC {
		goto ah
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hD
	if hD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	if hB == 0 {
		goto bX
	}
bU:
	cC = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[149])))
	V = Fn7820(m, pc, b+48, 3)
	a = m.M
	if V != 0 {
		goto bY
	}
	c = b
	d = Z
	e = 27
	goto a
ab:
	g = bc
	h = 8
	i = bd
	j = 0
	goto b
bT:
	f8 = 18
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[144])))
	be = Fn7821(m, aP, nV)
	a = m.M
	if be == 0 {
		q = aP
		r = f8
		goto d
	}
	f9 = 0
	ga = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[87])))
	nX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[150])))
	nY = m.Env.PyDict_SetItem(m, nW, nX, be)
	a = m.M
	if nY < f9 {
		g = aP
		h = f8
		i = be
		j = f9
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ai:
	gd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	cz = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[145])))
	U = Fn7820(m, n2, b+48, 3)
	a = m.M
	if U == 0 {
		c = b
		d = cy
		e = 19
		goto a
	}
	dk = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[153])))
	gg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[152])))
	bf = 19
	gh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[151])))
	bg = Fn7821(m, U, gh)
	a = m.M
	if bg == 0 {
		q = U
		r = bf
		goto d
	}
	gi = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[87])))
	n5 = m.Env.PyDict_SetItem(m, n4, gh, bg)
	a = m.M
	if n5 < gi {
		g = U
		h = bf
		i = bg
		j = gi
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gj {
		goto ak
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk
	if gk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ak:
	bh = Fn7821(m, U, gg)
	a = m.M
	if bh == 0 {
		q = U
		r = bf
		goto d
	}
	gl = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[87])))
	n8 = m.Env.PyDict_SetItem(m, n7, gg, bh)
	a = m.M
	if n8 < gl {
		g = U
		h = bf
		i = bh
		j = gl
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gm {
		goto al
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gn
	if gn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	bi = Fn7821(m, U, gf)
	a = m.M
	if bi == 0 {
		q = U
		r = bf
		goto d
	}
	gp = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[87])))
	ob = m.Env.PyDict_SetItem(m, oa, gf, bi)
	a = m.M
	if ob < gp {
		g = U
		h = bf
		i = bi
		j = gp
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
am:
	gs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gs {
		goto an
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gt
	if gt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	dl = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[156])))
	ai = Fn7820(m, oe, b+48, 2)
	a = m.M
	if ai == 0 {
		c = b
		d = cy
		e = 20
		goto a
	}
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[155])))
	cA = 20
	gw = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[154])))
	bj = Fn7821(m, ai, gw)
	a = m.M
	if bj == 0 {
		q = ai
		r = cA
		goto d
	}
	gx = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[87])))
	oh = m.Env.PyDict_SetItem(m, og, gw, bj)
	a = m.M
	if oh < gx {
		g = ai
		h = cA
		i = bj
		j = gx
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gy {
		goto ao
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gz
	if gz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ao:
	bk = Fn7821(m, ai, gv)
	a = m.M
	if bk == 0 {
		q = ai
		r = cA
		goto d
	}
	gA = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[87])))
	ok = m.Env.PyDict_SetItem(m, oj, gv, bk)
	a = m.M
	if ok < gA {
		g = ai
		h = cA
		i = bk
		j = gA
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gB {
		goto ap
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gC
	if gC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ap:
	gD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gD {
		goto aq
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gE
	if gE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	gF = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ol
	dm = 1
	om = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[158])))
	aQ = Fn7820(m, om, b+48, dm)
	a = m.M
	if aQ == 0 {
		c = b
		d = dm
		e = 21
		goto a
	}
	gG = 21
	on = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[157])))
	bl = Fn7821(m, aQ, gH)
	a = m.M
	if bl == 0 {
		q = aQ
		r = gG
		goto d
	}
	gI = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[87])))
	oq = m.Env.PyDict_SetItem(m, op, gH, bl)
	a = m.M
	if oq < gI {
		g = aQ
		h = gG
		i = bl
		j = gI
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ar:
	gL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gL {
		goto as
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gM
	if gM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	gN = m.G1
	uf = *(*int64)(unsafe.Add(a, uint32(gN)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uf
	or = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[160])))
	aj = Fn7820(m, or, b+48, 2)
	a = m.M
	if aj == 0 {
		c = b
		d = dm
		e = 22
		goto a
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[161])))
	cB = 22
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[159])))
	bm = Fn7821(m, aj, gQ)
	a = m.M
	if bm == 0 {
		q = aj
		r = cB
		goto d
	}
	gR = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[87])))
	ou = m.Env.PyDict_SetItem(m, ot, gQ, bm)
	a = m.M
	if ou < gR {
		g = aj
		h = cB
		i = bm
		j = gR
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
at:
	bn = Fn7821(m, aj, gP)
	a = m.M
	if bn == 0 {
		q = aj
		r = cB
		goto d
	}
	gU = 0
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[87])))
	ox = m.Env.PyDict_SetItem(m, ow, gP, bn)
	a = m.M
	if ox < gU {
		g = aj
		h = cB
		i = bn
		j = gU
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gV {
		goto au
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gW
	if gW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
au:
	gX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gX {
		goto av
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gY
	if gY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
av:
	gZ = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oy
	Z = 1
	oz = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[163])))
	aR = Fn7820(m, oz, b+48, Z)
	a = m.M
	if aR == 0 {
		c = b
		d = Z
		e = 23
		goto a
	}
	g0 = 23
	oA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[162])))
	bo = Fn7821(m, aR, g1)
	a = m.M
	if bo == 0 {
		q = aR
		r = g0
		goto d
	}
	g2 = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[87])))
	oD = m.Env.PyDict_SetItem(m, oC, g1, bo)
	a = m.M
	if oD < g2 {
		g = aR
		h = g0
		i = bo
		j = g2
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g4
	if g4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	g5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g5 {
		goto ax
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g6
	if g6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	bN = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oG
	ug = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ug
	oH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[168])))
	z = Fn7820(m, oH, b+48, 5)
	a = m.M
	if z == 0 {
		c = b
		d = Z
		e = 24
		goto a
	}
	bO = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[169])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[167])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[166])))
	ha = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[165])))
	ak = 24
	hb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[164])))
	bp = Fn7821(m, z, hb)
	a = m.M
	if bp == 0 {
		q = z
		r = ak
		goto d
	}
	hc = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[87])))
	oK = m.Env.PyDict_SetItem(m, oJ, hb, bp)
	a = m.M
	if oK < hc {
		g = z
		h = ak
		i = bp
		j = hc
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ay:
	bq = Fn7821(m, z, ha)
	a = m.M
	if bq == 0 {
		q = z
		r = ak
		goto d
	}
	hf = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[87])))
	oN = m.Env.PyDict_SetItem(m, oM, ha, bq)
	a = m.M
	if oN < hf {
		g = z
		h = ak
		i = bq
		j = hf
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hg {
		goto az
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hh
	if hh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
az:
	br = Fn7821(m, z, g9)
	a = m.M
	if br == 0 {
		q = z
		r = ak
		goto d
	}
	hi = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[87])))
	oQ = m.Env.PyDict_SetItem(m, oP, g9, br)
	a = m.M
	if oQ < hi {
		g = z
		h = ak
		i = br
		j = hi
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hj {
		goto aA
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hk
	if hk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aA:
	bs = Fn7821(m, z, g8)
	a = m.M
	if bs == 0 {
		q = z
		r = ak
		goto d
	}
	hl = 0
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[87])))
	oT = m.Env.PyDict_SetItem(m, oS, g8, bs)
	a = m.M
	if oT < hl {
		g = z
		h = ak
		i = bs
		j = hl
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aB:
	bt = Fn7821(m, z, g7)
	a = m.M
	if bt == 0 {
		q = z
		r = ak
		goto d
	}
	ho = 0
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[87])))
	oW = m.Env.PyDict_SetItem(m, oV, g7, bt)
	a = m.M
	if oW < ho {
		g = z
		h = ak
		i = bt
		j = ho
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hp {
		goto aC
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hq
	if hq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aC:
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hr {
		goto aD
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hs
	if hs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	ht = 26
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[126])))
	al = Fn7822(m, oY)
	a = m.M
	if al == 0 {
		c = b
		d = Z
		e = ht
		goto a
	}
	oZ = m.G26
	if al == oZ {
		goto aE
	}
	o0 = m.G14
	if al == o0 {
		goto aE
	}
	o1 = m.G5
	if al != o1 {
		goto bZ
	}
aE:
	o2 = m.G26
	hw = base.B2i32(al == o2)
	goto ae
bZ:
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if hu <= hv {
		hw = hv
		goto ae
	}
	k5 = al
	k6 = hu
	goto O
l:
	dp = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[87])))
	pA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[170])))
	pB = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[171])))
	pC = m.Env.PyDict_SetItem(m, pz, pA, pB)
	a = m.M
	if 0 <= pC {
		goto b0
	}
	c = b
	d = Z
	e = 39
	goto a
aF:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	goto l
bX:
	cD = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[172])))
	W = Fn7820(m, pp, b+48, 3)
	a = m.M
	if W != 0 {
		goto b1
	}
	c = b
	d = Z
	e = 33
	goto a
bV:
	hz = 0
	hA = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if hA < hz {
		k5 = am
		k6 = hz
		goto O
	}
	hB = hA
	goto bW
bY:
	dn = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[148])))
	hF = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[147])))
	bu = 27
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[146])))
	bv = Fn7821(m, V, hG)
	a = m.M
	if bv == 0 {
		q = V
		r = bu
		goto d
	}
	hH = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[87])))
	pf = m.Env.PyDict_SetItem(m, pe, hG, bv)
	a = m.M
	if pf < hH {
		g = V
		h = bu
		i = bv
		j = hH
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hI {
		goto aG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hJ
	if hJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aG:
	bw = Fn7821(m, V, hF)
	a = m.M
	if bw == 0 {
		q = V
		r = bu
		goto d
	}
	hK = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[87])))
	pi = m.Env.PyDict_SetItem(m, ph, hF, bw)
	a = m.M
	if pi < hK {
		g = V
		h = bu
		i = bw
		j = hK
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hL {
		goto aH
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hM
	if hM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aH:
	bx = Fn7821(m, V, hE)
	a = m.M
	if bx == 0 {
		q = V
		r = bu
		goto d
	}
	hN = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[87])))
	pl = m.Env.PyDict_SetItem(m, pk, hE, bx)
	a = m.M
	if pl < hN {
		g = V
		h = bu
		i = bx
		j = hN
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hO {
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hP
	if hP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aI:
	hQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hQ {
		goto l
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hR
	if hR == 0 {
		h6 = V
		goto aF
	}
	goto l
b1:
	do = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[148])))
	hT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[147])))
	by = 33
	hU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[146])))
	bz = Fn7821(m, W, hU)
	a = m.M
	if bz == 0 {
		q = W
		r = by
		goto d
	}
	hV = 0
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[87])))
	ps = m.Env.PyDict_SetItem(m, pr, hU, bz)
	a = m.M
	if ps < hV {
		g = W
		h = by
		i = bz
		j = hV
		goto b
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hW {
		goto aJ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hX
	if hX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aJ:
	bA = Fn7821(m, W, hT)
	a = m.M
	if bA == 0 {
		q = W
		r = by
		goto d
	}
	hY = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[87])))
	pv = m.Env.PyDict_SetItem(m, pu, hT, bA)
	a = m.M
	if pv < hY {
		g = W
		h = by
		i = bA
		j = hY
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hZ {
		goto aK
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h0
	if h0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aK:
	bB = Fn7821(m, W, hS)
	a = m.M
	if bB == 0 {
		q = W
		r = by
		goto d
	}
	h1 = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[87])))
	py = m.Env.PyDict_SetItem(m, px, hS, bB)
	a = m.M
	if py < h1 {
		g = W
		h = by
		i = bB
		j = h1
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < h2 {
		goto aL
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = h3
	if h3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aL:
	h4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h4 {
		goto l
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h5
	if h5 != 0 {
		goto l
	}
	h6 = W
	goto aF
b0:
	dq = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[87])))
	pE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[173])))
	pF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[174])))
	pG = m.Env.PyDict_SetItem(m, pD, pE, pF)
	a = m.M
	if !(0 <= pG) {
		c = b
		d = Z
		e = 55
		goto a
	}
	h7 = 0
	v = m.Env.PySet_New(m, h7)
	a = m.M
	if v == 0 {
		c = b
		d = Z
		e = 59
		goto a
	}
	bP = 59
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[175])))
	pJ = m.Env.PySet_Add(m, v, pI)
	a = m.M
	if pJ < 0 {
		ar = v
		as = bP
		at = h7
		goto j
	}
	h8 = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[176])))
	pM = m.Env.PySet_Add(m, v, pL)
	a = m.M
	if pM < h8 {
		ar = v
		as = bP
		at = h8
		goto j
	}
	h9 = 0
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[177])))
	pP = m.Env.PySet_Add(m, v, pO)
	a = m.M
	if pP < h9 {
		ar = v
		as = bP
		at = h9
		goto j
	}
	ia = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[178])))
	pS = m.Env.PySet_Add(m, v, pR)
	a = m.M
	if pS < ia {
		ar = v
		as = bP
		at = ia
		goto j
	}
	dr = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[179])))
	pV = m.Env.PySet_Add(m, v, pU)
	a = m.M
	if pV < dr {
		ar = v
		as = bP
		at = dr
		goto j
	}
	pW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pX = m.G45
	if pW != pX {
		goto b2
	}
	ib = *(*int32)(unsafe.Add(a, uint32(v)))
	if ib <= 1073741823 {
		goto b3
	}
	aI = v
q:
	dt = 0
	ig = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[87])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[180])))
	p1 = m.Env.PyDict_SetItem(m, pZ, p0, aI)
	a = m.M
	if dt <= p1 {
		goto b4
	}
	ao = 57
	ap = aI
	aq = dt
	goto i
aM:
	if 1073741823 < ds {
		aI = cE
		goto q
	}
	ie = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ie
	if ie != 0 {
		aI = cE
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aI = cE
	goto q
b2:
	id = m.Env.PyFrozenSet_New(m, v)
	a = m.M
	if id != 0 {
		goto b5
	}
	ar = v
	as = 57
	at = dr
	goto j
b3:
	ic = ib + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ic
	ds = ic
	cE = v
	goto aM
b5:
	pY = *(*int32)(unsafe.Add(a, uint32(v)))
	ds = pY
	cE = id
	goto aM
b4:
	ih = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ih {
		goto aN
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ii
	if ii != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aN:
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[157])))
	aS = Fn7822(m, p3)
	a = m.M
	if aS == 0 {
		c = b
		d = Z
		e = 68
		goto a
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[162])))
	bC = Fn7822(m, p5)
	a = m.M
	if bC == 0 {
		ao = 68
		ap = aS
		aq = dt
		goto i
	}
	bD = Fn7823(m, aS, bC)
	a = m.M
	if bD == 0 {
		g = bC
		h = 68
		i = aS
		j = 0
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ij {
		goto aO
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ik
	if ik != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aO:
	il = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < il {
		goto aP
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = im
	if im != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == 0 {
		in = 0
		G = 68
		H = in
		I = bD
		J = in
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < io {
		goto aQ
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ip
	if ip != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aQ:
	iq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iq {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iq + 1
b6:
	cF = 68
	u = Fn7824(m, E)
	a = m.M
	if u == 0 {
		ir = 0
		N = E
		P = cF
		Q = ir
		R = ir
		S = E
		goto h
	}
	is = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < is {
		goto aR
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = it
	if it != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	w = Fn7825(m, u)
	a = m.M
	if w == 0 {
		g = E
		h = cF
		i = u
		j = 0
		goto b
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[181])))
	p6 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[182])))
	s = Fn7826(m, w, u, iv, iv, p6, 0)
	a = m.M
	if s == 0 {
		N = E
		P = cF
		Q = u
		R = 0
		S = w
		goto h
	}
	if u == E {
		goto b7
	}
	p7 = m.G1
	p8 = m.Env.PyDict_SetItemString(m, s, p7+88616, E)
	a = m.M
	if p8 < 0 {
		N = E
		P = cF
		Q = u
		R = s
		S = w
		goto h
	}
b7:
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		goto aS
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		k = 69
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	cG = 69
	iy = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[183])))
	qa = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[162])))
	qb = m.Env.PyDict_SetItem(m, X, p9, qa)
	a = m.M
	if qb < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	iz = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[184])))
	qd = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[185])))
	qe = m.Env.PyDict_SetItem(m, X, qc, qd)
	a = m.M
	if qe < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	iA = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[186])))
	qg = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[187])))
	qh = m.Env.PyDict_SetItem(m, X, qf, qg)
	a = m.M
	if qh < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	bQ = m.G1
	du = 0
	qi = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[188])))
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[182])))
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[87])))
	ql = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[189])))
	av = Fn7827(m, bQ+832432, du, qi, du, qj, qk, ql)
	a = m.M
	if av == du {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	qm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = X
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bR + 1
	if bR == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	qn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qo = m.G9
	qp = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[190])))
	if qn != qo {
		goto b8
	}
	qq = m.Env.PyDict_SetItem(m, s, iB, av)
	a = m.M
	iC = qq
b9:
	if 0 <= iC {
		goto ca
	}
	k = 69
	l = u
	n = s
	o = w
	p = av
	goto c
b8:
	qr = m.Env.PyObject_SetItem(m, s, iB, av)
	a = m.M
	iC = qr
	goto b9
ca:
	iD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iD {
		goto aT
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iE
	if iE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aT:
	cH = 78
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		k = cH
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	iF = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[183])))
	qt = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[162])))
	qu = m.Env.PyDict_SetItem(m, aa, qs, qt)
	a = m.M
	if qu < 0 {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	iG = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[186])))
	qw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[191])))
	qx = m.Env.PyDict_SetItem(m, aa, qv, qw)
	a = m.M
	if qx < 0 {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	bS = m.G1
	dv = 0
	qy = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[192])))
	qz = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[182])))
	qA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[87])))
	qB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[193])))
	aw = Fn7827(m, bS+832448, dv, qy, dv, qz, qA, qB)
	a = m.M
	if aw == dv {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = aa
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bT {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT + 1
	if bT == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	qD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qE = m.G9
	qF = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[194])))
	if qD != qE {
		goto cb
	}
	qG = m.Env.PyDict_SetItem(m, s, iH, aw)
	a = m.M
	iI = qG
cc:
	if 0 <= iI {
		goto cd
	}
	N = aw
	P = 78
	Q = u
	R = s
	S = w
	goto h
cb:
	qH = m.Env.PyObject_SetItem(m, s, iH, aw)
	a = m.M
	iI = qH
	goto cc
cd:
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iJ {
		goto aU
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iK
	if iK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aU:
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[181])))
	aT = Fn7828(m, w, qJ, u, s)
	a = m.M
	if aT == 0 {
		k = 68
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	qK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	iL = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[87])))
	qM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[181])))
	qN = m.Env.PyDict_SetItem(m, qL, qM, aT)
	a = m.M
	if !(0 <= qN) {
		N = aT
		P = 68
		Q = u
		R = s
		S = w
		goto h
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iM {
		goto aV
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iN
	if iN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aV:
	iO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iO {
		goto aW
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iP
	if iP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aW:
	iQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iQ {
		goto aX
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iR
	if iR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iS {
		goto aY
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iT
	if iT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aY:
	iU = 82
	aU = 1
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[181])))
	bU = Fn7822(m, qP)
	a = m.M
	if bU == 0 {
		c = b
		d = aU
		e = iU
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bE = Fn7829(m, bU, b+52, -2147483648)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iV {
		goto aZ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iW
	if iW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aZ:
	if bE == 0 {
		c = b
		d = aU
		e = iU
		goto a
	}
	iX = 0
	iY = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[87])))
	qR = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[195])))
	qS = m.Env.PyDict_SetItem(m, qQ, qR, bE)
	a = m.M
	if !(iX <= qS) {
		ao = 82
		ap = bE
		aq = iX
		goto i
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iZ {
		goto a0
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = i0
	if i0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a0:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		c = b
		d = aU
		e = 85
		goto a
	}
	i1 = 0
	dw = 85
	i2 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[196])))
	qU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[127])))
	qV = m.Env.PyDict_SetItem(m, ab, qT, qU)
	a = m.M
	if qV < i1 {
		ao = dw
		ap = ab
		aq = i1
		goto i
	}
	i3 = 0
	i4 = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[186])))
	qX = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[197])))
	qY = m.Env.PyDict_SetItem(m, ab, qW, qX)
	a = m.M
	if qY < i3 {
		ao = dw
		ap = ab
		aq = i3
		goto i
	}
	cI = 0
	bV = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[198])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[182])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[87])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[199])))
	aJ = Fn7827(m, bV+832464, cI, qZ, cI, q0, q1, q2)
	a = m.M
	if aJ == cI {
		ao = dw
		ap = ab
		aq = cI
		goto i
	}
	q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = ab
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW + 1
	if bW == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW
	if bW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	i5 = 0
	i6 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[87])))
	q5 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[198])))
	q6 = m.Env.PyDict_SetItem(m, q4, q5, aJ)
	a = m.M
	if !(i5 <= q6) {
		A = b
		B = 85
		C = aJ
		D = i5
		goto f
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i7 {
		goto a1
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i8
	if i8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a1:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		c = b
		d = aU
		e = 100
		goto a
	}
	i9 = 0
	cJ = 100
	ja = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[200])))
	q8 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[167])))
	q9 = m.Env.PyDict_SetItem(m, Y, q7, q8)
	a = m.M
	if q9 < i9 {
		A = b
		B = cJ
		C = Y
		D = i9
		goto f
	}
	jb = 0
	jc = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[201])))
	rb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[202])))
	rc = m.Env.PyDict_SetItem(m, Y, ra, rb)
	a = m.M
	if rc < jb {
		A = b
		B = cJ
		C = Y
		D = jb
		goto f
	}
	jd = 0
	je = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[186])))
	re = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[203])))
	rf = m.Env.PyDict_SetItem(m, Y, rd, re)
	a = m.M
	if rf < jd {
		A = b
		B = cJ
		C = Y
		D = jd
		goto f
	}
	cK = 0
	bX = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[204])))
	rh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[182])))
	ri = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[87])))
	rj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[205])))
	aK = Fn7827(m, bX+832480, cK, rg, cK, rh, ri, rj)
	a = m.M
	if aK == cK {
		A = b
		B = cJ
		C = Y
		D = cK
		goto f
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = Y
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY + 1
	if bY == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	jf = 0
	jg = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[87])))
	rm = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[204])))
	rn = m.Env.PyDict_SetItem(m, rl, rm, aK)
	a = m.M
	if !(jf <= rn) {
		ao = 100
		ap = aK
		aq = jf
		goto i
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jh {
		goto a2
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ji
	if ji != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a2:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		c = b
		d = aU
		e = 129
		goto a
	}
	jj = 0
	dx = 129
	jk = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[200])))
	rp = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[167])))
	rq = m.Env.PyDict_SetItem(m, ac, ro, rp)
	a = m.M
	if rq < jj {
		ao = dx
		ap = ac
		aq = jj
		goto i
	}
	jl = 0
	jm = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[186])))
	rs = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[206])))
	rt = m.Env.PyDict_SetItem(m, ac, rr, rs)
	a = m.M
	if rt < jl {
		ao = dx
		ap = ac
		aq = jl
		goto i
	}
	cL = 0
	bZ = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[207])))
	rv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[182])))
	rw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[87])))
	rx = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[208])))
	aL = Fn7827(m, bZ+832496, cL, ru, cL, rv, rw, rx)
	a = m.M
	if aL == cL {
		ao = dx
		ap = ac
		aq = cL
		goto i
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ac
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0 + 1
	if b0 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	jn = 0
	jo = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[87])))
	rA = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[207])))
	rB = m.Env.PyDict_SetItem(m, rz, rA, aL)
	a = m.M
	if !(jn <= rB) {
		A = b
		B = 129
		C = aL
		D = jn
		goto f
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto a3
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	jr = 0
	cM = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[90])))
	js = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[209])))
	rD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[182])))
	rE = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[210])))
	t = Fn7826(m, jr, rC, js, js, rD, rE)
	a = m.M
	if t == 0 {
		c = b
		d = aU
		e = 156
		goto a
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		A = b
		B = 159
		C = t
		D = jr
		goto f
	}
	jt = 0
	dy = 159
	ju = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[211])))
	rG = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[164])))
	rH = m.Env.PyDict_SetItem(m, ad, rF, rG)
	a = m.M
	if !(jt <= rH) {
		k = dy
		l = ad
		n = t
		o = jt
		p = 0
		goto c
	}
	jv = 0
	jw = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[186])))
	rJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[203])))
	rK = m.Env.PyDict_SetItem(m, ad, rI, rJ)
	a = m.M
	if !(jv <= rK) {
		k = dy
		l = ad
		n = t
		o = jv
		p = 0
		goto c
	}
	dz = 0
	b1 = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[212])))
	rM = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[182])))
	rN = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[87])))
	rO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[213])))
	ax = Fn7827(m, b1+832512, dz, rL, dz, rM, rN, rO)
	a = m.M
	if ax == 0 {
		k = dy
		l = ad
		n = t
		o = 0
		p = dz
		goto c
	}
	rP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = ad
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2 + 1
	if b2 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	rQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rR = m.G9
	rS = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[214])))
	if rQ != rR {
		goto ce
	}
	rT = m.Env.PyDict_SetItem(m, t, jx, ax)
	a = m.M
	jy = rT
cf:
	jz = 0
	if jz <= jy {
		goto cg
	}
	G = 159
	H = t
	I = ax
	J = jz
	goto g
ce:
	rU = m.Env.PyObject_SetItem(m, t, jx, ax)
	a = m.M
	jy = rU
	goto cf
cg:
	jA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jA {
		goto a4
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jB
	if jB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a4:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		A = b
		B = 162
		C = t
		D = 0
		goto f
	}
	jC = 0
	b3 = 162
	jD = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[200])))
	rW = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[167])))
	rX = m.Env.PyDict_SetItem(m, L, rV, rW)
	a = m.M
	if rX < jC {
		G = b3
		H = t
		I = L
		J = jC
		goto g
	}
	jE = 0
	jF = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[215])))
	rZ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[166])))
	r0 = m.Env.PyDict_SetItem(m, L, rY, rZ)
	a = m.M
	if r0 < jE {
		G = b3
		H = t
		I = L
		J = jE
		goto g
	}
	jG = 0
	jH = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[216])))
	r2 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[169])))
	r3 = m.Env.PyDict_SetItem(m, L, r1, r2)
	a = m.M
	if r3 < jG {
		G = b3
		H = t
		I = L
		J = jG
		goto g
	}
	jI = 0
	jJ = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[186])))
	r5 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[203])))
	r6 = m.Env.PyDict_SetItem(m, L, r4, r5)
	a = m.M
	if r6 < jI {
		G = b3
		H = t
		I = L
		J = jI
		goto g
	}
	dA = 0
	b4 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[217])))
	r8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[182])))
	r9 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[87])))
	sa = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[218])))
	ay = Fn7827(m, b4+832528, 8, r7, dA, r8, r9, sa)
	a = m.M
	if ay == dA {
		G = b3
		H = t
		I = L
		J = dA
		goto g
	}
	sb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = L
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b5 + 1
	if b5 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	sc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sd = m.G9
	se = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[219])))
	if sc != sd {
		goto ch
	}
	sf = m.Env.PyDict_SetItem(m, t, jK, ay)
	a = m.M
	jL = sf
ci:
	jM = 0
	if jM <= jL {
		goto cj
	}
	k = 162
	l = ay
	n = t
	o = jM
	p = 0
	goto c
ch:
	sg = m.Env.PyObject_SetItem(m, t, jK, ay)
	a = m.M
	jL = sg
	goto ci
cj:
	jN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jN {
		goto a5
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jO
	if jO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a5:
	jP = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[90])))
	si = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[209])))
	sj = m.G8
	aV = Fn7828(m, sj, si, sh, t)
	a = m.M
	if aV == 0 {
		A = b
		B = 156
		C = t
		D = 0
		goto f
	}
	sk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	jQ = 0
	jR = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[87])))
	sm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[209])))
	sn = m.Env.PyDict_SetItem(m, sl, sm, aV)
	a = m.M
	if !(jQ <= sn) {
		k = 156
		l = aV
		n = t
		o = jQ
		p = 0
		goto c
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jS {
		goto a6
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jT
	if jT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a6:
	jU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jU {
		goto a7
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jV
	if jV != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a7:
	dB = 0
	dC = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[90])))
	jW = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[220])))
	sp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[182])))
	f = Fn7826(m, dB, so, jW, jW, sp, dB)
	a = m.M
	if f == 0 {
		c = b
		d = aU
		e = 170
		goto a
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		A = b
		B = 171
		C = f
		D = dB
		goto f
	}
	jX = 0
	dD = 171
	jY = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[221])))
	sr = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[138])))
	ss = m.Env.PyDict_SetItem(m, ae, sq, sr)
	a = m.M
	if !(jX <= ss) {
		k = dD
		l = ae
		n = f
		o = jX
		p = 0
		goto c
	}
	jZ = 0
	j0 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[186])))
	su = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[203])))
	sv = m.Env.PyDict_SetItem(m, ae, st, su)
	a = m.M
	if !(jZ <= sv) {
		k = dD
		l = ae
		n = f
		o = jZ
		p = 0
		goto c
	}
	dE = 0
	b6 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[222])))
	sx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[182])))
	sy = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[87])))
	sz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[223])))
	az = Fn7827(m, b6+832544, dE, sw, dE, sx, sy, sz)
	a = m.M
	if az == 0 {
		k = dD
		l = ae
		n = f
		o = 0
		p = dE
		goto c
	}
	sA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ae
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7 + 1
	if b7 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	sB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sC = m.G9
	sD = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[214])))
	if sB != sC {
		goto ck
	}
	sE = m.Env.PyDict_SetItem(m, f, j1, az)
	a = m.M
	j2 = sE
cl:
	j3 = 0
	if j3 <= j2 {
		goto cm
	}
	G = 171
	H = f
	I = az
	J = j3
	goto g
ck:
	sF = m.Env.PyObject_SetItem(m, f, j1, az)
	a = m.M
	j2 = sF
	goto cl
cm:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto a8
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		A = b
		B = 187
		C = f
		D = 0
		goto f
	}
	j6 = 0
	j7 = 187
	j8 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[186])))
	sH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[197])))
	sI = m.Env.PyDict_SetItem(m, aA, sG, sH)
	a = m.M
	if sI < j6 {
		G = j7
		H = f
		I = aA
		J = j6
		goto g
	}
	cN = 0
	b8 = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[224])))
	sK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[182])))
	sL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[87])))
	sM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[225])))
	aB = Fn7827(m, b8+832560, cN, sJ, cN, sK, sL, sM)
	a = m.M
	if aB == cN {
		G = j7
		H = f
		I = aA
		J = cN
		goto g
	}
	sN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aA
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
	if b9 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9
	if b9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	sO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sP = m.G9
	sQ = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[226])))
	if sO != sP {
		goto cn
	}
	sR = m.Env.PyDict_SetItem(m, f, j9, aB)
	a = m.M
	ka = sR
co:
	kb = 0
	if kb <= ka {
		goto cp
	}
	k = 187
	l = aB
	n = f
	o = kb
	p = 0
	goto c
cn:
	sS = m.Env.PyObject_SetItem(m, f, j9, aB)
	a = m.M
	ka = sS
	goto co
cp:
	kc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kc {
		goto a9
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kd
	if kd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a9:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		A = b
		B = 213
		C = f
		D = 0
		goto f
	}
	ke = 0
	kf = 213
	kg = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[186])))
	sU = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[227])))
	sV = m.Env.PyDict_SetItem(m, aC, sT, sU)
	a = m.M
	if !(ke <= sV) {
		k = kf
		l = aC
		n = f
		o = ke
		p = 0
		goto c
	}
	dF = 0
	ca = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[228])))
	sX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[182])))
	sY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[87])))
	sZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[229])))
	aD = Fn7827(m, ca+832576, dF, sW, dF, sX, sY, sZ)
	a = m.M
	if aD == 0 {
		k = kf
		l = aC
		n = f
		o = 0
		p = dF
		goto c
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aC
	cb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cb {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cb + 1
	if cb == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cb
	if cb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	s1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s2 = m.G9
	s3 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[230])))
	if s1 != s2 {
		goto cq
	}
	s4 = m.Env.PyDict_SetItem(m, f, kh, aD)
	a = m.M
	ki = s4
cr:
	kj = 0
	if kj <= ki {
		goto cs
	}
	G = 213
	H = f
	I = aD
	J = kj
	goto g
cq:
	s5 = m.Env.PyObject_SetItem(m, f, kh, aD)
	a = m.M
	ki = s5
	goto cr
cs:
	kk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kk {
		goto ba
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kl
	if kl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ba:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		A = b
		B = 232
		C = f
		D = 0
		goto f
	}
	km = 0
	dG = 232
	kn = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[231])))
	s7 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[232])))
	s8 = m.Env.PyDict_SetItem(m, af, s6, s7)
	a = m.M
	if s8 < km {
		G = dG
		H = f
		I = af
		J = km
		goto g
	}
	ko = 0
	kp = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[186])))
	ta = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[233])))
	tb = m.Env.PyDict_SetItem(m, af, s9, ta)
	a = m.M
	if tb < ko {
		G = dG
		H = f
		I = af
		J = ko
		goto g
	}
	cO = 0
	cc = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[234])))
	td = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[182])))
	te = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[87])))
	tf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[235])))
	aE = Fn7827(m, cc+832592, cO, tc, cO, td, te, tf)
	a = m.M
	if aE == cO {
		G = dG
		H = f
		I = af
		J = cO
		goto g
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = af
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cd + 1
	if cd == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	th = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ti = m.G9
	tj = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[236])))
	if th != ti {
		goto ct
	}
	tk = m.Env.PyDict_SetItem(m, f, kq, aE)
	a = m.M
	kr = tk
cu:
	ks = 0
	if ks <= kr {
		goto cv
	}
	k = 232
	l = aE
	n = f
	o = ks
	p = 0
	goto c
ct:
	tl = m.Env.PyObject_SetItem(m, f, kq, aE)
	a = m.M
	kr = tl
	goto cu
cv:
	kt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kt {
		goto bb
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ku
	if ku != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bb:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		A = b
		B = 241
		C = f
		D = 0
		goto f
	}
	dH = 0
	aF = 241
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[237])))
	to = m.G14
	tp = m.Env.PyDict_SetItem(m, F, tn, to)
	a = m.M
	if !(dH <= tp) {
		k = aF
		l = F
		n = f
		o = dH
		p = 0
		goto c
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		k = aF
		l = F
		n = f
		o = dH
		p = 0
		goto c
	}
	kv = 0
	kw = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[211])))
	tr = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[164])))
	ts = m.Env.PyDict_SetItem(m, y, tq, tr)
	a = m.M
	if !(kv <= ts) {
		k = aF
		l = F
		n = f
		o = y
		p = kv
		goto c
	}
	kx = 0
	ky = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[200])))
	tu = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[167])))
	tv = m.Env.PyDict_SetItem(m, y, tt, tu)
	a = m.M
	if !(kx <= tv) {
		k = aF
		l = F
		n = f
		o = y
		p = kx
		goto c
	}
	kz = 0
	kA = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[215])))
	tx = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[166])))
	ty = m.Env.PyDict_SetItem(m, y, tw, tx)
	a = m.M
	if !(kz <= ty) {
		k = aF
		l = F
		n = f
		o = y
		p = kz
		goto c
	}
	kB = 0
	kC = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[216])))
	tA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[169])))
	tB = m.Env.PyDict_SetItem(m, y, tz, tA)
	a = m.M
	if !(kB <= tB) {
		k = aF
		l = F
		n = f
		o = y
		p = kB
		goto c
	}
	kD = 0
	kE = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[237])))
	tD = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[197])))
	tE = m.Env.PyDict_SetItem(m, y, tC, tD)
	a = m.M
	if !(kD <= tE) {
		k = aF
		l = F
		n = f
		o = y
		p = kD
		goto c
	}
	kF = 0
	kG = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[186])))
	tG = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[203])))
	tH = m.Env.PyDict_SetItem(m, y, tF, tG)
	a = m.M
	if !(kF <= tH) {
		k = aF
		l = F
		n = f
		o = y
		p = kF
		goto c
	}
	kH = 0
	ce = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[238])))
	tJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[182])))
	tK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[87])))
	tL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[239])))
	an = Fn7827(m, ce+832608, 8, tI, kH, tJ, tK, tL)
	a = m.M
	if an == 0 {
		k = aF
		l = F
		n = f
		o = y
		p = kH
		goto c
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = F
	kI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = kI + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = y
	kJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kJ + 1
cx:
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kK {
		goto bc
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kL
	if kL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	kM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kM {
		goto bd
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kN
	if kN != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bd:
	tN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	tO = m.G9
	tP = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[219])))
	if tN != tO {
		goto cy
	}
	tQ = m.Env.PyDict_SetItem(m, f, kO, an)
	a = m.M
	kP = tQ
cz:
	kQ = 0
	if kQ <= kP {
		goto cA
	}
	N = an
	P = 241
	Q = 0
	R = f
	S = kQ
	goto h
cy:
	tR = m.Env.PyObject_SetItem(m, f, kO, an)
	a = m.M
	kP = tR
	goto cz
cA:
	kR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kR {
		goto be
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kS
	if kS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	kT = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[90])))
	tT = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[220])))
	tU = m.G8
	aW = Fn7828(m, tU, tT, tS, f)
	a = m.M
	if aW == 0 {
		A = b
		B = 170
		C = f
		D = 0
		goto f
	}
	tV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	kU = 0
	kV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[87])))
	tX = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[220])))
	tY = m.Env.PyDict_SetItem(m, tW, tX, aW)
	a = m.M
	if !(kU <= tY) {
		N = aW
		P = 170
		Q = 0
		R = f
		S = kU
		goto h
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kW {
		goto bf
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kX
	if kX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bf:
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kY {
		goto bg
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kZ
	if kZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bg:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		goto e
	}
	k0 = 0
	k1 = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[87])))
	t0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[240])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, bF)
	a = m.M
	if !(k0 <= t1) {
		A = b
		B = 1
		C = bF
		D = k0
		goto f
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k2 {
		aG = b
		goto k
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = k3
	if k3 != 0 {
		aG = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aG = b
	goto k
bl:
	t9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t9 != 0 {
		aG = c
		goto k
	}
	ua = m.G1
	ub = m.G3
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	m.Env.PyErr_SetString(m, uc, ua+56191)
	a = m.M
	aG = c
	goto k
bn:
	lp = 0
	goto bo
}
