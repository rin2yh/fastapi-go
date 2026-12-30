//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p24"
	"unsafe"
)

func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, x3, b, lR, x4, x5, du, o, x6, x7, e, iU, fk, lS, lT, c int32
	var ac, iV, d, ai, x8, lU, x9, lV, ya, yb, i, lW, yc, iW, yd, fl int32
	var lX, lY, ye, yf, yg, lZ, bB, l7, bC, l8, l9, ma, mb, yh, iX, yi int32
	var fm, mc, md, yj, yk, yl, me, bD, mf, mg, mh, mi, mj, ym, iY, yn int32
	var fn, mk, ml, yo, yp, yq, mm, bE, mn, mo, mp, mq, yr, ys, dv, mr int32
	var ms, mt, mu, yt, yu, dw, mv, mw, mx, my, yv, yw, dx, mz, mA, mB int32
	var mC, yx, yy, dy, mD, mE, mF, mG, mH, mI, yz, mJ, yA, mK, yB, mL int32
	var mM, mN, yC, iZ, yD, fo, mO, mP, yE, yF, yG, mQ, a0, yH, yI, i0 int32
	var i1, mR, mS, mT, mU, mV, mW, dz, bF, yJ, bG, mX, l, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, m6, af, m7, yK, yL, m8, m9, gQ, na, yM, i2 int32
	var gR, nb, yN, nc, i3, nd, ne, fp, yO, yP, yQ, yR, i4, nf, ng, nh int32
	var yS, yT, yU, gS, ni, gT, nj, i5, nk, nl, nm, i6, nn, fq, fr, fs int32
	var no, np, aA, nq, nr, yV, yW, gU, dA, ns, yX, dB, yY, ft, nt, yZ int32
	var y0, nu, nv, nw, nx, ny, nz, aK, aL, aM, y1, gV, nA, nB, y2, gW int32
	var nC, nD, a1, nE, nF, y3, y4, y5, nG, y6, y7, y8, y9, nH, za, nI int32
	var zb, zc, aG, nJ, zd, ze, dC, nK, nL, nM, nN, zf, zg, dD, nO, nP int32
	var nQ, nR, nS, nT, nU, nV, nW, zh, zi, zj, zk, nX, nY, aT, zl, bd int32
	var nZ, zm, zn, dE, n0, n1, n2, n3, n4, n5, ag, n6, n7, zo, zp, zq int32
	var i7, zr, zs, aU, zt, zu, dF, aN, zv, n8, zw, n9, zx, zy, dG, ap int32
	var zz, zA, i8, i9, oa, ob, oc, od, oe, ja, of, fu, aj, og, oh, oi int32
	var oj, ok, ol, om, on, aV, zB, oo, zC, op, zD, zE, bH, a2, zF, zG int32
	var ah, ak, oq, or, zH, zI, be, a3, zJ, zK, jb, jc, os, ot, ou, ov int32
	var dH, ow, ox, gX, zL, bI, oy, p, oz, oA, oB, oC, oD, oE, oF, aB int32
	var oG, zM, zN, oH, oI, gY, oJ, zO, jd, gZ, oK, zP, oL, je, oM, oN int32
	var fv, zQ, zR, zS, zT, jf, oO, oP, oQ, zU, zV, zW, g0, oR, g1, oS int32
	var jg, oT, oU, oV, jh, oW, fw, fx, fy, oX, oY, aC, oZ, o0, zX, zY int32
	var g2, dI, o1, zZ, dJ, z0, fz, o2, z1, z2, aO, o3, o4, o5, o6, o7 int32
	var o8, al, a4, a5, ji, z3, g3, o9, pa, z4, g4, pb, pc, z5, z6, z7 int32
	var z8, pd, pe, z9, pf, Aa, pg, Ab, Ac, bf, Ad, Ae, dK, ph, pi, pj int32
	var pk, pl, pm, Af, pn, Ag, po, Ah, Ai, bg, pp, Aj, Ak, dL, g5, pq int32
	var pr, ps, pt, pu, pv, pw, px, py, pz, pA, Al, pB, Am, pC, An, Ao int32
	var bJ, pD, pE, pF, jj, h, Ap, Aq, aH, g6, g7, Ar, As, bK, fA, At int32
	var Au, dM, aI, dN, aq, pG, pH, pI, pJ, Av, pK, Aw, pL, Ax, Ay, dO int32
	var am, Az, AA, jk, jl, pM, pN, pO, pP, fB, pQ, jm, pR, j, pS, pT int32
	var pU, pV, pW, pX, jn, pY, AB, AC, pZ, p0, p1, g8, dP, AD, p2, bL int32
	var AE, AF, AG, p3, AH, p4, AI, AJ, aD, jo, AK, AL, dQ, p5, p6, p7 int32
	var p8, AM, AN, dR, p9, qa, qb, qc, qd, qe, AO, qf, AP, qg, AQ, AR int32
	var bM, fC, qh, qi, qj, AS, AT, qk, ql, an, qm, qn, qo, qp, qq, AU int32
	var AV, bh, AW, AX, jp, jq, qr, qs, qt, qu, fD, bN, qv, qw, AY, bO int32
	var qx, n, qy, qz, qA, qB, jr, qC, AZ, A0, qD, qE, g9, qF, A1, js int32
	var ha, qG, A2, qH, jt, qI, qJ, fE, A3, A4, A5, A6, ju, qK, qL, qM int32
	var A7, A8, A9, hb, qN, hc, qO, jv, qP, jw, qQ, qR, qS, fF, fG, fH int32
	var qT, qU, aE, qV, qW, Ba, Bb, hd, dS, qX, Bc, dT, Bd, fI, qY, Be int32
	var Bf, ar, qZ, q0, q1, q2, q3, q4, a6, bi, a7, Bg, he, q5, q6, Bh int32
	var hf, q7, bP, q8, ad, q9, g, ra, aP, jx, jy, jz, rb, rc, Bi, Bj int32
	var Bk, Bl, Bm, ao, rd, re, aQ, hg, jA, ae, hh, q, bQ, r, as, s int32
	var Bn, Bo, rf, Bp, jB, rg, jC, rh, ri, jD, jE, rj, rk, Bq, Br, Bs int32
	var rl, rm, rn, fJ, Bt, ro, Bu, rp, Bv, Bw, bj, Bx, By, dU, rq, rr int32
	var rs, rt, ru, rv, Bz, BA, hi, rw, rx, ry, fK, rz, rA, BB, BC, BD int32
	var rB, BE, BF, BG, aJ, bR, rC, rD, bS, dV, rE, BH, rF, BI, BJ, BK int32
	var fL, rG, hj, rH, bk, aW, jF, jG, rI, BL, BM, BN, dW, rJ, BO, BP int32
	var BQ, rK, rL, dX, rM, BR, BS, BT, rN, rO, rP, BU, BV, BW, bT, dY int32
	var jH, jI, jJ, jK, fM, jL, jM, fN, rQ, fO, fP, rR, rS, rT, rU, rV int32
	var rW, rX, rY, rZ, a8, BX, BY, bl, jN, BZ, B0, jO, jP, r0, r1, r2 int32
	var r3, r4, hk, r5, dZ, B1, bU, r6, t, r7, r8, r9, sa, sb, sc, sd int32
	var bV, se, B2, B3, sf, sg, hl, sh, B4, jQ, hm, si, B5, sj, jR, sk int32
	var sl, fQ, B6, B7, B8, B9, jS, sm, sn, so, Ca, Cb, Cc, hn, sp, ho int32
	var sq, jT, sr, jU, ss, st, su, fR, fS, fT, sv, sw, aF, sx, sy, Cd int32
	var Ce, hp, d0, sz, Cf, d1, Cg, fU, sA, Ch, Ci, sB, sC, sD, sE, sF int32
	var sG, bW, bX, bY, Cj, hq, sH, sI, Ck, hr, sJ, sK, Cl, jV, bm, sL int32
	var sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1 int32
	var s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th int32
	var ti, jW, jX, jY, tj, tk, Cm, Cn, Co, Cp, Cq, bn, jZ, j0, fV, tl int32
	var tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB int32
	var tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR int32
	var tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, bZ, t2, hs, ht, hu, bo int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, d2, t3, bp, j1, t4 int32
	var Cr, Cs, bq, Ct, t5, Cu, t6, Cv, Cw, a9, t7, t8, Cx, Cy, j2, j3 int32
	var t9, ua, ub, uc, ud, fW, j4, ue, d3, uf, ug, j5, Cz, ba, uh, ui int32
	var uj, CA, CB, CC, uk, ul, CD, CE, CF, CG, um, un, uo, up, CH, CI int32
	var CJ, b0, uq, j6, j7, j8, b1, fX, fY, ur, us, ut, b2, j9, ka, kb int32
	var uu, uv, CK, CL, CM, CN, CO, aR, kc, kd, br, uw, ux, uy, uz, uA int32
	var uB, uC, uD, uE, uF, uG, uH, uI, ke, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, bb, u, v, w, x, k, y, z int32
	var A, B, C, D, E, F, CP, uJ, CQ, uK, CR, CS, bs, uL, CT, uM int32
	var CU, uN, CV, CW, b3, uO, uP, uQ, uR, uS, uT, uU, uV, CX, uW, CY int32
	var uX, CZ, C0, bt, uY, uZ, C1, C2, d4, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, u9, C3, hG, C4, va, C5, C6, ku, vb, C7, vc, C8, C9, kv int32
	var vd, aX, Da, Db, at, Dc, Dd, De, Df, ve, vf, vg, Dg, Dh, bu, Di int32
	var Dj, kw, kx, vh, vi, vj, vk, fZ, vl, ky, vm, hH, vn, vo, vp, vq int32
	var d5, d6, f0, vr, vs, vt, vu, vv, vw, bc, kz, aS, hI, hJ, hK, hL int32
	var hM, hN, b4, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ int32
	var d7, kA, kB, kC, vK, vL, Dk, Dl, Dm, Dn, Do, au, aY, aZ, vM, vN int32
	var vO, vP, vQ, d8, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, d9, bv int32
	var bw, bx, by, hO, vR, vS, vT, vU, vV, vW, vX, vY, bz, av, aw, ax int32
	var ay, az, hP, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, wh, wi, wj, gb, wk, wl, wm, wn, wo, wp, wq int32
	var wr, ws, wt, wu, wv, ww, wx, wy, wz, kD, kE, kF, kG, kH, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, wA, wB, wC, wD int32
	var wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, lc int32
	var ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, wT, ea, eb, ec, ed, bA, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, wU, wV, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, wW int32
	var wX, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, wY int32
	var wZ, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, w0, w1, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, w2, w3, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, iz int32
	var w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj int32
	var xk, xl, xm, xn, xo, xp, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, xq, gy, gz, gA, gB, gC, gD, xr, xs, gE, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, xt, xu, xv, xw, xx, xy, xz int32
	var xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP int32
	var xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = yR, yU, zT, zW, A6, A9, Bm, B9, Cc, Cq, CO, Do
	f = 0
	x3 = m.G0
	b = x3 - 224
	m.G0 = b
	lR = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x4
	x5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[1])))
	du = Fn575(m, x5, b+192, 1)
	a = m.M
	if du != 0 {
		goto cG
	}
	o = 0
	G = o
	H = o
	I = o
	J = o
	K = o
	L = o
	N = b
	O = f
	P = 448
	Q = o
	R = o
	S = o
	T = o
	U = o
	V = o
	W = o
	X = o
	Y = o
	Z = o
	aa = o
	ab = o
a:
	xq = m.G1
	Fn589(m, xq+69152, P, xq+2522)
	a = m.M
	gy = G
	gz = H
	gA = I
	gB = J
	gC = K
	gD = L
	xr = N
	xs = O
	gE = Q
	gF = R
	gG = S
	gH = T
	gI = U
	gJ = V
	gK = W
	gL = X
	gM = Y
	gN = Z
	gO = aa
	gP = ab
cH:
	if gP == 0 {
		goto A
	}
	xt = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < xt {
		goto A
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = xu
	if xu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
A:
	if gO == 0 {
		goto B
	}
	xv = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < xv {
		goto B
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = xw
	if xw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
B:
	if gN == 0 {
		goto C
	}
	xx = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < xx {
		goto C
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = xy
	if xy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
C:
	if gD == 0 {
		goto D
	}
	xz = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < xz {
		goto D
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = xA
	if xA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
D:
	if gA == 0 {
		goto E
	}
	xB = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < xB {
		goto E
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = xC
	if xC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
E:
	if gy == 0 {
		goto F
	}
	xD = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < xD {
		goto F
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = xE
	if xE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
F:
	if gz == 0 {
		goto G
	}
	xF = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < xF {
		goto G
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = xG
	if xG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
G:
	if gM == 0 {
		goto H
	}
	xH = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < xH {
		goto H
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = xI
	if xI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
H:
	if gL == 0 {
		goto I
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < xJ {
		goto I
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = xK
	if xK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
I:
	if gK == 0 {
		goto J
	}
	xL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < xL {
		goto J
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = xM
	if xM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
J:
	if gJ == 0 {
		goto K
	}
	xN = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < xN {
		goto K
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = xO
	if xO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
K:
	if gB == 0 {
		goto L
	}
	xP = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < xP {
		goto L
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = xQ
	if xQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
L:
	if gI == 0 {
		goto M
	}
	xR = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < xR {
		goto M
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = xS
	if xS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
M:
	if gH == 0 {
		goto N
	}
	xT = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < xT {
		goto N
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = xU
	if xU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
N:
	if gG == 0 {
		goto O
	}
	xV = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < xV {
		goto O
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = xW
	if xW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
O:
	if gF == 0 {
		goto P
	}
	xX = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < xX {
		goto P
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = xY
	if xY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
P:
	if gC == 0 {
		goto Q
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < xZ {
		goto Q
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = x0
	if x0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
Q:
	if gE == 0 {
		goto R
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < x1 {
		goto R
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = x2
	if x2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
R:
	m.G0 = xr + 224
	return xs
cG:
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[0])))
	e = Fn576(m, du, x7)
	a = m.M
	if e != 0 {
		goto cI
	}
	iU = 0
	av = du
	aw = 448
	ax = iU
	ay = iU
	az = iU
b:
	hP = 0
	vZ = hP
	v0 = hP
	v1 = av
	v2 = aw
	v3 = ax
	v4 = ay
	v5 = az
	v6 = hP
	v7 = hP
cJ:
	v8 = 0
	v9 = vZ
	wa = v0
	wb = v1
	wc = v2
	wd = v3
	we = v4
	wf = v5
	wg = v6
	wh = v7
	wi = v8
	wj = v8
cK:
	gb = 0
	wk = v9
	wl = gb
	wm = wa
	wn = wb
	wo = wc
	wp = wd
	wq = we
	wr = wf
	ws = wg
	wt = wh
	wu = wi
	wv = wj
	ww = gb
	wx = gb
	wy = gb
	wz = gb
cL:
	kD = wk
	kE = wl
	kF = wm
	kG = wn
	kH = wo
	kI = wp
	kJ = wq
	kK = wr
	kL = ws
	kM = wt
	kN = wu
	kO = wv
	kP = ww
	kQ = wx
	kR = wy
	kS = wz
	kT = 0
an:
	kU = kD
	kV = kE
	kW = kF
	kX = kG
	kY = kH
	kZ = kI
	k0 = kJ
	k1 = kK
	k2 = 0
	k3 = kL
	k4 = kM
	k5 = kN
	k6 = kO
	k7 = kP
	k8 = kQ
	k9 = kR
	la = kS
	lb = kT
ao:
	wA = kU
	wB = kV
	wC = kW
	wD = kX
	wE = kY
	wF = kZ
	wG = k0
	wH = k1
	wI = k2
	wJ = k3
	wK = k4
	wL = 0
	wM = k5
	wN = k6
	wO = k7
	wP = k8
	wQ = k9
	wR = la
	wS = lb
cM:
	lc = wA
	ld = wB
	le = wC
	lf = wD
	lg = wE
	lh = wF
	li = wG
	lj = wH
	lk = wI
	ll = wJ
	lm = wK
	ln = 0
	lo = wL
	lp = wM
	lq = wN
	lr = wO
	ls = wP
	lt = wQ
	lu = wR
	lv = wS
ap:
	wT = 0
	ea = lc
	eb = ld
	ec = le
	ed = b
	bA = lf
	ee = f
	ef = lg
	eg = wT
	eh = lh
	ei = li
	ej = e
	ek = lj
	el = lk
	em = ll
	en = lm
	eo = ln
	ep = lo
	eq = lp
	er = lq
	es = lr
	et = ls
	eu = lt
	ev = lu
	ew = lv
	ex = wT
g:
	wU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < wU {
		goto aq
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = wV
	if wV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aq:
	ey = ea
	ez = en
	eA = em
	eB = ed
	eC = ee
	eD = ef
	eE = eg
	eF = ew
	eG = ev
	eH = eu
	eI = et
	eJ = es
	eK = er
	eL = eq
	eM = ec
	eN = eh
	eO = ei
	eP = ej
	eQ = ek
	eR = ep
	eS = el
	eT = eo
	eU = eb
	eV = ex
m:
	if eS == 0 {
		b5 = ey
		b6 = ez
		b7 = eA
		b8 = eB
		b9 = eC
		ca = eD
		cb = eE
		cc = eF
		cd = eG
		ce = eH
		cf = eI
		cg = eJ
		ch = eK
		ci = eL
		cj = eM
		ck = eN
		cl = eO
		cm = eP
		cn = eQ
		co = eR
		cp = eT
		cq = eU
		cr = eV
		goto h
	}
	eW = ey
	eX = ez
	eY = eA
	eZ = eB
	e0 = eC
	e1 = eD
	e2 = eE
	e3 = eF
	e4 = eG
	e5 = eH
	e6 = eI
	e7 = eJ
	e8 = eK
	e9 = eL
	fa = eM
	fb = eN
	fc = eO
	fd = eP
	fe = eQ
	ff = eR
	fg = eS
	fh = eT
	fi = eU
	fj = eV
S:
	wW = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < wW {
		b5 = eW
		b6 = eX
		b7 = eY
		b8 = eZ
		b9 = e0
		ca = e1
		cb = e2
		cc = e3
		cd = e4
		ce = e5
		cf = e6
		cg = e7
		ch = e8
		ci = e9
		cj = fa
		ck = fb
		cl = fc
		cm = fd
		cn = fe
		co = ff
		cp = fh
		cq = fi
		cr = fj
		goto h
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = wX
	if wX != 0 {
		b5 = eW
		b6 = eX
		b7 = eY
		b8 = eZ
		b9 = e0
		ca = e1
		cb = e2
		cc = e3
		cd = e4
		ce = e5
		cf = e6
		cg = e7
		ch = e8
		ci = e9
		cj = fa
		ck = fb
		cl = fc
		cm = fd
		cn = fe
		co = ff
		cp = fh
		cq = fi
		cr = fj
		goto h
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	b5 = eW
	b6 = eX
	b7 = eY
	b8 = eZ
	b9 = e0
	ca = e1
	cb = e2
	cc = e3
	cd = e4
	ce = e5
	cf = e6
	cg = e7
	ch = e8
	ci = e9
	cj = fa
	ck = fb
	cl = fc
	cm = fd
	cn = fe
	co = ff
	cp = fh
	cq = fi
	cr = fj
h:
	if co == 0 {
		cs = b5
		ct = b6
		cu = b7
		cv = b8
		cw = b9
		cx = ca
		cy = cb
		cz = cc
		cA = cd
		cB = ce
		cC = cf
		cD = cg
		cE = ch
		cF = ci
		cG = cj
		cH = ck
		cI = cl
		cJ = cm
		cK = cn
		cL = cp
		cM = cq
		cN = cr
		goto i
	}
	hQ = b5
	hR = b6
	hS = b7
	hT = b8
	hU = b9
	hV = ca
	hW = cb
	hX = cc
	hY = cd
	hZ = ce
	h0 = cf
	h1 = cg
	h2 = ch
	h3 = ci
	h4 = cj
	h5 = ck
	h6 = cl
	h7 = cm
	h8 = cn
	h9 = co
	ia = cp
	ib = cq
	ic = cr
cN:
	wY = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < wY {
		cs = hQ
		ct = hR
		cu = hS
		cv = hT
		cw = hU
		cx = hV
		cy = hW
		cz = hX
		cA = hY
		cB = hZ
		cC = h0
		cD = h1
		cE = h2
		cF = h3
		cG = h4
		cH = h5
		cI = h6
		cJ = h7
		cK = h8
		cL = ia
		cM = ib
		cN = ic
		goto i
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = wZ
	if wZ != 0 {
		cs = hQ
		ct = hR
		cu = hS
		cv = hT
		cw = hU
		cx = hV
		cy = hW
		cz = hX
		cA = hY
		cB = hZ
		cC = h0
		cD = h1
		cE = h2
		cF = h3
		cG = h4
		cH = h5
		cI = h6
		cJ = h7
		cK = h8
		cL = ia
		cM = ib
		cN = ic
		goto i
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
	cs = hQ
	ct = hR
	cu = hS
	cv = hT
	cw = hU
	cx = hV
	cy = hW
	cz = hX
	cA = hY
	cB = hZ
	cC = h0
	cD = h1
	cE = h2
	cF = h3
	cG = h4
	cH = h5
	cI = h6
	cJ = h7
	cK = h8
	cL = ia
	cM = ib
	cN = ic
i:
	if cL == 0 {
		gc = cs
		gd = ct
		ge = cu
		gf = cv
		gg = cw
		gh = cx
		gi = cy
		gj = cz
		gk = cA
		gl = cB
		gm = cC
		gn = cD
		gp = cE
		gq = cF
		gr = cG
		gs = cH
		gt = cI
		gu = cJ
		gv = cK
		gw = cM
		gx = cN
		goto T
	}
	cO = cs
	cP = ct
	cQ = cu
	cR = cv
	cS = cw
	cT = cx
	cU = cy
	cV = cz
	cW = cA
	cX = cB
	cY = cC
	cZ = cD
	c0 = cE
	c1 = cF
	c2 = cG
	c3 = cH
	c4 = cI
	c5 = cJ
	c6 = cK
	c7 = cL
	c8 = cM
	c9 = cN
n:
	w0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < w0 {
		gc = cO
		gd = cP
		ge = cQ
		gf = cR
		gg = cS
		gh = cT
		gi = cU
		gj = cV
		gk = cW
		gl = cX
		gm = cY
		gn = cZ
		gp = c0
		gq = c1
		gr = c2
		gs = c3
		gt = c4
		gu = c5
		gv = c6
		gw = c8
		gx = c9
		goto T
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = w1
	if w1 != 0 {
		gc = cO
		gd = cP
		ge = cQ
		gf = cR
		gg = cS
		gh = cT
		gi = cU
		gj = cV
		gk = cW
		gl = cX
		gm = cY
		gn = cZ
		gp = c0
		gq = c1
		gr = c2
		gs = c3
		gt = c4
		gu = c5
		gv = c6
		gw = c8
		gx = c9
		goto T
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	gc = cO
	gd = cP
	ge = cQ
	gf = cR
	gg = cS
	gh = cT
	gi = cU
	gj = cV
	gk = cW
	gl = cX
	gm = cY
	gn = cZ
	gp = c0
	gq = c1
	gr = c2
	gs = c3
	gt = c4
	gu = c5
	gv = c6
	gw = c8
	gx = c9
T:
	if gi == 0 {
		da = gc
		db = gd
		dc = ge
		dd = gf
		de = gg
		df = gh
		dg = gj
		dh = gk
		di = gl
		dj = gm
		dk = gn
		dl = gp
		dm = gq
		dn = gr
		do = gs
		dp = gt
		dq = gu
		dr = gv
		ds = gw
		dt = gx
		goto U
	}
	id = gc
	ie = gd
	ig = ge
	ih = gf
	ii = gg
	ij = gh
	ik = gi
	il = gj
	im = gk
	in = gl
	io = gm
	ip = gn
	iq = gp
	ir = gq
	is = gr
	it = gs
	iu = gt
	iv = gu
	iw = gv
	ix = gw
	iy = gx
cO:
	w2 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < w2 {
		da = id
		db = ie
		dc = ig
		dd = ih
		de = ii
		df = ij
		dg = il
		dh = im
		di = in
		dj = io
		dk = ip
		dl = iq
		dm = ir
		dn = is
		do = it
		dp = iu
		dq = iv
		dr = iw
		ds = ix
		dt = iy
		goto U
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = w3
	if w3 != 0 {
		da = id
		db = ie
		dc = ig
		dd = ih
		de = ii
		df = ij
		dg = il
		dh = im
		di = in
		dj = io
		dk = ip
		dl = iq
		dm = ir
		dn = is
		do = it
		dp = iu
		dq = iv
		dr = iw
		ds = ix
		dt = iy
		goto U
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	da = id
	db = ie
	dc = ig
	dd = ih
	de = ii
	df = ij
	dg = il
	dh = im
	di = in
	dj = io
	dk = ip
	dl = iq
	dm = ir
	dn = is
	do = it
	dp = iu
	dq = iv
	dr = iw
	ds = ix
	dt = iy
U:
	iz = 0
	if dt == iz {
		iA = da
		iB = db
		iC = dc
		iD = dd
		iE = de
		iF = df
		iG = iz
		iH = dg
		iI = dh
		iJ = di
		iK = dj
		iL = dk
		iM = dl
		iN = dm
		iO = dn
		iP = do
		iQ = dp
		iR = dq
		iS = dr
		iT = ds
		goto V
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < w4 {
		iA = da
		iB = db
		iC = dc
		iD = dd
		iE = de
		iF = df
		iG = iz
		iH = dg
		iI = dh
		iJ = di
		iK = dj
		iL = dk
		iM = dl
		iN = dm
		iO = dn
		iP = do
		iQ = dp
		iR = dq
		iS = dr
		iT = ds
		goto V
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = w5
	if w5 != 0 {
		iA = da
		iB = db
		iC = dc
		iD = dd
		iE = de
		iF = df
		iG = iz
		iH = dg
		iI = dh
		iJ = di
		iK = dj
		iL = dk
		iM = dl
		iN = dm
		iO = dn
		iP = do
		iQ = dp
		iR = dq
		iS = dr
		iT = ds
		goto V
	}
	w6 = da
	w7 = db
	w8 = dc
	w9 = dd
	xa = de
	xb = df
	xc = dg
	xd = dh
	xe = di
	xf = dj
	xg = dk
	xh = dl
	xi = dm
	xj = dn
	xk = do
	xl = dp
	xm = dq
	xn = dr
	xo = ds
	xp = dt
cP:
	m.Env.X_Py_Dealloc(m, xp)
	a = m.M
	iA = w6
	iB = w7
	iC = w8
	iD = w9
	iE = xa
	iF = xb
	iG = 0
	iH = xc
	iI = xd
	iJ = xe
	iK = xf
	iL = xg
	iM = xh
	iN = xi
	iO = xj
	iP = xk
	iQ = xl
	iR = xm
	iS = xn
	iT = xo
V:
	lw = iA
	lx = iB
	ly = iC
	lz = iT
	lA = 0
	lB = iD
	lC = iE
	lD = iF
	lE = iG
	lF = iH
	lG = iI
	lH = iJ
	lI = iK
	lJ = iL
	lK = iM
	lL = iN
	lM = iO
	lN = iP
	lO = iQ
	lP = iR
	lQ = iS
ar:
	G = lw
	H = lx
	I = ly
	J = lz
	K = lA
	L = lQ
	N = lB
	O = lC
	P = lD
	Q = lE
	R = lF
	S = lG
	T = lH
	U = lI
	V = lJ
	W = lK
	X = lL
	Y = lM
	Z = lN
	aa = lO
	ab = lP
	goto a
cI:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fk + 1
	if fk == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fk
	if fk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	lS = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lS {
		goto as
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = lT
	if lT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
as:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ac = 0
		G = ac
		H = ac
		I = ac
		J = ac
		K = ac
		L = ac
		N = b
		O = f
		P = 450
		Q = ac
		R = ac
		S = ac
		T = ac
		U = ac
		V = ac
		W = ac
		X = ac
		Y = ac
		Z = ac
		aa = ac
		ab = e
		goto a
	}
	iV = 0
	d = m.Env.PySet_New(m, iV)
	a = m.M
	if d == 0 {
		ai = 0
		G = ai
		H = ai
		I = ai
		J = ai
		K = ai
		L = ai
		N = b
		O = f
		P = 451
		Q = iV
		R = ai
		S = ai
		T = ai
		U = ai
		V = ai
		W = ai
		X = ai
		Y = ai
		Z = ai
		aa = c
		ab = e
		goto a
	}
	x8 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[2])))
	x9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(x9)+72))
	if lV == 0 {
		goto cQ
	}
	ya = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, l0, lU)
	a = m.M
	i = ya
cR:
	if i != 0 {
		goto cS
	}
	aY = 453
	aZ = iV
c:
	vM = 0
	vN = vM
	vO = aY
	vP = aZ
	vQ = vM
cT:
	d8 = 0
	f1 = d8
	f2 = vN
	f3 = vO
	f4 = vP
	f5 = vQ
	f6 = d8
	f7 = d8
	f8 = d8
	f9 = d8
	ga = d8
o:
	d9 = 0
	G = d9
	H = d9
	I = d9
	J = f1
	K = f2
	L = d9
	N = b
	O = f
	P = f3
	Q = f4
	R = f5
	S = f6
	T = f7
	U = f8
	V = f9
	W = ga
	X = d9
	Y = d9
	Z = d
	aa = c
	ab = e
	goto a
cQ:
	yb = m.Env.PyObject_GetAttr(m, l0, lU)
	a = m.M
	i = yb
	goto cR
at:
	av = i
	aw = 454
	ax = d
	ay = c
	az = 0
	goto b
au:
	bz = 0
	kU = vR
	kV = bz
	kW = vS
	kX = vT
	kY = vU
	kZ = d
	k0 = c
	k1 = vV
	k2 = vW
	k3 = vX
	k4 = vY
	k5 = bz
	k6 = bz
	k7 = bz
	k8 = bz
	k9 = bz
	la = bz
	lb = bz
	goto ao
d:
	hO = 0
	vR = hO
	vS = hO
	vT = bv
	vU = bw
	vV = bx
	vW = by
	vX = hO
	vY = hO
	goto au
av:
	av = i
	aw = 455
	ax = d
	ay = c
	az = 0
	goto b
aw:
	av = i
	aw = 456
	ax = d
	ay = c
	az = 0
	goto b
cS:
	lW = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[3])))
	iW = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[4])))
	yd = *(*int32)(unsafe.Add(a, uint32(iW)+12))
	fl = m.Env.X_PyDict_GetItem_KnownHash(m, yc, iW, yd)
	a = m.M
	if fl == 0 {
		goto cU
	}
	lX = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lX {
		bB = fl
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lX + 1
	bB = fl
ax:
	l7 = 0
	bC = 453
	l8 = Fn759(m, i, bB)
	a = m.M
	if l8 < l7 {
		bv = i
		bw = bC
		bx = l7
		by = bB
		goto d
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < l9 {
		goto ay
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ma
	if ma != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ay:
	if l8 != 0 {
		goto e
	}
	mb = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[3])))
	iX = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[5])))
	yi = *(*int32)(unsafe.Add(a, uint32(iX)+12))
	fm = m.Env.X_PyDict_GetItem_KnownHash(m, yh, iX, yi)
	a = m.M
	if fm == 0 {
		goto cV
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < mc {
		bD = fm
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = mc + 1
	bD = fm
az:
	mf = 0
	mg = Fn759(m, i, bD)
	a = m.M
	if mg < mf {
		bv = i
		bw = bC
		bx = mf
		by = bD
		goto d
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mh {
		goto aA
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mi
	if mi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aA:
	if mg != 0 {
		goto e
	}
	mj = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[3])))
	iY = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[6])))
	yn = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	fn = m.Env.X_PyDict_GetItem_KnownHash(m, ym, iY, yn)
	a = m.M
	if fn == 0 {
		goto cW
	}
	mk = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mk {
		bE = fn
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = mk + 1
	bE = fn
aB:
	mn = 0
	mo = Fn759(m, i, bE)
	a = m.M
	if mo < mn {
		bv = i
		bw = bC
		bx = mn
		by = bE
		goto d
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mp {
		goto aC
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mq
	if mq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aC:
	if mo != 0 {
		goto e
	}
	yr = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[7])))
	dv = Fn577(m, ys)
	a = m.M
	if dv != 0 {
		goto cX
	}
	av = i
	aw = 457
	ax = d
	ay = c
	az = 0
	goto b
cU:
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto cY
	}
	ye = m.G18
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, lY, yf)
	a = m.M
	if yg == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	lZ = Fn592(m, iW)
	a = m.M
	if lZ == 0 {
		goto at
	}
	bB = lZ
	goto ax
aD:
	aY = 462
	aZ = 0
	goto c
X:
	vK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < vK {
		goto aE
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = vL
	if vL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	Dk = Fn738(m)
	a = m.M
	if Dk != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kA
	Dl = m.G1
	Dm = m.G26
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Do = m.Env.PyErr_Format(m, Dn, Dl+42843, b+176)
	a = m.M
cZ:
	au = 0
	b5 = au
	b6 = au
	b7 = au
	b8 = b
	b9 = f
	ca = 462
	cb = au
	cc = au
	cd = au
	ce = au
	cf = au
	cg = au
	ch = au
	ci = au
	cj = au
	ck = d
	cl = c
	cm = e
	cn = au
	co = dA
	cp = kC
	cq = au
	cr = 0
	goto h
aF:
	d7 = 0
	eW = d7
	eX = d7
	eY = d7
	eZ = b
	e0 = f
	e1 = vx
	e2 = vy
	e3 = vz
	e4 = vA
	e5 = vB
	e6 = vC
	e7 = vD
	e8 = vE
	e9 = d7
	fa = d7
	fb = d
	fc = c
	fd = e
	fe = d7
	ff = vF
	fg = vG
	fh = vH
	fi = vI
	fj = vJ
	goto S
p:
	b4 = 0
	vx = hI
	vy = hJ
	vz = b4
	vA = b4
	vB = b4
	vC = b4
	vD = b4
	vE = b4
	vF = hK
	vG = hL
	vH = hM
	vI = b4
	vJ = hN
	goto aF
Y:
	aS = 0
	G = aM
	H = aL
	I = aK
	J = aS
	K = aS
	L = aS
	N = b
	O = f
	P = kz
	Q = 0
	R = aS
	S = aS
	T = aS
	U = aS
	V = aS
	W = aS
	X = aS
	Y = aS
	Z = d
	aa = c
	ab = e
	goto a
aG:
	bc = 0
	kD = aM
	kE = bc
	kF = bc
	kG = a1
	kH = 472
	kI = d
	kJ = c
	kK = vw
	kL = aK
	kM = aL
	kN = bc
	kO = bc
	kP = bc
	kQ = bc
	kR = bc
	kS = bc
	kT = bc
	goto an
aH:
	vZ = aM
	v0 = 0
	v1 = aG
	v2 = nJ
	v3 = d
	v4 = c
	v5 = a1
	v6 = aK
	v7 = aL
	goto cJ
aI:
	vR = aM
	vS = vu
	vT = aG
	vU = nJ
	vV = a1
	vW = vv
	vX = aK
	vY = aL
	goto au
f:
	CP = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[8])))
	CQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(CQ)+72))
	if uK == 0 {
		goto c0
	}
	CR = m.T0[uK].(func(*base.Module, int32, int32) int32)(m, l0, uJ)
	a = m.M
	bs = CR
c1:
	if bs != 0 {
		goto c2
	}
	uL = 0
	G = u
	H = v
	I = w
	J = x
	K = uL
	L = k
	N = b
	O = f
	P = 540
	Q = uL
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
aJ:
	bb = 0
	u = aM
	v = aL
	w = aK
	x = bb
	k = a1
	y = bb
	z = bb
	A = bb
	B = bb
	C = bb
	D = bb
	E = bb
	F = bb
	goto f
aK:
	if bd != 0 {
		goto c3
	}
	aY = 476
	aZ = 0
	goto c
c4:
	zl = m.Env.PyObject_GetAttr(m, l0, mJ)
	a = m.M
	bd = zl
	goto aK
q:
	mN = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[3])))
	iZ = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[9])))
	yD = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	fo = m.Env.X_PyDict_GetItem_KnownHash(m, yC, iZ, yD)
	a = m.M
	if fo == 0 {
		goto c5
	}
	mO = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mO {
		a0 = fo
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mO + 1
	a0 = fo
aL:
	yH = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	yI = m.G23
	if yH == yI {
		goto c6
	}
	mV = b + 192 | 4
	mW = -2147483647
	dz = a0
	bF = 0
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bF
	yJ = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[10])))
	if bG == 0 {
		m5 = dz
		m6 = bF
		goto c8
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mX {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = mX + 1
c9:
	l = m.Env.PyObject_Vectorcall(m, dz, mV, mW, bG)
	a = m.M
	if bF == 0 {
		goto Z
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mY {
		goto Z
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mZ
	if mZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
Z:
	m0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < m0 {
		goto aM
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = m1
	if m1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aM:
	m2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < m2 {
		goto aN
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = m3
	if m3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aN:
	if l != 0 {
		goto da
	}
	m4 = 0
	m5 = m4
	m6 = m4
c8:
	af = 0
	ey = af
	ez = af
	eA = af
	eB = b
	eC = f
	eD = 462
	eE = af
	eF = af
	eG = af
	eH = af
	eI = af
	eJ = af
	eK = af
	eL = af
	eM = af
	eN = d
	eO = c
	eP = e
	eQ = af
	eR = m5
	eS = m6
	eT = af
	eU = af
	eV = af
	goto m
e:
	mL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mL {
		goto q
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mM
	if mM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto q
cV:
	md = m.Env.PyErr_Occurred(m)
	a = m.M
	if md == 0 {
		goto db
	}
	yj = m.G18
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	yl = m.Env.PyErr_GivenExceptionMatches(m, md, yk)
	a = m.M
	if yl == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	me = Fn592(m, iX)
	a = m.M
	if me == 0 {
		goto av
	}
	bD = me
	goto az
cW:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto dc
	}
	yo = m.G18
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = m.Env.PyErr_GivenExceptionMatches(m, ml, yp)
	a = m.M
	if yq == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	mm = Fn592(m, iY)
	a = m.M
	if mm == 0 {
		goto aw
	}
	bE = mm
	goto aB
cX:
	mr = 0
	ms = Fn759(m, i, dv)
	a = m.M
	if ms < mr {
		bv = i
		bw = bC
		bx = mr
		by = dv
		goto d
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mt {
		goto aO
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = mu
	if mu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aO:
	if ms != 0 {
		goto e
	}
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[11])))
	dw = Fn577(m, yu)
	a = m.M
	if dw == 0 {
		av = i
		aw = 458
		ax = d
		ay = c
		az = 0
		goto b
	}
	mv = 0
	mw = Fn759(m, i, dw)
	a = m.M
	if mw < mv {
		bv = i
		bw = bC
		bx = mv
		by = dw
		goto d
	}
	mx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mx {
		goto aP
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = my
	if my != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aP:
	if mw != 0 {
		goto e
	}
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[12])))
	dx = Fn577(m, yw)
	a = m.M
	if dx == 0 {
		av = i
		aw = 459
		ax = d
		ay = c
		az = 0
		goto b
	}
	mz = 0
	mA = Fn759(m, i, dx)
	a = m.M
	if mA < mz {
		bv = i
		bw = bC
		bx = mz
		by = dx
		goto d
	}
	mB = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mB {
		goto aQ
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mC
	if mC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aQ:
	if mA != 0 {
		goto e
	}
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[13])))
	dy = Fn577(m, yy)
	a = m.M
	if dy == 0 {
		av = i
		aw = 460
		ax = d
		ay = c
		az = 0
		goto b
	}
	mD = 0
	mE = Fn759(m, i, dy)
	a = m.M
	if mE < mD {
		bv = i
		bw = bC
		bx = mD
		by = dy
		goto d
	}
	mF = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mF {
		goto aR
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mG
	if mG != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aR:
	mH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mH {
		goto aS
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mI
	if mI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aS:
	if mE != 0 {
		goto q
	}
	yz = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[2])))
	yA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(yA)+72))
	if mK == 0 {
		goto c4
	}
	yB = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, l0, mJ)
	a = m.M
	bd = yB
	goto aK
