//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p9"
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
	d = yE + 2201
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
	Fn1375(m, HW+41543, ae, ad)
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
	bT = HS + 2201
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
	Fn1375(m, eC+41543, 772, eC+2201)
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
	ju = FV + 2201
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
	d = yy + 2201
	e = jL
	f = 753
	goto a
aY:
	e3 = Fn1378(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e3
	yz = m.G1
	if e3 != 0 {
		aM = e3
		goto dG
	}
	d = yz + 2201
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
		d = yF + 2201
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
	yJ = Fn1367(m, yI, b+196, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = yJ
	yK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1344(m, yK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e7
	jV = 754
	jW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if jW != 0 {
		goto d1
	}
	d = jU + 2201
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
	yT = Fn1367(m, yS, c5, c4)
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
	Fn1408(m, jW, e8, e8)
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
	d = yL + 2201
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
	d = zg + 2201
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
	d = za + 2201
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
	b2 = yU + 2201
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
	fm = Fn1378(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fm
	zb = m.G1
	if fm != 0 {
		df = fm
		goto eg
	}
	d = zb + 2201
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
		d = zh + 2201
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
	d = Fu + 2201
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
	D = zL + 2201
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
	ft = Fn1378(m, fs)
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
	zz = Fn1367(m, zy, di, dh)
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
	lF = zF + 2201
	lG = lE
eZ:
	D = lF
	E = 0
	F = 798
	G = lG
	goto b
bi:
	fC = Fn1378(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fC
	zG = m.G1
	if fC != 0 {
		aQ = fC
		goto eP
	}
	lF = zG + 2201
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
		D = zM + 2201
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
	D = zS + 2201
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
	tk = A0 + 2201
	tl = 0
	tm = 820
	goto bm
e0:
	mh = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[1])))
	b9 = Fn1362(m, Au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b9
	fI = 881
	if b9 != 0 {
		goto e7
	}
	hZ = mh + 2201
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
		m.Env.PyErr_SetString(m, zV, lS+63402)
		a = m.M
		D = lS + 2201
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
	D = z6 + 2201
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
	lX = Fn1367(m, z0, b+196, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lX
	z1 = m.G1
	if lX != 0 {
		goto fd
	}
	hZ = z1 + 2201
	h0 = lW
	h1 = at
	goto at
e9:
	lT = m.Env.PyDict_Copy(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lT
	zZ = m.G1
	if lT == 0 {
		D = zZ + 2201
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
		m.Env.PyErr_SetString(m, z9, l6+63402)
		a = m.M
		D = l6 + 2201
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
	D = Ac + 2201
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
	Ak = m.Env.PyErr_Format(m, Aj, l7+53013, b)
	a = m.M
	D = l7 + 2201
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
	mf = As + 2201
	mg = md
fj:
	tk = mf
	tl = mg
	tm = 818
	goto bm
bq:
	me = Fn1378(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = me
	At = m.G1
	if me != 0 {
		goto bn
	}
	mf = At + 2201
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
	hZ = Az + 2201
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
	cb = AA + 2201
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
	AF = Fn1367(m, AE, b+196, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AF
	AG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1344(m, AG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mp
	mr = 884
	ms = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ms != 0 {
		goto fp
	}
	cb = mq + 2201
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
	mw = AJ + 2201
	mx = mv
fr:
	cb = mw
	cc = 886
	cd = mx
	goto p
fp:
	fN = 0
	Fn1408(m, ms, fN, fN)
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
	d = AH + 2201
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
	cb = mz + 2201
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
	mw = AN + 2201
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
	AS = Fn1367(m, AR, b+196, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AS
	AT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1344(m, AT)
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
		cb = AU + 2201
		cc = fQ
		cd = fS
		goto p
	}
	fT = 0
	Fn1408(m, mE, fT, fT)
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
	d = AV + 2201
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
	to = A8 + 2201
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
	s9 = Bm + 2201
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
	hY = Bb + 2201
	goto ax
bD:
	Bf = m.G1
	m5 = Fn1378(m, f3)
	a = m.M
	if m5 != 0 {
		Q = m5
		goto by
	}
	hY = Bf + 2201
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
	aw = Fn1362(m, BH)
	a = m.M
	if aw != 0 {
		goto fS
	}
	s1 = nR + 2201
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
	d1 = Bx + 2201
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
	Bs = m.Env.PyErr_Format(m, Br, ns+98363, b+80)
	a = m.M
	hY = ns + 2201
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
		d1 = Bt + 2201
		d2 = f9
		d3 = nt
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ga = m.G1
	if cg == 1 {
		goto fZ
	}
	nu = 24710
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ga + nu
	Bu = m.G25
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bw = m.Env.PyErr_Format(m, Bv, ga+49421, b+96)
	a = m.M
	d1 = ga + 2201
	d2 = f9
	d3 = nt
	goto q
fZ:
	nu = 98896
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
		s3 = Bz + 2201
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nD
	gi = m.G1
	if by != 0 {
		goto f3
	}
	nK = 24710
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gi + nK
	BE = m.G25
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	BG = m.Env.PyErr_Format(m, BF, gi+49421, b+112)
	a = m.M
	s3 = gi + 2201
	goto bM
f2:
	BB = m.G1
	nG = 0
	BC = m.T0[gg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	BD = Fn1531(m, BC)
	a = m.M
	if !(nG <= BD) {
		s5 = BB + 2201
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
	nK = 98896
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
	hN = BM + 2201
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
	s1 = BR + 2201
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
	hN = BW + 2201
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
	hN = B1 + 2201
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
	hR = B8 + 2201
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
	ax = Fn1362(m, Ca)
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
	Fn1344(m, Cp)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = C
	Fn1344(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
	Fn1344(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
	Fn1344(m, C)
	a = m.M
	Fn1344(m, C)
	a = m.M
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn1344(m, Cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1344(m, Cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = C
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn1344(m, Cs)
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
	Fn1375(m, oO+41543, 836, oO+2201)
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
	ay = Fn1362(m, Cw)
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
	sT = E0 + 2201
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
	Fn1344(m, dw)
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
	Cj = Fn1367(m, Ci, dy, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Cj
	Fn1344(m, cn)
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
	Fn1344(m, Co)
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
	Fn1344(m, 0)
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
	gD = Fn1367(m, aW, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gD
	Fn1344(m, cp)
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
	Fn1344(m, o4)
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
	ph = Fn1362(m, CI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ph
	pi = 848
	if ph != 0 {
		goto gJ
	}
	hL = pg + 2201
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
		hL = CJ + 2201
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
	hL = CO + 2201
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
	sM = CW + 2201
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
	U = Fn1362(m, CX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	if U != 0 {
		goto gU
	}
	sz = pF + 2201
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
	Fn1344(m, CV)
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
	Fn1344(m, C4)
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
	sz = C5 + 2201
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
	aA = Fn1362(m, Dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aA
	cx = 0
	g4 = 858
	if aA != 0 {
		goto ha
	}
	bI = qr + 2201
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
	bL = Dg + 2201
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
	Db = m.Env.PyErr_Format(m, Da, pZ+98363, b+32)
	a = m.M
	bL = pZ + 2201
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
		bL = Dc + 2201
		bM = gV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	gW = m.G1
	if cr == 1 {
		goto hg
	}
	p0 = 24710
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + p0
	Dd = m.G25
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	Df = m.Env.PyErr_Format(m, De, gW+49421, b+48)
	a = m.M
	bL = gW + 2201
	bM = gV
	goto e
hg:
	p0 = 98896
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
		bL = Di + 2201
		bM = dH
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p8
	g3 = m.G1
	if bE != 0 {
		goto hk
	}
	qg = 24710
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3 + qg
	Dn = m.G25
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	Dp = m.Env.PyErr_Format(m, Do, g3+49421, b+64)
	a = m.M
	bL = g3 + 2201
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
		sF = Dk + 2201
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
	qg = 98896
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
	bI = Dv + 2201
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
	bI = DA + 2201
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
	bI = DF + 2201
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
	bI = DK + 2201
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
	bI = DR + 2201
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
	aC = Fn1362(m, DS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aC
	if aC != 0 {
		goto hG
	}
	hC = qZ + 2201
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
	Fn1344(m, dK)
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
	hC = DX + 2201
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
	D2 = Fn1367(m, D1, dN, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = D2
	Fn1344(m, cA)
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
		hC = D3 + 2201
		hD = rb
		goto cv
	}
	hi = 0
	Fn1344(m, hi)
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
	Fn1344(m, D7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rh
	dO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dO != 0 {
		goto hO
	}
	dX = rg + 2201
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
	hj = Fn1362(m, Ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hj
	ro = 0
	rp = 868
	if hj != 0 {
		goto hT
	}
	dX = rn + 2201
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
	dX = Ec + 2201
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
	Fn1344(m, hA)
	a = m.M
	Fn1344(m, hz)
	a = m.M
	ET = m.G1
	sm = ET + 2201
	sn = 0
	so = hx
	sp = hy
	goto hP
hT:
	Ee = m.G1
	rq = m.Env.PyObject_IsInstance(m, h, hj)
	a = m.M
	if rq == -1 {
		dX = Ee + 2201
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
	cB = Fn1362(m, Ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cB
	if cB != 0 {
		goto hY
	}
	hB = rv + 2201
	goto aG
hW:
	rI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rI {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = rI + 1
hZ:
	ho = 0
	Fn1344(m, ho)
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
	hB = Ek + 2201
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
	Fn1344(m, Er)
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
	hB = Es + 2201
	goto aG
h5:
	hn = 0
	Fn1344(m, hn)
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
	Fn1344(m, Ez)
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
	Fn1344(m, dS)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1344(m, dR)
	a = m.M
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rQ
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[24])))
	bH = Fn1362(m, EF)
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
	aD = Fn1362(m, EH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rL + 20833
	Eu = m.G4
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)))
	Ew = m.Env.PyErr_Format(m, Ev, rL+98539, b+16)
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
	Fn1344(m, dS)
	a = m.M
	Fn1344(m, dR)
	a = m.M
	ES = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1344(m, dW)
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
	Fn1344(m, o)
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
	d = Fs + 2201
	e = t6
	f = 779
	goto a
cU:
	t7 = Fn1378(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = t7
	Ft = m.G1
	if t7 != 0 {
		goto eL
	}
	d = Ft + 2201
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
	d = FB + 2201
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
	jt = FG + 2201
	goto R
cY:
	FK = m.G1
	ur = Fn1378(m, il)
	a = m.M
	if ur != 0 {
		Y = ur
		goto S
	}
	jt = FK + 2201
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
	aH = Fn1362(m, Gi)
	a = m.M
	if aH != 0 {
		goto iQ
	}
	wz = vg + 2201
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
	ey = F6 + 2201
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
	F1 = m.Env.PyErr_Format(m, F0, uR+98363, b+144)
	a = m.M
	jt = uR + 2201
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
		ey = F2 + 2201
		ez = uS
		eA = it
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	iu = m.G1
	if cL == 1 {
		goto iX
	}
	uT = 24710
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iu + uT
	F3 = m.G25
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	F5 = m.Env.PyErr_Format(m, F4, iu+49421, b+160)
	a = m.M
	ey = iu + 2201
	ez = uS
	eA = it
	goto m
iX:
	uT = 98896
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
		jr = F9 + 2201
		js = ek
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u3
	iA = m.G1
	if bO != 0 {
		goto i1
	}
	va = 24710
i2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iA + va
	Gf = m.G25
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)))
	Gh = m.Env.PyErr_Format(m, Gg, iA+49421, b+176)
	a = m.M
	jr = iA + 2201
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
		jr = Gb + 2201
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
	va = 98896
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
	jk = Gn + 2201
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
	wz = Gs + 2201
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
	jk = Gx + 2201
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
	jk = GC + 2201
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
	jn = GK + 2201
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
	aJ = Fn1362(m, GL)
	a = m.M
	if aJ != 0 {
		goto jl
	}
	vM = 0
	jg = vL + 2201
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
	Fn1344(m, GJ)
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
	jg = GQ + 2201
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
	aK = Fn1367(m, a7, ep, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aK
	GV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1344(m, GV)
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
		jg = GW + 2201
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
	cP = Fn1362(m, G7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	v6 = 793
	if cP != 0 {
		goto jv
	}
	jd = v5 + 2201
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
	jd = G3 + 2201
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
	Fn1344(m, ja)
	a = m.M
	Fn1344(m, jc)
	a = m.M
	Hu = m.G1
	wv = Hu + 2201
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
	iW = Fn1367(m, Hb, er, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iW
	Fn1344(m, cR)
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
		jd = Hc + 2201
		je = v6
		jf = wd
		goto dk
	}
	cS = 0
	Fn1344(m, cS)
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
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = we + 20833
		He = m.G4
		Hf = *(*int32)(unsafe.Add(a, uint32(He)))
		Hg = m.Env.PyErr_Format(m, Hf, we+98539, b+128)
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
	Fn1344(m, Hj)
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
	Fn1344(m, eu)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn1344(m, ev)
	a = m.M
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i2
	Hn = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[28])))
	aL = Fn1362(m, Ho)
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
	Hr = Fn1367(m, cT, wn, wm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Hr
	Fn1344(m, i5)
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
	Fn1344(m, eu)
	a = m.M
	Fn1344(m, ev)
	a = m.M
	Fn1344(m, bQ)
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
	wP = Fn1378(m, jA)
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
	wU = Fn1378(m, jB)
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
	cY = Fn1367(m, cX, w4, w3)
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
	HN = Fn1367(m, cZ, xh, xf)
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
	Fn1344(m, xp)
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
		bT = HT + 2201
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
		bT = HU + 2201
		bU = a8
		bV = a9
		bW = ba
		bX = eL
		goto f
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	HV = m.G1
	bT = HV + 2201
	bU = a8
	bV = a9
	bW = ba
	bX = eL
	goto f
}
func Fn2023(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn9426(m *base.Module, l0 int32) int32 {
	a := m.M
	var Al, b, Am, jh, An, Ao, Ap, ji, jj, f1, gJ, jk, jl, jm, jn, jo int32
	var jp, gK, Aq, Ar, As, At, gL, jq, gM, jr, Au, js, gN, Av, jt, Aw int32
	var ju, jv, jw, jx, jy, jz, jA, gO, aL, eB, jB, jC, gP, Ax, Ay, do int32
	var f2, bV, Az, AA, jD, jE, AB, jF, jG, gQ, eC, AC, AD, gR, f3, gS int32
	var gT, f4, f5, gU, gV, f6, gW, AE, AF, jH, jI, f7, AG, f8, jJ, jK int32
	var AH, jL, jM, gX, f9, jN, jO, jP, gY, gZ, jQ, jR, jS, jT, jU, g0 int32
	var jV, AI, AJ, AK, jW, jX, AL, jY, AM, jZ, AN, eD, eE, j0, j1, j2 int32
	var j3, j4, AO, j5, AP, AQ, AR, j6, eF, j7, j8, j9, ka, AS, AT, kb int32
	var AU, AV, g1, AW, kc, AX, AY, AZ, g2, A0, A1, A2, A3, g3, A4, A5 int32
	var kd, A6, A7, A8, A9, Ba, Bb, Bc, Bd, a9, Be, ke, Bf, Bg, bW, kf int32
	var Bh, kg, dp, kh, Bi, Bj, Bk, ki, kj, kk, kl, km, Bl, Bm, bX, kn int32
	var Bn, ko, dq, kp, Bo, Bp, Bq, kq, kr, ks, kt, ku, Br, Bs, bY, kv int32
	var Bt, Bu, dr, kw, kx, Bv, Bw, Bx, ky, kz, kA, kB, g4, g5, By, kC int32
	var Bz, d, kD, eG, kE, BA, BB, BC, BD, bi, BE, BF, g6, kF, BG, BH int32
	var BI, kG, BJ, BK, kH, kI, kJ, kK, g7, g8, eH, BL, BM, BN, BO, ds int32
	var BP, g9, BQ, BR, bZ, kL, kM, BS, BT, BU, kN, BV, BW, kO, kP, kQ int32
	var kR, ha, hb, eI, BX, BY, BZ, B0, dt, B1, hc, B2, B3, b0, kS, kT int32
	var B4, B5, B6, kU, B7, B8, kV, kW, kX, kY, hd, he, eJ, B9, Ca, Cb int32
	var Cc, du, Cd, hf, Ce, Cf, b1, kZ, k0, Cg, Ch, Ci, k1, Cj, Ck, k2 int32
	var k3, k4, k5, hg, hh, eK, Cl, Cm, Cn, Co, dv, Cp, hi, Cq, Cr, b2 int32
	var k6, k7, Cs, Ct, Cu, k8, Cv, Cw, k9, la, lb, lc, ld, hj, eL, Cx int32
	var Cy, Cz, CA, br, CB, CC, CD, CE, le, CF, CG, lf, lg, lh, li, lj int32
	var hk, eM, CH, CI, CJ, CK, bs, CL, CM, CN, CO, lk, CP, CQ, ll, lm int32
	var ln, lo, lp, hl, eN, CR, CS, CT, CU, bt, CV, CW, CX, CY, lq, CZ int32
	var C0, lr, ls, lt, lu, lv, C1, C2, lw, C3, b3, C4, lx, ly, C5, C6 int32
	var C7, lz, lA, lB, lC, hm, hn, C8, lD, C9, k, lE, eO, lF, Da, Db int32
	var Dc, Dd, bj, De, Df, ho, lG, Dg, Dh, Di, lH, Dj, Dk, lI, lJ, lK int32
	var lL, hp, hq, eP, Dl, Dm, Dn, Do, dw, Dp, hr, Dq, Dr, b4, lM, lN int32
	var Ds, Dt, Du, lO, Dv, Dw, lP, lQ, lR, lS, hs, ht, eQ, Dx, Dy, Dz int32
	var DA, dx, DB, hu, DC, DD, b5, lT, lU, DE, DF, DG, lV, DH, DI, lW int32
	var lX, lY, lZ, l1, hv, eR, DJ, DK, DL, DM, bu, DN, DO, DP, DQ, l2 int32
	var DR, DS, l3, l4, l5, l6, l7, hw, eS, DT, DU, DV, DW, bv, DX, DY int32
	var DZ, D0, l8, D1, D2, l9, ma, mb, mc, md, hx, eT, D3, D4, D5, D6 int32
	var bw, D7, D8, D9, Ea, me, Eb, Ec, mf, mg, mh, mi, mj, Ed, Ee, mk int32
	var Ef, b6, Eg, hy, ml, Eh, Ei, Ej, mm, mn, mo, mp, Ek, aj, mq, ga int32
	var v, mr, ms, mt, G, hz, hA, mu, El, Em, g, mv, En, Eo, mw, mx int32
	var eU, Ep, Eq, Er, Es, b7, Et, my, Eu, Ev, Ew, mz, mA, mB, eV, Ex int32
	var Ey, Ez, EA, bx, EB, EC, ED, EE, mC, EF, EG, mD, mE, mF, mG, mH int32
	var hB, eW, EH, EI, EJ, EK, dy, EL, hC, EM, EN, b8, mI, mJ, EO, EP int32
	var EQ, mK, ER, ES, mL, mM, mN, mO, mP, hD, eX, ET, EU, EV, EW, dz int32
	var EX, hE, EY, EZ, b9, mQ, mR, E0, E1, E2, mS, E3, E4, mT, mU, mV int32
	var mW, mX, eY, E5, E6, E7, E8, by, E9, Fa, Fb, Fc, mY, Fd, Fe, mZ int32
	var m0, m1, m2, eZ, Ff, Fg, Fh, Fi, ca, Fj, cb, m3, m4, Fk, Fl, Fm int32
	var m5, Fn, Fo, m6, m7, m8, m9, na, hF, e0, Fp, Fq, Fr, Fs, bz, Ft int32
	var Fu, Fv, Fw, nb, Fx, Fy, nc, nd, ne, nf, ng, Fz, FA, cc, FB, nh int32
	var ni, FC, FD, FE, nj, nk, nl, nm, nn, no, np, nq, nr, e1, FF, FG int32
	var FH, FI, cd, FJ, ns, FK, FL, FM, nt, nu, nv, hG, FN, nw, FO, J int32
	var FP, FQ, FR, nx, FS, FT, FU, FV, ny, gb, hH, FW, FX, bA, FY, nz int32
	var FZ, nA, F0, F1, dA, hI, nB, nC, hJ, F2, F3, ce, nD, nE, F4, F5 int32
	var F6, nF, F7, F8, nG, nH, nI, nJ, e2, F9, Ga, Gb, Gc, cf, Gd, cg int32
	var nK, nL, Ge, Gf, Gg, nM, Gh, Gi, nN, nO, nP, nQ, nR, Gj, Gk, Gl int32
	var ch, Gm, nS, nT, Gn, Go, Gp, nU, nV, nW, nX, Gq, Gr, dB, ak, nY int32
	var nZ, n0, gc, aG, n1, n2, n3, aX, hK, n4, n5, Gs, aM, n6, Gt, Gu int32
	var n7, n8, Gv, Gw, n9, oa, ob, Gx, Gy, oc, hL, Gz, GA, ci, GB, od int32
	var oe, GC, GD, GE, of, og, oh, oi, oj, ok, ol, om, on, gd, GF, oo int32
	var GG, GH, E, hM, op, aV, GI, GJ, GK, oq, GL, GM, GN, GO, or, ge int32
	var GP, GQ, bB, GR, os, GS, ot, GT, GU, dC, ou, ov, hN, GV, GW, cj int32
	var ow, ox, GX, GY, GZ, oy, G4, Ha, oz, oA, oB, oC, e3, Hb, Hc, Hd int32
	var He, ck, Hf, cl, oD, oE, oF, Hg, Hh, Hi, oG, Hj, Hk, oH, oI, oJ int32
	var oK, oL, e4, Hl, Hm, Hn, Ho, bk, oM, Hp, Hq, Hr, Hs, Ht, oN, Hu int32
	var Hv, oO, oP, oQ, oR, oS, oT, oU, oV, hO, e5, Hw, Hx, Hy, Hz, dD int32
	var HA, hP, HB, HC, cm, oW, oX, HD, HE, HF, oY, HG, HH, oZ, o0, o1 int32
	var o2, o3, HI, HJ, HK, bC, HL, o4, o5, o6, o7, HM, HN, HO, o8, o9 int32
	var pa, pb, HP, HQ, dE, pc, pd, al, pe, pf, pg, aH, ph, pi, pj, aY int32
	var pk, pl, pm, HR, aN, pn, HS, HT, po, pp, HU, HV, pq, pr, ps, HW int32
	var HX, pt, hQ, pu, HY, HZ, cn, H0, pv, pw, H1, H2, H3, px, py, pz int32
	var pA, pB, pC, pD, pE, hR, hS, H4, pF, H5, h, O, H6, H7, H8, pG int32
	var H9, Ia, Ib, Ic, pH, hT, pI, e6, Id, Ie, If, Ig, dF, Ih, hU, Ii int32
	var Ij, co, pJ, pK, Ik, Il, Im, pL, In, Io, pM, pN, pO, pP, e7, Ip int32
	var Iq, Ir, Is, cp, It, cq, pQ, pR, Iu, Iv, Iw, pS, Ix, Iy, pT, pU int32
	var pV, pW, pX, hV, e8, Iz, IA, IB, IC, bl, ID, IE, IF, IG, IH, pY int32
	var II, IJ, pZ, p0, p1, p2, hW, hX, e9, IK, IL, IM, IN, dG, IO, hY int32
	var IP, IQ, cr, p3, p4, IR, IS, IT, p5, IU, IV, p6, p7, p8, p9, hZ int32
	var h0, fa, IW, IX, IY, IZ, dH, I0, h1, I1, I2, cs, qa, qb, I3, I4 int32
	var I5, qc, I6, I7, qd, qe, qf, qg, qh, I8, I9, Ja, bD, Jb, qi, qj int32
	var qk, ql, Jc, Jd, Je, qm, qn, qo, qp, Jf, Jg, dI, h2, qq, am, qr int32
	var qs, qt, aI, h3, qu, qv, qw, aZ, h4, qx, qy, Jh, aO, qz, Ji, Jj int32
	var qA, qB, Jk, Jl, qC, qD, qE, Jm, Jn, qF, h5, qG, Jo, Jp, ct, Jq int32
	var qH, qI, Jr, Js, Jt, qJ, qK, qL, qM, qN, qO, qP, qQ, Ju, Jv, dJ int32
	var qR, qS, an, qT, qU, qV, aJ, qW, qX, fb, a0, h6, qY, qZ, Jw, aP int32
	var q0, Jx, Jy, q1, q2, h7, fc, Jz, JA, JB, JC, dK, JD, h8, JE, JF int32
	var cu, q3, q4, JG, JH, JI, q5, JJ, JK, q6, q7, q8, q9, JL, JM, cv int32
	var JN, ra, rb, JO, JP, JQ, rc, rd, re, rf, rg, rh, ri, rj, JR, JS int32
	var dL, rk, h9, ao, rl, rm, rn, aK, ro, rp, a1, gf, ia, rq, rr, JT int32
	var aQ, rs, JU, JV, rt, ru, JW, JX, rv, rw, rx, JY, JZ, ry, ib, J0 int32
	var J1, cw, J2, rz, rA, J3, J4, J5, rB, rC, rD, rE, rF, rG, rH, rI int32
	var ic, id, J6, rJ, J7, i, ad, J8, J9, rK, rL, rM, Ka, Kb, rN, gg int32
	var gh, Kc, Kd, bE, Ke, rO, Kf, rP, Kg, Kh, dM, rQ, rR, rS, ie, Ki int32
	var Kj, cx, rT, rU, Kk, Kl, Km, rV, Kn, Ko, rW, rX, rY, rZ, r0, ig int32
	var r1, fd, Kp, Kq, Kr, Ks, cy, Kt, cz, r2, r3, Ku, Kv, Kw, r4, Kx int32
	var Ky, r5, r6, r7, r8, r9, sa, ih, fe, Kz, KA, KB, KC, bm, KD, KE int32
	var KF, KG, KH, sb, KI, KJ, sc, sd, se, sf, ii, ij, ff, KK, KL, KM int32
	var KN, dN, KO, ik, KP, KQ, cA, sg, sh, KR, KS, KT, si, KU, KV, sj int32
	var sk, sl, sm, il, im, fg, KW, KX, KY, KZ, dO, K0, in, K1, K2, cB int32
	var sn, so, K3, K4, K5, sp, K6, K7, sq, sr, ss, st, io, ip, fh, K8 int32
	var K9, La, Lb, dP, Lc, iq, Ld, Le, cC, su, sv, Lf, Lg, Lh, sw, Li int32
	var Lj, sx, sy, sz, sA, sB, Lk, Ll, Lm, bF, sC, Ln, sD, sE, sF, sG int32
	var Lo, Lp, Lq, sH, sI, sJ, sK, ir, is, Lr, sL, Ls, F, sM, ay, it int32
	var Lt, Lu, sN, sO, sP, Lv, Lw, sQ, iu, fi, Lx, Ly, Lz, LA, cD, LB int32
	var cE, sR, sS, LC, LD, LE, sT, LF, LG, sU, sV, sW, sX, sY, fj, LH int32
	var LI, LJ, LK, bn, LL, LM, LN, LO, LP, sZ, LQ, LR, s0, s1, s2, s3 int32
	var iv, fk, LS, LT, LU, LV, dQ, LW, iw, LX, LY, cF, s4, s5, LZ, L0 int32
	var L3, s6, L5, L7, s7, s8, s9, ta, tb, Ma, Mb, Mc, bG, Md, tc, td int32
	var te, tf, Me, Mf, Mg, tg, th, ti, tj, Mh, Mi, dR, ap, tk, tl, tm int32
	var gi, w, tn, to, tp, I, tq, tr, ts, Mj, j, tt, Mk, Ml, tu, tv int32
	var tw, P, tx, ix, Mm, Mn, bH, Mo, ty, Mp, tz, Mq, Mr, dS, tA, tB int32
	var iy, Ms, Mt, cG, tC, tD, Mu, Mv, Mw, tE, Mx, My, tF, tG, tH, tI int32
	var tJ, fl, Mz, MA, MB, MC, bo, MD, ME, MF, MG, MH, tK, MI, MJ, tL int32
	var tM, tN, tO, tP, iz, fm, MK, ML, MM, MN, dT, MO, iA, MP, MQ, cH int32
	var tQ, tR, MR, MS, MT, tS, MU, MV, tT, tU, tV, tW, tX, iB, fn, MW int32
	var MX, MY, MZ, dU, M0, iC, M1, M2, cI, tY, tZ, M3, M4, M5, t0, M6 int32
	var M7, t1, t2, t3, t4, t5, iD, fo, M8, M9, Na, Nb, dV, Nc, iE, Nd int32
	var Ne, cJ, t6, t7, Nf, Ng, Nh, t8, Ni, Nj, t9, ua, ub, uc, Nk, Nl int32
	var bI, Nm, ud, ue, uf, ug, Nn, No, Np, uh, ui, uj, uk, ul, um, un int32
	var uo, Nq, Nr, dW, aq, up, uq, ur, us, af, ut, uu, uv, az, uw, ux int32
	var uy, Ns, N, uz, uA, Nt, Nu, uB, uC, iF, a2, Nv, Nw, bJ, Nx, uD int32
	var Ny, uE, Nz, NA, dX, uF, uG, uH, uI, NB, NC, cK, uJ, uK, ND, NE int32
	var NF, uL, NG, NH, uM, uN, uO, fp, NI, NJ, NK, NL, bp, NM, NN, NO int32
	var NP, NQ, uP, NR, NS, uQ, uR, uS, fq, uT, NT, NU, NV, NW, dY, NX int32
	var uU, NY, NZ, cL, uV, uW, N0, N1, N2, uX, N3, N4, uY, uZ, u0, N5 int32
	var N6, bK, dZ, d0, d1, d2, d3, u1, N7, u2, u3, u4, u5, N8, N9, Oa int32
	var u6, u7, u8, u9, va, vb, vc, vd, iG, iH, Ob, ve, Oc, r, iI, vf int32
	var ae, Od, Oe, vg, vh, vi, Of, Og, vj, gj, Oh, Oi, bL, Oj, vk, Ok int32
	var vl, Ol, Om, d4, vm, vn, vo, iJ, On, Oo, cM, vp, vq, Op, Oq, Or int32
	var vr, Os, Ot, vs, vt, vu, vv, fr, Ou, Ov, Ow, Ox, cN, Oy, cO, vw int32
	var vx, Oz, OA, OB, vy, OC, OD, vz, vA, vB, vC, vD, vE, fs, OE, OF int32
	var OG, OH, bq, OI, OJ, OK, OL, OM, vF, ON, OO, vG, vH, vI, vJ, vK int32
	var iK, ft, OP, OQ, OR, OS, d5, OT, iL, OU, OV, cP, vL, vM, OW, OX int32
	var OY, vN, OZ, O0, vO, vP, vQ, vR, vS, vT, O1, O2, O3, bM, O4, vU int32
	var vV, vW, vX, O5, O6, O7, iM, vY, vZ, v0, v1, v2, iN, O8, v3, O9 int32
	var K, Pa, Pb, v4, v5, v6, Pc, Pd, v7, iO, Pe, Pf, bN, Pg, v8, Ph int32
	var v9, Pi, Pj, d6, wa, wb, iP, Pk, Pl, cQ, wc, wd, we, Pm, Pn, Po int32
	var wf, Pp, Pq, wg, wh, iQ, wi, wj, iR, wk, fu, Pr, Ps, Pt, Pu, cR int32
	var Pv, cS, iS, wl, wm, Pw, Px, Py, wn, Pz, PA, wo, wp, wq, wr, ws int32
	var PB, PC, PD, cT, PE, wt, wu, PF, PG, PH, wv, ww, wx, wy, wz, iT int32
	var PI, wA, PJ, L, PK, PL, wB, wC, wD, PM, PN, wE, gk, iU, PO, PP int32
	var bO, PQ, wF, PR, wG, PS, PT, d7, wH, wI, iV, PU, PV, cU, wJ, wK int32
	var PW, PX, PY, wL, PZ, P0, wM, wN, wO, wP, fv, P1, P2, P3, P4, cV int32
	var P5, cW, wQ, wR, P6, P7, P8, wS, P9, Qa, wT, wU, wV, wW, wX, Qb int32
	var Qc, Qd, cX, Qe, wY, wZ, Qf, Qg, Qh, w0, w1, w2, w3, c, Qi, Qj int32
	var d8, w4, Q, Qk, Ql, Qm, w5, w6, Qn, Qo, d9, w7, Qp, Qq, Qr, w8 int32
	var w9, Qs, Qt, ea, xa, Qu, Qv, Qw, xb, xc, Qx, Qy, eb, xd, Qz, QA int32
	var QB, xe, xf, QC, QD, ec, xg, QE, QF, QG, xh, xi, QH, QI, ed, xj int32
	var QJ, QK, QL, xk, xl, QM, QN, ee, xm, QO, QP, QQ, xn, xo, QR, QS int32
	var ef, xp, QT, QU, QV, xq, xr, QW, QX, eg, xs, QY, QZ, Q0, xt, xu int32
	var Q1, Q2, eh, xv, Q3, Q4, Q5, xw, xx, Q6, Q7, ei, xy, Q8, Q9, Ra int32
	var xz, xA, Rb, Rc, ej, xB, Rd, Re, Rf, xC, xD, Rg, Rh, ek, xE, Ri int32
	var Rj, Rk, xF, xG, Rl, Rm, el, xH, Rn, Ro, Rp, xI, xJ, Rq, Rr, em int32
	var xK, Rs, Rt, Ru, xL, xM, Rv, Rw, en, xN, Rx, Ry, Rz, xO, xP, RA int32
	var RB, eo, xQ, RC, RD, RE, xR, xS, RF, RG, ep, xT, RH, RI, RJ, xU int32
	var xV, RK, RL, eq, xW, RM, RN, RO, xX, xY, RP, RQ, er, xZ, RR, RS int32
	var RT, x0, x1, RU, RV, es, x2, RW, RX, RY, x3, x4, RZ, R0, et, x5 int32
	var R1, R2, R3, x6, x7, x8, x9, R4, R5, R6, ya, yb, yc, gl, R7, yd int32
	var R8, R9, H, fw, Sa, Sb, Sc, Sd, aW, Se, fx, Sf, Sg, ye, Sh, Si int32
	var yf, Sj, Sk, Sl, yg, Sm, Sn, So, Sp, Sq, yh, Sr, Ss, yi, yj, yk int32
	var yl, ym, fy, St, Su, Sv, Sw, bP, Sx, Sy, Sz, SA, yn, SB, SC, yo int32
	var yp, yq, yr, ys, fz, SD, SE, SF, SG, bQ, SH, SI, SJ, SK, yt, SL int32
	var SM, yu, yv, yw, yx, yy, fA, SN, SO, SP, SQ, bR, SR, SS, ST, SU int32
	var yz, SV, SW, yA, yB, yC, yD, yE, SX, SY, SZ, cY, S0, yF, yG, S1 int32
	var S2, S3, yH, yI, yJ, yK, eu, yL, yM, S4, S5, S6, yN, yO, gm, U int32
	var V, W, X, gn, yP, fB, fC, fD, fE, yQ, yR, yS, yT, yU, yV, a3 int32
	var a4, a5, a6, a7, a8, yW, yX, yY, bS, bT, yZ, y0, y1, cZ, c0, c1 int32
	var c2, y2, iW, iX, iY, iZ, i0, y3, i1, i2, i3, i4, y4, y5, y6, y7 int32
	var y8, gp, gq, gr, gs, gt, y9, i5, i6, i7, za, i8, i9, ja, zb, ag int32
	var ah, ai, zc, zd, ze, zf, zg, jb, gu, gv, gw, gx, gy, gz, aR, aS int32
	var aT, aU, zh, fF, fG, fH, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr int32
	var zs, zt, zu, zv, zw, zx, zy, zz, s, t, u, zA, c3, c4, c5, c6 int32
	var c7, zB, zC, zD, zE, zF, c8, c9, da, db, dc, Y, Z, aa, ab, ac int32
	var aA, aB, aC, aD, aE, aF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP int32
	var zQ, zR, zS, gA, gB, gC, gD, fI, fJ, R, S, T, zT, l, n, o int32
	var p, q, zU, x, y, z, A, B, C, D, dd, bU, de, df, dg, dh int32
	var di, dj, zV, zW, jc, ba, bb, bc, bd, be, bf, bg, bh, zX, zY, fK int32
	var fL, fM, fN, fO, fP, fQ, ar, as, at, au, av, aw, ax, zZ, z0, fR int32
	var fS, fT, fU, fV, fW, ev, ew, ex, ey, ez, eA, z1, z2, fX, fY, fZ int32
	var dk, f0, z3, z4, gE, gF, gG, gH, z5, z6, dl, dm, dn, z7, z8, z9 int32
	var Aa, Ab, S7, S8, S9, jd, je, Ac, Ad, Ae, Af, e, f, Ta, Ag, Tb int32
	var Tc, jf, Ah, gI, Td, Ai, Aj, Te, Tf, Tg, Th, Ti, Tj, Ak, jg int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Au, BE, BP, B1, Cd, Cp, CB, CL, CV, C4, De, Dp, DB, DN, DX, D7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Eg, Et, EB, EL, EX, E9, Fj, Ft, FB, FJ, Gd, Gm, GB, Hf, Hp, Hq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HA, HL, H0, Ih, It, ID, IE, IO, I0, Jb, Jq, JD, JN, J2, Kt, KD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = KE, KO, K0, Lc, Ln, LB, LL, LM, LW, Md, MD, ME, MO, M0, Nc, Nm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NM, NN, NX, N7, Oy, OI, OJ, OT, O4, Pv, PE, P5, Qe, Se, Sx, SH
	_, _ = SR, S0
	Al = m.G0
	b = Al - 256
	m.G0 = b
	Am = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[29])))
	if jh == 0 {
		goto d4
	}
	if jh != l0 {
		goto d5
	}
	jg = 0
O:
	m.G0 = b + 256
	return jg
d4:
	ji = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ji {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ji + 1
d6:
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[29]))) = l0
	f1 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[30]))) = f1
	gJ = 0
	if f1 != 0 {
		goto d7
	}
	e = 1
	f = gJ
a:
	Ta = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[29])))
	if Ag == 0 {
		goto d8
	}
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[30])))
	if f^1|base.B2i32(Tc == 0) != 0 {
		gI = Ag
		goto d9
	}
	jf = m.G1
	Fn9448(m, jf+201, e, jf+741)
	a = m.M
	Ah = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[29])))
	if Ah == 0 {
		goto n
	}
	gI = Ah
d9:
	Td = m.G1
	*(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[29]))) = 0
	Ai = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Ai {
		goto n
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Aj
	if Aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
n:
	Ti = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[29])))
	if Tj != 0 {
		goto ea
	}
	Ak = -1
