//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p11"
	"unsafe"
)

func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ys, b, jI, yt, e2, yu, bY, jJ, jK, yv, yw, yx, jL, yy, e3 int32
	var yz, aM, yA, jM, yB, jN, yC, yD, e4, yE, jO, jP, jQ, e5, yF, c1 int32
	var jR, jS, jT, e6, e7, jU, yG, yH, yI, yJ, yK, jV, jW, e8, e9, jX int32
	var jY, yL, z, an, ao, yM, fa, ap, yN, jZ, bZ, j0, c2, j1, yO, c3 int32
	var k, p, j2, yP, yQ, fb, fc, j3, j4, fd, fe, ff, j5, j6, c4, c5 int32
	var yR, yS, yT, c6, j7, j8, fg, j9, ka, kb, aN, yU, kc, kd, c7, ke int32
	var kf, kg, kh, ki, kj, c8, kk, kl, km, c9, kn, ko, kp, da, kq, kr int32
	var ks, fh, yV, aO, aq, yW, kt, yX, yY, yZ, y0, y1, fi, ku, fj, kv int32
	var y2, kw, fk, kx, y3, y4, db, ky, kz, dc, kA, kB, kC, dd, kD, kE int32
	var kF, kG, kH, kI, kJ, y5, fl, y6, b0, kK, kL, de, kM, kN, kO, kP int32
	var b1, b2, b3, kQ, kR, kS, y7, y8, y9, kT, za, fm, zb, df, zc, kU int32
	var zd, kV, ze, zf, fn, zg, kW, fo, kX, kY, fp, zh, zi, kZ, fq, k0 int32
	var k1, k2, I, zj, fr, ar, zk, k3, b4, k4, dg, k5, zl, b5, bu, b6 int32
	var k6, k7, zm, fs, zn, b7, k8, k9, zo, zp, zq, la, ft, lb, as, zr int32
	var lc, zs, ld, zt, zu, aP, le, lf, fu, zv, zw, fv, fw, lg, lh, fx int32
	var fy, fz, li, lj, dh, di, zx, zy, zz, dj, lk, ll, lm, ln, fA, lo int32
	var lp, dk, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, zA, fB int32
	var zB, b8, lC, lD, zC, zD, zE, lE, zF, fC, zG, lF, lG, aQ, zH, lH int32
	var zI, lI, zJ, zK, fD, zL, lJ, lK, lL, lM, fE, zM, zN, lN, fF, lO int32
	var lP, dl, zO, lQ, zP, lR, zQ, zR, l, zS, aR, at, zT, lS, zU, zV int32
	var zW, zX, zY, lT, zZ, lU, lV, lW, z0, lX, z1, lY, lZ, z2, l4, z3 int32
	var l5, z4, z5, P, z6, z7, l6, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag int32
	var Ah, l7, Ai, Aj, Ak, l8, l9, A, fG, ma, Al, Am, An, fH, Ao, dm int32
	var mb, mc, Ap, Aq, Ar, md, As, me, At, mf, mg, mh, Au, b9, fI, Av int32
	var mi, Aw, mj, Ax, Ay, fJ, Az, fK, mk, ml, fL, AA, AB, mm, fM, mn int32
	var mo, bv, mp, mq, AC, AD, AE, AF, AG, mr, ms, fN, fO, mt, mu, AH int32
	var AI, ca, mv, AJ, AK, AL, AM, fP, AN, mw, mx, my, mz, AO, bw, fQ int32
	var fR, mA, mB, fS, AP, AQ, AR, AS, AT, mC, mD, AU, mE, fT, fU, mF int32
	var mG, AV, cb, cc, cd, fV, AW, mH, AX, mI, AY, AZ, aS, A0, A1, A2 int32
	var c, mJ, fW, A3, A4, bx, fX, mK, mL, fY, fZ, f0, mM, mN, au, dn int32
	var do, A5, aT, mO, A6, A7, mP, mQ, mR, mS, mT, mU, mV, mW, f1, mX int32
	var mY, mZ, n, m0, A8, m1, f2, m2, A9, f3, Ba, ce, m3, m4, Bb, Bc int32
	var Bd, Be, Bf, m5, Q, m6, Bg, Bh, f4, cf, m7, m8, f5, f6, m9, na int32
	var av, dp, dq, Bi, Bj, Bk, aU, nb, Bl, dr, nc, nd, f7, ne, nf, ng int32
	var nh, ni, nj, R, nk, Bm, nl, Bn, Bo, nm, nn, ds, no, Bp, np, f8 int32
	var nq, nr, cg, ns, Bq, Br, Bs, Bt, f9, nt, ga, nu, Bu, Bv, Bw, dt int32
	var nv, gb, nw, nx, gc, ny, ch, ci, gd, nz, q, Bx, nA, ge, nB, nC int32
	var gf, By, gg, by, cj, nD, nE, nF, gh, Bz, BA, BB, nG, BC, BD, nH int32
	var nI, nJ, gi, nK, BE, BF, BG, nL, nM, nN, nO, nP, nQ, ck, r, s int32
	var gj, gk, nR, BH, aw, BI, nS, BJ, nT, BK, BL, J, BM, nU, nV, BN int32
	var nW, BO, nX, BP, BQ, S, BR, BS, nY, BT, nZ, BU, BV, gl, BW, BX int32
	var n0, BY, n1, BZ, B0, du, B1, B2, B3, dv, gm, n2, n3, n4, n5, cl int32
	var dw, n6, n7, B4, B5, cm, n8, B6, n9, B7, oa, ob, gn, oc, od, gp int32
	var oe, of, gq, og, oh, oi, oj, ok, ol, B, om, on, B8, oo, op, T int32
	var oq, B9, Ca, ax, Cb, or, Cc, os, Cd, Ce, gr, ot, ou, ov, gs, Cf int32
	var Cg, bz, gt, ow, ox, gu, gv, gw, oy, oz, cn, dx, dy, Ch, Ci, Cj int32
	var gx, oA, oB, oC, gy, oD, oE, oF, bA, oG, oH, Ck, oI, Cl, Cm, oJ int32
	var Cn, Co, dz, oK, oL, oM, gz, Cp, C, Cq, Cr, Cs, Ct, Cu, oN, oO int32
	var oP, oQ, gA, Cv, Cw, ay, Cx, oR, Cy, oS, Cz, CA, aV, oT, oU, CB int32
	var CC, bB, co, oV, oW, gB, gC, oX, oY, aW, cp, dA, dB, gD, oZ, o0 int32
	var o1, o2, o3, gE, o4, gF, o5, o6, gG, o7, o8, o9, gH, pa, pb, CD int32
	var CE, pc, pd, dC, gI, pe, pf, CF, CG, CH, pg, CI, ph, pi, bC, CJ int32
	var CK, pj, CL, pk, CM, CN, aX, CO, pl, gJ, CP, CQ, gK, gL, pm, pn int32
	var gM, gN, gO, po, pp, dD, dE, CR, CS, az, pq, CT, CU, CV, pr, ps int32
	var pt, pu, pv, pw, px, py, gP, pz, pA, pB, t, pC, CW, pD, pE, gQ int32
	var pF, CX, U, pG, CY, CZ, gR, bD, pH, pI, gS, gT, pJ, pK, aY, dF int32
	var dG, C0, C1, C2, aZ, pL, C3, C4, pM, pN, pO, pP, pQ, pR, V, C5 int32
	var pS, C6, C7, pT, pU, cq, pV, C8, pW, gU, pX, pY, cr, pZ, C9, Da int32
	var Db, Dc, gV, gW, p0, Dd, De, Df, cs, p1, gX, p2, p3, p4, gY, ct int32
	var cu, gZ, p5, u, Dg, g0, p6, p7, g1, Dh, g2, bE, cv, p8, p9, qa int32
	var dH, Di, Dj, Dk, qb, Dl, Dm, qc, qd, qe, qf, g3, qg, Dn, Do, Dp int32
	var qh, qi, qj, qk, ql, qm, cw, W, X, qn, qo, qp, qq, qr, Dq, aA int32
	var cx, g4, Dr, qs, Ds, qt, Dt, Du, K, Dv, qu, qv, Dw, qw, Dx, qx int32
	var Dy, Dz, dI, DA, DB, qy, DC, qz, DD, DE, g5, DF, DG, qA, DH, qB int32
	var DI, DJ, a0, DK, DL, DM, dJ, g6, qC, qD, qE, qF, qG, cy, dK, qH int32
	var DN, DO, cz, qI, DP, qJ, DQ, g7, qK, qL, g8, qM, qN, qO, qP, g9 int32
	var qQ, qR, qS, qT, qU, aB, qV, DR, qW, qX, dL, qY, qZ, DS, aC, DT int32
	var q0, DU, q1, DV, DW, ha, DX, q2, q3, q4, hb, DY, DZ, bF, hc, q5 int32
	var q6, hd, he, hf, q7, q8, cA, dM, dN, D0, D1, D2, hg, q9, ra, rb int32
	var hh, rc, rd, D3, h, hi, re, D4, rf, rg, D5, rh, D6, D7, dO, ri int32
	var rj, D8, D9, Ea, Eb, Ec, rk, rl, rm, rn, Ed, hj, ro, rp, Ee, rq int32
	var hk, rr, rs, rt, ru, rv, Ef, cB, Eg, rw, Eh, rx, Ei, Ej, a1, Ek int32
	var hl, ry, rz, El, Em, cC, rA, En, rB, Eo, Ep, Eq, Er, rC, rD, hm int32
	var rE, rF, rG, rH, Es, hn, rI, ho, rJ, rK, Et, rL, Eu, Ev, Ew, Ex int32
	var Ey, dP, rM, rN, rO, Ez, dQ, EA, EB, bG, rP, dR, dS, EC, ED, dT int32
	var o, rQ, EE, EF, bH, rR, rS, rT, rU, rV, dU, rW, EG, EH, aD, EI int32
	var rX, EJ, rY, EK, EL, a2, rZ, r0, EM, a3, r1, EN, EO, dV, r2, r3 int32
	var r4, r5, r6, r7, r8, r9, hp, sa, EP, EQ, hq, sb, sc, ER, sd, hr int32
	var se, sf, dW, ES, hs, ht, hu, hv, hw, sg, sh, si, sj, sk, hx, hy int32
	var hz, hA, ET, hB, sl, dX, dY, dZ, sm, sn, so, sp, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, bI, bJ, bK, d0, sq, sr, ss, st, su, sv, sw int32
	var sx, bL, bM, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK int32
	var hL, hM, sL, sM, sN, sO, sP, sQ, sR, EU, EV, EW, sS, cD, cE, cF int32
	var cG, EX, EY, EZ, E0, sT, sU, sV, sW, sX, sY, sZ, hN, hO, hP, s0 int32
	var s1, s2, hQ, hR, hS, hT, hU, hV, hW, hX, s3, s4, s5, s6, s7, s8 int32
	var hY, d1, d2, d3, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk int32
	var tl, tm, tn, to, tp, tq, tr, ts, tt, hZ, h0, h1, tu, bN, d4, tv int32
	var tw, tx, ty, tz, tA, d5, tB, tC, tD, d6, tE, tF, tG, d7, tH, tI int32
	var tJ, tK, E1, a4, aE, E2, tL, E3, E4, E5, E6, E7, h2, tM, h3, tN int32
	var E8, tO, h4, tP, E9, Fa, d8, Fb, h5, aF, L, Fc, tQ, Fd, Fe, Ff int32
	var Fg, Fh, tR, h6, tS, h7, h8, tT, tU, h9, tV, Fi, cH, tW, tX, Fj int32
	var d9, tY, tZ, ea, t0, t1, Fk, Fl, Fm, t2, t3, Fn, ia, Fo, eb, t4 int32
	var t5, Fp, Fq, Fr, t6, Fs, t7, Ft, t8, Fu, t9, ua, ib, Fv, Fw, ic int32
	var id, ub, uc, ie, ig, ih, ud, ue, ec, ed, Fx, Fy, Fz, a5, uf, FA int32
	var N, ee, ug, uh, ii, ui, uj, uk, ul, ij, um, un, FB, ik, uo, FC int32
	var FD, FE, il, FF, cI, up, uq, FG, FH, FI, FJ, FK, ur, d, e, f int32
	var D, E, F, G, Y, FL, FM, ef, us, FN, FO, im, cJ, ut, uu, in int32
	var io, uv, uw, eg, aG, eh, FP, FQ, FR, FS, cK, ux, FT, uy, FU, ei int32
	var uz, uA, ip, uB, uC, iq, uD, uE, uF, uG, uH, i, uI, FV, uJ, uK int32
	var FW, FX, uL, uM, ir, uN, FY, uO, is, uP, uQ, cL, uR, FZ, F0, F1 int32
	var F2, it, uS, iu, uT, F3, F4, F5, ej, uU, iv, uV, cM, uW, uX, F6 int32
	var uY, uZ, u0, iw, u1, F7, ix, bO, F8, u2, u3, iy, u4, u5, ek, F9 int32
	var Ga, Gb, u6, Gc, Gd, Ge, iz, u7, u8, u9, iA, va, Gf, Gg, Gh, vb int32
	var vc, vd, ve, vf, cN, O, iB, cO, iC, vg, Gi, aH, Gj, vh, Gk, vi int32
	var Gl, Gm, iD, Gn, vj, vk, Go, vl, Gp, vm, Gq, Gr, Z, Gs, Gt, vn int32
	var Gu, vo, Gv, Gw, iE, Gx, Gy, vp, Gz, vq, GA, GB, a6, GC, iF, GD int32
	var GE, iG, iH, vr, vs, iI, iJ, iK, vt, vu, el, em, GF, GG, GH, aI int32
	var vv, GI, g, GJ, vw, vx, iL, vy, vz, vA, vB, vC, vD, vE, iM, vF int32
	var vG, vH, vI, vJ, GK, en, vK, vL, GL, aJ, vM, GM, vN, GN, vO, GO int32
	var GP, iN, GQ, vP, vQ, GR, GS, iO, bP, vR, vS, iP, iQ, vT, vU, a7 int32
	var eo, ep, GT, GU, aK, GV, iR, vV, vW, vX, vY, vZ, GW, v0, GX, GY int32
	var GZ, G2, G3, v1, v2, v3, v4, v5, G7, cP, v6, G8, Ha, iS, cQ, v7 int32
	var v8, iT, iU, iV, v9, wa, cR, eq, er, Hb, iW, iX, wb, wc, wd, Hc int32
	var cS, es, iY, Hd, we, He, Hf, Hg, wf, Hh, Hi, et, wg, Hj, iZ, Hk int32
	var eu, wh, ev, Hl, Hm, i0, i1, i2, Hn, Ho, aL, Hp, Hq, i3, i4, wi int32
	var wj, wk, wl, wm, cT, i5, wn, Hr, wo, wp, wq, Hs, i6, wr, ws, Ht int32
	var i7, wt, wu, bQ, i8, i9, ja, jb, jc, Hu, jd, je, jf, wv, ww, wx int32
	var wy, ew, jg, jh, ji, jj, ex, jk, jl, jm, wz, wA, wB, jn, jo, jp int32
	var jq, cU, jr, js, jt, ey, ez, eA, wC, ju, jv, jw, jx, jy, jz, wD int32
	var wE, wF, wG, wH, wI, wJ, wK, wL, eB, eC, wM, Hv, jA, Hw, cV, wN int32
	var wO, Hx, Hy, Hz, wP, v, wQ, wR, HA, jB, HB, cW, wS, wT, HC, HD int32
	var HE, wU, aa, HF, wV, HG, wW, HH, HI, bR, jC, wX, wY, HJ, HK, eD int32
	var jD, wZ, w0, w1, w2, cX, bS, w3, w4, cY, w5, w6, w7, w8, w9, xa int32
	var HL, HM, eE, jE, xb, xc, xd, xe, xf, xg, cZ, xh, HN, eF, xi, xj int32
	var xk, xl, xm, xn, xo, xp, jF, xq, xr, jG, xs, xt, jH, xu, xv, HO int32
	var HP, HQ, eG, eH, a8, a9, ba, xw, eI, HR, eJ, eK, xx, xy, xz, xA int32
	var HS, eL, HT, xB, xC, HU, HV, bT, bU, bV, bW, bX, xD, xE, xF, xG int32
	var xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, c0, ab, ac int32
	var ad, j, w, x, ae, y, af, ag, ah, ai, aj, ak, eM, xU, xV, eN int32
	var xW, xX, eO, xY, xZ, eP, x0, x1, eQ, x2, x3, x4, x5, x6, x7, eR int32
	var x8, x9, ya, yb, HW, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, yc, yd, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp int32
	var yq, yr, al, am int32
	_, _, _, _, _, _, _, _, _, _, _, _ = Ak, Bs, Bw, BG, Db, Df, Dp, Ew, F1, F5, Gh, Hg
	H = 0
	ys = m.G0
	b = ys - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	jI = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[0])))
	e2 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	yu = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, yt, e2, yu)
	a = m.M
	if bY == H {
		goto dE
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jJ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = jJ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bY
	aM = bY
dG:
	yA = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[2])))
	yB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(yB)+72))
	if jN == 0 {
		goto dH
	}
	yC = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, aM, jM)
	a = m.M
	e4 = yC
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e4
	yE = m.G1
	jO = 753
	if e4 != 0 {
		goto dJ
	}
	d = yE + 2848
	e = 0
	f = jO
a:
	D = d
	E = e
	F = f
	G = 0
b:
	bT = D
	bU = E
	bV = 0
	bW = F
	bX = G
f:
	xD = bT
	xE = b
	xF = bU
	xG = bV
	xH = bW
	xI = bX
	xJ = 0
dK:
	xK = 0
	xL = xD
	xM = xE
	xN = xF
	xO = xG
	xP = xH
	xQ = xI
	xR = xK
	xS = xK
	xT = xJ
dL:
	c0 = 0
	ab = c0
	ac = c0
	ad = xL
	j = xM
	w = xN
	x = xO
	ae = xP
	y = xQ
	af = xR
	ag = xS
	ah = c0
	ai = c0
	aj = c0
	ak = xT
