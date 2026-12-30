//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p21"
	"unsafe"
)

func Fn1509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var at, ql, b, gt, gu, gv, gw, gx, gy, qm, ed, qn, bM, gz, gA, qo int32
	var qp, qq, gB, ee, gC, aT, qr, gD, qs, gE, qt, qu, ef, gF, gG, gH int32
	var eg, cL, gI, gJ, gK, gL, qv, gM, qw, gN, qx, qy, cM, gO, gP, gQ int32
	var qz, eh, qA, bN, gR, gS, qB, qC, qD, gT, ei, aU, qE, gU, qF, gV int32
	var qG, qH, ej, gW, gX, gY, ek, cN, bO, gZ, g0, g1, qI, el, qJ, bP int32
	var g2, g3, qK, qL, qM, g4, em, aV, qN, g5, qO, g6, qP, qQ, en, g7 int32
	var g8, g9, eo, cO, ha, hb, hc, hd, cP, qR, qS, qT, qU, he, hf, ep int32
	var eq, hg, hh, hi, hj, qV, hk, qW, hl, qX, qY, aW, cQ, bQ, hm, qZ int32
	var er, q0, bR, hn, ho, q1, q2, q3, hp, es, aX, q4, hq, q5, hr, q6 int32
	var q7, et, hs, ht, hu, q8, hv, hw, hx, eu, hy, hz, hA, aY, q9, ev int32
	var au, ra, hB, bS, hC, cR, hD, rb, cS, av, aZ, rc, hE, rd, hF, re int32
	var rf, Z, rg, hG, rh, hH, ri, rj, bp, hI, hJ, ew, hK, cT, hL, hM int32
	var hN, hO, hP, hQ, bq, rk, rl, rm, rn, cU, hR, hS, hT, ro, rp, hU int32
	var rq, hV, rr, rs, cV, rt, T, ru, hW, rv, hX, rw, c, hY, rx, ry int32
	var hZ, rz, h0, rA, rB, a0, rC, h1, h2, rD, h3, rE, ex, rF, bT, h4 int32
	var h5, rG, rH, rI, h6, rJ, ey, rK, a1, rL, h7, rM, h8, rN, rO, al int32
	var rP, ez, h9, ia, ib, rQ, ic, rR, id, rS, rT, cW, rU, rV, rW, rX int32
	var rY, ie, br, cX, ig, ih, eA, ii, ij, eB, ik, il, rZ, r0, r1, r2 int32
	var r3, im, r4, r5, eC, r6, X, eD, in, io, ip, r7, iq, r8, ir, r9 int32
	var is, sa, sb, it, sc, iu, sd, se, bU, sf, U, sg, iv, sh, iw, si int32
	var eE, sj, sk, sl, sm, sn, so, sp, ix, sq, iy, sr, V, ss, iz, iA int32
	var eF, st, su, iB, iC, sv, iD, sw, eG, sx, bV, iE, iF, sy, sz, sA int32
	var iG, sB, eH, sC, iH, iI, a2, sD, iJ, sE, iK, sF, sG, eI, sH, iL int32
	var iM, iN, iO, iP, sI, iQ, sJ, cY, eJ, iR, iS, eK, sK, sL, iT, bW int32
	var Y, sM, iU, iV, sN, iW, iX, bX, sO, sP, iY, sQ, sR, iZ, bY, W int32
	var sS, i0, i1, sT, i2, i3, cZ, bZ, H, i4, sU, eL, sV, b0, i5, i6 int32
	var sW, sX, sY, i7, sZ, eM, s0, c0, s1, i8, s2, i9, s3, s4, eN, s5 int32
	var ja, eO, jb, jc, a3, jd, s6, s7, s8, L, je, jf, jg, eP, jh, ji int32
	var s9, jj, ta, tb, tc, td, jk, jl, te, jm, tf, tg, jn, b1, aa, th int32
	var jo, ti, jp, jq, eQ, eR, eS, eT, tj, aw, a4, ax, ay, tk, b2, b3 int32
	var eU, tl, ab, tm, jr, tn, js, to, d, j, k, tp, tq, tr, ts, tt int32
	var tu, eV, tv, jt, ju, jv, eW, tw, tx, ty, jw, eX, tz, jx, tA, h int32
	var tB, J, tC, ac, tD, jy, tE, jz, tF, tG, tH, jA, c1, tI, tJ, bs int32
	var c2, jB, jC, jD, jE, tK, tL, tM, jF, jG, jH, jI, eY, c3, jJ, jK int32
	var tN, tO, jL, tP, jM, tQ, tR, a5, tS, ad, tT, tU, jN, jO, tV, jP int32
	var tW, jQ, tX, tY, am, tZ, jR, ae, t0, t1, t2, t3, jS, jT, t4, an int32
	var t5, c4, jU, jV, jW, jX, eZ, t6, b4, jY, jZ, j0, j1, b5, N, t7 int32
	var j2, t8, t9, j3, j4, e0, e1, j5, ua, j6, e2, ub, uc, ao, c5, b6 int32
	var b7, ud, ue, j7, c6, uf, e3, j8, e4, j9, e5, ka, e6, ug, kb, e7 int32
	var kc, uh, ui, uj, e8, kd, ke, ap, kf, kg, kh, uk, ki, ul, kj, um int32
	var un, c7, uo, up, c8, kk, kl, e9, km, kn, fa, c9, ko, kp, e, D int32
	var uq, kq, ur, kr, us, ut, a6, uu, uv, ks, kt, b8, ku, uw, kv, ux int32
	var kw, uy, uz, K, kx, fb, uA, ky, uB, uC, uD, kz, uE, uF, kA, uG int32
	var kB, kC, kD, kE, a7, da, kF, uH, uI, kG, fc, fd, kH, kI, uJ, db int32
	var dc, dd, fe, ff, kJ, kK, kL, kM, kN, de, kO, kP, kQ, df, kR, a8 int32
	var aq, a9, uK, fg, kS, kT, kU, b9, kV, kW, bt, uL, fh, az, uM, kX int32
	var ca, kY, dg, kZ, uN, fi, dh, fj, uO, k0, uP, k1, uQ, uR, bu, di int32
	var uS, uT, uU, uV, uW, k2, k3, k4, uX, k5, uY, uZ, k6, cb, dj, k7 int32
	var k8, u0, u1, u2, k9, la, cc, cd, lb, lc, dk, ld, le, lf, lg, lh int32
	var li, lj, dl, lk, ll, lm, dm, ln, lo, lp, dn, lq, lr, u3, do, ls int32
	var lt, lu, u4, lv, lw, fk, lx, ly, lz, lA, E, F, G, u5, lB, u6 int32
	var lC, u7, u8, ar, lD, u9, va, vb, vc, lE, lF, vd, dp, lG, lH, lI int32
	var lJ, ve, lK, vf, lL, vg, vh, dq, lM, fl, vi, vj, vk, fm, lN, lO int32
	var lP, dr, lQ, lR, vl, lS, vm, lT, vn, vo, i, lU, vp, lV, fn, vq int32
	var vr, lW, ds, lX, lY, vs, aA, fo, bv, vt, vu, vv, vw, lZ, l6, vx int32
	var dt, l7, l8, l9, du, ma, vy, vz, aB, vA, mb, vB, mc, vC, vD, af int32
	var md, me, vE, vF, fp, dv, mf, mg, mh, mi, ce, mj, mk, vG, vH, vI int32
	var ml, mm, fq, ba, vJ, vK, vL, vM, mn, mo, vN, dw, mp, mq, mr, fr int32
	var vO, vP, O, dx, ms, fs, mt, mu, cf, mv, ft, mw, mx, vQ, vR, fu int32
	var my, mz, fv, mA, mB, fw, vS, vT, fx, mC, cg, fy, mD, mE, mF, mG int32
	var C, vU, vV, bw, mH, mI, fz, vW, vX, aC, fA, vY, mJ, vZ, mK, v0 int32
	var v1, fB, mL, mM, mN, v2, mO, fC, mP, mQ, mR, bx, mS, ch, v3, v4 int32
	var v5, mT, dy, v6, v7, v8, v9, by, wa, wb, wc, wd, we, mU, wf, wg int32
	var wh, wi, fD, mV, wj, wk, wl, mW, fE, mX, mY, fF, mZ, m0, m1, fG int32
	var m2, m3, wm, wn, wo, m4, m5, m6, m7, fH, fI, m8, dz, bb, wp, wq int32
	var aD, wr, m9, ws, na, wt, wu, ag, nb, nc, wv, ww, dA, dB, nd, ne int32
	var nf, ng, fJ, ci, nh, ni, wx, bc, nj, wy, nk, nl, nm, nn, no, np int32
	var nq, wz, aE, nr, wA, wB, wC, ns, fK, nt, nu, nv, nw, nx, ny, nz int32
	var fL, nA, nB, nC, wD, nD, wE, nE, wF, wG, ah, fM, bz, wH, cj, nF int32
	var wI, nG, wJ, wK, wL, nH, fN, nI, nJ, nK, wM, bA, wN, wO, wP, wQ int32
	var wR, wS, nL, wT, wU, wV, wW, fO, nM, wX, wY, wZ, ck, w0, w1, w2 int32
	var w3, ai, w4, w5, w6, w7, w8, w9, xa, nN, fP, xb, xc, aF, xd, nO int32
	var xe, nP, xf, xg, I, nQ, nR, xh, xi, xj, xk, xl, xm, xn, cl, nS int32
	var nT, fQ, xo, fR, nU, nV, cm, nW, xp, xq, xr, xs, xt, xu, fS, xv int32
	var xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, cn, xJ, fT int32
	var xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, nX, xU, nY, xV, xW, bd int32
	var fU, fV, xX, xY, fW, fX, nZ, n0, fY, fZ, f0, n1, n2, dC, dD, xZ int32
	var x0, be, n3, x1, aj, x2, n4, n5, n6, n7, n8, n9, f1, oa, ob, dE int32
	var dF, f2, bB, f3, x3, bf, oc, x4, x5, aG, x6, od, oe, of, x7, og int32
	var x8, oh, x9, ya, dG, oi, yb, yc, co, f4, oj, ok, ol, om, on, as int32
	var yd, ye, yf, yg, yh, oo, f5, f6, f7, yi, yj, yk, dH, dI, op, oq int32
	var or, f8, os, ot, f9, ga, ou, yl, ym, yn, gb, gc, gd, ge, dJ, dK int32
	var dL, dM, dN, cp, cq, bg, bh, bi, bj, ov, ow, ox, oy, oz, oA, bk int32
	var bl, gf, gg, gh, gi, cr, cs, oB, oC, oD, oE, bC, bD, gj, oF, gk int32
	var ct, cu, dO, cv, oG, oH, ak, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, oV, oW, oX, oY, oZ, cw, dP, dQ, dR, o0, gl, gm int32
	var gn, gp, gq, gr, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, bm, dS int32
	var dT, dU, dV, pb, pc, pd, pe, pf, pg, ph, aH, dW, dX, pi, dY, dZ int32
	var gs, cx, cy, cz, P, Q, R, S, cA, cB, cC, cD, cE, pj, pk, pl int32
	var pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, bn, l, n, o, p, f, q, g, r, s, t, u, v, w int32
	var x, y, z, A, B, d0, pE, pF, d1, pG, pH, d2, pI, pJ, d3, pK int32
	var pL, pM, pN, d4, pO, pP, pQ, cF, cG, cH, cI, cJ, cK, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, pR, pS, pT, pU, pV, pW, pX, pY int32
	var pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, bE, bF int32
	var bG, bH, bI, bJ, d5, d6, d7, d8, d9, ea, qd, qe, bo, bK, bL, eb int32
	var ec, qf, qg, qh, qi, qj, qk int32
	_, _, _ = uD, xD, xS
	at = 0
	ql = m.G0
	b = ql - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	gt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gt {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gt + 1
cs:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gu {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 1
ct:
	gv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gv {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gv + 1
cu:
	gw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < gw {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = gw + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l5
	gx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gx {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gx + 1
cw:
	gy = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[0])))
	ed = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1])))
	qn = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, qm, ed, qn)
	a = m.M
	if bM == 0 {
		goto cx
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gz {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gz + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	aT = bM
cz:
	qr = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[2])))
	qs = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if gE == 0 {
		goto cA
	}
	qt = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, aT, gD)
	a = m.M
	ef = qt
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ef
	gF = 117
	if ef == 0 {
		cx = l1
		cy = l4
		cz = gF
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gG {
		goto ax
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gH
	if gH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ax:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	cL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gI = Fn1510(m, l5, cL)
	a = m.M
	if gI < eg {
		dY = gF
		dZ = eg
		goto n
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gJ {
		goto ay
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gK
	if gK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ay:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gL
	if gI == gL {
		goto cC
	}
	qv = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[3])))
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if gN == 0 {
		goto cD
	}
	qx = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, l0, gM)
	a = m.M
	cM = qx
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	if cM != 0 {
		goto cF
	}
	P = l1
	Q = l4
	R = 0
	S = 118
b:
	cA = P
	cB = Q
	cC = R
	cD = S
	cE = 0
o:
	pj = cA
	pk = cB
	pl = cC
	pm = cD
	pn = 0
	po = cE
cG:
	pp = pj
	pq = pk
	pr = pl
	ps = pm
	pt = 0
	pu = pn
	pv = po
cH:
	pw = pp
	px = pq
	py = pr
	pz = ps
	pA = pt
	pB = pu
	pC = pv
	pD = 0
cI:
	bn = 0
	l = pw
	n = l2
	o = l3
	p = px
	f = b
	q = bn
	g = py
	r = pz
	s = pA
	t = pB
	u = bn
	v = bn
	w = pC
	x = pD
	y = bn
	z = bn
	A = bn
	B = bn
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if d0 == 0 {
		goto z
	}
	pE = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pE {
		goto z
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pF
	if pF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
z:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if d1 == 0 {
		goto A
	}
	pG = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pG {
		goto A
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pH
	if pH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
A:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if d2 == 0 {
		goto B
	}
	pI = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pI {
		goto B
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pJ
	if pJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if d3 == 0 {
		goto C
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pK {
		goto C
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = pL
	if pL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
C:
	if g == 0 {
		goto D
	}
	pM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pM {
		goto D
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pN
	if pN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if d4 == 0 {
		goto E
	}
	pO = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pO {
		goto E
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pP
	if pP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
E:
	pQ = m.G1
	Fn1374(m, pQ+71766, r, pQ+2848)
	a = m.M
	cF = 0
	cG = l
	cH = n
	cI = o
	cJ = p
	cK = f
	aI = q
	aJ = s
	aK = t
	aL = u
	aM = v
	aN = w
	aO = x
	aP = y
	aQ = z
	aR = A
	aS = B
p:
	if aS == 0 {
		goto F
	}
	pR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pR {
		goto F
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pS
	if pS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if aR == 0 {
		goto G
	}
	pT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < pT {
		goto G
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pU
	if pU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	if aI == 0 {
		goto H
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pV {
		goto H
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pW
	if pW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	if aQ == 0 {
		goto I
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < pX {
		goto I
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = pY
	if pY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pZ {
		goto J
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = p0
	if p0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aP == 0 {
		goto K
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < p1 {
		goto K
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = p2
	if p2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if aL == 0 {
		goto L
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < p3 {
		goto L
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = p4
	if p4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	if aO == 0 {
		goto M
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < p5 {
		goto M
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = p6
	if p6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if aJ == 0 {
		goto N
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < p7 {
		goto N
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = p8
	if p8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	if aK == 0 {
		goto O
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < p9 {
		goto O
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qa
	if qa != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	if aN == 0 {
		goto P
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qb {
		goto P
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qc
	if qc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	bE = cG
	bF = cH
	bG = cI
	bH = cJ
	bI = cK
	bJ = cF
q:
	if bE == 0 {
		bo = bF
		bK = bG
		bL = bH
		eb = bI
		ec = bJ
		goto Q
	}
	d5 = bE
	d6 = bF
	d7 = bG
	d8 = bH
	d9 = bI
	ea = bJ
cJ:
	qd = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qd {
		bo = d6
		bK = d7
		bL = d8
		eb = d9
		ec = ea
		goto Q
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qe
	if qe != 0 {
		bo = d6
		bK = d7
		bL = d8
		eb = d9
		ec = ea
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	bo = d6
	bK = d7
	bL = d8
	eb = d9
	ec = ea
Q:
	if bo == 0 {
		goto R
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qf {
		goto R
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qg
	if qg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
R:
	qh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qh {
		goto az
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qi
	if qi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
az:
	qj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qj {
		goto aA
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qk
	if qk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aA:
	m.G0 = eb + 112
	return ec
cx:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto aB
	}
	qo = m.G11
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_GivenExceptionMatches(m, gA, qp)
	a = m.M
	if qq != 0 {
		goto cK
	}
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gC = gB
cL:
	P = l1
	Q = l4
	R = gC
	S = 117
	goto b
aB:
	ee = Fn1377(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ee
	if ee != 0 {
		aT = ee
		goto cz
	}
	gC = 0
	goto cL
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
cA:
	qu = m.Env.PyObject_GetAttr(m, aT, gD)
	a = m.M
	ef = qu
	goto cB
h:
	P = cx
	Q = cy
	R = 0
	S = cz
	goto b
n:
	gs = 0
	pp = l1
	pq = l4
	pr = gs
	ps = dY
	pt = dZ
	pu = gs
	pv = gs
	goto cH
cC:
	gQ = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[0])))
	eh = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[1])))
	qA = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, qz, eh, qA)
	a = m.M
	if bN == 0 {
		goto cM
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gR {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gR + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	aU = bN
cO:
	qE = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[4])))
	qF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if gV == 0 {
		goto cP
	}
	qG = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, aU, gU)
	a = m.M
	ej = qG
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	gW = 119
	if ej == 0 {
		cx = l1
		cy = l4
		cz = gW
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gX {
		goto aC
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gY
	if gY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aC:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ek
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bO = Fn1510(m, l5, cN)
	a = m.M
	if bO < ek {
		dY = gW
		dZ = ek
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gZ {
		goto aD
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = g0
	if g0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bO != 0 {
		goto aE
	}
	g1 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[0])))
	el = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[1])))
	qJ = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, qI, el, qJ)
	a = m.M
	if bP == 0 {
		goto cR
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g2 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = g2 + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	aV = bP
cT:
	qN = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[5])))
	qO = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(qO)+72))
	if g6 == 0 {
		goto cU
	}
	qP = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, aV, g5)
	a = m.M
	en = qP
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = en
	g7 = 121
	if en == 0 {
		cx = l1
		cy = l4
		cz = g7
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g8 {
		goto aF
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g9
	if g9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eo
	cO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ha = Fn1510(m, l5, cO)
	a = m.M
	if ha < eo {
		dY = g7
		dZ = eo
		goto n
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hb {
		goto aG
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hc
	if hc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aG:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hd
	if ha != 0 {
		goto aE
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	qR = m.G57
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = Fn1366(m, qS, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = qT
	qU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1343(m, qU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	he = 124
	hf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if hf == cP {
		dW = he
		dX = hd
		goto r
	}
	ep = 0
	Fn1407(m, hf, ep, ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hg = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hg {
		goto aH
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = hh
	if hh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	P = l1
	Q = l4
	R = ep
	S = he
	goto b
cD:
	qy = m.Env.PyObject_GetAttr(m, l0, gM)
	a = m.M
	cM = qy
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gO {
		goto aI
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = gP
	if gP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d5 = l1
	d6 = l2
	d7 = l3
	d8 = l4
	d9 = b
	ea = cM
	goto cJ
cM:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto aJ
	}
	qB = m.G11
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_GivenExceptionMatches(m, gS, qC)
	a = m.M
	if qD != 0 {
		goto cW
	}
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gT
	P = l1
	Q = l4
	R = gT
	S = 119
	goto b
aJ:
	ei = Fn1377(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ei
	if ei != 0 {
		aU = ei
		goto cO
	}
	P = l1
	Q = l4
	R = 0
	S = 119
	goto b
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cP:
	qH = m.Env.PyObject_GetAttr(m, aU, gU)
	a = m.M
	ej = qH
	goto cQ
r:
	pi = 0
	pj = l1
	pk = l4
	pl = pi
	pm = dW
	pn = dX
	po = pi
	goto cG
aE:
	hi = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hi {
		goto aK
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hj
	if hj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
aK:
	qV = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[6])))
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(qW)+72))
	if hl == 0 {
		goto cX
	}
	qX = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l0, hk)
	a = m.M
	aW = qX
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	cQ = 0
	bQ = 125
	if aW == cQ {
		dW = bQ
		dX = cQ
		goto r
	}
	hm = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[0])))
	er = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[7])))
	q0 = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, qZ, er, q0)
	a = m.M
	if bR == 0 {
		goto cZ
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hn {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hn + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	aX = bR
c1:
	q4 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[8])))
	q5 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(q5)+72))
	if hr == 0 {
		goto c2
	}
	q6 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, aX, hq)
	a = m.M
	et = q6
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	if et == 0 {
		dW = bQ
		dX = cQ
		goto r
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hs {
		goto aL
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ht
	if ht != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aL:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hu
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hv = m.Env.PyObject_IsInstance(m, aW, q8)
	a = m.M
	if hv == -1 {
		dY = bQ
		dZ = hu
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hw {
		goto aM
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hx
	if hx != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hy = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < hy {
		goto aN
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = hz
	if hz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aN:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hA
	if hv == hA {
		goto aO
	}
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	ev = q9
c4:
	au = *(*int32)(unsafe.Add(a, uint32(ev)))
	if au == 0 {
		goto c5
	}
	ra = m.G5
	if au != ra {
		goto c6
	}
c5:
	hB = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if hB != 0 {
		ev = hB
		goto c4
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	cS = bS
	av = bS
	aZ = bS
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	rc = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[6])))
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if hF == 0 {
		goto c8
	}
	re = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, l0, hE)
	a = m.M
	Z = re
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z == 0 {
		goto aP
	}
	rg = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[9])))
	rh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if hH == 0 {
		goto da
	}
	ri = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, Z, hG)
	a = m.M
	bp = ri
db:
	if bp == 0 {
		goto aP
	}
	hI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hI {
		goto aQ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hJ
	if hJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aQ:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	hK = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ew
	if cT == ew {
		goto S
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hL {
		goto S
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = hM
	if hM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
S:
	if aZ == 0 {
		goto T
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hN {
		goto T
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hO
	if hO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
T:
	if av == 0 {
		bE = l1
		bF = l2
		bG = l3
		bH = l4
		bI = b
		bJ = bp
		goto q
	}
	hP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hP {
		bE = l1
		bF = l2
		bG = l3
		bH = l4
		bI = b
		bJ = bp
		goto q
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hQ
	if hQ != 0 {
		bE = l1
		bF = l2
		bG = l3
		bH = l4
		bI = b
		bJ = bp
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bE = l1
	bF = l2
	bG = l3
	bH = l4
	bI = b
	bJ = bp
	goto q
cR:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto aR
	}
	qK = m.G11
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_GivenExceptionMatches(m, g3, qL)
	a = m.M
	if qM != 0 {
		goto dc
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g4
	P = l1
	Q = l4
	R = g4
	S = 121
	goto b
aR:
	em = Fn1377(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	if em != 0 {
		aV = em
		goto cT
	}
	P = l1
	Q = l4
	R = 0
	S = 121
	goto b
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cU:
	qQ = m.Env.PyObject_GetAttr(m, aV, g5)
	a = m.M
	en = qQ
	goto cV
cX:
	qY = m.Env.PyObject_GetAttr(m, l0, hk)
	a = m.M
	aW = qY
	goto cY
cZ:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto aS
	}
	q1 = m.G11
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, ho, q2)
	a = m.M
	if q3 != 0 {
		goto dd
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hp
	P = l1
	Q = l4
	R = hp
	S = bQ
	goto b
aS:
	es = Fn1377(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = es
	if es == 0 {
		dW = bQ
		dX = cQ
		goto r
	}
	aX = es
	goto c1
dd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
c2:
	q7 = m.Env.PyObject_GetAttr(m, aX, hq)
	a = m.M
	et = q7
	goto c3
aT:
	aH = 0
	l = pc
	n = l2
	o = l3
	p = c
	f = b
	q = aH
	g = pd
	r = pe
	s = aH
	t = pf
	u = aH
	v = aH
	w = pg
	x = aH
	y = aH
	z = aH
	A = aH
	B = ph
	goto a
s:
	pb = 0
	pc = dS
	pd = pb
	pe = dT
	pf = pb
	pg = dU
	ph = dV
	goto aT
aU:
	bm = 0
	l = o2
	n = o3
	o = o4
	p = c
	f = b
	q = bm
	g = o5
	r = o6
	s = bm
	t = o7
	u = bm
	v = bm
	w = o8
	x = bm
	y = bm
	z = bm
	A = o9
	B = pa
	goto a
U:
	o1 = 0
	o2 = gl
	o3 = l2
	o4 = gm
	o5 = o1
	o6 = gn
	o7 = o1
	o8 = gp
	o9 = gq
	pa = gr
	goto aU
i:
	tp = m.G5
	if l3 != tp {
		h = l3
		goto aV
	}
	tq = m.G5
	if c == tq {
		h = l3
		goto aV
	}
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[10])))
	tt = m.Env.PyObject_GetOptionalAttr(m, c, ts, b+48)
	a = m.M
	if tt != 0 {
		goto de
	}
	tu = m.G5
	eV = *(*int32)(unsafe.Add(a, uint32(tu)))
	if 1073741823 < eV {
		ju = eV
		goto df
	}
	tv = m.G5
	jt = eV + 1
	*(*int32)(unsafe.Add(a, uint32(tv))) = jt
	ju = jt
df:
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jv
	jw = jv
	eX = ju
dg:
	if 1073741823 < eX {
		goto aW
	}
	tz = m.G5
	jx = eX + -1
	*(*int32)(unsafe.Add(a, uint32(tz))) = jx
	if jx != 0 {
		goto aW
	}
	tA = m.G5
	m.Env.X_Py_Dealloc(m, tA)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	h = jw
aV:
	tB = m.G5
	if l2 != tB {
		goto dh
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	tC = m.G5
	if J != 0 {
		goto di
	}
	ac = 0
	l = d
	n = tC
	o = h
	p = c
	f = b
	q = ac
	g = ac
	r = 159
	s = ac
	t = ac
	u = ac
	v = ac
	w = ac
	x = ac
	y = ac
	z = ac
	A = j
	B = k
	goto a
aX:
	sb = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[11])))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if iu == 0 {
		goto dj
	}
	sd = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, l0, it)
	a = m.M
	bU = sd
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	sf = m.G5
	if bU != 0 {
		goto dl
	}
	U = 0
	l = sf
	n = l2
	o = l3
	p = c
	f = b
	q = U
	g = U
	r = 138
	s = U
	t = U
	u = U
	v = U
	w = U
	x = U
	y = U
	z = U
	A = U
	B = U
	goto a
aY:
	rL = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[12])))
	rM = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(rM)+72))
	if h8 == 0 {
		goto dm
	}
	rN = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, a1, h7)
	a = m.M
	al = rN
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	rP = m.G5
	ez = 135
	if al == 0 {
		cx = rP
		cy = c
		cz = ez
		goto h
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h9 {
		goto aZ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ia
	if ia != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	ib = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ib {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ib + 1
do:
	rQ = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[13])))
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	id = *(*int32)(unsafe.Add(a, uint32(rR)+72))
	if id == 0 {
		goto dp
	}
	rS = m.T0[id].(func(*base.Module, int32, int32) int32)(m, l0, ic)
	a = m.M
	cW = rS
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	rU = m.G5
	if cW == 0 {
		cx = rU
		cy = c
		cz = ez
		goto h
	}
	rV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	rW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[14])))
	ie = 0
	br = m.Env.PyObject_VectorcallMethod(m, rY, b+48, int32(-2147483645), ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX == ie {
		goto V
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ig {
		goto V
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ih
	if ih != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ii = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < ii {
		goto a0
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ij
	if ij != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
a0:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eB
	ik = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ik {
		goto a1
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = il
	if il != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	rZ = m.G5
	if br != 0 {
		goto dr
	}
	cA = rZ
	cB = c
	cC = 0
	cD = ez
	cE = eB
	goto o
ds:
	Fn1512(m, aY, aZ, cS, av)
	a = m.M
	P = l1
	Q = l4
	R = bq
	S = 127
	goto b
aO:
	ro = m.G5
	if l4 != ro {
		c = l4
		goto a2
	}
	rp = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[15])))
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if hV == 0 {
		goto dt
	}
	rr = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, l0, hU)
	a = m.M
	cV = rr
du:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cV
	rt = m.G5
	if cV != 0 {
		goto dv
	}
	T = 0
	l = l1
	n = l2
	o = l3
	p = rt
	f = b
	q = T
	g = T
	r = 131
	s = T
	t = T
	u = T
	v = T
	w = T
	x = T
	y = T
	z = T
	A = T
	B = T
	goto a
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	hC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hC {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hC + 1
dw:
	cR = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	hD = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hD + 1
dx:
	rb = m.Env.PyException_GetTraceback(m, au)
	a = m.M
	cS = au
	av = rb
	aZ = cR
	goto c7
c8:
	rf = m.Env.PyObject_GetAttr(m, l0, hE)
	a = m.M
	Z = rf
	goto c9
aP:
	bq = 0
	Fn1343(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	Fn1343(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	rk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1343(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	rl = m.G25
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = Fn1511(m, aY, rm)
	a = m.M
	if rn == bq {
		goto ds
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+88)) = hR
	if cU == hR {
		goto W
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hS {
		goto W
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hT
	if hT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
W:
	Fn1512(m, aY, aZ, cS, av)
	a = m.M
	goto aO
da:
	rj = m.Env.PyObject_GetAttr(m, Z, hG)
	a = m.M
	bp = rj
	goto db
a2:
	hY = 0
	rx = m.G5
	if l1 != rx {
		d = l1
		j = hY
		k = hY
		goto i
	}
	ry = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[13])))
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(rz)+72))
	if h0 == 0 {
		goto dy
	}
	rA = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l0, hZ)
	a = m.M
	a0 = rA
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	rC = m.G5
	if a0 != 0 {
		goto dA
	}
	P = rC
	Q = c
	R = 0
	S = 133
	goto b
dt:
	rs = m.Env.PyObject_GetAttr(m, l0, hU)
	a = m.M
	cV = rs
	goto du
dv:
	ru = m.G5
	hW = *(*int32)(unsafe.Add(a, uint32(ru)))
	if 1073741823 < hW {
		goto a3
	}
	rv = m.G5
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = hX
	if hX != 0 {
		goto a3
	}
	rw = m.G5
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c = cV
	goto a2
dy:
	rB = m.Env.PyObject_GetAttr(m, l0, hZ)
	a = m.M
	a0 = rB
	goto dz
dA:
	h1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h1 {
		goto a4
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h2
	if h2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	rD = m.G5
	if a0 == rD {
		goto aX
	}
	h3 = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[0])))
	ex = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[16])))
	rF = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, rE, ex, rF)
	a = m.M
	if bT == 0 {
		goto dB
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h4 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = h4 + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	a1 = bT
	goto aY
dB:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto a5
	}
	rG = m.G11
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = m.Env.PyErr_GivenExceptionMatches(m, h5, rH)
	a = m.M
	if rI != 0 {
		goto dD
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h6
	rJ = m.G5
	P = rJ
	Q = c
	R = h6
	S = 135
	goto b
a5:
	ey = Fn1377(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	rK = m.G5
	if ey != 0 {
		a1 = ey
		goto aY
	}
	P = rK
	Q = c
	R = 0
	S = 135
	goto b
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
dm:
	rO = m.Env.PyObject_GetAttr(m, a1, h7)
	a = m.M
	al = rO
	goto dn
dp:
	rT = m.Env.PyObject_GetAttr(m, l0, ic)
	a = m.M
	cW = rT
	goto dq
dr:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[17])))
	r2 = m.Env.PyObject_GetOptionalAttr(m, br, r1, b+48)
	a = m.M
	if r2 != 0 {
		goto dE
	}
	r3 = m.G5
	im = *(*int32)(unsafe.Add(a, uint32(r3)))
	if 1073741823 < im {
		goto dF
	}
	r4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(r4))) = im + 1
dF:
	r5 = m.G5
	eD = r5
dG:
	in = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < in {
		goto a6
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = io
	if io != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a6:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ip
	r7 = m.G5
	iq = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < iq {
		goto a7
	}
	r8 = m.G5
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(r8))) = ir
	if ir != 0 {
		goto a7
	}
	r9 = m.G5
	m.Env.X_Py_Dealloc(m, r9)
	a = m.M