c5:
	mP = m.Env.PyErr_Occurred(m)
	a = m.M
	if mP == 0 {
		goto dd
	}
	yE = m.G18
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, mP, yF)
	a = m.M
	if yG == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	mQ = Fn592(m, iZ)
	a = m.M
	if mQ == 0 {
		goto aD
	}
	a0 = mQ
	goto aL
c6:
	i0 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	mR = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < mR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = mR + 1
de:
	mS = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < mS {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = mS + 1
df:
	mT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mT {
		goto aT
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mU
	if mU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aT:
	mV = b + 192
	mW = 2
	dz = i0
	bF = i1
	goto c7
da:
	m7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yK = m.G32
	if m7 == yK {
		goto dg
	}
	yL = m.G31
	if m7 != yL {
		goto dh
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if m8 != 3 {
		fp = m8
		goto aU
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < na {
		i2 = m9
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = na + 1
	yM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i2 = yM
di:
	gR = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < nb {
		nc = i2
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = nb + 1
	yN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nc = yN
dj:
	i3 = *(*int32)(unsafe.Add(a, uint32(nc)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(i3)))
	if nd <= 1073741823 {
		nl = nd
		nm = gQ
		i6 = i3
		nn = gR
		goto aV
	}
	fq = gQ
	fr = i3
	fs = gR
aW:
	no = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < no {
		aK = fq
		aL = fr
		aM = fs
		goto r
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = np
	if np == 0 {
		nw = l
		nx = fq
		ny = fr
		nz = fs
		goto aX
	}
	aK = fq
	aL = fr
	aM = fs
r:
	y1 = m.G1
	gV = Fn737(m, y1+837504, c, aM)
	a = m.M
	if gV != 0 {
		goto dk
	}
	kz = 470
	goto Y
aX:
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
	aK = nx
	aL = ny
	aM = nz
	goto r
dh:
	aA = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aA != 0 {
		goto dl
	}
	av = l
	aw = 462
	ax = d
	ay = c
	az = 0
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(i6))) = nl + 1
	fq = nm
	fr = i6
	fs = nn
	goto aW
dm:
	gS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ni {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = ni + 1
dn:
	gT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	nj = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nj {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nj + 1
do:
	i5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	nk = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741824 <= nk {
		fq = gS
		fr = i5
		fs = gT
		goto aW
	}
	nl = nk
	nm = gS
	i6 = i5
	nn = gT
	goto aV
aU:
	if fp < 4 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	yO = m.G1
	yP = m.G26
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_Format(m, yQ, yO+99663, b+144)
	a = m.M
	av = l
	aw = 462
	ax = d
	ay = c
	az = 0
	goto b
dg:
	ne = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ne == 3 {
		goto dm
	}
	fp = ne
	goto aU
dp:
	i4 = 0
	nf = 462
	if fp < i4 {
		av = l
		aw = nf
		ax = d
		ay = c
		az = i4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fp
	ng = m.G1
	if fp == 1 {
		goto dq
	}
	nh = 20997
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ng + nh
	yS = m.G26
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, ng+42843, b+160)
	a = m.M
	av = l
	aw = nf
	ax = d
	ay = c
	az = i4
	goto b
dq:
	nh = 100125
	goto dr
dl:
	nq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nq {
		goto aY
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nr
	if nr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	yV = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(yW)+112))
	dA = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if dA == 0 {
		ns = 0
		kA = yV + 20997
		kB = ns
		kC = ns
		goto X
	}
	yX = m.G1
	dB = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if dB == 0 {
		kA = yX + 100125
		kB = 1
		kC = 0
		goto X
	}
	yY = m.G1
	ft = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if ft == 0 {
		kA = yY + 20997
		kB = 2
		kC = dB
		goto X
	}
	nt = 0
	yZ = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	y0 = Fn736(m, yZ, 3)
	a = m.M
	if !(nt <= y0) {
		hI = 462
		hJ = aA
		hK = dA
		hL = ft
		hM = dB
		hN = nt
		goto p
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nu {
		aK = dA
		aL = ft
		aM = dB
		goto r
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nv
	if nv != 0 {
		aK = dA
		aL = ft
		aM = dB
		goto r
	}
	nw = aA
	nx = dA
	ny = ft
	nz = dB
	goto aX
dk:
	nA = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < nA {
		goto aZ
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = nB
	if nB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
aZ:
	y2 = m.G1
	gW = Fn737(m, y2+837524, d, aL)
	a = m.M
	if gW == 0 {
		kz = 471
		goto Y
	}
	nC = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < nC {
		goto a0
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = nD
	if nD != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
a0:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		kz = 472
		goto Y
	}
	nE = 0
	nF = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[14])))
	y4 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[15])))
	y5 = m.Env.PyDict_SetItem(m, a1, y3, y4)
	a = m.M
	if y5 < nE {
		vw = nE
		goto aG
	}
	nG = 0
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[16])))
	y8 = m.Env.PyDict_SetItem(m, a1, y7, aK)
	a = m.M
	if y8 < nG {
		vw = nG
		goto aG
	}
	y9 = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[2])))
	za = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(za)+72))
	if nI == 0 {
		goto ds
	}
	zb = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, l0, nH)
	a = m.M
	aG = zb
dt:
	if aG != 0 {
		goto du
	}
	nX = 473
	nY = 0
dv:
	aT = 0
	G = aM
	H = aL
	I = aK
	J = aT
	K = aT
	L = a1
	N = b
	O = f
	P = nX
	Q = nY
	R = aT
	S = aT
	T = aT
	U = aT
	V = aT
	W = aT
	X = aT
	Y = aT
	Z = d
	aa = c
	ab = e
	goto a
ds:
	zc = m.Env.PyObject_GetAttr(m, l0, nH)
	a = m.M
	aG = zc
	goto dt
du:
	nJ = 473
	zd = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[7])))
	dC = Fn577(m, ze)
	a = m.M
	if dC == 0 {
		goto aH
	}
	nK = 0
	nL = Fn759(m, aG, dC)
	a = m.M
	if nL < nK {
		vu = nK
		vv = dC
		goto aI
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nM {
		goto a1
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nN
	if nN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
a1:
	if nL != 0 {
		goto dw
	}
	zf = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[11])))
	dD = Fn577(m, zg)
	a = m.M
	if dD == 0 {
		goto aH
	}
	nO = 0
	nP = Fn759(m, aG, dD)
	a = m.M
	if nP < nO {
		vu = nO
		vv = dD
		goto aI
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nQ {
		goto a2
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nR
	if nR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
a2:
	nS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nS {
		goto a3
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nT
	if nT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a3:
	if nP == 0 {
		goto aJ
	}
aa:
	nW = 0
	zh = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[17])))
	zj = m.G9
	zk = m.Env.PyObject_SetItem(m, a1, zi, zj)
	a = m.M
	if nW <= zk {
		goto aJ
	}
	nX = 474
	nY = nW
	goto dv
dw:
	nU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nU {
		goto aa
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nV
	if nV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto aa
c3:
	nZ = 476
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[18])))
	dE = Fn577(m, zn)
	a = m.M
	if dE == 0 {
		ks = bd
		kt = nZ
		goto ab
	}
	n0 = 0
	n1 = m.Env.PySequence_Contains(m, dE, bd)
	a = m.M
	if n1 < n0 {
		bv = bd
		bw = nZ
		bx = n0
		by = dE
		goto d
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < n2 {
		goto a4
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = n3
	if n3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	n4 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < n4 {
		goto a5
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = n5
	if n5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
a5:
	if n1 != 1 {
		goto dx
	}
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto dy
	}
	aY = 477
	aZ = 0
	goto c
ab:
	av = ks
	aw = kt
	ax = d
	ay = c
	az = 0
	goto b
ac:
	kr = 0
	lw = kr
	lx = kr
	ly = kr
	lz = kf
	lA = kg
	lB = b
	lC = f
	lD = kh
	lE = ki
	lF = kj
	lG = kk
	lH = kl
	lI = km
	lJ = kn
	lK = ko
	lL = kp
	lM = kq
	lN = d
	lO = c
	lP = e
	lQ = ag
	goto ar
a6:
	ke = 0
	cO = ke
	cP = ke
	cQ = ke
	cR = b
	cS = f
	cT = uw
	cU = ux
	cV = uy
	cW = uz
	cX = uA
	cY = uB
	cZ = uC
	c0 = uD
	c1 = uE
	c2 = uF
	c3 = d
	c4 = c
	c5 = e
	c6 = ag
	c7 = uG
	c8 = uH
	c9 = uI
	goto n
ad:
	br = 0
	uw = kc
	ux = br
	uy = br
	uz = br
	uA = br
	uB = br
	uC = br
	uD = br
	uE = ah
	uF = aj
	uG = p
	uH = br
	uI = kd
	goto a6
ae:
	uu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < uu {
		goto a7
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = uv
	if uv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	CK = Fn738(m)
	a = m.M
	if CK != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j9
	CL = m.G1
	CM = m.G26
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	CO = m.Env.PyErr_Format(m, CN, CL+42843, b+32)
	a = m.M
dz:
	aR = 0
	b5 = aR
	b6 = aR
	b7 = aR
	b8 = b
	b9 = f
	ca = 480
	cb = dI
	cc = aR
	cd = aR
	ce = aR
	cf = aR
	cg = aR
	ch = aR
	ci = ah
	cj = aj
	ck = d
	cl = c
	cm = e
	cn = ag
	co = kb
	cp = aR
	cq = aR
	cr = 0
	goto h
a8:
	b2 = 0
	lw = a5
	lx = a4
	ly = al
	lz = b2
	lA = ur
	lB = b
	lC = f
	lD = us
	lE = ut
	lF = b2
	lG = b2
	lH = b2
	lI = b2
	lJ = b2
	lK = b2
	lL = ah
	lM = aj
	lN = d
	lO = c
	lP = e
	lQ = ag
	goto ar
j:
	ur = 0
	us = fX
	ut = fY
	goto a8
a9:
	if t3 == 0 {
		goto s
	}
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp != 0 {
		goto dA
	}
	fX = 493
	fY = ji
	goto j
dx:
	z9 = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[2])))
	Aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(Aa)+72))
	if pg == 0 {
		goto dB
	}
	Ab = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, l0, pf)
	a = m.M
	bf = Ab
dC:
	if bf == 0 {
		goto af
	}
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[19])))
	dK = Fn577(m, Ae)
	a = m.M
	if dK == 0 {
		t2 = bf
		goto ba
	}
	ph = 0
	pi = Fn759(m, bf, dK)
	a = m.M
	if ph <= pi {
		goto dD
	}
	ps = 497
	pt = dK
	pu = bf
	pv = ph
dE:
	pw = 0
	hI = ps
	hJ = pw
	hK = pw
	hL = pt
	hM = pu
	hN = pv
	goto p
dy:
	n6 = 0
	n7 = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[14])))
	zp = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[20])))
	zq = m.Env.PyDict_SetItem(m, ag, zo, zp)
	a = m.M
	if !(n6 <= zq) {
		i7 = 0
		hI = 477
		hJ = i7
		hK = i7
		hL = ag
		hM = i7
		hN = n6
		goto p
	}
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[21])))
	aU = Fn577(m, zs)
	a = m.M
	if aU != 0 {
		goto dF
	}
	on = 0
dG:
	aV = 0
	kf = aV
	kg = aV
	kh = 478
	ki = on
	kj = aV
	kk = aV
	kl = aV
	km = aV
	kn = aV
	ko = aV
	kp = aV
	kq = aV
	goto ac
dH:
	zB = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[8])))
	zC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	op = *(*int32)(unsafe.Add(a, uint32(zC)+72))
	if op == 0 {
		goto dI
	}
	zD = m.T0[op].(func(*base.Module, int32, int32) int32)(m, aj, oo)
	a = m.M
	bH = zD
dJ:
	if bH != 0 {
		goto dK
	}
	a2 = 0
	kf = a2
	kg = a2
	kh = 479
	ki = om
	kj = a2
	kk = a2
	kl = a2
	km = a2
	kn = a2
	ko = a2
	kp = a2
	kq = aj
	goto ac
dF:
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[22])))
	dF = Fn577(m, zu)
	a = m.M
	if dF == 0 {
		aN = 0
		uw = 478
		ux = aN
		uy = aN
		uz = aN
		uA = aN
		uB = aN
		uC = aN
		uD = aN
		uE = aN
		uF = aN
		uG = aU
		uH = aN
		uI = aN
		goto a6
	}
	zv = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[23])))
	zw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(zw)+72))
	if n9 == 0 {
		goto dL
	}
	zx = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, l0, n8)
	a = m.M
	dG = zx
dM:
	if dG != 0 {
		goto dN
	}
	ap = 0
	hQ = ap
	hR = ap
	hS = ap
	hT = b
	hU = f
	hV = 478
	hW = ap
	hX = ap
	hY = ap
	hZ = ap
	h0 = ap
	h1 = ap
	h2 = ap
	h3 = ap
	h4 = ap
	h5 = d
	h6 = c
	h7 = e
	h8 = ag
	h9 = dF
	ia = aU
	ib = ap
	ic = ap
	goto cN
dL:
	zy = m.Env.PyObject_GetAttr(m, l0, n8)
	a = m.M
	dG = zy
	goto dM
dN:
	zz = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	zA = m.G23
	if zz == zA {
		goto dO
	}
	oe = -2147483646
	ja = 0
	of = b + 196
	fu = aU
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dF
	aj = Fn599(m, fu, of, oe)
	a = m.M
	Fn557(m, ja)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < og {
		goto bb
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = oh
	if oh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bb:
	oi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < oi {
		goto bc
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oj
	if oj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bc:
	ok = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ok {
		goto bd
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ol
	if ol != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bd:
	om = 0
	if aj != 0 {
		goto dH
	}
	on = om
	goto dG
dO:
	i8 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	oa = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < oa {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = oa + 1
dQ:
	ob = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < ob {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = ob + 1
dR:
	oc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < oc {
		goto be
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = od
	if od != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
be:
	oe = 3
	ja = i9
	of = b + 192
	fu = i8
	goto dP
dI:
	zE = m.Env.PyObject_GetAttr(m, aj, oo)
	a = m.M
	bH = zE
	goto dJ
dK:
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[24])))
	ah = Fn745(m, bH, zG)
	a = m.M
	if ah == 0 {
		ak = 0
		eW = ak
		eX = ak
		eY = ak
		eZ = b
		e0 = f
		e1 = 479
		e2 = ak
		e3 = ak
		e4 = ak
		e5 = ak
		e6 = ak
		e7 = ak
		e8 = ak
		e9 = ak
		fa = aj
		fb = d
		fc = c
		fd = e
		fe = ag
		ff = ak
		fg = bH
		fh = ak
		fi = ak
		fj = ak
		goto S
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oq {
		goto bf
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = or
	if or != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bf:
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[9])))
	be = Fn577(m, zI)
	a = m.M
	if be == 0 {
		a3 = 0
		kf = a3
		kg = a3
		kh = 480
		ki = a3
		kj = a3
		kk = a3
		kl = a3
		km = a3
		kn = a3
		ko = a3
		kp = ah
		kq = aj
		goto ac
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	zK = m.G23
	if zJ == zK {
		goto dS
	}
	dH = be
	ow = b + 192 | 4
	ox = -2147483647
	gX = 0
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gX
	zL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[10])))
	if bI == 0 {
		oE = dH
		oF = gX
		goto dU
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oy {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = oy + 1
dV:
	p = m.Env.PyObject_Vectorcall(m, dH, ow, ox, bI)
	a = m.M
	Fn557(m, gX)
	a = m.M
	oz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oz {
		goto bg
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oA
	if oA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bg:
	oB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < oB {
		goto bh
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = oC
	if oC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bh:
	if p != 0 {
		goto dW
	}
	oD = 0
	oE = oD
	oF = oD
dU:
	aB = 0
	ey = aB
	ez = aB
	eA = aB
	eB = b
	eC = f
	eD = 480
	eE = oE
	eF = aB
	eG = aB
	eH = aB
	eI = aB
	eJ = aB
	eK = aB
	eL = ah
	eM = aj
	eN = d
	eO = c
	eP = e
	eQ = ag
	eR = aB
	eS = oF
	eT = aB
	eU = aB
	eV = aB
	goto m
dS:
	jb = *(*int32)(unsafe.Add(a, uint32(be)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(be)+12))
	os = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < os {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = os + 1
dX:
	ot = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < ot {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = ot + 1
dY:
	ou = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ou {
		goto bi
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ov
	if ov != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bi:
	dH = jb
	ow = b + 192
	ox = 2
	gX = jc
	goto dT
dW:
	oG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	zM = m.G32
	if oG == zM {
		goto dZ
	}
	zN = m.G31
	if oG != zN {
		goto d0
	}
	oH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oH != 3 {
		fv = oH
		goto bj
	}
	oI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < oJ {
		jd = oI
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = oJ + 1
	zO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jd = zO
d1:
	gZ = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < oK {
		oL = jd
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = oK + 1
	zP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	oL = zP
d2:
	je = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(je)))
	if oM <= 1073741823 {
		oU = gY
		oV = oM
		jh = je
		oW = gZ
		goto bk
	}
	fw = gY
	fx = je
	fy = gZ
bl:
	oX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oX {
		al = fw
		a4 = fx
		a5 = fy
		goto t
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = oY
	if oY == 0 {
		o5 = fw
		o6 = fx
		o7 = p
		o8 = fy
		goto bm
	}
	al = fw
	a4 = fx
	a5 = fy
t:
	ji = 0
	z3 = m.G1
	g3 = Fn737(m, z3+837504, c, a5)
	a = m.M
	if g3 != 0 {
		goto d3
	}
	fX = 488
	fY = ji
	goto j
bm:
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
	al = o5
	a4 = o6
	a5 = o8
	goto t
d4:
	oZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oZ {
		goto bn
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = o0
	if o0 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(zY)+112))
	dI = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	if dI != 0 {
		goto d5
	}
	o1 = 0
	j9 = zX + 20997
	ka = o1
	kb = o1
	goto ae
bo:
	kc = 480
	kd = 0
	goto ad
d0:
	aC = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aC != 0 {
		goto d4
	}
	goto bo
bk:
	*(*int32)(unsafe.Add(a, uint32(jh))) = oV + 1
	fw = oU
	fx = jh
	fy = oW
	goto bl
d6:
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	oR = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < oR {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = oR + 1
d7:
	g1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	oS = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < oS {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = oS + 1
d8:
	jg = *(*int32)(unsafe.Add(a, uint32(p)+24))
	oT = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741824 <= oT {
		fw = g0
		fx = jg
		fy = g1
		goto bl
	}
	oU = g0
	oV = oT
	jh = jg
	oW = g1
	goto bk
bj:
	if fv < 4 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	zQ = m.G1
	zR = m.G26
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	zT = m.Env.PyErr_Format(m, zS, zQ+99663, b)
	a = m.M
	goto bo
dZ:
	oN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oN == 3 {
		goto d6
	}
	fv = oN
	goto bj
d9:
	jf = 0
	oO = 480
	if fv < jf {
		kc = oO
		kd = jf
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fv
	oP = m.G1
	if fv == 1 {
		goto ea
	}
	oQ = 20997
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oP + oQ
	zU = m.G26
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	zW = m.Env.PyErr_Format(m, zV, oP+42843, b+16)
	a = m.M
	kc = oO
	kd = jf
	goto ad
ea:
	oQ = 100125
	goto eb
d5:
	zZ = m.G1
	dJ = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	if dJ == 0 {
		j9 = zZ + 100125
		ka = 1
		kb = 0
		goto ae
	}
	z0 = m.G1
	fz = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	if fz == 0 {
		j9 = z0 + 20997
		ka = 2
		kb = dJ
		goto ae
	}
	o2 = 0
	z1 = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	z2 = Fn736(m, z1, 3)
	a = m.M
	if !(o2 <= z2) {
		aO = 0
		ea = aO
		eb = aO
		ec = aj
		ed = b
		bA = aC
		ee = f
		ef = 480
		eg = dI
		eh = d
		ei = c
		ej = e
		ek = ag
		el = fz
		em = o2
		en = aO
		eo = aO
		ep = dJ
		eq = ah
		er = aO
		es = aO
		et = aO
		eu = aO
		ev = aO
		ew = aO
		ex = aO
		goto g
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < o3 {
		al = dI
		a4 = fz
		a5 = dJ
		goto t
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = o4
	if o4 != 0 {
		al = dI
		a4 = fz
		a5 = dJ
		goto t
	}
	o5 = dI
	o6 = fz
	o7 = aC
	o8 = dJ
	goto bm
d3:
	o9 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < o9 {
		goto bp
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = pa
	if pa != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
bp:
	z4 = m.G1
	g4 = Fn737(m, z4+837524, d, a4)
	a = m.M
	if g4 == 0 {
		fX = 489
		fY = ji
		goto j
	}
	pb = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < pb {
		goto bq
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = pc
	if pc != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
bq:
	z5 = m.G9
	if ah == z5 {
		goto br
	}
	z6 = m.G10
	if ah == z6 {
		goto br
	}
	z7 = m.G5
	if ah != z7 {
		goto ec
	}
br:
	z8 = m.G9
	t3 = base.B2i32(ah == z8)
	goto a9
ec:
	pd = 0
	pe = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if pd <= pe {
		t3 = pe
		goto a9
	}
	ur = pd
	us = 490
	ut = 0
	goto a8
dB:
	Ac = m.Env.PyObject_GetAttr(m, l0, pf)
	a = m.M
	bf = Ac
	goto dC
af:
	aY = 497
	aZ = 0
	goto c
u:
	d2 = 0
	cO = d2
	cP = d2
	cQ = d2
	cR = b
	cS = f
	cT = hv
	cU = hw
	cV = hx
	cW = hy
	cX = hz
	cY = hA
	cZ = hB
	c0 = hC
	c1 = d2
	c2 = d2
	c3 = d
	c4 = c
	c5 = e
	c6 = d2
	c7 = hD
	c8 = hE
	c9 = hF
	goto n
v:
	bo = 0
	hv = hs
	hw = bo
	hx = bo
	hy = bo
	hz = bo
	hA = bo
	hB = bo
	hC = bo
	hD = ht
	hE = bo
	hF = hu
	goto u
ba:
	hs = 497
	ht = t2
	hu = 0
	goto v
bs:
	bZ = 0
	f1 = bZ
	f2 = bZ
	f3 = 499
	f4 = t1
	f5 = bZ
	f6 = bZ
	f7 = bZ
	f8 = bZ
	f9 = bZ
	ga = h
	goto o
bt:
	t0 = 0
	lc = tK
	ld = tL
	le = tM
	lf = tN
	lg = tO
	lh = d
	li = c
	lj = tP
	lk = t0
	ll = tQ
	lm = tR
	ln = tS
	lo = t0
	lp = tT
	lq = tU
	lr = tV
	ls = tW
	lt = tX
	lu = tY
	lv = tZ
	goto ap
bu:
	tK = tv
	tL = tw
	tM = tx
	tN = ty
	tO = tz
	tP = tA
	tQ = tB
	tR = tC
	tS = tD
	tT = tE
	tU = tF
	tV = tG
	tW = tH
	tX = tI
	tY = tJ
	tZ = 0
	goto bt
bv:
	tv = tl
	tw = tm
	tx = tn
	ty = to
	tz = tp
	tA = tq
	tB = tr
	tC = ts
	tD = tt
	tE = tu
	tF = h
	tG = j
	tH = s
	tI = r
	tJ = q
	goto bu
ag:
	fV = 0
	tl = fV
	tm = a8
	tn = fV
	to = t
	tp = jZ
	tq = j0
	tr = fV
	ts = fV
	tt = ae
	tu = fV
	goto bv
ah:
	tj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tj {
		goto bw
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = tk
	if tk != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bw:
	Cm = Fn738(m)
	a = m.M
	if Cm != 0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jX
	Cn = m.G1
	Co = m.G26
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	Cq = m.Env.PyErr_Format(m, Cp, Cn+42843, b+128)
	a = m.M
ed:
	bn = 0
	ey = bn
	ez = bn
	eA = bn
	eB = b
	eC = f
	eD = 501
	eE = bn
	eF = bn
	eG = q
	eH = r
	eI = s
	eJ = j
	eK = h
	eL = bn
	eM = bn
	eN = d
	eO = c
	eP = e
	eQ = 0
	eR = bn
	eS = jY
	eT = ae
	eU = a8
	eV = d0
	goto m
bx:
	u = s7
	v = s8
	w = 0
	x = s9
	k = ta
	y = tb
	z = tc
	A = td
	B = te
	C = tf
	D = tg
	E = th
	F = ti
	goto f
by:
	s6 = 0
	s7 = s5
	s8 = sW
	s9 = sX
	ta = sY
	tb = sZ
	tc = s0
	td = s1
	te = s2
	tf = s3
	tg = s4
	th = s6
	ti = s6
	goto bx
bz:
	m.Env.X_Py_Dealloc(m, sV)
	a = m.M
	sW = sL
	sX = sM
	sY = sN
	sZ = sO
	s0 = sP
	s1 = sQ
	s2 = sR
	s3 = sS
	s4 = sT
	s5 = sU
	goto by
ai:
	hh = 0
	q = hh
	bQ = jA
	r = hh
	as = hh
	s = hh
ee:
	if hg != 0 {
		goto ef
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Bo = m.G31
	rf = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if Bn != Bo {
		goto eg
	}
	if rf <= bQ {
		goto w
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(Bp+bQ<<2)))
	rg = *(*int32)(unsafe.Add(a, uint32(jB)))
	if rg < 1073741824 {
		ri = rg
		jD = jB
		goto bA
	}
	jE = jB
bB:
	rZ = bQ + 1
	a8 = jE
eh:
	Fn557(m, as)
	a = m.M
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[25])))
	bl = Fn577(m, BY)
	a = m.M
	if bl != 0 {
		goto ei
	}
	jN = 0
	hv = 501
	hw = jN
	hx = jN
	hy = q
	hz = r
	hA = s
	hB = j
	hC = h
	hD = ae
	hE = a8
	hF = jN
	goto u
bC:
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[26])))
	if AF == 0 {
		goto k
	}
	AG = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[2])))
	AH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(AH)+72))
	if p4 == 0 {
		goto ej
	}
	AI = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, l0, p3)
	a = m.M
	aD = AI
ek:
	if aD == 0 {
		goto bD
	}
	jo = 526
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[27])))
	dQ = Fn577(m, AL)
	a = m.M
	if dQ == 0 {
		ks = aD
		kt = jo
		goto ab
	}
	p5 = 0
	p6 = Fn759(m, aD, dQ)
	a = m.M
	if p6 < p5 {
		rd = p5
		re = dQ
		goto bE
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < p7 {
		goto bF
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = p8
	if p8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bF:
	if p6 != 0 {
		goto el
	}
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[28])))
	dR = Fn577(m, AN)
	a = m.M
	if dR == 0 {
		ks = aD
		kt = jo
		goto ab
	}
	p9 = 0
	qa = Fn759(m, aD, dR)
	a = m.M
	if qa < p9 {
		rd = p9
		re = dR
		goto bE
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < qb {
		goto bG
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = qc
	if qc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bG:
	qd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qd {
		goto bH
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qe
	if qe != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bH:
	if qa != 0 {
		goto k
	}
	AO = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[2])))
	AP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(AP)+72))
	if qg == 0 {
		goto em
	}
	AQ = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, l0, qf)
	a = m.M
	bM = AQ
en:
	if bM == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bM
	fC = m.Env.PyTuple_FromArray(m, b+192, int32(1))
	a = m.M
	if fC != 0 {
		goto eo
	}
	av = bM
	aw = 526
	ax = d
	ay = c
	az = 0
	goto b
bI:
	jj = 0
	h = m.Env.PyList_New(m, jj)
	a = m.M
	if h != 0 {
		goto ep
	}
	aY = 498
	aZ = jj
	goto c
eq:
	px = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < px {
		goto bJ
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = py
	if py != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bJ:
	pz = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < pz {
		goto bK
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = pA
	if pA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bK:
	if pr == 0 {
		goto bC
	}
	Al = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[8])))
	Am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if pC == 0 {
		goto er
	}
	An = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, l0, pB)
	a = m.M
	bJ = An
es:
	if bJ == 0 {
		goto af
	}
	pD = m.Env.PyObject_IsSubclass(m, bJ, e)
	a = m.M
	if pD == -1 {
		t2 = bJ
		goto ba
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pE {
		goto bL
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pF
	if pF != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bL:
	if pD != 0 {
		goto bC
	}
	goto bI
dD:
	pj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pj {
		goto bM
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pk
	if pk != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bM:
	pl = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < pl {
		goto bN
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = pm
	if pm != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bN:
	if pi != 0 {
		goto bI
	}
	Af = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[2])))
	Ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	po = *(*int32)(unsafe.Add(a, uint32(Ag)+72))
	if po == 0 {
		goto et
	}
	Ah = m.T0[po].(func(*base.Module, int32, int32) int32)(m, l0, pn)
	a = m.M
	bg = Ah
eu:
	if bg == 0 {
		goto af
	}
	pp = 497
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[28])))
	dL = Fn577(m, Ak)
	a = m.M
	if dL != 0 {
		goto ev
	}
	g5 = 0
	hI = pp
	hJ = g5
	hK = g5
	hL = bg
	hM = g5
	hN = g5
	goto p
et:
	Ai = m.Env.PyObject_GetAttr(m, l0, pn)
	a = m.M
	bg = Ai
	goto eu
ev:
	pq = 0
	pr = Fn759(m, bg, dL)
	a = m.M
	if pq <= pr {
		goto eq
	}
	ps = pp
	pt = bg
	pu = dL
	pv = pq
	goto dE
er:
	Ao = m.Env.PyObject_GetAttr(m, l0, pB)
	a = m.M
	bJ = Ao
	goto es
ep:
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[21])))
	aH = Fn577(m, Aq)
	a = m.M
	if aH == 0 {
		t1 = jj
		goto bs
	}
	g6 = 499
	g7 = 0
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[29])))
	bK = Fn577(m, As)
	a = m.M
	if bK == 0 {
		fA = 0
		v9 = fA
		wa = fA
		wb = aH
		wc = g6
		wd = d
		we = c
		wf = g7
		wg = fA
		wh = fA
		wi = fA
		wj = h
		goto cK
	}
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[22])))
	dM = Fn577(m, Au)
	a = m.M
	if dM == 0 {
		aI = 0
		wA = aI
		wB = aI
		wC = aI
		wD = aH
		wE = g6
		wF = d
		wG = c
		wH = g7
		wI = aI
		wJ = aI
		wK = aI
		wL = bK
		wM = aI
		wN = h
		wO = aI
		wP = aI
		wQ = aI
		wR = aI
		wS = aI
		goto cM
	}
	dN = Fn579(m, bK, dM)
	a = m.M
	if dN == 0 {
		aq = 0
		ea = aq
		eb = aq
		ec = aq
		ed = b
		bA = aH
		ee = f
		ef = g6
		eg = dM
		eh = d
		ei = c
		ej = e
		ek = g7
		el = aq
		em = aq
		en = aq
		eo = aq
		ep = bK
		eq = aq
		er = h
		es = aq
		et = aq
		eu = aq
		ev = aq
		ew = aq
		ex = aq
		goto g
	}
	pG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < pG {
		goto bO
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = pH
	if pH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bO:
	pI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < pI {
		goto bP
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = pJ
	if pJ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bP:
	Av = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[30])))
	Aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(Aw)+72))
	if pL == 0 {
		goto ew
	}
	Ax = m.T0[pL].(func(*base.Module, int32, int32) int32)(m, l0, pK)
	a = m.M
	dO = Ax
