//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p32"
	"unsafe"
)

func Fn1334(m *base.Module, l0 int32) int32 {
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
	c = Fn1001(m, o0, cc, cd)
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
	Fn1009(m, oJ+44765, fS, oJ+2354)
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
	oV = m.G8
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
	dH = Fn1012(m, dG)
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
	o3 = m.G33
	if l0 == o3 {
		goto as
	}
	o4 = m.G34
	if l0 == o4 {
		goto as
	}
	o5 = m.G5
	if l0 != o5 {
		goto cw
	}
as:
	o6 = m.G33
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
	X = Fn1176(m, l0, cf, cf)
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
	uS = m.G26
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	if n6 != 0 {
		goto cF
	}
	oa = 43224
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
	uv = Fn1001(m, bW, ns, nt)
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
	uw = m.G16
	if nz == uw {
		goto cK
	}
	ux = m.G22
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
	pV = m.G33
	if d == pV {
		goto aO
	}
	pW = m.G34
	if d == pW {
		goto aO
	}
	pX = m.G5
	if d != pX {
		goto cO
	}
aO:
	pY = m.G33
	hk = base.B2i32(d == pY)
cP:
	if hk != 0 {
		goto cQ
	}
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[3])))
	Z = Fn998(m, p0)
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
	Fn975(m, cj)
	a = m.M
	if aa == d0 {
		goto au
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p8 = m.G15
	if hq == p8 {
		goto aQ
	}
	p9 = m.G5
	if aa == p9 {
		goto aQ
	}
	hr = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hr + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qa
	qb = m.G26
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_Format(m, qc, hr+26051, b)
	a = m.M
	goto au
cy:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto aR
	}
	pc = m.G8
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
	dN = Fn1012(m, dM)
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
	ps = Fn1001(m, a7, gD, gE)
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
	pu = m.G16
	if gJ == pu {
		goto c0
	}
	pv = m.G22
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
	pl = m.G8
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
	dQ = Fn1012(m, dP)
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
	pK = Fn1263(m)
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
	py = m.G39
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_Format(m, pz, px+98481, b+272)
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
	gR = 26280
de:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gQ + gR
	pD = m.G39
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, gQ+49410, b+288)
	a = m.M
	pG = m.G5
	o = l0
	p = dT
	q = c
	r = an
	s = pG
	goto b
dd:
	gR = 99017
	goto de
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gZ
	g6 = m.G1
	if aC != 0 {
		goto df
	}
	g7 = 26280
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g6 + g7
	pO = m.G39
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = m.Env.PyErr_Format(m, pP, g6+49410, b+304)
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
	pM = Fn1266(m, pL, 2)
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
	g7 = 99017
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
	t = Fn1176(m, d, cl, cl)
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
	qg = Fn1001(m, bi, hw, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = qg
	Fn975(m, d2)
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
	Fn1044(m, hE, d3, d3)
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
	qj = m.G15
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
	hQ = Fn1191(m, qt)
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
	qK = Fn1001(m, bo, ia, h9)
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
	qL = m.G16
	if ig == qL {
		goto dL
	}
	qM = m.G22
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
	rS = m.G34
	rT = m.G33
	kf = base.B2i32(f == rT) | (base.B2i32(f == rS) | base.B2i32(f == rR))
	if kf != 1 {
		goto dP
	}
	rU = m.G33
	ki = base.B2i32(f == rU)
dQ:
	if ki == 0 {
		goto bf
	}
	cJ = 0
	x = Fn1176(m, f, cJ, cJ)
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
	ah = Fn998(m, sa)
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
	sj = Fn1001(m, as, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn975(m, sk)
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
	Fn1044(m, kH, eL, eL)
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
	qx = m.G8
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
	d8 = Fn1012(m, d7)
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
	qF = m.G8
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_GivenExceptionMatches(m, h4, qG)
	a = m.M
	if qH != 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	goto c
bo:
	ed = Fn1012(m, ec)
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
	qW = Fn1263(m)
	a = m.M
	if qW != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iv
	iy = m.G1
	if O != 0 {
		goto eb
	}
	iz = 26280
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy + iz
	qX = m.G39
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, iy+49410, b+192)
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
	qP = m.G39
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_Format(m, qQ, qO+98481, b+160)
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
	io = 26280
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = in + io
	qS = m.G39
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, in+49410, b+176)
	a = m.M
	goto c
eg:
	io = 99017
	goto eh
d9:
	q0 = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	q1 = Fn1266(m, q0, 2)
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
	iz = 99017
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
	q4 = m.G8
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_GivenExceptionMatches(m, iV, q5)
	a = m.M
	if q6 == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iW = Fn1012(m, el)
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
	rg = m.G30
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
	rm = m.G30
	if aF == rm {
		bw = cv
		goto k
	}
	goto j
em:
	cz = m.G1
	Fn1009(m, cz+44765, 1667, cz+2354)
	a = m.M
	Fn1169(m, ac, b+324, b+316, b+320)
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
	w = Fn1001(m, bz, jv, ju)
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
	rs = m.G8
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, jo, rt)
	a = m.M
	if ru == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	jp = Fn1012(m, ey)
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
	rx = m.G16
	if jA == rx {
		goto eG
	}
	ry = m.G22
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
	Fn975(m, rK)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eH
	rL = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn975(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eH
	rM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn975(m, rM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eH
	Fn1268(m, ac, J, ap, K)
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
	rN = Fn1263(m)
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
	j5 = 26280
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j4 + j5
	rO = m.G39
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, j4+49410, b+144)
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
	rB = m.G39
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+98481, b+112)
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
	jI = 26280
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jH + jI
	rE = m.G39
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, jH+49410, b+128)
	a = m.M
	cC = eD
	goto t
eQ:
	jI = 99017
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
	rJ = Fn1266(m, rI, 2)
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
	j5 = 99017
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
	sq = m.G26
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	if kM != 0 {
		goto eV
	}
	kQ = 43224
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
	rX = m.G15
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
	kt = Fn1191(m, r7)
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
	sx = m.G22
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
	sC = m.G33
	k1 = base.B2i32(f == sC)
fh:
	if k1 == 0 {
		aS = k
		av = f
		goto w
	}
	cS = 0
	y = Fn1176(m, f, cS, cS)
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
	ai = Fn998(m, sW)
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
	aO = Fn1001(m, at, cX, cW)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn975(m, s5)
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
	s7 = Fn1254(m, s6, aO)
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
	aj = Fn1176(m, c, e0, e0)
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
	lB = Fn1190(m, td, te)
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
	e4 = Fn1176(m, c, e3, e3)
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
	th = m.G26
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_Format(m, ti, tg+9702, b+80)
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
	kQ = 9702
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
	sF = m.G15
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
	lc = Fn1191(m, sP)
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
	tn = m.G33
	if l == tn {
		goto bW
	}
	to = m.G34
	if l == to {
		goto bW
	}
	tp = m.G5
	if l != tp {
		goto fK
	}
bW:
	tq = m.G33
	lM = base.B2i32(l == tq)
fL:
	if lM == 0 {
		aS = n
		av = l
		goto w
	}
	cZ = 0
	u = Fn1176(m, l, cZ, cZ)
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
	tL = m.G22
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
	tX = m.G26
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_Format(m, tY, tW+62991, b+16)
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
	tt = m.G15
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
	lW = Fn1191(m, tD)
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
	tH = m.G8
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
	fa = Fn1012(m, e9)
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
	tS = m.G8
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.Env.PyErr_GivenExceptionMatches(m, me, tT)
	a = m.M
	if tU == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f9:
	mf = Fn1012(m, fd)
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
	t4 = Fn1001(m, bS, mo, mn)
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
	t5 = m.G16
	if mv == t5 {
		goto gc
	}
	t6 = m.G22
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
	uk = m.G22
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
	m3 = 26280
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m2 + m3
	up = m.G39
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = m.Env.PyErr_Format(m, uq, m2+49410, b+64)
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
	ug = Fn1263(m)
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
	t9 = m.G39
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, t8+98481, b+32)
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
	mD = 26280
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC + mD
	uc = m.G39
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_Format(m, ud, mC+49410, b+48)
	a = m.M
	g = n
	h = bT
	i = l
	j = fk
	goto a
gu:
	mD = 99017
	goto gv
gq:
	mP = 0
	uh = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	ui = Fn1266(m, uh, 2)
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
	m3 = 99017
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
	uH = Fn1263(m)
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
	nT = 26280
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nS + nT
	uI = m.G39
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, nS+49410, b+256)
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
	uA = m.G39
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_Format(m, uB, uz+98481, b+224)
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
	nH = 26280
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nG + nH
	uD = m.G39
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = m.Env.PyErr_Format(m, uE, nG+49410, b+240)
	a = m.M
	o = d
	p = fA
	q = c
	r = aw
	s = e
	goto b
gH:
	nH = 99017
	goto gI
gB:
	nU = 0
	uL = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	uM = Fn1266(m, uL, 2)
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
	nT = 99017
	goto gD
az:
	uY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uZ = m.G22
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
	oa = 9702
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
func Fn1398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n9, b, f1, oa, ob, oc, od, oe, f2, f3, ej, f4, of, og, oh, oi int32
	var f5, oj, ek, ok, cT, f6, f7, ol, om, on, f8, T, aW, cU, cV, f9 int32
	var el, oo, ga, cW, op, bT, gb, gc, gd, ge, gf, em, ad, gg, gh, oq int32
	var or, en, eo, gi, gj, gk, gl, cX, bU, gm, gn, ae, gp, gq, ep, gr int32
	var gs, eq, gt, gu, er, os, ot, gv, gw, gx, ou, es, dQ, gy, aj, gz int32
	var gA, aO, et, gB, eu, ov, gC, gD, cY, ow, bV, gE, gF, gG, gH, gI int32
	var ox, gJ, gK, gL, cZ, gM, gN, ev, oy, oz, oA, oB, oC, oD, oE, oF int32
	var oG, oH, dR, gO, X, gP, dS, gQ, gR, oI, ew, oJ, c0, gS, gT, oK int32
	var oL, oM, gU, bW, oN, oO, bX, gV, gW, gX, gY, gZ, g0, g1, ex, ey int32
	var g2, g3, aP, dT, g4, ez, oP, g5, eA, c1, g6, c2, g7, g8, oQ, R int32
	var g9, ha, hb, hc, aX, hd, eB, he, eC, oR, c3, hf, c4, hg, hh, oS int32
	var aY, hi, hj, hk, hl, oT, oU, oV, oW, hm, hn, eD, bY, eE, ho, oX int32
	var eF, oY, c5, hp, hq, oZ, o0, o1, hr, eG, o2, o3, o4, o5, o6, o7 int32
	var o8, o9, pa, pb, hs, c6, ht, hu, eH, eI, Y, hv, hw, hx, hy, hz int32
	var aZ, ak, eJ, hA, hB, hC, pc, pd, pe, pf, pg, hD, ph, pi, aQ, hE int32
	var hF, hG, hH, bZ, dU, hI, hJ, hK, Z, pj, pk, hL, pl, dV, eK, hM int32
	var hN, hO, hP, hQ, c7, hR, eL, eM, eN, pm, pn, hS, hT, po, pp, pq int32
	var pr, eO, hU, ps, pt, aR, hV, hW, eP, hX, pu, eQ, pv, c8, hY, hZ int32
	var pw, px, py, h0, aG, pz, pA, eR, eS, h1, h2, h3, h4, c9, b0, h5 int32
	var h6, pB, h7, h8, h9, ia, eT, aH, pC, pD, ib, dW, ic, pE, id, pF int32
	var pG, pH, eU, dX, ie, ig, ih, ii, b1, b2, ij, ik, eV, pI, il, im int32
	var in, io, aS, aT, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, eW, da, b3, iC, iD, iE, iF, eX, pJ, af, iG, iH, iI, dY, iJ int32
	var iK, iL, iM, eY, eZ, e0, e1, Q, c, d, pK, e2, iN, pL, pM, aU int32
	var a0, iO, pN, e3, pO, db, iP, iQ, pP, pQ, pR, e4, dc, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, dd, i0, i1, i2, i3, e5, i4, i5, i6, pS int32
	var pT, pU, pV, pW, pX, pY, e6, i7, i8, U, f, pZ, b4, i9, ja, jb int32
	var jc, jd, ag, p0, de, p1, p2, e7, p3, p4, p5, p6, je, aI, p7, p8 int32
	var p9, qa, qb, e8, jf, jg, jh, ji, jj, jk, qc, e9, jl, qd, qe, g int32
	var fa, jm, jn, dZ, qf, qg, qh, qi, jo, qj, jp, b5, jq, qk, ql, jr int32
	var b6, al, fb, js, jt, ju, qm, qn, qo, qp, qq, qr, qs, qt, jv, jw int32
	var qu, a1, b7, ah, i, qv, jx, jy, qw, df, fc, jz, fd, jA, jB, jC int32
	var jD, dg, jE, fe, ff, fg, qx, qy, fh, jF, qz, qA, qB, qC, fi, jG int32
	var qD, qE, dh, jH, d0, di, jI, jJ, jK, fj, b8, qF, qG, aV, qH, jL int32
	var qI, jM, qJ, qK, aJ, a2, jN, jO, qL, qM, fk, fl, jP, jQ, jR, jS int32
	var fm, dj, jT, jU, qN, qO, jV, jW, jX, qP, b9, jY, fn, jZ, j0, e int32
	var dk, dl, G, D, I, dm, dn, qQ, qR, qS, j1, h, j, am, V, j2 int32
	var j3, j4, aa, fo, j5, j6, j7, ca, k, j8, j9, ka, kb, kc, l, kd int32
	var ke, aK, qT, qU, kf, kg, kh, qV, fp, qW, do, ki, kj, qX, qY, qZ int32
	var kk, aL, q0, q1, d1, fq, kl, km, kn, ko, dp, kp, kq, kr, S, d2 int32
	var ks, kt, ku, kv, fr, kw, kx, q2, q3, q4, q5, ky, kz, fs, q6, kA int32
	var kB, dq, q7, an, kC, kD, kE, kF, kG, q8, ft, q9, dr, kH, kI, ra int32
	var rb, rc, kJ, fu, a3, rd, kK, re, kL, rf, rg, aM, kM, kN, rh, ri int32
	var fv, fw, kO, kP, kQ, kR, cb, a4, kS, kT, rj, ds, kU, a5, kV, kW int32
	var fx, kX, kY, kZ, k0, k1, fy, fz, k2, k3, k4, k5, k6, k7, k8, cc int32
	var d3, k9, la, lb, lc, cd, ld, rk, rl, le, lf, E, H, F, lg, lh int32
	var li, rm, rn, ro, rp, rq, rr, rs, ai, lj, lk, ll, rt, fA, ru, dt int32
	var lm, ln, rv, rw, rx, lo, fB, ce, cf, lp, lq, lr, ls, ry, lt, lu int32
	var du, cg, lv, lw, fC, rz, dv, lx, dw, ly, lz, rA, W, lA, lB, lC int32
	var lD, rB, rC, rD, rE, lE, lF, rF, rG, rH, dx, lG, d4, lH, rI, rJ int32
	var rK, rL, lI, d5, lJ, lK, ch, lL, lM, lN, d6, lO, lP, rM, rN, rO int32
	var rP, rQ, lQ, lR, lS, a6, rR, lT, rS, lU, rT, rU, aN, lV, lW, rV int32
	var rW, fD, fE, lX, lY, lZ, l7, a7, ci, l8, l9, rX, dy, ma, cj, mb int32
	var mc, fF, md, me, mf, mg, mh, fG, fH, fI, mi, mj, mk, ml, ck, d7 int32
	var mm, mn, mo, mp, rY, rZ, mq, r0, r1, r2, r3, r4, cl, mr, ms, mt int32
	var r5, mu, mv, r6, r7, r8, r9, mw, mx, my, mz, mA, mB, mC, mD, mE int32
	var mF, mG, mH, mI, mJ, mK, fJ, mL, mM, sa, fK, mN, sb, sc, ab, sd int32
	var se, mO, d8, mP, sf, sg, sh, si, mQ, d9, mR, mS, mT, mU, cm, mV int32
	var mW, mX, ea, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, fL, dz, dA int32
	var dB, m8, m9, na, J, K, L, N, O, P, fM, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, dC, fN int32
	var fO, nl, nm, nn, no, np, nq, nr, ns, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, nt, eb, ec, ed, ee, ef, eg, eh, ao, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, nu, nv int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, nw, nx, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, f0, by, bz, bA, bB, ac, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ny, nz, p, q, r, o int32
	var s, t, u, v, w, n, x, y, z, A, B, C, ei, nA, nB, nC int32
	var nD, nE, dD, dE, dF, nF, nG, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int32
	var sj, sk, n7, n8 int64
	var sl float64
	_, _, _, _, _, _, _, _, _ = oC, oH, o6, pb, pg, pW, rq, rQ, r4
	n9 = m.G0
	b = n9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f1 + 1
co:
	oa = m.G5
	if l3 == oa {
		goto cp
	}
	ob = m.G33
	if l4 == ob {
		goto al
	}
	oc = m.G34
	if l4 == oc {
		goto al
	}
	od = m.G5
	if l4 != od {
		goto cq
	}
al:
	oe = m.G33
	f4 = base.B2i32(l4 == oe)
cr:
	if f4 != 0 {
		goto cs
	}
cp:
	of = m.G33
	if l6 == of {
		goto am
	}
	og = m.G34
	if l6 == og {
		goto am
	}
	oh = m.G5
	if l6 != oh {
		goto ct
	}
am:
	oi = m.G33
	gO = base.B2i32(l6 == oi)
cu:
	if gO == 0 {
		goto cv
	}
	X = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	gP = 3085
	if X != 0 {
		goto cw
	}
	dS = 0
	J = l0
	K = dS
	L = gP
	N = dS
	O = dS
	P = dS
b:
	fM = 0
	a8 = J
	a9 = fM
	ba = fM
	bb = K
	bc = L
	bd = N
	be = O
	bf = P
	bg = fM
h:
	nb = a8
	nc = a9
	nd = ba
	ne = bb
	nf = bc
	ng = bd
	nh = be
	ni = bf
	nj = bg
	nk = 0
cx:
	dC = 0
	p = nb
	q = nc
	r = nd
	o = b
	s = ne
	t = nf
	u = ng
	v = nh
	w = ni
	n = dC
	x = dC
	y = nj
	z = nk
	A = dC
	B = dC
	C = dC