eb:
	jg = Ak
	goto O
d5:
	An = m.G1
	Ao = m.G6
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	m.Env.PyErr_SetString(m, Ap, An+92979)
	a = m.M
	jg = -1
	goto O
d7:
	jk = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < jk {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = jk + 1
ec:
	jl = m.G1
	jm = m.Env.PyImport_AddModuleRef(m, jl+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[31]))) = jm
	if jm == 0 {
		e = 1
		f = gJ
		goto a
	}
	jn = m.G1
	jo = m.Env.PyImport_AddModuleRef(m, jn+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[32]))) = jo
	if jo == 0 {
		e = 1
		f = gJ
		goto a
	}
	jp = 0
	gK = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[29])))
	Ar = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[31])))
	As = m.Env.PyObject_SetAttrString(m, Aq, gK+83040, Ar)
	a = m.M
	if !(jp <= As) {
		e = 1
		f = jp
		goto a
	}
	At = m.G7
	gL = *(*int32)(unsafe.Add(a, uint32(At)))
	if gL&-65536 == 51314688 {
		goto ed
	}
	jq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gL) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gL)>>(uint(jq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gM + 206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gM + 50801
	jr = b + 48
	Au = m.Env.PyOS_snprintf(m, jr, int32(200), gM+74492, b+jq)
	a = m.M
	js = 1
	gN = 0
	Av = m.Env.PyErr_WarnEx(m, gN, jr, js)
	a = m.M
	if Av < gN {
		e = js
		f = gN
		goto a
	}
ed:
	jt = 0
	Aw = m.G1
	ju = m.Env.PyTuple_New(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[33]))) = ju
	if ju == 0 {
		e = 1
		f = jt
		goto a
	}
	jv = 0
	jw = m.G1
	jx = m.Env.PyBytes_FromStringAndSize(m, jw+98896, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[34]))) = jx
	if jx == 0 {
		e = 1
		f = jv
		goto a
	}
	jy = 0
	jz = m.G1
	jA = m.Env.PyUnicode_FromStringAndSize(m, jz+98896, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[35]))) = jA
	if jA == 0 {
		e = 1
		f = jy
		goto a
	}
	gO = 0
	aL = m.Env.PyBytes_FromStringAndSize(m, gO, int32(8114))
	a = m.M
	if aL == gO {
		e = 1
		f = gO
		goto a
	}
	eB = aL + 16
	jB = 0
	jC = jB
	gP = jB
ee:
	Ax = m.G1
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(Ax+577888+gP))))
	do = jC
	f2 = Ay | 65280
	bV = gP + 1
ef:
	if f2&1 == 0 {
		goto eg
	}
	Az = m.G1
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(Az+577888+bV))))
	*(*uint8)(unsafe.Add(a, uint32(eB+do))) = uint8(AA)
	jD = 1
	f4 = do + jD
	f5 = bV + jD
eh:
	if 8114 <= uint32(f4) {
		goto ei
	}
	if f2&512 == 0 {
		jC = f4
		gP = f5
		goto ee
	}
	do = f4
	f2 = int32(uint32(f2) >> 1)
	bV = f5
	goto ef
ei:
	if f5 != 5054 {
		goto ej
	}
	gU = 0
	gV = gU
	f6 = gU
	gW = gU
ek:
	AE = m.G1
	AF = int32(*(*uint16)(unsafe.Add(a, uint32(AE+576560+f6))))
	jH = AF & 2047
	jI = 0
	f7 = m.Env.PyUnicode_DecodeUTF8(m, eB+gV, jH, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	if f7 == jI {
		f8 = f7
		goto P
	}
	if uint32(gW) < 44 {
		f8 = f7
		goto P
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	AG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f8 = AG
P:
	if f8 != 0 {
		goto el
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jJ {
		goto Q
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jK
	if jK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	e = 1
	f = 0
	goto a
eg:
	jE = bV + 2
	AB = m.G1
	jF = AB + 577888 + bV
	jG = int32(*(*int8)(unsafe.Add(a, uint32(jF))))
	gQ = jG & 255
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(jF+1))))
	if jG <= -1 {
		goto em
	}
	gR = jE
	f3 = eC
	gS = gQ
R:
	gT = f3 + 3
	if gT == 0 {
		goto en
	}
	base.MemoryCopy(m, eB+do, eB+(do-(gS+f3))+-3, gT)
en:
	f4 = gT + do
	f5 = gR
	goto eh
em:
	if !(base.I32_extend8_s(eC) < 0) {
		gR = jE
		f3 = eC & 31
		gS = eC<<2&384 + gQ
		goto R
	}
	AC = m.G1
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(AC+577888+bV+2))))
	gR = bV + 3
	f3 = AD
	gS = eC<<7&16256 + gQ
	goto R
S:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	e = Ae
	f = Af
	goto a
ej:
	S7 = m.G1
	S8 = m.G6
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)))
	m.Env.PyErr_SetString(m, S9, S7+73750)
	a = m.M
	jd = 0
	je = 1
	Ac = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Ac {
		e = je
		f = jd
		goto a
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ad
	if Ad != 0 {
		e = je
		f = jd
		goto a
	}
	Ae = je
	Af = jd
	goto S
eo:
	gX = jL
	f9 = -164
ep:
	jN = m.G1
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(jN+577712+f9+164))))
	jP = m.Env.PyBytes_FromStringAndSize(m, eB+gX, jO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jN+850100+f9+1664))) = jP
	if jP != 0 {
		goto eq
	}
	gY = 0
	gZ = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jQ {
		e = gZ
		f = gY
		goto a
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jR
	if jR == 0 {
		Ae = gZ
		Af = gY
		goto S
	}
	e = gZ
	f = gY
	goto a
el:
	AH = m.G1
	*(*int32)(unsafe.Add(a, uint32(AH+850100+f6+356))) = f8
	jL = gV + jH
	jM = gW + 1
	if jM != 286 {
		gV = jL
		f6 = f6 + 4
		gW = jM
		goto ek
	}
	goto eo
er:
	jT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jT {
		goto T
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jU
	if jU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
T:
	g0 = 356
es:
	jV = 0
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI+850100+g0)))
	AK = m.Env.PyObject_Hash(m, AJ)
	a = m.M
	if AK == -1 {
		goto et
	}
	jW = g0 + 4
	if jW == 1664 {
		goto eu
	}
	g0 = jW
	goto es
eq:
	jS = f9 + 4
	if jS != 0 {
		gX = gX + jO
		f9 = jS
		goto ep
	}
	goto er
