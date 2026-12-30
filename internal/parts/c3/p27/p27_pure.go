//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p26"
	"unsafe"
)

func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	du = Fn942(m, x5, b+192, 1)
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
	Fn956(m, xq+70866, P, xq+2608)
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
	e = Fn943(m, du, x7)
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
	l8 = Fn1126(m, i, bB)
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
	mg = Fn1126(m, i, bD)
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
	mo = Fn1126(m, i, bE)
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
	dv = Fn944(m, ys)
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
	ye = m.G17
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, lY, yf)
	a = m.M
	if yg == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	lZ = Fn959(m, iW)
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
	Dk = Fn1105(m)
	a = m.M
	if Dk != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kA
	Dl = m.G1
	Dm = m.G35
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Do = m.Env.PyErr_Format(m, Dn, Dl+44210, b+176)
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
	yI = m.G28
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
	yj = m.G17
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	yl = m.Env.PyErr_GivenExceptionMatches(m, md, yk)
	a = m.M
	if yl == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	me = Fn959(m, iX)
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
	yo = m.G17
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = m.Env.PyErr_GivenExceptionMatches(m, ml, yp)
	a = m.M
	if yq == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	mm = Fn959(m, iY)
	a = m.M
	if mm == 0 {
		goto aw
	}
	bE = mm
	goto aB
cX:
	mr = 0
	ms = Fn1126(m, i, dv)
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
	dw = Fn944(m, yu)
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
	mw = Fn1126(m, i, dw)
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
	dx = Fn944(m, yw)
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
	mA = Fn1126(m, i, dx)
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
	dy = Fn944(m, yy)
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
	mE = Fn1126(m, i, dy)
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
	yE = m.G17
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, mP, yF)
	a = m.M
	if yG == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	mQ = Fn959(m, iZ)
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
	yK = m.G29
	if m7 == yK {
		goto dg
	}
	yL = m.G12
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
	gV = Fn1104(m, y1+867120, c, aM)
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
	yP = m.G35
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_Format(m, yQ, yO+102482, b+144)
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
	nh = 21592
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ng + nh
	yS = m.G35
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, ng+44210, b+160)
	a = m.M
	av = l
	aw = nf
	ax = d
	ay = c
	az = i4
	goto b
dq:
	nh = 102944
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
		kA = yV + 21592
		kB = ns
		kC = ns
		goto X
	}
	yX = m.G1
	dB = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if dB == 0 {
		kA = yX + 102944
		kB = 1
		kC = 0
		goto X
	}
	yY = m.G1
	ft = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if ft == 0 {
		kA = yY + 21592
		kB = 2
		kC = dB
		goto X
	}
	nt = 0
	yZ = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	y0 = Fn1103(m, yZ, 3)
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
	gW = Fn1104(m, y2+867140, d, aL)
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
	dC = Fn944(m, ze)
	a = m.M
	if dC == 0 {
		goto aH
	}
	nK = 0
	nL = Fn1126(m, aG, dC)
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
	dD = Fn944(m, zg)
	a = m.M
	if dD == 0 {
		goto aH
	}
	nO = 0
	nP = Fn1126(m, aG, dD)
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
	zj = m.G23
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
	dE = Fn944(m, zn)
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
	CK = Fn1105(m)
	a = m.M
	if CK != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j9
	CL = m.G1
	CM = m.G35
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	CO = m.Env.PyErr_Format(m, CN, CL+44210, b+32)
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
	dK = Fn944(m, Ae)
	a = m.M
	if dK == 0 {
		t2 = bf
		goto ba
	}
	ph = 0
	pi = Fn1126(m, bf, dK)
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
	aU = Fn944(m, zs)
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
	dF = Fn944(m, zu)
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
	zA = m.G28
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
	aj = Fn966(m, fu, of, oe)
	a = m.M
	Fn924(m, ja)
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
	ah = Fn1112(m, bH, zG)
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
	be = Fn944(m, zI)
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
	zK = m.G28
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
	Fn924(m, gX)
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
	zM = m.G29
	if oG == zM {
		goto dZ
	}
	zN = m.G12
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
	g3 = Fn1104(m, z3+867120, c, a5)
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
	j9 = zX + 21592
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
	zR = m.G35
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	zT = m.Env.PyErr_Format(m, zS, zQ+102482, b)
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
	oQ = 21592
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oP + oQ
	zU = m.G35
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	zW = m.Env.PyErr_Format(m, zV, oP+44210, b+16)
	a = m.M
	kc = oO
	kd = jf
	goto ad
ea:
	oQ = 102944
	goto eb
d5:
	zZ = m.G1
	dJ = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	if dJ == 0 {
		j9 = zZ + 102944
		ka = 1
		kb = 0
		goto ae
	}
	z0 = m.G1
	fz = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	if fz == 0 {
		j9 = z0 + 21592
		ka = 2
		kb = dJ
		goto ae
	}
	o2 = 0
	z1 = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	z2 = Fn1103(m, z1, 3)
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
	g4 = Fn1104(m, z4+867140, d, a4)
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
	z5 = m.G23
	if ah == z5 {
		goto br
	}
	z6 = m.G24
	if ah == z6 {
		goto br
	}
	z7 = m.G5
	if ah != z7 {
		goto ec
	}
br:
	z8 = m.G23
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
	Cm = Fn1105(m)
	a = m.M
	if Cm != 0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jX
	Cn = m.G1
	Co = m.G35
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	Cq = m.Env.PyErr_Format(m, Cp, Cn+44210, b+128)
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
	Bo = m.G12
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
	Fn924(m, as)
	a = m.M
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[25])))
	bl = Fn944(m, BY)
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
	dQ = Fn944(m, AL)
	a = m.M
	if dQ == 0 {
		ks = aD
		kt = jo
		goto ab
	}
	p5 = 0
	p6 = Fn1126(m, aD, dQ)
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
	dR = Fn944(m, AN)
	a = m.M
	if dR == 0 {
		ks = aD
		kt = jo
		goto ab
	}
	p9 = 0
	qa = Fn1126(m, aD, dR)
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
	dL = Fn944(m, Ak)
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
	pr = Fn1126(m, bg, dL)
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
	aH = Fn944(m, Aq)
	a = m.M
	if aH == 0 {
		t1 = jj
		goto bs
	}
	g6 = 499
	g7 = 0
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[29])))
	bK = Fn944(m, As)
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
	dM = Fn944(m, Au)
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
	dN = Fn946(m, bK, dM)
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
	AA = m.G28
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
	j = Fn966(m, fB, pR, pQ)
	a = m.M
	Fn924(m, jm)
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
	AB = m.G12
	if pY == AB {
		goto eB
	}
	AC = m.G29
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
	bh = Fn944(m, AV)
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
	AS = m.G44
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	Fn993(m, AT, fC, qj)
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
	AX = m.G28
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
	Fn924(m, fD)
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
	AZ = m.G29
	if qC == AZ {
		goto eK
	}
	A0 = m.G12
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
	he = Fn1104(m, Bg+867120, c, a7)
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
	Bi = Fn1105(m)
	a = m.M
	if Bi != 0 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jy
	Bj = m.G1
	Bk = m.G35
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = m.Env.PyErr_Format(m, Bl, Bj+44210, b+80)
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
	jy = Ba + 21592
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
	A4 = m.G35
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = m.Env.PyErr_Format(m, A5, A3+102482, b+48)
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
	qM = 21592
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qL + qM
	A7 = m.G35
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_Format(m, A8, qL+44210, b+64)
	a = m.M
	hs = qK
	ht = n
	hu = ju
	goto v
eZ:
	qM = 102944
	goto e0
eU:
	Bc = m.G1
	dT = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if dT == 0 {
		jx = 0
		jy = Bc + 102944
		jz = 1
		goto aj
	}
	Bd = m.G1
	fI = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if fI == 0 {
		jx = dT
		jy = Bd + 21592
		jz = 2
		goto aj
	}
	qY = 0
	Be = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	Bf = Fn1103(m, Be, 3)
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
	hf = Fn1104(m, Bh+867140, d, a6)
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
	Bq = m.G30
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	Bs = Fn981(m, rk, Br)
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
	dU = Fn944(m, By)
	a = m.M
	if dU == 0 {
		rS = 514
		rT = bj
		rU = 0
		goto b7
	}
	rq = 0
	rr = Fn1126(m, bj, dU)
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
	ry = Fn1094(m, h, rx)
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
	B0 = m.G28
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
	Fn924(m, hk)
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
	B2 = m.G29
	if se == B2 {
		goto fn
	}
	B3 = m.G12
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
	Fn924(m, s)
	a = m.M
	Fn924(m, r)
	a = m.M
	Fn924(m, q)
	a = m.M
	Cj = m.G1
	hq = Fn1104(m, Cj+867120, c, bX)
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
	jX = Cd + 21592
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
	B7 = m.G35
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	B9 = m.Env.PyErr_Format(m, B8, B6+102482, b+96)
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
	so = 21592
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sn + so
	Ca = m.G35
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cc = m.Env.PyErr_Format(m, Cb, sn+44210, b+112)
	a = m.M
	jZ = sm
	j0 = jS
	goto ag
fy:
	so = 102944
	goto fz
ft:
	Cf = m.G1
	d1 = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if d1 == 0 {
		jW = 1
		jX = Cf + 102944
		jY = 0
		goto ah
	}
	Cg = m.G1
	fU = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if fU == 0 {
		jW = 2
		jX = Cg + 21592
		jY = d1
		goto ah
	}
	sA = 0
	Ch = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	Ci = Fn1103(m, Ch, 3)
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
	hr = Fn1104(m, Ck+867140, d, bW)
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
	Cl = Fn1127(m, h, bY)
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
	CD = m.G23
	if al == CD {
		goto cs
	}
	CE = m.G24
	if al == CE {
		goto cs
	}
	CF = m.G5
	if al != CF {
		goto fA
	}
cs:
	CG = m.G23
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
	bq = Fn944(m, Cs)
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
	Cy = m.G28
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
	d3 = Fn966(m, fW, ue, ud)
	a = m.M
	Fn924(m, j4)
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
	uQ = Fn1128(m, bs, b3)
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
	d4 = Fn944(m, C2)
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
	u1 = Fn1126(m, bt, d4)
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
	at = Fn1112(m, aX, Db)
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
	Dc = m.G23
	if at == Dc {
		goto cD
	}
	Dd = m.G24
	if at == Dd {
		goto cD
	}
	De = m.G5
	if at != De {
		goto fZ
	}