a:
	ei = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if ei == 0 {
		goto z
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nA {
		goto z
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nB
	if nB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	nC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nC {
		goto A
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nD
	if nD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	nE = m.G1
	Fn1009(m, nE+5568, t, nE+2354)
	a = m.M
	dD = p
	dE = q
	dF = r
	nF = 0
	nG = o
	dG = s
	dH = u
	dI = v
	dJ = w
	dK = x
	dL = y
	dM = z
	dN = A
	dO = B
	dP = C
cy:
	if dG == 0 {
		goto B
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nH {
		goto B
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nI
	if nI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
B:
	if dH == 0 {
		goto C
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nJ {
		goto C
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nK
	if nK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
C:
	if dI == 0 {
		goto D
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nL {
		goto D
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nM
	if nM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	if dJ == 0 {
		goto E
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nN {
		goto E
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nO
	if nO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
E:
	if dF == 0 {
		goto F
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nP {
		goto F
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nQ
	if nQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
F:
	if dL == 0 {
		goto G
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nR {
		goto G
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nS
	if nS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
G:
	if dE == 0 {
		goto H
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nT {
		goto H
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nU
	if nU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
H:
	if dK == 0 {
		goto I
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nV {
		goto I
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nW
	if nW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
I:
	if dM == 0 {
		goto J
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nX {
		goto J
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nY
	if nY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
J:
	if dN == 0 {
		goto K
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nZ {
		goto K
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n0
	if n0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
K:
	if dO == 0 {
		goto L
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n1 {
		goto L
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n2
	if n2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
L:
	if dP == 0 {
		goto M
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < n3 {
		goto M
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = n4
	if n4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
M:
	if dD == 0 {
		goto N
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n5 {
		goto N
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n6
	if n6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
N:
	m.G0 = nG + 160
	return nF
i:
	ny = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ny {
		p = bC
		q = bD
		r = bE
		o = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		n = bM
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		goto a
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nz
	if nz != 0 {
		p = bC
		q = bD
		r = bE
		o = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		n = bM
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		goto a
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	p = bC
	q = bD
	r = bE
	o = bG
	s = bH
	t = bI
	u = bJ
	v = bK
	w = bL
	n = bM
	x = bN
	y = bO
	z = bP
	A = bQ
	B = bR
	C = bS
	goto a
e:
	ac = 0
	bC = by
	bD = ac
	bE = ac
	bF = bz
	bG = b
	bH = bA
	bI = bB
	bJ = ac
	bK = ac
	bL = ac
	bM = ac
	bN = ac
	bO = ac
	bP = ac
	bQ = ac
	bR = ac
	bS = ac
	goto i
j:
	f0 = 0
	if cG == f0 {
		p = cD
		q = cE
		r = cF
		o = cH
		s = cI
		t = cJ
		u = cK
		v = cL
		w = cM
		n = f0
		x = cN
		y = cO
		z = cP
		A = cQ
		B = cR
		C = cS
		goto a
	}
	bC = cD
	bD = cE
	bE = cF
	bF = cG
	bG = cH
	bH = cI
	bI = cJ
	bJ = cK
	bK = cL
	bL = cM
	bM = f0
	bN = cN
	bO = cO
	bP = cP
	bQ = cQ
	bR = cR
	bS = cS
	goto i
c:
	nw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nw {
		cD = ap
		cE = aq
		cF = ar
		cG = as
		cH = at
		cI = av
		cJ = aw
		cK = ax
		cL = ay
		cM = az
		cN = aA
		cO = aB
		cP = aC
		cQ = aD
		cR = aE
		cS = aF
		goto j
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nx
	if nx != 0 {
		cD = ap
		cE = aq
		cF = ar
		cG = as
		cH = at
		cI = av
		cJ = aw
		cK = ax
		cL = ay
		cM = az
		cN = aA
		cO = aB
		cP = aC
		cQ = aD
		cR = aE
		cS = aF
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	cD = ap
	cE = aq
	cF = ar
	cG = as
	cH = at
	cI = av
	cJ = aw
	cK = ax
	cL = ay
	cM = az
	cN = aA
	cO = aB
	cP = aC
	cQ = aD
	cR = aE
	cS = aF
	goto j
k:
	if cr == 0 {
		cD = cn
		cE = co
		cF = cp
		cG = cq
		cH = b
		cI = cs
		cJ = ct
		cK = cu
		cL = cv
		cM = cw
		cN = cx
		cO = cy
		cP = cz
		cQ = cA
		cR = cB
		cS = cC
		goto j
	}
	ap = cn
	aq = co
	ar = cp
	as = cq
	at = b
	au = cr
	av = cs
	aw = ct
	ax = cu
	ay = cv
	az = cw
	aA = cx
	aB = cy
	aC = cz
	aD = cA
	aE = cB
	aF = cC
	goto c
l:
	nu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nu {
		cn = bh
		co = bi
		cp = bj
		cq = bk
		cr = bl
		cs = bm
		ct = bn
		cu = bo
		cv = bp
		cw = bq
		cx = bs
		cy = bt
		cz = bu
		cA = bv
		cB = bw
		cC = bx
		goto k
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nv
	if nv != 0 {
		cn = bh
		co = bi
		cp = bj
		cq = bk
		cr = bl
		cs = bm
		ct = bn
		cu = bo
		cv = bp
		cw = bq
		cx = bs
		cy = bt
		cz = bu
		cA = bv
		cB = bw
		cC = bx
		goto k
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cn = bh
	co = bi
	cp = bj
	cq = bk
	cr = bl
	cs = bm
	ct = bn
	cu = bo
	cv = bp
	cw = bq
	cx = bs
	cy = bt
	cz = bu
	cA = bv
	cB = bw
	cC = bx
	goto k
n:
	ao = 0
	bh = eb
	bi = ao
	bj = ao
	bk = ao
	bl = ao
	bm = ec
	bn = ed
	bo = ee
	bp = ef
	bq = eg
	br = eh
	bs = ao
	bt = ao
	bu = ao
	bv = ao
	bw = ao
	bx = ao
	goto l
O:
	nt = 0
	eb = fV
	ec = fW
	ed = fX
	ee = fY
	ef = nt
	eg = nt
	eh = fZ
	goto n
P:
	fV = fR
	fW = fS
	fX = fT
	fY = 0
	fZ = fU
	goto O
Q:
	fR = l0
	fS = 0
	fT = fP
	fU = fQ
	goto P
an:
	by = l0
	bz = X
	bA = 0
	bB = 3085
	goto e
ao:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ns
	eb = nm
	ec = nn
	ed = no
	ee = np
	ef = nq
	eg = ns
	eh = nr
	goto n
R:
	nl = 0
	nm = l0
	nn = fN
	no = fO
	np = nl
	nq = nl
	nr = aP
	goto ao
o:
	na = 0
	J = l0
	K = R
	L = hd
	N = eB
	O = na
	P = na
	goto b
d:
	pK = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[25])))
	iN = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < iN {
		aU = e2
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = iN + 1
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[25])))
	aU = pM
cz:
	a0 = Fn1176(m, Q, -1, 1)
	a = m.M
	if a0 != 0 {
		goto cA
	}
	i0 = 3100
	i1 = 0
cB:
	J = Q
	K = c
	L = i0
	N = d
	O = aU
	P = i1
	goto b
S:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	Q = eY
	c = eZ
	d = e0
	goto d
ap:
	dR = 0
	J = l0
	K = dR
	L = 3078
	N = dR
	O = dR
	P = dR
	goto b
aq:
	by = aj
	bz = aO
	bA = gC
	bB = 3079
	goto e
ar:
	oD = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oD
	oE = m.G1
	oF = m.G26
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, oE+62991, b+128)
	a = m.M
	by = aj
	bz = aO
	bA = 0
	bB = 3079
	goto e
as:
	oy = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oy
	oz = m.G1
	oA = m.G26
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, oz+62991, b+112)
	a = m.M
	by = l0
	bz = T
	bA = cV
	bB = cU
	goto e
ct:
	gM = 0
	gN = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if gM <= gN {
		gO = gN
		goto cu
	}
	ev = 0
	J = l0
	K = gM
	L = 3080
	N = ev
	O = ev
	P = ev
	goto b
cs:
	f5 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[0])))
	ek = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[26])))
	ok = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, oj, ek, ok)
	a = m.M
	if cT == 0 {
		goto cC
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f6 {
		T = cT
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f6 + 1
	T = cT
at:
	aW = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	cU = 3078
	cV = 0
	if aW == cV {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	el = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if el == 0 {
		goto as
	}
	oo = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if oo == 0 {
		goto as
	}
	ga = m.G5
	cW = m.Env.PySlice_New(m, l3, ga, ga)
	a = m.M
	if cW == 0 {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	op = *(*int32)(unsafe.Add(a, uint32(el)+4))
	bT = m.T0[op].(func(*base.Module, int32, int32) int32)(m, aW, cW)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gb {
		goto au
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = gc
	if gc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
au:
	if bT == 0 {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gd {
		goto av
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ge
	if ge != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
av:
	gf = 0
	em = Fn1228(m, bT, l0, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = em
	if em != 0 {
		goto cD
	}
	ad = 0
	bC = l0
	bD = ad
	bE = ad
	bF = T
	bG = b
	bH = gf
	bI = cU
	bJ = ad
	bK = ad
	bL = ad
	bM = bT
	bN = ad
	bO = ad
	bP = ad
	bQ = ad
	bR = ad
	bS = ad
	goto i
cq:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto cr
	}
	ej = 0
	J = l0
	K = f2
	L = 3076
	N = ej
	O = ej
	P = ej
	goto b
cC:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto cE
	}
	ol = m.G8
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, f7, om)
	a = m.M
	if on == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	f8 = Fn1012(m, ek)
	a = m.M
	if f8 == 0 {
		goto ap
	}
	T = f8
	goto at
cD:
	gg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gg {
		goto aw
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gh
	if gh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aw:
	oq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	or = m.G32
	if oq == or {
		goto cF
	}
	cX = T
	bU = 0
	gm = b + 148
	gn = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	ae = Fn1001(m, cX, gm, gn)
	a = m.M
	if bU == 0 {
		goto T
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gp {
		goto T
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gq
	if gq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
T:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gr = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ax:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eq
	gt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gt {
		goto ay
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gu
	if gu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ay:
	if ae != 0 {
		goto cH
	}
	er = 0
	J = l0
	K = eq
	L = 3078
	N = er
	O = er
	P = er
	goto b
cF:
	en = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < gi {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = gi + 1
cI:
	gj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < gj {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = gj + 1
cJ:
	gk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gk {
		goto az
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gl
	if gl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	cX = en
	bU = eo
	gm = b + 144
	gn = 2
	goto cG
cH:
	os = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ot = m.G15
	if os != ot {
		goto cK
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gv <= 1073741823 {
		goto cL
	}
	aj = ae
U:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gz {
		goto aA
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gA
	if gA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aA:
	aO = Fn1176(m, l1, -1, 1)
	a = m.M
	if aO != 0 {
		goto cM
	}
	et = 0
	J = aj
	K = eq
	L = 3079
	N = et
	O = et
	P = et
	goto b
aB:
	if 1073741823 < es {
		aj = dQ
		goto U
	}
	gy = es + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		aj = dQ
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aj = dQ
	goto U
cK:
	gx = m.Env.PyObject_Str(m, ae)
	a = m.M
	if gx != 0 {
		goto cN
	}
	fP = 3077
	fQ = ae
	goto Q
cL:
	gw = gv + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gw
	es = gw
	dQ = ae
	goto aB
cN:
	ou = *(*int32)(unsafe.Add(a, uint32(ae)))
	es = ou
	dQ = gx
	goto aB
cM:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if eu == 0 {
		goto ar
	}
	ov = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ov == 0 {
		goto ar
	}
	gC = 0
	gD = m.G5
	cY = m.Env.PySlice_New(m, gD, l3, gD)
	a = m.M
	if cY == gC {
		goto aq
	}
	ow = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bV = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, aO, cY)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gE {
		goto aC
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gF
	if gF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aC:
	if bV == 0 {
		goto aq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gG {
		goto aD
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gH
	if gH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aD:
	gI = 0
	ox = Fn1244(m, l1, -1, bV, 1)
	a = m.M
	if !(gI <= ox) {
		fR = aj
		fS = gI
		fT = 3079
		fU = bV
		goto P
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if !(gJ <= 1073741823) {
		gK = 0
		Q = aj
		c = gK
		d = gK
		goto d
	}
	gL = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL
	cZ = 0
	if gL == cZ {
		eY = aj
		eZ = cZ
		e0 = cZ
		e1 = bV
		goto S
	}
	Q = aj
	c = cZ
	d = cZ
	goto d
aE:
	if iq == 0 {
		goto cO
	}
	ir = m.G1
	is = ir + 884764
	it = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[27])))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	if iu < 1073741824 {
		iz = is
		iA = it
		iB = iu
		goto aF
	}
	eW = is
aG:
	da = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = da
	b3 = m.Env.PyNumber_Add(m, aY, da)
	a = m.M
	if b3 != 0 {
		goto cP
	}
	fR = l0
	fS = R
	fT = 3088
	fU = aY
	goto P
cQ:
	hv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aH:
	hx = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aI:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hz
	if hu == 1 {
		goto cR
	}
	Q = l0
	c = 0
	d = hz
	goto d
V:
	Y = 0
	ap = l0
	aq = Y
	ar = Y
	as = Y
	at = b
	au = bY
	av = Y
	aw = eH
	ax = Y
	ay = Y
	az = Y
	aA = eI
	aB = Y
	aC = Y
	aD = Y
	aE = Y
	aF = Y
	goto c
aJ:
	ht = 0
	hu = m.Env.PySequence_Contains(m, c6, bY)
	a = m.M
	if ht <= hu {
		goto cQ
	}
	eH = 3090
	eI = ht
	goto V
aK:
	o7 = *(*int32)(unsafe.Add(a, uint32(he)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o7
	o8 = m.G1
	o9 = m.G26
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+62991, b+96)
	a = m.M
	hs = 0
	J = l0
	K = R
	L = hd
	N = eB
	O = hs
	P = hs
	goto b
aL:
	o2 = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o2
	o3 = m.G1
	o4 = m.G26
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, o3+62991, b+80)
	a = m.M
	fN = 0
	fO = 3086
	goto R
cv:
	eD = 0
	bY = Fn1176(m, l0, eD, eD)
	a = m.M
	if bY != 0 {
		goto cS
	}
	eE = 0
	J = l0
	K = eD
	L = 3090
	N = eE
	O = eE
	P = eE
	goto b
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gQ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gQ + 1
cT:
	gR = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[0])))
	ew = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[28])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, oI, ew, oJ)
	a = m.M
	if c0 == 0 {
		goto cU
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gS {
		bW = c0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gS + 1
	bW = c0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	bX = m.Env.PyObject_VectorcallMethod(m, oO, b+144, int32(-2147483646), int32(0))
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gV {
		goto aN
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gW
	if gW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	gX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gX {
		goto aO
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY
	if gY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aO:
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gZ {
		goto aP
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g0
	if g0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g1
	if bX != 0 {
		goto cV
	}
	ex = 0
	J = l0
	K = g1
	L = gP
	N = ex
	O = ex
	P = ex
	goto b
cU:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto cW
	}
	oK = m.G8
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, gT, oL)
	a = m.M
	if oM == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gU = Fn1012(m, ew)
	a = m.M
	if gU == 0 {
		goto an
	}
	bW = gU
	goto aM
cV:
	ey = m.Env.PyObject_Size(m, bX)
	a = m.M
	if ey == -1 {
		fP = 3085
		fQ = bX
		goto Q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g2 {
		goto aQ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g3
	if g3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aQ:
	aP = Fn1176(m, l1, -1, 1)
	a = m.M
	if aP == 0 {
		dT = 0
		J = l0
		K = dT
		L = 3086
		N = dT
		O = dT
		P = dT
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(g4)+56))
	if ez == 0 {
		goto aL
	}
	oP = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if oP == 0 {
		goto aL
	}
	g5 = 3086
	eA = 0
	c1 = m.Env.PyLong_FromSsize_t(m, ey)
	a = m.M
	if c1 == eA {
		fN = eA
		fO = g5
		goto R
	}
	g6 = m.G5
	c2 = m.Env.PySlice_New(m, c1, g6, g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < g7 {
		goto aR
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = g8
	if g8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aR:
	if c2 == 0 {
		fN = eA
		fO = g5
		goto R
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	R = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, aP, c2)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	if R == 0 {
		fP = 3086
		fQ = aP
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aT:
	aX = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	hd = 3087
	eB = 0
	if aX == eB {
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(he)+56))
	if eC == 0 {
		goto aK
	}
	oR = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if oR == 0 {
		goto aK
	}
	c3 = m.Env.PyLong_FromSsize_t(m, ey)
	a = m.M
	if c3 == 0 {
		goto o
	}
	hf = m.G5
	c4 = m.Env.PySlice_New(m, hf, c3, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hg {
		goto aU
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = hh
	if hh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aU:
	if c4 == 0 {
		goto o
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	aY = m.T0[oS].(func(*base.Module, int32, int32) int32)(m, aX, c4)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hi {
		goto aV
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hj
	if hj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aV:
	if aY == 0 {
		goto o
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hk {
		goto aW
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hl
	if hl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oT = m.G33
	if R == oT {
		goto aX
	}
	oU = m.G34
	if R == oU {
		goto aX
	}
	oV = m.G5
	if R != oV {
		goto cX
	}
aX:
	oW = m.G33
	iq = base.B2i32(R == oW)
	goto aE
cX:
	hm = 0
	hn = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if hm <= hn {
		iq = hn
		goto aE
	}
	fV = l0
	fW = R
	fX = 3088
	fY = hm
	fZ = aY
	goto O
cS:
	ho = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[0])))
	eF = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[30])))
	oY = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, oX, eF, oY)
	a = m.M
	if c5 == 0 {
		goto cY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hp {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hp + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c5
	c6 = c5
	goto aJ
cY:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto aY
	}
	oZ = m.G8
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, hq, o0)
	a = m.M
	if o1 != 0 {
		goto c0
	}
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hr
	eH = 3090
	eI = hr
	goto V
aY:
	eG = Fn1012(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eG
	if eG != 0 {
		c6 = eG
		goto aJ
	}
	eH = 3090
	eI = 0
	goto V
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cR:
	aZ = 0
	ak = Fn1176(m, l0, aZ, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak == 0 {
		eJ = 0
		J = l0
		K = aZ
		L = 3093
		N = eJ
		O = eJ
		P = eJ
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+56))
	if hB == 0 {
		goto c1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	if hC != 0 {
		goto c2
	}
c1:
	pc = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = pc
	pd = m.G1
	pe = m.G26
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, pd+62991, b)
	a = m.M
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hD
	hE = hD
c3:
	hF = 0
	J = l0
	K = hE
	L = 3094
	N = ak
	O = hF
	P = hF
	goto b
c4:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hG {
		goto aZ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	if hH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	bZ = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bZ
	dU = 3095
	if bZ == 0 {
		aS = aZ
		aT = dU
		goto f
	}
	hI = m.Env.PyObject_Size(m, bZ)
	a = m.M
	if hI == -1 {
		aS = aZ
		aT = dU
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hJ {
		goto a0
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hK
	if hK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a0:
	Z = m.Env.PyLong_FromSsize_t(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	if Z == 0 {
		aS = aZ
		aT = dU
		goto f
	}
	pj = m.G5
	if Z != pj {
		goto c5
	}
	pk = m.G5
	if l2 != pk {
		goto a1
	}
	aR = 1
g:
	hV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hV {
		goto a2
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hW
	if hW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a2:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	if aR == eP {
		goto p
	}
	hX = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[0])))
	eQ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[31])))
	pv = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, pu, eQ, pv)
	a = m.M
	if c8 == 0 {
		goto c6
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hY {
		aG = c8
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hY + 1
	aG = c8
a3:
	pz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	pA = m.G32
	if pz == pA {
		goto c7
	}
	c9 = aG
	b0 = 0
	h5 = b + 148
	h6 = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	pB = Fn1001(m, c9, h5, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pB
	if b0 == 0 {
		goto W
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h7 {
		goto W
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h8
	if h8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	h9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < h9 {
		goto a4
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ia
	if ia != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a4:
	eT = 3096
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH != 0 {
		goto c9
	}
	aS = 0
	aT = eT
f:
	ip = 0
	J = aQ
	K = aS
	L = aT
	N = ak
	O = ip
	P = ip
	goto b
c2:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[24])))
	aQ = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, l0, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	if aQ != 0 {
		goto c4
	}
	hE = aZ
	goto c3
da:
	ps = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	pt = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aR = base.B2i32(ps-pt == 0)
	goto g
a5:
	hU = 0
	if eO < hU {
		aS = hU
		aT = dU
		goto f
	}
	aR = eO
	goto g
a1:
	pq = m.Env.PyObject_RichCompare(m, Z, l2, int32(2))
	a = m.M
	pr = Fn1191(m, pq)
	a = m.M
	eO = pr
	goto a5
c5:
	if Z == l2 {
		aR = 1
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pl = m.G11
	if hL != pl {
		goto db
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dV != eK {
		goto dc
	}
	c7 = int32(uint32(dV) >> 3)
dd:
	if c7 == 0 {
		aR = 1
		goto g
	}
	if c7 == 1 {
		goto da
	}
	hR = c7<<2 + 8
	eL = c7
	eM = Z + hR
	eN = l2 + hR
de:
	pm = *(*int32)(unsafe.Add(a, uint32(eM)))
	pn = *(*int32)(unsafe.Add(a, uint32(eN)))
	hS = pm - pn
	if uint32(eL) < 2 {
		goto df
	}
	hT = -4
	if hS == 0 {
		eL = eL + -1
		eM = eM + hT
		eN = eN + hT
		goto de
	}
df:
	aR = base.B2i32(hS == 0)
	goto g
db:
	po = m.G12
	if hL != po {
		goto a1
	}
	pp = Fn1302(m, Z, l2)
	a = m.M
	eO = pp
	goto a5
dc:
	hM = 3
	hN = dV & hM
	if hN != eK&hM {
		aR = 0
		goto g
	}
	hO = 0
	hP = 3
	hQ = int32(uint32(dV) >> (uint(hP) % 32))
	if base.B2i32(hQ-int32(uint32(eK)>>(uint(hP)%32)) != hO)&base.B2i32(hN != 1) != 0 {
		aR = hO
		goto g
	}
	c7 = hQ
	goto dd
a6:
	aS = 0
	aT = 3096
	goto f
p:
	b1 = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	if b1 == 0 {
		goto a7
	}
	b2 = Fn1228(m, b1, ak, 1)
	a = m.M
	if b2 == 0 {
		goto a7
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ij {
		goto a8
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ik
	if ik != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a8:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eV
	pI = Fn1244(m, l1, -1, b2, 1)
	a = m.M
	if eV <= pI {
		goto dg
	}
	fV = aQ
	fW = eV
	fX = 3097
	fY = ak
	fZ = b2
	goto O
c6:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto dh
	}
	pw = m.G8
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = m.Env.PyErr_GivenExceptionMatches(m, hZ, px)
	a = m.M
	if py == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	h0 = Fn1012(m, eQ)
	a = m.M
	if h0 == 0 {
		goto a6
	}
	aG = h0
	goto a3
c7:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < h1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = h1 + 1
di:
	h2 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < h2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = h2 + 1
dj:
	h3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < h3 {
		goto a9
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = h4
	if h4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	c9 = eR
	b0 = eS
	h5 = b + 144
	h6 = 2
	goto c8
c9:
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pD = m.G22
	if pC != pD {
		goto dk
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ib <= dW {
		goto ba
	}
	if dW <= ib>>1 {
		goto ba
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ic {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ic + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dW + 1
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(pE+dW<<2))) = aH
q:
	ih = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ih {
		goto p
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ii
	if ii != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto p
dk:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	eU = 0
	dX = m.Env.PyObject_VectorcallMethod(m, pH, b+144, int32(-2147483646), eU)
	a = m.M
	if dX == eU {
		aS = eU
		aT = eT
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ie {
		goto q
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ig
	if ig != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	goto q
ba:
	id = 0
	pF = m.Env.PyList_Append(m, l1, aH)
	a = m.M
	if pF < id {
		aS = id
		aT = eT
		goto f
	}
	goto q
a7:
	io = 0
	J = aQ
	K = io
	L = 3097
	N = ak
	O = eP
	P = io
	goto b
dg:
	il = *(*int32)(unsafe.Add(a, uint32(b2)))
	if !(il <= 1073741823) {
		Q = aQ
		c = 0
		d = ak
		goto d
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = im
	in = 0
	if im != 0 {
		Q = aQ
		c = in
		d = ak
		goto d
	}
	eY = aQ
	eZ = in
	e0 = ak
	e1 = b2
	goto S
aF:
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB + 1
	eW = iz
	goto aG
cO:
	iv = m.G1
	iw = iv + 884748
	ix = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[25])))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < iy {
		eW = iw
		goto aG
	}
	iz = iw
	iA = ix
	iB = iy
	goto aF
cP:
	iC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iC {
		goto bb
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iD
	if iD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bb:
	iE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iE {
		goto bc
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = iF
	if iF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bc:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	pJ = Fn1244(m, l1, -1, b3, 1)
	a = m.M
	if !(eX <= pJ) {
		af = 0
		ap = l0
		aq = af
		ar = af
		as = af
		at = b
		au = b3
		av = R
		aw = 3087
		ax = af
		ay = af
		az = af
		aA = eX
		aB = af
		aC = af
		aD = af
		aE = af
		aF = af
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iG {
		goto bd
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iH
	if iH != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bd:
	iI = 0
	dY = Fn1228(m, R, l0, iI)
	a = m.M
	if dY == 0 {
		iJ = 0
		J = l0
		K = R
		L = 3089
		N = iI
		O = iJ
		P = iJ
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(iK <= 1073741823) {
		Q = dY
		c = R
		d = 0
		goto d
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iL
	iM = 0
	if iL != 0 {
		Q = dY
		c = R
		d = iM
		goto d
	}
	eY = dY
	eZ = R
	e0 = iM
	e1 = l0
	goto S
be:
	pZ = m.G5
	if l3 != pZ {
		goto dm
	}
	b4 = Fn1176(m, l1, -1, 1)
	a = m.M
	if b4 == 0 {
		goto bf
	}
	i9 = m.Env.PyObject_Size(m, b4)
	a = m.M
	if i9 != -1 {
		goto dn
	}
	eb = U
	ec = c
	ed = 3104
	ee = d
	ef = f
	eg = 0
	eh = b4
	goto n
do:
	i2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i2 {
		goto bg
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i3
	if i3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bg:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e5
	i4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+56))
	if i5 == e5 {
		goto dp
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	if i6 != 0 {
		goto dq
	}
dp:
	pS = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pS
	pT = m.G1
	pU = m.G26
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+62991, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	J = Q
	K = c
	L = 3103
	N = d
	O = dd
	P = e5
	goto b
cA:
	iO = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[0])))
	e3 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[30])))
	pO = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, pN, e3, pO)
	a = m.M
	if db == 0 {
		goto dr
	}
	iP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iP {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iP + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	dc = db
dt:
	iR = 0
	iS = m.Env.PySequence_Contains(m, dc, a0)
	a = m.M
	if iR <= iS {
		goto du
	}
	iT = 3100
	iU = iR
dv:
	eb = Q
	ec = c
	ed = iT
	ee = d
	ef = aU
	eg = iU
	eh = a0
	goto n
du:
	iV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iV {
		goto bh
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iW
	if iW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bh:
	iX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iX {
		goto bi
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iY
	if iY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bi:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iZ
	if iS == 1 {
		goto dw
	}
	U = Q
	f = aU
	goto be
dr:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto bj
	}
	pP = m.G8
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_GivenExceptionMatches(m, iQ, pQ)
	a = m.M
	if pR != 0 {
		goto dx
	}
	nm = Q
	nn = c
	no = 3100
	np = d
	nq = aU
	nr = a0
	goto ao
bj:
	e4 = Fn1012(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	if e4 != 0 {
		dc = e4
		goto dt
	}
	iT = 3100
	iU = 0
	goto dv
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dw:
	dd = Fn1176(m, Q, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	if dd != 0 {
		goto do
	}
	i0 = 3102
	i1 = iZ
	goto cB
dq:
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[32])))
	e6 = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Q, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e6
	if e6 == 0 {
		J = Q
		K = c
		L = 3103
		N = d
		O = dd
		P = 0
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i7 {
		goto bk
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i8
	if i8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	U = e6
	f = dd
	goto be
bf:
	J = U
	K = c
	L = 3104
	N = d
	O = f
	P = 0
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	p0 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[33])))
	p1 = m.G5
	if de != p1 {
		goto dy
	}
	p2 = m.G5
	if l5 != p2 {
		goto r
	}
X:
	qc = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[34])))
	jl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jl {
		g = e9
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = jl + 1
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[34])))
	g = qe
Y:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fa
	jm = 3110
	jn = m.Env.PyObject_Size(m, g)
	a = m.M
	if jn == -1 {
		goto bm
	}
	dZ = m.Env.PyLong_FromSsize_t(m, jn+7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	if dZ == 0 {
		goto bm
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	qg = m.G11
	if qf != qg {
		goto dz
	}
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[35])))
	b6 = qi
	al = dZ
dA:
	fb = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if fb&1 == 0 {
		goto dB
	}
	js = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < js {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = js + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	ah = b6
	i = al
dD:
	qv = m.G5
	if ah == qv {
		goto bn
	}
	jx = 1
	if ah == l2 {
		di = jx
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qw = m.G11
	if jy != qw {
		goto dE
	}
	df = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if df != fc {
		goto dF
	}
	dg = int32(uint32(df) >> 3)
dG:
	if dg == 0 {
		di = jx
		goto s
	}
	if dg == 1 {
		goto dH
	}
	jE = dg<<2 + 8
	fe = dg
	ff = ah + jE
	fg = l2 + jE
dI:
	qx = *(*int32)(unsafe.Add(a, uint32(ff)))
	qy = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = qx - qy
	if uint32(fe) < 2 {
		dh = fh
		goto bo
	}
	jF = -4
	if fh == 0 {
		fe = fe + -1
		ff = ff + jF
		fg = fg + jF
		goto dI
	}
	dh = fh
bo:
	if dh != 0 {
		goto dJ
	}
	di = 1
s:
	jI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jI {
		goto bp
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jJ
	if jJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jK
	if di != 0 {
		goto dK
	}
	fj = b + 148
	b8 = 0
	e = U
	dk = ag
	dl = b8
	G = b8
	D = b8
	I = b8
	dm = b8
	dn = b8
t:
	qQ = m.G5
	qR = m.G34
	qS = m.G33
	j1 = base.B2i32(e == qS)
	h = dk
	j = dl
	am = dm
	V = dn
bq:
	if j1|(base.B2i32(e == qR)|base.B2i32(e == qQ)) != 0 {
		j4 = j1
		goto br
	}
	j2 = 0
	j3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if j2 <= j3 {
		j4 = j3
		goto br
	}
	dz = V
	dA = 3116
	dB = j2
u:
	p = e
	q = dz
	r = g
	o = b
	s = c
	t = dA
	u = d
	v = f
	w = h
	n = dB
	x = am
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
dm:
	jd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < jd {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = jd + 1
dL:
	ag = l3
	goto bl
dn:
	ja = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ja {
		goto bs
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jb
	if jb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bs:
	jc = m.Env.PyLong_FromSsize_t(m, i9)
	a = m.M
	if jc == 0 {
		goto bf
	}
	ag = jc
	goto bl
bt:
	if jj != 0 {
		goto X
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jk {
		g = l5
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jk + 1
	g = l5
	goto Y
r:
	je = 3106
	aI = m.Env.PyObject_RichCompare(m, l5, de, int32(2))
	a = m.M
	if aI == 0 {
		J = U
		K = c
		L = je
		N = d
		O = f
		P = ag
		goto b
	}
	p7 = m.G33
	if aI == p7 {
		goto bu
	}
	p8 = m.G34
	if aI == p8 {
		goto bu
	}
	p9 = m.G5
	if aI != p9 {
		goto dM
	}
bu:
	qa = m.G33
	e8 = base.B2i32(aI == qa)
dN:
	jf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jf {
		goto bv
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jg
	if jg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	jh = 0
	if jh <= e8 {
		jj = e8
		goto bt
	}
	ji = 0
	a8 = U
	a9 = ji
	ba = ji
	bb = c
	bc = je
	bd = d
	be = f
	bf = ag
	bg = jh
	goto h
dy:
	e7 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	p3 = m.G12
	if e7 == p3 {
		goto r
	}
	p4 = m.G11
	if e7 != p4 {
		goto dO
	}
	if l5 == de {
		goto X
	}
	goto r
dO:
	p5 = m.G15
	if e7 != p5 {
		goto r
	}
	if l5 == de {
		goto X
	}
	p6 = m.Env.PyUnicode_Equal(m, l5, de)
	a = m.M
	jj = base.B2i32(p6 != 0)
	goto bt
dM:
	qb = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	e8 = qb
	goto dN
bm:
	a8 = U
	a9 = fa
	ba = g
	bb = c
	bc = jm
	bd = d
	be = f
	bf = ag
	bg = 0
	goto h
bw:
	a8 = U
	a9 = m8
	ba = g
	bb = c
	bc = 3112
	bd = d
	be = f
	bf = ag
	bg = m9
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a1
	if a1 == 0 {
		m8 = fa
		m9 = b7
		goto bw
	}
	ah = a1
	i = b7
	goto dD
dP:
	jv = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if jt != 0 {
		goto dQ
	}
	jw = jv
dR:
	qu = m.Env.PyLong_FromLong(m, jw+1)
	a = m.M
	a1 = qu
	b7 = al
	goto m
dS:
	qr = m.G12
	if jq != qr {
		goto dT
	}
	sl = *(*float64)(unsafe.Add(a, uint32(b5)+8))
	qs = m.Env.PyFloat_FromDouble(m, base.F64_add(sl, float64(1)))
	a = m.M
	a1 = qs
	b7 = b5
	goto m
dz:
	jo = 0
	qj = Fn1294(m, b+156)
	a = m.M
	if !(jo <= qj) {
		jp = 0
		nb = U
		nc = jp
		nd = g
		ne = c
		nf = jm
		ng = d
		nh = f
		ni = ag
		nj = jp
		nk = jo
		goto cx
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jq = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	qk = m.G11
	ql = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[35])))
	if jq != qk {
		goto dS
	}
	b6 = jr
	al = b5
	goto dA
dB:
	jt = fb & 2
	ju = int32(uint32(fb) >> 3)
	if ju == 1 {
		goto dP
	}
	if ju != 2 {
		goto dU
	}
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(al)+16)))
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(al)+12)))
	n7 = sj<<30 | sk
	if jt != 0 {
		goto dV
	}
	n8 = n7
dW:
	qm = m.Env.PyLong_FromLongLong(m, n8+1)
	a = m.M
	a1 = qm
	b7 = al
	goto m
dU:
	qn = m.G11
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+48))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.T0[qp].(func(*base.Module, int32, int32) int32)(m, al, b6)
	a = m.M
	a1 = qq
	b7 = al
	goto m
dV:
	n8 = 0 - n7
	goto dW
dT:
	qt = m.Env.PyNumber_Add(m, b5, jr)
	a = m.M
	a1 = qt
	b7 = b5
	goto m
dQ:
	jw = 0 - jv
	goto dR
v:
	di = int32(uint32(d0^-1) >> 31)
	goto s
dH:
	qD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dh = qD - qE
	goto bo
bx:
	jG = 0
	if fi < jG {
		m8 = jG
		m9 = i
		goto bw
	}
	di = fi
	goto s
bn:
	qB = m.Env.PyObject_RichCompare(m, ah, l2, int32(5))
	a = m.M
	qC = Fn1191(m, qB)
	a = m.M
	fi = qC
	goto bx
dE:
	qz = m.G12
	if jy != qz {
		goto bn
	}
	qA = Fn1399(m, ah, l2)
	a = m.M
	fi = qA
	goto bx
dF:
	jz = 3
	fd = df & jz
	jA = fc & jz
	if !(uint32(fd) <= uint32(jA)) {
		d0 = -1
		goto v
	}
	if !(uint32(jA) <= uint32(fd)) {
		d0 = 1
		goto v
	}
	jB = 3
	jC = int32(uint32(df) >> (uint(jB) % 32))
	jD = (jC - int32(uint32(fc)>>(uint(jB)%32))) * (1 - fd)
	if jD != 0 {
		d0 = jD
		goto v
	}
	dg = jC
	goto dG
dJ:
	if df&2 != 0 {
		goto dX
	}
	jH = dh
dY:
	d0 = jH
	goto v
dX:
	jH = 0 - dh
	goto dY
dK:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[3])))
	aV = Fn998(m, qG)
	a = m.M
	if aV == 0 {
		a8 = U
		a9 = jK
		ba = g
		bb = c
		bc = 3113
		bd = d
		be = f
		bf = ag
		bg = i
		goto h
	}
	qH = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[4])))
	qI = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if jM == 0 {
		goto dZ
	}
	qJ = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, aV, jL)
	a = m.M
	aJ = qJ
d0:
	if aJ != 0 {
		goto d1
	}
	a2 = 0
	ap = U
	aq = a2
	ar = g
	as = a2
	at = b
	au = aV
	av = c
	aw = 3113
	ax = d
	ay = f
	az = ag
	aA = a2
	aB = i
	aC = a2
	aD = a2
	aE = a2
	aF = a2
	goto c
dZ:
	qK = m.Env.PyObject_GetAttr(m, aV, jL)
	a = m.M
	aJ = qK
	goto d0
d1:
	jN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jN {
		goto by
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jO
	if jO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
by:
	qL = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	qM = m.G32
	if qL == qM {
		goto d2
	}
	fm = 0
	dj = aJ
	jT = b + 148
	jU = -2147483647
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fm
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = qO
	jV = Fn1001(m, dj, jT, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jV
	Fn975(m, fm)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jW {
		b9 = jV
		goto d4
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jX
	if jX != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
d5:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b9 = qP
d4:
	jY = 3113
	if b9 != 0 {
		goto d6
	}
	a8 = U
	a9 = 0
	ba = g
	bb = c
	bc = jY
	bd = d
	be = f
	bf = ag
	bg = i
	goto h
d2:
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < jP {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = jP + 1
d7:
	jQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jQ {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jQ + 1
d8:
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto bz
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bz:
	fm = fl
	dj = fk
	jT = b + 144
	jU = 2
	goto d3
d6:
	fn = 0
	Fn1044(m, b9, fn, fn)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jZ {
		goto bA
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = j0
	if j0 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	a8 = U
	a9 = fn
	ba = g
	bb = c
	bc = jY
	bd = d
	be = f
	bf = ag
	bg = i
	goto h
w:
	dz = V
	dA = 3117
	dB = fo
	goto u
Z:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3120
	u = d
	v = f
	w = h
	n = fL
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
bB:
	cD = e
	cE = k
	cF = g
	cG = ab
	cH = b
	cI = c
	cJ = 3121
	cK = d
	cL = f
	cM = h
	cN = l
	cO = i
	cP = S
	cQ = I
	cR = G
	cS = D
	goto j
d9:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = m6
	u = d
	v = f
	w = h
	n = m7
	x = l
	y = i
	z = S
	A = I
	B = G
	C = D
	goto a
bC:
	goto d9
bD:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = m1
	dk = m0
	dl = m2
	G = m3
	D = m4
	I = m5
	dm = l
	dn = k
	goto t
bE:
	m0 = ea
	m1 = e
	m2 = S
	m3 = G
	m4 = D
	m5 = I
	goto bD
br:
	aa = Fn1176(m, l1, -1, 1)
	a = m.M
	if j4 == 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	fo = 0
	if aa == fo {
		goto w
	}
	j5 = m.Env.PyObject_Size(m, aa)
	a = m.M
	if j5 == -1 {
		goto w
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j6 {
		goto bF
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j7
	if j7 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bF:
	ca = m.Env.PyLong_FromSsize_t(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	if ca == 0 {
		goto w
	}
	k = Fn1384(m, l2, ca)
	a = m.M
	if k == 0 {
		goto w
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < j8 {
		goto bG
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = j9
	if j9 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bG:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ka
	if V == ka {
		goto aa
	}
	kb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kb {
		goto aa
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kc
	if kc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	l = Fn1384(m, k, i)
	a = m.M
	if l != 0 {
		goto eb
	}
	dz = k
	dA = 3118
	dB = fo
	goto u
bH:
	if mL == 0 {
		goto ec
	}
	mM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mM {
		ab = S
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mM + 1
	ab = S
ab:
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	se = m.G22
	if sd != se {
		goto ed
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if mO <= d8 {
		goto bI
	}
	if d8 <= mO>>1 {
		goto bI
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mP {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = mP + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d8 + 1
	sf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(sf+d8<<2))) = ab
x:
	mT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mT {
		goto bJ
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mU
	if mU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bJ:
	cm = Fn1176(m, l1, -1, 1)
	a = m.M
	if cm != 0 {
		goto ef
	}
	m6 = 3122
	m7 = fr
	goto bC
ac:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3126
	u = d
	v = f
	w = h
	n = fJ
	x = l
	y = i
	z = j
	A = an
	B = G
	C = D
	goto a
bK:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3133
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = j
	A = ai
	B = cj
	C = E
	goto a
bL:
	p = mF
	q = k
	r = g
	o = b
	s = c
	t = mG
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = mH
	A = mK
	B = mI
	C = mJ
	goto a
ea:
	if aa != 0 {
		goto eg
	}
	dz = V
	dA = 3140
	dB = 0
	goto u
eb:
	if am == 0 {
		goto ad
	}
	kd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kd {
		goto ad
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ke
	if ke != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	aK = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[37])))
	kf = Fn1400(m, l, qU)
	a = m.M
	if !(aK <= kf) {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = 3119
		u = d
		v = f
		w = h
		n = aK
		x = l
		y = i
		z = j
		A = I
		B = G
		C = D
		goto a
	}
	if kf == 0 {
		goto eh
	}
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kg
	kh = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[0])))
	fp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[31])))
	qW = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, qV, fp, qW)
	a = m.M
	if do == kg {
		goto ei
	}
	ki = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ki {
		aL = do
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ki + 1
	aL = do
bM:
	q0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	q1 = m.G32
	if q0 == q1 {
		goto ej
	}
	dp = aL
	kp = 0
	kq = -2147483647
	kr = fj
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kp
	S = Fn1001(m, dp, kr, kq)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == 0 {
		goto ae
	}
	ks = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < ks {
		goto ae
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = kt
	if kt != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ku {
		goto bN
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kv
	if kv != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bN:
	fr = 0
	if S == fr {
		fL = fr
		goto Z
	}
	if j == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	q2 = m.G33
	if S == q2 {
		goto bO
	}
	q3 = m.G34
	if S == q3 {
		goto bO
	}
	q4 = m.G5
	if S != q4 {
		goto el
	}
bO:
	q5 = m.G33
	mL = base.B2i32(S == q5)
	goto bH
eh:
	kz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kz)+56))
	if fs == 0 {
		goto bP
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if q6 == 0 {
		goto bP
	}
	kA = 3125
	kB = m.G5
	dq = m.Env.PySlice_New(m, kB, l, kB)
	a = m.M
	if dq != 0 {
		goto em
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = kA
	u = d
	v = f
	w = h
	n = aK
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
ei:
	kj = m.Env.PyErr_Occurred(m)
	a = m.M
	if kj == 0 {
		goto en
	}
	qX = m.G8
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_GivenExceptionMatches(m, kj, qY)
	a = m.M
	if qZ == 0 {
		fL = aK
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	kk = Fn1012(m, fp)
	a = m.M
	if kk == 0 {
		fL = aK
		goto Z
	}
	aL = kk
	goto bM
ej:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d1
	fq = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < kl {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = kl + 1
eo:
	km = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < km {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = km + 1
ep:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kn {
		goto bQ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ko
	if ko != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bQ:
	dp = fq
	kp = d1
	kq = 2
	kr = b + 144
	goto ek
el:
	ky = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if 0 <= ky {
		mL = ky
		goto bH
	}
	mF = e
	mG = 3121
	mH = S
	mI = G
	mJ = D
	mK = I
	goto bL
bP:
	r0 = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r0
	r1 = m.G1
	r2 = m.G26
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, r1+62991, b+32)
	a = m.M
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3125
	u = d
	v = f
	w = h
	n = aK
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
em:
	q7 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	an = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, e, dq)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kC {
		goto bR
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kD
	if kD != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bR:
	if an == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = kA
		u = d
		v = f
		w = h
		n = aK
		x = l
		y = i
		z = j
		A = I
		B = G
		C = D
		goto a
	}
	if I == 0 {
		goto ag
	}
	kE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kE {
		goto ag
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kF
	if kF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	kG = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[0])))
	ft = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[38])))
	q9 = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, q8, ft, q9)
	a = m.M
	if dr == 0 {
		goto eq
	}
	kH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kH {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = kH + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	a3 = dr
es:
	rd = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[39])))
	re = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if kL == 0 {
		goto et
	}
	rf = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, a3, kK)
	a = m.M
	aM = rf
eu:
	if aM == 0 {
		fJ = aK
		goto ac
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kM {
		goto bS
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kN
	if kN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bS:
	rh = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ri = m.G32
	if rh == ri {
		goto ev
	}
	cb = aM
	a4 = 0
	kS = -2147483647
	kT = fj
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	rj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	if ds == 0 {
		fy = cb
		fz = a4
		goto ex
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = kU + 1
ey:
	a5 = m.Env.PyObject_Vectorcall(m, cb, kT, kS, ds)
	a = m.M
	if a4 == 0 {
		goto ah
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kV {
		goto ah
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kW
	if kW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ah:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kX = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < kX {
		goto bT
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = kY
	if kY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kZ {
		goto bU
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = k0
	if k0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bU:
	if a5 != 0 {
		goto ez
	}
	k1 = 0
	fy = k1
	fz = k1
ex:
	k2 = 0
	k3 = 3126
	if fz != 0 {
		bh = e
		bi = k
		bj = g
		bk = k2
		bl = fy
		bm = c
		bn = k3
		bo = d
		bp = f
		bq = h
		br = fz
		bs = l
		bt = i
		bu = j
		bv = an
		bw = G
		bx = D
		goto l
	}
	cn = e
	co = k
	cp = g
	cq = k2
	cr = fy
	cs = c
	ct = k3
	cu = d
	cv = f
	cw = h
	cx = l
	cy = i
	cz = j
	cA = an
	cB = G
	cC = D
	goto k
eq:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI == 0 {
		goto bV
	}
	ra = m.G8
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = m.Env.PyErr_GivenExceptionMatches(m, kI, rb)
	a = m.M
	if rc != 0 {
		goto eA
	}
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kJ
	fJ = kJ
	goto ac
bV:
	fu = Fn1012(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	if fu == 0 {
		fJ = aK
		goto ac
	}
	a3 = fu
	goto es
eA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
et:
	rg = m.Env.PyObject_GetAttr(m, a3, kK)
	a = m.M
	aM = rg
	goto eu
ev:
	fv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kO {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kO + 1
eB:
	kP = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < kP {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = kP + 1
eC:
	kQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kQ {
		goto bW
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kR
	if kR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bW:
	cb = fv
	a4 = fw
	kS = 2
	kT = b + 144
	goto ew
ez:
	if G == 0 {
		goto ai
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k4 {
		goto ai
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k5
	if k5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	k6 = 3127
	k7 = 0
	k8 = m.Env.PyObject_Size(m, a5)
	a = m.M
	if k8 == -1 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = k6
		u = d
		v = f
		w = h
		n = k7
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = D
		goto a
	}
	cc = m.Env.PyLong_FromSsize_t(m, k8)
	a = m.M
	if cc == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = k6
		u = d
		v = f
		w = h
		n = k7
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = D
		goto a
	}
	d3 = Fn1401(m, cc, k)
	a = m.M
	if d3 == 0 {
		bC = e
		bD = k
		bE = g
		bF = cc
		bG = b
		bH = c
		bI = 3127
		bJ = d
		bK = f
		bL = h
		bM = 0
		bN = l
		bO = i
		bP = j
		bQ = an
		bR = a5
		bS = D
		goto i
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < k9 {
		goto bX
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = la
	if la != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bX:
	if D == 0 {
		goto aj
	}
	lb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lb {
		goto aj
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lc
	if lc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	cd = 0
	ld = 3128
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[37])))
	le = Fn1370(m, d3, rl)
	a = m.M
	if !(cd <= le) {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = ld
		u = d
		v = f
		w = h
		n = cd
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = d3
		goto a
	}
	lf = le
	E = d3
	H = an
	F = a5
eD:
	if lf == 0 {
		goto eE
	}
	lg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+56))
	if lh == 0 {
		goto eF
	}
	li = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	if li != 0 {
		goto eG
	}
eF:
	rm = *(*int32)(unsafe.Add(a, uint32(lg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rm
	rn = m.G1
	ro = m.G26
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = m.Env.PyErr_Format(m, rp, rn+62991, b+64)
	a = m.M
eH:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3131
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eI:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = ld
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = j
	A = ai
	B = cj
	C = d7
	goto a
bY:
	rR = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[39])))
	rS = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if lU == 0 {
		goto eJ
	}
	rT = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, a6, lT)
	a = m.M
	aN = rT
eK:
	if aN != 0 {
		goto eL
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
eE:
	ce = Fn1176(m, l1, -1, 1)
	a = m.M
	if ce != 0 {
		goto eM
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3134
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eN:
	lj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lj {
		goto bZ
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lk
	if lk != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bZ:
	ll = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[0])))
	fA = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[38])))
	ru = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, rt, fA, ru)
	a = m.M
	if dt == 0 {
		goto eO
	}
	lm = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lm {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = lm + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	a6 = dt
	goto bY
eG:
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[32])))
	ai = m.T0[li].(func(*base.Module, int32, int32) int32)(m, H, rs)
	a = m.M
	if ai != 0 {
		goto eN
	}
	goto eH
eO:
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln == 0 {
		goto b0
	}
	rv = m.G8
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_GivenExceptionMatches(m, ln, rw)
	a = m.M
	if rx != 0 {
		goto eQ
	}
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lo
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = lo
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
b0:
	fB = Fn1012(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fB
	if fB != 0 {
		a6 = fB
		goto bY
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
eQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
eM:
	cf = Fn1228(m, ce, F, 1)
	a = m.M
	if cf == 0 {
		lp = 0
		bh = e
		bi = k
		bj = g
		bk = lp
		bl = lp
		bm = c
		bn = 3134
		bo = d
		bp = f
		bq = h
		br = ce
		bs = l
		bt = i
		bu = j
		bv = H
		bw = F
		bx = E
		goto l
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < lq {
		goto b1
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lr
	if lr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
b1:
	ls = 0
	ry = Fn1244(m, l1, -1, cf, 1)
	a = m.M
	if !(ls <= ry) {
		ap = e
		aq = k
		ar = g
		as = ls
		at = b
		au = cf
		av = c
		aw = 3134
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = H
		aE = F
		aF = E
		goto c
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lt {
		goto b2
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lu
	if lu != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
b2:
	du = 3135
	cg = 0
	lv = m.Env.PyObject_Size(m, H)
	a = m.M
	if lv == -1 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lw)+56))
	if fC == 0 {
		goto b3
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if rz == 0 {
		goto b3
	}
	dv = m.Env.PyLong_FromSsize_t(m, lv)
	a = m.M
	if dv != 0 {
		goto eR
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = du
	u = d
	v = f
	w = h
	n = cg
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
b4:
	mF = W
	mG = lS
	mH = j
	mI = F
	mJ = E
	mK = H
	goto bL
b5:
	lS = 3138
	goto b4
b6:
	p = W
	q = k
	r = g
	o = b
	s = c
	t = lQ
	u = d
	v = f
	w = h
	n = lR
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
b3:
	rM = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rM
	rN = m.G1
	rO = m.G26
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, rN+62991, b+48)
	a = m.M
	p = e
	q = k
	r = g
	o = b
	s = c
	t = du
	u = d
	v = f
	w = h
	n = cg
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eR:
	lx = m.G5
	dw = m.Env.PySlice_New(m, dv, lx, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ly {
		goto b7
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lz
	if lz != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
b7:
	if dw == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	W = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, e, dw)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lA {
		goto b8
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lB
	if lB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
b8:
	if W == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lC {
		goto b9
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lD
	if lD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b9:
	rB = m.G33
	if W == rB {
		goto ca
	}
	rC = m.G34
	if W == rC {
		goto ca
	}
	rD = m.G5
	if W != rD {
		goto eS
	}
ca:
	rE = m.G33
	lF = base.B2i32(W == rE)
eT:
	if lF == 0 {
		e = W
		dk = h
		dl = j
		G = F
		D = E
		I = H
		dm = l
		dn = k
		goto t
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rG = m.G22
	rH = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[27])))
	if rF != rG {
		goto eU
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if lG <= d4 {
		goto cb
	}
	if d4 <= lG>>1 {
		goto cb
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lH {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = lH + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d4 + 1
	rI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(rI+d4<<2))) = dx
y:
	ch = Fn1176(m, l1, -1, 1)
	a = m.M
	if ch != 0 {
		goto eW
	}
	lQ = 3139
	lR = cg
	goto b6
eU:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	lI = 0
	d5 = m.Env.PyObject_VectorcallMethod(m, rL, b+144, int32(-2147483646), lI)
	a = m.M
	if d5 == lI {
		goto b5
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < lJ {
		goto y
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = lK
	if lK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	goto y
cb:
	rJ = m.Env.PyList_Append(m, l1, dx)
	a = m.M
	if 0 <= rJ {
		goto y
	}
	goto b5
eX:
	lS = 3137
	goto b4
eS:
	lE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if lE < 0 {
		goto eX
	}
	lF = lE
	goto eT
eW:
	lL = m.Env.PyObject_Size(m, ch)
	a = m.M
	if lL == -1 {
		ap = W
		aq = k
		ar = g
		as = 0
		at = b
		au = ch
		av = c
		aw = 3139
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = H
		aE = F
		aF = E
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lM {
		goto cc
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lN
	if lN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cc:
	d6 = m.Env.PyLong_FromSsize_t(m, lL)
	a = m.M
	if d6 == 0 {
		lQ = 3139
		lR = 0
		goto b6
	}
	lO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lO {
		e = W
		dk = d6
		dl = j
		G = F
		D = E
		I = H
		dm = l
		dn = k
		goto t
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lP
	if lP == 0 {
		m0 = d6
		m1 = W
		m2 = j
		m3 = F
		m4 = E
		m5 = H
		goto bD
	}
	e = W
	dk = d6
	dl = j
	G = F
	D = E
	I = H
	dm = l
	dn = k
	goto t
eJ:
	rU = m.Env.PyObject_GetAttr(m, a6, lT)
	a = m.M
	aN = rU
	goto eK
eL:
	lV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lV {
		goto cd
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lW
	if lW != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cd:
	rV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	rW = m.G32
	if rV == rW {
		goto eY
	}
	a7 = 0
	ci = aN
	l8 = -2147483647
	l9 = fj
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	rX = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dy
	if dy == 0 {
		fG = a7
		fH = ci
		goto e0
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ma {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ma + 1
e1:
	cj = m.Env.PyObject_Vectorcall(m, ci, l9, l8, dy)
	a = m.M
	if a7 == 0 {
		goto ak
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mb {
		goto ak
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mc
	if mc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ak:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	md = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < md {
		goto ce
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = me
	if me != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mf {
		goto cf
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mg
	if mg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cf:
	if cj != 0 {
		goto e2
	}
	mh = 0
	fG = mh
	fH = mh
e0:
	fI = 0
	mi = 3132
	if fH == fI {
		cn = e
		co = k
		cp = g
		cq = fG
		cr = fI
		cs = c
		ct = mi
		cu = d
		cv = f
		cw = h
		cx = l
		cy = i
		cz = j
		cA = ai
		cB = F
		cC = E
		goto k
	}
	bh = e
	bi = k
	bj = g
	bk = fG
	bl = fI
	bm = c
	bn = mi
	bo = d
	bp = f
	bq = h
	br = fH
	bs = l
	bt = i
	bu = j
	bv = ai
	bw = F
	bx = E
	goto l
eY:
	fD = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lX {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = lX + 1
e3:
	lY = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lY {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lY + 1
e4:
	lZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lZ {
		goto cg
	}
	l7 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = l7
	if l7 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cg:
	a7 = fE
	ci = fD
	l8 = 2
	l9 = b + 144
	goto eZ
e2:
	mj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mj {
		goto ch
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mk
	if mk != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ch:
	ml = m.Env.PyObject_Size(m, cj)
	a = m.M
	if ml == -1 {
		goto bK
	}
	ck = m.Env.PyLong_FromSsize_t(m, ml)
	a = m.M
	if ck == 0 {
		goto bK
	}
	d7 = Fn1401(m, ck, k)
	a = m.M
	if d7 == 0 {
		ap = e
		aq = k
		ar = g
		as = 0
		at = b
		au = ck
		av = c
		aw = 3133
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = ai
		aE = cj
		aF = E
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mm {
		goto ci
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mn
	if mn != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ci:
	mo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cj:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[37])))
	mq = Fn1370(m, d7, rZ)
	a = m.M
	if 0 <= mq {
		lf = mq
		E = d7
		H = ai
		F = cj
		goto eD
	}
	goto eI
eg:
	cl = Fn1228(m, aa, f, 1)
	a = m.M
	if cl == 0 {
		ap = e
		aq = V
		ar = g
		as = 0
		at = b
		au = aa
		av = c
		aw = 3140
		ax = d
		ay = f
		az = h
		aA = am
		aB = i
		aC = j
		aD = I
		aE = G
		aF = D
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mr {
		goto ck
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ms
	if ms != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ck:
	mt = 0
	r5 = Fn1244(m, l1, -1, cl, 1)
	a = m.M
	if !(mt <= r5) {
		bh = e
		bi = V
		bj = g
		bk = 0
		bl = mt
		bm = c
		bn = 3140
		bo = d
		bp = f
		bq = h
		br = cl
		bs = am
		bt = i
		bu = j
		bv = I
		bw = G
		bx = D
		goto l
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mu {
		goto cl
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = mv
	if mv != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cl:
	r6 = m.G33
	if l4 == r6 {
		goto cm
	}
	r7 = m.G34
	if l4 == r7 {
		goto cm
	}
	r8 = m.G5
	if l4 != r8 {
		goto e5
	}
cm:
	r9 = m.G33
	my = base.B2i32(l4 == r9)
e6:
	if my == 0 {
		goto e7
	}
	mz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mz {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mz + 1
e8:
	mE = h
e9:
	dD = e
	dE = V
	dF = g
	nF = mE
	nG = b
	dG = c
	dH = d
	dI = f
	dJ = h
	dK = am
	dL = i
	dM = j
	dN = I
	dO = G
	dP = D
	goto cy
e5:
	mw = 0
	mx = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if mw <= mx {
		my = mx
		goto e6
	}
	dz = V
	dA = 3141
	dB = mw
	goto u
e7:
	mA = m.G5
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < mB {
		mD = mA
		goto fa
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = mB + 1
	mD = mC
fa:
	mE = mD
	goto e9
ec:
	sa = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[27])))
	mN = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mN {
		ab = fK
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = mN + 1
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[27])))
	ab = sc
	goto ab
ed:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	mQ = 0
	d9 = m.Env.PyObject_VectorcallMethod(m, si, b+144, int32(-2147483646), mQ)
	a = m.M
	if d9 == mQ {
		goto bB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mR {
		goto x
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mS
	if mS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	goto x
bI:
	sg = m.Env.PyList_Append(m, l1, ab)
	a = m.M
	if 0 <= sg {
		goto x
	}
	goto bB
ef:
	mV = m.Env.PyObject_Size(m, cm)
	a = m.M
	if mV == -1 {
		bC = e
		bD = k
		bE = g
		bF = cm
		bG = b
		bH = c
		bI = 3122
		bJ = d
		bK = f
		bL = h
		bM = 0
		bN = l
		bO = i
		bP = S
		bQ = I
		bR = G
		bS = D
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mW {
		goto cn
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mX
	if mX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cn:
	ea = m.Env.PyLong_FromSsize_t(m, mV)
	a = m.M
	if ea == 0 {
		m6 = 3122
		m7 = 0
		goto bC
	}
	mY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mY {
		h = ea
		j = S
		am = l
		V = k
		goto bq
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mZ
	if mZ != 0 {
		h = ea
		j = S
		am = l
		V = k
		goto bq
	}
	goto bE
	goto bE
}
func Fn6922(m *base.Module, l0 int32) int32 {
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
	dO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[41]))) = l0
	cm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[42]))) = cm
	cR = 0
	if cm != 0 {
		goto bk
	}
	c = b
	d = cR
	e = 1
a:
	t5 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[41])))
	if ll == 0 {
		goto bl
	}
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[42])))
	if d^1|base.B2i32(t7 == 0) != 0 {
		cQ = ll
		goto bm
	}
	dL = m.G1
	Fn6945(m, dL+49811, e, dL+2772)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[41])))
	if lm == 0 {
		aG = c
		goto k
	}
	cQ = lm
bm:
	t8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[41]))) = 0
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
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[41])))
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
	m.Env.PyErr_SetString(m, lu, ls+96165)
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
	dT = m.Env.PyImport_AddModuleRef(m, dS+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[43]))) = dT
	if dT == 0 {
		c = b
		d = cR
		e = 1
		goto a
	}
	dU = m.G1
	dV = m.Env.PyImport_AddModuleRef(m, dU+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[44]))) = dV
	if dV == 0 {
		c = b
		d = cR
		e = 1
		goto a
	}
	dW = 0
	cS = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[41])))
	lw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	lx = m.Env.PyObject_SetAttrString(m, lv, cS+79331, lw)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU + 49816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cU + 50919
	dY = b + 48
	lz = m.Env.PyOS_snprintf(m, dY, int32(200), cU+70480, b+dX)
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
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[45]))) = d1
	if d1 == 0 {
		c = b
		d = d0
		e = 1
		goto a
	}
	d2 = 0
	d3 = m.G1
	d4 = m.Env.PyBytes_FromStringAndSize(m, d3+99017, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[46]))) = d4
	if d4 == 0 {
		c = b
		d = d2
		e = 1
		goto a
	}
	d5 = 0
	d6 = m.G1
	d7 = m.Env.PyUnicode_FromStringAndSize(m, d6+99017, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[47]))) = d7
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
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC+378864+cX))))
	a0 = d9
	cn = lD | 65280
	aM = cX + 1
bs:
	if cn&1 == 0 {
		goto bt
	}
	lE = m.G1
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(lE+378864+aM))))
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
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ+377504+cr))))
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
	ec = lG + 378864 + aM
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
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH+378864+aM+2))))
	cZ = aM + 3
	co = lI
	c0 = bH<<7&16256 + cY
	goto F
bw:
	t2 = m.G1
	t3 = m.G6
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	m.Env.PyErr_SetString(m, t4, t2+69012)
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
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(ek+378800+cu+64))))
	el = lN & 511
	em = m.Env.PyBytes_FromStringAndSize(m, bG+c5, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek+935732+cu+1676))) = em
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
	*(*int32)(unsafe.Add(a, uint32(lM+935732+cr+328))) = ct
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO+935732+c8)))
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
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[48]))) = et
	if et == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lS = m.G1
	eu = m.Env.PyFloat_FromDouble(m, float64(0.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[49]))) = eu
	if eu == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lT = m.G1
	ev = m.Env.PyFloat_FromDouble(m, float64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[50]))) = ev
	if ev == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lU = m.G1
	ew = m.Env.PyFloat_FromDouble(m, float64(2.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[51]))) = ew
	if ew == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lV = m.G1
	ex = m.Env.PyFloat_FromDouble(m, float64(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[52]))) = ex
	if ex == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lW = m.G1
	ey = m.Env.PyFloat_FromDouble(m, float64(7.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[53]))) = ey
	if ey == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lX = m.G1
	ez = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[54]))) = ez
	if ez == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lY = m.G1
	eA = m.Env.PyFloat_FromDouble(m, float64(0.05))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[55]))) = eA
	if eA == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lZ = m.G1
	eB = m.Env.PyFloat_FromDouble(m, float64(0.25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[56]))) = eB
	if eB == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l1 = m.G1
	eC = m.Env.PyFloat_FromDouble(m, float64(0.75))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[57]))) = eC
	if eC == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l2 = m.G1
	eD = m.Env.PyFloat_FromDouble(m, float64(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58]))) = eD
	if eD == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l3 = m.G1
	eE = m.Env.PyFloat_FromDouble(m, float64(0.005))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[59]))) = eE
	if eE == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l4 = m.G1
	eF = m.Env.PyFloat_FromDouble(m, float64(0.025))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[60]))) = eF
	if eF == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l5 = m.G1
	eG = m.Env.PyFloat_FromDouble(m, float64(0.075))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[61]))) = eG
	if eG == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l6 = m.G1
	eH = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[62]))) = eH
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
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[63]))) = eI
	if eI == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	l8 = m.G1
	eJ = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[64]))) = eJ
	if eJ == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	l9 = m.G1
	eK = m.Env.PyLong_FromLong(m, int32(443))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[65]))) = eK
	if eK == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	ma = m.G1
	eL = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[66]))) = eL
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
	mc = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = mc
	eM = 1
	bJ = m.Env.PyTuple_Pack(m, eM, b)
	a = m.M
	if bJ == 0 {
		goto bG
	}
	eN = m.G1
	eO = Fn6923(m, 0, eN+794848, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[67]))) = eO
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[67])))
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
	eU = Fn6923(m, eR, eS+794936, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[68]))) = eU
	if eU == eT {
		goto bK
	}
	eV = m.G1
	eW = 0
	eX = Fn6923(m, eW, eV+794956, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[69]))) = eX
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
	bK = m.Env.PyUnicode_FromStringAndSize(m, mk+86372, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[70]))) = e1