c:
	eM = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if eM == 0 {
		goto x
	}
	xU = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < xU {
		goto x
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = xV
	if xV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
x:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+264))
	if eN == 0 {
		goto y
	}
	xW = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < xW {
		goto y
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = xX
	if xX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
y:
	eO = *(*int32)(unsafe.Add(a, uint32(j)+248))
	if eO == 0 {
		goto z
	}
	xY = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < xY {
		goto z
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = xZ
	if xZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
z:
	eP = *(*int32)(unsafe.Add(a, uint32(j)+240))
	if eP == 0 {
		goto A
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < x0 {
		goto A
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = x1
	if x1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
A:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+236))
	if eQ == 0 {
		goto B
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < x2 {
		goto B
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = x3
	if x3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
B:
	if x == 0 {
		goto C
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < x4 {
		goto C
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = x5
	if x5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < x6 {
		goto D
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = x7
	if x7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	eR = *(*int32)(unsafe.Add(a, uint32(j)+232))
	if eR == 0 {
		goto E
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < x8 {
		goto E
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = x9
	if x9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
E:
	if w == 0 {
		goto F
	}
	ya = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ya {
		goto F
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = yb
	if yb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	HW = m.G1
	Fn1374(m, HW+50825, ae, ad)
	a = m.M
	eS = ab
	eT = ac
	eU = j
	eV = 0
	eW = af
	eX = ag
	eY = ah
	eZ = ai
	e0 = aj
	e1 = ak
aT:
	if e0 == 0 {
		bl = eS
		bm = eT
		bn = eU
		bo = eV
		bp = eW
		bq = eX
		br = eY
		bs = eZ
		bt = e1
		goto G
	}
	bb = eS
	bc = eT
	bd = eU
	be = eV
	bf = eW
	bg = eX
	bh = eY
	bi = eZ
	bj = e0
	bk = e1
j:
	yc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < yc {
		bl = bb
		bm = bc
		bn = bd
		bo = be
		bp = bf
		bq = bg
		br = bh
		bs = bi
		bt = bk
		goto G
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = yd
	if yd != 0 {
		bl = bb
		bm = bc
		bn = bd
		bo = be
		bp = bf
		bq = bg
		br = bh
		bs = bi
		bt = bk
		goto G
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	bl = bb
	bm = bc
	bn = bd
	bo = be
	bp = bf
	bq = bg
	br = bh
	bs = bi
	bt = bk
G:
	if br == 0 {
		goto H
	}
	ye = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ye {
		goto H
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = yf
	if yf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
H:
	if bm == 0 {
		goto I
	}
	yg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < yg {
		goto I
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = yh
	if yh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
I:
	if bs == 0 {
		goto J
	}
	yi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < yi {
		goto J
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = yj
	if yj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
J:
	if bl == 0 {
		goto K
	}
	yk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < yk {
		goto K
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = yl
	if yl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
K:
	if bq == 0 {
		goto L
	}
	ym = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ym {
		goto L
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = yn
	if yn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
L:
	if bp == 0 {
		goto M
	}
	yo = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < yo {
		goto M
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = yp
	if yp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
M:
	if bt == 0 {
		al = bn
		am = bo
		goto d
	}
	yq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < yq {
		al = bn
		am = bo
		goto d
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = yr
	if yr != 0 {
		al = bn
		am = bo
		goto d
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	al = bn
	am = bo
d:
	m.G0 = al + 272
	return am
k:
	xw = *(*int32)(unsafe.Add(a, uint32(I)+92))
	eI = *(*int32)(unsafe.Add(a, uint32(xw)))
	HR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(xw))) = HR
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eI == 0 {
		goto N
	}
	xx = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < xx {
		goto N
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = xy
	if xy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
N:
	if eK == 0 {
		goto O
	}
	xz = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < xz {
		goto O
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = xA
	if xA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
O:
	HS = m.G1
	eL = 0
	if eJ != 0 {
		goto dM
	}
	bT = HS + 2848
	bU = a8
	bV = a9
	bW = ba
	bX = eL
	goto f
l:
	a8 = eG
	a9 = 0
	ba = eH
	goto k
aU:
	eC = m.G1
	Fn1374(m, eC+50825, 772, eC+2848)
	a = m.M
	Fn1518(m, I, b+248, b+268, b+236)
	a = m.M
	wM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wM
	Hv = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[0])))
	jA = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[3])))
	Hw = *(*int32)(unsafe.Add(a, uint32(jA)+12))
	cV = m.Env.X_PyDict_GetItem_KnownHash(m, Hv, jA, Hw)
	a = m.M
	if cV == wM {
		goto dN
	}
	wN = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < wN {
		v = cV
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = wN + 1
	v = cV
aV:
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < wQ {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = wQ + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l0
	wR = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[0])))
	jB = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[1])))
	HB = *(*int32)(unsafe.Add(a, uint32(jB)+12))
	cW = m.Env.X_PyDict_GetItem_KnownHash(m, HA, jB, HB)
	a = m.M
	if cW == 0 {
		goto dP
	}
	wS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < wS {
		aa = cW
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = wS + 1
	aa = cW
aW:
	HF = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[4])))
	HG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	wW = *(*int32)(unsafe.Add(a, uint32(HG)+72))
	if wW == 0 {
		goto dQ
	}
	HH = m.T0[wW].(func(*base.Module, int32, int32) int32)(m, aa, wV)
	a = m.M
	bR = HH
dR:
	jC = 775
	if bR != 0 {
		goto dS
	}
	a8 = aa
	a9 = v
	ba = jC
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 1
	goto aU
aX:
	eB = 0
	ab = eB
	ac = eB
	ad = wD
	j = b
	w = wE
	x = wF
	ae = wG
	y = wH
	af = wI
	ag = wJ
	ah = eB
	ai = eB
	aj = wK
	ak = wL
	goto c
Q:
	jz = 0
	wD = ju
	wE = jv
	wF = jw
	wG = jx
	wH = jy
	wI = jz
	wJ = jz
	wK = N
	wL = jz
	goto aX
m:
	wC = 0
	ju = ey
	jv = wC
	jw = wC
	jx = ez
	jy = eA
	goto Q
R:
	ey = jt
	ez = 781
	eA = 0
	goto m
S:
	FL = m.G31
	FM = m.G30
	if -1 < FD {
		goto dT
	}
	ef = FL
dU:
	us = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < us {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = us + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ef
	FN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	FO = m.G43
	if FN == FO {
		goto dW
	}
	eg = -2147483644
	aG = Y
	eh = an
T:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	FP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = FP
	FQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = FQ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = N
	FR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = FR
	FS = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cK
	if cK != 0 {
		goto dX
	}
	uI = aG
dY:
	FV = m.G1
	uJ = 0
	ju = FV + 2848
	jv = uJ
	jw = uI
	jx = 781
	jy = uJ
	goto Q
dE:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK == 0 {
		goto aY
	}
	yv = m.G11
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_GivenExceptionMatches(m, jK, yw)
	a = m.M
	if yx != 0 {
		goto dZ
	}
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jL
	yy = m.G1
	d = yy + 2848
	e = jL
	f = 753
	goto a
aY:
	e3 = Fn1377(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e3
	yz = m.G1
	if e3 != 0 {
		aM = e3
		goto dG
	}
	d = yz + 2848
	e = 0
	f = 753
	goto a
dZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dH:
	yD = m.Env.PyObject_GetAttr(m, aM, jM)
	a = m.M
	e4 = yD
	goto dI
dJ:
	jP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jP {
		goto aZ
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jQ
	if jQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aZ:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e5
	yF = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jR = Fn1510(m, l1, c1)
	a = m.M
	if !(e5 <= jR) {
		d = yF + 2848
		e = e5
		f = jO
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < jS {
		goto a0
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = jT
	if jT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
a0:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e6
	if jR == e6 {
		goto d0
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e7
	jU = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yG
	yH = m.G25
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = Fn1366(m, yI, b+196, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = yJ
	yK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1343(m, yK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e7
	jV = 754
	jW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if jW != 0 {
		goto d1
	}
	d = jU + 2848
	e = e6
	f = jV
	goto a
d0:
	z = b + 196
	an = b + 192 | 4
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	yM = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	fa = yM
d2:
	ap = *(*int32)(unsafe.Add(a, uint32(fa)))
	if ap == 0 {
		goto d3
	}
	yN = m.G5
	if ap != yN {
		goto d4
	}
d3:
	jZ = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if jZ != 0 {
		fa = jZ
		goto d2
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bZ
	c3 = bZ
	k = bZ
	p = bZ
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j2 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j2 + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l0
	yP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	yQ = m.G43
	if yP != yQ {
		c4 = -2147483647
		c5 = z
		goto U
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < j3 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = j3 + 1
d7:
	j4 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < j4 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = j4 + 1
d8:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fc
	fe = 2
	ff = b + 192
	j5 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < j5 {
		c4 = fe
		c5 = ff
		goto U
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = j6
	if j6 != 0 {
		c4 = fe
		c5 = ff
		goto U
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	c4 = fe
	c5 = ff
U:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	yR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = yR
	yS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	yT = Fn1366(m, yS, c5, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = yT
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if c6 == 0 {
		goto V
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j7 {
		goto V
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = j8
	if j8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	j9 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < j9 {
		goto a1
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = ka
	if ka != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
a1:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kb
	aN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	yU = m.G1
	if aN == kb {
		goto d9
	}
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	c7 = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = c3
	if c7 == kc {
		goto W
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ke {
		goto W
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = kf
	if kf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
W:
	if p == 0 {
		goto X
	}
	kg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kg {
		goto X
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kh
	if kh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if k == 0 {
		al = b
		am = aN
		goto d
	}
	ki = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ki {
		al = b
		am = aN
		goto d
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kj
	if kj != 0 {
		al = b
		am = aN
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	al = b
	am = aN
	goto d
d1:
	e8 = 0
	Fn1407(m, jW, e8, e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jX = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jX {
		goto a2
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = jY
	if jY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	yL = m.G1
	d = yL + 2848
	e = e8
	f = jV
	goto a
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ap
	j0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < j0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = j0 + 1
ea:
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c2
	j1 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < j1 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = j1 + 1
eb:
	yO = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	c3 = ap
	k = yO
	p = c2
	goto d5
d9:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if c8 == 0 {
		goto Y
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kk {
		goto Y
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kl
	if kl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
Y:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = km
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if c9 == km {
		goto Z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kn {
		goto Z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ko
	if ko != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
Z:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kp
	da = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if da == kp {
		goto aa
	}
	kq = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kq {
		goto aa
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kr
	if kr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aa:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ks
	fh = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	yV = m.G57
	if fh == ks {
		goto ab
	}
	aO = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(yV)))
	if aO != aq {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 1
	dc = fh
ed:
	kA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kA {
		goto ac
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = kB
	if kB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ac:
	kC = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = c3
	if dd == 0 {
		goto ad
	}
	kD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < kD {
		goto ad
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = kE
	if kE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ad:
	if p == 0 {
		goto ae
	}
	kF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kF {
		goto ae
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kG
	if kG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	if k == 0 {
		goto af
	}
	kH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kH {
		goto af
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kI
	if kI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	kJ = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[0])))
	fl = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[1])))
	y6 = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, y5, fl, y6)
	a = m.M
	if b0 == 0 {
		goto ee
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kK {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = kK + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b0
	df = b0
eg:
	zc = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[7])))
	zd = *(*int32)(unsafe.Add(a, uint32(df)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(zd)+72))
	if kV == 0 {
		goto eh
	}
	ze = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, df, kU)
	a = m.M
	fn = ze
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fn
	zg = m.G1
	kW = 759
	if fn != 0 {
		goto ej
	}
	d = zg + 2848
	e = 0
	f = kW
	goto a
ee:
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS == 0 {
		goto a3
	}
	y7 = m.G11
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	y9 = m.Env.PyErr_GivenExceptionMatches(m, kS, y8)
	a = m.M
	if y9 != 0 {
		goto ek
	}
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kT
	za = m.G1
	d = za + 2848
	e = kT
	f = 759
	goto a
a4:
	kL = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	de = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = c3
	if de == 0 {
		goto ag
	}
	kM = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kM {
		goto ag
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kN
	if kN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ag:
	if p == 0 {
		goto ah
	}
	kO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kO {
		goto ah
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kP
	if kP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	if aN != 0 {
		goto el
	}
	b1 = 756
em:
	if aN != 0 {
		goto en
	}
	b2 = yU + 2848
eo:
	b3 = 0
	if k == b3 {
		d = b2
		e = b3
		f = b1
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kQ {
		d = b2
		e = b3
		f = b1
		goto a
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kR
	if kR != 0 {
		d = b2
		e = b3
		f = b1
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = b2
	e = b3
	f = b1
	goto a
a5:
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = kz
	if ky == kz {
		goto ac
	}
	dc = ky
	goto ed
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = db
	if db == 0 {
		goto a4
	}
	goto a5
n:
	y4 = m.Env.PyErr_GivenExceptionMatches(m, aO, aq)
	a = m.M
	db = y4
	goto ai
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto a4
ec:
	yW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(yW)+84))
	if kt&67108864 != 0 {
		yX = Fn1523(m, aO, aq)
		a = m.M
		db = yX
		goto ai
	}
	yY = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+84))
	if -1 < yZ {
		goto n
	}
	if -1 < kt {
		goto n
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if y0&1073741824 == 0 {
		goto n
	}
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if y1&64 == 0 {
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aO)+172))
	if fi == 0 {
		goto ep
	}
	ku = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if ku < 1 {
		goto ab
	}
	fj = fi + 16
	kv = ku
eq:
	y2 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if y2 == aq {
		goto a6
	}
	kw = kv + -1
	if kw == 0 {
		goto ab
	}
	fj = fj + 4
	kv = kw
	goto eq
er:
	y3 = m.G14
	db = base.B2i32(aq == y3)
	goto ai
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 1
	goto a5
ep:
	fk = aO
es:
	if fk == 0 {
		goto er
	}
	kx = *(*int32)(unsafe.Add(a, uint32(fk)+128))
	if kx != aq {
		fk = kx
		goto es
	}
	goto a6
el:
	b1 = 0
	goto em
en:
	b2 = 0
	goto eo
a3:
	fm = Fn1377(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fm
	zb = m.G1
	if fm != 0 {
		df = fm
		goto eg
	}
	d = zb + 2848
	e = 0
	f = 759
	goto a
ek:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
eh:
	zf = m.Env.PyObject_GetAttr(m, df, kU)
	a = m.M
	fn = zf
	goto ei
ej:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+264))
	kX = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < kX {
		goto a7
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = kY
	if kY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
a7:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fp
	zh = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kZ = Fn1510(m, l1, zi)
	a = m.M
	if !(fp <= kZ) {
		d = zh + 2848
		e = fp
		f = kW
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	k0 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < k0 {
		goto a8
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = k1
	if k1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
a8:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k2
	if kZ == k2 {
		goto et
	}
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	zj = *(*int32)(unsafe.Add(a, uint32(I)+92))
	fr = zj
eu:
	ar = *(*int32)(unsafe.Add(a, uint32(fr)))
	if ar == 0 {
		goto ev
	}
	zk = m.G5
	if ar != zk {
		goto ew
	}
ev:
	k3 = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if k3 != 0 {
		fr = k3
		goto eu
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b4
	b5 = b4
	bu = b4
	b6 = b4
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bu
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k6 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k6 + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l0
	k7 = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[0])))
	fs = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[1])))
	zn = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, zm, fs, zn)
	a = m.M
	if b7 == 0 {
		goto ez
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < k8 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = k8 + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b7
	as = b7
eB:
	zr = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[2])))
	zs = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(zs)+72))
	if ld == 0 {
		goto eC
	}
	zt = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, as, lc)
	a = m.M
	aP = zt
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aP
	if aP != 0 {
		goto eE
	}
	bN = as
a9:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d4 == 0 {
		goto aj
	}
	tv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < tv {
		goto aj
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = tw
	if tw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
aj:
	tx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = tx
	if bN == tx {
		goto o
	}
	ty = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ty {
		goto o
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tz
	if tz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
o:
	tA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tA
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if d5 == tA {
		goto ak
	}
	tB = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < tB {
		goto ak
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = tC
	if tC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
ak:
	tD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = tD
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d6 == tD {
		goto al
	}
	tE = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < tE {
		goto al
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = tF
	if tF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
al:
	tG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = tG
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if d7 == tG {
		goto am
	}
	tH = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < tH {
		goto am
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = tI
	if tI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
am:
	tJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tJ
	tK = *(*int32)(unsafe.Add(a, uint32(I)+88))
	E1 = m.G57
	if tK == tJ {
		goto ba
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(tK)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(E1)))
	if a4 == aE {
		goto P
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(E2)+84))
	if tL&67108864 == 0 {
		goto eF
	}
	E3 = Fn1523(m, a4, aE)
	a = m.M
	d8 = E3
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d8
	if d8 != 0 {
		goto aU
	}
bc:
	Fb = m.G11
	h5 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if h5 == 0 {
		goto ba
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	L = *(*int32)(unsafe.Add(a, uint32(Fb)))
	if aF != L {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 1
	ea = h5
eH:
	t0 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < t0 {
		goto an
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = t1
	if t1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
an:
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn1512(m, I, Fk, Fl, Fm)
	a = m.M
eI:
	t2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = t2
	t3 = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[0])))
	ia = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[8])))
	Fo = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	eb = m.Env.X_PyDict_GetItem_KnownHash(m, Fn, ia, Fo)
	a = m.M
	if eb == t2 {
		goto eJ
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < t4 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = t4 + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
eL:
	t8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = t8
	Fu = m.G1
	t9 = 0
	ua = 779
	if t8 != 0 {
		goto eM
	}
	d = Fu + 2848
	e = t9
	f = ua
	goto a
et:
	lB = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[0])))
	fB = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[1])))
	zB = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, zA, fB, zB)
	a = m.M
	if b8 == 0 {
		goto eN
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lC {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = lC + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b8
	aQ = b8
eP:
	zH = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[9])))
	zI = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(zI)+72))
	if lI == 0 {
		goto eQ
	}
	zJ = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, aQ, lH)
	a = m.M
	fD = zJ
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fD
	zL = m.G1
	lJ = 798
	if fD != 0 {
		goto eS
	}
	lK = 0
	D = zL + 2848
	E = lK
	F = lJ
	G = lK
	goto b
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
	k4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < k4 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = k4 + 1
eT:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dg
	k5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < k5 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = k5 + 1
eU:
	zl = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	b5 = ar
	bu = zl
	b6 = dg
	goto ex
ez:
	k9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k9 == 0 {
		goto bd
	}
	zo = m.G11
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = m.Env.PyErr_GivenExceptionMatches(m, k9, zp)
	a = m.M
	if zq != 0 {
		goto eV
	}
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = la
	bN = la
	goto a9
bd:
	ft = Fn1377(m, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ft
	lb = 0
	if ft == lb {
		bN = lb
		goto a9
	}
	as = ft
	goto eB
eV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
eC:
	zu = m.Env.PyObject_GetAttr(m, as, lc)
	a = m.M
	aP = zu
	goto eD
eE:
	le = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < le {
		goto be
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lf
	if lf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	zv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	zw = m.G43
	if zv != zw {
		dh = -2147483647
		di = z
		goto ao
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < lg {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = lg + 1
eW:
	lh = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < lh {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = lh + 1
eX:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fw
	fy = 2
	fz = b + 192
	li = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < li {
		dh = fy
		di = fz
		goto ao
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = lj
	if lj != 0 {
		dh = fy
		di = fz
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
	dh = fy
	di = fz
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aP
	zx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zx
	zy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	zz = Fn1366(m, zy, di, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = zz
	dj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dj == 0 {
		goto ap
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lk {
		goto ap
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ll
	if ll != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lm {
		goto bf
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ln
	if ln != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lo = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < lo {
		goto bg
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = lp
	if lp != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dk == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
		goto o
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lq {
		goto bh
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lr
	if lr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bh:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ls
	if b6 == ls {
		goto aq
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lt {
		goto aq
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lu
	if lu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aq:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lv
	if b5 == lv {
		goto ar
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lw {
		goto ar
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lx
	if lx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ar:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ly
	if bu == ly {
		goto as
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lz {
		goto as
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lA
	if lA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	goto eI
eN:
	lD = m.Env.PyErr_Occurred(m)
	a = m.M
	if lD == 0 {
		goto bi
	}
	zC = m.G11
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	zE = m.Env.PyErr_GivenExceptionMatches(m, lD, zD)
	a = m.M
	if zE != 0 {
		goto eY
	}
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = lE
	zF = m.G1
	lF = zF + 2848
	lG = lE
eZ:
	D = lF
	E = 0
	F = 798
	G = lG
	goto b
bi:
	fC = Fn1377(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fC
	zG = m.G1
	if fC != 0 {
		aQ = fC
		goto eP
	}
	lF = zG + 2848
	lG = 0
	goto eZ
eY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
eQ:
	zK = m.Env.PyObject_GetAttr(m, aQ, lH)
	a = m.M
	fD = zK
	goto eR
eS:
	lL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lL {
		goto bj
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lM
	if lM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fE
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lN = Fn1510(m, l1, zN)
	a = m.M
	if !(fE <= lN) {
		D = zM + 2848
		E = 0
		F = lJ
		G = fE
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lO = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lO {
		goto bk
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = lP
	if lP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bk:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dl
	if lN == dl {
		goto e0
	}
	zO = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[10])))
	zP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if lR == 0 {
		goto e1
	}
	zQ = m.T0[lR].(func(*base.Module, int32, int32) int32)(m, l0, lQ)
	a = m.M
	l = zQ
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	zS = m.G1
	aR = 0
	at = 816
	if l != 0 {
		goto e3
	}
	D = zS + 2848
	E = 0
	F = at
	G = aR
	goto b
at:
	tu = 0
	bT = hZ
	bU = tu
	bV = h0
	bW = h1
	bX = tu
	goto f
bl:
	tt = 0
	xL = to
	xM = b
	xN = tp
	xO = tq
	xP = tr
	xQ = ts
	xR = tt
	xS = A
	xT = tt
	goto dL
bm:
	tn = 0
	to = tk
	tp = tn
	tq = tl
	tr = tm
	ts = tn
	goto bl
bn:
	AW = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[11])))
	AX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(AX)+72))
	if mI == 0 {
		goto e4
	}
	AY = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, l0, mH)
	a = m.M
	aS = AY
e5:
	A0 = m.G1
	if aS != 0 {
		goto e6
	}
	tk = A0 + 2848
	tl = 0
	tm = 820
	goto bm
e0:
	mh = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[1])))
	b9 = Fn1361(m, Au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b9
	fI = 881
	if b9 != 0 {
		goto e7
	}
	hZ = mh + 2848
	h0 = dl
	h1 = fI
	goto at
e1:
	zR = m.Env.PyObject_GetAttr(m, l0, lQ)
	a = m.M
	l = zR
	goto e2
e3:
	zT = m.G5
	if l == zT {
		lS = m.G1
		zU = m.G10
		zV = *(*int32)(unsafe.Add(a, uint32(zU)))
		m.Env.PyErr_SetString(m, zV, lS+77715)
		a = m.M
		D = lS + 2848
		E = 0
		F = at
		G = aR
		goto b
	}
	zW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	zX = m.G9
	if zW != zX {
		goto e8
	}
	zY = *(*int32)(unsafe.Add(a, uint32(l)))
	if zY != 1 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
g:
	z2 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[11])))
	z3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if l5 == 0 {
		goto fa
	}
	z4 = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l0, l4)
	a = m.M
	P = z4
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = P
	z6 = m.G1
	if P != 0 {
		goto fc
	}
	D = z6 + 2848
	E = 0
	F = at
	G = aR
	goto b
bo:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto g
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lW
	z0 = m.G9
	lX = Fn1366(m, z0, b+196, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lX
	z1 = m.G1
	if lX != 0 {
		goto fd
	}
	hZ = z1 + 2848
	h0 = lW
	h1 = at
	goto at
e9:
	lT = m.Env.PyDict_Copy(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lT
	zZ = m.G1
	if lT == 0 {
		D = zZ + 2848
		E = 0
		F = at
		G = aR
		goto b
	}
	lU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lU {
		goto g
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lV
	if lV == 0 {
		goto bo
	}
	goto g
fd:
	lY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lY {
		goto g
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lZ
	if lZ != 0 {
		goto g
	}
	goto bo
fa:
	z5 = m.Env.PyObject_GetAttr(m, l0, l4)
	a = m.M
	P = z5
	goto fb
fc:
	z7 = m.G5
	if P == z7 {
		l6 = m.G1
		z8 = m.G10
		z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
		m.Env.PyErr_SetString(m, z9, l6+77715)
		a = m.M
		D = l6 + 2848
		E = 0
		F = at
		G = aR
		goto b
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Ab = m.Env.PyDict_Update(m, Aa, P)
	a = m.M
	if -1 < Ab {
		goto fe
	}
	Ac = m.G1
	Ad = m.G4
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	Af = m.Env.PyErr_ExceptionMatches(m, Ae)
	a = m.M
	if Af != 0 {
		goto ff
	}
	D = Ac + 2848
	E = 0
	F = at
	G = aR
	goto b
fe:
	l8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l8 {
		goto bp
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = l9
	if l9 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bp:
	A = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fG
	ma = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+84))
	An = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[0])))
	fH = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[8])))
	Ao = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	dm = m.Env.X_PyDict_GetItem_KnownHash(m, An, fH, Ao)
	a = m.M
	if dm == fG {
		goto fg
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mb {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = mb + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dm
	goto bn
ff:
	Ag = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Ah
	l7 = m.G1
	Ai = m.G10
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	Ak = m.Env.PyErr_Format(m, Aj, l7+63850, b)
	a = m.M
	D = l7 + 2848
	E = 0
	F = at
	G = aR
	goto b
fg:
	mc = m.Env.PyErr_Occurred(m)
	a = m.M
	if mc == 0 {
		goto bq
	}
	Ap = m.G11
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	Ar = m.Env.PyErr_GivenExceptionMatches(m, mc, Aq)
	a = m.M
	if Ar != 0 {
		goto fi
	}
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = md
	As = m.G1
	mf = As + 2848
	mg = md
fj:
	tk = mf
	tl = mg
	tm = 818
	goto bm
bq:
	me = Fn1377(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = me
	At = m.G1
	if me != 0 {
		goto bn
	}
	mf = At + 2848
	mg = 0
	goto fj
fi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
e7:
	Av = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[4])))
	Aw = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(Aw)+72))
	if mj == 0 {
		goto fk
	}
	Ax = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, b9, mi)
	a = m.M
	fJ = Ax
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fJ
	Az = m.G1
	if fJ != 0 {
		goto fm
	}
	hZ = Az + 2848
	h0 = dl
	h1 = fI
	goto at
fk:
	Ay = m.Env.PyObject_GetAttr(m, b9, mi)
	a = m.M
	fJ = Ay
	goto fl
fm:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	mk = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mk {
		goto br
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = ml
	if ml != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
br:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fL
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	mm = Fn1510(m, l1, AB)
	a = m.M
	if fL <= mm {
		goto fn
	}
	cb = AA + 2848
	cc = fI
	cd = fL
p:
	fV = 0
	xD = cb
	xE = b
	xF = fV
	xG = fV
	xH = cc
	xI = fV
	xJ = cd
	goto dK
fn:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	mn = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mn {
		goto bs
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = mo
	if mo != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bs:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bv
	if mm == bv {
		goto fo
	}
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mp
	mq = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = AC
	AD = m.G6
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	AF = Fn1366(m, AE, b+196, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AF
	AG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1343(m, AG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mp
	mr = 884
	ms = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ms != 0 {
		goto fp
	}
	cb = mq + 2848
	cc = mr
	cd = bv
	goto p
fo:
	AI = m.G1
	ca = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if ca != 0 {
		goto fq
	}
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = mv
	AJ = m.G1
	mw = AJ + 2848
	mx = mv
fr:
	cb = mw
	cc = 886
	cd = mx
	goto p
fp:
	fN = 0
	Fn1407(m, ms, fN, fN)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	mt = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mt {
		goto bt
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = mu
	if mu != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	AH = m.G1
	d = AH + 2848
	e = fN
	f = mr
	goto a
bu:
	mz = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[13])))
	bw = m.Env.PyUnicode_Concat(m, AO, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bw
	fQ = 886
	if bw != 0 {
		goto fs
	}
	cb = mz + 2848
	cc = fQ
	cd = bv
	goto p
fq:
	AK = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[14])))
	AL = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	AM = m.G17
	if AL == AM {
		*(*int32)(unsafe.Add(a, uint32(b)+268)) = ca
		my = ca
		goto bu
	}
	fP = Fn1501(m, ca, AK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fP
	AN = m.G1
	if fP != 0 {
		my = fP
		goto bu
	}
	mw = AN + 2848
	mx = bv
	goto fr
fs:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mA = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < mA {
		goto bv
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = mB
	if mB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
bv:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fS
	AP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = AP
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bw
	AQ = m.G25
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = Fn1366(m, AR, b+196, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AS
	AT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1343(m, AT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fS
	mC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mC {
		goto bw
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mD
	if mD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	AU = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if mE == 0 {
		cb = AU + 2848
		cc = fQ
		cd = fS
		goto p
	}
	fT = 0
	Fn1407(m, mE, fT, fT)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	mF = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < mF {
		goto bx
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = mG
	if mG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	AV = m.G1
	d = AV + 2848
	e = fT
	f = fQ
	goto a
e4:
	AZ = m.Env.PyObject_GetAttr(m, l0, mH)
	a = m.M
	aS = AZ
	goto e5
e6:
	A1 = m.G31
	A2 = m.G30
	if -1 < Am {
		goto ft
	}
	c = A1
fu:
	mJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mJ {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mJ + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	fW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	A3 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	A4 = m.G43
	if A3 == A4 {
		goto fw
	}
	au = 0
	dn = -2147483647
	do = an
au:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = au
	A5 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[15])))
	if aT != 0 {
		goto fx
	}
	m0 = aS
fy:
	A8 = m.G1
	m1 = 0
	to = A8 + 2848
	tp = m1
	tq = m1
	tr = 818
	ts = m0
	goto bl
ft:
	c = A2
	goto fu
fw:
	bx = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bx
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mK {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = mK + 1
fz:
	mL = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < mL {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = mL + 1
fA:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fX
	fZ = 2
	f0 = b + 192
	mM = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < mM {
		au = bx
		dn = fZ
		do = f0
		goto au
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = mN
	if mN != 0 {
		au = bx
		dn = fZ
		do = f0
		goto au
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
	au = bx
	dn = fZ
	do = f0
	goto au
fB:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f2
	m2 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[0])))
	f3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[16])))
	Ba = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, A9, f3, Ba)
	a = m.M
	if ce == f2 {
		goto fC
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < m3 {
		Q = ce
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = m3 + 1
	Q = ce
by:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m6 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m6 + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	Bg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	Bh = m.G43
	if Bg == Bh {
		goto fE
	}
	av = Q
	dp = -2147483644
	dq = an
av:
	Bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Bi
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Bj
	Bk = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[5])))
	if aU != 0 {
		goto fF
	}
	nk = av
fG:
	Bm = m.G1
	s9 = Bm + 2848
	ta = 0
	tb = nk
	tc = 825
fH:
	td = 0
	te = s9
	tf = ta
	tg = tb
	th = tc
	ti = td
	tj = td
fI:
	wD = te
	wE = tf
	wF = tg
	wG = th
	wH = ti
	wI = 0
	wJ = A
	wK = n
	wL = tj
	goto aX
fx:
	mO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mO {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = mO + 1
fJ:
	A6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	A7 = m.Env.PyObject_Vectorcall(m, A6, do, dn, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = A7
	if au == 0 {
		goto aw
	}
	mP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mP {
		goto aw
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mQ
	if mQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	mR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mR {
		goto bz
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mS
	if mS != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bz:
	mT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mT {
		goto bA
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mU
	if mU != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	mV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mV {
		goto bB
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mW
	if mW != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bB:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	mX = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < mX {
		goto bC
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = mY
	if mY != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
bC:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mZ
	n = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if n != 0 {
		goto fB
	}
	m0 = mZ
	goto fy
q:
	s9 = d1
	ta = 0
	tb = d2
	tc = d3
	goto fH
ax:
	d1 = hY
	d2 = 0
	d3 = 825
	goto q
fC:
	m4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m4 == 0 {
		goto bD
	}
	Bb = m.G1
	Bc = m.G11
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	Be = m.Env.PyErr_GivenExceptionMatches(m, m4, Bd)
	a = m.M
	if Be != 0 {
		goto fK
	}
	hY = Bb + 2848
	goto ax
bD:
	Bf = m.G1
	m5 = Fn1377(m, f3)
	a = m.M
	if m5 != 0 {
		Q = m5
		goto by
	}
	hY = Bf + 2848
	goto ax
fK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
fE:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f4
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	m7 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < m7 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = m7 + 1
fL:
	m8 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < m8 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = m8 + 1
fM:
	f5 = 5
	f6 = b + 192
	m9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < m9 {
		av = cf
		dp = f5
		dq = f6
		goto av
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = na
	if na != 0 {
		av = cf
		dp = f5
		dq = f6
		goto av
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	av = cf
	dp = f5
	dq = f6
	goto av
fN:
	nl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Bn = m.G21
	if nl == Bn {
		goto fO
	}
	Bo = m.G20
	if nl != Bo {
		goto fP
	}
	nm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if nm != 2 {
		cg = nm
		goto bE
	}
	nn = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < no {
		np = nn
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = no + 1
	Bp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	np = Bp
fQ:
	f8 = *(*int32)(unsafe.Add(a, uint32(np)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(f8)))
	if nq <= 1073741823 {
		nx = nq
		gc = f8
		ny = ds
		goto bF
	}
	ch = f8
	ci = ds
bG:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nz = *(*int32)(unsafe.Add(a, uint32(gd)))
	if nz <= 1073741823 {
		goto fR
	}
	ck = b + 248
	r = ch
	s = ci
r:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = gj
	gk = 828
	nR = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[17])))
	aw = Fn1361(m, BH)
	a = m.M
	if aw != 0 {
		goto fS
	}
	s1 = nR + 2848
	s2 = gk
fT:
	hQ = 0
	hR = s1
	hS = hQ
	hT = hQ
	hU = s2
	hV = hQ
	hW = gj
bH:
	hX = 0
	ab = hX
	ac = hX
	ad = hR
	j = b
	w = hS
	x = hT
	ae = hU
	y = hV
	af = r
	ag = A
	ah = s
	ai = hX
	aj = n
	ak = hW
	goto c
fF:
	nb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nb {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = nb + 1
fU:
	Bl = m.Env.PyObject_Vectorcall(m, av, dq, dp, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Bl
	dr = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dr == 0 {
		goto ay
	}
	nc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < nc {
		goto ay
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = nd
	if nd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ne = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < ne {
		goto bI
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = nf
	if nf != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ng = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ng {
		goto bJ
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nh
	if nh != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bJ:
	ni = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ni {
		goto bK
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nj
	if nj != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bK:
	R = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if R != 0 {
		goto fN
	}
	nk = 0
	goto fG
bL:
	te = s5
	tf = s6
	tg = by
	th = nA
	ti = s7
	tj = s8
	goto fI
bM:
	s4 = 0
	s5 = s3
	s6 = s4
	s7 = s4
	s8 = gh
	goto bL
bN:
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
	ck = nN
	r = nP
	s = nQ
	goto r
fR:
	nL = nz + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = nL
	nM = b + 248
	if nL != 0 {
		ck = nM
		r = ch
		s = ci
		goto r
	}
	nN = nM
	nO = gd
	nP = ch
	nQ = ci
	goto bN
fP:
	q = m.Env.PyObject_GetIter(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	Bx = m.G1
	nA = 825
	if q != 0 {
		goto fV
	}
	d1 = Bx + 2848
	d2 = 0
	d3 = nA
	goto q
bF:
	*(*int32)(unsafe.Add(a, uint32(gc))) = nx + 1
	ch = gc
	ci = ny
	goto bG
fW:
	dt = *(*int32)(unsafe.Add(a, uint32(R)+16))
	nv = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nv {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = nv + 1
fX:
	gb = *(*int32)(unsafe.Add(a, uint32(R)+20))
	nw = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741824 <= nw {
		ch = gb
		ci = dt
		goto bG
	}
	nx = nw
	gc = gb
	ny = dt
	goto bF
bE:
	if cg < 3 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	ns = m.G1
	Bq = m.G25
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	Bs = m.Env.PyErr_Format(m, Br, ns+124907, b+80)
	a = m.M
	hY = ns + 2848
	goto ax
fO:
	nr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if nr == 2 {
		goto fW
	}
	cg = nr
	goto bE
fY:
	Bt = m.G1
	f9 = 0
	nt = 825
	if !(f9 <= cg) {
		d1 = Bt + 2848
		d2 = f9
		d3 = nt
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ga = m.G1
	if cg == 1 {
		goto fZ
	}
	nu = 30796
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ga + nu
	Bu = m.G25
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bw = m.Env.PyErr_Format(m, Bv, ga+60307, b+96)
	a = m.M
	d1 = ga + 2848
	d2 = f9
	d3 = nt
	goto q
fZ:
	nu = 125401
	goto f0
fV:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nB = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < nB {
		goto bO
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = nC
	if nC != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bO:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gf
	By = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(By)+112))
	by = m.T0[gg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if by == gf {
		nD = gf
		goto f1
	}
	cj = m.T0[gg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if cj != 0 {
		goto f2
	}
	nD = 1
f1:
	nE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nE {
		goto bP
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nF
	if nF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bP:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gh
	Bz = m.G1
	BA = Fn1525(m)
	a = m.M
	if BA != gh {
		s3 = Bz + 2848
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nD
	gi = m.G1
	if by != 0 {
		goto f3
	}
	nK = 30796
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gi + nK
	BE = m.G25
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	BG = m.Env.PyErr_Format(m, BF, gi+60307, b+112)
	a = m.M
	s3 = gi + 2848
	goto bM
f2:
	BB = m.G1
	nG = 0
	BC = m.T0[gg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	BD = Fn1531(m, BC)
	a = m.M
	if !(nG <= BD) {
		s5 = BB + 2848
		s6 = 0
		s7 = cj
		s8 = nG
		goto bL
	}
	nH = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(nH <= 1073741823) {
		ck = b + 240
		r = cj
		s = by
		goto r
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nI
	nJ = b + 240
	if nI == 0 {
		nN = nJ
		nO = q
		nP = cj
		nQ = by
		goto bN
	}
	ck = nJ
	r = cj
	s = by
	goto r
f3:
	nK = 125401
	goto f4
fS:
	BI = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[18])))
	BJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(BJ)+72))
	if nT == 0 {
		goto f5
	}
	BK = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, aw, nS)
	a = m.M
	J = BK
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = J
	BM = m.G1
	if J != 0 {
		goto f7
	}
	hN = BM + 2848
	hO = aw
	hP = gk
bQ:
	s0 = 0
	hR = hN
	hS = s0
	hT = hO
	hU = hP
	hV = s0
	hW = gj
	goto bH
f5:
	BL = m.Env.PyObject_GetAttr(m, aw, nS)
	a = m.M
	J = BL
	goto f6
f7:
	nU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < nU {
		goto bR
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nV
	if nV != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bR:
	BN = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[19])))
	BO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(BO)+72))
	if nX == 0 {
		goto f8
	}
	BP = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, l0, nW)
	a = m.M
	S = BP
f9:
	BR = m.G1
	if S != 0 {
		goto ga
	}
	s1 = BR + 2848
	s2 = 829
	goto fT
f8:
	BQ = m.Env.PyObject_GetAttr(m, l0, nW)
	a = m.M
	S = BQ
	goto f9
ga:
	BS = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[20])))
	BT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(BT)+72))
	if nZ == 0 {
		goto gb
	}
	BU = m.T0[nZ].(func(*base.Module, int32, int32) int32)(m, l0, nY)
	a = m.M
	gl = BU
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gl
	BW = m.G1
	if gl != 0 {
		goto gd
	}
	hN = BW + 2848
	hO = S
	hP = 832
	goto bQ
gb:
	BV = m.Env.PyObject_GetAttr(m, l0, nY)
	a = m.M
	gl = BV
	goto gc
gd:
	BX = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[21])))
	BY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(BY)+72))
	if n1 == 0 {
		goto ge
	}
	BZ = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, l0, n0)
	a = m.M
	du = BZ
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = du
	B1 = m.G1
	if du != 0 {
		goto gg
	}
	hN = B1 + 2848
	hO = S
	hP = 833
	goto bQ
ge:
	B0 = m.Env.PyObject_GetAttr(m, l0, n0)
	a = m.M
	du = B0
	goto gf
gg:
	B2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	B3 = m.G43
	if B2 == B3 {
		goto gh
	}
	cl = J
	dw = 0
	n6 = an
	n7 = -2147483646
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = du
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = B4
	B5 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cm
	if cm != 0 {
		goto gj
	}
	om = S
	on = dw
gk:
	B8 = m.G1
	oo = 0
	hR = B8 + 2848
	hS = oo
	hT = om
	hU = gk
	hV = on
	hW = oo
	goto bH
gh:
	dv = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < n2 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = n2 + 1
gl:
	n3 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < n3 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = n3 + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv
	n4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < n4 {
		goto bS
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = n5
	if n5 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bS:
	cl = dv
	dw = gm
	n6 = b + 192
	n7 = 3
	goto gi
gn:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = op
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1517(m, T, b+260, b+256, b+252)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oq {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = oq + 1
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[1])))
	ax = Fn1361(m, Ca)
	a = m.M
	if ax == 0 {
		gz = op
		goto bT
	}
	Cb = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[2])))
	Cc = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	os = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if os == 0 {
		goto gq
	}
	Cd = m.T0[os].(func(*base.Module, int32, int32) int32)(m, ax, or)
	a = m.M
	gr = Cd
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gr
	if gr != 0 {
		goto gs
	}
	gz = ax
bT:
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1343(m, Cp)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = C
	Fn1343(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
	Fn1343(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
	Fn1343(m, C)
	a = m.M
	Fn1343(m, C)
	a = m.M
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn1343(m, Cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1343(m, Cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = C
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn1343(m, Cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = C
	Ct = m.G57
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	oN = Fn1511(m, T, Cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = oN
	if oN == C {
		goto gt
	}
	oO = m.G1
	Fn1374(m, oO+50825, 836, oO+2848)
	a = m.M
	Fn1518(m, T, b+248, b+268, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < oP {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = oP + 1
gu:
	oQ = 0
	gA = 839
	Cv = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[1])))
	ay = Fn1361(m, Cw)
	a = m.M
	if ay != 0 {
		goto gv
	}
	cD = l0
	cE = gA
	cF = 0
	cG = oQ
s:
	EX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	EY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn1512(m, T, EX, EY, EZ)
	a = m.M
	E0 = m.G1
	sT = E0 + 2848
	sU = 0
	sV = cD
	sW = cE
	sX = cF
	sY = cG
gw:
	sZ = 0
	ab = sZ
	ac = sZ
	ad = sT
	j = b
	w = sU
	x = sV
	ae = sW
	y = sX
	af = r
	ag = A
	ah = s
	ai = B
	aj = n
	ak = sY
	goto c
gj:
	n8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < n8 {
		n9 = cm
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = n8 + 1
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	n9 = B6
gx:
	B7 = m.Env.PyObject_Vectorcall(m, cl, n6, n7, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = B7
	Fn1343(m, dw)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < oa {
		goto bU
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ob
	if ob != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bU:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+264))
	oc = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < oc {
		goto bV
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = od
	if od != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	oe = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < oe {
		goto bW
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = of
	if of != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	og = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < og {
		goto bX
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = oh
	if oh != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
bX:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < oj {
		goto bY
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ok
	if ok != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bY:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ol
	B = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if B != 0 {
		goto gn
	}
	om = ol
	on = oi
	goto gk
bZ:
	EU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	EV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	EW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn1512(m, T, EU, EV, EW)
	a = m.M
	sS = 0
	bb = sS
	bc = sS
	bd = b
	be = sQ
	bf = r
	bg = A
	bh = s
	bi = B
	bj = n
	bk = sR
	goto j
gq:
	Ce = m.Env.PyObject_GetAttr(m, ax, or)
	a = m.M
	gr = Ce
	goto gr
gs:
	ot = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ot {
		goto b0
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ou
	if ou != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
b0:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ov
	gs = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Cf = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	Cg = m.G43
	if Cf != Cg {
		cn = ov
		dx = -2147483647
		dy = z
		goto az
	}
	bz = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bz
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ow {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ow + 1
gy:
	ox = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < ox {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = ox + 1
gz:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gt
	gv = 2
	gw = b + 192
	oy = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < oy {
		cn = bz
		dx = gv
		dy = gw
		goto az
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = oz
	if oz != 0 {
		cn = bz
		dx = gv
		dy = gw
		goto az
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
	cn = bz
	dx = gv
	dy = gw
az:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	Ch = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Ch
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Cj = Fn1366(m, Ci, dy, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Cj
	Fn1343(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	oA = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < oA {
		goto b1
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = oB
	if oB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
b1:
	oC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = oC
	gy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	oD = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < oD {
		goto b2
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = oE
	if oE != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
b2:
	oF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = oF
	bA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bA == oF {
		gz = oC
		goto bT
	}
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oG
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	oH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oH {
		oI = n
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = oH + 1
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+268))
	oI = Ck
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oI
	Cl = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[23])))
	oJ = 0
	Cn = m.Env.PyObject_VectorcallMethod(m, Cm, b+192, int32(-2147483646), oJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Cn
	Co = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1343(m, Co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = oJ
	dz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dz == 0 {
		cD = oG
		cE = 843
		cF = 0
		cG = bA
		goto s
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < oK {
		goto b3
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = oL
	if oL != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	oM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < oM {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = oM + 1
gB:
	Fn1343(m, 0)
	a = m.M
	sQ = bA
	sR = bA
	goto bZ
gt:
	CD = m.G11
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	pc = Fn1511(m, T, CE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pc
	if pc != 0 {
		goto gC
	}
	pd = 0
	cD = C
	cE = 836
	cF = pd
	cG = pd
	goto s
gv:
	Cx = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[4])))
	Cy = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(Cy)+72))
	if oS == 0 {
		goto gD
	}
	Cz = m.T0[oS].(func(*base.Module, int32, int32) int32)(m, ay, oR)
	a = m.M
	aV = Cz
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aV
	if aV != 0 {
		goto gF
	}
	cD = l0
	cE = gA
	cF = ay
	cG = oQ
	goto s
gD:
	CA = m.Env.PyObject_GetAttr(m, ay, oR)
	a = m.M
	aV = CA
	goto gE
gF:
	oT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oT {
		goto b4
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oU
	if oU != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b4:
	CB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	CC = m.G43
	if CB == CC {
		goto gG
	}
	aW = l0
	cp = 0
	dA = -2147483647
	dB = z
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aV
	gD = Fn1366(m, aW, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gD
	Fn1343(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	oZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oZ {
		goto b5
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o0
	if o0 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b5:
	o1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < o2 {
		goto b6
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = o3
	if o3 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b6:
	gE = 0
	if gD == gE {
		cD = gE
		cE = gA
		cF = o1
		cG = gE
		goto s
	}
	o4 = 0
	Fn1343(m, o4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = o4
	gF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	o5 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < o5 {
		goto b7
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = o6
	if o6 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	o7 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < o7 {
		goto b8
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = o8
	if o8 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
b8:
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = o9
	gH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pa = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < pa {
		goto b9
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = pb
	if pb != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	sQ = gD
	sR = o9
	goto bZ
gG:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bB
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < oV {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = oV + 1
gH:
	oW = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < oW {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = oW + 1
gI:
	gB = 2
	gC = b + 192
	oX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < oX {
		aW = co
		cp = bB
		dA = gB
		dB = gC
		goto aA
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = oY
	if oY != 0 {
		aW = co
		cp = bB
		dA = gB
		dB = gC
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	aW = co
	cp = bB
	dA = gB
	dB = gC
	goto aA
gC:
	dC = *(*int32)(unsafe.Add(a, uint32(T)+88))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = gI
	if dC == gI {
		goto aB
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < pe {
		goto aB
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = pf
	if pf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
aB:
	CF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	CG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	CH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn1512(m, T, CF, CG, CH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	pg = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[8])))
	ph = Fn1361(m, CI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ph
	pi = 848
	if ph != 0 {
		goto gJ
	}
	hL = pg + 2848
	hM = pi
ca:
	sL = 0
	sM = hL
	sN = sL
	sO = hM
	sP = sL
gK:
	sT = sM
	sU = gI
	sV = sN
	sW = sO
	sX = sP
	sY = 0
	goto gw
gJ:
	bC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	CJ = m.G1
	if bC == 0 {
		hL = CJ + 2848
		hM = 849
		goto ca
	}
	CK = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[11])))
	CL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(CL)+72))
	if pk == 0 {
		goto gL
	}
	CM = m.T0[pk].(func(*base.Module, int32, int32) int32)(m, l0, pj)
	a = m.M
	aX = CM
gM:
	CO = m.G1
	if aX != 0 {
		goto gN
	}
	hL = CO + 2848
	hM = 850
	goto ca
gL:
	CN = m.Env.PyObject_GetAttr(m, l0, pj)
	a = m.M
	aX = CN
	goto gM
gN:
	pl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pl {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pl + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	CP = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	CQ = m.G43
	if CP != CQ {
		dD = an
		dE = -2147483647
		goto aC
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < pm {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = pm + 1
gP:
	pn = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < pn {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = pn + 1
gQ:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gL
	gN = 2
	gO = b + 192
	po = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < po {
		dD = gO
		dE = gN
		goto aC
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = pp
	if pp != 0 {
		dD = gO
		dE = gN
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
	dD = gO
	dE = gN
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	CR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = CR
	CS = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = az
	if az != 0 {
		goto gR
	}
	pC = aX
gS:
	CW = m.G1
	sM = CW + 2848
	sN = pC
	sO = pi
	sP = 0
	goto gK
gT:
	pD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pD {
		goto cb
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pE
	if pE != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cb:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gQ
	pF = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[16])))
	U = Fn1361(m, CX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	if U != 0 {
		goto gU
	}
	sz = pF + 2848
gV:
	sA = 0
	sB = sz
	sC = gQ
	sD = sA
	sE = sA
gW:
	sF = sB
	sG = sC
	sH = sD
	sI = sE
	sJ = 0
gX:
	sK = 0
	ab = sK
	ac = sK
	ad = sF
	j = b
	w = sG
	x = sH
	ae = 855
	y = sI
	af = r
	ag = A
	ah = s
	ai = B
	aj = t
	ak = sJ
	goto c
gR:
	pq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < pq {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = pq + 1
gY:
	CT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	CU = m.Env.PyObject_Vectorcall(m, CT, dD, dE, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = CU
	CV = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1343(m, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	pr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pr {
		goto cc
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ps
	if ps != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pt {
		goto cd
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pu
	if pu != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cd:
	pv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pv {
		goto ce
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pw
	if pw != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	px = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < px {
		goto cf
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = py
	if py != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pz = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < pz {
		goto cg
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = pA
	if pA != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
cg:
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = pB
	t = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if t != 0 {
		goto gT
	}
	pC = pB
	goto gS
gU:
	pG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pG {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pG + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	CY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	CZ = m.G43
	if CY == CZ {
		goto g0
	}
	aY = U
	dF = -2147483644
	dG = an
aD:
	C0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C1
	C2 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[5])))
	if aZ == 0 {
		goto g1
	}
	pL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pL {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pL + 1
g2:
	C3 = m.Env.PyObject_Vectorcall(m, aY, dG, dF, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = C3
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn1343(m, C4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	pM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pM {
		goto ch
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pN
	if pN != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	pO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pO {
		goto ci
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pP
	if pP != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ci:
	pQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pQ {
		goto cj
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pR
	if pR != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if V != 0 {
		goto g3
	}
g1:
	C5 = m.G1
	sz = C5 + 2848
	goto gV
g0:
	gR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gR
	bD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	pH = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < pH {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = pH + 1
g4:
	pI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pI {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = pI + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bD
	gS = 5
	gT = b + 192
	pJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pJ {
		aY = bD
		dF = gS
		dG = gT
		goto aD
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pK
	if pK != 0 {
		aY = bD
		dF = gS
		dG = gT
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aY = bD
	dF = gS
	dG = gT
	goto aD
g3:
	pS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	C6 = m.G21
	if pS == C6 {
		goto g6
	}
	C7 = m.G20
	if pS != C7 {
		goto g7
	}
	pT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if pT != 2 {
		cr = pT
		goto ck
	}
	pU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(pU)))
	pV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pV {
		pW = pU
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = pV + 1
	C8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	pW = C8
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cq
	gU = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(gU)))
	if pX <= 1073741823 {
		p3 = pX
		p4 = cq
		gY = gU
		goto cl
	}
	ct = cq
	cu = gU
cm:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	p5 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if p5 <= 1073741823 {
		goto g9
	}
	cw = b + 264
	W = ct
	X = cu
t:
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qn {
		goto cn
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qo
	if qo != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qp {
		goto co
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qq
	if qq != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
co:
	qr = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[17])))
	aA = Fn1361(m, Dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aA
	cx = 0
	g4 = 858
	if aA != 0 {
		goto ha
	}
	bI = qr + 2848
	bJ = cx
	bK = g4
h:
	d0 = 0
	sq = d0
	sr = bI
	ss = d0
	st = bJ
	su = bK
	sv = d0
	sw = B
	sx = d0
hb:
	ab = sq
	ac = 0
	ad = sr
	j = b
	w = ss
	x = st
	ae = su
	y = sv
	af = X
	ag = A
	ah = W
	ai = sw
	aj = t
	ak = sx
	goto c
e:
	sy = 0
	sB = bL
	sC = sy
	sD = bM
	sE = sy
	goto gW
cp:
	m.Env.X_Py_Dealloc(m, qk)
	a = m.M
	cw = qj
	W = ql
	X = qm
	goto t
g9:
	qh = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = qh
	qi = b + 264
	if qh != 0 {
		cw = qi
		W = ct
		X = cu
		goto t
	}
	qj = qi
	qk = gZ
	ql = ct
	qm = cu
	goto cp
g7:
	u = m.Env.PyObject_GetIter(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = u
	Dg = m.G1
	if u != 0 {
		goto hc
	}
	bL = Dg + 2848
	bM = 0
	goto e
cl:
	*(*int32)(unsafe.Add(a, uint32(gY))) = p3 + 1
	ct = p4
	cu = gY
	goto cm
hd:
	cs = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cs
	p1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < p1 {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = p1 + 1
he:
	gX = *(*int32)(unsafe.Add(a, uint32(V)+20))
	p2 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741824 <= p2 {
		ct = cs
		cu = gX
		goto cm
	}
	p3 = p2
	p4 = cs
	gY = gX
	goto cl
ck:
	if cr < 3 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pZ = m.G1
	C9 = m.G25
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	Db = m.Env.PyErr_Format(m, Da, pZ+124907, b+32)
	a = m.M
	bL = pZ + 2848
	bM = 0
	goto e
g6:
	pY = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if pY == 2 {
		goto hd
	}
	cr = pY
	goto ck
hf:
	Dc = m.G1
	gV = 0
	if !(gV <= cr) {
		bL = Dc + 2848
		bM = gV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	gW = m.G1
	if cr == 1 {
		goto hg
	}
	p0 = 30796
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + p0
	Dd = m.G25
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	Df = m.Env.PyErr_Format(m, De, gW+60307, b+48)
	a = m.M
	bL = gW + 2848
	bM = gV
	goto e
hg:
	p0 = 125401
	goto hh
hc:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	p6 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < p6 {
		goto cq
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = p7
	if p7 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
cq:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g1
	Dh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(Dh)+112))
	bE = m.T0[g2].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bE
	if bE == g1 {
		p8 = g1
		goto hi
	}
	cv = m.T0[g2].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if cv != 0 {
		goto hj
	}
	p8 = 1
hi:
	p9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < p9 {
		goto cr
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = qa
	if qa != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cr:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dH
	Di = m.G1
	Dj = Fn1525(m)
	a = m.M
	if Dj != dH {
		bL = Di + 2848
		bM = dH
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p8
	g3 = m.G1
	if bE != 0 {
		goto hk
	}
	qg = 30796
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3 + qg
	Dn = m.G25
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	Dp = m.Env.PyErr_Format(m, Do, g3+60307, b+64)
	a = m.M
	bL = g3 + 2848
	bM = dH
	goto e
hj:
	Dk = m.G1
	qb = 0
	Dl = m.T0[g2].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	Dm = Fn1531(m, Dl)
	a = m.M
	if !(qb <= Dm) {
		qc = 0
		sF = Dk + 2848
		sG = qc
		sH = cv
		sI = qc
		sJ = qb
		goto gX
	}
	qd = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(qd <= 1073741823) {
		cw = b + 232
		W = bE
		X = cv
		goto t
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = qe
	qf = b + 232
	if qe == 0 {
		qj = qf
		qk = u
		ql = bE
		qm = cv
		goto cp
	}
	cw = qf
	W = bE
	X = cv
	goto t
hk:
	qg = 125401
	goto hl
ha:
	Dr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[18])))
	Ds = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(Ds)+72))
	if qt == 0 {
		goto hm
	}
	Dt = m.T0[qt].(func(*base.Module, int32, int32) int32)(m, aA, qs)
	a = m.M
	K = Dt
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = K
	Dv = m.G1
	if K != 0 {
		goto ho
	}
	bI = Dv + 2848
	bJ = cx
	bK = g4
	goto h
hm:
	Du = m.Env.PyObject_GetAttr(m, aA, qs)
	a = m.M
	K = Du
	goto hn
ho:
	qu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < qu {
		goto cs
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = qv
	if qv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cs:
	Dw = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[19])))
	Dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(Dx)+72))
	if qx == 0 {
		goto hp
	}
	Dy = m.T0[qx].(func(*base.Module, int32, int32) int32)(m, l0, qw)
	a = m.M
	dI = Dy
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dI
	DA = m.G1
	if dI != 0 {
		goto hr
	}
	bI = DA + 2848
	bJ = cx
	bK = 859
	goto h
hp:
	Dz = m.Env.PyObject_GetAttr(m, l0, qw)
	a = m.M
	dI = Dz
	goto hq
hr:
	DB = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[20])))
	DC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(DC)+72))
	if qz == 0 {
		goto hs
	}
	DD = m.T0[qz].(func(*base.Module, int32, int32) int32)(m, l0, qy)
	a = m.M
	g5 = DD
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g5
	DF = m.G1
	if g5 != 0 {
		goto hu
	}
	bI = DF + 2848
	bJ = cx
	bK = 862
	goto h
hs:
	DE = m.Env.PyObject_GetAttr(m, l0, qy)
	a = m.M
	g5 = DE
	goto ht
hu:
	DG = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[21])))
	DH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(DH)+72))
	if qB == 0 {
		goto hv
	}
	DI = m.T0[qB].(func(*base.Module, int32, int32) int32)(m, l0, qA)
	a = m.M
	a0 = DI
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a0
	DK = m.G1
	if a0 != 0 {
		goto hx
	}
	bI = DK + 2848
	bJ = cx
	bK = 863
	goto h
hv:
	DJ = m.Env.PyObject_GetAttr(m, l0, qA)
	a = m.M
	a0 = DJ
	goto hw
hx:
	DL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	DM = m.G43
	if DL == DM {
		goto hy
	}
	qG = -2147483646
	cy = K
	dK = 0
	qH = an
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a0
	DN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = DN
	DO = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cz
	if cz != 0 {
		goto hA
	}
	qV = dK
hB:
	DR = m.G1
	bI = DR + 2848
	bJ = qV
	bK = g4
	goto h
hy:
	dJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	qC = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < qC {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = qC + 1
hC:
	qD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < qD {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = qD + 1
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dJ
	qE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qE {
		goto ct
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qF
	if qF != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ct:
	qG = 3
	cy = dJ
	dK = g6
	qH = b + 192
	goto hz
hE:
	qW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qW {
		goto cu
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qX
	if qX != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cu:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dL
	qY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < qY {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = qY + 1
hF:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aB
	qZ = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[1])))
	aC = Fn1361(m, DS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aC
	if aC != 0 {
		goto hG
	}
	hC = qZ + 2848
	hD = dL
cv:
	hE = 0
	hF = hC
	hG = hE
	hH = hD
	hI = 865
	hJ = hE
	hK = hE
cw:
	sq = 0
	sr = hF
	ss = hG
	st = hH
	su = hI
	sv = hJ
	sw = aB
	sx = hK
	goto hb
hA:
	qI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qI {
		qJ = cz
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = qI + 1
	DP = *(*int32)(unsafe.Add(a, uint32(b)+268))
	qJ = DP
hH:
	DQ = m.Env.PyObject_Vectorcall(m, cy, qH, qG, qJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = DQ
	Fn1343(m, dK)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	qK = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < qK {
		goto cx
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = qL
	if qL != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	qM = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < qM {
		goto cy
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = qN
	if qN != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	qO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < qO {
		goto cz
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = qP
	if qP != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	qQ = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < qQ {
		goto cA
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = qR
	if qR != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	qS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qS {
		goto cB
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qT
	if qT != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cB:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = qU
	aB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aB != 0 {
		goto hE
	}
	qV = qU
	goto hB
hG:
	DT = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[2])))
	DU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(DU)+72))
	if q1 == 0 {
		goto hI
	}
	DV = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, aC, q0)
	a = m.M
	ha = DV
hJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ha
	DX = m.G1
	if ha != 0 {
		goto hK
	}
	hC = DX + 2848
	hD = dL
	goto cv
hI:
	DW = m.Env.PyObject_GetAttr(m, aC, q0)
	a = m.M
	ha = DW
	goto hJ
hK:
	q2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < q2 {
		goto cC
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = q3
	if q3 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cC:
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q4
	hb = *(*int32)(unsafe.Add(a, uint32(b)+268))
	DY = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	DZ = m.G43
	if DY != DZ {
		cA = q4
		dM = -2147483647
		dN = z
		goto aE
	}
	bF = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bF
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	q5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < q5 {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = q5 + 1
hL:
	q6 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < q6 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = q6 + 1
hM:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hc
	he = 2
	hf = b + 192
	q7 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < q7 {
		cA = bF
		dM = he
		dN = hf
		goto aE
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = q8
	if q8 != 0 {
		cA = bF
		dM = he
		dN = hf
		goto aE
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	cA = bF
	dM = he
	dN = hf
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cA
	D0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D0
	D1 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	D2 = Fn1366(m, D1, dN, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = D2
	Fn1343(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	q9 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < q9 {
		goto cD
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = ra
	if ra != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
cD:
	rb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = rb
	hh = *(*int32)(unsafe.Add(a, uint32(b)+268))
	rc = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < rc {
		goto cE
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = rd
	if rd != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	D3 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if h == 0 {
		hC = D3 + 2848
		hD = rb
		goto cv
	}
	hi = 0
	Fn1343(m, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = t
	re = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < re {
		rf = t
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = re + 1
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	rf = D4
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rf
	rg = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[23])))
	rh = 0
	D6 = m.Env.PyObject_VectorcallMethod(m, D5, b+192, int32(-2147483646), rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = D6
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1343(m, D7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rh
	dO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dO != 0 {
		goto hO
	}
	dX = rg + 2848
	dY = hi
	dZ = 866
aF:
	sm = dX
	sn = 0
	so = dY
	sp = dZ
hP:
	hF = sm
	hG = sn
	hH = so
	hI = sp
	hJ = 0
	hK = h
	goto cw
hO:
	ri = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ri {
		goto cF
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = rj
	if rj != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	D8 = m.G31
	if l3 == D8 {
		goto cG
	}
	D9 = m.G30
	if l3 == D9 {
		goto cG
	}
	Ea = m.G5
	if l3 != Ea {
		goto hQ
	}
cG:
	Eb = m.G31
	rm = base.B2i32(l3 == Eb)
hR:
	if rm == 0 {
		goto hS
	}
	rn = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[24])))
	hj = Fn1361(m, Ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hj
	ro = 0
	rp = 868
	if hj != 0 {
		goto hT
	}
	dX = rn + 2848
	dY = ro
	dZ = rp
	goto aF
hQ:
	Ec = m.G1
	rk = 0
	rl = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if rk <= rl {
		rm = rl
		goto hR
	}
	dX = Ec + 2848
	dY = rk
	dZ = 867
	goto aF
aG:
	sl = 0
	hF = hB
	hG = 0
	hH = sl
	hI = 869
	hJ = sl
	hK = h
	goto cw
hS:
	rJ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = rJ
	if rJ != 0 {
		goto hU
	}
	rM = 0
	rN = 873
hV:
	rO = 0
	hx = rM
	hy = rN
	hz = rO
	hA = rO
cH:
	Fn1343(m, hA)
	a = m.M
	Fn1343(m, hz)
	a = m.M
	ET = m.G1
	sm = ET + 2848
	sn = 0
	so = hx
	sp = hy
	goto hP
hT:
	Ee = m.G1
	rq = m.Env.PyObject_IsInstance(m, h, hj)
	a = m.M
	if rq == -1 {
		dX = Ee + 2848
		dY = ro
		dZ = rp
		goto aF
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+264))
	rr = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < rr {
		goto cI
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = rs
	if rs != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
cI:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = rt
	if rq == rt {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	ru = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ru {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ru + 1
hX:
	rv = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[1])))
	cB = Fn1361(m, Ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cB
	if cB != 0 {
		goto hY
	}
	hB = rv + 2848
	goto aG
hW:
	rI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rI {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = rI + 1
hZ:
	ho = 0
	Fn1343(m, ho)
	a = m.M
	bb = ho
	bc = ho
	bd = b
	be = h
	bf = X
	bg = A
	bh = W
	bi = aB
	bj = t
	bk = h
	goto j
hY:
	Eg = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[9])))
	Eh = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	rx = *(*int32)(unsafe.Add(a, uint32(Eh)+72))
	if rx == 0 {
		goto h0
	}
	Ei = m.T0[rx].(func(*base.Module, int32, int32) int32)(m, cB, rw)
	a = m.M
	a1 = Ei
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a1
	Ek = m.G1
	if a1 != 0 {
		goto h2
	}
	hB = Ek + 2848
	goto aG
h0:
	Ej = m.Env.PyObject_GetAttr(m, cB, rw)
	a = m.M
	a1 = Ej
	goto h1
h2:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ry = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < ry {
		goto cJ
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = rz
	if rz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a1
	El = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = El
	Em = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cC
	if cC == 0 {
		goto h3
	}
	rA = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rA {
		rB = cC
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = rA + 1
	En = *(*int32)(unsafe.Add(a, uint32(b)+248))
	rB = En
h4:
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[26])))
	Eq = m.Env.PyObject_VectorcallMethod(m, Ep, b+192, int32(-2147483647), rB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Eq
	Er = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1343(m, Er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	rC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < rC {
		goto cK
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = rD
	if rD != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	rE = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < rE {
		goto cL
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = rF
	if rF != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
cL:
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if rH != 0 {
		goto h5
	}
h3:
	Es = m.G1
	hB = Es + 2848
	goto aG
h5:
	hn = 0
	Fn1343(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hn
	bb = hn
	bc = rG
	bd = b
	be = rH
	bf = X
	bg = A
	bh = W
	bi = aB
	bj = t
	bk = h
	goto j
h6:
	Ez = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn1343(m, Ez)
	a = m.M
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dP
	EA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	EB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bG = EA
	rP = dP
	dR = dQ
	dS = dQ
h7:
	EC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ED = Fn1514(m, rP, EC, b+224, b+232, b+268, EB)
	a = m.M
	switch ED + 1 {
	case 0:
		sg = bG
		sh = 879
		si = dR
		sj = dQ
		sk = dS
		goto h8
	case 1:
		goto h9
	default:
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn1343(m, dS)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1343(m, dR)
	a = m.M
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rQ
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[24])))
	bH = Fn1361(m, EF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bH
	rR = 876
	if bH == rQ {
		hs = bG
		ht = rR
		goto aH
	}
	rS = m.Env.PyObject_IsInstance(m, o, bH)
	a = m.M
	if rS == -1 {
		hs = bG
		ht = rR
		goto aH
	}
	rT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < rT {
		goto cM
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = rU
	if rU != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cM:
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = rV
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if rS == rV {
		goto ia
	}
	if 1073741823 < dU {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dU + 1
ib:
	rW = 875
	EG = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[1])))
	aD = Fn1361(m, EH)
	a = m.M
	if aD != 0 {
		goto ic
	}
	hu = 0
	hv = rW
	hw = o
cN:
	sg = hu
	sh = hv
	si = o
	sj = hw
	sk = dT
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = sg
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = sj
	hx = 0
	hy = sh
	hz = si
	hA = sk
	goto cH
hU:
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = rK
	Et = m.G5
	if h != Et {
		goto id
	}
	rL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rL + 25667
	Eu = m.G4
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)))
	Ew = m.Env.PyErr_Format(m, Ev, rL+125044, b+16)
	a = m.M
ie:
	rM = rK
	rN = 879
	goto hV
id:
	Ex = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[27])))
	dP = Fn1524(m, h, 0, Ey, b+228, b+244)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dP
	if dP != 0 {
		goto h6
	}
	goto ie
aH:
	hu = hs
	hv = ht
	hw = 0
	goto cN
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bG
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = sd
	hr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	se = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < se {
		goto cO
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = sf
	if sf != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
cO:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dW
	Fn1343(m, dS)
	a = m.M
	Fn1343(m, dR)
	a = m.M
	ES = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1343(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dW
	eS = sd
	eT = dW
	eU = b
	eV = ES
	eW = X
	eX = A
	eY = W
	eZ = aB
	e0 = t
	e1 = h
	goto aT
cP:
	EP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	EQ = m.Env.PyDict_SetItem(m, EP, dT, sa)
	a = m.M
	if EQ == 0 {
		goto ig
	}
	hs = hp
	ht = 874
	goto aH
ia:
	if 1073741823 < dU {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dU + 1
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	hp = bG
	sa = o
	goto cP
ic:
	EI = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[9])))
	EJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(EJ)+72))
	if rY == 0 {
		goto ii
	}
	EK = m.T0[rY].(func(*base.Module, int32, int32) int32)(m, aD, rX)
	a = m.M
	a2 = EK
ij:
	if a2 != 0 {
		goto ik
	}
	hu = aD
	hv = rW
	hw = o
	goto cN
ii:
	EL = m.Env.PyObject_GetAttr(m, aD, rX)
	a = m.M
	a2 = EL
	goto ij
ik:
	rZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < rZ {
		goto cQ
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = r0
	if r0 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	EM = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[25])))
	if a3 != 0 {
		goto il
	}
	r7 = a2
	r8 = o
im:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = r8
	hx = r7
	hy = 875
	hz = o
	hA = dT
	goto cH
in:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dV
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = r9
	hp = r9
	sa = dV
	goto cP
il:
	r1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < r1 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = r1 + 1
io:
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[26])))
	dV = m.Env.PyObject_VectorcallMethod(m, EO, b+192, int32(-2147483647), a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dV
	Fn1343(m, o)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < r2 {
		goto cR
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = r3
	if r3 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cR:
	r4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < r4 {
		goto cS
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = r5
	if r5 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cS:
	if dV != 0 {
		goto in
	}
	r6 = 0
	r7 = r6
	r8 = r6
	goto im
ig:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	sb = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < sb {
		goto cT
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = sc
	if sc != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	ER = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bG = hp
	rP = ER
	dR = o
	dS = dT
	goto h7
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d9
	if d9 != 0 {
		goto ip
	}
	eG = 0
	eH = 772
	goto l
u:
	Fj = m.Env.PyErr_GivenExceptionMatches(m, aF, L)
	a = m.M
	d9 = Fj
	goto aI
ba:
	tX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = tX
	eG = tX
	eH = 772
	goto l
eF:
	E4 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+84))
	if -1 < E5 {
		goto v
	}
	if -1 < tL {
		goto v
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	if E6&1073741824 == 0 {
		goto v
	}
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+87)))
	if E7&64 == 0 {
		goto v
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a4)+172))
	if h2 == 0 {
		goto iq
	}
	tM = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	if tM < 1 {
		goto bc
	}
	h3 = h2 + 16
	tN = tM
ir:
	E8 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if E8 == aE {
		goto P
	}
	tO = tN + -1
	if tO == 0 {
		goto bc
	}
	h3 = h3 + 4
	tN = tO
	goto ir
v:
	Fa = m.Env.PyErr_GivenExceptionMatches(m, a4, aE)
	a = m.M
	d8 = Fa
	goto bb
iq:
	h4 = a4
is:
	if h4 == 0 {
		goto it
	}
	tP = *(*int32)(unsafe.Add(a, uint32(h4)+128))
	if tP == aE {
		goto P
	}
	h4 = tP
	goto is
it:
	E9 = m.G14
	d8 = base.B2i32(aE == E9)
	goto bb
eG:
	Fc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(Fc)+84))
	if tQ&67108864 != 0 {
		Fd = Fn1523(m, aF, L)
		a = m.M
		d9 = Fd
		goto aI
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+84))
	if -1 < Ff {
		goto u
	}
	if -1 < tQ {
		goto u
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if Fg&1073741824 == 0 {
		goto u
	}
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if Fh&64 == 0 {
		goto u
	}
	tR = 1
	if aF == L {
		cH = tR
		goto i
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if h6 == 0 {
		goto iu
	}
	tS = *(*int32)(unsafe.Add(a, uint32(h6)+8))
	if 1 <= tS {
		goto iv
	}
	tW = 0
iw:
	d9 = tW
	goto aI
i:
	tW = cH
	goto iw
iu:
	h9 = aF
ix:
	if h9 == 0 {
		goto iy
	}
	tV = *(*int32)(unsafe.Add(a, uint32(h9)+128))
	if tV != L {
		h9 = tV
		goto ix
	}
	cH = tR
	goto i
iv:
	h7 = h6 + 16
	h8 = tS + -1
iz:
	tT = *(*int32)(unsafe.Add(a, uint32(h7)))
	tU = base.B2i32(tT == L)
	if tT == L {
		cH = tU
		goto i
	}
	if h8 != 0 {
		h7 = h7 + 4
		h8 = h8 + -1
		goto iz
	}
	cH = tU
	goto i
iy:
	Fi = m.G14
	cH = base.B2i32(L == Fi)
	goto i
ip:
	tY = *(*int32)(unsafe.Add(a, uint32(I)+88))
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = tZ
	if tY == tZ {
		goto an
	}
	ea = tY
	goto eH
eJ:
	t5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t5 == 0 {
		goto cU
	}
	Fp = m.G11
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)))
	Fr = m.Env.PyErr_GivenExceptionMatches(m, t5, Fq)
	a = m.M
	if Fr != 0 {
		goto iA
	}
	t6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = t6
	Fs = m.G1
	d = Fs + 2848
	e = t6
	f = 779
	goto a
cU:
	t7 = Fn1377(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = t7
	Ft = m.G1
	if t7 != 0 {
		goto eL
	}
	d = Ft + 2848
	e = 0
	f = 779
	goto a
iA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cU
eM:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fv = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	Fw = m.G43
	if Fv != Fw {
		ec = -2147483647
		ed = z
		goto aJ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	ub = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < ub {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = ub + 1
iB:
	uc = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < uc {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = uc + 1
iC:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = id
	ig = 2
	ih = b + 192
	ud = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < ud {
		ec = ig
		ed = ih
		goto aJ
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = ue
	if ue != 0 {
		ec = ig
		ed = ih
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
	ec = ig
	ed = ih
aJ:
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Fx
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Fy
	Fz = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[25])))
	if a5 == 0 {
		goto iD
	}
	uf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uf {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = uf + 1
iE:
	FA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	N = m.Env.PyObject_Vectorcall(m, FA, ed, ec, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = N
	ee = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ee == 0 {
		goto aK
	}
	ug = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ug {
		goto aK
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = uh
	if uh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ui = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ui {
		goto cV
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = uj
	if uj != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	uk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uk {
		goto cW
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ul
	if ul != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cW:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+248))
	um = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < um {
		goto cX
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = un
	if un != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if N != 0 {
		goto iF
	}
iD:
	FB = m.G1
	d = FB + 2848
	e = t9
	f = ua
	goto a
iF:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ik
	uo = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	FD = *(*int32)(unsafe.Add(a, uint32(FC)+84))
	FE = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[0])))
	il = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[16])))
	FF = *(*int32)(unsafe.Add(a, uint32(il)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, FE, il, FF)
	a = m.M
	if cI == ik {
		goto iG
	}
	up = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < up {
		Y = cI
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = up + 1
	Y = cI
	goto S
iG:
	uq = m.Env.PyErr_Occurred(m)
	a = m.M
	if uq == 0 {
		goto cY
	}
	FG = m.G1
	FH = m.G11
	FI = *(*int32)(unsafe.Add(a, uint32(FH)))
	FJ = m.Env.PyErr_GivenExceptionMatches(m, uq, FI)
	a = m.M
	if FJ != 0 {
		goto iH
	}
	jt = FG + 2848
	goto R
cY:
	FK = m.G1
	ur = Fn1377(m, il)
	a = m.M
	if ur != 0 {
		Y = ur
		goto S
	}
	jt = FK + 2848
	goto R
iH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cY
dT:
	ef = FM
	goto dU
dW:
	im = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = im
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ut = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < ut {
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = ut + 1
iI:
	uu = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < uu {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = uu + 1
iJ:
	in = 5
	io = b + 192
	uv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < uv {
		eg = in
		aG = cJ
		eh = io
		goto T
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = uw
	if uw != 0 {
		eg = in
		aG = cJ
		eh = io
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	eg = in
	aG = cJ
	eh = io
	goto T
iK:
	uK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	FW = m.G21
	if uK == FW {
		goto iL
	}
	FX = m.G20
	if uK != FX {
		goto iM
	}
	uL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uL != 2 {
		cL = uL
		goto cZ
	}
	uM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(uM)))
	uN = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < uN {
		uO = uM
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(ir))) = uN + 1
	FY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	uO = FY
iN:
	is = *(*int32)(unsafe.Add(a, uint32(uO)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < uP {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = uP + 1
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = is
	cM = ir
c0:
	uW = *(*int32)(unsafe.Add(a, uint32(i)))
	if uW <= 1073741823 {
		goto iP
	}
	cN = b + 236
	O = cM
w:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = iB
	cO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iB
	iC = 784
	vg = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[17])))
	aH = Fn1361(m, Gi)
	a = m.M
	if aH != 0 {
		goto iQ
	}
	wz = vg + 2848
	wA = iC
iR:
	wB = 0
	jn = wz
	jo = wB
	jp = wA
	jq = wB
c1:
	cU = 0
	ab = cU
	ac = cO
	ad = jn
	j = b
	w = iB
	x = jo
	ae = jp
	y = jq
	af = cU
	ag = cU
	ah = O
	ai = cU
	aj = N
	ak = cU
	goto c
dX:
	ux = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ux {
		uy = cK
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ux + 1
	FT = *(*int32)(unsafe.Add(a, uint32(b)+268))
	uy = FT
iS:
	FU = m.Env.PyObject_Vectorcall(m, aG, eh, eg, uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = FU
	ei = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ei == 0 {
		goto aL
	}
	uz = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < uz {
		goto aL
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = uA
	if uA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(b)+264))
	uB = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < uB {
		goto c2
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = uC
	if uC != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	uD = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < uD {
		goto c3
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = uE
	if uE != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
c3:
	uF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < uG {
		goto c4
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = uH
	if uH != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
c4:
	i = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if i != 0 {
		goto iK
	}
	uI = uF
	goto dY
aM:
	ju = jr
	jv = 0
	jw = bO
	jx = uY
	jy = js
	goto Q
c5:
	m.Env.X_Py_Dealloc(m, vd)
	a = m.M
	cN = ve
	O = vf
	goto w
iP:
	vb = uW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = vb
	vc = b + 236
	if vb != 0 {
		cN = vc
		O = cM
		goto w
	}
	vd = i
	ve = vc
	vf = cM
	goto c5
iM:
	uX = m.Env.PyObject_GetIter(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = uX
	F6 = m.G1
	uY = 781
	if uX != 0 {
		goto iT
	}
	ey = F6 + 2848
	ez = uY
	eA = 0
	goto m
iU:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+16))
	uU = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < uU {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = uU + 1
iV:
	iv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iv
	uV = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < uV {
		cM = ej
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = uV + 1
	cM = ej
	goto c0
cZ:
	if cL < 3 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	uR = m.G1
	FZ = m.G25
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	F1 = m.Env.PyErr_Format(m, F0, uR+124907, b+144)
	a = m.M
	jt = uR + 2848
	goto R
iL:
	uQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uQ == 2 {
		goto iU
	}
	cL = uQ
	goto cZ
iW:
	F2 = m.G1
	it = 0
	uS = 781
	if !(it <= cL) {
		ey = F2 + 2848
		ez = uS
		eA = it
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	iu = m.G1
	if cL == 1 {
		goto iX
	}
	uT = 30796
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iu + uT
	F3 = m.G25
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	F5 = m.Env.PyErr_Format(m, F4, iu+60307, b+160)
	a = m.M
	ey = iu + 2848
	ez = uS
	eA = it
	goto m
iX:
	uT = 125401
	goto iY
iT:
	uZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < uZ {
		goto c6
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u0
	if u0 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c6:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iw
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	F7 = *(*int32)(unsafe.Add(a, uint32(u1)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(F7)+112))
	bO = m.T0[ix].(func(*base.Module, int32) int32)(m, u1)
	a = m.M
	if bO == iw {
		u3 = iw
		goto iZ
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	u2 = m.T0[ix].(func(*base.Module, int32) int32)(m, F8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u2
	if u2 != 0 {
		goto i0
	}
	u3 = 1
iZ:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+264))
	u4 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < u4 {
		goto c7
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = u5
	if u5 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
c7:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ek
	F9 = m.G1
	Ga = Fn1525(m)
	a = m.M
	if Ga != ek {
		jr = F9 + 2848
		js = ek
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u3
	iA = m.G1
	if bO != 0 {
		goto i1
	}
	va = 30796
i2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iA + va
	Gf = m.G25
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)))
	Gh = m.Env.PyErr_Format(m, Gg, iA+60307, b+176)
	a = m.M
	jr = iA + 2848
	js = ek
	goto aM
i0:
	Gb = m.G1
	u6 = 0
	Gc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Gd = m.T0[ix].(func(*base.Module, int32) int32)(m, Gc)
	a = m.M
	Ge = Fn1531(m, Gd)
	a = m.M
	if !(u6 <= Ge) {
		jr = Gb + 2848
		js = u6
		goto aM
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+264))
	u7 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if !(u7 <= 1073741823) {
		cN = b + 264
		O = bO
		goto w
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = u8
	u9 = b + 264
	if u8 == 0 {
		vd = iz
		ve = u9
		vf = bO
		goto c5
	}
	cN = u9
	O = bO
	goto w
i1:
	va = 125401
	goto i2
iQ:
	Gj = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[18])))
	Gk = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(Gk)+72))
	if vi == 0 {
		goto i3
	}
	Gl = m.T0[vi].(func(*base.Module, int32, int32) int32)(m, aH, vh)
	a = m.M
	iD = Gl
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iD
	Gn = m.G1
	if iD != 0 {
		goto i5
	}
	jk = Gn + 2848
	jl = aH
	jm = iC
c8:
	jn = jk
	jo = jl
	jp = jm
	jq = 0
	goto c1
i3:
	Gm = m.Env.PyObject_GetAttr(m, aH, vh)
	a = m.M
	iD = Gm
	goto i4
i5:
	vj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < vj {
		goto c9
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = vk
	if vk != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
c9:
	Go = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[19])))
	Gp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vm = *(*int32)(unsafe.Add(a, uint32(Gp)+72))
	if vm == 0 {
		goto i6
	}
	Gq = m.T0[vm].(func(*base.Module, int32, int32) int32)(m, l0, vl)
	a = m.M
	Z = Gq
i7:
	Gs = m.G1
	if Z != 0 {
		goto i8
	}
	wz = Gs + 2848
	wA = 785
	goto iR
i6:
	Gr = m.Env.PyObject_GetAttr(m, l0, vl)
	a = m.M
	Z = Gr
	goto i7
i8:
	Gt = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[20])))
	Gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(Gu)+72))
	if vo == 0 {
		goto i9
	}
	Gv = m.T0[vo].(func(*base.Module, int32, int32) int32)(m, l0, vn)
	a = m.M
	iE = Gv
ja:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iE
	Gx = m.G1
	if iE != 0 {
		goto jb
	}
	jk = Gx + 2848
	jl = Z
	jm = 788
	goto c8
i9:
	Gw = m.Env.PyObject_GetAttr(m, l0, vn)
	a = m.M
	iE = Gw
	goto ja
jb:
	Gy = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[21])))
	Gz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vq = *(*int32)(unsafe.Add(a, uint32(Gz)+72))
	if vq == 0 {
		goto jc
	}
	GA = m.T0[vq].(func(*base.Module, int32, int32) int32)(m, l0, vp)
	a = m.M
	a6 = GA
jd:
	GC = m.G1
	if a6 != 0 {
		goto je
	}
	jk = GC + 2848
	jl = Z
	jm = 789
	goto c8
jc:
	GB = m.Env.PyObject_GetAttr(m, l0, vp)
	a = m.M
	a6 = GB
	goto jd
je:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	GD = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	GE = m.G43
	if GD != GE {
		el = -2147483646
		em = an
		goto aN
	}
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	vr = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < vr {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = vr + 1
jf:
	vs = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < vs {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = vs + 1
jg:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iH
	iJ = 3
	iK = b + 192
	vt = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < vt {
		el = iJ
		em = iK
		goto aN
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = vu
	if vu != 0 {
		el = iJ
		em = iK
		goto aN
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
	el = iJ
	em = iK
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Z
	GF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = GF
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	GG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = GG
	GH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aI
	if aI != 0 {
		goto jh
	}
	vI = Z
	vJ = a6
ji:
	GK = m.G1
	jn = GK + 2848
	jo = vI
	jp = iC
	jq = vJ
	goto c1
jj:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = en
	vK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < vK {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = vK + 1
jk:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	vL = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	aJ = Fn1361(m, GL)
	a = m.M
	if aJ != 0 {
		goto jl
	}
	vM = 0
	jg = vL + 2848
	jh = vM
	ji = en
	jj = vM
da:
	ex = 0
	ab = ex
	ac = cO
	ad = jg
	j = b
	w = jh
	x = ji
	ae = 791
	y = jj
	af = ex
	ag = ex
	ah = O
	ai = g
	aj = N
	ak = ex
	goto c
jh:
	vv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < vv {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = vv + 1
jm:
	GI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	g = m.Env.PyObject_Vectorcall(m, GI, em, el, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1343(m, GJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	vw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < vw {
		goto db
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = vx
	if vx != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
db:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vy = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < vy {
		goto dc
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = vz
	if vz != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	vA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < vA {
		goto dd
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = vB
	if vB != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dd:
	vC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < vC {
		goto de
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = vD
	if vD != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
de:
	vE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = vE
	iM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	vF = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < vF {
		goto df
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = vG
	if vG != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
df:
	vH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = vH
	if g != 0 {
		goto jj
	}
	vI = vH
	vJ = vE
	goto ji
jl:
	GM = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[2])))
	GN = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	vO = *(*int32)(unsafe.Add(a, uint32(GN)+72))
	if vO == 0 {
		goto jn
	}
	GO = m.T0[vO].(func(*base.Module, int32, int32) int32)(m, aJ, vN)
	a = m.M
	iN = GO
jo:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iN
	GQ = m.G1
	if iN != 0 {
		goto jp
	}
	jg = GQ + 2848
	jh = 0
	ji = en
	jj = aJ
	goto da
jn:
	GP = m.Env.PyObject_GetAttr(m, aJ, vN)
	a = m.M
	iN = GP
	goto jo
jp:
	vP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < vP {
		goto dg
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = vQ
	if vQ != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dg:
	GR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	GS = m.G43
	if GR != GS {
		a7 = g
		eo = -2147483647
		ep = z
		goto aO
	}
	iO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	vR = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < vR {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = vR + 1
jq:
	vS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < vS {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = vS + 1
jr:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bP
	iP = 2
	iQ = b + 192
	vT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < vT {
		a7 = bP
		eo = iP
		ep = iQ
		goto aO
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = vU
	if vU != 0 {
		a7 = bP
		eo = iP
		ep = iQ
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a7 = bP
	eo = iP
	ep = iQ
aO:
	GT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = GU
	aK = Fn1366(m, a7, ep, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aK
	GV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1343(m, GV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vV = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < vV {
		goto dh
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = vW
	if vW != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	vX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vX {
		goto di
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vY
	if vY != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
di:
	vZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = vZ
	GW = m.G1
	if aK == 0 {
		v0 = 0
		jg = GW + 2848
		jh = v0
		ji = v0
		jj = vZ
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	GX = m.G31
	if l3 == GX {
		goto dj
	}
	GY = m.G30
	if l3 == GY {
		goto dj
	}
	GZ = m.G5
	if l3 != GZ {
		goto js
	}
dj:
	G2 = m.G31
	v3 = base.B2i32(l3 == G2)
jt:
	if v3 == 0 {
		goto ju
	}
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v4
	v5 = m.G1
	G7 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[28])))
	cP = Fn1361(m, G7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	v6 = 793
	if cP != 0 {
		goto jv
	}
	jd = v5 + 2848
	je = v6
	jf = v4
dk:
	wv = jd
	ww = 0
	wx = je
	wy = jf
jw:
	ew = 0
	ab = aK
	ac = cO
	ad = wv
	j = b
	w = ww
	x = ew
	ae = wx
	y = wy
	af = ew
	ag = ew
	ah = O
	ai = g
	aj = N
	ak = ew
	goto c
js:
	G3 = m.G1
	v1 = 0
	v2 = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if v1 <= v2 {
		v3 = v2
		goto jt
	}
	jd = G3 + 2848
	je = 792
	jf = v1
	goto dk
ju:
	es = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = es
	if es != 0 {
		goto jx
	}
	i8 = 794
	i9 = 0
dl:
	ja = 0
	jb = i8
	jc = i9
dm:
	Fn1343(m, ja)
	a = m.M
	Fn1343(m, jc)
	a = m.M
	Hu = m.G1
	wv = Hu + 2848
	ww = 0
	wx = jb
	wy = 0
	goto jw
jv:
	G8 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	Ha = m.G43
	if G8 != Ha {
		cR = 0
		eq = -2147483647
		er = z
		goto aP
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	v7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < v7 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = v7 + 1
jy:
	v8 = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < v8 {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = v8 + 1
jz:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iS
	iU = 2
	iV = b + 192
	v9 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < v9 {
		cR = cQ
		eq = iU
		er = iV
		goto aP
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = wa
	if wa != 0 {
		cR = cQ
		eq = iU
		er = iV
		goto aP
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
	cR = cQ
	eq = iU
	er = iV
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cR
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	iW = Fn1366(m, Hb, er, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iW
	Fn1343(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	wb = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < wb {
		goto dn
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = wc
	if wc != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
dn:
	wd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = wd
	Hc = m.G1
	if iW == 0 {
		jd = Hc + 2848
		je = v6
		jf = wd
		goto dk
	}
	cS = 0
	Fn1343(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cS
	bb = aK
	bc = cO
	bd = b
	be = iW
	bf = cS
	bg = cS
	bh = O
	bi = g
	bj = N
	bk = cS
	goto j
jx:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iY
	Hd = m.G5
	if aK == Hd {
		we = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = we + 25667
		He = m.G4
		Hf = *(*int32)(unsafe.Add(a, uint32(He)))
		Hg = m.Env.PyErr_Format(m, Hf, we+125044, b+128)
		a = m.M
		i8 = 796
		i9 = iY
		goto dl
	}
	wf = 0
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[27])))
	et = Fn1524(m, aK, wf, Hi, b+224, b+244)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = et
	wg = 796
	if et == wf {
		i8 = wg
		i9 = iY
		goto dl
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn1343(m, Hj)
	a = m.M
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = et
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eu = iZ
	wh = et
	ev = iZ
jA:
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Hm = Fn1514(m, wh, Hl, b+228, b+240, b+264, Hk)
	a = m.M
	switch Hm + 1 {
	case 0:
		ja = eu
		jb = wg
		jc = ev
		goto dm
	case 1:
		goto jB
	default:
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn1343(m, eu)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1343(m, ev)
	a = m.M
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i2
	Hn = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[28])))
	aL = Fn1361(m, Ho)
	a = m.M
	if aL == i2 {
		goto aQ
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Hq = m.G43
	if Hp == Hq {
		goto jC
	}
	wm = -2147483647
	cT = aL
	i5 = 0
	wn = z
jD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i5
	Hr = Fn1366(m, cT, wn, wm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Hr
	Fn1343(m, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	wo = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < wo {
		goto do
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = wp
	if wp != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
do:
	wq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if wq == 0 {
		goto aQ
	}
	Hs = m.Env.PyDict_SetItem(m, es, i0, wq)
	a = m.M
	if Hs != 0 {
		goto aQ
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	wr = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < wr {
		goto dp
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = ws
	if ws != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eu = i0
	wh = Ht
	ev = i1
	goto jA
aQ:
	ja = i0
	jb = 795
	jc = i1
	goto dm
jB:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	wt = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < wt {
		goto dq
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = wu
	if wu != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
dq:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bQ
	Fn1343(m, eu)
	a = m.M
	Fn1343(m, ev)
	a = m.M
	Fn1343(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bQ
	eS = aK
	eT = cO
	eU = b
	eV = es
	eW = bQ
	eX = bQ
	eY = O
	eZ = g
	e0 = N
	e1 = bQ
	goto aT
jC:
	i3 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	wi = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < wi {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = wi + 1
jE:
	wj = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < wj {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = wj + 1
jF:
	wk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < wk {
		goto dr
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = wl
	if wl != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
dr:
	wm = 2
	cT = i3
	i5 = i4
	wn = b + 192
	goto jD
ds:
	eG = 0
	eH = 775
	goto l
dN:
	wO = m.Env.PyErr_Occurred(m)
	a = m.M
	if wO == 0 {
		goto jG
	}
	Hx = m.G11
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	Hz = m.Env.PyErr_GivenExceptionMatches(m, wO, Hy)
	a = m.M
	if Hz == 0 {
		goto ds
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jG:
	wP = Fn1377(m, jA)
	a = m.M
	if wP == 0 {
		goto ds
	}
	v = wP
	goto aV
dt:
	a8 = 0
	a9 = v
	ba = 775
	goto k
dP:
	wT = m.Env.PyErr_Occurred(m)
	a = m.M
	if wT == 0 {
		goto jH
	}
	HC = m.G11
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	HE = m.Env.PyErr_GivenExceptionMatches(m, wT, HD)
	a = m.M
	if HE == 0 {
		goto dt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jH:
	wU = Fn1377(m, jB)
	a = m.M
	if wU == 0 {
		goto dt
	}
	aa = wU
	goto aW
dQ:
	HI = m.Env.PyObject_GetAttr(m, aa, wV)
	a = m.M
	bR = HI
	goto dR
dS:
	wX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < wX {
		goto du
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = wY
	if wY != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
du:
	HJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	HK = m.G43
	if HJ == HK {
		goto jI
	}
	cX = l0
	bS = 0
	w3 = -2147483647
	w4 = z
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bS
	cY = Fn1366(m, cX, w4, w3)
	a = m.M
	if bS == 0 {
		goto aR
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < w5 {
		goto aR
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = w6
	if w6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aR:
	w7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < w7 {
		goto dv
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = w8
	if w8 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dv:
	w9 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < w9 {
		goto dw
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = xa
	if xa != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if cY != 0 {
		goto jK
	}
	a8 = 0
	a9 = v
	ba = jC
	goto k
jI:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < wZ {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(jD))) = wZ + 1
jL:
	w0 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < w0 {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = w0 + 1
jM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eD
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < w1 {
		goto dx
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w2
	if w2 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
dx:
	cX = eD
	bS = jD
	w3 = 2
	w4 = b + 192
	goto jJ
jK:
	HL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	HM = m.G43
	if HL == HM {
		goto jN
	}
	xf = -2147483647
	xg = 0
	cZ = v
	xh = z
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xg
	HN = Fn1366(m, cZ, xh, xf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = HN
	eF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if eF == 0 {
		goto aS
	}
	xi = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < xi {
		goto aS
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = xj
	if xj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	xk = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < xk {
		goto dy
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = xl
	if xl != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dy:
	xm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < xm {
		goto dz
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = xn
	if xn != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dz:
	xo = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if xo != 0 {
		goto jP
	}
	eG = 0
	eH = jC
	goto l
jN:
	eE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eE
	jE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	xb = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < xb {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = xb + 1
jQ:
	xc = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < xc {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(jE))) = xc + 1
jR:
	xd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < xd {
		goto dA
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = xe
	if xe != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dA:
	xf = 2
	xg = eE
	cZ = jE
	xh = b + 192
	goto jO
jP:
	xp = 0
	Fn1343(m, xp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = xp
	jF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	xq = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < xq {
		goto dB
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = xr
	if xr != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	xs = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < xs {
		goto dC
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = xt
	if xt != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	xu = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < xu {
		goto dD
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = xv
	if xv != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
dD:
	HO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	HP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn1512(m, I, HO, HP, HQ)
	a = m.M
	al = b
	am = xo
	goto d
dM:
	HT = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if !(xB <= 1073741823) {
		bT = HT + 2848
		bU = a8
		bV = a9
		bW = ba
		bX = eL
		goto f
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = xC
	HU = m.G1
	if xC != 0 {
		bT = HU + 2848
		bU = a8
		bV = a9
		bW = ba
		bX = eL
		goto f
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	HV = m.G1
	bT = HV + 2848
	bU = a8
	bV = a9
	bW = ba
	bX = eL
	goto f
}
func Fn3406(m *base.Module, l0 int32) int32 {
	a := m.M
	var zY, b, zZ, iD, z0, z1, z2, iE, iF, f3, gD, iG, iH, iI, iJ, iK int32
	var iL, gE, z3, z4, z5, z6, gF, iM, gG, iN, z7, iO, gH, z8, iP, z9 int32
	var iQ, iR, iS, iT, iU, iV, iW, gI, aW, eH, iX, iY, gJ, Aa, Ab, dr int32
	var f4, cO, Ac, Ad, iZ, i0, Ae, i1, i2, gK, eI, Af, Ag, gL, f5, gM int32
	var gN, f6, f7, gO, gP, f8, gQ, Ah, i3, i4, f9, Ai, ga, i5, i6, Aj int32
	var i7, i8, gR, gb, i9, ja, jb, gS, gT, jc, jd, je, jf, jg, gU, jh int32
	var ji, Ak, Al, Am, jj, An, jk, gc, gd, Ao, Ap, Aq, Ar, jl, As, jm int32
	var jn, At, jo, eJ, jp, jq, jr, js, Au, Av, gV, Aw, Ax, Ay, jt, ju int32
	var jv, jw, jx, jy, jz, Az, AA, AB, AC, gW, AD, jA, AE, AF, AG, gX int32
	var AH, AI, AJ, AK, gY, AL, AM, jB, AN, AO, AP, AQ, AR, AS, AT, AU int32
	var AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba int32
	var Bb, f, Bc, eK, Bd, Be, ds, jC, Bf, Bg, Bh, jD, jE, eL, Bi, Bj int32
	var dt, jF, Bk, Bl, Bm, jG, jH, eM, Bn, Bo, du, jI, Bp, Bq, Br, jJ int32
	var jK, eN, Bs, Bt, dv, jL, Bu, Bv, Bw, jM, jN, eO, Bx, By, dw, jO int32
	var Bz, BA, BB, jP, jQ, eP, BC, BD, dx, jR, BE, BF, BG, jS, jT, jU int32
	var BH, gZ, BI, cP, jV, BJ, jW, dy, jX, BK, BL, BM, jY, jZ, j0, j1 int32
	var j2, BN, g0, BO, cQ, j3, BP, j4, dz, j5, BQ, BR, BS, j6, j7, j8 int32
	var j9, g1, BT, g2, BU, aX, g3, ka, kb, dA, kc, dB, kd, BV, BW, BX int32
	var ke, kf, dC, kg, BY, BZ, B0, kh, ki, dD, kj, B1, B2, B3, kk, kl int32
	var km, kn, g4, B4, B5, g5, B6, bo, ko, kp, ge, kq, dE, kr, B7, B8 int32
	var B9, ks, kt, dF, ku, Ca, Cb, Cc, kv, kw, kx, ky, g6, Cd, Ce, g7 int32
	var Cf, bp, kz, kA, gf, kB, dG, kC, Cg, Ch, Ci, kD, kE, dH, kF, Cj int32
	var Ck, Cl, kG, kH, kI, kJ, dI, Cm, Cn, Co, Cp, Cq, g8, Cr, U, eQ int32
	var kK, kL, kM, kN, bq, kO, dJ, kP, Cs, Ct, Cu, kQ, kR, dK, kS, Cv int32
	var Cw, Cx, kT, kU, dL, kV, Cy, Cz, CA, kW, kX, dM, kY, CB, CC, CD int32
	var kZ, k0, dN, k1, CE, CF, CG, k2, k3, k4, k5, gg, CH, CI, CJ, k6 int32
	var CK, br, k7, k8, gh, k9, dO, la, CL, CM, CN, lb, lc, dP, ld, CO int32
	var CP, CQ, le, lf, lg, lh, bA, CR, CS, CT, CU, CV, CW, dQ, cR, CX int32
	var CY, CZ, C0, g9, li, dR, C1, C2, C3, lj, lk, ll, lm, ln, ha, C4 int32
	var C5, C6, cS, lo, C7, lp, dS, lq, C8, C9, Da, lr, ls, lt, lu, hb int32
	var Db, lv, Dc, bs, lw, lx, gi, ly, dT, lz, Dd, De, Df, lA, lB, dU int32
	var lC, Dg, Dh, Di, lD, lE, lF, lG, hc, Dj, Dk, lH, Dl, cT, lI, Dm int32
	var lJ, dV, lK, Dn, Do, Dp, lL, lM, lN, lO, hd, Dq, Dr, lP, Ds, cU int32
	var lQ, Dt, lR, dW, lS, Du, Dv, Dw, lT, lU, lV, lW, he, Dx, Dy, lX int32
	var Dz, cV, lY, DA, lZ, dX, l1, DB, DC, DD, l2, l3, l4, l5, gj, DE int32
	var DF, DG, DH, bt, l6, l7, gk, l8, dY, l9, DI, DJ, DK, ma, mb, dZ int32
	var mc, DL, DM, DN, md, me, mf, mg, DO, DP, bu, DQ, DR, DS, DT, mh int32
	var mi, mj, mk, ml, mm, DU, hf, DV, cW, mn, DW, mo, d0, mp, DX, DY int32
	var DZ, mq, mr, ms, mt, hg, D0, D1, D2, D3, D4, D5, bQ, D6, mu, D7 int32
	var mv, D8, D9, cX, mw, mx, gl, Ea, Eb, Ec, my, mz, mA, mB, Ed, hh int32
	var Ee, cY, Ef, mC, d1, mD, Eg, Eh, Ei, mE, mF, mG, mH, Ej, Ek, bR int32
	var El, mI, Em, mJ, En, Eo, cZ, mK, mL, hi, Ep, Eq, Er, mM, mN, mO int32
	var mP, Es, hj, Et, c0, mQ, Eu, mR, d2, mS, Ev, Ew, Ex, mT, mU, mV int32
	var mW, mX, Ey, hk, Ez, c1, mY, EA, mZ, d3, m0, EB, EC, ED, m1, m2 int32
	var m3, m4, m5, EE, EF, bS, EG, m6, EH, m7, EI, EJ, c2, m8, m9, gm int32
	var EK, EL, EM, na, nb, nc, nd, EN, hl, EO, c3, EP, ne, d4, nf, EQ int32
	var ER, ES, ng, nh, ni, nj, nk, ET, hm, EU, c4, EV, nl, d5, nm, EW int32
	var EX, EY, nn, no, np, nq, nr, EZ, E0, d6, ns, E1, E2, d7, nt, nu int32
	var bv, nv, E3, E4, E5, nw, nx, E6, E7, aY, d8, E8, E9, bT, Fa, ny int32
	var Fb, nz, Fc, Fd, bg, nA, nB, Fe, Ff, bU, Fg, nC, Fh, nD, Fi, Fj int32
	var bB, nE, nF, nG, Fk, Fl, bV, nH, Fm, nI, Fn, nJ, Fo, Fp, c5, nK int32
	var nL, nM, d9, nN, nO, nP, nQ, nR, nS, ea, nT, nU, nV, nW, hn, nX int32
	var Fq, Fr, Fs, nY, nZ, Ft, Fu, bw, Fv, Fw, bW, Fx, n0, Fy, n1, Fz int32
	var FA, bC, n2, n3, ho, hp, FB, FC, bX, FD, n4, FE, n5, FF, FG, c6 int32
	var n6, n7, n8, eb, n9, oa, ob, oc, ec, od, oe, of, og, oh, oi, FH int32
	var FI, FJ, oj, ok, bD, ol, om, FK, FL, FM, on, oo, FN, FO, FP, gn int32
	var eR, FQ, FR, FS, FT, bY, FU, eS, op, oq, FV, FW, FX, or, os, FY int32
	var FZ, K, t, ot, ar, F0, F1, F2, F3, ou, F4, F5, F6, F7, ov, F8 int32
	var F9, Ga, Gb, ow, Gc, Gd, Ge, Gf, hq, Gg, Gh, Gi, Gj, E, ox, oy int32
	var Gk, Gl, Gm, oz, oA, Gn, Go, Gp, oB, oC, Gq, Gr, Gs, oD, oE, Gt int32
	var Gu, Gv, oF, oG, Gw, Gx, Gy, oH, oI, Gz, GA, GB, oJ, oK, GC, GD int32
	var GE, oL, oM, GF, GG, GH, oN, oO, GI, GJ, GK, hr, eT, GL, GM, GN int32
	var GO, bZ, GP, oP, oQ, oR, oS, oT, oU, ed, oV, oW, oX, oY, oZ, o0 int32
	var GQ, GR, GS, o1, o2, GT, GU, b0, aM, o3, o4, GV, GW, GX, GY, o5 int32
	var GZ, G4, Ha, Hb, o6, Hc, Hd, He, Hf, o7, Hg, Hh, Hi, Hj, hs, Hk int32
	var Hl, Hm, Hn, ai, o8, o9, Ho, Hp, Hq, pa, pb, Hr, Hs, Ht, pc, pd int32
	var Hu, Hv, Hw, pe, pf, Hx, Hy, Hz, pg, ph, HA, HB, HC, pi, pj, HD int32
	var HE, HF, pk, pl, HG, HH, HI, pm, pn, HJ, HK, HL, po, pp, HM, HN int32
	var HO, ht, eU, HP, HQ, HR, HS, b1, HT, pq, pr, ps, pt, pu, pv, ee int32
	var pw, px, py, pz, pA, pB, HU, HV, HW, pC, pD, HX, HY, G, V, n int32
	var pE, HZ, H0, H1, H2, pF, H3, H4, H5, H6, pG, H7, H8, H9, Ia, pH int32
	var Ib, Ic, Id, Ie, pI, If, Ig, Ih, Ii, hu, Ij, Ik, Il, Im, u, pJ int32
	var pK, In, Io, Ip, pL, pM, Iq, Ir, Is, pN, pO, It, Iu, Iv, pP, pQ int32
	var Iw, Ix, Iy, pR, pS, Iz, IA, IB, pT, pU, IC, ID, IE, pV, pW, IF int32
	var IG, IH, pX, pY, II, IJ, IK, pZ, p0, IL, IM, IN, p1, p2, IO, IP int32
	var IQ, hv, eV, IR, IS, IT, IU, b2, IV, p3, p4, p5, p6, p7, p8, ef int32
	var p9, qa, qb, qc, qd, qe, IW, IX, IY, qf, qg, IZ, I0, aN, b3, N int32
	var qh, I1, I2, I3, I4, qi, I5, I6, I7, I8, qj, I9, Ja, Jb, Jc, qk int32
	var Jd, Je, Jf, Jg, ql, Jh, Ji, Jj, Jk, hw, Jl, Jm, Jn, Jo, aa, qm int32
	var qn, Jp, Jq, Jr, qo, qp, Js, Jt, Ju, qq, qr, Jv, Jw, Jx, qs, qt int32
	var Jy, Jz, JA, qu, qv, JB, JC, JD, qw, qx, JE, JF, JG, qy, qz, JH int32
	var JI, JJ, qA, qB, JK, JL, JM, qC, qD, JN, JO, JP, qE, qF, JQ, JR int32
	var JS, hx, eW, JT, JU, JV, JW, b4, JX, qG, qH, qI, qJ, qK, qL, eg int32
	var qM, qN, qO, qP, qQ, qR, JY, JZ, J0, qS, qT, J1, J2, aj, O, qU int32
	var bh, J3, J4, J5, J6, qV, J7, J8, J9, Ka, hy, Kb, Kc, Kd, Ke, Q int32
	var qW, qX, Kf, Kg, Kh, qY, qZ, Ki, Kj, Kk, q0, q1, Kl, Km, Kn, q2 int32
	var q3, Ko, Kp, Kq, q4, q5, Kr, Ks, Kt, q6, q7, Ku, Kv, Kw, hz, eX int32
	var Kx, Ky, Kz, KA, b5, KB, q8, q9, ra, rb, rc, rd, eh, re, rf, rg int32
	var rh, ri, rj, KC, KD, KE, rk, rl, F, rm, a9, KF, KG, KH, KI, rn int32
	var KJ, KK, KL, KM, ro, KN, KO, KP, KQ, rp, KR, KS, KT, KU, rq, KV int32
	var KW, KX, KY, rr, KZ, K0, K1, K2, hA, rs, K3, K4, K5, v, rt, ru int32
	var K6, K7, K8, rv, rw, K9, La, Lb, rx, ry, Lc, Ld, Le, rz, rA, Lf int32
	var Lg, Lh, rB, rC, Li, Lj, Lk, rD, rE, Ll, Lm, Ln, rF, rG, Lo, Lp int32
	var Lq, rH, rI, Lr, Ls, Lt, rJ, rK, Lu, Lv, Lw, rL, rM, Lx, Ly, Lz int32
	var rN, eY, LA, LB, LC, LD, bE, gp, LE, rO, rP, rQ, rR, rS, rT, rU int32
	var rV, LF, LG, LH, rW, rX, as, rY, gq, rZ, LI, LJ, LK, r0, r1, LL int32
	var LM, LN, r2, r3, LO, LP, LQ, r4, eZ, LR, LS, LT, LU, aO, LV, hB int32
	var LW, LX, r5, r6, LY, LZ, b6, L0, r7, L3, r8, L5, L7, hC, r9, sa int32
	var sb, Ma, Mb, e0, sc, sd, Mc, Md, Me, se, sf, I, sg, b7, sh, Mf int32
	var Mg, Mh, si, sj, Mi, Mj, Mk, sk, sl, Ml, Mm, Mn, sm, sn, Mo, Mp int32
	var Mq, so, sp, Mr, Ms, Mt, sq, sr, Mu, Mv, Mw, hD, e1, Mx, My, Mz int32
	var MA, aC, MB, hE, MC, MD, ss, ME, MF, b8, MG, st, MH, su, MI, MJ int32
	var bF, sv, sw, MK, sx, ML, sy, MM, MN, hF, sz, sA, sB, MO, MP, e2 int32
	var sC, sD, MQ, MR, MS, sE, sF, R, sG, ei, sH, MT, MU, MV, sI, sJ int32
	var MW, MX, MY, sK, sL, MZ, M0, M1, sM, sN, M2, M3, M4, sO, sP, M5 int32
	var M6, M7, sQ, e3, M8, M9, Na, Nb, aP, Nc, hG, Nd, Ne, sR, sS, Nf int32
	var Ng, b9, Nh, sT, Ni, sU, Nj, Nk, hH, sV, sW, Nl, Nm, e4, sX, sY int32
	var Nn, No, Np, sZ, s0, S, s1, c7, s2, Nq, Nr, Ns, s3, s4, Nt, Nu int32
	var Nv, s5, s6, Nw, Nx, Ny, s7, s8, Nz, NA, NB, s9, ta, NC, ND, NE int32
	var hI, e5, NF, NG, NH, NI, aQ, NJ, hJ, NK, NL, tb, NM, NN, ca, NO int32
	var tc, NP, td, NQ, NR, hK, te, tf, tg, NS, NT, e6, th, ti, NU, NV int32
	var NW, tj, tk, H, tl, cb, tm, NX, NY, NZ, tn, to, N0, N1, N2, tp int32
	var tq, N3, N4, N5, tr, ts, N6, N7, N8, tt, tu, N9, Oa, Ob, tv, tw int32
	var Oc, Od, Oe, tx, ty, Of, Og, Oh, tz, e7, Oi, Oj, Ok, Ol, aR, Om int32
	var hL, On, Oo, tA, tB, Op, Oq, cc, Or, tC, Os, tD, Ot, Ou, hM, tE int32
	var tF, Ov, Ow, e8, tG, tH, Ox, Oy, Oz, tI, tJ, bi, tK, tL, OA, OB int32
	var OC, OD, hN, OE, OF, OG, OH, bj, tM, tN, OI, OJ, OK, tO, tP, OL int32
	var OM, ON, tQ, tR, OO, OP, OQ, hO, e9, OR, OS, OT, OU, bG, OV, tS int32
	var tT, tU, tV, tW, tX, tY, tZ, OW, OX, OY, t0, t1, ak, t2, cd, OZ int32
	var O0, O1, O2, hP, O3, O4, O5, O6, at, t3, t4, O7, O8, O9, t5, t6 int32
	var Pa, Pb, Pc, t7, t8, Pd, Pe, Pf, t9, ua, Pg, Ph, Pi, hQ, fa, Pj int32
	var Pk, Pl, Pm, bH, Pn, ub, uc, ud, ue, uf, ug, uh, ui, Po, Pp, Pq int32
	var uj, uk, aZ, ul, um, un, Pr, Ps, Pt, uo, up, Pu, Pv, Pw, uq, ur int32
	var Px, Py, Pz, hR, us, PA, PB, PC, aD, ut, uu, PD, PE, PF, uv, uw int32
	var PG, PH, PI, ux, uy, PJ, PK, PL, uz, uA, PM, PN, PO, uB, uC, PP int32
	var PQ, PR, uD, uE, PS, PT, PU, uF, uG, PV, PW, PX, hS, fb, PY, PZ int32
	var P0, P1, bI, P2, uH, uI, uJ, uK, uL, uM, uN, uO, P3, P4, P5, uP int32
	var uQ, a0, uR, gr, uS, P6, P7, P8, uT, uU, P9, Qa, Qb, uV, uW, Qc int32
	var Qd, Qe, gs, fc, Qf, Qg, Qh, Qi, bJ, Qj, Qk, hT, uX, fd, uY, uZ int32
	var Ql, Qm, Qn, u0, u1, u2, Qo, Qp, fe, Qq, Qr, c8, u3, u4, bK, u5 int32
	var u6, Qs, Qt, Qu, u7, u8, Qv, Qw, Qx, gt, ff, Qy, Qz, QA, QB, c9 int32
	var QC, fg, ej, u9, va, vb, vc, vd, ve, QD, QE, QF, vf, vg, vh, QG int32
	var QH, fh, QI, QJ, da, vi, vj, bL, vk, vl, QK, QL, QM, vm, vn, QN int32
	var QO, QP, gu, fi, QQ, QR, QS, QT, db, QU, fj, ek, vo, vp, vq, vr int32
	var vs, vt, QV, QW, QX, vu, vv, bk, vw, hU, vx, QY, QZ, Q0, vy, vz int32
	var Q1, Q2, Q3, hV, fk, Q4, Q5, Q6, Q7, ce, Q8, fl, vA, vB, Q9, Ra int32
	var Rb, vC, vD, bx, vE, vF, vG, Rc, Rd, Re, vH, vI, Rf, Rg, Rh, hW int32
	var fm, Ri, Rj, Rk, Rl, cf, Rm, fn, vJ, vK, Rn, Ro, Rp, vL, vM, bl int32
	var vN, hX, vO, Rq, Rr, Rs, vP, vQ, Rt, Ru, Rv, hY, fo, Rw, Rx, Ry int32
	var Rz, cg, RA, fp, vR, vS, RB, RC, RD, vT, vU, by, vV, vW, vX, RE int32
	var RF, RG, vY, vZ, RH, RI, RJ, hZ, fq, RK, RL, RM, RN, ch, RO, fr int32
	var v0, v1, RP, RQ, RR, v2, v3, aE, v4, fs, v5, RS, RT, RU, v6, v7 int32
	var RV, RW, RX, v8, v9, RY, RZ, R0, wa, wb, R1, R2, R3, wc, ft, R4 int32
	var R5, R6, R7, ci, R8, fu, gv, wd, R9, Sa, Sb, we, wf, Sc, Sd, el int32
	var wg, al, wh, wi, wj, L, wk, wl, fv, h0, W, h1, wm, Se, Sf, w int32
	var wn, Sg, Sh, wo, wp, bm, wq, wr, Si, Sj, Sk, ws, wt, Sl, Sm, Sn int32
	var So, Sp, Sq, wu, Sr, Ss, wv, ww, wx, wy, cj, wz, wA, wB, St, Su int32
	var Sv, gw, fw, Sw, Sx, Sy, Sz, bM, SA, fx, SB, SC, SD, wC, SE, SF int32
	var wD, wE, wF, wG, wH, wI, wJ, SG, SH, dc, ck, wK, wL, SI, SJ, SK int32
	var h2, fy, SL, SM, SN, SO, dd, SP, fz, de, wM, wN, wO, wP, wQ, SQ int32
	var SR, SS, wR, ST, SU, wS, wT, wU, wV, wW, wX, wY, wZ, SV, SW, bN int32
	var SX, w0, SY, SZ, fA, w1, em, w2, w3, w4, w5, S0, S1, S2, w6, w7 int32
	var w8, w9, xa, xb, xc, xd, xe, xf, S3, S4, en, xg, xh, am, h3, xi int32
	var xj, xk, X, xl, xm, xn, au, eo, h4, xo, S5, S6, P, xp, S7, S8 int32
	var xq, xr, cl, xs, xt, S9, Ta, Tb, Tc, Td, Te, xu, Tf, Tg, xv, xw int32
	var xx, xy, Th, Ti, df, xz, cm, xA, xB, xC, Tj, Tk, Tl, fB, Tm, xD int32
	var Tn, To, Tp, dg, Tq, fC, dh, xE, xF, xG, xH, xI, Tr, Ts, Tt, xJ int32
	var Tu, Tv, xK, xL, xM, xN, xO, xP, xQ, xR, Tw, Tx, cn, Ty, Tz, TA int32
	var fD, xS, ep, xT, xU, xV, xW, TB, TC, TD, xX, xY, xZ, x0, x1, x2 int32
	var x3, x4, x5, x6, J, x7, fE, TE, TF, TG, TH, x8, TI, TJ, TK, TL int32
	var x9, TM, TN, TO, TP, h5, TQ, TR, TS, TT, T, ya, di, yb, TU, TV int32
	var TW, yc, yd, TX, TY, TZ, ye, yf, T1, T2, T3, yg, yh, T4, T5, T6 int32
	var yi, yj, T7, T8, T9, yk, yl, Ua, Ub, Uc, gx, fF, Ud, Ue, Uf, Ug int32
	var bO, Uh, ym, yn, yo, yp, yq, yr, ys, yt, Ui, Uj, Uk, yu, yv, eq int32
	var yw, yx, Ul, Um, Un, yy, yz, yA, yB, yC, gy, yD, yE, yF, yG, yH int32
	var yI, yJ, co, cp, cq, cr, yK, gz, gA, yL, yM, yN, yO, yP, h6, yQ int32
	var h7, h8, h9, ia, cs, fG, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0 int32
	var y1, y2, y3, dj, dk, dl, gB, ib, y4, x, y, z, y5, av, aw, ax int32
	var ay, y6, ct, bn, y7, bz, y8, er, cu, cv, cw, cx, y9, o, p, q int32
	var r, s, za, an, ao, ap, aq, ic, cy, cz, cA, cB, cC, cD, cE, zb int32
	var zc, id, ie, ig, ih, zd, ze, zf, zg, zh, zi, zj, es, et, eu, ev int32
	var zk, ii, ij, ik, aS, aT, aU, aV, zl, aF, aG, aH, aI, aJ, aK, zm int32
	var ew, ex, ey, Y, Z, A, B, C, D, zn, il, im, in, io, ip, iq int32
	var az, aA, aB, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, a1, ba, bb int32
	var bc, bd, be, bf, zy, zz, fH, a2, a3, a4, a5, aL, a6, a7, a8, zA int32
	var zB, ir, is, it, iu, iv, iw, ix, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, zC, zD, fI, fJ, fK, fL, fM, fN, fO, fP, ez, eA, eB, eC, eD int32
	var eE, eF, eG, zE, zF, fQ, fR, fS, fT, fU, fV, fW, ab, ac, ad, ae int32
	var af, ag, ah, zG, zH, fX, fY, fZ, f0, f1, f2, g, h, i, j, k int32
	var l, zI, zJ, dm, dn, do, dp, dq, zK, zL, zM, zN, zO, Uo, Up, Uq int32
	var iy, iz, zP, zQ, zR, zS, c, d, e, Ur, zT, Us, Ut, iA, zU, gC int32
	var Uu, zV, zW, Uv, Uw, Ux, Uy, bP, Uz, UA, zX, iB, iC int32
	var UB, UC, UD, UE, UF, UG, UH, UI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = z7, FU, GP, HT, IV, JX, KB, LE, LV, MB, Nc, NJ, Om, OV, Pn, P2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Qj, QC, QU, Q8, Rm, RA, RO, R8, SA, SP, SX, Tq, Ty, Uh
	zY = m.G0
	b = zY - 256
	m.G0 = b
	zZ = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[29])))
	if iD == 0 {
		goto dB
	}
	if iD != l0 {
		goto dC
	}
	iB = 0
	iC = b
ap:
	m.G0 = iC + 256
	return iB
dB:
	iE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iE {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iE + 1
dD:
	iF = m.G1
	*(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[29]))) = l0
	f3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[30]))) = f3
	gD = 0
	if f3 != 0 {
		goto dE
	}
	c = b
	d = gD
	e = 1
a:
	Ur = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[29])))
	if zT == 0 {
		goto dF
	}
	Us = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[30])))
	if d^1|base.B2i32(Ut == 0) != 0 {
		gC = zT
		goto dG
	}
	iA = m.G1
	Fn3449(m, iA+23223, e, iA+1025)
	a = m.M
	zU = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[29])))
	if zU == 0 {
		bP = c
		goto r
	}
	gC = zU
dG:
	Uu = m.G1
	*(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[29]))) = 0
	zV = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < zV {
		bP = c
		goto r
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = zW
	if zW != 0 {
		bP = c
		goto r
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	bP = c
r:
	Uz = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[29])))
	if UA != 0 {
		goto dH
	}
	zX = -1
dI:
	iB = zX
	iC = bP
	goto ap
dC:
	z0 = m.G1
	z1 = m.G6
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	m.Env.PyErr_SetString(m, z2, z0+119673)
	a = m.M
	iB = -1
	iC = b
	goto ap
dE:
	iG = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < iG {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = iG + 1
dJ:
	iH = m.G1
	iI = m.Env.PyImport_AddModuleRef(m, iH+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[31]))) = iI
	if iI == 0 {
		c = b
		d = gD
		e = 1
		goto a
	}
	iJ = m.G1
	iK = m.Env.PyImport_AddModuleRef(m, iJ+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[32]))) = iK
	if iK == 0 {
		c = b
		d = gD
		e = 1
		goto a
	}
	iL = 0
	gE = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[29])))
	z4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[31])))
	z5 = m.Env.PyObject_SetAttrString(m, z3, gE+106005, z4)
	a = m.M
	if !(iL <= z5) {
		c = b
		d = iL
		e = 1
		goto a
	}
	z6 = m.G7
	gF = *(*int32)(unsafe.Add(a, uint32(z6)))
	if gF&-65536 == 51314688 {
		goto dK
	}
	iM = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gF) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gF)>>(uint(iM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gG + 23228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gG + 61814
	iN = b + 48
	z7 = m.Env.PyOS_snprintf(m, iN, int32(200), gG+92658, b+iM)
	a = m.M
	iO = 1
	gH = 0
	z8 = m.Env.PyErr_WarnEx(m, gH, iN, iO)
	a = m.M
	if z8 < gH {
		c = b
		d = gH
		e = iO
		goto a
	}
dK:
	iP = 0
	z9 = m.G1
	iQ = m.Env.PyTuple_New(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[33]))) = iQ
	if iQ == 0 {
		c = b
		d = iP
		e = 1
		goto a
	}
	iR = 0
	iS = m.G1
	iT = m.Env.PyBytes_FromStringAndSize(m, iS+125401, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[34]))) = iT
	if iT == 0 {
		c = b
		d = iR
		e = 1
		goto a
	}
	iU = 0
	iV = m.G1
	iW = m.Env.PyUnicode_FromStringAndSize(m, iV+125401, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[35]))) = iW
	if iW == 0 {
		c = b
		d = iU
		e = 1
		goto a
	}
	gI = 0
	aW = m.Env.PyBytes_FromStringAndSize(m, gI, int32(5421))
	a = m.M
	if aW == gI {
		c = b
		d = gI
		e = 1
		goto a
	}
	eH = aW + 16
	iX = 0
	iY = iX
	gJ = iX
dL:
	Aa = m.G1
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(Aa+308064+gJ))))
	dr = iY
	f4 = Ab | 65280
	cO = gJ + 1
dM:
	if f4&1 == 0 {
		goto dN
	}
	Ac = m.G1
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(Ac+308064+cO))))
	*(*uint8)(unsafe.Add(a, uint32(eH+dr))) = uint8(Ad)
	iZ = 1
	f6 = dr + iZ
	f7 = cO + iZ
dO:
	if 5421 <= uint32(f6) {
		goto dP
	}
	if f4&512 == 0 {
		iY = f6
		gJ = f7
		goto dL
	}
	dr = f6
	f4 = int32(uint32(f4) >> 1)
	cO = f7
	goto dM
dP:
	if f7 != 3432 {
		goto dQ
	}
	gO = 0
	gP = gO
	f8 = gO
	gQ = gO
dR:
	Ah = m.G1
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(Ah+306672+f8))))
	i4 = 0
	f9 = m.Env.PyUnicode_DecodeUTF8(m, eH+gP, i3, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f9
	if f9 == i4 {
		ga = f9
		goto aq
	}
	if uint32(gQ) < 61 {
		ga = f9
		goto aq
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ga = Ai
aq:
	if ga != 0 {
		goto dS
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i5 {
		goto K
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i6
	if i6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
K:
	c = b
	d = 0
	e = 1
	goto a
dN:
	i0 = cO + 2
	Ae = m.G1
	i1 = Ae + 308064 + cO
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(i1))))
	gK = i2 & 255
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(i1+1))))
	if i2 <= -1 {
		goto dT
	}
	gL = i0
	f5 = eI
	gM = gK
ar:
	gN = f5 + 3
	if gN == 0 {
		goto dU
	}
	base.MemoryCopy(m, eH+dr, eH+(dr-(gM+f5))+-3, gN)
dU:
	f6 = gN + dr
	f7 = gL
	goto dO
dT:
	if !(base.I32_extend8_s(eI) < 0) {
		gL = i0
		f5 = eI & 31
		gM = eI<<2&384 + gK
		goto ar
	}
	Af = m.G1
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(Af+308064+cO+2))))
	gL = cO + 3
	f5 = Ag
	gM = eI<<7&16256 + gK
	goto ar
as:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	c = b
	d = zR
	e = zS
	goto a
dQ:
	Uo = m.G1
	Up = m.G6
	Uq = *(*int32)(unsafe.Add(a, uint32(Up)))
	m.Env.PyErr_SetString(m, Uq, Uo+90949)
	a = m.M
	iy = 0
	iz = 1
	zP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < zP {
		c = b
		d = iy
		e = iz
		goto a
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = zQ
	if zQ != 0 {
		c = b
		d = iy
		e = iz
		goto a
	}
	zR = iy
	zS = iz
	goto as
dV:
	gR = i7
	gb = -112
dW:
	i9 = m.G1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9+307952+gb+112))))
	jb = m.Env.PyBytes_FromStringAndSize(m, eH+gR, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9+942068+gb+1820))) = jb
	if jb != 0 {
		goto dX
	}
	gS = 0
	gT = 1
	jc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jc {
		c = b
		d = gS
		e = gT
		goto a
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jd
	if jd == 0 {
		zR = gS
		zS = gT
		goto as
	}
	c = b
	d = gS
	e = gT
	goto a
dS:
	Aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(Aj+942068+f8+440))) = ga
	i7 = gP + i3
	i8 = gQ + 1
	if i8 != 317 {
		gP = i7
		f8 = f8 + 4
		gQ = i8
		goto dR
	}
	goto dV
dY:
	jf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jf {
		goto at
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jg
	if jg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
at:
	gU = 440
dZ:
	jh = 0
	ji = 1
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak+942068+gU)))
	Am = m.Env.PyObject_Hash(m, Al)
	a = m.M
	if Am == -1 {
		c = b
		d = jh
		e = ji
		goto a
	}
	jj = gU + 4
	if jj != 1820 {
		gU = jj
		goto dZ
	}
	An = m.G1
	jk = m.Env.PyFloat_FromDouble(m, float64(0.25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[36]))) = jk
	if jk == 0 {
		c = b
		d = jh
		e = ji
		goto a
	}
	gc = -40
	gd = 0
d0:
	if 7 < uint32(gd) {
		goto d1
	}
	Ao = m.G1
	Ap = int32(*(*int8)(unsafe.Add(a, uint32(Ao+311497+gd))))
	jl = Ap
d2:
	As = m.G1
	jm = m.Env.PyLong_FromLong(m, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(As+942068+gc+1864))) = jm
	if jm == 0 {
		goto K
	}
	jn = gc + 4
	if jn != 0 {
		gc = jn
		gd = gd + 1
		goto d0
	}
	At = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = At
	jo = 1
	eJ = m.Env.PyTuple_Pack(m, jo, b)
	a = m.M
	if eJ == 0 {
		goto d3
	}
	jp = m.G1
	jq = Fn3407(m, 0, jp+714384, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[37]))) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < jr {
		gV = jq
		goto d4
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = js
	if js != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
d5:
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[37])))
	gV = Av
d4:
	if gV != 0 {
		jt = gV
		goto au
	}
d3:
	Aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aw == 0 {
		goto d6
	}
	c = b
	d = 1
	e = jo
	goto a
dX:
	je = gb + 4
	if je != 0 {
		gR = gR + ja
		gb = je
		goto dW
	}
	goto dY
d1:
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq+311508+gc+8)))
	jl = Ar
	goto d2
au:
	ju = m.G1
	jv = 0
	jw = Fn3407(m, jt, ju+714472, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[38]))) = jw
	if jw == jv {
		goto d7
	}
	jx = m.G1
	jy = 0
	jz = Fn3407(m, jy, jx+714492, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[39]))) = jz
	if jz != 0 {
		goto d8
	}
d7:
	Az = m.Env.PyErr_Occurred(m)
	a = m.M
	if Az != 0 {
		goto c
	}
d8:
	AA = m.Env.PyErr_Occurred(m)
	a = m.M
	if AA != 0 {
		goto c
	}
	AB = m.Env.PyErr_Occurred(m)
	a = m.M
	if AB != 0 {
		goto c
	}
	AC = m.Env.PyErr_Occurred(m)
	a = m.M
	if AC != 0 {
		goto c
	}
	gW = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[37])))
	jA = Fn3407(m, AD, gW+715072, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[40]))) = jA
	if jA != 0 {
		goto d9
	}
	AE = m.Env.PyErr_Occurred(m)
	a = m.M
	if AE != 0 {
		goto c
	}
d9:
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[41])))
	if AG == 0 {
		goto ea
	}
	gX = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[29])))
	AI = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[42])))
	AJ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[43])))
	AK = m.Env.PyObject_SetAttr(m, AH, AI, AJ)
	a = m.M
	if AK < 0 {
		goto c
	}