eu:
	jX = 1
	AL = m.G1
	jY = m.Env.PyLong_FromLong(m, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[36]))) = jY
	if jY == 0 {
		e = jX
		f = jV
		goto a
	}
	AM = m.Env.PyErr_Occurred(m)
	a = m.M
	if AM != 0 {
		goto k
	}
	jZ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if jZ == 0 {
		goto y
	}
	AN = m.G1
	eD = m.Env.PyUnicode_FromStringAndSize(m, AN+89535, int32(9))
	a = m.M
	if eD == 0 {
		goto y
	}
	eE = m.Env.PyObject_GetItem(m, jZ, eD)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < j0 {
		goto U
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = j1
	if j1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
U:
	if eE == 0 {
		goto y
	}
	j2 = m.Env.PyObject_IsTrue(m, eE)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < j3 {
		goto V
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = j4
	if j4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
V:
	if j2 == -1 {
		goto y
	}
	AO = m.G1
	*(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[37]))) = j2
ev:
	AR = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = AR
	j6 = 1
	eF = m.Env.PyTuple_Pack(m, j6, b)
	a = m.M
	if eF == 0 {
		goto ew
	}
	j7 = m.G1
	j8 = Fn9427(m, 0, j7+759968, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[38]))) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < j9 {
		kb = j8
		goto ex
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = ka
	if ka != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
ey:
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[38])))
	kb = AT
ex:
	if kb != 0 {
		goto W
	}
ew:
	AU = m.Env.PyErr_Occurred(m)
	a = m.M
	if AU == 0 {
		goto W
	}
	e = j6
	f = 1
	goto a
et:
	e = 1
	f = jV
	goto a
k:
	Ab = 1
	e = Ab
	f = Ab
	goto a
y:
	j5 = 1
	AP = m.G1
	*(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[37]))) = j5
	AQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if AQ == 0 {
		goto ev
	}
	e = j5
	f = 1
	goto a
W:
	AV = m.Env.PyErr_Occurred(m)
	a = m.M
	if AV != 0 {
		goto k
	}
	g1 = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[38])))
	kc = Fn9427(m, AW, g1+760056, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[39]))) = kc
	if kc != 0 {
		goto ez
	}
	AX = m.Env.PyErr_Occurred(m)
	a = m.M
	if AX != 0 {
		goto k
	}
ez:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[40])))
	if AZ == 0 {
		goto eA
	}
	g2 = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[29])))
	A1 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[41])))
	A2 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[42])))
	A3 = m.Env.PyObject_SetAttr(m, A0, A1, A2)
	a = m.M
	if A3 < 0 {
		goto k
	}
eA:
	g3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if g3 == 0 {
		goto k
	}
	A4 = m.G1
	A5 = m.Env.PyDict_GetItemString(m, g3, A4+206)
	a = m.M
	if A5 != 0 {
		goto eB
	}
	kd = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[29])))
	A7 = m.Env.PyDict_SetItemString(m, g3, kd+206, A6)
	a = m.M
	if A7 < 0 {
		goto k
	}
eB:
	A8 = Fn9428(m)
	a = m.M
	if A8 < 0 {
		goto k
	}
	A9 = Fn9429(m)
	a = m.M
	if A9 < 0 {
		goto k
	}
	Ba = Fn9430(m)
	a = m.M
	if Ba < 0 {
		goto k
	}
	Bb = Fn9431(m)
	a = m.M
	if Bb < 0 {
		goto k
	}
	Bc = Fn9432(m)
	a = m.M
	if Bc < 0 {
		goto k
	}
	Bd = Fn9433(m)
	a = m.M
	if Bd < 0 {
		goto k
	}
	a9 = 1
	Be = Fn9434(m)
	a = m.M
	if !(0 <= Be) {
		e = 1
		f = a9
		goto a
	}
	ke = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bf
	Bg = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[44])))
	bW = Fn9435(m, Bg, b+48)
	a = m.M
	if bW == 0 {
		e = 6
		f = a9
		goto a
	}
	kf = 6
	Bh = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[43])))
	dp = Fn9436(m, bW, kg)
	a = m.M
	if dp == 0 {
		fI = kf
		fJ = bW
		goto v
	}
	kh = 0
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[30])))
	Bk = m.Env.PyDict_SetItem(m, Bj, kg, dp)
	a = m.M
	if Bk < kh {
		gA = kf
		gB = bW
		gC = dp
		gD = kh
		goto z
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ki {
		goto X
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kj
	if kj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
X:
	kk = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kk {
		goto Y
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kl
	if kl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Y:
	km = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bl
	Bm = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[44])))
	bX = Fn9435(m, Bm, b+48)
	a = m.M
	if bX != 0 {
		goto eC
	}
	e = 7
	f = a9
	goto a
A:
	if dm == 0 {
		goto I
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < z7 {
		goto I
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = z8
	if z8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
I:
	if dn == 0 {
		e = dl
		f = a9
		goto a
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < z9 {
		e = dl
		f = a9
		goto a
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Aa
	if Aa != 0 {
		e = dl
		f = a9
		goto a
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	e = dl
	f = a9
	goto a
Z:
	z5 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < z5 {
		dl = gE
		dm = gF
		dn = gH
		goto A
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = z6
	if z6 != 0 {
		dl = gE
		dm = gF
		dn = gH
		goto A
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	dl = gE
	dm = gF
	dn = gH
	goto A
B:
	if dk == 0 {
		goto J
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < z3 {
		goto J
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = z4
	if z4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
J:
	if fZ == 0 {
		dl = fX
		dm = fY
		dn = f0
		goto A
	}
	gE = fX
	gF = fY
	gG = fZ
	gH = f0
	goto Z
C:
	z1 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < z1 {
		fX = ev
		fY = ew
		fZ = ex
		dk = ez
		f0 = eA
		goto B
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = z2
	if z2 != 0 {
		fX = ev
		fY = ew
		fZ = ex
		dk = ez
		f0 = eA
		goto B
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	fX = ev
	fY = ew
	fZ = ex
	dk = ez
	f0 = eA
	goto B
D:
	if fU == 0 {
		fX = fR
		fY = fS
		fZ = fT
		dk = fV
		f0 = fW
		goto B
	}
	ev = fR
	ew = fS
	ex = fT
	ey = fU
	ez = fV
	eA = fW
	goto C
j:
	zZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zZ {
		fR = ar
		fS = as
		fT = at
		fU = av
		fV = aw
		fW = ax
		goto D
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = z0
	if z0 != 0 {
		fR = ar
		fS = as
		fT = at
		fU = av
		fV = aw
		fW = ax
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	fR = ar
	fS = as
	fT = at
	fU = av
	fV = aw
	fW = ax
	goto D
E:
	if fN == 0 {
		fR = fK
		fS = fL
		fT = fM
		fU = fO
		fV = fP
		fW = fQ
		goto D
	}
	ar = fK
	as = fL
	at = fM
	au = fN
	av = fO
	aw = fP
	ax = fQ
	goto j
o:
	zX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < zX {
		fK = ba
		fL = bb
		fM = bd
		fN = be
		fO = bf
		fP = bg
		fQ = bh
		goto E
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = zY
	if zY != 0 {
		fK = ba
		fL = bb
		fM = bd
		fN = be
		fO = bf
		fP = bg
		fQ = bh
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	fK = ba
	fL = bb
	fM = bd
	fN = be
	fO = bf
	fP = bg
	fQ = bh
	goto E
t:
	zV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < zV {
		goto aa
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = zW
	if zW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aa:
	jc = 0
	if de == jc {
		fK = dd
		fL = jc
		fM = df
		fN = dg
		fO = dh
		fP = di
		fQ = dj
		goto E
	}
	ba = dd
	bb = jc
	bc = de
	bd = df
	be = dg
	bf = dh
	bg = di
	bh = dj
	goto o
d:
	dd = x
	bU = y
	de = z
	df = A
	dg = B
	dh = C
	di = D
	dj = 0
	goto t
b:
	zU = 0
	x = l
	y = n
	z = o
	A = zU
	B = p
	C = q
	D = zU
	goto d
e:
	zT = 0
	l = R
	n = S
	o = T
	p = zT
	q = zT
	goto b
v:
	R = fI
	S = fJ
	T = 0
	goto e
z:
	l = gA
	n = gB
	o = gC
	p = gD
	q = 0
	goto b
eC:
	kn = 7
	Bn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[45])))
	dq = Fn9436(m, bX, ko)
	a = m.M
	if dq == 0 {
		fI = kn
		fJ = bX
		goto v
	}
	kp = 0
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[30])))
	Bq = m.Env.PyDict_SetItem(m, Bp, ko, dq)
	a = m.M
	if Bq < kp {
		gA = kn
		gB = bX
		gC = dq
		gD = kp
		goto z
	}
	kq = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kq {
		goto ab
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kr
	if kr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ab:
	ks = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ks {
		goto ac
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kt
	if kt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ac:
	ku = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Br
	Bs = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[44])))
	bY = Fn9435(m, Bs, b+48)
	a = m.M
	if bY == 0 {
		e = 8
		f = a9
		goto a
	}
	kv = 8
	Bt = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[46])))
	dr = Fn9436(m, bY, Bu)
	a = m.M
	if dr == 0 {
		fI = kv
		fJ = bY
		goto v
	}
	kw = 0
	kx = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[30])))
	Bw = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[47])))
	Bx = m.Env.PyDict_SetItem(m, Bv, Bw, dr)
	a = m.M
	if Bx < kw {
		gA = kv
		gB = bY
		gC = dr
		gD = kw
		goto z
	}
	ky = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ky {
		goto ad
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kz
	if kz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ad:
	kA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kA {
		goto ae
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kB
	if kB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ae:
	g4 = 0
	g5 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[33])))
	kC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[48])))
	Bz = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[49])))
	d = Fn9437(m, g4, By, kC, kC, Bz, g4)
	a = m.M
	if d == 0 {
		e = 10
		f = a9
		goto a
	}
	kD = 12
	eG = m.G1
	kE = 0
	BA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[50])))
	BB = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[49])))
	BC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[30])))
	BD = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[51])))
	bi = Fn9438(m, eG+759088, kE, BA, BB, BC, BD)
	a = m.M
	if bi == kE {
		R = kD
		S = d
		T = g4
		goto e
	}
	BE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	BF = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = g6
	kF = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < kF {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = kF + 1
eD:
	BG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BH = m.G9
	BI = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[53])))
	if BG != BH {
		goto eE
	}
	BJ = m.Env.PyDict_SetItem(m, d, kG, bi)
	a = m.M
	kH = BJ
eF:
	kI = 0
	if kI <= kH {
		goto eG
	}
	l = kD
	n = d
	o = bi
	p = kI
	q = 0
	goto b
eE:
	BK = m.Env.PyObject_SetItem(m, d, kG, bi)
	a = m.M
	kH = BK
	goto eF
eG:
	kJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kJ {
		goto af
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kK
	if kK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
af:
	g7 = 54
	g8 = 0
	eH = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[54])))
	BM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[49])))
	BN = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[30])))
	BO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[55])))
	ds = Fn9438(m, eH+759104, g8, BL, BM, BN, BO)
	a = m.M
	if ds == g8 {
		R = g7
		S = d
		T = g8
		goto e
	}
	BP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ds
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[56])))
	bZ = Fn9439(m, BR, b+52, -2147483647, g9)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kL {
		goto ag
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kM
	if kM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ag:
	if bZ == 0 {
		R = g7
		S = d
		T = g9
		goto e
	}
	BS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BT = m.G9
	BU = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[57])))
	if BS != BT {
		goto eH
	}
	BV = m.Env.PyDict_SetItem(m, d, kN, bZ)
	a = m.M
	kO = BV
eI:
	kP = 0
	if kP <= kO {
		goto eJ
	}
	l = g7
	n = d
	o = bZ
	p = kP
	q = 0
	goto b
eH:
	BW = m.Env.PyObject_SetItem(m, d, kN, bZ)
	a = m.M
	kO = BW
	goto eI
eJ:
	kQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kQ {
		goto ah
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kR
	if kR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ah:
	ha = 58
	hb = 0
	eI = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[58])))
	BY = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[49])))
	BZ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[30])))
	B0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[59])))
	dt = Fn9438(m, eI+759120, hb, BX, BY, BZ, B0)
	a = m.M
	if dt == hb {
		R = ha
		S = d
		T = hb
		goto e
	}
	B1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hc
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[56])))
	b0 = Fn9439(m, B3, b+52, -2147483647, hc)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < kS {
		goto ai
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kT
	if kT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
ai:
	if b0 == 0 {
		R = ha
		S = d
		T = hc
		goto e
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B5 = m.G9
	B6 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[60])))
	if B4 != B5 {
		goto eK
	}
	B7 = m.Env.PyDict_SetItem(m, d, kU, b0)
	a = m.M
	kV = B7
eL:
	kW = 0
	if kW <= kV {
		goto eM
	}
	l = ha
	n = d
	o = b0
	p = kW
	q = 0
	goto b
eK:
	B8 = m.Env.PyObject_SetItem(m, d, kU, b0)
	a = m.M
	kV = B8
	goto eL
eM:
	kX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kX {
		goto aj
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kY
	if kY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aj:
	hd = 62
	he = 0
	eJ = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[61])))
	Ca = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[49])))
	Cb = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[30])))
	Cc = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[62])))
	du = Fn9438(m, eJ+759136, he, B9, Ca, Cb, Cc)
	a = m.M
	if du == he {
		R = hd
		S = d
		T = he
		goto e
	}
	Cd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hf
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[56])))
	b1 = Fn9439(m, Cf, b+52, -2147483647, hf)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < kZ {
		goto ak
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = k0
	if k0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ak:
	if b1 == 0 {
		R = hd
		S = d
		T = hf
		goto e
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ch = m.G9
	Ci = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[63])))
	if Cg != Ch {
		goto eN
	}
	Cj = m.Env.PyDict_SetItem(m, d, k1, b1)
	a = m.M
	k2 = Cj
eO:
	k3 = 0
	if k3 <= k2 {
		goto eP
	}
	l = hd
	n = d
	o = b1
	p = k3
	q = 0
	goto b
eN:
	Ck = m.Env.PyObject_SetItem(m, d, k1, b1)
	a = m.M
	k2 = Ck
	goto eO
eP:
	k4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < k4 {
		goto al
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = k5
	if k5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
al:
	hg = 66
	hh = 0
	eK = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[64])))
	Cm = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[49])))
	Cn = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[30])))
	Co = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[65])))
	dv = Fn9438(m, eK+759152, hh, Cl, Cm, Cn, Co)
	a = m.M
	if dv == hh {
		R = hg
		S = d
		T = hh
		goto e
	}
	Cp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[56])))
	b2 = Fn9439(m, Cr, b+52, -2147483647, hi)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < k6 {
		goto am
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = k7
	if k7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
am:
	if b2 == 0 {
		R = hg
		S = d
		T = hi
		goto e
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ct = m.G9
	Cu = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[66])))
	if Cs != Ct {
		goto eQ
	}
	Cv = m.Env.PyDict_SetItem(m, d, k8, b2)
	a = m.M
	k9 = Cv
eR:
	la = 0
	if la <= k9 {
		goto eS
	}
	l = hg
	n = d
	o = b2
	p = la
	q = 0
	goto b
eQ:
	Cw = m.Env.PyObject_SetItem(m, d, k8, b2)
	a = m.M
	k9 = Cw
	goto eR
eS:
	lb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lb {
		goto an
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lc
	if lc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
an:
	ld = 80
	hj = 0
	eL = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[67])))
	Cy = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[49])))
	Cz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[30])))
	CA = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[68])))
	br = Fn9438(m, eL+759168, hj, Cx, Cy, Cz, CA)
	a = m.M
	if br == hj {
		R = ld
		S = d
		T = hj
		goto e
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CD = m.G9
	CE = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[69])))
	if CC != CD {
		goto eT
	}
	CF = m.Env.PyDict_SetItem(m, d, le, br)
	a = m.M
	lf = CF
eU:
	lg = 0
	if lg <= lf {
		goto eV
	}
	l = ld
	n = d
	o = br
	p = lg
	q = 0
	goto b
eT:
	CG = m.Env.PyObject_SetItem(m, d, le, br)
	a = m.M
	lf = CG
	goto eU
eV:
	lh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lh {
		goto ao
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = li
	if li != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	lj = 85
	hk = 0
	eM = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[70])))
	CI = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[49])))
	CJ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[30])))
	CK = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[71])))
	bs = Fn9438(m, eM+759184, hk, CH, CI, CJ, CK)
	a = m.M
	if bs == hk {
		R = lj
		S = d
		T = hk
		goto e
	}
	CL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CN = m.G9
	CO = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[72])))
	if CM != CN {
		goto eW
	}
	CP = m.Env.PyDict_SetItem(m, d, lk, bs)
	a = m.M
	ll = CP
eX:
	lm = 0
	if lm <= ll {
		goto eY
	}
	l = lj
	n = d
	o = bs
	p = lm
	q = 0
	goto b
eW:
	CQ = m.Env.PyObject_SetItem(m, d, lk, bs)
	a = m.M
	ll = CQ
	goto eX
eY:
	ln = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ln {
		goto ap
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lo
	if lo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ap:
	lp = 94
	hl = 0
	eN = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[73])))
	CS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[49])))
	CT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[30])))
	CU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[74])))
	bt = Fn9438(m, eN+759200, hl, CR, CS, CT, CU)
	a = m.M
	if bt == hl {
		R = lp
		S = d
		T = hl
		goto e
	}
	CV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CX = m.G9
	CY = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[75])))
	if CW != CX {
		goto eZ
	}
	CZ = m.Env.PyDict_SetItem(m, d, lq, bt)
	a = m.M
	lr = CZ
e0:
	ls = 0
	if ls <= lr {
		goto e1
	}
	l = lp
	n = d
	o = bt
	p = ls
	q = 0
	goto b
eZ:
	C0 = m.Env.PyObject_SetItem(m, d, lq, bt)
	a = m.M
	lr = C0
	goto e0
e1:
	lt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lt {
		goto aq
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lu
	if lu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aq:
	lv = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[33])))
	C2 = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[48])))
	lw = 10
	C3 = m.G8
	b3 = Fn9440(m, C3, C2, C1, d)
	a = m.M
	if b3 == 0 {
		fI = lw
		fJ = d
		goto v
	}
	C4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	lx = 0
	ly = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[30])))
	C6 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[48])))
	C7 = m.Env.PyDict_SetItem(m, C5, C6, b3)
	a = m.M
	if C7 < lx {
		gA = lw
		gB = d
		gC = b3
		gD = lx
		goto z
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lz {
		goto ar
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lA
	if lA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ar:
	lB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lB {
		goto as
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lC
	if lC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	hm = 0
	hn = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[33])))
	lD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[76])))
	C9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[49])))
	k = Fn9437(m, hm, C8, lD, lD, C9, hm)
	a = m.M
	if k == 0 {
		e = 102
		f = a9
		goto a
	}
	lE = 104
	eO = m.G1
	lF = 0
	Da = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[77])))
	Db = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[49])))
	Dc = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[30])))
	Dd = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[78])))
	bj = Fn9438(m, eO+759216, lF, Da, Db, Dc, Dd)
	a = m.M
	if bj == lF {
		R = lE
		S = k
		T = hm
		goto e
	}
	De = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Df = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(bj)+64)) = ho
	lG = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < lG {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = lG + 1
e2:
	Dg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Dh = m.G9
	Di = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[53])))
	if Dg != Dh {
		goto e3
	}
	Dj = m.Env.PyDict_SetItem(m, k, lH, bj)
	a = m.M
	lI = Dj
e4:
	lJ = 0
	if lJ <= lI {
		goto e5
	}
	l = lE
	n = k
	o = bj
	p = lJ
	q = 0
	goto b
e3:
	Dk = m.Env.PyObject_SetItem(m, k, lH, bj)
	a = m.M
	lI = Dk
	goto e4
e5:
	lK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lK {
		goto at
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lL
	if lL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
at:
	hp = 122
	hq = 0
	eP = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[80])))
	Dm = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[49])))
	Dn = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[30])))
	Do = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[81])))
	dw = Fn9438(m, eP+759232, hq, Dl, Dm, Dn, Do)
	a = m.M
	if dw == hq {
		R = hp
		S = k
		T = hq
		goto e
	}
	Dp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hr
	Dq = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[56])))
	b4 = Fn9439(m, Dr, b+52, -2147483647, hr)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lM {
		goto au
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lN
	if lN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
au:
	if b4 == 0 {
		R = hp
		S = k
		T = hr
		goto e
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Dt = m.G9
	Du = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[57])))
	if Ds != Dt {
		goto e6
	}
	Dv = m.Env.PyDict_SetItem(m, k, lO, b4)
	a = m.M
	lP = Dv
e7:
	lQ = 0
	if lQ <= lP {
		goto e8
	}
	l = hp
	n = k
	o = b4
	p = lQ
	q = 0
	goto b
e6:
	Dw = m.Env.PyObject_SetItem(m, k, lO, b4)
	a = m.M
	lP = Dw
	goto e7
e8:
	lR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lR {
		goto av
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lS
	if lS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
av:
	hs = 126
	ht = 0
	eQ = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[82])))
	Dy = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[49])))
	Dz = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[30])))
	DA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[83])))
	dx = Fn9438(m, eQ+759248, ht, Dx, Dy, Dz, DA)
	a = m.M
	if dx == ht {
		R = hs
		S = k
		T = ht
		goto e
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hu
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[56])))
	b5 = Fn9439(m, DD, b+52, -2147483647, hu)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lT {
		goto aw
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lU
	if lU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aw:
	if b5 == 0 {
		R = hs
		S = k
		T = hu
		goto e
	}
	DE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	DF = m.G9
	DG = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[84])))
	if DE != DF {
		goto e9
	}
	DH = m.Env.PyDict_SetItem(m, k, lV, b5)
	a = m.M
	lW = DH
fa:
	lX = 0
	if lX <= lW {
		goto fb
	}
	l = hs
	n = k
	o = b5
	p = lX
	q = 0
	goto b
e9:
	DI = m.Env.PyObject_SetItem(m, k, lV, b5)
	a = m.M
	lW = DI
	goto fa
fb:
	lY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lY {
		goto ax
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lZ
	if lZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ax:
	l1 = 130
	hv = 0
	eR = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[85])))
	DK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[49])))
	DL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[30])))
	DM = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[86])))
	bu = Fn9438(m, eR+759264, hv, DJ, DK, DL, DM)
	a = m.M
	if bu == hv {
		R = l1
		S = k
		T = hv
		goto e
	}
	DN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	DO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	DP = m.G9
	DQ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[69])))
	if DO != DP {
		goto fc
	}
	DR = m.Env.PyDict_SetItem(m, k, l2, bu)
	a = m.M
	l3 = DR