a7:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = is
	sa = m.G5
	if eD != sa {
		d = eD
		j = is
		k = ip
		goto i
	}
	goto aX
dE:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eC
	r6 = m.G5
	if eC != 0 {
		eD = eC
		goto dG
	}
	X = 0
	l = r6
	n = l2
	o = l3
	p = c
	f = b
	q = X
	g = X
	r = 134
	s = X
	t = X
	u = X
	v = X
	w = eB
	x = X
	y = X
	z = X
	A = X
	B = X
	goto a
dj:
	se = m.Env.PyObject_GetAttr(m, l0, it)
	a = m.M
	bU = se
	goto dk
dl:
	sg = m.G5
	iv = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < iv {
		goto a8
	}
	sh = m.G5
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(sh))) = iw
	if iw != 0 {
		goto a8
	}
	si = m.G5
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
a8:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eE
	sj = m.G5
	if bU != sj {
		d = bU
		j = eE
		k = eE
		goto i
	}
	sk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+84))
	if -1 < sl {
		goto dH
	}
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[18])))
	so = m.Env.PyObject_GetOptionalAttr(m, c, sn, b+48)
	a = m.M
	if so != 0 {
		goto dI
	}
	sp = m.G5
	ix = *(*int32)(unsafe.Add(a, uint32(sp)))
	if 1073741823 < ix {
		goto dJ
	}
	sq = m.G5
	*(*int32)(unsafe.Add(a, uint32(sq))) = ix + 1
dJ:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iy
	sr = m.G5
	bZ = iy
	H = sr
t:
	if bZ != 0 {
		goto dK
	}
	b2 = 0
	b3 = H
X:
	eU = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	tl = m.G5
	if eU != 0 {
		goto dL
	}
	ab = 0
	l = tl
	n = l2
	o = l3
	p = c
	f = b
	q = ab
	g = ab
	r = 153
	s = ab
	t = ab
	u = ab
	v = ab
	w = ab
	x = ab
	y = ab
	z = ab
	A = b2
	B = b3
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	tk = m.G5
	if aw != tk {
		d = aw
		j = ax
		k = ay
		goto i
	}
	b2 = ax
	b3 = ay
	goto X
Y:
	tj = m.G5
	m.Env.X_Py_Dealloc(m, tj)
	a = m.M
	aw = eQ
	a4 = eR
	ax = eS
	ay = eT
	goto c
dH:
	iD = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[0])))
	eG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[7])))
	sx = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, sw, eG, sx)
	a = m.M
	if bV == 0 {
		goto dM
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iE {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iE + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	a2 = bV
dO:
	sD = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[19])))
	sE = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if iK == 0 {
		goto dP
	}
	sF = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, a2, iJ)
	a = m.M
	eI = sF
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eI
	sH = m.G5
	iL = 146
	if eI != 0 {
		goto dR
	}
	iM = 0
	cA = sH
	cB = c
	cC = iM
	cD = iL
	cE = iM
	goto o
dI:
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	ss = m.G5
	if V == 0 {
		iz = 0
		cA = ss
		cB = c
		cC = iz
		cD = 141
		cE = iz
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	iA = m.G31
	eF = base.B2i32(V == iA)
	if V == iA {
		bZ = eF
		H = V
		goto t
	}
	st = m.G30
	if V == st {
		bZ = eF
		H = V
		goto t
	}
	su = m.G5
	if V == su {
		bZ = eF
		H = V
		goto t
	}
	iB = 0
	iC = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	sv = m.G5
	if iB <= iC {
		bZ = iC
		H = V
		goto t
	}
	dS = sv
	dT = 142
	dU = iB
	dV = V
	goto s
dM:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto a9
	}
	sy = m.G11
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.Env.PyErr_GivenExceptionMatches(m, iF, sz)
	a = m.M
	if sA != 0 {
		goto dS
	}
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iG
	sB = m.G5
	iH = sB
	iI = iG
dT:
	cA = iH
	cB = c
	cC = 0
	cD = 146
	cE = iI
	goto o
a9:
	eH = Fn1377(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eH
	sC = m.G5
	if eH != 0 {
		a2 = eH
		goto dO
	}
	iH = sC
	iI = 0
	goto dT
dS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dP:
	sG = m.Env.PyObject_GetAttr(m, a2, iJ)
	a = m.M
	eI = sG
	goto dQ
dR:
	iN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iN {
		goto ba
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iO
	if iO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ba:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iP
	sI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iQ = m.Env.PyObject_IsInstance(m, c, sI)
	a = m.M
	sJ = m.G5
	if iQ == -1 {
		cY = 0
		pw = sJ
		px = c
		py = cY
		pz = iL
		pA = cY
		pB = cY
		pC = cY
		pD = iP
		goto cI
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < iR {
		goto bb
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iS
	if iS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bb:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	if iQ == eK {
		goto dU
	}
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[17])))
	iT = m.G5
	bW = Fn1513(m, c, sL, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	if bW != 0 {
		goto dV
	}
	Y = 0
	l = iT
	n = l2
	o = l3
	p = c
	f = b
	q = Y
	g = Y
	r = 147
	s = Y
	t = Y
	u = Y
	v = Y
	w = eK
	x = Y
	y = Y
	z = Y
	A = Y
	B = Y
	goto a
dU:
	sO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+64))
	if sP != 0 {
		goto dW
	}
	iY = 0
	b2 = iY
	b3 = iY
	goto X
dV:
	sM = m.G5
	iU = *(*int32)(unsafe.Add(a, uint32(sM)))
	if !(iU <= 1073741823) {
		iV = 0
		aw = bW
		a4 = b + 104
		ax = iV
		ay = iV
		goto c
	}
	sN = m.G5
	iW = iU + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = iW
	iX = b + 104
	bX = 0
	if iW == bX {
		eQ = bW
		eR = iX
		eS = bX
		eT = bX
		goto Y
	}
	aw = bW
	a4 = iX
	ax = bX
	ay = bX
	goto c
dW:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[11])))
	iZ = m.G5
	bY = Fn1513(m, c, sR, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	if bY == 0 {
		W = 0
		l = iZ
		n = l2
		o = l3
		p = c
		f = b
		q = W
		g = W
		r = 149
		s = W
		t = W
		u = W
		v = W
		w = W
		x = W
		y = W
		z = W
		A = W
		B = W
		goto a
	}
	sS = m.G5
	i0 = *(*int32)(unsafe.Add(a, uint32(sS)))
	if !(i0 <= 1073741823) {
		i1 = 0
		aw = bY
		a4 = b + 104
		ax = i1
		ay = i1
		goto c
	}
	sT = m.G5
	i2 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(sT))) = i2
	i3 = b + 104
	cZ = 0
	if i2 != 0 {
		aw = bY
		a4 = i3
		ax = cZ
		ay = cZ
		goto c
	}
	eQ = bY
	eR = i3
	eS = cZ
	eT = cZ
	goto Y
dK:
	i4 = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[0])))
	eL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[16])))
	sV = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, sU, eL, sV)
	a = m.M
	if b0 == 0 {
		goto dX
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i5 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = i5 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	c0 = b0
dZ:
	s1 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[12])))
	s2 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if i9 == 0 {
		goto d0
	}
	s3 = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, c0, i8)
	a = m.M
	eN = s3
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eN
	s5 = m.G5
	ja = 143
	if eN != 0 {
		goto d2
	}
	dS = s5
	dT = ja
	dU = 0
	dV = H
	goto s
dX:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto bc
	}
	sW = m.G11
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, i6, sX)
	a = m.M
	if sY != 0 {
		goto d3
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i7
	sZ = m.G5
	dS = sZ
	dT = 143
	dU = i7
	dV = H
	goto s
bc:
	eM = Fn1377(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eM
	s0 = m.G5
	if eM != 0 {
		c0 = eM
		goto dZ
	}
	dS = s0
	dT = 143
	dU = 0
	dV = H
	goto s
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
d0:
	s4 = m.Env.PyObject_GetAttr(m, c0, i8)
	a = m.M
	eN = s4
	goto d1
d2:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jb = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jb {
		goto bd
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = jc
	if jc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	jd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jd {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = jd + 1
d4:
	s6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	L = m.Env.PyObject_VectorcallMethod(m, s8, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	je = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < je {
		goto be
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jf
	if jf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
be:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jg
	eP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jh = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jh {
		goto bf
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ji
	if ji != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	s9 = m.G5
	if L == 0 {
		jj = 0
		pc = s9
		pd = jj
		pe = ja
		pf = jg
		pg = jj
		ph = H
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ta = m.G31
	if L == ta {
		goto bg
	}
	tb = m.G30
	if L == tb {
		goto bg
	}
	tc = m.G5
	if L != tc {
		goto d5
	}
bg:
	td = m.G31
	jm = base.B2i32(L == td)
d6:
	if jm == 0 {
		b2 = L
		b3 = H
		goto X
	}
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[17])))
	jn = m.G5
	b1 = Fn1513(m, L, tg, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	if b1 != 0 {
		goto d7
	}
	aa = 0
	l = jn
	n = l2
	o = l3
	p = c
	f = b
	q = aa
	g = aa
	r = 145
	s = aa
	t = aa
	u = aa
	v = aa
	w = aa
	x = aa
	y = aa
	z = aa
	A = L
	B = H
	goto a
d5:
	jk = 0
	jl = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	te = m.G5
	if jk <= jl {
		jm = jl
		goto d6
	}
	gl = te
	gm = l3
	gn = 144
	gp = jk
	gq = L
	gr = H
	goto U
d7:
	th = m.G5
	jo = *(*int32)(unsafe.Add(a, uint32(th)))
	if !(jo <= 1073741823) {
		aw = b1
		a4 = b + 84
		ax = L
		ay = H
		goto c
	}
	ti = m.G5
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ti))) = jp
	jq = b + 84
	if jp != 0 {
		aw = b1
		a4 = jq
		ax = L
		ay = H
		goto c
	}
	eQ = b1
	eR = jq
	eS = L
	eT = H
	goto Y
dL:
	tm = m.G5
	jr = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < jr {
		goto bh
	}
	tn = m.G5
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(tn))) = js
	if js != 0 {
		goto bh
	}
	to = m.G5
	m.Env.X_Py_Dealloc(m, to)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = eU
	j = b2
	k = b3
	goto i
de:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eW
	tw = m.G5
	if eW == 0 {
		gl = d
		gm = tw
		gn = 156
		gp = 0
		gq = j
		gr = k
		goto U
	}
	tx = m.G5
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	jw = eW
	eX = ty
	goto dg
u:
	o0 = 0
	o2 = d
	o3 = dP
	o4 = h
	o5 = o0
	o6 = dQ
	o7 = dR
	o8 = o0
	o9 = j
	pa = k
	goto aU
bi:
	cw = 0
	l = d
	n = oT
	o = h
	p = c
	f = b
	q = oU
	g = oV
	r = oW
	s = oX
	t = oY
	u = cw
	v = cw
	w = oZ
	x = cw
	y = cw
	z = cw
	A = j
	B = k
	goto a
bj:
	oT = oN
	oU = oO
	oV = oP
	oW = oQ
	oX = 0
	oY = oR
	oZ = oS
	goto bi
bk:
	oM = 0
	oN = oI
	oO = oJ
	oP = oM
	oQ = oK
	oR = oM
	oS = oL
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oH
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	l = d
	n = N
	o = h
	p = c
	f = b
	q = ap
	g = ak
	r = 176
	s = ak
	t = ak
	u = ak
	v = ak
	w = ak
	x = ak
	y = ak
	z = ak
	A = j
	B = k
	goto a
Z:
	uq = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[6])))
	ur = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(ur)+72))
	if kr == 0 {
		goto d8
	}
	us = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, l0, kq)
	a = m.M
	a6 = us
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	if a6 != 0 {
		goto ea
	}
	oI = e
	oJ = D
	oK = 180
	oL = 0
	goto bk
bm:
	t7 = m.G5
	if h != t7 {
		goto eb
	}
	e = N
	D = 0
	goto Z
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	N = b5
	goto bm
bn:
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	b5 = j0
	goto j
dh:
	tN = m.G5
	if h != tN {
		goto aa
	}
	tO = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[6])))
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if jM == 0 {
		goto ec
	}
	tQ = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, l0, jL)
	a = m.M
	a5 = tQ
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	tS = m.G5
	if a5 != 0 {
		goto ee
	}
	ad = 0
	l = d
	n = l2
	o = tS
	p = c
	f = b
	q = ad
	g = ad
	r = 164
	s = ad
	t = ad
	u = ad
	v = ad
	w = ad
	x = ad
	y = ad
	z = ad
	A = j
	B = k
	goto a
di:
	tD = m.G5
	jy = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < jy {
		goto bo
	}
	tE = m.G5
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(tE))) = jz
	if jz != 0 {
		goto bo
	}
	tF = m.G5
	m.Env.X_Py_Dealloc(m, tF)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	tG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+84))
	if -1 < tH {
		N = J
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	jA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jA {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = jA + 1
ef:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[20])))
	bs = Fn1366(m, tJ, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c2 == c1 {
		goto ab
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jB {
		goto ab
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jC
	if jC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ab:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jD
	jE = 161
	if bs == jD {
		dP = J
		dQ = jE
		dR = c1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	tM = m.Env.PyObject_VectorcallMethod(m, tL, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = tM
	jF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jF {
		goto bp
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jG
	if jG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jH {
		goto bq
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jI
	if jI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bq:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eY
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c3 == eY {
		dP = J
		dQ = jE
		dR = eY
		goto u
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jJ {
		b5 = J
		goto j
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jK
	if jK == 0 {
		j0 = J
		j1 = c3
		goto bn
	}
	b5 = J
	goto j
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eZ
	t6 = m.G9
	b4 = Fn1366(m, t6, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	if b4 != 0 {
		goto eg
	}
	gl = d
	gm = h
	gn = 169
	gp = eZ
	gq = j
	gr = k
	goto U
ec:
	tR = m.Env.PyObject_GetAttr(m, l0, jL)
	a = m.M
	a5 = tR
	goto ed
ee:
	tT = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+84))
	jN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jN {
		goto br
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jO
	if jO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if tU&536870912 != 0 {
		goto aa
	}
	tV = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[22])))
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if jQ == 0 {
		goto eh
	}
	tX = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, l0, jP)
	a = m.M
	am = tX
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	tZ = m.G5
	jR = 165
	if am != 0 {
		goto ej
	}
	ae = 0
	l = d
	n = l2
	o = tZ
	p = c
	f = b
	q = ae
	g = ae
	r = jR
	s = ae
	t = ae
	u = ae
	v = ae
	w = ae
	x = ae
	y = ae
	z = ae
	A = j
	B = k
	goto a
eh:
	tY = m.Env.PyObject_GetAttr(m, l0, jP)
	a = m.M
	am = tY
	goto ei
ej:
	t0 = m.G31
	if am == t0 {
		goto bs
	}
	t1 = m.G30
	if am == t1 {
		goto bs
	}
	t2 = m.G5
	if am != t2 {
		goto ek
	}
bs:
	t3 = m.G31
	c4 = am
	jU = base.B2i32(am != t3)
el:
	jV = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jV {
		goto bt
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jW
	if jW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bt:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jX
	if jU != 0 {
		e = l2
		D = jX
		goto Z
	}
	goto aa
ek:
	jS = 0
	jT = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	t4 = m.G5
	if !(jS <= jT) {
		an = 0
		l = d
		n = l2
		o = t4
		p = c
		f = b
		q = an
		g = an
		r = jR
		s = an
		t = jS
		u = an
		v = an
		w = an
		x = an
		y = an
		z = an
		A = j
		B = k
		goto a
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c4 = t5
	jU = base.B2i32(jT == 0)
	goto el
eg:
	jY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(jY <= 1073741823) {
		b5 = b4
		goto j
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = jZ
	if jZ != 0 {
		b5 = b4
		goto j
	}
	j0 = b4
	j1 = l2
	goto bn
eb:
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t8 = m.G20
	if j2 == t8 {
		goto em
	}
	t9 = m.G21
	if j2 != t9 {
		goto en
	}
em:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	j3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j3 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j3 + 1
eo:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j4
	e2 = j4
ep:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+84))
	uc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = 0
	c5 = uc
	b6 = ub
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e2 != 0 {
		goto eq
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ue = m.G20
	j7 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ud != ue {
		goto er
	}
	if j7 <= c6 {
		goto bu
	}
	uf = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(uf+c6<<2)))
	j8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if j8 < 1073741824 {
		e5 = e3
		ka = j8
		goto bv
	}
	e6 = e3
bw:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ug + 1
	ap = e6
es:
	if ao == 0 {
		goto ad
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kf {
		goto ad
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kg
	if kg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ad:
	kh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kh {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = kh + 1
et:
	uk = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[23])))
	ul = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ul)+72))
	if kj == 0 {
		goto eu
	}
	um = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, ap, ki)
	a = m.M
	c7 = um
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	if c7 != 0 {
		goto ew
	}
	oH = N
	goto bl
en:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	e0 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	e1 = 0
	j5 = 175
	if e0 == e1 {
		dP = N
		dQ = j5
		dR = e1
		goto u
	}
	ua = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(ua)+112))
	if j6 == 0 {
		dP = N
		dQ = j5
		dR = e1
		goto u
	}
	e2 = j6
	goto ep
ae:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kd = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < kd {
		goto bx
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = ke
	if ke != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e = N
	D = ao
	goto Z
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	goto ae
eq:
	kb = m.T0[e2].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	if kb != 0 {
		ap = kb
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e7
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == e7 {
		goto ae
	}
	uh = m.G22
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	uj = Fn1396(m, kc, ui)
	a = m.M
	if uj != 0 {
		goto ex
	}
	oI = N
	oJ = ao
	oK = 175
	oL = e7
	goto bk
bv:
	*(*int32)(unsafe.Add(a, uint32(e5))) = ka + 1
	e6 = e5
	goto bw
er:
	if j7 <= c6 {
		goto bu
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b7+c6<<2+16)))
	j9 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < j9 {
		e6 = e4
		goto bw
	}
	e5 = e4
	ka = j9
	goto bv
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
eu:
	un = m.Env.PyObject_GetAttr(m, ap, ki)
	a = m.M
	c7 = un
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	c8 = m.Env.PyObject_VectorcallMethod(m, up, b+48, int32(-2147483645), int32(0))
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kk {
		goto by
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kl
	if kl != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
by:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	km = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < km {
		goto bz
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = kn
	if kn != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
bz:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fa
	if c8 == fa {
		oH = fa
		goto bl
	}
	c9 = 0
	ko = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ko {
		ao = ap
		c5 = c9
		b6 = c9
		goto ac
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kp
	if kp != 0 {
		ao = ap
		c5 = 0
		b6 = c9
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	ao = ap
	c5 = 0
	b6 = c9
	goto ac
d8:
	ut = m.Env.PyObject_GetAttr(m, l0, kq)
	a = m.M
	a6 = ut
	goto d9
ea:
	uu = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+84))
	ks = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ks {
		goto bA
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kt
	if kt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bA:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	if uv&536870912 == b8 {
		E = b8
		F = b8
		G = b8
		goto bB
	}
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ku
	uw = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[6])))
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(ux)+72))
	if kw == ku {
		goto ey
	}
	uy = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, l0, kv)
	a = m.M
	K = uy
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	kx = 0
	fb = 181
	if K == kx {
		goto bC
	}
	uA = m.G5
	if K != uA {
		goto eA
	}
	ky = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ky + 25667
	uB = m.G4
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	uD = m.Env.PyErr_Format(m, uC, ky+125044, b+32)
	a = m.M
bC:
	oG = 0
	oN = e
	oO = D
	oP = oG
	oQ = fb
	oR = kx
	oS = oG
	goto bj
v:
	cv = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = cv
	r = k9
	s = cv
	t = 0
	u = cv
	v = b9
	w = cv
	x = cv
	y = lb
	z = fg
	A = j
	B = k
	goto a
k:
	dO = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = dO
	r = ct
	s = dO
	t = cu
	u = i
	v = E
	w = dO
	x = dO
	y = F
	z = G
	A = j
	B = k
	goto a
bD:
	gk = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = gk
	r = oF
	s = gk
	t = dx
	u = i
	v = E
	w = gk
	x = O
	y = F
	z = G
	A = j
	B = k
	goto a
f:
	gj = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = gj
	r = bC
	s = bD
	t = gj
	u = i
	v = E
	w = gj
	x = O
	y = F
	z = G
	A = j
	B = k
	goto a
bE:
	oE = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = oB
	r = oC
	s = oE
	t = oD
	u = i
	v = E
	w = oE
	x = C
	y = F
	z = G
	A = j
	B = k
	goto a
l:
	oB = 0
	oC = cr
	oD = cs
	goto bE
af:
	gi = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = gf
	r = gg
	s = gi
	t = gi
	u = i
	v = E
	w = gi
	x = gh
	y = F
	z = G
	A = j
	B = k
	goto a
d:
	gf = 0
	gg = bk
	gh = bl
	goto af
bF:
	oA = 0
	l = ov
	n = ow
	o = h
	p = c
	f = b
	q = D
	g = ox
	r = oy
	s = ah
	t = oz
	u = i
	v = E
	w = oA
	x = oA
	y = F
	z = G
	A = j
	B = k
	goto a
e:
	ov = bg
	ow = bh
	ox = 0
	oy = bi
	oz = bj
	goto bF
m:
	bg = d
	bh = e
	bi = 230
	bj = cq
	goto e
w:
	cp = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = cp
	r = dJ
	s = cp
	t = dK
	u = cp
	v = dL
	w = cp
	x = cp
	y = dM
	z = dN
	A = j
	B = k
	goto a
ag:
	dJ = gb
	dK = 0
	dL = gc
	dM = gd
	dN = ge
	goto w
bB:
	u5 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[22])))
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(u6)+72))
	if lC == 0 {
		goto eB
	}
	u7 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, l0, lB)
	a = m.M
	ar = u7
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	lD = 189
	if ar == 0 {
		gb = lD
		gc = E
		gd = F
		ge = G
		goto ag
	}
	u9 = m.G31
	if ar == u9 {
		goto bG
	}
	va = m.G30
	if ar == va {
		goto bG
	}
	vb = m.G5
	if ar != vb {
		goto eD
	}
bG:
	vc = m.G31
	dp = ar
	lG = base.B2i32(ar != vc)
eE:
	lH = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lH {
		goto bH
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lI
	if lI != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if lG != 0 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	lJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lJ {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lJ + 1
eG:
	ve = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[22])))
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(vf)+72))
	if lL == 0 {
		goto eH
	}
	vg = m.T0[lL].(func(*base.Module, int32, int32) int32)(m, l0, lK)
	a = m.M
	dq = vg
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dq
	lM = 190
	if dq == 0 {
		gb = lM
		gc = E
		gd = F
		ge = G
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	fl = 0
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[21])))
	vk = m.Env.PyObject_VectorcallMethod(m, vj, b+48, int32(-2147483646), fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vk
	Fn1343(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lN = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lN {
		goto bI
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = lO
	if lO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
bI:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lP
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dr == lP {
		dJ = lM
		dK = fl
		dL = E
		dM = F
		dN = G
		goto w
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lQ {
		goto bJ
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lR
	if lR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
eF:
	vl = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[25])))
	vm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(vm)+72))
	if lT == 0 {
		goto eJ
	}
	vn = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, l0, lS)
	a = m.M
	i = vn
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if i != 0 {
		goto eL
	}
	dJ = 192
	dK = 0
	dL = E
	dM = F
	dN = G
	goto w
ey:
	uz = m.Env.PyObject_GetAttr(m, l0, kv)
	a = m.M
	K = uz
	goto ez
eA:
	kz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	uE = m.G9
	uF = m.G1
	if kz == uE {
		goto eM
	}
	kA = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[26])))
	uG = m.G28
	if kz != uG {
		goto eN
	}
eM:
	kB = m.Env.PyDict_Size(m, K)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	if kC <= 1073741823 {
		goto eO
	}
	dd = K
	fe = 1
	ff = kB
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	if dd == 0 {
		goto bC
	}
	kJ = fe
	kK = ff