ea:
	gY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gY == 0 {
		goto c
	}
	AL = m.G1
	AM = m.Env.PyDict_GetItemString(m, gY, AL+23228)
	a = m.M
	if AM != 0 {
		goto eb
	}
	jB = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[29])))
	AO = m.Env.PyDict_SetItemString(m, gY, jB+23228, AN)
	a = m.M
	if AO < 0 {
		goto c
	}
eb:
	AP = Fn3408(m)
	a = m.M
	if AP < 0 {
		goto c
	}
	AQ = Fn3409(m)
	a = m.M
	if AQ < 0 {
		goto c
	}
	AR = Fn3410(m)
	a = m.M
	if AR < 0 {
		goto c
	}
	AS = Fn3411(m)
	a = m.M
	if AS < 0 {
		goto c
	}
	AT = Fn3412(m)
	a = m.M
	if AT < 0 {
		goto c
	}
	AU = Fn3413(m)
	a = m.M
	if AU < 0 {
		goto c
	}
	AV = Fn3414(m)
	a = m.M
	if AV < 0 {
		goto c
	}
	AW = Fn3415(m)
	a = m.M
	if AW < 0 {
		goto c
	}
	AX = Fn3416(m)
	a = m.M
	if AX < 0 {
		goto c
	}
	AY = Fn3417(m)
	a = m.M
	if AY < 0 {
		goto c
	}
	AZ = Fn3418(m)
	a = m.M
	if AZ < 0 {
		goto c
	}
	A0 = Fn3419(m)
	a = m.M
	if A0 < 0 {
		goto c
	}
	A1 = Fn3420(m)
	a = m.M
	if A1 < 0 {
		goto c
	}
	A2 = Fn3421(m)
	a = m.M
	if A2 < 0 {
		goto c
	}
	A3 = Fn3422(m)
	a = m.M
	if A3 < 0 {
		goto c
	}
	A4 = Fn3423(m)
	a = m.M
	if A4 < 0 {
		goto c
	}
	A5 = Fn3424(m)
	a = m.M
	if A5 < 0 {
		goto c
	}
	A6 = Fn3425(m)
	a = m.M
	if A6 < 0 {
		goto c
	}
	A7 = Fn3426(m)
	a = m.M
	if A7 < 0 {
		goto c
	}
	A8 = Fn3427(m)
	a = m.M
	if A8 < 0 {
		goto c
	}
	A9 = Fn3428(m)
	a = m.M
	if A9 < 0 {
		goto c
	}
	Ba = Fn3429(m)
	a = m.M
	if Ba < 0 {
		goto c
	}
	Bb = Fn3430(m)
	a = m.M
	if Bb < 0 {
		goto c
	}
	f = 1
	Bc = Fn3431(m)
	a = m.M
	if 0 <= Bc {
		goto ec
	}
	c = b
	d = f
	e = 1
	goto a