fd:
	l4 = 0
	if l4 <= l3 {
		goto fe
	}
	l = l1
	n = k
	o = bu
	p = l4
	q = 0
	goto b
fc:
	DS = m.Env.PyObject_SetItem(m, k, l2, bu)
	a = m.M
	l3 = DS
	goto fd
fe:
	l5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < l5 {
		goto ay
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = l6
	if l6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ay:
	l7 = 135
	hw = 0
	eS = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[87])))
	DU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[49])))
	DV = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[30])))
	DW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[88])))
	bv = Fn9438(m, eS+759280, hw, DT, DU, DV, DW)
	a = m.M
	if bv == hw {
		R = l7
		S = k
		T = hw
		goto e
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	DZ = m.G9
	D0 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[72])))
	if DY != DZ {
		goto ff
	}
	D1 = m.Env.PyDict_SetItem(m, k, l8, bv)
	a = m.M
	l9 = D1
fg:
	ma = 0
	if ma <= l9 {
		goto fh
	}
	l = l7
	n = k
	o = bv
	p = ma
	q = 0
	goto b
ff:
	D2 = m.Env.PyObject_SetItem(m, k, l8, bv)
	a = m.M
	l9 = D2
	goto fg
fh:
	mb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mb {
		goto az
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mc
	if mc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
az:
	md = 145
	hx = 0
	eT = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[89])))
	D4 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[49])))
	D5 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[30])))
	D6 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[90])))
	bw = Fn9438(m, eT+759296, hx, D3, D4, D5, D6)
	a = m.M
	if bw == hx {
		R = md
		S = k
		T = hx
		goto e
	}
	D7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	D8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D9 = m.G9
	Ea = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[75])))
	if D8 != D9 {
		goto fi
	}
	Eb = m.Env.PyDict_SetItem(m, k, me, bw)
	a = m.M
	mf = Eb
fj:
	mg = 0
	if mg <= mf {
		goto fk
	}
	l = md
	n = k
	o = bw
	p = mg
	q = 0
	goto b
fi:
	Ec = m.Env.PyObject_SetItem(m, k, me, bw)
	a = m.M
	mf = Ec
	goto fj
fk:
	mh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mh {
		goto aA
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mi
	if mi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aA:
	mj = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[33])))
	Ee = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[76])))
	mk = 102
	Ef = m.G8
	b6 = Fn9440(m, Ef, Ee, Ed, k)
	a = m.M
	if b6 == 0 {
		fI = mk
		fJ = k
		goto v
	}
	Eg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	hy = 0
	ml = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[30])))
	Ei = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[76])))
	Ej = m.Env.PyDict_SetItem(m, Eh, Ei, b6)
	a = m.M
	if Ej < hy {
		i1 = mk
		i2 = k
		i3 = b6
		i4 = hy
		goto K
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mm {
		goto aB
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mn
	if mn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aB:
	mo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mo {
		goto aC
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mp
	if mp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	Ek = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ek
	aj = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aj != 0 {
		goto fl
	}
	e = 154
	f = 1
	goto a
aD:
	zS = 0
	x = zN
	y = zO
	z = zP
	A = zS
	B = zQ
	C = zS
	D = zR
	goto d
aE:
	x = zH
	y = zI
	z = zJ
	A = 0
	B = zK
	C = zL
	D = zM
	goto d
i:
	zG = 0
	ba = aA
	bb = zG
	bc = aB
	bd = aC
	be = aD
	bf = aE
	bg = aF
	bh = zG
	goto o
f:
	aA = Y
	aB = Z
	aC = 0
	aD = aa
	aE = ab
	aF = ac
	goto i
q:
	aA = c8
	aB = c9
	aC = da
	aD = db
	aE = dc
	aF = 0
	goto i
aF:
	Y = zC
	Z = zD
	aa = zE
	ab = zF
	ac = 0
	goto f
r:
	zB = 0
	ar = c3
	as = c4
	at = c5
	au = c6
	av = zB
	aw = zB
	ax = c7
	goto j
c:
	zA = 0
	c3 = s
	c4 = zA
	c5 = zA
	c6 = t
	c7 = u
	goto r
aG:
	zz = 0
	ba = 288
	bb = zz
	bc = E
	bd = zw
	be = aV
	bf = zx
	bg = zy
	bh = zz
	goto o
aH:
	zw = 0
	zx = zu
	zy = zv
	goto aG
aI:
	zu = zt
	zv = 0
	goto aH
aJ:
	zs = 0
	ba = 290
	bb = zs
	bc = E
	bd = zp
	be = aV
	bf = zq
	bg = zr
	bh = zs
	goto o
aK:
	zo = 0
	ba = 315
	bb = zo
	bc = E
	bd = zl
	be = aV
	bf = zm
	bg = zn
	bh = zo
	goto o
aL:
	zk = 0
	zl = zk
	zm = zj
	zn = zk
	goto aK
w:
	zi = 0
	Y = fF
	Z = fG
	aa = fH
	ab = zi
	ac = zi
	goto f
l:
	zh = 0
	aA = aR
	aB = aS
	aC = aT
	aD = aU
	aE = zh
	aF = zh
	goto i
F:
	x = gu
	y = gv
	z = gw
	A = gx
	B = gy
	C = gz
	D = 0
	goto d
aM:
	jb = 0
	ar = zd
	as = jb
	at = jb
	au = ze
	av = zf
	aw = jb
	ax = zg
	goto j
h:
	zc = 0
	c3 = ag
	c4 = ah
	c5 = zc
	c6 = ai
	c7 = zc
	goto r
L:
	zb = 0
	Y = i8
	Z = i9
	aa = zb
	ab = ja
	ac = zb
	goto f
M:
	za = 0
	l = i5
	n = i6
	o = za
	p = i7
	q = za
	goto b
G:
	y9 = 0
	x = gp
	y = gq
	z = gr
	A = gs
	B = gt
	C = y9
	D = y9
	goto d
aN:
	dd = 387
	bU = aJ
	de = a0
	df = y6
	dg = y7
	dh = aP
	di = y8
	dj = 0
	goto t
aO:
	y5 = 0
	y6 = y5
	y7 = y4
	y8 = y5
	goto aN
K:
	l = i1
	n = i2
	o = i3
	p = 0
	q = i4
	goto b
fl:
	mq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mq {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = mq + 1
fm:
	ga = 154
	v = Fn9441(m, aj)
	a = m.M
	if v == 0 {
		l = ga
		n = aj
		o = aj
		p = 0
		q = hy
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mr {
		goto aP
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ms
	if ms != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aP:
	mt = 0
	G = Fn9442(m, v)
	a = m.M
	if G == 0 {
		hz = 0
		x = ga
		y = aj
		z = hz
		A = hz
		B = v
		C = hz
		D = mt
		goto d
	}
	hA = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[91])))
	El = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[49])))
	Em = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[92])))
	g = Fn9437(m, G, v, mu, mu, El, Em)
	a = m.M
	if g == 0 {
		zN = ga
		zO = aj
		zP = G
		zQ = v
		zR = mt
		goto aD
	}
	if v == aj {
		goto fn
	}
	mv = 0
	En = m.G1
	Eo = m.Env.PyDict_SetItemString(m, g, En+83216, aj)
	a = m.M
	if Eo < mv {
		zH = ga
		zI = aj
		zJ = G
		zK = v
		zL = g
		zM = mv
		goto aE
	}
fn:
	mw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mw {
		goto aQ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = mx
	if mx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aQ:
	eU = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[93])))
	Eq = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[49])))
	Er = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[30])))
	Es = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[94])))
	b7 = Fn9438(m, eU+759312, 1, Ep, Eq, Er, Es)
	a = m.M
	if b7 == 0 {
		Y = 188
		Z = G
		aa = v
		ab = g
		ac = 0
		goto f
	}
	Et = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	my = 0
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[95])))
	Ew = Fn9443(m, g, Ev, b7)
	a = m.M
	if !(my <= Ew) {
		x = 188
		y = b7
		z = G
		A = 0
		B = v
		C = g
		D = my
		goto d
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mz {
		goto aR
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mA
	if mA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aR:
	mB = 0
	eV = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[96])))
	Ey = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[49])))
	Ez = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[30])))
	EA = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[97])))
	bx = Fn9438(m, eV+759328, mB, Ex, Ey, Ez, EA)
	a = m.M
	if bx == 0 {
		Y = 198
		Z = G
		aa = v
		ab = g
		ac = mB
		goto f
	}
	EB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ED = m.G9
	EE = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[98])))
	if EC != ED {
		goto fo
	}
	EF = m.Env.PyDict_SetItem(m, g, mC, bx)
	a = m.M
	mD = EF
fp:
	mE = 0
	if mE <= mD {
		goto fq
	}
	x = 198
	y = bx
	z = G
	A = 0
	B = v
	C = g
	D = mE
	goto d
fo:
	EG = m.Env.PyObject_SetItem(m, g, mC, bx)
	a = m.M
	mD = EG
	goto fp
fq:
	mF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mF {
		goto aS
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mG
	if mG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aS:
	mH = 203
	hB = 0
	eW = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[99])))
	EI = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[49])))
	EJ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[30])))
	EK = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[100])))
	dy = Fn9438(m, eW+759344, hB, EH, EI, EJ, EK)
	a = m.M
	if dy == hB {
		c8 = mH
		c9 = G
		da = hB
		db = v
		dc = g
		goto q
	}
	EL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hC
	EM = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[56])))
	b8 = Fn9439(m, EN, b+52, -2147483647, hC)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mI {
		goto aT
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mJ
	if mJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aT:
	if b8 == 0 {
		c8 = mH
		c9 = G
		da = hC
		db = v
		dc = g
		goto q
	}
	EO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EP = m.G9
	EQ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[101])))
	if EO != EP {
		goto fr
	}
	ER = m.Env.PyDict_SetItem(m, g, mK, b8)
	a = m.M
	mL = ER
fs:
	mM = 0
	if mM <= mL {
		goto ft
	}
	x = 203
	y = b8
	z = G
	A = 0
	B = v
	C = g
	D = mM
	goto d
fr:
	ES = m.Env.PyObject_SetItem(m, g, mK, b8)
	a = m.M
	mL = ES
	goto fs
ft:
	mN = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mN {
		goto aU
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mO
	if mO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aU:
	mP = 207
	hD = 0
	eX = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[102])))
	EU = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[49])))
	EV = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[30])))
	EW = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[103])))
	dz = Fn9438(m, eX+759360, hD, ET, EU, EV, EW)
	a = m.M
	if dz == hD {
		c8 = mP
		c9 = G
		da = hD
		db = v
		dc = g
		goto q
	}
	EX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hE
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[56])))
	b9 = Fn9439(m, EZ, b+52, -2147483647, hE)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < mQ {
		goto aV
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = mR
	if mR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aV:
	if b9 == 0 {
		c8 = mP
		c9 = G
		da = hE
		db = v
		dc = g
		goto q
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E1 = m.G9
	E2 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[104])))
	if E0 != E1 {
		goto fu
	}
	E3 = m.Env.PyDict_SetItem(m, g, mS, b9)
	a = m.M
	mT = E3
fv:
	mU = 0
	if mU <= mT {
		goto fw
	}
	x = 207
	y = b9
	z = G
	A = 0
	B = v
	C = g
	D = mU
	goto d
fu:
	E4 = m.Env.PyObject_SetItem(m, g, mS, b9)
	a = m.M
	mT = E4
	goto fv
fw:
	mV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mV {
		goto aW
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mW
	if mW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aW:
	mX = 0
	eY = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[105])))
	E6 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[49])))
	E7 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[30])))
	E8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[106])))
	by = Fn9438(m, eY+759376, mX, E5, E6, E7, E8)
	a = m.M
	if by == 0 {
		Y = 211
		Z = G
		aa = v
		ab = g
		ac = mX
		goto f
	}
	E9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	Fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fb = m.G9
	Fc = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[107])))
	if Fa != Fb {
		goto fx
	}
	Fd = m.Env.PyDict_SetItem(m, g, mY, by)
	a = m.M
	mZ = Fd
fy:
	m0 = 0
	if m0 <= mZ {
		goto fz
	}
	x = 211
	y = by
	z = G
	A = 0
	B = v
	C = g
	D = m0
	goto d
fx:
	Fe = m.Env.PyObject_SetItem(m, g, mY, by)
	a = m.M
	mZ = Fe
	goto fy
fz:
	m1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < m1 {
		goto aX
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = m2
	if m2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aX:
	eZ = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[108])))
	Fg = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[49])))
	Fh = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[30])))
	Fi = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[109])))
	ca = Fn9438(m, eZ+759392, 2, Ff, Fg, Fh, Fi)
	a = m.M
	if ca == 0 {
		Y = 221
		Z = G
		aa = v
		ab = g
		ac = 0
		goto f
	}
	Fj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	cb = Fn9444(m, ca)
	a = m.M
	if cb == 0 {
		l = 221
		n = ca
		o = G
		p = v
		q = g
		goto b
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < m3 {
		goto aY
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = m4
	if m4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aY:
	Fk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fl = m.G9
	Fm = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[110])))
	if Fk != Fl {
		goto fA
	}
	Fn = m.Env.PyDict_SetItem(m, g, m5, cb)
	a = m.M
	m6 = Fn
fB:
	m7 = 0
	if m7 <= m6 {
		goto fC
	}
	aA = 221
	aB = G
	aC = m7
	aD = v
	aE = g
	aF = cb
	goto i
fA:
	Fo = m.Env.PyObject_SetItem(m, g, m5, cb)
	a = m.M
	m6 = Fo
	goto fB
fC:
	m8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < m8 {
		goto aZ
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = m9
	if m9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aZ:
	na = 225
	hF = 0
	e0 = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[111])))
	Fq = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[49])))
	Fr = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[30])))
	Fs = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[112])))
	bz = Fn9438(m, e0+759408, hF, Fp, Fq, Fr, Fs)
	a = m.M
	if bz == hF {
		c8 = na
		c9 = G
		da = hF
		db = v
		dc = g
		goto q
	}
	Ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	Fu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fv = m.G9
	Fw = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[113])))
	if Fu != Fv {
		goto fD
	}
	Fx = m.Env.PyDict_SetItem(m, g, nb, bz)
	a = m.M
	nc = Fx
fE:
	nd = 0
	if nd <= nc {
		goto fF
	}
	aA = na
	aB = G
	aC = nd
	aD = v
	aE = g
	aF = bz
	goto i
fD:
	Fy = m.Env.PyObject_SetItem(m, g, nb, bz)
	a = m.M
	nc = Fy
	goto fE
fF:
	ne = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ne {
		goto a0
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nf
	if nf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a0:
	ng = 154
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[91])))
	cc = Fn9440(m, G, FA, v, g)
	a = m.M
	if cc == 0 {
		zC = ng
		zD = G
		zE = v
		zF = g
		goto aF
	}
	FB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	nh = 0
	ni = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[30])))
	FD = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[91])))
	FE = m.Env.PyDict_SetItem(m, FC, FD, cc)
	a = m.M
	if !(nh <= FE) {
		aA = ng
		aB = G
		aC = nh
		aD = v
		aE = g
		aF = cc
		goto i
	}
	nj = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nj {
		goto a1
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nk
	if nk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
a1:
	nl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nl {
		goto a2
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nm
	if nm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	nn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nn {
		goto a3
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = no
	if no != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a3:
	np = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < np {
		goto a4
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nq
	if nq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a4:
	nr = 0
	e1 = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[114])))
	FG = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[49])))
	FH = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[30])))
	FI = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[115])))
	cd = Fn9438(m, e1+759424, nr, FF, FG, FH, FI)
	a = m.M
	if cd == 0 {
		e = 254
		f = 1
		goto a
	}
	FJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	ns = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[30])))
	FL = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[114])))
	FM = m.Env.PyDict_SetItem(m, FK, FL, cd)
	a = m.M
	if !(0 <= FM) {
		s = 254
		t = cd
		u = nr
		goto c
	}
	nt = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nt {
		goto a5
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nu
	if nu != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
a5:
	nv = 0
	hG = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[33])))
	nw = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[116])))
	FO = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[49])))
	J = Fn9437(m, nv, FN, nw, nw, FO, nv)
	a = m.M
	if J == 0 {
		e = 258
		f = 1
		goto a
	}
	FP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	FQ = m.G9
	FR = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[117])))
	if FP != FQ {
		goto fG
	}
	FS = m.G5
	FT = m.Env.PyDict_SetItem(m, J, nx, FS)
	a = m.M
	ny = FT
fH:
	gb = 0
	if gb <= ny {
		goto fI
	}
	s = 260
	t = J
	u = gb
	goto c
fG:
	FU = m.G5
	FV = m.Env.PyObject_SetItem(m, J, nx, FU)
	a = m.M
	ny = FV
	goto fH
fI:
	hH = 261
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[47])))
	bA = Fn9445(m, FX)
	a = m.M
	if bA == 0 {
		s = hH
		t = J
		u = gb
		goto c
	}
	FY = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[118])))
	FZ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(FZ)+72))
	if nA == 0 {
		goto fJ
	}
	F0 = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, bA, nz)
	a = m.M
	dA = F0
fK:
	if dA != 0 {
		goto fL
	}
	hI = 0
	ar = hH
	as = hI
	at = hI
	au = J
	av = hI
	aw = bA
	ax = gb
	goto j
fJ:
	F1 = m.Env.PyObject_GetAttr(m, bA, nz)
	a = m.M
	dA = F1
	goto fK
fL:
	nB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < nB {
		goto a6
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = nC
	if nC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hJ
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	ce = Fn9439(m, F3, b+52, -2147483647, hJ)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nD {
		goto a7
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nE
	if nE != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
a7:
	if ce == 0 {
		ag = hH
		ah = hJ
		ai = J
		goto h
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	F5 = m.G9
	F6 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[120])))
	if F4 != F5 {
		goto fM
	}
	F7 = m.Env.PyDict_SetItem(m, J, nF, ce)
	a = m.M
	nG = F7
fN:
	nH = 0
	if nH <= nG {
		goto fO
	}
	Y = 261
	Z = ce
	aa = J
	ab = nH
	ac = 0
	goto f
fM:
	F8 = m.Env.PyObject_SetItem(m, J, nF, ce)
	a = m.M
	nG = F8
	goto fN
fO:
	nI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nI {
		goto a8
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = nJ
	if nJ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
a8:
	e2 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[121])))
	Ga = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[49])))
	Gb = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[30])))
	Gc = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[122])))
	cf = Fn9438(m, e2+759440, 2, F9, Ga, Gb, Gc)
	a = m.M
	if cf == 0 {
		s = 263
		t = J
		u = 0
		goto c
	}
	Gd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	cg = Fn9444(m, cf)
	a = m.M
	if cg == 0 {
		fF = 263
		fG = cf
		fH = J
		goto w
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < nK {
		goto a9
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = nL
	if nL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
a9:
	Ge = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Gf = m.G9
	Gg = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[123])))
	if Ge != Gf {
		goto fP
	}
	Gh = m.Env.PyDict_SetItem(m, J, nM, cg)
	a = m.M
	nN = Gh
fQ:
	nO = 0
	if nO <= nN {
		goto fR
	}
	l = 263
	n = cg
	o = nO
	p = J
	q = 0
	goto b
fP:
	Gi = m.Env.PyObject_SetItem(m, J, nM, cg)
	a = m.M
	nN = Gi
	goto fQ
fR:
	nP = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nP {
		goto ba
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nQ
	if nQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ba:
	nR = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[33])))
	Gk = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[116])))
	Gl = m.G8
	ch = Fn9440(m, Gl, Gk, Gj, J)
	a = m.M
	if ch == 0 {
		s = 258
		t = J
		u = 0
		goto c
	}
	Gm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	nS = 0
	nT = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[30])))
	Go = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[116])))
	Gp = m.Env.PyDict_SetItem(m, Gn, Go, ch)
	a = m.M
	if !(nS <= Gp) {
		l = 258
		n = ch
		o = nS
		p = J
		q = 0
		goto b
	}
	nU = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < nU {
		goto bb
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = nV
	if nV != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bb:
	nW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nW {
		goto bc
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nX
	if nX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	Gq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[116])))
	dB = Fn9445(m, Gr)
	a = m.M
	if dB == 0 {
		e = 269
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	ak = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ak == 0 {
		s = 269
		t = dB
		u = 0
		goto c
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nY {
		goto bd
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nZ
	if nZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bd:
	n0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n0 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = n0 + 1
fS:
	gc = 269
	aG = Fn9441(m, ak)
	a = m.M
	if aG == 0 {
		n1 = 0
		l = gc
		n = ak
		o = n1
		p = ak
		q = n1
		goto b
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n2 {
		goto be
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = n3
	if n3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
be:
	aX = Fn9442(m, aG)
	a = m.M
	if aX == 0 {
		R = gc
		S = ak
		T = aG
		goto e
	}
	hK = 0
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[124])))
	Gs = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[49])))
	aM = Fn9437(m, aX, aG, n5, n5, Gs, hK)
	a = m.M
	if aM == hK {
		zN = gc
		zO = ak
		zP = aG
		zQ = aX
		zR = hK
		goto aD
	}
	if aG == ak {
		goto fT
	}
	n6 = 0
	Gt = m.G1
	Gu = m.Env.PyDict_SetItemString(m, aM, Gt+83216, ak)
	a = m.M
	if Gu < n6 {
		zH = gc
		zI = ak
		zJ = aG
		zK = aX
		zL = aM
		zM = n6
		goto aE
	}
fT:
	n7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n7 {
		goto bf
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = n8
	if n8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bf:
	Gv = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Gw = m.G9
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[36])))
	ob = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[117])))
	if Gv != Gw {
		goto fU
	}
	Gx = m.Env.PyDict_SetItem(m, aM, ob, oa)
	a = m.M
	oc = Gx
fV:
	hL = 0
	if hL <= oc {
		goto fW
	}
	Y = 271
	Z = aG
	aa = aX
	ab = aM
	ac = hL
	goto f
fU:
	Gy = m.Env.PyObject_SetItem(m, aM, ob, oa)
	a = m.M
	oc = Gy
	goto fV