cD:
	Df = m.G23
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
	bu = Fn944(m, Dh)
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
	Dj = m.G28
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
	hH = Fn966(m, fZ, vl, vm)
	a = m.M
	Fn924(m, ky)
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
func Fn2717(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = c + 888144
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = c + 887652
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = c + 887312
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G18
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+66012, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G18
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+66012, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn11595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var eA, sV, b, ht, c9, hu, sW, hv, hw, bT, sX, sY, hx, hy, hz, hA int32
	var hB, hC, d, hD, hE, eB, hF, hG, sZ, hH, s0, s1, s2, s3, bU, eC int32
	var hI, hJ, s4, hK, s5, s6, s7, s8, s9, hL, ta, hM, tb, bV, hN, tc int32
	var hO, td, te, tf, tg, hP, th, hQ, ti, tj, tk, bW, eD, hR, hS, tl int32
	var hT, tm, tn, to, tp, tq, hU, tr, hV, ts, bX, hW, tt, hX, hY, bY int32
	var hZ, h0, bZ, tu, tv, tw, tx, b0, ty, da, a7, h1, h2, eE, h3, tz int32
	var tA, tB, h4, tC, h5, h6, h7, tD, h8, tE, tF, tG, tH, b1, eF, h9 int32
	var ia, tI, ib, tJ, tK, tL, tM, tN, ic, tO, id, tP, b2, ie, tQ, ig int32
	var b3, tR, tS, tT, tU, b4, tV, db, a8, ih, ii, tW, ij, eG, tX, ik int32
	var tY, tZ, K, il, t0, t1, t2, t3, im, in, io, ip, iq, b5, t4, t5 int32
	var t6, t7, b6, t8, dc, a9, ir, is, it, t9, eH, ua, b7, iu, iv, ub int32
	var uc, ud, iw, ax, ix, iy, iz, iA, ue, iB, uf, ug, uh, ui, b8, eI int32
	var iC, iD, uj, iE, uk, ul, um, un, uo, iF, up, iG, uq, b9, iH, ur int32
	var iI, iJ, iK, us, eJ, ut, ca, iL, iM, uu, uv, uw, iN, aa, ux, uy int32
	var eK, eL, iO, iP, iQ, iR, iS, cb, iT, uz, z, dd, iU, iV, eM, iW int32
	var iX, uA, iY, eN, uB, iZ, uC, uD, ag, uE, i0, uF, i1, uG, uH, i2 int32
	var i3, i4, uI, i5, eO, uJ, i6, uK, uL, ah, uM, i7, uN, i8, uO, uP int32
	var i9, ja, jb, jc, ba, jd, uQ, uR, je, jf, jg, jh, c, uS, ji, uT int32
	var uU, uV, uW, cc, eP, jj, jk, uX, jl, uY, uZ, u0, u1, u2, jm, u3 int32
	var jn, u4, cd, jo, u5, jp, ay, jq, u6, ce, jr, u7, js, u8, u9, jt int32
	var ju, jv, eQ, jw, jx, jy, jz, bb, va, jA, eR, vb, jB, vc, vd, L int32
	var jC, ve, vf, vg, vh, jD, jE, jF, jG, cf, vi, vj, vk, vl, cg, vm int32
	var de, bc, jH, jI, vn, jJ, eS, vo, jK, vp, vq, A, jL, jM, vr, vs int32
	var ch, eT, jN, jO, jP, vt, vu, vv, vw, vx, vy, vz, vA, jQ, jR, vB int32
	var bd, jS, jT, vC, jU, jV, eU, vD, jW, vE, vF, jX, jY, eV, jZ, j0 int32
	var j1, j2, vG, eW, vH, ci, j3, j4, vI, vJ, vK, j5, E, vL, j6, eX int32
	var vM, j7, vN, vO, ai, eY, df, j8, j9, ka, cj, vP, kb, vQ, kc, vR int32
	var vS, dg, be, vT, kd, eZ, vU, ke, vV, vW, az, bf, vX, kf, e0, vY int32
	var kg, vZ, v0, e1, e2, ck, v1, v2, v3, v4, cl, v5, v6, e3, e4, kh int32
	var ki, kj, kk, cm, bg, kl, km, v7, v8, kn, ko, kp, kq, e5, kr, ks int32
	var kt, ku, e6, kv, kw, kx, ky, kz, kA, e, N, O, P, dh, di, v9 int32
	var e7, aA, wa, kB, e8, kC, e9, kD, wb, fa, bh, bi, kE, kF, wc, fb int32
	var wd, cn, kG, kH, we, wf, wg, kI, bj, wh, wi, wj, kJ, kK, kL, kM int32
	var aB, dj, co, cp, kN, kO, kP, wk, fc, wl, cq, kQ, kR, wm, wn, wo int32
	var kS, B, wp, C, kT, kU, kV, wq, dk, fd, kW, kX, kY, kZ, k0, wr int32
	var ws, wt, wu, fe, k1, wv, cr, k2, ff, fg, fh, ww, wx, k3, k4, wy int32
	var wz, aj, R, k5, k6, k7, k8, fi, cs, wA, wB, ak, wC, wD, fj, ct int32
	var k9, la, fk, fl, lb, lc, aC, dl, dm, wE, wF, wG, cu, wH, ld, le int32
	var lf, bk, lg, lh, li, wI, fm, wJ, cv, lj, lk, wK, wL, wM, ll, fn int32
	var dn, wN, lm, wO, ln, wP, wQ, fo, fp, fq, lo, lp, lq, lr, wR, fr int32
	var wS, do, ls, lt, wT, wU, wV, lu, lv, fs, wW, wX, ft, cw, lw, lx int32
	var fu, fv, fw, ly, lz, dp, al, dq, wY, wZ, f, lA, lB, fx, lC, lD int32
	var bl, fy, lE, lF, lG, lH, lI, lJ, w0, fz, w1, cx, lK, lL, w2, w3 int32
	var w4, lM, ab, lN, lO, lP, lQ, w5, w6, w7, w8, dr, ds, lR, lS, lT int32
	var w9, fA, xa, cy, lU, lV, xb, xc, xd, lW, aD, lX, xe, lY, fB, lZ int32
	var l5, l6, l7, fC, xf, xg, cz, dt, xh, xi, fD, fE, l8, l9, fF, fG int32
	var fH, ma, mb, du, dv, xj, xk, xl, xm, cA, xn, mc, fI, md, me, mf int32
	var cB, mg, mh, mi, mj, xo, fJ, xp, cC, mk, ml, xq, xr, xs, mm, fK int32
	var mn, dw, mo, mp, mq, mr, xt, xu, xv, xw, aE, ms, mt, fL, mu, mv int32
	var fM, xx, xy, xz, k, dx, mw, mx, my, mz, S, mA, xA, fN, xB, cD int32
	var mB, mC, xC, xD, xE, mD, ac, mE, mF, mG, mH, xF, xG, xH, xI, F int32
	var mI, mJ, mK, xJ, xK, xL, xM, mL, mM, mN, mO, mP, mQ, mR, xN, xO int32
	var fO, fP, mS, fQ, mT, mU, xP, mV, xQ, cE, mW, xR, mX, xS, xT, dy int32
	var fR, mY, mZ, m0, fS, m1, m2, m3, m4, m5, xU, m6, xV, m7, xW, xX int32
	var am, dz, xY, xZ, fT, m8, m9, na, fU, nb, nc, x0, bm, x1, x2, x3 int32
	var nd, ne, x4, dA, nf, ng, nh, cF, dB, x5, x6, x7, x8, x9, ya, ni int32
	var nj, dC, fV, nk, nl, nm, yb, nn, yc, no, yd, ye, fW, dD, yf, yg int32
	var fX, yh, T, fY, np, nq, fZ, nr, ns, yi, yj, yk, yl, nt, nu, nv int32
	var nw, nx, cG, ym, yn, yo, yp, cH, yq, f0, cI, ny, nz, cJ, cK, yr int32
	var ys, bn, nA, nB, nC, yt, yu, bo, yv, nD, f1, nE, nF, nG, nH, yw int32
	var bp, yx, yy, yz, nI, nJ, yA, dE, nK, nL, nM, dF, nN, yB, nO, yC int32
	var yD, nP, yE, nQ, f2, yF, nR, yG, yH, n, nS, nT, yI, yJ, yK, yL int32
	var nU, nV, nW, nX, nY, dG, nZ, yM, f3, n0, yN, yO, n1, n2, n3, yP int32
	var n4, yQ, yR, yS, f4, n5, n6, n7, n8, Q, n9, yT, oa, yU, ob, yV int32
	var yW, dH, oc, od, oe, f5, of, og, aF, oh, f6, yX, yY, G, yZ, oi int32
	var y0, oj, y1, y2, aG, ok, y3, dI, y4, y5, y6, ol, ad, om, on, y7 int32
	var dJ, y8, y9, za, oo, an, f7, zb, zc, zd, op, ze, zf, oq, or, os int32
	var ot, ou, bq, ov, ow, ox, oy, zg, zh, f8, cL, oz, oA, f9, ga, oB int32
	var oC, aH, dK, dL, zi, zj, zk, oD, oE, oF, oG, oH, dM, gb, oI, oJ int32
	var zl, oK, zm, oL, zn, zo, aI, oM, oN, oO, zp, oP, cM, zq, zr, zs int32
	var cN, zt, zu, oQ, zv, oR, zw, zx, aJ, gc, zy, br, gd, oS, oT, oU int32
	var oV, zz, oW, zA, oX, zB, zC, aK, oY, oZ, o0, o1, o2, o3, o4, zD int32
	var o5, zE, o6, zF, zG, ao, ge, gf, zH, o7, zI, o8, zJ, zK, aL, o9 int32
	var pa, pb, pc, pd, pe, gg, zL, zM, dN, o, pf, zN, pg, zO, ph, zP int32
	var zQ, dO, gh, pi, zR, dP, gi, zS, zT, zU, pj, gj, pk, pl, gk, gl int32
	var pm, zV, zW, pn, zX, po, pp, gm, pq, pr, gn, gp, zY, zZ, ap, ps int32
	var z0, pt, z1, pu, z2, z3, D, pv, pw, px, py, pz, z4, z5, cO, z6 int32
	var z7, z8, pA, pB, pC, pD, pE, pF, gq, z9, aM, Aa, Ab, Ac, cP, pG int32
	var Ad, pH, Ae, Af, cQ, gr, pI, pJ, pK, pL, gs, pM, pN, gt, pO, pP int32
	var pQ, pR, pS, aq, Ag, pT, Ah, pU, Ai, dQ, gu, Aj, Ak, U, Al, pV int32
	var Am, pW, An, Ao, dR, Ap, dS, Aq, Ar, As, pX, ar, gv, pY, pZ, p0 int32
	var p1, At, Au, p2, Av, p3, p4, p5, p6, Aw, Ax, gw, cR, p7, p8, gx int32
	var gy, p9, qa, aN, dT, dU, Ay, Az, bs, AA, gz, qb, qc, qd, qe, dV int32
	var qf, qg, AB, aO, qh, AC, AD, bt, qi, qj, qk, ql, qm, as, AE, AF int32
	var AG, AH, qn, qo, qp, AI, qq, qr, AJ, qs, AK, qt, AL, qu, AM, AN int32
	var qv, AO, qw, gA, AP, qx, AQ, AR, dW, qy, qz, l, AS, AT, AU, qA int32
	var AV, qB, qC, qD, dX, AW, AX, qE, AY, qF, AZ, A0, ae, gB, bu, A1 int32
	var gC, A2, qG, A3, A4, A5, A6, gD, qH, qI, gE, A7, A8, A9, qJ, gF int32
	var qK, qL, Ba, gG, qM, bv, gH, qN, qO, Bb, qP, qQ, qR, Bc, gI, Bd int32
	var qS, Be, Bf, Bg, Bh, bw, qT, Bi, Bj, Bk, Bl, Bm, qU, qV, qW, dY int32
	var qX, bx, gJ, qY, qZ, at, Bn, Bo, q0, gK, gL, Bp, Bq, by, gM, Br int32
	var Bs, gN, cS, q1, q2, gO, gP, gQ, q3, q4, cT, dZ, d0, Bt, Bu, Bv int32
	var q5, q6, q7, gR, q8, q9, ra, aP, aQ, aR, bz, aS, cU, cV, cW, cX int32
	var rb, gS, gT, gU, rc, rd, re, rf, gV, gW, gX, gY, rg, d1, d2, d3 int32
	var rh, cY, cZ, ri, rj, d4, d5, d6, rk, rl, rm, gZ, g0, g1, g2, aT int32
	var aU, aV, aW, aX, rn, c0, c1, c2, ro, V, W, X, Y, Z, rp, rq int32
	var rr, rs, d7, d8, d9, ea, eb, g3, c3, c4, au, av, aw, bA, rt, ru int32
	var H, I, g4, g5, g6, bB, g7, rv, rw, rx, ry, rz, c5, p, q, r int32
	var J, s, t, u, v, w, x, y, ec, rA, rB, rC, rD, rE, ed, rF int32
	var rG, rH, rI, rJ, rK, rL, ee, rM, rN, rO, rP, rQ, rR, rS, rT, Bw int32
	var Bx, ef, rU, rV, rW, rX, rY, bC, eg, eh, By, Bz, ei, rZ, r0, r1 int32
	var r2, r3, r4, g8, c6, r5, ej, r6, r7, r8, r9, c7, sa, sb, sc, c8 int32
	var sd, se, sf, sg, sh, si, sj, sk, af, aY, aZ, sl, sm, g, h, i int32
	var j, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, sn, g9, ha int32
	var hb, hc, bP, hd, he, hf, bQ, hg, hh, hi, bR, ek, so, sp, sq, sr int32
	var ss, st, el, su, sv, sw, sx, em, sy, sz, sA, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var sB, sC, ey, a0, a1, ez, bS, a2, a3, a4, a5, a6, sD, sE, sF, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS int32
	var BA, BB, sT, sU int64
	var BC float64
	_, _ = sX, Bz
	eA = 0
	sV = m.G0
	b = sV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	ht = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[53])))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[54])))
	if hu < 1 {
		goto aD
	}
	sW = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if sW != 12 {
		goto aD
	}
	hv = m.G1
	hw = hu + -1
	*(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[54]))) = hw
	bT = *(*int32)(unsafe.Add(a, uint32(hv+960804+hw<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bT))) = 0
	sX = m.Env.PyObject_Init(m, bT, c9)
	a = m.M
	m.Env.PyObject_GC_Track(m, bT)
	a = m.M
	d = bT
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hD {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hD + 1
c7:
	hE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hE {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hE + 1
c8:
	eB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eB {
		hG = eB
		goto c9
	}
	hF = eB + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hF
	hG = hF
c9:
	sZ = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[56])))
	if l2 == hH {
		eE = hG
		goto aE
	}
	s0 = m.G5
	if l2 == s0 {
		goto da
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s2 = m.G11
	if s1 != s2 {
		goto db
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s3 != 1 {
		goto aF
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eC = bU & 32
	hI = int32(uint32(bU)>>2) & 7
	if hI == 1 {
		goto dc
	}
	if hI != 2 {
		goto dd
	}
	if eC == 0 {
		goto de
	}
	if bU&64 != 0 {
		goto df
	}
	hJ = 28
dg:
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hJ))))
	bV = s4
t:
	if bV == 114 {
		goto aG
	}
aF:
	hP = 0
	th = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[57])))
	if l2 == hQ {
		bY = hP
		goto u
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tj = m.G11
	if ti != tj {
		goto dh
	}
	tk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tk != 1 {
		goto di
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eD = bW & 32
	hR = int32(uint32(bW)>>2) & 7
	if hR == 1 {
		goto dj
	}
	if hR != 2 {
		goto dk
	}
	if eD == 0 {
		goto dl
	}
	if bW&64 != 0 {
		goto dm
	}
	hS = 28
dn:
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hS))))
	bX = tl
v:
	if bX == 119 {
		bY = hP
		goto u
	}
di:
	bY = 1