d6:
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[37])))
	jt = Ay
	goto au
c:
	zO = 1
	c = b
	d = zO
	e = zO
	goto a
ec:
	eK = 0
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[44])))
	ds = Fn3432(m, Be, eK, eK, eK, eK)
	a = m.M
	if ds == 0 {
		c = b
		d = f
		e = 3
		goto a
	}
	jC = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[30])))
	Bg = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[44])))
	Bh = m.Env.PyDict_SetItem(m, Bf, Bg, ds)
	a = m.M
	if 0 <= Bh {
		goto ed
	}
	az = ds
	aA = 3
	aB = eK
j:
	zo = az
	zp = aA
	zq = aB
	zr = 0
ee:
	zs = zo
	zt = zp
	zu = zq
	zv = zr
	zw = 0
ef:
	zx = 0
	a1 = zs
	ba = zt
	bb = zu
	bc = zx
	bd = zx
	be = zv
	bf = zw
p:
	zy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zy {
		goto av
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zz
	if zz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
av:
	fH = 0
	if bd == fH {
		ir = fH
		is = ba
		it = fH
		iu = bb
		iv = bc
		iw = be
		ix = bf
		goto eg
	}
	a2 = ba
	a3 = fH
	a4 = bb
	a5 = bc
	aL = bd
	a6 = be
	a7 = bf
	a8 = fH
n:
	zA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < zA {
		goto aw
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = zB
	if zB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aw:
	ir = a8
	is = a2
	it = a3
	iu = a4
	iv = a5
	iw = a6
	ix = a7
eg:
	if iv == 0 {
		fI = ir
		fJ = b
		fK = f
		fL = is
		fM = it
		fN = iu
		fO = iw
		fP = ix
		goto L
	}
	cF = ir
	cG = b
	cH = f
	cI = is
	cJ = it
	cK = iu
	cL = iv
	cM = iw
	cN = ix
C:
	zC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < zC {
		fI = cF
		fJ = cG
		fK = cH
		fL = cI
		fM = cJ
		fN = cK
		fO = cM
		fP = cN
		goto L
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = zD
	if zD != 0 {
		fI = cF
		fJ = cG
		fK = cH
		fL = cI
		fM = cJ
		fN = cK
		fO = cM
		fP = cN
		goto L
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	fI = cF
	fJ = cG
	fK = cH
	fL = cI
	fM = cJ
	fN = cK
	fO = cM
	fP = cN
L:
	if fP == 0 {
		fQ = fI
		fR = fJ
		fS = fK
		fT = fL
		fU = fM
		fV = fN
		fW = fO
		goto M
	}
	ez = fI
	eA = fJ
	eB = fK
	eC = fL
	eD = fM
	eE = fN
	eF = fO
	eG = fP
N:
	zE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < zE {
		fQ = ez
		fR = eA
		fS = eB
		fT = eC
		fU = eD
		fV = eE
		fW = eF
		goto M
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = zF
	if zF != 0 {
		fQ = ez
		fR = eA
		fS = eB
		fT = eC
		fU = eD
		fV = eE
		fW = eF
		goto M
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	fQ = ez
	fR = eA
	fS = eB
	fT = eC
	fU = eD
	fV = eE
	fW = eF
M:
	if fW == 0 {
		fX = fQ
		fY = fR
		fZ = fS
		f0 = fT
		f1 = fU
		f2 = fV
		goto O
	}
	ab = fQ
	ac = fR
	ad = fS
	ae = fT
	af = fU
	ag = fV
	ah = fW
k:
	zG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < zG {
		fX = ab
		fY = ac
		fZ = ad
		f0 = ae
		f1 = af
		f2 = ag
		goto O
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = zH
	if zH != 0 {
		fX = ab
		fY = ac
		fZ = ad
		f0 = ae
		f1 = af
		f2 = ag
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	fX = ab
	fY = ac
	fZ = ad
	f0 = ae
	f1 = af
	f2 = ag
O:
	if f1 == 0 {
		dm = fX
		dn = fY
		do = fZ
		dp = f0
		dq = f2
		goto P
	}
	g = fX
	h = fY
	i = fZ
	j = f0
	k = f1
	l = f2
b:
	zI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < zI {
		dm = g
		dn = h
		do = i
		dp = j
		dq = l
		goto P
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = zJ
	if zJ != 0 {
		dm = g
		dn = h
		do = i
		dp = j
		dq = l
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dm = g
	dn = h
	do = i
	dp = j
	dq = l
P:
	if dq == 0 {
		goto Q
	}
	zK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < zK {
		goto Q
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = zL
	if zL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
Q:
	if dm == 0 {
		c = dn
		d = do
		e = dp
		goto a
	}
	zM = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < zM {
		c = dn
		d = do
		e = dp
		goto a
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = zN
	if zN != 0 {
		c = dn
		d = do
		e = dp
		goto a
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	c = dn
	d = do
	e = dp
	goto a
ed:
	jD = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jD {
		goto ax
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = jE
	if jE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ax:
	eL = 0
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[45])))
	dt = Fn3432(m, Bj, eL, eL, eL, eL)
	a = m.M
	if dt == 0 {
		c = b
		d = f
		e = 4
		goto a
	}
	jF = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[30])))
	Bl = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[45])))
	Bm = m.Env.PyDict_SetItem(m, Bk, Bl, dt)
	a = m.M
	if !(0 <= Bm) {
		az = dt
		aA = 4
		aB = eL
		goto j
	}
	jG = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < jG {
		goto ay
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = jH
	if jH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
ay:
	eM = 0
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[46])))
	du = Fn3432(m, Bo, eM, eM, eM, eM)
	a = m.M
	if du == 0 {
		c = b
		d = f
		e = 5
		goto a
	}
	jI = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[30])))
	Bq = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[46])))
	Br = m.Env.PyDict_SetItem(m, Bp, Bq, du)
	a = m.M
	if !(0 <= Br) {
		az = du
		aA = 5
		aB = eM
		goto j
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jJ {
		goto az
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = jK
	if jK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
az:
	eN = 0
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[47])))
	dv = Fn3432(m, Bt, eN, eN, eN, eN)
	a = m.M
	if dv == 0 {
		c = b
		d = f
		e = 6
		goto a
	}
	jL = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[30])))
	Bv = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[47])))
	Bw = m.Env.PyDict_SetItem(m, Bu, Bv, dv)
	a = m.M
	if !(0 <= Bw) {
		az = dv
		aA = 6
		aB = eN
		goto j
	}
	jM = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < jM {
		goto aA
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = jN
	if jN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aA:
	eO = 0
	Bx = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[48])))
	dw = Fn3432(m, By, eO, eO, eO, eO)
	a = m.M
	if dw == 0 {
		c = b
		d = f
		e = 7
		goto a
	}
	jO = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[30])))
	BA = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[48])))
	BB = m.Env.PyDict_SetItem(m, Bz, BA, dw)
	a = m.M
	if !(0 <= BB) {
		az = dw
		aA = 7
		aB = eO
		goto j
	}
	jP = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < jP {
		goto aB
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = jQ
	if jQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aB:
	eP = 0
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[49])))
	dx = Fn3432(m, BD, eP, eP, eP, eP)
	a = m.M
	if dx == 0 {
		c = b
		d = f
		e = 8
		goto a
	}
	jR = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[30])))
	BF = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[49])))
	BG = m.Env.PyDict_SetItem(m, BE, BF, dx)
	a = m.M
	if !(0 <= BG) {
		az = dx
		aA = 8
		aB = eP
		goto j
	}
	jS = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jS {
		goto aC
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = jT
	if jT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aC:
	jU = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BH
	gZ = 0
	BI = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[51])))
	cP = Fn3432(m, BI, b+48, 1, gZ, gZ)
	a = m.M
	if cP == 0 {
		c = b
		d = 1
		e = 9
		goto a
	}
	jV = 9
	BJ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[50])))
	dy = Fn3433(m, cP, jW)
	a = m.M
	if dy == 0 {
		az = cP
		aA = jV
		aB = gZ
		goto j
	}
	jX = 0
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[30])))
	BM = m.Env.PyDict_SetItem(m, BL, jW, dy)
	a = m.M
	if BM < jX {
		A = cP
		B = jV
		C = dy
		D = jX
		goto e
	}
	jY = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jY {
		goto aD
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = jZ
	if jZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aD:
	j0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j0 {
		goto aE
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = j1
	if j1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aE:
	j2 = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BN
	g0 = 0
	BO = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[53])))
	cQ = Fn3432(m, BO, b+48, 1, g0, g0)
	a = m.M
	if cQ != 0 {
		goto eh
	}
	c = b
	d = 1
	e = 10
	goto a