ex:
	if dO != 0 {
		goto ey
	}
	am = 0
	ea = am
	eb = am
	ec = am
	ed = b
	bA = aH
	ee = f
	ef = g6
	eg = am
	eh = d
	ei = c
	ej = e
	ek = g7
	el = am
	em = am
	en = am
	eo = am
	ep = am
	eq = am
	er = h
	es = am
	et = am
	eu = am
	ev = am
	ew = am
	ex = dN
	goto g
ew:
	Ay = m.Env.PyObject_GetAttr(m, l0, pK)
	a = m.M
	dO = Ay
	goto ex
ey:
	Az = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	AA = m.G23
	if Az == AA {
		goto ez
	}
	fB = aH
	pQ = -2147483646
	jm = 0
	pR = b + 196
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jm
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dN
	j = Fn599(m, fB, pR, pQ)
	a = m.M
	Fn557(m, jm)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < pS {
		goto bQ
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = pT
	if pT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bQ:
	pU = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < pU {
		goto bR
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = pV
	if pV != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bR:
	pW = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pW {
		goto bS
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pX
	if pX != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bS:
	jn = 0
	if j == jn {
		t1 = jn
		goto bs
	}
	pY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	AB = m.G31
	if pY == AB {
		goto eB
	}
	AC = m.G32
	if pY != AC {
		goto eC
	}
eB:
	pZ = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p0 {
		hg = pZ
		jA = pZ
		ae = j
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p0 + 1
	p1 = 0
	hg = p1
	jA = p1
	ae = j
	goto ai
ez:
	jk = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < pM {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = pM + 1
eD:
	pN = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < pN {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = pN + 1
eE:
	pO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pO {
		goto bT
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pP
	if pP != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bT:
	fB = jk
	pQ = 3
	jm = jl
	pR = b + 192
	goto eA
eC:
	g8 = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if g8 == 0 {
		dP = 0
		f1 = dP
		f2 = dP
		f3 = 500
		f4 = jn
		f5 = dP
		f6 = dP
		f7 = dP
		f8 = dP
		f9 = j
		ga = h
		goto o
	}
	AD = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(AD)+112))
	if p2 != 0 {
		hg = p2
		jA = -1
		ae = g8
		goto ai
	}
	bL = 0
	hv = 500
	hw = bL
	hx = bL
	hy = bL
	hz = bL
	hA = bL
	hB = j
	hC = h
	hD = g8
	hE = bL
	hF = bL
	goto u
bD:
	aY = 526
	aZ = 0
	goto c
bE:
	aQ = 0
	tv = aQ
	tw = aQ
	tx = aQ
	ty = aD
	tz = jo
	tA = rd
	tB = aQ
	tC = aQ
	tD = re
	tE = aQ
	tF = aQ
	tG = aQ
	tH = aQ
	tI = aQ
	tJ = aQ
	goto bu
k:
	qq = 527
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[9])))
	bh = Fn577(m, AV)
	a = m.M
	if bh != 0 {
		goto eF
	}
	aY = qq
	aZ = 0
	goto c
ej:
	AJ = m.Env.PyObject_GetAttr(m, l0, p3)
	a = m.M
	aD = AJ
	goto ek
el:
	qo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qo {
		goto k
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qp
	if qp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto k
em:
	AR = m.Env.PyObject_GetAttr(m, l0, qf)
	a = m.M
	bM = AR
	goto en
eo:
	qh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qh {
		goto bU
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qi
	if qi != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bU:
	qj = 0
	AS = m.G37
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	Fn626(m, AT, fC, qj)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(fC)))
	if !(qk <= 1073741823) {
		aY = 526
		aZ = qj
		goto c
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = ql
	an = 0
	qm = 526
	if ql == an {
		w6 = an
		w7 = an
		w8 = an
		w9 = b
		xa = f
		xb = qm
		xc = an
		xd = an
		xe = an
		xf = an
		xg = an
		xh = an
		xi = an
		xj = an
		xk = d
		xl = c
		xm = e
		xn = an
		xo = an
		xp = fC
		goto cP
	}
	qn = 0
	vN = qn
	vO = qm
	vP = qn
	vQ = an
	goto cT
eF:
	AW = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	AX = m.G23
	if AW == AX {
		goto eG
	}
	fD = 0
	bN = bh
	qv = b + 192 | 4
	qw = -2147483647
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fD
	AY = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[31])))
	if bO == 0 {
		goto eI
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qx {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = qx + 1
eJ:
	n = m.Env.PyObject_Vectorcall(m, bN, qv, qw, bO)
	a = m.M
	Fn557(m, fD)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qy {
		goto bV
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qz
	if qz != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bV:
	qA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qA {
		goto bW
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qB
	if qB != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bW:
	jr = 0
	if n == jr {
		aY = qq
		aZ = jr
		goto c
	}
	qC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	AZ = m.G32
	if qC == AZ {
		goto eK
	}
	A0 = m.G31
	if qC != A0 {
		goto eL
	}
	qD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if qD != 3 {
		fE = qD
		goto bX
	}
	qE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(qE)))
	qF = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < qF {
		js = qE
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = qF + 1
	A1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	js = A1
eM:
	ha = *(*int32)(unsafe.Add(a, uint32(js)+4))
	qG = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < qG {
		qH = js
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = qG + 1
	A2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	qH = A2
eN:
	jt = *(*int32)(unsafe.Add(a, uint32(qH)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(jt)))
	if qI <= 1073741823 {
		jw = jt
		qQ = g9
		qR = qI
		qS = ha
		goto bY
	}
	fF = jt
	fG = g9
	fH = ha
bZ:
	qT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qT {
		a6 = fF
		bi = fG
		a7 = fH
		goto x
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qU
	if qU == 0 {
		q1 = fF
		q2 = fG
		q3 = fH
		q4 = n
		goto b0
	}
	a6 = fF
	bi = fG
	a7 = fH
x:
	Bg = m.G1
	he = Fn737(m, Bg+837504, c, a7)
	a = m.M
	if he != 0 {
		goto eO
	}
	ra = 536
eP:
	aP = 0
	G = a7
	H = a6
	I = aP
	J = aP
	K = aP
	L = bi
	N = b
	O = f
	P = ra
	Q = jr
	R = aP
	S = aP
	T = aP
	U = aP
	V = aP
	W = aP
	X = aP
	Y = aP
	Z = d
	aa = c
	ab = e
	goto a
eG:
	jp = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < qr {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = qr + 1
eQ:
	qs = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < qs {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = qs + 1
eR:
	qt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qt {
		goto b1
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qu
	if qu != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
b1:
	fD = jq
	bN = jp
	qv = b + 192
	qw = 2
	goto eH
aj:
	rb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < rb {
		goto b2
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = rc
	if rc != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b2:
	Bi = Fn738(m)
	a = m.M
	if Bi != 0 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jy
	Bj = m.G1
	Bk = m.G26
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = m.Env.PyErr_Format(m, Bl, Bj+42843, b+80)
	a = m.M
eS:
	ao = 0
	ey = ao
	ez = ao
	eA = ao
	eB = b
	eC = f
	eD = 527
	eE = dS
	eF = ao
	eG = ao
	eH = ao
	eI = ao
	eJ = ao
	eK = ao
	eL = ao
	eM = ao
	eN = d
	eO = c
	eP = e
	eQ = 0
	eR = ao
	eS = jx
	eT = ao
	eU = ao
	eV = ao
	goto m
eI:
	q9 = 527
	g = 0
	if fD == g {
		id = g
		ie = g
		ig = g
		ih = b
		ii = f
		ij = q9
		ik = bN
		il = g
		im = g
		in = g
		io = g
		ip = g
		iq = g
		ir = g
		is = g
		it = d
		iu = c
		iv = e
		iw = g
		ix = g
		iy = g
		goto cO
	}
	ea = g
	eb = g
	ec = g
	ed = b
	bA = fD
	ee = f
	ef = q9
	eg = bN
	eh = d
	ei = c
	ej = e
	ek = g
	el = g
	em = g
	en = g
	eo = g
	ep = g
	eq = g
	er = g
	es = g
	et = g
	eu = g
	ev = g
	ew = g
	ex = g
	goto g
b0:
	m.Env.X_Py_Dealloc(m, q4)
	a = m.M
	a6 = q1
	bi = q2
	a7 = q3
	goto x
eT:
	qV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qV {
		goto b3
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qW
	if qW != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b3:
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(Bb)+112))
	dS = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if dS != 0 {
		goto eU
	}
	qX = 0
	jx = qX
	jy = Ba + 20997
	jz = qX
	goto aj
b4:
	hs = 527
	ht = n
	hu = 0
	goto v
eL:
	aE = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aE != 0 {
		goto eT
	}
	goto b4
bY:
	*(*int32)(unsafe.Add(a, uint32(jw))) = qR + 1
	fF = jw
	fG = qQ
	fH = qS
	goto bZ
eV:
	hb = *(*int32)(unsafe.Add(a, uint32(n)+16))
	qN = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < qN {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = qN + 1
eW:
	hc = *(*int32)(unsafe.Add(a, uint32(n)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < qO {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = qO + 1
eX:
	jv = *(*int32)(unsafe.Add(a, uint32(n)+24))
	qP = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741824 <= qP {
		fF = jv
		fG = hb
		fH = hc
		goto bZ
	}
	jw = jv
	qQ = hb
	qR = qP
	qS = hc
	goto bY
bX:
	if fE < 4 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	A3 = m.G1
	A4 = m.G26
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = m.Env.PyErr_Format(m, A5, A3+99663, b+48)
	a = m.M
	goto b4
eK:
	qJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if qJ == 3 {
		goto eV
	}
	fE = qJ
	goto bX
eY:
	ju = 0
	qK = 527
	if fE < ju {
		hs = qK
		ht = n
		hu = ju
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fE
	qL = m.G1
	if fE == 1 {
		goto eZ
	}
	qM = 20997
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qL + qM
	A7 = m.G26
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_Format(m, A8, qL+42843, b+64)
	a = m.M
	hs = qK
	ht = n
	hu = ju
	goto v
eZ:
	qM = 100125
	goto e0
eU:
	Bc = m.G1
	dT = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if dT == 0 {
		jx = 0
		jy = Bc + 100125
		jz = 1
		goto aj
	}
	Bd = m.G1
	fI = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if fI == 0 {
		jx = dT
		jy = Bd + 20997
		jz = 2
		goto aj
	}
	qY = 0
	Be = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	Bf = Fn736(m, Be, 3)
	a = m.M
	if !(qY <= Bf) {
		ar = 0
		ea = ar
		eb = ar
		ec = ar
		ed = b
		bA = fI
		ee = f
		ef = 527
		eg = dS
		eh = d
		ei = c
		ej = e
		ek = qY
		el = dT
		em = ar
		en = ar
		eo = ar
		ep = ar
		eq = ar
		er = ar
		es = ar
		et = ar
		eu = ar
		ev = ar
		ew = ar
		ex = aE
		goto g
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < qZ {
		a6 = fI
		bi = dS
		a7 = dT
		goto x
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = q0
	if q0 != 0 {
		a6 = fI
		bi = dS
		a7 = dT
		goto x
	}
	q1 = fI
	q2 = dS
	q3 = dT
	q4 = aE
	goto b0
eO:
	q5 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < q5 {
		goto b5
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = q6
	if q6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
b5:
	Bh = m.G1
	hf = Fn737(m, Bh+837524, d, a6)
	a = m.M
	if hf == 0 {
		ra = 537
		goto eP
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if !(q7 <= 1073741823) {
		bP = 0
		sW = a6
		sX = bP
		sY = bi
		sZ = bP
		s0 = bP
		s1 = bP
		s2 = bP
		s3 = bP
		s4 = bP
		s5 = a7
		goto by
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = q8
	ad = 0
	if q8 != 0 {
		u = a7
		v = a6
		w = ad
		x = ad
		k = bi
		y = ad
		z = ad
		A = ad
		B = ad
		C = ad
		D = ad
		E = ad
		F = ad
		goto f
	}
	sL = a6
	sM = ad
	sN = bi
	sO = ad
	sP = ad
	sQ = ad
	sR = ad
	sS = ad
	sT = ad
	sU = a7
	sV = hf
	goto bz
e1:
	bm = 0
	cs = bm
	ct = bm
	cu = bm
	cv = b
	cw = f
	cx = jV
	cy = bm
	cz = bm
	cA = bW
	cB = bX
	cC = bY
	cD = j
	cE = h
	cF = bm
	cG = bm
	cH = d
	cI = c
	cJ = e
	cK = 0
	cL = ae
	cM = a8
	cN = bm
	goto i
b6:
	hv = rV
	hw = rW
	hx = 0
	hy = q
	hz = r
	hA = s
	hB = j
	hC = h
	hD = rX
	hE = as
	hF = rY
	goto u
b7:
	rV = rS
	rW = 0
	rX = rT
	rY = rU
	goto b6
w:
	rl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < rl {
		goto b8
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rm
	if rm != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b8:
	rn = 0
	fJ = m.Env.PyObject_Size(m, j)
	a = m.M
	if fJ != -1 {
		goto e2
	}
	fO = 513
	fP = rn
y:
	rR = 0
	f1 = as
	f2 = rR
	f3 = fO
	f4 = fP
	f5 = rR
	f6 = q
	f7 = r
	f8 = s
	f9 = j
	ga = h
	goto o
ef:
	rj = m.T0[hg].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if rj != 0 {
		rZ = bQ
		a8 = rj
		goto eh
	}
	rk = m.Env.PyErr_Occurred(m)
	a = m.M
	if rk == 0 {
		goto w
	}
	Bq = m.G27
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	Bs = Fn614(m, rk, Br)
	a = m.M
	if Bs != 0 {
		goto e3
	}
	rS = 500
	rT = ae
	rU = 0
	goto b7
bA:
	*(*int32)(unsafe.Add(a, uint32(jD))) = ri + 1
	jE = jD
	goto bB
eg:
	if rf <= bQ {
		goto w
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ae+16+bQ<<2)))
	rh = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < rh {
		jE = jC
		goto bB
	}
	ri = rh
	jD = jC
	goto bA
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
e2:
	Bt = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[2])))
	Bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(Bu)+72))
	if rp == 0 {
		goto e4
	}
	Bv = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, l0, ro)
	a = m.M
	bj = Bv
e5:
	if bj != 0 {
		goto e6
	}
	fO = 514
	fP = rn
	goto y
e4:
	Bw = m.Env.PyObject_GetAttr(m, l0, ro)
	a = m.M
	bj = Bw
	goto e5
e6:
	Bx = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[28])))
	dU = Fn577(m, By)
	a = m.M
	if dU == 0 {
		rS = 514
		rT = bj
		rU = 0
		goto b7
	}
	rq = 0
	rr = Fn759(m, bj, dU)
	a = m.M
	if rq <= rr {
		goto e7
	}
	jH = dU
	jI = 514
	jJ = rq
	jK = bj
b9:
	fM = 0
	tl = fM
	tm = as
	tn = fM
	to = jH
	tp = jI
	tq = jJ
	tr = fM
	ts = fM
	tt = jK
	tu = fM
	goto bv
ca:
	rV = 515
	rW = 0
	rX = fK
	rY = rQ
	goto b6
ak:
	fN = 0
	wk = fN
	wl = as
	wm = fN
	wn = aW
	wo = jL
	wp = d
	wq = c
	wr = jM
	ws = fN
	wt = fN
	wu = fN
	wv = h
	ww = j
	wx = s
	wy = r
	wz = q
	goto cL
e7:
	rs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rs {
		goto cb
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rt
	if rt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cb:
	ru = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ru {
		goto cc
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = rv
	if rv != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cc:
	if rr == 0 {
		goto e8
	}
	if fJ != 1 {
		goto e9
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Bz == 0 {
		goto fa
	}
	BA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(BA)))
	rw = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < rw {
		aJ = hi
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = rw + 1
	aJ = hi
al:
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR != 0 {
		goto fb
	}
	rC = 0
	f1 = as
	f2 = rC
	f3 = 516
	f4 = rC
	f5 = aJ
	f6 = q
	f7 = r
	f8 = s
	f9 = j
	ga = h
	goto o
e8:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW != 0 {
		goto fc
	}
	fO = 519
	fP = 0
	goto y
e9:
	fK = m.Env.PyDict_New(m)
	a = m.M
	if fK != 0 {
		goto fd
	}
	fO = 515
	fP = 0
	goto y
fa:
	rx = 0
	ry = Fn727(m, h, rx)
	a = m.M
	if ry != 0 {
		aJ = ry
		goto al
	}
	fO = 515
	fP = rx
	goto y
fd:
	rz = 0
	rA = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[14])))
	BC = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[15])))
	BD = m.Env.PyDict_SetItem(m, fK, BB, BC)
	a = m.M
	if BD < rz {
		rQ = rz
		goto ca
	}
	rB = 0
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[16])))
	BG = m.Env.PyDict_SetItem(m, fK, BF, h)
	a = m.M
	if BG < rB {
		rQ = rB
		goto ca
	}
	aJ = fK
	goto al
fb:
	rD = 516
	bS = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bS == 0 {
		dV = 0
		kD = dV
		kE = as
		kF = dV
		kG = bR
		kH = rD
		kI = d
		kJ = c
		kK = dV
		kL = dV
		kM = dV
		kN = dV
		kO = h
		kP = j
		kQ = s
		kR = r
		kS = q
		kT = aJ
		goto an
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < rE {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rE + 1
fe:
	BH = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(BH))) = aJ
	rF = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[32])))
	BK = m.Env.PyDict_SetItem(m, bR, BJ, bS)
	a = m.M
	if !(rF <= BK) {
		fL = 0
		tK = fL
		tL = as
		tM = fL
		tN = bR
		tO = rD
		tP = rF
		tQ = fL
		tR = fL
		tS = bS
		tT = fL
		tU = h
		tV = j
		tW = s
		tX = r
		tY = q
		tZ = aJ
		goto bt
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if !(rG <= 1073741823) {
		hj = 0
		s7 = hj
		s8 = hj
		s9 = as
		ta = bR
		tb = aJ
		tc = q
		td = r
		te = s
		tf = j
		tg = h
		th = hj
		ti = hj
		goto bx
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rH
	bk = 0
	if rH == bk {
		sL = bk
		sM = as
		sN = bR
		sO = aJ
		sP = q
		sQ = r
		sR = s
		sS = j
		sT = h
		sU = bk
		sV = bS
		goto bz
	}
	u = bk
	v = bk
	w = bk
	x = as
	k = bR
	y = aJ
	z = q
	A = r
	B = s
	C = j
	D = h
	E = bk
	F = bk
	goto f
fc:
	jF = 0
	jG = 519
	rI = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[14])))
	BM = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[15])))
	BN = m.Env.PyDict_SetItem(m, aW, BL, BM)
	a = m.M
	if BN < jF {
		jL = jG
		jM = jF
		goto ak
	}
	dW = m.Env.PyLong_FromSsize_t(m, fJ)
	a = m.M
	if dW == 0 {
		jL = 520
		jM = jF
		goto ak
	}
	rJ = 0
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[33])))
	BQ = m.Env.PyDict_SetItem(m, aW, BP, dW)
	a = m.M
	if BQ < rJ {
		jH = aW
		jI = jG
		jJ = rJ
		jK = dW
		goto b9
	}
	rK = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < rK {
		goto cd
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = rL
	if rL != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cd:
	dX = m.Env.PyLong_FromSsize_t(m, fJ)
	a = m.M
	if dX == 0 {
		jL = 521
		jM = 0
		goto ak
	}
	rM = 0
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[34])))
	BT = m.Env.PyDict_SetItem(m, aW, BS, dX)
	a = m.M
	if BT < rM {
		jH = aW
		jI = jG
		jJ = rM
		jK = dX
		goto b9
	}
	rN = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < rN {
		goto ce
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = rO
	if rO != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
ce:
	if fJ < 1 {
		goto ff
	}
	rP = 0
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[16])))
	BW = m.Env.PyObject_SetItem(m, aW, BV, h)
	a = m.M
	if !(rP <= BW) {
		bT = 0
		G = bT
		H = bT
		I = bT
		J = as
		K = bT
		L = aW
		N = b
		O = f
		P = 524
		Q = rP
		R = bT
		S = q
		T = r
		U = s
		V = j
		W = h
		X = bT
		Y = bT
		Z = d
		aa = c
		ab = e
		goto a
	}
ff:
	dY = 0
	u = dY
	v = dY
	w = dY
	x = as
	k = aW
	y = dY
	z = q
	A = r
	B = s
	C = j
	D = h
	E = dY
	F = dY
	goto f
ei:
	BZ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	B0 = m.G23
	if BZ == B0 {
		goto fg
	}
	r4 = -2147483647
	hk = 0
	r5 = b + 192 | 4
	dZ = bl
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hk
	B1 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[10])))
	if bU == 0 {
		sc = hk
		sd = dZ
		goto fi
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r6 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = r6 + 1
fj:
	t = m.Env.PyObject_Vectorcall(m, dZ, r5, r4, bU)
	a = m.M
	Fn557(m, hk)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r7 {
		goto cf
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = r8
	if r8 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cf:
	r9 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < r9 {
		goto cg
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = sa
	if sa != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cg:
	if t != 0 {
		goto fk
	}
	sb = 0
	sc = sb
	sd = sb
fi:
	bV = 0
	cs = bV
	ct = bV
	cu = bV
	cv = b
	cw = f
	cx = 501
	cy = sc
	cz = bV
	cA = q
	cB = r
	cC = s
	cD = j
	cE = h
	cF = bV
	cG = bV
	cH = d
	cI = c
	cJ = e
	cK = bV
	cL = ae
	cM = a8
	cN = sd
	goto i
fg:
	jO = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < r0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = r0 + 1
fl:
	r1 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < r1 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = r1 + 1
fm:
	r2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < r2 {
		goto ch
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = r3
	if r3 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ch:
	r4 = 2
	hk = jP
	r5 = b + 192
	dZ = jO
	goto fh
fk:
	se = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B2 = m.G32
	if se == B2 {
		goto fn
	}
	B3 = m.G31
	if se != B3 {
		goto fo
	}
	sf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if sf != 3 {
		fQ = sf
		goto ci
	}
	sg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(sg)))
	sh = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < sh {
		jQ = sg
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = sh + 1
	B4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	jQ = B4
fp:
	hm = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	si = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < si {
		sj = jQ
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(hm))) = si + 1
	B5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	sj = B5
fq:
	jR = *(*int32)(unsafe.Add(a, uint32(sj)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(jR)))
	if sk <= 1073741823 {
		jU = jR
		ss = sk
		st = hm
		su = hl
		goto cj
	}
	fR = jR
	fS = hm
	fT = hl
ck:
	sv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sv {
		bW = fR
		bX = fS
		bY = fT
		goto z
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sw
	if sw == 0 {
		sD = t
		sE = fR
		sF = fS
		sG = fT
		goto cl
	}
	bW = fR
	bX = fS
	bY = fT
z:
	Fn557(m, s)
	a = m.M
	Fn557(m, r)
	a = m.M
	Fn557(m, q)
	a = m.M
	Cj = m.G1
	hq = Fn737(m, Cj+837504, c, bX)
	a = m.M
	if hq != 0 {
		goto fr
	}
	jV = 509
cm:
	goto e1
cl:
	m.Env.X_Py_Dealloc(m, sD)
	a = m.M
	bW = sE
	bX = sF
	bY = sG
	goto z
fs:
	sx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sx {
		goto cn
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sy
	if sy != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cn:
	Cd = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(Ce)+112))
	d0 = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if d0 != 0 {
		goto ft
	}
	sz = 0
	jW = sz
	jX = Cd + 20997
	jY = sz
	goto ah
co:
	jZ = 501
	j0 = 0
	goto ag
fo:
	aF = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if aF != 0 {
		goto fs
	}
	goto co
cj:
	*(*int32)(unsafe.Add(a, uint32(jU))) = ss + 1
	fR = jU
	fS = st
	fT = su
	goto ck
fu:
	hn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	sp = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < sp {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = sp + 1
fv:
	ho = *(*int32)(unsafe.Add(a, uint32(t)+20))
	sq = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < sq {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = sq + 1
fw:
	jT = *(*int32)(unsafe.Add(a, uint32(t)+24))
	sr = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741824 <= sr {
		fR = jT
		fS = ho
		fT = hn
		goto ck
	}
	jU = jT
	ss = sr
	st = ho
	su = hn
	goto cj
ci:
	if fQ < 4 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	B6 = m.G1
	B7 = m.G26
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	B9 = m.Env.PyErr_Format(m, B8, B6+99663, b+96)
	a = m.M
	goto co
fn:
	sl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if sl == 3 {
		goto fu
	}
	fQ = sl
	goto ci
fx:
	jS = 0
	sm = 501
	if fQ < jS {
		jZ = sm
		j0 = jS
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fQ
	sn = m.G1
	if fQ == 1 {
		goto fy
	}
	so = 20997
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sn + so
	Ca = m.G26
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cc = m.Env.PyErr_Format(m, Cb, sn+42843, b+112)
	a = m.M
	jZ = sm
	j0 = jS
	goto ag
fy:
	so = 100125
	goto fz
ft:
	Cf = m.G1
	d1 = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if d1 == 0 {
		jW = 1
		jX = Cf + 100125
		jY = 0
		goto ah
	}
	Cg = m.G1
	fU = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if fU == 0 {
		jW = 2
		jX = Cg + 20997
		jY = d1
		goto ah
	}
	sA = 0
	Ch = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	Ci = Fn736(m, Ch, 3)
	a = m.M
	if !(sA <= Ci) {
		vx = 501
		vy = fU
		vz = sA
		vA = q
		vB = r
		vC = s
		vD = j
		vE = h
		vF = aF
		vG = d1
		vH = ae
		vI = a8
		vJ = d0
		goto aF
	}
	sB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < sB {
		bW = fU
		bX = d1
		bY = d0
		goto z
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = sC
	if sC != 0 {
		bW = fU
		bX = d1
		bY = d0
		goto z
	}
	sD = aF
	sE = fU
	sF = d1
	sG = d0
	goto cl
fr:
	sH = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < sH {
		goto cp
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = sI
	if sI != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
cp:
	Ck = m.G1
	hr = Fn737(m, Ck+837524, d, bW)
	a = m.M
	if hr == 0 {
		jV = 510
		goto cm
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < sJ {
		goto cq
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = sK
	if sK != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
cq:
	Cl = Fn760(m, h, bY)
	a = m.M
	if Cl != -1 {
		q = bW
		bQ = rZ
		r = bX
		as = a8
		s = bY
		goto ee
	}
	jV = 511
	goto cm
am:
	b1 = 0
	cO = a5
	cP = a4
	cQ = al
	cR = b
	cS = f
	cT = j6
	cU = j7
	cV = b1
	cW = b1
	cX = b1
	cY = b1
	cZ = b1
	c0 = b1
	c1 = ah
	c2 = aj
	c3 = d
	c4 = c
	c5 = e
	c6 = ag
	c7 = bp
	c8 = b1
	c9 = j8
	goto n
cr:
	j6 = t4
	j7 = 0
	j8 = uq
	goto am
s:
	CD = m.G9
	if al == CD {
		goto cs
	}
	CE = m.G10
	if al == CE {
		goto cs
	}
	CF = m.G5
	if al != CF {
		goto fA
	}
cs:
	CG = m.G9
	uo = base.B2i32(al == CG)
fB:
	if uo == 0 {
		goto ct
	}
	up = 0
	CH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[35])))
	CJ = m.Env.PyObject_SetItem(m, ag, CI, al)
	a = m.M
	if up <= CJ {
		goto ct
	}
	fX = 496
	fY = up
	goto j
dA:
	j1 = 0
	t4 = 493
	Cr = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[36])))
	bq = Fn577(m, Cs)
	a = m.M
	if bq == j1 {
		uq = j1
		goto cr
	}
	Ct = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[37])))
	Cu = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(Cu)+72))
	if t6 == 0 {
		goto fC
	}
	Cv = m.T0[t6].(func(*base.Module, int32, int32) int32)(m, bq, t5)
	a = m.M
	a9 = Cv
fD:
	if a9 == 0 {
		j6 = t4
		j7 = bq
		j8 = j1
		goto am
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < t7 {
		goto cu
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = t8
	if t8 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cu:
	Cx = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Cy = m.G23
	if Cx == Cy {
		goto fE
	}
	ud = -2147483647
	fW = a9
	j4 = 0
	ue = b + 196
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j4
	d3 = Fn599(m, fW, ue, ud)
	a = m.M
	Fn557(m, j4)
	a = m.M
	uf = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < uf {
		goto cv
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ug
	if ug != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
cv:
	j5 = 0
	if d3 == j5 {
		uq = j5
		goto cr
	}
	Cz = m.Env.PyDict_SetItem(m, bp, d3, al)
	a = m.M
	if 0 <= Cz {
		goto fG
	}
	ba = 0
	eW = a5
	eX = a4
	eY = al
	eZ = b
	e0 = f
	e1 = 493
	e2 = ba
	e3 = ba
	e4 = ba
	e5 = ba
	e6 = ba
	e7 = ba
	e8 = ba
	e9 = ah
	fa = aj
	fb = d
	fc = c
	fd = e
	fe = ag
	ff = ba
	fg = d3
	fh = bp
	fi = ba
	fj = j5
	goto S
fC:
	Cw = m.Env.PyObject_GetAttr(m, bq, t5)
	a = m.M
	a9 = Cw
	goto fD
fE:
	j2 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	t9 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < t9 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = t9 + 1
fH:
	ua = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < ua {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = ua + 1
fI:
	ub = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ub {
		goto cw
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = uc
	if uc != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cw:
	ud = 2
	fW = j2
	j4 = j3
	ue = b + 192
	goto fF
fG:
	uh = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < uh {
		goto cx
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ui
	if ui != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cx:
	uj = 0
	CA = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[38])))
	CC = m.Env.PyObject_SetItem(m, ag, CB, bp)
	a = m.M
	if !(uj <= CC) {
		j6 = 493
		j7 = 0
		j8 = uj
		goto am
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < uk {
		goto s
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ul
	if ul != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto s
fA:
	um = 0
	un = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if um <= un {
		uo = un
		goto fB
	}
	fX = 494
	fY = um
	goto j
ct:
	b0 = 0
	u = a5
	v = a4
	w = al
	x = b0
	k = ag
	y = b0
	z = b0
	A = b0
	B = b0
	C = b0
	D = b0
	E = ah
	F = aj
	goto f
c0:
	CS = m.Env.PyObject_GetAttr(m, l0, uJ)
	a = m.M
	bs = CS
	goto c1
c2:
	CT = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[39])))
	CU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uN = *(*int32)(unsafe.Add(a, uint32(CU)+72))
	if uN == 0 {
		goto fJ
	}
	CV = m.T0[uN].(func(*base.Module, int32, int32) int32)(m, l0, uM)
	a = m.M
	b3 = CV
fK:
	if b3 != 0 {
		goto fL
	}
	uO = 0
	cO = u
	cP = v
	cQ = w
	cR = b
	cS = f
	cT = 540
	cU = uO
	cV = y
	cW = z
	cX = A
	cY = B
	cZ = C
	c0 = D
	c1 = E
	c2 = F
	c3 = d
	c4 = c
	c5 = e
	c6 = k
	c7 = bs
	c8 = x
	c9 = uO
	goto n
fJ:
	CW = m.Env.PyObject_GetAttr(m, l0, uM)
	a = m.M
	b3 = CW
	goto fK
fL:
	uP = 0
	uQ = Fn761(m, bs, b3)
	a = m.M
	if uP <= uQ {
		goto fM
	}
	u2 = b3
	u3 = 540
	u4 = uP
	u5 = bs
fN:
	lc = u
	ld = x
	le = F
	lf = u2
	lg = u3
	lh = d
	li = c
	lj = k
	lk = u4
	ll = w
	lm = v
	ln = u5
	lo = 0
	lp = E
	lq = D
	lr = C
	ls = B
	lt = A
	lu = z
	lv = y
	goto ap
l:
	f0 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f0 != 0 {
		goto fO
	}
	G = u
	H = v
	I = w
	J = x
	K = d5
	L = k
	N = b
	O = f
	P = 548
	Q = d6
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fP:
	u6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < u6 {
		goto cy
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = u7
	if u7 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cy:
	u8 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < u8 {
		goto cz
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = u9
	if u9 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cz:
	C3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(C3)+72))
	if u1 == 0 {
		goto fQ
	}
	C4 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[8])))
	if hG == 0 {
		goto fR
	}
	C5 = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, l0, va)
	a = m.M
	ku = C5
fS:
	if ku != 0 {
		aX = ku
		goto cA
	}
	vb = 0
	G = u
	H = v
	I = w
	J = x
	K = vb
	L = k
	N = b
	O = f
	P = 542
	Q = vb
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fM:
	uR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < uR {
		goto cB
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = uS
	if uS != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cB:
	uT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < uT {
		goto cC
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = uU
	if uU != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cC:
	if uQ == 0 {
		uV = 0
		d5 = uV
		d6 = uV
		goto l
	}
	CX = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[2])))
	CY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uX = *(*int32)(unsafe.Add(a, uint32(CY)+72))
	if uX == 0 {
		goto fT
	}
	CZ = m.T0[uX].(func(*base.Module, int32, int32) int32)(m, l0, uW)
	a = m.M
	bt = CZ
fU:
	if bt != 0 {
		goto fV
	}
	uY = 0
	G = u
	H = v
	I = w
	J = x
	K = uY
	L = k
	N = b
	O = f
	P = 541
	Q = uY
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fT:
	C0 = m.Env.PyObject_GetAttr(m, l0, uW)
	a = m.M
	bt = C0
	goto fU
fV:
	uZ = 541
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[28])))
	d4 = Fn577(m, C2)
	a = m.M
	if d4 == 0 {
		kU = u
		kV = x
		kW = F
		kX = bt
		kY = uZ
		kZ = d
		k0 = c
		k1 = k
		k2 = 0
		k3 = w
		k4 = v
		k5 = E
		k6 = D
		k7 = C
		k8 = B
		k9 = A
		la = z
		lb = y
		goto ao
	}
	u0 = 0
	u1 = Fn759(m, bt, d4)
	a = m.M
	if u0 <= u1 {
		goto fP
	}
	u2 = bt
	u3 = uZ
	u4 = u0
	u5 = d4
	goto fN
cA:
	Da = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[40])))
	at = Fn745(m, aX, Db)
	a = m.M
	if at != 0 {
		goto fW
	}
	G = u
	H = v
	I = w
	J = x
	K = aX
	L = k
	N = b
	O = f
	P = 545
	Q = 0
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fQ:
	C7 = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[39])))
	if hG == 0 {
		goto fX
	}
	C8 = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, l0, vc)
	a = m.M
	kv = C8
fY:
	if kv != 0 {
		aX = kv
		goto cA
	}
	vd = 0
	G = u
	H = v
	I = w
	J = x
	K = vd
	L = k
	N = b
	O = f
	P = 544
	Q = vd
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fR:
	C6 = m.Env.PyObject_GetAttr(m, l0, va)
	a = m.M
	ku = C6
	goto fS
fX:
	C9 = m.Env.PyObject_GetAttr(m, l0, vc)
	a = m.M
	kv = C9
	goto fY
fW:
	Dc = m.G9
	if at == Dc {
		goto cD
	}
	Dd = m.G10
	if at == Dd {
		goto cD
	}
	De = m.G5
	if at != De {
		goto fZ
	}
cD:
	Df = m.G9
	vf = base.B2i32(at == Df)