fW:
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[124])))
	ci = Fn9440(m, aX, GA, aG, aM)
	a = m.M
	if ci == 0 {
		Y = 269
		Z = aG
		aa = aX
		ab = aM
		ac = hL
		goto f
	}
	GB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	od = 0
	oe = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[30])))
	GD = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[124])))
	GE = m.Env.PyDict_SetItem(m, GC, GD, ci)
	a = m.M
	if !(od <= GE) {
		x = 269
		y = ci
		z = aG
		A = 0
		B = aX
		C = aM
		D = od
		goto d
	}
	of = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < of {
		goto bg
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = og
	if og != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bg:
	oh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oh {
		goto bh
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = oi
	if oi != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	oj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oj {
		goto bi
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ok
	if ok != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bi:
	ol = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ol {
		goto bj
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = om
	if om != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bj:
	on = 0
	gd = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[33])))
	oo = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[125])))
	GG = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[49])))
	GH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[126])))
	E = Fn9437(m, on, GF, oo, oo, GG, GH)
	a = m.M
	if E == 0 {
		e = 274
		f = 1
		goto a
	}
	hM = 274
	op = 0
	aV = m.Env.PyList_New(m, op)
	a = m.M
	if aV == op {
		i8 = hM
		i9 = E
		ja = on
		goto L
	}
	GI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	GJ = m.G9
	GK = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[117])))
	if GI != GJ {
		goto fX
	}
	GL = m.G5
	GM = m.Env.PyDict_SetItem(m, E, oq, GL)
	a = m.M
	or = GM
fY:
	ge = 0
	if ge <= or {
		goto fZ
	}
	Y = 285
	Z = E
	aa = aV
	ab = ge
	ac = 0
	goto f
fX:
	GN = m.G5
	GO = m.Env.PyObject_SetItem(m, E, oq, GN)
	a = m.M
	or = GO
	goto fY
fZ:
	GP = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[47])))
	bB = Fn9445(m, GQ)
	a = m.M
	if bB == 0 {
		zt = ge
		goto aI
	}
	GR = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[118])))
	GS = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(GS)+72))
	if ot == 0 {
		goto f0
	}
	GT = m.T0[ot].(func(*base.Module, int32, int32) int32)(m, bB, os)
	a = m.M
	dC = GT
f1:
	if dC != 0 {
		goto f2
	}
	zu = ge
	zv = bB
	goto aH
f0:
	GU = m.Env.PyObject_GetAttr(m, bB, os)
	a = m.M
	dC = GU
	goto f1
f2:
	ou = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ou {
		goto bk
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ov
	if ov != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bk:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hN
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	cj = Fn9439(m, GW, b+52, -2147483647, hN)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ow {
		goto bl
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ox
	if ox != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bl:
	if cj == 0 {
		zt = hN
		goto aI
	}
	GX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	GY = m.G9
	GZ = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[120])))
	if GX != GY {
		goto f3
	}
	G4 = m.Env.PyDict_SetItem(m, E, oy, cj)
	a = m.M
	oz = G4
f4:
	oA = 0
	if oA <= oz {
		goto f5
	}
	zw = oA
	zx = cj
	zy = 0
	goto aG
f3:
	Ha = m.Env.PyObject_SetItem(m, E, oy, cj)
	a = m.M
	oz = Ha
	goto f4
f5:
	oB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < oB {
		goto bm
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = oC
	if oC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bm:
	e3 = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[127])))
	Hc = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[49])))
	Hd = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[30])))
	He = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[128])))
	ck = Fn9438(m, e3+759456, 2, Hb, Hc, Hd, He)
	a = m.M
	if ck != 0 {
		goto f6
	}
	oD = 0
f7:
	zp = 0
	zq = oD
	zr = 0
	goto aJ
f8:
	oE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < oE {
		goto bn
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = oF
	if oF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bn:
	Hg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Hh = m.G9
	Hi = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[123])))
	if Hg != Hh {
		goto f9
	}
	Hj = m.Env.PyDict_SetItem(m, E, oG, cl)
	a = m.M
	oH = Hj
ga:
	oI = 0
	if oI <= oH {
		goto gb
	}
	zp = cl
	zq = oI
	zr = 0
	goto aJ
f6:
	Hf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	cl = Fn9444(m, ck)
	a = m.M
	if cl != 0 {
		goto f8
	}
	oD = ck
	goto f7
f9:
	Hk = m.Env.PyObject_SetItem(m, E, oG, cl)
	a = m.M
	oH = Hk
	goto ga
gb:
	oJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < oJ {
		goto bo
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = oK
	if oK != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bo:
	oL = 0
	e4 = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[129])))
	Hm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[49])))
	Hn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[30])))
	Ho = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[130])))
	bk = Fn9438(m, e4+759472, oL, Hl, Hm, Hn, Ho)
	a = m.M
	if bk != 0 {
		goto gc
	}
	oM = 0
	oQ = oM
	oR = oL
	oS = oM
gd:
	oT = 0
	ba = 311
	bb = oT
	bc = E
	bd = oQ
	be = aV
	bf = oR
	bg = oS
	bh = oT
	goto o
ge:
	oU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oU {
		goto bp
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oV
	if oV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bp:
	hO = 0
	e5 = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[131])))
	Hx = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[49])))
	Hy = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[30])))
	Hz = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[132])))
	dD = Fn9438(m, e5+759488, hO, Hw, Hx, Hy, Hz)
	a = m.M
	if dD == hO {
		zj = hO
		goto aL
	}
	HA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dD
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hP
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[56])))
	cm = Fn9439(m, HC, b+52, -2147483647, hP)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < oW {
		goto bq
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = oX
	if oX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bq:
	if cm == 0 {
		zj = hP
		goto aL
	}
	HD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	HE = m.G9
	HF = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[133])))
	if HD != HE {
		goto gf
	}
	HG = m.Env.PyDict_SetItem(m, E, oY, cm)
	a = m.M
	oZ = HG
gg:
	o0 = 0
	if o0 <= oZ {
		goto gh
	}
	zl = cm
	zm = o0
	zn = 0
	goto aK
gc:
	Hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Hq = m.Env.PyList_Append(m, aV, bk)
	a = m.M
	Hr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Hs = m.G9
	Ht = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[98])))
	if Hr != Hs {
		goto gi
	}
	Hu = m.Env.PyDict_SetItem(m, E, oN, bk)
	a = m.M
	oO = Hu
gj:
	oP = 0
	if oP <= oO {
		goto ge
	}
	oQ = bk
	oR = oP
	oS = 0
	goto gd
gi:
	Hv = m.Env.PyObject_SetItem(m, E, oN, bk)
	a = m.M
	oO = Hv
	goto gj
gf:
	HH = m.Env.PyObject_SetItem(m, E, oY, cm)
	a = m.M
	oZ = HH
	goto gg
gh:
	o1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < o1 {
		goto br
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = o2
	if o2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
br:
	o3 = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[33])))
	HJ = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[125])))
	HK = m.G8
	bC = Fn9440(m, HK, HJ, HI, E)
	a = m.M
	if bC == 0 {
		fF = hM
		fG = E
		fH = aV
		goto w
	}
	HL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	Fn9446(m, aV, bC)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o4 {
		goto bs
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o5
	if o5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bs:
	o6 = 0
	o7 = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[30])))
	HN = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[125])))
	HO = m.Env.PyDict_SetItem(m, HM, HN, bC)
	a = m.M
	if HO < o6 {
		aR = hM
		aS = E
		aT = bC
		aU = o6
		goto l
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < o8 {
		goto bt
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = o9
	if o9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bt:
	pa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pa {
		goto bu
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pb
	if pb != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bu:
	HP = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[125])))
	dE = Fn9445(m, HQ)
	a = m.M
	if dE == 0 {
		e = 320
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	pc = 320
	pd = 0
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al != 0 {
		goto gk
	}
	U = pc
	V = pd
	W = dE
	X = 0
g:
	gn = 0
	ba = U
	bb = V
	bc = W
	bd = gn
	be = X
	bf = gn
	bg = gn
	bh = gn
	goto o
N:
	y3 = 0
	x = iW
	y = iX
	z = iY
	A = iZ
	B = y3
	C = i0
	D = y3
	goto d
s:
	y2 = 0
	ev = cZ
	ew = y2
	ex = c0
	ey = c1
	ez = c2
	eA = y2
	goto C
bv:
	cZ = yZ
	c0 = 0
	c1 = y0
	c2 = y1
	goto s
p:
	l = bS
	n = ad
	o = 0
	p = bT
	q = i
	goto b
bw:
	yY = 0
	ev = 461
	ew = yX
	ex = ay
	ey = F
	ez = yY
	eA = yY
	goto C
m:
	yW = 0
	ba = a3
	bb = a4
	bc = a5
	bd = a6
	be = a7
	bf = a8
	bg = yW
	bh = yW
	goto o
bx:
	yV = 0
	dd = 490
	bU = N
	de = yU
	df = az
	dg = af
	dh = a2
	di = yV
	dj = yV
	goto t
by:
	yU = 0
	goto bx
bz:
	yT = 0
	dd = 492
	bU = N
	de = yS
	df = az
	dg = af
	dh = a2
	di = yT
	dj = yT
	goto t
bA:
	yR = 0
	dd = 497
	bU = N
	de = yQ
	df = az
	dg = af
	dh = a2
	di = yR
	dj = yR
	goto t
bB:
	yQ = 0
	goto bA
x:
	c3 = fB
	c4 = 0
	c5 = fC
	c6 = fD
	c7 = fE
	goto r
bC:
	c3 = 518
	c4 = yP
	c5 = ae
	c6 = r
	c7 = 0
	goto r
gk:
	pe = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pe {
		goto bD
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pf
	if pf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bD:
	pg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pg {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = pg + 1
gl:
	aH = Fn9441(m, al)
	a = m.M
	if aH == 0 {
		ph = 0
		a3 = pc
		a4 = pd
		a5 = al
		a6 = al
		a7 = ph
		a8 = ph
		goto m
	}
	pi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pi {
		goto bE
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pj
	if pj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bE:
	aY = Fn9442(m, aH)
	a = m.M
	if aY == 0 {
		fB = 320
		fC = al
		fD = aH
		fE = 0
		goto x
	}
	pk = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[134])))
	HR = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[49])))
	aN = Fn9437(m, aY, aH, pm, pm, HR, pk)
	a = m.M
	if aN == 0 {
		aA = 320
		aB = aY
		aC = al
		aD = aH
		aE = pk
		aF = 0
		goto i
	}
	if aH == al {
		goto gm
	}
	pn = 0
	HS = m.G1
	HT = m.Env.PyDict_SetItemString(m, aN, HS+83216, al)
	a = m.M
	if !(pn <= HT) {
		x = 320
		y = aN
		z = aY
		A = al
		B = aH
		C = pn
		D = 0
		goto d
	}
gm:
	po = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < po {
		goto bF
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pp
	if pp != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bF:
	HU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	HV = m.G9
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[36])))
	ps = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[117])))
	if HU != HV {
		goto gn
	}
	HW = m.Env.PyDict_SetItem(m, aN, ps, pr)
	a = m.M
	pt = HW
gp:
	hQ = 0
	if hQ <= pt {
		goto gq
	}
	l = 322
	n = aN
	o = aY
	p = aH
	q = hQ
	goto b
gn:
	HX = m.Env.PyObject_SetItem(m, aN, ps, pr)
	a = m.M
	pt = HX
	goto gp
gq:
	pu = 320
	HY = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[134])))
	cn = Fn9440(m, aY, HZ, aH, aN)
	a = m.M
	if cn == 0 {
		l = pu
		n = aN
		o = aY
		p = aH
		q = hQ
		goto b
	}
	H0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	pv = 0
	pw = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[30])))
	H2 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[134])))
	H3 = m.Env.PyDict_SetItem(m, H1, H2, cn)
	a = m.M
	if H3 < pv {
		gu = pu
		gv = aN
		gw = aY
		gx = cn
		gy = aH
		gz = pv
		goto F
	}
	px = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < px {
		goto bG
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = py
	if py != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bG:
	pz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < pz {
		goto bH
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = pA
	if pA != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bH:
	pB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pB {
		goto bI
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pC
	if pC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bI:
	pD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pD {
		goto bJ
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pE
	if pE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bJ:
	hR = 0
	hS = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[33])))
	pF = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[135])))
	H5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[49])))
	h = Fn9437(m, hR, H4, pF, pF, H5, hR)
	a = m.M
	if h == 0 {
		e = 325
		f = 1
		goto a
	}
	O = m.Env.PyList_New(m, int32(0))
	a = m.M
	if O == 0 {
		s = 325
		t = h
		u = hR
		goto c
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H7 = m.G9
	H8 = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[117])))
	if H6 != H7 {
		goto gr
	}
	H9 = m.G5
	Ia = m.Env.PyDict_SetItem(m, h, pG, H9)
	a = m.M
	pH = Ia
gs:
	hT = 0
	if hT <= pH {
		goto gt
	}
	Y = 327
	Z = O
	aa = h
	ab = hT
	ac = 0
	goto f
gr:
	Ib = m.G5
	Ic = m.Env.PyObject_SetItem(m, h, pG, Ib)
	a = m.M
	pH = Ic
	goto gs
gt:
	pI = 329
	e6 = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[136])))
	Ie = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[49])))
	If = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[30])))
	Ig = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[137])))
	dF = Fn9438(m, e6+759504, 1, Id, Ie, If, Ig)
	a = m.M
	if dF == 0 {
		zC = pI
		zD = O
		zE = h
		zF = hT
		goto aF
	}
	Ih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hU
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[119])))
	co = Fn9439(m, Ij, b+52, -2147483647, hU)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < pJ {
		goto bK
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = pK
	if pK != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bK:
	if co == 0 {
		aR = pI
		aS = O
		aT = hU
		aU = h
		goto l
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Il = m.G9
	Im = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[120])))
	if Ik != Il {
		goto gu
	}
	In = m.Env.PyDict_SetItem(m, h, pL, co)
	a = m.M
	pM = In
gv:
	pN = 0
	if pN <= pM {
		goto gw
	}
	l = 329
	n = co
	o = O
	p = h
	q = pN
	goto b
gu:
	Io = m.Env.PyObject_SetItem(m, h, pL, co)
	a = m.M
	pM = Io
	goto gv
gw:
	pO = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pO {
		goto bL
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pP
	if pP != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bL:
	e7 = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[138])))
	Iq = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[49])))
	Ir = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[30])))
	Is = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[139])))
	cp = Fn9438(m, e7+759520, 2, Ip, Iq, Ir, Is)
	a = m.M
	if cp == 0 {
		fF = 335
		fG = O
		fH = h
		goto w
	}
	It = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	cq = Fn9444(m, cp)
	a = m.M
	if cq == 0 {
		l = 335
		n = cp
		o = O
		p = h
		q = 0
		goto b
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pQ {
		goto bM
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pR
	if pR != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bM:
	Iu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Iv = m.G9
	Iw = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[123])))
	if Iu != Iv {
		goto gx
	}
	Ix = m.Env.PyDict_SetItem(m, h, pS, cq)
	a = m.M
	pT = Ix
gy:
	pU = 0
	if pU <= pT {
		goto gz
	}
	Y = 335
	Z = O
	aa = h
	ab = cq
	ac = pU
	goto f
gx:
	Iy = m.Env.PyObject_SetItem(m, h, pS, cq)
	a = m.M
	pT = Iy
	goto gy
gz:
	pV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pV {
		goto bN
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pW
	if pW != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bN:
	pX = 363
	hV = 0
	e8 = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[140])))
	IA = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[49])))
	IB = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[30])))
	IC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[141])))
	bl = Fn9438(m, e8+759536, hV, Iz, IA, IB, IC)
	a = m.M
	if bl == hV {
		aR = pX
		aS = O
		aT = hV
		aU = h
		goto l
	}
	ID = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	IE = m.Env.PyList_Append(m, O, bl)
	a = m.M
	IF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	IG = m.G9
	IH = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[98])))
	if IF != IG {
		goto gA
	}
	II = m.Env.PyDict_SetItem(m, h, pY, bl)
	a = m.M
	pZ = II
gB:
	p0 = 0
	if p0 <= pZ {
		goto gC
	}
	aA = pX
	aB = O
	aC = p0
	aD = h
	aE = bl
	aF = 0
	goto i
gA:
	IJ = m.Env.PyObject_SetItem(m, h, pY, bl)
	a = m.M
	pZ = IJ
	goto gB
gC:
	p1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < p1 {
		goto bO
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = p2
	if p2 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bO:
	hW = 368
	hX = 0
	e9 = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[142])))
	IL = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[49])))
	IM = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[30])))
	IN = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[143])))
	dG = Fn9438(m, e9+759552, hX, IK, IL, IM, IN)
	a = m.M
	if dG == hX {
		aR = hW
		aS = O
		aT = hX
		aU = h
		goto l
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hY
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[56])))
	cr = Fn9439(m, IQ, b+52, -2147483647, hY)
	a = m.M
	p3 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < p3 {
		goto bP
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = p4
	if p4 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bP:
	if cr == 0 {
		aR = hW
		aS = O
		aT = hY
		aU = h
		goto l
	}
	IR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	IS = m.G9
	IT = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[144])))
	if IR != IS {
		goto gD
	}
	IU = m.Env.PyDict_SetItem(m, h, p5, cr)
	a = m.M
	p6 = IU
gE:
	p7 = 0
	if p7 <= p6 {
		goto gF
	}
	aA = hW
	aB = O
	aC = p7
	aD = h
	aE = cr
	aF = 0
	goto i
gD:
	IV = m.Env.PyObject_SetItem(m, h, p5, cr)
	a = m.M
	p6 = IV
	goto gE
gF:
	p8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < p8 {
		goto bQ
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = p9
	if p9 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bQ:
	hZ = 372
	h0 = 0
	fa = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[145])))
	IX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[49])))
	IY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[30])))
	IZ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[146])))
	dH = Fn9438(m, fa+759568, h0, IW, IX, IY, IZ)
	a = m.M
	if dH == h0 {
		aR = hZ
		aS = O
		aT = h0
		aU = h
		goto l
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h1
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[56])))
	cs = Fn9439(m, I2, b+52, -2147483647, h1)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < qa {
		goto bR
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = qb
	if qb != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bR:
	if cs == 0 {
		aR = hZ
		aS = O
		aT = h1
		aU = h
		goto l
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I4 = m.G9
	I5 = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[84])))
	if I3 != I4 {
		goto gG
	}
	I6 = m.Env.PyDict_SetItem(m, h, qc, cs)
	a = m.M
	qd = I6
gH:
	qe = 0
	if qe <= qd {
		goto gI
	}
	aA = hZ
	aB = O
	aC = qe
	aD = h
	aE = cs
	aF = 0
	goto i
gG:
	I7 = m.Env.PyObject_SetItem(m, h, qc, cs)
	a = m.M
	qd = I7
	goto gH
gI:
	qf = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qf {
		goto bS
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = qg
	if qg != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bS:
	qh = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[33])))
	I9 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[135])))
	Ja = m.G8
	bD = Fn9440(m, Ja, I9, I8, h)
	a = m.M
	if bD == 0 {
		fF = 325
		fG = O
		fH = h
		goto w
	}
	Jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Fn9446(m, O, bD)
	a = m.M
	qi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < qi {
		goto bT
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = qj
	if qj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bT:
	qk = 0
	ql = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[30])))
	Jd = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[135])))
	Je = m.Env.PyDict_SetItem(m, Jc, Jd, bD)
	a = m.M
	if !(qk <= Je) {
		zd = 325
		ze = h
		zf = bD
		zg = qk
		goto aM
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qm {
		goto bU
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qn
	if qn != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bU:
	qo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qo {
		goto bV
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qp
	if qp != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bV:
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[135])))
	dI = Fn9445(m, Jg)
	a = m.M
	if dI == 0 {
		e = 380
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dI
	h2 = 0
	qq = 380
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == h2 {
		ag = qq
		ah = h2
		ai = dI
		goto h
	}
	qr = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < qr {
		goto bW
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = qs
	if qs != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bW:
	qt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qt {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = qt + 1
gJ:
	aI = Fn9441(m, am)
	a = m.M
	if aI == 0 {
		h3 = 0
		ar = qq
		as = h2
		at = h3
		au = am
		av = am
		aw = h3
		ax = h3
		goto j
	}
	qu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qu {
		goto bX
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qv
	if qv != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bX:
	qw = 380
	aZ = Fn9442(m, aI)
	a = m.M
	if aZ == 0 {
		i8 = qw
		i9 = aI
		ja = am
		goto L
	}
	h4 = 0
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[147])))
	Jh = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[49])))
	aO = Fn9437(m, aZ, aI, qy, qy, Jh, h4)
	a = m.M
	if aO == h4 {
		c8 = qw
		c9 = aI
		da = h4
		db = aZ
		dc = am
		goto q
	}
	if aI == am {
		goto gK
	}
	qz = 0
	Ji = m.G1
	Jj = m.Env.PyDict_SetItemString(m, aO, Ji+83216, am)
	a = m.M
	if !(qz <= Jj) {
		x = 380
		y = aO
		z = aI
		A = 0
		B = aZ
		C = am
		D = qz
		goto d
	}
gK:
	qA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qA {
		goto bY
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qB
	if qB != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bY:
	Jk = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Jl = m.G9
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[36])))
	qE = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[117])))
	if Jk != Jl {
		goto gL
	}
	Jm = m.Env.PyDict_SetItem(m, aO, qE, qD)
	a = m.M
	qF = Jm
gM:
	h5 = 0
	if h5 <= qF {
		goto gN
	}
	l = 382
	n = aO
	o = aI
	p = aZ
	q = h5
	goto b
gL:
	Jn = m.Env.PyObject_SetItem(m, aO, qE, qD)
	a = m.M
	qF = Jn
	goto gM