R:
	a1 = il
	ba = im
	bb = in
	bc = 0
	bd = io
	be = ip
	bf = iq
	goto p
e:
	zn = 0
	il = A
	im = B
	in = zn
	io = C
	ip = D
	iq = zn
	goto R
eh:
	j3 = 10
	BP = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[52])))
	dz = Fn3433(m, cQ, j4)
	a = m.M
	if dz == 0 {
		az = cQ
		aA = j3
		aB = g0
		goto j
	}
	j5 = 0
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[30])))
	BS = m.Env.PyDict_SetItem(m, BR, j4, dz)
	a = m.M
	if BS < j5 {
		A = cQ
		B = j3
		C = dz
		D = j5
		goto e
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < j6 {
		goto aF
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = j7
	if j7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aF:
	j8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j8 {
		goto aG
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j9
	if j9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aG:
	g1 = m.G1
	UB = *(*int64)(unsafe.Add(a, uint32(g1)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = UB
	BT = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BT
	g2 = 0
	BU = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[56])))
	aX = Fn3432(m, BU, b+48, 3, g2, g2)
	a = m.M
	if aX == 0 {
		c = b
		d = 1
		e = 11
		goto a
	}
	g3 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[55])))
	kb = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[57])))
	dA = 11
	kc = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[54])))
	dB = Fn3433(m, aX, kc)
	a = m.M
	if dB == 0 {
		az = aX
		aA = dA
		aB = g2
		goto j
	}
	kd = 0
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[30])))
	BX = m.Env.PyDict_SetItem(m, BW, kc, dB)
	a = m.M
	if BX < kd {
		A = aX
		B = dA
		C = dB
		D = kd
		goto e
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < ke {
		goto aH
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = kf
	if kf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
aH:
	dC = Fn3433(m, aX, kb)
	a = m.M
	if dC == 0 {
		Y = aX
		Z = dA
		goto g
	}
	kg = 0
	BY = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[30])))
	B0 = m.Env.PyDict_SetItem(m, BZ, kb, dC)
	a = m.M
	if B0 < kg {
		A = aX
		B = dA
		C = dC
		D = kg
		goto e
	}
	kh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < kh {
		goto aI
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ki
	if ki != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
aI:
	dD = Fn3433(m, aX, ka)
	a = m.M
	if dD == 0 {
		Y = aX
		Z = dA
		goto g
	}
	kj = 0
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[30])))
	B3 = m.Env.PyDict_SetItem(m, B2, ka, dD)
	a = m.M
	if B3 < kj {
		A = aX
		B = dA
		C = dD
		D = kj
		goto e
	}
	kk = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < kk {
		goto aJ
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = kl
	if kl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aJ:
	km = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < km {
		goto aK
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kn
	if kn != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	g4 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B5
	g5 = 0
	B6 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[45])))
	bo = Fn3432(m, B6, b+48, 2, g5, g5)
	a = m.M
	if bo != 0 {
		goto ei
	}
	c = b
	d = 1
	e = 12
	goto a
g:
	az = Y
	aA = Z
	aB = 0
	goto j
ei:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[59])))
	ge = 12
	kq = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[58])))
	dE = Fn3433(m, bo, kq)
	a = m.M
	if dE == 0 {
		ew = bo
		ex = ge
		ey = g5
		goto z
	}
	kr = 0
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[30])))
	B9 = m.Env.PyDict_SetItem(m, B8, kq, dE)
	a = m.M
	if B9 < kr {
		A = bo
		B = ge
		C = dE
		D = kr
		goto e
	}
	ks = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ks {
		goto aL
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = kt
	if kt != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aL:
	dF = Fn3433(m, bo, kp)
	a = m.M
	if dF == 0 {
		Y = bo
		Z = ge
		goto g
	}
	ku = 0
	Ca = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[30])))
	Cc = m.Env.PyDict_SetItem(m, Cb, kp, dF)
	a = m.M
	if Cc < ku {
		A = bo
		B = ge
		C = dF
		D = ku
		goto e
	}
	kv = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < kv {
		goto aM
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = kw
	if kw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aM:
	kx = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kx {
		goto aN
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ky
	if ky != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aN:
	g6 = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cd
	Ce = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ce
	g7 = 0
	Cf = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[46])))
	bp = Fn3432(m, Cf, b+48, 2, g7, g7)
	a = m.M
	if bp != 0 {
		goto ej
	}
	c = b
	d = 1
	e = 13
	goto a
z:
	zo = ew
	zp = ex
	zq = 0
	zr = ey
	goto ee
ej:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[61])))
	gf = 13
	kB = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[60])))
	dG = Fn3433(m, bp, kB)
	a = m.M
	if dG == 0 {
		ew = bp
		ex = gf
		ey = g7
		goto z
	}
	kC = 0
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[30])))
	Ci = m.Env.PyDict_SetItem(m, Ch, kB, dG)
	a = m.M
	if Ci < kC {
		A = bp
		B = gf
		C = dG
		D = kC
		goto e
	}
	kD = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < kD {
		goto aO
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = kE
	if kE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aO:
	dH = Fn3433(m, bp, kA)
	a = m.M
	if dH == 0 {
		Y = bp
		Z = gf
		goto g
	}
	kF = 0
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[30])))
	Cl = m.Env.PyDict_SetItem(m, Ck, kA, dH)
	a = m.M
	if Cl < kF {
		A = bp
		B = gf
		C = dH
		D = kF
		goto e
	}
	kG = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kG {
		goto aP
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = kH
	if kH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aP:
	kI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kI {
		goto aQ
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kJ
	if kJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aQ:
	dI = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cm
	Cn = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Cn
	Co = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Co
	Cp = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Cp
	Cq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Cq
	g8 = 0
	Cr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[67])))
	U = Fn3432(m, Cr, b+48, 5, g8, g8)
	a = m.M
	if U == 0 {
		c = b
		d = 1
		e = 14
		goto a
	}
	eQ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[66])))
	kL = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[65])))
	kM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[64])))
	kN = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[63])))
	bq = 14
	kO = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[62])))
	dJ = Fn3433(m, U, kO)
	a = m.M
	if dJ == 0 {
		ew = U
		ex = bq
		ey = g8
		goto z
	}
	kP = 0
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[30])))
	Cu = m.Env.PyDict_SetItem(m, Ct, kO, dJ)
	a = m.M
	if Cu < kP {
		A = U
		B = bq
		C = dJ
		D = kP
		goto e
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < kQ {
		goto aR
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = kR
	if kR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aR:
	dK = Fn3433(m, U, kN)
	a = m.M
	if dK == 0 {
		Y = U
		Z = bq
		goto g
	}
	kS = 0
	Cv = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[30])))
	Cx = m.Env.PyDict_SetItem(m, Cw, kN, dK)
	a = m.M
	if Cx < kS {
		A = U
		B = bq
		C = dK
		D = kS
		goto e
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kT {
		goto aS
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = kU
	if kU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aS:
	dL = Fn3433(m, U, kM)
	a = m.M
	if dL == 0 {
		Y = U
		Z = bq
		goto g
	}
	kV = 0
	Cy = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[30])))
	CA = m.Env.PyDict_SetItem(m, Cz, kM, dL)
	a = m.M
	if CA < kV {
		A = U
		B = bq
		C = dL
		D = kV
		goto e
	}
	kW = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kW {
		goto aT
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = kX
	if kX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aT:
	dM = Fn3433(m, U, kL)
	a = m.M
	if dM == 0 {
		Y = U
		Z = bq
		goto g
	}
	kY = 0
	CB = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[30])))
	CD = m.Env.PyDict_SetItem(m, CC, kL, dM)
	a = m.M
	if CD < kY {
		A = U
		B = bq
		C = dM
		D = kY
		goto e
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kZ {
		goto aU
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = k0
	if k0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aU:
	dN = Fn3433(m, U, kK)
	a = m.M
	if dN == 0 {
		Y = U
		Z = bq
		goto g
	}
	k1 = 0
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[30])))
	CG = m.Env.PyDict_SetItem(m, CF, kK, dN)
	a = m.M
	if CG < k1 {
		A = U
		B = bq
		C = dN
		D = k1
		goto e
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < k2 {
		goto aV
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = k3
	if k3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
aV:
	k4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k4 {
		goto aW
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k5
	if k5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	gg = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CH
	CI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = CI
	CJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[70])))
	k6 = 2
	CK = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[71])))
	br = Fn3432(m, CJ, b+48, k6, CK, k6)
	a = m.M
	if br == 0 {
		c = b
		d = 1
		e = 16
		goto a
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[69])))
	gh = 16
	k9 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[68])))
	dO = Fn3433(m, br, k9)
	a = m.M
	if dO == 0 {
		Y = br
		Z = gh
		goto g
	}
	la = 0
	CL = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[30])))
	CN = m.Env.PyDict_SetItem(m, CM, k9, dO)
	a = m.M
	if CN < la {
		A = br
		B = gh
		C = dO
		D = la
		goto e
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < lb {
		goto aX
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = lc
	if lc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aX:
	dP = Fn3433(m, br, k8)
	a = m.M
	if dP == 0 {
		Y = br
		Z = gh
		goto g
	}
	ld = 0
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[30])))
	CQ = m.Env.PyDict_SetItem(m, CP, k8, dP)
	a = m.M
	if CQ < ld {
		A = br
		B = gh
		C = dP
		D = ld
		goto e
	}
	le = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < le {
		goto aY
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = lf
	if lf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
aY:
	lg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lg {
		goto aZ
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lh
	if lh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aZ:
	bA = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CR
	UC = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = UC
	CS = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = CS
	CT = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CT
	UD = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = UD
	CU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = CU
	UE = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = UE
	CV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
	CW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[80])))
	dQ = Fn3432(m, CV, b+48, 10, CW, 2)
	a = m.M
	if dQ == 0 {
		c = b
		d = 1
		e = 17
		goto a
	}
	cR = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CX
	UF = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = UF
	CY = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = CY
	CZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CZ
	UG = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = UG
	C0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C0
	UH = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = UH
	g9 = 0
ek:
	li = *(*int32)(unsafe.Add(a, uint32(b+48+g9)))
	dR = Fn3433(m, dQ, li)
	a = m.M
	if dR == 0 {
		goto a0
	}
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[30])))
	C3 = m.Env.PyDict_SetItem(m, C2, li, dR)
	a = m.M
	if C3 < 0 {
		goto a0
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < lj {
		goto a1
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = lk
	if lk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
a1:
	ll = g9 + 4
	if ll != 40 {
		g9 = ll
		goto ek
	}
	lm = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < lm {
		goto a2
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ln
	if ln != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
a2:
	ha = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C4
	C5 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[82])))
	C6 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[83])))
	cS = Fn3432(m, C5, b+48, 1, C6, 2)
	a = m.M
	if cS != 0 {
		goto el
	}
	c = b
	d = 1
	e = 29
	goto a
l:
	zm = 0
	a2 = aF
	a3 = aG
	a4 = zm
	a5 = aH
	aL = aI
	a6 = aJ
	a7 = aK
	a8 = zm
	goto n
m:
	zl = 0
	aF = aS
	aG = zl
	aH = aT
	aI = aU
	aJ = zl
	aK = aV
	goto l
S:
	aS = ii
	aT = 0
	aU = ij
	aV = ik
	goto m
A:
	zk = 0
	il = es
	im = et
	in = eu
	io = ev
	ip = zk
	iq = zk
	goto R
a3:
	mk = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mk {
		goto a4
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ml
	if ml != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	if mj == 0 {
		goto em
	}
	mm = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DU
	hf = 0
	DV = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[85])))
	cW = Fn3432(m, DV, b+48, 1, hf, hf)
	a = m.M
	if cW != 0 {
		goto en
	}
	c = b
	d = 1
	e = 37
	goto a
a0:
	es = dQ
	et = 17
	eu = 0
	ev = dR
	goto A
el:
	lo = 29
	C7 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[81])))
	dS = Fn3433(m, cS, lp)
	a = m.M
	if dS == 0 {
		Y = cS
		Z = lo
		goto g
	}
	lq = 0
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[30])))
	Da = m.Env.PyDict_SetItem(m, C9, lp, dS)
	a = m.M
	if Da < lq {
		A = cS
		B = lo
		C = dS
		D = lq
		goto e
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lr {
		goto a5
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ls
	if ls != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
a5:
	lt = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lt {
		goto a6
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lu
	if lu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
a6:
	hb = m.G1
	UI = *(*int64)(unsafe.Add(a, uint32(hb)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = UI
	Db = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[87])))
	lv = 2
	Dc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[88])))
	bs = Fn3432(m, Db, b+48, lv, Dc, lv)
	a = m.M
	if bs == 0 {
		c = b
		d = 1
		e = 30
		goto a
	}
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[89])))
	gi = 30
	ly = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[86])))
	dT = Fn3433(m, bs, ly)
	a = m.M
	if dT == 0 {
		Y = bs
		Z = gi
		goto g
	}
	lz = 0
	Dd = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[30])))
	Df = m.Env.PyDict_SetItem(m, De, ly, dT)
	a = m.M
	if Df < lz {
		A = bs
		B = gi
		C = dT
		D = lz
		goto e
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lA {
		goto a7
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lB
	if lB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
a7:
	dU = Fn3433(m, bs, lx)
	a = m.M
	if dU == 0 {
		Y = bs
		Z = gi
		goto g
	}
	lC = 0
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[30])))
	Di = m.Env.PyDict_SetItem(m, Dh, lx, dU)
	a = m.M
	if Di < lC {
		A = bs
		B = gi
		C = dU
		D = lC
		goto e
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lD {
		goto a8
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = lE
	if lE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
a8:
	lF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lF {
		goto a9
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lG
	if lG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a9:
	hc = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dj
	Dk = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[91])))
	lH = 1
	Dl = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[92])))
	cT = Fn3432(m, Dk, b+48, lH, Dl, lH)
	a = m.M
	if cT == 0 {
		c = b
		d = 1
		e = 31
		goto a
	}
	lI = 31
	Dm = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[90])))
	dV = Fn3433(m, cT, lJ)
	a = m.M
	if dV == 0 {
		Y = cT
		Z = lI
		goto g
	}
	lK = 0
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[30])))
	Dp = m.Env.PyDict_SetItem(m, Do, lJ, dV)
	a = m.M
	if Dp < lK {
		A = cT
		B = lI
		C = dV
		D = lK
		goto e
	}
	lL = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lL {
		goto ba
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = lM
	if lM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
ba:
	lN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lN {
		goto bb
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lO
	if lO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bb:
	hd = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dq
	Dr = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[94])))
	lP = 1
	Ds = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[95])))
	cU = Fn3432(m, Dr, b+48, lP, Ds, lP)
	a = m.M
	if cU == 0 {
		c = b
		d = 1
		e = 32
		goto a
	}
	lQ = 32
	Dt = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[93])))
	dW = Fn3433(m, cU, lR)
	a = m.M
	if dW == 0 {
		Y = cU
		Z = lQ
		goto g
	}
	lS = 0
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[30])))
	Dw = m.Env.PyDict_SetItem(m, Dv, lR, dW)
	a = m.M
	if Dw < lS {
		A = cU
		B = lQ
		C = dW
		D = lS
		goto e
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < lT {
		goto bc
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = lU
	if lU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bc:
	lV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lV {
		goto bd
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lW
	if lW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bd:
	he = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dx
	Dy = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[97])))
	lX = 1
	Dz = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[98])))
	cV = Fn3432(m, Dy, b+48, lX, Dz, lX)
	a = m.M
	if cV == 0 {
		c = b
		d = 1
		e = 33
		goto a
	}
	lY = 33
	DA = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[96])))
	dX = Fn3433(m, cV, lZ)
	a = m.M
	if dX == 0 {
		Y = cV
		Z = lY
		goto g
	}
	l1 = 0
	DB = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[30])))
	DD = m.Env.PyDict_SetItem(m, DC, lZ, dX)
	a = m.M
	if DD < l1 {
		A = cV
		B = lY
		C = dX
		D = l1
		goto e
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < l2 {
		goto be
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = l3
	if l3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
be:
	l4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < l4 {
		goto bf
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = l5
	if l5 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bf:
	gj = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DE
	DF = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DF
	DG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[101])))
	DH = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[102])))
	bt = Fn3432(m, DG, b+48, 2, DH, 1)
	a = m.M
	if bt == 0 {
		c = b
		d = 1
		e = 34
		goto a
	}
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[100])))
	gk = 34
	l8 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[99])))
	dY = Fn3433(m, bt, l8)
	a = m.M
	if dY == 0 {
		Y = bt
		Z = gk
		goto g
	}
	l9 = 0
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[30])))
	DK = m.Env.PyDict_SetItem(m, DJ, l8, dY)
	a = m.M
	if DK < l9 {
		A = bt
		B = gk
		C = dY
		D = l9
		goto e
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ma {
		goto bg
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = mb
	if mb != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bg:
	dZ = Fn3433(m, bt, l7)
	a = m.M
	if dZ == 0 {
		Y = bt
		Z = gk
		goto g
	}
	mc = 0
	DL = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[30])))
	DN = m.Env.PyDict_SetItem(m, DM, l7, dZ)
	a = m.M
	if DN < mc {
		A = bt
		B = gk
		C = dZ
		D = mc
		goto e
	}
	md = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < md {
		goto bh
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = me
	if me != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
bh:
	mf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mf {
		goto bi
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mg
	if mg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bi:
	DO = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[62])))
	bu = Fn3434(m, DP)
	a = m.M
	if bu == 0 {
		c = b
		d = 1
		e = 36
		goto a
	}
	DQ = m.G31
	if bu == DQ {
		goto bj
	}
	DR = m.G30
	if bu == DR {
		goto bj
	}
	DS = m.G5
	if bu != DS {
		goto eo
	}
bj:
	DT = m.G31
	mj = base.B2i32(bu == DT)
	goto a3
eo:
	mh = 0
	mi = m.Env.PyObject_IsTrue(m, bu)
	a = m.M
	if mh <= mi {
		mj = mi
		goto a3
	}
	az = bu
	aA = 36
	aB = mh
	goto j
G:
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[49])))
	bQ = Fn3434(m, D5)
	a = m.M
	if bQ != 0 {
		goto ep
	}
	c = b
	d = 1
	e = 41
	goto a
em:
	hg = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[30])))
	D1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[84])))
	D2 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[103])))
	D3 = m.Env.PyDict_SetItem(m, D0, D1, D2)
	a = m.M
	if 0 <= D3 {
		goto G
	}
	c = b
	d = 1
	e = 39
	goto a
en:
	mn = 37
	DW = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[84])))
	d0 = Fn3433(m, cW, mo)
	a = m.M
	if d0 == 0 {
		ew = cW
		ex = mn
		ey = hf
		goto z
	}
	mp = 0
	DX = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[30])))
	DZ = m.Env.PyDict_SetItem(m, DY, mo, d0)
	a = m.M
	if DZ < mp {
		A = cW
		B = mn
		C = d0
		D = mp
		goto e
	}
	mq = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < mq {
		goto bk
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mr
	if mr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bk:
	ms = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ms {
		goto G
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mt
	if mt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto G
ep:
	D6 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[104])))
	D7 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(D7)+72))
	if mv == 0 {
		goto eq
	}
	D8 = m.T0[mv].(func(*base.Module, int32, int32) int32)(m, bQ, mu)
	a = m.M
	cX = D8
er:
	if cX != 0 {
		goto es
	}
	az = bQ
	aA = 41
	aB = 0
	goto j
eq:
	D9 = m.Env.PyObject_GetAttr(m, bQ, mu)
	a = m.M
	cX = D9
	goto er
es:
	mw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mw {
		goto bl
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mx
	if mx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bl:
	gl = 0
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[105])))
	Ec = m.Env.PyObject_RichCompare(m, cX, Eb, gl)
	a = m.M
	my = Fn3435(m, Ec)
	a = m.M
	if !(gl <= my) {
		aS = 41
		aT = gl
		aU = cX
		aV = 0
		goto m
	}
	mz = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mz {
		goto bm
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mA
	if mA != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bm:
	if my == 0 {
		goto H
	}
	mB = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ed
	hh = 0
	Ee = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[107])))
	cY = Fn3432(m, Ee, b+48, 1, hh, hh)
	a = m.M
	if cY != 0 {
		goto et
	}
	c = b
	d = 1
	e = 42
	goto a
H:
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[49])))
	bR = Fn3434(m, Ek)
	a = m.M
	if bR != 0 {
		goto eu
	}
	c = b
	d = 1
	e = 44
	goto a
et:
	Ef = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[106])))
	d1 = Fn3433(m, cY, mC)
	a = m.M
	if d1 == 0 {
		ii = 42
		ij = cY
		ik = hh
		goto S
	}
	mD = 0
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[30])))
	Ei = m.Env.PyDict_SetItem(m, Eh, mC, d1)
	a = m.M
	if !(mD <= Ei) {
		es = d1
		et = 42
		eu = mD
		ev = cY
		goto A
	}
	mE = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < mE {
		goto bn
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = mF
	if mF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bn:
	mG = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < mG {
		goto H
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = mH
	if mH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto H
eu:
	El = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[104])))
	Em = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(Em)+72))
	if mJ == 0 {
		goto ev
	}
	En = m.T0[mJ].(func(*base.Module, int32, int32) int32)(m, bR, mI)
	a = m.M
	cZ = En