u:
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hZ {
		goto aH
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h0
	if h0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aH:
	if bY == 0 {
		goto w
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tv
	tw = m.G35
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	b0 = Fn11261(m, tx, b+20, -2147483647)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, ty)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	da = 1735
	if b0 == bZ {
		N = bZ
		O = d
		P = da
		goto b
	}
	a7 = 0
	Fn11302(m, b0, a7, a7, a7)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h1 {
		N = a7
		O = d
		P = da
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2
	if h2 != 0 {
		N = a7
		O = d
		P = da
		goto b
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	g = a7
	h = d
	i = 0
	j = da
a:
	bD = 0
	bE = g
	bF = l3
	bG = bD
	bH = h
	bI = bD
	bJ = i
	bK = j
	bL = bD
	bM = bD
	bN = bD
	bO = bD
l:
	sn = 0
	g9 = bE
	ha = bF
	hb = bG
	hc = bH
	bP = bI
	hd = bJ
	he = bK
	hf = bL
	bQ = sn
	hg = bM
	hh = bN
	hi = bO
	bR = sn
aI:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ek == 0 {
		goto G
	}
	so = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < so {
		goto G
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sp
	if sp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
G:
	if bP == 0 {
		goto H
	}
	sq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sq {
		goto H
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = sr
	if sr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
H:
	if bQ == 0 {
		goto I
	}
	ss = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ss {
		goto I
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = st
	if st != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
I:
	el = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if el == 0 {
		goto J
	}
	su = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < su {
		goto J
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sv
	if sv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
J:
	if bR == 0 {
		goto K
	}
	sw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sw {
		goto K
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = sx
	if sx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	em = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if em == 0 {
		goto L
	}
	sy = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sy {
		goto L
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sz
	if sz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
L:
	sA = m.G1
	Fn11252(m, sA+40632, he, sA+2891)
	a = m.M
	hj = g9
	hk = 0
	hl = ha
	hm = hb
	hn = hc
	ho = hd
	hp = hf
	hq = hg
	hr = hh
	hs = hi
do:
	if hj == 0 {
		ey = hk
		a0 = hl
		a1 = hm
		ez = b
		bS = hn
		a2 = ho
		a3 = hp
		a4 = hq
		a5 = hr
		a6 = hs
		goto M
	}
	en = hj
	eo = hk
	ep = hl
	eq = hm
	er = b
	es = hn
	et = ho
	eu = hp
	ev = hq
	ew = hr
	ex = hs
dp:
	sB = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sB {
		ey = eo
		a0 = ep
		a1 = eq
		ez = er
		bS = es
		a2 = et
		a3 = eu
		a4 = ev
		a5 = ew
		a6 = ex
		goto M
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sC
	if sC != 0 {
		ey = eo
		a0 = ep
		a1 = eq
		ez = er
		bS = es
		a2 = et
		a3 = eu
		a4 = ev
		a5 = ew
		a6 = ex
		goto M
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	ey = eo
	a0 = ep
	a1 = eq
	ez = er
	bS = es
	a2 = et
	a3 = eu
	a4 = ev
	a5 = ew
	a6 = ex
M:
	if a2 == 0 {
		goto N
	}
	sD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < sD {
		goto N
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = sE
	if sE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
N:
	if a1 == 0 {
		goto O
	}
	sF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < sF {
		goto O
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sG
	if sG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	if a3 == 0 {
		goto P
	}
	sH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < sH {
		goto P
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = sI
	if sI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	if a4 == 0 {
		goto Q
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < sJ {
		goto Q
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = sK
	if sK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	if a5 == 0 {
		goto R
	}
	sL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < sL {
		goto R
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = sM
	if sM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
R:
	if a6 == 0 {
		goto S
	}
	sN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < sN {
		goto S
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = sO
	if sO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
S:
	if a0 == 0 {
		goto T
	}
	sP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sP {
		goto T
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sQ
	if sQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	sR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < sR {
		goto aJ
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = sS
	if sS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aJ:
	m.G0 = ez + 64
	return ey
g:
	sl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < sl {
		goto aK
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = sm
	if sm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	g = aZ
	h = d
	i = 0
	j = aY
	goto a
aL:
	g = sk
	h = d
	i = 0
	j = 1736
	goto a
aM:
	g = il
	h = d
	i = 0
	j = 1743
	goto a
aN:
	g = c
	h = d
	i = 0
	j = 1764
	goto a
aO:
	g9 = c
	ha = l3
	hb = sd
	hc = d
	bP = E
	hd = se
	he = 1765
	hf = sf
	bQ = ai
	hg = sg
	hh = sh
	hi = si
	bR = sj
	goto aI
aP:
	c8 = 0
	sd = c8
	se = sc
	sf = c8
	sg = c8
	sh = c8
	si = c8
	sj = az
	goto aO
dq:
	dh = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	di = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v9 = *(*int32)(unsafe.Add(a, uint32(di)+92))
	e7 = v9
dr:
	aA = *(*int32)(unsafe.Add(a, uint32(e7)))
	if aA == 0 {
		goto ds
	}
	wa = m.G5
	if aA != wa {
		goto dt
	}
ds:
	kB = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if kB != 0 {
		e7 = kB
		goto dr
	}
	e8 = 0
	fa = e8
	bh = e8
	bi = e8
du:
	kE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kE {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kE + 1
dv:
	kF = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[59])))
	fb = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[60])))
	wd = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, wc, fb, wd)
	a = m.M
	if cn == 0 {
		goto dw
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kG {
		bj = cn
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = kG + 1
	bj = cn
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	wj = m.Env.PyObject_VectorcallMethod(m, wi, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wj
	kJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kJ {
		goto aR
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kK
	if kK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	kL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kL {
		goto aS
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kM
	if kM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aS:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB != 0 {
		goto dx
	}
	dj = 0
	rv = dj
	rw = 1768
	rx = dj
	ry = dj
	rz = dj
dy:
	c5 = 0
	p = l3
	q = c5
	r = rv
	J = rw
	s = c5
	t = c5
	u = c5
	v = c5
	w = rx
	x = ry
	y = rz
c:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ec == 0 {
		goto U
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < rA {
		goto U
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = rB
	if rB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
U:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rC
	if x == rC {
		goto V
	}
	rD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rD {
		goto V
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = rE
	if rE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ed == 0 {
		goto W
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rF {
		goto W
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rG
	if rG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
W:
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rH
	if r == rH {
		goto X
	}
	rI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rI {
		goto X
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rJ
	if rJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if y == 0 {
		goto Y
	}
	rK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < rK {
		goto Y
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = rL
	if rL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ee == 0 {
		goto Z
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rM {
		goto Z
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rN
	if rN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
Z:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rO
	if w == rO {
		goto aa
	}
	rP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rP {
		goto aa
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rQ
	if rQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	rR = m.G1
	Fn11252(m, rR+40632, J, rR+2891)
	a = m.M
	Fn11253(m, di, b+52, b+60, b+56)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rS {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = rS + 1
dz:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rT
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ef = m.Env.PyObject_VectorcallMethod(m, Bx, b+8, int32(-2147483647), rT)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rU {
		goto aT
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rV
	if rV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aT:
	if ef != 0 {
		goto dA
	}
	c6 = 1826
dB:
	r5 = *(*int32)(unsafe.Add(a, uint32(di)+92))
	ej = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = fa
	if ej == 0 {
		goto ab
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < r6 {
		goto ab
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = r7
	if r7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
ab:
	if bh == 0 {
		goto ac
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < r8 {
		goto ac
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = r9
	if r9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ac:
	c7 = 0
	if bi == c7 {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	sa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sa {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = sb
	if sb != 0 {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	bE = c
	bF = p
	bG = q
	bH = d
	bI = c7
	bJ = e
	bK = c6
	bL = s
	bM = t
	bN = u
	bO = v
	goto l
b:
	g = N
	h = O
	i = 0
	j = P
	goto a
aD:
	sY = *(*int32)(unsafe.Add(a, uint32(c9)+152))
	hx = m.T0[sY].(func(*base.Module, int32, int32) int32)(m, c9, 0)
	a = m.M
	if hx != 0 {
		d = hx
		goto c6
	}
	hy = 1718
	hz = 0
	hA = m.G5
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < hB {
		N = hz
		O = hA
		P = hy
		goto b
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(hC))) = hB + 1
	g = hz
	h = hC
	i = 0
	j = hy
	goto a
w:
	tz = m.G5
	tA = m.G24
	tB = m.G23
	h4 = base.B2i32(l3 == tB) | (base.B2i32(l3 == tA) | base.B2i32(l3 == tz))
	if h4 != 1 {
		goto dC
	}
	tC = m.G23
	h7 = base.B2i32(l3 == tC)
dD:
	if h7 == 0 {
		goto x
	}
	tD = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[57])))
	if l2 == h8 {
		goto ad
	}
	tE = m.G5
	if l2 == tE {
		goto x
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tG = m.G11
	if tF != tG {
		goto dE
	}
	tH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tH != 1 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eF = b1 & 32
	h9 = int32(uint32(b1)>>2) & 7
	if h9 == 1 {
		goto dF
	}
	if h9 != 2 {
		goto dG
	}
	if eF == 0 {
		goto dH
	}
	if b1&64 != 0 {
		goto dI
	}
	ia = 28
dJ:
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(l2+ia))))
	b2 = tI
y:
	if b2 == 119 {
		goto ad
	}
x:
	tW = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[63])))
	eG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	tX = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(tX)+72))
	if ik == 0 {
		goto dK
	}
	tY = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, eG, ij)
	a = m.M
	K = tY
dL:
	il = 0
	if K != 0 {
		goto dM
	}
	g = il
	h = d
	i = 0
	j = 1738
	goto a
aE:
	if 1073741823 < eE {
		goto w
	}
	h3 = eE + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h3
	if h3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto w
aU:
	af = l2
	aY = 1734
	aZ = hY
	goto g
da:
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[57])))
	tg = m.G5
	bY = base.B2i32(tf != tg)
	goto u
aG:
	td = *(*int32)(unsafe.Add(a, uint32(l2)))
	eE = td
	goto aE
db:
	hN = 0
	tc = m.Env.PyObject_RichCompare(m, l2, hH, int32(3))
	a = m.M
	hO = Fn11425(m, tc)
	a = m.M
	if hO < hN {
		hY = hN
		goto aU
	}
	if hO != 0 {
		goto aF
	}
	goto aG
dd:
	if eC == 0 {
		goto dN
	}
	if bU&64 != 0 {
		goto dO
	}
	hL = 28
dP:
	hM = l2 + hL
dQ:
	tb = *(*int32)(unsafe.Add(a, uint32(hM)))
	bV = tb
	goto t
de:
	s8 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(s8))))
	bV = s9
	goto t
dc:
	if eC == 0 {
		goto dR
	}
	if bU&64 != 0 {
		goto dS
	}
	hK = 28
dT:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hK))))
	bV = s5
	goto t
df:
	hJ = 20
	goto dg
dR:
	s6 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(s6))))
	bV = s7
	goto t
dS:
	hK = 20
	goto dT
dN:
	ta = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hM = ta
	goto dQ
dO:
	hL = 20
	goto dP
dh:
	hW = 0
	tt = m.Env.PyObject_RichCompare(m, l2, hQ, int32(3))
	a = m.M
	hX = Fn11425(m, tt)
	a = m.M
	if hW <= hX {
		bY = hX
		goto u
	}
	hY = hW
	goto aU
dk:
	if eD == 0 {
		goto dU
	}
	if bW&64 != 0 {
		goto dV
	}
	hU = 28
dW:
	hV = l2 + hU
dX:
	ts = *(*int32)(unsafe.Add(a, uint32(hV)))
	bX = ts
	goto v
dl:
	tp = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(tp))))
	bX = tq
	goto v
dj:
	if eD == 0 {
		goto dY
	}
	if bW&64 != 0 {
		goto dZ
	}
	hT = 28
d0:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hT))))
	bX = tm
	goto v
dm:
	hS = 20
	goto dn
dY:
	tn = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(tn))))
	bX = to
	goto v
dZ:
	hT = 20
	goto d0
dU:
	tr = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hV = tr
	goto dX
dV:
	hU = 20
	goto dW
dC:
	h5 = 0
	h6 = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if h6 < h5 {
		sk = h5
		goto aL
	}
	h7 = h6
	goto dD
ad:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tS
	tT = m.G35
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	b4 = Fn11261(m, tU, b+20, -2147483647)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, tV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	db = 1737
	if b4 == b3 {
		N = b3
		O = d
		P = db
		goto b
	}
	a8 = 0
	Fn11302(m, b4, a8, a8, a8)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ih {
		N = a8
		O = d
		P = db
		goto b
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ii
	if ii != 0 {
		N = a8
		O = d
		P = db
		goto b
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	g = a8
	h = d
	i = 0
	j = db
	goto a
dE:
	ie = 0
	tQ = m.Env.PyObject_RichCompare(m, l2, h8, int32(2))
	a = m.M
	ig = Fn11425(m, tQ)
	a = m.M
	if ig < ie {
		sk = ie
		goto aL
	}
	if ig == 0 {
		goto x
	}
	goto ad
dG:
	if eF == 0 {
		goto d1
	}
	if b1&64 != 0 {
		goto d2
	}
	ic = 28
d3:
	id = l2 + ic
d4:
	tP = *(*int32)(unsafe.Add(a, uint32(id)))
	b2 = tP
	goto y
dH:
	tM = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(tM))))
	b2 = tN
	goto y
dF:
	if eF == 0 {
		goto d5
	}
	if b1&64 != 0 {
		goto d6
	}
	ib = 28
d7:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ib))))
	b2 = tJ
	goto y
dI:
	ia = 20
	goto dJ
d5:
	tK = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(tK))))
	b2 = tL
	goto y
d6:
	ib = 20
	goto d7
d1:
	tO = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	id = tO
	goto d4
d2:
	ic = 20
	goto d3
dK:
	tZ = m.Env.PyObject_GetAttr(m, eG, ij)
	a = m.M
	K = tZ
	goto dL
dM:
	t0 = m.G23
	if K == t0 {
		goto aV
	}
	t1 = m.G24
	if K == t1 {
		goto aV
	}
	t2 = m.G5
	if K != t2 {
		goto d8
	}
aV:
	t3 = m.G23
	io = base.B2i32(K == t3)
d9:
	ip = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ip {
		goto aW
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iq
	if iq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aW:
	if io != 0 {
		goto ea
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t5
	t6 = m.G35
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	b6 = Fn11261(m, t7, b+20, -2147483647)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	dc = 1739
	if b6 == b5 {
		N = b5
		O = d
		P = dc
		goto b
	}
	a9 = 0
	Fn11302(m, b6, a9, a9, a9)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ir {
		N = a9
		O = d
		P = dc
		goto b
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = is
	if is != 0 {
		N = a9
		O = d
		P = dc
		goto b
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	g = a9
	h = d
	i = 0
	j = dc
	goto a
d8:
	im = 0
	in = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if im <= in {
		io = in
		goto d9
	}
	af = K
	aY = 1738
	aZ = im
	goto g
ea:
	it = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[59])))
	eH = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[66])))
	ua = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, t9, eH, ua)
	a = m.M
	if b7 == 0 {
		goto eb
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iu {
		ax = b7
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = iu + 1
	ax = b7
aX:
	ix = m.Env.PyObject_IsInstance(m, l1, ax)
	a = m.M
	if ix != -1 {
		goto ec
	}
	af = ax
	aY = 1743
	aZ = 0
	goto g
eb:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto ed
	}
	ub = m.G17
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = m.Env.PyErr_GivenExceptionMatches(m, iv, uc)
	a = m.M
	if ud == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ed:
	iw = Fn11271(m, eH)
	a = m.M
	if iw == 0 {
		goto aM
	}
	ax = iw
	goto aX
ec:
	iy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iy {
		goto aY
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iz
	if iz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aY:
	if ix == 0 {
		goto ee
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iA {
		c = l1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iA + 1
	c = l1
m:
	uS = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[57])))
	if l2 == ji {
		goto ae
	}
	uT = m.G5
	if l2 == uT {
		goto af
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uV = m.G11
	if uU != uV {
		goto ef
	}
	uW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uW != 1 {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eP = cc & 32
	jj = int32(uint32(cc)>>2) & 7
	if jj == 1 {
		goto eg
	}
	if jj != 2 {
		goto eh
	}
	if eP == 0 {
		goto ei
	}
	if cc&64 != 0 {
		goto ej
	}
	jk = 28
ek:
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(l2+jk))))
	cd = uX
z:
	if cd == 119 {
		goto ae
	}
af:
	va = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[67])))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vb = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if jB == 0 {
		goto el
	}
	vc = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, eR, jA)
	a = m.M
	L = vc
em:
	jC = 0
	if L != 0 {
		goto en
	}
	g = c
	h = d
	i = jC
	j = 1757
	goto a
ee:
	ue = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[57])))
	if l2 == iB {
		goto ag
	}
	uf = m.G5
	if l2 == uf {
		goto ah
	}
	ug = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uh = m.G11
	if ug != uh {
		goto eo
	}
	ui = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ui != 1 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eI = b8 & 32
	iC = int32(uint32(b8)>>2) & 7
	if iC == 1 {
		goto ep
	}
	if iC != 2 {
		goto eq
	}
	if eI == 0 {
		goto er
	}
	if b8&64 != 0 {
		goto es
	}
	iD = 28
et:
	uj = int32(*(*uint16)(unsafe.Add(a, uint32(l2+iD))))
	b9 = uj
A:
	if b9 == 119 {
		goto ag
	}
ah:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jd {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = jd + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	je = 0
	jf = m.Env.PyObject_VectorcallMethod(m, uR, b+16, int32(-2147483646), je)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jg {
		goto aZ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jh
	if jh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	if jf != 0 {
		c = jf
		goto m
	}
	g = 0
	h = d
	i = je
	j = 1752
	goto a
ag:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iJ
	iK = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[59])))
	eJ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[66])))
	ut = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, us, eJ, ut)
	a = m.M
	if ca == iJ {
		goto ev
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iL {
		aa = ca
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iL + 1
	aa = ca
a0:
	ux = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	uy = m.G28
	if ux == uy {
		goto ew
	}
	iS = b + 20
	cb = aa
	iT = -2147483647
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	uz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uz
	z = Fn11261(m, cb, iS, iT)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dd == 0 {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iU {
		goto ai
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = iV
	if iV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ai:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	iW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iW {
		goto a1
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iX
	if iX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
a1:
	if z != 0 {
		goto ey
	}
	g = 0
	h = d
	i = eM
	j = 1747
	goto a
eo:
	iH = 0
	ur = m.Env.PyObject_RichCompare(m, l2, iB, int32(2))
	a = m.M
	iI = Fn11425(m, ur)
	a = m.M
	if iH <= iI {
		goto ez
	}
	g = iH
	h = d
	i = 0
	j = 1746
	goto a
eq:
	if eI == 0 {
		goto eA
	}
	if b8&64 != 0 {
		goto eB
	}
	iF = 28
eC:
	iG = l2 + iF
eD:
	uq = *(*int32)(unsafe.Add(a, uint32(iG)))
	b9 = uq
	goto A
er:
	un = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(un))))
	b9 = uo
	goto A
ep:
	if eI == 0 {
		goto eE
	}
	if b8&64 != 0 {
		goto eF
	}
	iE = 28
eG:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(l2+iE))))
	b9 = uk
	goto A
es:
	iD = 20
	goto et
eE:
	ul = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(ul))))
	b9 = um
	goto A
eF:
	iE = 20
	goto eG
eA:
	up = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	iG = up
	goto eD
eB:
	iF = 20
	goto eC
ez:
	if iI == 0 {
		goto ah
	}
	goto ag
a2:
	jc = 0
	g = jc
	h = d
	i = jc
	j = 1747
	goto a
ev:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto eH
	}
	uu = m.G17
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = m.Env.PyErr_GivenExceptionMatches(m, iM, uv)
	a = m.M
	if uw == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eH:
	iN = Fn11271(m, eJ)
	a = m.M
	if iN == 0 {
		goto a2
	}
	aa = iN
	goto a0
ew:
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < iO {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = iO + 1
eI:
	iP = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iP {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = iP + 1
eJ:
	iQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iQ {
		goto a3
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iR
	if iR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a3:
	iS = b + 16
	cb = eL
	iT = 2
	goto ex
ey:
	uA = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[69])))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uB = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if iZ == 0 {
		goto eK
	}
	uC = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, eN, iY)
	a = m.M
	ag = uC