bM:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo != 0 {
		goto e
	}
	da = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[67])))
	e5 = Fn6923(m, mp, da+795520, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[71]))) = e5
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[72])))
	if ms == 0 {
		goto bO
	}
	db = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[41])))
	mu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[73])))
	mv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[74])))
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
	my = m.Env.PyDict_GetItemString(m, dc, mx+49816)
	a = m.M
	if my != 0 {
		goto bP
	}
	e6 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[41])))
	mA = m.Env.PyDict_SetItemString(m, dc, e6+49816, mz)
	a = m.M
	if mA < 0 {
		goto e
	}
bP:
	mB = Fn6924(m)
	a = m.M
	if mB < 0 {
		goto e
	}
	mC = Fn6925(m)
	a = m.M
	if mC < 0 {
		goto e
	}
	mD = Fn6926(m)
	a = m.M
	if mD < 0 {
		goto e
	}
	mE = Fn6927(m)
	a = m.M
	if mE < 0 {
		goto e
	}
	mF = Fn6928(m)
	a = m.M
	if mF < 0 {
		goto e
	}
	mG = Fn6929(m)
	a = m.M
	if mG < 0 {
		goto e
	}
	mH = Fn6930(m)
	a = m.M
	if mH < 0 {
		goto e
	}
	mI = Fn6931(m)
	a = m.M
	if mI < 0 {
		goto e
	}
	mJ = Fn6932(m)
	a = m.M
	if mJ < 0 {
		goto e
	}
	mK = Fn6933(m)
	a = m.M
	if mK < 0 {
		goto e
	}
	mL = Fn6934(m)
	a = m.M
	if mL < 0 {
		goto e
	}
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[75])))
	dd = 0
	a1 = Fn6935(m, mN, dd, dd)
	a = m.M
	if a1 == dd {
		goto e
	}
	de = 0
	e7 = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[42])))
	mP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[75])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[67])))
	eR = mh
	goto H