ew:
	if cZ != 0 {
		goto ex
	}
	aS = 44
	aT = gl
	aU = bR
	aV = 0
	goto m
ev:
	Eo = m.Env.PyObject_GetAttr(m, bR, mI)
	a = m.M
	cZ = Eo
	goto ew
ex:
	mK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < mK {
		goto bo
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = mL
	if mL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bo:
	hi = 0
	Ep = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[108])))
	Er = m.Env.PyObject_RichCompare(m, cZ, Eq, int32(5))
	a = m.M
	mM = Fn3435(m, Er)
	a = m.M
	if !(hi <= mM) {
		az = cZ
		aA = 44
		aB = hi
		goto j
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < mN {
		goto bp
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mO
	if mO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bp:
	if mM == 0 {
		goto ey
	}
	mP = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Es
	hj = 0
	Et = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[67])))
	c0 = Fn3432(m, Et, b+48, 1, hj, hj)
	a = m.M
	if c0 != 0 {
		goto ez
	}
	c = b
	d = 1
	e = 45
	goto a
D:
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[49])))
	bS = Fn3434(m, EF)
	a = m.M
	if bS != 0 {
		goto eA
	}
	c = b
	d = 1
	e = 49
	goto a
bq:
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
	goto D
ey:
	mX = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ey
	hk = 0
	Ez = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[110])))
	c1 = Fn3432(m, Ez, b+48, 1, hk, hk)
	a = m.M
	if c1 != 0 {
		goto eB
	}
	c = b
	d = 1
	e = 47
	goto a
ez:
	mQ = 45
	Eu = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[109])))
	d2 = Fn3433(m, c0, mR)
	a = m.M
	if d2 == 0 {
		ew = c0
		ex = mQ
		ey = hj
		goto z
	}
	mS = 0
	Ev = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[30])))
	Ex = m.Env.PyDict_SetItem(m, Ew, mR, d2)
	a = m.M
	if Ex < mS {
		A = c0
		B = mQ
		C = d2
		D = mS
		goto e
	}
	mT = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mT {
		goto br
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mU
	if mU != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
br:
	mV = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mV {
		goto D
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = mW
	if mW == 0 {
		m5 = c0
		goto bq
	}
	goto D
eB:
	mY = 47
	EA = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[109])))
	d3 = Fn3433(m, c1, mZ)
	a = m.M
	if d3 == 0 {
		ew = c1
		ex = mY
		ey = hk
		goto z
	}
	m0 = 0
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[30])))
	ED = m.Env.PyDict_SetItem(m, EC, mZ, d3)
	a = m.M
	if ED < m0 {
		A = c1
		B = mY
		C = d3
		D = m0
		goto e
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < m1 {
		goto bs
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = m2
	if m2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bs:
	m3 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < m3 {
		goto D
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = m4
	if m4 != 0 {
		goto D
	}
	m5 = c1
	goto bq
eA:
	EG = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[104])))
	EH = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(EH)+72))
	if m7 == 0 {
		goto eC
	}
	EI = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, bS, m6)
	a = m.M
	c2 = EI
eD:
	if c2 != 0 {
		goto eE
	}
	az = bS
	aA = 49
	aB = hi
	goto j
eC:
	EJ = m.Env.PyObject_GetAttr(m, bS, m6)
	a = m.M
	c2 = EJ
	goto eD
eE:
	m8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < m8 {
		goto bt
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = m9
	if m9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bt:
	gm = 0
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[111])))
	EM = m.Env.PyObject_RichCompare(m, c2, EL, gm)
	a = m.M
	na = Fn3435(m, EM)
	a = m.M
	if !(gm <= na) {
		aS = 49
		aT = gm
		aU = c2
		aV = 0
		goto m
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < nb {
		goto bu
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nc
	if nc != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bu:
	if na == 0 {
		goto eF
	}
	nd = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EN
	hl = 0
	EO = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[110])))
	c3 = Fn3432(m, EO, b+48, 1, hl, hl)
	a = m.M
	if c3 != 0 {
		goto eG
	}
	c = b
	d = 1
	e = 50
	goto a
E:
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[46])))
	d6 = Fn3434(m, E0)
	a = m.M
	if d6 != 0 {
		goto eH
	}
	c = b
	d = 1
	e = 54
	goto a
bv:
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
	goto E
eF:
	nk = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ET
	hm = 0
	EU = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[113])))
	c4 = Fn3432(m, EU, b+48, 1, hm, hm)
	a = m.M
	if c4 != 0 {
		goto eI
	}
	c = b
	d = 1
	e = 52
	goto a
eG:
	EP = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[112])))
	d4 = Fn3433(m, c3, ne)
	a = m.M
	if d4 == 0 {
		ii = 50
		ij = c3
		ik = hl
		goto S
	}
	nf = 0
	EQ = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[30])))
	ES = m.Env.PyDict_SetItem(m, ER, ne, d4)
	a = m.M
	if !(nf <= ES) {
		es = d4
		et = 50
		eu = nf
		ev = c3
		goto A
	}
	ng = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < ng {
		goto bw
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = nh
	if nh != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bw:
	ni = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ni {
		goto E
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = nj
	if nj == 0 {
		nr = c3
		goto bv
	}
	goto E
eI:
	EV = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[112])))
	d5 = Fn3433(m, c4, nl)
	a = m.M
	if d5 == 0 {
		ii = 52
		ij = c4
		ik = hm
		goto S
	}
	nm = 0
	EW = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[30])))
	EY = m.Env.PyDict_SetItem(m, EX, nl, d5)
	a = m.M
	if !(nm <= EY) {
		es = d5
		et = 52
		eu = nm
		ev = c4
		goto A
	}
	nn = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < nn {
		goto bx
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = no
	if no != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bx:
	np = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < np {
		goto E
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nq
	if nq != 0 {
		goto E
	}
	nr = c4
	goto bv
eH:
	ns = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[114])))
	E2 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[115])))
	d7 = Fn3436(m, d6, E1, E2)
	a = m.M
	if d7 == 0 {
		aS = 54
		aT = gm
		aU = d6
		aV = 0
		goto m
	}
	nt = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < nt {
		goto by
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = nu
	if nu != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
by:
	bv = 0
	nv = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[30])))
	E4 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[114])))
	E5 = m.Env.PyDict_SetItem(m, E3, E4, d7)
	a = m.M
	if !(bv <= E5) {
		az = d7
		aA = 54
		aB = bv
		goto j
	}
	nw = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < nw {
		goto bz
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = nx
	if nx != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bz:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[64])))
	aY = Fn3434(m, E7)
	a = m.M
	if aY == 0 {
		c = b
		d = 1
		e = 56
		goto a
	}
	d8 = 57
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[60])))
	bT = Fn3434(m, E9)
	a = m.M
	if bT == 0 {
		az = aY
		aA = d8
		aB = bv
		goto j
	}
	Fa = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[116])))
	Fb = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(Fb)+72))
	if nz == 0 {
		goto eJ
	}
	Fc = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, bT, ny)
	a = m.M
	bg = Fc
eK:
	if bg == 0 {
		es = aY
		et = d8
		eu = bv
		ev = bT
		goto A
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nA {
		goto bA
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nB
	if nB != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bA:
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[60])))
	bU = Fn3434(m, Ff)
	a = m.M
	if bU != 0 {
		goto eL
	}
	ze = aY
	zf = d8
	zg = bv
	zh = bg
	zi = 0
eM:
	zj = 0
	a1 = ze
	ba = zf
	bb = zg
	bc = zh
	bd = zj
	be = zi
	bf = zj
	goto p
eJ:
	Fd = m.Env.PyObject_GetAttr(m, bT, ny)
	a = m.M
	bg = Fd
	goto eK
eL:
	Fg = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[117])))
	Fh = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(Fh)+72))
	if nD == 0 {
		goto eN
	}
	Fi = m.T0[nD].(func(*base.Module, int32, int32) int32)(m, bU, nC)
	a = m.M
	bB = Fi
eO:
	if bB != 0 {
		goto eP
	}
	nE = 0
	a1 = aY
	ba = d8
	bb = bv
	bc = bg
	bd = bU
	be = nE
	bf = nE
	goto p
eN:
	Fj = m.Env.PyObject_GetAttr(m, bU, nC)
	a = m.M
	bB = Fj
	goto eO
eP:
	nF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nF {
		goto bB
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nG
	if nG != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bB:
	Fk = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[60])))
	bV = Fn3434(m, Fl)
	a = m.M
	if bV == 0 {
		nH = 0
		a1 = aY
		ba = d8
		bb = bv
		bc = bg
		bd = nH
		be = nH
		bf = bB
		goto p
	}
	Fm = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[118])))
	Fn = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(Fn)+72))
	if nJ == 0 {
		goto eQ
	}
	Fo = m.T0[nJ].(func(*base.Module, int32, int32) int32)(m, bV, nI)
	a = m.M
	c5 = Fo
eR:
	if c5 != 0 {
		goto eS
	}
	a1 = aY
	ba = d8
	bb = bv
	bc = bg
	bd = bV
	be = 0
	bf = bB
	goto p
eQ:
	Fp = m.Env.PyObject_GetAttr(m, bV, nI)
	a = m.M
	c5 = Fp
	goto eR
eS:
	nK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < nK {
		goto bC
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nL
	if nL != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	nM = 56
	d9 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if d9 == 0 {
		a1 = aY
		ba = nM
		bb = bv
		bc = bg
		bd = 0
		be = c5
		bf = bB
		goto p
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nN {
		goto bD
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nO
	if nO != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bD:
	nP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < nP {
		goto bE
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = nQ
	if nQ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bE:
	nR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nR {
		goto bF
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nS
	if nS != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bF:
	ea = Fn3437(m, aY, d9)
	a = m.M
	if ea == 0 {
		es = aY
		et = nM
		eu = bv
		ev = d9
		goto A
	}
	nT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nT {
		goto bG
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nU
	if nU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bG:
	nV = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < nV {
		goto bH
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = nW
	if nW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bH:
	hn = 0
	nX = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[30])))
	Fr = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[119])))
	Fs = m.Env.PyDict_SetItem(m, Fq, Fr, ea)
	a = m.M
	if hn <= Fs {
		goto eT
	}
	x = hn
	y = 56
	z = ea
f:
	y5 = 0
	ab = x
	ac = b
	ad = f
	ae = y
	af = y5
	ag = y5
	ah = z
	goto k
T:
	zd = 0
	aF = id
	aG = zd
	aH = ie
	aI = ig
	aJ = ih
	aK = zd
	goto l
bI:
	id = 59
	ie = 0
	ig = zc
	ih = bw
	goto T
s:
	zb = 0
	ez = zb
	eA = b
	eB = f
	eC = cB
	eD = cC
	eE = zb
	eF = cD
	eG = cE
	goto N
t:
	cB = cy
	cC = 0
	cD = cz
	cE = cA
	goto s
U:
	cB = 62
	cC = ic
	cD = 0
	cE = bD
	goto s
bJ:
	c = b
	d = 1
	e = 72
	goto a
h:
	zs = an
	zt = ao
	zu = 0
	zv = ap
	zw = aq
	goto ef
d:
	za = 0
	a1 = o
	ba = p
	bb = za
	bc = q
	bd = za
	be = r
	bf = s
	goto p
bK:
	c = b
	d = 1
	e = 87
	goto a
u:
	y9 = 0
	ez = cu
	eA = b
	eB = f
	eC = cv
	eD = cw
	eE = y9
	eF = y9
	eG = cx
	goto N
B:
	cu = er
	cv = 87
	cw = b0
	cx = aM
	goto u
q:
	y8 = 0
	cF = bz
	cG = b
	cH = f
	cI = 87
	cJ = b0
	cK = y8
	cL = ai
	cM = y8
	cN = aM
	goto C
bL:
	c = b
	d = 1
	e = 102
	goto a
bM:
	c = b
	d = 1
	e = 118
	goto a
o:
	y7 = 0
	cF = bn
	cG = b
	cH = f
	cI = 118
	cJ = N
	cK = y7
	cL = aa
	cM = y7
	cN = aN
	goto C
bN:
	c = b
	d = 1
	e = 134
	goto a
v:
	aS = a9
	aT = ct
	aU = F
	aV = 0
	goto m
i:
	y6 = 0
	aF = av
	aG = aw
	aH = y6
	aI = ax
	aJ = ay
	aK = y6
	goto l
eT:
	nY = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < nY {
		goto bO
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nZ
	if nZ != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bO:
	Ft = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[64])))
	bw = Fn3434(m, Fu)
	a = m.M
	if bw == 0 {
		c = b
		d = 1
		e = 59
		goto a
	}
	Fv = m.G1
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[60])))
	bW = Fn3434(m, Fw)
	a = m.M
	if bW == 0 {
		x = hn
		y = 59
		z = bw
		goto f
	}
	Fx = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[117])))
	Fy = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(Fy)+72))
	if n1 == 0 {
		goto eU
	}
	Fz = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, bW, n0)
	a = m.M
	bC = Fz
eV:
	if bC == 0 {
		zc = bW
		goto bI
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < n2 {
		goto bP
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = n3
	if n3 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bP:
	ho = 0
	hp = 59
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[60])))
	bX = Fn3434(m, FC)
	a = m.M
	if bX != 0 {
		goto eW
	}
	ze = bC
	zf = hp
	zg = 0
	zh = ho
	zi = bw
	goto eM
eU:
	FA = m.Env.PyObject_GetAttr(m, bW, n0)
	a = m.M
	bC = FA
	goto eV
eW:
	FD = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[118])))
	FE = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(FE)+72))
	if n5 == 0 {
		goto eX
	}
	FF = m.T0[n5].(func(*base.Module, int32, int32) int32)(m, bX, n4)
	a = m.M
	c6 = FF
eY:
	if c6 != 0 {
		goto eZ
	}
	n6 = 0
	a1 = bC
	ba = hp
	bb = n6
	bc = ho
	bd = bX
	be = bw
	bf = n6
	goto p
eX:
	FG = m.Env.PyObject_GetAttr(m, bX, n4)
	a = m.M
	c6 = FG
	goto eY
eZ:
	n7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < n7 {
		goto bQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = n8
	if n8 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	eb = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if eb == 0 {
		o = bC
		p = hp
		q = ho
		r = bw
		s = c6
		goto d
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < n9 {
		goto bR
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = oa
	if oa != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bR:
	ob = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ob {
		goto bS
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = oc
	if oc != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bS:
	ec = Fn3437(m, bw, eb)
	a = m.M
	if ec == 0 {
		zc = eb
		goto bI
	}
	od = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < od {
		goto bT
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oe
	if oe != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bT:
	of = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < of {
		goto bU
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = og
	if og != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bU:
	oh = 0
	oi = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[30])))
	FI = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[120])))
	FJ = m.Env.PyDict_SetItem(m, FH, FI, ec)
	a = m.M
	if !(oh <= FJ) {
		cy = 59
		cz = oh
		cA = ec
		goto t
	}
	oj = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < oj {
		goto bV
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ok
	if ok != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bV:
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		c = b
		d = 1
		e = 62
		goto a
	}
	ol = 0
	om = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[121])))
	FL = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[122])))
	FM = m.Env.PyDict_SetItem(m, bD, FK, FL)
	a = m.M
	if FM < ol {
		ic = ol
		goto U
	}
	on = 0
	oo = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[123])))
	FO = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[124])))
	FP = m.Env.PyDict_SetItem(m, bD, FN, FO)
	a = m.M
	if FP < on {
		ic = on
		goto U
	}
	gn = 0
	eR = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[125])))
	FR = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[126])))
	FS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[30])))
	FT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[127])))
	bY = Fn3438(m, eR+713952, gn, FQ, gn, FR, FS, FT)
	a = m.M
	if bY == gn {
		ic = gn
		goto U
	}
	FU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = bD
	eS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eS {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eS + 1
	if eS == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eS
	if eS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
V:
	op = 0
	oq = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[30])))
	FW = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[125])))
	FX = m.Env.PyDict_SetItem(m, FV, FW, bY)
	a = m.M
	if !(op <= FX) {
		aS = 62
		aT = op
		aU = bY
		aV = 0
		goto m
	}
	or = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < or {
		goto bW
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = os
	if os != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bW:
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[66])))
	K = Fn3434(m, FZ)
	a = m.M
	if K == 0 {
		goto bJ
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		x = 0
		y = 72
		z = K
		goto f
	}
	ot = 0
	ar = 72
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[128])))
	F2 = m.G61
	F3 = m.Env.PyDict_SetItem(m, t, F1, F2)
	a = m.M
	if F3 < ot {
		an = t
		ao = ar
		ap = K
		aq = ot
		goto h
	}
	ou = 0
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[129])))
	F6 = m.G61
	F7 = m.Env.PyDict_SetItem(m, t, F5, F6)
	a = m.M
	if F7 < ou {
		an = t
		ao = ar
		ap = K
		aq = ou
		goto h
	}
	ov = 0
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[130])))
	Ga = m.G61
	Gb = m.Env.PyDict_SetItem(m, t, F9, Ga)
	a = m.M
	if Gb < ov {
		an = t
		ao = ar
		ap = K
		aq = ov
		goto h
	}
	ow = 0
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[131])))
	Ge = m.G61
	Gf = m.Env.PyDict_SetItem(m, t, Gd, Ge)
	a = m.M
	if Gf < ow {
		an = t
		ao = ar
		ap = K
		aq = ow
		goto h
	}
	hq = 0
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[132])))
	Gi = m.G61
	Gj = m.Env.PyDict_SetItem(m, t, Gh, Gi)
	a = m.M
	if Gj < hq {
		an = t
		ao = ar
		ap = K
		aq = hq
		goto h
	}
	E = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if E == 0 {
		an = t
		ao = ar
		ap = K
		aq = hq
		goto h
	}
	ox = 0
	oy = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[133])))
	Gl = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[74])))
	Gm = m.Env.PyDict_SetItem(m, E, Gk, Gl)
	a = m.M
	if Gm < ox {
		o = t
		p = ar
		q = E
		r = K
		s = ox
		goto d
	}
	oz = 0
	oA = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[134])))
	Go = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[135])))
	Gp = m.Env.PyDict_SetItem(m, E, Gn, Go)
	a = m.M
	if Gp < oz {
		o = t
		p = ar
		q = E
		r = K
		s = oz
		goto d
	}
	oB = 0
	oC = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[128])))
	Gr = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[136])))
	Gs = m.Env.PyDict_SetItem(m, E, Gq, Gr)
	a = m.M
	if Gs < oB {
		o = t
		p = ar
		q = E
		r = K
		s = oB
		goto d
	}
	oD = 0
	oE = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[129])))
	Gu = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[137])))
	Gv = m.Env.PyDict_SetItem(m, E, Gt, Gu)
	a = m.M
	if Gv < oD {
		o = t
		p = ar
		q = E
		r = K
		s = oD
		goto d
	}
	oF = 0
	oG = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[130])))
	Gx = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[138])))
	Gy = m.Env.PyDict_SetItem(m, E, Gw, Gx)
	a = m.M
	if Gy < oF {
		o = t
		p = ar
		q = E
		r = K
		s = oF
		goto d
	}
	oH = 0
	oI = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[131])))
	GA = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[139])))
	GB = m.Env.PyDict_SetItem(m, E, Gz, GA)
	a = m.M
	if GB < oH {
		o = t
		p = ar
		q = E
		r = K
		s = oH
		goto d
	}
	oJ = 0
	oK = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[140])))
	GD = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[122])))
	GE = m.Env.PyDict_SetItem(m, E, GC, GD)
	a = m.M
	if GE < oJ {
		o = t
		p = ar
		q = E
		r = K
		s = oJ
		goto d
	}
	oL = 0
	oM = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[132])))
	GG = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[141])))
	GH = m.Env.PyDict_SetItem(m, E, GF, GG)
	a = m.M
	if GH < oL {
		o = t
		p = ar
		q = E
		r = K
		s = oL
		goto d
	}
	oN = 0
	oO = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[123])))
	GJ = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[89])))
	GK = m.Env.PyDict_SetItem(m, E, GI, GJ)
	a = m.M
	if GK < oN {
		o = t
		p = ar
		q = E
		r = K
		s = oN
		goto d
	}
	hr = 0
	eT = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[142])))
	GM = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[126])))
	GN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[30])))
	GO = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[143])))
	bZ = Fn3438(m, eT+713968, 8, GL, hr, GM, GN, GO)
	a = m.M
	if bZ == hr {
		o = t
		p = ar
		q = E
		r = K
		s = hr
		goto d
	}
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+68)) = t
	oP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oP {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = oP + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = E
	oQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oQ {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = oQ + 1
e1:
	oR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oR {
		goto bX
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = oS
	if oS != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bX:
	oT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oT {
		goto bY
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oU
	if oU != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	ed = Fn3439(m, K, b+52, -2147483647)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oV {
		goto bZ
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = oW
	if oW != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bZ:
	oX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < oX {
		goto b0
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = oY
	if oY != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b0:
	if ed == 0 {
		goto bJ
	}
	oZ = 0
	o0 = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[30])))
	GR = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[142])))
	GS = m.Env.PyDict_SetItem(m, GQ, GR, ed)
	a = m.M
	if !(oZ <= GS) {
		aS = 72
		aT = oZ
		aU = ed
		aV = 0
		goto m
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < o1 {
		goto b1
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = o2
	if o2 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
b1:
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[66])))
	b0 = Fn3434(m, GU)
	a = m.M
	if b0 == 0 {
		goto bK
	}
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		o3 = 0
		g = o3
		h = b
		i = f
		j = 87
		k = b0
		l = o3
		goto b
	}
	o4 = 0
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[128])))
	GX = m.G61
	GY = m.Env.PyDict_SetItem(m, aM, GW, GX)
	a = m.M
	if GY < o4 {
		er = o4
		goto B
	}
	o5 = 0
	GZ = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[129])))
	Ha = m.G61
	Hb = m.Env.PyDict_SetItem(m, aM, G4, Ha)
	a = m.M
	if Hb < o5 {
		er = o5
		goto B
	}
	o6 = 0
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[131])))
	He = m.G61
	Hf = m.Env.PyDict_SetItem(m, aM, Hd, He)
	a = m.M
	if Hf < o6 {
		er = o6
		goto B
	}
	o7 = 0
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[140])))
	Hi = m.G61
	Hj = m.Env.PyDict_SetItem(m, aM, Hh, Hi)
	a = m.M
	if Hj < o7 {
		er = o7
		goto B
	}
	hs = 0
	Hk = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[132])))
	Hm = m.G61
	Hn = m.Env.PyDict_SetItem(m, aM, Hl, Hm)
	a = m.M
	if Hn < hs {
		er = hs
		goto B
	}
	ai = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if ai == 0 {
		er = hs
		goto B
	}
	o8 = 0
	o9 = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[133])))
	Hp = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[74])))
	Hq = m.Env.PyDict_SetItem(m, ai, Ho, Hp)
	a = m.M
	if Hq < o8 {
		bz = o8
		goto q
	}
	pa = 0
	pb = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[134])))
	Hs = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[135])))
	Ht = m.Env.PyDict_SetItem(m, ai, Hr, Hs)
	a = m.M
	if Ht < pa {
		bz = pa
		goto q
	}
	pc = 0
	pd = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[128])))
	Hv = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[136])))
	Hw = m.Env.PyDict_SetItem(m, ai, Hu, Hv)
	a = m.M
	if Hw < pc {
		bz = pc
		goto q
	}
	pe = 0
	pf = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[129])))
	Hy = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[137])))
	Hz = m.Env.PyDict_SetItem(m, ai, Hx, Hy)
	a = m.M
	if Hz < pe {
		bz = pe
		goto q
	}
	pg = 0
	ph = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[130])))
	HB = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[144])))
	HC = m.Env.PyDict_SetItem(m, ai, HA, HB)
	a = m.M
	if HC < pg {
		bz = pg
		goto q
	}
	pi = 0
	pj = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[131])))
	HE = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[139])))
	HF = m.Env.PyDict_SetItem(m, ai, HD, HE)
	a = m.M
	if HF < pi {
		bz = pi
		goto q
	}
	pk = 0
	pl = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[140])))
	HH = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[145])))
	HI = m.Env.PyDict_SetItem(m, ai, HG, HH)
	a = m.M
	if HI < pk {
		bz = pk
		goto q
	}
	pm = 0
	pn = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[132])))
	HK = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[141])))
	HL = m.Env.PyDict_SetItem(m, ai, HJ, HK)
	a = m.M
	if HL < pm {
		bz = pm
		goto q
	}
	po = 0
	pp = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[123])))
	HN = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[89])))
	HO = m.Env.PyDict_SetItem(m, ai, HM, HN)
	a = m.M
	if HO < po {
		bz = po
		goto q
	}
	ht = 0
	eU = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[142])))
	HQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[126])))
	HR = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[30])))
	HS = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[146])))
	b1 = Fn3438(m, eU+713984, 8, HP, ht, HQ, HR, HS)
	a = m.M
	if b1 == ht {
		bz = ht
		goto q
	}
	HT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+68)) = aM
	pq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pq {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = pq + 1
e2:
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = ai
	pr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pr {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = pr + 1
e3:
	ps = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ps {
		goto b2
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pt
	if pt != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b2:
	pu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pu {
		goto b3
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pv
	if pv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	ee = Fn3439(m, b0, b+52, -2147483647)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pw {
		goto b4
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = px
	if px != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
b4:
	py = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < py {
		goto b5
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = pz
	if pz != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b5:
	if ee == 0 {
		goto bK
	}
	pA = 0
	pB = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[30])))
	HV = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[142])))
	HW = m.Env.PyDict_SetItem(m, HU, HV, ee)
	a = m.M
	if !(pA <= HW) {
		aS = 87
		aT = pA
		aU = ee
		aV = 0
		goto m
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pC {
		goto b6
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = pD
	if pD != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
b6:
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[66])))
	G = Fn3434(m, HY)
	a = m.M
	if G == 0 {
		goto bL
	}
	V = 102
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		Y = G
		Z = V
		goto g
	}
	pE = 0
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[128])))
	H1 = m.G61
	H2 = m.Env.PyDict_SetItem(m, n, H0, H1)
	a = m.M
	if H2 < pE {
		an = G
		ao = V
		ap = n
		aq = pE
		goto h
	}
	pF = 0
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[129])))
	H5 = m.G61
	H6 = m.Env.PyDict_SetItem(m, n, H4, H5)
	a = m.M
	if H6 < pF {
		an = G
		ao = V
		ap = n
		aq = pF
		goto h
	}
	pG = 0
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[130])))
	H9 = m.G61
	Ia = m.Env.PyDict_SetItem(m, n, H8, H9)
	a = m.M
	if Ia < pG {
		an = G
		ao = V
		ap = n
		aq = pG
		goto h
	}
	pH = 0
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[131])))
	Id = m.G61
	Ie = m.Env.PyDict_SetItem(m, n, Ic, Id)
	a = m.M
	if Ie < pH {
		an = G
		ao = V
		ap = n
		aq = pH
		goto h
	}
	pI = 0
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[140])))
	Ih = m.G61
	Ii = m.Env.PyDict_SetItem(m, n, Ig, Ih)
	a = m.M
	if Ii < pI {
		an = G
		ao = V
		ap = n
		aq = pI
		goto h
	}
	hu = 0
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[132])))
	Il = m.G61
	Im = m.Env.PyDict_SetItem(m, n, Ik, Il)
	a = m.M
	if Im < hu {
		an = G
		ao = V
		ap = n
		aq = hu
		goto h
	}
	u = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if u == 0 {
		an = G
		ao = V
		ap = n
		aq = hu
		goto h
	}
	pJ = 0
	pK = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[133])))
	Io = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[74])))
	Ip = m.Env.PyDict_SetItem(m, u, In, Io)
	a = m.M
	if Ip < pJ {
		o = G
		p = V
		q = u
		r = n
		s = pJ
		goto d
	}
	pL = 0
	pM = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[134])))
	Ir = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[135])))
	Is = m.Env.PyDict_SetItem(m, u, Iq, Ir)
	a = m.M
	if Is < pL {
		o = G
		p = V
		q = u
		r = n
		s = pL
		goto d
	}
	pN = 0
	pO = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[128])))
	Iu = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[136])))
	Iv = m.Env.PyDict_SetItem(m, u, It, Iu)
	a = m.M
	if Iv < pN {
		o = G
		p = V
		q = u
		r = n
		s = pN
		goto d
	}
	pP = 0
	pQ = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[129])))
	Ix = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[137])))
	Iy = m.Env.PyDict_SetItem(m, u, Iw, Ix)
	a = m.M
	if Iy < pP {
		o = G
		p = V
		q = u
		r = n
		s = pP
		goto d
	}
	pR = 0
	pS = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[147])))
	IA = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[148])))
	IB = m.Env.PyDict_SetItem(m, u, Iz, IA)
	a = m.M
	if IB < pR {
		o = G
		p = V
		q = u
		r = n
		s = pR
		goto d
	}
	pT = 0
	pU = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[130])))
	ID = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[138])))
	IE = m.Env.PyDict_SetItem(m, u, IC, ID)
	a = m.M
	if IE < pT {
		o = G
		p = V
		q = u
		r = n
		s = pT
		goto d
	}
	pV = 0
	pW = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[131])))
	IG = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[139])))
	IH = m.Env.PyDict_SetItem(m, u, IF, IG)
	a = m.M
	if IH < pV {
		o = G
		p = V
		q = u
		r = n
		s = pV
		goto d
	}
	pX = 0
	pY = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[140])))
	IJ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[145])))
	IK = m.Env.PyDict_SetItem(m, u, II, IJ)
	a = m.M
	if IK < pX {
		o = G
		p = V
		q = u
		r = n
		s = pX
		goto d
	}
	pZ = 0
	p0 = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[132])))
	IM = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[141])))
	IN = m.Env.PyDict_SetItem(m, u, IL, IM)
	a = m.M
	if IN < pZ {
		o = G
		p = V
		q = u
		r = n
		s = pZ
		goto d
	}
	p1 = 0
	p2 = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[123])))
	IP = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[89])))
	IQ = m.Env.PyDict_SetItem(m, u, IO, IP)
	a = m.M
	if IQ < p1 {
		o = G
		p = V
		q = u
		r = n
		s = p1
		goto d
	}
	hv = 0
	eV = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[142])))
	IS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[126])))
	IT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[30])))
	IU = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[149])))
	b2 = Fn3438(m, eV+714000, 8, IR, hv, IS, IT, IU)
	a = m.M
	if b2 == hv {
		o = G
		p = V
		q = u
		r = n
		s = hv
		goto d
	}
	IV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+68)) = n
	p3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p3 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p3 + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = u
	p4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < p4 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = p4 + 1
e5:
	p5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p5 {
		goto b7
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p6
	if p6 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b7:
	p7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < p7 {
		goto b8
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = p8
	if p8 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	ef = Fn3439(m, G, b+52, -2147483647)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < p9 {
		goto b9
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qa
	if qa != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
b9:
	qb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qb {
		goto ca
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qc
	if qc != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ca:
	if ef == 0 {
		goto bL
	}
	qd = 0
	qe = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[30])))
	IX = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[142])))
	IY = m.Env.PyDict_SetItem(m, IW, IX, ef)
	a = m.M
	if !(qd <= IY) {
		aS = 102
		aT = qd
		aU = ef
		aV = 0
		goto m
	}
	qf = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < qf {
		goto cb
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = qg
	if qg != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
cb:
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[66])))
	aN = Fn3434(m, I0)
	a = m.M
	if aN == 0 {
		goto bM
	}
	b3 = 118
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		cy = b3
		cz = 0
		cA = aN
		goto t
	}
	qh = 0
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[128])))
	I3 = m.G61
	I4 = m.Env.PyDict_SetItem(m, N, I2, I3)
	a = m.M
	if I4 < qh {
		cu = qh
		cv = b3
		cw = N
		cx = aN
		goto u
	}
	qi = 0
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[129])))
	I7 = m.G61
	I8 = m.Env.PyDict_SetItem(m, N, I6, I7)
	a = m.M
	if I8 < qi {
		cu = qi
		cv = b3
		cw = N
		cx = aN
		goto u
	}
	qj = 0
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[130])))
	Jb = m.G61
	Jc = m.Env.PyDict_SetItem(m, N, Ja, Jb)
	a = m.M
	if Jc < qj {
		cu = qj
		cv = b3
		cw = N
		cx = aN
		goto u
	}
	qk = 0
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[131])))
	Jf = m.G61
	Jg = m.Env.PyDict_SetItem(m, N, Je, Jf)
	a = m.M
	if Jg < qk {
		cu = qk
		cv = b3
		cw = N
		cx = aN
		goto u
	}
	ql = 0
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[140])))
	Jj = m.G61
	Jk = m.Env.PyDict_SetItem(m, N, Ji, Jj)
	a = m.M
	if Jk < ql {
		cu = ql
		cv = b3
		cw = N
		cx = aN
		goto u
	}
	hw = 0
	Jl = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[132])))
	Jn = m.G61
	Jo = m.Env.PyDict_SetItem(m, N, Jm, Jn)
	a = m.M
	if Jo < hw {
		cu = hw
		cv = b3
		cw = N
		cx = aN
		goto u
	}
	aa = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aa == 0 {
		cu = hw
		cv = b3
		cw = N
		cx = aN
		goto u
	}
	qm = 0
	qn = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[133])))
	Jq = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[74])))
	Jr = m.Env.PyDict_SetItem(m, aa, Jp, Jq)
	a = m.M
	if Jr < qm {
		bn = qm
		goto o
	}
	qo = 0
	qp = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[134])))
	Jt = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[135])))
	Ju = m.Env.PyDict_SetItem(m, aa, Js, Jt)
	a = m.M
	if Ju < qo {
		bn = qo
		goto o
	}
	qq = 0
	qr = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[128])))
	Jw = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[136])))
	Jx = m.Env.PyDict_SetItem(m, aa, Jv, Jw)
	a = m.M
	if Jx < qq {
		bn = qq
		goto o
	}
	qs = 0
	qt = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[129])))
	Jz = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[137])))
	JA = m.Env.PyDict_SetItem(m, aa, Jy, Jz)
	a = m.M
	if JA < qs {
		bn = qs
		goto o
	}
	qu = 0
	qv = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[147])))
	JC = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[150])))
	JD = m.Env.PyDict_SetItem(m, aa, JB, JC)
	a = m.M
	if JD < qu {
		bn = qu
		goto o
	}
	qw = 0
	qx = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[130])))
	JF = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[138])))
	JG = m.Env.PyDict_SetItem(m, aa, JE, JF)
	a = m.M
	if JG < qw {
		bn = qw
		goto o
	}
	qy = 0
	qz = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[131])))
	JI = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[139])))
	JJ = m.Env.PyDict_SetItem(m, aa, JH, JI)
	a = m.M
	if JJ < qy {
		bn = qy
		goto o
	}
	qA = 0
	qB = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[140])))
	JL = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[145])))
	JM = m.Env.PyDict_SetItem(m, aa, JK, JL)
	a = m.M
	if JM < qA {
		bn = qA
		goto o
	}
	qC = 0
	qD = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[132])))
	JO = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[141])))
	JP = m.Env.PyDict_SetItem(m, aa, JN, JO)
	a = m.M
	if JP < qC {
		bn = qC
		goto o
	}
	qE = 0
	qF = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[123])))
	JR = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[151])))
	JS = m.Env.PyDict_SetItem(m, aa, JQ, JR)
	a = m.M
	if JS < qE {
		bn = qE
		goto o
	}
	hx = 0
	eW = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[142])))
	JU = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[126])))
	JV = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[30])))
	JW = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[152])))
	b4 = Fn3438(m, eW+714016, 8, JT, hx, JU, JV, JW)
	a = m.M
	if b4 == hx {
		bn = hx
		goto o
	}
	JX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+68)) = N
	qG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < qG {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = qG + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = aa
	qH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < qH {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = qH + 1
e7:
	qI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < qI {
		goto cc
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = qJ
	if qJ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cc:
	qK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < qK {
		goto cd
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = qL
	if qL != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	eg = Fn3439(m, aN, b+52, -2147483647)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < qM {
		goto ce
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = qN
	if qN != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ce:
	qO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qO {
		goto cf
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qP
	if qP != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cf:
	if eg == 0 {
		goto bM
	}
	qQ = 0
	qR = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[30])))
	JZ = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[142])))
	J0 = m.Env.PyDict_SetItem(m, JY, JZ, eg)
	a = m.M
	if !(qQ <= J0) {
		aS = 118
		aT = qQ
		aU = eg
		aV = 0
		goto m
	}
	qS = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < qS {
		goto cg
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = qT
	if qT != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
cg:
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[66])))
	aj = Fn3434(m, J2)
	a = m.M
	if aj == 0 {
		goto bN
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		x = 0
		y = 134
		z = aj
		goto f
	}
	qU = 0
	bh = 134
	J3 = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[128])))
	J5 = m.G61
	J6 = m.Env.PyDict_SetItem(m, O, J4, J5)
	a = m.M
	if J6 < qU {
		an = O
		ao = bh
		ap = aj
		aq = qU
		goto h
	}
	qV = 0
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[129])))
	J9 = m.G61
	Ka = m.Env.PyDict_SetItem(m, O, J8, J9)
	a = m.M
	if Ka < qV {
		an = O
		ao = bh
		ap = aj
		aq = qV
		goto h
	}
	hy = 0
	Kb = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[132])))
	Kd = m.G61
	Ke = m.Env.PyDict_SetItem(m, O, Kc, Kd)
	a = m.M
	if Ke < hy {
		an = O
		ao = bh
		ap = aj
		aq = hy
		goto h
	}
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		an = O
		ao = bh
		ap = aj
		aq = hy
		goto h
	}
	qW = 0
	qX = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[133])))
	Kg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[74])))
	Kh = m.Env.PyDict_SetItem(m, Q, Kf, Kg)
	a = m.M
	if Kh < qW {
		o = O
		p = bh
		q = Q
		r = aj
		s = qW
		goto d
	}
	qY = 0
	qZ = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[134])))
	Kj = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[135])))
	Kk = m.Env.PyDict_SetItem(m, Q, Ki, Kj)
	a = m.M
	if Kk < qY {
		o = O
		p = bh
		q = Q
		r = aj
		s = qY
		goto d
	}
	q0 = 0
	q1 = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[128])))
	Km = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[136])))
	Kn = m.Env.PyDict_SetItem(m, Q, Kl, Km)
	a = m.M
	if Kn < q0 {
		o = O
		p = bh
		q = Q
		r = aj
		s = q0
		goto d
	}
	q2 = 0
	q3 = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[129])))
	Kp = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[137])))
	Kq = m.Env.PyDict_SetItem(m, Q, Ko, Kp)
	a = m.M
	if Kq < q2 {
		o = O
		p = bh
		q = Q
		r = aj
		s = q2
		goto d
	}
	q4 = 0
	q5 = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[132])))
	Ks = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[141])))
	Kt = m.Env.PyDict_SetItem(m, Q, Kr, Ks)
	a = m.M
	if Kt < q4 {
		o = O
		p = bh
		q = Q
		r = aj
		s = q4
		goto d
	}
	q6 = 0
	q7 = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[123])))
	Kv = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[151])))
	Kw = m.Env.PyDict_SetItem(m, Q, Ku, Kv)
	a = m.M
	if Kw < q6 {
		o = O
		p = bh
		q = Q
		r = aj
		s = q6
		goto d
	}
	hz = 0
	eX = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[142])))
	Ky = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[126])))
	Kz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[30])))
	KA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[153])))
	b5 = Fn3438(m, eX+714032, 8, Kx, hz, Ky, Kz, KA)
	a = m.M
	if b5 == hz {
		o = O
		p = bh
		q = Q
		r = aj
		s = hz
		goto d
	}
	KB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+68)) = O
	q8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < q8 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = q8 + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = Q
	q9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < q9 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = q9 + 1