f0:
	if vf == 0 {
		d5 = aX
		d6 = at
		goto l
	}
	vg = 547
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[41])))
	bu = Fn577(m, Dh)
	a = m.M
	if bu == 0 {
		G = u
		H = v
		I = w
		J = x
		K = aX
		L = k
		N = b
		O = f
		P = vg
		Q = at
		R = y
		S = z
		T = A
		U = B
		V = C
		W = D
		X = E
		Y = F
		Z = d
		aa = c
		ab = e
		goto a
	}
	Di = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Dj = m.G23
	if Di == Dj {
		goto f1
	}
	fZ = bu
	vl = b + 192 | 4
	ky = 0
	vm = -2147483645
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ky
	hH = Fn599(m, fZ, vl, vm)
	a = m.M
	Fn557(m, ky)
	a = m.M
	vn = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < vn {
		goto cE
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = vo
	if vo != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cE:
	if hH == 0 {
		G = u
		H = v
		I = w
		J = x
		K = aX
		L = k
		N = b
		O = f
		P = vg
		Q = at
		R = y
		S = z
		T = A
		U = B
		V = C
		W = D
		X = E
		Y = F
		Z = d
		aa = c
		ab = e
		goto a
	}
	vp = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < vp {
		d5 = aX
		d6 = at
		goto l
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = vq
	if vq != 0 {
		d5 = aX
		d6 = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	d5 = aX
	d6 = at
	goto l
fZ:
	ve = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if 0 <= ve {
		vf = ve
		goto f0
	}
	G = u
	H = v
	I = w
	J = x
	K = aX
	L = k
	N = b
	O = f
	P = 546
	Q = at
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
f1:
	kw = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	vh = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < vh {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(kx))) = vh + 1
f3:
	vi = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < vi {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = vi + 1
f4:
	vj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < vj {
		goto cF
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = vk
	if vk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cF:
	fZ = kw
	vl = b + 192
	ky = kx
	vm = 4
	goto f2
fO:
	vr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < vr {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = vr + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(f0)+16)) = k
	vs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < vs {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = vs + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(f0)+20)) = c
	vt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vt {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = vt + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(f0)+24)) = d
	gy = u
	gz = v
	gA = w
	gB = x
	gC = d5
	gD = k
	xr = b
	xs = f0
	gE = d6
	gF = y
	gG = z
	gH = A
	gI = B
	gJ = C
	gK = D
	gL = E
	gM = F
	gN = d
	gO = c
	gP = e
	goto cH
}
func Fn2237(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, h, p, N, q, r, d, O, P, s, t, u, v, c, w, e int32
	var i, j, k, l, Q, b, R, x, n, y, z, A, B, C, D, f int32
	var E, F, G, H, I, J, g int32
	var K, L int64
	_ = O
	o = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	if p < 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != 20 {
		goto c
	}
	q = m.G1
	r = p + -1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43]))) = r
	d = *(*int32)(unsafe.Add(a, uint32(q+852516+r<<2)+624))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	O = m.Env.PyObject_Init(m, d, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
j:
	e = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	b = m.Env.X_PyObject_GC_New(m, Q)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	R = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 1155
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if j == n {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if k == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if i == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if l == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = b
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		I = b
		J = c
		goto h
	}
	g = b
a:
	return g
h:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = I
	goto a
b:
	E = m.G1
	Fn2157(m, E+24239, 74, E+2030)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		g = 0
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	if G != 0 {
		g = H
		goto a
	}
	I = H
	J = f
	goto h
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)+152))
	s = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if s != 0 {
		c = s
		goto i
	}
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		f = t
		goto b
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	f = v
	goto b
}
func Fn8878(m *base.Module) int32 {
	a := m.M
	var aC, sv, b, aD, gY, gZ, C, g0, sw, sx, sy, g1, g2, g3, g4, sz int32
	var dt, sA, aY, g5, g6, sB, sC, sD, g7, du, g8, ai, sE, g9, sF, ha int32
	var sG, sH, t, cj, hb, hc, hd, he, sI, dv, sJ, aZ, hf, hg, sK, sL int32
	var sM, hh, dw, aj, sN, hi, sO, hj, sP, sQ, aE, hk, hl, hm, sR, sS int32
	var sT, hn, ho, hp, hq, hr, hs, B, ak, ht, hu, sU, dx, sV, a0, hv int32
	var hw, sW, sX, sY, hx, J, sZ, hy, s0, hz, s1, s2, u, hA, ck, hB int32
	var hC, hD, hE, s3, dy, s4, a1, hF, hG, s5, s6, s7, hH, K, s8, hI int32
	var s9, hJ, ta, tb, dz, hK, hL, tc, td, te, tf, hM, hN, dA, hO, hP int32
	var hQ, hR, hS, al, cl, hT, hU, tg, dB, th, a2, hV, hW, ti, tj, tk int32
	var hX, dC, hY, am, L, hZ, h0, tl, dD, tm, a3, h1, h2, tn, to, tp int32
	var h3, dE, h4, aF, D, E, aG, tq, dF, T, tr, h5, a4, h6, cm, h7 int32
	var ts, an, ao, U, h8, tt, dG, tu, a5, h9, ia, tv, tw, tx, ib, dH int32
	var ic, cn, ty, id, tz, ie, tA, tB, dI, co, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, dJ, ap, tC, tD, tE, tF, cp, ir, is, it, tG int32
	var dK, iu, tH, tI, iv, F, iw, tJ, dL, tK, a6, ix, iy, tL, tM, tN int32
	var iz, N, tO, iA, tP, iB, tQ, tR, cq, dM, iC, iD, tS, aq, tT, a7 int32
	var tU, tV, dN, tW, tX, tY, O, tZ, t0, t1, t2, t3, dO, iE, iF, iG int32
	var t4, a8, dP, iH, iI, iJ, iK, t5, dQ, t6, cr, iL, iM, t7, t8, t9 int32
	var iN, iO, a9, iP, ua, dR, ub, ba, iQ, iR, uc, ud, ue, iS, dS, bb int32
	var dT, uf, ug, dU, bc, iT, iU, dV, dW, dX, iV, iW, V, cs, ct, uh int32
	var ui, iX, iY, iZ, i0, i1, dY, i2, i3, i4, cu, i5, i6, i7, i8, uj int32
	var dZ, uk, bd, i9, ja, ul, um, un, jb, d0, jc, cv, uo, jd, up, je int32
	var uq, ur, d1, jf, d2, jg, jh, d3, us, ut, uu, ji, d4, jj, jk, jl int32
	var uv, d5, uw, be, jm, jn, ux, uy, uz, jo, d6, cw, jp, uA, uB, jq int32
	var uC, uD, uE, d7, d8, jr, js, bf, jt, ju, jv, jw, uF, d9, uG, bg int32
	var jx, jy, uH, uI, uJ, jz, ea, cx, jA, uK, uL, jB, uM, uN, uO, eb int32
	var ec, jC, jD, cy, jE, jF, jG, jH, uP, ed, uQ, bh, jI, jJ, uR, uS int32
	var uT, jK, ee, cz, jL, uU, uV, jM, uW, uX, uY, ef, eg, jN, jO, eh int32
	var jP, jQ, jR, jS, uZ, ei, u0, bi, jT, jU, u1, u2, u3, ej, ek, cA int32
	var jV, u4, u5, jW, u6, u7, u8, el, em, jX, jY, jZ, j0, j1, j2, j3 int32
	var u9, en, va, bj, j4, j5, vb, vc, vd, j6, eo, cB, j7, ve, vf, j8 int32
	var vg, vh, vi, ep, eq, j9, ka, vj, kb, kc, kd, cC, ke, kf, kg, kh int32
	var er, ki, cD, kj, cE, kk, cF, x, y, z, v, w, kl, vk, es, vl int32
	var bk, km, kn, vm, vn, vo, ko, et, kp, kq, vp, vq, vr, eu, kr, ks int32
	var kt, ku, vs, ev, vt, bl, kv, ew, kw, vu, vv, vw, kx, ex, ky, kz int32
	var vx, vy, vz, ey, kA, kB, kC, kD, vA, ez, vB, cG, kE, kF, kG, vC int32
	var vD, vE, kH, kI, kJ, vF, eA, vG, bm, kK, kL, vH, vI, vJ, kM, eB int32
	var kN, kO, vK, vL, vM, vN, eC, kP, kQ, eD, kR, kS, kT, kU, vO, eE int32
	var vP, cH, kV, kW, vQ, vR, vS, kX, kY, kZ, vT, eF, vU, bn, k0, k1 int32
	var vV, vW, vX, k2, eG, k3, k4, vY, vZ, v0, v1, eH, k5, k6, eI, k7 int32
	var k8, k9, la, v2, eJ, v3, cI, lb, lc, v4, v5, v6, ld, le, lf, v7 int32
	var eK, v8, bo, lg, lh, v9, wa, wb, li, eL, lj, lk, wc, wd, we, wf int32
	var eM, ll, lm, eN, ln, lo, lp, lq, wg, eO, wh, bp, lr, ls, wi, wj int32
	var wk, lt, eP, lu, lv, wl, wm, wn, eQ, lw, lx, ly, lz, wo, eR, wp int32
	var bq, lA, lB, lC, wq, wr, ws, lD, eS, lE, lF, wt, wu, wv, eT, lG int32
	var lH, lI, lJ, ww, eU, wx, br, lK, lL, lM, wy, wz, wA, lN, eV, lO int32
	var lP, wB, wC, wD, eW, lQ, lR, lS, lT, wE, eX, wF, bs, lU, lV, lW int32
	var wG, wH, wI, lX, eY, lY, lZ, wJ, wK, wL, eZ, l0, l1, l2, l3, wM int32
	var e0, wN, cJ, l4, l5, l6, wO, wP, wQ, l7, l8, l9, wR, e1, wS, bt int32
	var ma, mb, wT, wU, wV, mc, e2, md, me, wW, wX, wY, wZ, e3, mf, mg int32
	var e4, mh, mi, mj, mk, w0, e5, w1, bu, ml, mm, w2, w3, w4, mn, e6 int32
	var cK, w5, mo, w6, mp, w7, w8, e7, cL, e8, mq, mr, ms, mt, w9, e9 int32
	var xa, bv, mu, mv, xb, xc, xd, mw, fa, mx, my, xe, xf, xg, xh, fb int32
	var mz, mA, fc, mB, mC, fd, mD, xi, fe, xj, bw, mE, mF, xk, xl, xm int32
	var mG, ff, W, xn, xo, fg, aH, mH, mI, fh, fi, mJ, mK, ar, cM, cN int32
	var mL, xp, xq, cO, mM, mN, mO, mP, cP, cQ, xr, mQ, xs, fj, xt, bx int32
	var mR, mS, xu, xv, xw, mT, fk, by, mU, xx, xy, xz, xA, mV, mW, fl int32
	var mX, mY, mZ, m0, xB, fm, xC, bz, m1, m2, xD, xE, xF, m3, P, xG int32
	var xH, bA, bB, m4, m5, fn, fo, m6, m7, X, cR, as, cS, m8, xI, m9 int32
	var na, nb, nc, cT, Y, nd, ne, xJ, xK, xL, nf, ng, fp, nh, ni, cU int32
	var xM, xN, xO, fq, nj, xP, xQ, xR, xS, fr, nk, nl, nm, fs, nn, no int32
	var np, xT, xU, ft, nq, nr, xV, xW, xX, fu, ns, nt, nu, bC, xY, xZ int32
	var bD, x0, nv, x1, nw, x2, x3, fv, fw, nx, ny, nz, x4, nA, fx, x5 int32
	var nB, x6, x7, fy, fz, nC, nD, fA, x8, x9, ya, nE, fB, nF, nG, nH int32
	var yb, yc, fC, yd, ye, yf, yg, fD, nI, nJ, fE, nK, nL, cV, yh, yi int32
	var yj, yk, fF, yl, ym, yn, yo, yp, fG, nM, yq, aI, nN, yr, ys, yt int32
	var nO, nP, yu, nQ, yv, yw, yx, yy, yz, yA, yB, Z, fH, fI, yC, nR int32
	var yD, nS, yE, yF, fJ, nT, nU, fK, yG, yH, yI, nV, fL, nW, nX, bE int32
	var nY, yJ, yK, nZ, fM, yL, yM, bF, fN, yN, yO, aJ, fO, n0, n1, fP int32
	var fQ, fR, n2, n3, cW, bG, cX, yP, yQ, n4, n5, fS, n6, n7, fT, cY int32
	var n8, n9, cZ, yR, yS, bH, oa, yT, ob, yU, oc, yV, yW, fU, fV, od int32
	var oe, fW, yX, yY, fX, of, yZ, y0, y1, y2, fY, og, oh, fZ, oi, oj int32
	var y3, y4, aa, ok, y5, y6, y7, y8, ol, om, y9, c0, on, oo, op, oq int32
	var or, c1, za, zb, ab, zc, zd, f0, bI, os, ot, f1, f2, ou, ov, c2 int32
	var at, c3, c4, ze, zf, zg, ow, ox, zh, zi, zj, aK, oy, zk, zl, zm int32
	var zn, oz, oA, f3, oB, oC, c5, zo, zp, ac, aL, zq, oD, zr, oE, zs int32
	var zt, Q, oF, oG, zu, zv, f4, bJ, oH, oI, f5, f6, oJ, oK, au, c6 int32
	var c7, zw, zx, zy, G, zz, oL, oM, f7, zA, zB, zC, zD, oN, oO, oP int32
	var oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, f8, zE, zF int32
	var zG, aM, o3, zH, zI, zJ, zK, o4, o5, f9, o6, o7, bK, c8, zL, zM int32
	var ad, zN, o8, zO, o9, zP, zQ, ga, pa, pb, zR, zS, bL, gb, zT, zU int32
	var gc, bM, pc, pd, gd, ge, gf, pe, pf, bN, c9, da, zV, zW, zX, zY int32
	var pg, ph, gg, pi, pj, gh, A, db, zZ, z0, bO, gi, z1, pk, z2, pl int32
	var z3, z4, gj, gk, pm, pn, gl, z5, z6, z7, po, gm, pp, pq, z8, z9 int32
	var ae, pr, Aa, Ab, Ac, Ad, ps, pt, Ae, pu, dc, pv, pw, aN, Af, Ag int32
	var s, bP, Ah, px, Ai, py, Aj, Ak, H, pz, pA, pB, pC, pD, Al, Am int32
	var af, An, Ao, bQ, bR, pE, pF, gn, gp, pG, pH, dd, bS, av, de, pI int32
	var bT, pJ, pK, Ap, Aq, Ar, pL, As, At, pM, pN, pO, pP, aw, df, pQ int32
	var Au, Av, ag, Aw, pR, Ax, pS, Ay, Az, gq, pT, pU, dg, pV, pW, AA int32
	var AB, AC, gr, pX, pY, pZ, dh, p0, p1, di, AD, p2, AE, p3, AF, AG int32
	var R, p4, p5, p6, AH, AI, S, AJ, AK, aO, bU, p7, p8, gs, gt, p9 int32
	var qa, ax, dj, bV, dk, bW, qb, qc, gu, AL, AM, AN, qd, AO, AP, qe int32
	var qf, qg, qh, dl, qi, qj, qk, ql, qm, bX, bY, aP, bZ, dm, AQ, AR int32
	var ah, gv, AS, AT, gw, gx, qn, qo, qp, qq, gy, b0, qr, qs, AU, qt int32
	var qu, gz, AV, AW, AX, aQ, qv, AY, AZ, A0, A1, qw, qx, gA, qy, qz int32
	var dn, A2, A3, b1, gB, A4, qA, A5, qB, A6, A7, ay, gC, qC, qD, gD int32
	var A8, A9, qE, qF, qG, qH, gE, Ba, Bb, I, qI, qJ, Bc, Bd, b2, Be int32
	var Bf, Bg, qK, do, Bh, qL, qM, qN, qO, b3, qP, Bi, Bj, Bk, Bl, qQ int32
	var qR, qS, qT, gF, gG, qU, b4, b5, gH, gI, gJ, qV, qW, qX, qY, gK int32
	var qZ, q0, b6, b7, b8, b9, ca, q1, gL, q2, q3, gM, gN, gO, gP, q4 int32
	var q5, q6, Bm, Bn, Bo, g, h, q7, az, aA, q8, gQ, c, d, q9, ra int32
	var rb, aR, aS, aT, aU, rc, rd, re, rf, rg, rh, ri, aV, aW, aX, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz int32
	var rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP int32
	var gR, gS, gT, gU, rQ, rR, rS, rT, rU, rV, rW, dp, rX, rY, gV, gW int32
	var gX, rZ, r0, r1, r2, aB, i, j, e, f, k, l, n, o, p, q int32
	var r, dq, r3, r4, r5, r6, dr, r7, r8, ds, r9, sa, sb, sc, sd, cb int32
	var se, cc, cd, ce, cf, cg, ch, ci, sf, sg, sh, si, sj, sk, sl, sm int32
	var sn, so, sp, sq, sr, ss, st, su int32
	aC = 0
	sv = m.G0
	b = sv - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	gY = 510
	if aD != 0 {
		goto c9
	}
	gZ = 0
	rZ = aC
	r0 = gY
	r1 = gZ
	r2 = gZ
da:
	aB = 0
	i = rZ
	j = r0
	e = r1
	f = r2
	k = aB
	l = aB
	n = aB
	o = aB
	p = aB
	q = aB
	r = aB
c:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dq == 0 {
		goto p
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < r3 {
		goto p
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = r4
	if r4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r5 {
		goto q
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r6
	if r6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dr == 0 {
		goto r
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < r7 {
		goto r
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = r8
	if r8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
r:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ds == 0 {
		goto s
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < r9 {
		goto s
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sa
	if sa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	sb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sb {
		goto t
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sc
	if sc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	sd = m.G1
	Fn8768(m, sd+14463, j, sd+2674)
	a = m.M
	cb = i
	se = 0
	cc = k
	cd = l
	ce = n
	cf = o
	cg = p
	ch = q
	ci = r
db:
	if ci == 0 {
		goto u
	}
	sf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sf {
		goto u
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sg
	if sg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
u:
	if ch == 0 {
		goto v
	}
	sh = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sh {
		goto v
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = si
	if si != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
v:
	if cg == 0 {
		goto w
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sj {
		goto w
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sk
	if sk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	if cf == 0 {
		goto x
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < sl {
		goto x
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = sm
	if sm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
x:
	if ce == 0 {
		goto y
	}
	sn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < sn {
		goto y
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = so
	if so != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
y:
	if cd == 0 {
		goto z
	}
	sp = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sp {
		goto z
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = sq
	if sq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
z:
	if cc == 0 {
		goto A
	}
	sr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < sr {
		goto A
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ss
	if ss != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
A:
	if cb == 0 {
		goto B
	}
	st = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < st {
		goto B
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = su
	if su != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
B:
	m.G0 = b + 48
	return se
c9:
	C = 0
	g0 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[49])))
	sx = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[50])))
	sy = m.Env.PyDict_SetItem(m, sw, sx, aD)
	a = m.M
	if sy < C {
		i = C
		j = gY
		e = C
		f = C
		k = C
		l = C
		n = C
		o = C
		p = C
		q = C
		r = C
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g1 {
		goto Z
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g2
	if g2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Z:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	g4 = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[49])))
	dt = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[51])))
	sA = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, sz, dt, sA)
	a = m.M
	if aY == g3 {
		goto dc
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g5 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = g5 + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	ai = aY
de:
	sE = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[52])))
	sF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(sF)+72))
	if ha == 0 {
		goto df
	}
	sG = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, ai, g9)
	a = m.M
	t = sG
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	cj = 512
	if t != 0 {
		goto dh
	}
	rX = cj
	rY = 0
di:
	gV = rX
	gW = rY
	gX = 0
aa:
	rZ = 0
	r0 = gV
	r1 = gW
	r2 = gX
	goto da
dc:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto ab
	}
	sB = m.G18
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, g6, sC)
	a = m.M
	if sD != 0 {
		goto dj
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g7
	g8 = g7
dk:
	rX = 512
	rY = g8
	goto di
ab:
	du = Fn8770(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if du != 0 {
		ai = du
		goto de
	}
	g8 = 0
	goto dk
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
df:
	sH = m.Env.PyObject_GetAttr(m, ai, g9)
	a = m.M
	t = sH
	goto dg
dh:
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto ac
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hc
	if hc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hd + 1
dl:
	he = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[49])))
	dv = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[53])))
	sJ = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, sI, dv, sJ)
	a = m.M
	if aZ == 0 {
		goto dm
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	aj = aZ
do:
	sN = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[54])))
	sO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if hj == 0 {
		goto dp
	}
	sP = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, aj, hi)
	a = m.M
	aE = sP
dq:
	if aE == 0 {
		goto ad
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hk {
		goto ae
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hl
	if hl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	sT = m.Env.PyObject_VectorcallMethod(m, sS, b+12, int32(-2147483646), hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sT
	hn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hn {
		goto af
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ho
	if ho != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	hp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hp {
		goto ag
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hq
	if hq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ag:
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		goto ah
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hs
	if hs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ak == B {
		i = B
		j = cj
		e = B
		f = B
		k = B
		l = B
		n = B
		o = B
		p = B
		q = B
		r = B
		goto c
	}
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ht
	hu = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[49])))
	dx = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[51])))
	sV = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, sU, dx, sV)
	a = m.M
	if a0 == ht {
		goto dr
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hv {
		J = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hv + 1
	J = a0
ai:
	sZ = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[52])))
	s0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(s0)+72))
	if hz == 0 {
		goto ds
	}
	s1 = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, J, hy)
	a = m.M
	u = s1
dt:
	hA = 0
	ck = 513
	if u != 0 {
		goto du
	}
	gR = hA
	gS = ck
	gT = J
	gU = 0
aj:
	rQ = 0
	rR = gR
	rS = gS
	rT = gT
	rU = gU
	rV = rQ
	rW = rQ
dv:
	dp = 0
	i = rR
	j = rS
	e = rT
	f = rU
	k = rV
	l = rW
	n = dp
	o = dp
	p = dp
	q = dp
	r = ak
	goto c
ad:
	gV = cj
	gW = 0
	gX = t
	goto aa
dm:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto ak
	}
	sK = m.G18
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.Env.PyErr_GivenExceptionMatches(m, hg, sL)
	a = m.M
	if sM != 0 {
		goto dw
	}
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hh
	gV = cj
	gW = hh
	gX = t
	goto aa
ak:
	dw = Fn8770(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	if dw == 0 {
		goto ad
	}
	aj = dw
	goto do
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
dp:
	sQ = m.Env.PyObject_GetAttr(m, aj, hi)
	a = m.M
	aE = sQ
	goto dq
al:
	gR = 0
	gS = rN
	gT = rO
	gU = rP
	goto aj
am:
	rM = 0
	rN = 513
	rO = rM
	rP = rM
	goto al
dr:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto dx
	}
	sW = m.G18
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, hw, sX)
	a = m.M
	if sY == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	hx = Fn8770(m, dx)
	a = m.M
	if hx == 0 {
		goto am
	}
	J = hx
	goto ai
ds:
	s2 = m.Env.PyObject_GetAttr(m, J, hy)
	a = m.M
	u = s2
	goto dt
du:
	hB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hB {
		goto an
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hC
	if hC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	hD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hD {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hD + 1
dy:
	hE = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[49])))
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[53])))
	s4 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, s3, dy, s4)
	a = m.M
	if a1 == 0 {
		goto dz
	}
	hF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hF {
		K = a1
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hF + 1
	K = a1
ao:
	s8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[56])))
	s9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if hJ == 0 {
		goto dA
	}
	ta = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, K, hI)
	a = m.M
	dz = ta
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dz
	if dz != 0 {
		goto dC
	}
	gR = hA
	gS = ck
	gT = K
	gU = u
	goto aj
ap:
	rN = ck
	rO = 0
	rP = u
	goto al
dz:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto dD
	}
	s5 = m.G18
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, hG, s6)
	a = m.M
	if s7 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	hH = Fn8770(m, dy)
	a = m.M
	if hH == 0 {
		goto ap
	}
	K = hH
	goto ao
dA:
	tb = m.Env.PyObject_GetAttr(m, K, hI)
	a = m.M
	dz = tb
	goto dB
dC:
	hK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hK {
		goto aq
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hL
	if hL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tc
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	tf = m.Env.PyObject_VectorcallMethod(m, te, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tf
	hM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hM {
		goto ar
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hN
	if hN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hO = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hO {
		goto as
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = hP
	if hP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
as:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hR {
		goto at
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hS
	if hS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		cl = 0
		rR = cl
		rS = ck
		rT = cl
		rU = cl
		rV = cl
		rW = hQ
		goto dv
	}
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hT
	hU = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[49])))
	dB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[57])))
	th = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, tg, dB, th)
	a = m.M
	if a2 == hT {
		goto dE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hV {
		L = a2
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hV + 1
	L = a2
au:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hZ
	h0 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[49])))
	dD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[58])))
	tm = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, tl, dD, tm)
	a = m.M
	if a3 == hZ {
		goto dF
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h1 {
		D = a3
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h1 + 1
	D = a3
av:
	E = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tq = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dF = tq
dG:
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	if T == 0 {
		goto dH
	}
	tr = m.G5
	if T != tr {
		goto dI
	}
dH:
	h5 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if h5 != 0 {
		dF = h5
		goto dG
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	an = a4
	ao = a4
	U = a4
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	h8 = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[49])))
	dG = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[53])))
	tu = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, tt, dG, tu)
	a = m.M
	if a5 == 0 {
		goto dK
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h9 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = h9 + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	cn = a5
dM:
	ty = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[59])))
	tz = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if ie == 0 {
		goto dN
	}
	tA = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, cn, id)
	a = m.M
	dI = tA
dO:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dI == 0 {
		dJ = co
		goto C
	}
	ig = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ig {
		goto aw
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ih
	if ih != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aw:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ii
	if ao == ii {
		goto D
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ij {
		goto D
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ik
	if ik != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	if an == il {
		goto E
	}
	im = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < im {
		goto E
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = in
	if in != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = io
	if U == io {
		goto F
	}
	ip = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ip {
		goto F
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iq
	if iq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	F = dI
dP:
	iw = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[49])))
	dL = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[51])))
	tK = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, tJ, dL, tK)
	a = m.M
	if a6 == 0 {
		goto dQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ix {
		N = a6
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ix + 1
	N = a6
ax:
	tO = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[60])))
	tP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if iB == 0 {
		goto dR
	}
	tQ = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, N, iA)
	a = m.M
	cq = tQ
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	dM = 522
	if cq != 0 {
		goto dT
	}
	aV = dM
	aW = 0
	aX = N
f:
	rj = 0
	rk = aV
	rl = aW
	rm = aX
dU:
	rn = 0
	ro = rj
	rp = rk
	rq = rl
	rr = rm
	rs = rn
	rt = rn
	ru = F
dV:
	rv = ro
	rw = rp
	rx = rq
	ry = rr
	rz = rs
	rA = rt
	rB = ru
	rC = D
dW:
	rD = rv
	rE = rw
	rF = rx
	rG = ry
	rH = rz
	rI = rA
	rJ = rB
	rK = rC
	rL = L
dX:
	i = rD
	j = rE
	e = rF
	f = rG
	k = rH
	l = rI
	n = rJ
	o = rK
	p = rL
	q = al
	r = ak
	goto c
dE:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto ay
	}
	ti = m.G18
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, hW, tj)
	a = m.M
	if tk != 0 {
		goto dY
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hX
	hY = hX
dZ:
	am = 0
	rD = am
	rE = 514
	rF = hY
	rG = am
	rH = am
	rI = am
	rJ = am
	rK = am
	rL = am
	goto dX
ay:
	dC = Fn8770(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dC
	if dC != 0 {
		L = dC
		goto au
	}
	hY = 0
	goto dZ
dY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
dF:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto az
	}
	tn = m.G18
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, h2, to)
	a = m.M
	if tp != 0 {
		goto d0
	}
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h3
	h4 = h3
d1:
	aF = 0
	rv = aF
	rw = 515
	rx = h4
	ry = aF
	rz = aF
	rA = aF
	rB = aF
	rC = aF
	goto dW
az:
	dE = Fn8770(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dE
	if dE != 0 {
		D = dE
		goto av
	}
	h4 = 0
	goto d1
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	h6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h6 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h6 + 1
d2:
	cm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h7 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h7 + 1
d3:
	ts = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	an = T
	ao = cm
	U = ts
	goto dJ
aA:
	ri = 0
	aV = 522
	aW = ri
	aX = ri
	goto f
aB:
	rh = 0
	aV = rg
	aW = rh
	aX = rh
	goto f
aC:
	rf = 0
	rj = rd
	rk = re
	rl = rf
	rm = rf
	goto dU
aD:
	kl = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[49])))
	es = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[50])))
	vl = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, vk, es, vl)
	a = m.M
	if bk == 0 {
		goto d4
	}
	km = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < km {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = km + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	kp = bk
d6:
	kq = 0
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[54])))
	vr = m.Env.PyObject_SetItem(m, kp, vq, w)
	a = m.M
	if vr < kq {
		ew = kq
		goto G
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kr = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < kr {
		goto aE
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ks
	if ks != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aE:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kt
	ku = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[49])))
	ev = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[50])))
	vt = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, vs, ev, vt)
	a = m.M
	if bl == kt {
		goto d7
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kv {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = kv + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ky = bl
d9:
	kz = 0
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[56])))
	vz = m.Env.PyObject_SetItem(m, ky, vy, v)
	a = m.M
	if vz < kz {
		kF = kz
		goto aF
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kA = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kA {
		goto aG
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kB
	if kB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aG:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kC
	kD = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[49])))
	ez = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[61])))
	vB = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, vA, ez, vB)
	a = m.M
	if cG == kC {
		goto ea
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kE {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = kE + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
ec:
	kJ = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[49])))
	eA = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[50])))
	vG = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, vF, eA, vG)
	a = m.M
	if bm == 0 {
		goto ed
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kK {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = kK + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	kN = bm
ef:
	kO = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[62])))
	vM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vN = m.Env.PyObject_SetItem(m, kN, vL, vM)
	a = m.M
	if kO <= vN {
		goto eg
	}
	c = 537
	d = kO
a:
	q9 = c
	ra = 0
	rb = d
eh:
	aR = 0
	aS = q9
	aT = ra
	aU = rb
g:
	rc = 0
	i = aR
	j = aS
	e = aT
	f = aU
	k = rc
	l = rc
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
aH:
	x = F
	y = D
	z = L
	v = al
	w = ak
	goto aD
l:
	aV = 523
	aW = cF
	aX = 0
	goto f
aI:
	cF = 0
	goto l
aJ:
	iP = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[49])))
	dR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[50])))
	ub = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ua, dR, ub)
	a = m.M
	if ba == 0 {
		goto ei
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iQ {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = iQ + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = ba
ek:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uf = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	ug = m.G23
	if uf == ug {
		goto el
	}
	V = 0
	cs = E
	ct = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	uh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ui = Fn8760(m, uh, cs, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ui
	if V == 0 {
		goto I
	}
	iX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iX {
		goto I
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iY
	if iY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	iZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iZ {
		goto aK
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = i0
	if i0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aK:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i1
	dY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i2 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < i2 {
		goto aL
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = i3
	if i3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aL:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i4
	cu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cu == i4 {
		cF = i1
		goto l
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i5 {
		goto aM
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i6
	if i6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aM:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i7
	i8 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[49])))
	dZ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[51])))
	uk = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, uj, dZ, uk)
	a = m.M
	if bd == i7 {
		goto em
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < i9 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = i9 + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	cv = bd
eo:
	uo = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[63])))
	up = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	je = *(*int32)(unsafe.Add(a, uint32(up)+72))
	if je == 0 {
		goto ep
	}
	uq = m.T0[je].(func(*base.Module, int32, int32) int32)(m, cv, jd)
	a = m.M
	d1 = uq
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d1
	jf = 525
	if d1 == 0 {
		rg = jf
		goto aB
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jg = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jg {
		goto aN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jh
	if jh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aN:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d3
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uu = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[64])))
	ji = m.Env.PySequence_Contains(m, ut, uu)
	a = m.M
	if ji < d3 {
		rd = d3
		re = jf
		goto aC
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jj {
		goto aO
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = jk
	if jk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ji != 1 {
		goto aH
	}
	jl = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[49])))
	d5 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[50])))
	uw = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, uv, d5, uw)
	a = m.M
	if be == 0 {
		goto er
	}
	jm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jm {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jm + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	cw = be
et:
	jp = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	uA = m.G11
	uB = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[65])))
	if jp == uA {
		goto eu
	}
	uC = m.G33
	if jp != uC {
		goto ev
	}
eu:
	uD = Fn8758(m, cw, jq)
	a = m.M
	d7 = uD
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	if d7 == 0 {
		goto aP
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jr = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < jr {
		goto aQ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = js
	if js != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jt {
		goto aR
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ju
	if ju != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jv
	jw = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[49])))
	d9 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[50])))
	uG = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, uF, d9, uG)
	a = m.M
	if bg == jv {
		goto ex
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jx {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = jx + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	cx = bg
ez:
	jA = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	uK = m.G11
	uL = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[66])))
	if jA == uK {
		goto eA
	}
	uM = m.G33
	if jA != uM {
		goto eB
	}
eA:
	uN = Fn8758(m, cx, jB)
	a = m.M
	eb = uN
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eb
	if eb == 0 {
		goto aS
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jC {
		goto aT
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = jD
	if jD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jE {
		goto aU
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jF
	if jF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aU:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jG
	jH = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[49])))
	ed = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[50])))
	uQ = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, uP, ed, uQ)
	a = m.M
	if bh == jG {
		goto eD
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jI {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = jI + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	cz = bh
eF:
	jL = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	uU = m.G11
	uV = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[65])))
	if jL == uU {
		goto eG
	}
	uW = m.G33
	if jL != uW {
		goto eH
	}
eG:
	uX = Fn8758(m, cz, jM)
	a = m.M
	ef = uX
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ef
	if ef == 0 {
		goto aV
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jN = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < jN {
		goto aW
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = jO
	if jO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jP {
		goto aX
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jQ
	if jQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jR
	jS = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[49])))
	ei = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[50])))
	u0 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, ei, u0)
	a = m.M
	if bi == jR {
		goto eJ
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jT {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = jT + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	cA = bi
eL:
	jV = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	u4 = m.G11
	u5 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[66])))
	if jV == u4 {
		goto eM
	}
	u6 = m.G33
	if jV != u6 {
		goto eN
	}
eM:
	u7 = Fn8758(m, cA, jW)
	a = m.M
	el = u7
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	if el == 0 {
		goto aY
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jX {
		goto aZ
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jY
	if jY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j0 {
		goto a0
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j1
	if j1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a0:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j2
	j3 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[49])))
	en = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[50])))
	va = *(*int32)(unsafe.Add(a, uint32(en)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, u9, en, va)
	a = m.M
	if bj == j2 {
		goto eP
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j4 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = j4 + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	cB = bj
eR:
	j7 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ve = m.G11
	vf = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[67])))
	if j7 == ve {
		goto eS
	}
	vg = m.G33
	if j7 != vg {
		goto eT
	}