eP:
	kL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kL {
		goto bL
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kM
	if kM != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bL:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kN
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de == kN {
		goto ah
	}
	kO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kO {
		goto ah
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kP
	if kP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ah:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kQ
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	kR = kQ
	a8 = df
	aq = df
	a9 = df
eQ:
	uK = Fn1514(m, kR, kK, b+80, b+100, b+108, kJ)
	a = m.M
	switch uK + 1 {
	case 0:
		gb = fb
		gc = a8
		gd = aq
		ge = a9
		goto ag
	case 1:
		goto eR
	default:
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto ai
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kS {
		goto ai
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kT
	if kT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ai:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kU
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == kU {
		goto aj
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kV {
		goto aj
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kW
	if kW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aj:
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	fh = uL
eS:
	az = *(*int32)(unsafe.Add(a, uint32(fh)))
	if az == 0 {
		goto eT
	}
	uM = m.G5
	if az != uM {
		goto eU
	}
eT:
	kX = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if kX != 0 {
		fh = kX
		goto eS
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	fi = ca
	dh = ca
	fj = ca
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	uO = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[9])))
	uP = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(uP)+72))
	if k1 == 0 {
		goto eW
	}
	uQ = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, b9, k0)
	a = m.M
	bu = uQ
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	if bu != 0 {
		goto eY
	}
	di = 0
	Fn1343(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	uS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1343(m, uS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	uT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1343(m, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	uU = m.G25
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = Fn1511(m, bt, uV)
	a = m.M
	if uW != 0 {
		goto eZ
	}
	k9 = 183
	la = fi
	cc = dh
	cd = fj
	lb = aq
e0:
	lc = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = la
	if dk == 0 {
		goto ak
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ld {
		goto ak
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = le
	if le != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ak:
	if cd == 0 {
		goto al
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < lf {
		goto al
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = lg
	if lg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
al:
	if cc != 0 {
		goto e1
	}
	goto v
eN:
	if kA == 0 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	kE = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, kA, b+48, int32(-2147483647), kE)
	a = m.M
	if a7 != 0 {
		goto e3
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	oT = e
	oU = D
	oV = da
	oW = fb
	oX = kE
	oY = da
	oZ = da
	goto bi
eO:
	kD = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = kC + kD
	dd = K
	fe = kD
	ff = kB
	goto bK
x:
	dd = db
	fe = dc
	ff = 0
	goto bK
e2:
	uJ = m.Env.PyObject_GetIter(m, K)
	a = m.M
	db = uJ
	dc = 0
	goto x
e3:
	kF = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	uH = m.G21
	if kF == uH {
		goto e4
	}
	uI = m.G20
	if kF != uI {
		goto e5
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a7
	kG = 0
	kJ = kG
	kK = kG
	goto eP
e5:
	fc = m.Env.PyObject_GetIter(m, a7)
	a = m.M
	fd = 0
	kH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kH {
		db = fc
		dc = fd
		goto x
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kI
	if kI != 0 {
		db = fc
		dc = fd
		goto x
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	db = fc
	dc = fd
	goto x
bM:
	kR = lz
	a8 = b9
	aq = lA
	a9 = fg
	goto eQ
eR:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lx = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lx {
		goto bN
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ly
	if ly != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	E = a8
	F = aq
	G = a9
	goto bB
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	kY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kY {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = kY + 1
e6:
	dg = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	kZ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kZ {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = kZ + 1
e7:
	uN = m.Env.PyException_GetTraceback(m, az)
	a = m.M
	fi = az
	dh = uN
	fj = dg
	goto eV
eW:
	uR = m.Env.PyObject_GetAttr(m, b9, k0)
	a = m.M
	bu = uR
	goto eX
e1:
	lv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lv {
		goto v
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = lw
	if lw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto v
eZ:
	do = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+88)) = ls
	if do == ls {
		goto am
	}
	lt = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lt {
		goto am
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lu
	if lu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
am:
	Fn1512(m, bt, fj, fi, dh)
	a = m.M
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lz = u4
	lA = aq
	goto bM
e8:
	lh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lh {
		goto bO
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = li
	if li != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bO:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lj
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dl == lj {
		goto an
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lk {
		goto an
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ll
	if ll != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
an:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lm
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dm == lm {
		goto ao
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ln {
		goto ao
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lo
	if lo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ao:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lp
	dn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dn == lp {
		goto ap
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lq {
		goto ap
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lr
	if lr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lz = u3
	lA = bu
	goto bM
eY:
	if aq == 0 {
		goto aq
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < k2 {
		goto aq
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = k3
	if k3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	k4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k4 {
		k5 = e
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k4 + 1
	uX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k5 = uX
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k5
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[24])))
	k6 = 0
	cb = m.Env.PyObject_VectorcallMethod(m, uZ, b+48, int32(-2147483645), k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	dj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dj == k6 {
		goto ar
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < k7 {
		goto ar
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = k8
	if k8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if cb != 0 {
		goto e8
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k9 = 187
	la = u1
	cc = u0
	cd = u2
	lb = bu
	goto e0
eB:
	u8 = m.Env.PyObject_GetAttr(m, l0, lB)
	a = m.M
	ar = u8
	goto eC
eD:
	lE = 0
	lF = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if lF < lE {
		dJ = lD
		dK = lE
		dL = E
		dM = F
		dN = G
		goto w
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dp = vd
	lG = base.B2i32(lF == 0)
	goto eE
eH:
	vh = m.Env.PyObject_GetAttr(m, l0, lK)
	a = m.M
	dq = vh
	goto eI
eJ:
	vo = m.Env.PyObject_GetAttr(m, l0, lS)
	a = m.M
	i = vo
	goto eK
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	lU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lU {
		lV = i
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = lU + 1
	vp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lV = vp
fa:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lV
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[27])))
	lW = m.Env.PyObject_VectorcallMethod(m, vr, b+48, int32(-2147483647), fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lW
	ds = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ds == fn {
		aA = lW
		goto fb
	}
	lX = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lX {
		goto bP
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lY
	if lY != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bP:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aA = vs
fb:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fo
	bv = 193
	if aA == fo {
		ct = bv
		cu = fo
		goto k
	}
	vt = m.G31
	if aA == vt {
		goto bQ
	}
	vu = m.G30
	if aA == vu {
		goto bQ
	}
	vv = m.G5
	if aA != vv {
		goto fc
	}
bQ:
	vw = m.G31
	dt = aA
	l7 = base.B2i32(aA != vw)
fd:
	l8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < l8 {
		goto bR
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = l9
	if l9 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bR:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = du
	if l7 != 0 {
		goto bS
	}
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ma
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[28])))
	aB = Fn1361(m, vz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if aB == ma {
		bk = bv
		bl = du
		goto d
	}
	vA = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[29])))
	vB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if mc == 0 {
		goto fe
	}
	vC = m.T0[mc].(func(*base.Module, int32, int32) int32)(m, aB, mb)
	a = m.M
	af = vC
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	if af == 0 {
		bk = bv
		bl = du
		goto d
	}
	md = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < md {
		goto bT
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = me
	if me != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	vE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	vF = m.G43
	if vE == vF {
		goto fg
	}
	ce = af
	mj = b + 52
	mk = -2147483647
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	vG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vG
	vH = Fn1366(m, ce, mj, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vH
	vI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1343(m, vI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ml {
		goto bU
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mm
	if mm != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bU:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == fq {
		ct = bv
		cu = fq
		goto k
	}
	vJ = m.G31
	if ba == vJ {
		goto bV
	}
	vK = m.G30
	if ba == vK {
		goto bV
	}
	vL = m.G5
	if ba != vL {
		goto fi
	}
bV:
	vM = m.G31
	dw = ba
	mp = base.B2i32(ba != vM)
fj:
	mq = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mq {
		goto bW
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mr
	if mr != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bW:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	if mp == fr {
		goto bS
	}
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[30])))
	O = Fn1361(m, vP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if O != 0 {
		goto fk
	}
	ct = 194
	cu = fr
	goto k
fc:
	lZ = 0
	l6 = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if l6 < lZ {
		ct = bv
		cu = lZ
		goto k
	}
	vx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dt = vx
	l7 = base.B2i32(l6 == 0)
	goto fd
bS:
	wD = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[31])))
	wE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(wE)+72))
	if nE == 0 {
		goto fl
	}
	wF = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, l0, nD)
	a = m.M
	ah = wF
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah != 0 {
		goto fn
	}
	bk = 220
	bl = du
	goto d
fe:
	vD = m.Env.PyObject_GetAttr(m, aB, mb)
	a = m.M
	af = vD
	goto ff
fg:
	fp = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fp
	dv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mf = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mf {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mf + 1
fo:
	mg = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mg {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = mg + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	mh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mh {
		goto bX
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mi
	if mi != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bX:
	ce = dv
	mj = b + 48
	mk = 2
	goto fh
fi:
	mn = 0
	mo = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if mo < mn {
		ct = bv
		cu = mn
		goto k
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dw = vN
	mp = base.B2i32(mo == 0)
	goto fj
fk:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	ms = m.Env.PySequence_Contains(m, e, i)
	a = m.M
	if !(dx <= ms) {
		oF = 195
		goto bD
	}
	if ms != 1 {
		goto fq
	}
	fs = Fn1515(m, e, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fs
	if fs != 0 {
		goto fr
	}
	oF = 196
	goto bD
g:
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[30])))
	bw = Fn1361(m, vV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	if bw != 0 {
		goto fs
	}
	cr = 202
	cs = dx
	goto l
fq:
	cf = 0
	mv = m.Env.PySequence_Contains(m, d, i)
	a = m.M
	if cf <= mv {
		goto ft
	}
	bC = 197
	bD = cf
	goto f
fr:
	mt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mt {
		goto bY
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mu
	if mu != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	C = fs
	goto g
ft:
	if mv != 1 {
		goto fu
	}
	ft = Fn1515(m, d, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ft
	if ft != 0 {
		goto fv
	}
	bC = 198
	bD = cf
	goto f
fu:
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[32])))
	fu = Fn1361(m, vR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fu
	my = 199
	if fu == 0 {
		bC = my
		bD = cf
		goto f
	}
	mz = m.Env.PyObject_HasAttrWithError(m, fu, i)
	a = m.M
	if mz == -1 {
		bC = my
		bD = cf
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mA = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < mA {
		goto bZ
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = mB
	if mB != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bZ:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fw
	if mz != 0 {
		goto fw
	}
	C = O
	goto g
fv:
	mw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mw {
		goto b0
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mx
	if mx != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	C = ft
	goto g
fw:
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[32])))
	fx = Fn1361(m, vT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fx
	mC = 200
	if fx == 0 {
		bC = mC
		bD = fw
		goto f
	}
	cg = Fn1516(m, fx, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	if cg == 0 {
		bC = mC
		bD = fw
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mD = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mD {
		goto b1
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = mE
	if mE != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	mF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mF {
		C = cg
		goto g
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mG
	if mG != 0 {
		C = cg
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	C = cg
	goto g
fs:
	mH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mH {
		goto b2
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mI
	if mI != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b2:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	if C == bw {
		goto fx
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[7])))
	aC = Fn1361(m, vX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	fA = 203
	if aC == 0 {
		cr = fA
		cs = fz
		goto l
	}
	vY = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[33])))
	vZ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(vZ)+72))
	if mK == 0 {
		goto fy
	}
	v0 = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, aC, mJ)
	a = m.M
	fB = v0
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fB
	if fB == 0 {
		cr = fA
		cs = fz
		goto l
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mL {
		goto b3
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mM
	if mM != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b3:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mN
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mO = m.Env.PyObject_IsInstance(m, C, v2)
	a = m.M
	if mO == -1 {
		cr = fA
		cs = mN
		goto l
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mP = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mP {
		goto b4
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = mQ
	if mQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
b4:
	mR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mR
	if mO == mR {
		goto fA
	}
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1517(m, bx, b+96, b+92, b+88)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mS {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = mS + 1
fB:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[34])))
	v5 = m.Env.PyObject_VectorcallMethod(m, v4, b+48, int32(-2147483647), ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v5
	Fn1343(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	mT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if mT == ch {
		goto fC
	}
	dy = 0
	Fn1343(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1512(m, bx, v6, v7, v8)
	a = m.M
	cF = mT
	cG = d
	cH = e
	cI = h
	cJ = c
	cK = b
	aI = D
	aJ = dy
	aK = ch
	aL = i
	aM = E
	aN = dy
	aO = C
	aP = F
	aQ = G
	aR = j
	aS = k
	goto p
fD:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	bb = 218
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[35])))
	aD = Fn1361(m, wq)
	a = m.M
	if aD == dz {
		cr = bb
		cs = dz
		goto l
	}
	wr = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[36])))
	ws = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	na = *(*int32)(unsafe.Add(a, uint32(ws)+72))
	if na == 0 {
		goto fE
	}
	wt = m.T0[na].(func(*base.Module, int32, int32) int32)(m, aD, m9)
	a = m.M
	ag = wt
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag != 0 {
		goto fG
	}
	oB = aD
	oC = bb
	oD = dz
	goto bE
as:
	m8 = 0
	cF = fH
	cG = d
	cH = e
	cI = h
	cJ = c
	cK = b
	aI = D
	aJ = m8
	aK = m8
	aL = i
	aM = E
	aN = fI
	aO = C
	aP = F
	aQ = G
	aR = j
	aS = k
	goto p
fx:
	if bO != 0 {
		goto fD
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m6 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m6 + 1
fH:
	m7 = 0
	Fn1343(m, m7)
	a = m.M
	fH = l0
	fI = m7
	goto as
fy:
	v1 = m.Env.PyObject_GetAttr(m, aC, mJ)
	a = m.M
	fB = v1
	goto fz
fA:
	m4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < m4 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = m4 + 1
fI:
	m5 = 0
	Fn1343(m, m5)
	a = m.M
	fH = C
	fI = m5
	goto as
fC:
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn1343(m, v9)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	Fn1343(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	wa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1343(m, wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	wb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1343(m, wb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	wc = m.G11
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = Fn1511(m, bx, wd)
	a = m.M
	if we != 0 {
		goto fJ
	}
	mV = 208
fK:
	wj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	wk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1512(m, bx, wj, wk, wl)
	a = m.M
	gf = by
	gg = mV
	gh = C
	goto af
fL:
	mW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mW {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mW + 1
fM:
	Fn1343(m, 0)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mX = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mX {
		goto b5
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = mY
	if mY != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mZ = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mZ {
		goto b6
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = m0
	if m0 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
b6:
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m1
	fG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m2 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < m2 {
		goto b7
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = m3
	if m3 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	wm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	wn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1512(m, bx, wm, wn, wo)
	a = m.M
	fH = l0
	fI = m1
	goto as
fJ:
	mU = m.G1
	Fn1374(m, mU+71766, 208, mU+2848)
	a = m.M
	Fn1518(m, bx, b+104, b+84, b+100)
	a = m.M
	if bO == 0 {
		goto fL
	}
	wf = m.Env.PyThreadState_Get(m)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	wh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1397(m, wf, wg, wh, wi)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fD
	mV = 211
	goto fK
fE:
	wu = m.Env.PyObject_GetAttr(m, aD, m9)
	a = m.M
	ag = wu
	goto fF
fG:
	nb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nb {
		goto b8
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nc
	if nc != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b8:
	wv = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ww = m.G43
	if wv == ww {
		goto fN
	}
	fJ = 0
	ci = ag
	nh = b + 52
	ni = -2147483648
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fJ
	wx = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[37])))
	if bc == 0 {
		bk = bb
		bl = C
		goto d
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nj {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = nj + 1
fP:
	wy = m.Env.PyObject_Vectorcall(m, ci, nh, ni, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = wy
	Fn1343(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	nk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nk {
		goto b9
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nl
	if nl != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b9:
	nm = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < nm {
		goto ca
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = nn
	if nn != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ca:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = no
	np = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if np == no {
		bk = bb
		bl = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = np
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nq
	wz = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if aE == nq {
		bk = bb
		bl = C
		goto d
	}
	nr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nr {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = nr + 1
fQ:
	wA = m.G15
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyObject_Vectorcall(m, wB, b+52, int32(-2147483647), aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wC
	ns = 0
	Fn1343(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ns
	fK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nt = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < nt {
		goto cb
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = nu
	if nu != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	nv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nv {
		goto cc
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nw
	if nw != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cc:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ny == nx {
		bk = bb
		bl = C
		goto d
	}
	nz = 0
	Fn1407(m, ny, nz, nz)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	nA = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nA {
		goto cd
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = nB
	if nB != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cd:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nC
	gf = nC
	gg = bb
	gh = C
	goto af
fN:
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nd {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = nd + 1
fR:
	ne = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < ne {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = ne + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dB
	nf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nf {
		goto ce
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ng
	if ng != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ce:
	fJ = dA
	ci = dB
	nh = b + 48
	ni = 1
	goto fO
fl:
	wG = m.Env.PyObject_GetAttr(m, l0, nD)
	a = m.M
	ah = wG
	goto fm
fn:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fM
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1517(m, bz, b+88, b+92, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fM
	wH = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	if cj == fM {
		goto fT
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < nF {
		nG = cj
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = nF + 1
	wI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nG = wI
fU:
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[39])))
	wL = m.Env.PyObject_Vectorcall(m, wK, b+48|4, int32(-2147483647), nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wL
	nH = 0
	Fn1343(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nH
	fN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nI = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nI {
		goto cf
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = nJ
	if nJ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if nK != 0 {
		goto fV
	}
fT:
	wM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn1343(m, wM)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	wN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1343(m, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	Fn1343(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	wO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1343(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	wP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1343(m, wP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	wQ = m.G11
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	wS = Fn1511(m, bz, wR)
	a = m.M
	if wS != 0 {
		goto fW
	}
	nM = 222
fX:
	wX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn1512(m, bz, wX, wY, wZ)
	a = m.M
	dE = 0
	dF = nM
at:
	f2 = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = dE
	r = dF
	s = ah
	t = f2
	u = i
	v = E
	w = f2
	x = f2
	y = F
	z = G
	A = j
	B = k
	goto a
fY:
	bB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1517(m, bB, b+96, b+92, b+88)
	a = m.M
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	x3 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[38])))
	if bf == f3 {
		goto cg
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < oc {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = oc + 1
fZ:
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[39])))
	aG = m.Env.PyObject_Vectorcall(m, x5, b+48|4, int32(-2147483647), bf)
	a = m.M
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1343(m, x6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < od {
		goto ch
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oe
	if oe != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ch:
	if aG == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	of = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < of {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = of + 1
f0:
	x7 = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[6])))
	x8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(x8)+72))
	if oh == 0 {
		goto f1
	}
	x9 = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, l0, og)
	a = m.M
	dG = x9
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dG
	oi = 241
	if dG != 0 {
		goto f3
	}
	f5 = aj
	f6 = oi
	f7 = aG
ci:
	yi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	yj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1512(m, bB, yi, yj, yk)
	a = m.M
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = f5
	r = f6
	s = ah
	t = aj
	u = i
	v = E
	w = f7
	x = 0
	y = F
	z = G
	A = j
	B = k
	goto a
f4:
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1343(m, w3)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1343(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1343(m, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn1512(m, bz, w6, w7, w8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[40])))
	nN = Fn1361(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nN
	fP = 229
	if nN == ai {
		bg = d
		bh = e
		bi = fP
		bj = ai
		goto e
	}
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[32])))
	aF = Fn1361(m, xc)
	a = m.M
	if aF == 0 {
		cq = ai
		goto m
	}
	xd = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[17])))
	xe = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(xe)+72))
	if nP == 0 {
		goto f5
	}
	xf = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, aF, nO)
	a = m.M
	I = xf
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto f7
	}
	ov = d
	ow = e
	ox = aF
	oy = 230
	oz = ai
	goto bF
fV:
	ck = 0
	Fn1343(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ck
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn1512(m, bz, w0, w1, w2)
	a = m.M
	cF = nK
	cG = d
	cH = e
	cI = h
	cJ = c
	cK = b
	aI = D
	aJ = ah
	aK = ck
	aL = i
	aM = E
	aN = ck
	aO = ck
	aP = F
	aQ = G
	aR = j
	aS = k
	goto p
fW:
	nL = m.G1
	Fn1374(m, nL+71766, 222, nL+2848)
	a = m.M
	Fn1518(m, bz, b+100, b+104, b+76)
	a = m.M
	if bO == 0 {
		goto f4
	}
	wT = m.Env.PyThreadState_Get(m)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	wV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1397(m, wT, wU, wV, wW)
	a = m.M
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fO
	nM = 225
	goto fX
f5:
	xg = m.Env.PyObject_GetAttr(m, aF, nO)
	a = m.M
	I = xg
	goto f6
f7:
	nQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nQ {
		goto cj
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nR
	if nR != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cj:
	xh = m.G5
	if I == xh {
		xi = m.G1
		xj = m.G10
		xk = *(*int32)(unsafe.Add(a, uint32(xj)))
		m.Env.PyErr_SetString(m, xk, xi+77715)
		a = m.M
		bg = d
		bh = e
		bi = 230
		bj = ai
		goto e
	}
	xl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	xm = m.G9
	if xl != xm {
		goto f8
	}
	xn = *(*int32)(unsafe.Add(a, uint32(I)))
	if xn != 1 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	cm = I
y:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nW
	xp = m.G5
	if d != xp {
		goto ga
	}
	xq = m.G1
	xr = m.G10
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	m.Env.PyErr_SetString(m, xs, xq+77715)
	a = m.M
	xt = m.G5
	bg = xt
	bh = e
	bi = 230
	bj = nW
	goto e
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fQ
	xo = m.G9
	fR = Fn1366(m, xo, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fR
	if fR == fQ {
		cq = fQ
		goto m
	}
	nU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nU {
		goto ck
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nV
	if nV != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ck:
	cm = fR
	goto y
f9:
	cl = m.Env.PyDict_Copy(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	if cl == 0 {
		cq = ai
		goto m
	}
	nS = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(nS <= 1073741823) {
		cm = cl
		goto y
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nT
	if nT != 0 {
		cm = cl
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cm = cl
	goto y
ga:
	xu = m.Env.PyDict_Update(m, cm, d)
	a = m.M
	if -1 < xu {
		goto gb
	}
	fS = 0
	xv = m.G4
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = m.Env.PyErr_ExceptionMatches(m, xw)
	a = m.M
	if xx == fS {
		cq = fS
		goto m
	}
	xy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = xz
	xA = m.G1
	xB = m.G10
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = m.Env.PyErr_Format(m, xC, xA+63850, b)
	a = m.M
	bg = d
	bh = e
	bi = 230
	bj = fS
	goto e
gb:
	xE = m.G5
	if e == xE {
		xF = m.G1
		xG = m.G10
		xH = *(*int32)(unsafe.Add(a, uint32(xG)))
		m.Env.PyErr_SetString(m, xH, xF+77715)
		a = m.M
		xI = m.G5
		bg = d
		bh = xI
		bi = 230
		bj = 0
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xJ = m.Env.PyDict_Update(m, cn, e)
	a = m.M
	if -1 < xJ {
		goto gc
	}
	fT = 0
	xK = m.G4
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_ExceptionMatches(m, xL)
	a = m.M
	if xM == fT {
		cq = fT
		goto m
	}
	xN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xO
	xP = m.G1
	xQ = m.G10
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	xS = m.Env.PyErr_Format(m, xR, xP+63850, b+16)
	a = m.M
	bg = d
	bh = e
	bi = 230
	bj = fT
	goto e
gc:
	xT = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[41])))
	xU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(xU)+72))
	if nY == 0 {
		goto gd
	}
	xV = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, l0, nX)
	a = m.M
	bd = xV
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	fU = 0
	if bd != 0 {
		goto gf
	}
	dE = fU
	dF = 233
	goto at
gd:
	xW = m.Env.PyObject_GetAttr(m, l0, nX)
	a = m.M
	bd = xW
	goto ge
gf:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	xX = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	xY = m.G43
	if xX == xY {
		goto gg
	}
	dC = b + 48 | 4
	dD = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xZ
	x0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[42])))
	if be == 0 {
		dE = fU
		dF = fP
		goto at
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < n3 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = n3 + 1
gh:
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aj = m.Env.PyObject_Vectorcall(m, x1, dC, dD, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1343(m, x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < n4 {
		goto cl
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = n5
	if n5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < n6 {
		goto cm
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = n7
	if n7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < n8 {
		goto cn
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = n9
	if n9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cn:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oa = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < oa {
		goto co
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = ob
	if ob != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if aj != 0 {
		goto fY
	}
	dE = fU
	dF = fP
	goto at
gg:
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nZ {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = nZ + 1
gi:
	n0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < n0 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = n0 + 1
gj:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fX
	fZ = 2
	f0 = b + 48
	n1 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n1 {
		dC = f0
		dD = fZ
		goto au
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = n2
	if n2 != 0 {
		dC = f0
		dD = fZ
		goto au
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
	dC = f0
	dD = fZ
	goto au
av:
	ou = 0
	Fn1343(m, ou)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ym = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1512(m, bB, yl, ym, yn)
	a = m.M
	cF = f9
	cG = d
	cH = e
	cI = h
	cJ = c
	cK = b
	aI = D
	aJ = ah
	aK = aj
	aL = i
	aM = E
	aN = ga
	aO = ou
	aP = F
	aQ = G
	aR = j
	aS = k
	goto p
cp:
	*(*int32)(unsafe.Add(a, uint32(f8))) = os + 1
	f9 = f8
	ga = ot
	goto av
gk:
	dH = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+88)) = dI
	if dH == dI {
		goto aw
	}
	op = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < op {
		goto aw
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = oq
	if oq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aw:
	or = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741824 <= or {
		f9 = l0
		ga = dI
		goto av
	}
	f8 = l0
	os = or
	ot = dI
	goto cp
cg:
	as = 0
	Fn1343(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	Fn1343(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	Fn1343(m, as)
	a = m.M
	Fn1343(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	yd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1343(m, yd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	ye = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1343(m, ye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	yf = m.G11
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = Fn1511(m, bB, yg)
	a = m.M
	if yh != 0 {
		goto gk
	}
	oo = 0
	f5 = oo
	f6 = 237
	f7 = oo
	goto ci
f1:
	ya = m.Env.PyObject_GetAttr(m, l0, og)
	a = m.M
	dG = ya
	goto f2
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[43])))
	co = m.Env.PyObject_VectorcallMethod(m, yc, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	Fn1343(m, aj)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oj = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oj {
		goto cq
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = ok
	if ok != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if co == 0 {
		f5 = 0
		f6 = oi
		f7 = aG
		goto ci
	}
	ol = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ol {
		goto cr
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = om
	if om != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	on = *(*int32)(unsafe.Add(a, uint32(aG)))
	if on < 1073741824 {
		f8 = aG
		os = on
		ot = aG
		goto cp
	}
	f9 = aG
	ga = aG
	goto av
}
func Fn2173(m *base.Module, l0 int32) int32 {
	a := m.M
	var oo, b, op, eV, oq, or, os, eW, eX, cY, du, eY, eZ, e0, e1, e2 int32
	var e3, dv, ot, ou, ov, ow, dw, e4, dx, e5, ox, e6, dy, oy, e7, oz int32
	var e8, e9, fa, fb, fc, fd, fe, dz, am, cf, ff, fg, dA, oA, oB, b0 int32
	var cZ, bx, oC, oD, fh, fi, oE, fj, fk, dB, cg, oF, oG, dC, c0, dD int32
	var dE, c1, c2, dF, c3, dG, dH, oH, oI, fl, fm, c4, oJ, c5, fn, fo int32
	var oK, fp, fq, oL, b1, fr, oM, fs, oN, ft, oO, fu, oP, fv, oQ, fw int32
	var fx, fy, dI, dJ, dK, oR, oS, oT, fz, oU, fA, oV, fB, oW, fC, ch int32
	var fD, fE, fF, fG, oX, oY, dL, oZ, o0, o1, fH, fI, fJ, o2, o3, o4 int32
	var o5, dM, o6, o7, o8, o9, dN, pa, pb, fK, pc, pd, pe, pf, pg, ph int32
	var b2, pi, pj, pk, fL, b3, dO, fM, pl, pm, pn, fN, fO, fP, fQ, po int32
	var pp, by, fR, pq, fS, b4, fT, fU, pr, ps, pt, fV, fW, fX, fY, fZ int32
	var pu, pv, bz, f0, pw, f1, b5, f2, px, py, pz, f3, f4, f5, f6, f7 int32
	var pA, pB, bA, f8, pC, f9, b6, ga, pD, pE, pF, gb, gc, gd, ge, pG int32
	var pH, bl, pI, gf, pJ, gg, pK, pL, bB, gh, gi, c6, pM, pN, pO, gj int32
	var gk, gl, gm, pP, pQ, bC, pR, gn, b7, gp, pS, pT, pU, gq, gr, gs int32
	var gt, pV, pW, N, gu, an, gv, gw, aH, c7, dP, gx, pX, pY, a2, gy int32
	var pZ, p0, gz, gA, p1, p2, bD, p3, gB, gC, p4, p5, p6, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, p7, p8, O, gL, ao, gM, gN, aI, gO, c8, dQ int32
	var gP, p9, qa, a3, gQ, qb, qc, gR, gS, qd, qe, bE, qf, gT, gU, qg int32
	var qh, qi, gV, gW, gX, gY, gZ, g0, g1, g2, qj, qk, B, g3, y, g4 int32
	var g5, g6, ac, ci, dR, g7, ql, qm, x, g8, qn, qo, g9, ha, c9, aA int32
	var bm, hb, hc, qp, qq, qr, cj, qs, qt, qu, qv, aJ, qw, qx, ck, qy int32
	var qz, qA, hd, qB, qC, he, hf, hg, hh, a4, hi, dS, hj, qD, qE, qF int32
	var cl, qG, qH, qI, qJ, aK, qK, qL, cm, qM, qN, qO, hk, qP, qQ, hl int32
	var hm, hn, ho, qR, qS, bn, qT, hp, hq, hr, hs, qU, qV, qW, ht, hu int32
	var hv, hw, hx, hy, hz, hA, qX, qY, P, hB, C, hC, hD, ak, cn, dT int32
	var hE, qZ, q0, Q, hF, q1, q2, hG, hH, dU, aL, hI, bo, hJ, hK, q3 int32
	var q4, q5, co, q6, q7, q8, q9, aM, ra, rb, cp, rc, rd, re, hL, rf int32
	var rg, hM, hN, hO, hP, rh, ri, bp, rj, hQ, hR, hS, hT, rk, rl, rm int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, rn, ro, R, h2, ap, h3, h4, aN int32
	var h5, da, dV, h6, rp, rq, a5, h7, rr, rs, h8, h9, rt, ru, bF, rv int32
	var ia, ib, rw, rx, ry, ic, id, ie, ig, ih, ii, ij, ik, rz, rA, D int32
	var il, im, aq, in, io, aO, db, dW, ip, rB, rC, a6, iq, ir, is, it int32
	var iu, iv, iw, rD, rE, ix, iy, rF, rG, bG, rH, iz, iA, rI, rJ, rK int32
	var iB, iC, iD, iE, iF, iG, iH, iI, aB, dX, iJ, rL, rM, rN, iK, rO int32
	var rP, rQ, cq, rR, rS, rT, rU, bq, rV, cr, cs, iL, rW, rX, rY, iM int32
	var iN, iO, rZ, r0, S, iP, dc, z, iQ, iR, ad, dY, iS, r1, r2, E int32
	var iT, r3, r4, iU, iV, iW, aC, ct, aD, iX, iY, r5, r6, r7, dZ, iZ int32
	var r8, r9, sa, cu, sb, sc, sd, se, aP, sf, sg, cv, sh, si, sj, i0 int32
	var sk, sl, i1, i2, i3, i4, sm, sn, br, so, i5, i6, i7, sp, sq, sr int32
	var i8, i9, ja, jb, jc, jd, je, jf, ss, st, F, jg, dd, ar, jh, ji int32
	var jj, aQ, jk, d0, jl, su, sv, a7, sw, sx, jm, jn, sy, sz, bH, sA int32
	var jo, sB, sC, sD, jp, jq, jr, js, jt, ju, jv, jw, sE, sF, G, jx int32
	var A, jy, jz, jA, ae, d1, jB, sG, sH, H, sI, sJ, jC, jD, aE, a8 int32
	var jE, jF, sK, sL, sM, cw, sN, sO, sP, sQ, aR, sR, sS, cx, sT, sU int32
	var sV, jG, sW, sX, jH, jI, jJ, sY, sZ, bs, s0, jK, jL, jM, jN, s1 int32
	var s2, s3, jO, jP, jQ, jR, jS, jT, jU, jV, s4, s5, T, jW, as, jX int32
	var jY, jZ, j0, aS, d2, j1, s6, s7, a9, j2, s8, s9, j3, j4, j5, ta int32
	var tb, bI, tc, j6, j7, td, te, tf, j8, j9, ka, kb, kc, kd, ke, kf int32
	var tg, th, U, kg, at, kh, ki, cy, kj, aT, kk, d3, kl, ti, tj, ba int32
	var km, tk, tl, kn, ko, tm, tn, bJ, kp, to, kq, kr, tp, tq, tr, ks int32
	var kt, ku, kv, kw, kx, ky, kz, ts, tt, V, kA, de, au, kB, kC, kD int32
	var aU, kE, d4, kF, tu, tv, bb, kG, tw, tx, kH, kI, ty, tz, bK, tA int32
	var kJ, kK, tB, tC, tD, kL, kM, kN, kO, kP, kQ, kR, kS, tE, tF, W int32
	var kT, I, kU, kV, kW, kX, al, d5, kY, tG, tH, X, kZ, tI, tJ, k0 int32
	var k1, k2, d6, aV, bt, k3, tK, tL, tM, cz, tN, tO, tP, tQ, aW, tR int32
	var tS, cA, tT, tU, tV, k4, tW, tX, k5, k6, k7, k8, tY, tZ, bu, t0 int32
	var k9, la, lb, lc, t1, t2, t3, ld, le, lf, lg, lh, li, lj, lk, t4 int32
	var t5, Y, ll, aF, lm, ln, lo, d7, bv, d8, lp, t6, t7, bL, lq, t8 int32
	var t9, lr, ls, lt, ua, ub, bM, lu, uc, lv, lw, ud, ue, uf, d9, ea int32
	var eb, lx, ly, lz, lA, lB, lC, lD, lE, ug, uh, b8, lF, lG, J, lH int32
	var lI, lJ, av, lK, lL, cB, lM, aX, ec, lN, ui, uj, bc, lO, uk, ul int32
	var lP, lQ, um, un, bN, uo, lR, lS, up, uq, ur, lT, lU, lV, lW, lX int32
	var lY, lZ, l1, us, ut, K, l2, df, aw, l3, l4, l5, ed, aY, ee, l6 int32
	var uu, uv, bd, l7, uw, ux, l8, l9, uy, uz, bO, uA, ma, mb, uB, uC int32
	var uD, mc, md, me, mf, mg, mh, mi, mj, uE, uF, L, mk, ax, ml, mm int32
	var aZ, mn, ef, mo, uG, uH, be, mp, uI, uJ, mq, mr, ms, uK, uL, bP int32
	var uM, mt, mu, uN, uO, uP, mv, mw, mx, my, mz, mA, mB, mC, uQ, uR int32
	var b9, Z, mD, mE, mF, ay, mG, mH, cC, eg, a0, eh, mI, uS, uT, bf int32
	var mJ, uU, uV, mK, mL, uW, uX, bQ, uY, mM, mN, uZ, u0, u1, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, u2, u3, aa, mW, dg, az, mX, mY, ei, a1 int32
	var ej, mZ, u4, u5, bg, m0, m1, u6, u7, m2, m3, u8, u9, bR, va, m4 int32
	var m5, vb, vc, vd, m6, m7, m8, m9, na, nb, nc, nd, ve, vf, ab, ne int32
	var aG, nf, ng, nh, ek, bw, el, ni, vg, vh, bS, nj, vi, vj, nk, nl int32
	var nm, vk, vl, bT, nn, vm, no, np, vn, vo, vp, em, en, eo, nq, nr int32
	var ns, nt, nu, nv, nw, nx, ca, ny, nz, vq, vr, vs, nA, nB, ep, eq int32
	var er, es, et, nC, nD, nE, nF, nG, bh, bi, bj, bk, nH, nI, eu, ev int32
	var ew, dh, ex, cD, cE, cF, cG, nJ, nK, ey, nL, nM, ez, nN, nO, eA int32
	var nP, nQ, nR, nS, eB, eC, eD, eE, eF, nT, di, dj, dk, dl, dm, nU int32
	var dn, do, eG, eH, eI, eJ, nV, eK, nW, dp, dq, dr, ds, cb, cc, cd int32
	var ce, nX, eL, nY, eM, eN, eO, af, ag, ah, ai, aj, nZ, e, f, g int32
	var h, i, j, k, n0, n1, l, n, o, p, q, r, n2, n3, cH, cI int32
	var cJ, cK, cL, s, t, u, v, w, n4, n5, cM, cN, cO, cP, bU, bV int32
	var bW, bX, n6, n7, cQ, cR, cS, cT, cU, cV, n8, n9, cW, cX, bY, bZ int32
	var oa, ob, oc, eP, eQ, od, oe, vt, vu, vv, eR, eS, of, og, oh, oi int32
	var c, d, vw, oj, vx, vy, eT, ok, dt, vz, ol, om, vA, vB, vC, vD int32
	var vE, vF, on, eU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ox, p3, qf, qw, qx, qK, qL, qT, ra, rb, rj, rv, rH, rV, sf, sg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = so, sA, sR, sS, s0, tc, to, tA, tR, tS, t0, uc, uo, uA, uM, uY
	_, _ = va, vm
	oo = m.G0
	b = oo - 256
	m.G0 = b
	op = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[44])))
	if eV == 0 {
		goto cA
	}
	if eV != l0 {
		goto cB
	}
	eU = 0
G:
	m.G0 = b + 256
	return eU
cA:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eW {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eW + 1
cC:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[44]))) = l0
	cY = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[45]))) = cY
	du = 0
	if cY != 0 {
		goto cD
	}
	c = du
	d = 1
a:
	vw = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[44])))
	if oj == 0 {
		goto cE
	}
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[45])))
	if c^1|base.B2i32(vy == 0) != 0 {
		dt = oj
		goto cF
	}
	eT = m.G1
	Fn2190(m, eT+24647, d, eT+1291)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[44])))
	if ok == 0 {
		goto g
	}
	dt = ok
cF:
	vz = m.G1
	*(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[44]))) = 0
	ol = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ol {
		goto g
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = om
	if om != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
g:
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[44])))
	if vF != 0 {
		goto cG
	}
	on = -1
cH:
	eU = on
	goto G
cB:
	oq = m.G1
	or = m.G6
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	m.Env.PyErr_SetString(m, os, oq+120429)
	a = m.M
	eU = -1
	goto G
cD:
	eY = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eY {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eY + 1
cI:
	eZ = m.G1
	e0 = m.Env.PyImport_AddModuleRef(m, eZ+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[46]))) = e0
	if e0 == 0 {
		c = du
		d = 1
		goto a
	}
	e1 = m.G1
	e2 = m.Env.PyImport_AddModuleRef(m, e1+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[47]))) = e2
	if e2 == 0 {
		c = du
		d = 1
		goto a
	}
	e3 = 0
	dv = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[44])))
	ou = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[46])))
	ov = m.Env.PyObject_SetAttrString(m, ot, dv+106005, ou)
	a = m.M
	if !(e3 <= ov) {
		c = e3
		d = 1
		goto a
	}
	ow = m.G7
	dw = *(*int32)(unsafe.Add(a, uint32(ow)))
	if dw&-65536 == 51314688 {
		goto cJ
	}
	e4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dw) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dw)>>(uint(e4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dx + 24652
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dx + 61814
	e5 = b + 48
	ox = m.Env.PyOS_snprintf(m, e5, int32(200), dx+92658, b+e4)
	a = m.M
	e6 = 1
	dy = 0
	oy = m.Env.PyErr_WarnEx(m, dy, e5, e6)
	a = m.M
	if oy < dy {
		c = dy
		d = e6
		goto a
	}
cJ:
	e7 = 0
	oz = m.G1
	e8 = m.Env.PyTuple_New(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[48]))) = e8
	if e8 == 0 {
		c = e7
		d = 1
		goto a
	}
	e9 = 0
	fa = m.G1
	fb = m.Env.PyBytes_FromStringAndSize(m, fa+125401, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[49]))) = fb
	if fb == 0 {
		c = e9
		d = 1
		goto a
	}
	fc = 0
	fd = m.G1
	fe = m.Env.PyUnicode_FromStringAndSize(m, fd+125401, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[50]))) = fe
	if fe == 0 {
		c = fc
		d = 1
		goto a
	}
	dz = 0
	am = m.Env.PyBytes_FromStringAndSize(m, dz, int32(4384))
	a = m.M
	if am == dz {
		c = dz
		d = 1
		goto a
	}
	cf = am + 16
	ff = 0
	fg = ff
	dA = ff
cK:
	oA = m.G1
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(oA+288912+dA))))
	b0 = fg
	cZ = oB | 65280
	bx = dA + 1
cL:
	if cZ&1 == 0 {
		goto cM
	}
	oC = m.G1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(oC+288912+bx))))
	*(*uint8)(unsafe.Add(a, uint32(cf+b0))) = uint8(oD)
	fh = 1
	c1 = b0 + fh
	c2 = bx + fh
cN:
	if 4384 <= uint32(c1) {
		goto cO
	}
	if cZ&512 == 0 {
		fg = c1
		dA = c2
		goto cK
	}
	b0 = c1
	cZ = int32(uint32(cZ) >> 1)
	bx = c2
	goto cL
cO:
	if c2 != 2283 {
		goto cP
	}
	dF = 0
	c3 = dF
	dG = dF
	dH = dF
cQ:
	oH = m.G1
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(oH+288432+c3))))
	fl = oI & 511
	fm = 0
	c4 = m.Env.PyUnicode_DecodeUTF8(m, cf+dG, fl, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	if c4 == fm {
		c5 = c4
		goto H
	}
	if uint32(dH) < 37 {
		c5 = c4
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c5 = oJ
H:
	if c5 != 0 {
		goto cR
	}
	fn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fn {
		goto I
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fo
	if fo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	c = 0
	d = 1
	goto a
cM:
	fi = bx + 2
	oE = m.G1
	fj = oE + 288912 + bx
	fk = int32(*(*int8)(unsafe.Add(a, uint32(fj))))
	dB = fk & 255
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(fj+1))))
	if fk <= -1 {
		goto cS
	}
	dC = fi
	c0 = cg
	dD = dB
J:
	dE = c0 + 3
	if dE == 0 {
		goto cT
	}
	base.MemoryCopy(m, cf+b0, cf+(b0-(dD+c0))+-3, dE)
cT:
	c1 = dE + b0
	c2 = dC
	goto cN
cS:
	if !(base.I32_extend8_s(cg) < 0) {
		dC = fi
		c0 = cg & 31
		dD = cg<<2&384 + dB
		goto J
	}
	oF = m.G1
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(oF+288912+bx+2))))
	dC = bx + 3
	c0 = oG
	dD = cg<<7&16256 + dB
	goto J
K:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	c = oh
	d = oi
	goto a
cP:
	vt = m.G1
	vu = m.G6
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	m.Env.PyErr_SetString(m, vv, vt+90949)
	a = m.M
	eR = 0
	eS = 1
	of = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < of {
		c = eR
		d = eS
		goto a
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = og
	if og != 0 {
		c = eR
		d = eS
		goto a
	}
	oh = eR
	oi = eS
	goto K
cU:
	oL = m.G1
	b1 = cf + fp
	fr = m.Env.PyBytes_FromStringAndSize(m, b1, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[51]))) = fr
	if fr == 0 {
		goto i
	}
	oM = m.G1
	fs = m.Env.PyBytes_FromStringAndSize(m, b1+8, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[52]))) = fs
	if fs == 0 {
		goto i
	}
	oN = m.G1
	ft = m.Env.PyBytes_FromStringAndSize(m, b1+72, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[53]))) = ft
	if ft == 0 {
		goto i
	}
	oO = m.G1
	fu = m.Env.PyBytes_FromStringAndSize(m, b1+89, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[54]))) = fu
	if fu == 0 {
		goto i
	}
	oP = m.G1
	fv = m.Env.PyBytes_FromStringAndSize(m, b1+110, int32(84))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[55]))) = fv
	if fv == 0 {
		goto i
	}
	oQ = m.G1
	fw = m.Env.PyBytes_FromStringAndSize(m, b1+194, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[56]))) = fw
	if fw == 0 {
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	dI = 124
cV:
	dJ = 0
	dK = 1
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR+933140+dI)))
	oT = m.Env.PyObject_Hash(m, oS)
	a = m.M
	if oT == -1 {
		c = dJ
		d = dK
		goto a
	}
	fz = dI + 4
	if fz != 624 {
		dI = fz
		goto cV
	}
	oU = m.G1
	fA = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[57]))) = fA
	if fA == 0 {
		c = dJ
		d = dK
		goto a
	}
	oV = m.G1
	fB = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[58]))) = fB
	if fB == 0 {
		c = dJ
		d = dK
		goto a
	}
	oW = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oW
	fC = 1
	ch = m.Env.PyTuple_Pack(m, fC, b)
	a = m.M
	if ch == 0 {
		goto cW
	}
	fD = m.G1
	fE = Fn2174(m, 0, fD+686208, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[59]))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fF {
		dL = fE
		goto cX
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fG
	if fG != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cY:
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[59])))
	dL = oY
cX:
	if dL != 0 {
		fH = dL
		goto M
	}
cW:
	oZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if oZ == 0 {
		goto cZ
	}
	c = 1
	d = fC
	goto a
cR:
	oK = m.G1
	*(*int32)(unsafe.Add(a, uint32(oK+933140+c3+124))) = c5
	fp = dG + fl
	fq = dH + 1
	if fq != 119 {
		c3 = c3 + 4
		dG = fp
		dH = fq
		goto cQ
	}
	goto cU
i:
	eP = 0
	eQ = 1
	od = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < od {
		c = eP
		d = eQ
		goto a
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oe
	if oe == 0 {
		oh = eP
		oi = eQ
		goto K
	}
	c = eP
	d = eQ
	goto a
M:
	fI = m.G1
	fJ = Fn2174(m, fH, fI+686296, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[60]))) = fJ
	if fJ != 0 {
		goto c0
	}
	o2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o2 != 0 {
		goto f
	}
c0:
	o3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o3 != 0 {
		goto f
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[61])))
	if o5 == 0 {
		goto c1
	}
	dM = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[44])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[62])))
	o8 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[63])))
	o9 = m.Env.PyObject_SetAttr(m, o6, o7, o8)
	a = m.M
	if o9 < 0 {
		goto f
	}
c1:
	dN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dN == 0 {
		goto f
	}
	pa = m.G1
	pb = m.Env.PyDict_GetItemString(m, dN, pa+24652)
	a = m.M
	if pb != 0 {
		goto c2
	}
	fK = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[44])))
	pd = m.Env.PyDict_SetItemString(m, dN, fK+24652, pc)
	a = m.M
	if pd < 0 {
		goto f
	}
c2:
	pe = Fn2175(m)
	a = m.M
	if pe < 0 {
		goto f
	}
	pf = Fn2176(m)
	a = m.M
	if pf < 0 {
		goto f
	}
	pg = Fn2177(m)
	a = m.M
	if pg < 0 {
		goto f
	}
	ph = Fn2178(m)
	a = m.M
	if ph < 0 {
		goto f
	}
	b2 = 1
	pi = Fn2179(m)
	a = m.M
	if 0 <= pi {
		goto c3
	}
	c = b2
	d = 1
	goto a
cZ:
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[59])))
	fH = o1
	goto M
f:
	oc = 1
	c = oc
	d = oc
	goto a
c3:
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[64])))
	fL = 0
	b3 = Fn2180(m, pk, fL, fL)
	a = m.M
	if b3 == 0 {
		c = b2
		d = 3
		goto a
	}
	dO = 0
	fM = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[45])))
	pm = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[64])))
	pn = m.Env.PyDict_SetItem(m, pl, pm, b3)
	a = m.M
	if dO <= pn {
		goto c4
	}
	fN = 0
	af = b3
	ag = 3
	ah = fN
	ai = dO
	aj = fN
e:
	nZ = 0
	e = af
	f = ag
	g = ah
	h = nZ
	i = ai
	j = aj
	k = nZ
b:
	n0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n0 {
		goto N
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n1
	if n1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if i == 0 {
		cH = f
		cI = g
		cJ = h
		cK = j
		cL = k
		goto r
	}
	l = f
	n = g
	o = h
	p = i
	q = j
	r = k
c:
	n2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < n2 {
		cH = l
		cI = n
		cJ = o
		cK = q
		cL = r
		goto r
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = n3
	if n3 != 0 {
		cH = l
		cI = n
		cJ = o
		cK = q
		cL = r
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cH = l
	cI = n
	cJ = o
	cK = q
	cL = r
r:
	if cI == 0 {
		cM = cH
		cN = cJ
		cO = cK
		cP = cL
		goto s
	}
	s = cH
	t = cI
	u = cJ
	v = cK
	w = cL
d:
	n4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < n4 {
		cM = s
		cN = u
		cO = v
		cP = w
		goto s
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = n5
	if n5 != 0 {
		cM = s
		cN = u
		cO = v
		cP = w
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cM = s
	cN = u
	cO = v
	cP = w
s:
	if cO == 0 {
		cQ = cM
		cR = cN
		cS = cP
		goto t
	}
	bU = cM
	bV = cN
	bW = cO
	bX = cP
l:
	n6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < n6 {
		cQ = bU
		cR = bV
		cS = bX
		goto t
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = n7
	if n7 != 0 {
		cQ = bU
		cR = bV
		cS = bX
		goto t
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	cQ = bU
	cR = bV
	cS = bX
t:
	if cS == 0 {
		cW = cQ
		cX = cR
		goto u
	}
	cT = cQ
	cU = cR
	cV = cS
O:
	n8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < n8 {
		cW = cT
		cX = cU
		goto u
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = n9
	if n9 != 0 {
		cW = cT
		cX = cU
		goto u
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	cW = cT
	cX = cU
u:
	if cX == 0 {
		c = b2
		d = cW
		goto a
	}
	bY = cW
	bZ = cX
m:
	oa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oa {
		c = b2
		d = bY
		goto a
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ob
	if ob != 0 {
		c = b2
		d = bY
		goto a
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	c = b2
	d = bY
	goto a
c4:
	fO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fO {
		goto P
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fP
	if fP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
P:
	fQ = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[66])))
	by = Fn2180(m, pp, b+48, 1)
	a = m.M
	if by == 0 {
		c = 1
		d = 4
		goto a
	}
	fR = 4
	pq = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[65])))
	b4 = Fn2181(m, by, fS)
	a = m.M
	if b4 == 0 {
		fT = 0
		af = by
		ag = fR
		ah = fT
		ai = dO
		aj = fT
		goto e
	}
	fU = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[45])))
	pt = m.Env.PyDict_SetItem(m, ps, fS, b4)
	a = m.M
	if !(fU <= pt) {
		af = by
		ag = fR
		ah = fU
		ai = b4
		aj = 0
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fV {
		goto Q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fW
	if fW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
Q:
	fX = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fX {
		goto R
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fY
	if fY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
R:
	fZ = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[68])))
	bz = Fn2180(m, pv, b+48, 1)
	a = m.M
	if bz == 0 {
		c = 1
		d = 5
		goto a
	}
	f0 = 5
	pw = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[67])))
	b5 = Fn2181(m, bz, f1)
	a = m.M
	if b5 == 0 {
		eM = bz
		eN = f0
		goto v
	}
	f2 = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[45])))
	pz = m.Env.PyDict_SetItem(m, py, f1, b5)
	a = m.M
	if pz < f2 {
		cb = bz
		cc = f0
		cd = f2
		ce = b5
		goto j
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f3 {
		goto S
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f4
	if f4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
S:
	f5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f5 {
		goto T
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f6
	if f6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
T:
	f7 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[70])))
	bA = Fn2180(m, pB, b+48, 1)
	a = m.M
	if bA != 0 {
		goto c5
	}
	c = 1
	d = 6
	goto a
v:
	eO = 0
	af = eM
	ag = eN
	ah = eO
	ai = eO
	aj = eO
	goto e
U:
	nY = 0
	af = eL
	ag = nX
	ah = nY
	ai = eL
	aj = nY
	goto e
j:
	af = cb
	ag = cc
	ah = cd
	ai = ce
	aj = 0
	goto e
c5:
	f8 = 6
	pC = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[69])))
	b6 = Fn2181(m, bA, f9)
	a = m.M
	if b6 == 0 {
		eM = bA
		eN = f8
		goto v
	}
	ga = 0
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[45])))
	pF = m.Env.PyDict_SetItem(m, pE, f9, b6)
	a = m.M
	if pF < ga {
		cb = bA
		cc = f8
		cd = ga
		ce = b6
		goto j
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gb {
		goto V
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gc
	if gc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
V:
	gd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gd {
		goto W
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ge
	if ge != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
W:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[64])))
	bl = Fn2182(m, pH)
	a = m.M
	if bl == 0 {
		c = 1
		d = 8
		goto a
	}
	pI = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[71])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(pJ)+72))
	if gg == 0 {
		goto c6
	}
	pK = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, bl, gf)
	a = m.M
	bB = pK
c7:
	if bB != 0 {
		goto c8
	}
	eM = bl
	eN = 8
	goto v
c6:
	pL = m.Env.PyObject_GetAttr(m, bl, gf)
	a = m.M
	bB = pL
	goto c7
c8:
	gh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gh {
		goto X
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gi
	if gi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
X:
	c6 = 0
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[72])))
	pO = m.Env.PyObject_RichCompare(m, bB, pN, c6)
	a = m.M
	gj = Fn2183(m, pO)
	a = m.M
	if c6 <= gj {
		goto c9
	}
	bh = 8
	bi = c6
	bj = bB
	bk = 0
h:
	nH = 0
	l = bh
	n = bi
	o = nH
	p = bj
	q = bk
	r = nH
	goto c
n:
	af = dp
	ag = dq
	ah = dr
	ai = 0
	aj = ds
	goto e
Y:
	nW = 0
	af = eK
	ag = nV
	ah = eK
	ai = nW
	aj = nW
	goto e
w:
	af = eG
	ag = eH
	ah = 0
	ai = eI
	aj = eJ
	goto e
Z:
	e = ac
	f = 32
	g = x
	h = hb
	i = y
	j = aA
	k = bm
	goto b
o:
	e = ac
	f = 44
	g = x
	h = dn
	i = y
	j = aA
	k = do
	goto b
aa:
	e = ak
	f = 67
	g = C
	h = hJ
	i = aL
	j = bo
	k = Q
	goto b
p:
	nU = 0
	e = di
	f = dj
	g = dk
	h = nU
	i = dl
	j = nU
	k = dm
	goto b
x:
	nT = 0
	e = eB
	f = eC
	g = eD
	h = eE
	i = eF
	j = nT
	k = nT
	goto b
ab:
	eB = nP
	eC = nQ
	eD = nR
	eE = nS
	eF = 0
	goto x
ac:
	eA = 0
	e = ez
	f = nN
	g = eA
	h = ez
	i = nO
	j = eA
	k = eA
	goto b
ad:
	nM = 0
	e = aC
	f = nL
	g = z
	h = ad
	i = nM
	j = nM
	k = E
	goto b
ae:
	bU = nK
	bV = ey
	bW = ey
	bX = 0
	goto l
k:
	nJ = 0
	l = cD
	n = cE
	o = cF
	p = cG
	q = nJ
	r = nJ
	goto c
y:
	s = ew
	t = dh
	u = dh
	v = 0
	w = ex
	goto d
af:
	ev = 0
	l = nI
	n = ev
	o = eu
	p = eu
	q = ev
	r = ev
	goto c
ag:
	l = 153
	n = I
	o = al
	p = X
	q = aV
	r = bt
	goto c
c9:
	gk = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gk {
		goto ah
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gl
	if gl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ah:
	if gj == 0 {
		goto q
	}
	gm = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[74])))
	bC = Fn2180(m, pQ, b+48, 1)
	a = m.M
	if bC != 0 {
		goto da
	}
	c = 1
	d = 9
	goto a
q:
	pV = m.G11
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pW
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N != 0 {
		goto db
	}
	c = 1
	d = 12
	goto a
da:
	pR = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[73])))
	b7 = Fn2181(m, bC, gn)
	a = m.M
	if b7 == 0 {
		bh = 9
		bi = c6
		bj = bC
		bk = 0
		goto h
	}
	gp = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[45])))
	pU = m.Env.PyDict_SetItem(m, pT, gn, b7)
	a = m.M
	if !(gp <= pU) {
		af = b7
		ag = 9
		ah = gp
		ai = bC
		aj = 0
		goto e
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gq {
		goto ai
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gr
	if gr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ai:
	gs = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gs {
		goto q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gt
	if gt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto q
db:
	gu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gu {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gu + 1
dc:
	an = Fn2184(m, N)
	a = m.M
	if an == 0 {
		nX = 12
		eL = N
		goto U
	}
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gv {
		goto aj
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gw
	if gw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	aH = Fn2185(m, an)
	a = m.M
	if aH == 0 {
		bh = 12
		bi = an
		bj = N
		bk = 0
		goto h
	}
	c7 = 12
	dP = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[75])))
	pX = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[76])))
	pY = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[77])))
	a2 = Fn2186(m, aH, an, gx, gx, pX, pY)
	a = m.M
	if a2 == 0 {
		cb = aH
		cc = c7
		cd = an
		ce = N
		goto j
	}
	if an == N {
		goto dd
	}
	gy = 0
	pZ = m.G1
	p0 = m.Env.PyDict_SetItemString(m, a2, pZ+106098, N)
	a = m.M
	if !(gy <= p0) {
		e = aH
		f = c7
		g = an
		h = 0
		i = N
		j = a2
		k = gy
		goto b
	}
dd:
	gz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gz {
		goto ak
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gA
	if gA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[75])))
	bD = Fn2187(m, aH, p2, an, a2)
	a = m.M
	if bD == 0 {
		dp = aH
		dq = c7
		dr = an
		ds = a2
		goto n
	}
	p3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	gB = 0
	gC = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[45])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[75])))
	p6 = m.Env.PyDict_SetItem(m, p4, p5, bD)
	a = m.M
	if !(gB <= p6) {
		e = aH
		f = c7
		g = an
		h = 0
		i = bD
		j = a2
		k = gB
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gD {
		goto al
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gE
	if gE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
al:
	gF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gF {
		goto am
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gG
	if gG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
am:
	gH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gH {
		goto an
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gI
	if gI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
an:
	gJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gJ {
		goto ao
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gK
	if gK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	p7 = m.G11
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p8
	O = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if O == 0 {
		c = 1
		d = 19
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gL {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gL + 1
de:
	ao = Fn2184(m, O)
	a = m.M
	if ao == 0 {
		nV = 19
		eK = O
		goto Y
	}
	gM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	aI = Fn2185(m, ao)
	a = m.M
	if aI == 0 {
		gO = 0
		s = 19
		t = O
		u = gO
		v = ao
		w = gO
		goto d
	}
	c8 = 19
	dQ = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[78])))
	p9 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[76])))
	qa = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[79])))
	a3 = Fn2186(m, aI, ao, gP, gP, p9, qa)
	a = m.M
	if a3 == 0 {
		dp = aI
		dq = c8
		dr = O
		ds = ao
		goto n
	}
	if ao == O {
		goto df
	}
	gQ = 0
	qb = m.G1
	qc = m.Env.PyDict_SetItemString(m, a3, qb+106098, O)
	a = m.M
	if !(gQ <= qc) {
		e = aI
		f = c8
		g = O
		h = 0
		i = a3
		j = ao
		k = gQ
		goto b
	}
df:
	gR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gR {
		goto aq
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gS
	if gS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[78])))
	bE = Fn2187(m, aI, qe, ao, a3)
	a = m.M
	if bE == 0 {
		eG = aI
		eH = c8
		eI = a3
		eJ = ao
		goto w
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	gT = 0
	gU = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[45])))
	qh = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[78])))
	qi = m.Env.PyDict_SetItem(m, qg, qh, bE)
	a = m.M
	if !(gT <= qi) {
		e = aI
		f = c8
		g = bE
		h = 0
		i = a3
		j = ao
		k = gT
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gV {
		goto ar
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gW
	if gW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ar:
	gX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gX {
		goto as
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gY
	if gY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
as:
	gZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gZ {
		goto at
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g0
	if g0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
at:
	g1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g1 {
		goto au
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g2
	if g2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	qj = m.G11
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qk
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		c = 1
		d = 26
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g3 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = g3 + 1
dg:
	y = Fn2184(m, B)
	a = m.M
	if y == 0 {
		g4 = 0
		af = B
		ag = 26
		ah = g4
		ai = g4
		aj = B
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g5 {
		goto av
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g6
	if g6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	ac = Fn2185(m, y)
	a = m.M
	if ac == 0 {
		bh = 26
		bi = 0
		bj = y
		bk = B
		goto h
	}
	ci = 26
	dR = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[80])))
	ql = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[76])))
	qm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[81])))
	x = Fn2186(m, ac, y, g7, g7, ql, qm)
	a = m.M
	if x == 0 {
		eG = ac
		eH = ci
		eI = y
		eJ = B
		goto w
	}
	if y == B {
		goto dh
	}
	g8 = 0
	qn = m.G1
	qo = m.Env.PyDict_SetItemString(m, x, qn+106098, B)
	a = m.M
	if !(g8 <= qo) {
		e = ac
		f = ci
		g = x
		h = 0
		i = y
		j = B
		k = g8
		goto b
	}
dh:
	g9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g9 {
		goto aw
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ha
	if ha != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aw:
	c9 = 0
	aA = m.Env.PyList_New(m, c9)
	a = m.M
	if aA == c9 {
		di = ac
		dj = ci
		dk = x
		dl = y
		dm = c9
		goto p
	}
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		e = ac
		f = 32
		g = x
		h = 0
		i = y
		j = aA
		k = c9
		goto b
	}
	hb = 0
	hc = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[82])))
	qq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[69])))
	qr = m.Env.PyDict_SetItem(m, bm, qp, qq)
	a = m.M
	if qr < hb {
		goto Z
	}
	cj = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[83])))
	qt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[76])))
	qu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[45])))
	qv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[84])))
	aJ = Fn2188(m, cj+686096, qs, qt, qu, qv)
	a = m.M
	if aJ == 0 {
		goto Z
	}
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	qx = m.Env.PyList_Append(m, aA, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = bm
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
	if ck == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
z:
	qy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qz = m.G9
	qA = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[85])))
	if qy != qz {
		goto di
	}
	qB = m.Env.PyDict_SetItem(m, x, hd, aJ)
	a = m.M
	he = qB
dj:
	hf = 0
	if hf <= he {
		goto dk
	}
	e = ac
	f = 32
	g = x
	h = aJ
	i = y
	j = aA
	k = hf
	goto b
di:
	qC = m.Env.PyObject_SetItem(m, x, hd, aJ)
	a = m.M
	he = qC
	goto dj
dk:
	hg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hg {
		goto ax
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hh
	if hh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ax:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		hi = 0
		dn = hi
		do = hi
		goto o
	}
	dS = 0
	hj = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[86])))
	qE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[87])))
	qF = m.Env.PyDict_SetItem(m, a4, qD, qE)
	a = m.M
	if qF < dS {
		dn = a4
		do = dS
		goto o
	}
	cl = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[88])))
	qH = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[76])))
	qI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[45])))
	qJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[89])))
	aK = Fn2188(m, cl+686112, qG, qH, qI, qJ)
	a = m.M
	if aK == 0 {
		dn = a4
		do = dS
		goto o
	}
	qK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	qL = m.Env.PyList_Append(m, aA, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = a4
	cm = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cm {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cm + 1
	if cm == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	qM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qN = m.G9
	qO = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[90])))
	if qM != qN {
		goto dl
	}
	qP = m.Env.PyDict_SetItem(m, x, hk, aK)
	a = m.M
	hl = qP
dm:
	hm = 0
	if hm <= hl {
		goto dn
	}
	dn = hm
	do = aK
	goto o
dl:
	qQ = m.Env.PyObject_SetItem(m, x, hk, aK)
	a = m.M
	hl = qQ
	goto dm
dn:
	hn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hn {
		goto ay
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ho
	if ho != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[80])))
	bn = Fn2187(m, ac, qS, y, x)
	a = m.M
	if bn == 0 {
		af = ac
		ag = ci
		ah = x
		ai = y
		aj = aA
		goto e
	}
	qT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	Fn2189(m, aA, bn)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hp {
		goto az
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hq
	if hq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	hr = 0
	hs = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[45])))
	qV = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[80])))
	qW = m.Env.PyDict_SetItem(m, qU, qV, bn)
	a = m.M
	if !(hr <= qW) {
		e = ac
		f = ci
		g = x
		h = 0
		i = y
		j = hr
		k = bn
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ht {
		goto aA
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hu
	if hu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aA:
	hv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hv {
		goto aB
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hw
	if hw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	hx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hx {
		goto aC
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hy
	if hy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	hz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hz {
		goto aD
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hA
	if hA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	qX = m.G11
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qY
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == 0 {
		c = 1
		d = 61
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = hB + 1
do:
	C = Fn2184(m, P)
	a = m.M
	if C == 0 {
		nX = 61
		eL = P
		goto U
	}
	hC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hC {
		goto aE
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hD
	if hD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	ak = Fn2185(m, C)
	a = m.M
	if ak == 0 {
		bh = 61
		bi = C
		bj = P
		bk = 0
		goto h
	}
	cn = 61
	dT = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[91])))
	qZ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[76])))
	q0 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[92])))
	Q = Fn2186(m, ak, C, hE, hE, qZ, q0)
	a = m.M
	if Q == 0 {
		cb = ak
		cc = cn
		cd = C
		ce = P
		goto j
	}
	if C == P {
		goto dp
	}
	hF = 0
	q1 = m.G1
	q2 = m.Env.PyDict_SetItemString(m, Q, q1+106098, P)
	a = m.M
	if !(hF <= q2) {
		e = ak
		f = cn
		g = C
		h = 0
		i = P
		j = hF
		k = Q
		goto b
	}
dp:
	hG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hG {
		goto aF
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hH
	if hH != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aF:
	dU = 0
	aL = m.Env.PyList_New(m, dU)
	a = m.M
	if aL == 0 {
		hI = 0
		e = ak
		f = cn
		g = C
		h = hI
		i = hI
		j = dU
		k = Q
		goto b
	}
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		e = ak
		f = 67
		g = C
		h = 0
		i = aL
		j = dU
		k = Q
		goto b
	}
	hJ = 0
	hK = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[93])))
	q4 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[87])))
	q5 = m.Env.PyDict_SetItem(m, bo, q3, q4)
	a = m.M
	if q5 < hJ {
		goto aa
	}
	co = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[94])))
	q7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[76])))
	q8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[45])))
	q9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[95])))
	aM = Fn2188(m, co+686128, q6, q7, q8, q9)
	a = m.M
	if aM == 0 {
		goto aa
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	rb = m.Env.PyList_Append(m, aL, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = bo
	cp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cp {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cp + 1
	if cp == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
B:
	rc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rd = m.G9
	re = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[85])))
	if rc != rd {
		goto dq
	}
	rf = m.Env.PyDict_SetItem(m, Q, hL, aM)
	a = m.M
	hM = rf
dr:
	hN = 0
	if hN <= hM {
		goto ds
	}
	e = ak
	f = 67
	g = C
	h = aM
	i = aL
	j = hN
	k = Q
	goto b
dq:
	rg = m.Env.PyObject_SetItem(m, Q, hL, aM)
	a = m.M
	hM = rg
	goto dr
ds:
	hO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hO {
		goto aG
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hP
	if hP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[91])))
	bp = Fn2187(m, ak, ri, C, Q)
	a = m.M
	if bp == 0 {
		di = ak
		dj = cn
		dk = C
		dl = aL
		dm = Q
		goto p
	}
	rj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	Fn2189(m, aL, bp)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hQ {
		goto aH
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hR
	if hR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aH:
	hS = 0
	hT = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[45])))
	rl = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[91])))
	rm = m.Env.PyDict_SetItem(m, rk, rl, bp)
	a = m.M
	if !(hS <= rm) {
		e = ak
		f = cn
		g = C
		h = bp
		i = hS
		j = 0
		k = Q
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hU {
		goto aI
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hV
	if hV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aI:
	hW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hW {
		goto aJ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hX
	if hX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	hY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hY {
		goto aK
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hZ
	if hZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	h0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h0 {
		goto aL
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h1
	if h1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aL:
	rn = m.G11
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ro
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		c = 1
		d = 71
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h2 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h2 + 1
dt:
	ap = Fn2184(m, R)
	a = m.M
	if ap == 0 {
		nV = 71
		eK = R
		goto Y
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h3 {
		goto aM
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h4
	if h4 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	aN = Fn2185(m, ap)
	a = m.M
	if aN == 0 {
		h5 = 0
		s = 71
		t = R
		u = h5
		v = h5
		w = ap
		goto d
	}
	da = 71
	dV = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[96])))
	rp = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[76])))
	rq = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[97])))
	a5 = Fn2186(m, aN, ap, h6, h6, rp, rq)
	a = m.M
	if a5 == 0 {
		di = aN
		dj = da
		dk = R
		dl = 0
		dm = ap
		goto p
	}
	if ap == R {
		goto du
	}
	h7 = 0
	rr = m.G1
	rs = m.Env.PyDict_SetItemString(m, a5, rr+106098, R)
	a = m.M
	if !(h7 <= rs) {
		e = aN
		f = da
		g = R
		h = a5
		i = h7
		j = 0
		k = ap
		goto b
	}
du:
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h8 {
		goto aN
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h9
	if h9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[96])))
	bF = Fn2187(m, aN, ru, ap, a5)
	a = m.M
	if bF != 0 {
		goto dv
	}
	iq = aN
	ir = da
	is = a5
	it = 0
	iu = ap
dw:
	iv = 0
	e = iq
	f = ir
	g = iv
	h = is
	i = it
	j = iv
	k = iu
	goto b
dx:
	if aq == D {
		goto aO
	}
	iw = 0
	rD = m.G1
	rE = m.Env.PyDict_SetItemString(m, a6, rD+106098, D)
	a = m.M
	if iw <= rE {
		goto aO
	}
	e = aO
	f = db
	g = a6
	h = aq
	i = iw
	j = 0
	k = D
	goto b
dv:
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	ia = 0
	ib = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[45])))
	rx = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[96])))
	ry = m.Env.PyDict_SetItem(m, rw, rx, bF)
	a = m.M
	if !(ia <= ry) {
		e = aN
		f = da
		g = bF
		h = a5
		i = ia
		j = 0
		k = ap
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ic {
		goto aP
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = id
	if id != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aP:
	ie = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ie {
		goto aQ
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ig
	if ig != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aQ:
	ih = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ih {
		goto aR
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ii
	if ii != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	ij = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ij {
		goto aS
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ik
	if ik != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aS:
	rz = m.G67
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rA
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		c = 1
		d = 75
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < il {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = il + 1
dy:
	im = 0
	aq = Fn2184(m, D)
	a = m.M
	if aq == 0 {
		di = D
		dj = 75
		dk = 0
		dl = im
		dm = D
		goto p
	}
	in = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < in {
		goto aT
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = io
	if io != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	aO = Fn2185(m, aq)
	a = m.M
	if aO == 0 {
		cT = 75
		cU = aq
		cV = D
		goto O
	}
	db = 75
	dW = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[98])))
	rB = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[76])))
	rC = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[99])))
	a6 = Fn2186(m, aO, aq, ip, ip, rB, rC)
	a = m.M
	if a6 != 0 {
		goto dx
	}
	iq = aO
	ir = db
	is = aq
	it = im
	iu = D
	goto dw