e9:
	ra = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ra {
		goto ch
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = rb
	if rb != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ch:
	rc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < rc {
		goto ci
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = rd
	if rd != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	eh = Fn3439(m, aj, b+52, -2147483647)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < re {
		goto cj
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rf
	if rf != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cj:
	rg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < rg {
		goto ck
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = rh
	if rh != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ck:
	if eh == 0 {
		goto bN
	}
	ri = 0
	rj = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[30])))
	KD = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[142])))
	KE = m.Env.PyDict_SetItem(m, KC, KD, eh)
	a = m.M
	if !(ri <= KE) {
		aS = 134
		aT = ri
		aU = eh
		aV = 0
		goto m
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rk {
		goto cl
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = rl
	if rl != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cl:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = b
		d = 1
		e = 145
		goto a
	}
	rm = 0
	a9 = 145
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[128])))
	KH = m.G5
	KI = m.Env.PyDict_SetItem(m, F, KG, KH)
	a = m.M
	if KI < rm {
		ct = rm
		goto v
	}
	rn = 0
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[129])))
	KL = m.G5
	KM = m.Env.PyDict_SetItem(m, F, KK, KL)
	a = m.M
	if KM < rn {
		ct = rn
		goto v
	}
	ro = 0
	KN = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[147])))
	KP = m.G30
	KQ = m.Env.PyDict_SetItem(m, F, KO, KP)
	a = m.M
	if KQ < ro {
		ct = ro
		goto v
	}
	rp = 0
	KR = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[130])))
	KT = m.G5
	KU = m.Env.PyDict_SetItem(m, F, KS, KT)
	a = m.M
	if KU < rp {
		ct = rp
		goto v
	}
	rq = 0
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[131])))
	KX = m.G31
	KY = m.Env.PyDict_SetItem(m, F, KW, KX)
	a = m.M
	if KY < rq {
		ct = rq
		goto v
	}
	rr = 0
	KZ = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[140])))
	K1 = m.G5
	K2 = m.Env.PyDict_SetItem(m, F, K0, K1)
	a = m.M
	if K2 < rr {
		ct = rr
		goto v
	}
	hA = 0
	rs = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[132])))
	K4 = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[36])))
	K5 = m.Env.PyDict_SetItem(m, F, K3, K4)
	a = m.M
	if K5 < hA {
		ct = hA
		goto v
	}
	v = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if v == 0 {
		ct = hA
		goto v
	}
	rt = 0
	ru = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[133])))
	K7 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[74])))
	K8 = m.Env.PyDict_SetItem(m, v, K6, K7)
	a = m.M
	if K8 < rt {
		co = a9
		cp = F
		cq = v
		cr = rt
		goto w
	}
	rv = 0
	rw = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[134])))
	La = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[135])))
	Lb = m.Env.PyDict_SetItem(m, v, K9, La)
	a = m.M
	if Lb < rv {
		co = a9
		cp = F
		cq = v
		cr = rv
		goto w
	}
	rx = 0
	ry = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[128])))
	Ld = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[136])))
	Le = m.Env.PyDict_SetItem(m, v, Lc, Ld)
	a = m.M
	if Le < rx {
		co = a9
		cp = F
		cq = v
		cr = rx
		goto w
	}
	rz = 0
	rA = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[129])))
	Lg = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[137])))
	Lh = m.Env.PyDict_SetItem(m, v, Lf, Lg)
	a = m.M
	if Lh < rz {
		co = a9
		cp = F
		cq = v
		cr = rz
		goto w
	}
	rB = 0
	rC = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[147])))
	Lj = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[139])))
	Lk = m.Env.PyDict_SetItem(m, v, Li, Lj)
	a = m.M
	if Lk < rB {
		co = a9
		cp = F
		cq = v
		cr = rB
		goto w
	}
	rD = 0
	rE = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[130])))
	Lm = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[138])))
	Ln = m.Env.PyDict_SetItem(m, v, Ll, Lm)
	a = m.M
	if Ln < rD {
		av = a9
		aw = rD
		ax = F
		ay = v
		goto i
	}
	rF = 0
	rG = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[131])))
	Lp = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[139])))
	Lq = m.Env.PyDict_SetItem(m, v, Lo, Lp)
	a = m.M
	if Lq < rF {
		av = a9
		aw = rF
		ax = F
		ay = v
		goto i
	}
	rH = 0
	rI = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[140])))
	Ls = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[145])))
	Lt = m.Env.PyDict_SetItem(m, v, Lr, Ls)
	a = m.M
	if Lt < rH {
		av = a9
		aw = rH
		ax = F
		ay = v
		goto i
	}
	rJ = 0
	rK = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[132])))
	Lv = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[141])))
	Lw = m.Env.PyDict_SetItem(m, v, Lu, Lv)
	a = m.M
	if Lw < rJ {
		av = a9
		aw = rJ
		ax = F
		ay = v
		goto i
	}
	rL = 0
	rM = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[123])))
	Ly = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[154])))
	Lz = m.Env.PyDict_SetItem(m, v, Lx, Ly)
	a = m.M
	if Lz < rL {
		av = a9
		aw = rL
		ax = F
		ay = v
		goto i
	}
	rN = 0
	eY = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[142])))
	LB = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[126])))
	LC = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[30])))
	LD = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[155])))
	bE = Fn3438(m, eY+714048, 8, LA, rN, LB, LC, LD)
	a = m.M
	if bE != 0 {
		goto fa
	}
	gp = 0
	a2 = a9
	a3 = gp
	a4 = gp
	a5 = gp
	aL = F
	a6 = v
	a7 = gp
	a8 = rN
	goto n
W:
	y4 = 0
	ab = ib
	ac = b
	ad = f
	ae = tL
	af = y4
	ag = y4
	ah = bi
	goto k
I:
	ab = gB
	ac = b
	ad = f
	ae = tL
	af = bj
	ag = 0
	ah = bi
	goto k
y:
	id = dj
	ie = 0
	ig = dk
	ih = dl
	goto T
cm:
	y3 = 0
	a2 = yX
	a3 = yY
	a4 = y3
	a5 = yZ
	aL = y0
	a6 = y3
	a7 = y1
	a8 = y2
	goto n
cn:
	yW = 0
	yX = yS
	yY = yT
	yZ = yW
	y0 = yU
	y1 = yW
	y2 = yV
	goto cm
F:
	yR = 0
	ab = fG
	ac = b
	ad = f
	ae = um
	af = yR
	ag = yR
	ah = aZ
	goto k
x:
	ab = cs
	ac = b
	ad = f
	ae = um
	af = aD
	ag = 0
	ah = aZ
	goto k
X:
	ia = 0
	cF = h9
	cG = b
	cH = f
	cI = 705
	cJ = ia
	cK = ia
	cL = bK
	cM = c8
	cN = ia
	goto C
Y:
	h8 = 0
	cF = h7
	cG = b
	cH = f
	cI = 728
	cJ = h8
	cK = h8
	cL = bL
	cM = h8
	cN = da
	goto C
co:
	cB = vF
	cC = yQ
	cD = 0
	cE = bx
	goto s
cp:
	h6 = 0
	ez = yN
	eA = b
	eB = f
	eC = yO
	eD = h6
	eE = h6
	eF = h6
	eG = yP
	goto N
cq:
	cB = vW
	cC = yM
	cD = 0
	cE = by
	goto s
J:
	yL = 0
	a2 = fv
	a3 = gz
	a4 = yL
	a5 = yL
	aL = L
	a6 = w
	a7 = W
	a8 = gA
	goto n
w:
	yK = 0
	aF = co
	aG = yK
	aH = yK
	aI = cp
	aJ = cq
	aK = cr
	goto l
fa:
	LE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+68)) = F
	rO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rO {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = rO + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = v
	rP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < rP {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = rP + 1
fc:
	rQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rQ {
		goto cr
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = rR
	if rR != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cr:
	rS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < rS {
		goto cs
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = rT
	if rT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cs:
	rU = 0
	rV = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[30])))
	LG = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[142])))
	LH = m.Env.PyDict_SetItem(m, LF, LG, bE)
	a = m.M
	if !(rU <= LH) {
		g = 0
		h = b
		i = f
		j = 145
		k = bE
		l = rU
		goto b
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rW {
		goto ct
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rX
	if rX != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ct:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		c = b
		d = 1
		e = 290
		goto a
	}
	rY = 0
	gq = 290
	rZ = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[156])))
	LJ = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[157])))
	LK = m.Env.PyDict_SetItem(m, as, LI, LJ)
	a = m.M
	if !(rY <= LK) {
		g = rY
		h = b
		i = f
		j = gq
		k = as
		l = 0
		goto b
	}
	r0 = 0
	r1 = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[158])))
	LM = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[159])))
	LN = m.Env.PyDict_SetItem(m, as, LL, LM)
	a = m.M
	if !(r0 <= LN) {
		g = r0
		h = b
		i = f
		j = gq
		k = as
		l = 0
		goto b
	}
	r2 = 0
	r3 = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[123])))
	LP = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[160])))
	LQ = m.Env.PyDict_SetItem(m, as, LO, LP)
	a = m.M
	if !(r2 <= LQ) {
		g = r2
		h = b
		i = f
		j = gq
		k = as
		l = 0
		goto b
	}
	r4 = 0
	eZ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[161])))
	LS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[126])))
	LT = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[30])))
	LU = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[162])))
	aO = Fn3438(m, eZ+714064, 8, LR, r4, LS, LT, LU)
	a = m.M
	if aO == 0 {
		g = r4
		h = b
		i = f
		j = gq
		k = as
		l = 0
		goto b
	}
	LV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hB = 0
	LW = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[163])))
	r5 = m.Env.PyObject_CallObject(m, LX, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+56)) = r5
	r6 = 290
	if r5 == 0 {
		ab = hB
		ac = b
		ad = f
		ae = r6
		af = as
		ag = 0
		ah = aO
		goto k
	}
	LY = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[46])))
	b6 = Fn3434(m, LZ)
	a = m.M
	if b6 == 0 {
		ab = hB
		ac = b
		ad = f
		ae = 294
		af = as
		ag = 0
		ah = aO
		goto k
	}
	L0 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[164])))
	L3 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	r8 = *(*int32)(unsafe.Add(a, uint32(L3)+72))
	if r8 == 0 {
		goto fd
	}
	L5 = m.T0[r8].(func(*base.Module, int32, int32) int32)(m, b6, r7)
	a = m.M
	hC = L5
fe:
	if hC != 0 {
		goto ff
	}
	r9 = 0
	aF = 294
	aG = as
	aH = r9
	aI = b6
	aJ = aO
	aK = r9
	goto l
fd:
	L7 = m.Env.PyObject_GetAttr(m, b6, r7)
	a = m.M
	hC = L7
	goto fe
ff:
	sa = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sa {
		goto cu
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sb
	if sb != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = as
	Ma = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	*(*int32)(unsafe.Add(a, uint32(Ma)+8)) = hC
	Mb = m.G2
	*(*int32)(unsafe.Add(a, uint32(aO)+72)) = Mb + 2057
	e0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e0 + 1
	if e0 == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e0
	if e0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	sc = 0
	sd = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[30])))
	Md = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[161])))
	Me = m.Env.PyDict_SetItem(m, Mc, Md, aO)
	a = m.M
	if Me < sc {
		x = sc
		y = r6
		z = aO
		goto f
	}
	se = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < se {
		goto cv
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sf
	if sf != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cv:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		c = b
		d = 1
		e = 311
		goto a
	}
	sg = 0
	b7 = 311
	sh = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[128])))
	Mg = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[136])))
	Mh = m.Env.PyDict_SetItem(m, I, Mf, Mg)
	a = m.M
	if Mh < sg {
		x = sg
		y = b7
		z = I
		goto f
	}
	si = 0
	sj = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[129])))
	Mj = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[135])))
	Mk = m.Env.PyDict_SetItem(m, I, Mi, Mj)
	a = m.M
	if Mk < si {
		x = si
		y = b7
		z = I
		goto f
	}
	sk = 0
	sl = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[165])))
	Mm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[119])))
	Mn = m.Env.PyDict_SetItem(m, I, Ml, Mm)
	a = m.M
	if Mn < sk {
		x = sk
		y = b7
		z = I
		goto f
	}
	sm = 0
	sn = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[166])))
	Mp = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[135])))
	Mq = m.Env.PyDict_SetItem(m, I, Mo, Mp)
	a = m.M
	if Mq < sm {
		x = sm
		y = b7
		z = I
		goto f
	}
	so = 0
	sp = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[167])))
	Ms = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[139])))
	Mt = m.Env.PyDict_SetItem(m, I, Mr, Ms)
	a = m.M
	if Mt < so {
		x = so
		y = b7
		z = I
		goto f
	}
	sq = 0
	sr = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[123])))
	Mv = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[168])))
	Mw = m.Env.PyDict_SetItem(m, I, Mu, Mv)
	a = m.M
	if Mw < sq {
		x = sq
		y = b7
		z = I
		goto f
	}
	hD = 0
	e1 = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[169])))
	My = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[126])))
	Mz = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[30])))
	MA = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[170])))
	aC = Fn3438(m, e1+714080, 8, Mx, hD, My, Mz, MA)
	a = m.M
	if aC == hD {
		x = hD
		y = b7
		z = I
		goto f
	}
	MB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	hE = 0
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[163])))
	ss = m.Env.PyObject_CallObject(m, MD, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+56)) = ss
	if ss == 0 {
		ab = hE
		ac = b
		ad = f
		ae = b7
		af = aC
		ag = 0
		ah = I
		goto k
	}
	ME = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[46])))
	b8 = Fn3434(m, MF)
	a = m.M
	if b8 == 0 {
		ab = hE
		ac = b
		ad = f
		ae = 315
		af = aC
		ag = 0
		ah = I
		goto k
	}
	MG = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[60])))
	MH = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	su = *(*int32)(unsafe.Add(a, uint32(MH)+72))
	if su == 0 {
		goto fg
	}
	MI = m.T0[su].(func(*base.Module, int32, int32) int32)(m, b8, st)
	a = m.M
	bF = MI
fh:
	if bF != 0 {
		goto fi
	}
	cB = 315
	cC = aC
	cD = I
	cE = b8
	goto s
fg:
	MJ = m.Env.PyObject_GetAttr(m, b8, st)
	a = m.M
	bF = MJ
	goto fh
fi:
	sv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < sv {
		goto cw
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = sw
	if sw != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cw:
	MK = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[116])))
	ML = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(ML)+72))
	if sy == 0 {
		goto fj
	}
	MM = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, bF, sx)
	a = m.M
	hF = MM
fk:
	if hF != 0 {
		goto fl
	}
	sz = 0
	aF = 315
	aG = aC
	aH = sz
	aI = bF
	aJ = I
	aK = sz
	goto l
fj:
	MN = m.Env.PyObject_GetAttr(m, bF, sx)
	a = m.M
	hF = MN
	goto fk
fl:
	sA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < sA {
		goto cx
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = sB
	if sB != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = I
	MO = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	*(*int32)(unsafe.Add(a, uint32(MO)+8)) = hF
	MP = m.G2
	*(*int32)(unsafe.Add(a, uint32(aC)+72)) = MP + 2058
	e2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = e2 + 1
	if e2 == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = e2
	if e2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	sC = 0
	sD = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[30])))
	MR = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[169])))
	MS = m.Env.PyDict_SetItem(m, MQ, MR, aC)
	a = m.M
	if !(sC <= MS) {
		g = 0
		h = b
		i = f
		j = 311
		k = aC
		l = sC
		goto b
	}
	sE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < sE {
		goto cy
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = sF
	if sF != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cy:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		c = b
		d = 1
		e = 448
		goto a
	}
	sG = 0
	ei = 448
	sH = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[156])))
	MU = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[157])))
	MV = m.Env.PyDict_SetItem(m, R, MT, MU)
	a = m.M
	if !(sG <= MV) {
		g = sG
		h = b
		i = f
		j = ei
		k = R
		l = 0
		goto b
	}
	sI = 0
	sJ = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[171])))
	MX = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[137])))
	MY = m.Env.PyDict_SetItem(m, R, MW, MX)
	a = m.M
	if !(sI <= MY) {
		g = sI
		h = b
		i = f
		j = ei
		k = R
		l = 0
		goto b
	}
	sK = 0
	sL = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[166])))
	M0 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[135])))
	M1 = m.Env.PyDict_SetItem(m, R, MZ, M0)
	a = m.M
	if !(sK <= M1) {
		g = sK
		h = b
		i = f
		j = ei
		k = R
		l = 0
		goto b
	}
	sM = 0
	sN = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[158])))
	M3 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[159])))
	M4 = m.Env.PyDict_SetItem(m, R, M2, M3)
	a = m.M
	if !(sM <= M4) {
		g = sM
		h = b
		i = f
		j = ei
		k = R
		l = 0
		goto b
	}
	sO = 0
	sP = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[123])))
	M6 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[76])))
	M7 = m.Env.PyDict_SetItem(m, R, M5, M6)
	a = m.M
	if !(sO <= M7) {
		g = sO
		h = b
		i = f
		j = ei
		k = R
		l = 0
		goto b
	}
	sQ = 0
	e3 = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[172])))
	M9 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[126])))
	Na = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[30])))
	Nb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[173])))
	aP = Fn3438(m, e3+714096, 8, M8, sQ, M9, Na, Nb)
	a = m.M
	if aP == 0 {
		g = sQ
		h = b
		i = f
		j = ei
		k = R
		l = 0
		goto b
	}
	Nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	hG = 0
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[163])))
	sR = m.Env.PyObject_CallObject(m, Ne, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+56)) = sR
	sS = 448
	if sR == 0 {
		ab = hG
		ac = b
		ad = f
		ae = sS
		af = R
		ag = 0
		ah = aP
		goto k
	}
	Nf = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[61])))
	b9 = Fn3434(m, Ng)
	a = m.M
	if b9 == 0 {
		ab = hG
		ac = b
		ad = f
		ae = 455
		af = R
		ag = 0
		ah = aP
		goto k
	}
	Nh = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[164])))
	Ni = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(Ni)+72))
	if sU == 0 {
		goto fm
	}
	Nj = m.T0[sU].(func(*base.Module, int32, int32) int32)(m, b9, sT)
	a = m.M
	hH = Nj
fn:
	if hH != 0 {
		goto fo
	}
	cB = 455
	cC = R
	cD = aP
	cE = b9
	goto s
fm:
	Nk = m.Env.PyObject_GetAttr(m, b9, sT)
	a = m.M
	hH = Nk
	goto fn
fo:
	sV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < sV {
		goto cz
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = sW
	if sW != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = R
	Nl = *(*int32)(unsafe.Add(a, uint32(aP)+56))
	*(*int32)(unsafe.Add(a, uint32(Nl)+8)) = hH
	Nm = m.G2
	*(*int32)(unsafe.Add(a, uint32(aP)+72)) = Nm + 2059
	e4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e4 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = e4 + 1
	if e4 == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = e4
	if e4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	sX = 0
	sY = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[30])))
	No = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[172])))
	Np = m.Env.PyDict_SetItem(m, Nn, No, aP)
	a = m.M
	if Np < sX {
		x = sX
		y = sS
		z = aP
		goto f
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sZ {
		goto cA
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = s0
	if s0 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cA:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		c = b
		d = 1
		e = 484
		goto a
	}
	s1 = 0
	c7 = 484
	s2 = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[165])))
	Nr = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[119])))
	Ns = m.Env.PyDict_SetItem(m, S, Nq, Nr)
	a = m.M
	if Ns < s1 {
		x = s1
		y = c7
		z = S
		goto f
	}
	s3 = 0
	s4 = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[128])))
	Nu = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[136])))
	Nv = m.Env.PyDict_SetItem(m, S, Nt, Nu)
	a = m.M
	if Nv < s3 {
		x = s3
		y = c7
		z = S
		goto f
	}
	s5 = 0
	s6 = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[129])))
	Nx = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[135])))
	Ny = m.Env.PyDict_SetItem(m, S, Nw, Nx)
	a = m.M
	if Ny < s5 {
		x = s5
		y = c7
		z = S
		goto f
	}
	s7 = 0
	s8 = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[167])))
	NA = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[139])))
	NB = m.Env.PyDict_SetItem(m, S, Nz, NA)
	a = m.M
	if NB < s7 {
		x = s7
		y = c7
		z = S
		goto f
	}
	s9 = 0
	ta = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[123])))
	ND = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[77])))
	NE = m.Env.PyDict_SetItem(m, S, NC, ND)
	a = m.M
	if NE < s9 {
		x = s9
		y = c7
		z = S
		goto f
	}
	hI = 0
	e5 = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[174])))
	NG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[126])))
	NH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[30])))
	NI = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[175])))
	aQ = Fn3438(m, e5+714112, 8, NF, hI, NG, NH, NI)
	a = m.M
	if aQ == hI {
		x = hI
		y = c7
		z = S
		goto f
	}
	NJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	hJ = 0
	NK = m.G1
	NL = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[163])))
	tb = m.Env.PyObject_CallObject(m, NL, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+56)) = tb
	if tb == 0 {
		ab = hJ
		ac = b
		ad = f
		ae = c7
		af = aQ
		ag = 0
		ah = S
		goto k
	}
	NM = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[60])))
	ca = Fn3434(m, NN)
	a = m.M
	if ca == 0 {
		ab = hJ
		ac = b
		ad = f
		ae = 485
		af = aQ
		ag = 0
		ah = S
		goto k
	}
	NO = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[116])))
	NP = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	td = *(*int32)(unsafe.Add(a, uint32(NP)+72))
	if td == 0 {
		goto fp
	}
	NQ = m.T0[td].(func(*base.Module, int32, int32) int32)(m, ca, tc)
	a = m.M
	hK = NQ
fq:
	if hK != 0 {
		goto fr
	}
	te = 0
	aF = 485
	aG = aQ
	aH = te
	aI = ca
	aJ = S
	aK = te
	goto l
fp:
	NR = m.Env.PyObject_GetAttr(m, ca, tc)
	a = m.M
	hK = NR
	goto fq
fr:
	tf = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < tf {
		goto cB
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = tg
	if tg != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = S
	NS = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	*(*int32)(unsafe.Add(a, uint32(NS)+8)) = hK
	NT = m.G2
	*(*int32)(unsafe.Add(a, uint32(aQ)+72)) = NT + 2060
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e6 + 1
	if e6 == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e6
	if e6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	th = 0
	ti = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[30])))
	NV = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[174])))
	NW = m.Env.PyDict_SetItem(m, NU, NV, aQ)
	a = m.M
	if !(th <= NW) {
		g = 0
		h = b
		i = f
		j = 484
		k = aQ
		l = th
		goto b
	}
	tj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < tj {
		goto cC
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tk
	if tk != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cC:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		c = b
		d = 1
		e = 530
		goto a
	}
	tl = 0
	cb = 530
	tm = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[133])))
	NY = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[74])))
	NZ = m.Env.PyDict_SetItem(m, H, NX, NY)
	a = m.M
	if !(tl <= NZ) {
		g = tl
		h = b
		i = f
		j = cb
		k = H
		l = 0
		goto b
	}
	tn = 0
	to = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[134])))
	N1 = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[135])))
	N2 = m.Env.PyDict_SetItem(m, H, N0, N1)
	a = m.M
	if !(tn <= N2) {
		g = tn
		h = b
		i = f
		j = cb
		k = H
		l = 0
		goto b
	}
	tp = 0
	tq = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[165])))
	N4 = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[119])))
	N5 = m.Env.PyDict_SetItem(m, H, N3, N4)
	a = m.M
	if !(tp <= N5) {
		g = tp
		h = b
		i = f
		j = cb
		k = H
		l = 0
		goto b
	}
	tr = 0
	ts = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[128])))
	N7 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[136])))
	N8 = m.Env.PyDict_SetItem(m, H, N6, N7)
	a = m.M
	if !(tr <= N8) {
		g = tr
		h = b
		i = f
		j = cb
		k = H
		l = 0
		goto b
	}
	tt = 0
	tu = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[129])))
	Oa = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[135])))
	Ob = m.Env.PyDict_SetItem(m, H, N9, Oa)
	a = m.M
	if !(tt <= Ob) {
		g = tt
		h = b
		i = f
		j = cb
		k = H
		l = 0
		goto b
	}
	tv = 0
	tw = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[167])))
	Od = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[139])))
	Oe = m.Env.PyDict_SetItem(m, H, Oc, Od)
	a = m.M
	if !(tv <= Oe) {
		g = tv
		h = b
		i = f
		j = cb
		k = H
		l = 0
		goto b
	}
	tx = 0
	ty = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[123])))
	Og = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[73])))
	Oh = m.Env.PyDict_SetItem(m, H, Of, Og)
	a = m.M
	if !(tx <= Oh) {
		g = tx
		h = b
		i = f
		j = cb
		k = H
		l = 0
		goto b
	}
	tz = 0
	e7 = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[176])))
	Oj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[126])))
	Ok = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[30])))
	Ol = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[177])))
	aR = Fn3438(m, e7+714128, 8, Oi, tz, Oj, Ok, Ol)
	a = m.M
	if aR == 0 {
		g = tz
		h = b
		i = f
		j = cb
		k = H
		l = 0
		goto b
	}
	Om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	hL = 0
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[163])))
	tA = m.Env.PyObject_CallObject(m, Oo, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = tA
	tB = 530
	if tA == 0 {
		ab = hL
		ac = b
		ad = f
		ae = tB
		af = H
		ag = 0
		ah = aR
		goto k
	}
	Op = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[60])))
	cc = Fn3434(m, Oq)
	a = m.M
	if cc == 0 {
		ab = hL
		ac = b
		ad = f
		ae = 534
		af = H
		ag = 0
		ah = aR
		goto k
	}
	Or = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[116])))
	Os = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(Os)+72))
	if tD == 0 {
		goto fs
	}
	Ot = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, cc, tC)
	a = m.M
	hM = Ot
ft:
	if hM != 0 {
		goto fu
	}
	cB = 534
	cC = H
	cD = aR
	cE = cc
	goto s
fs:
	Ou = m.Env.PyObject_GetAttr(m, cc, tC)
	a = m.M
	hM = Ou
	goto ft