eL:
	if ag != 0 {
		goto eM
	}
	g = z
	h = d
	i = eM
	j = 1748
	goto a
eK:
	uD = m.Env.PyObject_GetAttr(m, eN, iY)
	a = m.M
	ag = uD
	goto eL
eM:
	uE = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[70])))
	uF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(uF)+76))
	if i1 == 0 {
		goto eN
	}
	uG = m.T0[i1].(func(*base.Module, int32, int32, int32) int32)(m, z, i0, ag)
	a = m.M
	i2 = uG
eO:
	if 0 <= i2 {
		goto eP
	}
	af = ag
	aY = 1748
	aZ = z
	goto g
eN:
	uH = m.Env.PyObject_SetAttr(m, z, i0, ag)
	a = m.M
	i2 = uH
	goto eO
eP:
	i3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i3 {
		goto a4
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i4
	if i4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a4:
	uI = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[71])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if i6 == 0 {
		goto eQ
	}
	uK = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, eO, i5)
	a = m.M
	ah = uK
eR:
	if ah != 0 {
		goto eS
	}
	g = z
	h = d
	i = 0
	j = 1749
	goto a
eQ:
	uL = m.Env.PyObject_GetAttr(m, eO, i5)
	a = m.M
	ah = uL
	goto eR
eS:
	uM = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[72])))
	uN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(uN)+76))
	if i8 == 0 {
		goto eT
	}
	uO = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, z, i7, ah)
	a = m.M
	i9 = uO
eU:
	if 0 <= i9 {
		goto eV
	}
	af = ah
	aY = 1749
	aZ = z
	goto g
eT:
	uP = m.Env.PyObject_SetAttr(m, z, i7, ah)
	a = m.M
	i9 = uP
	goto eU
eV:
	ja = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ja {
		c = z
		goto m
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jb
	if jb != 0 {
		c = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = z
	goto m
eW:
	vP = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[73])))
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(vQ)+72))
	if kc == 0 {
		goto eX
	}
	vR = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, c, kb)
	a = m.M
	dg = vR
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	if dg != 0 {
		goto eZ
	}
	be = 0
	g9 = c
	ha = l3
	hb = be
	hc = d
	bP = E
	hd = df
	he = eY
	hf = be
	bQ = ai
	hg = be
	hh = be
	hi = be
	bR = be
	goto aI
a5:
	cj = 0
	bE = c
	bF = l3
	bG = cj
	bH = d
	bI = j8
	bJ = j9
	bK = ka
	bL = cj
	bM = cj
	bN = cj
	bO = cj
	goto l
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jq {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = jq + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	u6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	if ce == 0 {
		jz = ay
		goto e1
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jr {
		js = ce
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jr + 1
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	js = u7
e2:
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[75])))
	jt = m.Env.PyObject_VectorcallMethod(m, u9, b+16, int32(-2147483646), js)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ju {
		goto a6
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jv
	if jv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jw = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jw {
		goto a7
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jx
	if jx != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
a7:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	if jt != 0 {
		goto e3
	}
	jz = jy
e1:
	j8 = jz
	j9 = 0
	ka = 1755
	goto a5
ef:
	jo = 0
	u5 = m.Env.PyObject_RichCompare(m, l2, ji, int32(2))
	a = m.M
	jp = Fn11425(m, u5)
	a = m.M
	if jo <= jp {
		goto e4
	}
	g = c
	h = d
	i = jo
	j = 1754
	goto a
eh:
	if eP == 0 {
		goto e5
	}
	if cc&64 != 0 {
		goto e6
	}
	jm = 28
e7:
	jn = l2 + jm
e8:
	u4 = *(*int32)(unsafe.Add(a, uint32(jn)))
	cd = u4
	goto z
ei:
	u1 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(u1))))
	cd = u2
	goto z
eg:
	if eP == 0 {
		goto e9
	}
	if cc&64 != 0 {
		goto fa
	}
	jl = 28
fb:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+jl))))
	cd = uY
	goto z
ej:
	jk = 20
	goto ek
e9:
	uZ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(uZ))))
	cd = u0
	goto z
fa:
	jl = 20
	goto fb
e5:
	u3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	jn = u3
	goto e8
e6:
	jm = 20
	goto e7
e4:
	if jp == 0 {
		goto af
	}
	goto ae
e3:
	bb = 0
	en = c
	eo = jt
	ep = l3
	eq = bb
	er = b
	es = d
	et = bb
	eu = bb
	ev = bb
	ew = bb
	ex = bb
	goto dp
el:
	vd = m.Env.PyObject_GetAttr(m, eR, jA)
	a = m.M
	L = vd
	goto em
en:
	ve = m.G23
	if L == ve {
		goto a8
	}
	vf = m.G24
	if L == vf {
		goto a8
	}
	vg = m.G5
	if L != vg {
		goto fc
	}
a8:
	vh = m.G23
	jE = base.B2i32(L == vh)
fd:
	jF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jF {
		goto a9
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jG
	if jG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	if jE == 0 {
		goto fe
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vj
	vk = m.G35
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	cg = Fn11261(m, vl, b+20, -2147483647)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	de = 1758
	if cg == cf {
		g = c
		h = d
		i = cf
		j = de
		goto a
	}
	bc = 0
	Fn11302(m, cg, bc, bc, bc)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jH {
		g = c
		h = d
		i = bc
		j = de
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jI
	if jI != 0 {
		g = c
		h = d
		i = bc
		j = de
		goto a
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	g = c
	h = d
	i = bc
	j = de
	goto a
fc:
	jD = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= jD {
		jE = jD
		goto fd
	}
	af = L
	aY = 1757
	aZ = c
	goto g
fe:
	vn = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[77])))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vo = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(vo)+72))
	if jK == 0 {
		goto ff
	}
	vp = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, eS, jJ)
	a = m.M
	A = vp
fg:
	jL = 1763
	if A == 0 {
		g = c
		h = d
		i = jC
		j = jL
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	vr = m.G25
	vs = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[78])))
	if jM != vr {
		goto fh
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if eT&1 == 0 {
		goto fi
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jN {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jN + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
fk:
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jS {
		goto ba
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jT
	if jT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ba:
	vC = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[77])))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vD = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(vD)+76))
	if jW == 0 {
		goto fl
	}
	vE = m.T0[jW].(func(*base.Module, int32, int32, int32) int32)(m, eU, jU, jV)
	a = m.M
	jX = vE
fm:
	jY = 0
	if jX < jY {
		g = c
		h = d
		i = jY
		j = jL
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < jZ {
		goto bb
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = j0
	if j0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bb:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j1
	j2 = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[59])))
	eW = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[79])))
	vH = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, vG, eW, vH)
	a = m.M
	if ci == j1 {
		goto fn
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		E = ci
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = j3 + 1
	E = ci
bc:
	vL = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[63])))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if j7 == 0 {
		goto fo
	}
	vN = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, eX, j6)
	a = m.M
	ai = vN
fp:
	eY = 1764
	df = 0
	if ai != 0 {
		goto eW
	}
	j8 = E
	j9 = df
	ka = eY
	goto a5
ff:
	vq = m.Env.PyObject_GetAttr(m, eS, jJ)
	a = m.M
	A = vq
	goto fg
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	if bd != 0 {
		goto fk
	}
	af = A
	aY = 1763
	aZ = c
	goto g
fq:
	jQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if jO != 0 {
		goto fr
	}
	jR = jQ
fs:
	vB = m.Env.PyLong_FromLong(m, jR+1)
	a = m.M
	bd = vB
	goto n
fh:
	vy = m.G22
	if jM != vy {
		goto ft
	}
	BC = *(*float64)(unsafe.Add(a, uint32(A)+8))
	vz = m.Env.PyFloat_FromDouble(m, base.F64_add(BC, float64(1)))
	a = m.M
	bd = vz
	goto n
fi:
	jO = eT & 2
	jP = int32(uint32(eT) >> 3)
	if jP == 1 {
		goto fq
	}
	if jP != 2 {
		goto fu
	}
	BA = int64(*(*uint32)(unsafe.Add(a, uint32(A)+16)))
	BB = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	sT = BA<<30 | BB
	if jO != 0 {
		goto fv
	}
	sU = sT
fw:
	vt = m.Env.PyLong_FromLongLong(m, sU+1)
	a = m.M
	bd = vt
	goto n
fu:
	vu = m.G25
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+48))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = m.T0[vw].(func(*base.Module, int32, int32) int32)(m, A, ch)
	a = m.M
	bd = vx
	goto n
fv:
	sU = 0 - sT
	goto fw
ft:
	vA = m.Env.PyNumber_InPlaceAdd(m, A, ch)
	a = m.M
	bd = vA
	goto n
fr:
	jR = 0 - jQ
	goto fs
fl:
	vF = m.Env.PyObject_SetAttr(m, eU, jU, jV)
	a = m.M
	jX = vF
	goto fm
fn:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 == 0 {
		goto fx
	}
	vI = m.G17
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = m.Env.PyErr_GivenExceptionMatches(m, j4, vJ)
	a = m.M
	if vK == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	j5 = Fn11271(m, eW)
	a = m.M
	if j5 == 0 {
		goto aN
	}
	E = j5
	goto bc
fo:
	vO = m.Env.PyObject_GetAttr(m, eX, j6)
	a = m.M
	ai = vO
	goto fp
eX:
	vS = m.Env.PyObject_GetAttr(m, c, kb)
	a = m.M
	dg = vS
	goto eY
eZ:
	vT = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[80])))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vU = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(vU)+72))
	if ke == 0 {
		goto fy
	}
	vV = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, eZ, kd)
	a = m.M
	az = vV
fz:
	if az != 0 {
		goto fA
	}
	bf = 0
	sd = bf
	se = df
	sf = bf
	sg = bf
	sh = bf
	si = bf
	sj = bf
	goto aO
fy:
	vW = m.Env.PyObject_GetAttr(m, eZ, kd)
	a = m.M
	az = vW
	goto fz