gN:
	qG = 380
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[147])))
	ct = Fn9440(m, aZ, Jp, aI, aO)
	a = m.M
	if ct == 0 {
		l = qG
		n = aO
		o = aI
		p = aZ
		q = h5
		goto b
	}
	Jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	qH = 0
	qI = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[30])))
	Js = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[147])))
	Jt = m.Env.PyDict_SetItem(m, Jr, Js, ct)
	a = m.M
	if !(qH <= Jt) {
		x = qG
		y = aO
		z = aI
		A = 0
		B = aZ
		C = ct
		D = qH
		goto d
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qJ {
		goto bZ
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qK
	if qK != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bZ:
	qL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qL {
		goto b0
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qM
	if qM != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b0:
	qN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qN {
		goto b1
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qO
	if qO != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b1:
	qP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < qP {
		goto b2
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = qQ
	if qQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
b2:
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[135])))
	dJ = Fn9445(m, Jv)
	a = m.M
	if dJ == 0 {
		e = 385
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	qR = 385
	qS = 0
	an = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if an == 0 {
		aR = qR
		aS = dJ
		aT = qS
		aU = 0
		goto l
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < qT {
		goto b3
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = qU
	if qU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
b3:
	qV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qV {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = qV + 1
gO:
	aJ = Fn9441(m, an)
	a = m.M
	if aJ == 0 {
		aR = qR
		aS = an
		aT = qS
		aU = an
		goto l
	}
	qW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qW {
		goto b4
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qX
	if qX != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b4:
	fb = 385
	a0 = Fn9442(m, aJ)
	a = m.M
	if a0 == 0 {
		i5 = fb
		i6 = aJ
		i7 = an
		goto M
	}
	h6 = 0
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[148])))
	Jw = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[49])))
	aP = Fn9437(m, a0, aJ, qZ, qZ, Jw, h6)
	a = m.M
	if aP == h6 {
		gp = fb
		gq = aJ
		gr = a0
		gs = h6
		gt = an
		goto G
	}
	if aJ == an {
		goto gP
	}
	q0 = 0
	Jx = m.G1
	Jy = m.Env.PyDict_SetItemString(m, aP, Jx+83216, an)
	a = m.M
	if Jy < q0 {
		gu = fb
		gv = aJ
		gw = a0
		gx = q0
		gy = an
		gz = aP
		goto F
	}
gP:
	q1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < q1 {
		goto b5
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = q2
	if q2 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b5:
	h7 = 0
	fc = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[149])))
	JA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[49])))
	JB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[30])))
	JC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[150])))
	dK = Fn9438(m, fc+759584, h7, Jz, JA, JB, JC)
	a = m.M
	if dK == h7 {
		y4 = h7
		goto aO
	}
	JD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h8
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[56])))
	cu = Fn9439(m, JF, b+52, -2147483647, h8)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < q3 {
		goto b6
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = q4
	if q4 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
b6:
	if cu == 0 {
		y4 = h8
		goto aO
	}
	JG = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	JH = m.G9
	JI = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[151])))
	if JG != JH {
		goto gQ
	}
	JJ = m.Env.PyDict_SetItem(m, aP, q5, cu)
	a = m.M
	q6 = JJ
gR:
	q7 = 0
	if q7 <= q6 {
		goto gS
	}
	y6 = q7
	y7 = cu
	y8 = 0
	goto aN
gQ:
	JK = m.Env.PyObject_SetItem(m, aP, q5, cu)
	a = m.M
	q6 = JK
	goto gR
gS:
	q8 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < q8 {
		goto b7
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = q9
	if q9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
b7:
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[148])))
	cv = Fn9440(m, a0, JM, aJ, aP)
	a = m.M
	if cv == 0 {
		i1 = fb
		i2 = aJ
		i3 = a0
		i4 = aP
		goto K
	}
	JN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	ra = 0
	rb = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[30])))
	JP = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[148])))
	JQ = m.Env.PyDict_SetItem(m, JO, JP, cv)
	a = m.M
	if JQ < ra {
		gu = fb
		gv = aJ
		gw = a0
		gx = ra
		gy = cv
		gz = aP
		goto F
	}
	rc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < rc {
		goto b8
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = rd
	if rd != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
b8:
	re = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < re {
		goto b9
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = rf
	if rf != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b9:
	rg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < rg {
		goto ca
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = rh
	if rh != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ca:
	ri = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ri {
		goto cb
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rj
	if rj != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cb:
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[148])))
	dL = Fn9445(m, JS)
	a = m.M
	if dL == 0 {
		e = 395
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	rk = 395
	h9 = 0
	ao = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ao == h9 {
		i5 = rk
		i6 = dL
		i7 = h9
		goto M
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < rl {
		goto cc
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = rm
	if rm != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cc:
	rn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rn {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = rn + 1
gT:
	aK = Fn9441(m, ao)
	a = m.M
	if aK == 0 {
		l = rk
		n = ao
		o = ao
		p = h9
		q = 0
		goto b
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ro {
		goto cd
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rp
	if rp != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cd:
	a1 = Fn9442(m, aK)
	a = m.M
	if a1 == 0 {
		i8 = 395
		i9 = ao
		ja = aK
		goto L
	}
	gf = 395
	ia = 0
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[152])))
	JT = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[49])))
	aQ = Fn9437(m, a1, aK, rr, rr, JT, ia)
	a = m.M
	if aQ == ia {
		iW = gf
		iX = a1
		iY = ao
		iZ = ia
		i0 = aK
		goto N
	}
	if aK == ao {
		goto gU
	}
	rs = 0
	JU = m.G1
	JV = m.Env.PyDict_SetItemString(m, aQ, JU+83216, ao)
	a = m.M
	if JV < rs {
		gu = gf
		gv = a1
		gw = ao
		gx = rs
		gy = aQ
		gz = aK
		goto F
	}
gU:
	rt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rt {
		goto ce
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ru
	if ru != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ce:
	JW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	JX = m.G9
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[36])))
	rx = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[117])))
	if JW != JX {
		goto gV
	}
	JY = m.Env.PyDict_SetItem(m, aQ, rx, rw)
	a = m.M
	ry = JY
gW:
	ib = 0
	if ib <= ry {
		goto gX
	}
	l = 397
	n = a1
	o = ib
	p = aQ
	q = aK
	goto b
gV:
	JZ = m.Env.PyObject_SetItem(m, aQ, rx, rw)
	a = m.M
	ry = JZ
	goto gW
gX:
	J0 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[152])))
	cw = Fn9440(m, a1, J1, aK, aQ)
	a = m.M
	if cw == 0 {
		l = gf
		n = a1
		o = ib
		p = aQ
		q = aK
		goto b
	}
	J2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	rz = 0
	rA = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[30])))
	J4 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[152])))
	J5 = m.Env.PyDict_SetItem(m, J3, J4, cw)
	a = m.M
	if !(rz <= J5) {
		x = gf
		y = a1
		z = cw
		A = rz
		B = aQ
		C = aK
		D = 0
		goto d
	}
	rB = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < rB {
		goto cf
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = rC
	if rC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cf:
	rD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rD {
		goto cg
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = rE
	if rE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cg:
	rF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < rF {
		goto ch
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = rG
	if rG != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ch:
	rH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < rH {
		goto ci
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = rI
	if rI != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ci:
	ic = 0
	id = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[33])))
	rJ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[153])))
	J7 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[49])))
	i = Fn9437(m, ic, J6, rJ, rJ, J7, ic)
	a = m.M
	if i == 0 {
		e = 400
		f = 1
		goto a
	}
	ad = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ad == 0 {
		yZ = 400
		y0 = i
		y1 = ic
		goto bv
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J9 = m.G9
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[36])))
	rM = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[117])))
	if J8 != J9 {
		goto gY
	}
	Ka = m.Env.PyDict_SetItem(m, i, rM, rL)
	a = m.M
	rN = Ka
gZ:
	gg = 0
	if gg <= rN {
		goto g0
	}
	l = 402
	n = ad
	o = gg
	p = 0
	q = i
	goto b
gY:
	Kb = m.Env.PyObject_SetItem(m, i, rM, rL)
	a = m.M
	rN = Kb
	goto gZ
g0:
	gh = 404
	Kc = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[47])))
	bE = Fn9445(m, Kd)
	a = m.M
	if bE == 0 {
		i1 = gh
		i2 = ad
		i3 = gg
		i4 = i
		goto K
	}
	Ke = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[154])))
	Kf = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(Kf)+72))
	if rP == 0 {
		goto g1
	}
	Kg = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, bE, rO)
	a = m.M
	dM = Kg
g2:
	if dM != 0 {
		goto g3
	}
	rQ = 0
	x = gh
	y = ad
	z = gg
	A = rQ
	B = rQ
	C = i
	D = bE
	goto d
g1:
	Kh = m.Env.PyObject_GetAttr(m, bE, rO)
	a = m.M
	dM = Kh
	goto g2
g3:
	rR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rR {
		goto cj
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rS
	if rS != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cj:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ie
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	cx = Fn9439(m, Kj, b+52, -2147483647, ie)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < rT {
		goto ck
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = rU
	if rU != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ck:
	if cx == 0 {
		bS = gh
		bT = ie
		goto p
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Kl = m.G9
	Km = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[120])))
	if Kk != Kl {
		goto g4
	}
	Kn = m.Env.PyDict_SetItem(m, i, rV, cx)
	a = m.M
	rW = Kn
g5:
	rX = 0
	if rX <= rW {
		goto g6
	}
	rY = 0
	x = gh
	y = ad
	z = rY
	A = rX
	B = cx
	C = i
	D = rY
	goto d
g4:
	Ko = m.Env.PyObject_SetItem(m, i, rV, cx)
	a = m.M
	rW = Ko
	goto g5
g6:
	rZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < rZ {
		goto cl
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = r0
	if r0 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cl:
	ig = 406
	r1 = 0
	fd = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[155])))
	Kq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[49])))
	Kr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[30])))
	Ks = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[156])))
	cy = Fn9438(m, fd+759600, 2, Kp, Kq, Kr, Ks)
	a = m.M
	if cy == 0 {
		iW = ig
		iX = ad
		iY = 0
		iZ = r1
		i0 = i
		goto N
	}
	Kt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	cz = Fn9444(m, cy)
	a = m.M
	if cz == 0 {
		dZ = ig
		d0 = ad
		d1 = r1
		d2 = cy
		d3 = i
		goto u
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < r2 {
		goto cm
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = r3
	if r3 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cm:
	Ku = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Kv = m.G9
	Kw = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[123])))
	if Ku != Kv {
		goto g7
	}
	Kx = m.Env.PyDict_SetItem(m, i, r4, cz)
	a = m.M
	r5 = Kx
g8:
	r6 = 0
	if r6 <= r5 {
		goto g9
	}
	r7 = 0
	x = ig
	y = ad
	z = r7
	A = cz
	B = r6
	C = i
	D = r7
	goto d
ha:
	N7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	Fn9446(m, a2, bK)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < u2 {
		goto cn
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = u3
	if u3 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cn:
	u4 = 0
	u5 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[30])))
	N9 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[157])))
	Oa = m.Env.PyDict_SetItem(m, N8, N9, bK)
	a = m.M
	if u4 <= Oa {
		goto hb
	}
	x = iF
	y = N
	z = bK
	A = az
	B = af
	C = u4
	D = 0
	goto d
u:
	u1 = 0
	x = dZ
	y = d0
	z = u1
	A = d1
	B = d2
	C = d3
	D = u1
	goto d
g7:
	Ky = m.Env.PyObject_SetItem(m, i, r4, cz)
	a = m.M
	r5 = Ky
	goto g8
g9:
	r8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < r8 {
		goto co
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = r9
	if r9 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
co:
	sa = 418
	ih = 0
	fe = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[158])))
	KA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[49])))
	KB = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[30])))
	KC = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[159])))
	bm = Fn9438(m, fe+759616, ih, Kz, KA, KB, KC)
	a = m.M
	if bm == ih {
		bS = sa
		bT = ih
		goto p
	}
	KD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	KE = m.Env.PyList_Append(m, ad, bm)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	KG = m.G9
	KH = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[98])))
	if KF != KG {
		goto hc
	}
	KI = m.Env.PyDict_SetItem(m, i, sb, bm)
	a = m.M
	sc = KI
hd:
	sd = 0
	if sc < sd {
		dZ = sa
		d0 = ad
		d1 = bm
		d2 = sd
		d3 = i
		goto u
	}
	se = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < se {
		goto cp
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = sf
	if sf != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cp:
	ii = 424
	ij = 0
	ff = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[160])))
	KL = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[49])))
	KM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[30])))
	KN = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[161])))
	dN = Fn9438(m, ff+759632, ij, KK, KL, KM, KN)
	a = m.M
	if dN == ij {
		bS = ii
		bT = ij
		goto p
	}
	KO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ik
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[56])))
	cA = Fn9439(m, KQ, b+52, -2147483647, ik)
	a = m.M
	sg = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < sg {
		goto cq
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = sh
	if sh != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
cq:
	if cA == 0 {
		bS = ii
		bT = ik
		goto p
	}
	KR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	KS = m.G9
	KT = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[162])))
	if KR != KS {
		goto he
	}
	KU = m.Env.PyDict_SetItem(m, i, si, cA)
	a = m.M
	sj = KU
hf:
	sk = 0
	if sj < sk {
		dZ = ii
		d0 = ad
		d1 = cA
		d2 = sk
		d3 = i
		goto u
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < sl {
		goto cr
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = sm
	if sm != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cr:
	il = 428
	im = 0
	fg = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[163])))
	KX = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[49])))
	KY = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[30])))
	KZ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[164])))
	dO = Fn9438(m, fg+759648, im, KW, KX, KY, KZ)
	a = m.M
	if dO == im {
		bS = il
		bT = im
		goto p
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = in
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[56])))
	cB = Fn9439(m, K2, b+52, -2147483647, in)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < sn {
		goto cs
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = so
	if so != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cs:
	if cB == 0 {
		bS = il
		bT = in
		goto p
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K4 = m.G9
	K5 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[165])))
	if K3 != K4 {
		goto hg
	}
	K6 = m.Env.PyDict_SetItem(m, i, sp, cB)
	a = m.M
	sq = K6
hh:
	sr = 0
	if sq < sr {
		dZ = il
		d0 = ad
		d1 = cB
		d2 = sr
		d3 = i
		goto u
	}
	ss = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ss {
		goto ct
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = st
	if st != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ct:
	io = 432
	ip = 0
	fh = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[166])))
	K9 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[49])))
	La = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[30])))
	Lb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[167])))
	dP = Fn9438(m, fh+759664, ip, K8, K9, La, Lb)
	a = m.M
	if dP == ip {
		bS = io
		bT = ip
		goto p
	}
	Lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iq
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[56])))
	cC = Fn9439(m, Le, b+52, -2147483647, iq)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < su {
		goto cu
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = sv
	if sv != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
cu:
	if cC == 0 {
		bS = io
		bT = iq
		goto p
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Lg = m.G9
	Lh = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[168])))
	if Lf != Lg {
		goto hi
	}
	Li = m.Env.PyDict_SetItem(m, i, sw, cC)
	a = m.M
	sx = Li
hj:
	sy = 0
	if sx < sy {
		dZ = io
		d0 = ad
		d1 = cC
		d2 = sy
		d3 = i
		goto u
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < sz {
		goto cv
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = sA
	if sA != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cv:
	sB = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[33])))
	Ll = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[153])))
	Lm = m.G8
	bF = Fn9440(m, Lm, Ll, Lk, i)
	a = m.M
	if bF != 0 {
		goto hk
	}
	sC = 0
	l = 400
	n = ad
	o = sC
	p = sC
	q = i
	goto b
hc:
	KJ = m.Env.PyObject_SetItem(m, i, sb, bm)
	a = m.M
	sc = KJ
	goto hd
he:
	KV = m.Env.PyObject_SetItem(m, i, si, cA)
	a = m.M
	sj = KV
	goto hf
hg:
	K7 = m.Env.PyObject_SetItem(m, i, sp, cB)
	a = m.M
	sq = K7
	goto hh
hi:
	Lj = m.Env.PyObject_SetItem(m, i, sw, cC)
	a = m.M
	sx = Lj
	goto hj
hk:
	Ln = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	Fn9446(m, ad, bF)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < sD {
		goto cw
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = sE
	if sE != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cw:
	sF = 0
	sG = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[30])))
	Lp = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[153])))
	Lq = m.Env.PyDict_SetItem(m, Lo, Lp, bF)
	a = m.M
	if !(sF <= Lq) {
		cZ = 400
		c0 = bF
		c1 = i
		c2 = sF
		goto s
	}
	sH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < sH {
		goto cx
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = sI
	if sI != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cx:
	sJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < sJ {
		goto cy
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = sK
	if sK != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cy:
	ir = 0
	is = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[33])))
	sL = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[169])))
	Ls = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[49])))
	F = Fn9437(m, ir, Lr, sL, sL, Ls, ir)
	a = m.M
	if F == 0 {
		e = 437
		f = 1
		goto a
	}
	sM = 437
	ay = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ay == 0 {
		it = 0
		ev = sM
		ew = ir
		ex = it
		ey = F
		ez = it
		eA = it
		goto C
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Lu = m.G9
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[36])))
	sP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[117])))
	if Lt != Lu {
		goto hl
	}
	Lv = m.Env.PyDict_SetItem(m, F, sP, sO)
	a = m.M
	sQ = Lv
hm:
	iu = 0
	if iu <= sQ {
		goto hn
	}
	cZ = 442
	c0 = ay
	c1 = F
	c2 = iu
	goto s
hl:
	Lw = m.Env.PyObject_SetItem(m, F, sP, sO)
	a = m.M
	sQ = Lw
	goto hm
hn:
	fi = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[170])))
	Ly = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[49])))
	Lz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[30])))
	LA = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[171])))
	cD = Fn9438(m, fi+759680, 2, Lx, Ly, Lz, LA)
	a = m.M
	if cD == 0 {
		cZ = 444
		c0 = ay
		c1 = F
		c2 = iu
		goto s
	}
	LB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	cE = Fn9444(m, cD)
	a = m.M
	if cE == 0 {
		iW = 444
		iX = cD
		iY = 0
		iZ = ay
		i0 = F
		goto N
	}
	sR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sR {
		goto cz
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sS
	if sS != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cz:
	LC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	LD = m.G9
	LE = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[123])))
	if LC != LD {
		goto ho
	}
	LF = m.Env.PyDict_SetItem(m, F, sT, cE)
	a = m.M
	sU = LF
hp:
	sV = 0
	if sV <= sU {
		goto hq
	}
	aA = 444
	aB = cE
	aC = ay
	aD = sV
	aE = F
	aF = 0
	goto i
ho:
	LG = m.Env.PyObject_SetItem(m, F, sT, cE)
	a = m.M
	sU = LG
	goto hp
hq:
	sW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sW {
		goto cA
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = sX
	if sX != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cA:
	sY = 0
	fj = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[172])))
	LI = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[49])))
	LJ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[30])))
	LK = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[173])))
	bn = Fn9438(m, fj+759696, sY, LH, LI, LJ, LK)
	a = m.M
	if bn == 0 {
		cZ = 457
		c0 = ay
		c1 = F
		c2 = sY
		goto s
	}
	LL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	LM = m.Env.PyList_Append(m, ay, bn)
	a = m.M
	LN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	LO = m.G9
	LP = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[98])))
	if LN != LO {
		goto hr
	}
	LQ = m.Env.PyDict_SetItem(m, F, sZ, bn)
	a = m.M
	s0 = LQ
hs:
	s1 = 0
	if s1 <= s0 {
		goto ht
	}
	aA = 457
	aB = bn
	aC = ay
	aD = s1
	aE = F
	aF = 0
	goto i
hr:
	LR = m.Env.PyObject_SetItem(m, F, sZ, bn)
	a = m.M
	s0 = LR
	goto hs
ht:
	s2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < s2 {
		goto cB
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = s3
	if s3 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cB:
	iv = 0
	fk = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[174])))
	LT = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[49])))
	LU = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[30])))
	LV = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[175])))
	dQ = Fn9438(m, fk+759712, iv, LS, LT, LU, LV)
	a = m.M
	if dQ == iv {
		yX = iv
		goto bw
	}
	LW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	LX = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[56])))
	cF = Fn9439(m, LY, b+52, -2147483647, iw)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < s4 {
		goto cC
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = s5
	if s5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cC:
	if cF == 0 {
		yX = iw
		goto bw
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	L0 = m.G9
	L3 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[176])))
	if LZ != L0 {
		goto hu
	}
	L5 = m.Env.PyDict_SetItem(m, F, s6, cF)
	a = m.M
	s7 = L5
hv:
	s8 = 0
	if s8 <= s7 {
		goto hw
	}
	aA = 461
	aB = cF
	aC = ay
	aD = s8
	aE = F
	aF = 0
	goto i
hu:
	L7 = m.Env.PyObject_SetItem(m, F, s6, cF)
	a = m.M
	s7 = L7
	goto hv
hw:
	s9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < s9 {
		goto cD
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ta
	if ta != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cD:
	tb = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[33])))
	Mb = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[169])))
	Mc = m.G8
	bG = Fn9440(m, Mc, Mb, Ma, F)
	a = m.M
	if bG == 0 {
		cZ = sM
		c0 = ay
		c1 = F
		c2 = 0
		goto s
	}
	Md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Fn9446(m, ay, bG)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < tc {
		goto cE
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = td
	if td != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cE:
	te = 0
	tf = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[30])))
	Mf = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[169])))
	Mg = m.Env.PyDict_SetItem(m, Me, Mf, bG)
	a = m.M
	if !(te <= Mg) {
		Y = 437
		Z = bG
		aa = te
		ab = F
		ac = 0
		goto f
	}
	tg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < tg {
		goto cF
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = th
	if th != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cF:
	ti = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ti {
		goto cG
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = tj
	if tj != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cG:
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[169])))
	dR = Fn9445(m, Mi)
	a = m.M
	if dR == 0 {
		e = 466
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dR
	ap = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ap == 0 {
		yZ = 466
		y0 = dR
		y1 = 0
		goto bv
	}
	tk = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < tk {
		goto cH
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = tl
	if tl != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
cH:
	tm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < tm {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = tm + 1
hx:
	gi = 466
	w = Fn9441(m, ap)
	a = m.M
	if w == 0 {
		tn = 0
		Y = gi
		Z = ap
		aa = tn
		ab = ap
		ac = tn
		goto f
	}
	to = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < to {
		goto cI
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = tp
	if tp != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	I = Fn9442(m, w)
	a = m.M
	if I == 0 {
		aR = gi
		aS = ap
		aT = w
		aU = 0
		goto l
	}
	tq = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[177])))
	Mj = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[49])))
	j = Fn9437(m, I, w, ts, ts, Mj, tq)
	a = m.M
	if j == 0 {
		a3 = gi
		a4 = tq
		a5 = ap
		a6 = w
		a7 = 0
		a8 = I
		goto m
	}
	if w == ap {
		goto hy
	}
	tt = 0
	Mk = m.G1
	Ml = m.Env.PyDict_SetItemString(m, j, Mk+83216, ap)
	a = m.M
	if Ml < tt {
		a3 = gi
		a4 = tt
		a5 = ap
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
hy:
	tu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < tu {
		goto cJ
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = tv
	if tv != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cJ:
	tw = 0
	P = m.Env.PyList_New(m, tw)
	a = m.M
	if P == 0 {
		tx = 0
		ar = 466
		as = tx
		at = w
		au = j
		av = I
		aw = tx
		ax = tw
		goto j
	}
	ix = 468
	Mm = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[47])))
	bH = Fn9445(m, Mn)
	a = m.M
	if bH == 0 {
		c8 = ix
		c9 = P
		da = w
		db = j
		dc = I
		goto q
	}
	Mo = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[178])))
	Mp = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(Mp)+72))
	if tz == 0 {
		goto hz
	}
	Mq = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, bH, ty)
	a = m.M
	dS = Mq