fu:
	tE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < tE {
		goto cD
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = tF
	if tF != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = H
	Ov = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	*(*int32)(unsafe.Add(a, uint32(Ov)+8)) = hM
	Ow = m.G2
	*(*int32)(unsafe.Add(a, uint32(aR)+72)) = Ow + 2061
	e8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e8 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e8 + 1
	if e8 == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e8
	if e8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	tG = 0
	tH = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[30])))
	Oy = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[176])))
	Oz = m.Env.PyDict_SetItem(m, Ox, Oy, aR)
	a = m.M
	if Oz < tG {
		x = tG
		y = tB
		z = aR
		goto f
	}
	tI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < tI {
		goto cE
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = tJ
	if tJ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cE:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		c = b
		d = 1
		e = 586
		goto a
	}
	tK = 0
	tL = 586
	OA = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[178])))
	OC = m.G5
	OD = m.Env.PyDict_SetItem(m, bi, OB, OC)
	a = m.M
	if OD < tK {
		ib = tK
		goto W
	}
	hN = 0
	OE = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[179])))
	OG = m.G5
	OH = m.Env.PyDict_SetItem(m, bi, OF, OG)
	a = m.M
	if OH < hN {
		ib = hN
		goto W
	}
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		ib = hN
		goto W
	}
	tM = 0
	tN = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[178])))
	OJ = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[180])))
	OK = m.Env.PyDict_SetItem(m, bj, OI, OJ)
	a = m.M
	if OK < tM {
		gB = tM
		goto I
	}
	tO = 0
	tP = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[179])))
	OM = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[137])))
	ON = m.Env.PyDict_SetItem(m, bj, OL, OM)
	a = m.M
	if ON < tO {
		gB = tO
		goto I
	}
	tQ = 0
	tR = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[123])))
	OP = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[78])))
	OQ = m.Env.PyDict_SetItem(m, bj, OO, OP)
	a = m.M
	if OQ < tQ {
		gB = tQ
		goto I
	}
	hO = 0
	e9 = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[181])))
	OS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[126])))
	OT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[30])))
	OU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[182])))
	bG = Fn3438(m, e9+714144, 8, OR, hO, OS, OT, OU)
	a = m.M
	if bG == hO {
		gB = hO
		goto I
	}
	OV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+68)) = bi
	tS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tS {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = tS + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = bj
	tT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < tT {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = tT + 1
fw:
	tU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tU {
		goto cF
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = tV
	if tV != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cF:
	tW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < tW {
		goto cG
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = tX
	if tX != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cG:
	tY = 0
	tZ = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[30])))
	OX = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[181])))
	OY = m.Env.PyDict_SetItem(m, OW, OX, bG)
	a = m.M
	if !(tY <= OY) {
		aS = 586
		aT = tY
		aU = bG
		aV = 0
		goto m
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < t0 {
		goto cH
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = t1
	if t1 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cH:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		c = b
		d = 1
		e = 614
		goto a
	}
	t2 = 0
	cd = 614
	OZ = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[178])))
	O1 = m.G5
	O2 = m.Env.PyDict_SetItem(m, ak, O0, O1)
	a = m.M
	if O2 < t2 {
		dj = cd
		dk = ak
		dl = t2
		goto y
	}
	hP = 0
	O3 = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[179])))
	O5 = m.G5
	O6 = m.Env.PyDict_SetItem(m, ak, O4, O5)
	a = m.M
	if O6 < hP {
		dj = cd
		dk = ak
		dl = hP
		goto y
	}
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		dj = cd
		dk = ak
		dl = hP
		goto y
	}
	t3 = 0
	t4 = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[183])))
	O8 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[157])))
	O9 = m.Env.PyDict_SetItem(m, at, O7, O8)
	a = m.M
	if O9 < t3 {
		av = cd
		aw = at
		ax = ak
		ay = t3
		goto i
	}
	t5 = 0
	t6 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[178])))
	Pb = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[180])))
	Pc = m.Env.PyDict_SetItem(m, at, Pa, Pb)
	a = m.M
	if Pc < t5 {
		av = cd
		aw = at
		ax = ak
		ay = t5
		goto i
	}
	t7 = 0
	t8 = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[179])))
	Pe = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[137])))
	Pf = m.Env.PyDict_SetItem(m, at, Pd, Pe)
	a = m.M
	if Pf < t7 {
		av = cd
		aw = at
		ax = ak
		ay = t7
		goto i
	}
	t9 = 0
	ua = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[123])))
	Ph = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[184])))
	Pi = m.Env.PyDict_SetItem(m, at, Pg, Ph)
	a = m.M
	if Pi < t9 {
		av = cd
		aw = at
		ax = ak
		ay = t9
		goto i
	}
	hQ = 0
	fa = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[185])))
	Pk = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[126])))
	Pl = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[30])))
	Pm = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[186])))
	bH = Fn3438(m, fa+714160, 8, Pj, hQ, Pk, Pl, Pm)
	a = m.M
	if bH == hQ {
		yS = cd
		yT = at
		yU = ak
		yV = hQ
		goto cn
	}
	Pn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+68)) = ak
	ub = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ub {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ub + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = at
	uc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < uc {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = uc + 1
fy:
	ud = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ud {
		goto cI
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ue
	if ue != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cI:
	uf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < uf {
		goto cJ
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ug
	if ug != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cJ:
	uh = 0
	ui = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[30])))
	Pp = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[185])))
	Pq = m.Env.PyDict_SetItem(m, Po, Pp, bH)
	a = m.M
	if !(uh <= Pq) {
		x = uh
		y = 614
		z = bH
		goto f
	}
	uj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uj {
		goto cK
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uk
	if uk != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cK:
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		c = b
		d = 1
		e = 647
		goto a
	}
	ul = 0
	um = 647
	un = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[165])))
	Ps = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[187])))
	Pt = m.Env.PyDict_SetItem(m, aZ, Pr, Ps)
	a = m.M
	if Pt < ul {
		fG = ul
		goto F
	}
	uo = 0
	up = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[188])))
	Pv = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[187])))
	Pw = m.Env.PyDict_SetItem(m, aZ, Pu, Pv)
	a = m.M
	if Pw < uo {
		fG = uo
		goto F
	}
	uq = 0
	ur = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[189])))
	Py = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[187])))
	Pz = m.Env.PyDict_SetItem(m, aZ, Px, Py)
	a = m.M
	if Pz < uq {
		fG = uq
		goto F
	}
	hR = 0
	us = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[190])))
	PB = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[187])))
	PC = m.Env.PyDict_SetItem(m, aZ, PA, PB)
	a = m.M
	if PC < hR {
		fG = hR
		goto F
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		fG = hR
		goto F
	}
	ut = 0
	uu = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[121])))
	PE = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[191])))
	PF = m.Env.PyDict_SetItem(m, aD, PD, PE)
	a = m.M
	if PF < ut {
		cs = ut
		goto x
	}
	uv = 0
	uw = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[192])))
	PH = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[193])))
	PI = m.Env.PyDict_SetItem(m, aD, PG, PH)
	a = m.M
	if PI < uv {
		cs = uv
		goto x
	}
	ux = 0
	uy = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[165])))
	PK = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[194])))
	PL = m.Env.PyDict_SetItem(m, aD, PJ, PK)
	a = m.M
	if PL < ux {
		cs = ux
		goto x
	}
	uz = 0
	uA = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[188])))
	PN = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[195])))
	PO = m.Env.PyDict_SetItem(m, aD, PM, PN)
	a = m.M
	if PO < uz {
		cs = uz
		goto x
	}
	uB = 0
	uC = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[189])))
	PQ = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[135])))
	PR = m.Env.PyDict_SetItem(m, aD, PP, PQ)
	a = m.M
	if PR < uB {
		cs = uB
		goto x
	}
	uD = 0
	uE = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[190])))
	PT = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[135])))
	PU = m.Env.PyDict_SetItem(m, aD, PS, PT)
	a = m.M
	if PU < uD {
		cs = uD
		goto x
	}
	uF = 0
	uG = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[123])))
	PW = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[196])))
	PX = m.Env.PyDict_SetItem(m, aD, PV, PW)
	a = m.M
	if PX < uF {
		cs = uF
		goto x
	}
	hS = 0
	fb = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[197])))
	PZ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[126])))
	P0 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[30])))
	P1 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[198])))
	bI = Fn3438(m, fb+714176, 8, PY, hS, PZ, P0, P1)
	a = m.M
	if bI == hS {
		cs = hS
		goto x
	}
	P2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+68)) = aZ
	uH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < uH {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = uH + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = aD
	uI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < uI {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = uI + 1
fA:
	uJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < uJ {
		goto cL
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = uK
	if uK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cL:
	uL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < uL {
		goto cM
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = uM
	if uM != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cM:
	uN = 0
	uO = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[30])))
	P4 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[197])))
	P5 = m.Env.PyDict_SetItem(m, P3, P4, bI)
	a = m.M
	if !(uN <= P5) {
		aS = 647
		aT = uN
		aU = bI
		aV = 0
		goto m
	}
	uP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < uP {
		goto cN
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = uQ
	if uQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cN:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		c = b
		d = 1
		e = 689
		goto a
	}
	uR = 0
	gr = 689
	uS = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[199])))
	P7 = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[75])))
	P8 = m.Env.PyDict_SetItem(m, a0, P6, P7)
	a = m.M
	if P8 < uR {
		dj = gr
		dk = a0
		dl = uR
		goto y
	}
	uT = 0
	uU = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[190])))
	Qa = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[135])))
	Qb = m.Env.PyDict_SetItem(m, a0, P9, Qa)
	a = m.M
	if Qb < uT {
		dj = gr
		dk = a0
		dl = uT
		goto y
	}
	uV = 0
	uW = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[123])))
	Qd = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[200])))
	Qe = m.Env.PyDict_SetItem(m, a0, Qc, Qd)
	a = m.M
	if Qe < uV {
		dj = gr
		dk = a0
		dl = uV
		goto y
	}
	gs = 0
	fc = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[201])))
	Qg = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[126])))
	Qh = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[30])))
	Qi = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[202])))
	bJ = Fn3438(m, fc+714192, gs, Qf, gs, Qg, Qh, Qi)
	a = m.M
	if bJ == gs {
		dj = gr
		dk = a0
		dl = gs
		goto y
	}
	Qj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Qk = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = hT
	uX = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < uX {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = uX + 1
fB:
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = a0
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fd + 1
	if fd == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fd
	if fd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ae:
	uY = 0
	uZ = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[30])))
	Qm = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[201])))
	Qn = m.Env.PyDict_SetItem(m, Ql, Qm, bJ)
	a = m.M
	if !(uY <= Qn) {
		g = 0
		h = b
		i = f
		j = 689
		k = bJ
		l = uY
		goto b
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < u0 {
		goto cO
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = u1
	if u1 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cO:
	u2 = 705
	Qo = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[112])))
	fe = Fn3434(m, Qp)
	a = m.M
	if fe == 0 {
		c = b
		d = 1
		e = u2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Qq = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Qr
	c8 = Fn3439(m, fe, b+52, -2147483647)
	a = m.M
	u3 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < u3 {
		goto cP
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = u4
	if u4 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
cP:
	if c8 == 0 {
		c = b
		d = 1
		e = u2
		goto a
	}
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		x = 0
		y = 705
		z = c8
		goto f
	}
	u5 = 0
	u6 = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[205])))
	Qt = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[206])))
	Qu = m.Env.PyDict_SetItem(m, bK, Qs, Qt)
	a = m.M
	if Qu < u5 {
		h9 = u5
		goto X
	}
	u7 = 0
	u8 = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[123])))
	Qw = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[207])))
	Qx = m.Env.PyDict_SetItem(m, bK, Qv, Qw)
	a = m.M
	if Qx < u7 {
		h9 = u7
		goto X
	}
	gt = 0
	ff = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[208])))
	Qz = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[126])))
	QA = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[30])))
	QB = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[209])))
	c9 = Fn3438(m, ff+714208, gt, Qy, gt, Qz, QA, QB)
	a = m.M
	if c9 == gt {
		h9 = gt
		goto X
	}
	QC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+76)) = bK
	fg = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fg {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fg + 1
	if fg == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fg
	if fg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	ej = Fn3439(m, c8, b+52, -2147483647)
	a = m.M
	u9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < u9 {
		goto cQ
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = va
	if va != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cQ:
	vb = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < vb {
		goto cR
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = vc
	if vc != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
cR:
	if ej == 0 {
		c = b
		d = 1
		e = 705
		goto a
	}
	vd = 0
	ve = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[30])))
	QE = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[208])))
	QF = m.Env.PyDict_SetItem(m, QD, QE, ej)
	a = m.M
	if !(vd <= QF) {
		g = 0
		h = b
		i = f
		j = 705
		k = ej
		l = vd
		goto b
	}
	vf = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < vf {
		goto cS
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = vg
	if vg != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cS:
	vh = 728
	QG = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[112])))
	fh = Fn3434(m, QH)
	a = m.M
	if fh == 0 {
		c = b
		d = 1
		e = vh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	QI = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = QJ
	da = Fn3439(m, fh, b+52, -2147483647)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < vi {
		goto cT
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = vj
	if vj != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
cT:
	if da == 0 {
		c = b
		d = 1
		e = vh
		goto a
	}
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		cy = 728
		cz = 0
		cA = da
		goto t
	}
	vk = 0
	vl = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[205])))
	QL = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[206])))
	QM = m.Env.PyDict_SetItem(m, bL, QK, QL)
	a = m.M
	if QM < vk {
		h7 = vk
		goto Y
	}
	vm = 0
	vn = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[123])))
	QO = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[207])))
	QP = m.Env.PyDict_SetItem(m, bL, QN, QO)
	a = m.M
	if QP < vm {
		h7 = vm
		goto Y
	}
	gu = 0
	fi = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[211])))
	QR = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[126])))
	QS = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[30])))
	QT = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[212])))
	db = Fn3438(m, fi+714224, gu, QQ, gu, QR, QS, QT)
	a = m.M
	if db == gu {
		h7 = gu
		goto Y
	}
	QU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = bL
	fj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fj + 1
	if fj == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = db
	ek = Fn3439(m, da, b+52, -2147483647)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < vo {
		goto cU
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = vp
	if vp != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cU:
	vq = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < vq {
		goto cV
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = vr
	if vr != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cV:
	if ek == 0 {
		c = b
		d = 1
		e = 728
		goto a
	}
	vs = 0
	vt = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[30])))
	QW = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[211])))
	QX = m.Env.PyDict_SetItem(m, QV, QW, ek)
	a = m.M
	if !(vs <= QX) {
		g = 0
		h = b
		i = f
		j = 728
		k = ek
		l = vs
		goto b
	}
	vu = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < vu {
		goto cW
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = vv
	if vv != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cW:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		c = b
		d = 1
		e = 754
		goto a
	}
	vw = 0
	hU = 754
	vx = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[213])))
	QZ = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[84])))
	Q0 = m.Env.PyDict_SetItem(m, bk, QY, QZ)
	a = m.M
	if !(vw <= Q0) {
		g = vw
		h = b
		i = f
		j = hU
		k = bk
		l = 0
		goto b
	}
	vy = 0
	vz = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[123])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[207])))
	Q3 = m.Env.PyDict_SetItem(m, bk, Q1, Q2)
	a = m.M
	if !(vy <= Q3) {
		g = vy
		h = b
		i = f
		j = hU
		k = bk
		l = 0
		goto b
	}
	hV = 0
	fk = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[214])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[126])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[30])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[215])))
	ce = Fn3438(m, fk+714240, hV, Q4, hV, Q5, Q6, Q7)
	a = m.M
	if ce == 0 {
		g = hV
		h = b
		i = f
		j = hU
		k = bk
		l = 0
		goto b
	}
	Q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = bk
	fl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fl + 1
	if fl == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fl
	if fl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ah:
	vA = 0
	vB = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[30])))
	Ra = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[214])))
	Rb = m.Env.PyDict_SetItem(m, Q9, Ra, ce)
	a = m.M
	if !(vA <= Rb) {
		cy = 754
		cz = vA
		cA = ce
		goto t
	}
	vC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < vC {
		goto cX
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vD
	if vD != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cX:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		c = b
		d = 1
		e = 787
		goto a
	}
	vE = 0
	vF = 787
	vG = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[213])))
	Rd = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[84])))
	Re = m.Env.PyDict_SetItem(m, bx, Rc, Rd)
	a = m.M
	if Re < vE {
		yQ = vE
		goto co
	}
	vH = 0
	vI = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[123])))
	Rg = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[207])))
	Rh = m.Env.PyDict_SetItem(m, bx, Rf, Rg)
	a = m.M
	if Rh < vH {
		yQ = vH
		goto co
	}
	hW = 0
	fm = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[216])))
	Rj = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[126])))
	Rk = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[30])))
	Rl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[217])))
	cf = Fn3438(m, fm+714256, hW, Ri, hW, Rj, Rk, Rl)
	a = m.M
	if cf == 0 {
		yN = hW
		yO = vF
		yP = bx
		goto cp
	}
	Rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = bx
	fn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fn + 1
	if fn == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fn
	if fn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ai:
	vJ = 0
	vK = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[30])))
	Ro = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[216])))
	Rp = m.Env.PyDict_SetItem(m, Rn, Ro, cf)
	a = m.M
	if !(vJ <= Rp) {
		g = 0
		h = b
		i = f
		j = 787
		k = cf
		l = vJ
		goto b
	}
	vL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < vL {
		goto cY
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = vM
	if vM != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cY:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		c = b
		d = 1
		e = 809
		goto a
	}
	vN = 0
	hX = 809
	vO = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[213])))
	Rr = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[84])))
	Rs = m.Env.PyDict_SetItem(m, bl, Rq, Rr)
	a = m.M
	if !(vN <= Rs) {
		g = vN
		h = b
		i = f
		j = hX
		k = bl
		l = 0
		goto b
	}
	vP = 0
	vQ = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[123])))
	Ru = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[218])))
	Rv = m.Env.PyDict_SetItem(m, bl, Rt, Ru)
	a = m.M
	if !(vP <= Rv) {
		g = vP
		h = b
		i = f
		j = hX
		k = bl
		l = 0
		goto b
	}
	hY = 0
	fo = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[219])))
	Rx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[126])))
	Ry = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[30])))
	Rz = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[220])))
	cg = Fn3438(m, fo+714272, hY, Rw, hY, Rx, Ry, Rz)
	a = m.M
	if cg == 0 {
		g = hY
		h = b
		i = f
		j = hX
		k = bl
		l = 0
		goto b
	}
	RA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = bl
	fp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fp + 1
	if fp == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aj:
	vR = 0
	vS = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[30])))
	RC = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[219])))
	RD = m.Env.PyDict_SetItem(m, RB, RC, cg)
	a = m.M
	if !(vR <= RD) {
		cy = 809
		cz = vR
		cA = cg
		goto t
	}
	vT = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < vT {
		goto cZ
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = vU
	if vU != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cZ:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		c = b
		d = 1
		e = 846
		goto a
	}
	vV = 0
	vW = 846
	vX = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[199])))
	RF = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[221])))
	RG = m.Env.PyDict_SetItem(m, by, RE, RF)
	a = m.M
	if RG < vV {
		yM = vV
		goto cq
	}
	vY = 0
	vZ = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[123])))
	RI = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[222])))
	RJ = m.Env.PyDict_SetItem(m, by, RH, RI)
	a = m.M
	if RJ < vY {
		yM = vY
		goto cq
	}
	hZ = 0
	fq = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[223])))
	RL = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[126])))
	RM = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[30])))
	RN = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[224])))
	ch = Fn3438(m, fq+714288, hZ, RK, hZ, RL, RM, RN)
	a = m.M
	if ch == 0 {
		yN = hZ
		yO = vW
		yP = by
		goto cp
	}
	RO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+76)) = by
	fr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fr {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fr + 1
	if fr == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fr
	if fr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ak:
	v0 = 0
	v1 = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[30])))
	RQ = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[223])))
	RR = m.Env.PyDict_SetItem(m, RP, RQ, ch)
	a = m.M
	if !(v0 <= RR) {
		g = 0
		h = b
		i = f
		j = 846
		k = ch
		l = v0
		goto b
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < v2 {
		goto c0
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = v3
	if v3 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
c0:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		c = b
		d = 1
		e = 877
		goto a
	}
	v4 = 0
	fs = 877
	v5 = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[156])))
	RT = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[180])))
	RU = m.Env.PyDict_SetItem(m, aE, RS, RT)
	a = m.M
	if !(v4 <= RU) {
		g = v4
		h = b
		i = f
		j = fs
		k = aE
		l = 0
		goto b
	}
	v6 = 0
	v7 = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[171])))
	RW = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[137])))
	RX = m.Env.PyDict_SetItem(m, aE, RV, RW)
	a = m.M
	if !(v6 <= RX) {
		g = v6
		h = b
		i = f
		j = fs
		k = aE
		l = 0
		goto b
	}
	v8 = 0
	v9 = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[225])))
	RZ = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[135])))
	R0 = m.Env.PyDict_SetItem(m, aE, RY, RZ)
	a = m.M
	if !(v8 <= R0) {
		g = v8
		h = b
		i = f
		j = fs
		k = aE
		l = 0
		goto b
	}
	wa = 0
	wb = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[123])))
	R2 = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[206])))
	R3 = m.Env.PyDict_SetItem(m, aE, R1, R2)
	a = m.M
	if !(wa <= R3) {
		g = wa
		h = b
		i = f
		j = fs
		k = aE
		l = 0
		goto b
	}
	wc = 0
	ft = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[226])))
	R5 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[126])))
	R6 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[30])))
	R7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[227])))
	ci = Fn3438(m, ft+714304, 8, R4, wc, R5, R6, R7)
	a = m.M
	if ci == 0 {
		g = wc
		h = b
		i = f
		j = fs
		k = aE
		l = 0
		goto b
	}
	R8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = aE
	fu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fu {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fu + 1
	if fu == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fu
	if fu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	gv = 0
	wd = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[30])))
	Sa = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[226])))
	Sb = m.Env.PyDict_SetItem(m, R9, Sa, ci)
	a = m.M
	if !(gv <= Sb) {
		cy = 877
		cz = gv
		cA = ci
		goto t
	}
	we = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < we {
		goto c1
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = wf
	if wf != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c1:
	Sc = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[72])))
	el = Fn3434(m, Sd)
	a = m.M
	if el == 0 {
		c = b
		d = 1
		e = 932
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = el
	wg = 932
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		cy = wg
		cz = gv
		cA = el
		goto t
	}
	wh = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < wh {
		goto c2
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = wi
	if wi != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
c2:
	wj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < wj {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = wj + 1
fC:
	L = Fn3445(m, al)
	a = m.M
	if L == 0 {
		cB = wg
		cC = al
		cD = gv
		cE = al
		goto s
	}
	wk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < wk {
		goto c3
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = wl
	if wl != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
c3:
	fv = 932
	h0 = 0
	W = Fn3446(m, L)
	a = m.M
	if W == h0 {
		yS = fv
		yT = al
		yU = L
		yV = h0
		goto cn
	}
	h1 = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[228])))
	Se = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[126])))
	Sf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[229])))
	w = Fn3447(m, W, L, wm, wm, Se, Sf)
	a = m.M
	if w == 0 {
		yX = fv
		yY = al
		yZ = 0
		y0 = L
		y1 = W
		y2 = h0
		goto cm
	}
	if L == al {
		goto fD
	}
	wn = 0
	Sg = m.G1
	Sh = m.Env.PyDict_SetItemString(m, w, Sg+106098, al)
	a = m.M
	if Sh < wn {
		gz = al
		gA = wn
		goto J
	}
fD:
	wo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < wo {
		goto c4
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = wp
	if wp != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
c4:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		co = fv
		cp = L
		cq = w
		cr = W
		goto w
	}
	wq = 0
	wr = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[121])))
	Sj = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[230])))
	Sk = m.Env.PyDict_SetItem(m, bm, Si, Sj)
	a = m.M
	if Sk < wq {
		gz = bm
		gA = wq
		goto J
	}
	ws = 0
	wt = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[192])))
	Sm = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[135])))
	Sn = m.Env.PyDict_SetItem(m, bm, Sl, Sm)
	a = m.M
	if Sn < ws {
		gz = bm
		gA = ws
		goto J
	}
	So = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Sp = m.G9
	Sq = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[231])))
	if So != Sp {
		goto fE
	}
	Sr = m.Env.PyDict_SetItem(m, w, wu, bm)
	a = m.M
	wv = Sr
fF:
	ww = 0
	if wv < ww {
		gz = bm
		gA = ww
		goto J
	}
	wx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < wx {
		goto c5
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = wy
	if wy != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
c5:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj != 0 {
		goto fG
	}
	wz = 0
	wF = wz
	wG = wz
fH:
	wH = 0
	a2 = 943
	a3 = wF
	a4 = wH
	a5 = wG
	aL = L
	a6 = w
	a7 = W
	a8 = wH
	goto n
fE:
	Ss = m.Env.PyObject_SetItem(m, w, wu, bm)
	a = m.M
	wv = Ss
	goto fF
c6:
	yJ = 0
	a2 = 943
	a3 = cj
	a4 = yJ
	a5 = yJ
	aL = L
	a6 = w
	a7 = W
	a8 = yI
	goto n
fI:
	wI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < wI {
		goto c7
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = wJ
	if wJ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
c7:
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[109])))
	dc = Fn3434(m, SH)
	a = m.M
	if dc != 0 {
		goto fJ
	}
	co = 947
	cp = L
	cq = w
	cr = W
	goto w
fG:
	wA = 0
	wB = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[123])))
	Su = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[218])))
	Sv = m.Env.PyDict_SetItem(m, cj, St, Su)
	a = m.M
	if Sv < wA {
		yI = wA
		goto c6
	}
	gw = 0
	fw = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[232])))
	Sx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[126])))
	Sy = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[30])))
	Sz = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[233])))
	bM = Fn3438(m, fw+714320, gw, Sw, gw, Sx, Sy, Sz)
	a = m.M
	if bM == gw {
		yI = gw
		goto c6
	}
	SA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = cj
	fx = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fx {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fx + 1
	if fx == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fx
	if fx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
am:
	SB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	SC = m.G9
	SD = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[234])))
	if SB != SC {
		goto fK
	}
	SE = m.Env.PyDict_SetItem(m, w, wC, bM)
	a = m.M
	wD = SE
fL:
	wE = 0
	if wE <= wD {
		goto fI
	}
	wF = wE
	wG = bM
	goto fH
fK:
	SF = m.Env.PyObject_SetItem(m, w, wC, bM)
	a = m.M
	wD = SF
	goto fL
fJ:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		il = dc
		im = 947
		in = 0
		io = L
		ip = w
		iq = W
		goto R
	}
	wK = 0
	wL = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[123])))
	SJ = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[151])))
	SK = m.Env.PyDict_SetItem(m, ck, SI, SJ)
	a = m.M
	if SK < wK {
		yH = wK
		goto c8
	}
	h2 = 0
	fy = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[235])))
	SM = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[126])))
	SN = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[30])))
	SO = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[236])))
	dd = Fn3438(m, fy+714336, 8, SL, h2, SM, SN, SO)
	a = m.M
	if dd == h2 {
		yH = h2
		goto c8
	}
	SP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = ck
	fz = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fz {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fz + 1
	if fz == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fz
	if fz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
	de = Fn3439(m, dc, b+52, -2147483647)
	a = m.M
	wM = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < wM {
		goto c9
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = wN
	if wN != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
c9:
	wO = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < wO {
		goto da
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = wP
	if wP != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
da:
	if de != 0 {
		goto fM
	}
	wQ = 0
	wU = wQ
	wV = wQ
fN:
	wW = 0
	a2 = 947
	a3 = wU
	a4 = wW
	a5 = wV
	aL = L
	a6 = w
	a7 = W
	a8 = wW
	goto n
c8:
	a1 = dc
	ba = 947
	bb = ck
	bc = yH
	bd = L
	be = w
	bf = W
	goto p
fO:
	wX = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < wX {
		goto db
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = wY
	if wY != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
db:
	wZ = 0
	SV = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[228])))
	bN = Fn3448(m, W, SW, L, w)
	a = m.M
	if bN != 0 {
		goto fP
	}
	aF = fv
	aG = wZ
	aH = 0
	aI = L
	aJ = w
	aK = W
	goto l
fM:
	SQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	SR = m.G9
	SS = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[237])))
	if SQ != SR {
		goto fQ
	}
	ST = m.Env.PyDict_SetItem(m, w, wR, de)
	a = m.M
	wS = ST
fR:
	wT = 0
	if wT <= wS {
		goto fO
	}
	wU = wT
	wV = de
	goto fN
fQ:
	SU = m.Env.PyObject_SetItem(m, w, wR, de)
	a = m.M
	wS = SU
	goto fR
fP:
	SX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	w0 = 931
	SY = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[52])))
	fA = Fn3434(m, SZ)
	a = m.M
	if fA == 0 {
		aF = w0
		aG = wZ
		aH = bN
		aI = L
		aJ = w
		aK = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	w1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w1
	em = Fn3439(m, fA, b+52, -2147483647)
	a = m.M
	w2 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < w2 {
		goto dc
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = w3
	if w3 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
dc:
	if em == 0 {
		aF = w0
		aG = w1
		aH = bN
		aI = L
		aJ = w
		aK = W
		goto l
	}
	w4 = 0
	w5 = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[30])))
	S1 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[228])))
	S2 = m.Env.PyDict_SetItem(m, S0, S1, em)
	a = m.M
	if !(w4 <= S2) {
		a1 = em
		ba = 932
		bb = w4
		bc = bN
		bd = L
		be = w
		bf = W
		goto p
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < w6 {
		goto dd
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = w7
	if w7 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
dd:
	w8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < w8 {
		goto de
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = w9
	if w9 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
de:
	xa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < xa {
		goto df
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = xb
	if xb != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
df:
	xc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < xc {
		goto dg
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = xd
	if xd != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dg:
	xe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < xe {
		goto dh
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = xf
	if xf != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dh:
	S3 = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[72])))
	en = Fn3434(m, S4)
	a = m.M
	if en == 0 {
		c = b
		d = 1
		e = 958
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = en
	xg = 958
	xh = 0
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == 0 {
		h3 = 0
		aF = xg
		aG = xh
		aH = h3
		aI = en
		aJ = h3
		aK = h3
		goto l
	}
	xi = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < xi {
		goto di
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = xj
	if xj != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
di:
	xk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < xk {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = xk + 1
fS:
	X = Fn3445(m, am)
	a = m.M
	if X == 0 {
		xl = 0
		aF = xg
		aG = xh
		aH = xl
		aI = am
		aJ = xl
		aK = am
		goto l
	}
	xm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < xm {
		goto dj
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = xn
	if xn != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dj:
	au = Fn3446(m, X)
	a = m.M
	if au == 0 {
		cy = 958
		cz = X
		cA = am
		goto t
	}
	eo = 958
	h4 = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[238])))
	S5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[126])))
	S6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[239])))
	P = Fn3447(m, au, X, xo, xo, S5, S6)
	a = m.M
	if P == 0 {
		co = eo
		cp = au
		cq = X
		cr = am
		goto w
	}
	if X == am {
		goto fT
	}
	xp = 0
	S7 = m.G1
	S8 = m.Env.PyDict_SetItemString(m, P, S7+106098, am)
	a = m.M
	if S8 < xp {
		aF = eo
		aG = xp
		aH = P
		aI = au
		aJ = X
		aK = am
		goto l
	}
fT:
	xq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < xq {
		goto dk
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = xr
	if xr != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dk:
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		id = eo
		ie = P
		ig = au
		ih = X
		goto T
	}
	xs = 0
	xt = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[156])))
	Ta = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[240])))
	Tb = m.Env.PyDict_SetItem(m, cl, S9, Ta)
	a = m.M
	if Tb < xs {
		yG = xs
		goto dl
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Td = m.G9
	Te = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[231])))
	if Tc != Td {
		goto fU
	}
	Tf = m.Env.PyDict_SetItem(m, P, xu, cl)
	a = m.M
	xv = Tf
fV:
	xw = 0
	if xv < xw {
		yG = xw
		goto dl
	}
	xx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < xx {
		goto dm
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = xy
	if xy != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dm:
	Th = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[109])))
	df = Fn3434(m, Ti)
	a = m.M
	if df != 0 {
		goto fW
	}
	xz = 0
	xA = xz
	xB = xz
fX:
	a2 = 967
	a3 = xA
	a4 = 0
	a5 = P
	aL = au
	a6 = X
	a7 = xB
	a8 = 0
	goto n
dl:
	aF = eo
	aG = yG
	aH = P
	aI = au
	aJ = X
	aK = cl
	goto l
fU:
	Tg = m.Env.PyObject_SetItem(m, P, xu, cl)
	a = m.M
	xv = Tg
	goto fV
fY:
	xC = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[123])))
	Tk = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[160])))
	Tl = m.Env.PyDict_SetItem(m, cm, Tj, Tk)
	a = m.M
	if Tl < 0 {
		goto dn
	}
	fB = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[241])))
	xD = 0
	Tn = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[126])))
	To = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[30])))
	Tp = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[242])))
	dg = Fn3438(m, fB+714352, 8, Tm, xD, Tn, To, Tp)
	a = m.M
	if dg == xD {
		goto dn
	}
	Tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+76)) = cm
	fC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fC + 1
	if fC == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fC
	if fC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = Fn3439(m, df, b+52, -2147483647)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < xE {
		goto do
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = xF
	if xF != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
do:
	xG = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < xG {
		goto dp
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = xH
	if xH != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
dp:
	if dh != 0 {
		goto fZ
	}
	xI = 0
	xM = xI
	xN = xI
f0:
	xO = 0
	a2 = 967
	a3 = xM
	a4 = xO
	a5 = P
	aL = au
	a6 = X
	a7 = xN
	a8 = xO
	goto n
fW:
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm != 0 {
		goto fY
	}
	xA = df
	xB = 0
	goto fX
dn:
	yF = 0
	a2 = 967
	a3 = df
	a4 = yF
	a5 = P
	aL = au
	a6 = X
	a7 = yF
	a8 = cm
	goto n
f1:
	xP = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < xP {
		goto dq
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = xQ
	if xQ != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
dq:
	xR = 0
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[238])))
	cn = Fn3448(m, au, Tx, X, P)
	a = m.M
	if cn != 0 {
		goto f2
	}
	aF = eo
	aG = xR
	aH = P
	aI = au
	aJ = X
	aK = 0
	goto l
fZ:
	Tr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Ts = m.G9
	Tt = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[237])))
	if Tr != Ts {
		goto f3
	}
	Tu = m.Env.PyDict_SetItem(m, P, xJ, dh)
	a = m.M
	xK = Tu
f4:
	xL = 0
	if xL <= xK {
		goto f1
	}
	xM = xL
	xN = dh
	goto f0
f3:
	Tv = m.Env.PyObject_SetItem(m, P, xJ, dh)
	a = m.M
	xK = Tv
	goto f4
f2:
	Ty = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[52])))
	fD = Fn3434(m, TA)
	a = m.M
	if fD == 0 {
		yD = xR
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	xS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xS
	ep = Fn3439(m, fD, b+52, -2147483647)
	a = m.M
	xT = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < xT {
		goto ds
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = xU
	if xU != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
ds:
	if ep == 0 {
		yD = xS
		goto dr
	}
	xV = 0
	xW = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[30])))
	TC = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[238])))
	TD = m.Env.PyDict_SetItem(m, TB, TC, ep)
	a = m.M
	if xV <= TD {
		goto f5
	}
	a2 = eo
	a3 = ep
	a4 = 0
	a5 = P
	aL = au
	a6 = X
	a7 = cn
	a8 = xV
	goto n
dr:
	yE = 0
	a2 = 957
	a3 = yD
	a4 = yE
	a5 = P
	aL = au
	a6 = X
	a7 = cn
	a8 = yE
	goto n
f5:
	xX = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < xX {
		goto dt
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = xY
	if xY != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
dt:
	xZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < xZ {
		goto du
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = x0
	if x0 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
du:
	x1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < x1 {
		goto dv
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = x2
	if x2 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dv:
	x3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < x3 {
		goto dw
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = x4
	if x4 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dw:
	x5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < x5 {
		goto dx
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = x6
	if x6 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dx:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		c = b
		d = 1
		e = 975
		goto a
	}
	x7 = 0
	fE = 975
	TE = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[147])))
	TG = m.G30
	TH = m.Env.PyDict_SetItem(m, J, TF, TG)
	a = m.M
	if TH < x7 {
		x = x7
		y = fE
		z = J
		goto f
	}
	x8 = 0
	TI = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[130])))
	TK = m.G5
	TL = m.Env.PyDict_SetItem(m, J, TJ, TK)
	a = m.M
	if TL < x8 {
		x = x8
		y = fE
		z = J
		goto f
	}
	x9 = 0
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[140])))
	TO = m.G5
	TP = m.Env.PyDict_SetItem(m, J, TN, TO)
	a = m.M
	if TP < x9 {
		x = x9
		y = fE
		z = J
		goto f
	}
	h5 = 0
	TQ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[131])))
	TS = m.G31
	TT = m.Env.PyDict_SetItem(m, J, TR, TS)
	a = m.M
	if TT < h5 {
		x = h5
		y = fE
		z = J
		goto f
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		x = h5
		y = fE
		z = J
		goto f
	}
	ya = 0
	di = 975
	yb = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[243])))
	TV = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[244])))
	TW = m.Env.PyDict_SetItem(m, T, TU, TV)
	a = m.M
	if TW < ya {
		av = di
		aw = ya
		ax = T
		ay = J
		goto i
	}
	yc = 0
	yd = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[147])))
	TY = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[139])))
	TZ = m.Env.PyDict_SetItem(m, T, TX, TY)
	a = m.M
	if TZ < yc {
		av = di
		aw = yc
		ax = T
		ay = J
		goto i
	}
	ye = 0
	yf = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[130])))
	T2 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[138])))
	T3 = m.Env.PyDict_SetItem(m, T, T1, T2)
	a = m.M
	if T3 < ye {
		av = di
		aw = ye
		ax = T
		ay = J
		goto i
	}
	yg = 0
	yh = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[140])))
	T5 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[145])))
	T6 = m.Env.PyDict_SetItem(m, T, T4, T5)
	a = m.M
	if T6 < yg {
		av = di
		aw = yg
		ax = T
		ay = J
		goto i
	}
	yi = 0
	yj = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[131])))
	T8 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[139])))
	T9 = m.Env.PyDict_SetItem(m, T, T7, T8)
	a = m.M
	if T9 < yi {
		av = di
		aw = yi
		ax = T
		ay = J
		goto i
	}
	yk = 0
	yl = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[123])))
	Ub = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[72])))
	Uc = m.Env.PyDict_SetItem(m, T, Ua, Ub)
	a = m.M
	if Uc < yk {
		av = di
		aw = yk
		ax = T
		ay = J
		goto i
	}
	gx = 0
	fF = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[245])))
	Ue = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[126])))
	Uf = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[30])))
	Ug = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[246])))
	bO = Fn3438(m, fF+714368, gx, Ud, gx, Ue, Uf, Ug)
	a = m.M
	if bO == gx {
		av = di
		aw = gx
		ax = T
		ay = J
		goto i
	}
	Uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+68)) = J
	ym = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ym {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ym + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = T
	yn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < yn {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = yn + 1
f7:
	yo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < yo {
		goto dy
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = yp
	if yp != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
dy:
	yq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < yq {
		goto dz
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = yr
	if yr != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
dz:
	ys = 0
	yt = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[30])))
	Uj = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[245])))
	Uk = m.Env.PyDict_SetItem(m, Ui, Uj, bO)
	a = m.M
	if ys <= Uk {
		goto f8
	}
	yA = ys
	yB = 975
	yC = bO
f9:
	gy = 0
	cF = yA
	cG = b
	cH = f
	cI = yB
	cJ = gy
	cK = gy
	cL = yC
	cM = gy
	cN = gy
	goto C
f8:
	yu = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < yu {
		goto dA
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = yv
	if yv != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dA:
	eq = m.Env.PyDict_New(m)
	a = m.M
	if eq == 0 {
		goto c
	}
	yw = 0
	yx = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[30])))
	Um = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[247])))
	Un = m.Env.PyDict_SetItem(m, Ul, Um, eq)
	a = m.M
	if !(yw <= Un) {
		yA = yw
		yB = 1
		yC = eq
		goto f9
	}
	yy = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < yy {
		bP = b
		goto r
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = yz
	if yz != 0 {
		bP = b
		goto r
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	bP = b
	goto r
dF:
	Uv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Uv != 0 {
		bP = c
		goto r
	}
	Uw = m.G1
	Ux = m.G3
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)))
	m.Env.PyErr_SetString(m, Uy, Uw+23223)
	a = m.M
	bP = c
	goto r
dH:
	zX = 0
	goto dI
}
func Fn11728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, s, t, y, u, ao, ap, g, n, aq, ar, as, o int32
	var z, c, at, A, au, B, av, p, aw, ax, ay, C, D, az, h, i int32
	var E, F, G, aA, H, aB, I, aC, aD, d, aE, aF, aG, aH, J, K int32
	var L, N, aI, O, aJ, P, aK, aL, e, Q, R, S, aM, aN, q, T int32
	var v, U, V, W, X, Y, aO, Z, aP, aa, aQ, aR, aS, aT, ab, ac int32
	var ad, ae, r, af, ag, f, ah, w, ai, j, k, aj, ak, al, l int32
	var aU int64
	_, _ = as, ay
	x = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	an = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == x {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 8446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+124823, b)
	a = m.M
b:
	al = m.G1
	Fn11585(m, al+8402, 108, al+1119)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	i = 109
	if h == 0 {
		f = i
		goto a
	}
	E = m.Env.PyObject_Size(m, h)
	a = m.M
	if E == -1 {
		r = h
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if E != 0 {
		goto d
	}
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[250])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto r
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = aC
s:
	if d == 0 {
		f = i
		goto a
	}
	aE = m.G31
	if d == aE {
		goto l
	}
	aF = m.G30
	if d == aF {
		goto l
	}
	aG = m.G5
	if d != aG {
		goto t
	}
l:
	aH = m.G31
	K = base.B2i32(d == aH)
u:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if K == 0 {
		goto d
	}
	aI = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[251])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if P == 0 {
		goto v
	}
	aK = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	e = aK
w:
	Q = 110
	if e == 0 {
		f = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
x:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	q = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto e
	}
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		V = v
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto e
	}
	V = U
y:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if q == 0 {
		f = Q
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aO = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[251])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if aa == 0 {
		goto z
	}
	aQ = m.G5
	aR = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, aQ)
	a = m.M
	ab = aR
A:
	if 0 <= ab {
		goto d
	}
	f = 111
a:
	ah = m.G1
	Fn11585(m, ah+8402, f, ah+1119)
	a = m.M
	w = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == w {
		l = w
		goto c
	}
	j = w
	k = ai
o:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		l = j
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
B:
	az = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	h = az
	goto i
C:
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	at = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[249])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if B == 0 {
		goto B
	}
	av = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	h = av
	goto i
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	u = 0
	ao = m.G1
	ap = Fn11713(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ao+8446, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < u {
		goto C
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 8446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+124823, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
j:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		f = i
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = i
	goto a
d:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		j = ac
		k = c
		goto o
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	j = ae
	k = c
	goto o
r:
	aD = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = aD
	goto s
t:
	J = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if J < 0 {
		r = d
		goto j
	}
	K = J
	goto u
v:
	aL = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	e = aL
	goto w
z:
	aS = m.G5
	aT = m.Env.PyObject_SetAttr(m, c, Z, aS)
	a = m.M
	ab = aT
	goto A
}