m:
	e4 = 1
	mm = m.G1
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[70]))) = e4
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
	mR = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mR
	bM = 1
	mS = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[77])))
	aN = Fn6935(m, mS, b+48, bM)
	a = m.M
	if aN == 0 {
		c = b
		d = bM
		e = 2
		goto a
	}
	fb = 2
	mT = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[76])))
	a2 = Fn6936(m, aN, fc)
	a = m.M
	if a2 == 0 {
		ar = aN
		as = fb
		at = de
		goto j
	}
	fd = 0
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[42])))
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
	mX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[80])))
	ag = Fn6935(m, mZ, b+48, 2)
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
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[79])))
	cv = 3
	fk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[78])))
	a3 = Fn6936(m, ag, fk)
	a = m.M
	if a3 == 0 {
		q = ag
		r = cv
		goto d
	}
	fl = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[42])))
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
	a4 = Fn6936(m, ag, fj)
	a = m.M
	if a4 == 0 {
		q = ag
		r = cv
		goto d
	}
	fo = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[42])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[83])))
	ah = Fn6935(m, m8, b+48, 2)
	a = m.M
	if ah == 0 {
		c = b
		d = bM
		e = 4
		goto a
	}
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[82])))
	cw = 4
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[81])))
	a5 = Fn6936(m, ah, fv)
	a = m.M
	if a5 == 0 {
		q = ah
		r = cw
		goto d
	}
	fw = 0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[42])))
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
	a6 = Fn6936(m, ah, fu)
	a = m.M
	if a6 == 0 {
		q = ah
		r = cw
		goto d
	}
	fz = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[42])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[87])))
	T = Fn6935(m, ni, b+48, 3)
	a = m.M
	if T == 0 {
		c = b
		d = bM
		e = 5
		goto a
	}
	dh = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[86])))
	fF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[85])))
	a7 = 5
	fG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[84])))
	a8 = Fn6936(m, T, fG)
	a = m.M
	if a8 == 0 {
		q = T
		r = a7
		goto d
	}
	fH = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[42])))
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
	a9 = Fn6936(m, T, fF)
	a = m.M
	if a9 == 0 {
		q = T
		r = a7
		goto d
	}
	fK = 0
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[42])))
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
	ba = Fn6936(m, T, fE)
	a = m.M
	if ba == 0 {
		q = T
		r = a7
		goto d
	}
	fN = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[42])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ns
	di = 1
	nt = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[89])))
	aO = Fn6935(m, nt, b+48, di)
	a = m.M
	if aO == 0 {
		c = b
		d = di
		e = 7
		goto a
	}
	fT = 7
	nu = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[88])))
	bb = Fn6936(m, aO, fU)
	a = m.M
	if bb == 0 {
		q = aO
		r = fT
		goto d
	}
	fV = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[42])))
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
	ny = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nF
	f0 = 8
	nG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[98])))
	bc = Fn6935(m, nG, b+48, f0)
	a = m.M
	if bc == 0 {
		c = b
		d = di
		e = f0
		goto a
	}
	aH = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nO
	dj = 0