eS:
	vh = Fn8758(m, cB, j8)
	a = m.M
	ep = vh
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ep
	if ep == 0 {
		goto a1
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j9 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < j9 {
		goto a2
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = ka
	if ka != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kb {
		goto a3
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kc
	if kc != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x = vj
	y = jZ
	z = eh
	v = cy
	w = bf
	goto aD
eV:
	Fn8834(m, aG, ao, an, U)
	a = m.M
	a9 = 0
	ro = a9
	rp = 518
	rq = ap
	rr = a9
	rs = a9
	rt = a9
	ru = a9
	goto dV
C:
	Fn8745(m, dJ)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	Fn8745(m, ap)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8745(m, tC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn8745(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	tD = m.G4
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = Fn8831(m, aG, tE)
	a = m.M
	if tF == ap {
		goto eV
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = ir
	if cp == ir {
		goto J
	}
	is = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < is {
		goto J
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = it
	if it != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	tG = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[68])))
	iu = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iu {
		iv = dK
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iu + 1
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[68])))
	iv = tI
eW:
	Fn8834(m, aG, ao, an, U)
	a = m.M
	F = iv
	goto dP
dK:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto a4
	}
	tv = m.G18
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, ia, tw)
	a = m.M
	if tx != 0 {
		goto eX
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ib
	dJ = ib
	goto C
a4:
	dH = Fn8770(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	ic = 0
	if dH == ic {
		dJ = ic
		goto C
	}
	cn = dH
	goto dM
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
dN:
	tB = m.Env.PyObject_GetAttr(m, cn, id)
	a = m.M
	dI = tB
	goto dO
dQ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto eY
	}
	tL = m.G18
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_GivenExceptionMatches(m, iy, tM)
	a = m.M
	if tN == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	iz = Fn8770(m, dL)
	a = m.M
	if iz == 0 {
		goto aA
	}
	N = iz
	goto ax
dR:
	tR = m.Env.PyObject_GetAttr(m, N, iA)
	a = m.M
	cq = tR
	goto dS
dT:
	iC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iC {
		aq = cq
		goto eZ
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iD
	if iD != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
e0:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = tS
eZ:
	tT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[69])))
	tU = m.G5
	if a7 != tU {
		goto e1
	}
	tV = m.G5
	if aq != tV {
		goto m
	}
	a8 = 1
n:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iH = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iH {
		goto a5
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = iI
	if iI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
a5:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iJ
	if a8 == iJ {
		goto aH
	}
	iK = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[49])))
	dQ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[70])))
	t6 = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, t5, dQ, t6)
	a = m.M
	if cr == 0 {
		goto e2
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iL {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = iL + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	goto aJ
e4:
	t4 = m.Env.PyUnicode_Equal(m, aq, a7)
	a = m.M
	a8 = base.B2i32(t4 != 0)
	goto n
m:
	O = m.Env.PyObject_RichCompare(m, aq, a7, int32(2))
	a = m.M
	if O == 0 {
		rg = dM
		goto aB
	}
	tZ = m.G9
	if O == tZ {
		goto a6
	}
	t0 = m.G10
	if O == t0 {
		goto a6
	}
	t1 = m.G5
	if O != t1 {
		goto e5
	}
a6:
	t2 = m.G9
	dO = base.B2i32(O == t2)
e6:
	iE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iE {
		goto a7
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iF
	if iF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	iG = 0
	if iG <= dO {
		a8 = dO
		goto n
	}
	rd = iG
	re = dM
	goto aC
e1:
	dN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	tW = m.G34
	if dN == tW {
		goto m
	}
	tX = m.G12
	if dN != tX {
		goto e7
	}
	if aq != a7 {
		goto m
	}
	a8 = 1
	goto n
e7:
	tY = m.G14
	if dN != tY {
		goto m
	}
	if aq != a7 {
		goto e4
	}
	a8 = 1
	goto n
e5:
	t3 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	dO = t3
	goto e6
e2:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto a8
	}
	t7 = m.G18
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_GivenExceptionMatches(m, iM, t8)
	a = m.M
	if t9 != 0 {
		goto e8
	}
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iN
	cF = iN
	goto l
a8:
	iO = Fn8770(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iO
	if iO != 0 {
		goto aJ
	}
	goto aI
e8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
ei:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto a9
	}
	uc = m.G18
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_GivenExceptionMatches(m, iR, ud)
	a = m.M
	if ue != 0 {
		goto e9
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iS
	cF = iS
	goto l
a9:
	dS = Fn8770(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	if dS == 0 {
		goto aI
	}
	bb = dS
	goto ek
e9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
el:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iT {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = iT + 1
fa:
	iU = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iU {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iU + 1
fb:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dU
	dW = 2
	dX = b + 12
	iV = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iV {
		V = bc
		cs = dX
		ct = dW
		goto H
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = iW
	if iW != 0 {
		V = bc
		cs = dX
		ct = dW
		goto H
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	V = bc
	cs = dX
	ct = dW
	goto H
em:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto ba
	}
	ul = m.G18
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	un = m.Env.PyErr_GivenExceptionMatches(m, ja, um)
	a = m.M
	if un != 0 {
		goto fc
	}
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jb
	jc = jb
fd:
	aV = 525
	aW = jc
	aX = 0
	goto f
ba:
	d0 = Fn8770(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	if d0 != 0 {
		cv = d0
		goto eo
	}
	jc = 0
	goto fd
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
ep:
	ur = m.Env.PyObject_GetAttr(m, cv, jd)
	a = m.M
	d1 = ur
	goto eq
bb:
	aV = 526
	aW = kk
	aX = 0
	goto f
aP:
	kk = 0
	goto bb
er:
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn == 0 {
		goto bc
	}
	ux = m.G18
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = m.Env.PyErr_GivenExceptionMatches(m, jn, uy)
	a = m.M
	if uz != 0 {
		goto fe
	}
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jo
	kk = jo
	goto bb
bc:
	d6 = Fn8770(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6
	if d6 == 0 {
		goto aP
	}
	cw = d6
	goto et
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
ev:
	uE = m.Env.PyObject_GetItem(m, cw, jq)
	a = m.M
	d7 = uE
	goto ew
bd:
	cE = 0
	i = cE
	j = 527
	e = kj
	f = cE
	k = cE
	l = cE
	n = F
	o = D
	p = L
	q = al
	r = bf
	goto c
aS:
	kj = 0
	goto bd
ex:
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy == 0 {
		goto be
	}
	uH = m.G18
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = m.Env.PyErr_GivenExceptionMatches(m, jy, uI)
	a = m.M
	if uJ != 0 {
		goto ff
	}
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jz
	kj = jz
	goto bd
be:
	ea = Fn8770(m, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ea
	if ea == 0 {
		goto aS
	}
	cx = ea
	goto ez
ff:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
eB:
	uO = m.Env.PyObject_GetItem(m, cx, jB)
	a = m.M
	eb = uO
	goto eC
bf:
	cD = 0
	i = cD
	j = 528
	e = ki
	f = cD
	k = cD
	l = cD
	n = F
	o = D
	p = L
	q = cy
	r = bf
	goto c
aV:
	ki = 0
	goto bf
eD:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto bg
	}
	uR = m.G18
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, jJ, uS)
	a = m.M
	if uT != 0 {
		goto fg
	}
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jK
	ki = jK
	goto bf
bg:
	ee = Fn8770(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee
	if ee == 0 {
		goto aV
	}
	cz = ee
	goto eF
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
eH:
	uY = m.Env.PyObject_GetItem(m, cz, jM)
	a = m.M
	ef = uY
	goto eI
bh:
	er = 0
	i = er
	j = kf
	e = kg
	f = kh
	k = er
	l = er
	n = F
	o = D
	p = eh
	q = cy
	r = bf
	goto c
aY:
	ke = 0
	kf = 529
	kg = ke
	kh = ke
	goto bh
eJ:
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		goto bi
	}
	u1 = m.G18
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, jU, u2)
	a = m.M
	if u3 != 0 {
		goto fh
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	kf = 529
	kg = ej
	kh = ej
	goto bh
bi:
	ek = Fn8770(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ek
	if ek == 0 {
		goto aY
	}
	cA = ek
	goto eL
fh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
eN:
	u8 = m.Env.PyObject_GetItem(m, cA, jW)
	a = m.M
	el = u8
	goto eO
bj:
	cC = 0
	i = cC
	j = 530
	e = cC
	f = kd
	k = cC
	l = cC
	n = F
	o = jZ
	p = eh
	q = cy
	r = bf
	goto c
a1:
	kd = 0
	goto bj
eP:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto bk
	}
	vb = m.G18
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = m.Env.PyErr_GivenExceptionMatches(m, j5, vc)
	a = m.M
	if vd != 0 {
		goto fi
	}
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	kd = j6
	goto bj
bk:
	eo = Fn8770(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eo
	if eo == 0 {
		goto a1
	}
	cB = eo
	goto eR
fi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
eT:
	vi = m.Env.PyObject_GetItem(m, cB, j8)
	a = m.M
	ep = vi
	goto eU
bl:
	c = 537
	d = 0
	goto a
ea:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto bm
	}
	vC = m.G18
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = m.Env.PyErr_GivenExceptionMatches(m, kG, vD)
	a = m.M
	if vE != 0 {
		goto fj
	}
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kH
	c = 537
	d = kH
	goto a
aF:
	c = 536
	d = kF
	goto a
d7:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw == 0 {
		goto bn
	}
	vu = m.G18
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_GivenExceptionMatches(m, kw, vv)
	a = m.M
	if vw != 0 {
		goto fk
	}
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kx
	c = 536
	d = kx
	goto a
G:
	c = 535
	d = ew
	goto a
d4:
	kn = m.Env.PyErr_Occurred(m)
	a = m.M
	if kn == 0 {
		goto bo
	}
	vm = m.G18
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, kn, vn)
	a = m.M
	if vo != 0 {
		goto fl
	}
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ko
	ew = ko
	goto G
bo:
	et = Fn8770(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = et
	if et != 0 {
		kp = et
		goto d6
	}
	ew = 0
	goto G
fl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
bn:
	ex = Fn8770(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ex
	if ex != 0 {
		ky = ex
		goto d9
	}
	kF = 0
	goto aF
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
bm:
	kI = Fn8770(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kI
	if kI == 0 {
		goto bl
	}
	goto ec
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
ed:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL == 0 {
		goto bp
	}
	vH = m.G18
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, kL, vI)
	a = m.M
	if vJ != 0 {
		goto fm
	}
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kM
	c = 537
	d = kM
	goto a
bp:
	eB = Fn8770(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eB
	if eB == 0 {
		goto bl
	}
	kN = eB
	goto ef
fm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
eg:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kP = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kP {
		goto bq
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kQ
	if kQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kR {
		goto br
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kS
	if kS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
br:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kT
	kU = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[49])))
	eE = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[71])))
	vP = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, vO, eE, vP)
	a = m.M
	if cH == kT {
		goto fn
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kV {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = kV + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH
fp:
	kZ = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[49])))
	eF = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[50])))
	vU = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, vT, eF, vU)
	a = m.M
	if bn == 0 {
		goto fq
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < k0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = k0 + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	k3 = bn
fs:
	k4 = 0
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[72])))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v1 = m.Env.PyObject_SetItem(m, k3, vZ, v0)
	a = m.M
	if k4 <= v1 {
		goto ft
	}
	c = 538
	d = k4
	goto a
bs:
	c = 538
	d = 0
	goto a
fn:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto bt
	}
	vQ = m.G18
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	vS = m.Env.PyErr_GivenExceptionMatches(m, kW, vR)
	a = m.M
	if vS != 0 {
		goto fu
	}
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kX
	c = 538
	d = kX
	goto a
bt:
	kY = Fn8770(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kY
	if kY == 0 {
		goto bs
	}
	goto fp
fu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
fq:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto bu
	}
	vV = m.G18
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_GivenExceptionMatches(m, k1, vW)
	a = m.M
	if vX != 0 {
		goto fv
	}
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k2
	c = 538
	d = k2
	goto a
bu:
	eG = Fn8770(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eG
	if eG == 0 {
		goto bs
	}
	k3 = eG
	goto fs
fv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
ft:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k5 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < k5 {
		goto bv
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = k6
	if k6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k7 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < k7 {
		goto bw
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = k8
	if k8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bw:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k9
	la = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[49])))
	eJ = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[73])))
	v3 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, v2, eJ, v3)
	a = m.M
	if cI == k9 {
		goto fw
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lb {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = lb + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
fy:
	lf = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[49])))
	eK = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[50])))
	v8 = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, v7, eK, v8)
	a = m.M
	if bo == 0 {
		goto fz
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lg {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = lg + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	lj = bo
fB:
	lk = 0
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[74])))
	we = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wf = m.Env.PyObject_SetItem(m, lj, wd, we)
	a = m.M
	if lk <= wf {
		goto fC
	}
	c = 539
	d = lk
	goto a
bx:
	c = 539
	d = 0
	goto a
fw:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto by
	}
	v4 = m.G18
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = m.Env.PyErr_GivenExceptionMatches(m, lc, v5)
	a = m.M
	if v6 != 0 {
		goto fD
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ld
	c = 539
	d = ld
	goto a
by:
	le = Fn8770(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = le
	if le == 0 {
		goto bx
	}
	goto fy
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
fz:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh == 0 {
		goto bz
	}
	v9 = m.G18
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	wb = m.Env.PyErr_GivenExceptionMatches(m, lh, wa)
	a = m.M
	if wb != 0 {
		goto fE
	}
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = li
	c = 539
	d = li
	goto a
bz:
	eL = Fn8770(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	if eL == 0 {
		goto bx
	}
	lj = eL
	goto fB
fE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bz
fC:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ll = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ll {
		goto bA
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = lm
	if lm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ln = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ln {
		goto bB
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = lo
	if lo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bB:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lp
	lq = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[49])))
	eO = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[50])))
	wh = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, wg, eO, wh)
	a = m.M
	if bp == lp {
		goto fF
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lr {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = lr + 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	lu = bp
fH:
	lv = 0
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[75])))
	wn = m.Env.PyObject_SetItem(m, lu, wm, z)
	a = m.M
	if wn < lv {
		lB = lv
		goto bC
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < lw {
		goto bD
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = lx
	if lx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bD:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ly
	lz = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[49])))
	eR = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[50])))
	wp = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, wo, eR, wp)
	a = m.M
	if bq == ly {
		goto fI
	}
	lA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lA {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = lA + 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	lE = bq
fK:
	lF = 0
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[76])))
	wv = m.Env.PyObject_SetItem(m, lE, wu, w)
	a = m.M
	if wv < lF {
		lL = lF
		goto bE
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lG = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lG {
		goto bF
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = lH
	if lH != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bF:
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lI
	lJ = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[49])))
	eU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[50])))
	wx = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, ww, eU, wx)
	a = m.M
	if br == lI {
		goto fL
	}
	lK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lK {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = lK + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	lO = br
fN:
	lP = 0
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[77])))
	wD = m.Env.PyObject_SetItem(m, lO, wC, y)
	a = m.M
	if wD < lP {
		lV = lP
		goto bG
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lQ = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < lQ {
		goto bH
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = lR
	if lR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bH:
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lS
	lT = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[49])))
	eX = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[50])))
	wF = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, wE, eX, wF)
	a = m.M
	if bs == lS {
		goto fO
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lU {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lU + 1
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	lY = bs
fQ:
	lZ = 0
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[78])))
	wL = m.Env.PyObject_SetItem(m, lY, wK, v)
	a = m.M
	if wL < lZ {
		l5 = lZ
		goto bI
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < l0 {
		goto bJ
	}
	l1 = l0 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = l1
	if l1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bJ:
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	l3 = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[49])))
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[79])))
	wN = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, wM, e0, wN)
	a = m.M
	if cJ == l2 {
		goto fR
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l4 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l4 + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cJ
fT:
	l9 = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[49])))
	e1 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[50])))
	wS = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, wR, e1, wS)
	a = m.M
	if bt == 0 {
		goto fU
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ma {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ma + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	md = bt
fW:
	me = 0
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[80])))
	wY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wZ = m.Env.PyObject_SetItem(m, md, wX, wY)
	a = m.M
	if me <= wZ {
		goto fX
	}
	c = 544
	d = me
	goto a
bK:
	c = 544
	d = 0
	goto a
fR:
	l6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l6 == 0 {
		goto bL
	}
	wO = m.G18
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = m.Env.PyErr_GivenExceptionMatches(m, l6, wP)
	a = m.M
	if wQ != 0 {
		goto fY
	}
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l7
	c = 544
	d = l7
	goto a
bI:
	c = 543
	d = l5
	goto a
fO:
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW == 0 {
		goto bM
	}
	wG = m.G18
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_GivenExceptionMatches(m, lW, wH)
	a = m.M
	if wI != 0 {
		goto fZ
	}
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lX
	c = 543
	d = lX
	goto a
bG:
	c = 542
	d = lV
	goto a
fL:
	lM = m.Env.PyErr_Occurred(m)
	a = m.M
	if lM == 0 {
		goto bN
	}
	wy = m.G18
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_GivenExceptionMatches(m, lM, wz)
	a = m.M
	if wA != 0 {
		goto f0
	}
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lN
	c = 542
	d = lN
	goto a
bE:
	c = 541
	d = lL
	goto a
fI:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto bO
	}
	wq = m.G18
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_GivenExceptionMatches(m, lC, wr)
	a = m.M
	if ws != 0 {
		goto f1
	}
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lD
	c = 541
	d = lD
	goto a
bC:
	c = 540
	d = lB
	goto a
fF:
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls == 0 {
		goto bP
	}
	wi = m.G18
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = m.Env.PyErr_GivenExceptionMatches(m, ls, wj)
	a = m.M
	if wk != 0 {
		goto f2
	}
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lt
	c = 540
	d = lt
	goto a
bP:
	eP = Fn8770(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	if eP != 0 {
		lu = eP
		goto fH
	}
	lB = 0
	goto bC
f2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
bO:
	eS = Fn8770(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eS
	if eS != 0 {
		lE = eS
		goto fK
	}
	lL = 0
	goto bE
f1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
bN:
	eV = Fn8770(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	if eV != 0 {
		lO = eV
		goto fN
	}
	lV = 0
	goto bG
f0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
bM:
	eY = Fn8770(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	if eY != 0 {
		lY = eY
		goto fQ
	}
	l5 = 0
	goto bI
fZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
bL:
	l8 = Fn8770(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l8
	if l8 == 0 {
		goto bK
	}
	goto fT
fY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bL
fU:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb == 0 {
		goto bQ
	}
	wT = m.G18
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_GivenExceptionMatches(m, mb, wU)
	a = m.M
	if wV != 0 {
		goto f3
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mc
	c = 544
	d = mc
	goto a
bQ:
	e2 = Fn8770(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e2
	if e2 == 0 {
		goto bK
	}
	md = e2
	goto fW
f3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bQ
fX:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mf = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mf {
		goto bR
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = mg
	if mg != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mh = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mh {
		goto bS
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = mi
	if mi != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bS:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mj
	mk = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[49])))
	e5 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[53])))
	w1 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, w0, e5, w1)
	a = m.M
	if bu == mj {
		goto f4
	}
	ml = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ml {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ml + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	cK = bu
f6:
	w5 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[81])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(w6)+72))
	if mp == 0 {
		goto f7
	}
	w7 = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, cK, mo)
	a = m.M
	e7 = w7
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e7
	cL = 545
	if e7 == 0 {
		gQ = cL
		goto K
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mq = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mq {
		goto bT
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mr
	if mr != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bT:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ms
	mt = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[49])))
	e9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[50])))
	xa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, w9, e9, xa)
	a = m.M
	if bv == ms {
		goto f9
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mu {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = mu + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	mx = bv
gb:
	my = 0
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[81])))
	xg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xh = m.Env.PyObject_SetItem(m, mx, xf, xg)
	a = m.M
	if xh < my {
		az = my
		aA = cL
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mz = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mz {
		goto bU
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mA
	if mA != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mB = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mB {
		goto bV
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = mC
	if mC != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bV:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fd
	mD = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[49])))
	fe = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[82])))
	xj = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, xi, fe, xj)
	a = m.M
	if bw == fd {
		goto gc
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mE {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = mE + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	W = bw
ge:
	xn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	xo = m.G23
	if xn == xo {
		goto gf
	}
	ar = W
	cM = E
	cN = -2147483648
L:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mL
	xp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = xp
	xq = Fn8760(m, ar, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = xq
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cO == mL {
		goto M
	}
	mM = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mM {
		goto M
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mN
	if mN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mO {
		goto bW
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mP
	if mP != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bW:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	cQ = 546
	xr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if xr == cP {
		g = cP
		h = cQ
		goto b
	}
	mQ = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[49])))
	fj = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[50])))
	xt = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, xs, fj, xt)
	a = m.M
	if bx == 0 {
		goto gg
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mR {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = mR + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	by = bx
gi:
	mU = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[83])))
	xz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xA = m.Env.PyObject_SetItem(m, by, xy, xz)
	a = m.M
	if xA < mU {
		az = mU
		aA = cQ
		goto d
	}
	mV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mV {
		goto bX
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mW
	if mW != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mX = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mX {
		goto bY
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mY
	if mY != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bY:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mZ
	m0 = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[49])))
	fm = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[82])))
	xC = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, xB, fm, xC)
	a = m.M
	if bz == mZ {
		goto gj
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m1 {
		P = bz
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = m1 + 1
	P = bz
bZ:
	xG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xH = m.G23
	if xG == xH {
		goto gk
	}
	X = 0
	cR = -2147483648
	as = P
	cS = E
N:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = m8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	xI = Fn8760(m, as, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xI
	if X == m8 {
		goto O
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < m9 {
		goto O
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = na
	if na != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	nb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nb {
		goto b0
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nc
	if nc != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b0:
	cT = 547
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y == 0 {
		gQ = cT
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	nd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nd {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nd + 1
gl:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ne
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	xL = m.Env.PyObject_VectorcallMethod(m, xK, b+12, int32(-2147483647), ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = xL
	nf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nf {
		goto b1
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ng
	if ng != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nh = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < nh {
		goto b2
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = ni
	if ni != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
b2:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cU
	xM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if xM == cU {
		g = cU
		h = cT
		goto b
	}
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[50])))
	fq = Fn8756(m, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fq
	if fq == 0 {
		g = cU
		h = cT
		goto b
	}
	nj = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[85])))
	xR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xS = m.Env.PyObject_SetItem(m, fq, xQ, xR)
	a = m.M
	if xS < nj {
		az = nj
		aA = cT
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nk = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nk {
		goto b3
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = nl
	if nl != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
b3:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nm
	fs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nn = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nn {
		goto b4
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = no
	if no != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
b4:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = np
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[50])))
	ft = Fn8756(m, xU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ft
	nq = 548
	if ft == np {
		g = nm
		h = nq
		goto b
	}
	nr = 0
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[59])))
	xX = m.Env.PyObject_SetItem(m, ft, xW, x)
	a = m.M
	if xX < nr {
		az = nr
		aA = nq
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ns = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ns {
		goto b5
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = nt
	if nt != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
b5:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nu
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8830(m, bC, b+24, b+28, b+32)
	a = m.M
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[53])))
	bD = Fn8756(m, xZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	if bD == nu {
		goto e
	}
	x0 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[86])))
	x1 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(x1)+72))
	if nw == 0 {
		goto gm
	}
	x2 = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, bD, nv)
	a = m.M
	fv = x2
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fv
	if fv == 0 {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nx {
		goto b6
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = ny
	if ny != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
b6:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nz
	x4 = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[87])))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x5 = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(x5)+72))
	if nB == nz {
		goto gp
	}
	x6 = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, fx, nA)
	a = m.M
	fy = x6
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	if fy == 0 {
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nC = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < nC {
		goto b7
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = nD
	if nD != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
b7:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fA
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ya = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[88])))
	nE = Fn8820(m, x9, ya, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nE
	if nE == fA {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nF = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < nF {
		goto b8
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = nG
	if nG != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
b8:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nH
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[50])))
	fC = Fn8756(m, yc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	if fC == nH {
		goto e
	}
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[89])))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yg = m.Env.PyObject_SetItem(m, fC, ye, yf)
	a = m.M
	if yg < 0 {
		goto e
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nI = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nI {
		goto b9
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = nJ
	if nJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nK = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nK {
		goto ca
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nL
	if nL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
ca:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	yh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8745(m, yh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	yi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8745(m, yi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cV
	yj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8745(m, yj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
gr:
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[51])))
	Z = Fn8756(m, yB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	fH = 0
	fI = 554
	if Z == fH {
		g = fH
		h = fI
		goto b
	}
	yC = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[60])))
	yD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(yD)+72))
	if nS == 0 {
		goto gs
	}
	yE = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, Z, nR)
	a = m.M
	fJ = yE
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fJ
	if fJ == 0 {
		g = fH
		h = fI
		goto b
	}
	nT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nT {
		goto cb
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nU
	if nU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cb:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fK
	yG = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yI = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[90])))
	nV = Fn8757(m, yH, yI)
	a = m.M
	if nV < fK {
		az = fK
		aA = fI
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nW = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nW {
		goto cc
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = nX
	if nX != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cc:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	if nV == bE {
		goto gu
	}
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nY
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[91])))
	nZ = Fn8756(m, yK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nZ
	fM = 555
	if nZ == nY {
		g = bE
		h = fM
		goto b
	}
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[50])))
	bF = Fn8756(m, yM)
	a = m.M
	if bF == 0 {
		g = bE
		h = fM
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yN = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	yO = m.G23
	if yN != yO {
		cW = -2147483647
		bG = 0
		cX = E
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < n0 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = n0 + 1
gv:
	n1 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < n1 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = n1 + 1
gw:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	fQ = 2
	fR = b + 12
	n2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < n2 {
		cW = fQ
		bG = aJ
		cX = fR
		goto P
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = n3
	if n3 != 0 {
		cW = fQ
		bG = aJ
		cX = fR
		goto P
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	cW = fQ
	bG = aJ
	cX = fR
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	yP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yQ = Fn8760(m, yP, cX, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yQ
	Fn8745(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < n4 {
		goto cd
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = n5
	if n5 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cd:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n6 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < n6 {
		goto ce
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = n7
	if n7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
ce:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fT
	cY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cY == fT {
		q2 = fM
		q3 = fT
		goto cf
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < n8 {
		goto cg
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = n9
	if n9 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cg:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cZ
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[53])))
	bH = Fn8756(m, yS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	oa = 556
	if bH == cZ {
		gL = cZ
		goto Q
	}
	yT = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[92])))
	yU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oc == 0 {
		goto gx
	}
	yV = m.T0[oc].(func(*base.Module, int32, int32) int32)(m, bH, ob)
	a = m.M
	fU = yV
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fU
	if fU == 0 {
		gL = cZ
		goto Q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	od = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < od {
		goto ch
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = oe
	if oe != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ch:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fW
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[50])))
	fX = Fn8756(m, yY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fX
	if fX == fW {
		gL = fW
		goto Q
	}
	of = 0
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[93])))
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y2 = m.Env.PyObject_SetItem(m, fX, y0, y1)
	a = m.M
	if y2 < of {
		q2 = oa
		q3 = of
		goto cf
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	og = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < og {
		goto ci
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = oh
	if oh != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oi = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < oi {
		goto cj
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = oj
	if oj != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
gu:
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[94])))
	aa = Fn8756(m, y4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	ok = 557
	if aa == 0 {
		g = bE
		h = ok
		goto b
	}
	y5 = m.G9
	if aa == y5 {
		goto ck
	}
	y6 = m.G10
	if aa == y6 {
		goto ck
	}
	y7 = m.G5
	if aa != y7 {
		goto gz
	}
ck:
	y8 = m.G9
	c0 = aa
	on = base.B2i32(aa != y8)
gA:
	oo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oo {
		goto cl
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = op
	if op != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
cl:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oq
	if on != 0 {
		goto cm
	}
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = or
	c1 = 561
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[95])))
	ab = Fn8756(m, zb)
	a = m.M
	if ab == or {
		g = oq
		h = c1
		goto b
	}
	zc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	zd = m.G23
	if zc == zd {
		goto gB
	}
	c2 = -2147483648
	at = ab
	c3 = E
R:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c4
	ze = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ze
	zf = Fn8760(m, at, c3, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zf
	zg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8745(m, zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	ow = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ow {
		goto cn
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ox
	if ox != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cn:
	zh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if zh == 0 {
		g = c4
		h = c1
		goto b
	}
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[50])))
	aK = Fn8756(m, zj)
	a = m.M
	if aK == 0 {
		g = c4
		h = c1
		goto b
	}
	oy = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[96])))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zn = m.Env.PyObject_SetItem(m, aK, zl, zm)
	a = m.M
	if oy <= zn {
		goto gC
	}
	aR = oy
	aS = c1
	aT = aK
	aU = 0
	goto g
f4:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto co
	}
	w2 = m.G18
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_GivenExceptionMatches(m, mm, w3)
	a = m.M
	if w4 != 0 {
		goto gD
	}
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mn
	c = 545
	d = mn
	goto a
co:
	e6 = Fn8770(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e6
	if e6 != 0 {
		cK = e6
		goto f6
	}
	c = 545
	d = 0
	goto a
gD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto co
f7:
	w8 = m.Env.PyObject_GetAttr(m, cK, mo)
	a = m.M
	e7 = w8
	goto f8
K:
	c = gQ
	d = 0
	goto a
f9:
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto cp
	}
	xb = m.G18
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_GivenExceptionMatches(m, mv, xc)
	a = m.M
	if xd != 0 {
		goto gE
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mw
	c = cL
	d = mw
	goto a
cp:
	fa = Fn8770(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa
	if fa == 0 {
		gQ = cL
		goto K
	}
	mx = fa
	goto gb
gE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
d:
	q8 = 0
	aR = az
	aS = aA
	aT = q8
	aU = q8
	goto g
gc:
	mF = m.Env.PyErr_Occurred(m)
	a = m.M
	if mF == 0 {
		goto cq
	}
	xk = m.G18
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.Env.PyErr_GivenExceptionMatches(m, mF, xl)
	a = m.M
	if xm != 0 {
		goto gF
	}
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mG
	c = 546
	d = mG
	goto a
cq:
	ff = Fn8770(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ff
	if ff != 0 {
		W = ff
		goto ge
	}
	c = 546
	d = 0
	goto a
gF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cq
gf:
	fg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fg
	aH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mH {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = mH + 1
gG:
	mI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mI {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = mI + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	fh = 1
	fi = b + 12
	mJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mJ {
		ar = aH
		cM = fi
		cN = fh
		goto L
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mK
	if mK != 0 {
		ar = aH
		cM = fi
		cN = fh
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	ar = aH
	cM = fi
	cN = fh
	goto L
b:
	q7 = 0
	aR = g
	aS = h
	aT = q7
	aU = q7
	goto g
gg:
	mS = m.Env.PyErr_Occurred(m)
	a = m.M
	if mS == 0 {
		goto cr
	}
	xu = m.G18
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	xw = m.Env.PyErr_GivenExceptionMatches(m, mS, xv)
	a = m.M
	if xw != 0 {
		goto gI
	}
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mT
	c = cQ
	d = mT
	goto a
cr:
	fk = Fn8770(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fk
	if fk == 0 {
		g = cP
		h = cQ
		goto b
	}
	by = fk
	goto gi
gI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
cs:
	c = 547
	d = 0
	goto a
gj:
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 == 0 {
		goto gJ
	}
	xD = m.G18
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_GivenExceptionMatches(m, m2, xE)
	a = m.M
	if xF == 0 {
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gJ:
	m3 = Fn8770(m, fm)
	a = m.M
	if m3 == 0 {
		goto cs
	}
	P = m3
	goto bZ
gk:
	bA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m4 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = m4 + 1
gK:
	m5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m5 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = m5 + 1
gL:
	fn = 1
	fo = b + 12
	m6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < m6 {
		X = bB
		cR = fn
		as = bA
		cS = fo
		goto N
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m7
	if m7 != 0 {
		X = bB
		cR = fn
		as = bA
		cS = fo
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	X = bB
	cR = fn
	as = bA
	cS = fo
	goto N
ct:
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8834(m, bC, Bm, Bn, Bo)
	a = m.M
	q9 = q5
	ra = q6
	rb = 0
	goto eh
cu:
	q5 = q4
	q6 = 0
	goto ct
e:
	yk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8745(m, yk)
	a = m.M
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	yl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8745(m, yl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fF
	ym = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8745(m, ym)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF
	yn = m.G4
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = Fn8831(m, bC, yo)
	a = m.M
	if yp != 0 {
		goto gM
	}
	q4 = 550
	goto cu
gm:
	x3 = m.Env.PyObject_GetAttr(m, bD, nv)
	a = m.M
	fv = x3
	goto gn
gp:
	x7 = m.Env.PyObject_GetAttr(m, fx, nA)
	a = m.M
	fy = x7
	goto gq
gM:
	fG = m.G1
	Fn8768(m, fG+14463, 550, fG+2674)
	a = m.M
	Fn8840(m, bC, b+44, b+40, b+36)
	a = m.M
	nM = 552
	yq = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[50])))
	aI = Fn8756(m, yq)
	a = m.M
	if aI == 0 {
		q4 = nM
		goto cu
	}
	nN = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[89])))
	ys = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[68])))
	yt = m.Env.PyObject_SetItem(m, aI, yr, ys)
	a = m.M
	if !(0 <= yt) {
		q5 = nM
		q6 = aI
		goto ct
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < nO {
		goto cv
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = nP
	if nP != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cv:
	yu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8745(m, yu)
	a = m.M
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nQ
	yv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8745(m, yv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nQ
	yw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8745(m, yw)
	a = m.M
	yx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	yy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8834(m, bC, yx, yy, yz)
	a = m.M
	goto gr
gs:
	yF = m.Env.PyObject_GetAttr(m, Z, nR)
	a = m.M
	fJ = yF
	goto gt
S:
	gP = 0
	i = gP
	j = gM
	e = gN
	f = gP
	k = gO
	l = gP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
cf:
	gM = q2
	gN = 0
	gO = q3
	goto S
Q:
	gM = oa
	gN = 0
	gO = gL
	goto S
gx:
	yW = m.Env.PyObject_GetAttr(m, bH, ob)
	a = m.M
	fU = yW
	goto gy
gz:
	ol = 0
	om = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if om < ol {
		az = ol
		aA = ok
		goto d
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c0 = y9
	on = base.B2i32(om == 0)
	goto gA
cm:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[50])))
	ac = Fn8756(m, zp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	aL = 564
	if ac == c5 {
		g = c5
		h = aL
		goto b
	}
	zq = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[97])))
	zr = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(zr)+72))
	if oE == 0 {
		goto gN
	}
	zs = m.T0[oE].(func(*base.Module, int32, int32) int32)(m, ac, oD)
	a = m.M
	Q = zs
gO:
	if Q == 0 {
		g = c5
		h = aL
		goto b
	}
	oF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < oF {
		goto cw
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oG
	if oG != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	zu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	zv = m.G23
	if zu == zv {
		goto gP
	}
	au = Q
	c6 = -2147483647
	c7 = E
T:
	zw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = zw
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zy
	G = Fn8760(m, au, c7, c6)
	a = m.M
	zz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8745(m, zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	oL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oL {
		goto cx
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oM
	if oM != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cx:
	f7 = 0
	if G == f7 {
		g = f7
		h = aL
		goto b
	}
	zA = m.G9
	if G == zA {
		goto cy
	}
	zB = m.G10
	if G == zB {
		goto cy
	}
	zC = m.G5
	if G != zC {
		goto gQ
	}
cy:
	zD = m.G9
	oP = base.B2i32(G == zD)
gR:
	oQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oQ {
		goto cz
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oR
	if oR != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cz:
	if oP == 0 {
		goto gS
	}
	oS = m.G1
	oT = oS + 912036
	oU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[99])))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	if oV < 1073741824 {
		o0 = oV
		o1 = oT
		o2 = oU
		goto cA
	}
	f8 = oT
cB:
	zE = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zE
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[50])))
	aM = Fn8756(m, zG)
	a = m.M
	if aM == 0 {
		g = f7
		h = aL
		goto b
	}
	o3 = 0
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[100])))
	zJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zK = m.Env.PyObject_SetItem(m, aM, zI, zJ)
	a = m.M
	if o3 <= zK {
		goto gT
	}
	aR = o3
	aS = aL
	aT = aM
	aU = 0
	goto g