fA:
	vX = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[81])))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vY = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if kg == 0 {
		goto fB
	}
	vZ = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, e0, kf)
	a = m.M
	e1 = vZ
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	if e1 == 0 {
		sc = df
		goto aP
	}
	e2 = 0
	ck = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[82])))
	v2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[83])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[59])))
	v4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[84])))
	cl = Fn11262(m, ck+849496, e2, v1, d, v2, v3, v4)
	a = m.M
	if cl == e2 {
		sc = e2
		goto aP
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v6 = m.G28
	if v5 == v6 {
		goto fD
	}
	cm = E
	bg = 0
	kl = -2147483643
	km = b + 16 | 4
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cl
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v7
	v8 = Fn11261(m, cm, km, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v8
	if bg == 0 {
		goto aj
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kn {
		goto aj
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ko
	if ko != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aj:
	kp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kp {
		goto bd
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kq
	if kq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kr {
		goto be
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ks
	if ks != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kt {
		goto bf
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ku
	if ku != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bf:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kv = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kv {
		goto bg
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = kw
	if kw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kx {
		goto bh
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ky
	if ky != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bh:
	kz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kz {
		goto bi
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kA
	if kA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bi:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e != 0 {
		goto dq
	}
	N = c
	O = d
	P = eY
	goto b
fB:
	v0 = m.Env.PyObject_GetAttr(m, e0, kf)
	a = m.M
	e1 = v0
	goto fC
fD:
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kh {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kh + 1
fF:
	ki = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ki {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = ki + 1
fG:
	kj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kj {
		goto bj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kk
	if kk != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bj:
	cm = e3
	bg = e4
	kl = 6
	km = b + 16
	goto fE
dt:
	kC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kC {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kC + 1
fH:
	e9 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kD {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = kD + 1
fI:
	wb = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	fa = aA
	bh = e9
	bi = wb
	goto du
bk:
	g7 = 0
	rv = e
	rw = 1768
	rx = g7
	ry = g7
	rz = g7
	goto dy
dw:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto fJ
	}
	we = m.G17
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	wg = m.Env.PyErr_GivenExceptionMatches(m, kH, wf)
	a = m.M
	if wg == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fJ:
	kI = Fn11271(m, fb)
	a = m.M
	if kI == 0 {
		goto bk
	}
	bj = kI
	goto aQ
dx:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	cp = 1769
	kN = m.Env.PyObject_Size(m, aB)
	a = m.M
	if kN == -1 {
		H = cp
		I = co
		goto d
	}
	kO = m.Env.PyLong_FromSsize_t(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kO
	if kO == 0 {
		H = cp
		I = co
		goto d
	}
	kP = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[59])))
	fc = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[60])))
	wl = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, wk, fc, wl)
	a = m.M
	if cq == 0 {
		goto fK
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kQ {
		B = cq
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kQ + 1
	B = cq
bl:
	wp = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if wp != C {
		goto fL
	}
	kT = m.G5
	if B != kT {
		goto bm
	}
	aj = 1
	R = kT
h:
	k5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k5 {
		goto bn
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k6
	if k6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k7 {
		goto bo
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k8
	if k8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bo:
	if aj != 0 {
		goto fM
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	cs = 1770
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[85])))
	ak = Fn11250(m, wB)
	a = m.M
	if ak == fi {
		H = cs
		I = fi
		goto d
	}
	wC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	wD = m.G28
	if wC == wD {
		goto fN
	}
	aC = ak
	dl = -2147483647
	dm = dh
ak:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wE
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wG
	cu = Fn11261(m, aC, dm, dl)
	a = m.M
	wH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, wH)
	a = m.M
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < le {
		goto bp
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lf
	if lf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bp:
	if cu == 0 {
		rt = cs
		ru = ld
		goto bq
	}
	bk = 0
	Fn11302(m, cu, bk, bk, bk)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lg {
		H = cs
		I = bk
		goto d
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lh
	if lh != 0 {
		H = cs
		I = bk
		goto d
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	H = cs
	I = bk
d:
	g4 = H
	g5 = 0
	g6 = I
br:
	bB = 0
	p = l3
	q = aB
	r = bB
	J = g4
	s = bB
	t = bB
	u = bB
	v = bB
	w = g5
	x = g6
	y = bB
	goto c
fK:
	kR = m.Env.PyErr_Occurred(m)
	a = m.M
	if kR == 0 {
		goto fO
	}
	wm = m.G17
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = m.Env.PyErr_GivenExceptionMatches(m, kR, wn)
	a = m.M
	if wo == 0 {
		H = cp
		I = co
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fO:
	kS = Fn11271(m, fc)
	a = m.M
	if kS == 0 {
		H = cp
		I = co
		goto d
	}
	B = kS
	goto bl
bs:
	if cr == 0 {
		aj = kU
		R = C
		goto h
	}
	if cr == 1 {
		goto fP
	}
	k2 = cr<<2 + 8
	ff = C + k2
	fg = cr
	fh = B + k2
fQ:
	ww = *(*int32)(unsafe.Add(a, uint32(ff)))
	wx = *(*int32)(unsafe.Add(a, uint32(fh)))
	k3 = ww - wx
	if uint32(fg) < 2 {
		goto fR
	}
	k4 = -4
	if k3 == 0 {
		ff = ff + k4
		fg = fg + -1
		fh = fh + k4
		goto fQ
	}
fR:
	aj = base.B2i32(k3 == 0)
	R = C
	goto h
bt:
	k1 = 0
	if k1 <= fe {
		goto fS
	}
	g4 = cp
	g5 = k1
	g6 = B
	goto br
bm:
	wt = m.Env.PyObject_RichCompare(m, C, B, int32(3))
	a = m.M
	wu = Fn11425(m, wt)
	a = m.M
	fe = wu
	goto bt
fL:
	kU = 1
	if C == B {
		aj = kU
		R = C
		goto h
	}
	kV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	wq = m.G25
	if kV != wq {
		goto fT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dk != fd {
		goto fU
	}
	cr = int32(uint32(dk) >> 3)
	goto bs
fT:
	wr = m.G22
	if kV != wr {
		goto bm
	}
	ws = Fn11459(m, C, B)
	a = m.M
	fe = ws
	goto bt
fU:
	kW = 3
	kX = dk & kW
	if kX != fd&kW {
		aj = 0
		R = C
		goto h
	}
	kY = 3
	kZ = int32(uint32(dk) >> (uint(kY) % 32))
	k0 = 0
	if base.B2i32(kZ-int32(uint32(fd)>>(uint(kY)%32)) != k0)&base.B2i32(kX != 1) == k0 {
		cr = kZ
		goto bs
	}
	aj = 0
	R = C
	goto h
fS:
	wv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = base.B2i32(fe == 0)
	R = wv
	goto h
fP:
	wy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	wz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aj = base.B2i32(wy-wz == 0)
	R = C
	goto h
bq:
	g4 = rt
	g5 = ru
	g6 = 0
	goto br
fM:
	li = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[59])))
	fm = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[87])))
	wJ = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, wI, fm, wJ)
	a = m.M
	if cv == 0 {
		goto fV
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lj {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lj + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	dn = cv
fX:
	wN = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[88])))
	wO = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(wO)+72))
	if ln == 0 {
		goto fY
	}
	wP = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, dn, lm)
	a = m.M
	fo = wP
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	fp = 1771
	if fo == 0 {
		goto bu
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lo = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lo {
		goto bv
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = lp
	if lp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bv:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lq
	lr = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[59])))
	fr = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[89])))
	wS = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, wR, fr, wS)
	a = m.M
	if do == lq {
		goto f0
	}
	ls = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ls {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ls + 1
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
f2:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wW = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	wX = m.G28
	if wW == wX {
		goto f3
	}
	dp = -2147483646
	al = 0
	dq = dh
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	wY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wY
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = Fn11261(m, wZ, dq, dp)
	a = m.M
	if al == 0 {
		goto am
	}
	lA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lA {
		goto am
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lB
	if lB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lC = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < lC {
		goto bw
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = lD
	if lD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bw:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	fy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lE = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < lE {
		goto bx
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = lF
	if lF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bx:
	lG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lG
	if f == lG {
		rt = fp
		ru = bl
		goto bq
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lH {
		goto by
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lI
	if lI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
by:
	lJ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[59])))
	fz = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[90])))
	w1 = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, w0, fz, w1)
	a = m.M
	if cx == 0 {
		goto f4
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lK {
		ab = cx
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = lK + 1
	ab = cx
bz:
	lN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+52))
	lP = *(*int32)(unsafe.Add(a, uint32(lN)+56))
	if lP == 0 {
		goto bA
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	if lQ == 0 {
		goto bA
	}
	w5 = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	dr = w5
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	ds = 1772
	if dr != 0 {
		goto f5
	}
	au = ds
	av = bl
	aw = ab
i:
	bA = 0
	p = l3
	q = f
	r = bA
	J = au
	s = bA
	t = bA
	u = bA
	v = bA
	w = av
	x = aw
	y = bA
	goto c
fN:
	fj = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fj
	ct = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < k9 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = k9 + 1
f6:
	la = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < la {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = la + 1
f7:
	fk = 2
	fl = b + 16
	lb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lb {
		aC = ct
		dl = fk
		dm = fl
		goto ak
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lc
	if lc != 0 {
		aC = ct
		dl = fk
		dm = fl
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aC = ct
	dl = fk
	dm = fl
	goto ak
fV:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk == 0 {
		goto bC
	}
	wK = m.G17
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = m.Env.PyErr_GivenExceptionMatches(m, lk, wL)
	a = m.M
	if wM != 0 {
		goto f8
	}
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ll
	H = 1771
	I = ll
	goto d
bC:
	fn = Fn11271(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	if fn != 0 {
		dn = fn
		goto fX
	}
	H = 1771
	I = 0
	goto d
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
fY:
	wQ = m.Env.PyObject_GetAttr(m, dn, lm)
	a = m.M
	fo = wQ
	goto fZ
bu:
	H = fp
	I = 0
	goto d
f0:
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt == 0 {
		goto bD
	}
	wT = m.G17
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_GivenExceptionMatches(m, lt, wU)
	a = m.M
	if wV != 0 {
		goto f9
	}
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lu
	H = fp
	I = lu
	goto d
bD:
	lv = Fn11271(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lv
	if lv == 0 {
		goto bu
	}
	goto f2
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
f3:
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lw {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lw + 1
ga:
	lx = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lx {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = lx + 1
gb:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ft
	fv = 3
	fw = b + 16
	ly = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ly {
		dp = fv
		al = cw
		dq = fw
		goto al
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = lz
	if lz != 0 {
		dp = fv
		al = cw
		dq = fw
		goto al
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
	dp = fv
	al = cw
	dq = fw
	goto al
bE:
	au = 1772
	av = bl
	aw = 0
	goto i
f4:
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL == 0 {
		goto gc
	}
	w2 = m.G17
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_GivenExceptionMatches(m, lL, w3)
	a = m.M
	if w4 == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gc:
	lM = Fn11271(m, fz)
	a = m.M
	if lM == 0 {
		goto bE
	}
	ab = lM
	goto bz
bA:
	if lO == 0 {
		goto gd
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	if w6 != 0 {
		w7 = Fn11423(m, f, ab)
		a = m.M
		dr = w7
		goto bB
	}
gd:
	w8 = Fn11424(m, f, ab)
	a = m.M
	dr = w8
	goto bB
f5:
	lR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lR {
		goto bF
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lS
	if lS != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bF:
	lT = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[59])))
	fA = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[91])))
	xa = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, w9, fA, xa)
	a = m.M
	if cy == 0 {
		goto ge
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lU {
		aD = cy
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = lU + 1
	aD = cy
bG:
	lX = 0
	xe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lY = Fn11460(m, xe, aD)
	a = m.M
	if lX <= lY {
		goto gf
	}
	au = ds
	av = lX
	aw = aD
	goto i
o:
	au = c3
	av = c4
	aw = 0
	goto i
ge:
	lV = m.Env.PyErr_Occurred(m)
	a = m.M
	if lV == 0 {
		goto gg
	}
	xb = m.G17
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_GivenExceptionMatches(m, lV, xc)
	a = m.M
	if xd == 0 {
		c3 = ds
		c4 = bl
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	lW = Fn11271(m, fA)
	a = m.M
	if lW == 0 {
		c3 = ds
		c4 = bl
		goto o
	}
	aD = lW
	goto bG
gf:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lZ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lZ {
		goto bH
	}
	l5 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = l5
	if l5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < l6 {
		goto bI
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = l7
	if l7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bI:
	if lY == 0 {
		goto gh
	}
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fC
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[85])))
	cz = Fn11250(m, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	dt = 1773
	if cz == fC {
		c3 = dt
		c4 = fC
		goto o
	}
	xh = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	xi = m.G28
	if xh != xi {
		du = -2147483647
		dv = dh
		goto an
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < l8 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = l8 + 1
gi:
	l9 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < l9 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = l9 + 1
gj:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fE
	fG = 2
	fH = b + 16
	ma = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < ma {
		du = fG
		dv = fH
		goto an
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mb
	if mb != 0 {
		du = fG
		dv = fH
		goto an
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	du = fG
	dv = fH
an:
	xj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xj
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xl
	xm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cA = Fn11261(m, xm, dv, du)
	a = m.M
	xn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, xn)
	a = m.M
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mc
	fI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	md = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < md {
		goto bJ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = me
	if me != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bJ:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mf
	if cA == mf {
		c3 = dt
		c4 = mc
		goto o
	}
	cB = 0
	Fn11302(m, cA, cB, cB, cB)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mg {
		goto gk
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mh
	if mh == 0 {
		m.Env.X_Py_Dealloc(m, cA)
		a = m.M
		au = dt
		av = 0
		aw = cB
		goto i
	}
gk:
	au = dt
	av = 0
	aw = cB
	goto i
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	mi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mi {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mi + 1
gl:
	mj = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[59])))
	fJ = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[93])))
	xp = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, xo, fJ, xp)
	a = m.M
	if cC == 0 {
		goto gm
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mk {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = mk + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	dw = cC
gp:
	mo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+52))
	mq = *(*int32)(unsafe.Add(a, uint32(mo)+56))
	if mq == 0 {
		goto bK
	}
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	if mr == 0 {
		goto bK
	}
	xt = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, f, dw)
	a = m.M
	aE = xt
bL:
	ms = 1775
	if aE != 0 {
		goto gq
	}
	mt = 0
	au = ms
	av = mt
	aw = mt
	goto i
gm:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto bM
	}
	xq = m.G17
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = m.Env.PyErr_GivenExceptionMatches(m, ml, xr)
	a = m.M
	if xs != 0 {
		goto gr
	}
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mm
	mn = mm
gs:
	au = 1775
	av = 0
	aw = mn
	goto i
bM:
	fK = Fn11271(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fK
	if fK != 0 {
		dw = fK
		goto gp
	}
	mn = 0
	goto gs
gr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
bK:
	if mp == 0 {
		goto gt
	}
	xu = *(*int32)(unsafe.Add(a, uint32(mp)+12))
	if xu != 0 {
		xv = Fn11423(m, f, dw)
		a = m.M
		aE = xv
		goto bL
	}
gt:
	xw = Fn11424(m, f, dw)
	a = m.M
	aE = xw
	goto bL
gq:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mu = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mu {
		goto bN
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = mv
	if mv != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bN:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	xx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xx
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[61])))
	k = m.Env.PyObject_VectorcallMethod(m, xz, b+16, int32(-2147483646), fM)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dx == fM {
		goto ao
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mw {
		goto ao
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mx
	if mx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	my = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < my {
		goto bO
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mz
	if mz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bO:
	S = 0
	if k == S {
		c3 = ms
		c4 = S
		goto o
	}
	mA = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[59])))
	fN = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[94])))
	xB = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, xA, fN, xB)
	a = m.M
	if cD == 0 {
		goto gu
	}
	mB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mB {
		ac = cD
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = mB + 1
	ac = cD
bP:
	mE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+52))
	mG = *(*int32)(unsafe.Add(a, uint32(mE)+56))
	if mG == 0 {
		goto bQ
	}
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	if mH == 0 {
		goto bQ
	}
	xF = m.T0[mH].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	F = xF
bR:
	mI = 1776
	if F != 0 {
		goto gv
	}
	X = mI
	Y = S
	Z = ac
f:
	rp = X
	rq = Y
	rr = Z
	rs = 0
gw:
	d7 = 0
	d8 = rp
	d9 = rq
	ea = rr
	eb = rs
ap:
	g3 = 0
	p = l3
	q = f
	r = d7
	J = d8
	s = k
	t = g3
	u = g3
	v = g3
	w = d9
	x = ea
	y = eb
	goto c
bS:
	X = 1776
	Y = S
	Z = 0
	goto f
gu:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto gx
	}
	xC = m.G17
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_GivenExceptionMatches(m, mC, xD)
	a = m.M
	if xE == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	mD = Fn11271(m, fN)
	a = m.M
	if mD == 0 {
		goto bS
	}
	ac = mD
	goto bP
bQ:
	if mF == 0 {
		goto gy
	}
	xG = *(*int32)(unsafe.Add(a, uint32(mF)+12))
	if xG != 0 {
		xH = Fn11423(m, f, ac)
		a = m.M
		F = xH
		goto bR
	}
gy:
	xI = Fn11424(m, f, ac)
	a = m.M
	F = xI
	goto bR