bS:
	f1 = *(*int32)(unsafe.Add(a, uint32(b+48+dj)))
	bd = Fn6936(m, bc, f1)
	a = m.M
	if bd == 0 {
		goto ab
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[42])))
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
	nS = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	cy = 1
	nT = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[100])))
	aP = Fn6935(m, nT, b+48, cy)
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
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[92])))
	am = Fn6937(m, o4)
	a = m.M
	if am == 0 {
		c = b
		d = Z
		e = ht
		goto a
	}
	o5 = m.G33
	if am == o5 {
		goto ag
	}
	o6 = m.G34
	if am == o6 {
		goto ag
	}
	o7 = m.G5
	if am != o7 {
		goto bV
	}
ag:
	o8 = m.G33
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
	o9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[104])))
	V = Fn6935(m, pc, b+48, 3)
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
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[99])))
	be = Fn6936(m, aP, nV)
	a = m.M
	if be == 0 {
		q = aP
		r = f8
		goto d
	}
	f9 = 0
	ga = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[42])))
	nX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[105])))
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
	nZ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[100])))
	U = Fn6935(m, n2, b+48, 3)
	a = m.M
	if U == 0 {
		c = b
		d = cy
		e = 19
		goto a
	}
	dk = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[108])))
	gg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[107])))
	bf = 19
	gh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[106])))
	bg = Fn6936(m, U, gh)
	a = m.M
	if bg == 0 {
		q = U
		r = bf
		goto d
	}
	gi = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[42])))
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
	bh = Fn6936(m, U, gg)
	a = m.M
	if bh == 0 {
		q = U
		r = bf
		goto d
	}
	gl = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[42])))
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
	bi = Fn6936(m, U, gf)
	a = m.M
	if bi == 0 {
		q = U
		r = bf
		goto d
	}
	gp = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[42])))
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
	oc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
	ai = Fn6935(m, oe, b+48, 2)
	a = m.M
	if ai == 0 {
		c = b
		d = cy
		e = 20
		goto a
	}
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[110])))
	cA = 20
	gw = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[109])))
	bj = Fn6936(m, ai, gw)
	a = m.M
	if bj == 0 {
		q = ai
		r = cA
		goto d
	}
	gx = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[42])))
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
	bk = Fn6936(m, ai, gv)
	a = m.M
	if bk == 0 {
		q = ai
		r = cA
		goto d
	}
	gA = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[42])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ol
	dm = 1
	om = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[113])))
	aQ = Fn6935(m, om, b+48, dm)
	a = m.M
	if aQ == 0 {
		c = b
		d = dm
		e = 21
		goto a
	}
	gG = 21
	on = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[112])))
	bl = Fn6936(m, aQ, gH)
	a = m.M
	if bl == 0 {
		q = aQ
		r = gG
		goto d
	}
	gI = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[42])))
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
	uf = *(*int64)(unsafe.Add(a, uint32(gN)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uf
	or = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[115])))
	aj = Fn6935(m, or, b+48, 2)
	a = m.M
	if aj == 0 {
		c = b
		d = dm
		e = 22
		goto a
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[116])))
	cB = 22
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[114])))
	bm = Fn6936(m, aj, gQ)
	a = m.M
	if bm == 0 {
		q = aj
		r = cB
		goto d
	}
	gR = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[42])))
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
	bn = Fn6936(m, aj, gP)
	a = m.M
	if bn == 0 {
		q = aj
		r = cB
		goto d
	}
	gU = 0
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[42])))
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
	oy = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oy
	Z = 1
	oz = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[118])))
	aR = Fn6935(m, oz, b+48, Z)
	a = m.M
	if aR == 0 {
		c = b
		d = Z
		e = 23
		goto a
	}
	g0 = 23
	oA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[117])))
	bo = Fn6936(m, aR, g1)
	a = m.M
	if bo == 0 {
		q = aR
		r = g0
		goto d
	}
	g2 = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[42])))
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
	oE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oG
	ug = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ug
	oH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[123])))
	z = Fn6935(m, oH, b+48, 5)
	a = m.M
	if z == 0 {
		c = b
		d = Z
		e = 24
		goto a
	}
	bO = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[124])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[122])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[121])))
	ha = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[120])))
	ak = 24
	hb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[119])))
	bp = Fn6936(m, z, hb)
	a = m.M
	if bp == 0 {
		q = z
		r = ak
		goto d
	}
	hc = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[42])))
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
	bq = Fn6936(m, z, ha)
	a = m.M
	if bq == 0 {
		q = z
		r = ak
		goto d
	}
	hf = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[42])))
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
	br = Fn6936(m, z, g9)
	a = m.M
	if br == 0 {
		q = z
		r = ak
		goto d
	}
	hi = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[42])))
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
	bs = Fn6936(m, z, g8)
	a = m.M
	if bs == 0 {
		q = z
		r = ak
		goto d
	}
	hl = 0
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[42])))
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
	bt = Fn6936(m, z, g7)
	a = m.M
	if bt == 0 {
		q = z
		r = ak
		goto d
	}
	ho = 0
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[42])))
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
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[81])))
	al = Fn6937(m, oY)
	a = m.M
	if al == 0 {
		c = b
		d = Z
		e = ht
		goto a
	}
	oZ = m.G33
	if al == oZ {
		goto aE
	}
	o0 = m.G34
	if al == o0 {
		goto aE
	}
	o1 = m.G5
	if al != o1 {
		goto bZ
	}
aE:
	o2 = m.G33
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
	pz = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[42])))
	pA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[125])))
	pB = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[126])))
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
	pm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[127])))
	W = Fn6935(m, pp, b+48, 3)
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
	hE = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[103])))
	hF = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[102])))
	bu = 27
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[101])))
	bv = Fn6936(m, V, hG)
	a = m.M
	if bv == 0 {
		q = V
		r = bu
		goto d
	}
	hH = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[42])))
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
	bw = Fn6936(m, V, hF)
	a = m.M
	if bw == 0 {
		q = V
		r = bu
		goto d
	}
	hK = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[42])))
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
	bx = Fn6936(m, V, hE)
	a = m.M
	if bx == 0 {
		q = V
		r = bu
		goto d
	}
	hN = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[42])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[103])))
	hT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[102])))
	by = 33
	hU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[101])))
	bz = Fn6936(m, W, hU)
	a = m.M
	if bz == 0 {
		q = W
		r = by
		goto d
	}
	hV = 0
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[42])))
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
	bA = Fn6936(m, W, hT)
	a = m.M
	if bA == 0 {
		q = W
		r = by
		goto d
	}
	hY = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[42])))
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
	bB = Fn6936(m, W, hS)
	a = m.M
	if bB == 0 {
		q = W
		r = by
		goto d
	}
	h1 = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[42])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[42])))
	pE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[128])))
	pF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[129])))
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
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[130])))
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
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[131])))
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
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[132])))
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
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[133])))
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
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[134])))
	pV = m.Env.PySet_Add(m, v, pU)
	a = m.M
	if pV < dr {
		ar = v
		as = bP
		at = dr
		goto j
	}
	pW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pX = m.G19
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
	pZ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[42])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[135])))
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
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[112])))
	aS = Fn6937(m, p3)
	a = m.M
	if aS == 0 {
		c = b
		d = Z
		e = 68
		goto a
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[117])))
	bC = Fn6937(m, p5)
	a = m.M
	if bC == 0 {
		ao = 68
		ap = aS
		aq = dt
		goto i
	}
	bD = Fn6938(m, aS, bC)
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
	u = Fn6939(m, E)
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
	w = Fn6940(m, u)
	a = m.M
	if w == 0 {
		g = E
		h = cF
		i = u
		j = 0
		goto b
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[136])))
	p6 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[137])))
	s = Fn6941(m, w, u, iv, iv, p6, 0)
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
	p8 = m.Env.PyDict_SetItemString(m, s, p7+79663, E)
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
	p9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[138])))
	qa = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[117])))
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
	qc = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[139])))
	qd = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[140])))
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
	qf = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[141])))
	qg = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[142])))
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
	qi = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[143])))
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[137])))
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[42])))
	ql = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[144])))
	av = Fn6942(m, bQ+794656, du, qi, du, qj, qk, ql)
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
	qo = m.G23
	qp = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[145])))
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
	qs = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[138])))
	qt = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[117])))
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
	qv = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[141])))
	qw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[146])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[147])))
	qz = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[137])))
	qA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[42])))
	qB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[148])))
	aw = Fn6942(m, bS+794672, dv, qy, dv, qz, qA, qB)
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
	qE = m.G23
	qF = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[149])))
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
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[136])))
	aT = Fn6943(m, w, qJ, u, s)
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
	qL = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[42])))
	qM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[136])))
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
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[136])))
	bU = Fn6937(m, qP)
	a = m.M
	if bU == 0 {
		c = b
		d = aU
		e = iU
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bE = Fn6944(m, bU, b+52, -2147483648)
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
	qQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[42])))
	qR = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[150])))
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
	qT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[151])))
	qU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[82])))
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
	qW = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[141])))
	qX = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[152])))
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
	qZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[153])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[137])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[42])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[154])))
	aJ = Fn6942(m, bV+794688, cI, qZ, cI, q0, q1, q2)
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
	q4 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[42])))
	q5 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[153])))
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
	q7 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[155])))
	q8 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[122])))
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
	ra = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[156])))
	rb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[157])))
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
	rd = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[141])))
	re = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[158])))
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
	rg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[159])))
	rh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	ri = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[42])))
	rj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[160])))
	aK = Fn6942(m, bX+794704, cK, rg, cK, rh, ri, rj)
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
	rl = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[42])))
	rm = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[159])))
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
	ro = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[155])))
	rp = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[122])))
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
	rr = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[141])))
	rs = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[161])))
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
	ru = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[162])))
	rv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[137])))
	rw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[42])))
	rx = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[163])))
	aL = Fn6942(m, bZ+794720, cL, ru, cL, rv, rw, rx)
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
	rz = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[42])))
	rA = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[162])))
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
	rC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[45])))
	js = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[164])))
	rD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[137])))
	rE = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[165])))
	t = Fn6941(m, jr, rC, js, js, rD, rE)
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
	rF = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[166])))
	rG = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[119])))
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
	rI = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[141])))
	rJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[158])))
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
	rL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[167])))
	rM = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[137])))
	rN = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[42])))
	rO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[168])))
	ax = Fn6942(m, b1+794736, dz, rL, dz, rM, rN, rO)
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
	rR = m.G23
	rS = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[169])))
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
	rV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[155])))
	rW = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[122])))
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
	rY = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[170])))
	rZ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[121])))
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
	r1 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[171])))
	r2 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[124])))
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
	r4 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[141])))
	r5 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[158])))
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
	r7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[172])))
	r8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[137])))
	r9 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[42])))
	sa = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[173])))
	ay = Fn6942(m, b4+794752, 8, r7, dA, r8, r9, sa)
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
	sd = m.G23
	se = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[174])))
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
	sh = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[45])))
	si = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[164])))
	sj = m.G10
	aV = Fn6943(m, sj, si, sh, t)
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
	sl = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[42])))
	sm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[164])))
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
	so = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[45])))
	jW = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[175])))
	sp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[137])))
	f = Fn6941(m, dB, so, jW, jW, sp, dB)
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
	sq = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[176])))
	sr = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[93])))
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
	st = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[141])))
	su = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[158])))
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
	sw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[177])))
	sx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[137])))
	sy = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[42])))
	sz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[178])))
	az = Fn6942(m, b6+794768, dE, sw, dE, sx, sy, sz)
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
	sC = m.G23
	sD = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[169])))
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
	sG = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[141])))
	sH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[152])))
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
	sJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[179])))
	sK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[137])))
	sL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[42])))
	sM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[180])))
	aB = Fn6942(m, b8+794784, cN, sJ, cN, sK, sL, sM)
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
	sP = m.G23
	sQ = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[181])))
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
	sT = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[141])))
	sU = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[182])))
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
	sW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[183])))
	sX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[137])))
	sY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[42])))
	sZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[184])))
	aD = Fn6942(m, ca+794800, dF, sW, dF, sX, sY, sZ)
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
	s2 = m.G23
	s3 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[185])))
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
	s6 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[186])))
	s7 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[187])))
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
	s9 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[141])))
	ta = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[188])))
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
	tc = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[189])))
	td = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[137])))
	te = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[42])))
	tf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[190])))
	aE = Fn6942(m, cc+794816, cO, tc, cO, td, te, tf)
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
	ti = m.G23
	tj = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[191])))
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
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[192])))
	to = m.G34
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
	tq = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[166])))
	tr = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[119])))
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
	tt = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[155])))
	tu = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[122])))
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
	tw = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[170])))
	tx = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[121])))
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
	tz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[171])))
	tA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[124])))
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
	tC = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[192])))
	tD = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[152])))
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
	tF = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[141])))
	tG = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[158])))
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
	tI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[193])))
	tJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[137])))
	tK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[42])))
	tL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[194])))
	an = Fn6942(m, ce+794832, 8, tI, kH, tJ, tK, tL)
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
	tO = m.G23
	tP = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[174])))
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
	tS = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[45])))
	tT = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[175])))
	tU = m.G10
	aW = Fn6943(m, tU, tT, tS, f)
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
	tW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[42])))
	tX = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[175])))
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
	tZ = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[42])))
	t0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[195])))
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
	m.Env.PyErr_SetString(m, uc, ua+49811)
	a = m.M
	aG = c
	goto k
bn:
	lp = 0
	goto bo
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, o, p, q, g, h, c, i, e, j, k, l, n, b int32
	if l2 == 0 {
		goto b
	}
	d = 0
	f = m.Env.PyDict_Size(m, l2)
	a = m.M
	if f < d {
		b = d
		goto a
	}
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if p&4 != 0 {
		goto d
	}
	q = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if q == 0 {
		b = d
		goto a
	}
d:
	g = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if g == 0 {
		b = d
		goto a
	}
	c = g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