gB:
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f0
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	os = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < os {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = os + 1
gU:
	ot = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ot {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ot + 1
gV:
	f1 = 1
	f2 = b + 12
	ou = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ou {
		c2 = f1
		at = bI
		c3 = f2
		goto R
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ov
	if ov != 0 {
		c2 = f1
		at = bI
		c3 = f2
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c2 = f1
	at = bI
	c3 = f2
	goto R
gC:
	oz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < oz {
		goto cC
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = oA
	if oA != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cC:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oB = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < oB {
		goto cD
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = oC
	if oC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto cm
gN:
	zt = m.Env.PyObject_GetAttr(m, ac, oD)
	a = m.M
	Q = zt
	goto gO
gP:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f4
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oH {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = oH + 1
gW:
	oI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oI {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oI + 1
gX:
	f5 = 2
	f6 = b + 12
	oJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oJ {
		au = bJ
		c6 = f5
		c7 = f6
		goto T
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oK
	if oK != 0 {
		au = bJ
		c6 = f5
		c7 = f6
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	au = bJ
	c6 = f5
	c7 = f6
	goto T
gQ:
	oN = 0
	oO = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if oN <= oO {
		oP = oO
		goto gR
	}
	gM = aL
	gN = G
	gO = oN
	goto S
cA:
	*(*int32)(unsafe.Add(a, uint32(o2))) = o0 + 1
	f8 = o1
	goto cB
gS:
	oW = m.G1
	oX = oW + 910740
	oY = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[68])))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < oZ {
		f8 = oX
		goto cB
	}
	o0 = oZ
	o1 = oX
	o2 = oY
	goto cA
gT:
	o4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < o4 {
		goto cE
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = o5
	if o5 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cE:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o6 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < o6 {
		goto cF
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = o7
	if o7 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
cF:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	c8 = 567
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[50])))
	ad = Fn8756(m, zM)
	a = m.M
	if ad == bK {
		g = bK
		h = c8
		goto b
	}
	zN = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[97])))
	zO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if o9 == 0 {
		goto gY
	}
	zP = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, ad, o8)
	a = m.M
	ga = zP
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ga
	if ga != 0 {
		goto g0
	}
	aR = bK
	aS = c8
	aT = 0
	aU = ad
	goto g
gY:
	zQ = m.Env.PyObject_GetAttr(m, ad, o8)
	a = m.M
	ga = zQ
	goto gZ
g0:
	pa = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pa {
		goto cG
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pb
	if pb != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cG:
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[79])))
	bL = Fn8756(m, zS)
	a = m.M
	if bL == 0 {
		g = bK
		h = c8
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zT = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	zU = m.G23
	if zT == zU {
		goto g1
	}
	bN = 0
	c9 = -2147483646
	da = E
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	zV = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	zX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zY = Fn8760(m, zX, da, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zY
	Fn8745(m, bN)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pg {
		goto cH
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ph
	if ph != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cH:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pi = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < pi {
		goto cI
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = pj
	if pj != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cI:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gh
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == gh {
		az = gh
		aA = c8
		goto d
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = db
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[51])))
	bO = Fn8756(m, z0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	gi = 568
	if bO == db {
		b6 = db
		b7 = gi
		goto h
	}
	z1 = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[60])))
	z2 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(z2)+72))
	if pl == 0 {
		goto g2
	}
	z3 = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, bO, pk)
	a = m.M
	gj = z3
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	if gj == 0 {
		b6 = db
		b7 = gi
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pm = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < pm {
		goto cJ
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = pn
	if pn != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cJ:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gl
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z7 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[69])))
	po = Fn8757(m, z6, z7)
	a = m.M
	if po < gl {
		qZ = gl
		q0 = gi
		goto cK
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pp = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < pp {
		goto cL
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = pq
	if pq != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if po != 0 {
		goto g4
	}
	aP = A
	bZ = 0
g5:
	dm = 581
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[102])))
	ah = Fn8756(m, AR)
	a = m.M
	if ah != 0 {
		goto g6
	}
	gv = 0
	i = gv
	j = dm
	e = gv
	f = gv
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g1:
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pc {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = pc + 1
g7:
	pd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pd {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = pd + 1
g8:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gc
	ge = 3
	gf = b + 12
	pe = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < pe {
		bN = bM
		c9 = ge
		da = gf
		goto U
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = pf
	if pf != 0 {
		bN = bM
		c9 = ge
		da = gf
		goto U
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	bN = bM
	c9 = ge
	da = gf
	goto U
i:
	q1 = 0
	i = b8
	j = b9
	e = ca
	f = q1
	k = q1
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
h:
	b8 = b6
	b9 = b7
	ca = 0
	goto i
g2:
	z4 = m.Env.PyObject_GetAttr(m, bO, pk)
	a = m.M
	gj = z4
	goto g3
cK:
	b8 = qZ
	b9 = q0
	ca = 0
	goto i
V:
	b6 = 0
	b7 = gK
	goto h
cM:
	qY = 0
	i = qX
	j = pQ
	e = qY
	f = qY
	k = aw
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
cN:
	qW = 0
	i = qV
	j = di
	e = qW
	f = R
	k = qW
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g4:
	z8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[103])))
	ae = Fn8756(m, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	pr = 569
	if ae == 0 {
		gK = pr
		goto V
	}
	Aa = m.G9
	if ae == Aa {
		goto cO
	}
	Ab = m.G10
	if ae == Ab {
		goto cO
	}
	Ac = m.G5
	if ae != Ac {
		goto g9
	}
cO:
	Ad = m.G9
	pu = base.B2i32(ae != Ad)
	dc = ae
ha:
	pv = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pv {
		goto cP
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pw
	if pw != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cP:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[51])))
	s = Fn8756(m, Ag)
	a = m.M
	if pu != 0 {
		goto hb
	}
	bP = 573
	if s == 0 {
		b6 = aN
		b7 = bP
		goto h
	}
	Ah = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[52])))
	Ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
	py = *(*int32)(unsafe.Add(a, uint32(Ai)+72))
	if py == 0 {
		goto hc
	}
	Aj = m.T0[py].(func(*base.Module, int32, int32) int32)(m, s, px)
	a = m.M
	H = Aj
hd:
	if H != 0 {
		goto he
	}
	pz = 0
	i = aN
	j = bP
	e = pz
	f = s
	k = pz
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g9:
	ps = 0
	pt = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if pt < ps {
		qZ = ps
		q0 = pr
		goto cK
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pu = base.B2i32(pt == 0)
	dc = Ae
	goto ha
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aP = bX
	bZ = bY
	goto g5
cQ:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bX = ql
	bY = qm
	goto j
hb:
	di = 580
	if s == 0 {
		b6 = aN
		b7 = di
		goto h
	}
	AD = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[52])))
	AE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(AE)+72))
	if p3 == 0 {
		goto hf
	}
	AF = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, s, p2)
	a = m.M
	R = AF
hg:
	if R != 0 {
		goto hh
	}
	b8 = aN
	b9 = di
	ca = s
	goto i
hc:
	Ak = m.Env.PyObject_GetAttr(m, s, px)
	a = m.M
	H = Ak
	goto hd
he:
	pA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pA {
		goto cR
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pB
	if pB != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	pC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pC {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = pC + 1
hi:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pD
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[104])))
	af = Fn8756(m, Am)
	a = m.M
	if af == 0 {
		b8 = pD
		b9 = bP
		ca = H
		goto i
	}
	An = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Ao = m.G23
	if An == Ao {
		goto hj
	}
	dd = -2147483648
	bS = 0
	av = af
	de = E
W:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = Fn8760(m, av, de, dd)
	a = m.M
	Fn8745(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pJ {
		goto cS
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pK
	if pK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cS:
	if bT != 0 {
		goto hk
	}
	b8 = 0
	b9 = bP
	ca = H
	goto i
hj:
	bQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	pE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < pE {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = pE + 1
hl:
	pF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < pF {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = pF + 1
hm:
	gn = 1
	gp = b + 12
	pG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < pG {
		dd = gn
		bS = bR
		av = bQ
		de = gp
		goto W
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = pH
	if pH != 0 {
		dd = gn
		bS = bR
		av = bQ
		de = gp
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	dd = gn
	bS = bR
	av = bQ
	de = gp
	goto W
hk:
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Ap
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	pL = 0
	As = m.Env.PyObject_VectorcallMethod(m, Ar, b+12, int32(-2147483646), pL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = As
	At = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8745(m, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < pM {
		goto cT
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = pN
	if pN != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cT:
	pO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pO {
		goto cU
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pP
	if pP != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cU:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aw == 0 {
		gK = bP
		goto V
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = df
	pQ = 574
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[51])))
	ag = Fn8756(m, Av)
	a = m.M
	if ag == df {
		qX = df
		goto cM
	}
	Aw = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[52])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(Ax)+72))
	if pS == 0 {
		goto hn
	}
	Ay = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, ag, pR)
	a = m.M
	gq = Ay
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gq
	if gq != 0 {
		goto hp
	}
	i = df
	j = pQ
	e = 0
	f = ag
	k = aw
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
hn:
	Az = m.Env.PyObject_GetAttr(m, ag, pR)
	a = m.M
	gq = Az
	goto ho
hp:
	pT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pT {
		goto cV
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pU
	if pU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cV:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pV {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pV + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dg
	pW = 0
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[106])))
	AC = m.Env.PyObject_VectorcallMethod(m, AB, b+12, int32(-2147483645), pW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AC
	Fn8745(m, dg)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pX = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pX {
		goto cW
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pY
	if pY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cW:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pZ
	dh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dh == pZ {
		qX = pW
		goto cM
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < p0 {
		bX = dh
		bY = aw
		goto j
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = p1
	if p1 == 0 {
		ql = dh
		qm = aw
		goto cQ
	}
	bX = dh
	bY = aw
	goto j
hf:
	AG = m.Env.PyObject_GetAttr(m, s, p2)
	a = m.M
	R = AG
	goto hg
hh:
	p4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p4 {
		goto cX
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p5
	if p5 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	p6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < p6 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = p6 + 1
hr:
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[104])))
	S = Fn8756(m, AI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	if S == 0 {
		qV = aN
		goto cN
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	AK = m.G23
	if AJ == AK {
		goto hs
	}
	ax = S
	dj = -2147483648
	bV = 0
	dk = E
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	bW = Fn8760(m, ax, dk, dj)
	a = m.M
	Fn8745(m, bV)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qb {
		goto cY
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qc
	if qc != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cY:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu
	if bW == gu {
		qV = gu
		goto cN
	}
	AL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = AL
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bW
	qd = 0
	AO = m.Env.PyObject_VectorcallMethod(m, AN, b+12, int32(-2147483646), qd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8745(m, AP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qe {
		goto cZ
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qf
	if qf != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cZ:
	qg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < qg {
		goto c0
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = qh
	if qh != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c0:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl == 0 {
		gK = di
		goto V
	}
	qi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qi {
		bX = dl
		bY = 0
		goto j
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qj
	qk = 0
	if qj != 0 {
		bX = dl
		bY = qk
		goto j
	}
	ql = dl
	qm = qk
	goto cQ
hs:
	aO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	p7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < p7 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = p7 + 1
ht:
	p8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < p8 {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = p8 + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	gs = 1
	gt = b + 12
	p9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < p9 {
		ax = aO
		dj = gs
		bV = bU
		dk = gt
		goto X
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qa
	if qa != 0 {
		ax = aO
		dj = gs
		bV = bU
		dk = gt
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ax = aO
	dj = gs
	bV = bU
	dk = gt
	goto X
g6:
	AS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	AT = m.G23
	if AS == AT {
		goto hv
	}
	gy = 0
	b0 = ah
	qr = -2147483647
	qs = E
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gy
	AU = Fn8760(m, b0, qs, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AU
	Fn8745(m, gy)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qt {
		goto c1
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qu
	if qu != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
c1:
	gz = 0
	AV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if AV == gz {
		b4 = gz
		b5 = dm
		goto k
	}
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[50])))
	aQ = Fn8756(m, AX)
	a = m.M
	if aQ == 0 {
		b4 = gz
		b5 = dm
		goto k
	}
	qv = 0
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[101])))
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A1 = m.Env.PyObject_SetItem(m, aQ, AZ, A0)
	a = m.M
	if qv <= A1 {
		goto hx
	}
	gH = qv
	gI = dm
	gJ = aQ
c2:
	i = gH
	j = gI
	e = gJ
	f = 0
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
hv:
	gw = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	qn = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < qn {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = qn + 1
hy:
	qo = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < qo {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = qo + 1
hz:
	qp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < qp {
		goto c3
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qq
	if qq != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
c3:
	gy = gx
	b0 = gw
	qr = 2
	qs = b + 12
	goto hw
k:
	gH = b4
	gI = b5
	gJ = 0
	goto c2
hx:
	qw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qw {
		goto c4
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qx
	if qx != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
c4:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qy = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < qy {
		goto c5
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = qz
	if qz != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
c5:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[53])))
	b1 = Fn8756(m, A3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	gB = 585
	if b1 == dn {
		b4 = dn
		b5 = gB
		goto k
	}
	A4 = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[107])))
	A5 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(A5)+72))
	if qB == 0 {
		goto hA
	}
	A6 = m.T0[qB].(func(*base.Module, int32, int32) int32)(m, b1, qA)
	a = m.M
	ay = A6
hB:
	if ay == 0 {
		b4 = dn
		b5 = gB
		goto k
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qC = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < qC {
		goto c6
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = qD
	if qD != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
c6:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[108])))
	qE = Fn8757(m, ay, A9)
	a = m.M
	if gD <= qE {
		goto hC
	}
	gH = gD
	gI = gB
	gJ = ay
	goto c2
hA:
	A7 = m.Env.PyObject_GetAttr(m, b1, qA)
	a = m.M
	ay = A7
	goto hB
hC:
	qF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qF {
		goto c7
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qG
	if qG != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
c7:
	qH = 0
	if qE == qH {
		b3 = qH
		goto o
	}
	gE = 0
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[109])))
	I = Fn8753(m, Bb, gE, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	if I != 0 {
		goto hD
	}
	b4 = gE
	b5 = 586
	goto k
Y:
	qU = 0
	i = gG
	j = gF
	e = qU
	f = qU
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
o:
	qP = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[49])))
	Bj = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[110])))
	Bk = m.G9
	Bl = m.Env.PyDict_SetItem(m, Bi, Bj, Bk)
	a = m.M
	if 0 <= Bl {
		goto hE
	}
	gF = 590
	gG = b3
	goto Y
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	qI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qI {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = qI + 1
hF:
	qJ = 587
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[50])))
	b2 = Fn8756(m, Bd)
	a = m.M
	if b2 == 0 {
		gF = qJ
		gG = I
		goto Y
	}
	Be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Be
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	qK = 0
	do = m.Env.PyObject_VectorcallMethod(m, Bg, b+12, int32(-2147483646), qK)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8745(m, Bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qL {
		goto c8
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qM
	if qM != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c8:
	if do == 0 {
		gF = qJ
		gG = I
		goto Y
	}
	qN = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qN {
		b3 = I
		goto o
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = qO
	if qO != 0 {
		b3 = I
		goto o
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	b3 = I
	goto o
hE:
	qQ = m.G5
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < qR {
		qT = qQ
		goto hG
	}
	qS = m.G5
	*(*int32)(unsafe.Add(a, uint32(qS))) = qR + 1
	qT = qS
hG:
	cb = b3
	se = qT
	cc = bZ
	cd = aP
	ce = x
	cf = y
	cg = z
	ch = v
	ci = w
	goto db
}
func Fn11240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, tz, b, hy, cf, hz, tA, hA, hB, ba, tB, tC, hC, hD, hE, hF int32
	var hG, hH, d, hI, hJ, hK, tD, dP, tE, bb, hL, hM, tF, tG, tH, hN int32
	var dQ, bc, hO, hP, hQ, hR, hS, dR, tI, tJ, hT, cg, hU, hV, tK, dS int32
	var hW, hX, c, tL, hY, tM, hZ, tN, tO, G, O, h0, h1, tP, dT, tQ int32
	var bd, h2, h3, tR, tS, tT, h4, dU, h5, ch, tU, h6, tV, h7, tW, tX int32
	var dV, dW, dX, h8, h9, ia, tY, ib, dY, tZ, ic, t0, t1, dZ, d0, id int32
	var ie, ci, t2, i, ig, ih, t3, t4, t5, be, d1, ii, ij, t6, ik, t7 int32
	var t8, t9, ua, ub, il, uc, im, ud, bf, in, ue, io, uf, aH, ak, ip int32
	var iq, ir, is, it, ug, d2, uh, bg, iu, iv, ui, uj, uk, iw, d3, cj int32
	var ul, ix, um, iy, un, uo, U, d4, d5, iz, iA, iB, up, iC, uq, iD int32
	var ur, us, d6, iE, iF, iG, ut, uu, iH, uv, uw, iI, ux, ck, iJ, iK int32
	var d7, iL, iM, d8, iN, iO, iP, P, iQ, uy, d9, uz, bh, iR, iS, uA int32
	var uB, uC, iT, ea, iU, cl, uD, iV, uE, iW, uF, uG, eb, al, ec, iX int32
	var iY, iZ, uH, i0, ed, uI, i1, uJ, uK, ee, ef, i2, i3, uL, aI, uM int32
	var uN, uO, i4, i5, i6, uP, cm, i7, i8, i9, ja, jb, uQ, eg, uR, bi int32
	var jc, jd, uS, uT, uU, je, eh, cn, uV, jf, uW, jg, uX, uY, ei, ej int32
	var jh, ji, jj, uZ, jk, ek, u0, jl, u1, u2, el, em, jm, jn, co, u3 int32
	var j, jo, jp, u4, u5, u6, bj, en, jq, jr, u7, js, u8, u9, va, vb int32
	var vc, jt, vd, ju, ve, bk, jv, vf, jw, vg, aJ, am, jx, jy, jz, jA int32
	var jB, vh, eo, vi, bl, jC, jD, vj, vk, vl, jE, ep, cp, vm, jF, vn int32
	var jG, vo, vp, V, bm, eq, jH, jI, jJ, vq, jK, vr, jL, vs, vt, er int32
	var jM, jN, jO, jP, vu, es, vv, bn, jQ, jR, vw, vx, vy, jS, W, vz int32
	var jT, vA, jU, vB, vC, X, jV, jW, vD, jX, vE, jY, vF, vG, aK, jZ int32
	var j0, j1, vH, vI, vJ, vK, j2, vL, cq, j3, j4, et, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, at, kd, vM, eu, vN, bo, ke, kf, vO, vP, vQ, kg int32
	var ev, cr, vR, kh, vS, ki, vT, vU, ew, an, ex, kj, kk, aL, kl, vV int32
	var vW, vX, km, kn, ey, ko, kp, bp, H, kq, vY, vZ, kr, ks, ez, kt int32
	var v0, eA, eB, ku, v1, kv, eC, kw, kx, bq, v2, v3, v4, v5, eD, ky int32
	var kz, v6, v7, v8, eE, kA, cs, kB, eF, kC, eG, eH, kD, kE, q, eI int32
	var kF, kG, eJ, v9, ct, kH, wa, wb, aM, kI, wc, kJ, wd, we, kK, kL int32
	var f, h, e, kM, kN, kO, wf, kP, wg, kQ, wh, wi, Y, cu, wj, wk int32
	var wl, wm, kR, kS, wn, cv, kT, kU, kV, wo, wp, wq, wr, kW, kX, kY int32
	var ws, wt, wu, wv, kZ, k0, k1, k2, k3, k4, ww, k5, wx, k6, wy, wz int32
	var Z, Q, wA, wB, wC, wD, k7, k8, wE, cw, k9, la, lb, lc, wF, eK int32
	var wG, br, ld, le, wH, wI, wJ, eL, cx, wK, lf, wL, lg, wM, wN, eM int32
	var eN, lh, li, lj, wO, lk, eO, wP, ll, wQ, wR, eP, eQ, lm, ln, lo int32
	var lp, wS, eR, wT, bs, lq, lr, wU, wV, wW, ls, eS, cy, wX, lt, wY int32
	var lu, wZ, w0, aa, eT, lv, lw, lx, w1, ly, w2, lz, w3, w4, eU, lA int32
	var lB, lC, w5, w6, w7, w8, lD, lE, eV, lF, lG, eW, lH, lI, w9, lJ int32
	var eX, lK, lL, eY, lM, lN, lO, lP, lQ, lR, xa, eZ, xb, bt, lS, lT int32
	var xc, xd, xe, lU, e0, cz, xf, lV, xg, lW, xh, xi, e1, au, e2, lX int32
	var lY, lZ, xj, l4, e3, xk, l5, xl, xm, e4, e5, l6, l7, l8, l9, xn int32
	var e6, xo, bu, ma, mb, xp, xq, xr, e7, cA, xs, mc, xt, md, xu, xv int32
	var e8, e9, me, mf, mg, xw, mh, fa, xx, mi, xy, xz, fb, fc, mj, mk int32
	var fd, fe, xA, ff, ml, xB, xC, xD, mm, bv, xE, xF, cB, mn, xG, fg int32
	var xH, bw, mo, mp, xI, xJ, xK, mq, fh, cC, xL, mr, xM, ms, xN, xO int32
	var ab, aN, fi, mt, mu, mv, xP, mw, xQ, mx, xR, xS, fj, my, mz, mA int32
	var fk, mB, mC, mD, xT, fl, xU, bx, mE, mF, xV, xW, xX, mG, fm, cD int32
	var xY, mH, xZ, mI, x0, x1, ac, fn, mJ, mK, mL, x2, mM, x3, mN, x4 int32
	var x5, fo, mO, mP, x6, x7, x8, aO, mQ, mR, fp, mS, mT, cE, mU, mV int32
	var mW, mX, x9, ya, yb, yc, mY, yd, ye, fq, mZ, m0, fr, m1, m2, fs int32
	var I, m3, m4, cF, yf, yg, by, cG, yh, m5, yi, m6, yj, yk, ft, fu int32
	var m7, m8, m9, yl, na, fv, ym, nb, yn, yo, fw, fx, nc, nd, ne, yp int32
	var p, nf, ng, yq, yr, ys, bz, fy, nh, ni, yt, nj, yu, yv, yw, yx int32
	var yy, nk, yz, nl, yA, bA, nm, nn, yB, no, yC, aP, cH, np, nq, nr int32
	var ns, yD, yE, bB, fz, cI, yF, nt, yG, nu, yH, yI, fA, fB, nv, nw int32
	var nx, yJ, ny, fC, yK, nz, yL, yM, fD, fE, nA, nB, cJ, yN, yO, yP int32
	var yQ, yR, yS, fF, nC, nD, nE, ad, nF, yT, nG, yU, nH, yV, yW, ae int32
	var fG, yX, yY, yZ, y0, nI, nJ, y1, cK, nK, nL, nM, nN, nO, nP, nQ int32
	var nR, nS, nT, o, af, y2, y3, y4, y5, nU, nV, nW, nX, y6, nY, bC int32
	var y7, y8, y9, za, nZ, av, zb, zc, zd, ze, n0, n1, zf, cL, n2, n3 int32
	var n4, n5, zg, n6, zh, n7, zi, zj, ag, n8, zk, zl, zm, zn, n9, oa int32
	var zo, cM, ob, oc, od, oe, of, og, oh, bD, zp, zq, zr, zs, zt, zu int32
	var oi, oj, cN, fH, ok, ol, om, zv, zw, bE, fI, fJ, zx, on, zy, oo int32
	var zz, zA, fK, fL, op, oq, cO, or, zB, os, zC, zD, ot, zE, zF, fM int32
	var ou, ov, fN, aQ, ow, ox, cP, zG, zH, bF, zI, oy, zJ, oz, zK, zL int32
	var fO, fP, oA, oB, cQ, oC, zM, oD, zN, zO, oE, zP, zQ, fQ, oF, oG int32
	var fR, g, oH, oI, cR, zR, zS, bG, fS, zT, oJ, zU, oK, zV, zW, fT int32
	var fU, oL, oM, cS, oN, zX, oO, zY, zZ, oP, z0, z1, fV, oQ, oR, fW int32
	var r, z2, z3, z4, z5, oS, oT, oU, z6, z7, bH, fX, cT, z8, oV, z9 int32
	var oW, Aa, Ab, fY, fZ, oX, oY, cU, oZ, Ac, o0, Ad, Ae, o1, Af, Ag int32
	var f0, o2, o3, f1, aw, Ah, Ai, Aj, Ak, o4, o5, Al, cV, o6, o7, o8 int32
	var cW, o9, Am, An, bI, f2, Ao, pa, Ap, pb, Aq, Ar, f3, f4, pc, pd int32
	var f5, As, At, f6, f7, pe, pf, f8, f9, ga, pg, ph, cX, cY, Au, Av int32
	var Aw, bJ, pi, Ax, pj, Ay, Az, AA, gb, pk, pl, gc, pm, pn, cZ, po int32
	var pp, pq, pr, AB, ps, bK, AC, AD, AE, AF, pt, ax, AG, AH, AI, AJ int32
	var pu, pv, AK, c0, pw, px, py, gd, AL, AM, bL, ge, AN, pz, AO, pA int32
	var AP, AQ, gf, gg, pB, pC, c1, pD, AR, pE, AS, AT, pF, AU, AV, gh int32
	var pG, pH, gi, ay, AW, AX, AY, AZ, pI, pJ, A0, c2, pK, pL, pM, gj int32
	var bM, c3, A1, A2, bN, A3, pN, A4, pO, A5, A6, gk, gl, pP, pQ, gm int32
	var A7, A8, gn, gp, pR, pS, gq, gr, gs, pT, pU, c4, c5, A9, Ba, Bb int32
	var Bc, gt, pV, pW, pX, c6, pY, pZ, c7, Bd, Be, Bf, Bg, c8, Bh, Bi int32
	var Bj, Bk, Bl, Bm, gu, c9, Bn, ao, Bo, p0, Bp, p1, Bq, Br, J, p2 int32
	var p3, p4, Bs, Bt, p5, p6, gv, p7, p8, p9, Bu, ap, Bv, Bw, Bx, By int32
	var qa, qb, Bz, da, qc, qd, qe, qf, BA, BB, BC, BD, gw, qg, bO, bP int32
	var BE, BF, BG, BH, gx, BI, BJ, BK, BL, BM, qh, qi, BN, bQ, qj, BO int32
	var qk, BP, BQ, BR, BS, gy, ql, qm, qn, BT, BU, s, db, qo, BV, BW int32
	var BX, bR, BY, BZ, gz, gA, qp, qq, gB, gC, gD, qr, qs, dc, dd, qt int32
	var B0, B1, B2, B3, gE, qu, qv, qw, qx, gF, gG, qy, qz, aR, de, df int32
	var qA, B4, B5, B6, B7, qB, B8, B9, E, bS, Ca, Cb, Cc, bT, Cd, Ce int32
	var gH, gI, qC, qD, gJ, gK, gL, qE, qF, dg, dh, qG, Cf, Cg, Ch, Ci int32
	var gM, qH, qI, qJ, qK, qL, gN, qM, qN, di, dj, bU, Cj, Ck, bV, Cl int32
	var qO, Cm, qP, Cn, Co, gO, dk, qQ, qR, gP, Cp, Cq, gQ, gR, qS, qT int32
	var gS, gT, gU, qU, qV, dl, dm, Cr, Cs, Ct, Cu, gV, qW, qX, dn, Cv int32
	var gW, bW, Cw, Cx, Cy, qY, Cz, CA, CB, gX, ah, qZ, q0, gY, q1, q2 int32
	var q3, CC, CD, CE, CF, q4, q5, do, CG, CH, CI, CJ, CK, bX, q6, q7 int32
	var q8, q9, CL, gZ, ra, rb, CM, CN, CO, CP, g0, CQ, CR, CS, rc, rd int32
	var aq, CT, aS, CU, CV, CW, re, CX, CY, CZ, g1, ai, rf, rg, g2, rh int32
	var ri, rj, C0, C1, C2, C3, C4, g3, rk, rl, C5, C6, C7, C8, g4, C9 int32
	var Da, Db, rm, Dc, g5, Dd, De, Df, Dg, Dh, Di, dp, Dj, Dk, Dl, Dm int32
	var bY, rn, ro, rp, rq, rr, rs, rt, g6, Dn, g7, Do, Dp, Dq, Dr, Ds int32
	var ru, rv, rw, rx, bZ, b0, b1, K, L, ry, rz, rA, rB, rC, rD, g8 int32
	var b2, rE, rF, rG, rH, rI, rJ, rK, R, S, T, rL, rM, rN, rO, rP int32
	var rQ, g9, rR, rS, rT, rU, rV, ha, rW, rX, hb, rY, hc, dq, dr, rZ int32
	var r0, r1, r2, r3, r4, r5, r6, r7, r8, hd, he, hf, hg, r9, sa, sb int32
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr int32
	var hh, aT, aU, ss, N, aV, aW, st, b3, b4, b5, b6, ds, dt, du, dv int32
	var dw, hi, hj, hk, hl, su, sv, Dt, Du, Dv, Dw, Dx, ar, as, sw, sx int32
	var sy, sz, sA, sB, sC, sD, sE, sF, b7, sG, sH, sI, sJ, sK, hm, aX int32
	var b8, b9, sL, sM, sN, hn, ho, hp, hq, hr, hs, ht, hu, hv, ca, sO int32
	var sP, hw, hx, dx, dy, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, cb int32
	var cc, cd, ce, aj, t, u, v, k, w, l, x, y, n, z, A, B int32
	var C, D, dz, s0, s1, dA, s2, s3, dB, s4, s5, s6, s7, s8, s9, dC int32
	var ta, tb, tc, td, te, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, tf, tg, az, aA, dO int32
	var a9, aB, aC, aD, aE, aF, aG, th, ti, tj, tk, tl, tm, tn, to, tp int32
	var tq, tr, ts, tt, tu, tv, tw, tx, ty int32
	_, _, _, _ = tB, v5, v8, Dx
	F = 0
	tz = m.G0
	b = tz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	hy = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[112])))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[113])))
	if hz < 1 {
		goto ag
	}
	tA = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if tA != 12 {
		goto ag
	}
	hA = m.G1
	hB = hz + -1
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[113]))) = hB
	ba = *(*int32)(unsafe.Add(a, uint32(hA+931188+hB<<2)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
	tB = m.Env.PyObject_Init(m, ba, cf)
	a = m.M
	m.Env.PyObject_GC_Track(m, ba)
	a = m.M
	d = ba
c8:
	hI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hI {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hI + 1
c9:
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hJ + 1
da:
	hK = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[114])))
	dP = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[115])))
	tE = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, tD, dP, tE)
	a = m.M
	if bb == 0 {
		goto db
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hL {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hL + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	bc = bb
dd:
	hO = m.Env.PyObject_IsInstance(m, l1, bc)
	a = m.M
	if hO == -1 {
		goto ah
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto ai
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hR
	if hO == hR {
		goto de
	}
	c = l1
df:
	tL = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[117])))
	tM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if hZ == 0 {
		goto dg
	}
	tN = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, c, hY)
	a = m.M
	G = tN
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	if G != 0 {
		goto di
	}
	O = 0
	t = O
	u = l2
	v = O
	k = O
	w = d
	l = O
	x = 1927
	y = c
	n = O
	z = O
	A = O
	B = O
	C = O
	D = O
a:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dz == 0 {
		goto x
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < s0 {
		goto x
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = s1
	if s1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
x:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dA == 0 {
		goto y
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < s2 {
		goto y
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = s3
	if s3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dB == 0 {
		goto z
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < s4 {
		goto z
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = s5
	if s5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s6 {
		goto A
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s7
	if s7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s8 {
		goto B
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = s9
	if s9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dC == 0 {
		goto C
	}
	ta = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ta {
		goto C
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = tb
	if tb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	tc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < tc {
		goto D
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = td
	if td != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	te = m.G1
	Fn10885(m, te+32212, x, te+2805)
	a = m.M
	aY = t
	aZ = u
	a0 = v
	a1 = 0
	a2 = w
	a3 = y
	a4 = z
	a5 = A
	a6 = B
	a7 = C
	a8 = D
o:
	if a0 == 0 {
		az = aY
		aA = aZ
		dO = a1
		a9 = a2
		aB = a3
		aC = a4
		aD = a5
		aE = a6
		aF = a7
		aG = a8
		goto E
	}
	dD = aY
	dE = aZ
	dF = a0
	dG = a1
	dH = a2
	dI = a3
	dJ = a4
	dK = a5
	dL = a6
	dM = a7
	dN = a8
dj:
	tf = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < tf {
		az = dD
		aA = dE
		dO = dG
		a9 = dH
		aB = dI
		aC = dJ
		aD = dK
		aE = dL
		aF = dM
		aG = dN
		goto E
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = tg
	if tg != 0 {
		az = dD
		aA = dE
		dO = dG
		a9 = dH
		aB = dI
		aC = dJ
		aD = dK
		aE = dL
		aF = dM
		aG = dN
		goto E
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	az = dD
	aA = dE
	dO = dG
	a9 = dH
	aB = dI
	aC = dJ
	aD = dK
	aE = dL
	aF = dM
	aG = dN
E:
	if aG == 0 {
		goto F
	}
	th = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < th {
		goto F
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ti
	if ti != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
F:
	if aF == 0 {
		goto G
	}
	tj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tj {
		goto G
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = tk
	if tk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
G:
	if aE == 0 {
		goto H
	}
	tl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < tl {
		goto H
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = tm
	if tm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	if aD == 0 {
		goto I
	}
	tn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < tn {
		goto I
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = to
	if to != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	if az == 0 {
		goto J
	}
	tp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < tp {
		goto J
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = tq
	if tq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if aC == 0 {
		goto K
	}
	tr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < tr {
		goto K
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ts
	if ts != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	if aB == 0 {
		goto L
	}
	tt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < tt {
		goto L
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = tu
	if tu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	if aA == 0 {
		goto M
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tv {
		goto M
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = tw
	if tw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
M:
	tx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < tx {
		goto aj
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ty
	if ty != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aj:
	m.G0 = b + 96
	return dO
j:
	aj = 0
	t = aj
	u = l2
	v = aj
	k = aj
	w = cc
	l = cd
	x = ce
	y = l1
	n = aj
	z = aj
	A = aj
	B = aj
	C = aj
	D = aj
	goto a
ag:
	tC = *(*int32)(unsafe.Add(a, uint32(cf)+152))
	hC = m.T0[tC].(func(*base.Module, int32, int32) int32)(m, cf, 0)
	a = m.M
	if hC != 0 {
		d = hC
		goto c8
	}
	hD = 0
	hE = 1918
	hF = m.G5
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < hG {
		cc = hF
		cd = hD
		ce = hE
		goto j
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = hG + 1
	cc = hH
	cd = hD
	ce = hE
	goto j
de:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	hS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hS {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hS + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	dR = 0
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[118])))
	hT = m.Env.PyObject_VectorcallMethod(m, tJ, b+40, int32(-2147483646), dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hT
	cg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cg == dR {
		dS = hT
		goto dl
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hU {
		goto ak
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hV
	if hV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ak:
	tK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dS = tK
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if dS != 0 {
		goto dm
	}
	cc = d
	cd = dR
	ce = 1923
	goto j
ah:
	cc = d
	cd = 0
	ce = 1922
	goto j
db:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto al
	}
	tF = m.G18
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, hM, tG)
	a = m.M
	if tH != 0 {
		goto dn
	}
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hN
	cc = d
	cd = hN
	ce = 1922
	goto j
al:
	dQ = Fn10904(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ
	if dQ == 0 {
		goto ah
	}
	bc = dQ
	goto dd
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
dm:
	hW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hW {
		goto am
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hX
	if hX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = dS
	goto df
dg:
	tO = m.Env.PyObject_GetAttr(m, c, hY)
	a = m.M
	G = tO
	goto dh
di:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h0
	h1 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[114])))
	dT = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[119])))
	tQ = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, tP, dT, tQ)
	a = m.M
	if bd == h0 {
		goto do
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h2 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h2 + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	ch = bd
dq:
	tU = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[120])))
	tV = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(tV)+72))
	if h7 == 0 {
		goto dr
	}
	tW = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ch, h6)
	a = m.M
	dV = tW
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	dW = 1928
	if dV == 0 {
		hx = dW
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h8 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < h8 {
		goto an
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = h9
	if h9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
an:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ia
	tY = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[121])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	tZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(tZ)+72))
	if ic == ia {
		goto dt
	}
	t0 = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, dY, ib)
	a = m.M
	dZ = t0
du:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dZ
	if dZ == 0 {
		hx = dW
		goto N
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	id = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < id {
		goto ao
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ie
	if ie != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ao:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	t2 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ig = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[122])))
	if i != ig {
		goto dv
	}
	aH = 1
	ak = i
k:
	ip = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ip {
		goto ap
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iq
	if iq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ir
	if aH == ir {
		goto dw
	}
	P = G
dx:
	iQ = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[114])))
	d9 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[119])))
	uz = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, uy, d9, uz)
	a = m.M
	if bh == 0 {
		goto dy
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iR {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iR + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	cl = bh
dA:
	uD = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[120])))
	uE = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(uE)+72))
	if iW == 0 {
		goto dB
	}
	uF = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, cl, iV)
	a = m.M
	eb = uF
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eb
	al = 1930
	if eb == 0 {
		aX = al
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iX = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < iX {
		goto aq
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = iY
	if iY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aq:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iZ
	uH = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[123])))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+84))
	uI = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(uI)+72))
	if i1 == iZ {
		goto dD
	}
	uJ = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, ed, i0)
	a = m.M
	ee = uJ
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	if ee == 0 {
		aX = al
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i2 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < i2 {
		goto ar
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = i3
	if i3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	uL = m.G9
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uL == aI {
		goto as
	}
	uM = m.G10
	if aI == uM {
		goto as
	}
	uN = m.G5
	if aI != uN {
		goto dF
	}
as:
	uO = m.G9
	cm = aI
	i7 = base.B2i32(aI != uO)
dG:
	i8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i8 {
		goto at
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i9
	if i9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
at:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ja
	if i7 == ja {
		goto dH
	}
	at = P
au:
	kd = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[114])))
	eu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[119])))
	vN = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, vM, eu, vN)
	a = m.M
	if bo == 0 {
		goto dI
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ke {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ke + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	cr = bo
dK:
	vR = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[120])))
	vS = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(vS)+72))
	if ki == 0 {
		goto dL
	}
	vT = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, cr, kh)
	a = m.M
	ew = vT
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew
	an = 1934
	if ew != 0 {
		goto dN
	}
	ar = an
	as = 0