gv:
	mJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mJ {
		goto bT
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mK
	if mK != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bT:
	xJ = m.G23
	if F == xJ {
		goto bU
	}
	xK = m.G24
	if F == xK {
		goto bU
	}
	xL = m.G5
	if F != xL {
		goto gz
	}
bU:
	xM = m.G23
	mO = base.B2i32(F == xM)
gA:
	mP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mP {
		goto bV
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mQ
	if mQ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bV:
	if mO == 0 {
		goto aq
	}
	mR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mR {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mR + 1
gB:
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[94])))
	fO = Fn11250(m, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fO
	fP = 1777
	if fO == 0 {
		goto bW
	}
	mS = Fn11434(m, f, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mS
	if mS == 0 {
		goto bW
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < mT {
		goto bX
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mU
	if mU != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	xP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xP
	mV = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xQ
	cE = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	if cE == 0 {
		X = fP
		Y = S
		Z = e
		goto f
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mW {
		mX = cE
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = mW + 1
	xR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mX = xR
gC:
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[96])))
	dy = m.Env.PyObject_VectorcallMethod(m, xT, b+16, int32(-2147483646), mX)
	a = m.M
	Fn11230(m, e)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mY = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < mY {
		goto bY
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = mZ
	if mZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
bY:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	fS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m1 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m1 {
		goto bZ
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = m2
	if m2 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
bZ:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m3
	if dy == m3 {
		X = fP
		Y = S
		Z = m0
		goto f
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < m4 {
		goto aq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = m5
	if m5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aq:
	xU = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[97])))
	xV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(xV)+72))
	if m7 == 0 {
		goto gD
	}
	xW = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, c, m6)
	a = m.M
	am = xW
gE:
	dz = 1779
	if am == 0 {
		V = dz
		W = S
		goto e
	}
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[98])))
	fT = Fn11250(m, xZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fT
	if fT == 0 {
		c0 = am
		c1 = dz
		c2 = S
		goto p
	}
	m8 = Fn11495(m, am, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m8
	if m8 == 0 {
		c0 = am
		c1 = dz
		c2 = S
		goto p
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < m9 {
		goto b0
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = na
	if na != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b0:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nb = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nb {
		goto b1
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = nc
	if nc != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	x0 = m.G23
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x0 == bm {
		goto b2
	}
	x1 = m.G24
	if bm == x1 {
		goto b2
	}
	x2 = m.G5
	if bm != x2 {
		goto gF
	}
b2:
	x3 = m.G23
	dA = bm
	nf = base.B2i32(bm != x3)
gG:
	ng = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ng {
		goto b3
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nh
	if nh != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
b3:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	if nf != 0 {
		goto gH
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dB
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x6
	x7 = m.G60
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = Fn11261(m, x8, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x9
	ya = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, ya)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	ni = 1781
	nj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if nj == dB {
		V = ni
		W = cF
		goto e
	}
	dC = 0
	Fn11302(m, nj, dC, dC, dC)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nk = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nk {
		goto b4
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nl
	if nl != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
b4:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nm
	X = ni
	Y = nm
	Z = dC
	goto f
gz:
	mL = 0
	mM = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if mL <= mM {
		mO = mM
		goto gA
	}
	mN = 0
	d7 = F
	d8 = mI
	d9 = mN
	ea = mN
	eb = mL
	goto ap
bW:
	X = fP
	Y = S
	Z = e
	goto f
gD:
	xX = m.Env.PyObject_GetAttr(m, c, m6)
	a = m.M
	am = xX
	goto gE
e:
	X = V
	Y = W
	Z = 0
	goto f
p:
	ro = 0
	d7 = c0
	d8 = c1
	d9 = c2
	ea = ro
	eb = ro
	goto ap
gF:
	nd = 0
	ne = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	if ne < nd {
		V = dz
		W = nd
		goto e
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dA = x4
	nf = base.B2i32(ne == 0)
	goto gG
gH:
	yb = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[97])))
	yc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	no = *(*int32)(unsafe.Add(a, uint32(yc)+72))
	if no == 0 {
		goto gI
	}
	yd = m.T0[no].(func(*base.Module, int32, int32) int32)(m, c, nn)
	a = m.M
	fW = yd
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	dD = 1783
	if fW == 0 {
		V = dD
		W = cF
		goto e
	}
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[100])))
	fX = Fn11250(m, yg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	if fX == 0 {
		V = dD
		W = cF
		goto e
	}
	yh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = Fn11495(m, yh, fX)
	a = m.M
	if T == 0 {
		V = dD
		W = cF
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	np = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < np {
		goto b5
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = nq
	if nq != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nr = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nr {
		goto b6
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ns
	if ns != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	yi = m.G23
	if T == yi {
		goto b7
	}
	yj = m.G24
	if T == yj {
		goto b7
	}
	yk = m.G5
	if T != yk {
		goto gK
	}
b7:
	yl = m.G23
	nv = base.B2i32(T == yl)
gL:
	nw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nw {
		goto b8
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nx
	if nx != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b8:
	if nv == 0 {
		goto gM
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yn
	yo = m.G60
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	cH = Fn11261(m, yp, b+20, -2147483647)
	a = m.M
	yq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	f0 = 1785
	if cH == cG {
		V = f0
		W = cG
		goto e
	}
	cI = 0
	Fn11302(m, cH, cI, cI, cI)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ny {
		goto b9
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nz
	if nz != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	X = f0
	Y = 0
	Z = cI
	goto f
gI:
	ye = m.Env.PyObject_GetAttr(m, c, nn)
	a = m.M
	fW = ye
	goto gJ
gK:
	nt = 0
	nu = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if nu < nt {
		c0 = T
		c1 = dD
		c2 = nt
		goto p
	}
	nv = nu
	goto gL
b9:
	X = f0
	Y = 0
	Z = cI
	goto f
gM:
	cJ = 0
	cK = 1787
	yr = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[102])))
	bn = Fn11250(m, ys)
	a = m.M
	if bn == cJ {
		V = cK
		W = cJ
		goto e
	}
	nA = Fn11434(m, f, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nA
	if nA == 0 {
		c0 = bn
		c1 = cK
		c2 = cJ
		goto p
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nB {
		goto ca
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nC
	if nC != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ca:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[103])))
	bo = Fn11250(m, yu)
	a = m.M
	if bo == 0 {
		V = cK
		W = cJ
		goto e
	}
	yv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nD = Fn11495(m, yv, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nD
	if nD == 0 {
		c0 = bo
		c1 = cK
		c2 = cJ
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nE = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nE {
		goto cb
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = nF
	if nF != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nG {
		goto cc
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nH
	if nH != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cc:
	yw = m.G23
	bp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if yw == bp {
		goto cd
	}
	yx = m.G24
	if bp == yx {
		goto cd
	}
	yy = m.G5
	if bp != yy {
		goto gN
	}
cd:
	yz = m.G23
	dE = bp
	nK = base.B2i32(bp != yz)
gO:
	nL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nL {
		goto ce
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nM
	if nM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if nK != 0 {
		goto gP
	}
	if 1073741823 < dF {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dF + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	nN = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yB
	nO = 0
	yC = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[105])))
	yD = m.Env.PyObject_VectorcallMethod(m, yC, b+16, int32(-2147483646), nO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yD
	Fn11230(m, k)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if nP != 0 {
		Q = nP
		goto cf
	}
	X = 1789
	Y = 0
	Z = nO
	goto f
gN:
	nI = 0
	nJ = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if nJ < nI {
		V = cK
		W = nI
		goto e
	}
	yA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dE = yA
	nK = base.B2i32(nJ == 0)
	goto gO
cf:
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n9
	yT = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[106])))
	yU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if ob == n9 {
		goto gR
	}
	yV = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, c, oa)
	a = m.M
	dH = yV
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	oc = 1793
	if dH == 0 {
		d4 = oc
		goto B
	}
	od = 0
	oe = Fn11460(m, Q, dH)
	a = m.M
	if oe < od {
		cY = oc
		cZ = od
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	of = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < of {
		goto cg
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = og
	if og != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
cg:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	if oe == aF {
		goto gT
	}
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = oh
	f6 = 1794
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[85])))
	G = Fn11250(m, yY)
	a = m.M
	if G == oh {
		ri = f6
		goto ch
	}
	yZ = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[106])))
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(y0)+72))
	if oj == 0 {
		goto gU
	}
	y1 = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, c, oi)
	a = m.M
	aG = y1
gV:
	if aG != 0 {
		goto gW
	}
	ok = 0
	aT = G
	aU = 1796
	aV = ok
	aW = ok
	aX = aF
k:
	rn = 0
	p = l3
	q = f
	r = aT
	J = aU
	s = k
	t = Q
	u = rn
	v = rn
	w = aV
	x = aW
	y = aX
	goto c
gP:
	if 1073741823 < dF {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dF + 1
gX:
	yE = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[107])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	yF = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(yF)+72))
	if nR == 0 {
		goto gY
	}
	yG = m.T0[nR].(func(*base.Module, int32, int32) int32)(m, f2, nQ)
	a = m.M
	n = yG
gZ:
	nS = 1791
	if n != 0 {
		goto g0
	}
	nT = 0
	nW = nT
	nX = nT
g1:
	d7 = k
	d8 = nS
	d9 = nW
	ea = nX
	eb = 0
	goto ap
gY:
	yH = m.Env.PyObject_GetAttr(m, f2, nQ)
	a = m.M
	n = yH
	goto gZ
ci:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if nY != 0 {
		goto g2
	}
	if 1073741823 < dG {
		goto cj
	}
	nZ = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nZ
	if nZ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cj:
	yM = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[108])))
	n0 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < n0 {
		n1 = f3
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = n0 + 1
	yN = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[108])))
	n1 = yO
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	yP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yP
	n4 = 0
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[105])))
	yS = m.Env.PyObject_VectorcallMethod(m, yR, b+16, int32(-2147483646), n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yS
	Fn11230(m, k)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < n5 {
		goto ck
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = n6
	if n6 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n7 != 0 {
		Q = n7
		goto cf
	}
	n8 = 0
	rp = nS
	rq = n8
	rr = n8
	rs = n4
	goto gw
g0:
	yI = m.G23
	if n == yI {
		goto cl
	}
	yJ = m.G24
	if n == yJ {
		goto cl
	}
	yK = m.G5
	if n != yK {
		goto g4
	}
cl:
	yL = m.G23
	nY = base.B2i32(n == yL)
	goto ci
g4:
	nU = 0
	nV = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if nU <= nV {
		nY = nV
		goto ci
	}
	nW = nU
	nX = n
	goto g1
g2:
	if 1073741823 < dG {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	n2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < n2 {
		goto ar
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = n3
	if n3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto ar
gR:
	yW = m.Env.PyObject_GetAttr(m, c, oa)
	a = m.M
	dH = yW
	goto gS
as:
	aT = 0
	aU = gZ
	aV = g0
	aW = g1
	aX = g2
	goto k
cm:
	gZ = rk
	g0 = rl
	g1 = rm
	g2 = 0
	goto as
C:
	rk = d5
	rl = 0
	rm = d6
	goto cm
B:
	d5 = d4
	d6 = 0
	goto C
ch:
	rj = 0
	gZ = ri
	g0 = rj
	g1 = rj
	g2 = aF
	goto as
cn:
	aT = G
	aU = 1796
	aV = 0
	aW = aG
	aX = aF
	goto k
co:
	aT = G
	aU = 1796
	aV = ad
	aW = 0
	aX = aF
	goto k
q:
	rk = cY
	rl = cZ
	rm = 0
	goto cm
gT:
	zl = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[109])))
	zm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(zm)+72))
	if oL == 0 {
		goto g6
	}
	zn = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, c, oK)
	a = m.M
	aI = zn
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	if aI != 0 {
		goto g8
	}
	ri = 1798
	goto ch
gU:
	y2 = m.Env.PyObject_GetAttr(m, c, oi)
	a = m.M
	aG = y2
	goto gV
gW:
	y3 = m.G1
	dI = m.Env.PyObject_Repr(m, aG)
	a = m.M
	if dI == 0 {
		goto cn
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[110])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	y6 = m.G11
	if y5 == y6 {
		ad = dI
		goto g9
	}
	ol = Fn11487(m, dI, y4)
	a = m.M
	if ol == 0 {
		goto cn
	}
	ad = ol
g9:
	om = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < om {
		goto cp
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = on
	if on != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cp:
	y7 = m.G1
	dJ = m.Env.PyObject_Repr(m, k)
	a = m.M
	if dJ == 0 {
		goto co
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[110])))
	y9 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	za = m.G11
	if y9 == za {
		an = dJ
		goto ha
	}
	oo = Fn11487(m, dJ, y8)
	a = m.M
	if oo == 0 {
		goto co
	}
	an = oo
ha:
	f7 = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = zc
	zd = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	op = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ze = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	zf = *(*int32)(unsafe.Add(a, uint32(an)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(an)+16))
	or = 25
	os = 31
	ot = 2
	ou = 7
	bq = Fn11488(m, b+16, 5, ze+zf+43, oq<<(uint(or)%32)>>(uint(os)%32)+int32(uint32(oq)>>(uint(ot)%32))&ou|(op<<(uint(or)%32)>>(uint(os)%32)+int32(uint32(op)>>(uint(ot)%32))&ou))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	if bq == 0 {
		aT = G
		aU = 1795
		aV = ad
		aW = an
		aX = aF
		goto k
	}
	ov = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ov {
		goto cq
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ow
	if ow != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cq:
	ox = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ox {
		goto cr
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oy
	if oy != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cr:
	zg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	zh = m.G28
	if zg == zh {
		goto hb
	}
	aH = G
	dK = -2147483647
	dL = b + 44
at:
	zi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = zi
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	zj = Fn11261(m, aH, dL, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, zk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oD {
		goto cs
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = oE
	if oE != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < oF {
		goto ct
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oG
	if oG != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ct:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if oH == 0 {
		d4 = f6
		goto B
	}
	dM = 0
	Fn11302(m, oH, dM, dM, dM)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oI = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < oI {
		goto cu
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = oJ
	if oJ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d5 = f6
	d6 = dM
	goto C
hb:
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	cL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < oz {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = oz + 1
hc:
	oA = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < oA {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = oA + 1
hd:
	f9 = 2
	ga = b + 40
	oB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oB {
		aH = cL
		dK = f9
		dL = ga
		goto at
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oC
	if oC != 0 {
		aH = cL
		dK = f9
		dL = ga
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aH = cL
	dK = f9
	dL = ga
	goto at
g6:
	zo = m.Env.PyObject_GetAttr(m, c, oK)
	a = m.M
	aI = zo
	goto g7
g8:
	oM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < oM {
		goto cv
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = oN
	if oN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cv:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oO
	zp = m.G5
	if aI == zp {
		aq = oO
		goto r
	}
	oP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oP {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = oP + 1
he:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[114])))
	zs = m.Env.PyObject_VectorcallMethod(m, zr, b+16, int32(-2147483647), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zs
	Fn11230(m, e)
	a = m.M
	cN = 1799
	zt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if zt == cM {
		cY = cN
		cZ = cM
		goto q
	}
	zu = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[115])))
	zv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(zv)+72))
	if oR == 0 {
		goto hf
	}
	zw = m.T0[oR].(func(*base.Module, int32, int32) int32)(m, c, oQ)
	a = m.M
	aJ = zw
hg:
	if aJ == 0 {
		cY = cN
		cZ = cM
		goto q
	}
	gc = 0
	zy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	br = Fn11452(m, zy, aJ, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	if br == gc {
		d1 = aJ
		d2 = cN
		d3 = gc
		goto D
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oS = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oS {
		goto cw
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = oT
	if oT != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oU {
		goto cx
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oV
	if oV != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cx:
	zz = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[109])))
	zA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(zA)+72))
	if oX == 0 {
		goto hh
	}
	zB = m.T0[oX].(func(*base.Module, int32, int32) int32)(m, c, oW)
	a = m.M
	aK = zB
hi:
	if aK == 0 {
		d4 = cN
		goto B
	}
	oY = 0
	oZ = Fn11462(m, br, aK)
	a = m.M
	if oZ < oY {
		d1 = aK
		d2 = cN
		d3 = oY
		goto D
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < o0 {
		goto cy
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = o1
	if o1 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cy:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < o3 {
		goto cz
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = o4
	if o4 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cz:
	if oZ == 0 {
		aq = o2
		goto r
	}
	zD = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[109])))
	zE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(zE)+72))
	if o6 == 0 {
		goto hj
	}
	zF = m.T0[o6].(func(*base.Module, int32, int32) int32)(m, c, o5)
	a = m.M
	ao = zF
hk:
	ge = 0
	gf = 1800
	if ao == ge {
		cY = gf
		cZ = ge
		goto q
	}
	zH = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[73])))
	zI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(zI)+72))
	if o8 == 0 {
		goto hl
	}
	zJ = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, c, o7)
	a = m.M
	aL = zJ
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL == 0 {
		d1 = ao
		d2 = gf
		d3 = ge
		goto D
	}
	o9 = 0
	pa = Fn11426(m, ao, aL)
	a = m.M
	if pa < o9 {
		d1 = ao
		d2 = gf
		d3 = o9
		goto D
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pb {
		goto cA
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pc
	if pc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cA:
	pd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < pd {
		goto cB
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = pe
	if pe != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cB:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	if pa == gg {
		goto hn
	}
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[116])))
	dN = 0
	o = Fn11248(m, zM, dN, dN, dN, dN)
	a = m.M
	if o != 0 {
		goto ho
	}
	d5 = 1801
	d6 = gg
	goto C
D:
	rh = 0
	aT = d1
	aU = d2
	aV = d3
	aW = rh
	aX = rh
	goto k
au:
	rg = 0
	p = l3
	q = f
	r = o
	J = gW
	s = k
	t = Q
	u = o
	v = rg
	w = gX
	x = gY
	y = rg
	goto c
av:
	gW = pi
	gX = gV
	gY = 0
	goto au
cC:
	gW = gp
	gX = 0
	gY = gq
	goto au
aw:
	gZ = 1808
	g0 = dQ
	g1 = 0
	g2 = U
	goto as
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	qh = 0
	if aO == qh {
		goto cE
	}
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[117])))
	bt = Fn11250(m, AD)
	a = m.M
	if bt == 0 {
		goto cE
	}
	qi = Fn11495(m, aO, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qi
	if qi != 0 {
		goto hp
	}
	rd = 0
	re = bt
hq:
	rf = 0
	p = l3
	q = f
	r = rf
	J = 1812
	s = k
	t = Q
	u = aq
	v = rf
	w = qh
	x = rd
	y = re
	goto c
hr:
	AB = m.Env.PyObject_GetAttr(m, c, pT)
	a = m.M
	aO = AB
	goto cD
hn:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dQ
	gu = 1807
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[85])))
	U = Fn11250(m, Ak)
	a = m.M
	if U == dQ {
		cY = gu
		cZ = dQ
		goto q
	}
	Al = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[106])))
	Am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if pW == 0 {
		goto hs
	}
	An = m.T0[pW].(func(*base.Module, int32, int32) int32)(m, c, pV)
	a = m.M
	dR = An
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	if dR == 0 {
		goto aw
	}
	Ap = m.G1
	dS = m.Env.PyObject_Repr(m, dR)
	a = m.M
	if dS == 0 {
		goto aw
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[110])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	As = m.G11
	if Ar == As {
		ar = dS
		goto hu
	}
	pX = Fn11487(m, dS, Aq)
	a = m.M
	if pX == 0 {
		goto aw
	}
	ar = pX