f:
	e = Fn8191(m, l0, l1, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return e
a:
	return b
b:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		c = h
		goto e
	}
	b = 0
	goto a
}
func Fn8247(m *base.Module, l0 int32) int32 {
	a := m.M
	var kM, e, kN, dP, kO, kP, kQ, dQ, dR, b7, cA, dS, dT, dU, dV, dW int32
	var dX, cB, kR, kS, kT, kU, cC, dY, cD, dZ, kV, d0, cE, kW, d1, kX int32
	var d2, d3, d4, d5, d6, d7, d8, cF, z, bi, d9, ea, cG, kY, kZ, aI int32
	var b8, ah, k0, k1, eb, ec, k2, ed, ee, cH, bj, k3, k4, cI, b9, cJ int32
	var cK, ca, cb, cL, cM, cc, cN, k5, k6, ef, eg, cd, k7, ce, eh, ei int32
	var k8, ej, ek, cO, cf, el, k9, em, en, cP, cQ, eo, ep, eq, er, es int32
	var cR, et, la, lb, lc, eu, aJ, ld, ev, cg, le, ew, lf, ex, lg, ey int32
	var ez, lh, bk, bl, eA, eB, eC, eD, eE, li, eF, lj, lk, ll, eG, bm int32
	var eH, eI, eJ, eK, lm, ln, cS, lo, lp, lq, eL, eM, eN, lr, ls, lt int32
	var lu, lv, cT, lw, lx, ly, lz, cU, lA, lB, eO, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, f int32
	var lW, lX, aK, eP, eQ, lY, lZ, l1, eR, eS, l2, l3, aL, eT, eU, l4 int32
	var l5, l6, eV, eW, l7, l8, aM, eX, eY, l9, ma, mb, eZ, e0, mc, md int32
	var aN, e1, e2, me, mf, mg, e3, e4, mh, mi, aO, e5, e6, mj, mk, ml int32
	var e7, e8, mm, mn, aP, e9, fa, mo, mp, mq, fb, fc, mr, ms, aQ, fd int32
	var fe, mt, mu, mv, ff, fg, mw, mx, aR, fh, fi, my, mz, mA, fj, fk int32
	var mB, mC, aS, fl, fm, mD, mE, mF, fn, fo, ch, mG, mH, mI, mJ, aT int32
	var fp, fq, mK, mL, mM, fr, fs, x, ft, bn, mN, mO, mP, mQ, fu, mR int32
	var mS, mT, mU, fv, mV, mW, mX, mY, fw, mZ, m0, m1, m2, cV, ci, fx int32
	var m3, m4, O, m5, bo, fy, fz, m6, m7, m8, fA, fB, y, fC, bp, m9 int32
	var na, nb, nc, fD, nd, ne, nf, ng, fE, nh, ni, nj, nk, fF, nl, nm int32
	var nn, no, cj, bq, np, nq, nr, ns, P, nt, br, fG, fH, nu, nv, nw int32
	var fI, fJ, bs, fK, nx, ny, nz, nA, Q, nB, nC, cW, fL, fM, fN, nD int32
	var nE, nF, fO, fP, bt, fQ, nG, nH, nI, nJ, R, nK, nL, cX, fR, fS int32
	var fT, nM, nN, nO, fU, fV, bu, fW, nP, nQ, nR, nS, S, nT, nU, cY int32
	var fX, fY, fZ, nV, nW, nX, f0, f1, bv, f2, nY, nZ, n0, n1, T, n2 int32
	var n3, cZ, f3, f4, f5, n4, n5, n6, f6, f7, c0, bw, n7, n8, n9, oa int32
	var ai, ob, f8, oc, od, oe, f9, ga, c1, bx, of, og, oh, oi, aj, oj int32
	var gb, ok, ol, om, gc, gd, by, ge, on, oo, op, oq, U, or, os, c2 int32
	var gf, gg, gh, ot, ou, ov, gi, gj, c3, bz, ow, ox, oy, oz, ak, oA int32
	var gk, oB, oC, oD, gl, gm, c4, bA, oE, oF, oG, oH, al, oI, gn, oJ int32
	var oK, oL, gp, gq, c5, bB, oM, oN, oO, oP, am, oQ, gr, oR, oS, oT int32
	var gs, gt, oU, oV, V, oW, gu, oX, gv, oY, oZ, aU, gw, gx, o0, o1 int32
	var aV, gy, gz, gA, gB, o2, o3, o4, gC, gD, o5, o6, W, o7, gE, o8 int32
	var gF, o9, pa, aW, gG, gH, pb, pc, aX, gI, gJ, gK, gL, pd, pe, pf int32
	var gM, gN, c6, bC, pg, ph, pi, pj, an, pk, gO, pl, pm, pn, gP, gQ int32
	var c7, bD, po, pp, pq, pr, ao, ps, gR, pt, pu, pv, gS, gT, c8, bE int32
	var pw, px, py, pz, ap, pA, gU, pB, pC, pD, gV, gW, c9, bF, pE, pF int32
	var pG, pH, aq, pI, gX, pJ, pK, pL, gY, gZ, da, pM, pN, pO, pP, pQ int32
	var pR, X, pS, g0, pT, g1, pU, pV, H, g2, g3, pW, pX, aY, g4, pY int32
	var pZ, aZ, g5, g6, a0, g7, g8, g9, ha, hb, hc, hd, p0, p1, p2, he int32
	var hf, p3, p4, a1, hg, hh, p5, p6, p7, hi, hj, A, hk, ck, p8, p9 int32
	var qa, qb, hl, qc, qd, qe, qf, hm, qg, qh, qi, qj, cl, bG, qk, ql int32
	var qm, qn, Y, qo, bH, hn, ho, qp, qq, qr, hp, hq, cm, qs, qt, I int32
	var qu, hr, qv, hs, qw, qx, ar, cn, ht, db, hu, qy, as, hv, a2, hw int32
	var hx, hy, hz, hA, dc, bI, qz, qA, qB, qC, at, dd, de, df, hB, qD int32
	var qE, dg, hC, a3, hD, hE, hF, hG, hH, hI, qF, qG, qH, hJ, hK, hL int32
	var co, qI, hM, qJ, qK, b, bJ, hN, qL, qM, qN, qO, J, qP, qQ, dh int32
	var hO, qR, qS, qT, hP, qU, qV, hQ, hR, hS, hT, hU, hV, bK, qW, qX int32
	var qY, qZ, a4, q0, hW, q1, q2, au, hX, hY, q3, q4, q5, hZ, q6, q7 int32
	var h0, h1, h2, h3, h4, h5, bL, q8, q9, ra, rb, a5, rc, h6, rd, re int32
	var av, h7, h8, rf, rg, rh, h9, ri, rj, ia, ib, ic, id, ie, ig, bM int32
	var rk, rl, rm, rn, a6, ro, ih, rp, rq, aw, ii, ij, rr, rs, rt, ik int32
	var ru, rv, il, im, in, io, ip, iq, bN, rw, rx, ry, rz, a7, rA, ir int32
	var rB, rC, ax, is, it, rD, rE, rF, iu, rG, rH, iv, iw, ix, iy, di int32
	var bO, rI, rJ, rK, rL, K, rM, rN, dj, iz, rO, rP, rQ, iA, rR, rS int32
	var iB, iC, iD, iE, dk, bP, rT, rU, rV, rW, Z, rX, rY, rZ, r0, iF int32
	var r1, r2, iG, iH, iI, iJ, dl, bQ, r3, r4, r5, r6, aa, r7, r8, r9 int32
	var sa, iK, sb, sc, iL, iM, iN, iO, dm, bR, sd, se, sf, sg, ab, sh int32
	var si, sj, sk, iP, sl, sm, iQ, iR, iS, iT, dn, bS, sn, so, sp, sq int32
	var ac, sr, ss, st, su, iU, sv, sw, iV, iW, iX, iY, do, bT, sx, sy int32
	var sz, sA, ad, sB, sC, sD, sE, iZ, sF, sG, i0, i1, i2, i3, dp, bU int32
	var sH, sI, sJ, sK, L, sL, sM, dq, i4, sN, sO, sP, i5, sQ, sR, i6 int32
	var i7, i8, i9, ja, sS, sT, sU, ay, sV, jb, jc, sW, sX, sY, jd, je int32
	var jf, jg, sZ, s0, a8, w, jh, ji, jj, dr, k, jk, jl, jm, jn, v int32
	var ds, jo, s1, s2, j, jp, s3, s4, jq, jr, bV, dt, s5, s6, ae, s7 int32
	var js, s8, jt, s9, ta, N, ju, jv, tb, jw, tc, jx, td, te, a9, jy int32
	var jz, jA, tf, tg, az, jB, jC, th, ti, tj, jD, tk, tl, jE, jF, jG int32
	var jH, du, dv, tm, tn, af, to, jI, tp, jJ, tq, tr, ag, jK, jL, ts int32
	var tt, tu, jM, tv, tw, jN, jO, jP, jQ, dw, dx, bW, tx, ty, tz, tA int32
	var ba, tB, jR, tC, tD, aA, jS, jT, tE, tF, tG, jU, tH, tI, jV, jW int32
	var jX, jY, dy, dz, bX, tJ, tK, tL, tM, bb, tN, jZ, tO, tP, aB, j0 int32
	var j1, tQ, tR, tS, j2, tT, tU, j3, j4, j5, j6, j7, tV, tW, aC, j8 int32
	var tX, j9, ka, tY, tZ, t0, kb, kc, kd, ke, kf, kg, kh, ki, bc, kj int32
	var kk, t1, t2, t3, kl, km, kn, bd, be, ko, kp, kq, aD, aE, aF, dA int32
	var g, h, i, dB, dC, dD, dE, kr, B, C, D, E, F, G, dF, cp int32
	var dG, dH, dI, dJ, dK, ks, kt, cq, cr, cs, ct, cu, cv, ku, kv, bY int32
	var bZ, b0, b1, b2, q, r, s, t, u, kw, kx, b3, b4, b5, b6, l int32
	var n, o, p, ky, kz, bf, bg, bh, cw, cx, cy, kA, kB, aG, aH, kC int32
	var kD, kE, t4, t5, t6, dL, dM, kF, kG, c, d, t7, kH, t8, t9, dN int32
	var kI, cz, ua, kJ, kK, ub, uc, ud, ue, uf, ug, kL, dO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kV, m5, nt, nB, nK, nT, n2, ob, oj, or, oA, oI, oQ, pk, ps, pA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pI, qo, qD, qP, q0, rc, ro, rA, rM, rX, r7, sh, sr, sB, sL, sV
	_, _, _ = tB, tN, tX
	kM = m.G0
	e = kM - 256
	m.G0 = e
	kN = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[196])))
	if dP == 0 {
		goto a5
	}
	if dP != l0 {
		goto a6
	}
	dO = 0
r:
	m.G0 = e + 256
	return dO
a5:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dQ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dQ + 1
a7:
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[196]))) = l0
	b7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[197]))) = b7
	cA = 0
	if b7 != 0 {
		goto a8
	}
	c = cA
	d = 1
a:
	t7 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[196])))
	if kH == 0 {
		goto a9
	}
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[197])))
	if c^1|base.B2i32(t9 == 0) != 0 {
		cz = kH
		goto ba
	}
	dN = m.G1
	Fn8278(m, dN+71332, d, dN+3209)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[196])))
	if kI == 0 {
		goto g
	}
	cz = kI
ba:
	ua = m.G1
	*(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[196]))) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kJ {
		goto g
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kK
	if kK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
g:
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[196])))
	if ug != 0 {
		goto bb
	}
	kL = -1
bc:
	dO = kL
	goto r
a6:
	kO = m.G1
	kP = m.G6
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	m.Env.PyErr_SetString(m, kQ, kO+97757)
	a = m.M
	dO = -1
	goto r
a8:
	dS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dS + 1
bd:
	dT = m.G1
	dU = m.Env.PyImport_AddModuleRef(m, dT+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[198]))) = dU
	if dU == 0 {
		c = cA
		d = 1
		goto a
	}
	dV = m.G1
	dW = m.Env.PyImport_AddModuleRef(m, dV+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[199]))) = dW
	if dW == 0 {
		c = cA
		d = 1
		goto a
	}
	dX = 0
	cB = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[196])))
	kS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[198])))
	kT = m.Env.PyObject_SetAttrString(m, kR, cB+79331, kS)
	a = m.M
	if !(dX <= kT) {
		c = dX
		d = 1
		goto a
	}
	kU = m.G7
	cC = *(*int32)(unsafe.Add(a, uint32(kU)))
	if cC&-65536 == 51314688 {
		goto be
	}
	dY = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cC)>>(uint(dY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cD + 71337
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cD + 50919
	dZ = e + 48
	kV = m.Env.PyOS_snprintf(m, dZ, int32(200), cD+70480, e+dY)
	a = m.M
	d0 = 1
	cE = 0
	kW = m.Env.PyErr_WarnEx(m, cE, dZ, d0)
	a = m.M
	if kW < cE {
		c = cE
		d = d0
		goto a
	}
be:
	d1 = 0
	kX = m.G1
	d2 = m.Env.PyTuple_New(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[200]))) = d2
	if d2 == 0 {
		c = d1
		d = 1
		goto a
	}
	d3 = 0
	d4 = m.G1
	d5 = m.Env.PyBytes_FromStringAndSize(m, d4+99017, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[201]))) = d5
	if d5 == 0 {
		c = d3
		d = 1
		goto a
	}
	d6 = 0
	d7 = m.G1
	d8 = m.Env.PyUnicode_FromStringAndSize(m, d7+99017, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[202]))) = d8
	if d8 == 0 {
		c = d6
		d = 1
		goto a
	}
	cF = 0
	z = m.Env.PyBytes_FromStringAndSize(m, cF, int32(4167))
	a = m.M
	if z == cF {
		c = cF
		d = 1
		goto a
	}
	bi = z + 16
	d9 = 0
	ea = d9
	cG = d9
bf:
	kY = m.G1
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY+430848+cG))))
	aI = ea
	b8 = kZ | 65280
	ah = cG + 1
bg:
	if b8&1 == 0 {
		goto bh
	}
	k0 = m.G1
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0+430848+ah))))
	*(*uint8)(unsafe.Add(a, uint32(bi+aI))) = uint8(k1)
	eb = 1
	ca = aI + eb
	cb = ah + eb
bi:
	if 4167 <= uint32(ca) {
		goto bj
	}
	if b8&512 == 0 {
		ea = ca
		cG = cb
		goto bf
	}
	aI = ca
	b8 = int32(uint32(b8) >> 1)
	ah = cb
	goto bg
bj:
	if cb != 2895 {
		goto bk
	}
	cL = 0
	cM = cL
	cc = cL
	cN = cL
bl:
	k5 = m.G1
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k5+429776+cc))))
	ef = k6 & 127
	eg = 0
	cd = m.Env.PyUnicode_DecodeUTF8(m, bi+cM, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cd
	if cd == eg {
		ce = cd
		goto s
	}
	if uint32(cN) < 32 {
		ce = cd
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ce = k7
s:
	if ce != 0 {
		goto bm
	}
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	c = 0
	d = 1
	goto a
bh:
	ec = ah + 2
	k2 = m.G1
	ed = k2 + 430848 + ah
	ee = int32(*(*int8)(unsafe.Add(a, uint32(ed))))
	cH = ee & 255
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ed+1))))
	if ee <= -1 {
		goto bn
	}
	cI = ec
	b9 = bj
	cJ = cH
u:
	cK = b9 + 3
	if cK == 0 {
		goto bo
	}
	base.MemoryCopy(m, bi+aI, bi+(aI-(cJ+b9))+-3, cK)
bo:
	ca = cK + aI
	cb = cI
	goto bi
bn:
	if !(base.I32_extend8_s(bj) < 0) {
		cI = ec
		b9 = bj & 31
		cJ = bj<<2&384 + cH
		goto u
	}
	k3 = m.G1
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3+430848+ah+2))))
	cI = ah + 3
	b9 = k4
	cJ = bj<<7&16256 + cH
	goto u
bk:
	t4 = m.G1
	t5 = m.G6
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	m.Env.PyErr_SetString(m, t6, t4+69012)
	a = m.M
	dL = 1
	dM = 0
	kF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kF {
		c = dM
		d = dL
		goto a
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kG
	if kG != 0 {
		c = dM
		d = dL
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = dM
	d = dL
	goto a
bp:
	cO = ej
	cf = -156
bq:
	el = m.G1
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(el+430688+cf+156))))
	em = k9 & 511
	en = m.Env.PyBytes_FromStringAndSize(m, bi+cO, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el+947236+cf+1492))) = en
	if en != 0 {
		goto br
	}
	cP = 1
	cQ = 0
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eo {
		c = cQ
		d = cP
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ep
	if ep != 0 {
		c = cQ
		d = cP
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = cQ
	d = cP
	goto a
bm:
	k8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k8+947236+cc+436))) = ce
	ej = cM + ef
	ek = cN + 1
	if ek != 225 {
		cM = ej
		cc = cc + 4
		cN = ek
		goto bl
	}
	goto bp
bs:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	cR = 436
bt:
	et = 1
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la+947236+cR)))
	lc = m.Env.PyObject_Hash(m, lb)
	a = m.M
	if lc == -1 {
		goto bu
	}
	eu = cR + 4
	if eu == 1492 {
		goto bv
	}
	cR = eu
	goto bt
br:
	eq = cf + 4
	if eq != 0 {
		cO = cO + em
		cf = eq
		goto bq
	}
	goto bs
bv:
	aJ = 0
	ld = m.G1
	ev = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[203]))) = ev
	if ev == aJ {
		c = aJ
		d = et
		goto a
	}
	cg = 1
	le = m.G1
	ew = m.Env.PyLong_FromLong(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[204]))) = ew
	if ew == 0 {
		c = aJ
		d = cg
		goto a
	}
	lf = m.G1
	ex = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[205]))) = ex
	if ex == 0 {
		c = aJ
		d = cg
		goto a
	}
	lg = m.G1
	ey = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[206]))) = ey
	if ey == 0 {
		c = aJ
		d = cg
		goto a
	}
	ez = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ez == 0 {
		goto j
	}
	lh = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, lh+86372, int32(9))
	a = m.M
	if bk == 0 {
		goto j
	}
	bl = m.Env.PyObject_GetItem(m, ez, bk)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eA {
		goto w
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eB
	if eB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	if bl == 0 {
		goto j
	}
	eC = m.Env.PyObject_IsTrue(m, bl)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if eC == -1 {
		goto j
	}
	li = m.G1
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[207]))) = eC
bw:
	ll = m.G10
	*(*int32)(unsafe.Add(a, uint32(e))) = ll
	eG = 1
	bm = m.Env.PyTuple_Pack(m, eG, e)
	a = m.M
	if bm == 0 {
		goto bx
	}
	eH = m.G1
	eI = Fn8248(m, 0, eH+816592, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[208]))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eJ {
		cS = eI
		goto by
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eK
	if eK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bz:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[208])))
	cS = ln
by:
	if cS != 0 {
		eL = cS
		goto y
	}
bx:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto bA
	}
	c = eG
	d = 1
	goto a
bu:
	c = 0
	d = et
	goto a
j:
	eF = 1
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[207]))) = eF
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk == 0 {
		goto bw
	}
	c = eF
	d = 1
	goto a
y:
	eM = m.G1
	eN = Fn8248(m, eL, eM+816680, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[209]))) = eN
	if eN != 0 {
		goto bB
	}
	lr = m.Env.PyErr_Occurred(m)
	a = m.M
	if lr != 0 {
		goto c
	}
bB:
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls != 0 {
		goto c
	}
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt != 0 {
		goto c
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[210])))
	if lv == 0 {
		goto bC
	}
	cT = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[196])))
	lx = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[211])))
	ly = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[212])))
	lz = m.Env.PyObject_SetAttr(m, lw, lx, ly)
	a = m.M
	if lz < 0 {
		goto c
	}
bC:
	cU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cU == 0 {
		goto c
	}
	lA = m.G1
	lB = m.Env.PyDict_GetItemString(m, cU, lA+71337)
	a = m.M
	if lB != 0 {
		goto bD
	}
	eO = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[196])))
	lD = m.Env.PyDict_SetItemString(m, cU, eO+71337, lC)
	a = m.M
	if lD < 0 {
		goto c
	}
bD:
	lE = Fn8249(m)
	a = m.M
	if lE < 0 {
		goto c
	}
	lF = Fn8250(m)
	a = m.M
	if lF < 0 {
		goto c
	}
	lG = Fn8251(m)
	a = m.M
	if lG < 0 {
		goto c
	}
	lH = Fn8252(m)
	a = m.M
	if lH < 0 {
		goto c
	}
	lI = Fn8253(m)
	a = m.M
	if lI < 0 {
		goto c
	}
	lJ = Fn8254(m)
	a = m.M
	if lJ < 0 {
		goto c
	}
	lK = Fn8255(m)
	a = m.M
	if lK < 0 {
		goto c
	}
	lL = Fn8256(m)
	a = m.M
	if lL < 0 {
		goto c
	}
	lM = Fn8257(m)
	a = m.M
	if lM < 0 {
		goto c
	}
	lN = Fn8258(m)
	a = m.M
	if lN < 0 {
		goto c
	}
	lO = Fn8259(m)
	a = m.M
	if lO < 0 {
		goto c
	}
	lP = Fn8260(m)
	a = m.M
	if lP < 0 {
		goto c
	}
	lQ = Fn8261(m)
	a = m.M
	if lQ < 0 {
		goto c
	}
	lR = Fn8262(m)
	a = m.M
	if lR < 0 {
		goto c
	}
	lS = Fn8263(m)
	a = m.M
	if lS < 0 {
		goto c
	}
	lT = Fn8264(m)
	a = m.M
	if lT < 0 {
		goto c
	}
	lU = Fn8265(m)
	a = m.M
	if lU < 0 {
		goto c
	}
	lV = Fn8266(m)
	a = m.M
	if lV < 0 {
		goto c
	}
	f = 1
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[213])))
	aK = Fn8267(m, lX)
	a = m.M
	if aK != 0 {
		goto bE
	}
	c = f
	d = 3
	goto a
bA:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[208])))
	eL = lq
	goto y
c:
	kE = 1
	c = kE
	d = kE
	goto a
bE:
	eP = 0
	eQ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[197])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[213])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, aK)
	a = m.M
	if eP <= l1 {
		goto bF
	}
	g = 3
	h = aK
	i = eP
b:
	dB = g
	dC = h
	dD = i
	dE = 0
z:
	kr = 0
	B = dB
	C = dC
	D = dD
	E = dE
	F = kr
	G = kr
f:
	dF = B
	cp = C
	dG = D
	dH = 0
	dI = E
	dJ = F
	dK = G