aO:
	ix = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ix {
		goto aU
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iy
	if iy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aU:
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[98])))
	bG = Fn2187(m, aO, rG, aq, a6)
	a = m.M
	if bG == 0 {
		nP = aO
		nQ = db
		nR = a6
		nS = aq
		goto ab
	}
	rH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	iz = 0
	iA = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[45])))
	rJ = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[98])))
	rK = m.Env.PyDict_SetItem(m, rI, rJ, bG)
	a = m.M
	if !(iz <= rK) {
		e = aO
		f = db
		g = a6
		h = aq
		i = iz
		j = 0
		k = bG
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iB {
		goto aV
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iC
	if iC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aV:
	iD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iD {
		goto aW
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iE
	if iE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aW:
	iF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iF {
		goto aX
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iG
	if iG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aX:
	iH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iH {
		goto aY
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iI
	if iI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aY:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		c = 1
		d = 83
		goto a
	}
	dX = 83
	iJ = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[100])))
	rM = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[101])))
	rN = m.Env.PyDict_SetItem(m, aB, rL, rM)
	a = m.M
	if rN < 0 {
		bY = dX
		bZ = aB
		goto m
	}
	iK = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[86])))
	rP = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[102])))
	rQ = m.Env.PyDict_SetItem(m, aB, rO, rP)
	a = m.M
	if rQ < 0 {
		bY = dX
		bZ = aB
		goto m
	}
	cq = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[103])))
	rS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[76])))
	rT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[45])))
	rU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[104])))
	bq = Fn2188(m, cq+686144, rR, rS, rT, rU)
	a = m.M
	if bq == 0 {
		bY = dX
		bZ = aB
		goto m
	}
	rV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = aB
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cr {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	if cr == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	cs = 0
	iL = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[45])))
	rX = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[103])))
	rY = m.Env.PyDict_SetItem(m, rW, rX, bq)
	a = m.M
	if !(cs <= rY) {
		iM = 0
		af = bq
		ag = 83
		ah = iM
		ai = cs
		aj = iM
		goto e
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iN {
		goto aZ
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iO
	if iO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aZ:
	rZ = m.G11
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r0
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == 0 {
		c = 1
		d = 93
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iP {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = iP + 1
dz:
	dc = 93
	z = Fn2184(m, S)
	a = m.M
	if z == 0 {
		ez = S
		nN = dc
		nO = cs
		goto ac
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iQ {
		goto a0
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iR
	if iR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a0:
	ad = Fn2185(m, z)
	a = m.M
	if ad == 0 {
		cb = S
		cc = dc
		cd = z
		ce = cs
		goto j
	}
	dY = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[105])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[76])))
	r2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[106])))
	E = Fn2186(m, ad, z, iS, iS, r1, r2)
	a = m.M
	if E == 0 {
		eB = S
		eC = dc
		eD = z
		eE = ad
		eF = cs
		goto x
	}
	if z == S {
		goto dA
	}
	iT = 0
	r3 = m.G1
	r4 = m.Env.PyDict_SetItemString(m, E, r3+106098, S)
	a = m.M
	if !(iT <= r4) {
		e = S
		f = dc
		g = z
		h = ad
		i = iT
		j = 0
		k = E
		goto b
	}
dA:
	iU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iU {
		goto a1
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iV
	if iV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a1:
	iW = 0
	aC = m.Env.PyList_New(m, iW)
	a = m.M
	if aC == 0 {
		s = 93
		t = z
		u = ad
		v = iW
		w = E
		goto d
	}
	ct = 100
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		nL = ct
		goto ad
	}
	iX = 0
	iY = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[107])))
	r6 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[108])))
	r7 = m.Env.PyDict_SetItem(m, aD, r5, r6)
	a = m.M
	if r7 < iX {
		e = aC
		f = ct
		g = z
		h = ad
		i = aD
		j = iX
		k = E
		goto b
	}
	dZ = 0
	iZ = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[86])))
	r9 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[109])))
	sa = m.Env.PyDict_SetItem(m, aD, r8, r9)
	a = m.M
	if sa < dZ {
		e = aC
		f = ct
		g = z
		h = ad
		i = aD
		j = dZ
		k = E
		goto b
	}
	cu = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[110])))
	sc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[76])))
	sd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[45])))
	se = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[111])))
	aP = Fn2188(m, cu+686160, sb, sc, sd, se)
	a = m.M
	if aP == 0 {
		e = aC
		f = ct
		g = z
		h = ad
		i = aD
		j = dZ
		k = E
		goto b
	}
	sf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	sg = m.Env.PyList_Append(m, aC, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aD
	cv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cv {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cv + 1
	if cv == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	sh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	si = m.G9
	sj = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[85])))
	if sh != si {
		goto dB
	}
	sk = m.Env.PyDict_SetItem(m, E, i0, aP)
	a = m.M
	i1 = sk
dC:
	i2 = 0
	if i2 <= i1 {
		goto dD
	}
	e = aC
	f = ct
	g = z
	h = ad
	i = i2
	j = aP
	k = E
	goto b
dB:
	sl = m.Env.PyObject_SetItem(m, E, i0, aP)
	a = m.M
	i1 = sl
	goto dC
dD:
	i3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < i3 {
		goto a2
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = i4
	if i4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a2:
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[105])))
	br = Fn2187(m, ad, sn, z, E)
	a = m.M
	if br == 0 {
		nL = 93
		goto ad
	}
	so = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	Fn2189(m, aC, br)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i5 {
		goto a3
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i6
	if i6 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a3:
	i7 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[45])))
	sq = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[105])))
	sr = m.Env.PyDict_SetItem(m, sp, sq, br)
	a = m.M
	if !(0 <= sr) {
		s = 93
		t = z
		u = ad
		v = br
		w = E
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < i8 {
		goto a4
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = i9
	if i9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a4:
	ja = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ja {
		goto a5
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jb
	if jb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	jc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jc {
		goto a6
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jd
	if jd != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a6:
	je = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < je {
		goto a7
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jf
	if jf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a7:
	ss = m.G11
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = st
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		c = 1
		d = 106
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jg {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = jg + 1
dE:
	dd = 106
	ar = Fn2184(m, F)
	a = m.M
	if ar == 0 {
		jh = 0
		s = dd
		t = F
		u = F
		v = jh
		w = jh
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ji {
		goto a8
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jj
	if jj != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	aQ = Fn2185(m, ar)
	a = m.M
	if aQ == 0 {
		jk = 0
		s = dd
		t = F
		u = jk
		v = jk
		w = ar
		goto d
	}
	d0 = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[112])))
	su = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[76])))
	sv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[113])))
	a7 = Fn2186(m, aQ, ar, jl, jl, su, sv)
	a = m.M
	if a7 == 0 {
		s = dd
		t = F
		u = aQ
		v = 0
		w = ar
		goto d
	}
	if ar == F {
		goto dF
	}
	sw = m.G1
	sx = m.Env.PyDict_SetItemString(m, a7, sw+106098, F)
	a = m.M
	if sx < 0 {
		s = dd
		t = F
		u = aQ
		v = a7
		w = ar
		goto d
	}
dF:
	jm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jm {
		goto a9
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jn
	if jn != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[112])))
	bH = Fn2187(m, aQ, sz, ar, a7)
	a = m.M
	if bH == 0 {
		bU = 106
		bV = aQ
		bW = a7
		bX = ar
		goto l
	}
	sA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	jo = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[45])))
	sC = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[112])))
	sD = m.Env.PyDict_SetItem(m, sB, sC, bH)
	a = m.M
	if !(0 <= sD) {
		s = 106
		t = bH
		u = aQ
		v = a7
		w = ar
		goto d
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jp {
		goto ba
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jq
	if jq != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ba:
	jr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jr {
		goto bb
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = js
	if js != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	jt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jt {
		goto bc
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ju
	if ju != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bc:
	jv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jv {
		goto bd
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jw
	if jw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	sE = m.G11
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sF
	G = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if G == 0 {
		c = 1
		d = 112
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jx {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = jx + 1
dG:
	A = Fn2184(m, G)
	a = m.M
	if A == 0 {
		cT = 112
		cU = G
		cV = G
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jy {
		goto be
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jz
	if jz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	jA = 112
	ae = Fn2185(m, A)
	a = m.M
	if ae == 0 {
		bU = jA
		bV = 0
		bW = A
		bX = G
		goto l
	}
	d1 = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[114])))
	sG = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[76])))
	sH = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[115])))
	H = Fn2186(m, ae, A, jB, jB, sG, sH)
	a = m.M
	if H == 0 {
		bU = jA
		bV = ae
		bW = A
		bX = G
		goto l
	}
	if A == G {
		goto dH
	}
	sI = m.G1
	sJ = m.Env.PyDict_SetItemString(m, H, sI+106098, G)
	a = m.M
	if !(0 <= sJ) {
		s = 112
		t = H
		u = ae
		v = A
		w = G
		goto d
	}
dH:
	jC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jC {
		goto bf
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jD
	if jD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bf:
	aE = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aE == 0 {
		s = 112
		t = H
		u = ae
		v = A
		w = 0
		goto d
	}
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		s = 120
		t = H
		u = ae
		v = A
		w = aE
		goto d
	}
	jE = 120
	jF = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[86])))
	sL = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[109])))
	sM = m.Env.PyDict_SetItem(m, a8, sK, sL)
	a = m.M
	if !(0 <= sM) {
		e = a8
		f = jE
		g = H
		h = ae
		i = 0
		j = A
		k = aE
		goto b
	}
	cw = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[116])))
	sO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[76])))
	sP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[45])))
	sQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[117])))
	aR = Fn2188(m, cw+686176, sN, sO, sP, sQ)
	a = m.M
	if aR == 0 {
		e = a8
		f = jE
		g = H
		h = ae
		i = 0
		j = A
		k = aE
		goto b
	}
	sR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	sS = m.Env.PyList_Append(m, aE, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = a8
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cx {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cx + 1
	if cx == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cx
	if cx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
E:
	sT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	sU = m.G9
	sV = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[85])))
	if sT != sU {
		goto dI
	}
	sW = m.Env.PyDict_SetItem(m, H, jG, aR)
	a = m.M
	jH = sW
dJ:
	if 0 <= jH {
		goto dK
	}
	l = 120
	n = H
	o = ae
	p = aR
	q = A
	r = aE
	goto c
dI:
	sX = m.Env.PyObject_SetItem(m, H, jG, aR)
	a = m.M
	jH = sX
	goto dJ
dK:
	jI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jI {
		goto bg
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jJ
	if jJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bg:
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[114])))
	bs = Fn2187(m, ae, sZ, A, H)
	a = m.M
	if bs == 0 {
		s = 112
		t = H
		u = ae
		v = A
		w = aE
		goto d
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	Fn2189(m, aE, bs)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jK {
		goto bh
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jL
	if jL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bh:
	jM = 0
	jN = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[45])))
	s2 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[114])))
	s3 = m.Env.PyDict_SetItem(m, s1, s2, bs)
	a = m.M
	if !(jM <= s3) {
		l = 112
		n = H
		o = ae
		p = bs
		q = A
		r = jM
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jO {
		goto bi
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jP
	if jP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bi:
	jQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jQ {
		goto bj
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jR
	if jR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bj:
	jS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jS {
		goto bk
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jT
	if jT != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	jU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jU {
		goto bl
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jV
	if jV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bl:
	s4 = m.G48
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s5
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		c = 1
		d = 126
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jW {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = jW + 1
dL:
	as = Fn2184(m, T)
	a = m.M
	if as == 0 {
		nK = 126
		ey = T
		goto ae
	}
	jX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jX {
		goto bm
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jY
	if jY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bm:
	jZ = 0
	j0 = 126
	aS = Fn2185(m, as)
	a = m.M
	if aS == 0 {
		s = j0
		t = as
		u = 0
		v = T
		w = jZ
		goto d
	}
	d2 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[118])))
	s6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[76])))
	s7 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[119])))
	a9 = Fn2186(m, aS, as, j1, j1, s6, s7)
	a = m.M
	if a9 == 0 {
		s = j0
		t = as
		u = aS
		v = T
		w = jZ
		goto d
	}
	if as == T {
		goto dM
	}
	j2 = 0
	s8 = m.G1
	s9 = m.Env.PyDict_SetItemString(m, a9, s8+106098, T)
	a = m.M
	if !(j2 <= s9) {
		l = 126
		n = as
		o = aS
		p = a9
		q = T
		r = j2
		goto c
	}
dM:
	j3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j3 {
		goto bn
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j4
	if j4 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bn:
	j5 = 126
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[118])))
	bI = Fn2187(m, aS, tb, as, a9)
	a = m.M
	if bI == 0 {
		cD = j5
		cE = as
		cF = aS
		cG = a9
		goto k
	}
	tc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	j6 = 0
	j7 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[45])))
	te = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[118])))
	tf = m.Env.PyDict_SetItem(m, td, te, bI)
	a = m.M
	if tf < j6 {
		l = j5
		n = as
		o = aS
		p = a9
		q = bI
		r = j6
		goto c
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j8 {
		goto bo
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = j9
	if j9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bo:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ka {
		goto bp
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kb
	if kb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bp:
	kc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kc {
		goto bq
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kd
	if kd != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bq:
	ke = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ke {
		goto br
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kf
	if kf != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
br:
	tg = m.G11
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = th
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		c = 1
		d = 133
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kg {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = kg + 1
dN:
	at = Fn2184(m, U)
	a = m.M
	if at == 0 {
		ew = 133
		dh = U
		ex = 0
		goto y
	}
	kh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kh {
		goto bs
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ki
	if ki != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bs:
	cy = 133
	kj = 0
	aT = Fn2185(m, at)
	a = m.M
	if aT == 0 {
		kk = 0
		l = cy
		n = U
		o = kk
		p = at
		q = kk
		r = kj
		goto c
	}
	d3 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[120])))
	ti = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[76])))
	tj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[121])))
	ba = Fn2186(m, aT, at, kl, kl, ti, tj)
	a = m.M
	if ba == 0 {
		l = cy
		n = U
		o = aT
		p = at
		q = 0
		r = kj
		goto c
	}
	if at == U {
		goto dO
	}
	km = 0
	tk = m.G1
	tl = m.Env.PyDict_SetItemString(m, ba, tk+106098, U)
	a = m.M
	if !(km <= tl) {
		l = cy
		n = U
		o = aT
		p = at
		q = ba
		r = km
		goto c
	}
dO:
	kn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kn {
		goto bt
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ko
	if ko != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bt:
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[120])))
	bJ = Fn2187(m, aT, tn, at, ba)
	a = m.M
	if bJ == 0 {
		kp = 0
		l = cy
		n = kp
		o = aT
		p = at
		q = ba
		r = kp
		goto c
	}
	to = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	kq = 0
	kr = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[45])))
	tq = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[120])))
	tr = m.Env.PyDict_SetItem(m, tp, tq, bJ)
	a = m.M
	if !(kq <= tr) {
		l = cy
		n = bJ
		o = aT
		p = at
		q = ba
		r = kq
		goto c
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ks {
		goto bu
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kt
	if kt != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bu:
	ku = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ku {
		goto bv
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kv
	if kv != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bv:
	kw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kw {
		goto bw
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kx
	if kx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bw:
	ky = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ky {
		goto bx
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kz
	if kz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bx:
	ts = m.G6
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		c = 1
		d = 137
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kA {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = kA + 1
dP:
	de = 137
	au = Fn2184(m, V)
	a = m.M
	if au == 0 {
		nI = de
		eu = V
		goto af
	}
	kB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kB {
		goto by
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kC
	if kC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
by:
	kD = 0
	aU = Fn2185(m, au)
	a = m.M
	if aU == 0 {
		kE = 0
		l = de
		n = kE
		o = kE
		p = V
		q = au
		r = kD
		goto c
	}
	d4 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[122])))
	tu = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[76])))
	tv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[123])))
	bb = Fn2186(m, aU, au, kF, kF, tu, tv)
	a = m.M
	if bb == 0 {
		l = de
		n = 0
		o = aU
		p = V
		q = au
		r = kD
		goto c
	}
	if au == V {
		goto dQ
	}
	kG = 0
	tw = m.G1
	tx = m.Env.PyDict_SetItemString(m, bb, tw+106098, V)
	a = m.M
	if tx < kG {
		l = de
		n = bb
		o = aU
		p = V
		q = au
		r = kG
		goto c
	}
dQ:
	kH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kH {
		goto bz
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kI
	if kI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bz:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[122])))
	bK = Fn2187(m, aU, tz, au, bb)
	a = m.M
	if bK == 0 {
		s = 137
		t = bb
		u = aU
		v = au
		w = 0
		goto d
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	kJ = 0
	kK = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[45])))
	tC = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[122])))
	tD = m.Env.PyDict_SetItem(m, tB, tC, bK)
	a = m.M
	if !(kJ <= tD) {
		l = 137
		n = bb
		o = aU
		p = bK
		q = au
		r = kJ
		goto c
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kL {
		goto bA
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = kM
	if kM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bA:
	kN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kN {
		goto bB
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kO
	if kO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bB:
	kP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kP {
		goto bC
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kQ
	if kQ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bC:
	kR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kR {
		goto bD
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kS
	if kS != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bD:
	tE = m.G6
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tF
	W = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if W == 0 {
		c = 1
		d = 147
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kT {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kT + 1
dR:
	I = Fn2184(m, W)
	a = m.M
	if I == 0 {
		nK = 147
		ey = W
		goto ae
	}
	kU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kU {
		goto bE
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kV
	if kV != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bE:
	kW = 0
	kX = 147
	al = Fn2185(m, I)
	a = m.M
	if al == 0 {
		s = kX
		t = I
		u = 0
		v = W
		w = kW
		goto d
	}
	d5 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[124])))
	tG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[76])))
	tH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[125])))
	X = Fn2186(m, al, I, kY, kY, tG, tH)
	a = m.M
	if X == 0 {
		s = kX
		t = I
		u = al
		v = W
		w = kW
		goto d
	}
	if I == W {
		goto dS
	}
	kZ = 0
	tI = m.G1
	tJ = m.Env.PyDict_SetItemString(m, X, tI+106098, W)
	a = m.M
	if !(kZ <= tJ) {
		l = 147
		n = I
		o = al
		p = X
		q = W
		r = kZ
		goto c
	}
dS:
	k0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k0 {
		goto bF
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k1
	if k1 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bF:
	k2 = 147
	d6 = 0
	aV = m.Env.PyList_New(m, d6)
	a = m.M
	if aV == 0 {
		l = k2
		n = I
		o = al
		p = X
		q = 0
		r = d6
		goto c
	}
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		l = 153
		n = I
		o = al
		p = X
		q = aV
		r = d6
		goto c
	}
	k3 = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[86])))
	tL = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[109])))
	tM = m.Env.PyDict_SetItem(m, bt, tK, tL)
	a = m.M
	if tM < 0 {
		goto ag
	}
	cz = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[126])))
	tO = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[76])))
	tP = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[45])))
	tQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[127])))
	aW = Fn2188(m, cz+686192, tN, tO, tP, tQ)
	a = m.M
	if aW == 0 {
		goto ag
	}
	tR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	tS = m.Env.PyList_Append(m, aV, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = bt
	cA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cA + 1
	if cA == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	tT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tU = m.G9
	tV = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[85])))
	if tT != tU {
		goto dT
	}
	tW = m.Env.PyDict_SetItem(m, X, k4, aW)
	a = m.M
	k5 = tW
dU:
	k6 = 0
	if k6 <= k5 {
		goto dV
	}
	e = aW
	f = 153
	g = I
	h = al
	i = X
	j = aV
	k = k6
	goto b
dT:
	tX = m.Env.PyObject_SetItem(m, X, k4, aW)
	a = m.M
	k5 = tX
	goto dU
dV:
	k7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k7 {
		goto bG
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = k8
	if k8 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bG:
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[124])))
	bu = Fn2187(m, al, tZ, I, X)
	a = m.M
	if bu == 0 {
		l = k2
		n = I
		o = al
		p = X
		q = aV
		r = 0
		goto c
	}
	t0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	Fn2189(m, aV, bu)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < k9 {
		goto bH
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = la
	if la != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bH:
	lb = 0
	lc = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[45])))
	t2 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[124])))
	t3 = m.Env.PyDict_SetItem(m, t1, t2, bu)
	a = m.M
	if !(lb <= t3) {
		e = bu
		f = 147
		g = I
		h = al
		i = X
		j = lb
		k = 0
		goto b
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ld {
		goto bI
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = le
	if le != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bI:
	lf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lf {
		goto bJ
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lg
	if lg != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bJ:
	lh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lh {
		goto bK
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = li
	if li != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bK:
	lj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lj {
		goto bL
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lk
	if lk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bL:
	t4 = m.G11
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t5
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		c = 1
		d = 159
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ll {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ll + 1
dW:
	aF = Fn2184(m, Y)
	a = m.M
	if aF == 0 {
		ew = 159
		dh = Y
		ex = 0
		goto y
	}
	lm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lm {
		goto bM
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ln
	if ln != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bM:
	lo = 159
	d7 = 0
	bv = Fn2185(m, aF)
	a = m.M
	if bv == d7 {
		nD = lo
		nE = Y
		nF = aF
		nG = d7
		goto bN
	}
	d8 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[128])))
	t6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[76])))
	t7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[129])))
	bL = Fn2186(m, bv, aF, lp, lp, t6, t7)
	a = m.M
	if bL != 0 {
		goto dX
	}
	l = lo
	n = Y
	o = bv
	p = aF
	q = d7
	r = 0
	goto c
bN:
	bh = nD
	bi = nE
	bj = nF
	bk = nG
	goto h
dX:
	if aF == Y {
		goto bO
	}
	lq = 0
	t8 = m.G1
	t9 = m.Env.PyDict_SetItemString(m, bL, t8+106098, Y)
	a = m.M
	if lq <= t9 {
		goto bO
	}
	d9 = 159
	ea = Y
	eb = lq
bP:
	e = bL
	f = d9
	g = ea
	h = bv
	i = aF
	j = eb
	k = 0
	goto b
dY:
	lx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lx {
		goto bQ
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ly
	if ly != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bQ:
	lz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lz {
		goto bR
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lA
	if lA != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bR:
	lB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lB {
		goto bS
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lC
	if lC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bS:
	lD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lD {
		goto bT
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lE
	if lE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bT:
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[128])))
	b8 = Fn2182(m, uh)
	a = m.M
	if b8 != 0 {
		goto dZ
	}
	c = 1
	d = 166
	goto a
bO:
	lr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lr {
		goto bU
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ls
	if ls != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bU:
	lt = 159
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[128])))
	bM = Fn2187(m, bv, ub, aF, bL)
	a = m.M
	if bM == 0 {
		lu = 0
		d9 = lt
		ea = lu
		eb = lu
		goto bP
	}
	uc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	lv = 0
	lw = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[45])))
	ue = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[128])))
	uf = m.Env.PyDict_SetItem(m, ud, ue, bM)
	a = m.M
	if lv <= uf {
		goto dY
	}
	d9 = lt
	ea = bM
	eb = lv
	goto bP
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	lF = 166
	lG = 0
	J = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if J == 0 {
		bh = lF
		bi = lG
		bj = b8
		bk = 0
		goto h
	}
	lH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lH {
		goto bV
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lI
	if lI != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bV:
	lJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lJ {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = lJ + 1
d0:
	av = Fn2184(m, J)
	a = m.M
	if av == 0 {
		cD = lF
		cE = lG
		cF = J
		cG = J
		goto k
	}
	lK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lK {
		goto bW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lL
	if lL != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bW:
	cB = 166
	lM = 0
	aX = Fn2185(m, av)
	a = m.M
	if aX != 0 {
		goto d1
	}
	ep = av
	eq = cB
	er = J
	es = 0
	et = lM
bX:
	nC = 0
	e = ep
	f = eq
	g = nC
	h = er
	i = es
	j = et
	k = nC
	goto b
d1:
	ec = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[130])))
	ui = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[76])))
	uj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[131])))
	bc = Fn2186(m, aX, av, lN, lN, ui, uj)
	a = m.M
	if bc == 0 {
		ep = av
		eq = cB
		er = J
		es = aX
		et = lM
		goto bX
	}
	if av == J {
		goto d2
	}
	lO = 0
	uk = m.G1
	ul = m.Env.PyDict_SetItemString(m, bc, uk+106098, J)
	a = m.M
	if !(lO <= ul) {
		e = av
		f = cB
		g = bc
		h = J
		i = aX
		j = lO
		k = 0
		goto b
	}
d2:
	lP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lP {
		goto bY
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lQ
	if lQ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bY:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[130])))
	bN = Fn2187(m, aX, un, av, bc)
	a = m.M
	if bN == 0 {
		cb = av
		cc = cB
		cd = bc
		ce = aX
		goto j
	}
	uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	lR = 0
	lS = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[45])))
	uq = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[130])))
	ur = m.Env.PyDict_SetItem(m, up, uq, bN)
	a = m.M
	if !(lR <= ur) {
		e = av
		f = cB
		g = bc
		h = bN
		i = aX
		j = lR
		k = 0
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lT {
		goto bZ
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lU
	if lU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bZ:
	lV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lV {
		goto b0
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lW
	if lW != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b0:
	lX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lX {
		goto b1
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lY
	if lY != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b1:
	lZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lZ {
		goto b2
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = l1
	if l1 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b2:
	us = m.G11
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ut
	K = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if K == 0 {
		c = 1
		d = 173
		goto a
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = l2 + 1
d3:
	df = 173
	aw = Fn2184(m, K)
	a = m.M
	if aw == 0 {
		l3 = 0
		af = K
		ag = df
		ah = l3
		ai = K
		aj = l3
		goto e
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l4 {
		goto b3
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l5
	if l5 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b3:
	ed = 0
	aY = Fn2185(m, aw)
	a = m.M
	if aY == ed {
		dp = K
		dq = df
		dr = aw
		ds = ed
		goto n
	}
	ee = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[132])))
	uu = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[76])))
	uv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[133])))
	bd = Fn2186(m, aY, aw, l6, l6, uu, uv)
	a = m.M
	if bd == 0 {
		af = K
		ag = df
		ah = aw
		ai = aY
		aj = ed
		goto e
	}
	if aw == K {
		goto d4
	}
	l7 = 0
	uw = m.G1
	ux = m.Env.PyDict_SetItemString(m, bd, uw+106098, K)
	a = m.M
	if !(l7 <= ux) {
		e = K
		f = df
		g = aw
		h = bd
		i = aY
		j = l7
		k = 0
		goto b
	}
d4:
	l8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l8 {
		goto b4
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l9
	if l9 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b4:
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[132])))
	bO = Fn2187(m, aY, uz, aw, bd)
	a = m.M
	if bO == 0 {
		cD = 173
		cE = aw
		cF = bd
		cG = aY
		goto k
	}
	uA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	ma = 0
	mb = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[45])))
	uC = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[132])))
	uD = m.Env.PyDict_SetItem(m, uB, uC, bO)
	a = m.M
	if !(ma <= uD) {
		e = bO
		f = 173
		g = aw
		h = bd
		i = aY
		j = ma
		k = 0
		goto b
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mc {
		goto b5
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = md
	if md != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
b5:
	me = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < me {
		goto b6
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mf
	if mf != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b6:
	mg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mg {
		goto b7
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mh
	if mh != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b7:
	mi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mi {
		goto b8
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mj
	if mj != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b8:
	uE = m.G11
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uF
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L == 0 {
		c = 1
		d = 180
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mk {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = mk + 1
d5:
	ax = Fn2184(m, L)
	a = m.M
	if ax == 0 {
		bh = 180
		bi = L
		bj = L
		bk = 0
		goto h
	}
	ml = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ml {
		goto b9
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mm
	if mm != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b9:
	aZ = Fn2185(m, ax)
	a = m.M
	if aZ == 0 {
		mn = 0
		s = 180
		t = L
		u = ax
		v = mn
		w = mn
		goto d
	}
	ef = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[134])))
	uG = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[76])))
	uH = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[135])))
	be = Fn2186(m, aZ, ax, mo, mo, uG, uH)
	a = m.M
	if be == 0 {
		cD = 180
		cE = L
		cF = ax
		cG = aZ
		goto k
	}
	if ax == L {
		goto d6
	}
	mp = 0
	uI = m.G1
	uJ = m.Env.PyDict_SetItemString(m, be, uI+106098, L)
	a = m.M
	if !(mp <= uJ) {
		e = be
		f = 180
		g = L
		h = ax
		i = aZ
		j = mp
		k = 0
		goto b
	}
d6:
	mq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mq {
		goto ca
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mr
	if mr != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ca:
	ms = 180
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[134])))
	bP = Fn2187(m, aZ, uL, ax, be)
	a = m.M
	if bP == 0 {
		eB = be
		eC = ms
		eD = 0
		eE = ax
		eF = aZ
		goto x
	}
	uM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	mt = 0
	mu = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[45])))
	uO = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[134])))
	uP = m.Env.PyDict_SetItem(m, uN, uO, bP)
	a = m.M
	if !(mt <= uP) {
		e = be
		f = ms
		g = bP
		h = ax
		i = aZ
		j = mt
		k = 0
		goto b
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mv {
		goto cb
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mw
	if mw != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cb:
	mx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mx {
		goto cc
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = my
	if my != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cc:
	mz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mz {
		goto cd
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mA
	if mA != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cd:
	mB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mB {
		goto ce
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mC
	if mC != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ce:
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[134])))
	b9 = Fn2182(m, uR)
	a = m.M
	if b9 == 0 {
		c = 1
		d = 187
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		bY = 187
		bZ = b9
		goto m
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mD {
		goto cf
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mE
	if mE != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cf:
	mF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mF {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = mF + 1
d7:
	ay = Fn2184(m, Z)
	a = m.M
	if ay == 0 {
		nI = 187
		eu = Z
		goto af
	}
	mG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mG {
		goto cg
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mH
	if mH != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cg:
	cC = 187
	eg = 0
	a0 = Fn2185(m, ay)
	a = m.M
	if a0 == eg {
		eG = ay
		eH = cC
		eI = Z
		eJ = eg
		goto w
	}
	eh = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[136])))
	uS = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[76])))
	uT = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[137])))
	bf = Fn2186(m, a0, ay, mI, mI, uS, uT)
	a = m.M
	if bf == 0 {
		ep = ay
		eq = cC
		er = a0
		es = Z
		et = eg
		goto bX
	}
	if ay == Z {
		goto d8
	}
	mJ = 0
	uU = m.G1
	uV = m.Env.PyDict_SetItemString(m, bf, uU+106098, Z)
	a = m.M
	if !(mJ <= uV) {
		e = ay
		f = cC
		g = bf
		h = a0
		i = Z
		j = mJ
		k = 0
		goto b
	}
d8:
	mK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mK {
		goto ch
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mL
	if mL != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ch:
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[136])))
	bQ = Fn2187(m, a0, uX, ay, bf)
	a = m.M
	if bQ == 0 {
		nP = ay
		nQ = cC
		nR = bf
		nS = a0
		goto ab
	}
	uY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	mM = 0
	mN = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[45])))
	u0 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[136])))
	u1 = m.Env.PyDict_SetItem(m, uZ, u0, bQ)
	a = m.M
	if !(mM <= u1) {
		e = ay
		f = cC
		g = bf
		h = a0
		i = bQ
		j = mM
		k = 0
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mO {
		goto ci
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mP
	if mP != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ci:
	mQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mQ {
		goto cj
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mR
	if mR != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cj:
	mS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mS {
		goto ck
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mT
	if mT != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ck:
	mU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mU {
		goto cl
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mV
	if mV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cl:
	u2 = m.G11
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u3
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == 0 {
		c = 1
		d = 194
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mW {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = mW + 1
d9:
	dg = 194
	az = Fn2184(m, aa)
	a = m.M
	if az == 0 {
		ez = aa
		nN = dg
		nO = 0
		goto ac
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mX {
		goto cm
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mY
	if mY != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cm:
	ei = 0
	a1 = Fn2185(m, az)
	a = m.M
	if a1 == ei {
		dp = aa
		dq = dg
		dr = az
		ds = ei
		goto n
	}
	ej = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[138])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[76])))
	u5 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[139])))
	bg = Fn2186(m, a1, az, mZ, mZ, u4, u5)
	a = m.M
	if bg == 0 {
		m0 = 0
		e = aa
		f = dg
		g = az
		h = a1
		i = m0
		j = ei
		k = m0
		goto b
	}
	if az == aa {
		goto ea
	}
	m1 = 0
	u6 = m.G1
	u7 = m.Env.PyDict_SetItemString(m, bg, u6+106098, aa)
	a = m.M
	if !(m1 <= u7) {
		e = aa
		f = dg
		g = az
		h = a1
		i = bg
		j = m1
		k = 0
		goto b
	}
ea:
	m2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m2 {
		goto cn
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m3
	if m3 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cn:
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[138])))
	bR = Fn2187(m, a1, u9, az, bg)
	a = m.M
	if bR == 0 {
		cD = 194
		cE = az
		cF = a1
		cG = bg
		goto k
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	m4 = 0
	m5 = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[45])))
	vc = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[138])))
	vd = m.Env.PyDict_SetItem(m, vb, vc, bR)
	a = m.M
	if !(m4 <= vd) {
		e = bR
		f = 194
		g = az
		h = a1
		i = bg
		j = m4
		k = 0
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < m6 {
		goto co
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = m7
	if m7 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
co:
	m8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < m8 {
		goto cp
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = m9
	if m9 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cp:
	na = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < na {
		goto cq
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nb
	if nb != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cq:
	nc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nc {
		goto cr
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nd
	if nd != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cr:
	ve = m.G11
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vf
	ab = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ab == 0 {
		c = 1
		d = 201
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ne {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ne + 1
eb:
	aG = Fn2184(m, ab)
	a = m.M
	if aG == 0 {
		ew = 201
		dh = ab
		ex = 0
		goto y
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nf {
		goto cs
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ng
	if ng != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cs:
	nh = 201
	ek = 0
	bw = Fn2185(m, aG)
	a = m.M
	if bw == ek {
		nD = nh
		nE = ab
		nF = aG
		nG = ek
		goto bN
	}
	el = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[140])))
	vg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[76])))
	vh = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[141])))
	bS = Fn2186(m, bw, aG, ni, ni, vg, vh)
	a = m.M
	if bS == 0 {
		l = nh
		n = ab
		o = bw
		p = aG
		q = ek
		r = 0
		goto c
	}
	if aG == ab {
		goto ct
	}
	nj = 0
	vi = m.G1
	vj = m.Env.PyDict_SetItemString(m, bS, vi+106098, ab)
	a = m.M
	if nj <= vj {
		goto ct
	}
	em = 201
	en = ab
	eo = nj