e:
	sw = 0
	sx = sw
	sy = sw
	sz = ar
	sA = as
dO:
	sB = sx
	sC = sy
	sD = sz
	sE = sA
	sF = 0
dP:
	b7 = 0
	t = b7
	u = l2
	v = at
	k = sB
	w = d
	l = sC
	x = sD
	y = c
	n = sE
	z = sF
	A = b7
	B = b7
	C = b7
	D = b7
	goto a
av:
	cb = 0
	t = cb
	u = l2
	v = G
	k = sV
	w = d
	l = sW
	x = sX
	y = c
	n = sY
	z = sZ
	A = cb
	B = cb
	C = cb
	D = cb
	goto a
aw:
	sV = sR
	sW = sS
	sX = sT
	sY = sU
	sZ = 0
	goto av
p:
	sQ = 0
	sR = sQ
	sS = dx
	sT = dy
	sU = sQ
	goto aw
do:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto ax
	}
	tR = m.G18
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = m.Env.PyErr_GivenExceptionMatches(m, h3, tS)
	a = m.M
	if tT != 0 {
		goto dQ
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h4
	h5 = h4
dR:
	dx = h5
	dy = 1928
	goto p
ax:
	dU = Fn10904(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	if dU != 0 {
		ch = dU
		goto dq
	}
	h5 = 0
	goto dR
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
dr:
	tX = m.Env.PyObject_GetAttr(m, ch, h6)
	a = m.M
	dV = tX
	goto ds
N:
	dx = 0
	dy = hx
	goto p
dt:
	t1 = m.Env.PyObject_GetAttr(m, dY, ib)
	a = m.M
	dZ = t1
	goto du
ay:
	hw = 0
	sV = hw
	sW = hw
	sX = sO
	sY = hw
	sZ = sP
	goto av
dv:
	ih = m.G5
	if i == ih {
		aH = ci
		ak = ih
		goto k
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t4 = m.G14
	if t3 != t4 {
		goto dS
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t5 != 1 {
		aH = ci
		ak = i
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d1 = be & 32
	ii = int32(uint32(be)>>2) & 7
	if ii == 1 {
		goto dT
	}
	if ii != 2 {
		goto dU
	}
	if d1 == 0 {
		goto dV
	}
	if be&64 != 0 {
		goto dW
	}
	ij = 28
dX:
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(i+ij))))
	bf = t6
q:
	if bf != 47 {
		aH = ci
		ak = i
		goto k
	}
	aH = 1
	ak = i
	goto k
dS:
	in = 0
	ue = m.Env.PyObject_RichCompare(m, i, ig, int32(3))
	a = m.M
	io = Fn11058(m, ue)
	a = m.M
	if io < in {
		sO = dW
		sP = in
		goto ay
	}
	uf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aH = base.B2i32(io == 0)
	ak = uf
	goto k
dU:
	if d1 == 0 {
		goto dY
	}
	if be&64 != 0 {
		goto dZ
	}
	il = 28
d0:
	im = i + il
d1:
	ud = *(*int32)(unsafe.Add(a, uint32(im)))
	bf = ud
	goto q
dV:
	ua = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(ua))))
	bf = ub
	goto q
dT:
	if d1 == 0 {
		goto d2
	}
	if be&64 != 0 {
		goto d3
	}
	ik = 28
d4:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ik))))
	bf = t7
	goto q
dW:
	ij = 20
	goto dX
d2:
	t8 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(t8))))
	bf = t9
	goto q
d3:
	ik = 20
	goto d4
dY:
	uc = *(*int32)(unsafe.Add(a, uint32(i)+28))
	im = uc
	goto d1
dZ:
	il = 20
	goto d0
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	is = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < is {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = is + 1
d5:
	it = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[114])))
	d2 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[119])))
	uh = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, ug, d2, uh)
	a = m.M
	if bg == 0 {
		goto d6
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iu {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iu + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	cj = bg
d8:
	ul = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[120])))
	um = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if iy == 0 {
		goto d9
	}
	un = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, cj, ix)
	a = m.M
	U = un
ea:
	d4 = 1929
	if U == 0 {
		hx = d4
		goto N
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iz = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iz {
		goto az
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = iA
	if iA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
az:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iB
	up = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[121])))
	uq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if iD == iB {
		goto eb
	}
	ur = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, U, iC)
	a = m.M
	d6 = ur
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6
	if d6 != 0 {
		goto ed
	}
	iE = 0
	sR = U
	sS = iE
	sT = d4
	sU = iE
	goto aw
d6:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto aA
	}
	ui = m.G18
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	uk = m.Env.PyErr_GivenExceptionMatches(m, iv, uj)
	a = m.M
	if uk != 0 {
		goto ee
	}
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	dx = iw
	dy = 1929
	goto p
aA:
	d3 = Fn10904(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	if d3 != 0 {
		cj = d3
		goto d8
	}
	dx = 0
	dy = 1929
	goto p
ee:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
d9:
	uo = m.Env.PyObject_GetAttr(m, cj, ix)
	a = m.M
	U = uo
	goto ea
eb:
	us = m.Env.PyObject_GetAttr(m, U, iC)
	a = m.M
	d6 = us
	goto ec
ed:
	iF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iF {
		goto aB
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iG
	if iG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uu
	iH = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[124])))
	iI = 0
	ux = m.Env.PyObject_VectorcallMethod(m, uw, b+40, int32(-2147483645), iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ux
	ck = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ck == iI {
		goto O
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iJ {
		goto O
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iK
	if iK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iL = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < iL {
		goto aC
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = iM
	if iM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
aC:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d8
	iN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if iN == d8 {
		sO = d4
		sP = d8
		goto ay
	}
	iO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iO {
		goto aD
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iP
	if iP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	P = iN
	goto dx
P:
	ca = 0
	t = ca
	u = l2
	v = P
	k = hr
	w = d
	l = hs
	x = ht
	y = c
	n = hu
	z = hv
	A = ca
	B = ca
	C = ca
	D = ca
	goto a
Q:
	hr = hn
	hs = ho
	ht = hp
	hu = hq
	hv = 0
	goto P
aE:
	hn = 0
	ho = sL
	hp = sM
	hq = sN
	goto Q
l:
	sL = b8
	sM = b9
	sN = 0
	goto aE
dy:
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto aF
	}
	uA = m.G18
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, iS, uB)
	a = m.M
	if uC != 0 {
		goto ef
	}
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iT
	iU = iT
eg:
	b8 = iU
	b9 = 1930
	goto l
aF:
	ea = Fn10904(m, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ea
	if ea != 0 {
		cl = ea
		goto dA
	}
	iU = 0
	goto eg
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
dB:
	uG = m.Env.PyObject_GetAttr(m, cl, iV)
	a = m.M
	eb = uG
	goto dC
f:
	b8 = 0
	b9 = aX
	goto l
dD:
	uK = m.Env.PyObject_GetAttr(m, ed, i0)
	a = m.M
	ee = uK
	goto dE
dF:
	i4 = 0
	i5 = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if !(i4 <= i5) {
		i6 = 0
		hn = i4
		ho = i6
		hp = al
		hq = i6
		goto Q
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cm = uP
	i7 = base.B2i32(i5 == 0)
	goto dG
aG:
	hm = 0
	hr = hm
	hs = hm
	ht = sJ
	hu = hm
	hv = sK
	goto P
aH:
	sI = 0
	hr = sH
	hs = sI
	ht = bm
	hu = sI
	hv = jM
	goto P
aI:
	sG = 0
	sL = sG
	sM = bm
	sN = sG
	goto aE
dH:
	jb = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[114])))
	eg = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[119])))
	uR = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, uQ, eg, uR)
	a = m.M
	if bi == 0 {
		goto eh
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jc {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = jc + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	cn = bi
ej:
	uV = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[120])))
	uW = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if jg == 0 {
		goto ek
	}
	uX = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, cn, jf)
	a = m.M
	ei = uX
el:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	if ei == 0 {
		aX = al
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jh = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jh {
		goto aJ
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ji
	if ji != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
aJ:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jj
	uZ = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[123])))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+84))
	u0 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if jl == jj {
		goto em
	}
	u1 = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, ek, jk)
	a = m.M
	el = u1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = el
	if el == 0 {
		aX = al
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jm = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jm {
		goto aK
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jn
	if jn != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aK:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	u3 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jo = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[122])))
	if j != jo {
		goto eo
	}
	aJ = 1
	am = j
m:
	jx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jx {
		goto aL
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jy
	if jy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jz
	if aJ == jz {
		goto ep
	}
	at = P
	goto au
eh:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd == 0 {
		goto aM
	}
	uS = m.G18
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_GivenExceptionMatches(m, jd, uT)
	a = m.M
	if uU != 0 {
		goto eq
	}
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = je
	b8 = je
	b9 = al
	goto l
aM:
	eh = Fn10904(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eh
	if eh == 0 {
		aX = al
		goto f
	}
	cn = eh
	goto ej
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
ek:
	uY = m.Env.PyObject_GetAttr(m, cn, jf)
	a = m.M
	ei = uY
	goto el
em:
	u2 = m.Env.PyObject_GetAttr(m, ek, jk)
	a = m.M
	el = u2
	goto en
eo:
	jp = m.G5
	if j == jp {
		aJ = co
		am = jp
		goto m
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u5 = m.G14
	if u4 != u5 {
		goto er
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u6 != 1 {
		aJ = co
		am = j
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	en = bj & 32
	jq = int32(uint32(bj)>>2) & 7
	if jq == 1 {
		goto es
	}
	if jq != 2 {
		goto et
	}
	if en == 0 {
		goto eu
	}
	if bj&64 != 0 {
		goto ev
	}
	jr = 28
ew:
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(j+jr))))
	bk = u7
r:
	if bk != 47 {
		aJ = co
		am = j
		goto m
	}
	aJ = 1
	am = j
	goto m
er:
	jv = 0
	vf = m.Env.PyObject_RichCompare(m, j, jo, int32(3))
	a = m.M
	jw = Fn11058(m, vf)
	a = m.M
	if jw < jv {
		sJ = al
		sK = jv
		goto aG
	}
	vg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aJ = base.B2i32(jw == 0)
	am = vg
	goto m
et:
	if en == 0 {
		goto ex
	}
	if bj&64 != 0 {
		goto ey
	}
	jt = 28
ez:
	ju = j + jt
eA:
	ve = *(*int32)(unsafe.Add(a, uint32(ju)))
	bk = ve
	goto r
eu:
	vb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(vb))))
	bk = vc
	goto r
es:
	if en == 0 {
		goto eB
	}
	if bj&64 != 0 {
		goto eC
	}
	js = 28
eD:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+js))))
	bk = u8
	goto r
ev:
	jr = 20
	goto ew
eB:
	u9 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(u9))))
	bk = va
	goto r
eC:
	js = 20
	goto eD
ex:
	vd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ju = vd
	goto eA
ey:
	jt = 20
	goto ez
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	jA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jA {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jA + 1
eE:
	jB = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[114])))
	eo = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[119])))
	vi = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, vh, eo, vi)
	a = m.M
	if bl == 0 {
		goto eF
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jC {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jC + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	cp = bl
eH:
	vm = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[120])))
	vn = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(vn)+72))
	if jG == 0 {
		goto eI
	}
	vo = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, cp, jF)
	a = m.M
	V = vo
eJ:
	bm = 1931
	if V == 0 {
		aX = bm
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jH {
		goto aN
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = jI
	if jI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aN:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jJ
	vq = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[123])))
	vr = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(vr)+72))
	if jL == jJ {
		goto eK
	}
	vs = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, V, jK)
	a = m.M
	er = vs
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = er
	jM = 0
	if er == jM {
		sH = V
		goto aH
	}
	jN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jN {
		goto aO
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jO
	if jO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	jP = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[114])))
	es = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[119])))
	vv = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, vu, es, vv)
	a = m.M
	if bn == 0 {
		goto eM
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jQ {
		W = bn
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = jQ + 1
	W = bn
aP:
	vz = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[120])))
	vA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(vA)+72))
	if jU == 0 {
		goto eN
	}
	vB = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, W, jT)
	a = m.M
	X = vB
eO:
	if X == 0 {
		sH = W
		goto aH
	}
	jV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jV {
		goto aQ
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jW
	if jW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	vD = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[121])))
	vE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if jY == 0 {
		goto eP
	}
	vF = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, X, jX)
	a = m.M
	aK = vF
eQ:
	if aK != 0 {
		goto eR
	}
	jZ = 0
	hn = jZ
	ho = jZ
	hp = bm
	hq = X
	goto Q
eF:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto aR
	}
	vj = m.G18
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_GivenExceptionMatches(m, jD, vk)
	a = m.M
	if vl != 0 {
		goto eS
	}
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jE
	b8 = jE
	b9 = 1931
	goto l
aR:
	ep = Fn10904(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ep
	if ep != 0 {
		cp = ep
		goto eH
	}
	b8 = 0
	b9 = 1931
	goto l
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
eI:
	vp = m.Env.PyObject_GetAttr(m, cp, jF)
	a = m.M
	V = vp
	goto eJ
eK:
	vt = m.Env.PyObject_GetAttr(m, V, jK)
	a = m.M
	er = vt
	goto eL
eM:
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR == 0 {
		goto eT
	}
	vw = m.G18
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_GivenExceptionMatches(m, jR, vx)
	a = m.M
	if vy == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	jS = Fn10904(m, es)
	a = m.M
	if jS == 0 {
		goto aI
	}
	W = jS
	goto aP
eN:
	vC = m.Env.PyObject_GetAttr(m, W, jT)
	a = m.M
	X = vC
	goto eO
eP:
	vG = m.Env.PyObject_GetAttr(m, X, jX)
	a = m.M
	aK = vG
	goto eQ
eR:
	j0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j0 {
		goto aS
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j1
	if j1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	vH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	vI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vI
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[124])))
	j2 = 0
	vL = m.Env.PyObject_VectorcallMethod(m, vK, b+40, int32(-2147483645), j2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = vL
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cq == j2 {
		goto R
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j3 {
		goto R
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j4
	if j4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j5 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j5 {
		goto aT
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j6
	if j6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aT:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j8 {
		goto aU
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j9
	if j9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ka == 0 {
		sJ = bm
		sK = j7
		goto aG
	}
	kb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kb {
		goto aV
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kc
	if kc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	at = ka
	goto au
dI:
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf == 0 {
		goto aW
	}
	vO = m.G18
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, kf, vP)
	a = m.M
	if vQ != 0 {
		goto eU
	}
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kg
	ar = 1934
	as = kg
	goto e
aW:
	ev = Fn10904(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ev
	if ev != 0 {
		cr = ev
		goto dK
	}
	ar = 1934
	as = 0
	goto e
eU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
dL:
	vU = m.Env.PyObject_GetAttr(m, cr, kh)
	a = m.M
	ew = vU
	goto dM
dN:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kj = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kj {
		goto aX
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kk
	if kk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kl {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kl + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	vX = m.Env.PyObject_VectorcallMethod(m, vW, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = vX
	km = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < km {
		goto aY
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kn
	if kn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ko = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ko {
		goto aZ
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kp
	if kp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aZ:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == bp {
		ar = an
		as = bp
		goto e
	}
	kq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	vY = m.G32
	if kq == vY {
		goto eW
	}
	vZ = m.G31
	if kq != vZ {
		goto eX
	}
	kr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if kr != 3 {
		bq = kr
		goto a0
	}
	ks = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kt {
		eA = ks
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kt + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eA = v0
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ez
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ku {
		kv = eA
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = ku + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	kv = v1
eZ:
	eC = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kw {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kw + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eC
	eG = eB
a1:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kD = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kD {
		goto a2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = kE
	if kE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f = eG
S:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kM {
		goto a3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kN
	if kN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a3:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kO
	wf = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[126])))
	wg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(wg)+72))
	if kQ == kO {
		goto e1
	}
	wh = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, l0, kP)
	a = m.M
	Y = wh
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	cu = 1935
	if Y == 0 {
		N = cu
		goto b
	}
	wj = m.G9
	if Y == wj {
		goto a4
	}
	wk = m.G10
	if Y == wk {
		goto a4
	}
	wl = m.G5
	if Y != wl {
		goto e3
	}
a4:
	wm = m.G9
	cv = Y
	kT = base.B2i32(Y != wm)
e4:
	kU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kU {
		goto a5
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kV
	if kV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if kT != 0 {
		goto a6
	}
	wo = m.G9
	if h == wo {
		goto a7
	}
	wp = m.G10
	if h == wp {
		goto a7
	}
	wq = m.G5
	if h != wq {
		goto e5
	}
a7:
	wr = m.G9
	kY = base.B2i32(h == wr)
e6:
	if kY != 0 {
		goto e7
	}
	ws = m.G9
	if f == ws {
		goto a8
	}
	wt = m.G10
	if f == wt {
		goto a8
	}
	wu = m.G5
	if f != wu {
		goto e8
	}
a8:
	wv = m.G9
	k1 = base.B2i32(f == wv)
e9:
	if k1 == 0 {
		goto a6
	}
e7:
	k2 = m.G5
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < k3 {
		sr = k2
		goto fa
	}
	k4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k4))) = k3 + 1
	sr = k4
fa:
	hh = 0
	aY = hh
	aZ = l2
	a0 = e
	a1 = sr
	a2 = d
	a3 = c
	a4 = 0
	a5 = hh
	a6 = hh
	a7 = f
	a8 = h
	goto o
T:
	su = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < su {
		goto a9
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = sv
	if sv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	Dt = Fn11046(m)
	a = m.M
	if Dt != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hk
	Du = m.G1
	Dv = m.G26
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	Dx = m.Env.PyErr_Format(m, Dw, Du+42843, b+32)
	a = m.M
fb:
	sx = hj
	sy = 0
	sz = an
	sA = 0
	goto dO
eX:
	q = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if q == 0 {
		ar = an
		as = bp
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kF = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < kF {
		goto ba
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = kG
	if kG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ba:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eJ
	v9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(v9)+112))
	kH = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH
	wa = m.G1
	if kH != 0 {
		goto fc
	}
	hj = eJ
	hk = wa + 20997
	hl = 0
	goto T
fd:
	eE = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eE
	kA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kA {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kA + 1
fe:
	cs = *(*int32)(unsafe.Add(a, uint32(H)+20))
	kB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kB {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = kB + 1
ff:
	eF = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eF
	kC = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kC {
		eG = cs
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = kC + 1
	eG = cs
	goto a1
a0:
	if bq < 4 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	v2 = m.G1
	v3 = m.G26
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+99663, b)
	a = m.M
	ar = an
	as = bp
	goto e
eW:
	kx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if kx == 3 {
		goto fd
	}
	bq = kx
	goto a0
fg:
	eD = 0
	if bq < eD {
		ar = an
		as = eD
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	ky = m.G1
	if bq == 1 {
		goto fh
	}
	kz = 20997
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ky + kz
	v6 = m.G26
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, ky+42843, b+16)
	a = m.M
	ar = an
	as = eD
	goto e
fh:
	kz = 100125
	goto fi
fc:
	wb = m.G1
	aM = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aM == 0 {
		hj = eJ
		hk = wb + 100125
		hl = 1
		goto T
	}
	kI = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kI
	wc = m.G1
	if kI == 0 {
		hj = aM
		hk = wc + 20997
		hl = 2
		goto T
	}
	kJ = 0
	wd = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	we = Fn11045(m, wd, 3)
	a = m.M
	if !(kJ <= we) {
		sB = aM
		sC = 0
		sD = an
		sE = q
		sF = kJ
		goto dP
	}
	kK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kK {
		f = aM
		goto S
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kL
	if kL != 0 {
		f = aM
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = aM
	goto S
e1:
	wi = m.Env.PyObject_GetAttr(m, l0, kP)
	a = m.M
	Y = wi
	goto e2
s:
	hi = 0
	t = hi
	u = l2
	v = e
	k = ds
	w = d
	l = dt
	x = du
	y = c
	n = dv
	z = dw
	A = hi
	B = hi
	C = f
	D = h
	goto a
n:
	ds = b3
	dt = b4
	du = b5
	dv = b6
	dw = 0
	goto s
g:
	st = 0
	b3 = st
	b4 = st
	b5 = aV
	b6 = aW
	goto n
b:
	aV = N
	aW = 0
	goto g
h:
	ss = 0
	b3 = aT
	b4 = ss
	b5 = aU
	b6 = ss
	goto n
e3:
	kR = 0
	kS = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if kS < kR {
		aT = kR
		aU = cu
		goto h
	}
	wn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cv = wn
	kT = base.B2i32(kS == 0)
	goto e4
a6:
	ww = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[126])))
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(wx)+72))
	if k6 == 0 {
		goto fj
	}
	wy = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, l0, k5)
	a = m.M
	Z = wy
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	Q = 1937
	if Z == 0 {
		N = Q
		goto b
	}
	wA = m.G9
	if Z == wA {
		goto bb
	}
	wB = m.G10
	if Z == wB {
		goto bb
	}
	wC = m.G5
	if Z != wC {
		goto fl
	}
bb:
	wD = m.G9
	cw = Z
	k9 = base.B2i32(Z != wD)
fm:
	la = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < la {
		goto bc
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lb
	if lb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if k9 != 0 {
		goto bd
	}
	lc = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[114])))
	eK = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[119])))
	wG = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, wF, eK, wG)
	a = m.M
	if br == 0 {
		goto fn
	}
	ld = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ld {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ld + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	cx = br
fp:
	wK = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[120])))
	wL = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(wL)+72))
	if lg == 0 {
		goto fq
	}
	wM = m.T0[lg].(func(*base.Module, int32, int32) int32)(m, cx, lf)
	a = m.M
	eM = wM
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eM
	if eM == 0 {
		N = Q
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lh = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < lh {
		goto be
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = li
	if li != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
be:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lj
	wO = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[127])))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(wP)+72))
	if ll == lj {
		goto fs
	}
	wQ = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, eO, lk)
	a = m.M
	eP = wQ
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eP
	if eP == 0 {
		N = Q
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lm = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < lm {
		goto bf
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ln
	if ln != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	lo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lo {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lo + 1
fu:
	lp = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[114])))
	eR = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[119])))
	wT = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, wS, eR, wT)
	a = m.M
	if bs == 0 {
		goto fv
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lq {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lq + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	cy = bs
fx:
	wX = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[120])))
	wY = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if lu == 0 {
		goto fy
	}
	wZ = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, cy, lt)
	a = m.M
	aa = wZ
fz:
	if aa == 0 {
		goto bg
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lv = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lv {
		goto bh
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = lw
	if lw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bh:
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lx
	w1 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[121])))
	w2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(w2)+72))
	if lz == lx {
		goto fA
	}
	w3 = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, aa, ly)
	a = m.M
	eU = w3
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	if eU != 0 {
		goto fC
	}
	lA = 0
	ds = e
	dt = lA
	du = Q
	dv = aa
	dw = lA
	goto s
e5:
	kW = 0
	kX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if kX < kW {
		aT = kW
		aU = cu
		goto h
	}
	kY = kX
	goto e6
e8:
	kZ = 0
	k0 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if k0 < kZ {
		aT = kZ
		aU = cu
		goto h
	}
	k1 = k0
	goto e9
fj:
	wz = m.Env.PyObject_GetAttr(m, l0, k5)
	a = m.M
	Z = wz
	goto fk
fl:
	k7 = 0
	k8 = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if k8 < k7 {
		aT = k7
		aU = Q
		goto h
	}
	wE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cw = wE
	k9 = base.B2i32(k8 == 0)
	goto fm
bi:
	sq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sq
	aV = sp
	aW = sq
	goto g
bj:
	b3 = e
	b4 = 0
	b5 = Q
	b6 = so
	goto n
bg:
	so = 0
	goto bj
bk:
	sn = 0
	dD = sn
	dE = l2
	dF = sj
	dG = sk
	dH = d
	dI = c
	dJ = sn
	dK = sl
	dL = sm
	dM = f
	dN = h
	goto dj
bl:
	sj = sg
	sk = sh
	sl = 0
	sm = si
	goto bk
bm:
	sf = m.G5
	*(*int32)(unsafe.Add(a, uint32(sf))) = sd + 1
	sg = sc
	sh = sf
	si = se
	goto bl
bd:
	lR = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[114])))
	eZ = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[119])))
	xb = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, xa, eZ, xb)
	a = m.M
	if bt == 0 {
		goto fD
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lS {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = lS + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	cz = bt
fF:
	xf = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[120])))
	xg = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(xg)+72))
	if lW == 0 {
		goto fG
	}
	xh = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, cz, lV)
	a = m.M
	e1 = xh
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e1
	au = 1939
	if e1 == 0 {
		N = au
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lX = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lX {
		goto bn
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lY
	if lY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bn:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lZ
	xj = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[128])))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	xk = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(xk)+72))
	if l5 == lZ {
		goto fI
	}
	xl = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, e3, l4)
	a = m.M
	e4 = xl
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e4
	if e4 == 0 {
		N = au
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < l6 {
		goto bo
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = l7
	if l7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bo:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l8
	l9 = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[114])))
	e6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[119])))
	xo = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, xn, e6, xo)
	a = m.M
	if bu == l8 {
		goto fK
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ma {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ma + 1
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	cA = bu
fM:
	xs = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[120])))
	xt = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	md = *(*int32)(unsafe.Add(a, uint32(xt)+72))
	if md == 0 {
		goto fN
	}
	xu = m.T0[md].(func(*base.Module, int32, int32) int32)(m, cA, mc)
	a = m.M
	e8 = xu
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e8
	if e8 == 0 {
		N = au
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	me = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < me {
		goto bp
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = mf
	if mf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
bp:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mg
	xw = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[127])))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xx = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(xx)+72))
	if mi == mg {
		goto fP
	}
	xy = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, fa, mh)
	a = m.M
	fb = xy
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fb
	if fb == 0 {
		N = au
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mj = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mj {
		goto bq
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = mk
	if mk != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bq:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd
	fe = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fe
	if fe == fd {
		he = au
		hf = fd
		goto U
	}
	xA = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[129])))
	ml = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ml {
		mm = ff
		bv = fe
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = ml + 1
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[129])))
	xD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mm = xC
	bv = xD
fR:
	xE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = xE
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = mm
	xF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = xF
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	mn = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[114])))
	fg = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[119])))
	xH = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, xG, fg, xH)
	a = m.M
	if bw == cB {
		goto fS
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mo {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = mo + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	cC = bw
fU:
	xL = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[120])))
	xM = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(xM)+72))
	if ms == 0 {
		goto fV
	}
	xN = m.T0[ms].(func(*base.Module, int32, int32) int32)(m, cC, mr)
	a = m.M
	ab = xN
fW:
	aN = 1940
	if ab == 0 {
		N = aN
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mt = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mt {
		goto br
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = mu
	if mu != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
br:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mv
	xP = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[121])))
	xQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(xQ)+72))
	if mx == mv {
		goto fX
	}
	xR = m.T0[mx].(func(*base.Module, int32, int32) int32)(m, ab, mw)
	a = m.M
	fj = xR
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fj
	if fj != 0 {
		goto fZ
	}
	my = 0
	b3 = ab
	b4 = my
	b5 = aN
	b6 = my
	goto n
fn:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le == 0 {
		goto f0
	}
	wH = m.G18
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	wJ = m.Env.PyErr_GivenExceptionMatches(m, le, wI)
	a = m.M
	if wJ == 0 {
		sp = Q
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f0:
	eL = Fn10904(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eL
	if eL == 0 {
		N = Q
		goto b
	}
	cx = eL
	goto fp
fq:
	wN = m.Env.PyObject_GetAttr(m, cx, lf)
	a = m.M
	eM = wN
	goto fr
fs:
	wR = m.Env.PyObject_GetAttr(m, eO, lk)
	a = m.M
	eP = wR
	goto ft
fv:
	lr = m.Env.PyErr_Occurred(m)
	a = m.M
	if lr == 0 {
		goto bs
	}
	wU = m.G18
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = m.Env.PyErr_GivenExceptionMatches(m, lr, wV)
	a = m.M
	if wW != 0 {
		goto f1
	}
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ls
	so = ls
	goto bj
bs:
	eS = Fn10904(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS
	if eS == 0 {
		goto bg
	}
	cy = eS
	goto fx
f1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
fy:
	w0 = m.Env.PyObject_GetAttr(m, cy, lt)
	a = m.M
	aa = w0
	goto fz
fA:
	w4 = m.Env.PyObject_GetAttr(m, aa, ly)
	a = m.M
	eU = w4
	goto fB
fC:
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		goto bt
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bt:
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w5
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	w8 = m.Env.PyObject_VectorcallMethod(m, w7, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w8
	lD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lD {
		goto bu
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lE
	if lE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bu:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lF = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < lF {
		goto bv
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = lG
	if lG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bv:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	lH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if lH == eW {
		aT = eW
		aU = Q
		goto h
	}
	lI = 0
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lJ = m.Env.PySequence_Contains(m, lH, w9)
	a = m.M
	if lJ < lI {
		aT = lI
		aU = Q
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lK = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < lK {
		goto bw
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lL
	if lL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lM = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lM {
		goto bx
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = lN
	if lN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if lJ != 1 {
		goto bd
	}
	lO = 0
	lP = m.G5
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741824 <= lQ {
		sg = e
		sh = lP
		si = lO
		goto bl
	}
	sc = e
	sd = lQ
	se = lO
	goto bm
fD:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT == 0 {
		goto by
	}
	xc = m.G18
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	xe = m.Env.PyErr_GivenExceptionMatches(m, lT, xd)
	a = m.M
	if xe != 0 {
		goto f2
	}
	lU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lU
	aV = 1939
	aW = lU
	goto g
by:
	e0 = Fn10904(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	if e0 != 0 {
		cz = e0
		goto fF
	}
	aV = 1939
	aW = 0
	goto g
f2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
fG:
	xi = m.Env.PyObject_GetAttr(m, cz, lV)
	a = m.M
	e1 = xi
	goto fH
fI:
	xm = m.Env.PyObject_GetAttr(m, e3, l4)
	a = m.M
	e4 = xm
	goto fJ
fK:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb == 0 {
		goto f3
	}
	xp = m.G18
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	xr = m.Env.PyErr_GivenExceptionMatches(m, mb, xq)
	a = m.M
	if xr == 0 {
		sp = au
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f3:
	e7 = Fn10904(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e7
	if e7 == 0 {
		N = au
		goto b
	}
	cA = e7
	goto fM
fN:
	xv = m.Env.PyObject_GetAttr(m, cA, mc)
	a = m.M
	e8 = xv
	goto fO
fP:
	xz = m.Env.PyObject_GetAttr(m, fa, mh)
	a = m.M
	fb = xz
	goto fQ
bz:
	b3 = sa
	b4 = sb
	b5 = aN
	b6 = e
	goto n
bA:
	sa = r9
	sb = 0
	goto bz
bB:
	r9 = 0
	goto bA
U:
	hg = 0
	ds = hg
	dt = hg
	du = he
	dv = hg
	dw = hf
	goto s
fS:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp == 0 {
		goto bC
	}
	xI = m.G18
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_GivenExceptionMatches(m, mp, xJ)
	a = m.M
	if xK != 0 {
		goto f4
	}
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mq
	aV = 1940
	aW = mq
	goto g
bC:
	fh = Fn10904(m, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fh
	if fh != 0 {
		cC = fh
		goto fU
	}
	aV = 1940
	aW = 0
	goto g
f4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
fV:
	xO = m.Env.PyObject_GetAttr(m, cC, mr)
	a = m.M
	ab = xO
	goto fW
fX:
	xS = m.Env.PyObject_GetAttr(m, ab, mw)
	a = m.M
	fj = xS
	goto fY
fZ:
	mz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mz {
		goto bD
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mA
	if mA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bD:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fk
	mB = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mB {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = mB + 1
f5:
	mC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mC {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mC + 1
f6:
	mD = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[114])))
	fl = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[119])))
	xU = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, xT, fl, xU)
	a = m.M
	if bx == 0 {
		goto f7
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mE {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = mE + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	cD = bx
f9:
	xY = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[120])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if mI == 0 {
		goto ga
	}
	x0 = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, cD, mH)
	a = m.M
	ac = x0
gb:
	if ac == 0 {
		goto bB
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mJ {
		goto bE
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mK
	if mK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bE:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mL
	x2 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[121])))
	x3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if mN == mL {
		goto gc
	}
	x4 = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, ac, mM)
	a = m.M
	fo = x4
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fo
	if fo != 0 {
		goto ge
	}
	sa = 0
	sb = ac
	goto bz
f7:
	mF = m.Env.PyErr_Occurred(m)
	a = m.M
	if mF == 0 {
		goto bF
	}
	xV = m.G18
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_GivenExceptionMatches(m, mF, xW)
	a = m.M
	if xX != 0 {
		goto gf
	}
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mG
	r9 = mG
	goto bA
bF:
	fm = Fn10904(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fm
	if fm == 0 {
		goto bB
	}
	cD = fm
	goto f9
gf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
ga:
	x1 = m.Env.PyObject_GetAttr(m, cD, mH)
	a = m.M
	ac = x1
	goto gb
gc:
	x5 = m.Env.PyObject_GetAttr(m, ac, mM)
	a = m.M
	fo = x5
	goto gd
ge:
	mO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mO {
		goto bG
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mP
	if mP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bG:
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x6
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	aO = m.Env.PyObject_VectorcallMethod(m, x8, b+40, int32(-2147483646), int32(0))
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mQ {
		goto bH
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mR
	if mR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bH:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mS {
		goto bI
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mT
	if mT != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bI:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	if aO == cE {
		he = aN
		hf = cE
		goto U
	}
	mU = Fn11241(m, d, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mU
	if mU == 0 {
		mV = 0
		ds = aO
		dt = mV
		du = aN
		dv = mV
		dw = cE
		goto s
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mW {
		goto bJ
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mX
	if mX != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bJ:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x9
	ya = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ya
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[131])))
	mY = 0
	yd = m.Env.PyObject_VectorcallMethod(m, yc, b+40, int32(-2147483646), mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yd
	ye = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10863(m, ye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mY
	fq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mZ = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mZ {
		goto bK
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = m0
	if m0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < m1 {
		goto bL
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = m2
	if m2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
bL:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == fs {
		he = aN
		hf = fs
		goto U
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m3 {
		goto bM
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = m4
	if m4 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bM:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[119])))
	by = Fn10883(m, yg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	cG = 1942
	if by == cF {
		dq = cF
		dr = cG
		goto t
	}
	yh = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[120])))
	yi = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(yi)+72))
	if m6 == 0 {
		goto gg
	}
	yj = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, by, m5)
	a = m.M
	ft = yj
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	if ft == 0 {
		dq = cF
		dr = cG
		goto t
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m7 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < m7 {
		goto bN
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = m8
	if m8 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bN:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m9
	yl = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[121])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ym = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(ym)+72))
	if nb == m9 {
		goto gi
	}
	yn = m.T0[nb].(func(*base.Module, int32, int32) int32)(m, fv, na)
	a = m.M
	fw = yn
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fw
	if fw == 0 {
		rY = cG
		goto bO
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nc = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nc {
		goto bP
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = nd
	if nd != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bP:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ne
	yp = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nf = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[132])))
	if p != nf {
		goto gk
	}
	aP = p
	cH = 1
V:
	np = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < np {
		goto bQ
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nq
	if nq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bQ:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nr
	if cH != 0 {
		goto gl
	}
	o = I
	af = nr
gm:
	y2 = m.G9
	if o == y2 {
		goto bR
	}
	y3 = m.G10
	if o == y3 {
		goto bR
	}
	y4 = m.G5
	if o != y4 {
		goto gn
	}
bR:
	y5 = m.G9
	nW = base.B2i32(o == y5)
gp:
	if nW != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	nX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nX {
		nY = c
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nX + 1
	y6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nY = y6
gq:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nY
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[133])))
	y9 = m.Env.PyObject_VectorcallMethod(m, y8, b+40, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, za)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	nZ = 1949
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == bC {
		R = l2
		S = bC
		T = nZ
		goto d
	}
	zb = m.G9
	if av == zb {
		goto bT
	}
	zc = m.G10
	if av == zc {
		goto bT
	}
	zd = m.G5
	if av != zd {
		goto gr
	}
bT:
	ze = m.G9
	cL = av
	n2 = base.B2i32(av != ze)
gs:
	n3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n3 {
		goto bU
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n4
	if n4 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bU:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n5
	if n2 == n5 {
		goto bS
	}
	zg = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[126])))
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if n7 == 0 {
		goto gt
	}
	zi = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, l0, n6)
	a = m.M
	ag = zi
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	n8 = 1950
	if ag != 0 {
		goto gv
	}
	rG = n8
	rH = 0
gw:
	rI = 0
	rJ = rG
	rK = rH
gx:
	rM = l2
	rN = 0
	rO = rI
	rP = rJ
	rQ = rK
gy:
	g9 = 0
	t = g9
	u = rM
	v = o
	k = rN
	w = d
	l = rO
	x = rP
	y = c
	n = rQ
	z = g9
	A = g9
	B = af
	C = f
	D = h
	goto a
bV:
	hd = 0
	t = hd
	u = l2
	v = I
	k = r4
	w = d
	l = r5
	x = r6
	y = c
	n = r7
	z = r8
	A = hd
	B = hd
	C = f
	D = h
	goto a
bW:
	r4 = r0
	r5 = r1
	r6 = r2
	r7 = r3
	r8 = 0
	goto bV
t:
	rZ = 0
	r0 = dq
	r1 = rZ
	r2 = dr
	r3 = rZ
	goto bW
gg:
	yk = m.Env.PyObject_GetAttr(m, by, m5)
	a = m.M
	ft = yk
	goto gh
gi:
	yo = m.Env.PyObject_GetAttr(m, fv, na)
	a = m.M
	fw = yo
	goto gj
bO:
	hc = 0
	r0 = hc
	r1 = hc
	r2 = rY
	r3 = hc
	goto bW
bX:
	hb = 0
	r4 = hb
	r5 = hb
	r6 = rW
	r7 = hb
	r8 = rX
	goto bV
gk:
	ng = m.G5
	if p == ng {
		aP = ng
		cH = ne
		goto V
	}
	yq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	yr = m.G14
	if yq != yr {
		goto gz
	}
	ys = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ys != 1 {
		goto gA
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fy = bz & 32
	nh = int32(uint32(bz)>>2) & 7
	if nh == 1 {
		goto gB
	}
	if nh != 2 {
		goto gC
	}
	if fy == 0 {
		goto gD
	}
	if bz&64 != 0 {
		goto gE
	}
	ni = 28
gF:
	yt = int32(*(*uint16)(unsafe.Add(a, uint32(p+ni))))
	bA = yt
u:
	if bA == 92 {
		nm = 2
		goto gG
	}
gA:
	nm = 3
gG:
	aP = p
	cH = base.B2i32(2 == nm)
	goto V
gz:
	nn = 0
	yB = m.Env.PyObject_RichCompare(m, p, nf, int32(2))
	a = m.M
	no = Fn11058(m, yB)
	a = m.M
	if no < nn {
		rW = cG
		rX = nn
		goto bX
	}
	yC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aP = yC
	cH = no
	goto V
gC:
	if fy == 0 {
		goto gH
	}
	if bz&64 != 0 {
		goto gI
	}
	nk = 28
gJ:
	nl = p + nk
gK:
	yA = *(*int32)(unsafe.Add(a, uint32(nl)))
	bA = yA
	goto u
gD:
	yx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	yy = int32(*(*uint16)(unsafe.Add(a, uint32(yx))))
	bA = yy
	goto u
gB:
	if fy == 0 {
		goto gL
	}
	if bz&64 != 0 {
		goto gM
	}
	nj = 28
gN:
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(p+nj))))
	bA = yu
	goto u
gE:
	ni = 20
	goto gF
gL:
	yv = *(*int32)(unsafe.Add(a, uint32(p)+28))
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(yv))))
	bA = yw
	goto u