bG:
	ks = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ks {
		goto A
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kt
	if kt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
A:
	if dG == 0 {
		bY = dF
		bZ = dH
		b0 = dI
		b1 = dJ
		b2 = dK
		goto l
	}
	cq = dF
	cr = dG
	cs = dH
	ct = dI
	cu = dJ
	cv = dK
bH:
	ku = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ku {
		bY = cq
		bZ = cs
		b0 = ct
		b1 = cu
		b2 = cv
		goto l
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kv
	if kv != 0 {
		bY = cq
		bZ = cs
		b0 = ct
		b1 = cu
		b2 = cv
		goto l
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	bY = cq
	bZ = cs
	b0 = ct
	b1 = cu
	b2 = cv
l:
	if b0 == 0 {
		b3 = bY
		b4 = bZ
		b5 = b1
		b6 = b2
		goto m
	}
	q = bY
	r = bZ
	s = b0
	t = b1
	u = b2
e:
	kw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kw {
		b3 = q
		b4 = r
		b5 = t
		b6 = u
		goto m
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kx
	if kx != 0 {
		b3 = q
		b4 = r
		b5 = t
		b6 = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b3 = q
	b4 = r
	b5 = t
	b6 = u
m:
	if b5 == 0 {
		bf = b3
		bg = b4
		bh = b6
		goto k
	}
	l = b3
	n = b4
	o = b5
	p = b6
d:
	ky = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ky {
		bf = l
		bg = n
		bh = p
		goto k
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kz
	if kz != 0 {
		bf = l
		bg = n
		bh = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bf = l
	bg = n
	bh = p
k:
	if bh == 0 {
		aG = bf
		aH = bg
		goto n
	}
	cw = bf
	cx = bg
	cy = bh
bI:
	kA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kA {
		aG = cw
		aH = cx
		goto n
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kB
	if kB != 0 {
		aG = cw
		aH = cx
		goto n
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	aG = cw
	aH = cx
n:
	if aH == 0 {
		c = f
		d = aG
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kC {
		c = f
		d = aG
		goto a
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kD
	if kD != 0 {
		c = f
		d = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = f
	d = aG
	goto a
bF:
	eR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eR {
		goto B
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eS
	if eS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[214])))
	aL = Fn8267(m, l3)
	a = m.M
	if aL == 0 {
		c = f
		d = 4
		goto a
	}
	eT = 0
	eU = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[197])))
	l5 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[214])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aL)
	a = m.M
	if !(eT <= l6) {
		g = 4
		h = aL
		i = eT
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto C
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
C:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[215])))
	aM = Fn8267(m, l8)
	a = m.M
	if aM == 0 {
		c = f
		d = 5
		goto a
	}
	eX = 0
	eY = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[197])))
	ma = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[215])))
	mb = m.Env.PyDict_SetItem(m, l9, ma, aM)
	a = m.M
	if !(eX <= mb) {
		g = 5
		h = aM
		i = eX
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[216])))
	aN = Fn8267(m, md)
	a = m.M
	if aN == 0 {
		c = f
		d = 6
		goto a
	}
	e1 = 0
	e2 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[197])))
	mf = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[216])))
	mg = m.Env.PyDict_SetItem(m, me, mf, aN)
	a = m.M
	if !(e1 <= mg) {
		g = 6
		h = aN
		i = e1
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		goto E
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[217])))
	aO = Fn8267(m, mi)
	a = m.M
	if aO == 0 {
		c = f
		d = 7
		goto a
	}
	e5 = 0
	e6 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[197])))
	mk = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[217])))
	ml = m.Env.PyDict_SetItem(m, mj, mk, aO)
	a = m.M
	if !(e5 <= ml) {
		g = 7
		h = aO
		i = e5
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[218])))
	aP = Fn8267(m, mn)
	a = m.M
	if aP == 0 {
		c = f
		d = 8
		goto a
	}
	e9 = 0
	fa = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[197])))
	mp = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[218])))
	mq = m.Env.PyDict_SetItem(m, mo, mp, aP)
	a = m.M
	if !(e9 <= mq) {
		g = 8
		h = aP
		i = e9
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fc
	if fc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[219])))
	aQ = Fn8267(m, ms)
	a = m.M
	if aQ == 0 {
		c = f
		d = 9
		goto a
	}
	fd = 0
	fe = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[197])))
	mu = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[219])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, aQ)
	a = m.M
	if !(fd <= mv) {
		g = 9
		h = aQ
		i = fd
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
H:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[220])))
	aR = Fn8267(m, mx)
	a = m.M
	if aR == 0 {
		c = f
		d = 10
		goto a
	}
	fh = 0
	fi = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[197])))
	mz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[220])))
	mA = m.Env.PyDict_SetItem(m, my, mz, aR)
	a = m.M
	if !(fh <= mA) {
		g = 10
		h = aR
		i = fh
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto I
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[221])))
	aS = Fn8267(m, mC)
	a = m.M
	if aS == 0 {
		c = f
		d = 11
		goto a
	}
	fl = 0
	fm = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[197])))
	mE = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[221])))
	mF = m.Env.PyDict_SetItem(m, mD, mE, aS)
	a = m.M
	if !(fl <= mF) {
		g = 11
		h = aS
		i = fl
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fn {
		goto J
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fo
	if fo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
J:
	ch = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = mJ
	aT = Fn8268(m, e+48)
	a = m.M
	if aT == 0 {
		c = f
		d = 14
		goto a
	}
	fp = 0
	fq = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[197])))
	mL = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[226])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, aT)
	a = m.M
	if !(fp <= mM) {
		g = 14
		h = aT
		i = fp
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto K
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fs
	if fs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
K:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = f
		d = 16
		goto a
	}
	ft = 0
	bn = 16
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[227])))
	mP = m.G5
	mQ = m.Env.PyDict_SetItem(m, x, mO, mP)
	a = m.M
	if mQ < ft {
		g = bn
		h = x
		i = ft
		goto b
	}
	fu = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[228])))
	mT = m.G5
	mU = m.Env.PyDict_SetItem(m, x, mS, mT)
	a = m.M
	if mU < fu {
		g = bn
		h = x
		i = fu
		goto b
	}
	fv = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[229])))
	mX = m.G34
	mY = m.Env.PyDict_SetItem(m, x, mW, mX)
	a = m.M
	if mY < fv {
		g = bn
		h = x
		i = fv
		goto b
	}
	fw = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[230])))
	m1 = m.G34
	m2 = m.Env.PyDict_SetItem(m, x, m0, m1)
	a = m.M
	if m2 < fw {
		g = bn
		h = x
		i = fw
		goto b
	}
	cV = 0
	ci = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[222])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[197])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[231])))
	O = Fn8269(m, ci+816080, cV, fx, cV, fx, m3, m4)
	a = m.M
	if O == 0 {
		dB = bn
		dC = x
		dD = 0
		dE = cV
		goto z
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = x
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
	if bo == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	fy = 0
	fz = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[197])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[222])))
	m8 = m.Env.PyDict_SetItem(m, m6, m7, O)
	a = m.M
	if fy <= m8 {
		goto bJ
	}
	aD = 16
	aE = O
	aF = fy
h:
	dA = 0
	cq = aD
	cr = aE
	cs = dA
	ct = aF
	cu = dA
	cv = dA
	goto bH
bJ:
	fA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fA {
		goto L
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	if fB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = f
		d = 46
		goto a
	}
	fC = 0
	bp = 46
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[227])))
	nb = m.G5
	nc = m.Env.PyDict_SetItem(m, y, na, nb)
	a = m.M
	if nc < fC {
		aD = bp
		aE = y
		aF = fC
		goto h
	}
	fD = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[228])))
	nf = m.G5
	ng = m.Env.PyDict_SetItem(m, y, ne, nf)
	a = m.M
	if ng < fD {
		aD = bp
		aE = y
		aF = fD
		goto h
	}
	fE = 0
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[229])))
	nj = m.G34
	nk = m.Env.PyDict_SetItem(m, y, ni, nj)
	a = m.M
	if nk < fE {
		aD = bp
		aE = y
		aF = fE
		goto h
	}
	fF = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[230])))
	nn = m.G34
	no = m.Env.PyDict_SetItem(m, y, nm, nn)
	a = m.M
	if no < fF {
		aD = bp
		aE = y
		aF = fF
		goto h
	}
	cj = 0
	bq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[223])))
	nq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[222])))
	nr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[197])))
	ns = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[232])))
	P = Fn8269(m, bq+816096, cj, np, cj, nq, nr, ns)
	a = m.M
	if P == cj {
		aD = bp
		aE = y
		aF = cj
		goto h
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = y
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	if br == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	fG = 0
	fH = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[197])))
	nv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[223])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, P)
	a = m.M
	if !(fG <= nw) {
		g = 46
		h = P
		i = fG
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fI {
		goto M
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	if fJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	bs = m.G1
	fK = 0
	nx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[233])))
	ny = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[222])))
	nz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[197])))
	nA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[234])))
	Q = Fn8269(m, bs+816112, fK, nx, fK, ny, nz, nA)
	a = m.M
	if Q == 0 {
		c = f
		d = 90
		goto a
	}
	nB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cW
	fL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fL {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fL + 1
bK:
	fM = 0
	fN = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[197])))
	nE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[233])))
	nF = m.Env.PyDict_SetItem(m, nD, nE, Q)
	a = m.M
	if !(fM <= nF) {
		g = 90
		h = Q
		i = fM
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fO {
		goto N
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fP
	if fP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	bt = m.G1
	fQ = 0
	nG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[236])))
	nH = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[222])))
	nI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[197])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[237])))
	R = Fn8269(m, bt+816128, fQ, nG, fQ, nH, nI, nJ)
	a = m.M
	if R == 0 {
		c = f
		d = 135
		goto a
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nL = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cX
	fR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fR {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fR + 1
bL:
	fS = 0
	fT = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[197])))
	nN = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[236])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, R)
	a = m.M
	if !(fS <= nO) {
		g = 135
		h = R
		i = fS
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fU {
		goto O
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fV
	if fV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	bu = m.G1
	fW = 0
	nP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[238])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[222])))
	nR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[197])))
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[239])))
	S = Fn8269(m, bu+816144, fW, nP, fW, nQ, nR, nS)
	a = m.M
	if S == 0 {
		c = f
		d = 141
		goto a
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	nU = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cY
	fX = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fX + 1
bM:
	fY = 0
	fZ = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[197])))
	nW = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[238])))
	nX = m.Env.PyDict_SetItem(m, nV, nW, S)
	a = m.M
	if !(fY <= nX) {
		g = 141
		h = S
		i = fY
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f0 {
		goto P
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	bv = m.G1
	f2 = 0
	nY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[240])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[222])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[197])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[241])))
	T = Fn8269(m, bv+816160, f2, nY, f2, nZ, n0, n1)
	a = m.M
	if T == 0 {
		c = f
		d = 155
		goto a
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	n3 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cZ
	f3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f3 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f3 + 1
bN:
	f4 = 0
	f5 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[197])))
	n5 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[240])))
	n6 = m.Env.PyDict_SetItem(m, n4, n5, T)
	a = m.M
	if !(f4 <= n6) {
		g = 155
		h = T
		i = f4
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto Q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	c0 = 0
	bw = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[242])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[222])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[197])))
	oa = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[243])))
	ai = Fn8269(m, bw+816176, c0, n7, c0, n8, n9, oa)
	a = m.M
	if ai == 0 {
		c = f
		d = 164
		goto a
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	f8 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[197])))
	od = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[242])))
	oe = m.Env.PyDict_SetItem(m, oc, od, ai)
	a = m.M
	if !(0 <= oe) {
		g = 164
		h = ai
		i = c0
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f9 {
		goto R
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ga
	if ga != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
R:
	c1 = 0
	bx = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[244])))
	og = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[222])))
	oh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[197])))
	oi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[245])))
	aj = Fn8269(m, bx+816192, c1, of, c1, og, oh, oi)
	a = m.M
	if aj == 0 {
		c = f
		d = 198
		goto a
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gb = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[197])))
	ol = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[244])))
	om = m.Env.PyDict_SetItem(m, ok, ol, aj)
	a = m.M
	if !(0 <= om) {
		g = 198
		h = aj
		i = c1
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	by = m.G1
	ge = 0
	on = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[246])))
	oo = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[222])))
	op = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[197])))
	oq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[247])))
	U = Fn8269(m, by+816208, ge, on, ge, oo, op, oq)
	a = m.M
	if U == 0 {
		c = f
		d = 203
		goto a
	}
	or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	os = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = c2
	gf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gf {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gf + 1
bO:
	gg = 0
	gh = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[197])))
	ou = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[246])))
	ov = m.Env.PyDict_SetItem(m, ot, ou, U)
	a = m.M
	if !(gg <= ov) {
		g = 203
		h = U
		i = gg
		goto b
	}
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto T
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	c3 = 0
	bz = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[248])))
	ox = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[222])))
	oy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[197])))
	oz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[249])))
	ak = Fn8269(m, bz+816224, c3, ow, c3, ox, oy, oz)
	a = m.M
	if ak == 0 {
		c = f
		d = 214
		goto a
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	gk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[197])))
	oC = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[248])))
	oD = m.Env.PyDict_SetItem(m, oB, oC, ak)
	a = m.M
	if !(0 <= oD) {
		g = 214
		h = ak
		i = c3
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gl {
		goto U
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gm
	if gm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	c4 = 0
	bA = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[250])))
	oF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[222])))
	oG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[197])))
	oH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[251])))
	al = Fn8269(m, bA+816240, c4, oE, c4, oF, oG, oH)
	a = m.M
	if al == 0 {
		c = f
		d = 225
		goto a
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gn = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[197])))
	oK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[250])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, al)
	a = m.M
	if !(0 <= oL) {
		g = 225
		h = al
		i = c4
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	c5 = 0
	bB = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[252])))
	oN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[222])))
	oO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[197])))
	oP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[253])))
	am = Fn8269(m, bB+816256, c5, oM, c5, oN, oO, oP)
	a = m.M
	if am == 0 {
		c = f
		d = 236
		goto a
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gr = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[197])))
	oS = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[252])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, am)
	a = m.M
	if !(0 <= oT) {
		g = 236
		h = am
		i = c5
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gs {
		goto W
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gt
	if gt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[215])))
	V = Fn8270(m, oV)
	a = m.M
	if V == 0 {
		c = f
		d = 242
		goto a
	}
	oW = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[254])))
	oX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if gv == 0 {
		goto bP
	}
	oY = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, V, gu)
	a = m.M
	aU = oY
bQ:
	if aU != 0 {
		goto bR
	}
	dd = 242
	de = 0
	df = V
X:
	hB = 0
	q = dd
	r = de
	s = df
	t = hB
	u = hB
	goto e
bP:
	oZ = m.Env.PyObject_GetAttr(m, V, gu)
	a = m.M
	aU = oZ
	goto bQ
Y:
	kq = 0
	l = ko
	n = kq
	o = kp
	p = kq
	goto d
i:
	B = bd
	C = j
	D = be
	E = 0
	F = v
	G = k
	goto f
bS:
	if 1073741823 < cn {
		c = f
		d = cm
		goto a
	}
	kn = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kn
	if kn != 0 {
		c = f
		d = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = f
	d = cm
	goto a
bT:
	qD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qE = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dg
	hC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hC + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = at
	a3 = Fn8271(m, a2, e+52, -2147483647)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hD {
		goto Z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	hF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hF {
		goto aa
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hG
	if hG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	if a3 != 0 {
		goto bV
	}
	c = f
	d = 334
	goto a
bR:
	gw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gw {
		goto ab
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gx
	if gx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = o1
	aV = Fn8271(m, aU, e+52, -2147483647)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gy {
		goto ac
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gz
	if gz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ac:
	if aV == 0 {
		c = f
		d = 242
		goto a
	}
	gA = 0
	gB = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[197])))
	o3 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[257])))
	o4 = m.Env.PyDict_SetItem(m, o2, o3, aV)
	a = m.M
	if !(gA <= o4) {
		g = 242
		h = aV
		i = gA
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		goto ad
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gD
	if gD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ad:
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[215])))
	W = Fn8270(m, o6)
	a = m.M
	if W == 0 {
		c = f
		d = 243
		goto a
	}
	o7 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[254])))
	o8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(o8)+72))
	if gF == 0 {
		goto bW
	}
	o9 = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, W, gE)
	a = m.M
	aW = o9
bX:
	if aW != 0 {
		goto bY
	}
	aD = 243
	aE = W
	aF = 0
	goto h
bW:
	pa = m.Env.PyObject_GetAttr(m, W, gE)
	a = m.M
	aW = pa
	goto bX
bY:
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto ae
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = pc
	aX = Fn8271(m, aW, e+52, -2147483647)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gI {
		goto af
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gJ
	if gJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
af:
	if aX == 0 {
		c = f
		d = 243
		goto a
	}
	gK = 0
	gL = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[197])))
	pe = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[259])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, aX)
	a = m.M
	if !(gK <= pf) {
		g = 243
		h = aX
		i = gK
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gM {
		goto ag
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gN
	if gN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ag:
	c6 = 0
	bC = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[260])))
	ph = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[222])))
	pi = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[197])))
	pj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[261])))
	an = Fn8269(m, bC+816272, c6, pg, c6, ph, pi, pj)
	a = m.M
	if an == 0 {
		c = f
		d = 245
		goto a
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gO = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[197])))
	pm = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[260])))
	pn = m.Env.PyDict_SetItem(m, pl, pm, an)
	a = m.M
	if !(0 <= pn) {
		g = 245
		h = an
		i = c6
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto ah
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	c7 = 0
	bD = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[262])))
	pp = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[222])))
	pq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[197])))
	pr = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[263])))
	ao = Fn8269(m, bD+816288, c7, po, c7, pp, pq, pr)
	a = m.M
	if ao == 0 {
		c = f
		d = 252
		goto a
	}
	ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	gR = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[197])))
	pu = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[262])))
	pv = m.Env.PyDict_SetItem(m, pt, pu, ao)
	a = m.M
	if !(0 <= pv) {
		g = 252
		h = ao
		i = c7
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gS {
		goto ai
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gT
	if gT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ai:
	c8 = 0
	bE = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[264])))
	px = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[222])))
	py = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[197])))
	pz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[265])))
	ap = Fn8269(m, bE+816304, c8, pw, c8, px, py, pz)
	a = m.M
	if ap == 0 {
		c = f
		d = 255
		goto a
	}
	pA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	gU = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[197])))
	pC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[264])))
	pD = m.Env.PyDict_SetItem(m, pB, pC, ap)
	a = m.M
	if !(0 <= pD) {
		g = 255
		h = ap
		i = c8
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gV {
		goto aj
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gW
	if gW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aj:
	c9 = 0
	bF = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[224])))
	pF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[222])))
	pG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[197])))
	pH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[266])))
	aq = Fn8269(m, bF+816320, c9, pE, c9, pF, pG, pH)
	a = m.M
	if aq == 0 {
		c = f
		d = 261
		goto a
	}
	pI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gX = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[197])))
	pK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[224])))
	pL = m.Env.PyDict_SetItem(m, pJ, pK, aq)
	a = m.M
	if !(0 <= pL) {
		g = 261
		h = aq
		i = c9
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gY {
		goto ak
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gZ
	if gZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ak:
	da = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[197])))
	pN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[267])))
	pO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[268])))
	pP = m.Env.PyDict_SetItem(m, pM, pN, pO)
	a = m.M
	if !(0 <= pP) {
		c = f
		d = 274
		goto a
	}
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[214])))
	X = Fn8270(m, pR)
	a = m.M
	if X == 0 {
		c = f
		d = 275
		goto a
	}
	pS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[269])))
	pT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(pT)+72))
	if g1 == 0 {
		goto bZ
	}
	pU = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, X, g0)
	a = m.M
	H = pU
b0:
	if H != 0 {
		goto b1
	}
	g = 275
	h = X
	i = 0
	goto b
bZ:
	pV = m.Env.PyObject_GetAttr(m, X, g0)
	a = m.M
	H = pV
	goto b0
b1:
	g2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g2 {
		goto al
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g3
	if g3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[214])))
	aY = Fn8270(m, pX)
	a = m.M
	if aY == 0 {
		dd = 275
		de = 0
		df = H
		goto X
	}
	g4 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[270])))
	pZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[203])))
	aZ = Fn8272(m, aY, pY, pZ)
	a = m.M
	if aZ == 0 {
		dB = 275
		dC = aY
		dD = 0
		dE = H
		goto z
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g5 {
		goto am
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g6
	if g6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	a0 = Fn8273(m, H, aZ)
	a = m.M
	if a0 == 0 {
		g7 = 0
		q = 275
		r = g7
		s = H
		t = aZ
		u = g7
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g8 {
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g9
	if g9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	ha = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ha {
		goto ao
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hb
	if hb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ao:
	hc = 0
	hd = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[197])))
	p1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[271])))
	p2 = m.Env.PyDict_SetItem(m, p0, p1, a0)
	a = m.M
	if !(hc <= p2) {
		g = 275
		h = a0
		i = hc
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < he {
		goto ap
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf
	if hf != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ap:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[272])))
	a1 = Fn8271(m, p4, e+52, -2147483648)
	a = m.M
	if a1 == 0 {
		c = f
		d = 276
		goto a
	}
	hg = 0
	hh = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[197])))
	p6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[273])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, a1)
	a = m.M
	if !(hg <= p7) {
		g = 276
		h = a1
		i = hg
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hi {
		goto aq
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hj
	if hj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aq:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = f
		d = 279
		goto a
	}
	hk = 0
	ck = 279
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[229])))
	qa = m.G34
	qb = m.Env.PyDict_SetItem(m, A, p9, qa)
	a = m.M
	if qb < hk {
		g = ck
		h = A
		i = hk
		goto b
	}
	hl = 0
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[230])))
	qe = m.G34
	qf = m.Env.PyDict_SetItem(m, A, qd, qe)
	a = m.M
	if qf < hl {
		g = ck
		h = A
		i = hl
		goto b
	}
	hm = 0
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[274])))
	qi = m.G5
	qj = m.Env.PyDict_SetItem(m, A, qh, qi)
	a = m.M
	if qj < hm {
		g = ck
		h = A
		i = hm
		goto b
	}
	cl = 0
	bG = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[225])))
	ql = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[222])))
	qm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[197])))
	qn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[275])))
	Y = Fn8269(m, bG+816336, cl, qk, cl, ql, qm, qn)
	a = m.M
	if Y == cl {
		g = ck
		h = A
		i = cl
		goto b
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = A
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
	if bH == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	hn = 0
	ho = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[197])))
	qq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[225])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, Y)
	a = m.M
	if !(hn <= qr) {
		l = 279
		n = 0
		o = Y
		p = hn
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hp {
		goto ar
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hq
	if hq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	cm = 334
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[217])))
	I = Fn8270(m, qt)
	a = m.M
	if I == 0 {
		c = f
		d = cm
		goto a
	}
	qu = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[276])))
	qv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if hs == 0 {
		goto b2
	}
	qw = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, I, hr)
	a = m.M
	ar = qw
b3:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar == 0 {
		goto bS
	}
	if 1073741823 < cn {
		goto as
	}
	ht = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ht
	if ht != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = db
	hu = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = qy
	as = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[277])))
	if as == db {
		hA = ar
		goto b4
	}
	hv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hv {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hv + 1
b5:
	a2 = m.Env.PyObject_Vectorcall(m, ar, e+52, int32(-2147483648), as)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hw {
		goto at
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hx
	if hx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	hy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hy {
		goto au
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hz
	if hz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	if a2 != 0 {
		goto b6
	}
	hA = 0
b4:
	bf = 334
	bg = db
	bh = hA
	goto k
b2:
	qx = m.Env.PyObject_GetAttr(m, I, hr)
	a = m.M
	ar = qx
	goto b3
b6:
	dc = 0
	bI = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[278])))
	qA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[222])))
	qB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[197])))
	qC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[279])))
	at = Fn8269(m, bI+816352, dc, qz, dc, qA, qB, qC)
	a = m.M
	if at != 0 {
		goto bT
	}
	dd = 334
	de = dc
	df = a2
	goto X