hu:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pY = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < pY {
		goto cF
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = pZ
	if pZ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cF:
	p0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p0
	p1 = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = At
	Au = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	p2 = 40
	Av = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	p4 = Fn11488(m, b+p2, 3, Av+p2, p3<<25>>31+int32(uint32(p3)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p4
	if p4 != 0 {
		goto hv
	}
	aT = ar
	aU = 1808
	aV = p0
	aW = 0
	aX = U
	goto k
r:
	Ag = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[97])))
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(Ah)+72))
	if pU == 0 {
		goto hr
	}
	Ai = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, c, pT)
	a = m.M
	aO = Ai
	goto cD
hf:
	zx = m.Env.PyObject_GetAttr(m, c, oQ)
	a = m.M
	aJ = zx
	goto hg
hh:
	zC = m.Env.PyObject_GetAttr(m, c, oW)
	a = m.M
	aK = zC
	goto hi
hj:
	zG = m.Env.PyObject_GetAttr(m, c, o5)
	a = m.M
	ao = zG
	goto hk
hl:
	zK = m.Env.PyObject_GetAttr(m, c, o7)
	a = m.M
	aL = zK
	goto hm
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pf {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = pf + 1
hw:
	zN = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[106])))
	zO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if ph == 0 {
		goto hx
	}
	zP = m.T0[ph].(func(*base.Module, int32, int32) int32)(m, c, pg)
	a = m.M
	dO = zP
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	gh = 0
	pi = 1803
	if dO == gh {
		gV = gh
		goto av
	}
	zR = m.G1
	dP = m.Env.PyObject_Repr(m, dO)
	a = m.M
	if dP != 0 {
		goto hz
	}
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gi
	gW = pi
	gX = gi
	gY = gi
	goto au
hx:
	zQ = m.Env.PyObject_GetAttr(m, c, pg)
	a = m.M
	dO = zQ
	goto hy
hz:
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[110])))
	zT = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	zU = m.G11
	if zT != zU {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
hB:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < pk {
		goto cG
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = pl
	if pl != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cG:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gl
	pm = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zW
	pn = 40
	zX = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	po = *(*int32)(unsafe.Add(a, uint32(gl)+16))
	pp = Fn11488(m, b+pn, 3, zX+pn, po<<25>>31+int32(uint32(po)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pp
	if pp == gk {
		gV = gk
		goto av
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pq = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < pq {
		goto cH
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = pr
	if pr != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cH:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gn
	gp = 1805
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[120])))
	ap = Fn11250(m, zZ)
	a = m.M
	if ap != 0 {
		goto hC
	}
	ps = 0
	pv = ps
	pw = ps
hD:
	p = l3
	q = f
	r = o
	J = gp
	s = k
	t = Q
	u = o
	v = gn
	w = pv
	x = pw
	y = 0
	goto c
hA:
	pj = Fn11487(m, dP, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pj
	if pj == 0 {
		gV = gh
		goto av
	}
	goto hB
hE:
	px = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < px {
		goto cI
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = py
	if py != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	pz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pz {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pz + 1
hF:
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[121])))
	cO = Fn11250(m, z5)
	a = m.M
	if cO != 0 {
		goto hG
	}
	p = l3
	q = f
	r = o
	J = gp
	s = k
	t = Q
	u = o
	v = gn
	w = 0
	x = D
	y = D
	goto c
hC:
	z0 = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[122])))
	z1 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(z1)+72))
	if pu == 0 {
		goto hH
	}
	z2 = m.T0[pu].(func(*base.Module, int32, int32) int32)(m, ap, pt)
	a = m.M
	D = z2
hI:
	if D != 0 {
		goto hE
	}
	pv = ap
	pw = 0
	goto hD
hH:
	z3 = m.Env.PyObject_GetAttr(m, ap, pt)
	a = m.M
	D = z3
	goto hI
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	z8 = m.Env.PyObject_VectorcallMethod(m, z7, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z8
	pA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pA {
		goto cJ
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pB
	if pB != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cJ:
	pC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pC {
		goto cK
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = pD
	if pD != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cK:
	pE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pE {
		goto cL
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pF
	if pF != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cL:
	gq = 0
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z9 == gq {
		goto cC
	}
	aM = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aM == 0 {
		goto cC
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = Aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Ab
	Ac = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	if cP != 0 {
		goto hJ
	}
	pO = o
	pP = aM
hK:
	pQ = 0
	p = l3
	q = f
	r = pO
	J = 1802
	s = k
	t = Q
	u = o
	v = pQ
	w = pQ
	x = gq
	y = pP
	goto c
hL:
	pR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pR {
		aq = o
		goto r
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pS
	if pS != 0 {
		aq = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aq = o
	goto r
hJ:
	pG = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pG {
		pH = cP
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = pG + 1
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pH = Ad
hM:
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[125])))
	cQ = m.Env.PyObject_VectorcallMethod(m, Af, b+16, int32(-2147483646), pH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	Fn11230(m, o)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pI = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pI {
		goto cM
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pJ
	if pJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	pK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pK {
		goto cN
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pL
	if pL != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cN:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pM = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pM {
		goto cO
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = pN
	if pN != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cO:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gt
	if cQ != 0 {
		goto hL
	}
	pO = gt
	pP = gt
	goto hK
hs:
	Ao = m.Env.PyObject_GetAttr(m, c, pV)
	a = m.M
	dR = Ao
	goto ht
hv:
	p5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < p5 {
		goto cP
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = p6
	if p6 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cP:
	Aw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Ax = m.G28
	if Aw == Ax {
		goto hN
	}
	aN = U
	dT = -2147483647
	dU = dh
ax:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Az
	bs = Fn11261(m, aN, dU, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	AA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, AA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qb = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < qb {
		goto cQ
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = qc
	if qc != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qd {
		goto cR
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qe
	if qe != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cR:
	if bs == 0 {
		d4 = gu
		goto B
	}
	dV = 0
	Fn11302(m, bs, dV, dV, dV)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qf {
		goto cS
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qg
	if qg != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d5 = gu
	d6 = dV
	goto C
hN:
	gw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gw
	cR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	p7 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < p7 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = p7 + 1
hO:
	p8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < p8 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = p8 + 1
hP:
	gx = 2
	gy = b + 16
	p9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < p9 {
		aN = cR
		dT = gx
		dU = gy
		goto ax
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = qa
	if qa != 0 {
		aN = cR
		dT = gx
		dU = gy
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aN = cR
	dT = gx
	dU = gy
	goto ax
cE:
	rc = 0
	rd = rc
	re = rc
	goto hq
hp:
	qj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qj {
		goto cT
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qk
	if qk != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ql = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ql {
		goto cU
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qm
	if qm != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cU:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	AE = m.G23
	if as == AE {
		goto cV
	}
	AF = m.G24
	if as == AF {
		goto cV
	}
	AG = m.G5
	if as != AG {
		goto hQ
	}
cV:
	AH = m.G23
	qp = base.B2i32(as == AH)
hR:
	if qp == 0 {
		goto hS
	}
	if h4 == 0 {
		goto hT
	}
	AI = m.G23
	qv = base.B2i32(l3 == AI)
hU:
	if qv == 0 {
		goto hV
	}
	l = l3
hW:
	AS = m.G5
	AT = m.G24
	AU = m.G23
	qA = base.B2i32(l == AU) | (base.B2i32(l == AT) | base.B2i32(l == AS))
	if qA != 1 {
		goto hX
	}
	AV = m.G23
	qD = base.B2i32(l == AV)
hY:
	if qD == 0 {
		goto cW
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+87)))
	if AW&8 != 0 {
		goto cW
	}
	AX = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[126])))
	AY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(AY)+72))
	if qF == 0 {
		goto hZ
	}
	AZ = m.T0[qF].(func(*base.Module, int32, int32) int32)(m, dX, qE)
	a = m.M
	ae = AZ
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	gB = 0
	bu = 1817
	if ae == gB {
		aP = bu
		aQ = l
		aR = gB
		goto j
	}
	A1 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[127])))
	A2 = m.G5
	if gC == A2 {
		goto h1
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	A3 = *(*int32)(unsafe.Add(a, uint32(qG)+84))
	A4 = m.G11
	if qG == A4 {
		goto cX
	}
	if A3&268435456 == 0 {
		goto cX
	}
h1:
	A5 = m.Env.PyNumber_Remainder(m, gC, ae)
	a = m.M
	gD = A5
h2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gD
	if gD == 0 {
		aP = bu
		aQ = l
		aR = gB
		goto j
	}
	qH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qH {
		goto cY
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qI
	if qI != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cY:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gE
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A7
	A8 = m.G15
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	qJ = Fn11261(m, A9, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qJ
	gF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qK = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < qK {
		gG = qJ
		goto h3
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = qL
	if qL != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
h4:
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gG = Ba
h3:
	qM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qM
	if gG == qM {
		aP = bu
		aQ = l
		aR = gE
		goto j
	}
	bv = 0
	Fn11302(m, gG, bv, bv, bv)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qN = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qN {
		bz = bu
		aS = bv
		goto s
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = qO
	if qO != 0 {
		bz = bu
		aS = bv
		goto s
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	bz = bu
	aS = bv
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	cU = bz
	cV = l
	cW = 0
	cX = aS
E:
	rb = 0
	p = cV
	q = f
	r = rb
	J = cU
	s = k
	t = Q
	u = aq
	v = as
	w = cW
	x = cX
	y = rb
	goto c
ay:
	gU = 0
	p = l3
	q = f
	r = gU
	J = gS
	s = k
	t = Q
	u = aq
	v = as
	w = gU
	x = gT
	y = gU
	goto c
hQ:
	qn = 0
	qo = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if qn <= qo {
		qp = qo
		goto hR
	}
	gS = 1813
	gT = qn
	goto ay
h5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn11254(m, di, bh, fa, bi)
	a = m.M
	hj = c
	hk = ra
	hl = at
	hm = f
	hn = d
	ho = e
	hp = k
	hq = Q
	hr = aq
	hs = as
	goto do
j:
	cU = aP
	cV = aQ
	cW = aR
	cX = 0
	goto E
F:
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[128])))
	q0 = Fn11250(m, Bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q0
	gK = 0
	gL = 1824
	if q0 == gK {
		aP = gL
		aQ = at
		aR = gK
		goto j
	}
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[129])))
	by = m.Env.PyNumber_Add(m, l2, Bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	if by == 0 {
		aP = gL
		aQ = at
		aR = gK
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Br = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	Bs = m.G28
	if Br == Bs {
		goto h6
	}
	cT = 0
	dZ = -2147483643
	d0 = b + 16 | 4
az:
	Bt = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Bt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = by
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Bv = Fn11261(m, Bu, d0, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bv
	Fn11230(m, cT)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < q5 {
		goto cZ
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = q6
	if q6 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cZ:
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q7
	gR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < q8 {
		goto c0
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = q9
	if q9 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ra = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ra != 0 {
		goto h5
	}
	aP = gL
	aQ = at
	aR = q7
	goto j
hS:
	AJ = m.G5
	qs = *(*int32)(unsafe.Add(a, uint32(AJ)))
	if 1073741823 < qs {
		goto h7
	}
	AK = m.G5
	*(*int32)(unsafe.Add(a, uint32(AK))) = qs + 1
h7:
	qt = *(*int32)(unsafe.Add(a, uint32(l3)))
	AL = m.G5
	if 1073741823 < qt {
		at = AL
		goto F
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = qu
	AM = m.G5
	if qu != 0 {
		at = AM
		goto F
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	AN = m.G5
	at = AN
	goto F
hT:
	qq = 0
	qr = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if qq <= qr {
		qv = qr
		goto hU
	}
	gS = 1814
	gT = qq
	goto ay
hV:
	AO = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[130])))
	gA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	AP = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(AP)+72))
	if qx == 0 {
		goto h8
	}
	AQ = m.T0[qx].(func(*base.Module, int32, int32) int32)(m, gA, qw)
	a = m.M
	dW = AQ
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	if dW != 0 {
		goto ia
	}
	gS = 1815
	gT = 0
	goto ay
h8:
	AR = m.Env.PyObject_GetAttr(m, gA, qw)
	a = m.M
	dW = AR
	goto h9
ia:
	qy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < qy {
		goto c1
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = qz
	if qz != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = dW
	goto hW
hX:
	qB = 0
	qC = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if qB <= qC {
		qD = qC
		goto hY
	}
	cU = 1816
	cV = l
	cW = 0
	cX = qB
	goto E
cW:
	if qA == 0 {
		goto ib
	}
	Bb = m.G23
	qR = base.B2i32(l == Bb)
ic:
	if qR != 0 {
		at = l
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Bc = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[131])))
	Bd = m.G5
	if gI == Bd {
		goto id
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(qS)+84))
	Bf = m.G11
	if qS == Bf {
		goto c2
	}
	if Be&268435456 == 0 {
		goto c2
	}
id:
	Bg = m.Env.PyNumber_Remainder(m, gI, l1)
	a = m.M
	bw = Bg
ie:
	if bw != 0 {
		goto ig
	}
	qT = 0
	cU = 1820
	cV = l
	cW = qT
	cX = qT
	goto E
hZ:
	A0 = m.Env.PyObject_GetAttr(m, dX, qE)
	a = m.M
	ae = A0
	goto h0
cX:
	A6 = m.Env.PyUnicode_Format(m, gC, ae)
	a = m.M
	gD = A6
	goto h2
ib:
	qP = 0
	qQ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if qP <= qQ {
		qR = qQ
		goto ic
	}
	cU = 1818
	cV = l
	cW = 0
	cX = qP
	goto E
c2:
	Bh = m.Env.PyUnicode_Format(m, gI, l1)
	a = m.M
	bw = Bh
	goto ie
ig:
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Bi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	Bj = m.G6
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	Bl = Fn11261(m, Bk, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bl
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, Bm)
	a = m.M
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qV {
		goto c3
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qW
	if qW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c3:
	dY = 1819
	qX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if qX == 0 {
		aP = dY
		aQ = l
		aR = qU
		goto j
	}
	bx = 0
	Fn11302(m, qX, bx, bx, bx)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qY = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qY {
		bz = dY
		aS = bx
		goto s
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qZ
	if qZ != 0 {
		bz = dY
		aS = bx
		goto s
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	bz = dY
	aS = bx
	goto s
h6:
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	q1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < q1 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = q1 + 1
ih:
	q2 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < q2 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = q2 + 1
ii:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gN
	gP = 6
	gQ = b + 16
	q3 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < q3 {
		cT = cS
		dZ = gP
		d0 = gQ
		goto az
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = q4
	if q4 != 0 {
		cT = cS
		dZ = gP
		d0 = gQ
		goto az
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	cT = cS
	dZ = gP
	d0 = gQ
	goto az
dA:
	rW = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rW {
		goto c4
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rX
	if rX != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
c4:
	rY = m.Env.PyThreadState_Get(m)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eh == 0 {
		goto c5
	}
	By = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	if By == bC {
		goto c5
	}
	Bz = m.Env.PyException_SetTraceback(m, eh, bC)
	a = m.M
c5:
	ei = *(*int32)(unsafe.Add(a, uint32(rY)+88))
	*(*int32)(unsafe.Add(a, uint32(rY)+88)) = eh
	if ei == 0 {
		goto aA
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rZ {
		goto aA
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = r0
	if r0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aA:
	if eg == 0 {
		goto aB
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < r1 {
		goto aB
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = r2
	if r2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aB:
	if bC == 0 {
		goto aC
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < r3 {
		goto aC
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = r4
	if r4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aC:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	c6 = 1827
	goto dB
}
func Fn11607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cf = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[132])))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[133])))
	if hz < 1 {
		goto ag
	}
	tA = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if tA != 12 {
		goto ag
	}
	hA = m.G1
	hB = hz + -1
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[133]))) = hB
	ba = *(*int32)(unsafe.Add(a, uint32(hA+960804+hB<<2)+uint32(_consts[134])))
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
	tD = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[59])))
	dP = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[66])))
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
	hY = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[135])))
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
	Fn11252(m, te+33272, x, te+2891)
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
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[68])))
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
	tF = m.G17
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
	dQ = Fn11271(m, dP)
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
	tP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[59])))
	dT = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[120])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[122])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[136])))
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
	ig = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[137])))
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
	uy = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[59])))
	d9 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[120])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[122])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[138])))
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
	uL = m.G23
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uL == aI {
		goto as
	}
	uM = m.G24
	if aI == uM {
		goto as
	}
	uN = m.G5
	if aI != uN {
		goto dF
	}