hA:
	if dS == 0 {
		a3 = ix
		a4 = bH
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	tA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < tA {
		goto cK
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = tB
	if tB != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cK:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iy
	Ms = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	cG = Fn9439(m, Mt, b+52, -2147483647, iy)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < tC {
		goto cL
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = tD
	if tD != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cL:
	if cG == 0 {
		a3 = ix
		a4 = iy
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Mv = m.G9
	Mw = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[120])))
	if Mu != Mv {
		goto hB
	}
	Mx = m.Env.PyDict_SetItem(m, j, tE, cG)
	a = m.M
	tF = Mx
hC:
	tG = 0
	if tG <= tF {
		goto hD
	}
	x = 468
	y = cG
	z = P
	A = w
	B = j
	C = I
	D = tG
	goto d
hz:
	Mr = m.Env.PyObject_GetAttr(m, bH, ty)
	a = m.M
	dS = Mr
	goto hA
hB:
	My = m.Env.PyObject_SetItem(m, j, tE, cG)
	a = m.M
	tF = My
	goto hC
hD:
	tH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < tH {
		goto cM
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tI
	if tI != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cM:
	tJ = 0
	fl = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[179])))
	MA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[49])))
	MB = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[30])))
	MC = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[180])))
	bo = Fn9438(m, fl+759728, tJ, Mz, MA, MB, MC)
	a = m.M
	if bo == 0 {
		aA = 470
		aB = P
		aC = w
		aD = j
		aE = I
		aF = tJ
		goto i
	}
	MD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	ME = m.Env.PyList_Append(m, P, bo)
	a = m.M
	MF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	MG = m.G9
	MH = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[98])))
	if MF != MG {
		goto hE
	}
	MI = m.Env.PyDict_SetItem(m, j, tK, bo)
	a = m.M
	tL = MI
hF:
	tM = 0
	if tM <= tL {
		goto hG
	}
	x = 470
	y = bo
	z = P
	A = w
	B = j
	C = I
	D = tM
	goto d
hE:
	MJ = m.Env.PyObject_SetItem(m, j, tK, bo)
	a = m.M
	tL = MJ
	goto hF
hG:
	tN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tN {
		goto cN
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tO
	if tO != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cN:
	tP = 475
	iz = 0
	fm = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[181])))
	ML = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[49])))
	MM = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[30])))
	MN = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[182])))
	dT = Fn9438(m, fm+759744, iz, MK, ML, MM, MN)
	a = m.M
	if dT == iz {
		a3 = tP
		a4 = iz
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	MO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iA
	MP = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[56])))
	cH = Fn9439(m, MQ, b+52, -2147483647, iA)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < tQ {
		goto cO
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = tR
	if tR != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
cO:
	if cH == 0 {
		a3 = tP
		a4 = iA
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	MR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	MS = m.G9
	MT = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[183])))
	if MR != MS {
		goto hH
	}
	MU = m.Env.PyDict_SetItem(m, j, tS, cH)
	a = m.M
	tT = MU
hI:
	tU = 0
	if tU <= tT {
		goto hJ
	}
	x = 475
	y = cH
	z = P
	A = w
	B = j
	C = I
	D = tU
	goto d
hH:
	MV = m.Env.PyObject_SetItem(m, j, tS, cH)
	a = m.M
	tT = MV
	goto hI
hJ:
	tV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < tV {
		goto cP
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = tW
	if tW != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cP:
	tX = 479
	iB = 0
	fn = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[184])))
	MX = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[49])))
	MY = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[30])))
	MZ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[185])))
	dU = Fn9438(m, fn+759760, iB, MW, MX, MY, MZ)
	a = m.M
	if dU == iB {
		a3 = tX
		a4 = iB
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	M0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iC
	M1 = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[56])))
	cI = Fn9439(m, M2, b+52, -2147483647, iC)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < tY {
		goto cQ
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = tZ
	if tZ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cQ:
	if cI == 0 {
		a3 = tX
		a4 = iC
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	M4 = m.G9
	M5 = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[186])))
	if M3 != M4 {
		goto hK
	}
	M6 = m.Env.PyDict_SetItem(m, j, t0, cI)
	a = m.M
	t1 = M6
hL:
	t2 = 0
	if t2 <= t1 {
		goto hM
	}
	x = 479
	y = cI
	z = P
	A = w
	B = j
	C = I
	D = t2
	goto d
hK:
	M7 = m.Env.PyObject_SetItem(m, j, t0, cI)
	a = m.M
	t1 = M7
	goto hL
hM:
	t3 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < t3 {
		goto cR
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = t4
	if t4 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cR:
	t5 = 483
	iD = 0
	fo = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[187])))
	M9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[49])))
	Na = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[30])))
	Nb = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[188])))
	dV = Fn9438(m, fo+759776, iD, M8, M9, Na, Nb)
	a = m.M
	if dV == iD {
		a3 = t5
		a4 = iD
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	Nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[56])))
	cJ = Fn9439(m, Ne, b+52, -2147483647, iE)
	a = m.M
	t6 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < t6 {
		goto cS
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = t7
	if t7 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cS:
	if cJ == 0 {
		a3 = t5
		a4 = iE
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	Nf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Ng = m.G9
	Nh = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[189])))
	if Nf != Ng {
		goto hN
	}
	Ni = m.Env.PyDict_SetItem(m, j, t8, cJ)
	a = m.M
	t9 = Ni
hO:
	ua = 0
	if ua <= t9 {
		goto hP
	}
	x = 483
	y = cJ
	z = P
	A = w
	B = j
	C = I
	D = ua
	goto d
hN:
	Nj = m.Env.PyObject_SetItem(m, j, t8, cJ)
	a = m.M
	t9 = Nj
	goto hO
hP:
	ub = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ub {
		goto cT
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = uc
	if uc != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cT:
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[177])))
	bI = Fn9440(m, I, Nl, w, j)
	a = m.M
	if bI == 0 {
		aA = 466
		aB = P
		aC = w
		aD = j
		aE = I
		aF = 0
		goto i
	}
	Nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	Fn9446(m, P, bI)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ud {
		goto cU
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ue
	if ue != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cU:
	uf = 0
	ug = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[30])))
	No = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[177])))
	Np = m.Env.PyDict_SetItem(m, Nn, No, bI)
	a = m.M
	if !(uf <= Np) {
		x = 466
		y = bI
		z = uf
		A = w
		B = j
		C = I
		D = 0
		goto d
	}
	uh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < uh {
		goto cV
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ui
	if ui != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cV:
	uj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < uj {
		goto cW
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = uk
	if uk != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cW:
	ul = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ul {
		goto cX
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = um
	if um != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cX:
	un = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < un {
		goto cY
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = uo
	if uo != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cY:
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[169])))
	dW = Fn9445(m, Nr)
	a = m.M
	if dW == 0 {
		e = 488
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dW
	aq = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aq == 0 {
		up = 0
		gE = 488
		gF = up
		gG = dW
		gH = up
		goto Z
	}
	uq = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < uq {
		goto cZ
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ur
	if ur != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cZ:
	us = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < us {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = us + 1
hQ:
	af = Fn9441(m, aq)
	a = m.M
	if af == 0 {
		cZ = 488
		c0 = aq
		c1 = aq
		c2 = 0
		goto s
	}
	ut = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ut {
		goto c0
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uu
	if uu != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
c0:
	uv = 488
	az = Fn9442(m, af)
	a = m.M
	if az == 0 {
		zd = uv
		ze = af
		zf = aq
		zg = 0
		goto aM
	}
	uw = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[157])))
	Ns = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[49])))
	N = Fn9437(m, az, af, uy, uy, Ns, uw)
	a = m.M
	if N == 0 {
		uz = 0
		ar = uv
		as = uw
		at = az
		au = af
		av = aq
		aw = uz
		ax = uz
		goto j
	}
	if af == aq {
		goto hR
	}
	uA = 0
	Nt = m.G1
	Nu = m.Env.PyDict_SetItemString(m, N, Nt+83216, aq)
	a = m.M
	if !(uA <= Nu) {
		x = 488
		y = N
		z = uA
		A = az
		B = af
		C = aq
		D = 0
		goto d
	}
hR:
	uB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < uB {
		goto c1
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uC
	if uC != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
c1:
	iF = 488
	a2 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if a2 == 0 {
		gp = iF
		gq = N
		gr = 0
		gs = az
		gt = af
		goto G
	}
	Nv = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[47])))
	bJ = Fn9445(m, Nw)
	a = m.M
	if bJ == 0 {
		goto by
	}
	Nx = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[190])))
	Ny = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(Ny)+72))
	if uE == 0 {
		goto hS
	}
	Nz = m.T0[uE].(func(*base.Module, int32, int32) int32)(m, bJ, uD)
	a = m.M
	dX = Nz
hT:
	if dX != 0 {
		goto hU
	}
	uF = 0
	dd = 490
	bU = N
	de = uF
	df = az
	dg = af
	dh = a2
	di = uF
	dj = bJ
	goto t
hS:
	NA = m.Env.PyObject_GetAttr(m, bJ, uD)
	a = m.M
	dX = NA
	goto hT
hU:
	uG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < uG {
		goto c2
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uH
	if uH != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
c2:
	uI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uI
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dX
	cK = Fn9439(m, NC, b+52, -2147483647, uI)
	a = m.M
	uJ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < uJ {
		goto c3
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = uK
	if uK != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
c3:
	if cK == 0 {
		goto by
	}
	ND = *(*int32)(unsafe.Add(a, uint32(N)+4))
	NE = m.G9
	NF = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[120])))
	if ND != NE {
		goto hV
	}
	NG = m.Env.PyDict_SetItem(m, N, uL, cK)
	a = m.M
	uM = NG
hW:
	if 0 <= uM {
		goto hX
	}
	yU = cK
	goto bx
hV:
	NH = m.Env.PyObject_SetItem(m, N, uL, cK)
	a = m.M
	uM = NH
	goto hW
hX:
	uN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < uN {
		goto c4
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = uO
	if uO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
c4:
	fp = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[191])))
	NJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[49])))
	NK = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[30])))
	NL = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[192])))
	bp = Fn9438(m, fp+759792, 0, NI, NJ, NK, NL)
	a = m.M
	if bp == 0 {
		yS = 0
		goto bz
	}
	NM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	NN = m.Env.PyList_Append(m, a2, bp)
	a = m.M
	NO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	NP = m.G9
	NQ = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[98])))
	if NO != NP {
		goto hY
	}
	NR = m.Env.PyDict_SetItem(m, N, uP, bp)
	a = m.M
	uQ = NR
hZ:
	if 0 <= uQ {
		goto h0
	}
	yS = bp
	goto bz
hY:
	NS = m.Env.PyObject_SetItem(m, N, uP, bp)
	a = m.M
	uQ = NS
	goto hZ
h0:
	uR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < uR {
		goto c5
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = uS
	if uS != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
c5:
	fq = m.G1
	uT = 0
	NT = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[193])))
	NU = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[49])))
	NV = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[30])))
	NW = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[194])))
	dY = Fn9438(m, fq+759808, uT, NT, NU, NV, NW)
	a = m.M
	if dY == uT {
		goto bB
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	uU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uU
	NY = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[56])))
	cL = Fn9439(m, NZ, b+52, -2147483647, uU)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < uV {
		goto c6
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = uW
	if uW != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
c6:
	if cL == 0 {
		goto bB
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	N1 = m.G9
	N2 = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[195])))
	if N0 != N1 {
		goto h1
	}
	N3 = m.Env.PyDict_SetItem(m, N, uX, cL)
	a = m.M
	uY = N3
h2:
	if 0 <= uY {
		goto h3
	}
	yQ = cL
	goto bA
h1:
	N4 = m.Env.PyObject_SetItem(m, N, uX, cL)
	a = m.M
	uY = N4
	goto h2
h3:
	uZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < uZ {
		goto c7
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = u0
	if u0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
c7:
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[157])))
	bK = Fn9440(m, az, N6, af, N)
	a = m.M
	if bK != 0 {
		goto ha
	}
	dZ = iF
	d0 = N
	d1 = az
	d2 = af
	d3 = a2
	goto u
hb:
	u6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < u6 {
		goto c8
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = u7
	if u7 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
c8:
	u8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < u8 {
		goto c9
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = u9
	if u9 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c9:
	va = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < va {
		goto da
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = vb
	if vb != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
da:
	vc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vc {
		goto db
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vd
	if vd != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
db:
	iG = 0
	iH = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[33])))
	ve = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[196])))
	Oc = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[49])))
	r = Fn9437(m, iG, Ob, ve, ve, Oc, iG)
	a = m.M
	if r == 0 {
		e = 502
		f = 1
		goto a
	}
	iI = 502
	vf = 0
	ae = m.Env.PyList_New(m, vf)
	a = m.M
	if ae == vf {
		ag = iI
		ah = iG
		ai = r
		goto h
	}
	Od = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Oe = m.G9
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[36])))
	vi = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[117])))
	if Od != Oe {
		goto h4
	}
	Of = m.Env.PyDict_SetItem(m, r, vi, vh)
	a = m.M
	vj = Of
h5:
	gj = 0
	if gj <= vj {
		goto h6
	}
	fB = 504
	fC = ae
	fD = r
	fE = gj
	goto x
h4:
	Og = m.Env.PyObject_SetItem(m, r, vi, vh)
	a = m.M
	vj = Og
	goto h5
h6:
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[47])))
	bL = Fn9445(m, Oi)
	a = m.M
	if bL == 0 {
		fB = 506
		fC = ae
		fD = r
		fE = gj
		goto x
	}
	Oj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[197])))
	Ok = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	vl = *(*int32)(unsafe.Add(a, uint32(Ok)+72))
	if vl == 0 {
		goto h7
	}
	Ol = m.T0[vl].(func(*base.Module, int32, int32) int32)(m, bL, vk)
	a = m.M
	d4 = Ol
h8:
	if d4 != 0 {
		goto h9
	}
	vm = 0
	ar = 506
	as = vm
	at = ae
	au = r
	av = bL
	aw = vm
	ax = gj
	goto j
h7:
	Om = m.Env.PyObject_GetAttr(m, bL, vk)
	a = m.M
	d4 = Om
	goto h8
h9:
	vn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < vn {
		goto dc
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = vo
	if vo != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dc:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iJ
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	cM = Fn9439(m, Oo, b+52, -2147483647, iJ)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < vp {
		goto dd
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = vq
	if vq != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
dd:
	if cM == 0 {
		c3 = 506
		c4 = iJ
		c5 = ae
		c6 = r
		c7 = 0
		goto r
	}
	Op = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Oq = m.G9
	Or = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[120])))
	if Op != Oq {
		goto ia
	}
	Os = m.Env.PyDict_SetItem(m, r, vr, cM)
	a = m.M
	vs = Os
ib:
	vt = 0
	if vt <= vs {
		goto ic
	}
	gp = 506
	gq = cM
	gr = vt
	gs = ae
	gt = r
	goto G
ia:
	Ot = m.Env.PyObject_SetItem(m, r, vr, cM)
	a = m.M
	vs = Ot
	goto ib
ic:
	vu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < vu {
		goto de
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = vv
	if vv != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
de:
	fr = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[198])))
	Ov = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[49])))
	Ow = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[30])))
	Ox = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[199])))
	cN = Fn9438(m, fr+759824, 2, Ou, Ov, Ow, Ox)
	a = m.M
	if cN == 0 {
		fB = 508
		fC = ae
		fD = r
		fE = 0
		goto x
	}
	Oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	cO = Fn9444(m, cN)
	a = m.M
	if cO == 0 {
		gp = 508
		gq = cN
		gr = 0
		gs = ae
		gt = r
		goto G
	}
	vw = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < vw {
		goto df
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = vx
	if vx != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
df:
	Oz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	OA = m.G9
	OB = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[123])))
	if Oz != OA {
		goto id
	}
	OC = m.Env.PyDict_SetItem(m, r, vy, cO)
	a = m.M
	vz = OC
ie:
	vA = 0
	if vA <= vz {
		goto ig
	}
	vB = 0
	ar = 508
	as = vB
	at = ae
	au = r
	av = vB
	aw = cO
	ax = vA
	goto j
id:
	OD = m.Env.PyObject_SetItem(m, r, vy, cO)
	a = m.M
	vz = OD
	goto ie
ig:
	vC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < vC {
		goto dg
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = vD
	if vD != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dg:
	vE = 0
	fs = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[200])))
	OF = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[49])))
	OG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[30])))
	OH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[201])))
	bq = Fn9438(m, fs+759840, vE, OE, OF, OG, OH)
	a = m.M
	if bq == 0 {
		c3 = 514
		c4 = vE
		c5 = ae
		c6 = r
		c7 = 0
		goto r
	}
	OI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	OJ = m.Env.PyList_Append(m, ae, bq)
	a = m.M
	OK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	OL = m.G9
	OM = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[98])))
	if OK != OL {
		goto ih
	}
	ON = m.Env.PyDict_SetItem(m, r, vF, bq)
	a = m.M
	vG = ON
ii:
	vH = 0
	if vH <= vG {
		goto ij
	}
	vI = 0
	ar = 514
	as = vH
	at = ae
	au = r
	av = vI
	aw = bq
	ax = vI
	goto j
ih:
	OO = m.Env.PyObject_SetItem(m, r, vF, bq)
	a = m.M
	vG = OO
	goto ii
ij:
	vJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < vJ {
		goto dh
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = vK
	if vK != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dh:
	iK = 0
	ft = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[202])))
	OQ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[49])))
	OR = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[30])))
	OS = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[203])))
	d5 = Fn9438(m, ft+759856, iK, OP, OQ, OR, OS)
	a = m.M
	if d5 == iK {
		yP = iK
		goto bC
	}
	OT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iL
	OU = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[56])))
	cP = Fn9439(m, OV, b+52, -2147483647, iL)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < vL {
		goto di
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = vM
	if vM != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
di:
	if cP == 0 {
		yP = iL
		goto bC
	}
	OW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	OX = m.G9
	OY = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[204])))
	if OW != OX {
		goto ik
	}
	OZ = m.Env.PyDict_SetItem(m, r, vN, cP)
	a = m.M
	vO = OZ
il:
	vP = 0
	if vP <= vO {
		goto im
	}
	vQ = 0
	ar = 518
	as = vP
	at = ae
	au = r
	av = vQ
	aw = cP
	ax = vQ
	goto j
ik:
	O0 = m.Env.PyObject_SetItem(m, r, vN, cP)
	a = m.M
	vO = O0
	goto il
im:
	vR = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < vR {
		goto dj
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = vS
	if vS != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dj:
	vT = m.G1
	O1 = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[33])))
	O2 = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[196])))
	O3 = m.G8
	bM = Fn9440(m, O3, O2, O1, r)
	a = m.M
	if bM == 0 {
		fB = iI
		fC = ae
		fD = r
		fE = 0
		goto x
	}
	O4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Fn9446(m, ae, bM)
	a = m.M
	vU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < vU {
		goto dk
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = vV
	if vV != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dk:
	vW = 0
	vX = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[30])))
	O6 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[196])))
	O7 = m.Env.PyDict_SetItem(m, O5, O6, bM)
	a = m.M
	if !(vW <= O7) {
		iM = 0
		ar = iI
		as = vW
		at = iM
		au = r
		av = iM
		aw = bM
		ax = iM
		goto j
	}
	vY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < vY {
		goto dl
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = vZ
	if vZ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dl:
	v0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v0 {
		goto dm
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = v1
	if v1 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dm:
	v2 = 0
	iN = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[33])))
	v3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[205])))
	O9 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[49])))
	K = Fn9437(m, v2, O8, v3, v3, O9, v2)
	a = m.M
	if K == 0 {
		e = 523
		f = 1
		goto a
	}
	Pa = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Pb = m.G9
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[36])))
	v6 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[117])))
	if Pa != Pb {
		goto in
	}
	Pc = m.Env.PyDict_SetItem(m, K, v6, v5)
	a = m.M
	v7 = Pc
io:
	iO = 0
	if iO <= v7 {
		goto ip
	}
	s = 525
	t = K
	u = iO
	goto c
in:
	Pd = m.Env.PyObject_SetItem(m, K, v6, v5)
	a = m.M
	v7 = Pd
	goto io
ip:
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[47])))
	bN = Fn9445(m, Pf)
	a = m.M
	if bN == 0 {
		s = 526
		t = K
		u = iO
		goto c
	}
	Pg = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[206])))
	Ph = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	v9 = *(*int32)(unsafe.Add(a, uint32(Ph)+72))
	if v9 == 0 {
		goto iq
	}
	Pi = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, bN, v8)
	a = m.M
	d6 = Pi
ir:
	if d6 != 0 {
		goto is
	}
	fF = 526
	fG = bN
	fH = K
	goto w
iq:
	Pj = m.Env.PyObject_GetAttr(m, bN, v8)
	a = m.M
	d6 = Pj
	goto ir
is:
	wa = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < wa {
		goto dn
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = wb
	if wb != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dn:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iP
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d6
	cQ = Fn9439(m, Pl, b+52, -2147483647, iP)
	a = m.M
	wc = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < wc {
		goto do
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = wd
	if wd != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
do:
	we = 526
	if cQ == 0 {
		ag = we
		ah = iP
		ai = K
		goto h
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Pn = m.G9
	Po = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[120])))
	if Pm != Pn {
		goto it
	}
	Pp = m.Env.PyDict_SetItem(m, K, wf, cQ)
	a = m.M
	wg = Pp
iu:
	wh = 0
	if wh <= wg {
		goto iv
	}
	iQ = 0
	ar = we
	as = wh
	at = iQ
	au = K
	av = iQ
	aw = cQ
	ax = iQ
	goto j
it:
	Pq = m.Env.PyObject_SetItem(m, K, wf, cQ)
	a = m.M
	wg = Pq
	goto iu
iv:
	wi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < wi {
		goto dp
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = wj
	if wj != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dp:
	iR = 0
	wk = 528
	fu = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[207])))
	Ps = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[49])))
	Pt = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[30])))
	Pu = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[208])))
	cR = Fn9438(m, fu+759872, 2, Pr, Ps, Pt, Pu)
	a = m.M
	if cR == iR {
		ag = wk
		ah = iR
		ai = K
		goto h
	}
	Pv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	cS = Fn9444(m, cR)
	a = m.M
	if cS == 0 {
		iS = 0
		ar = wk
		as = iR
		at = iS
		au = K
		av = iS
		aw = cR
		ax = iS
		goto j
	}
	wl = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < wl {
		goto dq
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = wm
	if wm != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dq:
	Pw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Px = m.G9
	Py = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[123])))
	if Pw != Px {
		goto iw
	}
	Pz = m.Env.PyDict_SetItem(m, K, wn, cS)
	a = m.M
	wo = Pz