bV:
	hH = 0
	hI = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[197])))
	qG = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[278])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, a3)
	a = m.M
	if !(hH <= qH) {
		l = 334
		n = 0
		o = a3
		p = hH
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hJ {
		goto av
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hK
	if hK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	hL = 0
	co = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[200])))
	hM = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[280])))
	qJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[222])))
	qK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[281])))
	b = Fn8274(m, hL, qI, hM, hM, qJ, qK)
	a = m.M
	if b == 0 {
		c = f
		d = 343
		goto a
	}
	bJ = m.G1
	hN = 0
	qL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[282])))
	qM = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[222])))
	qN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[197])))
	qO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[283])))
	J = Fn8269(m, bJ+816368, hN, qL, hN, qM, qN, qO)
	a = m.M
	if J == 0 {
		l = 347
		n = 0
		o = b
		p = hL
		goto d
	}
	qP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	qQ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = dh
	hO = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hO + 1
b7:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qS = m.G23
	qT = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[285])))
	if qR != qS {
		goto b8
	}
	qU = m.Env.PyDict_SetItem(m, b, hP, J)
	a = m.M
	hQ = qU
b9:
	hR = 0
	if hR <= hQ {
		goto ca
	}
	q = 347
	r = hR
	s = J
	t = b
	u = 0
	goto e
b8:
	qV = m.Env.PyObject_SetItem(m, b, hP, J)
	a = m.M
	hQ = qV
	goto b9
ca:
	hS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hS {
		goto aw
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hT
	if hT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	hU = 355
	hV = 0
	bK = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[286])))
	qX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[222])))
	qY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[197])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[287])))
	a4 = Fn8269(m, bK+816384, 1, qW, hV, qX, qY, qZ)
	a = m.M
	if a4 == 0 {
		l = hU
		n = 0
		o = b
		p = hV
		goto d
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a4
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hW
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[288])))
	au = Fn8271(m, q2, e+52, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hX {
		goto ax
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hY
	if hY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ax:
	if au == 0 {
		l = hU
		n = 0
		o = b
		p = hW
		goto d
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q4 = m.G23
	q5 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[289])))
	if q3 != q4 {
		goto cb
	}
	q6 = m.Env.PyDict_SetItem(m, b, hZ, au)
	a = m.M
	h0 = q6
cc:
	h1 = 0
	if h1 <= h0 {
		goto cd
	}
	q = 355
	r = h1
	s = au
	t = b
	u = 0
	goto e
cb:
	q7 = m.Env.PyObject_SetItem(m, b, hZ, au)
	a = m.M
	h0 = q7
	goto cc
cd:
	h2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h2 {
		goto ay
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h3
	if h3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	h4 = 361
	h5 = 0
	bL = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[290])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[222])))
	ra = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[197])))
	rb = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[291])))
	a5 = Fn8269(m, bL+816400, 1, q8, h5, q9, ra, rb)
	a = m.M
	if a5 == 0 {
		l = h4
		n = 0
		o = b
		p = h5
		goto d
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a5
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h6
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[288])))
	av = Fn8271(m, re, e+52, -2147483647)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h7 {
		goto az
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h8
	if h8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
az:
	if av == 0 {
		l = h4
		n = 0
		o = b
		p = h6
		goto d
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rg = m.G23
	rh = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[292])))
	if rf != rg {
		goto ce
	}
	ri = m.Env.PyDict_SetItem(m, b, h9, av)
	a = m.M
	ia = ri
cf:
	ib = 0
	if ib <= ia {
		goto cg
	}
	q = 361
	r = ib
	s = av
	t = b
	u = 0
	goto e
ce:
	rj = m.Env.PyObject_SetItem(m, b, h9, av)
	a = m.M
	ia = rj
	goto cf
cg:
	ic = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ic {
		goto aA
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = id
	if id != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aA:
	ie = 367
	ig = 0
	bM = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[293])))
	rl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[222])))
	rm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[197])))
	rn = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[294])))
	a6 = Fn8269(m, bM+816416, 1, rk, ig, rl, rm, rn)
	a = m.M
	if a6 == 0 {
		l = ie
		n = 0
		o = b
		p = ig
		goto d
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a6
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ih
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[288])))
	aw = Fn8271(m, rq, e+52, -2147483647)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ii {
		goto aB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ij
	if ij != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	if aw == 0 {
		l = ie
		n = 0
		o = b
		p = ih
		goto d
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rs = m.G23
	rt = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[295])))
	if rr != rs {
		goto ch
	}
	ru = m.Env.PyDict_SetItem(m, b, ik, aw)
	a = m.M
	il = ru
ci:
	im = 0
	if im <= il {
		goto cj
	}
	q = 367
	r = im
	s = aw
	t = b
	u = 0
	goto e
ch:
	rv = m.Env.PyObject_SetItem(m, b, ik, aw)
	a = m.M
	il = rv
	goto ci
cj:
	in = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < in {
		goto aC
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = io
	if io != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	ip = 373
	iq = 0
	bN = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[296])))
	rx = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[222])))
	ry = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[197])))
	rz = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[297])))
	a7 = Fn8269(m, bN+816432, 1, rw, iq, rx, ry, rz)
	a = m.M
	if a7 == 0 {
		l = ip
		n = 0
		o = b
		p = iq
		goto d
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a7
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ir
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[288])))
	ax = Fn8271(m, rC, e+52, -2147483647)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < is {
		goto aD
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = it
	if it != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aD:
	if ax == 0 {
		l = ip
		n = 0
		o = b
		p = ir
		goto d
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rE = m.G23
	rF = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[298])))
	if rD != rE {
		goto ck
	}
	rG = m.Env.PyDict_SetItem(m, b, iu, ax)
	a = m.M
	iv = rG
cl:
	iw = 0
	if iw <= iv {
		goto cm
	}
	q = 373
	r = iw
	s = ax
	t = b
	u = 0
	goto e
ck:
	rH = m.Env.PyObject_SetItem(m, b, iu, ax)
	a = m.M
	iv = rH
	goto cl
cm:
	ix = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ix {
		goto aE
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iy
	if iy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aE:
	di = 0
	bO = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[299])))
	rJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[222])))
	rK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[197])))
	rL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[300])))
	K = Fn8269(m, bO+816448, di, rI, di, rJ, rK, rL)
	a = m.M
	if K == 0 {
		l = 381
		n = 0
		o = b
		p = di
		goto d
	}
	rM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	rN = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = dj
	iz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iz {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iz + 1
cn:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rP = m.G23
	rQ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[254])))
	if rO != rP {
		goto co
	}
	rR = m.Env.PyDict_SetItem(m, b, iA, K)
	a = m.M
	iB = rR
cp:
	iC = 0
	if iC <= iB {
		goto cq
	}
	q = 381
	r = iC
	s = K
	t = b
	u = 0
	goto e
co:
	rS = m.Env.PyObject_SetItem(m, b, iA, K)
	a = m.M
	iB = rS
	goto cp
cq:
	iD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iD {
		goto aF
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iE
	if iE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	dk = 0
	bP = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[302])))
	rU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[222])))
	rV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[197])))
	rW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[303])))
	Z = Fn8269(m, bP+816464, dk, rT, dk, rU, rV, rW)
	a = m.M
	if Z == 0 {
		l = 385
		n = 0
		o = b
		p = dk
		goto d
	}
	rX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	rY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rZ = m.G23
	r0 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[304])))
	if rY != rZ {
		goto cr
	}
	r1 = m.Env.PyDict_SetItem(m, b, iF, Z)
	a = m.M
	iG = r1
cs:
	iH = 0
	if iH <= iG {
		goto ct
	}
	q = 385
	r = iH
	s = Z
	t = b
	u = 0
	goto e
cr:
	r2 = m.Env.PyObject_SetItem(m, b, iF, Z)
	a = m.M
	iG = r2
	goto cs
ct:
	iI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iI {
		goto aG
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iJ
	if iJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	dl = 0
	bQ = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[305])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[222])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[197])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[306])))
	aa = Fn8269(m, bQ+816480, dl, r3, dl, r4, r5, r6)
	a = m.M
	if aa == 0 {
		l = 402
		n = 0
		o = b
		p = dl
		goto d
	}
	r7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r9 = m.G23
	sa = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[307])))
	if r8 != r9 {
		goto cu
	}
	sb = m.Env.PyDict_SetItem(m, b, iK, aa)
	a = m.M
	iL = sb
cv:
	iM = 0
	if iM <= iL {
		goto cw
	}
	q = 402
	r = iM
	s = aa
	t = b
	u = 0
	goto e
cu:
	sc = m.Env.PyObject_SetItem(m, b, iK, aa)
	a = m.M
	iL = sc
	goto cv
cw:
	iN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iN {
		goto aH
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iO
	if iO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	dm = 0
	bR = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[308])))
	se = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[222])))
	sf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[197])))
	sg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[309])))
	ab = Fn8269(m, bR+816496, dm, sd, dm, se, sf, sg)
	a = m.M
	if ab == 0 {
		l = 414
		n = 0
		o = b
		p = dm
		goto d
	}
	sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	si = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sj = m.G23
	sk = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[310])))
	if si != sj {
		goto cx
	}
	sl = m.Env.PyDict_SetItem(m, b, iP, ab)
	a = m.M
	iQ = sl
cy:
	iR = 0
	if iR <= iQ {
		goto cz
	}
	q = 414
	r = iR
	s = ab
	t = b
	u = 0
	goto e
cx:
	sm = m.Env.PyObject_SetItem(m, b, iP, ab)
	a = m.M
	iQ = sm
	goto cy
cz:
	iS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iS {
		goto aI
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iT
	if iT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	dn = 0
	bS = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[311])))
	so = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[222])))
	sp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[197])))
	sq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[312])))
	ac = Fn8269(m, bS+816512, dn, sn, dn, so, sp, sq)
	a = m.M
	if ac == 0 {
		l = 433
		n = 0
		o = b
		p = dn
		goto d
	}
	sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(b)+4))
	st = m.G23
	su = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[313])))
	if ss != st {
		goto cA
	}
	sv = m.Env.PyDict_SetItem(m, b, iU, ac)
	a = m.M
	iV = sv
cB:
	iW = 0
	if iW <= iV {
		goto cC
	}
	q = 433
	r = iW
	s = ac
	t = b
	u = 0
	goto e
cA:
	sw = m.Env.PyObject_SetItem(m, b, iU, ac)
	a = m.M
	iV = sw
	goto cB
cC:
	iX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iX {
		goto aJ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iY
	if iY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	do = 0
	bT = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[314])))
	sy = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[222])))
	sz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[197])))
	sA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[315])))
	ad = Fn8269(m, bT+816528, do, sx, do, sy, sz, sA)
	a = m.M
	if ad == 0 {
		l = 463
		n = 0
		o = b
		p = do
		goto d
	}
	sB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sD = m.G23
	sE = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[316])))
	if sC != sD {
		goto cD
	}
	sF = m.Env.PyDict_SetItem(m, b, iZ, ad)
	a = m.M
	i0 = sF
cE:
	i1 = 0
	if i1 <= i0 {
		goto cF
	}
	q = 463
	r = i1
	s = ad
	t = b
	u = 0
	goto e
cD:
	sG = m.Env.PyObject_SetItem(m, b, iZ, ad)
	a = m.M
	i0 = sG
	goto cE
cF:
	i2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i2 {
		goto aK
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i3
	if i3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	dp = 0
	bU = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[317])))
	sI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[222])))
	sJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[197])))
	sK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[318])))
	L = Fn8269(m, bU+816544, dp, sH, dp, sI, sJ, sK)
	a = m.M
	if L == 0 {
		l = 526
		n = 0
		o = b
		p = dp
		goto d
	}
	sL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	sM = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = dq
	i4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < i4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = i4 + 1
cG:
	sN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sO = m.G23
	sP = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[319])))
	if sN != sO {
		goto cH
	}
	sQ = m.Env.PyDict_SetItem(m, b, i5, L)
	a = m.M
	i6 = sQ
cI:
	i7 = 0
	if i7 <= i6 {
		goto cJ
	}
	q = 526
	r = i7
	s = L
	t = b
	u = 0
	goto e
cH:
	sR = m.Env.PyObject_SetItem(m, b, i5, L)
	a = m.M
	i6 = sR
	goto cI
cJ:
	i8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i8 {
		goto aL
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i9
	if i9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ja = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[200])))
	sT = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[280])))
	sU = m.G10
	ay = Fn8275(m, sU, sT, sS, b)
	a = m.M
	if ay == 0 {
		ko = 343
		kp = b
		goto Y
	}
	sV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	jb = 0
	jc = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[197])))
	sX = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[280])))
	sY = m.Env.PyDict_SetItem(m, sW, sX, ay)
	a = m.M
	if !(jb <= sY) {
		q = 343
		r = jb
		s = ay
		t = b
		u = 0
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jd {
		goto aM
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = je
	if je != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aM:
	jf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jf {
		goto aN
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jg
	if jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aN:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[280])))
	a8 = Fn8270(m, s0)
	a = m.M
	if a8 == 0 {
		c = 1
		d = 537
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a8
	w = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if w == 0 {
		ko = 537
		kp = a8
		goto Y
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jh {
		goto aO
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ji
	if ji != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aO:
	jj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jj {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = jj + 1
cK:
	dr = 537
	k = Fn8276(m, w)
	a = m.M
	if k == 0 {
		jk = 0
		q = dr
		r = jk
		s = w
		t = w
		u = jk
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jl {
		goto aP
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jm
	if jm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	jn = 0
	v = Fn8277(m, k)
	a = m.M
	if v == 0 {
		q = dr
		r = jn
		s = w
		t = 0
		u = k
		goto e
	}
	ds = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[320])))
	s1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[222])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[321])))
	j = Fn8274(m, v, k, jo, jo, s1, s2)
	a = m.M
	if j == 0 {
		q = dr
		r = jn
		s = w
		t = v
		u = k
		goto e
	}
	if k == w {
		goto cL
	}
	jp = 0
	s3 = m.G1
	s4 = m.Env.PyDict_SetItemString(m, j, s3+79663, w)
	a = m.M
	if !(jp <= s4) {
		B = 537
		C = j
		D = jp
		E = w
		F = v
		G = k
		goto f
	}
cL:
	jq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jq {
		goto aQ
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jr
	if jr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	bV = 540
	dt = 0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[214])))
	ae = Fn8270(m, s6)
	a = m.M
	if ae == 0 {
		B = bV
		C = j
		D = 0
		E = dt
		F = v
		G = k
		goto f
	}
	s7 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[322])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(s8)+72))
	if jt == 0 {
		goto cM
	}
	s9 = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, ae, js)
	a = m.M
	N = s9
cN:
	if N == 0 {
		B = bV
		C = j
		D = ae
		E = dt
		F = v
		G = k
		goto f
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ju {
		goto aR
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jv
	if jv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	tb = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[289])))
	tc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(tc)+72))
	if jx == 0 {
		goto cO
	}
	td = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, N, jw)
	a = m.M
	a9 = td
cP:
	if a9 != 0 {
		goto cQ
	}
	dF = bV
	cp = j
	dG = 0
	dH = N
	dI = dt
	dJ = v
	dK = k
	goto bG
cM:
	ta = m.Env.PyObject_GetAttr(m, ae, js)
	a = m.M
	N = ta
	goto cN
cO:
	te = m.Env.PyObject_GetAttr(m, N, jw)
	a = m.M
	a9 = te
	goto cP
cQ:
	jy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jy {
		goto aS
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jz
	if jz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jA
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a9
	az = Fn8271(m, tg, e+52, -2147483647)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jB {
		goto aT
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jC
	if jC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aT:
	if az == 0 {
		bd = bV
		be = jA
		goto i
	}
	th = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ti = m.G23
	tj = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[289])))
	if th != ti {
		goto cR
	}
	tk = m.Env.PyDict_SetItem(m, j, jD, az)
	a = m.M
	jE = tk
cS:
	jF = 0
	if jE < jF {
		B = bV
		C = j
		D = jF
		E = az
		F = v
		G = k
		goto f
	}
	jG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jG {
		goto aU
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jH
	if jH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aU:
	du = 541
	dv = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[219])))
	af = Fn8270(m, tn)
	a = m.M
	if af == dv {
		bd = du
		be = dv
		goto i
	}
	to = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[323])))
	tp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(tp)+72))
	if jJ == 0 {
		goto cT
	}
	tq = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, af, jI)
	a = m.M
	ag = tq
cU:
	if ag == 0 {
		B = du
		C = j
		D = dv
		E = af
		F = v
		G = k
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jK {
		goto aV
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jL
	if jL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aV:
	ts = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tt = m.G23
	tu = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[295])))
	if ts != tt {
		goto cV
	}
	tv = m.Env.PyDict_SetItem(m, j, jM, ag)
	a = m.M
	jN = tv
cW:
	jO = 0
	if jO <= jN {
		goto cX
	}
	B = du
	C = j
	D = ag
	E = jO
	F = v
	G = k
	goto f
cR:
	tl = m.Env.PyObject_SetItem(m, j, jD, az)
	a = m.M
	jE = tl
	goto cS
cT:
	tr = m.Env.PyObject_GetAttr(m, af, jI)
	a = m.M
	ag = tr
	goto cU
cV:
	tw = m.Env.PyObject_SetItem(m, j, jM, ag)
	a = m.M
	jN = tw
	goto cW
cX:
	jP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jP {
		goto aW
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jQ
	if jQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	dw = 543
	dx = 0
	bW = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[324])))
	ty = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[222])))
	tz = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[197])))
	tA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[325])))
	ba = Fn8269(m, bW+816560, 1, tx, dx, ty, tz, tA)
	a = m.M
	if ba == dx {
		bd = dw
		be = dx
		goto i
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ba
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jR
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[288])))
	aA = Fn8271(m, tD, e+52, -2147483647)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jS {
		goto aX
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jT
	if jT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aX:
	if aA == 0 {
		bd = dw
		be = jR
		goto i
	}
	tE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tF = m.G23
	tG = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[292])))
	if tE != tF {
		goto cY
	}
	tH = m.Env.PyDict_SetItem(m, j, jU, aA)
	a = m.M
	jV = tH
cZ:
	jW = 0
	if jW <= jV {
		goto c0
	}
	B = dw
	C = j
	D = aA
	E = jW
	F = v
	G = k
	goto f
cY:
	tI = m.Env.PyObject_SetItem(m, j, jU, aA)
	a = m.M
	jV = tI
	goto cZ
c0:
	jX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jX {
		goto aY
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jY
	if jY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	dy = 551
	dz = 0
	bX = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[326])))
	tK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[222])))
	tL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[197])))
	tM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[327])))
	bb = Fn8269(m, bX+816576, 1, tJ, dz, tK, tL, tM)
	a = m.M
	if bb == dz {
		bd = dy
		be = dz
		goto i
	}
	tN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bb
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jZ
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[288])))
	aB = Fn8271(m, tP, e+52, -2147483647)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j0 {
		goto aZ
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j1
	if j1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	if aB == 0 {
		bd = dy
		be = jZ
		goto i
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tR = m.G23
	tS = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[298])))
	if tQ != tR {
		goto c1
	}
	tT = m.Env.PyDict_SetItem(m, j, j2, aB)
	a = m.M
	j3 = tT
c2:
	j4 = 0
	if j4 <= j3 {
		goto c3
	}
	B = dy
	C = j
	D = aB
	E = j4
	F = v
	G = k
	goto f
c1:
	tU = m.Env.PyObject_SetItem(m, j, j2, aB)
	a = m.M
	j3 = tU
	goto c2
c3:
	j5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j5 {
		goto a0
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j6
	if j6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a0:
	j7 = 537
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[320])))
	aC = Fn8275(m, v, tW, k, j)
	a = m.M
	if aC == 0 {
		j8 = 0
		B = j7
		C = j
		D = j8
		E = j8
		F = v
		G = k
		goto f
	}
	tX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	j9 = 0
	ka = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[197])))
	tZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[320])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, aC)
	a = m.M
	if t0 < j9 {
		B = j7
		C = j
		D = aC
		E = j9
		F = v
		G = k
		goto f
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kb {
		goto a1
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kc
	if kc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a1:
	kd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kd {
		goto a2
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ke
	if ke != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a2:
	kf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kf {
		goto a3
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kg
	if kg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	kh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kh {
		goto a4
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ki
	if ki != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		goto c
	}
	kj = 0
	kk = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[197])))
	t2 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[328])))
	t3 = m.Env.PyDict_SetItem(m, t1, t2, bc)
	a = m.M
	if !(kj <= t3) {
		cw = 1
		cx = kj
		cy = bc
		goto bI
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kl {
		goto g
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = km
	if km != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto g
a9:
	ub = m.Env.PyErr_Occurred(m)
	a = m.M
	if ub != 0 {
		goto g
	}
	uc = m.G1
	ud = m.G3
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	m.Env.PyErr_SetString(m, ue, uc+71332)
	a = m.M
	goto g
bb:
	kL = 0
	goto bc
}