cu:
	e = bS
	f = em
	g = en
	h = bw
	i = aG
	j = eo
	k = 0
	goto b
ec:
	nq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nq {
		goto cv
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nr
	if nr != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cv:
	ns = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ns {
		goto cw
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nt
	if nt != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cw:
	nu = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nu {
		goto cx
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nv
	if nv != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cx:
	nw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nw {
		goto cy
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nx
	if nx != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cy:
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		goto f
	}
	ny = 0
	nz = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[45])))
	vr = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[142])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, ca)
	a = m.M
	if ny <= vs {
		goto ed
	}
	bh = 1
	bi = ny
	bj = ca
	bk = 0
	goto h
ct:
	nk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nk {
		goto cz
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nl
	if nl != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cz:
	nm = 201
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[140])))
	bT = Fn2187(m, bw, vl, aG, bS)
	a = m.M
	if bT == 0 {
		nn = 0
		em = nm
		en = nn
		eo = nn
		goto cu
	}
	vm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	no = 0
	np = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[45])))
	vo = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[140])))
	vp = m.Env.PyDict_SetItem(m, vn, vo, bT)
	a = m.M
	if no <= vp {
		goto ec
	}
	em = nm
	en = bT
	eo = no
	goto cu
ed:
	nA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nA {
		goto g
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nB
	if nB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto g
cE:
	vA = m.Env.PyErr_Occurred(m)
	a = m.M
	if vA != 0 {
		goto g
	}
	vB = m.G1
	vC = m.G3
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	m.Env.PyErr_SetString(m, vD, vB+24647)
	a = m.M
	goto g
cG:
	on = 0
	goto cH
}
func Fn12160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, r3, b, gq, gr, r4, gs, r5, gt, r6, r7, t, eh, ei, w, r8 int32
	var ej, aB, r9, gu, ek, gv, el, gw, sa, gx, sb, cC, sc, sd, se, gy int32
	var gz, gA, sf, em, sg, sh, gB, gC, gD, si, en, d, bb, sj, sk, sl int32
	var sm, gE, sn, c, cD, so, gF, sp, eo, sq, bQ, gG, gH, sr, ss, st int32
	var cE, ep, eq, aC, su, gI, sv, gJ, sw, sx, T, er, gK, gL, sy, sz int32
	var bc, bR, gM, gN, es, et, gO, gP, ao, cF, aD, cG, gQ, sA, gR, gS int32
	var gT, gU, cH, sB, sC, gV, sD, gW, sE, sF, aE, cI, gX, gY, gZ, g0 int32
	var bd, sG, eu, cJ, sH, sI, sJ, g1, ap, sK, bS, g2, sL, sM, sN, ev int32
	var g3, sO, sP, sQ, g4, g5, g6, g7, cK, sR, ew, cL, sS, sT, sU, g8 int32
	var be, sV, sW, bT, g9, ha, sX, sY, sZ, hb, L, cM, hc, hd, he, hf int32
	var ex, hg, s0, hh, s1, hi, s2, s3, F, bf, ey, hj, s4, hk, s5, hl int32
	var s6, s7, aq, s8, hm, s9, hn, ta, tb, aF, tc, aG, ho, td, te, bU int32
	var hp, hq, hr, hs, ht, hu, hv, hw, ez, hx, hy, cN, hz, hA, hB, tf int32
	var eA, tg, bV, hC, hD, th, ti, tj, hE, ae, tk, hF, tl, hG, tm, tn int32
	var U, hH, eB, eC, hI, hJ, hK, to, tp, eD, bg, hL, hM, eE, eF, hN int32
	var hO, aH, cO, cP, tq, hP, bW, cQ, hQ, hR, hS, hT, eG, hU, hV, hW int32
	var tr, hX, ts, hY, tt, tu, tv, tw, hZ, bX, h0, h1, tx, h2, ty, h3 int32
	var tz, tA, eH, h4, tB, h5, tC, h6, tD, tE, aI, tF, tG, aJ, h7, tH int32
	var tI, h8, eI, h9, ia, ib, ic, id, ie, ig, eJ, ih, ii, ij, tJ, ik int32
	var tK, il, tL, tM, im, eK, in, tN, io, tO, ip, tP, tQ, N, iq, tR int32
	var tS, tT, tU, ir, is, it, iu, iv, eL, tV, iw, tW, ix, tX, tY, z int32
	var iy, cR, iz, iA, tZ, iB, t0, iC, t1, t2, cS, t3, ar, iD, t4, t5 int32
	var V, iE, iF, eM, iG, iH, iI, iJ, iK, iL, cT, eN, t6, t7, t8, t9 int32
	var iM, iN, iO, iP, iQ, eO, ua, iR, ub, iS, uc, ud, ue, uf, iT, iU int32
	var iV, ug, bY, iW, uh, ui, uj, eP, aK, uk, bZ, iX, ul, um, un, eQ int32
	var cU, iY, uo, up, iZ, uq, ur, i0, i1, i2, i3, i4, b0, eR, i5, i6 int32
	var eS, i7, i8, eT, us, ut, af, i9, ja, eU, jb, uu, jc, uv, jd, uw int32
	var ux, x, cV, je, jf, uy, jg, uz, jh, uA, uB, eV, uC, ji, uD, jj int32
	var uE, uF, aL, uG, uH, aM, jk, uI, uJ, b1, jl, jm, eW, jn, jo, jp int32
	var jq, jr, js, jt, ju, eX, jv, jw, eY, jx, eZ, aN, e0, uK, uL, uM int32
	var jy, uN, uO, jz, jA, jB, jC, jD, b2, jE, jF, jG, jH, e1, uP, uQ int32
	var uR, W, cW, jI, jJ, jK, jL, e2, jM, jN, jO, uS, jP, uT, jQ, uU int32
	var uV, O, b3, e3, jR, uW, jS, uX, jT, uY, uZ, aO, u0, jU, u1, jV int32
	var u2, u3, aP, u4, aQ, jW, u5, u6, b4, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, e4, j5, j6, cX, j7, j8, u7, u8, j9, u9, ka, va, vb, y, kb int32
	var kc, e5, kd, vc, ke, vd, kf, ve, vf, aR, vg, vh, kg, vi, kh, vj int32
	var vk, cY, vl, vm, aS, ki, vn, vo, b5, kj, kk, kl, km, e6, kn, ko int32
	var kp, kq, kr, ks, kt, vp, ku, vq, kv, e7, kw, kx, vr, e8, vs, b6 int32
	var ky, kz, vt, vu, vv, vw, vx, kA, ag, vy, kB, vz, kC, vA, vB, e9 int32
	var vC, fa, kD, kE, fb, vD, vE, fc, b7, kF, kG, fd, fe, ff, kH, kI int32
	var as, cZ, c0, vF, kJ, X, kK, kL, fg, kM, kN, fh, vG, vH, vI, vJ int32
	var vK, kO, kP, vL, kQ, kR, kS, P, vM, c1, vN, vO, c2, vP, vQ, vR int32
	var kT, Y, vS, c3, vT, vU, vV, vW, vX, kU, at, kV, vY, vZ, kW, v0 int32
	var v1, kX, kY, kZ, k0, k1, bh, v2, k2, k3, k4, k5, v3, v4, v5, k6 int32
	var Z, c4, k7, k8, k9, la, lb, v6, lc, ld, v7, le, v8, lf, v9, wa int32
	var aa, wb, b8, lg, lh, wc, li, wd, lj, we, wf, au, wg, wh, lk, wi int32
	var ll, wj, wk, aT, wl, wm, aU, lm, wn, wo, b9, ln, lo, lp, lq, lr int32
	var ls, lt, lu, fi, lv, lw, fj, lx, ly, wp, lz, wq, lA, lB, wr, c5 int32
	var ws, wt, c6, wu, wv, ww, lC, bi, wx, wy, wz, ca, lD, lE, wA, wB int32
	var wC, lF, ab, c7, lG, lH, lI, lJ, wD, lK, wE, lL, wF, lM, wG, wH int32
	var G, wI, lN, lO, wJ, lP, wK, lQ, wL, wM, av, wN, wO, lR, wP, lS int32
	var wQ, wR, aV, wS, wT, aw, lT, wU, wV, cb, lU, lV, lW, lX, lY, lZ int32
	var l3, l4, l5, fk, l6, l7, fl, l8, l9, ma, wW, mb, wX, mc, md, bj int32
	var bk, bl, A, B, c8, c9, da, me, mf, mg, db, mh, mi, mj, dc, mk int32
	var ml, cc, cd, ce, mm, dd, de, df, dg, dh, di, mn, dj, dk, dl, dm int32
	var mo, dn, do, dp, dq, mp, H, I, J, mq, mr, ms, fm, n, o, p int32
	var q, r, bm, mt, mu, wY, dr, aW, ax, wZ, mv, w0, w1, w2, w3, w4 int32
	var fn, mw, fo, mx, w5, my, fp, mz, w6, w7, fq, mA, fr, mB, w8, ac int32
	var mC, mD, w9, mE, xa, mF, xb, xc, Q, mG, xd, xe, xf, xg, mH, mI int32
	var ds, fs, mJ, bn, mK, bo, mL, ad, s, mM, xh, ft, xi, cf, mN, mO int32
	var xj, xk, xl, mP, ah, xm, mQ, xn, mR, xo, xp, u, mS, mT, xq, xr int32
	var xs, xt, mU, xu, mV, fu, mW, fv, fw, mX, mY, fx, mZ, xv, cg, m0 int32
	var fy, fz, m1, xw, m2, fA, bp, xx, xy, xz, dt, fB, m3, fC, m4, xA int32
	var m5, fD, m6, xB, m7, ch, fE, xC, du, m8, m9, dv, xD, xE, dw, na int32
	var nb, nc, nd, ne, nf, ci, ng, fF, nh, xF, ai, ni, nj, xG, nk, xH int32
	var nl, xI, xJ, nm, aX, xK, xL, xM, nn, no, np, dx, fG, xN, xO, xP int32
	var nq, nr, xQ, xR, R, ns, nt, nu, nv, nw, xS, xT, dy, nx, fH, ny int32
	var nz, nA, nB, nC, nD, nE, xU, nF, xV, xW, nG, xX, v, xY, aY, xZ int32
	var S, x0, x1, x2, cj, fI, fJ, nH, nI, fK, fL, nJ, fM, x3, fN, nK int32
	var x4, nL, fO, nM, fP, fQ, nN, nO, fR, nP, x5, K, dz, x6, x7, nQ int32
	var nR, fS, nS, x8, ck, nT, nU, aZ, x9, ya, yb, nV, nW, nX, dA, fT int32
	var yc, yd, ye, nY, nZ, yf, yg, aj, n0, n1, n2, n3, yh, yi, dB, n4 int32
	var n5, n6, n7, yj, yk, yl, ym, fU, a0, cl, n8, ak, fV, yn, n9, oa int32
	var fW, ob, cm, oc, fX, yo, yp, yq, od, fY, oe, yr, ay, of, og, a1 int32
	var ys, yt, yu, oh, oi, yv, yw, az, oj, ok, ol, yx, yy, dC, om, on int32
	var oo, op, oq, or, yz, os, yA, yB, dD, dE, ot, ou, yC, yD, yE, yF int32
	var yG, yH, bq, ov, fZ, br, bs, ow, ox, oy, dF, oz, oA, oB, oC, oD int32
	var oE, bt, dG, dH, yI, yJ, dI, oF, oG, oH, oI, oJ, oK, dJ, cn, oL int32
	var al, oM, yK, oN, oO, oP, f0, oQ, co, oR, f1, oS, bu, bv, f2, oT int32
	var oU, oV, dK, oW, oX, oY, oZ, o0, o1, bw, dL, dM, yL, yM, dN, o2 int32
	var o3, o4, o5, o6, o7, a2, o8, o9, pa, pb, pc, dO, pd, pe, pf, yN int32
	var pg, yO, ph, yP, yQ, yR, yS, pi, f3, a3, yT, yU, yV, pj, pk, pl int32
	var dP, f4, yW, yX, yY, pm, pn, yZ, y0, C, po, pp, pq, pr, ps, y1 int32
	var pt, y2, pu, y3, y4, a4, y5, a5, pv, y6, y7, dQ, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, dR, f5, pF, pG, a6, y8, y9, za, pH, pI, pJ int32
	var dS, f6, zb, zc, zd, pK, pL, ze, zf, D, pM, pN, pO, f7, pP, zg int32
	var pQ, zh, pR, zi, zj, bx, pS, zk, zl, dT, pT, pU, pV, pW, pX, pY int32
	var f8, pZ, p0, p1, p2, p3, p4, dU, p5, p6, p7, dV, p8, p9, qa, dW int32
	var qb, qc, qd, dX, zm, qe, dY, dZ, qf, qg, qh, qi, qj, qk, ql, f9 int32
	var ga, gb, gc, gd, zn, qm, zo, qn, qo, ge, qp, gf, cp, cq, cr, qq int32
	var qr, qs, qt, qu, by, bz, bA, bB, bC, bD, cs, a7, qv, qw, qx, qy int32
	var qz, qA, qB, qC, qD, qE, qF, am, zp, zq, qG, qH, qI, gg, qJ, ct int32
	var qK, gh, qL, bE, bF, gi, qM, qN, qO, d0, qP, qQ, qR, qS, qT, qU int32
	var bG, d1, d2, zr, zs, d3, qV, qW, qX, qY, qZ, q0, aA, a8, gj, gk int32
	var bH, e, f, g, h, i, j, k, l, q1, d4, zt, d5, d6, q2, q3 int32
	var q4, q5, q6, q7, cu, a9, d7, q8, q9, ra, rb, rc, rd, re, rf, rg int32
	var d8, rh, ri, rj, d9, rk, rl, rm, an, zu, rn, zv, ro, rp, rq, gl int32
	var rr, cv, rs, gm, rt, bI, gn, bJ, zw, ru, zx, rv, rw, rx, ea, ry int32
	var rz, rA, rB, rC, rD, bK, eb, ec, zy, zz, ed, rE, rF, rG, rH, rI int32
	var rJ, ba, zA, ee, rK, zB, rL, zC, zD, cw, cx, cy, cz, cA, cB, ef int32
	var rM, rN, eg, rO, rP, rQ, bL, bM, bN, bO, gp, bP, rR, rS, rT, rU int32
	var rV, rW, rX, rY, rZ, r0, r1, r2 int32
	_, _, _, _, _ = xE, yJ, yM, zs, zz
	E = 0
	r3 = m.G0
	b = r3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gq + 1
dg:
	gr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gr {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gr + 1
dh:
	r4 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[143])))
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if gt == 0 {
		goto di
	}
	r6 = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, l1, gs)
	a = m.M
	t = r6
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		goto dk
	}
	eh = 0
	cw = eh
	cx = l1
	cy = l2
	cz = eh
	cA = 293
	cB = eh
o:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ef == 0 {
		goto v
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rM {
		goto v
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rN
	if rN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
v:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eg == 0 {
		goto w
	}
	rO = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rO {
		goto w
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = rP
	if rP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
w:
	rQ = m.G1
	Fn11952(m, rQ+11557, cA, rQ+1743)
	a = m.M
	bL = cw
	bM = cx
	bN = cy
	bO = cz
	gp = 0
	bP = cB
a0:
	if t == 0 {
		goto x
	}
	rR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rR {
		goto x
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rS
	if rS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	rT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rT {
		goto y
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = rU
	if rU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if bP == 0 {
		goto z
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < rV {
		goto z
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rW
	if rW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
z:
	if bL == 0 {
		goto A
	}
	rX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < rX {
		goto A
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = rY
	if rY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < rZ {
		goto B
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = r0
	if r0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bN == 0 {
		goto C
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < r1 {
		goto C
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = r2
	if r2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
C:
	m.G0 = b + 96
	return gp
di:
	r7 = m.Env.PyObject_GetAttr(m, l1, gs)
	a = m.M
	t = r7
	goto dj
dk:
	ei = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ej = r8
dl:
	aB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if aB == 0 {
		goto dm
	}
	r9 = m.G5
	if aB != r9 {
		goto dn
	}
dm:
	gu = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if gu != 0 {
		ej = gu
		goto dl
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	gx = ek
do:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	sb = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 != sb {
		goto dp
	}
	if 1073741823 < cC {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cC + 1
dq:
	sc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sc
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	gy = m.Env.PyObject_VectorcallMethod(m, se, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gz {
		em = gy
		goto dr
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gA
	if gA != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ds:
	sf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	em = sf
dr:
	if em != 0 {
		d = em
		goto a1
	}
	bm = 298
dt:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(w)+88))
	wY = m.G22
	if mu != 0 {
		goto du
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	ad = mt
	s = dr
p:
	mM = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[145])))
	ft = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[146])))
	xi = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, xh, ft, xi)
	a = m.M
	if cf == 0 {
		goto dv
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mN {
		ah = cf
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mN + 1
	ah = cf
a2:
	xm = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[147])))
	xn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(xn)+72))
	if mR == 0 {
		goto dw
	}
	xo = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ah, mQ)
	a = m.M
	u = xo
dx:
	if u != 0 {
		goto dy
	}
	pa = ah
	pb = 308
	pc = 0
dz:
	dO = 0
	e = dO
	f = l2
	g = dO
	h = pa
	i = pb
	j = dO
	k = pc
	l = dO
a:
	q1 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	d4 = *(*int32)(unsafe.Add(a, uint32(q1)))
	zt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(q1))) = zt
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d4 == 0 {
		goto D
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < q2 {
		goto D
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = q3
	if q3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
D:
	if d6 == 0 {
		goto E
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < q4 {
		goto E
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = q5
	if q5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
E:
	if d5 == 0 {
		goto F
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < q6 {
		goto F
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = q7
	if q7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
F:
	cu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d7 == a9 {
		goto G
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < q8 {
		goto G
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = q9
	if q9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
G:
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ra
	if k == ra {
		goto H
	}
	rb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < rb {
		goto H
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = rc
	if rc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	rd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rd {
		goto I
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = re
	if re != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rf {
		goto J
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = rg
	if rg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == 0 {
		goto K
	}
	rh = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < rh {
		goto K
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ri
	if ri != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
K:
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rj
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d9 == rj {
		goto L
	}
	rk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < rk {
		goto L
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = rl
	if rl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
L:
	rm = *(*int32)(unsafe.Add(a, uint32(cu)+92))
	an = *(*int32)(unsafe.Add(a, uint32(rm)))
	zu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(rm))) = zu
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rn
	if an == rn {
		goto dA
	}
	zv = m.G5
	if an != zv {
		goto dB
	}
dA:
	ro = 0
	if an == ro {
		goto M
	}
	rp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rp {
		goto M
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rq
	if rq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	rt = 0
	bI = rt
	gn = ro
	bJ = rt
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	Fn12132(m, cu, b+80, b+84, b+88)
	a = m.M
	zw = m.G5
	ru = *(*int32)(unsafe.Add(a, uint32(zw)))
	if 1073741823 < ru {
		goto dD
	}
	zx = m.G5
	*(*int32)(unsafe.Add(a, uint32(zx))) = ru + 1
dD:
	rv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rv {
		goto a3
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = rw
	if rw != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a3:
	rx = *(*int32)(unsafe.Add(a, uint32(cu)+92))
	ea = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = gn
	if ea == 0 {
		goto N
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ry {
		goto N
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = rz
	if rz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
N:
	if bJ == 0 {
		goto O
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rA {
		goto O
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rB
	if rB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
O:
	if bI == 0 {
		goto P
	}
	rC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rC {
		goto P
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = rD
	if rD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ec == 0 {
		goto a4
	}
	zy = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	if zy == bK {
		goto a4
	}
	zz = m.Env.PyException_SetTraceback(m, ec, bK)
	a = m.M
a4:
	ed = *(*int32)(unsafe.Add(a, uint32(cu)+88))
	*(*int32)(unsafe.Add(a, uint32(cu)+88)) = ec
	if ed == 0 {
		goto Q
	}
	rE = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rE {
		goto Q
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rF
	if rF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
Q:
	if eb == 0 {
		goto R
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < rG {
		goto R
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = rH
	if rH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
R:
	if bK == 0 {
		goto S
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rI {
		goto S
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rJ
	if rJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	zA = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ee == ba {
		cw = e
		cx = zA
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	rK = *(*int32)(unsafe.Add(a, uint32(ee)))
	zB = m.G5
	if 1073741823 < rK {
		cw = e
		cx = zB
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rL
	zC = m.G5
	if rL != 0 {
		cw = e
		cx = zC
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	zD = m.G5
	cw = e
	cx = zD
	cy = f
	cz = g
	cA = i
	cB = j
	goto o
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	gv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gv {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gv + 1
dE:
	el = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = el
	gw = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gw {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gw + 1
dF:
	sa = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	gx = sa
	goto do
T:
	bH = 0
	e = bH
	f = bH
	g = bH
	h = gj
	i = gk
	j = bH
	k = bH
	l = bH
	goto a
f:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	gj = a8
	gk = aA
	goto T
U:
	cs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	if by == a7 {
		goto V
	}
	qv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qv {
		goto V
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qw
	if qw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
V:
	if bA == 0 {
		goto W
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qx {
		goto W
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qy
	if qy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
W:
	if bz == 0 {
		goto X
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qz {
		goto X
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qA
	if qA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	if bC == 0 {
		goto Y
	}
	qB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qB {
		goto Y
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qC
	if qC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Y:
	if bD == 0 {
		goto Z
	}
	qD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qD {
		goto Z
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qE
	if qE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	qF = *(*int32)(unsafe.Add(a, uint32(cs)+92))
	am = *(*int32)(unsafe.Add(a, uint32(qF)))
	zp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(qF))) = zp
	if am == 0 {
		goto dG
	}
	zq = m.G5
	if am != zq {
		goto dH
	}
dG:
	qG = 0
	if am == qG {
		goto aa
	}
	qH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qH {
		goto aa
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qI
	if qI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	qL = 0
	bE = qL
	bF = qL
	gi = qG
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	Fn12132(m, cs, b+44, b+40, b+36)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qM {
		goto a5
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qN
	if qN != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a5:
	qO = *(*int32)(unsafe.Add(a, uint32(cs)+92))
	d0 = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = gi
	if d0 == 0 {
		goto ab
	}
	qP = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qP {
		goto ab
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qQ
	if qQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ab:
	if bE == 0 {
		goto ac
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qR {
		goto ac
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qS
	if qS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ac:
	if bF == 0 {
		goto ad
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qT {
		goto ad
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qU
	if qU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d2 == 0 {
		goto a6
	}
	zr = *(*int32)(unsafe.Add(a, uint32(d2)+20))
	if zr == bG {
		goto a6
	}
	zs = m.Env.PyException_SetTraceback(m, d2, bG)
	a = m.M
a6:
	d3 = *(*int32)(unsafe.Add(a, uint32(cs)+88))
	*(*int32)(unsafe.Add(a, uint32(cs)+88)) = d2
	if d3 == 0 {
		goto ae
	}
	qV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < qV {
		goto ae
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = qW
	if qW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ae:
	if d1 == 0 {
		goto af
	}
	qX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qX {
		goto af
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qY
	if qY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
af:
	if bG == 0 {
		aA = bB
		goto f
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qZ {
		aA = bB
		goto f
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = q0
	if q0 != 0 {
		aA = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aA = bB
	goto f
a7:
	qu = 0
	by = qu
	bz = qq
	bA = qr
	bB = qs
	bC = qt
	bD = qu
	goto U
i:
	qq = cp
	qr = 0
	qs = cq
	qt = cr
	goto a7
a8:
	zn = m.G5
	qm = *(*int32)(unsafe.Add(a, uint32(zn)))
	if 1073741823 < qm {
		goto dJ
	}
	zo = m.G5
	*(*int32)(unsafe.Add(a, uint32(zo))) = qm + 1
dJ:
	qn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < qn {
		goto a9
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = qo
	if qo != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a9:
	ge = m.G5
	qp = *(*int32)(unsafe.Add(a, uint32(ge)))
	if qp <= 1073741823 {
		goto dK
	}
	bL = ga
	bM = ge
	bN = gb
	bO = gc
	gp = ge
	bP = gd
	goto a0
a1:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[148])))
	sl = m.Env.PyObject_GetOptionalAttr(m, d, sk, b+48)
	a = m.M
	if sl != 0 {
		goto dL
	}
	sm = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(sm)))
	if 1073741823 < gE {
		goto dM
	}
	sn = m.G5
	*(*int32)(unsafe.Add(a, uint32(sn))) = gE + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
dN:
	u7 = m.G5
	if d != u7 {
		goto dO
	}
	u8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[149])))
	u9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if ka == 0 {
		goto dP
	}
	va = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, l1, j9)
	a = m.M
	y = va
dQ:
	kb = m.G5
	kc = 352
	if y != 0 {
		goto dR
	}
	e5 = 0
	e = bb
	f = l2
	g = kb
	h = e5
	i = kc
	j = kb
	k = e5
	l = e5
	goto a
dp:
	if 1073741823 < cC {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cC + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	gB = m.Env.PyObject_VectorcallMethod(m, sh, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gC {
		en = gB
		goto dT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gD
	if gD != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
dU:
	si = *(*int32)(unsafe.Add(a, uint32(b)+92))
	en = si
dT:
	if en != 0 {
		d = en
		goto a1
	}
	bm = 300
	goto dt
b:
	e = 0
	f = l2
	g = d
	h = n
	i = o
	j = p
	k = q
	l = r
	goto a
ba:
	fm = 0
	n = fm
	o = mr
	p = ms
	q = fm
	r = fm
	goto b
d:
	mq = 0
	n = H
	o = I
	p = J
	q = mq
	r = mq
	goto b
q:
	mp = 0
	e = dn
	f = l2
	g = d
	h = do
	i = dp
	j = dq
	k = mp
	l = mp
	goto a
r:
	mo = 0
	e = dj
	f = l2
	g = d
	h = mo
	i = dk
	j = dl
	k = dm
	l = mo
	goto a
s:
	mn = 0
	e = df
	f = l2
	g = d
	h = mn
	i = dg
	j = dh
	k = mn
	l = di
	goto a
ag:
	e = bb
	f = l2
	g = dd
	h = 0
	i = kc
	j = dd
	k = de
	l = de
	goto a
bb:
	dn = bb
	do = 0
	dp = 353
	dq = mm
	goto q
j:
	dn = cc
	do = 0
	dp = cd
	dq = ce
	goto q
t:
	da = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if da == 0 {
		goto ah
	}
	me = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < me {
		goto ah
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mf
	if mf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ah:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mg
	db = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if db == mg {
		goto ai
	}
	mh = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mh {
		goto ai
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mi
	if mi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ai:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mj
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dc == mj {
		goto aj
	}
	mk = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < mk {
		goto aj
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ml
	if ml != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ga = c8
	gb = l2
	gc = d
	gd = c9
	goto a8
c:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c8 = A
	c9 = B
	goto t
g:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	A = bj
	B = bk
	goto c
dL:
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c == 0 {
		cD = 0
		e = bb
		f = l2
		g = d
		h = cD
		i = 318
		j = cD
		k = cD
		l = cD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	so = m.G5
	if c == so {
		goto dN
	}
	gF = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[145])))
	eo = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[151])))
	sq = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, sp, eo, sq)
	a = m.M
	if bQ == 0 {
		goto dV
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gG {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gG + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	aC = bQ
dX:
	su = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[152])))
	sv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if gJ == 0 {
		goto dY
	}
	sw = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, aC, gI)
	a = m.M
	T = sw
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	er = 321
	if T == 0 {
		mr = er
		ms = c
		goto ba
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gK {
		goto bc
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gL
	if gL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	sy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	sz = m.G43
	if sy == sz {
		goto d0
	}
	ao = 0
	cF = ei
	aD = T
	cG = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	gQ = 0
	sA = Fn11940(m, aD, cF, cG, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sA
	if ao == gQ {
		goto al
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gR {
		goto al
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gS
	if gS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	gT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gT {
		goto bd
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gU
	if gU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bd:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	sB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if sB == cH {
		H = cH
		I = er
		J = c
		goto d
	}
	sC = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[149])))
	sD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if gW == 0 {
		goto d1
	}
	sE = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, l1, gV)
	a = m.M
	aE = sE
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE == 0 {
		H = cH
		I = er
		J = c
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gX {
		goto be
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gY
	if gY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gZ {
		goto bf
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g0
	if g0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if cI == aE {
		goto d3
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	sG = m.G1
	eu = 323
	cJ = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cJ == bd {
		H = bd
		I = eu
		J = c
		goto d
	}
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[153])))
	sI = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	sJ = m.G17
	if sI == sJ {
		ap = cJ
		goto d4
	}
	g1 = Fn12131(m, cJ, sH)
	a = m.M
	if g1 == 0 {
		H = bd
		I = eu
		J = c
		goto d
	}
	ap = g1
d4:
	sK = m.G1
	bS = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bS != 0 {
		goto d5
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = g2
d6:
	jM = g3
	jN = 324
d7:
	n = jM
	o = jN
	p = c
	q = 0
	r = ap
	goto b
dV:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto bg
	}
	sr = m.G11
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_GivenExceptionMatches(m, gH, ss)
	a = m.M
	if st != 0 {
		goto d8
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	n = cE
	o = 321
	p = c
	q = cE
	r = cE
	goto b
bg:
	ep = Fn11955(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ep
	if ep != 0 {
		aC = ep
		goto dX
	}
	eq = 0
	n = eq
	o = 321
	p = c
	q = eq
	r = eq
	goto b
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dY:
	sx = m.Env.PyObject_GetAttr(m, aC, gI)
	a = m.M
	T = sx
	goto dZ
d0:
	bc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gM {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gM + 1
d9:
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gN + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	es = 2
	et = b + 48
	gO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gO {
		ao = bR
		cF = et
		aD = bc
		cG = es
		goto ak
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gP
	if gP != 0 {
		ao = bR
		cF = et
		aD = bc
		cG = es
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ao = bR
	cF = et
	aD = bc
	cG = es
	goto ak
d1:
	sF = m.Env.PyObject_GetAttr(m, l1, gV)
	a = m.M
	aE = sF
	goto d2
eb:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jO
	uS = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[149])))
	uT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(uT)+72))
	if jQ == jO {
		goto ec
	}
	uU = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, l1, jP)
	a = m.M
	O = uU
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	b3 = 0
	e3 = 325
	if O == b3 {
		dn = W
		do = b3
		dp = e3
		dq = c
		goto q
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jR {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jR + 1
ee:
	uW = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[154])))
	uX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if jT == 0 {
		goto ef
	}
	uY = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, l1, jS)
	a = m.M
	aO = uY
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	if aO == 0 {
		goto bh
	}
	u0 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[155])))
	u1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(u1)+72))
	if jV == 0 {
		goto eh
	}
	u2 = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, l1, jU)
	a = m.M
	aP = u2
ei:
	if aP == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	u4 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[156])))
	if aQ == 0 {
		e = W
		f = l2
		g = d
		h = b3
		i = e3
		j = c
		k = O
		l = aP
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jW {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jW + 1
ej:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[157])))
	b4 = m.Env.PyObject_VectorcallMethod(m, u6, b, int32(-2147483645), aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	jX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jX {
		goto bi
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jY
	if jY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bi:
	jZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jZ {
		goto bj
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = j0
	if j0 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j1 {
		goto bk
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j2
	if j2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	j3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j3 {
		goto bl
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j4
	if j4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bl:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < j5 {
		goto bm
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = j6
	if j6 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bm:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	if b4 == cX {
		e = W
		f = l2
		g = d
		h = b3
		i = e3
		j = c
		k = cX
		l = cX
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < j7 {
		A = W
		B = c
		goto c
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = j8
	if j8 == 0 {
		bj = W
		bk = c
		bl = b4
		goto g
	}
	A = W
	B = c
	goto c
bn:
	e0 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uL
	uM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	jy = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	uN = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	jA = 25
	jB = 31
	jC = 2
	jD = 7
	b2 = Fn12158(m, b+48, 5, uN+uO+46, jz<<(uint(jA)%32)>>(uint(jB)%32)+int32(uint32(jz)>>(uint(jC)%32))&jD|(jy<<(uint(jA)%32)>>(uint(jB)%32)+int32(uint32(jy)>>(uint(jC)%32))&jD))
	a = m.M
	if b2 == 0 {
		jM = bd
		jN = eu
		goto d7
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jE {
		goto bo
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jF
	if jF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bo:
	jG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jG {
		goto bp
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jH
	if jH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bp:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	uP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = uP
	uQ = m.G6
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	W = Fn11940(m, uR, b+4, -2147483647, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	cW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cW == e1 {
		goto am
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jI {
		goto am
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jJ
	if jJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jK {
		goto bq
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jL
	if jL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bq:
	if W != 0 {
		goto eb
	}
	e2 = 0
	n = e2
	o = 322
	p = c
	q = e2
	r = e2
	goto b
d3:
	sO = m.G31
	if c == sO {
		goto ek
	}
	sP = m.G30
	if c != sP {
		goto el
	}
ek:
	sQ = m.G31
	g7 = base.B2i32(c == sQ)
em:
	if g7 == 0 {
		goto en
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	if d != l1 {
		goto eo
	}
	sR = m.G1
	ew = 330
	cL = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cL == 0 {
		eB = ew
		eC = cK
		goto an
	}
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[153])))
	sT = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	sU = m.G17
	if sT == sU {
		be = cL
		goto ep
	}
	g8 = Fn12131(m, cL, sS)
	a = m.M
	if g8 == 0 {
		eB = ew
		eC = cK
		goto an
	}
	be = g8
ep:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[161])))
	bT = m.Env.PyUnicode_Concat(m, sW, be)
	a = m.M
	if bT != 0 {
		goto eq
	}
	n = be
	o = ew
	p = c
	q = cK
	r = 0
	goto b
d5:
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[153])))
	sM = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	sN = m.G17
	if sM == sN {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
		aN = bS
		goto bn
	}
	ev = Fn12131(m, bS, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ev
	if ev != 0 {
		aN = ev
		goto bn
	}
	g3 = bd
	goto d6
el:
	g4 = 0
	g5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if g4 <= g5 {
		g7 = g5
		goto em
	}
	g6 = 0
	n = g4
	o = 327
	p = c
	q = g6
	r = g6
	goto b
br:
	eZ = 0
	n = eZ
	o = 334
	p = c
	q = eZ
	r = eZ
	goto b
en:
	ug = m.G1
	bY = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if bY != 0 {
		goto er
	}
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iW
	eY = iW
bs:
	jx = 0
	n = eY
	o = 346
	p = c
	q = jx
	r = jx
	goto b
es:
	hJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hJ {
		goto bt
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hK
	if hK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	to = *(*int32)(unsafe.Add(a, uint32(U)+4))
	tp = m.G43
	if to == tp {
		goto et
	}
	aH = U
	cO = -2147483646
	cP = ei
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	tq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tq
	hP = 0
	bW = Fn11940(m, aH, cP, cO, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ == hP {
		goto ap
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hQ {
		goto ap
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hR
	if hR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hS {
		goto bu
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hT
	if hT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bu:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eG
	if bW == eG {
		H = eG
		I = hH
		J = c
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bv:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hW
	tr = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[148])))
	ts = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ts)+76))
	if hY == hW {
		goto eu
	}
	tt = m.G30
	tu = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, d, hX, tt)
	a = m.M
	hZ = tu
ev:
	bX = 0
	if bX <= hZ {
		goto ew
	}
	h0 = 0
	n = bX
	o = 335
	p = c
	q = h0
	r = h0
	goto b
an:
	hI = 0
	n = hI
	o = eB
	p = c
	q = eC
	r = hI
	goto b
eo:
	hB = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[145])))
	eA = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[151])))
	tg = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, tf, eA, tg)
	a = m.M
	if bV == 0 {
		goto ex
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hC {
		ae = bV
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hC + 1
	ae = bV
bw:
	tk = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[162])))
	tl = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(tl)+72))
	if hG == 0 {
		goto ey
	}
	tm = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, ae, hF)
	a = m.M
	U = tm
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	hH = 334
	if U != 0 {
		goto es
	}
	eB = hH
	eC = ae
	goto an
eq:
	g9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g9 {
		goto bx
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ha
	if ha != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	sX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sX
	sY = m.G6
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	hb = 0
	L = Fn11940(m, sZ, b+52, -2147483647, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cM == hb {
		goto aq
	}
	hc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hc {
		goto aq
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hd
	if hd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < he {
		goto by
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hf
	if hf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
by:
	if L == 0 {
		ex = 0
		n = ex
		o = 329
		p = c
		q = ex
		r = ex
		goto b
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hg
	s0 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[149])))
	s1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if hi == hg {
		goto eA
	}
	s2 = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, l1, hh)
	a = m.M
	F = s2
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	bf = 0
	ey = 331
	if F == bf {
		dj = L
		dk = ey
		dl = c
		dm = bf
		goto r
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hj + 1
eC:
	s4 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[154])))
	s5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if hl == 0 {
		goto eD
	}
	s6 = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l1, hk)
	a = m.M
	aq = s6
eE:
	if aq != 0 {
		goto eF
	}
	e = L
	f = l2
	g = d
	h = 0
	i = 332
	j = c
	k = bf
	l = F
	goto a
eA:
	s3 = m.Env.PyObject_GetAttr(m, l1, hh)
	a = m.M
	F = s3
	goto eB
eD:
	s7 = m.Env.PyObject_GetAttr(m, l1, hk)
	a = m.M
	aq = s7
	goto eE
eF:
	s8 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[155])))
	s9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if hn == 0 {
		goto eG
	}
	ta = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, l1, hm)
	a = m.M
	aF = ta
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF != 0 {
		goto eI
	}
	e = L
	f = l2
	g = d
	h = aq
	i = 332
	j = c
	k = bf
	l = F
	goto a
eG:
	tb = m.Env.PyObject_GetAttr(m, l1, hm)
	a = m.M
	aF = tb
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	tc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[156])))
	if aG == 0 {
		e = L
		f = l2
		g = d
		h = aq
		i = ey
		j = c
		k = bf
		l = F
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ho {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ho + 1
eJ:
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[157])))
	bU = m.Env.PyObject_VectorcallMethod(m, te, b+48, int32(-2147483645), aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	hp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hp {
		goto bz
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hq
	if hq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	hr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hr {
		goto bA
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hs
	if hs != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bA:
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ht {
		goto bB
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hu
	if hu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hv {
		goto bC
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hw
	if hw != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bC:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hx {
		goto bD
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = hy
	if hy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bD:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	if bU == cN {
		e = L
		f = l2
		g = d
		h = cN
		i = ey
		j = c
		k = bf
		l = cN
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hz {
		A = L
		B = c
		goto c
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hA
	if hA == 0 {
		bj = L
		bk = c
		bl = bU
		goto g
	}
	A = L
	B = c
	goto c
ex:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto eK
	}
	th = m.G11
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_GivenExceptionMatches(m, hD, ti)
	a = m.M
	if tj == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	hE = Fn11955(m, eA)
	a = m.M
	if hE == 0 {
		goto br
	}
	ae = hE
	goto bw
ey:
	tn = m.Env.PyObject_GetAttr(m, ae, hF)
	a = m.M
	U = tn
	goto ez
et:
	eD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	bg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < hL {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = hL + 1
eL:
	hM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hM {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hM + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	eE = 3
	eF = b + 48
	hN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hN {
		aH = bg
		cO = eE
		cP = eF
		goto ao
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hO
	if hO != 0 {
		aH = bg
		cO = eE
		cP = eF
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aH = bg
	cO = eE
	cP = eF
	goto ao
eu:
	tv = m.G30
	tw = m.Env.PyObject_SetAttr(m, d, hX, tv)
	a = m.M
	hZ = tw
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h1 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h1 + 1
eN:
	tx = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[163])))
	ty = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(ty)+72))
	if h3 == 0 {
		goto eO
	}
	tz = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, l1, h2)
	a = m.M
	eH = tz
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eH
	h4 = 337
	if eH == 0 {
		H = bX
		I = h4
		J = c
		goto d
	}
	tB = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[155])))
	tC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if h6 == 0 {
		goto eQ
	}
	tD = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, l1, h5)
	a = m.M
	aI = tD
eR:
	if aI == 0 {
		H = bX
		I = h4
		J = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	tF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tF
	tG = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[156])))
	if aJ == 0 {
		ig = aI
		goto eS
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h7 + 1
eT:
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[164])))
	h8 = m.Env.PyObject_VectorcallMethod(m, tI, b+48, int32(-2147483646), aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h8
	Fn11915(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < h9 {
		goto bE
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = ia
	if ia != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ib {
		goto bF
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ic
	if ic != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bF:
	id = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < id {
		goto bG
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ie
	if ie != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bG:
	if h8 != 0 {
		goto eU
	}
	ig = 0
eS:
	n = bX
	o = 336
	p = c
	q = ig
	r = 0
	goto b
eO:
	tA = m.Env.PyObject_GetAttr(m, l1, h2)
	a = m.M
	eH = tA
	goto eP
eQ:
	tE = m.Env.PyObject_GetAttr(m, l1, h5)
	a = m.M
	aI = tE
	goto eR
eU:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ih = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < ih {
		goto bH
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ii
	if ii != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bH:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ij
	tJ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[165])))
	tK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	il = *(*int32)(unsafe.Add(a, uint32(tK)+76))
	if il == ij {
		goto eV
	}
	tL = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, l1, ik, d)
	a = m.M
	im = tL
eW:
	eK = 0
	if eK <= im {
		goto eX
	}
	in = 0
	n = eK
	o = 338
	p = c
	q = in
	r = in
	goto b
eV:
	tM = m.Env.PyObject_SetAttr(m, l1, ik, d)
	a = m.M
	im = tM
	goto eW
eX:
	tN = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[166])))
	tO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(tO)+72))
	if ip == 0 {
		goto eY
	}
	tP = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, l1, io)
	a = m.M
	N = tP
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	iq = 339
	if N == 0 {
		H = eK
		I = iq
		J = c
		goto d
	}
	tR = m.G31
	if N == tR {
		goto bI
	}
	tS = m.G30
	if N == tS {
		goto bI
	}
	tT = m.G5
	if N != tT {
		goto e0
	}
bI:
	tU = m.G31
	it = base.B2i32(N == tU)
e1:
	iu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iu {
		goto bJ
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iv
	if iv != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bJ:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eL
	if it == eL {
		c8 = eL
		c9 = c
		goto t
	}
	tV = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[165])))
	tW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if ix == 0 {
		goto e2
	}
	tX = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l1, iw)
	a = m.M
	z = tX
e3:
	iy = 0
	cR = 340
	if z != 0 {
		goto e4
	}
	iz = 0
	n = iz
	o = cR
	p = c
	q = iz
	r = iy
	goto b
eY:
	tQ = m.Env.PyObject_GetAttr(m, l1, io)
	a = m.M
	N = tQ
	goto eZ
e0:
	ir = 0
	is = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if is < ir {
		H = ir
		I = iq
		J = c
		goto d
	}
	it = is
	goto e1
e2:
	tY = m.Env.PyObject_GetAttr(m, l1, iw)
	a = m.M
	z = tY
	goto e3
e4:
	iA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iA + 1
e5:
	tZ = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[167])))
	t0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if iC == 0 {
		goto e6
	}
	t1 = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, l1, iB)
	a = m.M
	cS = t1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	if cS != 0 {
		goto e8
	}
	cT = z
	eN = 341