gM:
	nj = 20
	goto gN
gH:
	yz = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nl = yz
	goto gK
gI:
	nk = 20
	goto gJ
bY:
	ha = 0
	t = ha
	u = l2
	v = I
	k = rT
	w = d
	l = rU
	x = 1945
	y = c
	n = rV
	z = ha
	A = ha
	B = ad
	C = f
	D = h
	goto a
bZ:
	rS = 0
	rT = rR
	rU = rS
	rV = rS
	goto bY
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	ns = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ns {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ns + 1
gO:
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[119])))
	bB = Fn10883(m, yE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	fz = 0
	cI = 1944
	if bB == fz {
		dq = fz
		dr = cI
		goto t
	}
	yF = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[120])))
	yG = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(yG)+72))
	if nu == 0 {
		goto gP
	}
	yH = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, bB, nt)
	a = m.M
	fA = yH
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fA
	if fA == 0 {
		dq = fz
		dr = cI
		goto t
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nv = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < nv {
		goto b0
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = nw
	if nw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
b0:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nx
	yJ = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[121])))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yK = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(yK)+72))
	if nz == nx {
		goto gR
	}
	yL = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, fC, ny)
	a = m.M
	fD = yL
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fD
	if fD == 0 {
		rY = cI
		goto bO
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nA = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nA {
		goto b1
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nB
	if nB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
b1:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	yN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yN
	yO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yO
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[134])))
	yR = m.Env.PyObject_VectorcallMethod(m, yQ, b+40, int32(-2147483645), cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yR
	yS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, yS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	fF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nC = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < nC {
		goto b2
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = nD
	if nD != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
b2:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nE
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == nE {
		rW = cI
		rX = cJ
		goto bX
	}
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nF
	yT = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[126])))
	yU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if nH == nF {
		goto gT
	}
	yV = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, l0, nG)
	a = m.M
	ae = yV
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	if ae != 0 {
		goto gV
	}
	fG = 0
	rT = fG
	rU = fG
	rV = fG
	goto bY
gP:
	yI = m.Env.PyObject_GetAttr(m, bB, nt)
	a = m.M
	fA = yI
	goto gQ
gR:
	yM = m.Env.PyObject_GetAttr(m, fC, ny)
	a = m.M
	fD = yM
	goto gS
gT:
	yW = m.Env.PyObject_GetAttr(m, l0, nG)
	a = m.M
	ae = yW
	goto gU
gV:
	yX = m.G9
	if ae == yX {
		goto b3
	}
	yY = m.G10
	if ae == yY {
		goto b3
	}
	yZ = m.G5
	if ae != yZ {
		goto gW
	}
b3:
	y0 = m.G9
	cK = ae
	nK = base.B2i32(ae != y0)
gX:
	nL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nL {
		goto b4
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = nM
	if nM != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
b4:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nN
	if nK != 0 {
		goto b5
	}
	nO = Fn11093(m, ad, I)
	a = m.M
	if nO < 0 {
		rR = nN
		goto bZ
	}
	if nO == 0 {
		goto b5
	}
	nP = m.G5
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	if nQ < 1073741824 {
		sc = I
		sd = nQ
		se = ad
		goto bm
	}
	sj = I
	sk = nP
	sl = 0
	sm = ad
	goto bk
gW:
	nI = 0
	nJ = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if nJ < nI {
		rR = nI
		goto bZ
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cK = y1
	nK = base.B2i32(nJ == 0)
	goto gX
b5:
	nR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nR {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = nR + 1
gY:
	nS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nS {
		goto b6
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nT
	if nT != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b6:
	o = ad
	af = ad
	goto gm
d:
	rL = 0
	rM = R
	rN = S
	rO = rL
	rP = T
	rQ = rL
	goto gy
gn:
	nU = 0
	nV = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if nU <= nV {
		nW = nV
		goto gp
	}
	rG = 1949
	rH = nU
	goto gw
b7:
	rF = 0
	aY = rF
	aZ = l2
	a0 = o
	a1 = rE
	a2 = d
	a3 = c
	a4 = oe
	a5 = rF
	a6 = af
	a7 = f
	a8 = h
	goto o
bS:
	zv = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[119])))
	bE = Fn10883(m, zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	fI = 0
	fJ = 1954
	if bE == fI {
		R = l2
		S = fI
		T = fJ
		goto d
	}
	zx = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[120])))
	zy = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(zy)+72))
	if oo == 0 {
		goto gZ
	}
	zz = m.T0[oo].(func(*base.Module, int32, int32) int32)(m, bE, on)
	a = m.M
	fK = zz
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fK
	if fK == 0 {
		R = l2
		S = fI
		T = fJ
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	op = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < op {
		goto b8
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = oq
	if oq != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	or = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < or {
		os = cO
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = or + 1
	zB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	os = zB
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = os
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[131])))
	ot = 0
	zE = m.Env.PyObject_VectorcallMethod(m, zD, b+40, int32(-2147483645), ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zE
	zF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, zF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ot
	fM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ou = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < ou {
		goto b9
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = ov
	if ov != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b9:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fN
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aQ == fN {
		R = l2
		S = fN
		T = fJ
		goto d
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ow {
		goto ca
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ox
	if ox != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
ca:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[119])))
	bF = Fn10883(m, zH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	if bF == cP {
		g8 = cP
		goto W
	}
	zI = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[120])))
	zJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(zJ)+72))
	if oz == 0 {
		goto g2
	}
	zK = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, bF, oy)
	a = m.M
	fO = zK
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fO
	if fO == 0 {
		g8 = cP
		goto W
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oA = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < oA {
		goto cb
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = oB
	if oB != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	oC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < oC {
		oD = cQ
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = oC + 1
	zM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oD = zM
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oD
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[135])))
	oE = 0
	zP = m.Env.PyObject_VectorcallMethod(m, zO, b+40, int32(-2147483646), oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10863(m, zQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oE
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oF = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < oF {
		goto cc
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = oG
	if oG != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cc:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fR
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == fR {
		g8 = fR
		goto W
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oH {
		goto cd
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oI
	if oI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cd:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[119])))
	bG = Fn10883(m, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	fS = 1958
	if bG == cR {
		R = g
		S = cR
		T = fS
		goto d
	}
	zT = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[120])))
	zU = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(zU)+72))
	if oK == 0 {
		goto g5
	}
	zV = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, bG, oJ)
	a = m.M
	fT = zV
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fT
	if fT == 0 {
		R = g
		S = cR
		T = fS
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oL = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < oL {
		goto ce
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = oM
	if oM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	oN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < oN {
		oO = cS
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = oN + 1
	zX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oO = zX
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oO
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[136])))
	oP = 0
	z0 = m.Env.PyObject_VectorcallMethod(m, zZ, b+40, int32(-2147483646), oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z0
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, z1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oP
	fV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oQ = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < oQ {
		goto cf
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = oR
	if oR != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cf:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fW
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == fW {
		R = g
		S = fW
		T = fS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	z2 = m.G9
	if r == z2 {
		goto cg
	}
	z3 = m.G10
	if r == z3 {
		goto cg
	}
	z4 = m.G5
	if r != z4 {
		goto g8
	}
cg:
	z5 = m.G9
	oU = base.B2i32(r == z5)
g9:
	if oU == 0 {
		goto X
	}
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[119])))
	bH = Fn10883(m, z7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	fX = 0
	cT = 1959
	if bH == fX {
		K = fX
		L = cT
		goto c
	}
	z8 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[120])))
	z9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(z9)+72))
	if oW == 0 {
		goto ha
	}
	Aa = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, bH, oV)
	a = m.M
	fY = Aa
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fY
	if fY == 0 {
		K = fX
		L = cT
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oX = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < oX {
		goto ch
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = oY
	if oY != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	oZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oZ {
		o0 = cU
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = oZ + 1
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o0 = Ac
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o0
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[137])))
	o1 = 0
	Af = m.Env.PyObject_VectorcallMethod(m, Ae, b+40, int32(-2147483646), o1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, Ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o2 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < o2 {
		goto ci
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = o3
	if o3 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
ci:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == f1 {
		K = f1
		L = cT
		goto c
	}
	Ah = m.G9
	if aw == Ah {
		goto cj
	}
	Ai = m.G10
	if aw == Ai {
		goto cj
	}
	Aj = m.G5
	if aw != Aj {
		goto hd
	}
cj:
	Ak = m.G9
	cV = aw
	o6 = base.B2i32(aw != Ak)
he:
	o7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < o7 {
		goto ck
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = o8
	if o8 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ck:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	if o6 == cW {
		goto X
	}
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o9
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[119])))
	bI = Fn10883(m, An)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	f2 = 1960
	if bI == o9 {
		K = cW
		L = f2
		goto c
	}
	Ao = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[138])))
	Ap = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(Ap)+72))
	if pb == 0 {
		goto hf
	}
	Aq = m.T0[pb].(func(*base.Module, int32, int32) int32)(m, bI, pa)
	a = m.M
	f3 = Aq
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f3
	if f3 == 0 {
		K = cW
		L = f2
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pc = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < pc {
		goto cl
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = pd
	if pd != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	As = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	At = m.G23
	if As == At {
		goto hh
	}
	cX = b + 44
	cY = -2147483647
Y:
	Au = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	Av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Av
	Aw = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	if bJ == 0 {
		goto hi
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pi {
		pj = bJ
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pi + 1
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pj = Ax
hj:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Az = m.Env.PyObject_Vectorcall(m, Ay, cX, cY, pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Az
	AA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10863(m, AA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pk = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < pk {
		goto cm
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = pl
	if pl != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pm = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pm {
		goto cn
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = pn
	if pn != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cZ != 0 {
		goto hk
	}
hi:
	po = 0
	bZ = po
	b0 = f2
	b1 = po
v:
	rz = 0
	rA = bZ
	rB = b0
	rC = b1
hl:
	rD = 0
	t = rD
	u = g
	v = o
	k = rz
	w = d
	l = rA
	x = rB
	y = c
	n = rC
	z = rD
	A = r
	B = af
	C = f
	D = h
	goto a
gr:
	n0 = 0
	n1 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if n1 < n0 {
		R = l2
		S = n0
		T = nZ
		goto d
	}
	zf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cL = zf
	n2 = base.B2i32(n1 == 0)
	goto gs
gt:
	zj = m.Env.PyObject_GetAttr(m, l0, n6)
	a = m.M
	ag = zj
	goto gu
gv:
	zk = m.G9
	if ag == zk {
		goto co
	}
	zl = m.G10
	if ag == zl {
		goto co
	}
	zm = m.G5
	if ag != zm {
		goto hm
	}
co:
	zn = m.G9
	cM = ag
	ob = base.B2i32(ag != zn)
hn:
	oc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < oc {
		goto cp
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = od
	if od != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cp:
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oe
	if ob != 0 {
		goto ho
	}
	of = m.G5
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < og {
		rE = of
		goto b7
	}
	oh = m.G5
	*(*int32)(unsafe.Add(a, uint32(oh))) = og + 1
	rE = oh
	goto b7
hm:
	n9 = 0
	oa = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if oa < n9 {
		R = l2
		S = n9
		T = n8
		goto d
	}
	zo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cM = zo
	ob = base.B2i32(oa == 0)
	goto hn
ho:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	zp = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zq
	zr = m.G26
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = Fn10894(m, zs, b+44, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zt
	zu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	oi = 1952
	oj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if oj == bD {
		R = l2
		S = bD
		T = oi
		goto d
	}
	cN = 0
	Fn10935(m, oj, cN, cN, cN)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ok = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ok {
		goto cq
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = ol
	if ol != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cq:
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = om
	rI = cN
	rJ = oi
	rK = om
	goto gx
gZ:
	zA = m.Env.PyObject_GetAttr(m, bE, on)
	a = m.M
	fK = zA
	goto g0
W:
	b2 = 0
	t = b2
	u = aQ
	v = o
	k = g8
	w = d
	l = b2
	x = 1955
	y = c
	n = b2
	z = b2
	A = b2
	B = af
	C = f
	D = h
	goto a
g2:
	zL = m.Env.PyObject_GetAttr(m, bF, oy)
	a = m.M
	fO = zL
	goto g3
g5:
	zW = m.Env.PyObject_GetAttr(m, bG, oJ)
	a = m.M
	fT = zW
	goto g6
c:
	ry = 0
	rz = K
	rA = ry
	rB = L
	rC = ry
	goto hl
cr:
	bZ = 0
	b0 = rw
	b1 = rx
	goto v
g8:
	oS = 0
	oT = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if oS <= oT {
		oU = oT
		goto g9
	}
	rw = 1959
	rx = oS
	goto cr
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	pr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pr {
		ps = c
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pr + 1
	AB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ps = AB
hp:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ps
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[133])))
	AE = m.Env.PyObject_VectorcallMethod(m, AD, b+40, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AE
	AF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, AF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	pt = 1962
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == bK {
		K = bK
		L = pt
		goto c
	}
	AG = m.G9
	if ax == AG {
		goto cs
	}
	AH = m.G10
	if ax == AH {
		goto cs
	}
	AI = m.G5
	if ax != AI {
		goto hq
	}
cs:
	AJ = m.G9
	c0 = ax
	pw = base.B2i32(ax != AJ)
hr:
	px = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < px {
		goto ct
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = py
	if py != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ct:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gd
	if pw != 0 {
		goto hs
	}
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[119])))
	bL = Fn10883(m, AM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	ge = 1963
	if bL == 0 {
		goto cu
	}
	AN = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[120])))
	AO = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(AO)+72))
	if pA == 0 {
		goto ht
	}
	AP = m.T0[pA].(func(*base.Module, int32, int32) int32)(m, bL, pz)
	a = m.M
	gf = AP
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gf
	if gf == 0 {
		goto cu
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pB = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < pB {
		goto cv
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = pC
	if pC != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	pD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < pD {
		pE = c1
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = pD + 1
	AR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pE = AR
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pE
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[141])))
	pF = 0
	AU = m.Env.PyObject_VectorcallMethod(m, AT, b+40, int32(-2147483646), pF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AU
	AV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, AV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pF
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	pG = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < pG {
		goto cw
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = pH
	if pH != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
cw:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == gi {
		K = gi
		L = ge
		goto c
	}
	AW = m.G9
	if ay == AW {
		goto cx
	}
	AX = m.G10
	if ay == AX {
		goto cx
	}
	AY = m.G5
	if ay != AY {
		goto hw
	}
cx:
	AZ = m.G9
	c2 = ay
	pK = base.B2i32(ay != AZ)
hx:
	pL = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < pL {
		goto cy
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = pM
	if pM != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cy:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gj
	if pK == gj {
		goto cz
	}
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, bM, b+76, b+72, b+68)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c3
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[119])))
	bN = Fn10883(m, A2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	if bN == c3 {
		goto Z
	}
	A3 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[142])))
	A4 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(A4)+72))
	if pO == 0 {
		goto hy
	}
	A5 = m.T0[pO].(func(*base.Module, int32, int32) int32)(m, bN, pN)
	a = m.M
	gk = A5
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gk
	if gk == 0 {
		goto Z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pP = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < pP {
		goto cA
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = pQ
	if pQ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A7 = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	A8 = m.G23
	if A7 == A8 {
		goto hA
	}
	c4 = -2147483647
	c5 = b + 44
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A9
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Bb = Fn10894(m, Ba, c5, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bb
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10863(m, Bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pV = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pV {
		goto cB
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = pW
	if pW != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
cB:
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pX
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c6 == pX {
		goto Z
	}
	pY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < pY {
		goto cC
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = pZ
	if pZ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cC:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10863(m, Bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7
	Be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10863(m, Be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10863(m, Bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
cz:
	qh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qh {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = qh + 1
hB:
	aY = 0
	aZ = g
	a0 = o
	a1 = g
	a2 = d
	a3 = c
	a4 = gj
	a5 = r
	a6 = af
	a7 = f
	a8 = h
	goto o
ha:
	Ab = m.Env.PyObject_GetAttr(m, bH, oV)
	a = m.M
	fY = Ab
	goto hb
hd:
	o4 = 0
	o5 = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if o5 < o4 {
		K = o4
		L = cT
		goto c
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cV = Al
	o6 = base.B2i32(o5 == 0)
	goto he
hf:
	Ar = m.Env.PyObject_GetAttr(m, bI, pa)
	a = m.M
	f3 = Ar
	goto hg
hh:
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < pe {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = pe + 1
hC:
	pf = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < pf {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = pf + 1
hD:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f7
	f9 = 2
	ga = b + 40
	pg = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < pg {
		cX = ga
		cY = f9
		goto Y
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = ph
	if ph != 0 {
		cX = ga
		cY = f9
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	cX = ga
	cY = f9
	goto Y
hk:
	pp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pp {
		goto cD
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = pq
	if pq != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto X
hq:
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if pv < pu {
		K = pu
		L = pt
		goto c
	}
	AK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c0 = AK
	pw = base.B2i32(pv == 0)
	goto hr
cu:
	bZ = gd
	b0 = ge
	b1 = 0
	goto v
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	qi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qi {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qi + 1
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	BN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	if bQ == 0 {
		goto hF
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qj {
		qk = bQ
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qj + 1
	BO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qk = BO
hG:
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[144])))
	BR = m.Env.PyObject_VectorcallMethod(m, BQ, b+40, int32(-2147483646), qk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = BR
	BS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, BS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ql = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ql {
		goto cE
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = qm
	if qm != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if qn != 0 {
		goto hH
	}
hF:
	bZ = gd
	b0 = 1971
	b1 = 0
	goto v
ht:
	AQ = m.Env.PyObject_GetAttr(m, bL, pz)
	a = m.M
	gf = AQ
	goto hu
hw:
	pI = 0
	pJ = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if pJ < pI {
		K = pI
		L = ge
		goto c
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c2 = A0
	pK = base.B2i32(pJ == 0)
	goto hx
Z:
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10863(m, Bg)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, Bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, Bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c8
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10863(m, Bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	Bk = m.G78
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = Fn10884(m, bM, Bl)
	a = m.M
	if Bm != 0 {
		goto hI
	}
	bO = 1965
	bP = c3
w:
	BE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	BF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10887(m, bM, BE, BF, BG)
	a = m.M
	rw = bO
	rx = bP
	goto cr
hy:
	A6 = m.Env.PyObject_GetAttr(m, bN, pN)
	a = m.M
	gk = A6
	goto hz
hA:
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < pR {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = pR + 1
hJ:
	pS = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < pS {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = pS + 1
hK:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gp
	gr = 2
	gs = b + 40
	pT = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < pT {
		c4 = gr
		c5 = gs
		goto aa
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = pU
	if pU != 0 {
		c4 = gr
		c5 = gs
		goto aa
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
	c4 = gr
	c5 = gs
	goto aa
hL:
	BH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10863(m, BH)
	a = m.M
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx
	BI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, BI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10863(m, BJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gx
	BK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	BL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10887(m, bM, BK, BL, BM)
	a = m.M
	goto cz
hI:
	gu = m.G1
	Fn10885(m, gu+32212, 1965, gu+2805)
	a = m.M
	Fn10886(m, bM, b+84, b+80, b+92)
	a = m.M
	c9 = 1967
	Bn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[119])))
	ao = Fn10883(m, Bn)
	a = m.M
	if ao == 0 {
		bO = c9
		bP = c3
		goto w
	}
	Bo = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[120])))
	Bp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(Bp)+72))
	if p1 == 0 {
		goto hM
	}
	Bq = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, ao, p0)
	a = m.M
	J = Bq
hN:
	if J != 0 {
		goto hO
	}
	bO = c9
	bP = ao
	goto w
hM:
	Br = m.Env.PyObject_GetAttr(m, ao, p0)
	a = m.M
	J = Br
	goto hN
hO:
	p2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < p2 {
		goto cF
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = p3
	if p3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cF:
	p4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < p4 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = p4 + 1
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	p5 = m.Env.PyObject_VectorcallMethod(m, Bt, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < p6 {
		ap = p5
		goto hQ
	}
	gv = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gv
	if gv != 0 {
		p8 = gv
		goto hR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < p7 {
		goto cG
	}
	p8 = p7
hR:
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = p9
	if p9 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cG:
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ap = Bu
hQ:
	if ap == 0 {
		qg = c9
		goto hS
	}
	Bv = m.G9
	if ap == Bv {
		goto cH
	}
	Bw = m.G10
	if ap == Bw {
		goto cH
	}
	Bx = m.G5
	if ap != Bx {
		goto hT
	}
cH:
	By = m.G9
	da = ap
	qc = base.B2i32(ap != By)
hU:
	qd = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < qd {
		goto cI
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = qe
	if qe != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cI:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qf
	if qc == qf {
		goto hL
	}
	BA = m.Env.PyThreadState_Get(m)
	a = m.M
	BB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	BC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	BD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10926(m, BA, BB, BC, BD)
	a = m.M
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gw
	qg = 1968
hS:
	bO = qg
	bP = 0
	goto w
hT:
	qa = 0
	qb = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if qb < qa {
		bO = c9
		bP = qa
		goto w
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	da = Bz
	qc = base.B2i32(qb == 0)
	goto hU
hH:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[145])))
	s = Fn11081(m, qn, BU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	db = 1971
	if s == 0 {
		K = 0
		L = db
		goto c
	}
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qo
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	BX = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[146])))
	bR = Fn11081(m, BW, BX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	if bR == qo {
		goto cJ
	}
	BY = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	BZ = m.G23
	if BY == BZ {
		goto hV
	}
	dc = b + 44
	dd = -2147483648
ab:
	qt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qt
	B0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B0
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B2 = Fn10894(m, B1, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B2
	B3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, B3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qt
	gE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qu = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < qu {
		goto cK
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = qv
	if qv != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
cK:
	qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if qx == qw {
		goto cJ
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qx
	gG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	qy = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < qy {
		goto cL
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = qz
	if qz != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
cL:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	de = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, de, b+72, b+76, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	df = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	qA = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[148])))
	B6 = Fn10894(m, B5, b+44, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10863(m, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	qB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if qB == aR {
		aq = gF
		goto i
	}
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[145])))
	E = Fn11081(m, qB, B9)
	a = m.M
	if E == 0 {
		aq = gF
		goto i
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	Ca = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Cc = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[146])))
	bT = Fn11081(m, Cb, Cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	if bT == bS {
		goto cM
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	Ce = m.G23
	if Cd == Ce {
		goto hW
	}
	dg = -2147483648
	dh = b + 44
ac:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qG
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cf
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Ch = Fn10894(m, Cg, dh, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ch
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10863(m, Ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qG
	gM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qH = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qH {
		goto cN
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qI
	if qI != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
cN:
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if qK == qJ {
		goto cM
	}
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qK
	gN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qM = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qM {
		goto cO
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = qN
	if qN != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
cO:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	dj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, dj, b+60, b+56, b+52)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[149])))
	bV = Fn10883(m, Ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if bV == di {
		gW = qL
		goto cP
	}
	Cl = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[150])))
	Cm = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(Cm)+72))
	if qP == 0 {
		goto hX
	}
	Cn = m.T0[qP].(func(*base.Module, int32, int32) int32)(m, bV, qO)
	a = m.M
	gO = Cn
hY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gO
	dk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if gO == 0 {
		gW = dk
		goto cP
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qQ {
		goto cQ
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qR
	if qR != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Cp = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	Cq = m.G23
	if Cp == Cq {
		goto hZ
	}
	dl = b + 44
	dm = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = df
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cr
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ct = Fn10894(m, Cs, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ct
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, Cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qW = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < qW {
		goto cR
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = qX
	if qX != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dn != 0 {
		goto h0
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gW = Cv
cP:
	Fn10863(m, gW)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, Cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, Cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10863(m, Cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	qY = m.G1
	Fn10885(m, qY+32212, 1973, qY+2805)
	a = m.M
	Fn10886(m, dj, b+80, b+84, b+88)
	a = m.M
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cz
	CA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CA
	CB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CB
	gX = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gX
	if gX == bW {
		goto ae
	}
	ah = Fn10936(m, E, gX, 0)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qZ {
		goto cS
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = q0
	if q0 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cS:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q1 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < q1 {
		goto cT
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = q2
	if q2 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cT:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q3
	if ah == q3 {
		goto ae
	}
	CC = m.G9
	if ah == CC {
		goto cU
	}
	CD = m.G10
	if ah == CD {
		goto cU
	}
	CE = m.G5
	if ah != CE {
		goto h1
	}
cU:
	CF = m.G9
	gZ = base.B2i32(ah == CF)
h2:
	ra = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ra {
		goto cV
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = rb
	if rb != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cV:
	if gZ < 0 {
		goto ae
	}
	if gZ != 0 {
		goto h3
	}
	CM = m.Env.PyThreadState_Get(m)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	CO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10926(m, CM, CN, CO, CP)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g0
ae:
	CQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	CR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10887(m, dj, CQ, CR, CS)
	a = m.M
	aq = bU
i:
	CT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10863(m, CT)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	CU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, CU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	CV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	CW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10863(m, CW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	re = m.G1
	Fn10885(m, re+32212, 1972, re+2805)
	a = m.M
	Fn10886(m, de, b+88, b+84, b+80)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = CX
	CY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CY
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CZ
	g1 = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g1
	if g1 == aS {
		goto af
	}
	ai = Fn10936(m, s, g1, 0)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < rf {
		goto cW
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = rg
	if rg != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rh = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < rh {
		goto cX
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = ri
	if ri != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
cX:
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rj
	if ai == rj {
		goto af
	}
	C0 = m.G9
	if ai == C0 {
		goto cY
	}
	C1 = m.G10
	if ai == C1 {
		goto cY
	}
	C2 = m.G5
	if ai != C2 {
		goto h4
	}
cY:
	C3 = m.G9
	g3 = base.B2i32(ai == C3)
h5:
	rk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rk {
		goto cZ
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rl
	if rl != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cZ:
	if g3 < 0 {
		goto af
	}
	if g3 != 0 {
		goto h6
	}
	C5 = m.Env.PyThreadState_Get(m)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10926(m, C5, C6, C7, C8)
	a = m.M
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g4
af:
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Da = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Db = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10887(m, de, C9, Da, Db)
	a = m.M
	rm = 0
	t = df
	u = g
	v = o
	k = rm
	w = d
	l = aS
	x = db
	y = c
	n = rm
	z = aq
	A = r
	B = af
	C = f
	D = h
	goto a
c0:
	rv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rv {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = rv + 1
h7:
	aY = df
	aZ = g
	a0 = o
	a1 = g
	a2 = d
	a3 = c
	a4 = ru
	a5 = r
	a6 = af
	a7 = f
	a8 = h
	goto o
h6:
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, Dn)
	a = m.M
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g7
	Do = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10863(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g7
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, Dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g7
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10887(m, de, Dq, Dr, Ds)
	a = m.M
	ru = aq
	goto c0
cJ:
	rs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < rs {
		goto c1
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = rt
	if rt != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c1:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6
	bZ = g6
	b0 = db
	b1 = g6
	goto v
hV:
	gz = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < qp {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = qp + 1
h8:
	qq = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < qq {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = qq + 1
h9:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gA
	gC = 1
	gD = b + 40
	qr = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < qr {
		dc = gD
		dd = gC
		goto ab
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = qs
	if qs != 0 {
		dc = gD
		dd = gC
		goto ab
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	dc = gD
	dd = gC
	goto ab
c2:
	Di = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10863(m, Di)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10863(m, Dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10863(m, Dk)
	a = m.M
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[151])))
	bY = Fn10936(m, s, Dm, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	rn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < rn {
		goto c3
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ro
	if ro != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bY != 0 {
		goto ia
	}
	rp = 0
	t = df
	u = g
	v = o
	k = dp
	w = d
	l = rp
	x = db
	y = c
	n = rp
	z = bU
	A = r
	B = af
	C = f
	D = h
	goto a
h3:
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10863(m, Dc)
	a = m.M
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g5
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10863(m, Dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g5
	De = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10863(m, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g5
	Df = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10887(m, dj, Df, Dg, Dh)
	a = m.M
	goto c2
cM:
	rc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < rc {
		aq = bS
		goto i
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = rd
	if rd != 0 {
		aq = bS
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aq = bS
	goto i
hW:
	gH = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	qC = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qC {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = qC + 1
ib:
	qD = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < qD {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = qD + 1
ic:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gI
	gK = 1
	gL = b + 40
	qE = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qE {
		dg = gK
		dh = gL
		goto ac
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qF
	if qF != 0 {
		dg = gK
		dh = gL
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	dg = gK
	dh = gL
	goto ac
h1:
	CL = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	gZ = CL
	goto h2
h0:
	q4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < q4 {
		goto c4
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = q5
	if q5 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
c4:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	CG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, CG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	CH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10863(m, CH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = do
	CI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, CI)
	a = m.M
	CJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[151])))
	bX = Fn10936(m, E, CK, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	q6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q6 {
		goto c5
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = q7
	if q7 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
c5:
	if bX == 0 {
		aq = bU
		goto i
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < q8 {
		goto c6
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = q9
	if q9 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto c2
hX:
	Co = m.Env.PyObject_GetAttr(m, bV, qO)
	a = m.M
	gO = Co
	goto hY
hZ:
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	qS = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < qS {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = qS + 1
id:
	qT = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < qT {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = qT + 1
ie:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gR
	gT = 3
	gU = b + 40
	qU = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < qU {
		dl = gU
		dm = gT
		goto ad
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = qV
	if qV != 0 {
		dl = gU
		dm = gT
		goto ad
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	dl = gU
	dm = gT
	goto ad
h4:
	C4 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	g3 = C4
	goto h5
ia:
	rq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rq {
		goto c7
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rr
	if rr != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ru = bU
	goto c0
}