ix:
	wp = 0
	if wp <= wo {
		goto iy
	}
	l = 528
	n = cS
	o = wp
	p = K
	q = 0
	goto b
iw:
	PA = m.Env.PyObject_SetItem(m, K, wn, cS)
	a = m.M
	wo = PA
	goto ix
iy:
	wq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < wq {
		goto dr
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = wr
	if wr != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dr:
	ws = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[33])))
	PC = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[205])))
	PD = m.G8
	cT = Fn9440(m, PD, PC, PB, K)
	a = m.M
	if cT == 0 {
		s = 523
		t = K
		u = 0
		goto c
	}
	PE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	wt = 0
	wu = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[30])))
	PG = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[205])))
	PH = m.Env.PyDict_SetItem(m, PF, PG, cT)
	a = m.M
	if !(wt <= PH) {
		l = 523
		n = cT
		o = wt
		p = K
		q = 0
		goto b
	}
	wv = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < wv {
		goto ds
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ww
	if ww != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
ds:
	wx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < wx {
		goto dt
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = wy
	if wy != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
dt:
	wz = 0
	iT = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[33])))
	wA = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[209])))
	PJ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[49])))
	L = Fn9437(m, wz, PI, wA, wA, PJ, wz)
	a = m.M
	if L == 0 {
		e = 535
		f = 1
		goto a
	}
	PK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	PL = m.G9
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[36])))
	wD = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[117])))
	if PK != PL {
		goto iz
	}
	PM = m.Env.PyDict_SetItem(m, L, wD, wC)
	a = m.M
	wE = PM
iA:
	gk = 0
	if gk <= wE {
		goto iB
	}
	s = 537
	t = L
	u = gk
	goto c
iz:
	PN = m.Env.PyObject_SetItem(m, L, wD, wC)
	a = m.M
	wE = PN
	goto iA
iB:
	iU = 538
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[47])))
	bO = Fn9445(m, PP)
	a = m.M
	if bO == 0 {
		s = iU
		t = L
		u = gk
		goto c
	}
	PQ = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[210])))
	PR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	wG = *(*int32)(unsafe.Add(a, uint32(PR)+72))
	if wG == 0 {
		goto iC
	}
	PS = m.T0[wG].(func(*base.Module, int32, int32) int32)(m, bO, wF)
	a = m.M
	d7 = PS
iD:
	if d7 != 0 {
		goto iE
	}
	c3 = iU
	c4 = 0
	c5 = bO
	c6 = L
	c7 = gk
	goto r
iC:
	PT = m.Env.PyObject_GetAttr(m, bO, wF)
	a = m.M
	d7 = PT
	goto iD
iE:
	wH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < wH {
		goto du
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = wI
	if wI != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
du:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iV
	PU = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	cU = Fn9439(m, PV, b+52, -2147483647, iV)
	a = m.M
	wJ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < wJ {
		goto dv
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = wK
	if wK != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
dv:
	if cU == 0 {
		ag = iU
		ah = iV
		ai = L
		goto h
	}
	PW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	PX = m.G9
	PY = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[120])))
	if PW != PX {
		goto iF
	}
	PZ = m.Env.PyDict_SetItem(m, L, wL, cU)
	a = m.M
	wM = PZ
iG:
	wN = 0
	if wN <= wM {
		goto iH
	}
	l = 538
	n = cU
	o = wN
	p = L
	q = 0
	goto b
iF:
	P0 = m.Env.PyObject_SetItem(m, L, wL, cU)
	a = m.M
	wM = P0
	goto iG
iH:
	wO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < wO {
		goto dw
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = wP
	if wP != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dw:
	fv = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[211])))
	P2 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[49])))
	P3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[30])))
	P4 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[212])))
	cV = Fn9438(m, fv+759888, 2, P1, P2, P3, P4)
	a = m.M
	if cV == 0 {
		s = 540
		t = L
		u = 0
		goto c
	}
	P5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	cW = Fn9444(m, cV)
	a = m.M
	if cW == 0 {
		i5 = 540
		i6 = cV
		i7 = L
		goto M
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < wQ {
		goto dx
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = wR
	if wR != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dx:
	P6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	P7 = m.G9
	P8 = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[123])))
	if P6 != P7 {
		goto iI
	}
	P9 = m.Env.PyDict_SetItem(m, L, wS, cW)
	a = m.M
	wT = P9
iJ:
	wU = 0
	if wU <= wT {
		goto iK
	}
	Y = 540
	Z = cW
	aa = L
	ab = wU
	ac = 0
	goto f
iI:
	Qa = m.Env.PyObject_SetItem(m, L, wS, cW)
	a = m.M
	wT = Qa
	goto iJ
iK:
	wV = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < wV {
		goto dy
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = wW
	if wW != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dy:
	wX = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[33])))
	Qc = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[209])))
	Qd = m.G8
	cX = Fn9440(m, Qd, Qc, Qb, L)
	a = m.M
	if cX == 0 {
		s = 535
		t = L
		u = 0
		goto c
	}
	Qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	wY = 0
	wZ = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[30])))
	Qg = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[209])))
	Qh = m.Env.PyDict_SetItem(m, Qf, Qg, cX)
	a = m.M
	if !(wY <= Qh) {
		Y = 535
		Z = cX
		aa = L
		ab = wY
		ac = 0
		goto f
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < w0 {
		goto dz
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = w1
	if w1 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dz:
	w2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < w2 {
		goto dA
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = w3
	if w3 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dA:
	c = m.Env.X_PyDict_NewPresized(m, int32(22))
	a = m.M
	if c == 0 {
		e = 550
		f = 1
		goto a
	}
	Qi = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(Qi)+uint32(_consts[124])))
	d8 = Fn9445(m, Qj)
	a = m.M
	if d8 == 0 {
		s = 550
		t = c
		u = 0
		goto c
	}
	w4 = 0
	Q = 550
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[213])))
	Qm = m.Env.PyDict_SetItem(m, c, Ql, d8)
	a = m.M
	if !(w4 <= Qm) {
		aR = Q
		aS = d8
		aT = w4
		aU = c
		goto l
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < w5 {
		goto dB
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = w6
	if w6 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
dB:
	Qn = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[134])))
	d9 = Fn9445(m, Qo)
	a = m.M
	if d9 == 0 {
		s = 551
		t = c
		u = 0
		goto c
	}
	w7 = 0
	Qp = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[214])))
	Qr = m.Env.PyDict_SetItem(m, c, Qq, d9)
	a = m.M
	if !(w7 <= Qr) {
		aR = Q
		aS = d9
		aT = w7
		aU = c
		goto l
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < w8 {
		goto dC
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = w9
	if w9 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
dC:
	Qs = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[125])))
	ea = Fn9445(m, Qt)
	a = m.M
	if ea == 0 {
		s = 552
		t = c
		u = 0
		goto c
	}
	xa = 0
	Qu = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[215])))
	Qw = m.Env.PyDict_SetItem(m, c, Qv, ea)
	a = m.M
	if !(xa <= Qw) {
		aR = Q
		aS = ea
		aT = xa
		aU = c
		goto l
	}
	xb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xb {
		goto dD
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = xc
	if xc != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
dD:
	Qx = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(Qx)+uint32(_consts[134])))
	eb = Fn9445(m, Qy)
	a = m.M
	if eb == 0 {
		s = 553
		t = c
		u = 0
		goto c
	}
	xd = 0
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[216])))
	QB = m.Env.PyDict_SetItem(m, c, QA, eb)
	a = m.M
	if !(xd <= QB) {
		U = Q
		V = xd
		W = eb
		X = c
		goto g
	}
	xe = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < xe {
		goto dE
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = xf
	if xf != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
dE:
	QC = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[152])))
	ec = Fn9445(m, QD)
	a = m.M
	if ec == 0 {
		s = 554
		t = c
		u = 0
		goto c
	}
	xg = 0
	QE = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[217])))
	QG = m.Env.PyDict_SetItem(m, c, QF, ec)
	a = m.M
	if !(xg <= QG) {
		U = Q
		V = xg
		W = ec
		X = c
		goto g
	}
	xh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < xh {
		goto dF
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = xi
	if xi != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
dF:
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[148])))
	ed = Fn9445(m, QI)
	a = m.M
	if ed == 0 {
		s = 555
		t = c
		u = 0
		goto c
	}
	xj = 0
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[218])))
	QL = m.Env.PyDict_SetItem(m, c, QK, ed)
	a = m.M
	if !(xj <= QL) {
		U = Q
		V = xj
		W = ed
		X = c
		goto g
	}
	xk = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < xk {
		goto dG
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = xl
	if xl != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
dG:
	QM = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[147])))
	ee = Fn9445(m, QN)
	a = m.M
	if ee == 0 {
		s = 556
		t = c
		u = 0
		goto c
	}
	xm = 0
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[219])))
	QQ = m.Env.PyDict_SetItem(m, c, QP, ee)
	a = m.M
	if !(xm <= QQ) {
		U = Q
		V = xm
		W = ee
		X = c
		goto g
	}
	xn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < xn {
		goto dH
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = xo
	if xo != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
dH:
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[135])))
	ef = Fn9445(m, QS)
	a = m.M
	if ef == 0 {
		s = 557
		t = c
		u = 0
		goto c
	}
	xp = 0
	QT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[220])))
	QV = m.Env.PyDict_SetItem(m, c, QU, ef)
	a = m.M
	if !(xp <= QV) {
		U = Q
		V = xp
		W = ef
		X = c
		goto g
	}
	xq = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < xq {
		goto dI
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = xr
	if xr != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
dI:
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[147])))
	eg = Fn9445(m, QX)
	a = m.M
	if eg == 0 {
		s = 558
		t = c
		u = 0
		goto c
	}
	xs = 0
	QY = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[221])))
	Q0 = m.Env.PyDict_SetItem(m, c, QZ, eg)
	a = m.M
	if !(xs <= Q0) {
		U = Q
		V = xs
		W = eg
		X = c
		goto g
	}
	xt = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < xt {
		goto dJ
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = xu
	if xu != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
dJ:
	Q1 = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[135])))
	eh = Fn9445(m, Q2)
	a = m.M
	if eh == 0 {
		s = 559
		t = c
		u = 0
		goto c
	}
	xv = 0
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[222])))
	Q5 = m.Env.PyDict_SetItem(m, c, Q4, eh)
	a = m.M
	if !(xv <= Q5) {
		U = Q
		V = xv
		W = eh
		X = c
		goto g
	}
	xw = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < xw {
		goto dK
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = xx
	if xx != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
dK:
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[147])))
	ei = Fn9445(m, Q7)
	a = m.M
	if ei == 0 {
		s = 560
		t = c
		u = 0
		goto c
	}
	xy = 0
	Q8 = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[223])))
	Ra = m.Env.PyDict_SetItem(m, c, Q9, ei)
	a = m.M
	if !(xy <= Ra) {
		U = Q
		V = xy
		W = ei
		X = c
		goto g
	}
	xz = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < xz {
		goto dL
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = xA
	if xA != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
dL:
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[135])))
	ej = Fn9445(m, Rc)
	a = m.M
	if ej == 0 {
		s = 561
		t = c
		u = 0
		goto c
	}
	xB = 0
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[224])))
	Rf = m.Env.PyDict_SetItem(m, c, Re, ej)
	a = m.M
	if !(xB <= Rf) {
		U = Q
		V = xB
		W = ej
		X = c
		goto g
	}
	xC = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < xC {
		goto dM
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = xD
	if xD != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
dM:
	Rg = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[147])))
	ek = Fn9445(m, Rh)
	a = m.M
	if ek == 0 {
		s = 562
		t = c
		u = 0
		goto c
	}
	xE = 0
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[225])))
	Rk = m.Env.PyDict_SetItem(m, c, Rj, ek)
	a = m.M
	if !(xE <= Rk) {
		U = Q
		V = xE
		W = ek
		X = c
		goto g
	}
	xF = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < xF {
		goto dN
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = xG
	if xG != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
dN:
	Rl = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[135])))
	el = Fn9445(m, Rm)
	a = m.M
	if el == 0 {
		s = 563
		t = c
		u = 0
		goto c
	}
	xH = 0
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[226])))
	Rp = m.Env.PyDict_SetItem(m, c, Ro, el)
	a = m.M
	if !(xH <= Rp) {
		U = Q
		V = xH
		W = el
		X = c
		goto g
	}
	xI = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < xI {
		goto dO
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = xJ
	if xJ != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
dO:
	Rq = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[147])))
	em = Fn9445(m, Rr)
	a = m.M
	if em == 0 {
		s = 564
		t = c
		u = 0
		goto c
	}
	xK = 0
	Rs = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[227])))
	Ru = m.Env.PyDict_SetItem(m, c, Rt, em)
	a = m.M
	if !(xK <= Ru) {
		U = Q
		V = xK
		W = em
		X = c
		goto g
	}
	xL = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < xL {
		goto dP
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = xM
	if xM != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
dP:
	Rv = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[153])))
	en = Fn9445(m, Rw)
	a = m.M
	if en == 0 {
		s = 565
		t = c
		u = 0
		goto c
	}
	xN = 0
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[228])))
	Rz = m.Env.PyDict_SetItem(m, c, Ry, en)
	a = m.M
	if !(xN <= Rz) {
		U = Q
		V = xN
		W = en
		X = c
		goto g
	}
	xO = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < xO {
		goto dQ
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = xP
	if xP != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
dQ:
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[177])))
	eo = Fn9445(m, RB)
	a = m.M
	if eo == 0 {
		s = 566
		t = c
		u = 0
		goto c
	}
	xQ = 0
	RC = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[229])))
	RE = m.Env.PyDict_SetItem(m, c, RD, eo)
	a = m.M
	if !(xQ <= RE) {
		U = Q
		V = xQ
		W = eo
		X = c
		goto g
	}
	xR = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < xR {
		goto dR
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = xS
	if xS != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
dR:
	RF = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[157])))
	ep = Fn9445(m, RG)
	a = m.M
	if ep == 0 {
		ag = 567
		ah = 0
		ai = c
		goto h
	}
	xT = 0
	RH = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[230])))
	RJ = m.Env.PyDict_SetItem(m, c, RI, ep)
	a = m.M
	if !(xT <= RJ) {
		U = Q
		V = xT
		W = ep
		X = c
		goto g
	}
	xU = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < xU {
		goto dS
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = xV
	if xV != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
dS:
	RK = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[196])))
	eq = Fn9445(m, RL)
	a = m.M
	if eq == 0 {
		ag = 568
		ah = 0
		ai = c
		goto h
	}
	xW = 0
	RM = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[231])))
	RO = m.Env.PyDict_SetItem(m, c, RN, eq)
	a = m.M
	if !(xW <= RO) {
		U = Q
		V = xW
		W = eq
		X = c
		goto g
	}
	xX = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < xX {
		goto dT
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = xY
	if xY != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dT:
	RP = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[205])))
	er = Fn9445(m, RQ)
	a = m.M
	if er == 0 {
		ag = 569
		ah = 0
		ai = c
		goto h
	}
	xZ = 0
	RR = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[232])))
	RT = m.Env.PyDict_SetItem(m, c, RS, er)
	a = m.M
	if !(xZ <= RT) {
		U = Q
		V = xZ
		W = er
		X = c
		goto g
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < x0 {
		goto dU
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = x1
	if x1 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
dU:
	RU = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[209])))
	es = Fn9445(m, RV)
	a = m.M
	if es == 0 {
		ag = 570
		ah = 0
		ai = c
		goto h
	}
	x2 = 0
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[233])))
	RY = m.Env.PyDict_SetItem(m, c, RX, es)
	a = m.M
	if !(x2 <= RY) {
		U = Q
		V = x2
		W = es
		X = c
		goto g
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < x3 {
		goto dV
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = x4
	if x4 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
dV:
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[209])))
	et = Fn9445(m, R0)
	a = m.M
	if et == 0 {
		ag = 571
		ah = 0
		ai = c
		goto h
	}
	x5 = 0
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[234])))
	R3 = m.Env.PyDict_SetItem(m, c, R2, et)
	a = m.M
	if !(x5 <= R3) {
		U = Q
		V = x5
		W = et
		X = c
		goto g
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < x6 {
		goto dW
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = x7
	if x7 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
dW:
	x8 = 0
	x9 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[30])))
	R5 = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[235])))
	R6 = m.Env.PyDict_SetItem(m, R4, R5, c)
	a = m.M
	if !(x8 <= R6) {
		ag = 549
		ah = x8
		ai = c
		goto h
	}
	ya = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ya {
		goto dX
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = yb
	if yb != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dX:
	yc = 0
	gl = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[33])))
	yd = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[236])))
	R8 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[49])))
	R9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[237])))
	H = Fn9437(m, yc, R7, yd, yd, R8, R9)
	a = m.M
	if H == 0 {
		e = 574
		f = 1
		goto a
	}
	fw = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[238])))
	Sb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[49])))
	Sc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[30])))
	Sd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[239])))
	aW = Fn9438(m, fw+759904, 0, Sa, Sb, Sc, Sd)
	a = m.M
	if aW == 0 {
		ag = 578
		ah = yc
		ai = H
		goto h
	}
	Se = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	fx = 0
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[240])))
	ye = m.Env.PyObject_CallObject(m, Sg, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+56)) = ye
	if ye == fx {
		gm = fx
		goto H
	}
	Sh = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[91])))
	yf = Fn9445(m, Si)
	a = m.M
	if yf == 0 {
		gm = fx
		goto H
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	*(*int32)(unsafe.Add(a, uint32(Sj)+8)) = yf
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[116])))
	yg = Fn9445(m, Sl)
	a = m.M
	if yg == 0 {
		gm = fx
		goto H
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	*(*int32)(unsafe.Add(a, uint32(Sm)+12)) = yg
	Sn = m.G2
	*(*int32)(unsafe.Add(a, uint32(aW)+72)) = Sn + 5323
	So = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Sp = m.G9
	Sq = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[53])))
	if So != Sp {
		goto iL
	}
	Sr = m.Env.PyDict_SetItem(m, H, yh, aW)
	a = m.M
	yi = Sr
iM:
	yj = 0
	if yi < yj {
		gm = yj
		goto H
	}
	yk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < yk {
		goto dY
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = yl
	if yl != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dY:
	ym = 0
	fy = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[241])))
	Su = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[49])))
	Sv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[30])))
	Sw = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[242])))
	bP = Fn9438(m, fy+759920, ym, St, Su, Sv, Sw)
	a = m.M
	if bP != 0 {
		goto iN
	}
	ag = 596
	ah = ym
	ai = H
	goto h
H:
	U = 578
	V = gm
	W = aW
	X = H
	goto g
iL:
	Ss = m.Env.PyObject_SetItem(m, H, yh, aW)
	a = m.M
	yi = Ss
	goto iM
iN:
	Sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	Sy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Sz = m.G9
	SA = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[243])))
	if Sy != Sz {
		goto iO
	}
	SB = m.Env.PyDict_SetItem(m, H, yn, bP)
	a = m.M
	yo = SB
iP:
	yp = 0
	if yp <= yo {
		goto iQ
	}
	Y = 596
	Z = bP
	aa = H
	ab = yp
	ac = 0
	goto f
iO:
	SC = m.Env.PyObject_SetItem(m, H, yn, bP)
	a = m.M
	yo = SC
	goto iP
iQ:
	yq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < yq {
		goto dZ
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = yr
	if yr != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dZ:
	ys = 0
	fz = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[244])))
	SE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[49])))
	SF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[30])))
	SG = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[245])))
	bQ = Fn9438(m, fz+759936, ys, SD, SE, SF, SG)
	a = m.M
	if bQ == 0 {
		ag = 602
		ah = ys
		ai = H
		goto h
	}
	SH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	SI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	SJ = m.G9
	SK = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[246])))
	if SI != SJ {
		goto iR
	}
	SL = m.Env.PyDict_SetItem(m, H, yt, bQ)
	a = m.M
	yu = SL
iS:
	yv = 0
	if yv <= yu {
		goto iT
	}
	Y = 602
	Z = bQ
	aa = H
	ab = yv
	ac = 0
	goto f
iR:
	SM = m.Env.PyObject_SetItem(m, H, yt, bQ)
	a = m.M
	yu = SM
	goto iS
iT:
	yw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < yw {
		goto d0
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = yx
	if yx != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
d0:
	yy = 0
	fA = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[247])))
	SO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[49])))
	SP = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[30])))
	SQ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[248])))
	bR = Fn9438(m, fA+759952, yy, SN, SO, SP, SQ)
	a = m.M
	if bR == 0 {
		ag = 606
		ah = yy
		ai = H
		goto h
	}
	SR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	SS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ST = m.G9
	SU = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[249])))
	if SS != ST {
		goto iU
	}
	SV = m.Env.PyDict_SetItem(m, H, yz, bR)
	a = m.M
	yA = SV
iV:
	yB = 0
	if yB <= yA {
		goto iW
	}
	Y = 606
	Z = bR
	aa = H
	ab = yB
	ac = 0
	goto f
iU:
	SW = m.Env.PyObject_SetItem(m, H, yz, bR)
	a = m.M
	yA = SW
	goto iV
iW:
	yC = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < yC {
		goto d1
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = yD
	if yD != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
d1:
	yE = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[33])))
	SY = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[236])))
	SZ = m.G8
	cY = Fn9440(m, SZ, SY, SX, H)
	a = m.M
	if cY == 0 {
		ag = 574
		ah = 0
		ai = H
		goto h
	}
	S0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	yF = 0
	yG = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[30])))
	S2 = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[236])))
	S3 = m.Env.PyDict_SetItem(m, S1, S2, cY)
	a = m.M
	if !(yF <= S3) {
		Y = 574
		Z = cY
		aa = H
		ab = yF
		ac = 0
		goto f
	}
	yH = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < yH {
		goto d2
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = yI
	if yI != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
d2:
	yJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < yJ {
		goto d3
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = yK
	if yK != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
d3:
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		goto k
	}
	yL = 0
	yM = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[30])))
	S5 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[250])))
	S6 = m.Env.PyDict_SetItem(m, S4, S5, eu)
	a = m.M
	if !(yL <= S6) {
		ag = 1
		ah = yL
		ai = eu
		goto h
	}
	yN = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < yN {
		goto n
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = yO
	if yO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	goto n
d8:
	Te = m.Env.PyErr_Occurred(m)
	a = m.M
	if Te != 0 {
		goto n
	}
	Tf = m.G1
	Tg = m.G3
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)))
	m.Env.PyErr_SetString(m, Th, Tf+201)
	a = m.M
	goto n
ea:
	Ak = 0
	goto eb
}