bK:
	n = cT
	o = eN
	p = c
	q = cT
	r = iy
	goto b
e6:
	t2 = m.Env.PyObject_GetAttr(m, l1, iB)
	a = m.M
	cS = t2
	goto e7
e9:
	t6 = m.G31
	if V == t6 {
		goto bL
	}
	t7 = m.G30
	if V == t7 {
		goto bL
	}
	t8 = m.G5
	if V != t8 {
		goto fa
	}
bL:
	t9 = m.G31
	iO = base.B2i32(V == t9)
fb:
	iP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iP {
		goto bM
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iQ
	if iQ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bM:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	if iO == eO {
		c8 = eO
		c9 = c
		goto t
	}
	ua = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[166])))
	ub = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(ub)+76))
	if iS == 0 {
		goto fc
	}
	uc = m.G30
	ud = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, l1, iR, uc)
	a = m.M
	iT = ud
fd:
	iU = 0
	if iT < iU {
		goto fe
	}
	c8 = 0
	c9 = c
	goto t
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	t3 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	if ar == 0 {
		cT = z
		eN = cR
		goto bK
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iD {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = iD + 1
ff:
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[169])))
	V = m.Env.PyObject_VectorcallMethod(m, t5, b+48, int32(-2147483647), ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	iE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iE {
		goto bN
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iF
	if iF != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bN:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iG = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iG {
		goto bO
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = iH
	if iH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iI {
		goto bP
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iJ
	if iJ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iK {
		goto bQ
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iL
	if iL != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bQ:
	if V != 0 {
		goto e9
	}
	cT = 0
	eN = cR
	goto bK
fa:
	iM = 0
	iN = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if iN < iM {
		H = iM
		I = cR
		J = c
		goto d
	}
	iO = iN
	goto fb
fc:
	ue = m.G30
	uf = m.Env.PyObject_SetAttr(m, l1, iR, ue)
	a = m.M
	iT = uf
	goto fd
fe:
	iV = 0
	n = iU
	o = 342
	p = c
	q = iV
	r = iV
	goto b
er:
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[153])))
	ui = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	uj = m.G17
	if ui != uj {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	aK = bY
fh:
	uk = m.G1
	bZ = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bZ != 0 {
		goto fi
	}
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iX
	eY = iX
	goto bs
bR:
	eY = 0
	goto bs
fg:
	eP = Fn12131(m, bY, uh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eP
	if eP == 0 {
		goto bR
	}
	aK = eP
	goto fh
fi:
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[153])))
	um = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	un = m.G17
	if um != un {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ
	cU = bZ
fk:
	iY = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uo
	up = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = up
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	iZ = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	uq = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ur = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	i1 = 25
	i2 = 31
	i3 = 2
	i4 = 7
	b0 = Fn12158(m, b+48, 4, uq+ur+51, i0<<(uint(i1)%32)>>(uint(i2)%32)+int32(uint32(i0)>>(uint(i3)%32))&i4|(iZ<<(uint(i1)%32)>>(uint(i2)%32)+int32(uint32(iZ)>>(uint(i3)%32))&i4))
	a = m.M
	if b0 != 0 {
		goto fl
	}
	eR = 0
	n = eR
	o = 345
	p = c
	q = eR
	r = eR
	goto b
fj:
	eQ = Fn12131(m, bZ, ul)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eQ
	if eQ == 0 {
		goto bR
	}
	cU = eQ
	goto fk
fl:
	i5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < i5 {
		goto bS
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = i6
	if i6 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < i7 {
		goto bT
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = i8
	if i8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bT:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	us = m.G6
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	af = Fn11940(m, ut, b+4, -2147483647, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	i9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i9 {
		goto bU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ja
	if ja != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bU:
	if af == 0 {
		eU = 0
		n = eU
		o = 344
		p = c
		q = eU
		r = eU
		goto b
	}
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jb
	uu = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[149])))
	uv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(uv)+72))
	if jd == jb {
		goto fm
	}
	uw = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, l1, jc)
	a = m.M
	x = uw
fn:
	cV = 0
	je = 347
	if x == cV {
		df = af
		dg = je
		dh = c
		di = cV
		goto s
	}
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
fo:
	uy = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[154])))
	uz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(uz)+72))
	if jh == 0 {
		goto fp
	}
	uA = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l1, jg)
	a = m.M
	eV = uA
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eV
	if eV == 0 {
		goto bV
	}
	uC = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[155])))
	uD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(uD)+72))
	if jj == 0 {
		goto fr
	}
	uE = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, l1, ji)
	a = m.M
	aL = uE
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	if aL == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	uG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uG
	uH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[156])))
	if aM == 0 {
		eX = x
		goto ft
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jk {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jk + 1
fu:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[157])))
	b1 = m.Env.PyObject_VectorcallMethod(m, uJ, b, int32(-2147483645), aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto bW
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jm
	if jm != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bW:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jn = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < jn {
		goto bX
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = jo
	if jo != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto bY
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jr {
		goto bZ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = js
	if js != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bZ:
	jt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jt {
		goto b0
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ju
	if ju != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b0:
	if b1 != 0 {
		goto fv
	}
	eX = 0
ft:
	e = af
	f = l2
	g = d
	h = eX
	i = je
	j = c
	k = eX
	l = cV
	goto a
fm:
	ux = m.Env.PyObject_GetAttr(m, l1, jc)
	a = m.M
	x = ux
	goto fn
fp:
	uB = m.Env.PyObject_GetAttr(m, l1, jg)
	a = m.M
	eV = uB
	goto fq
bV:
	e = af
	f = l2
	g = d
	h = x
	i = 348
	j = c
	k = x
	l = cV
	goto a
fr:
	uF = m.Env.PyObject_GetAttr(m, l1, ji)
	a = m.M
	aL = uF
	goto fs
fv:
	jv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jv {
		A = af
		B = c
		goto c
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jw
	if jw == 0 {
		bj = af
		bk = c
		bl = b1
		goto g
	}
	A = af
	B = c
	goto c
ec:
	uV = m.Env.PyObject_GetAttr(m, l1, jP)
	a = m.M
	O = uV
	goto ed
ef:
	uZ = m.Env.PyObject_GetAttr(m, l1, jS)
	a = m.M
	aO = uZ
	goto eg
bh:
	e = W
	f = l2
	g = d
	h = b3
	i = 326
	j = c
	k = O
	l = 0
	goto a
eh:
	u3 = m.Env.PyObject_GetAttr(m, l1, jU)
	a = m.M
	aP = u3
	goto ei
dO:
	kx = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[145])))
	e8 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[172])))
	vs = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, vr, e8, vs)
	a = m.M
	if b6 == 0 {
		goto fw
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ky {
		ag = b6
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ky + 1
	ag = b6
b1:
	vy = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[173])))
	vz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(vz)+72))
	if kC == 0 {
		goto fx
	}
	vA = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, ag, kB)
	a = m.M
	e9 = vA
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	vC = m.G5
	fa = 353
	if e9 == 0 {
		dn = bb
		do = ag
		dp = fa
		dq = vC
		goto q
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kD {
		goto b2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kE
	if kE != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b2:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	vD = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	vE = m.G43
	if vD != vE {
		as = 0
		cZ = -2147483647
		c0 = ei
		goto ar
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kF {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kF + 1
fz:
	kG = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < kG {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = kG + 1
fA:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fc
	fe = 2
	ff = b + 48
	kH = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kH {
		as = b7
		cZ = fe
		c0 = ff
		goto ar
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = kI
	if kI != 0 {
		as = b7
		cZ = fe
		c0 = ff
		goto ar
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	as = b7
	cZ = fe
	c0 = ff
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	vF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kJ = 0
	X = Fn11940(m, vF, c0, cZ, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if as == kJ {
		goto as
	}
	kK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kK {
		goto as
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kL
	if kL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kM = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < kM {
		goto b3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = kN
	if kN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b3:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	vG = m.G5
	if X == fh {
		H = fh
		I = fa
		J = vG
		goto d
	}
	vH = m.G31
	if X == vH {
		goto b4
	}
	vI = m.G30
	if X == vI {
		goto b4
	}
	vJ = m.G5
	if X != vJ {
		goto fB
	}
b4:
	vK = m.G31
	kQ = base.B2i32(X == vK)
fC:
	kR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kR {
		goto b5
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kS
	if kS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b5:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if kQ == P {
		goto fD
	}
	vM = m.G1
	c1 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[153])))
	vO = m.G5
	c2 = 357
	if c1 == 0 {
		cc = P
		cd = c2
		ce = vO
		goto j
	}
	vP = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	vQ = m.G17
	if vP == vQ {
		Y = c1
		goto fE
	}
	vR = m.G5
	kT = Fn12131(m, c1, vN)
	a = m.M
	if kT == 0 {
		cc = P
		cd = c2
		ce = vR
		goto j
	}
	Y = kT
fE:
	vS = m.G1
	c3 = m.Env.PyObject_Repr(m, d)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[153])))
	vU = m.G5
	if c3 == 0 {
		df = P
		dg = c2
		dh = vU
		di = Y
		goto s
	}
	vV = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vW = m.G17
	if vV == vW {
		at = c3
		goto fF
	}
	vX = m.G5
	kU = Fn12131(m, c3, vT)
	a = m.M
	if kU == 0 {
		df = P
		dg = c2
		dh = vX
		di = Y
		goto s
	}
	at = kU
fF:
	kV = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vY
	vZ = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	kW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	v0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(at)+16))
	kY = 25
	kZ = 31
	k0 = 2
	k1 = 7
	bh = Fn12158(m, b+48, 4, v0+v1+65, kX<<(uint(kY)%32)>>(uint(kZ)%32)+int32(uint32(kX)>>(uint(k0)%32))&k1|(kW<<(uint(kY)%32)>>(uint(kZ)%32)+int32(uint32(kW)>>(uint(k0)%32))&k1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	v2 = m.G5
	if bh != 0 {
		goto fG
	}
	e = P
	f = l2
	g = d
	h = at
	i = 356
	j = v2
	k = 0
	l = Y
	goto a
dP:
	vb = m.Env.PyObject_GetAttr(m, l1, j9)
	a = m.M
	y = vb
	goto dQ
dR:
	kd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kd {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kd + 1
fH:
	vc = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[154])))
	vd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(vd)+72))
	if kf == 0 {
		goto fI
	}
	ve = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l1, ke)
	a = m.M
	aR = ve
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	vg = m.G5
	if aR == 0 {
		dd = vg
		de = y
		goto ag
	}
	vh = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[155])))
	vi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if kh == 0 {
		goto fK
	}
	vj = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, l1, kg)
	a = m.M
	cY = vj
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	vl = m.G5
	if cY == 0 {
		dd = vl
		de = y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	vm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[156])))
	if aS == 0 {
		kt = y
		goto fM
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ki {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ki + 1
fN:
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[157])))
	b5 = m.Env.PyObject_VectorcallMethod(m, vo, b+48, int32(-2147483646), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	kj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kj {
		goto b6
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kk
	if kk != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b6:
	kl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kl {
		goto b7
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = km
	if km != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kn {
		goto b8
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = ko
	if ko != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	kp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kp {
		goto b9
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kq
	if kq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
b9:
	kr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kr {
		goto ca
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ks
	if ks != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ca:
	if b5 != 0 {
		goto fO
	}
	kt = 0
fM:
	vp = m.G5
	dd = vp
	de = kt
	goto ag
fI:
	vf = m.Env.PyObject_GetAttr(m, l1, ke)
	a = m.M
	aR = vf
	goto fJ
fK:
	vk = m.Env.PyObject_GetAttr(m, l1, kg)
	a = m.M
	cY = vk
	goto fL
fO:
	ku = *(*int32)(unsafe.Add(a, uint32(b5)))
	vq = m.G5
	if 1073741823 < ku {
		A = 0
		B = vq
		goto c
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kv
	e7 = 0
	kw = m.G5
	if kv == e7 {
		bj = e7
		bk = kw
		bl = b5
		goto g
	}
	A = e7
	B = kw
	goto c
fw:
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz == 0 {
		goto fP
	}
	vt = m.G11
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = m.G5
	vw = m.Env.PyErr_GivenExceptionMatches(m, kz, vu)
	a = m.M
	if vw == 0 {
		mm = vv
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fP:
	vx = m.G5
	kA = Fn11955(m, e8)
	a = m.M
	if kA == 0 {
		mm = vx
		goto bb
	}
	ag = kA
	goto b1
fx:
	vB = m.Env.PyObject_GetAttr(m, ag, kB)
	a = m.M
	e9 = vB
	goto fy
fB:
	kO = 0
	kP = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	vL = m.G5
	if kP < kO {
		H = kO
		I = fa
		J = vL
		goto d
	}
	kQ = kP
	goto fC
fD:
	wr = m.G1
	c5 = m.Env.PyObject_Repr(m, d)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[153])))
	wt = m.G5
	c6 = 362
	if c5 == 0 {
		cc = P
		cd = c6
		ce = wt
		goto j
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	wv = m.G17
	if wu == wv {
		bi = c5
		goto fQ
	}
	ww = m.G5
	lC = Fn12131(m, c5, ws)
	a = m.M
	if lC == 0 {
		cc = P
		cd = c6
		ce = ww
		goto j
	}
	bi = lC
fQ:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[175])))
	wz = m.G5
	ca = m.Env.PyUnicode_Concat(m, wy, bi)
	a = m.M
	if ca == 0 {
		dj = P
		dk = c6
		dl = wz
		dm = bi
		goto r
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lD {
		goto cb
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lE
	if lE != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	wA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wA
	wB = m.G6
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	lF = 0
	ab = Fn11940(m, wC, b+52, -2147483647, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c7 == lF {
		goto at
	}
	lG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lG {
		goto at
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lH
	if lH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lI {
		goto cc
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lJ
	if lJ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cc:
	wD = m.G5
	if ab == 0 {
		mr = c6
		ms = wD
		goto ba
	}
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lK
	wE = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[149])))
	wF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(wF)+72))
	if lM == lK {
		goto fR
	}
	wG = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, l1, lL)
	a = m.M
	G = wG
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	wI = m.G5
	lN = 363
	if G == 0 {
		cc = ab
		cd = lN
		ce = wI
		goto j
	}
	lO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lO {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = lO + 1
fT:
	wJ = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[154])))
	wK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if lQ == 0 {
		goto fU
	}
	wL = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l1, lP)
	a = m.M
	av = wL
fV:
	wN = m.G5
	if av != 0 {
		goto fW
	}
	df = ab
	dg = 364
	dh = wN
	di = G
	goto s
fG:
	k2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < k2 {
		goto cd
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = k3
	if k3 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cd:
	k4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < k4 {
		goto ce
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = k5
	if k5 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = v3
	v4 = m.G6
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	k6 = 0
	Z = Fn11940(m, v5, b+4, -2147483647, k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 == k6 {
		goto au
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < k7 {
		goto au
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = k8
	if k8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < k9 {
		goto cf
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = la
	if la != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cf:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lb
	v6 = m.G5
	if Z == 0 {
		lc = 0
		n = lb
		o = 355
		p = v6
		q = lc
		r = lc
		goto b
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ld
	v7 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[149])))
	v8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(v8)+72))
	if lf == ld {
		goto fX
	}
	v9 = m.T0[lf].(func(*base.Module, int32, int32) int32)(m, l1, le)
	a = m.M
	aa = v9
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	wb = m.G5
	b8 = 0
	lg = 358
	if aa == b8 {
		dj = Z
		dk = lg
		dl = wb
		dm = b8
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	lh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lh {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = lh + 1
fZ:
	wc = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[154])))
	wd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(wd)+72))
	if lj == 0 {
		goto f0
	}
	we = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, l1, li)
	a = m.M
	au = we
f1:
	wg = m.G5
	if au != 0 {
		goto f2
	}
	dj = Z
	dk = 359
	dl = wg
	dm = b8
	goto r
fX:
	wa = m.Env.PyObject_GetAttr(m, l1, le)
	a = m.M
	aa = wa
	goto fY
f0:
	wf = m.Env.PyObject_GetAttr(m, l1, li)
	a = m.M
	au = wf
	goto f1
f2:
	wh = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[155])))
	wi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(wi)+72))
	if ll == 0 {
		goto f3
	}
	wj = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, l1, lk)
	a = m.M
	aT = wj
f4:
	wl = m.G5
	if aT != 0 {
		goto f5
	}
	e = Z
	f = l2
	g = d
	h = au
	i = 359
	j = wl
	k = b8
	l = 0
	goto a