as:
	uO = m.G23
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
	vM = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[59])))
	eu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[120])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[122])))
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
	tR = m.G17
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
	dU = Fn11271(m, dT)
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
	t4 = m.G11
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
	io = Fn11425(m, ue)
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
	ug = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[59])))
	d2 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[120])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[122])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[136])))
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
	ui = m.G17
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
	d3 = Fn11271(m, d2)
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
	uv = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[139])))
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
	uA = m.G17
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
	ea = Fn11271(m, d9)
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
	uQ = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[59])))
	eg = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[120])))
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
	jf = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[122])))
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
	jk = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[138])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[137])))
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
	uS = m.G17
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
	eh = Fn11271(m, eg)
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
	u5 = m.G11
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
	jw = Fn11425(m, vf)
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
	vh = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[59])))
	eo = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[120])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[122])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[138])))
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
	vu = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[59])))
	es = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[120])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[122])))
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
	jX = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[136])))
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
	vj = m.G17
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
	ep = Fn11271(m, eo)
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
	vw = m.G17
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_GivenExceptionMatches(m, jR, vx)
	a = m.M
	if vy == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	jS = Fn11271(m, es)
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
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[139])))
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
	vO = m.G17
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
	ev = Fn11271(m, eu)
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
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[140])))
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
	vY = m.G29
	if kq == vY {
		goto eW
	}
	vZ = m.G12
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
	kP = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[141])))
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
	wj = m.G23
	if Y == wj {
		goto a4
	}
	wk = m.G24
	if Y == wk {
		goto a4
	}
	wl = m.G5
	if Y != wl {
		goto e3
	}
a4:
	wm = m.G23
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
	wo = m.G23
	if h == wo {
		goto a7
	}
	wp = m.G24
	if h == wp {
		goto a7
	}
	wq = m.G5
	if h != wq {
		goto e5
	}
a7:
	wr = m.G23
	kY = base.B2i32(h == wr)
e6:
	if kY != 0 {
		goto e7
	}
	ws = m.G23
	if f == ws {
		goto a8
	}
	wt = m.G24
	if f == wt {
		goto a8
	}
	wu = m.G5
	if f != wu {
		goto e8
	}
a8:
	wv = m.G23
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
	Dt = Fn11413(m)
	a = m.M
	if Dt != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hk
	Du = m.G1
	Dv = m.G35
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	Dx = m.Env.PyErr_Format(m, Dw, Du+44210, b+32)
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
	hk = wa + 21592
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
	v3 = m.G35
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+102482, b)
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
	kz = 21592
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ky + kz
	v6 = m.G35
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, ky+44210, b+16)
	a = m.M
	ar = an
	as = eD
	goto e
fh:
	kz = 102944
	goto fi
fc:
	wb = m.G1
	aM = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aM == 0 {
		hj = eJ
		hk = wb + 102944
		hl = 1
		goto T
	}
	kI = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kI
	wc = m.G1
	if kI == 0 {
		hj = aM
		hk = wc + 21592
		hl = 2
		goto T
	}
	kJ = 0
	wd = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	we = Fn11412(m, wd, 3)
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
	k5 = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[141])))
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
	wA = m.G23
	if Z == wA {
		goto bb
	}
	wB = m.G24
	if Z == wB {
		goto bb
	}
	wC = m.G5
	if Z != wC {
		goto fl
	}
bb:
	wD = m.G23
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
	wF = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[59])))
	eK = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[120])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[122])))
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
	lk = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[142])))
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
	wS = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[59])))
	eR = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[120])))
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
	lt = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[122])))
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
	ly = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[136])))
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
	xa = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[59])))
	eZ = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[120])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[122])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[143])))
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
	xn = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[59])))
	e6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[120])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[122])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[142])))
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
	ff = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[144])))
	ml = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ml {
		mm = ff
		bv = fe
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = ml + 1
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[144])))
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
	xG = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[59])))
	fg = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[120])))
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
	mr = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[122])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[136])))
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
	wH = m.G17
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
	eL = Fn11271(m, eK)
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
	wU = m.G17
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
	eS = Fn11271(m, eR)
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
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[145])))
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
	xc = m.G17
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
	e0 = Fn11271(m, eZ)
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
	xp = m.G17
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
	e7 = Fn11271(m, e6)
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
	xI = m.G17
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
	fh = Fn11271(m, fg)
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
	xT = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[59])))
	fl = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[120])))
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
	mH = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[122])))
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
	mM = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[136])))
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
	xV = m.G17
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
	fm = Fn11271(m, fl)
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
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[145])))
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
	mU = Fn11608(m, d, aO)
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
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[146])))
	mY = 0
	yd = m.Env.PyObject_VectorcallMethod(m, yc, b+40, int32(-2147483646), mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yd
	ye = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11230(m, ye)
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
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[120])))
	by = Fn11250(m, yg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	cG = 1942
	if by == cF {
		dq = cF
		dr = cG
		goto t
	}
	yh = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[122])))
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
	na = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[136])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[147])))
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
	y2 = m.G23
	if o == y2 {
		goto bR
	}
	y3 = m.G24
	if o == y3 {
		goto bR
	}
	y4 = m.G5
	if o != y4 {
		goto gn
	}
bR:
	y5 = m.G23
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
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[148])))
	y9 = m.Env.PyObject_VectorcallMethod(m, y8, b+40, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, za)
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
	zb = m.G23
	if av == zb {
		goto bT
	}
	zc = m.G24
	if av == zc {
		goto bT
	}
	zd = m.G5
	if av != zd {
		goto gr
	}
bT:
	ze = m.G23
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
	n6 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[141])))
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
	yr = m.G11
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
	no = Fn11425(m, yB)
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
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[120])))
	bB = Fn11250(m, yE)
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
	nt = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[122])))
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
	ny = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[136])))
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
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[149])))
	yR = m.Env.PyObject_VectorcallMethod(m, yQ, b+40, int32(-2147483645), cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yR
	yS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, yS)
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
	nG = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[141])))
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
	yX = m.G23
	if ae == yX {
		goto b3
	}
	yY = m.G24
	if ae == yY {
		goto b3
	}
	yZ = m.G5
	if ae != yZ {
		goto gW
	}
b3:
	y0 = m.G23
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
	nO = Fn11460(m, ad, I)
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
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[120])))
	bE = Fn11250(m, zw)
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
	on = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[122])))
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
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[146])))
	ot = 0
	zE = m.Env.PyObject_VectorcallMethod(m, zD, b+40, int32(-2147483645), ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zE
	zF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, zF)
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
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[120])))
	bF = Fn11250(m, zH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	if bF == cP {
		g8 = cP
		goto W
	}
	zI = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[122])))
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
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[150])))
	oE = 0
	zP = m.Env.PyObject_VectorcallMethod(m, zO, b+40, int32(-2147483646), oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11230(m, zQ)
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
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[120])))
	bG = Fn11250(m, zS)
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
	oJ = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[122])))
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
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[123])))
	oP = 0
	z0 = m.Env.PyObject_VectorcallMethod(m, zZ, b+40, int32(-2147483646), oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z0
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, z1)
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
	z2 = m.G23
	if r == z2 {
		goto cg
	}
	z3 = m.G24
	if r == z3 {
		goto cg
	}
	z4 = m.G5
	if r != z4 {
		goto g8
	}
cg:
	z5 = m.G23
	oU = base.B2i32(r == z5)
g9:
	if oU == 0 {
		goto X
	}
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[120])))
	bH = Fn11250(m, z7)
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
	oV = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[122])))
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
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[151])))
	o1 = 0
	Af = m.Env.PyObject_VectorcallMethod(m, Ae, b+40, int32(-2147483646), o1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, Ag)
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
	Ah = m.G23
	if aw == Ah {
		goto cj
	}
	Ai = m.G24
	if aw == Ai {
		goto cj
	}
	Aj = m.G5
	if aw != Aj {
		goto hd
	}
cj:
	Ak = m.G23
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
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[120])))
	bI = Fn11250(m, An)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	f2 = 1960
	if bI == o9 {
		K = cW
		L = f2
		goto c
	}
	Ao = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[152])))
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
	At = m.G28
	if As == At {
		goto hh
	}
	cX = b + 44
	cY = -2147483647
Y:
	Au = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	Av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Av
	Aw = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[153])))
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
	Fn11230(m, AA)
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
	zk = m.G23
	if ag == zk {
		goto co
	}
	zl = m.G24
	if ag == zl {
		goto co
	}
	zm = m.G5
	if ag != zm {
		goto hm
	}
co:
	zn = m.G23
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
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zq
	zr = m.G35
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = Fn11261(m, zs, b+44, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zt
	zu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, zu)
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
	Fn11302(m, oj, cN, cN, cN)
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
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[148])))
	AE = m.Env.PyObject_VectorcallMethod(m, AD, b+40, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AE
	AF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, AF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	pt = 1962
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == bK {
		K = bK
		L = pt
		goto c
	}
	AG = m.G23
	if ax == AG {
		goto cs
	}
	AH = m.G24
	if ax == AH {
		goto cs
	}
	AI = m.G5
	if ax != AI {
		goto hq
	}
cs:
	AJ = m.G23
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
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[120])))
	bL = Fn11250(m, AM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	ge = 1963
	if bL == 0 {
		goto cu
	}
	AN = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[122])))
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
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[155])))
	pF = 0
	AU = m.Env.PyObject_VectorcallMethod(m, AT, b+40, int32(-2147483646), pF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AU
	AV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, AV)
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
	AW = m.G23
	if ay == AW {
		goto cx
	}
	AX = m.G24
	if ay == AX {
		goto cx
	}
	AY = m.G5
	if ay != AY {
		goto hw
	}
cx:
	AZ = m.G23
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
	Fn11249(m, bM, b+76, b+72, b+68)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c3
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[120])))
	bN = Fn11250(m, A2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	if bN == c3 {
		goto Z
	}
	A3 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[156])))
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
	A8 = m.G28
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
	Bb = Fn11261(m, Ba, c5, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bb
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11230(m, Bc)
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
	Fn11230(m, Bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7
	Be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11230(m, Be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn11230(m, Bf)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[157])))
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
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[158])))
	BR = m.Env.PyObject_VectorcallMethod(m, BQ, b+40, int32(-2147483646), qk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = BR
	BS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, BS)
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
	Fn11230(m, Bg)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, Bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, Bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c8
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11230(m, Bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	Bk = m.G78
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = Fn11251(m, bM, Bl)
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
	Fn11254(m, bM, BE, BF, BG)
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
	Fn11230(m, BH)
	a = m.M
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx
	BI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, BI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11230(m, BJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gx
	BK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	BL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn11254(m, bM, BK, BL, BM)
	a = m.M
	goto cz
hI:
	gu = m.G1
	Fn11252(m, gu+33272, 1965, gu+2891)
	a = m.M
	Fn11253(m, bM, b+84, b+80, b+92)
	a = m.M
	c9 = 1967
	Bn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[120])))
	ao = Fn11250(m, Bn)
	a = m.M
	if ao == 0 {
		bO = c9
		bP = c3
		goto w
	}
	Bo = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[122])))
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
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[155])))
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
	Bv = m.G23
	if ap == Bv {
		goto cH
	}
	Bw = m.G24
	if ap == Bw {
		goto cH
	}
	Bx = m.G5
	if ap != Bx {
		goto hT
	}
cH:
	By = m.G23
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
	Fn11293(m, BA, BB, BC, BD)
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
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[159])))
	s = Fn11448(m, qn, BU)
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
	BX = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[160])))
	bR = Fn11448(m, BW, BX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	if bR == qo {
		goto cJ
	}
	BY = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	BZ = m.G28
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
	B2 = Fn11261(m, B1, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B2
	B3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, B3)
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
	Fn11249(m, de, b+72, b+76, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	df = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	qA = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[162])))
	B6 = Fn11261(m, B5, b+44, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11230(m, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	qB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if qB == aR {
		aq = gF
		goto i
	}
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[159])))
	E = Fn11448(m, qB, B9)
	a = m.M
	if E == 0 {
		aq = gF
		goto i
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	Ca = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Cc = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[160])))
	bT = Fn11448(m, Cb, Cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	if bT == bS {
		goto cM
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	Ce = m.G28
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
	Ch = Fn11261(m, Cg, dh, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ch
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11230(m, Ci)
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
	Fn11249(m, dj, b+60, b+56, b+52)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[163])))
	bV = Fn11250(m, Ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if bV == di {
		gW = qL
		goto cP
	}
	Cl = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[164])))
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
	Cq = m.G28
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
	Ct = Fn11261(m, Cs, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ct
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, Cu)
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
	Fn11230(m, gW)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, Cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, Cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11230(m, Cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	qY = m.G1
	Fn11252(m, qY+33272, 1973, qY+2891)
	a = m.M
	Fn11253(m, dj, b+80, b+84, b+88)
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
	ah = Fn11303(m, E, gX, 0)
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
	CC = m.G23
	if ah == CC {
		goto cU
	}
	CD = m.G24
	if ah == CD {
		goto cU
	}
	CE = m.G5
	if ah != CE {
		goto h1
	}
cU:
	CF = m.G23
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
	Fn11293(m, CM, CN, CO, CP)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g0
ae:
	CQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	CR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11254(m, dj, CQ, CR, CS)
	a = m.M
	aq = bU
i:
	CT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11230(m, CT)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	CU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, CU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	CV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	CW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11230(m, CW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	re = m.G1
	Fn11252(m, re+33272, 1972, re+2891)
	a = m.M
	Fn11253(m, de, b+88, b+84, b+80)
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
	ai = Fn11303(m, s, g1, 0)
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
	C0 = m.G23
	if ai == C0 {
		goto cY
	}
	C1 = m.G24
	if ai == C1 {
		goto cY
	}
	C2 = m.G5
	if ai != C2 {
		goto h4
	}
cY:
	C3 = m.G23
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
	Fn11293(m, C5, C6, C7, C8)
	a = m.M
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g4
af:
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Da = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Db = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11254(m, de, C9, Da, Db)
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
	Fn11230(m, Dn)
	a = m.M
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g7
	Do = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11230(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g7
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11230(m, Dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g7
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11254(m, de, Dq, Dr, Ds)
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
	Fn11230(m, Di)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11230(m, Dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11230(m, Dk)
	a = m.M
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[165])))
	bY = Fn11303(m, s, Dm, dp)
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
	Fn11230(m, Dc)
	a = m.M
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g5
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11230(m, Dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g5
	De = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11230(m, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g5
	Df = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11254(m, dj, Df, Dg, Dh)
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
	Fn11230(m, CG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	CH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11230(m, CH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = do
	CI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, CI)
	a = m.M
	CJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[165])))
	bX = Fn11303(m, E, CK, do)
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