f3:
	wk = m.Env.PyObject_GetAttr(m, l1, lk)
	a = m.M
	aT = wk
	goto f4
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	wm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[156])))
	if aU == 0 {
		lx = au
		ly = aT
		goto f6
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lm {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = lm + 1
f7:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[157])))
	b9 = m.Env.PyObject_VectorcallMethod(m, wo, b, int32(-2147483645), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	ln = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ln {
		goto cg
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lo
	if lo != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lp {
		goto ch
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lq
	if lq != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ch:
	lr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lr {
		goto ci
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ls
	if ls != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ci:
	lt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lt {
		goto cj
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lu
	if lu != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cj:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lv = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lv {
		goto ck
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = lw
	if lw != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
ck:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fj
	if b9 != 0 {
		goto f8
	}
	lx = fj
	ly = fj
f6:
	wp = m.G5
	e = Z
	f = l2
	g = d
	h = lx
	i = lg
	j = wp
	k = b8
	l = ly
	goto a
f8:
	lz = *(*int32)(unsafe.Add(a, uint32(b9)))
	wq = m.G5
	if 1073741823 < lz {
		A = Z
		B = wq
		goto c
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lA
	lB = m.G5
	if lA == 0 {
		bj = Z
		bk = lB
		bl = b9
		goto g
	}
	A = Z
	B = lB
	goto c
fR:
	wH = m.Env.PyObject_GetAttr(m, l1, lL)
	a = m.M
	G = wH
	goto fS
fU:
	wM = m.Env.PyObject_GetAttr(m, l1, lP)
	a = m.M
	av = wM
	goto fV
fW:
	wO = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[155])))
	wP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(wP)+72))
	if lS == 0 {
		goto f9
	}
	wQ = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, l1, lR)
	a = m.M
	aV = wQ
ga:
	wS = m.G5
	if aV != 0 {
		goto gb
	}
	e = ab
	f = l2
	g = d
	h = 0
	i = 364
	j = wS
	k = av
	l = G
	goto a
f9:
	wR = m.Env.PyObject_GetAttr(m, l1, lR)
	a = m.M
	aV = wR
	goto ga
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	wT = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	if aw == 0 {
		l8 = aV
		l9 = av
		ma = G
		goto gc
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lT {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = lT + 1
gd:
	wU = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[157])))
	cb = m.Env.PyObject_VectorcallMethod(m, wV, b+48, int32(-2147483645), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	lU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lU {
		goto cl
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lV
	if lV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cl:
	lW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lW {
		goto cm
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lX
	if lX != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cm:
	lY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lY {
		goto cn
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lZ
	if lZ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cn:
	l3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < l3 {
		goto co
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = l4
	if l4 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
co:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	fk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < l6 {
		goto cp
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = l7
	if l7 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
cp:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fl
	if cb != 0 {
		goto ge
	}
	l8 = l5
	l9 = fl
	ma = fl
gc:
	wW = m.G5
	e = ab
	f = l2
	g = d
	h = l8
	i = lN
	j = wW
	k = l9
	l = ma
	goto a
ge:
	mb = *(*int32)(unsafe.Add(a, uint32(cb)))
	wX = m.G5
	if 1073741823 < mb {
		A = ab
		B = wX
		goto c
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mc
	md = m.G5
	if mc != 0 {
		A = ab
		B = md
		goto c
	}
	bj = ab
	bk = md
	bl = cb
	goto g
h:
	qd = *(*int32)(unsafe.Add(a, uint32(w)+92))
	dX = *(*int32)(unsafe.Add(a, uint32(qd)))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(qd))) = zm
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qe
	dY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dX == qe {
		goto av
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < qf {
		goto av
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = qg
	if qg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
av:
	if dZ == 0 {
		goto aw
	}
	qh = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < qh {
		goto aw
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = qi
	if qi != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aw:
	qj = 0
	if dY == qj {
		goto ax
	}
	qk = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < qk {
		goto ax
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ql
	if ql != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ax:
	f9 = 0
	ga = qj
	gb = f9
	gc = f9
	gd = f9
	goto a8
k:
	p3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < p3 {
		goto cq
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = p4
	if p4 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cq:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dU == 0 {
		goto ay
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < p5 {
		goto ay
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = p6
	if p6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ay:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p7
	dV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dV == p7 {
		goto az
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < p8 {
		goto az
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = p9
	if p9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
az:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qa
	dW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dW == qa {
		goto h
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < qb {
		goto h
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = qc
	if qc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto h
cr:
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
	goto k
gf:
	p0 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < p0 {
		goto k
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = p1
	if p1 != 0 {
		goto k
	}
	p2 = dT
	goto cr
aA:
	pZ = 0
	cp = pZ
	cq = f8
	cr = pZ
	goto i
cs:
	pe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pe {
		goto ct
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pf
	if pf != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ct:
	if pd == 0 {
		goto gg
	}
	yN = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[166])))
	yO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(yO)+76))
	if ph == 0 {
		goto gh
	}
	yP = m.G30
	yQ = m.T0[ph].(func(*base.Module, int32, int32, int32) int32)(m, l1, pg, yP)
	a = m.M
	pi = yQ
gi:
	f3 = 0
	if f3 <= pi {
		goto gj
	}
	cp = 0
	cq = 304
	cr = f3
	goto i
du:
	aW = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(wY)))
	if aW == ax {
		goto aB
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(wZ)+84))
	if mv&67108864 == 0 {
		goto gk
	}
	w0 = Fn11960(m, aW, ax)
	a = m.M
	fq = w0
cu:
	if fq == 0 {
		goto aC
	}
aB:
	mA = m.G1
	Fn11952(m, mA+11557, bm, mA+1743)
	a = m.M
	Fn12132(m, w, b+72, b+92, b+76)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mB = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mB {
		ac = fr
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = mB + 1
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = w8
gl:
	mC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mC {
		goto cv
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = mD
	if mD != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cv:
	w9 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[166])))
	xa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(xa)+72))
	if mF == 0 {
		goto gm
	}
	xb = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, l1, mE)
	a = m.M
	Q = xb
gn:
	mG = 302
	if Q == 0 {
		f8 = mG
		goto aA
	}
	xd = m.G31
	if Q == xd {
		goto cw
	}
	xe = m.G30
	if Q == xe {
		goto cw
	}
	xf = m.G5
	if Q != xf {
		goto gp
	}
cw:
	xg = m.G31
	pd = base.B2i32(Q == xg)
	goto cs
aC:
	ds = *(*int32)(unsafe.Add(a, uint32(w)+88))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	if ds != 0 {
		goto gq
	}
	mJ = 0
	ad = mJ
	s = mJ
	goto p
gk:
	w1 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+84))
	if -1 < w2 {
		goto u
	}
	if -1 < mv {
		goto u
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if w3&1073741824 == 0 {
		goto u
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if w4&64 == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if fn == 0 {
		goto gr
	}
	mw = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if mw < 1 {
		goto aC
	}
	fo = fn + 16
	mx = mw
gs:
	w5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if w5 == ax {
		goto aB
	}
	my = mx + -1
	if my == 0 {
		goto aC
	}
	fo = fo + 4
	mx = my
	goto gs
u:
	w7 = m.Env.PyErr_GivenExceptionMatches(m, aW, ax)
	a = m.M
	fq = w7
	goto cu
gr:
	fp = aW
gt:
	if fp == 0 {
		goto gu
	}
	mz = *(*int32)(unsafe.Add(a, uint32(fp)+128))
	if mz != ax {
		fp = mz
		goto gt
	}
	goto aB
gu:
	w6 = m.G14
	fq = base.B2i32(ax == w6)
	goto cu
gm:
	xc = m.Env.PyObject_GetAttr(m, l1, mE)
	a = m.M
	Q = xc
	goto gn
gp:
	mH = 0
	mI = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if mH <= mI {
		pd = mI
		goto cs
	}
	qq = mH
	qr = Q
	qs = mG
	qt = 0
	goto a7
gq:
	bn = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	mK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mK {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = mK + 1
gv:
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	if bo == 0 {
		ad = 0
		s = bn
		goto p
	}
	mL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mL {
		ad = bo
		s = bn
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = mL + 1
	ad = bo
	s = bn
	goto p
cx:
	pa = o8
	pb = o9
	pc = 0
	goto dz
cy:
	o8 = 0
	o9 = 308
	goto cx
dv:
	mO = m.Env.PyErr_Occurred(m)
	a = m.M
	if mO == 0 {
		goto gw
	}
	xj = m.G11
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_GivenExceptionMatches(m, mO, xk)
	a = m.M
	if xl == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gw:
	mP = Fn11955(m, ft)
	a = m.M
	if mP == 0 {
		goto cy
	}
	ah = mP
	goto a2
dw:
	xp = m.Env.PyObject_GetAttr(m, ah, mQ)
	a = m.M
	u = xp
	goto dx
dy:
	mS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mS {
		goto cz
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mT
	if mT != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cz:
	if s == u {
		du = 1
		goto aD
	}
	xq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+84))
	if -1 < xr {
		goto aE
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if xs&64 == 0 {
		goto aE
	}
	xt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(xt)+84))
	if -1 < mU {
		goto cA
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if xu&64 == 0 {
		goto cA
	}
	mV = 1
	if s == u {
		cg = mV
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if fu == 0 {
		goto gx
	}
	mW = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if 1 <= mW {
		goto gy
	}
	m0 = 0
gz:
	du = m0
aD:
	m8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < m8 {
		goto cB
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = m9
	if m9 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cB:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dv == 0 {
		goto cC
	}
	xD = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if xD == ad {
		goto cC
	}
	xE = m.Env.PyException_SetTraceback(m, dv, ad)
	a = m.M
cC:
	dw = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = dv
	if dw == 0 {
		goto aF
	}
	na = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < na {
		goto aF
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = nb
	if nb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aF:
	if s == 0 {
		goto aG
	}
	nc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nc {
		goto aG
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nd
	if nd != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	if ad == 0 {
		goto aH
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ne {
		goto aH
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nf
	if nf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ci
	if du == ci {
		goto gA
	}
	ng = m.G1
	Fn11952(m, ng+11557, bm, ng+1743)
	a = m.M
	Fn12132(m, w, b+72, b+92, b+76)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nh = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < nh {
		ai = fF
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = nh + 1
	xF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = xF
gB:
	ni = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ni {
		goto cD
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nj
	if nj != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cD:
	xG = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[176])))
	xH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(xH)+76))
	if nl == 0 {
		goto gC
	}
	xI = m.T0[nl].(func(*base.Module, int32, int32, int32) int32)(m, l1, nk, ai)
	a = m.M
	nm = xI
gD:
	if 0 <= nm {
		goto gE
	}
	dJ = 310
aI:
	cn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	al = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(oL))) = oM
	if al == oM {
		goto gF
	}
	yK = m.G5
	if al != yK {
		goto gG
	}
gF:
	oN = 0
	if al == oN {
		goto aJ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oO {
		goto aJ
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oP
	if oP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	oS = 0
	bu = oS
	bv = oS
	f2 = oN
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	Fn12132(m, cn, b+24, b+28, b+32)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oT {
		goto cE
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oU
	if oU != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cE:
	oV = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	dK = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = f2
	if dK == 0 {
		goto aK
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oW {
		goto aK
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = oX
	if oX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aK:
	if bu == 0 {
		goto aL
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oY {
		goto aL
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oZ
	if oZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aL:
	if bv == 0 {
		goto aM
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < o0 {
		goto aM
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = o1
	if o1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dM == 0 {
		goto cF
	}
	yL = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if yL == bw {
		goto cF
	}
	yM = m.Env.PyException_SetTraceback(m, dM, bw)
	a = m.M
cF:
	dN = *(*int32)(unsafe.Add(a, uint32(cn)+88))
	*(*int32)(unsafe.Add(a, uint32(cn)+88)) = dM
	if dN == 0 {
		goto aN
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < o2 {
		goto aN
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = o3
	if o3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
aN:
	if dL == 0 {
		goto aO
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < o4 {
		goto aO
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = o5
	if o5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aO:
	if bw == 0 {
		goto aP
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < o6 {
		goto aP
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = o7
	if o7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aP:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	gj = a2
	gk = dJ
	goto T
aE:
	xC = m.Env.PyErr_GivenExceptionMatches(m, s, u)
	a = m.M
	du = xC
	goto aD
cA:
	if mU&67108864 == 0 {
		goto aE
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= fy {
		goto gI
	}
	fE = 0
cG:
	du = fE
	goto aD
l:
	m0 = cg
	goto gz
gx:
	fx = s
gJ:
	if fx == 0 {
		goto gK
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(fx)+128))
	if mZ != u {
		fx = mZ
		goto gJ
	}
	cg = mV
	goto l
gy:
	fv = fu + 16
	fw = mW + -1
gL:
	mX = *(*int32)(unsafe.Add(a, uint32(fv)))
	mY = base.B2i32(mX == u)
	if mX == u {
		cg = mY
		goto l
	}
	if fw != 0 {
		fv = fv + 4
		fw = fw + -1
		goto gL
	}
	cg = mY
	goto l
gK:
	xv = m.G14
	cg = base.B2i32(u == xv)
	goto l
gI:
	fz = u + 16
	m1 = fy
gM:
	xw = *(*int32)(unsafe.Add(a, uint32(fz)))
	if s == xw {
		goto gN
	}
	m2 = m1 + -1
	if m2 != 0 {
		fz = fz + 4
		m1 = m2
		goto gM
	}
	fA = 0
gO:
	bp = *(*int32)(unsafe.Add(a, uint32(u+16+fA<<2)))
	xx = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+84))
	if -1 < xy {
		goto m
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+87)))
	if xz&64 == 0 {
		goto m
	}
	dt = 1
	if s == bp {
		ch = dt
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if fB == 0 {
		goto gP
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if m3 < 1 {
		goto m
	}
	fC = fB + 16
	m4 = m3
gQ:
	xA = *(*int32)(unsafe.Add(a, uint32(fC)))
	if xA == bp {
		ch = dt
		goto n
	}
	m5 = m4 + -1
	if m5 == 0 {
		goto m
	}
	fC = fC + 4
	m4 = m5
	goto gQ
gN:
	fE = 1
	goto cG
n:
	fE = ch
	goto cG
gR:
	ch = 0
	goto n
m:
	m7 = fA + 1
	if m7 != fy {
		fA = m7
		goto gO
	}
	goto gR
gP:
	fD = s
gS:
	if fD == 0 {
		goto gT
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(fD)+128))
	if m6 != bp {
		fD = m6
		goto gS
	}
	ch = dt
	goto n
gT:
	xB = m.G14
	if bp == xB {
		ch = dt
		goto n
	}
	goto m
gA:
	nG = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if nG == 0 {
		v = ci
		goto gU
	}
	xX = *(*int32)(unsafe.Add(a, uint32(nG)+4))
	v = xX
gU:
	xY = m.G76
	aY = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = m.G75
	if v == aY {
		goto aQ
	}
	S = *(*int32)(unsafe.Add(a, uint32(xZ)))
	if v == S {
		goto aQ
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+84))
	if -1 < x1 {
		goto cH
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if x2&64 == 0 {
		goto cH
	}
	if aY == 0 {
		goto gV
	}
	cj = 1
	if v == aY {
		K = cj
		goto e
	}
	if v == S {
		K = cj
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if fI != 0 {
		goto gW
	}
	fJ = v
gX:
	if fJ == 0 {
		goto gY
	}
	nH = *(*int32)(unsafe.Add(a, uint32(fJ)+128))
	if nH != aY {
		fJ = nH
		goto gX
	}
	K = cj
e:
	dz = K
aR:
	nQ = dz
gZ:
	if nQ == 0 {
		goto g0
	}
aQ:
	nR = m.G1
	Fn11952(m, nR+11557, bm, nR+1743)
	a = m.M
	Fn12132(m, w, b+76, b+92, b+72)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nS = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < nS {
		ck = fS
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = nS + 1
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ck = x8
g1:
	nT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nT {
		goto cI
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nU
	if nU != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cI:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != 0 {
		goto g2
	}
	x9 = m.G1
	ya = m.G6
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	m.Env.PyErr_SetString(m, yb, x9+55529)
	a = m.M
	a0 = 313
aS:
	cl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(cl)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(n8)))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(n8))) = fV
	if ak == fV {
		goto g3
	}
	yn = m.G5
	if ak != yn {
		goto g4
	}
g3:
	if ak == 0 {
		goto aT
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n9 {
		goto aT
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oa
	if oa != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	ov = 0
	fZ = fV
	br = ov
	bs = ov
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	Fn12132(m, cl, b+44, b+40, b+36)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ow {
		goto cJ
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ox
	if ox != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cJ:
	oy = *(*int32)(unsafe.Add(a, uint32(cl)+92))
	dF = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = fZ
	if dF == 0 {
		goto aU
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < oz {
		goto aU
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = oA
	if oA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aU:
	if bs == 0 {
		goto aV
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oB {
		goto aV
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oC
	if oC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aV:
	if br == 0 {
		goto aW
	}
	oD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oD {
		goto aW
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oE
	if oE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dH == 0 {
		goto cK
	}
	yI = *(*int32)(unsafe.Add(a, uint32(dH)+20))
	if yI == bt {
		goto cK
	}
	yJ = m.Env.PyException_SetTraceback(m, dH, bt)
	a = m.M
cK:
	dI = *(*int32)(unsafe.Add(a, uint32(cl)+88))
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = dH
	if dI == 0 {
		goto aX
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < oF {
		goto aX
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = oG
	if oG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aX:
	if dG == 0 {
		goto aY
	}
	oH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < oH {
		goto aY
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oI
	if oI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aY:
	if bt == 0 {
		aA = a0
		goto f
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oJ {
		aA = a0
		goto f
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oK
	if oK != 0 {
		aA = a0
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aA = a0
	goto f
gC:
	xJ = m.Env.PyObject_SetAttr(m, l1, nk, ai)
	a = m.M
	nm = xJ
	goto gD
gE:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aX == 0 {
		xK = m.G1
		xL = m.G6
		xM = *(*int32)(unsafe.Add(a, uint32(xL)))
		m.Env.PyErr_SetString(m, xM, xK+55529)
		a = m.M
		dJ = 311
		goto aI
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nn {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = nn + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	no = b + 52
	np = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[177])))
	fG = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[178])))
	if fG != xN {
		goto g7
	}
	nq = 24
g8:
	nr = *(*int32)(unsafe.Add(a, uint32(dx+nq)))
	if nr == 0 {
		goto cL
	}
	xQ = m.T0[nr].(func(*base.Module, int32, int32, int32, int32) int32)(m, dx, no, -2147483646, 0)
	a = m.M
	R = xQ
g9:
	ns = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ns {
		goto cM
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nt
	if nt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cM:
	nu = 311
	if R == 0 {
		dJ = nu
		goto aI
	}
	nv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nv {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = nv + 1
ha:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nw
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	dy = m.Env.PyObject_VectorcallMethod(m, xT, b+48, int32(-2147483647), nw)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nx {
		goto aZ
	}
	fH = nx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fH
	if fH != 0 {
		nz = fH
		goto hb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ny {
		goto aZ
	}
	nz = ny
hb:
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nA
	if nA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	if dy == 0 {
		dJ = nu
		goto aI
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nB {
		goto cN
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nC
	if nC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cN:
	nD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < nD {
		goto cO
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nE
	if nE != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cO:
	xU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11915(m, xU)
	a = m.M
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nF
	xV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11915(m, xV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nF
	xW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11915(m, xW)
	a = m.M
	goto h
cL:
	xR = m.Env.PyObject_VectorcallDict(m, dx, no, int32(-2147483646), int32(0))
	a = m.M
	R = xR
	goto g9
g7:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+85)))
	if xO&8 == 0 {
		goto cL
	}
	xP = *(*int32)(unsafe.Add(a, uint32(fG)+28))
	nq = xP
	goto g8
g0:
	yo = m.G70
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = Fn11949(m, w, yp)
	a = m.M
	if yq != 0 {
		goto hc
	}
	o8 = 0
	o9 = bm
	goto cx
cH:
	x6 = m.Env.PyErr_GivenExceptionMatches(m, v, aY)
	a = m.M
	if x6 != 0 {
		goto aQ
	}
	x7 = m.Env.PyErr_GivenExceptionMatches(m, v, S)
	a = m.M
	nQ = x7
	goto gZ
gV:
	nL = 1
	if v == S {
		K = nL
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if fO == 0 {
		goto hd
	}
	nM = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if 1 <= nM {
		goto he
	}
	dz = 0
	goto aR
gY:
	x3 = m.G14
	if aY == x3 {
		K = cj
		goto e
	}
	fN = v
hf:
	if fN == 0 {
		goto hg
	}
	nK = *(*int32)(unsafe.Add(a, uint32(fN)+128))
	if nK != S {
		fN = nK
		goto hf
	}
	K = cj
	goto e
gW:
	nI = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	if !(1 <= nI) {
		dz = 0
		goto aR
	}
	fK = fI + 16
	fL = nI + -1
hh:
	nJ = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = base.B2i32(nJ == aY) | base.B2i32(nJ == S)
	if fM != 0 {
		K = fM
		goto e
	}
	if fL != 0 {
		fK = fK + 4
		fL = fL + -1
		goto hh
	}
	K = fM
	goto e
hg:
	x4 = m.G14
	dz = base.B2i32(S == x4)
	goto aR
hd:
	fR = v
hi:
	if fR == 0 {
		goto hj
	}
	nP = *(*int32)(unsafe.Add(a, uint32(fR)+128))
	if nP != S {
		fR = nP
		goto hi
	}
	K = nL
	goto e
he:
	fP = fO + 16
	fQ = nM + -1
hk:
	nN = *(*int32)(unsafe.Add(a, uint32(fP)))
	nO = base.B2i32(nN == S)
	if nN == S {
		K = nO
		goto e
	}
	if fQ != 0 {
		fP = fP + 4
		fQ = fQ + -1
		goto hk
	}
	K = nO
	goto e
hj:
	x5 = m.G14
	K = base.B2i32(S == x5)
	goto e
g2:
	nV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nV {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nV + 1
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nW = b + 52
	nX = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[177])))
	fT = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	yc = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[178])))
	if fT != yc {
		goto hm
	}
	nY = 24
hn:
	nZ = *(*int32)(unsafe.Add(a, uint32(dA+nY)))
	if nZ == 0 {
		goto cP
	}
	yf = m.T0[nZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, dA, nW, -2147483646, 0)
	a = m.M
	aj = yf
ho:
	n0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < n0 {
		goto cQ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n1
	if n1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cQ:
	n2 = 313
	if aj == 0 {
		a0 = n2
		goto aS
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n3 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = n3 + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[179])))
	dB = m.Env.PyObject_VectorcallMethod(m, yi, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn11915(m, aj)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n4 {
		goto cR
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = n5
	if n5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cR:
	if dB == 0 {
		a0 = n2
		goto aS
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < n6 {
		goto cS
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = n7
	if n7 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cS:
	yj = m.Env.PyThreadState_Get(m)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	yl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ym = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11962(m, yj, yk, yl, ym)
	a = m.M
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fU
	a0 = 314
	goto aS
cP:
	yg = m.Env.PyObject_VectorcallDict(m, dA, nW, int32(-2147483646), int32(0))
	a = m.M
	aj = yg
	goto ho
hm:
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+85)))
	if yd&8 == 0 {
		goto cP
	}
	ye = *(*int32)(unsafe.Add(a, uint32(fT)+28))
	nY = ye
	goto hn
g4:
	fW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < ob {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = ob + 1
hq:
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if cm != 0 {
		goto hr
	}
	fX = 0
cT:
	fZ = ak
	br = fX
	bs = fW
	goto g5
hr:
	oc = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < oc {
		fX = cm
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = oc + 1
	fX = cm
	goto cT
hc:
	od = m.G1
	Fn11952(m, od+11557, bm, od+1743)
	a = m.M
	Fn12132(m, w, b+72, b+92, b+76)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oe = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < oe {
		ay = fY
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = oe + 1
	yr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ay = yr
hs:
	of = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < of {
		goto cU
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = og
	if og != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cU:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 != 0 {
		goto ht
	}
	ys = m.G1
	yt = m.G6
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	m.Env.PyErr_SetString(m, yu, ys+55529)
	a = m.M
cV:
	dD = 0
	dE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dD
	Fn11915(m, dD)
	a = m.M
	Fn11915(m, dD)
	a = m.M
	Fn12156(m, dE, b+36, b+40, b+44)
	a = m.M
	Fn12132(m, dE, b+24, b+28, b+32)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ot {
		goto cW
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ou
	if ou != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cW:
	yC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	yD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11950(m, dE, yC, yD, yE)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	yG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11962(m, dE, yF, yG, yH)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	gj = dD
	gk = 316
	goto T
ht:
	oh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oh {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = oh + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oi
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	az = Fn11940(m, yw, b+52, -2147483646, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oj {
		goto cX
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ok
	if ok != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cX:
	if az == 0 {
		goto cV
	}
	ol = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ol {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ol + 1
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[179])))
	dC = m.Env.PyObject_VectorcallMethod(m, yy, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn11915(m, az)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < om {
		goto cY
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = on
	if on != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cY:
	if dC == 0 {
		goto cV
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < oo {
		goto cZ
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = op
	if op != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cZ:
	oq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oq {
		goto c0
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = or
	if or != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
c0:
	yz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11915(m, yz)
	a = m.M
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = os
	yA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11915(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = os
	yB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11915(m, yB)
	a = m.M
	goto h
gG:
	f0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < oQ {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = oQ + 1
hw:
	co = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if co != 0 {
		goto hx
	}
	f1 = 0
c1:
	bu = f0
	bv = f1
	f2 = al
	goto gH
hx:
	oR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < oR {
		f1 = co
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = oR + 1
	f1 = co
	goto c1
gg:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a6 != 0 {
		goto hy
	}
	y8 = m.G1
	y9 = m.G6
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	m.Env.PyErr_SetString(m, za, y8+55529)
	a = m.M
	f8 = 307
	goto aA
gh:
	yR = m.G30
	yS = m.Env.PyObject_SetAttr(m, l1, pg, yR)
	a = m.M
	pi = yS
	goto gi
gj:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a3 == 0 {
		yT = m.G1
		yU = m.G6
		yV = *(*int32)(unsafe.Add(a, uint32(yU)))
		m.Env.PyErr_SetString(m, yV, yT+55529)
		a = m.M
		cp = 0
		cq = 305
		cr = f3
		goto i
	}
	pj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pj {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = pj + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pk = b + 52
	pl = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[177])))
	f4 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	yW = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[178])))
	if f4 != yW {
		goto hA
	}
	pm = 24
hB:
	pn = *(*int32)(unsafe.Add(a, uint32(dP+pm)))
	if pn == 0 {
		goto c2
	}
	yZ = m.T0[pn].(func(*base.Module, int32, int32, int32, int32) int32)(m, dP, pk, -2147483646, 0)
	a = m.M
	C = yZ
hC:
	po = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < po {
		goto c3
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pp
	if pp != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
c3:
	pq = 0
	pr = 305
	if C != 0 {
		goto hD
	}
	cp = pq
	cq = pr
	cr = 0
	goto i
c2:
	y0 = m.Env.PyObject_VectorcallDict(m, dP, pk, int32(-2147483646), int32(0))
	a = m.M
	C = y0
	goto hC
hA:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+85)))
	if yX&8 == 0 {
		goto c2
	}
	yY = *(*int32)(unsafe.Add(a, uint32(f4)+28))
	pm = yY
	goto hB
hD:
	ps = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ps {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ps + 1
hE:
	y1 = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[167])))
	y2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(y2)+72))
	if pu == 0 {
		goto hF
	}
	y3 = m.T0[pu].(func(*base.Module, int32, int32) int32)(m, l1, pt)
	a = m.M
	a4 = y3
hG:
	if a4 != 0 {
		goto hH
	}
	dR = C
	f5 = 0
c4:
	by = dR
	bz = pq
	bA = 0
	bB = pr
	bC = f5
	bD = dR
	goto U
hF:
	y4 = m.Env.PyObject_GetAttr(m, l1, pt)
	a = m.M
	a4 = y4
	goto hG
hI:
	pF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pF {
		goto k
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pG
	if pG == 0 {
		p2 = dQ
		goto cr
	}
	goto k
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	y5 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[168])))
	if a5 == 0 {
		dR = C
		f5 = a4
		goto c4
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pv {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = pv + 1
hJ:
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[169])))
	dQ = m.Env.PyObject_VectorcallMethod(m, y7, b+48, int32(-2147483647), a5)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pw {
		goto c5
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = px
	if px != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
c5:
	py = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < py {
		goto c6
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pz
	if pz != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c6:
	pA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pA {
		goto c7
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pB
	if pB != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c7:
	pC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pC {
		goto c8
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pD
	if pD != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
c8:
	if dQ != 0 {
		goto hI
	}
	pE = 0
	dR = pE
	f5 = pE
	goto c4
hy:
	pH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pH {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = pH + 1
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pI = b + 52
	pJ = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[177])))
	f6 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	zb = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[178])))
	if f6 != zb {
		goto hL
	}
	pK = 24
hM:
	pL = *(*int32)(unsafe.Add(a, uint32(dS+pK)))
	if pL == 0 {
		goto c9
	}
	ze = m.T0[pL].(func(*base.Module, int32, int32, int32, int32) int32)(m, dS, pI, -2147483646, 0)
	a = m.M
	D = ze
hN:
	pM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pM {
		goto da
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pN
	if pN != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
da:
	pO = 0
	f7 = 307
	if D != 0 {
		goto hO
	}
	cp = 0
	cq = f7
	cr = pO
	goto i
c9:
	zf = m.Env.PyObject_VectorcallDict(m, dS, pI, int32(-2147483646), int32(0))
	a = m.M
	D = zf
	goto hN
hL:
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+85)))
	if zc&8 == 0 {
		goto c9
	}
	zd = *(*int32)(unsafe.Add(a, uint32(f6)+28))
	pK = zd
	goto hM
hO:
	pP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pP {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pP + 1
hP:
	zg = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[180])))
	zh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if pR == 0 {
		goto hQ
	}
	zi = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, ac, pQ)
	a = m.M
	bx = zi
hR:
	if bx != 0 {
		goto hS
	}
	pS = 0
	by = pS
	bz = D
	bA = pS
	bB = f7
	bC = pO
	bD = D
	goto U
hQ:
	zj = m.Env.PyObject_GetAttr(m, ac, pQ)
	a = m.M
	bx = zj
	goto hR
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	dT = m.Env.PyObject_VectorcallMethod(m, zl, b+48, int32(-2147483646), int32(0))
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pT {
		goto db
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pU
	if pU != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
db:
	pV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pV {
		goto dc
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pW
	if pW != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dc:
	pX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pX {
		goto dd
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pY
	if pY != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dd:
	if dT != 0 {
		goto gf
	}
	f8 = f7
	goto aA
dK:
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = qp + 1
	bL = ga
	bM = gf
	bN = gb
	bO = gc
	gp = gf
	bP = gd
	goto a0
dH:
	gg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < qJ {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = qJ + 1
hT:
	ct = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if ct != 0 {
		goto hU
	}
	gh = 0
de:
	bE = gg
	bF = gh
	gi = am
	goto dI
hU:
	qK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qK {
		gh = ct
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = qK + 1
	gh = ct
	goto de
dB:
	gl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < rr {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = rr + 1
hV:
	cv = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if cv != 0 {
		goto hW
	}
	gm = 0
df:
	bI = gm
	gn = an
	bJ = gl
	goto dC
hW:
	rs = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < rs {
		gm = cv
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = rs + 1
	gm = cv
	goto df
}
func Fn12866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, p, bO, W, X, aj, Y, ak, Z, al, aa, bP, bQ, am, bR int32
	var an, bS, ao, u, ap, bT, aq, bU, ar, v, as, bV, at, bW, au, w int32
	var av, bX, aw, bY, ax, x, ay, bZ, az, b0, aA, y, aB, b1, aC, b2 int32
	var aD, z, b3, ab, b4, A, aE, ac, ad, aF, ae, aG, b5, aH, b6, aI int32
	var aJ, b7, g, b8, aK, aL, b9, aM, ca, cb, aN, af, cc, cd, aO, q int32
	var ce, aP, aQ, cf, cg, ch, ci, cj, ag, ck, cl, h, i, j, k, l int32
	var n, o, aR, B, ah, ai, aS, cm, aT, aU, d, cn, co, aV, aW, aX int32
	var aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, cp, r, cq, cr, cs, ct int32
	var cu, C, a7, a8, s, a9, ba, bb, bc, bd, be, e, D, bf, bg, E int32
	var bh, bi, F, bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br int32
	var bs, K, bt, bu, bv, L, cv, cw, cx, N, bw, bx, O, by, bz, P int32
	var bA, bB, Q, bC, bD, R, bE, bF, S, bG, bH, T, bI, bJ, U, bK int32
	var bL, bM, t int32
	var V, cy, cz, cA, cB, f int64
	_, _, _, _ = ce, ch, cn, cx
	bN = m.G0
	b = bN - 144
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	p = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	cy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 51078
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	ce = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aP = q + 6360
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto I
	}
	aQ = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, q+124823, b)
	a = m.M
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if T == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if U == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bM = m.G1
	Fn12702(m, bM+51035, 223, bM+903)
	a = m.M
	t = 0
b:
	m.G0 = b + 144
	return t
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 51078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30796
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, L+124823, b+32)
	a = m.M
	goto e
c:
	aR = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[187])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[188])))
	if aS < 1 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cm != 60 {
		goto z
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[188]))) = aU
	d = *(*int32)(unsafe.Add(a, uint32(aT+1008980+aU<<2)+2560))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	cn = m.Env.PyObject_Init(m, d, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a2 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
S:
	cp = m.G2
	r = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191])))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	C = Fn12855(m, cq, cp+7865, cr, c, cs, ct, cu)
	a = m.M
	if C == 0 {
		s = c
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		e = C
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 == 0 {
		bd = C
		be = c
		goto A
	}
	e = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if J == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K == 0 {
		t = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		t = e
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = e
	goto b
B:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
	if 1073741823 < ag {
		goto T
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ag + 1
T:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	i = h
	j = aJ
	k = h
	l = h
	n = h
	o = h
	goto c
C:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ag = cj
	goto B
u:
	switch l2 + -2 {
	case 0:
		ac = 0
		goto D
	case 1:
		goto U
	default:
		goto F
	}
v:
	aa = 0
	bP = m.G1
	bQ = Fn12822(m, l3, l1+l2<<2, b+64, aa, b+112, l2, W, bP+51078, aa)
	a = m.M
	if bQ < aa {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am != 0 {
		u = am
		goto V
	}
	bR = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < an {
		goto W
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = an + 1
W:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	u = ao
V:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap != 0 {
		v = ap
		goto X
	}
	bT = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aq {
		goto Y
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	v = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as != 0 {
		w = as
		goto Z
	}
	bV = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < at {
		goto aa
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	w = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		x = av
		goto ab
	}
	bX = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aw {
		goto ac
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	x = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		y = ay
		goto ad
	}
	bZ = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	y = aA
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aB != 0 {
		z = aB
		goto af
	}
	b1 = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aC {
		goto ag
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aC + 1
ag:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	z = aD
af:
	if 1 < uint32(l2) {
		i = z
		j = u
		k = v
		l = w
		n = x
		o = y
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b3 == 0 {
		bv = l2
		goto y
	}
	ab = l2 + 1
	if ab == 2 {
		i = z
		j = u
		k = v
		l = w
		n = x
		o = y
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if b4 == 0 {
		bv = ab
		goto y
	}
	i = z
	j = u
	k = v
	l = w
	n = x
	o = y
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto w
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto x
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ac != 0 {
		aJ = ac
		goto am
	}
	b5 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aH {
		goto an
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aH + 1
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = aI
am:
	b7 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	if g < 1073741824 {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
ap:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	af = b9
aq:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	if 1073741823 < af {
		goto C
	}
	cd = m.G5
	aO = af + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aO
	ag = aO
	goto B
U:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ac = A
	goto D
as:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	if g < 1073741822 {
		goto at
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	goto C
ao:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	if g != 1073741823 {
		goto as
	}
	goto ap
at:
	cb = m.G5
	aN = g + 3
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	af = aN
	goto aq
G:
	aP = q + 7330
	goto H
I:
	aQ = 2
	goto J
A:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bd
	goto d
m:
	a9 = m.G1
	Fn12702(m, a9+51035, 223, a9+903)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		e = 0
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	bc = 0
	if bb != 0 {
		e = bc
		goto d
	}
	bd = bc
	be = s
	goto A
z:
	co = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aV = m.T0[co].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto K
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		s = aW
		goto m
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	s = aY
	goto m
}
